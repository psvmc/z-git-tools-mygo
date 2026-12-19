package main

import (
	"context"
	"fmt"
	"time"

	"github.com/egoist/mygo"
	"github.com/z-git-tools/mygo/internal/diag"
)

// 更新检测与安装，流程与参考项目 z-git-tools-wails 一致：
// 启动后静默检查一次，系统设置里可手动检查，发现新版本时弹窗展示
// 版本对比与更新日志，用户可以跳过该版本、稍后，或立即下载安装；
// 安装完成后应用自动重启。
const (
	updateCheckTimeout   = 30 * time.Second
	updateInstallTimeout = 10 * time.Minute
	updateAutoCheckDelay = 3 * time.Second
	updateProgressStep   = int64(256 << 10)
)

// updateInfo 是弹窗展示的新版本信息；安装用的 mygo.Update 另存在 App 上。
type updateInfo struct {
	Version string
	Notes   string
	Date    time.Time
}

// updateProgress 是下载进度：Ready 为 false 时表示正在准备。
type updateProgress struct {
	Ready bool
	Done  int64
	Total int64
}

// autoCheckUpdate 在启动后静默检测一次新版本，失败不打扰用户。
func (a *App) autoCheckUpdate() {
	time.Sleep(updateAutoCheckDelay)
	a.checkUpdate(false)
}

// checkUpdate 检测新版本。manual 为 true 表示用户主动检查，结果与失败都会反馈。
func (a *App) checkUpdate(manual bool) {
	if !mygo.Updater.Enabled() {
		if manual {
			a.toast("当前版本不支持自动更新，请到 GitHub Releases 下载新版本")
		}
		return
	}
	var busyID uint64
	if manual {
		busyID = a.beginBusy("正在检查更新…")
	}
	endBusy := func() {
		if busyID != 0 {
			a.endBusy(busyID)
		}
	}
	a.runBackground("检查更新", endBusy, func() {
		ctx, cancel := context.WithTimeout(context.Background(), updateCheckTimeout)
		defer cancel()
		up, err := mygo.Updater.Check(ctx)
		a.ui(func() {
			endBusy()
			if err != nil {
				diag.Logf("检查更新失败: %v", err)
				if manual {
					a.showError(fmt.Errorf("检查更新失败：%w", err))
				}
				return
			}
			if up == nil {
				if manual {
					a.toast("已是最新版本（v" + Version + "）")
				}
				return
			}
			if skipped := a.skippedUpdateVersion(); skipped != "" && skipped == up.Version {
				if manual {
					a.toast("v" + up.Version + " 已跳过，不再提醒")
				}
				return
			}
			a.pendingUpdate = up
			a.updatePending.Set(&updateInfo{Version: up.Version, Notes: up.Notes, Date: up.Date})
			a.dialogUpdate.Set(true)
		})
	})
}

// skippedUpdateVersion 返回用户上次跳过的版本。
func (a *App) skippedUpdateVersion() string {
	if a.store == nil {
		return ""
	}
	return a.store.GetSkippedUpdateVersion()
}

// skipUpdate 跳过当前提醒的版本，之后不再提示该版本。
func (a *App) skipUpdate() {
	info := a.updatePending.Get()
	a.dialogUpdate.Set(false)
	if info == nil {
		return
	}
	if a.store != nil {
		if err := a.store.SetSkippedUpdateVersion(info.Version); err != nil {
			a.showError(err)
			return
		}
	}
	a.toast("已跳过 v" + info.Version + "，该版本不再提醒")
}

// installUpdate 下载并安装已检测到的更新，完成后重启应用。
func (a *App) installUpdate() {
	up := a.pendingUpdate
	a.dialogUpdate.Set(false)
	if up == nil {
		return
	}
	a.updateProg.Set(updateProgress{})
	a.updateBusy.Set(true)
	a.runBackground("安装更新", func() { a.updateBusy.Set(false) }, func() {
		ctx, cancel := context.WithTimeout(context.Background(), updateInstallTimeout)
		defer cancel()
		var last int64
		err := up.Install(ctx, func(done, total int64) {
			if done != total && done-last < updateProgressStep {
				return
			}
			last = done
			a.ui(func() { a.updateProg.Set(updateProgress{Ready: true, Done: done, Total: total}) })
		})
		if err != nil {
			diag.Logf("安装更新失败: %v", err)
			a.ui(func() {
				a.updateBusy.Set(false)
				a.showError(fmt.Errorf("安装更新失败：%w\n可到 GitHub Releases 手动下载安装包", err))
			})
			return
		}
		diag.Logf("更新已安装，重启应用")
		a.ui(func() { a.updateBusy.Set(false) })
		mygo.App.Relaunch()
	})
}
