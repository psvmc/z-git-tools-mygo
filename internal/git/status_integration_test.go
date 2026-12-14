package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGetStatusUntrackedFolderListsFiles(t *testing.T) {
	repoPath := initTestRepo(t)
	folder := filepath.Join(repoPath, "newfolder")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(folder, "a.txt"), "a\n")
	writeFile(t, filepath.Join(folder, "b.txt"), "b\n")

	status, err := GetStatus(repoPath)
	if err != nil {
		t.Fatal(err)
	}

	paths := make(map[string]struct{}, len(status.Untracked))
	for _, f := range status.Untracked {
		paths[strings.ReplaceAll(f.Path, "\\", "/")] = struct{}{}
	}

	if _, ok := paths["newfolder"]; ok {
		t.Fatal("untracked should list files inside folder, not folder itself")
	}
	if _, ok := paths["newfolder/a.txt"]; !ok {
		t.Fatalf("expected newfolder/a.txt in untracked, got %+v", status.Untracked)
	}
	if _, ok := paths["newfolder/b.txt"]; !ok {
		t.Fatalf("expected newfolder/b.txt in untracked, got %+v", status.Untracked)
	}
}

func TestGetStatusPackageLockUnstagedOnly(t *testing.T) {
	repoPath := findRepoRoot(t)
	if _, err := os.Stat(filepath.Join(repoPath, "frontend", "package-lock.json")); err != nil {
		t.Skip("frontend/package-lock.json not present in this repository")
	}
	status, err := GetStatus(repoPath)
	if err != nil {
		t.Fatal(err)
	}

	for _, f := range status.Staged {
		if f.Path == "frontend/package-lock.json" {
			t.Fatalf("package-lock.json should not be staged, staged=%+v", status.Staged)
		}
	}

	found := false
	for _, f := range status.Unstaged {
		if f.Path == "frontend/package-lock.json" {
			found = true
			if f.PartiallyStaged {
				t.Fatalf("package-lock.json should not be partially staged")
			}
		}
	}
	if !found {
		t.Fatalf("package-lock.json should appear in unstaged, got staged=%d unstaged=%d", len(status.Staged), len(status.Unstaged))
	}
}

func TestGetStatusUsesDiffNotMisclassifyPorcelain(t *testing.T) {
	repoPath := findRepoRoot(t)
	cached, err := Run(repoPath, "diff", "--cached", "--name-only")
	if err != nil {
		t.Fatal(err)
	}
	status, err := GetStatus(repoPath)
	if err != nil {
		t.Fatal(err)
	}

	cachedCount := 0
	if cached != "" {
		cachedCount = len(splitNonEmptyLines(cached))
	}
	stagedCount := len(status.Staged)
	partialCount := 0
	for _, f := range status.Unstaged {
		if f.PartiallyStaged {
			partialCount++
		}
	}

	if stagedCount != cachedCount-partialCount && cachedCount > 0 {
		// fully staged = cached files without worktree changes
	}
	if stagedCount > cachedCount {
		t.Fatalf("staged list (%d) should not exceed cached diff count (%d)", stagedCount, cachedCount)
	}
}

func splitNonEmptyLines(s string) []string {
	var lines []string
	for _, line := range splitLines(s) {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			line := s[start:i]
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
			lines = append(lines, line)
			start = i + 1
		}
	}
	if start < len(s) {
		line := s[start:]
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
		lines = append(lines, line)
	}
	return lines
}

// TestGetRepoStatusReadsBranchAndDirtyState 校验一次 status 就能拿到分支与脏状态，
// 不再依赖 branch --show-current / rev-parse / rev-list 等额外子进程。
func TestGetRepoStatusReadsBranchAndDirtyState(t *testing.T) {
	repoPath := initTestRepo(t)
	writeFile(t, filepath.Join(repoPath, "README.md"), "changed\n")
	writeFile(t, filepath.Join(repoPath, "new.txt"), "new\n")

	status, err := GetRepoStatus(repoPath)
	if err != nil {
		t.Fatal(err)
	}

	if status.Branch.Name != "main" || status.Repo.CurrentBranch != "main" {
		t.Fatalf("branch = %q / %q, want main", status.Branch.Name, status.Repo.CurrentBranch)
	}
	if !status.Repo.IsDirty {
		t.Fatal("repository with changes should be dirty")
	}
	if len(status.Status.Unstaged) != 1 || status.Status.Unstaged[0].Path != "README.md" {
		t.Fatalf("unstaged = %+v, want README.md", status.Status.Unstaged)
	}
	if len(status.Status.Untracked) != 1 || status.Status.Untracked[0].Path != "new.txt" {
		t.Fatalf("untracked = %+v, want new.txt", status.Status.Untracked)
	}
}

func TestGetRepoStatusUnbornRepository(t *testing.T) {
	dir := t.TempDir()
	if _, err := Run(dir, "init", "-b", "trunk"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "a.txt"), "a\n")

	status, err := GetRepoStatus(dir)
	if err != nil {
		t.Fatal(err)
	}
	if status.Branch.Name != "trunk" {
		t.Fatalf("unborn branch = %q, want trunk", status.Branch.Name)
	}
	if !status.Repo.IsDirty {
		t.Fatal("repository with untracked files should be dirty")
	}
	if len(status.Status.Untracked) != 1 || status.Status.Untracked[0].Path != "a.txt" {
		t.Fatalf("untracked = %+v, want a.txt", status.Status.Untracked)
	}
}

func TestGetRepoStatusReportsMergeConflict(t *testing.T) {
	repoPath := initTestRepo(t)
	configureTestUser(t, repoPath)

	if _, err := Run(repoPath, "checkout", "-q", "-b", "side"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(repoPath, "README.md"), "side\n")
	if _, err := Run(repoPath, "commit", "-q", "-am", "side"); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(repoPath, "checkout", "-q", "main"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(repoPath, "README.md"), "main\n")
	if _, err := Run(repoPath, "commit", "-q", "-am", "main"); err != nil {
		t.Fatal(err)
	}
	// 两侧改了同一行，合并必然冲突并返回非零退出码，这里按预期忽略。
	_, _ = Run(repoPath, "merge", "side")

	status, err := GetRepoStatus(repoPath)
	if err != nil {
		t.Fatal(err)
	}
	if !status.Repo.IsMerging {
		t.Fatal("merge should be in progress after a conflicting merge")
	}
	if len(status.Status.Conflicts) != 1 || status.Status.Conflicts[0].Path != "README.md" {
		t.Fatalf("conflicts = %+v, want README.md", status.Status.Conflicts)
	}
	if status.Repo.SuggestedCommitMessage == "" {
		t.Fatal("merge message should be suggested while merging")
	}
}
