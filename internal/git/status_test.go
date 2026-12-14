package git

import (
	"strings"
	"testing"

	"github.com/z-git-tools/mygo/internal/models"
)

func TestParseStatusV2BranchHeaders(t *testing.T) {
	output := strings.Join([]string{
		"# branch.oid 8530455df435707fcb8b81d1c1c23d41ad6d091d",
		"# branch.head main",
		"# branch.upstream origin/main",
		"# branch.ab +1 -2",
		"? note.txt",
	}, "\x00") + "\x00"

	got := parseStatusV2(output)

	if got.Branch.Name != "main" {
		t.Fatalf("branch name = %q, want main", got.Branch.Name)
	}
	if got.Branch.Upstream != "origin/main" {
		t.Fatalf("upstream = %q, want origin/main", got.Branch.Upstream)
	}
	if got.Branch.Ahead != 1 || got.Branch.Behind != 2 {
		t.Fatalf("ahead/behind = %d/%d, want 1/2", got.Branch.Ahead, got.Branch.Behind)
	}
	if len(got.Status.Untracked) != 1 || got.Status.Untracked[0].Path != "note.txt" {
		t.Fatalf("untracked = %+v, want note.txt", got.Status.Untracked)
	}
}

func TestParseStatusV2InitialAndDetached(t *testing.T) {
	initial := parseStatusV2("# branch.oid (initial)\x00# branch.head trunk\x00")
	if initial.Branch.Name != "trunk" {
		t.Fatalf("unborn branch name = %q, want trunk", initial.Branch.Name)
	}

	detached := parseStatusV2("# branch.oid abc123\x00# branch.head (detached)\x00")
	if detached.Branch.Name != "" {
		t.Fatalf("detached branch name = %q, want empty", detached.Branch.Name)
	}
	if detached.Branch.BranchInfo() != nil {
		t.Fatal("detached HEAD should not produce branch info")
	}
}

func TestParseStatusV2FileEntries(t *testing.T) {
	longHash := strings.Repeat("a", 40)
	records := []string{
		"1 A. N... 000000 100644 100644 0000000000000000000000000000000000000000 " + longHash + " staged.txt",
		"1 .M N... 100644 100644 100644 " + longHash + " " + longHash + " a.txt",
		"1 AM N... 000000 100644 100644 0000000000000000000000000000000000000000 " + longHash + " partial.txt",
		"1 .M N... 100644 100644 100644 " + longHash + " " + longHash + " folder/my file.txt",
		"2 R. N... 100644 100644 100644 " + longHash + " " + longHash + " R100 renamed.txt",
		"1 keep.txt", // 重命名条目的原路径记录，即使形似条尾也不能被解析
		"u AA N... 000000 100644 100644 100644 0000000000000000000000000000000000000000 " + longHash + " " + longHash + " conf.txt",
		"? newdir/x.txt",
	}

	got := parseStatusV2(strings.Join(records, "\x00") + "\x00")

	if len(got.Status.Staged) != 2 {
		t.Fatalf("staged = %+v, want staged.txt and renamed.txt", got.Status.Staged)
	}
	staged := map[string]string{}
	for _, f := range got.Status.Staged {
		staged[f.Path] = f.Status
		if !f.Staged {
			t.Fatalf("staged entry %q should be marked staged", f.Path)
		}
	}
	if staged["staged.txt"] != "added" {
		t.Fatalf("staged.txt status = %q, want added", staged["staged.txt"])
	}
	if staged["renamed.txt"] != "renamed" {
		t.Fatalf("rename should use new path with renamed status, got %+v", staged)
	}
	if _, ok := staged["keep.txt"]; ok {
		t.Fatal("rename source path must not be parsed as an entry")
	}

	unstaged := map[string]models.FileChange{}
	for _, f := range got.Status.Unstaged {
		unstaged[f.Path] = f
	}
	if len(unstaged) != 3 {
		t.Fatalf("unstaged = %+v, want a.txt, partial.txt and folder/my file.txt", got.Status.Unstaged)
	}
	if partial, ok := unstaged["partial.txt"]; !ok || !partial.PartiallyStaged {
		t.Fatalf("partial.txt should be partially staged, got %+v", unstaged)
	}
	if file, ok := unstaged["folder/my file.txt"]; !ok || file.Status != "modified" {
		t.Fatalf("path with spaces should be preserved, got %+v", unstaged)
	}
	if a, ok := unstaged["a.txt"]; !ok || a.PartiallyStaged {
		t.Fatalf("a.txt should be unstaged without partial flag, got %+v", a)
	}

	if len(got.Status.Conflicts) != 1 || got.Status.Conflicts[0].Path != "conf.txt" {
		t.Fatalf("conflicts = %+v, want conf.txt", got.Status.Conflicts)
	}
	if len(got.Status.Untracked) != 1 || got.Status.Untracked[0].Path != "newdir/x.txt" {
		t.Fatalf("untracked = %+v, want newdir/x.txt", got.Status.Untracked)
	}
}

func TestParseStatusV2CleanRepository(t *testing.T) {
	got := parseStatusV2("# branch.oid abc123\x00# branch.head main\x00")
	if HasWorktreeChanges(got.Status) {
		t.Fatalf("clean repository should have no changes, got %+v", got.Status)
	}
}

func TestStagedChangeCountIncludesPartiallyStaged(t *testing.T) {
	status := models.WorkingTreeStatus{
		Staged: []models.FileChange{{Path: "a.txt"}},
		Unstaged: []models.FileChange{
			{Path: "b.txt", PartiallyStaged: true},
			{Path: "c.txt", PartiallyStaged: false},
		},
	}

	if got := StagedChangeCount(status); got != 2 {
		t.Fatalf("StagedChangeCount() = %d, want 2", got)
	}
}
