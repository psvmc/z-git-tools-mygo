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

// FastForwardCurrentBranchIfBehind fast-forwards the current branch when it only lags upstream.
func FastForwardCurrentBranchIfBehind(repoPath string) error {
	if IsMergeInProgress(repoPath) {
		return nil
	}

	currentBranch := RunOptional(repoPath, "rev-parse", "--abbrev-ref", "HEAD")
	if currentBranch == "" || currentBranch == "HEAD" {
		return nil
	}

	repo, status, err := GetRepoSnapshot(repoPath)
	if err != nil {
		return err
	}

	branches, err := GetBranches(repoPath)
	if err != nil {
		return err
	}

	current := currentLocalBranch(branches)
	if !CanFastForwardCurrentBranch(repo, status, current) {
		return nil
	}

	_, err = Run(repoPath, "merge", "--ff-only", current.Upstream)
	return err
}
