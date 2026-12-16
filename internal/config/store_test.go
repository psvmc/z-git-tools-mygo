package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func newTestStore(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	return &Store{filePath: path}, path
}

func TestAddRecentReposBatchOrderAndLimit(t *testing.T) {
	store, path := newTestStore(t)
	paths := make([]string, 0, 22)
	for i := 0; i < 22; i++ {
		paths = append(paths, fmt.Sprintf("repo/%02d", i))
	}
	if err := store.AddRecentRepos(paths); err != nil {
		t.Fatalf("AddRecentRepos: %v", err)
	}

	got := store.GetRecentRepos()
	if len(got) != maxRecentRepos {
		t.Fatalf("recent len = %d, want %d", len(got), maxRecentRepos)
	}
	if got[0] != paths[21] || got[maxRecentRepos-1] != paths[2] {
		t.Fatalf("recent order = first %q last %q, want %q .. %q", got[0], got[len(got)-1], paths[21], paths[2])
	}

	// 已有仓库再次加入应移到最前且不重复；重复参数同样只保留一条。
	if err := store.AddRecentRepos([]string{paths[10], paths[10]}); err != nil {
		t.Fatalf("AddRecentRepos duplicate: %v", err)
	}
	got = store.GetRecentRepos()
	if len(got) != maxRecentRepos {
		t.Fatalf("recent len after duplicate = %d, want %d", len(got), maxRecentRepos)
	}
	wantFirst := paths[10]
	if got[0] != wantFirst {
		t.Fatalf("first recent = %q, want %q", got[0], wantFirst)
	}
	count := 0
	for _, p := range got {
		if p == wantFirst {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("duplicate path appears %d times, want 1", count)
	}

	// 配置文件可被重新读取，且目录里不残留临时文件。
	reloaded := &Store{filePath: path}
	if err := reloaded.load(); err != nil {
		t.Fatalf("reload: %v", err)
	}
	if !reflect.DeepEqual(reloaded.Recent, got) {
		t.Fatalf("reloaded recent = %v, want %v", reloaded.Recent, got)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "config.json" {
		t.Fatalf("unexpected files in config dir: %v", entries)
	}
}

func TestSaveIsAtomicAndKeepsOtherFields(t *testing.T) {
	store, path := newTestStore(t)
	if err := store.SaveAppSettings("dark", "code", 15, "main"); err != nil {
		t.Fatalf("SaveAppSettings: %v", err)
	}
	if err := store.SaveOpenTabs([]string{"repo/a", "repo/b"}, "repo/b"); err != nil {
		t.Fatalf("SaveOpenTabs: %v", err)
	}
	if err := store.SetSkippedUpdateVersion(" 1.2.3 "); err != nil {
		t.Fatalf("SetSkippedUpdateVersion: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("saved config is not valid JSON: %v", err)
	}

	reloaded := &Store{filePath: path}
	if err := reloaded.load(); err != nil {
		t.Fatalf("reload: %v", err)
	}
	theme, editor, interval, branch := reloaded.GetAppSettings()
	if theme != "dark" || editor != "code" || interval != 15 || branch != "main" {
		t.Fatalf("settings = %q/%q/%d/%q, want dark/code/15/main", theme, editor, interval, branch)
	}
	tabs, active := reloaded.GetOpenTabs()
	if !reflect.DeepEqual(tabs, []string{"repo/a", "repo/b"}) || active != "repo/b" {
		t.Fatalf("open tabs = %v active=%q, want [repo/a repo/b] repo/b", tabs, active)
	}
	if got := reloaded.GetSkippedUpdateVersion(); got != "1.2.3" {
		t.Fatalf("skipped version = %q, want 1.2.3", got)
	}
	if got := reloaded.GetCloneParentDir(); got != "" {
		t.Fatalf("clone parent default = %q, want empty", got)
	}
	if err := reloaded.SetCloneParentDir("  D:/Projects  "); err != nil {
		t.Fatalf("SetCloneParentDir: %v", err)
	}
	reloadedAgain := &Store{filePath: path}
	if err := reloadedAgain.load(); err != nil {
		t.Fatalf("reload after clone parent: %v", err)
	}
	if got := reloadedAgain.GetCloneParentDir(); got != "D:/Projects" {
		t.Fatalf("clone parent = %q, want D:/Projects", got)
	}

	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "config.json" {
		t.Fatalf("unexpected files after atomic save: %v", entries)
	}
}
