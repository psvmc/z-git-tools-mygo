package git

import (
	"strings"
	"testing"

	"github.com/z-git-tools/mygo/internal/models"
)

func TestParseCommitShowChangesCombinedOutput(t *testing.T) {
	output := strings.Join([]string{
		":100644 100644 aaa bbb M", "src/main.go",
		":000000 100644 000 ccc A", "new.txt",
		":100644 000000 ddd 000 D", "old.txt",
		":100644 100644 eee fff R100", "old.go", "new.go",
		":000000 100644 000 111 A", "image.png",
		"10\t5\tsrc/main.go",
		"3\t0\tnew.txt",
		"0\t4\told.txt",
		"0\t0\t", "old.go", "new.go",
		"-\t-\timage.png",
		"",
	}, "\x00")

	result := parseCommitShowChanges(output)
	if result.FileCount != 5 {
		t.Fatalf("FileCount = %d, want 5: %+v", result.FileCount, result.Files)
	}
	if result.Additions != 13 || result.Deletions != 9 {
		t.Fatalf("totals = +%d -%d, want +13 -9", result.Additions, result.Deletions)
	}
	byPath := make(map[string]models.CommitFileChange, len(result.Files))
	for _, file := range result.Files {
		byPath[file.Path] = file
	}
	cases := map[string]struct {
		status             string
		additions, deletes int
	}{
		"src/main.go": {"modified", 10, 5},
		"new.txt":     {"added", 3, 0},
		"old.txt":     {"deleted", 0, 4},
		"new.go":      {"renamed", 0, 0},
		"image.png":   {"added", 0, 0},
	}
	for path, want := range cases {
		got, ok := byPath[path]
		if !ok {
			t.Fatalf("missing file %q in %+v", path, result.Files)
		}
		if got.Status != want.status || got.Additions != want.additions || got.Deletions != want.deletes {
			t.Fatalf("file %q = %+v, want status=%s +%d -%d", path, got, want.status, want.additions, want.deletes)
		}
	}
}

func TestMergeCommitChanges(t *testing.T) {
	statusByPath := map[string]string{
		"src/main.go": "modified",
		"removed.txt": "deleted",
	}
	numstatFiles := []models.CommitFileChange{
		{Path: "src/main.go", Additions: 4, Deletions: 1},
		{Path: "removed.txt", Additions: 0, Deletions: 8},
	}

	result := mergeCommitChanges(statusByPath, numstatFiles)
	if result.FileCount != 2 {
		t.Fatalf("FileCount = %d, want 2", result.FileCount)
	}
	if result.Additions != 4 || result.Deletions != 9 {
		t.Fatalf("totals = +%d -%d, want +4 -9", result.Additions, result.Deletions)
	}
	if result.Files[0].Status != "modified" {
		t.Fatalf("first file status = %q, want modified", result.Files[0].Status)
	}
}
