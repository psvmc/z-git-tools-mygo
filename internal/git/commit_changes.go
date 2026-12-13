package git

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/z-git-tools/mygo/internal/models"
)

func GetCommitChanges(repoPath, hash string) (models.CommitChanges, error) {
	hash = strings.TrimSpace(hash)
	if hash == "" {
		return models.CommitChanges{}, fmt.Errorf("提交哈希不能为空")
	}

	nameStatusOutput, err := Run(
		repoPath,
		"-c", "core.quotepath=false",
		"show", "-M", "--pretty=format:", "--name-status", hash,
	)
	if err != nil {
		return models.CommitChanges{}, err
	}

	numstatOutput, err := Run(
		repoPath,
		"-c", "core.quotepath=false",
		"show", "-M", "--pretty=format:", "--numstat", hash,
	)
	if err != nil {
		return models.CommitChanges{}, err
	}

	return mergeCommitChanges(
		parseCommitNameStatus(nameStatusOutput),
		parseCommitNumstat(numstatOutput),
	), nil
}

func parseCommitNameStatus(output string) map[string]string {
	statusByPath := make(map[string]string)
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSuffix(line, "\r")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		fields := strings.Split(line, "\t")
		if len(fields) < 2 {
			continue
		}

		statusCode := fields[0]
		path := fields[1]
		if strings.HasPrefix(statusCode, "R") || strings.HasPrefix(statusCode, "C") {
			if len(fields) >= 3 {
				path = fields[2]
			}
		}

		path = unquoteGitPath(strings.TrimSpace(path))
		if path == "" {
			continue
		}
		statusByPath[path] = mapNameStatusCode(statusCode)
	}
	return statusByPath
}

func parseCommitNumstat(output string) []models.CommitFileChange {
	files := make([]models.CommitFileChange, 0)
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSuffix(line, "\r")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		fields := strings.Split(line, "\t")
		if len(fields) != 3 {
			continue
		}

		path := unquoteGitPath(strings.TrimSpace(fields[2]))
		if path == "" {
			continue
		}

		additions, deletions := parseNumstatCount(fields[0]), parseNumstatCount(fields[1])
		files = append(files, models.CommitFileChange{
			Path:      path,
			Additions: additions,
			Deletions: deletions,
		})
	}
	return files
}

func parseNumstatCount(raw string) int {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "-" {
		return 0
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return value
}

func mapNameStatusCode(code string) string {
	switch {
	case code == "A":
		return "added"
	case code == "M":
		return "modified"
	case code == "D":
		return "deleted"
	case strings.HasPrefix(code, "R"):
		return "renamed"
	case strings.HasPrefix(code, "C"):
		return "copied"
	default:
		return "changed"
	}
}

func inferStatusFromCounts(additions, deletions int) string {
	switch {
	case additions == 0 && deletions > 0:
		return "deleted"
	case additions > 0 && deletions == 0:
		return "added"
	default:
		return "modified"
	}
}

func mergeCommitChanges(statusByPath map[string]string, numstatFiles []models.CommitFileChange) models.CommitChanges {
	files := make([]models.CommitFileChange, 0, len(numstatFiles))
	totalAdditions := 0
	totalDeletions := 0

	for _, file := range numstatFiles {
		status, ok := statusByPath[file.Path]
		if !ok {
			status = inferStatusFromCounts(file.Additions, file.Deletions)
		}
		file.Status = status
		files = append(files, file)
		totalAdditions += file.Additions
		totalDeletions += file.Deletions
	}

	for path, status := range statusByPath {
		found := false
		for _, file := range files {
			if file.Path == path {
				found = true
				break
			}
		}
		if found {
			continue
		}
		files = append(files, models.CommitFileChange{
			Path:   path,
			Status: status,
		})
	}

	return models.CommitChanges{
		FileCount: len(files),
		Additions: totalAdditions,
		Deletions: totalDeletions,
		Files:     files,
	}
}
