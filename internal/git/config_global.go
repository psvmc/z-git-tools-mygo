package git

import (
	"bytes"
	"context"
	"os"
	"strings"

	"github.com/z-git-tools/mygo/internal/subprocess"
)

func runGitGlobal(args ...string) (string, error) {
	cmd := subprocess.HiddenCommandContext(context.Background(), "git", args...)
	cmd.Env = os.Environ()

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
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
