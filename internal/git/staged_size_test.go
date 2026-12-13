package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testLargeFileSize = 1500 * 1024

func TestGetLargeStagedFilesFiltersBySize(t *testing.T) {
	repoPath := initTestRepo(t)

	writeFile(t, filepath.Join(repoPath, "big.bin"), strings.Repeat("a", testLargeFileSize))
	writeFile(t, filepath.Join(repoPath, "small.txt"), "small")
	if _, err := Run(repoPath, "add", "big.bin", "small.txt"); err != nil {
		t.Fatalf("git add: %v", err)
	}

	files, err := GetLargeStagedFiles(repoPath, 1024*1024)
	if err != nil {
		t.Fatalf("GetLargeStagedFiles: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 large file, got %+v", files)
	}
	if files[0].Path != "big.bin" || files[0].Size != testLargeFileSize {
		t.Fatalf("unexpected result: %+v", files)
	}

	higher, err := GetLargeStagedFiles(repoPath, 2*1024*1024)
	if err != nil {
		t.Fatalf("GetLargeStagedFiles: %v", err)
	}
	if len(higher) != 0 {
		t.Fatalf("expected no file above 2MB, got %+v", higher)
	}
}

// 部分暂存：暂存后又修改工作区，提交内容仍以索引为准。
func TestGetLargeStagedFilesUsesIndexContent(t *testing.T) {
	repoPath := initTestRepo(t)

	writeFile(t, filepath.Join(repoPath, "partial.bin"), strings.Repeat("a", testLargeFileSize))
	if _, err := Run(repoPath, "add", "partial.bin"); err != nil {
		t.Fatalf("git add: %v", err)
	}
	writeFile(t, filepath.Join(repoPath, "partial.bin"), "small")

	files, err := GetLargeStagedFiles(repoPath, 1024*1024)
	if err != nil {
		t.Fatalf("GetLargeStagedFiles: %v", err)
	}
	if len(files) != 1 || files[0].Path != "partial.bin" || files[0].Size != testLargeFileSize {
		t.Fatalf("expected staged index size, got %+v", files)
	}
}

func TestGetLargeStagedFilesSkipsDeletion(t *testing.T) {
	repoPath := initTestRepo(t)

	writeFile(t, filepath.Join(repoPath, "gone.bin"), strings.Repeat("a", testLargeFileSize))
	if _, err := Run(repoPath, "add", "gone.bin"); err != nil {
		t.Fatalf("git add: %v", err)
	}
	if _, err := Run(repoPath, "commit", "-m", "add big file"); err != nil {
		t.Fatalf("git commit: %v", err)
	}
	if err := os.Remove(filepath.Join(repoPath, "gone.bin")); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if _, err := Run(repoPath, "add", "-A"); err != nil {
		t.Fatalf("git add -A: %v", err)
	}

	files, err := GetLargeStagedFiles(repoPath, 1024*1024)
	if err != nil {
		t.Fatalf("GetLargeStagedFiles: %v", err)
	}
	if len(files) != 0 {
		t.Fatalf("deleted file should be skipped, got %+v", files)
	}
}

// 尚无提交（unborn HEAD）时也能对比索引。
func TestGetLargeStagedFilesWithoutCommit(t *testing.T) {
	repoPath := t.TempDir()
	if _, err := Run(repoPath, "init", "-b", "main"); err != nil {
		t.Fatalf("git init: %v", err)
	}
	writeFile(t, filepath.Join(repoPath, "first.bin"), strings.Repeat("a", testLargeFileSize))
	if _, err := Run(repoPath, "add", "first.bin"); err != nil {
		t.Fatalf("git add: %v", err)
	}

	files, err := GetLargeStagedFiles(repoPath, 1024*1024)
	if err != nil {
		t.Fatalf("GetLargeStagedFiles: %v", err)
	}
	if len(files) != 1 || files[0].Path != "first.bin" {
		t.Fatalf("unexpected result: %+v", files)
	}
}

func TestGetLargeWorktreeFiles(t *testing.T) {
	repoPath := initTestRepo(t)

	writeFile(t, filepath.Join(repoPath, "big.bin"), strings.Repeat("a", testLargeFileSize))
	writeFile(t, filepath.Join(repoPath, "small.txt"), "small")
	if err := os.MkdirAll(filepath.Join(repoPath, "folder"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	files, err := GetLargeWorktreeFiles(
		repoPath,
		[]string{"big.bin", "small.txt", "folder", "missing.bin", "../outside.bin"},
		1024*1024,
	)
	if err != nil {
		t.Fatalf("GetLargeWorktreeFiles: %v", err)
	}
	if len(files) != 1 || files[0].Path != "big.bin" || files[0].Size != testLargeFileSize {
		t.Fatalf("unexpected result: %+v", files)
	}
}

// 部分暂存时按工作区当前内容大小计算，因为「全部暂存」会把工作区内容写进索引。
func TestGetLargeWorktreeFilesUsesWorktreeSize(t *testing.T) {
	repoPath := initTestRepo(t)

	writeFile(t, filepath.Join(repoPath, "partial.bin"), "small")
	if _, err := Run(repoPath, "add", "partial.bin"); err != nil {
		t.Fatalf("git add: %v", err)
	}
	writeFile(t, filepath.Join(repoPath, "partial.bin"), strings.Repeat("a", testLargeFileSize))

	files, err := GetLargeWorktreeFiles(repoPath, []string{"partial.bin"}, 1024*1024)
	if err != nil {
		t.Fatalf("GetLargeWorktreeFiles: %v", err)
	}
	if len(files) != 1 || files[0].Size != testLargeFileSize {
		t.Fatalf("expected worktree size, got %+v", files)
	}
}
