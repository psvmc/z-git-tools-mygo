package git

import (
	"strings"
	"sync/atomic"
)

var appDefaultMainBranch atomic.Value // string

// SetAppDefaultMainBranch updates the branch name used for git init and branch fallbacks in this process.
func SetAppDefaultMainBranch(name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = DefaultBranch
	}
	appDefaultMainBranch.Store(name)
}

func resolvedDefaultMainBranch() string {
	if v, ok := appDefaultMainBranch.Load().(string); ok && v != "" {
		return v
	}
	return DefaultBranch
}
