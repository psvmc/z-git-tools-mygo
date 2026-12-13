package git

import (
	"os"
	"path/filepath"
	"strings"
)

func IsMergeInProgress(repoPath string) bool {
	_, err := os.Stat(filepath.Join(repoPath, ".git", "MERGE_HEAD"))
	return err == nil
}

func SuggestedCommitMessage(repoPath string) string {
	if !IsMergeInProgress(repoPath) {
		return ""
	}

	data, err := os.ReadFile(filepath.Join(repoPath, ".git", "MERGE_MSG"))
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

func HasUnmergedFiles(repoPath string) (bool, error) {
	output, err := Run(repoPath, "ls-files", "-u")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(output) != "", nil
}
