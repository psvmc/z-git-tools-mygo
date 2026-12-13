package git

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/z-git-tools/mygo/internal/models"
)

const zeroObjectID = "0000000000000000000000000000000000000000"

// GetLargeStagedFiles 返回本次提交中、内容大小不小于 minBytes 的文件。
//
// 大小取自暂存区（index）里的 blob，也就是真正会写入仓库的内容，
// 因此部分暂存（add 后又改过工作区）的文件也准确，且不需要 stat 工作区文件。
// 删除、仅权限变化、子模块都会被跳过。
func GetLargeStagedFiles(repoPath string, minBytes int64) ([]models.StagedFileSize, error) {
	if minBytes < 0 {
		minBytes = 0
	}

	output, err := Run(repoPath, "-c", "core.quotepath=false",
		"diff", "--cached", "--raw", "-z", "--no-renames", "--no-ext-diff", "--abbrev=40")
	if err != nil {
		return nil, err
	}

	type stagedBlob struct {
		path string
		sha  string
	}

	blobs := make([]stagedBlob, 0, 16)
	tokens := strings.Split(output, "\x00")
	for i := 0; i < len(tokens); i++ {
		header := tokens[i]
		if !strings.HasPrefix(header, ":") {
			continue
		}
		if i+1 >= len(tokens) {
			break
		}
		// 记录格式：:<oldmode> <newmode> <oldsha> <newsha> <status>\0<path>\0
		fields := strings.Fields(header[1:])
		if len(fields) < 4 {
			continue
		}
		newMode, oldSha, newSha := fields[1], fields[2], fields[3]
		path := tokens[i+1]
		i++

		if newSha == zeroObjectID {
			continue // 删除的文件没有可提交内容
		}
		if newMode == "160000" {
			continue // 子模块 gitlink，不是普通文件
		}
		if oldSha == newSha {
			continue // 仅权限变化，内容未变
		}
		blobs = append(blobs, stagedBlob{path: path, sha: newSha})
	}

	if len(blobs) == 0 {
		return []models.StagedFileSize{}, nil
	}

	var input strings.Builder
	for _, blob := range blobs {
		input.WriteString(blob.sha)
		input.WriteByte('\n')
	}

	sizes, err := RunWithInput(repoPath, input.String(),
		"cat-file", "--batch-check=%(objectname) %(objecttype) %(objectsize)")
	if err != nil {
		return nil, err
	}

	lines := strings.Split(sizes, "\n")
	result := make([]models.StagedFileSize, 0, len(blobs))
	for index, blob := range blobs {
		if index >= len(lines) {
			break
		}
		fields := strings.Fields(lines[index])
		// 输出示例：<sha> blob <size>；对象缺失时为 "<sha> missing"
		if len(fields) < 3 || fields[1] != "blob" {
			continue
		}
		size, err := strconv.ParseInt(fields[2], 10, 64)
		if err != nil || size < minBytes {
			continue
		}
		result = append(result, models.StagedFileSize{Path: blob.path, Size: size})
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Size == result[j].Size {
			return result[i].Path < result[j].Path
		}
		return result[i].Size > result[j].Size
	})

	return result, nil
}

// GetLargeWorktreeFiles 返回工作区中即将被暂存、且大小不小于 minBytes 的文件。
//
// 用于「全部暂存」前的提醒：只对传入的仓库相对路径做 Lstat，不做全仓库扫描。
// 已删除、目录、符号链接等非普通文件会被跳过。
func GetLargeWorktreeFiles(repoPath string, paths []string, minBytes int64) ([]models.StagedFileSize, error) {
	absPath, err := absRepoPath(repoPath)
	if err != nil {
		return nil, err
	}
	if minBytes < 0 {
		minBytes = 0
	}

	seen := make(map[string]struct{}, len(paths))
	result := make([]models.StagedFileSize, 0, len(paths))
	for _, relPath := range paths {
		relPath = strings.TrimSpace(relPath)
		if relPath == "" {
			continue
		}

		clean := filepath.Clean(filepath.FromSlash(relPath))
		if clean == "." || clean == ".." || filepath.IsAbs(clean) ||
			strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
			continue
		}
		if _, ok := seen[clean]; ok {
			continue
		}
		seen[clean] = struct{}{}

		info, err := os.Lstat(filepath.Join(absPath, clean))
		if err != nil || !info.Mode().IsRegular() || info.Size() < minBytes {
			continue
		}
		result = append(result, models.StagedFileSize{Path: relPath, Size: info.Size()})
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Size == result[j].Size {
			return result[i].Path < result[j].Path
		}
		return result[i].Size > result[j].Size
	})

	return result, nil
}
