package git

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/z-git-tools/mygo/internal/models"
)

// BranchStatus 是 status --porcelain=v2 --branch 随状态一起给出的分支信息。
// 一次 status 就能拿到当前分支与相对上游的领先/落后数量，不必再单独跑
// branch --show-current、rev-parse、rev-list。
type BranchStatus struct {
	Name     string
	Upstream string
	Ahead    int
	Behind   int
}

// BranchInfo 把分支信息转成界面使用的分支条目；拿不到分支名（detached HEAD）时返回 nil。
func (b BranchStatus) BranchInfo() *models.BranchInfo {
	if b.Name == "" {
		return nil
	}
	return &models.BranchInfo{
		Name:      b.Name,
		IsCurrent: true,
		Upstream:  b.Upstream,
		Ahead:     b.Ahead,
		Behind:    b.Behind,
	}
}

// RepoStatus 是一次 status 调用得到的仓库概况：仓库信息、文件列表与当前分支。
type RepoStatus struct {
	Repo   models.RepoInfo
	Status models.WorkingTreeStatus
	Branch BranchStatus
}

type statusResult struct {
	Status models.WorkingTreeStatus
	Branch BranchStatus
}

func emptyWorkingTreeStatus() models.WorkingTreeStatus {
	return models.WorkingTreeStatus{
		Staged:    []models.FileChange{},
		Unstaged:  []models.FileChange{},
		Untracked: []models.FileChange{},
		Conflicts: []models.FileChange{},
	}
}

// GetRepoStatus 用一次 git status 读出仓库概况。porcelain v2 的 --branch 头
// 顺带给出分支名与上游领先/落后数量，省掉旧实现里另外五个子进程。
func GetRepoStatus(repoPath string) (RepoStatus, error) {
	cleanPath, err := filepath.Abs(repoPath)
	if err != nil {
		return RepoStatus{}, err
	}
	if !IsGitRepo(cleanPath) {
		return RepoStatus{}, fmt.Errorf("所选目录不是 Git 仓库")
	}

	output, err := Run(cleanPath, "-c", "core.quotepath=false",
		"status", "--porcelain=v2", "--branch", "-z", "-uall")
	if err != nil {
		return RepoStatus{}, err
	}

	parsed := parseStatusV2(output)
	branch := parsed.Branch
	if branch.Name == "" {
		branch.Name = fallbackBranchName(cleanPath)
	}
	repo := models.RepoInfo{
		Path:                   cleanPath,
		Name:                   filepath.Base(cleanPath),
		CurrentBranch:          branch.Name,
		IsDirty:                HasWorktreeChanges(parsed.Status),
		IsMerging:              IsMergeInProgress(cleanPath),
		SuggestedCommitMessage: SuggestedCommitMessage(cleanPath),
	}
	return RepoStatus{Repo: repo, Status: parsed.Status, Branch: branch}, nil
}

func GetStatus(repoPath string) (models.WorkingTreeStatus, error) {
	snap, err := GetRepoStatus(repoPath)
	if err != nil {
		return models.WorkingTreeStatus{}, err
	}
	return snap.Status, nil
}

// HasWorktreeChanges 报告状态里是否有任何已暂存、未暂存、未跟踪或冲突的改动。
func HasWorktreeChanges(status models.WorkingTreeStatus) bool {
	return len(status.Staged)+len(status.Unstaged)+len(status.Untracked)+len(status.Conflicts) > 0
}

// fallbackBranchName 在 detached HEAD 等拿不到分支名时沿用旧逻辑：
// 先看仓库本地的 init.defaultBranch，再退回应用默认主分支。
func fallbackBranchName(repoPath string) string {
	if def := RunOptional(repoPath, "config", "--local", "--get", "init.defaultBranch"); def != "" {
		return def
	}
	return resolvedDefaultMainBranch()
}

// parseStatusV2 解析 status --porcelain=v2 --branch -z 的输出。
// 记录以 NUL 分隔：分支头 "# ..."、普通条目 "1 ..."、重命名 "2 ..."
// （其后紧跟一条记录是重命名前的原路径）、未合并 "u ..."、未跟踪 "? ..."、忽略 "! ..."。
func parseStatusV2(output string) statusResult {
	result := statusResult{Status: emptyWorkingTreeStatus()}
	if output == "" {
		return result
	}

	records := strings.Split(output, "\x00")
	for i := 0; i < len(records); i++ {
		record := records[i]
		if record == "" {
			continue
		}
		switch record[0] {
		case '#':
			applyStatusHeader(&result.Branch, record)
		case '1':
			applyOrdinaryStatus(&result.Status, record)
		case '2':
			applyRenamedStatus(&result.Status, record)
			i++ // 跳过紧接着的原路径记录，避免被当成下一条条目
		case 'u':
			applyUnmergedStatus(&result.Status, record)
		case '?':
			if path := record[2:]; path != "" {
				result.Status.Untracked = append(result.Status.Untracked,
					models.FileChange{Path: path, Status: "untracked"})
			}
		case '!':
			// 被忽略的文件不展示
		}
	}
	return result
}

// applyStatusHeader 解析 "# branch.oid <oid>" 等分支头。
func applyStatusHeader(branch *BranchStatus, record string) {
	key, value, ok := strings.Cut(strings.TrimPrefix(record, "# "), " ")
	if !ok {
		return
	}
	switch key {
	case "branch.head":
		if value == "(detached)" {
			branch.Name = ""
			return
		}
		branch.Name = value
	case "branch.upstream":
		branch.Upstream = value
	case "branch.ab":
		branch.Ahead, branch.Behind = parseTrackCounts(value)
	}
}

// parseTrackCounts 解析 "# branch.ab" 的 "+<ahead> -<behind>"。
func parseTrackCounts(value string) (ahead, behind int) {
	fields := strings.Fields(value)
	if len(fields) != 2 {
		return 0, 0
	}
	ahead, _ = strconv.Atoi(strings.TrimPrefix(fields[0], "+"))
	behind, _ = strconv.Atoi(strings.TrimPrefix(fields[1], "-"))
	if ahead < 0 {
		ahead = 0
	}
	if behind < 0 {
		behind = 0
	}
	return ahead, behind
}

// applyOrdinaryStatus 解析普通条目：1 <XY> <sub> <mH> <mI> <mW> <hH> <hI> <path>。
func applyOrdinaryStatus(result *models.WorkingTreeStatus, record string) {
	fields := strings.SplitN(record, " ", 9)
	if len(fields) != 9 {
		return
	}
	applyFileStatus(result, fields[1], fields[8])
}

// applyRenamedStatus 解析重命名/复制条目：
// 2 <XY> <sub> <mH> <mI> <mW> <hH> <hI> <X><score> <path>，路径为改名后的新路径。
func applyRenamedStatus(result *models.WorkingTreeStatus, record string) {
	fields := strings.SplitN(record, " ", 10)
	if len(fields) != 10 {
		return
	}
	applyFileStatus(result, fields[1], fields[9])
}

// applyUnmergedStatus 解析未合并（冲突）条目：
// u <XY> <sub> <m1> <m2> <m3> <mW> <h1> <h2> <h3> <path>。
func applyUnmergedStatus(result *models.WorkingTreeStatus, record string) {
	fields := strings.SplitN(record, " ", 11)
	if len(fields) != 11 || fields[10] == "" {
		return
	}
	result.Conflicts = append(result.Conflicts, models.FileChange{
		Path:   fields[10],
		Status: "conflict",
	})
}

// applyFileStatus 按 XY 两位状态码把文件归入已暂存 / 待暂存 / 冲突。
// v2 用 "." 表示该侧无改动；两侧都有改动时只在待暂存里出现并标记部分暂存。
func applyFileStatus(result *models.WorkingTreeStatus, xy, path string) {
	if len(xy) != 2 || path == "" {
		return
	}
	indexStatus, worktreeStatus := xy[0], xy[1]
	if indexStatus == 'U' || worktreeStatus == 'U' {
		result.Conflicts = append(result.Conflicts, models.FileChange{Path: path, Status: "conflict"})
		return
	}

	indexDirty := indexStatus != '.'
	worktreeDirty := worktreeStatus != '.'

	if indexDirty && !worktreeDirty {
		result.Staged = append(result.Staged, models.FileChange{
			Path:   path,
			Status: mapStatus(indexStatus),
			Staged: true,
		})
	}
	if worktreeDirty {
		result.Unstaged = append(result.Unstaged, models.FileChange{
			Path:            path,
			Status:          mapStatus(worktreeStatus),
			Staged:          false,
			PartiallyStaged: indexDirty,
		})
	}
}

func HasLocalChanges(repoPath string) (bool, error) {
	output, err := Run(repoPath, "-c", "core.quotepath=false", "status", "--porcelain=v1", "-uall")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(output) != "", nil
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
