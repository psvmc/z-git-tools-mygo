package git

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/z-git-tools/mygo/internal/subprocess"
)

const (
	credentialFillTimeout = 2 * time.Second
	// 凭据可用性只缓存很短的布尔结果，避免同一轮操作重复调用 git credential fill。
	credentialCheckCacheTTL = 30 * time.Second
)

var credentialCheckCache = struct {
	mu      sync.Mutex
	expires map[string]time.Time
}{expires: make(map[string]time.Time)}

// RequireHTTPSCredentials fails fast when HTTPS remotes have no usable stored credential.
// GUI Git cannot prompt; without this check, GCM may hang invisibly after credentials are cleared.
func RequireHTTPSCredentials(repoPath string) error {
	remotes, err := GetRemotes(repoPath)
	if err != nil {
		return err
	}
	hosts, _ := CollectHTTPSHosts(remotes)
	for _, host := range hosts {
		if !credentialCachedValid(host) {
			return fmt.Errorf("could not read Username for 'https://%s': authentication required", host)
		}
	}
	return nil
}

func hasStoredHTTPCredential(host string) bool {
	_, password, ok := fillHTTPCredential(host)
	return ok && password != ""
}

// credentialCachedValid 只缓存「检查通过」的结果；失败不缓存，保存凭据后可立即重试。
func credentialCachedValid(host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return false
	}
	now := time.Now()
	credentialCheckCache.mu.Lock()
	expires, ok := credentialCheckCache.expires[host]
	credentialCheckCache.mu.Unlock()
	if ok && now.Before(expires) {
		return true
	}
	if !hasStoredHTTPCredential(host) {
		return false
	}
	markHTTPCredentialValid(host)
	return true
}

// markHTTPCredentialValid 记录某主机的凭据已通过校验（或刚保存成功）。
func markHTTPCredentialValid(host string) {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return
	}
	credentialCheckCache.mu.Lock()
	credentialCheckCache.expires[host] = time.Now().Add(credentialCheckCacheTTL)
	credentialCheckCache.mu.Unlock()
}

// InvalidateHTTPCredentialCache 清除指定主机（不传参数则清空全部）的凭据可用性缓存。
func InvalidateHTTPCredentialCache(hosts ...string) {
	credentialCheckCache.mu.Lock()
	defer credentialCheckCache.mu.Unlock()
	if len(hosts) == 0 {
		credentialCheckCache.expires = make(map[string]time.Time)
		return
	}
	for _, host := range hosts {
		delete(credentialCheckCache.expires, strings.ToLower(strings.TrimSpace(host)))
	}
}

func fillHTTPCredential(host string) (username, password string, ok bool) {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return "", "", false
	}

	ctx, cancel := context.WithTimeout(context.Background(), credentialFillTimeout)
	defer cancel()

	cmd := subprocess.HiddenCommandContext(ctx, "git", "credential", "fill")
	cmd.Env = credentialHelperEnv()
	cmd.Stdin = strings.NewReader("protocol=https\nhost=" + host + "\n\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil || ctx.Err() != nil {
		return "", "", false
	}

	for _, line := range strings.Split(stdout.String(), "\n") {
		if after, cut := strings.CutPrefix(line, "username="); cut {
			username = strings.TrimSpace(after)
		}
		if after, cut := strings.CutPrefix(line, "password="); cut {
			password = after
		}
	}
	if username == "" {
		return "", "", false
	}
	return username, password, true
}
