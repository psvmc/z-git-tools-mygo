package git

import (
	"strings"
	"testing"

	"github.com/z-git-tools/mygo/internal/models"
)

func TestParseLogOutputPreservesMultilineMessage(t *testing.T) {
	record := strings.Join([]string{
		"abc123",
		"abc123",
		"Alice",
		"alice@example.com",
		"2024-01-01 10:00",
		"1704081600",
		"feat: add feature\n\n- detail line 1\n- detail line 2\n",
		"",
		"HEAD -> main",
	}, fieldSep) + logRecordSep

	commits := parseLogOutput(record)
	if len(commits) != 1 {
		t.Fatalf("expected 1 commit, got %d", len(commits))
	}

	want := "feat: add feature\n\n- detail line 1\n- detail line 2"
	if commits[0].Message != want {
		t.Fatalf("Message = %q, want %q", commits[0].Message, want)
	}
}

func TestSortCommitsByDateDescPreservesGitOrderForSameTimestamp(t *testing.T) {
	commits := []models.CommitInfo{
		{Hash: "aaa", Date: "2024-01-01 10:00", DateUnix: 1704081600, Message: "newer topo"},
		{Hash: "bbb", Date: "2024-01-01 10:00", DateUnix: 1704081600, Message: "older topo"},
		{Hash: "ccc", Date: "2024-01-01 09:59", DateUnix: 1704081540, Message: "earlier minute"},
	}

	sorted := sortCommitsByDateDesc(commits)

	if sorted[0].Hash != "aaa" || sorted[1].Hash != "bbb" {
		t.Fatalf("expected stable order for same timestamp, got %s then %s", sorted[0].Hash, sorted[1].Hash)
	}
	if sorted[2].Hash != "ccc" {
		t.Fatalf("expected earliest commit last, got %s", sorted[2].Hash)
	}
}

func TestLogDateFilterArgsIncludesFullStartAndEndDay(t *testing.T) {
	args := logDateFilterArgs("2024-01-15", "2024-01-20")

	if len(args) != 2 {
		t.Fatalf("expected 2 args, got %d", len(args))
	}
	if args[0] != "--since=2024-01-15 00:00:00" {
		t.Fatalf("since arg = %q, want start of day", args[0])
	}
	if args[1] != "--until=2024-01-20 23:59:59" {
		t.Fatalf("until arg = %q, want end of day", args[1])
	}
}

func TestSortCommitsByDateDescUsesUnixTimestampWithinSameMinute(t *testing.T) {
	commits := []models.CommitInfo{
		{Hash: "later", Date: "2024-01-01 10:00", DateUnix: 1704081605},
		{Hash: "earlier", Date: "2024-01-01 10:00", DateUnix: 1704081600},
	}

	sorted := sortCommitsByDateDesc(commits)

	if sorted[0].Hash != "later" || sorted[1].Hash != "earlier" {
		t.Fatalf("expected unix timestamp ordering, got %s then %s", sorted[0].Hash, sorted[1].Hash)
	}
}
