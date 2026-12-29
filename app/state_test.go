package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/z-git-tools/mygo/internal/models"
)

func TestHTTPSHostsOfCollectsAllUniqueHosts(t *testing.T) {
	remotes := []models.RemoteInfo{
		{Name: "origin", URL: "https://github.com/a/b.git"},
		{Name: "mirror", URL: "https://GitHub.com/c/d.git"},
		{Name: "gitee", URL: "https://gitee.com/a/b.git"},
		{Name: "ssh", URL: "git@github.com:a/b.git"},
	}
	got := httpsHostsOf(remotes)
	want := []string{"github.com", "gitee.com"}
	if !slices.Equal(got, want) {
		t.Fatalf("httpsHostsOf() = %v, want %v", got, want)
	}
	if got := httpsHostsOf(nil); len(got) != 0 {
		t.Fatalf("httpsHostsOf(nil) = %v, want empty", got)
	}
}

func TestMatchHTTPSHost(t *testing.T) {
	hosts := []string{"github.com", "gitee.com", "git.example.com"}
	cases := []struct {
		msg  string
		want string
	}{
		{"fatal: Authentication failed for 'https://gitee.com/a/b.git/'", "gitee.com"},
		{"could not read Username for 'https://git.example.com': authentication required", "git.example.com"},
		{"authentication failed", ""},
	}
	for _, c := range cases {
		if got := matchHTTPSHost(c.msg, hosts); got != c.want {
			t.Fatalf("matchHTTPSHost(%q) = %q, want %q", c.msg, got, c.want)
		}
	}
	// 同时匹配到父域与子域时取最长主机名。
	if got := matchHTTPSHost("https://git.example.com/a/b.git", []string{"example.com", "git.example.com"}); got != "git.example.com" {
		t.Fatalf("longest host match = %q, want git.example.com", got)
	}
}

func TestHasPendingSubmitAndPendingReasons(t *testing.T) {
	cleanStatus := models.WorkingTreeStatus{}
	if hasPendingSubmit(models.RepoInfo{}, cleanStatus, nil) {
		t.Fatal("clean repo without tracking branches should not be pending")
	}

	ahead := []models.BranchInfo{{Name: "main", IsCurrent: true, Ahead: 2, Behind: 1}}
	if !hasPendingSubmit(models.RepoInfo{}, cleanStatus, ahead) {
		t.Fatal("branch ahead/behind should be pending")
	}
	reasons := pendingReasons(models.RepoInfo{}, cleanStatus, ahead)
	if !strings.Contains(reasons, "2 个提交未推送") || !strings.Contains(reasons, "1 个提交未拉取") {
		t.Fatalf("pendingReasons() = %q", reasons)
	}

	status := models.WorkingTreeStatus{
		Staged:    []models.FileChange{{Path: "a.txt"}},
		Untracked: []models.FileChange{{Path: "b.txt"}},
	}
	reasons = pendingReasons(models.RepoInfo{}, status, nil)
	if !strings.Contains(reasons, "2 个文件未提交") {
		t.Fatalf("pendingReasons() = %q, want file count", reasons)
	}
}

func TestChangeCounts(t *testing.T) {
	st := models.WorkingTreeStatus{
		Staged: []models.FileChange{{Path: "a.txt"}},
		Unstaged: []models.FileChange{
			{Path: "a.txt", PartiallyStaged: true},
			{Path: "b.txt"},
		},
		Untracked: []models.FileChange{{Path: "b.txt"}, {Path: "c.txt"}},
	}
	if got := changeCount(st); got != 3 {
		t.Fatalf("changeCount() = %d, want 3 unique paths", got)
	}
	if got := stagedChangeCount(st); got != 2 {
		t.Fatalf("stagedChangeCount() = %d, want 2", got)
	}
}

func TestMergeTagRemotesPreservesKnownRemote(t *testing.T) {
	prev := []models.TagInfo{{Name: "v1.0", Remotes: []string{"origin"}}}
	next := []models.TagInfo{
		{Name: "v1.0"},
		{Name: "v1.1", Remotes: []string{"upstream"}},
	}
	merged := mergeTagRemotes(prev, next)
	if len(merged) != 2 {
		t.Fatalf("merged len = %d, want 2", len(merged))
	}
	if got := merged[0].Remotes; len(got) != 1 || got[0] != "origin" {
		t.Fatalf("merged[0].Remotes = %v, want [origin]", got)
	}
	if got := merged[1].Remotes; len(got) != 1 || got[0] != "upstream" {
		t.Fatalf("merged[1].Remotes = %v, want [upstream]", got)
	}
	if got := mergeTagRemotes(nil, next); len(got) != 2 {
		t.Fatalf("mergeTagRemotes(nil, next) len = %d, want 2", len(got))
	}
}

func TestPatchCurrentBranchOnlyWritesWhenChanged(t *testing.T) {
	list := []models.BranchInfo{
		{Name: "main", IsCurrent: true, Upstream: "origin/main", Ahead: 0, Behind: 0},
		{Name: "dev"},
	}
	current := models.BranchInfo{Name: "main", IsCurrent: true, Upstream: "origin/main", Ahead: 0, Behind: 0}
	if got := patchCurrentBranch(list, current); got != nil {
		t.Fatalf("unchanged branch should return nil, got %+v", got)
	}
	current.Ahead = 3
	patched := patchCurrentBranch(list, current)
	if patched == nil || patched[0].Ahead != 3 {
		t.Fatalf("patched = %+v, want ahead 3", patched)
	}
	if list[0].Ahead != 0 {
		t.Fatal("patchCurrentBranch should not mutate input slice")
	}
	if got := patchCurrentBranch(nil, current); got != nil {
		t.Fatalf("empty list should return nil, got %+v", got)
	}
}

func TestBatchProgressDone(t *testing.T) {
	if got := batchProgressDone(batchProgress{}); got != 0 {
		t.Fatalf("zero total done = %d, want 0", got)
	}
	if got := batchProgressDone(batchProgress{Total: 3, Current: 0}); got != 1 {
		t.Fatalf("first step done = %d, want 1", got)
	}
	if got := batchProgressDone(batchProgress{Total: 3, Current: 2}); got != 3 {
		t.Fatalf("last step done = %d, want 3", got)
	}
	if got := batchProgressDone(batchProgress{Total: 3, Current: 5}); got != 3 {
		t.Fatalf("overflow done = %d, want clamped 3", got)
	}
}

func TestIsCurrentBranchCommit(t *testing.T) {
	refs := []string{"main", "feature/demo", "tag: v1.0", "origin/main"}
	if !isCurrentBranchCommit([]string{"main", "tag: v1.0"}, "main") {
		t.Fatal("local current branch should be detected")
	}
	if !isCurrentBranchCommit([]string{"feature/demo"}, "feature/demo") {
		t.Fatal("slash branch name should be detected")
	}
	if isCurrentBranchCommit([]string{"origin/main"}, "main") {
		t.Fatal("remote ref should not count as local current branch")
	}
	if isCurrentBranchCommit([]string{"tag: v1.0"}, "v1.0") {
		t.Fatal("tag should not count as local current branch")
	}
	if isCurrentBranchCommit(refs, "") {
		t.Fatal("empty current branch should not match")
	}
}

func TestBuildGraphBucketsDotsByRow(t *testing.T) {
	commits := []models.CommitInfo{
		{Hash: "b", Parents: []string{"a"}},
		{Hash: "a"},
	}
	layout := buildGraph(commits)
	if len(layout.DotsByRow) != len(commits) {
		t.Fatalf("DotsByRow rows = %d, want %d", len(layout.DotsByRow), len(commits))
	}
	total := 0
	for _, row := range layout.DotsByRow {
		total += len(row)
	}
	if total != len(commits) {
		t.Fatalf("total dots = %d, want %d", total, len(commits))
	}
	if layout.Width <= 0 || layout.Height <= 0 {
		t.Fatalf("layout size = %v x %v, want positive", layout.Width, layout.Height)
	}
}
