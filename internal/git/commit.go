package git

import (
	"fmt"
	"strings"
)

func CheckoutCommit(repoPath, hash string) error {
	hash = strings.TrimSpace(hash)
	if hash == "" {
		return fmt.Errorf("提交哈希不能为空")
	}
	_, err := Run(repoPath, "checkout", hash)
	return err
}

func MergeCommit(repoPath, hash string) error {
	hash = strings.TrimSpace(hash)
	if hash == "" {
		return fmt.Errorf("提交哈希不能为空")
	}
	_, err := Run(repoPath, "merge", "--no-edit", hash)
	return err
}

func CreateBranchAt(repoPath, name, hash string) error {
	name = strings.TrimSpace(name)
	hash = strings.TrimSpace(hash)
	if name == "" {
		return fmt.Errorf("分支名称不能为空")
	}
	if hash == "" {
		return fmt.Errorf("提交哈希不能为空")
	}
	_, err := Run(repoPath, "branch", name, hash)
	return err
}

func CreateTagAt(repoPath, name, message, hash string) error {
	name = strings.TrimSpace(name)
	hash = strings.TrimSpace(hash)
	if name == "" {
		return fmt.Errorf("标签名称不能为空")
	}
	if hash == "" {
		return fmt.Errorf("提交哈希不能为空")
	}
	message = strings.TrimSpace(message)
	if message != "" {
		_, err := Run(repoPath, "tag", "-a", name, "-m", message, hash)
		return err
	}
	_, err := Run(repoPath, "tag", name, hash)
	return err
}

func ResetBranchTo(repoPath, hash string) error {
	hash = strings.TrimSpace(hash)
	if hash == "" {
		return fmt.Errorf("提交哈希不能为空")
	}
	_, err := Run(repoPath, "reset", "--hard", hash)
	return err
}
