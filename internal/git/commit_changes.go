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

	// 单次 git show 同时输出 raw 与 numstat，-z 避免路径被转义或包含换行产生歧义。
	output, err := Run(
		repoPath,
		"-c", "core.quotepath=false",
		"show", "-M", "--pretty=format:", "--raw", "--numstat", "-z", hash,
	)
	if err != nil {
		return models.CommitChanges{}, err
	}

	return parseCommitShowChanges(output), nil
}

// parseCommitShowChanges 解析 git show --raw --numstat -z 的合并输出：
// 先是一段以 ':' 开头的 raw 记录（记录头与路径以 NUL 分隔，重命名/复制后跟旧、新两个路径），
// 随后是 numstat 记录（普通文件为 "add\tdel\tpath"，重命名会拆成
// "add\tdel\t" + 旧路径 + 新路径 三个 NUL 字段）。
func parseCommitShowChanges(output string) models.CommitChanges {
	statusByPath := make(map[string]string)
	files := make([]models.CommitFileChange, 0)
	tokens := strings.Split(output, "\x00")
	inRaw := true
	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		if token == "" {
			continue
		}
		if inRaw && strings.HasPrefix(token, ":") {
			fields := strings.Fields(token[1:])
			if len(fields) < 5 || fields[4] == "" {
				continue
			}
			code := fields[4]
			if code[0] == 'R' || code[0] == 'C' {
				if i+2 < len(tokens) {
					if path := tokens[i+2]; path != "" {
						statusByPath[path] = mapNameStatusCode(code[:1])
					}
					i += 2
				}
				continue
			}
			if i+1 < len(tokens) {
				if path := tokens[i+1]; path != "" {
					statusByPath[path] = mapNameStatusCode(code[:1])
				}
				i++
			}
			continue
		}
		inRaw = false
		parts := strings.SplitN(token, "\t", 3)
		if len(parts) != 3 {
			continue
		}
		path := parts[2]
		if path == "" {
			if i+2 >= len(tokens) {
				break
			}
			path = tokens[i+2]
			i += 2
		}
		if path == "" {
			continue
		}
		files = append(files, models.CommitFileChange{
			Path:      path,
			Additions: parseNumstatCount(parts[0]),
			Deletions: parseNumstatCount(parts[1]),
		})
	}
	return mergeCommitChanges(statusByPath, files)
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
	seen := make(map[string]struct{}, len(numstatFiles))

	for _, file := range numstatFiles {
		status, ok := statusByPath[file.Path]
		if !ok {
			status = inferStatusFromCounts(file.Additions, file.Deletions)
		}
		file.Status = status
		files = append(files, file)
		seen[file.Path] = struct{}{}
		totalAdditions += file.Additions
		totalDeletions += file.Deletions
	}

	for path, status := range statusByPath {
		if _, ok := seen[path]; ok {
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
