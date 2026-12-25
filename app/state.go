package main

import (
	"fmt"
	"math"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/z-git-tools/mygo/internal/config"
	"github.com/z-git-tools/mygo/internal/diag"
	gitpkg "github.com/z-git-tools/mygo/internal/git"
	"github.com/z-git-tools/mygo/internal/models"
)

const (
	welcomeTabID         = "__welcome__"
	maxRepoTabs          = 6
	commitPageSize       = 200
	minAutoRefresh       = models.MinAutoRefreshIntervalSec
	largeFileLimit       = int64(1024 * 1024)
	largeFileVisibleRows = 8
	largeFileRowHeight   = 32
)

// Tab 是单个仓库标签页的完整状态。所有会变化的数据都放在信号中，
// 供界面绑定；git 操作在后台 goroutine 中执行，结果通过 window.Update 写回。
type Tab struct {
	ID   string
	Path string
	Name string

	Repo       *ui.Signal[models.RepoInfo]
	Status     *ui.Signal[models.WorkingTreeStatus]
	Branches   *ui.Signal[[]models.BranchInfo]
	Commits    *ui.Signal[[]models.CommitInfo]
	Remotes    *ui.Signal[[]models.RemoteInfo]
	Tags       *ui.Signal[[]models.TagInfo]
	Error      *ui.Signal[string]
	FetchError *ui.Signal[string]
	SyncError  *ui.Signal[string]
	GitUser    *ui.Signal[models.GitUserInfo]
	// FileSizes 记录暂存列表里不小于 1 MB 的文件在工作区的大小（字节），
	// 供文件名标黄并显示大小标签；只含大文件，其余文件查不到即正常大小。
	FileSizes *ui.Signal[map[string]int64]
	// fileSizeKey 是最近一次已计算或正在计算的文件路径集合签名，
	// 路径集合未变时跳过重复统计；fileSizeGen 丢弃过期的后台结果。
	fileSizeGen     uint64
	fileSizeKey     string
	fileSizePending string

	Draft            *ui.Signal[string]
	View             *ui.Signal[string] // status | history
	Filter           *ui.Signal[string]
	LogLimit         *ui.Signal[int]
	LogMore          *ui.Signal[bool] // 历史记录是否还有更多提交
	LoadingMore      *ui.Signal[bool]
	HistoryScroll    *ui.ScrollState
	Progress         *ui.Signal[float32]
	progressGen      uint64
	progressCancel   chan struct{}
	Loading          *ui.Signal[bool]
	Pulling          *ui.Signal[bool]
	Fetching         *ui.Signal[bool]
	Pushing          *ui.Signal[bool]
	AutoRefreshing   *ui.Signal[bool]
	Selected         *ui.Signal[map[string]bool]
	Locate           *ui.Signal[string]
	SelectedCommit   *ui.Signal[string]
	ExpandedBranches *ui.Signal[bool]
	ExpandedTags     *ui.Signal[bool]
	ExpandedRemotes  *ui.Signal[bool]
}

func newTab(path string, info models.RepoInfo) *Tab {
	name := info.Name
	if name == "" {
		name = filepath.Base(path)
	}
	return &Tab{
		ID:       path,
		Path:     path,
		Name:     name,
		Repo:     ui.NewSignal(models.RepoInfo{}),
		Status:   ui.NewSignalFunc(models.WorkingTreeStatus{}, nil),
		Branches: ui.NewSignalFunc([]models.BranchInfo{}, nil),
		Commits:  ui.NewSignalFunc([]models.CommitInfo{}, nil),
		Remotes:  ui.NewSignalFunc([]models.RemoteInfo{}, nil),
		Tags:     ui.NewSignalFunc([]models.TagInfo{}, nil),
		Error:    ui.NewSignal(""), FetchError: ui.NewSignal(""), SyncError: ui.NewSignal(""),
		FileSizes:        ui.NewSignalFunc(map[string]int64{}, nil),
		GitUser:          ui.NewSignal(models.GitUserInfo{}),
		Draft:            ui.NewSignal(""),
		View:             ui.NewSignal("status"),
		Filter:           ui.NewSignal(""),
		LogLimit:         ui.NewSignal(commitPageSize),
		LogMore:          ui.NewSignal(true),
		LoadingMore:      ui.NewSignal(false),
		HistoryScroll:    ui.NewScrollState(),
		Progress:         ui.NewSignal[float32](0),
		Loading:          ui.NewSignal(false),
		Pulling:          ui.NewSignal(false),
		Fetching:         ui.NewSignal(false),
		Pushing:          ui.NewSignal(false),
		AutoRefreshing:   ui.NewSignal(false),
		Selected:         ui.NewSignalFunc(map[string]bool{}, nil),
		Locate:           ui.NewSignal(""),
		SelectedCommit:   ui.NewSignal(""),
		ExpandedBranches: ui.NewSignal(true),
		ExpandedTags:     ui.NewSignal(false),
		ExpandedRemotes:  ui.NewSignal(false),
	}
}

type loadingState struct {
	Busy bool
	Msg  string
}

type batchProgress struct {
	Active  bool
	Current int
	Total   int
	Name    string
}

type batchFailure struct {
	Repo    string `json:"repo"`
	Message string `json:"message"`
}

type batchResult struct {
	Total         int
	Healthy       int
	RefreshFailed []batchFailure
	FetchFailed   []batchFailure
	SyncFailed    []batchFailure
	Inconsistent  []batchFailure
}

type diffRequest struct {
	Title   string
	Path    string
	Hash    string
	Staged  bool
	Loading bool
	Content string
	Err     string
}

type commitDetail struct {
	Hash    string
	Commit  models.CommitInfo
	Changes models.CommitChanges
	Loading bool
	Err     string
}

// App 是应用的全部状态与业务操作入口。
type App struct {
	win          *mygo.Window
	winMaximized *ui.Signal[bool]
	ctx          *ui.Context
	store        *config.Store
	// restoringSession 在启动恢复标签期间为 true，避免中途把未恢复完的
	// 标签列表和激活项写回配置。
	restoringSession bool

	tabs       *ui.Signal[[]*Tab]
	activeID   *ui.Signal[string]
	activeTab  *ui.Signal[*Tab]
	recent     *ui.Signal[[]string]
	recentStat *ui.Signal[[]models.RecentRepoLocalStatus]
	// recentBusy 表示主页「刷新」正在检查最近仓库的本地状态，用于按钮上的指示器。
	recentBusy *ui.Signal[bool]
	// recentGen 在最近仓库列表或检查轮次变化时递增，用于丢弃过期检查结果。
	recentGen    uint64
	tabNavScroll *ui.ScrollState
	settings     *ui.Signal[models.AppSettings]

	busy           *ui.Signal[bool]
	busyMsg        *ui.Signal[string]
	busySeq        uint64
	busyIDs        map[uint64]struct{}
	netBusy        *ui.Signal[bool]
	netMsg         *ui.Signal[string]
	netSeq         uint64
	netIDs         map[uint64]struct{}
	autoTimer      *ui.Signal[bool]
	autoRefreshing bool // 自动刷新进行中，避免定时器重入

	dialogClone          *ui.Signal[bool]
	cloneBusy            *ui.Signal[bool]
	cloneURL             *ui.Signal[string]
	cloneParent          *ui.Signal[string]
	cloneFolder          *ui.Signal[string]
	dialogPush           *ui.Signal[bool]
	pushRemote           *ui.Signal[string]
	pushBranches         *ui.Signal[[]models.PushBranchItem]
	pushTags             *ui.Signal[bool]
	pushForce            *ui.Signal[bool]
	pushBusy             *ui.Signal[bool]
	dialogRemoteSettings *ui.Signal[bool]
	dialogSysSettings    *ui.Signal[bool]
	sysTheme             *ui.Signal[string]
	sysEditor            *ui.Signal[string]
	sysInterval          *ui.Signal[string]
	dialogDefaultMain    *ui.Signal[bool]
	defaultMainDraft     *ui.Signal[string]
	defaultMainGlobal    *ui.Signal[string]
	dialogCommitLog      *ui.Signal[bool]
	logAuthors           *ui.Signal[[]models.AuthorInfo]
	logAuthor            *ui.Signal[string]
	logStart             *ui.Signal[string]
	logUntil             *ui.Signal[string]
	logText              *ui.Signal[string]
	logBusy              *ui.Signal[bool]
	dialogDiff           *ui.Signal[*diffRequest]
	diffGen              uint64
	dialogCommitDetail   *ui.Signal[*commitDetail]
	detailGen            uint64
	dialogCreateBranch   *ui.Signal[bool]
	branchName           *ui.Signal[string]
	branchAt             *ui.Signal[string] // 空表示当前 HEAD
	dialogRenameBranch   *ui.Signal[bool]
	renameOld            *ui.Signal[string]
	renameNew            *ui.Signal[string]
	dialogCreateTag      *ui.Signal[bool]
	tagName              *ui.Signal[string]
	tagMessage           *ui.Signal[string]
	tagAt                *ui.Signal[string]
	dialogDeleteTag      *ui.Signal[bool]
	deleteTagName        *ui.Signal[string]
	deleteTagRemote      *ui.Signal[bool]
	deleteTagRemotes     *ui.Signal[[]string]
	dialogDiscard        *ui.Signal[bool]
	discardSearch        *ui.Signal[string]
	discardSelected      *ui.Signal[map[string]bool]
	dialogReplaceTab     *ui.Signal[bool]
	replacePendingPath   *ui.Signal[string]
	replaceTargetTab     *ui.Signal[string]
	dialogTabOrder       *ui.Signal[bool]
	dialogGitUser        *ui.Signal[bool]
	gitUserName          *ui.Signal[string]
	gitUserEmail         *ui.Signal[string]
	dialogCredential     *ui.Signal[bool]
	credHosts            *ui.Signal[[]string]
	credHost             *ui.Signal[string]
	credUser             *ui.Signal[string]
	credPass             *ui.Signal[string]
	credClearing         *ui.Signal[bool]
	credRetry            func()
	dialogBatchResult    *ui.Signal[bool]
	batchResults         *ui.Signal[*batchResult]
	batchProg            *ui.Signal[batchProgress]
	dialogCommitPush     *ui.Signal[bool]
	commitPushStep       *ui.Signal[int]
	commitPushText       *ui.Signal[string]
	dialogLargeFiles     *ui.Signal[bool]
	largeFiles           *ui.Signal[[]models.StagedFileSize]
	largeFileConfirm     func()
	dialogError          *ui.Signal[bool]
	errorText            *ui.Signal[string]
	dialogUpdate         *ui.Signal[bool]
	updatePending        *ui.Signal[*updateInfo]
	updateBusy           *ui.Signal[bool]
	updateProg           *ui.Signal[updateProgress]
	pendingUpdate        *mygo.Update

	pushRows     []*pushRow
	remoteRows   *ui.Signal[[]*remoteRowState]
	remoteOrigin []models.RemoteInfo
}

type pushRow struct {
	local    string
	selected *ui.Signal[bool]
	remote   *ui.Signal[string]
	track    *ui.Signal[bool]
}

type remoteRowState struct {
	name     *ui.Signal[string]
	url      *ui.Signal[string]
	original string
	deleted  *ui.Signal[bool]
}

func newApp() *App {
	a := &App{
		winMaximized: ui.NewSignal(false),
		tabs:         ui.NewSignalFunc([]*Tab{}, nil),
		activeID:     ui.NewSignal(welcomeTabID),
		activeTab:    ui.NewSignal[*Tab](nil),
		recent:       ui.NewSignalFunc([]string{}, nil),
		recentStat:   ui.NewSignalFunc([]models.RecentRepoLocalStatus{}, nil),
		recentBusy:   ui.NewSignal(false),
		tabNavScroll: ui.NewScrollState(),
		settings:     ui.NewSignal(models.AppSettings{}),
		busy:         ui.NewSignal(false),
		busyMsg:      ui.NewSignal(""),
		busyIDs:      make(map[uint64]struct{}),
		netBusy:      ui.NewSignal(false),
		netMsg:       ui.NewSignal(""),
		netIDs:       make(map[uint64]struct{}),
		autoTimer:    ui.NewSignal(true),

		dialogClone:          ui.NewSignal(false),
		cloneBusy:            ui.NewSignal(false),
		cloneURL:             ui.NewSignal(""),
		cloneParent:          ui.NewSignal(""),
		cloneFolder:          ui.NewSignal(""),
		dialogPush:           ui.NewSignal(false),
		pushRemote:           ui.NewSignal(""),
		pushBranches:         ui.NewSignalFunc([]models.PushBranchItem{}, nil),
		pushTags:             ui.NewSignal(true),
		pushForce:            ui.NewSignal(false),
		pushBusy:             ui.NewSignal(false),
		dialogRemoteSettings: ui.NewSignal(false),
		dialogSysSettings:    ui.NewSignal(false),
		sysTheme:             ui.NewSignal("light"),
		sysEditor:            ui.NewSignal(""),
		sysInterval:          ui.NewSignal(fmt.Sprint(models.DefaultAutoRefreshIntervalSec)),
		dialogDefaultMain:    ui.NewSignal(false),
		defaultMainDraft:     ui.NewSignal(models.DefaultMainBranchName),
		defaultMainGlobal:    ui.NewSignal(""),
		dialogCommitLog:      ui.NewSignal(false),
		logAuthors:           ui.NewSignalFunc([]models.AuthorInfo{}, nil),
		logAuthor:            ui.NewSignal(""),
		logStart:             ui.NewSignal(""),
		logUntil:             ui.NewSignal(""),
		logText:              ui.NewSignal(""),
		logBusy:              ui.NewSignal(false),
		dialogDiff:           ui.NewSignal[*diffRequest](nil),
		dialogCommitDetail:   ui.NewSignal[*commitDetail](nil),
		dialogCreateBranch:   ui.NewSignal(false),
		branchName:           ui.NewSignal(""),
		branchAt:             ui.NewSignal(""),
		dialogRenameBranch:   ui.NewSignal(false),
		renameOld:            ui.NewSignal(""),
		renameNew:            ui.NewSignal(""),
		dialogCreateTag:      ui.NewSignal(false),
		tagName:              ui.NewSignal(""),
		tagMessage:           ui.NewSignal(""),
		tagAt:                ui.NewSignal(""),
		dialogDeleteTag:      ui.NewSignal(false),
		deleteTagName:        ui.NewSignal(""),
		deleteTagRemote:      ui.NewSignal(true),
		deleteTagRemotes:     ui.NewSignalFunc([]string{}, nil),
		dialogDiscard:        ui.NewSignal(false),
		discardSearch:        ui.NewSignal(""),
		discardSelected:      ui.NewSignalFunc(map[string]bool{}, nil),
		dialogReplaceTab:     ui.NewSignal(false),
		replacePendingPath:   ui.NewSignal(""),
		replaceTargetTab:     ui.NewSignal(""),
		dialogTabOrder:       ui.NewSignal(false),
		dialogGitUser:        ui.NewSignal(false),
		gitUserName:          ui.NewSignal(""),
		gitUserEmail:         ui.NewSignal(""),
		dialogCredential:     ui.NewSignal(false),
		credHosts:            ui.NewSignalFunc([]string{}, nil),
		credHost:             ui.NewSignal(""),
		credUser:             ui.NewSignal(""),
		credPass:             ui.NewSignal(""),
		credClearing:         ui.NewSignal(false),
		dialogBatchResult:    ui.NewSignal(false),
		batchResults:         ui.NewSignal[*batchResult](nil),
		batchProg:            ui.NewSignal(batchProgress{}),
		dialogCommitPush:     ui.NewSignal(false),
		commitPushStep:       ui.NewSignal(0),
		commitPushText:       ui.NewSignal(""),
		dialogLargeFiles:     ui.NewSignal(false),
		largeFiles:           ui.NewSignalFunc([]models.StagedFileSize{}, nil),
		remoteRows:           ui.NewSignalFunc([]*remoteRowState{}, nil),
		dialogError:          ui.NewSignal(false),
		errorText:            ui.NewSignal(""),
		dialogUpdate:         ui.NewSignal(false),
		updatePending:        ui.NewSignal[*updateInfo](nil),
		updateBusy:           ui.NewSignal(false),
		updateProg:           ui.NewSignal(updateProgress{}),
	}
	return a
}

func (a *App) active() *Tab { return a.activeTab.Peek() }

func (a *App) findTab(id string) *Tab {
	for _, t := range a.tabs.Peek() {
		if t.ID == id {
			return t
		}
	}
	return nil
}

func (a *App) setActive(id string) {
	prev := a.activeID.Peek()
	a.activeID.Set(id)
	if id == welcomeTabID {
		a.activeTab.Set(nil)
		// 每次切回主页自动检查一次最近仓库的本地状态；
		// 窗口尚未就绪时（启动早期）由视图的 Effect 首次检查。
		if prev != welcomeTabID && a.win != nil {
			a.refreshRecentStatus(false)
		}
	} else {
		a.activeTab.Set(a.findTab(id))
	}
	// 切到主页也保存（active 会存成空串），这样下次打开才与当前激活项一致。
	if prev != id {
		a.persistTabs()
	}
}

func (a *App) tabList() []*Tab { return a.tabs.Peek() }

func (a *App) addTab(t *Tab, activate bool) {
	list := a.tabs.Peek()
	for _, old := range list {
		if old.ID == t.ID {
			if activate {
				a.setActive(t.ID)
			}
			return
		}
	}
	list = append(list, t)
	a.tabs.Set(list)
	if activate {
		a.setActive(t.ID)
	}
	a.persistTabs()
}

func (a *App) closeTab(id string) {
	if id == welcomeTabID {
		return
	}
	list := a.tabs.Peek()
	var next []*Tab
	found := -1
	for i, t := range list {
		if t.ID == id {
			found = i
			continue
		}
		next = append(next, t)
	}
	if found < 0 {
		return
	}
	a.tabs.Set(next)
	if a.activeID.Peek() == id {
		if len(next) > 0 {
			idx := found
			if idx >= len(next) {
				idx = len(next) - 1
			}
			a.setActive(next[idx].ID)
		} else {
			a.setActive(welcomeTabID)
		}
	}
	a.persistTabs()
}

func (a *App) persistTabs() {
	if a.store == nil || a.restoringSession {
		return
	}
	var paths []string
	for _, t := range a.tabs.Peek() {
		paths = append(paths, t.Path)
	}
	active := a.activeID.Peek()
	if active == welcomeTabID {
		active = ""
	}
	_ = a.store.SaveOpenTabs(paths, active)
}

// toastTimeout 是提示信息的显示时长。mygo 默认 4 秒，对一句话的提示偏长，
// 这里统一收短，避免遮住界面又等太久。
const toastTimeout = 2 * time.Second

func (a *App) toast(msg string) {
	if a.ctx != nil {
		a.ctx.AddToast(ui.Toast{ID: msg, Title: msg, Timeout: toastTimeout})
	}
}

func (a *App) toastErr(err error) {
	if err == nil {
		return
	}
	if a.ctx != nil {
		a.ctx.AddToast(ui.Toast{ID: err.Error(), Title: err.Error(), Type: "error", Timeout: toastTimeout})
	}
}

func (a *App) ui(fn func()) {
	if a.win != nil {
		a.win.Update(fn)
	}
}

// runBackground 在后台执行 fn；panic 时记录诊断日志，回主线程执行 onPanic 收尾并弹出错误。
func (a *App) runBackground(name string, onPanic func(), fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				diag.Logf("后台任务异常(%s): %v", name, r)
				a.ui(func() {
					if onPanic != nil {
						onPanic()
					}
					a.showError(fmt.Errorf("%s失败：%v", name, r))
				})
			}
		}()
		fn()
	}()
}

func (a *App) goBackground(name string, fn func()) {
	a.runBackground(name, nil, fn)
}

// beginBusy 注册一次忙碌操作并返回唯一 id。必须在主线程调用；
// 只有对应 id 的 endBusy 才能关闭遮罩，避免并发操作互相清理。
func (a *App) beginBusy(msg string) uint64 {
	a.busySeq++
	id := a.busySeq
	if a.busyIDs == nil {
		a.busyIDs = make(map[uint64]struct{})
	}
	a.busyIDs[id] = struct{}{}
	a.busyMsg.Set(msg)
	a.busy.Set(true)
	return id
}

// endBusy 结束指定忙碌操作；最后一个操作结束时才关闭遮罩。必须在主线程调用。
func (a *App) endBusy(id uint64) {
	if _, ok := a.busyIDs[id]; !ok {
		return
	}
	delete(a.busyIDs, id)
	if len(a.busyIDs) == 0 {
		a.busy.Set(false)
	}
}

// withBusy 在后台执行 task，期间显示全局遮罩；结束后在主线程收尾。
// task 异常时也要关闭遮罩并给出错误提示，避免界面永久卡在遮罩上。
func (a *App) withBusy(msg string, task func(), done func()) {
	id := a.beginBusy(msg)
	a.runBackground(msg, func() { a.endBusy(id) }, func() {
		defer a.ui(func() { a.endBusy(id) })
		task()
		if done != nil {
			a.ui(done)
		}
	})
}

// beginNet 注册一次网络操作，显示非模态状态条（不遮住界面）。必须在主线程调用。
func (a *App) beginNet(msg string) uint64 {
	a.netSeq++
	id := a.netSeq
	if a.netIDs == nil {
		a.netIDs = make(map[uint64]struct{})
	}
	a.netIDs[id] = struct{}{}
	a.netMsg.Set(msg)
	a.netBusy.Set(true)
	return id
}

// endNet 结束指定网络操作；最后一个操作结束时隐藏状态条。必须在主线程调用。
func (a *App) endNet(id uint64) {
	if _, ok := a.netIDs[id]; !ok {
		return
	}
	delete(a.netIDs, id)
	if len(a.netIDs) == 0 {
		a.netBusy.Set(false)
	}
}

// runNetTask 后台执行网络任务，期间只显示非模态状态条，不锁住整个窗口。
func (a *App) runNetTask(msg string, task func(), done func()) {
	id := a.beginNet(msg)
	a.runBackground(msg, func() { a.endNet(id) }, func() {
		defer a.ui(func() { a.endNet(id) })
		task()
		if done != nil {
			a.ui(done)
		}
	})
}

func (a *App) showError(err error) {
	if err == nil {
		return
	}
	a.errorText.Set(err.Error())
	a.dialogError.Set(true)
}

func (a *App) hasRemote(t *Tab) bool {
	for _, r := range t.Remotes.Peek() {
		if strings.TrimSpace(r.URL) != "" {
			return true
		}
	}
	return false
}

func (a *App) currentBranch(t *Tab) string {
	return t.Repo.Peek().CurrentBranch
}

// hasPendingSubmit 与参考实现一致：工作区有改动，或当前分支与远程不一致。
func hasPendingSubmit(repo models.RepoInfo, st models.WorkingTreeStatus, branches []models.BranchInfo) bool {
	if repo.IsDirty || len(st.Conflicts) > 0 || len(st.Staged) > 0 || len(st.Unstaged) > 0 || len(st.Untracked) > 0 {
		return true
	}
	for _, b := range branches {
		if b.IsCurrent && (b.Ahead > 0 || b.Behind > 0) {
			return true
		}
	}
	return false
}

func pendingReasons(repo models.RepoInfo, st models.WorkingTreeStatus, branches []models.BranchInfo) string {
	var out []string
	if len(st.Conflicts) > 0 {
		out = append(out, fmt.Sprintf("有 %d 个冲突文件", len(st.Conflicts)))
	}
	if n := len(st.Staged) + len(st.Unstaged) + len(st.Untracked); n > 0 {
		out = append(out, fmt.Sprintf("有 %d 个文件未提交", n))
	}
	for _, b := range branches {
		if b.IsCurrent {
			if b.Ahead > 0 {
				out = append(out, fmt.Sprintf("有 %d 个提交未推送", b.Ahead))
			}
			if b.Behind > 0 {
				out = append(out, fmt.Sprintf("远程有 %d 个提交未拉取", b.Behind))
			}
		}
	}
	return strings.Join(out, "；")
}

func stagedChangeCount(st models.WorkingTreeStatus) int {
	n := len(st.Staged)
	for _, f := range st.Unstaged {
		if f.PartiallyStaged {
			n++
		}
	}
	return n
}

func changeCount(st models.WorkingTreeStatus) int {
	set := map[string]struct{}{}
	for _, list := range [][]models.FileChange{st.Staged, st.Unstaged, st.Untracked, st.Conflicts} {
		for _, f := range list {
			set[f.Path] = struct{}{}
		}
	}
	return len(set)
}

func sortedAuthors(list []models.AuthorInfo) []models.AuthorInfo {
	out := append([]models.AuthorInfo(nil), list...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].Email < out[j].Email
	})
	return out
}

// authorNameOf 是提交人选项 "Name|Email" 的显示名。
func authorNameOf(v string) string {
	if i := strings.LastIndex(v, "|"); i >= 0 {
		return v[:i]
	}
	return v
}

func fileStatusText(status string) string {
	switch status {
	case "modified":
		return "M"
	case "added":
		return "A"
	case "deleted":
		return "D"
	case "renamed":
		return "R"
	case "copied":
		return "C"
	case "conflict":
		return "!"
	case "untracked":
		return "?"
	default:
		return "?"
	}
}

func fileStatusLabel(status string) string {
	switch status {
	case "modified":
		return "已修改"
	case "added":
		return "已添加"
	case "deleted":
		return "已删除"
	case "renamed":
		return "已重命名"
	case "copied":
		return "已复制"
	case "conflict":
		return "冲突"
	case "untracked":
		return "未跟踪"
	default:
		return "已变更"
	}
}

var (
	graphColors = []s.Color{
		s.Hex("#22b8a8"), s.Hex("#3b82f6"), s.Hex("#f59e0b"), s.Hex("#ef4444"),
		s.Hex("#8b5cf6"), s.Hex("#ec4899"), s.Hex("#14b8a6"), s.Hex("#6366f1"),
	}
	// 每位作者三种颜色：底色、边框、文字。亮色用浅底深字，暗色换成半透明
	// 强调色 + 亮字，避免暗色主题里出现整片刺眼的白底胶囊。
	authorPalettes = [][3]s.Color{
		{s.LightDark(s.Hex("#eff6ff"), s.RGBA(59, 130, 246, 0.18)),
			s.LightDark(s.Hex("#bfdbfe"), s.RGBA(96, 165, 250, 0.36)),
			s.LightDark(s.Hex("#1d4ed8"), s.Hex("#93c5fd"))},
		{s.LightDark(s.Hex("#eef2ff"), s.RGBA(99, 102, 241, 0.18)),
			s.LightDark(s.Hex("#c7d2fe"), s.RGBA(129, 140, 248, 0.36)),
			s.LightDark(s.Hex("#4338ca"), s.Hex("#a5b4fc"))},
		{s.LightDark(s.Hex("#f5f3ff"), s.RGBA(139, 92, 246, 0.18)),
			s.LightDark(s.Hex("#ddd6fe"), s.RGBA(167, 139, 250, 0.36)),
			s.LightDark(s.Hex("#6d28d9"), s.Hex("#c4b5fd"))},
		{s.LightDark(s.Hex("#fdf4ff"), s.RGBA(217, 70, 239, 0.16)),
			s.LightDark(s.Hex("#f5d0fe"), s.RGBA(232, 121, 249, 0.34)),
			s.LightDark(s.Hex("#a21caf"), s.Hex("#f0abfc"))},
		{s.LightDark(s.Hex("#fff1f2"), s.RGBA(244, 63, 94, 0.16)),
			s.LightDark(s.Hex("#fecdd3"), s.RGBA(251, 113, 133, 0.34)),
			s.LightDark(s.Hex("#be123c"), s.Hex("#fda4af"))},
		{s.LightDark(s.Hex("#fff7ed"), s.RGBA(249, 115, 22, 0.16)),
			s.LightDark(s.Hex("#fed7aa"), s.RGBA(251, 146, 60, 0.34)),
			s.LightDark(s.Hex("#c2410c"), s.Hex("#fdba74"))},
		{s.LightDark(s.Hex("#fffbeb"), s.RGBA(245, 158, 11, 0.16)),
			s.LightDark(s.Hex("#fde68a"), s.RGBA(251, 191, 36, 0.34)),
			s.LightDark(s.Hex("#b45309"), s.Hex("#fcd34d"))},
		{s.LightDark(s.Hex("#ecfdf5"), s.RGBA(16, 185, 129, 0.16)),
			s.LightDark(s.Hex("#a7f3d0"), s.RGBA(52, 211, 153, 0.34)),
			s.LightDark(s.Hex("#047857"), s.Hex("#6ee7b7"))},
		{s.LightDark(s.Hex("#f0fdf4"), s.RGBA(34, 197, 94, 0.16)),
			s.LightDark(s.Hex("#bbf7d0"), s.RGBA(74, 222, 128, 0.34)),
			s.LightDark(s.Hex("#15803d"), s.Hex("#86efac"))},
		{s.LightDark(s.Hex("#f0f9ff"), s.RGBA(14, 165, 233, 0.16)),
			s.LightDark(s.Hex("#bae6fd"), s.RGBA(56, 189, 248, 0.34)),
			s.LightDark(s.Hex("#0369a1"), s.Hex("#7dd3fc"))},
		{s.LightDark(s.Hex("#ecfeff"), s.RGBA(6, 182, 212, 0.16)),
			s.LightDark(s.Hex("#a5f3fc"), s.RGBA(34, 211, 238, 0.34)),
			s.LightDark(s.Hex("#0e7490"), s.Hex("#67e8f9"))},
		{s.LightDark(s.Hex("#f8fafc"), s.RGBA(148, 163, 184, 0.14)),
			s.LightDark(s.Hex("#cbd5e1"), s.RGBA(148, 163, 184, 0.30)),
			s.LightDark(s.Hex("#475569"), s.Hex("#cbd5e1"))},
	}
	currentUserPalette = [3]s.Color{s.Hex("#22b8a8"), s.Hex("#1da396"), s.Hex("#ffffff")}
)

func authorPalette(name, email string, user models.GitUserInfo) [3]s.Color {
	normalize := func(v string) string {
		return strings.ToLower(strings.Trim(strings.TrimSpace(v), "\""))
	}
	if user.Email != "" || user.Name != "" {
		ue, un, ae, an := normalize(user.Email), normalize(user.Name), normalize(email), normalize(name)
		if ue != "" && ue == ae || un != "" && un == an {
			return currentUserPalette
		}
	}
	key := strings.ToLower(strings.TrimSpace(email))
	if key == "" {
		key = strings.ToLower(strings.TrimSpace(name))
	}
	var hash uint32
	for _, r := range key {
		hash = hash*31 + uint32(r)
	}
	return authorPalettes[int(hash%uint32(len(authorPalettes)))]
}

func shortDate(s string) string {
	if len(s) >= 16 {
		return s[:16]
	}
	return s
}

func branchDisplayName(name string) string {
	name = strings.TrimPrefix(name, "remotes/")
	name = strings.TrimPrefix(name, "refs/remotes/")
	name = strings.TrimPrefix(name, "refs/heads/")
	name = strings.TrimPrefix(name, "refs/tags/")
	return name
}

func formatRefLabel(ref string) string {
	ref = strings.TrimPrefix(ref, "HEAD -> ")
	ref = strings.TrimPrefix(ref, "tag: ")
	return branchDisplayName(ref)
}

// fileChangeRow 是文件列表中的一行。
type fileChangeRow struct {
	File   models.FileChange
	Staged bool
}

func (a *App) setTabStatus(t *Tab, snap models.RepoTabSnapshot) {
	t.Repo.Set(snap.Repo)
	t.Status.Set(snap.Status)
	if snap.Branches != nil {
		t.Branches.Set(snap.Branches)
	} else if snap.CurrentBranch != nil {
		if patched := patchCurrentBranch(t.Branches.Peek(), *snap.CurrentBranch); patched != nil {
			t.Branches.Set(patched)
		}
	}
	if snap.Commits != nil {
		t.Commits.Set(snap.Commits)
		t.LogMore.Set(len(snap.Commits) >= t.LogLimit.Peek())
	}
	if snap.Remotes != nil {
		t.Remotes.Set(snap.Remotes)
	}
	if snap.Tags != nil {
		t.Tags.Set(mergeTagRemotes(t.Tags.Peek(), snap.Tags))
	}
	t.Error.Set(snap.Error)
	t.FetchError.Set(snap.FetchError)
	t.SyncError.Set(snap.SyncError)
	a.loadFileSizes(t)
}

// patchCurrentBranch 用状态快照里的当前分支信息更新分支列表中的 ahead/behind。
// 非活动标签页的自动刷新不读分支列表，靠它保持标签上的「未推送」提示准确；
// 列表里找不到对应分支或数值没有变化时返回 nil，表示不需要写信号。
func patchCurrentBranch(list []models.BranchInfo, current models.BranchInfo) []models.BranchInfo {
	if len(list) == 0 || current.Name == "" {
		return nil
	}
	idx := -1
	for i := range list {
		if list[i].IsRemote || !list[i].IsCurrent || list[i].Name != current.Name {
			continue
		}
		idx = i
		break
	}
	if idx < 0 {
		return nil
	}
	if list[idx].Upstream == current.Upstream && list[idx].Ahead == current.Ahead && list[idx].Behind == current.Behind {
		return nil
	}
	out := make([]models.BranchInfo, len(list))
	copy(out, list)
	out[idx].Upstream = current.Upstream
	out[idx].Ahead = current.Ahead
	out[idx].Behind = current.Behind
	return out
}

// loadFileSizes 在后台统计列表里的文件在工作区的大小，只保留不小于 1 MB 的，
// 供文件列表把文件名标黄并显示大小。只对已列出的路径做 stat，不扫全仓库；
// 路径集合未变化时跳过重复统计，后台结果按序号丢弃过期写入，失败时保留上一次结果。
func (a *App) loadFileSizes(t *Tab) {
	if t == nil {
		return
	}
	st := t.Status.Peek()
	seen := make(map[string]struct{}, len(st.Staged)+len(st.Unstaged)+len(st.Untracked))
	paths := make([]string, 0, len(st.Staged)+len(st.Unstaged)+len(st.Untracked))
	for _, list := range [][]models.FileChange{st.Staged, st.Unstaged, st.Untracked} {
		for _, f := range list {
			if _, ok := seen[f.Path]; ok {
				continue
			}
			seen[f.Path] = struct{}{}
			paths = append(paths, f.Path)
		}
	}
	if len(paths) == 0 {
		t.fileSizeGen++
		t.fileSizeKey = ""
		t.fileSizePending = ""
		if len(t.FileSizes.Peek()) > 0 {
			t.FileSizes.Set(map[string]int64{})
		}
		return
	}
	sort.Strings(paths)
	key := strings.Join(paths, "\x00")
	if key == t.fileSizeKey || key == t.fileSizePending {
		return
	}
	t.fileSizeGen++
	gen := t.fileSizeGen
	t.fileSizePending = key
	repoPath := t.Path
	go func() {
		files, err := gitpkg.GetLargeWorktreeFiles(repoPath, paths, largeFileLimit)
		if err != nil {
			a.ui(func() {
				if t.fileSizeGen == gen && t.fileSizePending == key {
					t.fileSizePending = ""
				}
			})
			return
		}
		sizes := make(map[string]int64, len(files))
		for _, f := range files {
			sizes[f.Path] = f.Size
		}
		a.ui(func() {
			if t.fileSizeGen != gen {
				return
			}
			t.fileSizeKey = key
			t.fileSizePending = ""
			t.FileSizes.Set(sizes)
		})
	}()
}

// mergeTagRemotes 保留上一次已知的远程标签归属。GetTags 走 for-each-ref，
// 不含远程信息；远程信息是 ls-remote 异步补全的，若本地快照直接用新列表
// 覆盖，标签上的“远程”标记就会在下次自动刷新后消失。
func mergeTagRemotes(prev, next []models.TagInfo) []models.TagInfo {
	if len(prev) == 0 || len(next) == 0 {
		return next
	}
	known := make(map[string][]string, len(prev))
	for _, tag := range prev {
		if len(tag.Remotes) > 0 {
			known[tag.Name] = tag.Remotes
		}
	}
	if len(known) == 0 {
		return next
	}
	out := make([]models.TagInfo, len(next))
	copy(out, next)
	for i := range out {
		if len(out[i].Remotes) == 0 {
			out[i].Remotes = known[out[i].Name]
		}
	}
	return out
}

func (a *App) refreshTabAsync(t *Tab, mode refreshMode, autoSync bool, done func()) {
	if t == nil {
		return
	}
	if t.Loading.Peek() {
		if done != nil {
			go func() { a.ui(done) }()
		}
		return
	}
	// 历史记录条数在主线程取好，后台 goroutine 不再读信号。
	limit := t.LogLimit.Peek()
	t.Loading.Set(true)
	a.startProgress(t)
	go func() {
		defer func() {
			a.ui(func() {
				a.finishProgress(t)
				t.Loading.Set(false)
				if done != nil {
					done()
				}
			})
		}()
		snap := refreshSnapshot(t.Path, mode, autoSync, limit)
		a.ui(func() {
			a.setTabStatus(t, snap)
			if mode >= refreshWithDetails && snap.Error == "" && len(t.Tags.Peek()) > 0 && len(t.Remotes.Peek()) > 0 {
				a.enrichTagRemotes(t)
			}
		})
	}()
}

// enrichTagRemotes 异步读取远端标签索引，补全每个标签所在远程；失败不影响主流程。
func (a *App) enrichTagRemotes(t *Tab) {
	go func() {
		index, err := gitpkg.GetRemoteTagIndex(t.Path)
		if err != nil {
			return
		}
		a.ui(func() {
			cur := t.Tags.Peek()
			if len(cur) == 0 {
				return
			}
			next := make([]models.TagInfo, len(cur))
			copy(next, cur)
			for i := range next {
				next[i].Remotes = index[next[i].Name]
			}
			t.Tags.Set(next)
		})
	}()
}

func (a *App) refreshLocalAsync(t *Tab, done func()) {
	if t == nil {
		return
	}
	if t.Loading.Peek() {
		return
	}
	limit := t.LogLimit.Peek()
	t.Loading.Set(true)
	a.startProgress(t)
	go func() {
		defer a.ui(func() {
			a.finishProgress(t)
			t.Loading.Set(false)
		})
		snap := refreshSnapshotLocal(t.Path, refreshWithDetails, limit)
		a.ui(func() { a.setTabStatus(t, snap) })
	}()
}

// startProgress 让顶部进度条从 0 开始持续增长，刷新结束前不会到 100。
// 进度渐近上限 90，越往后增长越慢；所有信号写入都在主线程执行。
func (a *App) startProgress(t *Tab) {
	if t.progressCancel != nil {
		close(t.progressCancel)
		t.progressCancel = nil
	}
	t.progressGen++
	seq := t.progressGen
	t.Progress.Set(0)
	cancel := make(chan struct{})
	t.progressCancel = cancel
	go func() {
		// 约 60fps 更新，按经过时间计算渐近曲线，避免 100ms 一跳的卡顿感。
		ticker := time.NewTicker(16 * time.Millisecond)
		defer ticker.Stop()
		start := time.Now()
		var last float32
		for {
			select {
			case <-cancel:
				return
			case <-ticker.C:
				const (
					limit = 90.0
					tau   = 1.6 // 秒，时间常数
				)
				elapsed := time.Since(start).Seconds()
				p := float32(limit * (1 - math.Exp(-elapsed/tau)))
				if p == last {
					continue
				}
				last = p
				a.ui(func() {
					if t.progressGen == seq {
						t.Progress.Set(p)
					}
				})
			}
		}
	}()
}

// finishProgress 在刷新完成时把进度条立刻置为 100，短暂停留后归零。
func (a *App) finishProgress(t *Tab) {
	if t.progressCancel != nil {
		close(t.progressCancel)
		t.progressCancel = nil
	}
	seq := t.progressGen
	t.Progress.Set(100)
	go func() {
		time.Sleep(350 * time.Millisecond)
		a.ui(func() {
			if t.progressGen == seq {
				t.Progress.Set(0)
			}
		})
	}()
}

func (a *App) refreshAllTabs() {
	tabs := a.tabs.Peek()
	if len(tabs) == 0 {
		return
	}
	type target struct {
		tab  *Tab
		mode refreshMode
		// limit 与 activeID 在主线程取好，后台 goroutine 不再读信号。
		limit int
		name  string
	}
	activeID := a.activeID.Peek()
	targets := make([]target, 0, len(tabs))
	for _, t := range tabs {
		mode := refreshWithBranches
		if t.ID == activeID {
			mode = refreshWithDetails
		}
		targets = append(targets, target{tab: t, mode: mode, limit: t.LogLimit.Peek(), name: t.Name})
	}
	a.batchProg.Set(batchProgress{Active: true, Total: len(targets)})
	go func() {
		// refreshSnapshot 内部已有 recover；这里兜住循环与 UI 收尾之外的异常，
		// 保证任何情况下批量同步遮罩都会被关闭。
		defer func() {
			if r := recover(); r != nil {
				diag.Logf("批量同步异常: %v", r)
				a.ui(func() {
					a.batchProg.Set(batchProgress{})
					a.showError(fmt.Errorf("批量同步失败：%v", r))
				})
			}
		}()
		type outcome struct {
			tab  *Tab
			snap models.RepoTabSnapshot
		}
		results := make([]outcome, 0, len(targets))
		for i, target := range targets {
			a.ui(func() {
				a.batchProg.Set(batchProgress{Active: true, Current: i, Total: len(targets), Name: target.name})
			})
			snap := refreshSnapshot(target.tab.Path, target.mode, true, target.limit)
			results = append(results, outcome{tab: target.tab, snap: snap})
		}
		a.ui(func() {
			defer a.batchProg.Set(batchProgress{})
			res := &batchResult{Total: len(results)}
			failedRepos := 0
			for _, r := range results {
				a.setTabStatus(r.tab, r.snap)
				fail := func(list *[]batchFailure, msg string) {
					*list = append(*list, batchFailure{Repo: r.tab.Name, Message: msg})
				}
				if r.snap.Error != "" {
					fail(&res.RefreshFailed, r.snap.Error)
					failedRepos++
					continue
				}
				repoFailed := false
				if r.snap.FetchError != "" {
					fail(&res.FetchFailed, r.snap.FetchError)
					repoFailed = true
				}
				if r.snap.SyncError != "" {
					fail(&res.SyncFailed, r.snap.SyncError)
					repoFailed = true
				}
				if hasPendingSubmit(r.snap.Repo, r.snap.Status, r.snap.Branches) {
					msg := pendingReasons(r.snap.Repo, r.snap.Status, r.snap.Branches)
					if msg != "" {
						fail(&res.Inconsistent, msg)
						repoFailed = true
					}
				}
				if repoFailed {
					failedRepos++
				}
			}
			res.Healthy = res.Total - failedRepos
			if len(res.RefreshFailed)+len(res.FetchFailed)+len(res.SyncFailed)+len(res.Inconsistent) > 0 {
				a.batchResults.Set(res)
				a.dialogBatchResult.Set(true)
			} else {
				a.toast("所有仓库已是最新")
			}
		})
	}()
}

// autoRefresh 是定时自动刷新：活动标签页读完整详情，其余标签页只读状态与当前分支，
// 每个后台标签页只花一个 status 子进程，避免定时任务把机器拖慢。
func (a *App) autoRefresh() {
	if a.busy.Peek() || a.batchProg.Peek().Active || a.autoRefreshing {
		return
	}
	tabs := a.tabs.Peek()
	if len(tabs) == 0 {
		return
	}
	type target struct {
		tab   *Tab
		mode  refreshMode
		limit int
	}
	activeID := a.activeID.Peek()
	targets := make([]target, 0, len(tabs))
	for _, t := range tabs {
		// 正在刷新的标签页跳过，避免两轮刷新交错、旧快照覆盖新数据。
		if t.Loading.Peek() {
			continue
		}
		mode := refreshStatusOnly
		if t.ID == activeID {
			mode = refreshWithDetails
		}
		targets = append(targets, target{tab: t, mode: mode, limit: t.LogLimit.Peek()})
	}
	if len(targets) == 0 {
		return
	}
	for _, target := range targets {
		target.tab.AutoRefreshing.Set(true)
	}
	a.autoRefreshing = true
	go func() {
		defer func() {
			a.ui(func() {
				for _, target := range targets {
					target.tab.AutoRefreshing.Set(false)
				}
				a.autoRefreshing = false
			})
		}()
		for _, target := range targets {
			snap := refreshSnapshotLocal(target.tab.Path, target.mode, target.limit)
			a.ui(func() {
				a.setTabStatus(target.tab, snap)
				target.tab.AutoRefreshing.Set(false)
			})
		}
	}()
}

// syncTheme 按设置切换窗口主题，颜色取自参考项目 global.css / theme.ts。
func (a *App) syncTheme() {
	if a.ctx == nil {
		return
	}
	settings := a.settings.Peek()
	if settings.Theme == "dark" {
		t := *ui.DarkTheme()
		t.Background = s.Hex("#0f172a")
		t.Surface = s.Hex("#1e293b")
		t.SurfaceHover = s.RGBA(45, 212, 191, 0.08)
		t.SurfacePressed = s.RGBA(45, 212, 191, 0.12)
		t.Border = s.Hex("#334155")
		t.BorderStrong = s.Hex("#475569")
		t.Text = s.Hex("#f1f5f9")
		t.TextMuted = s.Hex("#94a3b8")
		t.Accent = s.Hex("#2dd4bf")
		t.AccentHover = s.Hex("#22b8a8")
		t.AccentPressed = s.Hex("#1da396")
		t.AccentText = s.Hex("#ffffff")
		t.Danger = s.Hex("#f87171")
		t.Warning = s.Hex("#fbbf24")
		t.Success = s.Hex("#4ade80")
		t.Selection = s.RGBA(45, 212, 191, 0.28)
		t.Focus = s.RGBA(45, 212, 191, 0.55)
		t.Radius = 8
		t.FontSize = 13
		a.ctx.SetTheme(&t)
		return
	}
	t := *ui.LightTheme()
	t.Background = s.Hex("#f5f7fa")
	t.Surface = s.Hex("#ffffff")
	t.SurfaceHover = s.RGBA(34, 184, 168, 0.06)
	t.SurfacePressed = s.RGBA(34, 184, 168, 0.10)
	t.Border = s.Hex("#e4e9f0")
	t.BorderStrong = s.Hex("#cbd5e1")
	t.Text = s.Hex("#1e293b")
	t.TextMuted = s.Hex("#64748b")
	t.Accent = s.Hex("#22b8a8")
	t.AccentHover = s.Hex("#1da396")
	t.AccentPressed = s.Hex("#189688")
	t.AccentText = s.Hex("#ffffff")
	t.Danger = s.Hex("#ef4444")
	t.Warning = s.Hex("#f59e0b")
	t.Success = s.Hex("#22c55e")
	t.Selection = s.RGBA(34, 184, 168, 0.28)
	t.Focus = s.RGBA(34, 184, 168, 0.55)
	t.Radius = 8
	t.FontSize = 13
	a.ctx.SetTheme(&t)
}

func (a *App) applySettings(settings models.AppSettings) {
	settings = models.NormalizeAppSettings(settings)
	a.settings.Set(settings)
	gitpkg.SetAppDefaultMainBranch(settings.DefaultMainBranch)
	a.syncTheme()
}

func (a *App) loadSettings() {
	settings := models.NormalizeAppSettings(models.AppSettings{})
	if a.store != nil {
		theme, editor, interval, branch := a.store.GetAppSettings()
		settings = models.NormalizeAppSettings(models.AppSettings{
			Theme: theme, DefaultEditor: editor,
			AutoRefreshIntervalSec: interval, DefaultMainBranch: branch,
		})
	}
	settings.GitGlobalInitDefaultBranch = gitpkg.GetGlobalInitDefaultBranch()
	a.applySettings(settings)
}
