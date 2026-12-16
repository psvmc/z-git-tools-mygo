package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/z-git-tools/mygo/internal/diag"
)

func main() {
	// 单实例：已有实例在运行时，本次启动会把命令行转交给它，由它还原并激活窗口，
	// 随后直接退出（mygo 在 Windows 上会替本次启动把前台权限一并交出）。
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	if err := diag.Init(); err != nil {
		log.Printf("初始化诊断日志失败: %v", err)
	}
	diag.Logf("ZGit (MyGo) 启动 version=%s log=%s", Version, diag.Path())

	app := newApp()
	app.storeKeeper()
	app.loadSettings()
	app.loadRecent()
	mygo.App.OnSecondInstance(func([]string, string) { app.activateWindow() })

	mygo.App.WhenReady(func() {
		app.win = mygo.NewWindow(mygo.WindowOptions{
			Title:    WindowTitle,
			Width:    1280,
			Height:   720,
			MinWidth: 960, MinHeight: 600,
			StateKey: "zgit-mygo",
			// 隐藏原生标题栏与窗口按钮，由应用内的自绘标题栏统一绘制；
			// 保留系统阴影、圆角和可调整大小的边缘（包括上边缘）。
			TitleBarStyle:     mygo.TitleBarHidden,
			TitleBarHeight:    titleBarHeight,
			HideWindowButtons: true,
			Content:           ui.View(app.view),
		})
		app.winMaximized.Set(app.win.IsMaximized())
		app.win.OnMaximize(func() { app.ui(func() { app.winMaximized.Set(true) }) })
		app.win.OnUnmaximize(func() { app.ui(func() { app.winMaximized.Set(false) }) })
		// 会话恢复到首帧之后再跑：恢复标签要读若干仓库，放在窗口创建之后立即执行
		// 会把首帧一并拖住，窗口迟迟不出现。
		app.win.OnReadyToShow(func() { app.restoreSession() })
		go app.autoCheckUpdate()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// activateWindow 把已打开的窗口带回前台：最小化时还原，被隐藏时显示，
// 再请求焦点，让用户看到的就是再次打开的那个窗口。
func (a *App) activateWindow() {
	diag.Logf("再次启动：唤起已打开的应用窗口")
	mygo.App.Focus()
	if a.win == nil {
		return
	}
	if a.win.IsMinimized() {
		a.win.Restore()
	}
	if !a.win.IsVisible() {
		a.win.Show()
	}
	a.win.Focus()
}

func (a *App) restoreSession() {
	if a.store == nil {
		a.setActive(welcomeTabID)
		return
	}
	a.restoringSession = true
	// 恢复全部结束后再写回一次：同时丢掉已不存在的标签，并保留原激活项。
	defer func() {
		a.restoringSession = false
		a.persistTabs()
	}()
	paths, active := a.store.GetOpenTabs()
	restored := make([]*Tab, 0, len(paths))
	restoredPaths := make([]string, 0, len(paths))
	for _, p := range paths {
		// 恢复会话时静默跳过超出上限的标签，不弹出替换询问。
		if len(a.tabs.Peek()) >= maxRepoTabs {
			break
		}
		if t := a.restoreTabByPath(p); t != nil {
			restored = append(restored, t)
			restoredPaths = append(restoredPaths, t.Path)
		}
	}
	activeID := welcomeTabID
	if active != "" && a.findTab(active) != nil {
		activeID = active
	} else if len(restored) > 0 {
		activeID = restored[0].ID
	}
	a.setActive(activeID)
	if len(restoredPaths) > 0 {
		// 批量写最近仓库并只刷新一次界面；恢复期间避免逐标签写配置。
		_ = a.store.AddRecentRepos(restoredPaths)
		a.loadRecent()
	}
	// 仅活动标签自动 fetch，其余标签只读本地，避免启动时同时发起多个网络请求。
	for _, t := range restored {
		a.loadTabData(t, t.ID == activeID)
	}
}
