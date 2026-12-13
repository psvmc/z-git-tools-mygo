package git

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/z-git-tools/mygo/internal/models"
)

func GetRepoSnapshot(repoPath string) (models.RepoInfo, models.WorkingTreeStatus, error) {
	cleanPath, err := filepath.Abs(repoPath)
	if err != nil {
		return models.RepoInfo{}, models.WorkingTreeStatus{}, err
	}
	if !IsGitRepo(cleanPath) {
		return models.RepoInfo{}, models.WorkingTreeStatus{}, fmt.Errorf("所选目录不是 Git 仓库")
	}

	output, err := Run(cleanPath, "-c", "core.quotepath=false", "status", "--porcelain=v1", "-uall")
	if err != nil {
		return models.RepoInfo{}, models.WorkingTreeStatus{}, err
	}

	repo := models.RepoInfo{
		Path:                   cleanPath,
		Name:                   filepath.Base(cleanPath),
		CurrentBranch:          currentBranch(cleanPath),
		IsDirty:                strings.TrimSpace(output) != "",
		UnpushedCount:          UnpushedCommitCount(cleanPath),
		IsMerging:              IsMergeInProgress(cleanPath),
		SuggestedCommitMessage: SuggestedCommitMessage(cleanPath),
	}
	return repo, parseStatusFromPorcelain(output), nil
}
