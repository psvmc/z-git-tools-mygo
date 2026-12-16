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

func TestMergeStateSupportsWorktreeGitFile(t *testing.T) {
	root := t.TempDir()
	// 模拟 worktree：主仓库 .git 目录在别处，worktree 目录里的 .git 是指针文件。
	realGitDir := filepath.Join(root, "main", ".git", "worktrees", "wt")
	if err := os.MkdirAll(realGitDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(realGitDir, "MERGE_HEAD"), []byte("abc\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(realGitDir, "MERGE_MSG"), []byte("Merge branch 'wt-feature'\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	worktree := filepath.Join(root, "wt")
	if err := os.MkdirAll(worktree, 0o755); err != nil {
		t.Fatal(err)
	}
	// 同时验证相对 gitdir 路径（相对于 .git 文件所在目录）。
	rel, err := filepath.Rel(worktree, realGitDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worktree, ".git"), []byte("gitdir: "+rel+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if !IsMergeInProgress(worktree) {
		t.Fatal("IsMergeInProgress() = false for worktree, want true")
	}
	if got := SuggestedCommitMessage(worktree); got != "Merge branch 'wt-feature'" {
		t.Fatalf("SuggestedCommitMessage() = %q, want merge message", got)
	}
}
