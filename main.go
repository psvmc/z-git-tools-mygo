package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/z-git-tools/mygo/internal/diag"
)

func main() {
	if err := diag.Init(); err != nil {
		log.Printf("初始化诊断日志失败: %v", err)
	}
	diag.Logf("ZGit (MyGo) 启动 version=%s log=%s", Version, diag.Path())

	app := newApp()
	app.storeKeeper()
	app.loadSettings()
	app.loadRecent()

	mygo.App.WhenReady(func() {
		app.win = mygo.NewWindow(mygo.WindowOptions{
			Title:    WindowTitle,
			Width:    1280,
			Height:   720,
			MinWidth: 960, MinHeight: 600,
			StateKey: "zgit-mygo",
			Content:  ui.View(app.view),
		})
		app.restoreSession()
		go app.autoCheckUpdate()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (a *App) restoreSession() {
	if a.store == nil {
		a.setActive(welcomeTabID)
		return
	}
	paths, active := a.store.GetOpenTabs()
	for _, p := range paths {
		// 恢复会话时静默跳过超出上限的标签，不弹出替换询问。
		if len(a.tabs.Peek()) >= maxRepoTabs {
			break
		}
		a.openTabByPath(p, false)
	}
	if active != "" && a.findTab(active) != nil {
		a.setActive(active)
		return
	}
	if len(a.tabs.Peek()) > 0 {
		a.setActive(a.tabs.Peek()[0].ID)
		return
	}
	a.setActive(welcomeTabID)
}
