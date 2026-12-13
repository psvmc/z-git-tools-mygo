package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunErrorIncludesGitMessage(t *testing.T) {
	repoPath := initTestRepo(t)

	_, err := Run(repoPath, "commit", "-m", "test empty commit should fail")
	if err == nil {
		t.Fatal("expected commit error")
	}
	if err.Error() == "exit status 1" {
		t.Fatal("error message should include git output, got only exit status")
	}
	if !strings.Contains(err.Error(), "nothing to commit") {
		t.Fatalf("expected git commit hint, got: %q", err.Error())
	}
}

func TestCommitRequiresStagedChanges(t *testing.T) {
	repoPath := initTestRepo(t)

	err := Commit(repoPath, "should fail without staged files")
	if err == nil {
		t.Fatal("expected commit validation error")
	}
	if !strings.Contains(err.Error(), "没有已暂存的更改") {
		t.Fatalf("unexpected error: %q", err.Error())
	}
}

func TestRunPushInvalidRemoteError(t *testing.T) {
	repoPath := initTestRepo(t)

	_, err := Run(repoPath, "push", "nonexistent-remote-abc", "main")
	if err == nil {
		t.Fatal("expected push error")
	}
	if !strings.Contains(err.Error(), "nonexistent-remote-abc") {
		t.Fatalf("unexpected push error: %q", err.Error())
	}
}

func initTestRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if _, err := Run(dir, "init", "-b", "main"); err != nil {
		t.Fatalf("git init: %v", err)
	}
	writeFile(t, filepath.Join(dir, "README.md"), "test\n")
	if _, err := Run(dir, "add", "README.md"); err != nil {
		t.Fatalf("git add: %v", err)
	}
	if _, err := Run(dir, "commit", "-m", "init"); err != nil {
		t.Fatalf("git commit: %v", err)
	}
	return dir
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func findRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if IsGitRepo(dir) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Skip("git repo root not found")
		}
		dir = parent
	}
}
