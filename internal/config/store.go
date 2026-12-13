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
	return os.WriteFile(s.filePath, data, 0o644)
}

func (s *Store) AddRecentRepo(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	filtered := make([]string, 0, len(s.Recent)+1)
	for _, item := range s.Recent {
		if item != path {
			filtered = append(filtered, item)
		}
	}
	s.Recent = append([]string{path}, filtered...)
	if len(s.Recent) > maxRecentRepos {
		s.Recent = s.Recent[:maxRecentRepos]
	}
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
	if err := s.load(); err != nil && !os.IsNotExist(err) {
		return err
	}
	s.SkippedUpdateVersion = strings.TrimSpace(version)
	return s.save()
}
