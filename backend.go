package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/z-git-tools/mygo/internal/config"
	"github.com/z-git-tools/mygo/internal/diag"
	gitpkg "github.com/z-git-tools/mygo/internal/git"
	"github.com/z-git-tools/mygo/internal/models"
)

// refreshSnapshot 对应参考项目 services.RefreshTab：总是先 fetch，
// 然后按需自动快进、取仓库快照；详情只在 includeDetails 时读取。
// logLimit 决定历史记录取多少条，保证滚动续载的结果不会被刷新截断。
func refreshSnapshot(path string, includeDetails, autoSync bool, logLimit int) models.RepoTabSnapshot {
	snap := models.RepoTabSnapshot{}
	defer func() {
		if r := recover(); r != nil {
			snap = models.RepoTabSnapshot{Path: path, Error: fmt.Sprintf("刷新异常: %v", r)}
		}
	}()
	clean, err := filepath.Abs(path)
	if err != nil {
		snap.Path = path
		snap.Error = err.Error()
		return snap
	}
	snap.Path = clean
	if !gitpkg.IsGitRepo(clean) {
		snap.Error = "所选目录不是 Git 仓库"
		return snap
	}

	fetchErr := gitpkg.Fetch(clean)
	if fetchErr != nil {
		snap.FetchError = fetchErr.Error()
	} else if autoSync {
		if err := gitpkg.FastForwardCurrentBranchIfBehind(clean); err != nil {
			snap.SyncError = err.Error()
		}
	}

	repo, status, err := gitpkg.GetRepoSnapshot(clean)
	if err != nil {
		snap.Error = err.Error()
		return snap
	}
	snap.Repo, snap.Status = repo, status
	if branches, err := gitpkg.GetBranches(clean); err == nil {
		snap.Branches = branches
	}
	if includeDetails {
		snap.Commits, _ = gitpkg.GetLog(clean, logFetchLimit(logLimit))
		snap.Remotes, _ = gitpkg.GetRemotes(clean)
		snap.Tags, _ = gitpkg.GetTags(clean)
	}
	return snap
}

// refreshSnapshotLocal 只读本地仓库，不联网；用于自动刷新和后台标签页。
func refreshSnapshotLocal(path string, includeDetails bool, logLimit int) models.RepoTabSnapshot {
	snap := models.RepoTabSnapshot{}
	defer func() {
		if r := recover(); r != nil {
			snap = models.RepoTabSnapshot{Path: path, Error: fmt.Sprintf("刷新异常: %v", r)}
		}
	}()
	clean, err := filepath.Abs(path)
	if err != nil {
		snap.Path = path
		snap.Error = err.Error()
		return snap
	}
	snap.Path = clean
	repo, status, err := gitpkg.GetRepoSnapshot(clean)
	if err != nil {
		snap.Error = err.Error()
		return snap
	}
	snap.Repo, snap.Status = repo, status
	snap.Branches, _ = gitpkg.GetBranches(clean)
	if includeDetails {
		snap.Commits, _ = gitpkg.GetLog(clean, logFetchLimit(logLimit))
		snap.Remotes, _ = gitpkg.GetRemotes(clean)
		snap.Tags, _ = gitpkg.GetTags(clean)
	}
	return snap
}

func logFetchLimit(limit int) int {
	if limit < commitPageSize {
		return commitPageSize
	}
	return limit
}

func (a *App) openTabByPath(path string, activate bool) {
	if strings.TrimSpace(path) == "" {
		return
	}
	clean, err := filepath.Abs(path)
	if err != nil {
		a.showError(err)
		return
	}
	if t := a.findTab(clean); t != nil {
		a.setActive(t.ID)
		return
	}
	if len(a.tabs.Peek()) >= maxRepoTabs {
		a.askReplaceTab(clean)
		return
	}
	info, err := gitpkg.OpenRepo(clean)
	if err != nil {
		a.showError(err)
		return
	}
	t := newTab(info.Path, info)
	t.Repo.Set(info)
	a.addTab(t, activate)
	if a.store != nil {
		_ = a.store.AddRecentRepo(info.Path)
	}
	a.loadRecent()
	a.loadTabData(t)
}

// restoreTabByPath 恢复会话时按路径建立标签，不做任何 git 调用：
// 名称取目录名，分支、改动等详情交给随后启动的后台刷新补齐。
// 恢复发生在窗口首帧之后，这里若逐个 OpenRepo（实测每个约 200ms），
// 标签栏与首个仓库要等全部仓库读完才可用。
func (a *App) restoreTabByPath(path string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	clean, err := filepath.Abs(path)
	if err != nil {
		return
	}
	if a.findTab(clean) != nil {
		return
	}
	if len(a.tabs.Peek()) >= maxRepoTabs {
		return
	}
	// 目录或 .git 已不存在时静默跳过，避免启动时弹出错误框。
	if info, err := os.Stat(clean); err != nil || !info.IsDir() || !gitpkg.IsGitRepo(clean) {
		return
	}
	info := models.RepoInfo{Path: clean, Name: filepath.Base(clean)}
	t := newTab(clean, info)
	t.Repo.Set(info)
	a.addTab(t, false)
	if a.store != nil {
		_ = a.store.AddRecentRepo(clean)
	}
	a.loadRecent()
	a.loadTabData(t)
}

// askReplaceTab 在标签已满时询问替换哪一个：用户选中一个标签后关闭它，
// 再打开新仓库，避免只能直接拒绝打开。
func (a *App) askReplaceTab(path string) {
	a.replacePendingPath.Set(path)
	a.replaceTargetTab.Set("")
	a.dialogReplaceTab.Set(true)
}

// confirmReplaceTab 关闭选中的标签，然后打开挂起的新仓库。
func (a *App) confirmReplaceTab() {
	targetID := a.replaceTargetTab.Peek()
	path := a.replacePendingPath.Peek()
	a.dialogReplaceTab.Set(false)
	a.replaceTargetTab.Set("")
	a.replacePendingPath.Set("")
	if targetID == "" || path == "" {
		return
	}
	a.closeTab(targetID)
	a.openTabByPath(path, true)
}

func (a *App) loadTabData(t *Tab) {
	a.refreshTabAsync(t, true, true, func() {
		user := gitpkg.GetGitUser(t.Path)
		t.GitUser.Set(user)
		a.setTabStatus(t, models.RepoTabSnapshot{
			Path: t.Path, Repo: t.Repo.Peek(), Status: t.Status.Peek(),
		})
	})
}

func (a *App) loadRecent() {
	if a.store == nil {
		a.recent.Set([]string{})
		return
	}
	a.recent.Set(a.store.GetRecentRepos())
}

func (a *App) loadRecentStatus() {
	a.refreshRecentStatus(false)
}

// refreshRecentStatus 重新检查最近仓库的本地状态（改动、目录缺失）。
// feedback 为 true 时结束后给出提示，用于用户手动点主页「刷新」：
// 检查是后台进行的，状态没变化时否则看不出有没有刷新。
func (a *App) refreshRecentStatus(feedback bool) {
	if a.recentBusy.Peek() {
		return
	}
	paths := a.recent.Peek()
	a.recentBusy.Set(true)
	go func() {
		out := make([]models.RecentRepoLocalStatus, len(paths))
		for i, p := range paths {
			out[i] = recentLocalStatus(p)
		}
		a.ui(func() {
			a.recentStat.Set(out)
			a.recentBusy.Set(false)
			if feedback {
				a.toast("最近仓库状态已刷新")
			}
		})
	}()
}

func recentLocalStatus(path string) models.RecentRepoLocalStatus {
	res := models.RecentRepoLocalStatus{Path: path}
	info, err := os.Stat(path)
	if err != nil {
		res.Missing = true
		res.Error = "本地文件夹不存在"
		return res
	}
	if !info.IsDir() {
		res.Missing = true
		res.Error = "本地路径不是文件夹"
		return res
	}
	if !gitpkg.IsGitRepo(path) {
		res.Missing = true
		res.Error = "所选目录不是 Git 仓库"
		return res
	}
	dirty, err := gitpkg.HasLocalChanges(path)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	res.HasLocalChanges = dirty
	return res
}

// pickDirectory 打开系统目录选择框；在后台调用，结果回主线程。
func (a *App) pickDirectory(title string, fn func(string)) {
	go func() {
		dirs, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:    a.win,
			Title:     title,
			Directory: true,
		})
		if err != nil || len(dirs) == 0 {
			return
		}
		a.ui(func() { fn(dirs[0]) })
	}()
}

func (a *App) pickFile(title string, fn func(string)) {
	go func() {
		files, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: a.win,
			Title:  title,
		})
		if err != nil || len(files) == 0 {
			return
		}
		a.ui(func() { fn(files[0]) })
	}()
}

func (a *App) openRepositoryFlow() {
	a.pickDirectory("选择 Git 仓库目录", func(path string) {
		if gitpkg.IsGitRepo(path) {
			a.openTabByPath(path, true)
			return
		}
		go func() {
			res, err := mygo.Dialog.Message(mygo.MessageOptions{
				Parent:  a.win,
				Type:    mygo.MessageQuestion,
				Title:   "初始化仓库",
				Message: "所选目录不是 Git 仓库，是否在此目录初始化？",
				Buttons: []string{"初始化", "取消"},
			})
			if err != nil || res.Button != 0 {
				return
			}
			info, err := gitpkg.InitRepo(path)
			if err != nil {
				a.ui(func() { a.showError(err) })
				return
			}
			a.ui(func() {
				a.openTabByPath(info.Path, true)
			})
		}()
	})
}

func (a *App) cloneRepository(url, parent, folder string) {
	a.dialogClone.Set(false)
	target := parent
	if strings.TrimSpace(folder) != "" {
		target = filepath.Join(parent, strings.TrimSpace(folder))
	}
	a.withBusy("正在克隆仓库…", func() {
		info, err := gitpkg.Clone(url, target)
		a.ui(func() {
			if err != nil {
				a.showError(err)
				return
			}
			a.openTabByPath(info.Path, true)
			a.toast("克隆完成")
		})
	}, nil)
}

func (a *App) removeRecentRepo(path string) {
	if a.store != nil {
		_ = a.store.RemoveRecentRepo(path)
	}
	a.loadRecent()
}

func (a *App) initRepository(path string) {
	info, err := gitpkg.InitRepo(path)
	if err != nil {
		a.showError(err)
		return
	}
	a.openTabByPath(info.Path, true)
}

func (a *App) defaultDocumentsDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "Documents")
}

func (a *App) saveSettings(settings models.AppSettings) error {
	settings = models.NormalizeAppSettings(settings)
	if a.store != nil {
		if err := a.store.SaveAppSettings(settings.Theme, settings.DefaultEditor,
			settings.AutoRefreshIntervalSec, settings.DefaultMainBranch); err != nil {
			return err
		}
	}
	if err := gitpkg.SetGlobalInitDefaultBranch(settings.DefaultMainBranch); err != nil {
		return err
	}
	settings.GitGlobalInitDefaultBranch = gitpkg.GetGlobalInitDefaultBranch()
	a.applySettings(settings)
	a.resetAutoTimer()
	return nil
}

func (a *App) resetAutoTimer() {
	a.autoTimer.Set(false)
	a.autoTimer.Set(true)
}

func (a *App) storeKeeper() {
	store, err := configStore()
	if err != nil {
		diag.Logf("加载配置失败: %v", err)
		return
	}
	a.store = store
}

// configStore 抽出以便 main 初始化与错误记录。
func configStore() (*config.Store, error) {
	return config.NewStore()
}

// gitErrorKind 判断常见 git 错误类型，用于认证引导与推送被拒处理。
func gitErrorKind(msg string) string {
	lower := strings.ToLower(msg)
	for _, p := range []string{
		"authentication failed", "invalid credentials", "invalid username or password",
		"could not read username", "could not read password", "permission denied",
		"publickey", "host key verification failed", "bad credentials",
		"401", "403", "token", "credentials",
	} {
		if strings.Contains(lower, p) {
			return "auth"
		}
	}
	for _, p := range []string{
		"non-fast-forward", "fetch first", "updates were rejected",
		"rejected", "远程包含您本地没有的提交", "failed to push some refs",
	} {
		if strings.Contains(lower, p) {
			return "push-rejected"
		}
	}
	return ""
}

func httpsHostOf(remotes []models.RemoteInfo) (host string, isHTTPS bool) {
	for _, r := range remotes {
		if host, ok := parseHTTPSHost(r.URL); ok {
			return host, true
		}
	}
	return "", false
}

func parseHTTPSHost(url string) (string, bool) {
	u := strings.TrimSpace(url)
	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		return "", false
	}
	rest := u
	if i := strings.Index(rest, "://"); i >= 0 {
		rest = rest[i+3:]
	}
	if i := strings.IndexAny(rest, "/:"); i >= 0 {
		rest = rest[:i]
	}
	if rest == "" {
		return "", false
	}
	return strings.ToLower(rest), true
}

func (a *App) handleGitError(t *Tab, err error, retry func()) {
	if err == nil {
		return
	}
	kind := gitErrorKind(err.Error())
	switch kind {
	case "auth":
		host, ok := httpsHostOf(t.Remotes.Peek())
		if ok {
			a.credRetry = retry
			a.credHost.Set(host)
			a.credUser.Set("")
			a.credPass.Set("")
			a.credClearing.Set(false)
			a.dialogCredential.Set(true)
			return
		}
	case "push-rejected":
		if a.dialogPush.Peek() {
			a.dialogPush.Set(false)
		}
		if t == a.active() {
			t.View.Set("history")
			a.fetchAfterRejected(t)
		}
		a.toast("推送被拒绝：远程包含本地没有的提交，请先获取或拉取")
		return
	}
	a.showError(err)
}

func (a *App) fetchAfterRejected(t *Tab) {
	go func() {
		err := gitpkg.Fetch(t.Path)
		a.ui(func() {
			if err != nil {
				a.toast("获取失败: " + err.Error())
				return
			}
			a.refreshLocalAsync(t, nil)
		})
	}()
}

func (a *App) storeCredential(host, user, pass string) {
	a.dialogCredential.Set(false)
	retry := a.credRetry
	a.credRetry = nil
	a.withBusy("正在保存凭据…", func() {
		err := gitpkg.StoreHTTPCredential(host, user, pass)
		a.ui(func() {
			if err != nil {
				a.showError(err)
				return
			}
			a.toast("凭据已保存")
			if retry != nil {
				retry()
			}
		})
	}, nil)
}

func (a *App) openCredentialDialogForActive() {
	t := a.active()
	if t == nil {
		return
	}
	host, ok := httpsHostOf(t.Remotes.Peek())
	if !ok {
		a.toast("当前仓库没有 HTTPS 远程地址")
		return
	}
	a.credHost.Set(host)
	a.credUser.Set("")
	a.credPass.Set("")
	a.credClearing.Set(false)
	a.dialogCredential.Set(true)
}

func (a *App) copyText(text string) {
	if a.ctx != nil {
		a.ctx.WriteClipboard(text)
		a.toast("已复制")
	}
}

func (a *App) formatAgo(unix int64) string {
	if unix <= 0 {
		return ""
	}
	d := time.Since(time.Unix(unix, 0))
	if d < 0 {
		d = -d
	}
	switch {
	case d < time.Minute:
		return "刚刚"
	case d < time.Hour:
		return fmt.Sprintf("%d 分钟前", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d 小时前", int(d.Hours()))
	default:
		return fmt.Sprintf("%d 天前", int(d.Hours()/24))
	}
}
