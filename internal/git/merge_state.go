package git

import (
	"os"
	"path/filepath"
	"strings"
)

// gitDirOf 返回仓库的 git 目录：普通仓库是 .git 目录，
// worktree / submodule 的 .git 是包含 "gitdir: ..." 的文件。
func gitDirOf(repoPath string) string {
	dotGit := filepath.Join(repoPath, ".git")
	if info, err := os.Stat(dotGit); err == nil && info.IsDir() {
		return dotGit
	}
	data, err := os.ReadFile(dotGit)
	if err != nil {
		return dotGit
	}
	line, _, _ := strings.Cut(string(data), "\n")
	line = strings.TrimSpace(line)
	dir, ok := strings.CutPrefix(line, "gitdir:")
	if !ok {
		return dotGit
	}
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return dotGit
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(repoPath, dir)
	}
	return filepath.Clean(dir)
}

func IsMergeInProgress(repoPath string) bool {
	_, err := os.Stat(filepath.Join(gitDirOf(repoPath), "MERGE_HEAD"))
	return err == nil
}

func SuggestedCommitMessage(repoPath string) string {
	gitDir := gitDirOf(repoPath)
	if _, err := os.Stat(filepath.Join(gitDir, "MERGE_HEAD")); err != nil {
		return ""
	}

	data, err := os.ReadFile(filepath.Join(gitDir, "MERGE_MSG"))
	if err != nil {
		return ""
	}

	lines := make([]string, 0, 4)
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		lines = append(lines, strings.TrimRight(line, "\r"))
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}
