package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/z-git-tools/mygo/internal/config"
	"github.com/z-git-tools/mygo/internal/diag"
	gitpkg "github.com/z-git-tools/mygo/internal/git"
	"github.com/z-git-tools/mygo/internal/models"
)

// refreshMode 决定一次刷新读取多少信息。git 子进程开销主要在读取步骤上：
// 后台标签页只需要一个 status 进程，活动标签页才读历史、远程与标签。
type refreshMode int

const (
	// refreshStatusOnly 只读工作区状态与当前分支，用于非活动标签页的自动刷新。
	refreshStatusOnly refreshMode = iota
	// refreshWithBranches 额外读分支列表，用于批量同步与自动快进判断。
	refreshWithBranches
	// refreshWithDetails 额外读提交历史、远程与标签，用于活动标签页。
	refreshWithDetails
)

// refreshSnapshot 对应参考项目 services.RefreshTab：总是先 fetch，
// 然后按需自动快进、取仓库快照；详情只在 mode 要求时读取。
// logLimit 决定历史记录取多少条，保证滚动续载的结果不会被刷新截断。
func refreshSnapshot(path string, mode refreshMode, autoSync bool, logLimit int) models.RepoTabSnapshot {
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
	}

	setStatus := func(status gitpkg.RepoStatus) {
		snap.Repo, snap.Status = status.Repo, status.Status
		snap.CurrentBranch = status.Branch.BranchInfo()
	}

	repoStatus, err := gitpkg.GetRepoStatus(clean)
	if err != nil {
		snap.Error = err.Error()
		return snap
	}
	setStatus(repoStatus)

	if mode >= refreshWithBranches {
		if branches, err := gitpkg.GetBranches(clean); err == nil {
			snap.Branches = branches
		}
	}

	// 自动快进复用上面读到的仓库信息、状态与分支，不再重复读取；
	// 真的快进后状态与分支都变了，重读一次。
	if autoSync && fetchErr == nil && snap.Branches != nil {
		advanced, syncErr := gitpkg.FastForwardIfBehind(clean, snap.Repo, snap.Status, snap.Branches)
		if syncErr != nil {
			snap.SyncError = syncErr.Error()
		} else if advanced {
			if repoStatus, err := gitpkg.GetRepoStatus(clean); err == nil {
				setStatus(repoStatus)
			}
			if branches, err := gitpkg.GetBranches(clean); err == nil {
				snap.Branches = branches
			}
		}
	}

	if mode >= refreshWithDetails {
		loadSnapshotDetails(clean, logLimit, &snap)
	}
	return snap
}

// runSnapshotTask 并发执行一个只读取快照字段的 git 查询；子 goroutine 内同样兜底 recover。
func runSnapshotTask(wg *sync.WaitGroup, fn func()) {
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() { _ = recover() }()
		fn()
	}()
}

// loadSnapshotDetails 并发读取互不依赖的历史、远程与标签，缩短刷新耗时。
func loadSnapshotDetails(clean string, logLimit int, snap *models.RepoTabSnapshot) {
	var wg sync.WaitGroup
	runSnapshotTask(&wg, func() {
		snap.Commits, _ = gitpkg.GetLog(clean, logFetchLimit(logLimit))
	})
	runSnapshotTask(&wg, func() {
		snap.Remotes, _ = gitpkg.GetRemotes(clean)
	})
	runSnapshotTask(&wg, func() {
		snap.Tags, _ = gitpkg.GetTags(clean)
	})
	wg.Wait()
}

// refreshSnapshotLocal 只读本地仓库，不联网；用于自动刷新和后台标签页。
func refreshSnapshotLocal(path string, mode refreshMode, logLimit int) models.RepoTabSnapshot {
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

	repoStatus, err := gitpkg.GetRepoStatus(clean)
	if err != nil {
		snap.Error = err.Error()
		return snap
	}
	snap.Repo, snap.Status = repoStatus.Repo, repoStatus.Status
	snap.CurrentBranch = repoStatus.Branch.BranchInfo()

	// 当前分支列表与历史、远程、标签彼此独立，并发读取避免逐个等待 git 进程。
	var wg sync.WaitGroup
	if mode >= refreshWithBranches {
		runSnapshotTask(&wg, func() {
			snap.Branches, _ = gitpkg.GetBranches(clean)
		})
	}
	if mode >= refreshWithDetails {
		runSnapshotTask(&wg, func() {
			snap.Commits, _ = gitpkg.GetLog(clean, logFetchLimit(logLimit))
		})
		runSnapshotTask(&wg, func() {
			snap.Remotes, _ = gitpkg.GetRemotes(clean)
		})
		runSnapshotTask(&wg, func() {
			snap.Tags, _ = gitpkg.GetTags(clean)
		})
	}
	wg.Wait()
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
	a.loadTabData(t, true)
}

// restoreTabByPath 恢复会话时按路径建立标签，不做任何 git 调用：
// 名称取目录名，分支、改动等详情交给随后启动的后台刷新补齐。
// 恢复发生在窗口首帧之后，这里若逐个 OpenRepo（实测每个约 200ms），
// 标签栏与首个仓库要等全部仓库读完才可用。
func (a *App) restoreTabByPath(path string) *Tab {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	clean, err := filepath.Abs(path)
	if err != nil {
		return nil
	}
	if a.findTab(clean) != nil {
		return nil
	}
	if len(a.tabs.Peek()) >= maxRepoTabs {
		return nil
	}
	// 目录或 .git 已不存在时静默跳过，避免启动时弹出错误框。
	if info, err := os.Stat(clean); err != nil || !info.IsDir() || !gitpkg.IsGitRepo(clean) {
		return nil
	}
	info := models.RepoInfo{Path: clean, Name: filepath.Base(clean)}
	t := newTab(clean, info)
	t.Repo.Set(info)
	a.addTab(t, false)
	return t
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

func (a *App) loadTabData(t *Tab, autoSync bool) {
	a.refreshTabAsync(t, refreshWithDetails, autoSync, func() {
		user := gitpkg.GetGitUser(t.Path)
		t.GitUser.Set(user)
		a.setTabStatus(t, models.RepoTabSnapshot{
			Path: t.Path, Repo: t.Repo.Peek(), Status: t.Status.Peek(),
		})
	})
}

func (a *App) loadRecent() {
	a.recentGen++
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
// 检查按有限并发执行，最近列表在检查期间变化时丢弃旧结果并重跑。
func (a *App) refreshRecentStatus(feedback bool) {
	if a.recentBusy.Peek() {
		return
	}
	paths := append([]string(nil), a.recent.Peek()...)
	a.recentBusy.Set(true)
	a.recentGen++
	gen := a.recentGen
	go func() {
		out := make([]models.RecentRepoLocalStatus, len(paths))
		if len(paths) > 0 {
			const workers = 4
			n := workers
			if len(paths) < n {
				n = len(paths)
			}
			jobs := make(chan int)
			var wg sync.WaitGroup
			wg.Add(n)
			for w := 0; w < n; w++ {
				go func() {
					defer wg.Done()
					for i := range jobs {
						out[i] = recentLocalStatus(paths[i])
					}
				}()
			}
			for i := range paths {
				jobs <- i
			}
			close(jobs)
			wg.Wait()
		}
		a.ui(func() {
			if a.recentGen != gen {
				a.recentBusy.Set(false)
				a.refreshRecentStatus(feedback)
				return
			}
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
	// 克隆可能很慢：保留弹窗并显示内联进度，不锁住整个窗口。
	a.cloneBusy.Set(true)
	parent = strings.TrimSpace(parent)
	if parent != "" {
		if abs, err := filepath.Abs(parent); err == nil {
			parent = abs
		}
		if a.store != nil {
			_ = a.store.SetCloneParentDir(parent)
		}
	}
	target := parent
	if strings.TrimSpace(folder) != "" {
		target = filepath.Join(parent, strings.TrimSpace(folder))
	}
	a.runNetTask("正在克隆仓库…", func() {
		defer a.ui(func() { a.cloneBusy.Set(false) })
		info, err := gitpkg.Clone(url, target)
		a.ui(func() {
			if err != nil {
				a.showError(err)
				return
			}
			a.dialogClone.Set(false)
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

// httpsHostsOf 返回仓库所有远程里的 HTTPS 主机（去重并保持出现顺序），
// 供凭据弹窗让用户分别设置每个主机的凭据。
func httpsHostsOf(remotes []models.RemoteInfo) []string {
	var hosts []string
	seen := make(map[string]struct{}, len(remotes))
	for _, r := range remotes {
		host, ok := parseHTTPSHost(r.URL)
		if !ok {
			continue
		}
		if _, dup := seen[host]; dup {
			continue
		}
		seen[host] = struct{}{}
		hosts = append(hosts, host)
	}
	return hosts
}

// matchHTTPSHost 从错误信息里找出涉及的 HTTPS 主机；多个命中时取最长的，避免子域误匹配。
func matchHTTPSHost(errMsg string, hosts []string) string {
	lower := strings.ToLower(errMsg)
	best := ""
	for _, host := range hosts {
		if strings.Contains(lower, host) && len(host) > len(best) {
			best = host
		}
	}
	return best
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
		hosts := httpsHostsOf(t.Remotes.Peek())
		if len(hosts) > 0 {
			// 优先选中报错信息里出现的主机；无法识别时默认第一个。
			if a.openCredentialDialog(t, matchHTTPSHost(err.Error(), hosts), retry) {
				return
			}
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

func (a *App) openCredentialDialog(t *Tab, preferredHost string, retry func()) bool {
	if t == nil {
		return false
	}
	hosts := httpsHostsOf(t.Remotes.Peek())
	if len(hosts) == 0 {
		return false
	}
	selected := preferredHost
	if !slices.Contains(hosts, selected) {
		selected = hosts[0]
	}
	a.credHosts.Set(hosts)
	a.credHost.Set(selected)
	a.credRetry = retry
	a.credUser.Set("")
	a.credPass.Set("")
	a.credClearing.Set(false)
	a.dialogCredential.Set(true)
	return true
}

func (a *App) openCredentialDialogForActive() {
	t := a.active()
	if t == nil {
		return
	}
	if !a.openCredentialDialog(t, "", nil) {
		a.toast("当前仓库没有 HTTPS 远程地址")
	}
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
