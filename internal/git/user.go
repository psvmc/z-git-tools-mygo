package git

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/z-git-tools/mygo/internal/models"
	"github.com/z-git-tools/mygo/internal/subprocess"
)

func GetGitUser(repoPath string) models.GitUserInfo {
	return models.GitUserInfo{
		Name:  RunOptional(repoPath, "config", "user.name"),
		Email: RunOptional(repoPath, "config", "user.email"),
	}
}

func GetGlobalGitUser() models.GitUserInfo {
	return models.GitUserInfo{
		Name:  readGlobalGitConfig("user.name"),
		Email: readGlobalGitConfig("user.email"),
	}
}

func SetGlobalGitUser(name, email string) error {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	if name == "" {
		return fmt.Errorf("用户名不能为空")
	}
	if email == "" {
		return fmt.Errorf("邮箱不能为空")
	}
	if err := writeGlobalGitConfig("user.name", name); err != nil {
		return fmt.Errorf("设置全局用户名失败: %w", err)
	}
	if err := writeGlobalGitConfig("user.email", email); err != nil {
		return fmt.Errorf("设置全局邮箱失败: %w", err)
	}
	return nil
}

func readGlobalGitConfig(key string) string {
	cmd := subprocess.HiddenCommand("git", "config", "--global", key)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	_ = cmd.Run()
	return strings.TrimSpace(stdout.String())
}

func writeGlobalGitConfig(key, value string) error {
	cmd := subprocess.HiddenCommand("git", "config", "--global", key, value)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("%s", msg)
	}
	return nil
}
