package git

import (
	"strings"
	"testing"
)

func TestEnsureRemotePushURLSyncsMismatchedPushURL(t *testing.T) {
	repoPath := initTestRepo(t)

	const fetchURL = "https://example.com/fetch.git"
	const pushURL = "https://example.com/push.git"

	if _, err := Run(repoPath, "remote", "add", "origin", fetchURL); err != nil {
		t.Fatalf("add remote: %v", err)
	}
	if _, err := Run(repoPath, "remote", "set-url", "--push", "origin", pushURL); err != nil {
		t.Fatalf("set push url: %v", err)
	}

	if err := ensureRemotePushURL(repoPath, "origin"); err != nil {
		t.Fatalf("ensureRemotePushURL: %v", err)
	}

	got := strings.TrimSpace(RunOptional(repoPath, "config", "--get", "remote.origin.pushurl"))
	if got != fetchURL {
		t.Fatalf("pushurl = %q, want %q", got, fetchURL)
	}
}

func TestEnsureRemotePushURLNoopWhenAlreadyAligned(t *testing.T) {
	repoPath := initTestRepo(t)

	const url = "https://example.com/repo.git"
	if _, err := Run(repoPath, "remote", "add", "origin", url); err != nil {
		t.Fatalf("add remote: %v", err)
	}
	if _, err := Run(repoPath, "remote", "set-url", "--push", "origin", url); err != nil {
		t.Fatalf("set push url: %v", err)
	}

	if err := ensureRemotePushURL(repoPath, "origin"); err != nil {
		t.Fatalf("ensureRemotePushURL: %v", err)
	}

	got := strings.TrimSpace(RunOptional(repoPath, "config", "--get", "remote.origin.pushurl"))
	if got != url {
		t.Fatalf("pushurl = %q, want %q", got, url)
	}
}

func TestGetRemotesUsesFetchURLForDisplay(t *testing.T) {
	repoPath := initTestRepo(t)

	const fetchURL = "https://example.com/fetch.git"
	const pushURL = "https://example.com/push.git"
	if _, err := Run(repoPath, "remote", "add", "origin", fetchURL); err != nil {
		t.Fatalf("add remote: %v", err)
	}
	if _, err := Run(repoPath, "remote", "set-url", "--push", "origin", pushURL); err != nil {
		t.Fatalf("set push url: %v", err)
	}

	remotes, err := GetRemotes(repoPath)
	if err != nil {
		t.Fatalf("GetRemotes: %v", err)
	}
	if len(remotes) != 1 {
		t.Fatalf("remotes len = %d, want 1", len(remotes))
	}
	if remotes[0].URL != fetchURL {
		t.Fatalf("display URL = %q, want fetch URL %q", remotes[0].URL, fetchURL)
	}
}

func TestGetRemotesReportsRawConfigURL(t *testing.T) {
	repoPath := initTestRepo(t)

	const configURL = "https://example.com/repo.git"
	const mirror = "https://mirror.example/"
	if _, err := Run(repoPath, "remote", "add", "origin", configURL); err != nil {
		t.Fatalf("add remote: %v", err)
	}
	// url.<base>.insteadOf rewrites the configured URL, as a mirror setup does.
	if _, err := Run(repoPath, "config", "url."+mirror+".insteadOf", "https://example.com/"); err != nil {
		t.Fatalf("set insteadOf: %v", err)
	}

	remotes, err := GetRemotes(repoPath)
	if err != nil {
		t.Fatalf("GetRemotes: %v", err)
	}
	if len(remotes) != 1 {
		t.Fatalf("remotes len = %d, want 1", len(remotes))
	}
	if want := mirror + "repo.git"; remotes[0].URL != want {
		t.Fatalf("effective URL = %q, want %q", remotes[0].URL, want)
	}
	if remotes[0].ConfigURL != configURL {
		t.Fatalf("config URL = %q, want %q", remotes[0].ConfigURL, configURL)
	}
}

func TestResolvePushRemoteUsesUpstream(t *testing.T) {
	repoPath := initTestRepo(t)
	configureTestUser(t, repoPath)

	if _, err := Run(repoPath, "remote", "add", "origin", "https://example.com/repo.git"); err != nil {
		t.Fatalf("add remote: %v", err)
	}
	if _, err := Run(repoPath, "config", "branch.main.remote", "origin"); err != nil {
		t.Fatalf("set branch remote: %v", err)
	}
	if _, err := Run(repoPath, "config", "branch.main.merge", "refs/heads/main"); err != nil {
		t.Fatalf("set branch merge: %v", err)
	}

	if got := resolvePushRemote(repoPath); got != "origin" {
		t.Fatalf("resolvePushRemote() = %q, want origin", got)
	}
}
