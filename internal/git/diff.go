package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// GetFileDiff 返回单个文件的 diff 文本。
// staged=true 时对比索引与 HEAD（已暂存）；否则对比工作区与索引（待暂存）。
// untracked 由调用方已知为未跟踪时直接走 --no-index，省一次 ls-files 子进程；
// 未知时仍查询索引确认。未跟踪文件会以相对 /dev/null 的形式展示完整内容。
func GetFileDiff(repoPath, filePath string, staged, untracked bool) (string, error) {
	if strings.TrimSpace(filePath) == "" {
		return "", fmt.Errorf("文件路径不能为空")
	}
	filePath = normalizeDiffPath(filePath)
	if filePath == "" {
		return "", fmt.Errorf("无效的文件路径")
	}

	baseArgs := []string{"-c", "core.quotepath=false", "diff", "--"}

	if staged {
		args := append([]string{"-c", "core.quotepath=false", "diff", "--cached", "--"}, filePath)
		return runDiff(repoPath, args...)
	}
	if untracked {
		return diffUntracked(repoPath, filePath)
	}

	tracked, err := Run(repoPath, "ls-files", "--", filePath)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(tracked) == "" {
		return diffUntracked(repoPath, filePath)
	}

	args := append(baseArgs, filePath)
	return runDiff(repoPath, args...)
}

// GetCommitFileDiff 返回某次提交中单个文件的 diff 文本。
func GetCommitFileDiff(repoPath, hash, filePath string) (string, error) {
	hash = strings.TrimSpace(hash)
	if hash == "" {
		return "", fmt.Errorf("提交哈希不能为空")
	}
	filePath = normalizeDiffPath(filePath)
	if filePath == "" {
		return "", fmt.Errorf("无效的文件路径")
	}

	args := []string{
		"-c", "core.quotepath=false",
		"show", "-M", "--pretty=format:",
		hash, "--", filePath,
	}
	return runDiff(repoPath, args...)
}

func normalizeDiffPath(filePath string) string {
	filePath = strings.TrimSpace(filePath)
	if filePath == "" {
		return ""
	}
	filePath = filepath.ToSlash(filePath)
	filePath = strings.TrimPrefix(filePath, "./")
	if filepath.IsAbs(filePath) {
		return ""
	}
	for _, part := range strings.Split(filePath, "/") {
		if part == ".." {
			return ""
		}
	}
	return filePath
}

func diffUntracked(repoPath, filePath string) (string, error) {
	args := []string{
		"-c", "core.quotepath=false",
		"diff", "--no-index", "--",
		"/dev/null",
		filePath,
	}
	return runDiff(repoPath, args...)
}

// runDiff 执行 git diff；允许退出码 1（有差异，常见于 --no-index）。
func runDiff(repoPath string, args ...string) (string, error) {
	cmd, err := newGitCommand(repoPath, args...)
	if err != nil {
		return "", err
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	output := trimCommandOutput(stdout.String())
	if err == nil {
		return output, nil
	}

	if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 {
		return output, nil
	}
	return "", formatCommandError(err, stdout.String(), stderr.String())
}
