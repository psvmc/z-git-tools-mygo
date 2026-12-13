package git

import "strings"

var appDefaultMainBranch = DefaultBranch

// SetAppDefaultMainBranch updates the branch name used for git init and branch fallbacks in this process.
func SetAppDefaultMainBranch(name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		appDefaultMainBranch = DefaultBranch
		return
	}
	appDefaultMainBranch = name
}

func resolvedDefaultMainBranch() string {
	if appDefaultMainBranch == "" {
		return DefaultBranch
	}
	return appDefaultMainBranch
}
