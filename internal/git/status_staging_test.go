package git

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestGetStatusModifiedWithoutStageNotInStaged(t *testing.T) {
	repoPath := initTestRepo(t)

	writeFile(t, filepath.Join(repoPath, "README.md"), "changed\n")

	status, err := GetStatus(repoPath)
	if err != nil {
		t.Fatal(err)
	}

	if len(status.Staged) != 0 {
		t.Fatalf("modified-only file should not be staged, got staged=%+v", status.Staged)
	}
	if len(status.Unstaged) != 1 || status.Unstaged[0].Path != "README.md" {
		t.Fatalf("modified file should be unstaged only, got unstaged=%+v", status.Unstaged)
	}
	if status.Unstaged[0].PartiallyStaged {
		t.Fatal("modified-only file should not be partially staged")
	}
}

func TestGetStatusExplicitStageMovesToStaged(t *testing.T) {
	repoPath := initTestRepo(t)

	writeFile(t, filepath.Join(repoPath, "README.md"), "changed\n")
	if _, err := Run(repoPath, "add", "README.md"); err != nil {
		t.Fatal(err)
	}

	status, err := GetStatus(repoPath)
	if err != nil {
		t.Fatal(err)
	}

	if len(status.Staged) != 1 || status.Staged[0].Path != "README.md" {
		t.Fatalf("staged file missing from staged list, staged=%+v", status.Staged)
	}
	if len(status.Unstaged) != 0 {
		t.Fatalf("fully staged file should not be unstaged, got unstaged=%+v", status.Unstaged)
	}
}

func TestGetStatusPartialStageOnlyInUnstaged(t *testing.T) {
	repoPath := initTestRepo(t)

	writeFile(t, filepath.Join(repoPath, "README.md"), "staged\n")
	if _, err := Run(repoPath, "add", "README.md"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(repoPath, "README.md"), "staged and edited\n")

	status, err := GetStatus(repoPath)
	if err != nil {
		t.Fatal(err)
	}

	if len(status.Staged) != 0 {
		t.Fatalf("partially staged file should not appear in staged list, staged=%+v", status.Staged)
	}
	if len(status.Unstaged) != 1 {
		t.Fatalf("partially staged file should be in unstaged list, unstaged=%+v", status.Unstaged)
	}
	if !status.Unstaged[0].PartiallyStaged {
		t.Fatal("expected PartiallyStaged=true")
	}
}

func TestGetStatusStagedListMatchesCachedDiff(t *testing.T) {
	repoPath := initTestRepo(t)

	writeFile(t, filepath.Join(repoPath, "README.md"), "one\n")
	if _, err := Run(repoPath, "add", "README.md"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(repoPath, "note.txt"), "new\n")
	if _, err := Run(repoPath, "add", "note.txt"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(repoPath, "note.txt"), "new edited\n")

	status, err := GetStatus(repoPath)
	if err != nil {
		t.Fatal(err)
	}

	cached, err := Run(repoPath, "diff", "--cached", "--name-only")
	if err != nil {
		t.Fatal(err)
	}

	cachedNames := splitNonEmptyLines(cached)
	stagedNames := make([]string, 0, len(status.Staged))
	for _, file := range status.Staged {
		stagedNames = append(stagedNames, file.Path)
	}

	for _, name := range stagedNames {
		found := false
		for _, cachedName := range cachedNames {
			if cachedName == name {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("staged list contains %q but not in git diff --cached", name)
		}
	}

	for _, file := range status.Unstaged {
		if !file.PartiallyStaged {
			continue
		}
		found := false
		for _, cachedName := range cachedNames {
			if cachedName == file.Path {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("partially staged %q not found in git diff --cached", file.Path)
		}
	}
}

func TestParsePorcelainV2DoesNotFakeStagedEntries(t *testing.T) {
	// Porcelain v2 lines must not be parsed as v1 staged entries.
	output := "1 .M N... 100644 100644 100644 abc def README.md\n"
	status := parseStatusFromPorcelain(output)

	for _, file := range status.Staged {
		if strings.Contains(file.Path, "100644") || file.Path == "README.md" {
			t.Fatalf("v2 line misclassified as staged: %+v", status)
		}
	}
}

func TestGetStatusUsesPorcelainV1Explicitly(t *testing.T) {
	repoPath := initTestRepo(t)
	writeFile(t, filepath.Join(repoPath, "README.md"), "changed\n")

	output, err := Run(repoPath, "-c", "core.quotepath=false", "status", "--porcelain=v1", "-uall")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output, " README.md") && !strings.HasSuffix(strings.TrimSpace(output), "README.md") {
		t.Fatalf("expected v1 porcelain output, got %q", output)
	}

	status, err := GetStatus(repoPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(status.Unstaged) != 1 {
		t.Fatalf("expected one unstaged file, got %+v", status)
	}
}
