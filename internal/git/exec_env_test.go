package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGitHookEnvPrependsProjectNodeBin(t *testing.T) {
	repoPath := filepath.Join(string(os.PathSeparator), "tmp", "my-project")
	env := gitHookEnv(repoPath)

	var pathValue string
	var terminalPrompt string
	var gcmInteractive string
	for _, entry := range env {
		if after, ok := strings.CutPrefix(entry, "PATH="); ok {
			pathValue = after
		}
		if after, ok := strings.CutPrefix(entry, "GIT_TERMINAL_PROMPT="); ok {
			terminalPrompt = after
		}
		if after, ok := strings.CutPrefix(entry, "GCM_INTERACTIVE="); ok {
			gcmInteractive = after
		}
	}
	if pathValue == "" {
		t.Fatal("PATH not found in git hook env")
	}

	wantPrefix := filepath.Join(repoPath, "node_modules", ".bin")
	if !strings.HasPrefix(pathValue, wantPrefix) {
		t.Fatalf("PATH = %q, want prefix %q", pathValue, wantPrefix)
	}
	if terminalPrompt != "0" {
		t.Fatalf("GIT_TERMINAL_PROMPT = %q, want 0", terminalPrompt)
	}
	if gcmInteractive != "never" {
		t.Fatalf("GCM_INTERACTIVE = %q, want never", gcmInteractive)
	}
}

func TestPrependPathEnv(t *testing.T) {
	env := prependPathEnv([]string{"FOO=bar", "PATH=/usr/bin"}, "/project/node_modules/.bin")
	if env[1] != "PATH=/project/node_modules/.bin"+string(os.PathListSeparator)+"/usr/bin" {
		t.Fatalf("unexpected PATH entry: %q", env[1])
	}
}
