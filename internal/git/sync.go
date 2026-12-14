package git

import (
	"github.com/z-git-tools/mygo/internal/models"
)

func CanFastForwardCurrentBranch(
	repo models.RepoInfo,
	status models.WorkingTreeStatus,
	branch *models.BranchInfo,
) bool {
	if repo.IsMerging {
		return false
	}
	if branch == nil || branch.IsRemote || branch.Upstream == "" {
		return false
	}
	if branch.Behind <= 0 {
		return false
	}
	if branch.Ahead > 0 {
		return false
	}
	if repo.IsDirty {
		return false
	}
	if len(status.Staged) > 0 || len(status.Unstaged) > 0 || len(status.Untracked) > 0 || len(status.Conflicts) > 0 {
		return false
	}
	return true
}

func currentLocalBranch(branches []models.BranchInfo) *models.BranchInfo {
	for i := range branches {
		b := &branches[i]
		if b.IsCurrent && !b.IsRemote {
			return b
		}
	}
	return nil
}

// FastForwardIfBehind 在已有快照的基础上判断是否能快进，能则执行并返回 true。
// 判断用的仓库信息、状态与分支都由调用方从同一次刷新里传入，避免这里重复读取。
func FastForwardIfBehind(
	repoPath string,
	repo models.RepoInfo,
	status models.WorkingTreeStatus,
	branches []models.BranchInfo,
) (bool, error) {
	current := currentLocalBranch(branches)
	if !CanFastForwardCurrentBranch(repo, status, current) {
		return false, nil
	}
	if _, err := Run(repoPath, "merge", "--ff-only", current.Upstream); err != nil {
		return false, err
	}
	return true, nil
}
