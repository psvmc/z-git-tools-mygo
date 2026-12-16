package git

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/z-git-tools/mygo/internal/models"
)

const remoteNetworkTimeout = 120 * time.Second

// GetRemotes 读取仓库的远程列表。URL 是 git 解析后的有效地址（会应用
// url.<base>.insteadOf 改写，网络与凭据逻辑要用它）；ConfigURL 是配置里的原始地址，
// 供设置界面显示和保存，否则用户把地址改成 GitHub 后，界面又会显示回镜像地址。
func GetRemotes(repoPath string) ([]models.RemoteInfo, error) {
	output, err := Run(repoPath, "remote", "-v")
	if err != nil {
		return nil, err
	}

	type remoteEntry struct {
		fetchURL string
		pushURL  string
	}
	entries := make(map[string]*remoteEntry)
	order := make([]string, 0)

	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		name := parts[0]
		url := parts[1]
		entry, ok := entries[name]
		if !ok {
			entry = &remoteEntry{}
			entries[name] = entry
			order = append(order, name)
		}
		switch {
		case strings.HasSuffix(line, "(fetch)"):
			entry.fetchURL = url
		case strings.HasSuffix(line, "(push)"):
			entry.pushURL = url
		}
	}

	configURLs := remoteConfigURLs(repoPath)

	remotes := make([]models.RemoteInfo, 0, len(order))
	for _, name := range order {
		entry := entries[name]
		displayURL := entry.fetchURL
		if displayURL == "" {
			displayURL = entry.pushURL
		}
		configURL := configURLs[name]
		if configURL == "" {
			configURL = displayURL
		}
		remotes = append(remotes, models.RemoteInfo{
			Name:      name,
			URL:       displayURL,
			ConfigURL: configURL,
		})
	}

	return remotes, nil
}

// remoteConfigURLs 返回每个远程配置里的原始地址，不经 insteadOf 改写。
func remoteConfigURLs(repoPath string) map[string]string {
	urls := make(map[string]string)
	out := RunOptional(repoPath, "config", "--get-regexp", `^remote\..*\.url$`)
	for _, line := range strings.Split(out, "\n") {
		key, url, ok := strings.Cut(strings.TrimSpace(line), " ")
		if !ok {
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(key, "remote."), ".url")
		if _, seen := urls[name]; !seen {
			urls[name] = strings.TrimSpace(url)
		}
	}
	return urls
}

// ensureRemotePushURL aligns push URL with fetch URL when they diverge.
// Git uses pushurl for push when set; UI shows fetch URL, so sync before push.
func ensureRemotePushURL(repoPath, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}

	// 一次读取 fetch/push URL，避免常见场景下连开两个 git config。
	pattern := `^remote\.` + regexp.QuoteMeta(name) + `\.(url|pushurl)$`
	out := RunOptional(repoPath, "config", "--get-regexp", pattern)
	var fetchURL, pushURL string
	for _, line := range strings.Split(out, "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), " ")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		switch {
		case strings.HasSuffix(key, ".url"):
			fetchURL = value
		case strings.HasSuffix(key, ".pushurl"):
			pushURL = value
		}
	}
	if fetchURL == "" || pushURL == "" || pushURL == fetchURL {
		return nil
	}

	_, err := Run(repoPath, "remote", "set-url", "--push", name, fetchURL)
	return err
}

// readUpstream 返回当前分支的上游（如 origin/main）；无效时返回空串。
func readUpstream(repoPath string) string {
	upstream := RunOptional(repoPath, "rev-parse", "--abbrev-ref", "HEAD@{upstream}")
	if upstream == "" || strings.HasSuffix(upstream, "@{upstream}") {
		return ""
	}
	return upstream
}

func resolvePushRemote(repoPath string) string {
	if upstream := readUpstream(repoPath); upstream != "" {
		if remote, _, ok := strings.Cut(upstream, "/"); ok && remote != "" {
			return remote
		}
	}
	remotes, err := GetRemotes(repoPath)
	if err == nil && len(remotes) > 0 {
		return remotes[0].Name
	}
	return ""
}

func Fetch(repoPath string) error {
	_, err := RunWithTimeout(repoPath, remoteNetworkTimeout, "fetch", "--all", "--prune")
	if err == nil {
		InvalidateRemoteTagCache(repoPath)
	}
	return err
}

func Pull(repoPath string) error {
	_, err := RunWithTimeout(repoPath, remoteNetworkTimeout, "pull")
	if err == nil {
		InvalidateRemoteTagCache(repoPath)
	}
	return err
}

func Push(repoPath string) error {
	// 一次读取上游，并只获取一次 remotes，避免同一次推送里重复 rev-parse/config。
	upstream := readUpstream(repoPath)
	remote := ""
	if upstream != "" {
		if r, _, ok := strings.Cut(upstream, "/"); ok && r != "" {
			remote = r
		}
	}
	var remotes []models.RemoteInfo
	if remote == "" {
		if list, err := GetRemotes(repoPath); err == nil && len(list) > 0 {
			remotes = list
			remote = list[0].Name
		}
	}
	if remote != "" {
		if err := ensureRemotePushURL(repoPath, remote); err != nil {
			return err
		}
	}

	currentBranch := RunOptional(repoPath, "rev-parse", "--abbrev-ref", "HEAD")
	if currentBranch == "" {
		_, err := RunWithTimeout(repoPath, remoteNetworkTimeout, "push")
		return err
	}
	if upstream != "" {
		// 已有 upstream，直接推送。
		_, err := RunWithTimeout(repoPath, remoteNetworkTimeout, "push")
		return err
	}
	if len(remotes) == 0 {
		_, err := RunWithTimeout(repoPath, remoteNetworkTimeout, "push")
		return err
	}
	// 没有 upstream，使用第一个远程仓库并设置上游。
	_, err := RunWithTimeout(repoPath, remoteNetworkTimeout, "push", "--set-upstream", remotes[0].Name, currentBranch)
	return err
}

func PushWithOptions(repoPath string, opts models.PushOptions) error {
	if opts.Remote == "" {
		return fmt.Errorf("请选择远程仓库")
	}
	if len(opts.Branches) == 0 {
		return fmt.Errorf("请选择要推送的分支")
	}
	if err := ensureRemotePushURL(repoPath, opts.Remote); err != nil {
		return err
	}

	args := []string{"push"}
	if opts.Force {
		args = append(args, "--force-with-lease")
	}
	if opts.PushTags {
		args = append(args, "--tags")
	}

	trackCount := 0
	for _, branch := range opts.Branches {
		if branch.Track {
			trackCount++
		}
	}
	if trackCount == 1 {
		args = append(args, "-u")
	}

	args = append(args, opts.Remote)
	for _, branch := range opts.Branches {
		remoteBranch := branch.RemoteBranch
		if remoteBranch == "" {
			remoteBranch = branch.LocalBranch
		}
		if remoteBranch == branch.LocalBranch {
			args = append(args, branch.LocalBranch)
		} else {
			args = append(args, branch.LocalBranch+":"+remoteBranch)
		}
	}

	if _, err := RunWithTimeout(repoPath, remoteNetworkTimeout, args...); err != nil {
		return err
	}
	if opts.PushTags {
		InvalidateRemoteTagCache(repoPath)
	}

	if trackCount <= 1 {
		return nil
	}

	for _, branch := range opts.Branches {
		if !branch.Track {
			continue
		}
		remoteBranch := branch.RemoteBranch
		if remoteBranch == "" {
			remoteBranch = branch.LocalBranch
		}
		upstream := opts.Remote + "/" + remoteBranch
		if _, err := Run(repoPath, "branch", "--set-upstream-to="+upstream, branch.LocalBranch); err != nil {
			return err
		}
	}
	return nil
}

func AddRemote(repoPath, name, url string) error {
	_, err := Run(repoPath, "remote", "add", name, url)
	if err == nil {
		InvalidateRemoteTagCache(repoPath)
	}
	return err
}

func RemoveRemote(repoPath, name string) error {
	_, err := Run(repoPath, "remote", "remove", name)
	if err == nil {
		InvalidateRemoteTagCache(repoPath)
	}
	return err
}

func SetRemoteURL(repoPath, name, url string) error {
	if _, err := Run(repoPath, "remote", "set-url", name, url); err != nil {
		return err
	}
	InvalidateRemoteTagCache(repoPath)
	// 同步 push URL，避免仅修改 fetch 地址后推送仍走旧的 pushurl
	_, err := Run(repoPath, "remote", "set-url", "--push", name, url)
	return err
}
