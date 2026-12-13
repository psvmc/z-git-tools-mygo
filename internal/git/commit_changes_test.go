package git

import (
	"testing"

	"github.com/z-git-tools/mygo/internal/models"
)

func TestParseCommitNameStatus(t *testing.T) {
	output := "M\tsrc/main.go\nA\tnew.txt\nD\told.txt\nR100\told.go\tnew.go\n"
	statusByPath := parseCommitNameStatus(output)

	cases := map[string]string{
		"src/main.go": "modified",
		"new.txt":     "added",
		"old.txt":     "deleted",
		"new.go":      "renamed",
	}
	for path, want := range cases {
		if got := statusByPath[path]; got != want {
			t.Fatalf("status for %q = %q, want %q", path, got, want)
		}
	}
}

func TestParseCommitNumstat(t *testing.T) {
	output := "10\t5\tsrc/main.go\n-\t-\timage.png\n0\t3\tremoved.txt\n"
	files := parseCommitNumstat(output)
	if len(files) != 3 {
		t.Fatalf("expected 3 files, got %d", len(files))
	}
	if files[0].Additions != 10 || files[0].Deletions != 5 {
		t.Fatalf("unexpected counts for first file: %+v", files[0])
	}
	if files[1].Additions != 0 || files[1].Deletions != 0 {
		t.Fatalf("binary file should have zero counts: %+v", files[1])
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
