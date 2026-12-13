package git

import (
	"strconv"
	"strings"

	"github.com/z-git-tools/mygo/internal/models"
)

func parseStatusFromPorcelain(output string) models.WorkingTreeStatus {
	result := models.WorkingTreeStatus{
		Staged:    []models.FileChange{},
		Unstaged:  []models.FileChange{},
		Untracked: []models.FileChange{},
		Conflicts: []models.FileChange{},
	}

	if output == "" {
		return result
	}

	for _, rawLine := range strings.Split(output, "\n") {
		line := strings.TrimSuffix(rawLine, "\r")
		if isPorcelainV2Line(line) {
			continue
		}
		applyPorcelainLine(&result, line)
	}

	return result
}

func GetStatus(repoPath string) (models.WorkingTreeStatus, error) {
	output, err := Run(repoPath, "-c", "core.quotepath=false", "status", "--porcelain=v1", "-uall")
	if err != nil {
		return models.WorkingTreeStatus{}, err
	}
	return parseStatusFromPorcelain(output), nil
}

func HasLocalChanges(repoPath string) (bool, error) {
	output, err := Run(repoPath, "-c", "core.quotepath=false", "status", "--porcelain=v1", "-uall")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(output) != "", nil
}

func isPorcelainV2Line(line string) bool {
	if len(line) < 2 {
		return false
	}
	switch line[0] {
	case '1', '2', '!':
		return line[1] == ' '
	case 'u':
		return len(line) >= 3 && line[1] != ' ' && line[2] == ' '
	case '#':
		return true
	}
	return false
}

func applyPorcelainLine(result *models.WorkingTreeStatus, line string) {
	if len(line) < 3 {
		return
	}

	indexStatus := line[0]
	worktreeStatus := line[1]
	path := parsePorcelainPath(line)
	if path == "" {
		return
	}

	if indexStatus == '?' && worktreeStatus == '?' {
		result.Untracked = append(result.Untracked, models.FileChange{
			Path:   path,
			Status: "untracked",
			Staged: false,
		})
		return
	}

	if isUnmerged(indexStatus, worktreeStatus) {
		result.Conflicts = append(result.Conflicts, models.FileChange{
			Path:   path,
			Status: "conflict",
			Staged: false,
		})
		return
	}

	indexDirty := indexStatus != ' ' && indexStatus != '?'
	worktreeDirty := worktreeStatus != ' ' && worktreeStatus != '?'

	// 已暂存：索引相对 HEAD 有变更，且工作区没有额外未暂存修改
	if indexDirty && !worktreeDirty {
		result.Staged = append(result.Staged, models.FileChange{
			Path:   path,
			Status: mapStatus(indexStatus),
			Staged: true,
		})
	}

	// 待暂存：工作区相对索引有变更（含暂存后又修改的部分暂存场景）
	if worktreeDirty {
		result.Unstaged = append(result.Unstaged, models.FileChange{
			Path:            path,
			Status:          mapStatus(worktreeStatus),
			Staged:          false,
			PartiallyStaged: indexDirty,
		})
	}
}

func HasStagedChanges(status models.WorkingTreeStatus) bool {
	return StagedChangeCount(status) > 0
}

func StagedChangeCount(status models.WorkingTreeStatus) int {
	count := len(status.Staged)
	for _, file := range status.Unstaged {
		if file.PartiallyStaged {
			count++
		}
	}
	return count
}

// parsePorcelainPath extracts the file path from a git status --porcelain v1 line.
// Standard format is XY SP PATH, where SP is a single space separator.
func parsePorcelainPath(line string) string {
	if len(line) < 3 {
		return ""
	}
	path := ""
	if len(line) >= 4 && line[2] == ' ' {
		path = line[3:]
	} else {
		path = strings.TrimSpace(line[2:])
	}
	if idx := strings.Index(path, " -> "); idx >= 0 {
		path = strings.TrimSpace(path[idx+4:])
	}
	return unquoteGitPath(path)
}

// unquoteGitPath 解码 Git quotepath 引号路径（含八进制中文转义）。
func unquoteGitPath(path string) string {
	if len(path) < 2 || path[0] != '"' {
		return path
	}
	unquoted, err := strconv.Unquote(path)
	if err != nil {
		return strings.Trim(path, `"`)
	}
	return unquoted
}

func isUnmerged(indexStatus, worktreeStatus byte) bool {
	if indexStatus == 'U' || worktreeStatus == 'U' {
		return true
	}
	if indexStatus == 'A' && worktreeStatus == 'A' {
		return true
	}
	return indexStatus == 'D' && worktreeStatus == 'D'
}

func mapStatus(code byte) string {
	switch code {
	case 'M':
		return "modified"
	case 'A':
		return "added"
	case 'D':
		return "deleted"
	case 'R':
		return "renamed"
	case 'C':
		return "copied"
	case 'U':
		return "conflict"
	default:
		return "changed"
	}
}
