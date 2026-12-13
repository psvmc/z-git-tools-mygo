package git

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/z-git-tools/mygo/internal/models"
)

// DefaultBranch is used when initializing repos and when HEAD cannot be resolved.
const DefaultBranch = "main"

func OpenRepo(path string) (models.RepoInfo, error) {
	cleanPath, err := filepath.Abs(path)
	if err != nil {
		return models.RepoInfo{}, err
	}
	if !IsGitRepo(cleanPath) {
		return models.RepoInfo{}, fmt.Errorf("所选目录不是 Git 仓库")
	}
	return buildRepoInfo(cleanPath)
}

func currentBranch(path string) string {
	if branch := RunOptional(path, "branch", "--show-current"); branch != "" {
		return branch
	}
	if branch := RunOptional(path, "rev-parse", "--abbrev-ref", "HEAD"); branch != "" && branch != "HEAD" {
		return branch
	}
	if def := RunOptional(path, "config", "--local", "--get", "init.defaultBranch"); def != "" {
		return def
	}
	return resolvedDefaultMainBranch()
}

func buildRepoInfo(path string) (models.RepoInfo, error) {
	repo, _, err := GetRepoSnapshot(path)
	return repo, err
}

func InitRepo(path string) (models.RepoInfo, error) {
	cleanPath, err := filepath.Abs(path)
	if err != nil {
		return models.RepoInfo{}, err
	}
	if !IsGitRepo(cleanPath) {
		if _, err := Run(cleanPath, "init", "-b", resolvedDefaultMainBranch()); err != nil {
			return models.RepoInfo{}, err
		}
	}
	return buildRepoInfo(cleanPath)
}

func Clone(url, targetPath string) (models.RepoInfo, error) {
	cleanPath, err := filepath.Abs(targetPath)
	if err != nil {
		return models.RepoInfo{}, err
	}

	parent := filepath.Dir(cleanPath)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return models.RepoInfo{}, err
	}

	if _, err := Run(parent, "clone", url, filepath.Base(cleanPath)); err != nil {
		return models.RepoInfo{}, err
	}
	return buildRepoInfo(cleanPath)
}
