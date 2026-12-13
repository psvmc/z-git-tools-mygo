package git

import (
	"testing"

	"github.com/z-git-tools/mygo/internal/models"
)

func TestParseTrackingInfoAheadBehind(t *testing.T) {
	line := "main abc1234 [origin/main: ahead 2, behind 3] subject"
	info := models.BranchInfo{}
	parseTrackingInfo(line, &info)

	if info.Upstream != "origin/main" {
		t.Fatalf("Upstream = %q, want origin/main", info.Upstream)
	}
	if info.Ahead != 2 || info.Behind != 3 {
		t.Fatalf("Ahead/Behind = %d/%d, want 2/3", info.Ahead, info.Behind)
	}
}

func TestParseTrackingInfoBehindOnly(t *testing.T) {
	line := "main abc1234 [origin/main: behind 5] subject"
	info := models.BranchInfo{}
	parseTrackingInfo(line, &info)

	if info.Upstream != "origin/main" {
		t.Fatalf("Upstream = %q, want origin/main", info.Upstream)
	}
	if info.Ahead != 0 || info.Behind != 5 {
		t.Fatalf("Ahead/Behind = %d/%d, want 0/5", info.Ahead, info.Behind)
	}
}

func TestParseTrackingInfoUpstreamOnly(t *testing.T) {
	line := "main abc1234 [origin/main] subject"
	info := models.BranchInfo{}
	parseTrackingInfo(line, &info)

	if info.Upstream != "origin/main" {
		t.Fatalf("Upstream = %q, want origin/main", info.Upstream)
	}
	if info.Ahead != 0 || info.Behind != 0 {
		t.Fatalf("Ahead/Behind = %d/%d, want 0/0", info.Ahead, info.Behind)
	}
}

func TestParseTrackingInfoGoneUpstream(t *testing.T) {
	line := "main abc1234 [origin/main: gone] subject"
	info := models.BranchInfo{}
	parseTrackingInfo(line, &info)

	if info.Upstream != "origin/main" {
		t.Fatalf("Upstream = %q, want origin/main", info.Upstream)
	}
	if info.Ahead != 0 || info.Behind != 0 {
		t.Fatalf("Ahead/Behind = %d/%d, want 0/0", info.Ahead, info.Behind)
	}
}

func TestParseRemoteBranchName(t *testing.T) {
	remote, branch, err := parseRemoteBranchName("remotes/origin/main")
	if err != nil {
		t.Fatalf("parseRemoteBranchName() error = %v", err)
	}
	if remote != "origin" || branch != "main" {
		t.Fatalf("parseRemoteBranchName() = %q/%q, want origin/main", remote, branch)
	}

	remote, branch, err = parseRemoteBranchName("remotes/upstream/feature/foo")
	if err != nil {
		t.Fatalf("parseRemoteBranchName() nested error = %v", err)
	}
	if remote != "upstream" || branch != "feature/foo" {
		t.Fatalf("parseRemoteBranchName() nested = %q/%q, want upstream/feature/foo", remote, branch)
	}

	if _, _, err = parseRemoteBranchName("main"); err == nil {
		t.Fatal("parseRemoteBranchName() want error for local branch name")
	}

	if _, _, err = parseRemoteBranchName("remotes/origin/HEAD"); err == nil {
		t.Fatal("parseRemoteBranchName() want error for remote HEAD ref")
	}
}
