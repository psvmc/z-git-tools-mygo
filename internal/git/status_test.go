package git

import (
	"testing"

	"github.com/z-git-tools/mygo/internal/models"
)

func TestParsePorcelainPath(t *testing.T) {
	tests := []struct {
		line string
		want string
	}{
		{line: "M  config.yml", want: "config.yml"},
		{line: "M config.yml", want: "config.yml"},
		{line: "MM config.yml", want: "config.yml"},
		{line: " M config.yml", want: "config.yml"},
		{line: "?? config.yml", want: "config.yml"},
		{line: "M  frontend/src/App.vue", want: "frontend/src/App.vue"},
		{line: "R  README.md -> README.adoc", want: "README.adoc"},
		{
			line: ` D "_z-mcp-imgs/\346\211\276\345\233\236\345\257\206\347\240\201-\345\256\211\345\205\250\351\252\214\350\257\201.png"`,
			want: "_z-mcp-imgs/找回密码-安全验证.png",
		},
	}

	for _, tt := range tests {
		got := parsePorcelainPath(tt.line)
		if got != tt.want {
			t.Fatalf("parsePorcelainPath(%q) = %q, want %q", tt.line, got, tt.want)
		}
	}
}

func TestApplyPorcelainLineClassification(t *testing.T) {
	tests := []struct {
		line          string
		wantStaged    int
		wantUnstaged  int
		wantUntrack   int
		wantConflicts int
		wantPartially bool
	}{
		{line: " M config.yml", wantUnstaged: 1},
		{line: "M  config.yml", wantStaged: 1},
		{line: "MM config.yml", wantUnstaged: 1, wantPartially: true},
		{line: "?? config.yml", wantUntrack: 1},
		{line: "A  new.txt", wantStaged: 1},
		{line: "AM new.txt", wantUnstaged: 1, wantPartially: true},
		{line: "UU config.yml", wantConflicts: 1},
		{line: "AA both.txt", wantConflicts: 1},
		{line: "DD gone.txt", wantConflicts: 1},
	}

	for _, tt := range tests {
		result := models.WorkingTreeStatus{
			Staged:    []models.FileChange{},
			Unstaged:  []models.FileChange{},
			Untracked: []models.FileChange{},
			Conflicts: []models.FileChange{},
		}
		applyPorcelainLine(&result, tt.line)

		if len(result.Staged) != tt.wantStaged {
			t.Fatalf("line %q staged = %d, want %d", tt.line, len(result.Staged), tt.wantStaged)
		}
		if len(result.Unstaged) != tt.wantUnstaged {
			t.Fatalf("line %q unstaged = %d, want %d", tt.line, len(result.Unstaged), tt.wantUnstaged)
		}
		if len(result.Untracked) != tt.wantUntrack {
			t.Fatalf("line %q untracked = %d, want %d", tt.line, len(result.Untracked), tt.wantUntrack)
		}
		if len(result.Conflicts) != tt.wantConflicts {
			t.Fatalf("line %q conflicts = %d, want %d", tt.line, len(result.Conflicts), tt.wantConflicts)
		}
		if tt.wantPartially {
			if len(result.Unstaged) == 0 || !result.Unstaged[0].PartiallyStaged {
				t.Fatalf("line %q should mark unstaged entry as partially staged", tt.line)
			}
		}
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
