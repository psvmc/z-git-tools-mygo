package git

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestGetFileDiffStagedAndUnstaged(t *testing.T) {
	repoPath := initTestRepo(t)
	writeFile(t, filepath.Join(repoPath, "README.md"), "test\nchanged\n")

	unstaged, err := GetFileDiff(repoPath, "README.md", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(unstaged, "+changed") {
		t.Fatalf("unstaged diff should contain added line, got:\n%s", unstaged)
	}

	if _, err := Run(repoPath, "add", "README.md"); err != nil {
		t.Fatal(err)
	}

	staged, err := GetFileDiff(repoPath, "README.md", true, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(staged, "+changed") {
		t.Fatalf("staged diff should contain added line, got:\n%s", staged)
	}

	empty, err := GetFileDiff(repoPath, "README.md", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(empty) != "" {
		t.Fatalf("fully staged file should have empty worktree diff, got:\n%s", empty)
	}
}

func TestGetCommitFileDiff(t *testing.T) {
	repoPath := initTestRepo(t)
	writeFile(t, filepath.Join(repoPath, "README.md"), "test\ncommit-diff\n")
	if _, err := Run(repoPath, "add", "README.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(repoPath, "commit", "-m", "update"); err != nil {
		t.Fatal(err)
	}
	hash, err := Run(repoPath, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	hash = strings.TrimSpace(hash)

	diff, err := GetCommitFileDiff(repoPath, hash, "README.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(diff, "+commit-diff") {
		t.Fatalf("commit file diff should contain added line, got:\n%s", diff)
	}
}

func TestGetFileDiffUntracked(t *testing.T) {
	repoPath := initTestRepo(t)
	writeFile(t, filepath.Join(repoPath, "new.txt"), "hello\nworld\n")

	// untracked=false 走 ls-files 自动判断，untracked=true 直接走 --no-index。
	diff, err := GetFileDiff(repoPath, "new.txt", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(diff, "+hello") || !strings.Contains(diff, "+world") {
		t.Fatalf("untracked diff should show file content, got:\n%s", diff)
	}

	direct, err := GetFileDiff(repoPath, "new.txt", false, true)
	if err != nil {
		t.Fatal(err)
	}
	if direct != diff {
		t.Fatalf("direct untracked diff differs:\ngot:\n%s\nwant:\n%s", direct, diff)
	}
}

func TestNormalizeDiffPath(t *testing.T) {
	if got := normalizeDiffPath("  ./src/a.go  "); got != "src/a.go" {
		t.Fatalf("got %q", got)
	}
	if got := normalizeDiffPath("../secret"); got != "" {
		t.Fatalf("traversal should be rejected, got %q", got)
	}
	if got := normalizeDiffPath("foo/../bar"); got != "" {
		t.Fatalf("nested traversal should be rejected, got %q", got)
	}
	if got := normalizeDiffPath("foo..bar.txt"); got != "foo..bar.txt" {
		t.Fatalf("dots in filename should be allowed, got %q", got)
	}
	if got := normalizeDiffPath(""); got != "" {
		t.Fatalf("empty should stay empty, got %q", got)
	}
}
