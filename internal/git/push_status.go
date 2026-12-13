package git

import (
	"strconv"
	"strings"
)

// UnpushedCommitCount returns commits on HEAD that are not on the configured upstream
// or any remote-tracking branch. Returns 0 when there is no remote or no commits.
func UnpushedCommitCount(repoPath string) int {
	if !HasCommits(repoPath) {
		return 0
	}

	remotes, err := GetRemotes(repoPath)
	if err != nil || len(remotes) == 0 {
		return 0
	}

	if upstream := RunOptional(repoPath, "rev-parse", "@{u}"); upstream != "" {
		if count, ok := parseRevListCount(RunOptional(repoPath, "rev-list", "--count", "@{u}..HEAD")); ok {
			return count
		}
	}

	if count, ok := parseRevListCount(RunOptional(repoPath, "rev-list", "--count", "HEAD", "--not", "--remotes")); ok {
		return count
	}

	return 0
}

func parseRevListCount(value string) (int, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, false
	}
	count, err := strconv.Atoi(value)
	if err != nil || count < 0 {
		return 0, false
	}
	return count, true
}
