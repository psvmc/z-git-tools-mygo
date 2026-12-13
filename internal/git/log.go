package git

import (
	"sort"
	"strconv"
	"strings"

	"github.com/z-git-tools/mygo/internal/models"
)

const fieldSep = "\x1f"

const logRecordSep = "\x00"

const logFormat = "%H%x1f%h%x1f%an%x1f%ae%x1f%cd%x1f%ct%x1f%B%x1f%P%x1f%D%x00"

func parseParents(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{}
	}
	parts := strings.Fields(raw)
	parents := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			parents = append(parents, part)
		}
	}
	return parents
}

func parseRefs(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{}
	}

	parts := strings.Split(raw, ", ")
	refs := make([]string, 0, len(parts))
	seen := make(map[string]struct{})

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" || part == "HEAD" {
			continue
		}
		if strings.HasPrefix(part, "HEAD -> ") {
			part = strings.TrimPrefix(part, "HEAD -> ")
		}
		if strings.HasPrefix(part, "tag: ") {
			part = strings.TrimPrefix(part, "tag: ")
		}
		if strings.HasSuffix(part, "/HEAD") {
			continue
		}
		part = normalizeRefName(part)
		if part == "" {
			continue
		}
		if _, ok := seen[part]; ok {
			continue
		}
		seen[part] = struct{}{}
		refs = append(refs, part)
	}
	return refs
}

func mergeRefs(existing, extra []string) []string {
	if len(extra) == 0 {
		return existing
	}
	seen := make(map[string]struct{}, len(existing)+len(extra))
	merged := make([]string, 0, len(existing)+len(extra))
	for _, ref := range existing {
		if _, ok := seen[ref]; ok {
			continue
		}
		seen[ref] = struct{}{}
		merged = append(merged, ref)
	}
	for _, ref := range extra {
		if _, ok := seen[ref]; ok {
			continue
		}
		seen[ref] = struct{}{}
		merged = append(merged, ref)
	}
	return merged
}

func normalizeRefName(ref string) string {
	ref = strings.TrimPrefix(ref, "refs/heads/")
	ref = strings.TrimPrefix(ref, "refs/tags/")
	if strings.HasPrefix(ref, "refs/remotes/") {
		ref = strings.TrimPrefix(ref, "refs/remotes/")
	}
	ref = strings.TrimPrefix(ref, "remotes/")
	if strings.HasSuffix(ref, "/HEAD") {
		return ""
	}
	return ref
}

func enrichCommitRefs(repoPath string, commits []models.CommitInfo) ([]models.CommitInfo, error) {
	output, err := Run(
		repoPath,
		"for-each-ref",
		"--format=%(objectname)"+fieldSep+"%(refname:short)",
		"refs/heads",
		"refs/remotes",
		"refs/tags",
	)
	if err != nil {
		return commits, err
	}

	refMap := make(map[string][]string)
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, fieldSep, 2)
		if len(parts) != 2 {
			continue
		}
		hash := parts[0]
		refName := normalizeRefName(parts[1])
		if refName == "" {
			continue
		}
		refMap[hash] = mergeRefs(refMap[hash], []string{refName})
	}

	for i, commit := range commits {
		if extras, ok := refMap[commit.Hash]; ok {
			commits[i].Refs = mergeRefs(commit.Refs, extras)
		}
	}
	return commits, nil
}

func parseLogOutput(output string) []models.CommitInfo {
	if output == "" {
		return []models.CommitInfo{}
	}

	commits := make([]models.CommitInfo, 0)
	for _, record := range strings.Split(output, logRecordSep) {
		record = strings.TrimSpace(record)
		if record == "" {
			continue
		}
		parts := strings.Split(record, fieldSep)
		if len(parts) != 9 {
			continue
		}
		dateUnix, _ := strconv.ParseInt(parts[5], 10, 64)
		commits = append(commits, models.CommitInfo{
			Hash:      parts[0],
			ShortHash: parts[1],
			Author:    parts[2],
			Email:     parts[3],
			Date:      parts[4],
			DateUnix:  dateUnix,
			Message:   strings.TrimRight(parts[6], "\n\r"),
			Parents:   parseParents(parts[7]),
			Refs:      parseRefs(parts[8]),
		})
	}
	return commits
}

func logArgs(limit int, extra ...string) []string {
	args := []string{
		"log",
		"--all",
		"--full-history",
		"--date-order",
		"--decorate=full",
		"--date=format:%Y-%m-%d %H:%M",
		"--pretty=format:" + logFormat,
	}
	if limit > 0 {
		args = append(args, "-n", strconv.Itoa(limit))
	}
	args = append(args, extra...)
	return args
}

func mergeCommitBatchOrdered(ordered *[]models.CommitInfo, indexByHash map[string]int, batch []models.CommitInfo) {
	for _, commit := range batch {
		if idx, ok := indexByHash[commit.Hash]; ok {
			(*ordered)[idx].Refs = mergeRefs((*ordered)[idx].Refs, commit.Refs)
			continue
		}
		indexByHash[commit.Hash] = len(*ordered)
		*ordered = append(*ordered, commit)
	}
}

func listBranchTips(repoPath string) ([]string, error) {
	output, err := Run(repoPath, "for-each-ref", "--format=%(refname)", "refs/heads", "refs/remotes")
	if err != nil {
		return nil, err
	}

	tips := make([]string, 0)
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasSuffix(line, "/HEAD") {
			continue
		}
		tips = append(tips, line)
	}
	return tips, nil
}

func sortCommitsByDateDesc(commits []models.CommitInfo) []models.CommitInfo {
	sort.SliceStable(commits, func(i, j int) bool {
		if commits[i].DateUnix != commits[j].DateUnix {
			return commits[i].DateUnix > commits[j].DateUnix
		}
		if commits[i].Date != commits[j].Date {
			return commits[i].Date > commits[j].Date
		}
		return false
	})
	return commits
}

func collectAllBranchCommits(repoPath string, limit int) ([]models.CommitInfo, error) {
	ordered := make([]models.CommitInfo, 0)
	indexByHash := make(map[string]int)

	mainOutput, err := Run(repoPath, logArgs(limit)...)
	if err != nil {
		return nil, err
	}
	mergeCommitBatchOrdered(&ordered, indexByHash, parseLogOutput(mainOutput))

	tips, err := listBranchTips(repoPath)
	if err != nil {
		return nil, err
	}

	perBranch := limit / 2
	if perBranch < 80 {
		perBranch = 80
	}

	for _, tip := range tips {
		branchOutput, err := Run(repoPath, logArgs(perBranch, tip)...)
		if err != nil {
			continue
		}
		mergeCommitBatchOrdered(&ordered, indexByHash, parseLogOutput(branchOutput))
	}

	ordered = sortCommitsByDateDesc(ordered)
	return enrichCommitRefs(repoPath, ordered)
}

func GetLog(repoPath string, limit int) ([]models.CommitInfo, error) {
	// 与 GetLogBrief 同一套按日期排序的 --all 日志，便于前端按 limit 递增分页
	return GetLogBrief(repoPath, limit)
}

// GetLogBrief returns recent commits with a single git log invocation.
// Used during batch refresh to avoid spawning one log process per branch tip.
func GetLogBrief(repoPath string, limit int) ([]models.CommitInfo, error) {
	if limit <= 0 {
		limit = 200
	}
	if !HasCommits(repoPath) {
		return []models.CommitInfo{}, nil
	}

	mainOutput, err := Run(repoPath, logArgs(limit)...)
	if err != nil {
		return nil, err
	}
	commits := parseLogOutput(mainOutput)
	return enrichCommitRefs(repoPath, commits)
}

func GetLogAuthors(repoPath string) ([]models.AuthorInfo, error) {
	if !HasCommits(repoPath) {
		return []models.AuthorInfo{}, nil
	}

	output, err := Run(repoPath, "log", "--format=%an|%ae")
	if err != nil {
		return nil, err
	}

	seen := make(map[string]struct{})
	authors := make([]models.AuthorInfo, 0)

	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 2)
		if len(parts) != 2 {
			continue
		}
		key := parts[0] + "|" + parts[1]
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		authors = append(authors, models.AuthorInfo{
			Name:  parts[0],
			Email: parts[1],
		})
	}

	return authors, nil
}

func logDateFilterArgs(sinceDate, untilDate string) []string {
	args := make([]string, 0, 2)
	if sinceDate != "" {
		args = append(args, "--since="+sinceDate+" 00:00:00")
	}
	if untilDate != "" {
		args = append(args, "--until="+untilDate+" 23:59:59")
	}
	return args
}

func GetLogFiltered(repoPath string, opts models.LogFilterOptions) ([]models.CommitInfo, error) {
	if !HasCommits(repoPath) {
		return []models.CommitInfo{}, nil
	}

	args := logArgs(0)
	args = append(args, logDateFilterArgs(opts.SinceDate, opts.UntilDate)...)

	output, err := Run(repoPath, args...)
	if err != nil {
		return nil, err
	}

	commits := parseLogOutput(output)
	if len(opts.Authors) == 0 {
		return commits, nil
	}

	// 选择值可能是 "Name|Email"（下拉框）或单独邮箱，统一按邮箱匹配。
	selected := make(map[string]struct{}, len(opts.Authors))
	for _, author := range opts.Authors {
		author = strings.TrimSpace(author)
		if author == "" {
			continue
		}
		email := author
		if i := strings.LastIndex(author, "|"); i >= 0 {
			email = author[i+1:]
		}
		if email = strings.ToLower(strings.TrimSpace(email)); email != "" {
			selected[email] = struct{}{}
		}
	}
	if len(selected) == 0 {
		return commits, nil
	}

	filtered := make([]models.CommitInfo, 0, len(commits))
	for _, commit := range commits {
		if _, ok := selected[strings.ToLower(strings.TrimSpace(commit.Email))]; ok {
			filtered = append(filtered, commit)
		}
	}
	return filtered, nil
}
