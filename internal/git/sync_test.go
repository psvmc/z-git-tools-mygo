package git

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/z-git-tools/mygo/internal/models"
)

func TestCanFastForwardCurrentBranch(t *testing.T) {
	baseRepo := models.RepoInfo{IsMerging: false, IsDirty: false}
	baseStatus := models.WorkingTreeStatus{}
	baseBranch := models.BranchInfo{
		Name:      "main",
		IsCurrent: true,
		Upstream:  "origin/main",
		Behind:    2,
		Ahead:     0,
	}

	tests := []struct {
		name   string
		repo   models.RepoInfo
		status models.WorkingTreeStatus
		branch *models.BranchInfo
		want   bool
	}{
		{
			name:   "behind only",
			repo:   baseRepo,
			status: baseStatus,
			branch: &baseBranch,
			want:   true,
		},
		{
			name:   "diverged",
			repo:   baseRepo,
			status: baseStatus,
			branch: func() *models.BranchInfo {
				b := baseBranch
				b.Ahead = 1
				return &b
			}(),
			want: false,
		},
		{
			name:   "up to date",
			repo:   baseRepo,
			status: baseStatus,
			branch: func() *models.BranchInfo {
				b := baseBranch
				b.Behind = 0
				return &b
			}(),
			want: false,
		},
		{
			name: "dirty working tree",
			repo: models.RepoInfo{IsDirty: true},
			status: models.WorkingTreeStatus{
				Unstaged: []models.FileChange{{Path: "a.txt"}},
			},
			branch: &baseBranch,
			want:   false,
		},
		{
			name:   "merging",
			repo:   models.RepoInfo{IsMerging: true},
			status: baseStatus,
			branch: &baseBranch,
			want:   false,
		},
		{
			name:   "no upstream",
			repo:   baseRepo,
			status: baseStatus,
			branch: &models.BranchInfo{Behind: 2},
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CanFastForwardCurrentBranch(tt.repo, tt.status, tt.branch)
			if got != tt.want {
				t.Fatalf("CanFastForwardCurrentBranch() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFastForwardIfBehind(t *testing.T) {
	root := t.TempDir()
	bare := filepath.Join(root, "origin.git")
	local := filepath.Join(root, "local")
	remoteWork := filepath.Join(root, "remote-work")

	if err := os.MkdirAll(bare, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(bare, "init", "--bare", "-b", "main"); err != nil {
		t.Fatalf("init bare: %v", err)
	}

	if _, err := Run(root, "clone", bare, local); err != nil {
		t.Fatalf("clone local: %v", err)
	}
	configureTestUser(t, local)
	writeFile(t, filepath.Join(local, "README.md"), "local\n")
	if _, err := Run(local, "add", "README.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(local, "commit", "-m", "init"); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(local, "push", "-u", "origin", "main"); err != nil {
		t.Fatal(err)
	}

	if _, err := Run(root, "clone", bare, remoteWork); err != nil {
		t.Fatalf("clone remote work: %v", err)
	}
	configureTestUser(t, remoteWork)
	writeFile(t, filepath.Join(remoteWork, "remote.txt"), "remote\n")
	if _, err := Run(remoteWork, "add", "remote.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(remoteWork, "commit", "-m", "remote commit"); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(remoteWork, "push", "origin", "main"); err != nil {
		t.Fatal(err)
	}

	if _, err := Run(local, "fetch", "origin"); err != nil {
		t.Fatal(err)
	}

	branches, err := GetBranches(local)
	if err != nil {
		t.Fatal(err)
	}
	current := currentLocalBranch(branches)
	if current == nil || current.Behind != 1 || current.Ahead != 0 {
		t.Fatalf("expected current branch behind 1 ahead 0, got %+v", current)
	}

	repo, status, err := GetRepoSnapshot(local)
	if err != nil {
		t.Fatal(err)
	}
	advanced, err := FastForwardIfBehind(local, repo, status, branches)
	if err != nil {
		t.Fatalf("FastForwardIfBehind: %v", err)
	}
	if !advanced {
		t.Fatal("expected fast-forward to run when only behind upstream")
	}

	localHead, err := Run(local, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	remoteHead, err := Run(local, "rev-parse", "origin/main")
	if err != nil {
		t.Fatal(err)
	}
	if localHead != remoteHead {
		t.Fatalf("local HEAD %q != origin/main %q", localHead, remoteHead)
	}
}

func configureTestUser(t *testing.T, repoPath string) {
	t.Helper()
	if _, err := Run(repoPath, "config", "user.name", "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(repoPath, "config", "user.email", "test@example.com"); err != nil {
		t.Fatal(err)
	}
}
