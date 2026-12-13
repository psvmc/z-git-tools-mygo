package git

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSuggestedCommitMessageSkipsComments(t *testing.T) {
	dir := t.TempDir()
	gitDir := filepath.Join(dir, ".git")
	if err := os.MkdirAll(gitDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gitDir, "MERGE_HEAD"), []byte("abc\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	msg := "Merge branch 'feature'\n\n# Conflicts:\n#\tfile.txt\n"
	if err := os.WriteFile(filepath.Join(gitDir, "MERGE_MSG"), []byte(msg), 0o644); err != nil {
		t.Fatal(err)
	}

	got := SuggestedCommitMessage(dir)
	want := "Merge branch 'feature'"
	if got != want {
		t.Fatalf("SuggestedCommitMessage() = %q, want %q", got, want)
	}
}

func TestSuggestedCommitMessageWhenNotMerging(t *testing.T) {
	dir := t.TempDir()
	if got := SuggestedCommitMessage(dir); got != "" {
		t.Fatalf("SuggestedCommitMessage() = %q, want empty", got)
	}
}
