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

func runGitGlobal(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := subprocess.HiddenCommandContext(ctx, "git", args...)
	cmd.Env = os.Environ()

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("git 配置操作超时：%v", err)
		}
		return "", formatCommandError(err, stdout.String(), stderr.String())
	}
	return trimCommandOutput(stdout.String()), nil
}

func runGitGlobalOptional(args ...string) string {
	out, _ := runGitGlobal(args...)
	return out
}

// GetGlobalInitDefaultBranch reads git config --global init.defaultBranch.
func GetGlobalInitDefaultBranch() string {
	return runGitGlobalOptional("config", "--global", "--get", "init.defaultBranch")
}

// SetGlobalInitDefaultBranch writes git config --global init.defaultBranch.
func SetGlobalInitDefaultBranch(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}
	_, err := runGitGlobal("config", "--global", "init.defaultBranch", name)
	return err
}
