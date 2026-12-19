package git

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/z-git-tools/mygo/internal/subprocess"
)

const credentialStoreTimeout = 10 * time.Second

func credentialHelperEnv() []string {
	return setEnvValue(setEnvValue(os.Environ(), "GIT_TERMINAL_PROMPT", "0"), "GCM_INTERACTIVE", "never")
}

func StoreHTTPCredential(host, username, password string) error {
	host = strings.TrimSpace(host)
	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)

	if host == "" {
		return fmt.Errorf("主机不能为空")
	}
	if username == "" {
		return fmt.Errorf("用户名不能为空")
	}
	if password == "" {
		return fmt.Errorf("密码或 Token 不能为空")
	}

	// Ensure a working helper before approve; ignore failure and still try approve.
	_ = EnsureGlobalCredentialHelperManager()

	var input strings.Builder
	input.WriteString("protocol=https\n")
	input.WriteString("host=" + host + "\n")
	input.WriteString("username=" + username + "\n")
	input.WriteString("password=" + password + "\n")
	input.WriteString("\n")

	ctx, cancel := context.WithTimeout(context.Background(), credentialStoreTimeout)
	defer cancel()
	cmd := subprocess.HiddenCommandContext(ctx, "git", "credential", "approve")
	cmd.Env = credentialHelperEnv()
	cmd.Stdin = strings.NewReader(input.String())

	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("保存凭据超时（%s），请检查凭据管理器后重试", credentialStoreTimeout)
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("保存凭据失败: %s", msg)
	}

	// 不在此处 fill 校验：GUI 无窗口环境下 GCM fill 常超时/空返回，
	// 但 approve 已成功写入。真正可用性由后续 fetch/pull 验证；
	// 先标记该主机已保存，接下来的重试不再额外等待一次 fill。
	markHTTPCredentialValid(host)
	return nil
}

func rejectHTTPCredentialWithUser(host, username string) error {
	return runCredentialReject("protocol=https\nhost=" + host + "\nusername=" + username + "\n\n")
}
