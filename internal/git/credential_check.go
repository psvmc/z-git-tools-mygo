package git

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/z-git-tools/mygo/internal/subprocess"
)

const credentialFillTimeout = 2 * time.Second

// RequireHTTPSCredentials fails fast when HTTPS remotes have no usable stored credential.
// GUI Git cannot prompt; without this check, GCM may hang invisibly after credentials are cleared.
func RequireHTTPSCredentials(repoPath string) error {
	remotes, err := GetRemotes(repoPath)
	if err != nil {
		return err
	}
	hosts, _ := CollectHTTPSHosts(remotes)
	for _, host := range hosts {
		if !hasStoredHTTPCredential(host) {
			return fmt.Errorf("could not read Username for 'https://%s': authentication required", host)
		}
	}
	return nil
}

func hasStoredHTTPCredential(host string) bool {
	_, password, ok := fillHTTPCredential(host)
	return ok && password != ""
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
