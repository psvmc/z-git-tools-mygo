package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const maxRecentRepos = 20

type Store struct {
	mu                     sync.Mutex
	filePath               string
	Recent                 []string `json:"recentRepos"`
	OpenTabs               []string `json:"openTabs"`
	ActiveTab              string   `json:"activeTab"`
	Theme                  string   `json:"theme"`
	DefaultEditor          string   `json:"defaultEditor"`
	AutoRefreshIntervalSec int      `json:"autoRefreshIntervalSec"`
	DefaultMainBranch      string   `json:"defaultMainBranch"`
	SkippedUpdateVersion   string   `json:"skippedUpdateVersion,omitempty"`
	CloneParentDir         string   `json:"cloneParentDir,omitempty"`
}

func NewStore() (*Store, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	appDir := filepath.Join(configDir, "z-git-tools")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return nil, err
	}

	store := &Store{filePath: filepath.Join(appDir, "config.json")}
	if err := store.load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	return store, nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, s)
}

func (s *Store) save() error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(s.filePath, data, 0o644)
}

// writeFileAtomic 先写同目录临时文件并落盘，再替换目标文件，避免中途崩溃留下半截 JSON。
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func (s *Store) AddRecentRepo(path string) error {
	return s.AddRecentRepos([]string{path})
}

// AddRecentRepos 按顺序把多个仓库移到最近列表最前面，并只写一次配置文件。
func (s *Store) AddRecentRepos(paths []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(paths) == 0 {
		return nil
	}
	recent := s.Recent
	for _, path := range paths {
		filtered := make([]string, 0, len(recent)+1)
		for _, item := range recent {
			if item != path {
				filtered = append(filtered, item)
			}
		}
		recent = append([]string{path}, filtered...)
	}
	if len(recent) > maxRecentRepos {
		recent = recent[:maxRecentRepos]
	}
	s.Recent = recent
	return s.save()
}

func (s *Store) GetRecentRepos() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]string, len(s.Recent))
	copy(result, s.Recent)
	return result
}

func (s *Store) RemoveRecentRepo(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	filtered := make([]string, 0, len(s.Recent))
	for _, item := range s.Recent {
		if item != path {
			filtered = append(filtered, item)
		}
	}
	if len(filtered) == len(s.Recent) {
		return nil
	}
	s.Recent = filtered
	return s.save()
}

func (s *Store) SaveOpenTabs(paths []string, activePath string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.OpenTabs = make([]string, len(paths))
	copy(s.OpenTabs, paths)
	s.ActiveTab = activePath
	return s.save()
}

func (s *Store) GetOpenTabs() (paths []string, activePath string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	paths = make([]string, len(s.OpenTabs))
	copy(paths, s.OpenTabs)
	return paths, s.ActiveTab
}

func (s *Store) GetAppSettings() (theme, defaultEditor string, autoRefreshIntervalSec int, defaultMainBranch string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	theme = s.Theme
	if theme != "dark" {
		theme = "light"
	}
	defaultMainBranch = s.DefaultMainBranch
	return theme, s.DefaultEditor, s.AutoRefreshIntervalSec, defaultMainBranch
}

func (s *Store) SaveAppSettings(theme, defaultEditor string, autoRefreshIntervalSec int, defaultMainBranch string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if theme != "dark" {
		theme = "light"
	}
	s.Theme = theme
	s.DefaultEditor = defaultEditor
	s.AutoRefreshIntervalSec = autoRefreshIntervalSec
	s.DefaultMainBranch = defaultMainBranch
	return s.save()
}

func (s *Store) GetSkippedUpdateVersion() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.TrimSpace(s.SkippedUpdateVersion)
}

func (s *Store) SetSkippedUpdateVersion(version string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.SkippedUpdateVersion = strings.TrimSpace(version)
	return s.save()
}

// GetCloneParentDir 返回上次克隆仓库时使用的目标目录。
func (s *Store) GetCloneParentDir() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.TrimSpace(s.CloneParentDir)
}

// SetCloneParentDir 记住克隆目标目录，下次打开克隆弹窗时作为默认值。
func (s *Store) SetCloneParentDir(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	path = strings.TrimSpace(path)
	if path == s.CloneParentDir {
		return nil
	}
	s.CloneParentDir = path
	return s.save()
}
