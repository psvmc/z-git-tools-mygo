package git

import (
	"github.com/z-git-tools/mygo/internal/models"
)

// GetRepoSnapshot 返回仓库信息与工作区状态；即 GetRepoStatus 的拆分形式，
// 供只需要这两项的调用方使用。
func GetRepoSnapshot(repoPath string) (models.RepoInfo, models.WorkingTreeStatus, error) {
	snap, err := GetRepoStatus(repoPath)
	if err != nil {
		return models.RepoInfo{}, models.WorkingTreeStatus{}, err
	}
	return snap.Repo, snap.Status, nil
}
