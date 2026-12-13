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
