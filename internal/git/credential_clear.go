package git

import (
	"bytes"
	"fmt"
	"net/url"
	"strings"

	"github.com/z-git-tools/mygo/internal/models"
	"github.com/z-git-tools/mygo/internal/subprocess"
)

func CollectHTTPSHosts(remotes []models.RemoteInfo) (hosts []string, hasSSH bool) {
	seen := make(map[string]struct{})

	for _, remote := range remotes {
		host, protocol := parseRemoteHost(remote.URL)
		switch protocol {
		case "https":
			if host == "" {
				continue
			}
			if _, ok := seen[host]; ok {
				continue
			}
			seen[host] = struct{}{}
			hosts = append(hosts, host)
		case "ssh":
			hasSSH = true
		}
	}

	return hosts, hasSSH
}

func parseRemoteHost(rawURL string) (host string, protocol string) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return "", "other"
	}

	if strings.HasPrefix(rawURL, "git@") {
		if idx := strings.IndexAny(rawURL[4:], ":/"); idx >= 0 {
			return strings.ToLower(rawURL[4 : 4+idx]), "ssh"
		}
	}

	if !strings.Contains(rawURL, "://") {
		if at := strings.Index(rawURL, "@"); at >= 0 {
			if colon := strings.Index(rawURL[at+1:], ":"); colon >= 0 {
				return strings.ToLower(rawURL[at+1 : at+1+colon]), "ssh"
			}
		}
	}

	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Hostname() == "" {
		return "", "other"
	}

	host = strings.ToLower(parsed.Hostname())
	switch parsed.Scheme {
	case "http", "https":
		return host, "https"
	default:
		return host, "other"
	}
}

func ClearHTTPCredentials(hosts []string) (models.CredentialClearResult, error) {
	result := models.CredentialClearResult{}
	// 清理前先丢弃缓存，确保后续检查重新执行真实的凭据查询。
	InvalidateHTTPCredentialCache(hosts...)
	if err := EnsureGlobalCredentialHelperManager(); err == nil {
		result.HelperConfigured = true
	}

	if len(hosts) == 0 {
		return result, nil
	}

	cleared := make([]string, 0, len(hosts))
	var stillPresent []string
	for _, host := range hosts {
		host = strings.ToLower(strings.TrimSpace(host))
		if host == "" {
			continue
		}
		if clearHTTPCredential(host) {
			cleared = append(cleared, host)
		} else {
			stillPresent = append(stillPresent, host)
		}
	}

	result.ClearedHosts = cleared
	if len(stillPresent) > 0 {
		return result, fmt.Errorf(
			"未能彻底清空凭据：%s（系统中仍可读到账号）。请在凭据管理器「Windows 凭据」中手动删除 git:https://... 后重试",
			strings.Join(stillPresent, "、"),
		)
	}
	if len(cleared) == 0 {
		return result, fmt.Errorf("未能清除凭据，请在凭据管理器中手动删除")
	}
	return result, nil
}

// EnsureGlobalCredentialHelperManager sets global credential.helper to wincred only.
// An empty helper first clears helpers inherited from system config (e.g. manager-core),
// so wincred is not stacked with GCM.
func EnsureGlobalCredentialHelperManager() error {
	unset := subprocess.HiddenCommand("git", "config", "--global", "--unset-all", "credential.helper")
	unset.Env = credentialHelperEnv()
	_ = unset.Run() // ignore: may fail when no previous value

	// Empty value = erase helpers from lower-priority files for this config scope.
	clearCmd := subprocess.HiddenCommand("git", "config", "--global", "credential.helper", "")
	clearCmd.Env = credentialHelperEnv()
	if err := clearCmd.Run(); err != nil {
		return fmt.Errorf("清除继承的 credential.helper 失败: %v", err)
	}

	cmd := subprocess.HiddenCommand("git", "config", "--global", "--add", "credential.helper", "wincred")
	cmd.Env = credentialHelperEnv()

	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("设置 credential.helper 失败: %s", msg)
	}
	return nil
}

func clearHTTPCredential(host string) bool {
	username := peekStoredHTTPUsername(host)

	_ = rejectHTTPCredential(host)
	if username != "" {
		_ = rejectHTTPCredentialWithUser(host, username)
	}
	_ = eraseWithCredentialManager(host, username)

	// Second pass if account-scoped entries survive the first reject.
	if username == "" {
		username = peekStoredHTTPUsername(host)
	}
	if username != "" {
		_ = rejectHTTPCredentialWithUser(host, username)
		_ = eraseWithCredentialManager(host, username)
	}

	return !hasStoredHTTPCredential(host)
}

func peekStoredHTTPUsername(host string) string {
	user, _, ok := fillHTTPCredential(host)
	if !ok {
		return ""
	}
	return user
}

func eraseWithCredentialManager(host, username string) error {
	var input strings.Builder
	input.WriteString("protocol=https\n")
	input.WriteString("host=" + host + "\n")
	if username != "" {
		input.WriteString("username=" + username + "\n")
	}
	input.WriteString("\n")

	for _, name := range []string{"git-credential-manager", "git-credential-manager-core"} {
		cmd := subprocess.HiddenCommand(name, "erase")
		cmd.Env = credentialHelperEnv()
		cmd.Stdin = strings.NewReader(input.String())
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Run(); err == nil {
			return nil
		}
	}

	// Fallback: git credential-manager erase (newer installs)
	cmd := subprocess.HiddenCommand("git", "credential-manager", "erase")
	cmd.Env = credentialHelperEnv()
	cmd.Stdin = strings.NewReader(input.String())
	return cmd.Run()
}

func rejectHTTPCredential(host string) error {
	return runCredentialReject("protocol=https\nhost=" + host + "\n\n")
}

func runCredentialReject(input string) error {
	cmd := subprocess.HiddenCommand("git", "credential", "reject")
	cmd.Env = credentialHelperEnv()
	cmd.Stdin = strings.NewReader(input)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("%s", msg)
	}
	return nil
}
