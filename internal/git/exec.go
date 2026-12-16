package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/z-git-tools/mygo/internal/subprocess"
)

func IsGitRepo(path string) bool {
	// worktree/submodule 的 .git 是文件（指向 gitdir），普通仓库则是目录，两者都算仓库。
	_, err := os.Stat(filepath.Join(path, ".git"))
	return err == nil
}

func absRepoPath(repoPath string) (string, error) {
	if strings.TrimSpace(repoPath) == "" {
		return "", fmt.Errorf("仓库路径不能为空")
	}
	return filepath.Abs(filepath.Clean(repoPath))
}

// gitHookEnv 为 Git hook（如 husky）准备环境：GUI 应用 PATH 很窄，且 hook 常依赖
// 相对路径 node_modules/.bin，需把仓库内绝对路径及常见 Node 路径加入 PATH。
// 同时禁用终端交互提示：Wails 无 TTY，否则会出现 /dev/tty / prompt script 误导错误。
func gitHookEnv(repoPath string) []string {
	pathPrefix := []string{filepath.Join(repoPath, "node_modules", ".bin")}
	if runtime.GOOS == "darwin" {
		pathPrefix = append(pathPrefix, "/opt/homebrew/bin", "/usr/local/bin")
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			pathPrefix = append(pathPrefix, filepath.Join(home, ".local", "share", "pnpm"))
		}
	}
	env := prependPathEnv(os.Environ(), strings.Join(pathPrefix, string(os.PathListSeparator)))
	return setEnvValue(setEnvValue(env, "GIT_TERMINAL_PROMPT", "0"), "GCM_INTERACTIVE", "never")
}

func setEnvValue(env []string, key, value string) []string {
	for i, entry := range env {
		name, _, ok := strings.Cut(entry, "=")
		if !ok || !envNameMatches(name, key) {
			continue
		}
		// 保留原有变量名大小写，避免 Windows 下出现 Path/PATH 两条重复项
		env[i] = name + "=" + value
		return env
	}
	return append(env, key+"="+value)
}

func prependPathEnv(env []string, prefix string) []string {
	if prefix == "" {
		return env
	}
	sep := string(os.PathListSeparator)
	for i, entry := range env {
		name, value, ok := strings.Cut(entry, "=")
		if !ok || !envNameMatches(name, "PATH") {
			continue
		}
		if value == "" {
			env[i] = name + "=" + prefix
		} else {
			env[i] = name + "=" + prefix + sep + value
		}
		return env
	}
	return append(env, "PATH="+prefix)
}

// envNameMatches 比较环境变量名。Windows 不区分大小写（Explorer 启动时通常为 "Path"），
// 其它平台保持大小写敏感。
func envNameMatches(name, key string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(name, key)
	}
	return name == key
}

func newGitCommand(repoPath string, args ...string) (*exec.Cmd, error) {
	return newGitCommandContext(context.Background(), repoPath, args...)
}

func newGitCommandContext(ctx context.Context, repoPath string, args ...string) (*exec.Cmd, error) {
	absPath, err := absRepoPath(repoPath)
	if err != nil {
		return nil, err
	}
	gitArgs := append([]string{"-C", absPath}, args...)
	cmd := subprocess.HiddenCommandContext(ctx, "git", gitArgs...)
	cmd.Dir = absPath
	cmd.Env = gitHookEnv(absPath)
	return cmd, nil
}

func Run(repoPath string, args ...string) (string, error) {
	return runCmd(context.Background(), repoPath, args...)
}

func RunWithTimeout(repoPath string, timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	out, err := runCmd(ctx, repoPath, args...)
	if err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return "", fmt.Errorf("操作超时（%s），请检查网络或凭据后重试", timeout)
	}
	return out, err
}

func runCmd(ctx context.Context, repoPath string, args ...string) (string, error) {
	cmd, err := newGitCommandContext(ctx, repoPath, args...)
	if err != nil {
		return "", err
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", formatCommandError(err, stdout.String(), stderr.String())
	}
	return trimCommandOutput(stdout.String()), nil
}

func trimCommandOutput(output string) string {
	return strings.TrimRight(output, "\r\n")
}

func formatCommandError(err error, stdout, stderr string) error {
	if err == nil {
		return nil
	}
	parts := make([]string, 0, 2)
	if msg := strings.TrimSpace(stderr); msg != "" {
		parts = append(parts, msg)
	}
	if msg := strings.TrimSpace(stdout); msg != "" {
		parts = append(parts, msg)
	}
	msg := strings.Join(parts, "\n")
	if msg == "" {
		msg = err.Error()
	}
	return fmt.Errorf("%s", msg)
}

func RunOptional(repoPath string, args ...string) string {
	output, _ := Run(repoPath, args...)
	return output
}

func RunWithInput(repoPath string, input string, args ...string) (string, error) {
	cmd, err := newGitCommand(repoPath, args...)
	if err != nil {
		return "", err
	}
	cmd.Stdin = strings.NewReader(input)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", formatCommandError(err, stdout.String(), stderr.String())
	}
	return trimCommandOutput(stdout.String()), nil
}

// HasCommits reports whether the repository has at least one commit.
func HasCommits(repoPath string) bool {
	_, err := Run(repoPath, "rev-parse", "--verify", "HEAD")
	return err == nil
}
