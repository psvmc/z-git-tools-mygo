package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	gitpkg "github.com/z-git-tools/mygo/internal/git"
	"github.com/z-git-tools/mygo/internal/models"
	"github.com/z-git-tools/mygo/internal/shell"
)

// runAction 执行一次仓库操作：显示遮罩、后台运行、主线程处理结果并刷新。
func (a *App) runAction(t *Tab, label string, fn func(*Tab) error, success string) {
	a.runActionEx(t, true, label, fn, success)
}

// bulkActionBusyDelay 是批量暂存 / 取消暂存延迟显示遮罩的阈值：
// 少量文件瞬间完成时不闪现遮罩，大量文件耗时较久时才出现进度动画。
const bulkActionBusyDelay = 120 * time.Millisecond

// runActionEx 执行本地操作；showBusy 为 true 时立即显示全局遮罩。
func (a *App) runActionEx(t *Tab, showBusy bool, label string, fn func(*Tab) error, success string) {
	if t == nil {
		return
	}
	run := func() {
		err := fn(t)
		a.ui(func() {
			if err != nil {
				a.handleGitError(t, err, func() { a.runActionEx(t, showBusy, label, fn, success) })
				return
			}
			if success != "" {
				a.toast(success)
			}
			a.refreshLocalAsync(t, nil)
		})
	}
	if showBusy {
		a.withBusy(label, run, nil)
	} else {
		name := label
		if name == "" {
			name = "执行操作"
		}
		a.goBackground(name, run)
	}
}

func (a *App) runActionDelayedBusy(t *Tab, label string, fn func(*Tab) error, success string) {
	if t == nil {
		return
	}
	var finished atomic.Bool
	var busyID atomic.Uint64
	timer := time.AfterFunc(bulkActionBusyDelay, func() {
		if finished.Load() {
			return
		}
		a.ui(func() {
			// 后台任务可能刚完成，进入主线程后再确认一次，避免遮罩残留。
			if finished.Load() {
				return
			}
			id := a.beginBusy(label)
			busyID.Store(id)
			// beginBusy 与后台完成之间存在竞态：完成后再确认一次，
			// 已结束的任务不会留下遮罩。
			if finished.Load() {
				a.endBusy(id)
				busyID.Store(0)
			}
		})
	})
	endDelayedBusy := func() {
		if id := busyID.Load(); id != 0 {
			a.endBusy(id)
		}
	}
	run := func() {
		defer func() {
			finished.Store(true)
			timer.Stop()
			if id := busyID.Load(); id != 0 {
				a.ui(endDelayedBusy)
			}
		}()
		err := fn(t)
		a.ui(func() {
			endDelayedBusy()
			if err != nil {
				a.handleGitError(t, err, func() { a.runActionDelayedBusy(t, label, fn, success) })
				return
			}
			if success != "" {
				a.toast(success)
			}
			a.refreshLocalAsync(t, nil)
		})
	}
	a.runBackground(label, endDelayedBusy, run)
}

// runNetworkAction 执行网络操作：只显示非模态状态条，窗口保持可操作。
func (a *App) runNetworkAction(t *Tab, label string, fn func(*Tab) error, success string) {
	a.runNetworkActionBusy(t, label, fn, success, nil)
}

// runNetworkActionBusy 与 runNetworkAction 相同，但额外驱动一个按钮级忙碌信号，
// 让「获取」「推送」各自显示加载动画，不会互相串台。
func (a *App) runNetworkActionBusy(t *Tab, label string, fn func(*Tab) error, success string, busy *ui.Signal[bool]) {
	if t == nil {
		return
	}
	if busy != nil {
		busy.Set(true)
	}
	a.runNetTask(label, func() {
		defer func() {
			if busy != nil {
				a.ui(func() { busy.Set(false) })
			}
		}()
		err := gitpkg.RequireHTTPSCredentials(t.Path)
		if err == nil {
			err = fn(t)
		}
		a.ui(func() {
			if err != nil {
				a.handleGitError(t, err, func() { a.runNetworkActionBusy(t, label, fn, success, busy) })
				return
			}
			if success != "" {
				a.toast(success)
			}
			a.refreshLocalAsync(t, nil)
		})
	}, nil)
}

func (a *App) refreshActive(includeDetails bool) {
	t := a.active()
	if t == nil {
		return
	}
	mode := refreshWithBranches
	if includeDetails {
		mode = refreshWithDetails
	}
	a.refreshTabAsync(t, mode, false, nil)
}

// retryActive 重新获取并尝试自动同步当前仓库，用于错误提示条的重试。
func (a *App) retryActive() {
	t := a.active()
	if t == nil {
		return
	}
	a.refreshTabAsync(t, refreshWithDetails, true, nil)
}

func (a *App) doFetch(t *Tab) {
	if t == nil || t.Fetching.Peek() {
		return
	}
	a.runNetworkActionBusy(t, "正在获取远程更新…", func(t *Tab) error { return gitpkg.Fetch(t.Path) }, "获取完成", t.Fetching)
}

func (a *App) doPull(t *Tab) {
	if t == nil || t.Pulling.Peek() {
		return
	}
	t.Pulling.Set(true)
	// 拉取不显示全屏遮罩，改为按钮上的旋转指示器；完成后恢复并刷新本地状态。
	a.runBackground("拉取", func() { t.Pulling.Set(false) }, func() {
		err := gitpkg.RequireHTTPSCredentials(t.Path)
		if err == nil {
			err = gitpkg.Pull(t.Path)
		}
		a.ui(func() {
			t.Pulling.Set(false)
			if err != nil {
				a.handleGitError(t, err, func() { a.doPull(t) })
				return
			}
			a.toast("拉取完成")
			a.refreshLocalAsync(t, nil)
		})
	})
}

func (a *App) doPush(t *Tab) {
	if t == nil || t.Pushing.Peek() {
		return
	}
	a.runNetworkActionBusy(t, "正在推送…", func(t *Tab) error {
		return gitpkg.Push(t.Path)
	}, "推送完成", t.Pushing)
}

func (a *App) doFetchAfterPushRejected(t *Tab) {
	a.runNetworkAction(t, "正在获取…", func(t *Tab) error { return gitpkg.Fetch(t.Path) }, "获取完成")
}

// reloadCommitsMore 追加下一页历史记录；返回数少于请求数说明已全部加载。
func (a *App) reloadCommitsMore(t *Tab) {
	if t == nil || t.LoadingMore.Peek() || !t.LogMore.Peek() {
		return
	}
	prevLimit := t.LogLimit.Peek()
	prevLen := len(t.Commits.Peek())
	limit := prevLimit + commitPageSize
	t.LoadingMore.Set(true)
	go func() {
		commits, err := gitpkg.GetLog(t.Path, limit)
		a.ui(func() {
			t.LoadingMore.Set(false)
			if err != nil {
				a.toastErr(err)
				return
			}
			t.LogLimit.Set(limit)
			t.Commits.Set(commits)
			if len(commits) < limit || len(commits) <= prevLen {
				t.LogMore.Set(false)
			}
		})
	}()
}

// ---- 文件暂存 / 丢弃 ----

func (a *App) selectedFilePaths(t *Tab) []string {
	sel := t.Selected.Peek()
	var out []string
	for p, on := range sel {
		if on {
			out = append(out, p)
		}
	}
	return out
}

func (a *App) toggleFile(t *Tab, path string) {
	sel := t.Selected.Peek()
	next := make(map[string]bool, len(sel)+1)
	for k, v := range sel {
		next[k] = v
	}
	next[path] = !next[path]
	if !next[path] {
		delete(next, path)
	}
	t.Selected.Set(next)
}

// stageFiles 暂存指定文件；bulk 为 true 时（全部暂存）延迟显示遮罩，
// 文件多、耗时较久时出现进度动画，少量文件秒完成则不闪现遮罩。
func (a *App) stageFiles(t *Tab, paths []string, bulk bool) {
	if len(paths) == 0 {
		return
	}
	fn := func(t *Tab) error { return gitpkg.Stage(t.Path, paths) }
	msg := fmt.Sprintf("已暂存 %d 个文件", len(paths))
	if bulk {
		a.runActionDelayedBusy(t, fmt.Sprintf("正在暂存 %d 个文件…", len(paths)), fn, msg)
		return
	}
	a.runAction(t, "正在暂存…", fn, msg)
}

// unstageFiles 取消暂存指定文件；bulk 为 true 时（全部取消）同样使用延迟遮罩。
func (a *App) unstageFiles(t *Tab, paths []string, bulk bool) {
	if len(paths) == 0 {
		return
	}
	fn := func(t *Tab) error { return gitpkg.Unstage(t.Path, paths) }
	msg := fmt.Sprintf("已取消暂存 %d 个文件", len(paths))
	if bulk {
		a.runActionDelayedBusy(t, fmt.Sprintf("正在取消暂存 %d 个文件…", len(paths)), fn, msg)
		return
	}
	a.runAction(t, "正在取消暂存…", fn, msg)
}

func (a *App) stageSelectedOrAll(t *Tab, all bool) {
	var paths []string
	if all {
		st := t.Status.Peek()
		for _, f := range st.Unstaged {
			paths = append(paths, f.Path)
		}
		for _, f := range st.Untracked {
			paths = append(paths, f.Path)
		}
	} else {
		paths = a.selectedFilePaths(t)
	}
	if len(paths) == 0 {
		a.toast("请先选择文件")
		return
	}
	go func() {
		files, err := gitpkg.GetLargeWorktreeFiles(t.Path, paths, largeFileLimit)
		a.ui(func() {
			if err != nil || len(files) == 0 {
				a.stageFiles(t, paths, all)
				return
			}
			a.largeFiles.Set(files)
			a.largeFileConfirm = func() {
				a.dialogLargeFiles.Set(false)
				a.stageFiles(t, paths, all)
			}
			a.dialogLargeFiles.Set(true)
		})
	}()
}

func (a *App) unstageSelectedOrAll(t *Tab, all bool) {
	var paths []string
	if all {
		for _, f := range t.Status.Peek().Staged {
			paths = append(paths, f.Path)
		}
	} else {
		paths = a.selectedFilePaths(t)
	}
	if len(paths) == 0 {
		a.toast("请先选择文件")
		return
	}
	a.unstageFiles(t, paths, all)
}

func (a *App) openDiscardDialog(t *Tab) {
	candidates := 0
	if t != nil {
		candidates = len(t.Status.Peek().Unstaged) + len(t.Status.Peek().Untracked)
	}
	if candidates == 0 {
		a.toast("没有可丢弃的更改")
		return
	}
	a.discardSearch.Set("")
	a.discardSelected.Set(map[string]bool{})
	a.dialogDiscard.Set(true)
}

func (a *App) discardPaths(t *Tab, paths []string) {
	if len(paths) == 0 {
		return
	}
	a.runAction(t, "正在丢弃更改…", func(t *Tab) error {
		return gitpkg.DiscardChanges(t.Path, paths)
	}, fmt.Sprintf("已丢弃 %d 个文件的更改", len(paths)))
}

// ---- 提交 ----

func (a *App) commitActive(push bool) {
	t := a.active()
	if t == nil {
		return
	}
	st := t.Status.Peek()
	if len(st.Conflicts) > 0 {
		a.toast("存在未解决的冲突，请解决后暂存再提交")
		return
	}
	msg := strings.TrimSpace(t.Draft.Peek())
	if msg == "" && !t.Repo.Peek().IsMerging {
		a.toast("请输入提交信息")
		return
	}
	if stagedChangeCount(st) == 0 {
		a.toast("没有已暂存的更改")
		return
	}
	go func() {
		files, err := gitpkg.GetLargeStagedFiles(t.Path, largeFileLimit)
		a.ui(func() {
			if err != nil || len(files) == 0 {
				a.doCommit(t, msg, push)
				return
			}
			a.largeFiles.Set(files)
			a.largeFileConfirm = func() {
				a.dialogLargeFiles.Set(false)
				a.doCommit(t, msg, push)
			}
			a.dialogLargeFiles.Set(true)
		})
	}()
}

func (a *App) doCommit(t *Tab, msg string, push bool) {
	if !push {
		a.withBusy("正在提交…", func() {
			err := gitpkg.Commit(t.Path, msg)
			a.ui(func() {
				if err != nil {
					a.handleGitError(t, err, func() { a.doCommit(t, msg, false) })
					return
				}
				t.Draft.Set("")
				a.toast("提交成功")
				a.refreshLocalAsync(t, nil)
			})
		}, nil)
		return
	}
	a.dialogCommitPush.Set(true)
	a.commitPushStep.Set(0)
	a.commitPushText.Set("正在提交…")
	// 历史记录条数在主线程取好，后台 goroutine 不再读信号。
	limit := t.LogLimit.Peek()
	a.runBackground("提交并推送", func() { a.dialogCommitPush.Set(false) }, func() {
		err := gitpkg.Commit(t.Path, msg)
		a.ui(func() {
			if err != nil {
				a.dialogCommitPush.Set(false)
				a.handleGitError(t, err, func() { a.doCommit(t, msg, true) })
				return
			}
			a.commitPushStep.Set(1)
			a.commitPushText.Set("正在推送…")
		})
		if err != nil {
			return
		}
		if err := gitpkg.RequireHTTPSCredentials(t.Path); err != nil {
			a.ui(func() {
				a.dialogCommitPush.Set(false)
				a.handleGitError(t, err, func() { a.doCommitPushRetry(t, msg) })
			})
			return
		}
		pushErr := gitpkg.Push(t.Path)
		a.ui(func() {
			if pushErr != nil {
				a.dialogCommitPush.Set(false)
				a.handleGitError(t, pushErr, func() { a.doCommitPushRetry(t, msg) })
				return
			}
			a.commitPushStep.Set(2)
			a.commitPushText.Set("正在刷新…")
		})
		if pushErr != nil {
			return
		}
		snap := refreshSnapshotLocal(t.Path, refreshWithDetails, limit)
		a.ui(func() {
			a.setTabStatus(t, snap)
			a.dialogCommitPush.Set(false)
			t.Draft.Set("")
			a.toast("提交并推送成功")
		})
	})
}

// doCommitPushRetry 在提交已经成功后仅重试推送。
func (a *App) doCommitPushRetry(t *Tab, msg string) {
	a.dialogCommitPush.Set(true)
	a.commitPushStep.Set(1)
	a.commitPushText.Set("正在推送…")
	limit := t.LogLimit.Peek()
	a.runBackground("提交并推送", func() { a.dialogCommitPush.Set(false) }, func() {
		err := gitpkg.Push(t.Path)
		if err == nil {
			snap := refreshSnapshotLocal(t.Path, refreshWithDetails, limit)
			a.ui(func() {
				a.setTabStatus(t, snap)
				a.dialogCommitPush.Set(false)
				t.Draft.Set("")
				a.toast("提交并推送成功")
			})
			return
		}
		a.ui(func() {
			a.dialogCommitPush.Set(false)
			a.handleGitError(t, err, func() { a.doCommitPushRetry(t, msg) })
		})
	})
}

func (a *App) pushWithOptions(t *Tab, opts models.PushOptions) {
	a.dialogPush.Set(false)
	if t == nil || t.Pushing.Peek() {
		return
	}
	a.runNetworkActionBusy(t, "正在推送…", func(t *Tab) error {
		return gitpkg.PushWithOptions(t.Path, opts)
	}, "推送完成", t.Pushing)
}

// ---- 分支 ----

func (a *App) checkoutBranch(t *Tab, name string) {
	name = branchDisplayName(name)
	if name == "" || strings.HasSuffix(name, "/HEAD") {
		return
	}
	if t.Repo.Peek().IsDirty {
		a.toast("工作区有未提交的更改，请先处理")
		return
	}
	a.runAction(t, "正在切换分支…", func(t *Tab) error {
		return gitpkg.CheckoutBranch(t.Path, name)
	}, "已切换到分支 "+name)
}

func (a *App) openCreateBranch(t *Tab, at string) {
	a.branchName.Set("")
	a.branchAt.Set(at)
	a.dialogCreateBranch.Set(true)
}

func (a *App) createBranch(t *Tab, name, at string) {
	a.dialogCreateBranch.Set(false)
	if strings.TrimSpace(name) == "" {
		return
	}
	name = strings.TrimSpace(name)
	a.runAction(t, "正在创建分支…", func(t *Tab) error {
		if at != "" {
			return gitpkg.CreateBranchAt(t.Path, name, at)
		}
		return gitpkg.CreateBranch(t.Path, name)
	}, "已创建分支 "+name)
}

func (a *App) openRenameBranch(t *Tab, name string) {
	a.renameOld.Set(name)
	a.renameNew.Set(name)
	a.dialogRenameBranch.Set(true)
}

func (a *App) renameBranch(t *Tab, oldName, newName string) {
	a.dialogRenameBranch.Set(false)
	newName = strings.TrimSpace(newName)
	if newName == "" || newName == oldName {
		return
	}
	a.runAction(t, "正在重命名分支…", func(t *Tab) error {
		return gitpkg.RenameBranch(t.Path, oldName, newName)
	}, "分支已重命名")
}

func (a *App) confirmDeleteBranch(t *Tab, name string) {
	go func() {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: a.win, Type: mygo.MessageWarning, Title: "删除分支",
			Message: fmt.Sprintf("确定删除分支「%s」？", name),
			Detail:  "该操作不可恢复。", Buttons: []string{"删除", "取消"},
			DestructiveButtons: []int{0}, DefaultButton: 1, CancelButton: 1,
		})
		if err != nil || res.Button != 0 {
			return
		}
		a.ui(func() {
			a.runAction(t, "正在删除分支…", func(t *Tab) error {
				return gitpkg.DeleteBranch(t.Path, branchDisplayName(name))
			}, "分支已删除")
		})
	}()
}

func (a *App) confirmDeleteRemoteBranch(t *Tab, name string) {
	go func() {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: a.win, Type: mygo.MessageWarning, Title: "删除远程分支",
			Message: fmt.Sprintf("确定删除远程分支「%s」？", branchDisplayName(name)),
			Detail:  "将同时从远程仓库删除该分支。", Buttons: []string{"删除", "取消"},
			DestructiveButtons: []int{0}, DefaultButton: 1, CancelButton: 1,
		})
		if err != nil || res.Button != 0 {
			return
		}
		a.ui(func() {
			a.runNetworkAction(t, "正在删除远程分支…", func(t *Tab) error {
				return gitpkg.DeleteRemoteBranch(t.Path, name)
			}, "远程分支已删除")
		})
	}()
}

// ---- 标签 ----

func (a *App) openCreateTag(t *Tab, at string) {
	a.tagName.Set("")
	a.tagMessage.Set("")
	a.tagAt.Set(at)
	a.dialogCreateTag.Set(true)
}

func (a *App) createTag(t *Tab, name, message, at string) {
	a.dialogCreateTag.Set(false)
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	hasRemote := a.hasRemote(t)
	remoteName := ""
	if hasRemote && len(t.Remotes.Peek()) > 0 {
		remoteName = t.Remotes.Peek()[0].Name
	}
	label := "正在创建标签…"
	if hasRemote {
		label = "正在创建并推送标签…"
	}
	a.runNetTask(label, func() {
		var err error
		if at != "" {
			err = gitpkg.CreateTagAt(t.Path, name, message, at)
		} else {
			err = gitpkg.CreateTag(t.Path, name, message)
		}
		if err == nil && remoteName != "" {
			err = gitpkg.PushTag(t.Path, remoteName, name)
		}
		a.ui(func() {
			if err != nil {
				if remoteName != "" && gitErrorKind(err.Error()) == "" {
					a.showError(fmt.Errorf("标签已创建，但推送失败：%v", err))
				} else {
					a.handleGitError(t, err, func() {})
				}
				a.refreshLocalAsync(t, nil)
				return
			}
			if remoteName != "" {
				a.toast("已创建并推送标签 " + name)
			} else {
				a.toast("已创建标签 " + name)
			}
			a.refreshLocalAsync(t, nil)
		})
	}, nil)
}

func (a *App) openDeleteTag(t *Tab, name string) {
	a.deleteTagName.Set(name)
	a.deleteTagRemote.Set(true)
	a.deleteTagRemotes.Set(nil)
	a.dialogDeleteTag.Set(true)
	go func() {
		remotes, err := gitpkg.ListRemotesWithTag(t.Path, name)
		if err != nil {
			remotes = nil
		}
		a.ui(func() { a.deleteTagRemotes.Set(remotes) })
	}()
}

func (a *App) deleteTag(t *Tab, name string, remote bool) {
	a.dialogDeleteTag.Set(false)
	label := "正在删除标签…"
	if remote {
		label = "正在删除标签（含远端）…"
	}
	a.runNetTask(label, func() {
		err := gitpkg.DeleteTag(t.Path, name, remote)
		a.ui(func() {
			if err != nil {
				a.handleGitError(t, err, func() { a.deleteTag(t, name, remote) })
				return
			}
			a.toast(map[bool]string{true: "已删除标签（含远端）", false: "已删除标签"}[remote])
			a.refreshLocalAsync(t, nil)
		})
	}, nil)
}

func (a *App) pushTag(t *Tab, name string) {
	if len(t.Remotes.Peek()) == 0 {
		a.toast("暂无远程仓库，请先在设置中添加")
		return
	}
	remote := t.Remotes.Peek()[0].Name
	a.runNetworkAction(t, "正在推送标签…", func(t *Tab) error {
		return gitpkg.PushTag(t.Path, remote, name)
	}, "已推送标签 "+name)
}

// ---- 历史提交操作 ----

func (a *App) openCommitDetail(t *Tab, hash string) {
	if hash == "" {
		return
	}
	var detail models.CommitInfo
	for _, c := range t.Commits.Peek() {
		if c.Hash == hash {
			detail = c
			break
		}
	}
	a.detailGen++
	seq := a.detailGen
	// 弹窗先打开并显示加载态，加载期间整个界面仍可操作。
	a.dialogCommitDetail.Set(&commitDetail{Hash: hash, Commit: detail, Loading: true})
	a.goBackground("加载提交详情", func() {
		changes, err := gitpkg.GetCommitChanges(t.Path, hash)
		a.ui(func() {
			if a.detailGen != seq || a.dialogCommitDetail.Peek() == nil {
				return
			}
			d := &commitDetail{Hash: hash, Commit: detail, Changes: changes}
			if err != nil {
				d.Err = err.Error()
			}
			a.dialogCommitDetail.Set(d)
		})
	})
}

func (a *App) openDiff(path, hash string, staged, untracked bool, load func() (string, error)) {
	a.diffGen++
	seq := a.diffGen
	req := &diffRequest{Title: path, Path: path, Hash: hash, Staged: staged, Loading: true}
	a.dialogDiff.Set(req)
	a.goBackground("加载差异", func() {
		text, err := load()
		a.ui(func() {
			cur := a.dialogDiff.Peek()
			if a.diffGen != seq || cur == nil || cur.Path != path || cur.Hash != hash {
				return
			}
			next := &diffRequest{Title: path, Path: path, Hash: hash, Staged: staged, Content: text}
			if err != nil {
				next.Err = err.Error()
			}
			a.dialogDiff.Set(next)
		})
	})
}

func (a *App) openFileDiff(t *Tab, path string, staged, untracked bool) {
	if path == "" {
		return
	}
	a.openDiff(path, "", staged, untracked, func() (string, error) {
		return gitpkg.GetFileDiff(t.Path, path, staged, untracked)
	})
}

func (a *App) openCommitFileDiff(t *Tab, hash, path string) {
	a.openDiff(path, hash, false, false, func() (string, error) {
		return gitpkg.GetCommitFileDiff(t.Path, hash, path)
	})
}

func (a *App) mergeCommit(t *Tab, hash string) {
	go func() {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: a.win, Type: mygo.MessageQuestion, Title: "合并提交",
			Message: fmt.Sprintf("将提交 %s 合并到分支「%s」？", hash[:min(7, len(hash))], t.Repo.Peek().CurrentBranch),
			Buttons: []string{"合并", "取消"},
		})
		if err != nil || res.Button != 0 {
			return
		}
		a.ui(func() {
			a.runAction(t, "正在合并…", func(t *Tab) error {
				return gitpkg.MergeCommit(t.Path, hash)
			}, "合并完成")
		})
	}()
}

func (a *App) resetBranchTo(t *Tab, hash string) {
	go func() {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: a.win, Type: mygo.MessageWarning, Title: "重置分支",
			Message: fmt.Sprintf("将当前分支重置到提交 %s？", hash[:min(7, len(hash))]),
			Detail:  "这会丢弃工作区与暂存区中未提交的更改，且不可恢复。",
			Buttons: []string{"重置", "取消"}, DestructiveButtons: []int{0}, DefaultButton: 1, CancelButton: 1,
		})
		if err != nil || res.Button != 0 {
			return
		}
		a.ui(func() {
			a.runAction(t, "正在重置分支…", func(t *Tab) error {
				return gitpkg.ResetBranchTo(t.Path, hash)
			}, "分支已重置")
		})
	}()
}

func (a *App) checkoutCommit(t *Tab, hash string) {
	a.runAction(t, "正在检出提交…", func(t *Tab) error {
		return gitpkg.CheckoutCommit(t.Path, hash)
	}, "已检出提交")
}

// ---- 提交日志 ----

func (a *App) openCommitLog(t *Tab) {
	a.dialogCommitLog.Set(true)
	a.logText.Set("")
	a.logBusy.Set(false)
	now := time.Now()
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	monday := now.AddDate(0, 0, -(weekday - 1))
	a.logStart.Set(monday.Format("2006-01-02"))
	a.logUntil.Set(now.Format("2006-01-02"))
	a.logAuthor.Set("")
	go func() {
		authors, err := gitpkg.GetLogAuthors(t.Path)
		user := gitpkg.GetGitUser(t.Path)
		a.ui(func() {
			if err != nil {
				a.toastErr(err)
				a.viewCommitLog(t)
				return
			}
			authors = sortedAuthors(authors)
			a.logAuthors.Set(authors)
			if len(authors) == 0 {
				a.viewCommitLog(t)
				return
			}
			pick := authors[0]
			for _, au := range authors {
				if user.Email != "" && strings.EqualFold(au.Email, user.Email) {
					pick = au
					break
				}
				if user.Name != "" && au.Name == user.Name {
					pick = au
				}
			}
			a.logAuthor.Set(pick.Name + "|" + pick.Email)
			// 与参考项目一致：打开即按默认条件加载，改条件后也自动刷新。
			a.viewCommitLog(t)
		})
	}()
}

func (a *App) viewCommitLog(t *Tab) {
	if a.logStart.Peek() == "" || a.logUntil.Peek() == "" {
		a.toast("请选择时间区间")
		return
	}
	if a.logStart.Peek() > a.logUntil.Peek() {
		a.toast("开始日期不能晚于结束日期")
		return
	}
	author := a.logAuthor.Peek()
	opts := models.LogFilterOptions{SinceDate: a.logStart.Peek(), UntilDate: a.logUntil.Peek()}
	if author != "" {
		opts.Authors = []string{author}
	}
	a.logBusy.Set(true)
	go func() {
		commits, err := gitpkg.GetLogFiltered(t.Path, opts)
		a.ui(func() {
			a.logBusy.Set(false)
			if err != nil {
				a.toastErr(err)
				return
			}
			if len(commits) == 0 {
				a.logText.Set("所选条件下暂无提交记录。")
				return
			}
			var lines []string
			for _, c := range commits {
				if strings.TrimSpace(c.Message) == "" {
					continue
				}
				lines = append(lines, c.Message)
			}
			a.logText.Set(strings.Join(lines, "\n"))
		})
	}()
}

// ---- 远程仓库 ----

func (a *App) saveRemotes(t *Tab, add, remove, update []remoteEdit) {
	a.withBusy("正在保存远程仓库…", func() {
		var firstErr error
		for _, r := range remove {
			if err := gitpkg.RemoveRemote(t.Path, r.Name); err != nil && firstErr == nil {
				firstErr = err
			}
		}
		for _, r := range add {
			if err := gitpkg.AddRemote(t.Path, r.Name, r.URL); err != nil && firstErr == nil {
				firstErr = err
			}
		}
		for _, r := range update {
			if err := gitpkg.SetRemoteURL(t.Path, r.Name, r.URL); err != nil && firstErr == nil {
				firstErr = err
			}
		}
		a.ui(func() {
			if firstErr != nil {
				a.showError(firstErr)
			} else {
				a.toast("远程仓库已保存")
				a.dialogRemoteSettings.Set(false)
			}
			a.refreshLocalAsync(t, nil)
		})
	}, nil)
}

type remoteEdit struct {
	Name string
	URL  string
}

func (a *App) openInFolder(t *Tab) {
	if t == nil {
		return
	}
	if err := shell.OpenDirectory(t.Path); err != nil {
		a.showError(err)
	}
}

func (a *App) openFileInEditor(t *Tab, rel string) {
	settings := a.settings.Peek()
	file := filepath.Join(t.Path, filepath.FromSlash(rel))
	if err := shell.OpenFileInEditor(settings.DefaultEditor, file); err != nil {
		a.showError(err)
	}
}

func (a *App) copyPath(path string) {
	a.copyText(path)
}

func (a *App) openGitUserDialog(t *Tab) {
	name, email := "", ""
	if t != nil {
		u := t.GitUser.Peek()
		name, email = u.Name, u.Email
	}
	a.gitUserName.Set(name)
	a.gitUserEmail.Set(email)
	a.dialogGitUser.Set(true)
	go func() {
		u := gitpkg.GetGlobalGitUser()
		a.ui(func() {
			if u.Name != "" {
				a.gitUserName.Set(u.Name)
			}
			if u.Email != "" {
				a.gitUserEmail.Set(u.Email)
			}
		})
	}()
}

func (a *App) saveGitUser(name, email string) {
	name, email = strings.TrimSpace(name), strings.TrimSpace(email)
	if name == "" || email == "" {
		a.toast("请填写用户名和邮箱")
		return
	}
	a.dialogGitUser.Set(false)
	a.withBusy("正在保存 Git 用户信息…", func() {
		err := gitpkg.SetGlobalGitUser(name, email)
		a.ui(func() {
			if err != nil {
				a.showError(err)
				return
			}
			a.toast("Git 用户信息已保存")
			if t := a.active(); t != nil {
				a.refreshLocalAsync(t, nil)
			}
		})
	}, nil)
}

func (a *App) openCredentialManager() {
	if err := shell.OpenCredentialManager(); err != nil {
		a.showError(err)
	} else {
		a.toast("已打开系统凭据管理器")
	}
}

// autoRefreshIntervalChoices 是系统设置里允许直接点击切换的刷新间隔。
var autoRefreshIntervalChoices = []int{3, 5, 10, 30}

// normalizeAutoRefreshChoice 把历史配置里的任意秒数归入最接近的预设值。
func normalizeAutoRefreshChoice(sec int) int {
	if sec < models.MinAutoRefreshIntervalSec {
		return models.DefaultAutoRefreshIntervalSec
	}
	best := autoRefreshIntervalChoices[0]
	bestDiff := sec - best
	if bestDiff < 0 {
		bestDiff = -bestDiff
	}
	for _, value := range autoRefreshIntervalChoices[1:] {
		diff := sec - value
		if diff < 0 {
			diff = -diff
		}
		if diff < bestDiff {
			best, bestDiff = value, diff
		}
	}
	return best
}

func (a *App) systemSettingsDraft() {
	settings := a.settings.Peek()
	a.sysTheme.Set(settings.Theme)
	a.sysEditor.Set(settings.DefaultEditor)
	a.sysInterval.Set(fmt.Sprint(normalizeAutoRefreshChoice(settings.AutoRefreshIntervalSec)))
}

func (a *App) saveSystemSettings() {
	interval := models.DefaultAutoRefreshIntervalSec
	if n, err := strconv.Atoi(strings.TrimSpace(a.sysInterval.Peek())); err == nil {
		interval = normalizeAutoRefreshChoice(n)
	}
	settings := models.AppSettings{
		Theme:                  a.sysTheme.Peek(),
		DefaultEditor:          strings.TrimSpace(a.sysEditor.Peek()),
		AutoRefreshIntervalSec: interval,
		DefaultMainBranch:      a.settings.Peek().DefaultMainBranch,
	}
	if err := a.saveSettings(settings); err != nil {
		a.showError(err)
		return
	}
	a.dialogSysSettings.Set(false)
	a.toast("设置已保存")
}

func (a *App) openDefaultMainBranch() {
	a.defaultMainDraft.Set(a.settings.Peek().DefaultMainBranch)
	a.defaultMainGlobal.Set(gitpkg.GetGlobalInitDefaultBranch())
	a.dialogDefaultMain.Set(true)
}

func (a *App) saveDefaultMainBranch(branch string) {
	settings := a.settings.Peek()
	settings.DefaultMainBranch = branch
	if err := a.saveSettings(settings); err != nil {
		a.showError(err)
		return
	}
	a.dialogDefaultMain.Set(false)
	a.defaultMainGlobal.Set(gitpkg.GetGlobalInitDefaultBranch())
	a.toast("默认主分支已保存")
}

func (a *App) checkEditorPath() {
	a.pickFile("选择文件编辑器", func(path string) { a.sysEditor.Set(path) })
}

func (a *App) closeBatchResult(gotoRepo string) {
	a.dialogBatchResult.Set(false)
	if gotoRepo == "" {
		return
	}
	for _, t := range a.tabs.Peek() {
		if t.Name == gotoRepo {
			a.setActive(t.ID)
			return
		}
	}
}

func (a *App) cloneDialogDefaults() {
	a.cloneURL.Set("")
	parent := ""
	if a.store != nil {
		parent = a.store.GetCloneParentDir()
	}
	if strings.TrimSpace(parent) == "" {
		parent = a.defaultDocumentsDir()
	}
	a.cloneParent.Set(parent)
	a.cloneFolder.Set("")
	a.dialogClone.Set(true)
}

func (a *App) openPathPicker(title string, set func(string)) {
	a.pickDirectory(title, set)
}

func (a *App) osOpen(path string) {
	if err := shell.OpenDirectory(path); err != nil {
		a.showError(err)
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func (a *App) openPushDialog(t *Tab) {
	remotes := t.Remotes.Peek()
	if len(remotes) == 0 {
		a.toast("暂无远程仓库，请先在设置中添加")
		return
	}
	defaultRemote := remotes[0].Name
	for _, b := range t.Branches.Peek() {
		if b.IsCurrent && b.Upstream != "" {
			if i := strings.Index(b.Upstream, "/"); i > 0 {
				name := b.Upstream[:i]
				for _, r := range remotes {
					if r.Name == name {
						defaultRemote = name
						break
					}
				}
			}
			break
		}
	}
	a.pushRemote.Set(defaultRemote)
	a.pushTags.Set(true)
	a.pushForce.Set(false)
	a.pushRows = nil
	for _, b := range t.Branches.Peek() {
		if b.IsRemote {
			continue
		}
		remoteBranch := b.Name
		if b.Upstream != "" {
			parts := strings.SplitN(b.Upstream, "/", 2)
			if len(parts) == 2 && parts[0] == defaultRemote {
				remoteBranch = parts[1]
			}
		}
		a.pushRows = append(a.pushRows, &pushRow{
			local:    b.Name,
			selected: ui.NewSignal(b.IsCurrent),
			remote:   ui.NewSignal(remoteBranch),
			track:    ui.NewSignal(b.Name == strings.TrimSpace(remoteBranch)),
		})
	}
	a.dialogPush.Set(true)
}

func (a *App) pushSelections() []models.PushBranchItem {
	var out []models.PushBranchItem
	for _, r := range a.pushRows {
		if !r.selected.Peek() {
			continue
		}
		out = append(out, models.PushBranchItem{
			LocalBranch: r.local, RemoteBranch: strings.TrimSpace(r.remote.Peek()),
			Track: r.track.Peek(),
		})
	}
	return out
}

func (a *App) submitPush(t *Tab) {
	branches := a.pushSelections()
	if strings.TrimSpace(a.pushRemote.Peek()) == "" || len(branches) == 0 {
		a.toast("请选择远程与至少一个分支")
		return
	}
	a.pushWithOptions(t, models.PushOptions{
		Remote: a.pushRemote.Peek(), Branches: branches,
		PushTags: a.pushTags.Peek(), Force: a.pushForce.Peek(),
	})
}

func (a *App) openRemoteSettings(t *Tab) {
	a.remoteOrigin = append([]models.RemoteInfo(nil), t.Remotes.Peek()...)
	rows := make([]*remoteRowState, 0, len(t.Remotes.Peek()))
	for _, r := range t.Remotes.Peek() {
		rows = append(rows, &remoteRowState{
			name: ui.NewSignal(r.Name), url: ui.NewSignal(remoteConfigURL(r)),
			original: r.Name, deleted: ui.NewSignal(false),
		})
	}
	a.remoteRows.Set(rows)
	if len(rows) == 0 {
		a.addRemoteRow()
	}
	a.dialogRemoteSettings.Set(true)
}

func (a *App) addRemoteRow() {
	rows := a.remoteRows.Peek()
	name := "origin"
	if len(rows) > 0 {
		name = ""
	}
	rows = append(append([]*remoteRowState(nil), rows...), &remoteRowState{
		name: ui.NewSignal(name), url: ui.NewSignal(""), deleted: ui.NewSignal(false),
	})
	a.remoteRows.Set(rows)
}

func (a *App) saveRemoteRows(t *Tab) {
	orig := map[string]string{}
	for _, r := range a.remoteOrigin {
		orig[r.Name] = remoteConfigURL(r)
	}
	seen := map[string]bool{}
	var add, remove, update []remoteEdit
	for _, r := range a.remoteRows.Peek() {
		if r.deleted.Peek() {
			if r.original != "" && orig[r.original] != "" {
				remove = append(remove, remoteEdit{Name: r.original})
			}
			continue
		}
		name := strings.TrimSpace(r.name.Peek())
		url := strings.TrimSpace(r.url.Peek())
		if name == "" || url == "" {
			a.toast("远程名称与地址均不能为空")
			return
		}
		if seen[name] {
			a.toast("远程名称重复：" + name)
			return
		}
		seen[name] = true
		if r.original == "" {
			add = append(add, remoteEdit{Name: name, URL: url})
			continue
		}
		if oldURL, ok := orig[r.original]; ok {
			if oldURL != url {
				update = append(update, remoteEdit{Name: r.original, URL: url})
			}
			if r.original != name {
				remove = append(remove, remoteEdit{Name: r.original})
				add = append(add, remoteEdit{Name: name, URL: url})
			}
		}
	}
	a.saveRemotes(t, add, remove, update)
}

// remoteConfigURL 返回远程配置里的原始地址，缺失时退回 git 解析后的有效地址。
// 设置界面要显示和编辑原始值，否则被 url.<base>.insteadOf 改写过的地址会盖掉用户的修改。
func remoteConfigURL(r models.RemoteInfo) string {
	if u := strings.TrimSpace(r.ConfigURL); u != "" {
		return u
	}
	return r.URL
}
