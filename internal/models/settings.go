package models

import "strings"

type AppSettings struct {
	Theme                  string `json:"theme"`
	DefaultEditor          string `json:"defaultEditor"`
	AutoRefreshIntervalSec int    `json:"autoRefreshIntervalSec"`
	DefaultMainBranch      string `json:"defaultMainBranch"`
	// GitGlobalInitDefaultBranch is read-only: current git config --global init.defaultBranch.
	GitGlobalInitDefaultBranch string `json:"gitGlobalInitDefaultBranch,omitempty"`
}

const (
	MinAutoRefreshIntervalSec     = 3
	DefaultAutoRefreshIntervalSec = 10
	DefaultMainBranchName         = "main"
	LegacyMainBranchName          = "master"
)

func NormalizeDefaultMainBranch(name string) string {
	name = strings.TrimSpace(name)
	if name == LegacyMainBranchName {
		return LegacyMainBranchName
	}
	if name == "" {
		return DefaultMainBranchName
	}
	if isValidDefaultMainBranchName(name) {
		return name
	}
	return DefaultMainBranchName
}

func isValidDefaultMainBranchName(name string) bool {
	if name == "" || name == "." || strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".") {
		return false
	}
	if strings.Contains(name, "..") || strings.ContainsAny(name, "\\/:*?\"<>| ") {
		return false
	}
	if strings.HasSuffix(name, ".lock") || strings.HasSuffix(name, "/") {
		return false
	}
	return true
}

func NormalizeAppSettings(settings AppSettings) AppSettings {
	if settings.Theme != "dark" {
		settings.Theme = "light"
	}
	if settings.AutoRefreshIntervalSec < MinAutoRefreshIntervalSec {
		if settings.AutoRefreshIntervalSec <= 0 {
			settings.AutoRefreshIntervalSec = DefaultAutoRefreshIntervalSec
		} else {
			settings.AutoRefreshIntervalSec = MinAutoRefreshIntervalSec
		}
	}
	settings.DefaultMainBranch = NormalizeDefaultMainBranch(settings.DefaultMainBranch)
	return settings
}
