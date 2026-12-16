package git

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestIsGitRepoSupportsDirectoryAndWorktreeFile(t *testing.T) {
	root := t.TempDir()
	if IsGitRepo(root) {
		t.Fatal("plain directory without .git should not be a repo")
	}

	normal := filepath.Join(root, "normal")
	if err := os.MkdirAll(filepath.Join(normal, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !IsGitRepo(normal) {
		t.Fatal("directory with .git directory should be a repo")
	}

	worktree := filepath.Join(root, "worktree")
	if err := os.MkdirAll(worktree, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worktree, ".git"), []byte("gitdir: ../.git/worktrees/wt\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !IsGitRepo(worktree) {
		t.Fatal("worktree with .git file should be treated as a repo")
	}
}

func TestAppDefaultMainBranch(t *testing.T) {
	defer SetAppDefaultMainBranch(DefaultBranch)

	SetAppDefaultMainBranch("trunk")
	if got := resolvedDefaultMainBranch(); got != "trunk" {
		t.Fatalf("resolvedDefaultMainBranch() = %q, want trunk", got)
	}
	SetAppDefaultMainBranch("   ")
	if got := resolvedDefaultMainBranch(); got != DefaultBranch {
		t.Fatalf("resolvedDefaultMainBranch() after blank = %q, want %s", got, DefaultBranch)
	}
}

func TestAppDefaultMainBranchConcurrentAccess(t *testing.T) {
	defer SetAppDefaultMainBranch(DefaultBranch)
	var wg sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		worker := worker
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				if worker%2 == 0 {
					SetAppDefaultMainBranch("main")
				} else if got := resolvedDefaultMainBranch(); got == "" {
					panic("resolvedDefaultMainBranch returned empty")
				}
			}
		}()
	}
	wg.Wait()
}
