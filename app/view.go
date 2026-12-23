package main

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/z-git-tools/mygo/internal/models"
)

// svgIcon 解析 24×24 的描边图标，颜色跟随文本。
func svgIcon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

// winIcon 解析标题栏窗口控件用的细描边图标，线条比普通功能图标更轻。
func winIcon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

var (
	iconHome     = svgIcon(`<path d="M3 10.5 12 3l9 7.5"/><path d="M5 9.5V21h14V9.5"/>`)
	iconFolder   = svgIcon(`<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>`)
	iconRefresh  = svgIcon(`<path d="M21 12a9 9 0 1 1-2.6-6.4"/><path d="M21 3v6h-6"/>`)
	iconPush     = svgIcon(`<path d="M12 19V5"/><path d="m6 11 6-6 6 6"/>`)
	iconPull     = svgIcon(`<path d="M12 5v14"/><path d="m6 13 6 6 6-6"/>`)
	iconFetch    = svgIcon(`<path d="M21 12a9 9 0 0 1-15.5 6.2"/><path d="M3 12a9 9 0 0 1 15.5-6.2"/><path d="M18 3v5h-5"/><path d="M6 21v-5h5"/>`)
	iconRemote   = svgIcon(`<circle cx="12" cy="12" r="9"/><path d="M3 12h18"/><path d="M12 3c2.8 2.5 4.2 5.5 4.2 9s-1.4 6.5-4.2 9c-2.8-2.5-4.2-5.5-4.2-9S9.2 5.5 12 3z"/>`)
	iconServer   = svgIcon(`<rect x="3" y="4" width="18" height="7" rx="2"/><rect x="3" y="13" width="18" height="7" rx="2"/><path d="M7 7.5h.01M7 16.5h.01"/>`)
	iconLink     = svgIcon(`<path d="M10 13a5 5 0 0 0 7.07 0l2.83-2.83a5 5 0 0 0-7.07-7.07L11 4"/><path d="M14 11a5 5 0 0 0-7.07 0L4.1 13.83a5 5 0 0 0 7.07 7.07L13 19"/>`)
	iconBranch   = svgIcon(`<circle cx="6" cy="6" r="2.5"/><circle cx="6" cy="18" r="2.5"/><circle cx="18" cy="8" r="2.5"/><path d="M6 8.5v7M8.5 6h4a3 3 0 0 1 3 3v0"/>`)
	iconTag      = svgIcon(`<path d="M20.6 13.4 12 22l-9-9 8.6-8.6L20 4z"/><circle cx="16" cy="8" r="1.4" fill="currentColor"/>`)
	iconTrash    = svgIcon(`<path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13"/>`)
	iconUser     = svgIcon(`<circle cx="12" cy="8" r="4"/><path d="M4 21c0-4 4-6.5 8-6.5s8 2.5 8 6.5"/>`)
	iconDoc      = svgIcon(`<path d="M6 3h8l4 4v14H6z"/><path d="M14 3v4h4"/>`)
	iconKey      = svgIcon(`<circle cx="8" cy="12" r="4"/><path d="M12 12h9M17 12v3M20 12v2"/>`)
	iconSettings = svgIcon(`<path d="M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z"/><path d="M19 12a7 7 0 0 0-.1-1.2l2-1.5-2-3.4-2.4 1a7 7 0 0 0-2-1.2L14 3h-4l-.4 2.6a7 7 0 0 0-2 1.2l-2.4-1-2 3.4 2 1.5A7 7 0 0 0 5 12c0 .4 0 .8.1 1.2l-2 1.5 2 3.4 2.4-1a7 7 0 0 0 2 1.2L10 21h4l.4-2.6a7 7 0 0 0 2-1.2l2.4 1 2-3.4-2-1.5c.1-.4.1-.8.1-1.2z"/>`)
	iconPlus     = svgIcon(`<path d="M12 5v14M5 12h14"/>`)
	iconCopy     = svgIcon(`<rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15V5a2 2 0 0 1 2-2h8"/>`)
	iconClone    = svgIcon(`<path d="M12 13v8"/><path d="m8 17 4 4 4-4"/><path d="M20 16.6A5 5 0 0 0 18 7h-1.3A8 8 0 1 0 4 15.3"/>`)
	iconSearch   = svgIcon(`<circle cx="11" cy="11" r="7"/><path d="m20 20-4-4"/>`)
	iconHistory  = svgIcon(`<path d="M3 12a9 9 0 1 0 3-6.7"/><path d="M3 4v5h5"/><path d="M12 8v4l3 2"/>`)
	iconStatus   = svgIcon(`<path d="M9 6h11M9 12h11M9 18h11M4 6h.01M4 12h.01M4 18h.01"/>`)
	iconMerge    = svgIcon(`<circle cx="6" cy="6" r="2.5"/><circle cx="18" cy="18" r="2.5"/><path d="M6 8.5v3a4 4 0 0 0 4 4h5"/>`)
	iconCheck    = svgIcon(`<path d="M20 6 9 17l-5-5"/>`)
	iconDownload = svgIcon(`<path d="M12 3v12"/><path d="m7 10 5 5 5-5"/><path d="M5 21h14"/>`)
	iconAlert    = svgIcon(`<path d="M10.3 4.2 2.4 18a2 2 0 0 0 1.7 3h15.8a2 2 0 0 0 1.7-3L13.7 4.2a2 2 0 0 0-3.4 0z"/><path d="M12 9v5"/><path d="M12 17.2h.01"/>`)
	iconInfo     = svgIcon(`<circle cx="12" cy="12" r="9"/><path d="M12 11v5"/><path d="M12 8h.01"/>`)
	iconSun      = svgIcon(`<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41"/>`)
	iconMoon     = svgIcon(`<path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z"/>`)
	// 排序用上下双向箭头，直观表达「调整顺序」，且与推送 / 拉取的单向上箭头区分。
	iconSort = svgIcon(`<path d="m21 16-4 4-4-4"/><path d="M17 20V4"/><path d="m3 8 4-4 4 4"/><path d="M7 4v16"/>`)
	// 侧边栏分组折叠标题的箭头：展开向下、折叠向右。
	iconChevronDown  = svgIcon(`<path d="m6 9 6 6 6-6"/>`)
	iconChevronRight = svgIcon(`<path d="m9 6 6 6-6 6"/>`)
	// 顶部标签关闭按钮：用 SVG 绘制 X，线条与按钮居中更可控。
	iconTabClose = svgIcon(`<path d="M6 6l12 12M18 6 6 18"/>`)

	// 自绘标题栏的窗口控件图标。
	iconWinMin     = winIcon(`<path d="M5 12h14"/>`)
	iconWinMax     = winIcon(`<rect x="4.5" y="4.5" width="15" height="15" rx="2"/>`)
	iconWinRestore = winIcon(`<rect x="4.5" y="8.5" width="11" height="11" rx="1.8"/><path d="M8.5 8.5v-2A1.5 1.5 0 0 1 10 5h8a1.5 1.5 0 0 1 1.5 1.5v8a1.5 1.5 0 0 1-1.5 1.5h-2"/>`)
	iconWinClose   = winIcon(`<path d="M6 6l12 12M18 6 6 18"/>`)
)

func (a *App) view() {
	a.ctx = ui.Current()
	a.syncTheme()
	ui.Effect(func() {
		_ = a.settings.Get()
		a.syncTheme()
	})
	root := ui.Column().Style(appRoot)
	root.Children(func() {
		a.titleBar()
		a.tabBar()
		ui.DynamicOn(func() string { return a.activeID.Get() }, func(id string) {
			if id == welcomeTabID {
				a.welcomeView()
				return
			}
			if t := a.findTab(id); t != nil {
				a.workspaceView(t)
				return
			}
			a.welcomeView()
		})
	})
	a.mountDialogs()
	a.busyOverlay()
	a.netStatus()
	a.toastViewport()

	ui.Effect(func() {
		sec := a.settings.Get().AutoRefreshIntervalSec
		if sec < minAutoRefresh {
			sec = models.DefaultAutoRefreshIntervalSec
		}
		done := make(chan struct{})
		go func() {
			t := time.NewTicker(time.Duration(sec) * time.Second)
			defer t.Stop()
			for {
				select {
				case <-done:
					return
				case <-t.C:
					a.ui(a.autoRefresh)
				}
			}
		}()
		ui.OnCleanup(func() { close(done) })
	})

	ui.Effect(func() {
		_ = a.recent.Get()
		_ = a.tabs.Get()
		// 检查会写 recentBusy / recentStat，不能在 Effect 里同步执行
		// （mygo 会提示在组件体内写信号），投递到主线程队列后再跑。
		a.ui(a.loadRecentStatus)
	})
}

// titleBar 是应用自绘的顶部标题栏：左侧品牌名与版本，右侧窗口控件，
// 空白处可拖动窗口，双击等同系统标题栏（最大化 / 还原）。
func (a *App) titleBar() {
	ui.Row().DragWindow().Style(titleBarStyle).Children(func() {
		ui.Row().Style(titleBrand).Children(func() {
			ui.Row().Style(titleBrandMark).Children(func() {
				ui.Icon(iconBranch).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.Accent))
			})
			ui.Row().Style(titleBrandText).Children(func() {
				ui.Text("ZGit").Style(s.FontSize(fontSizeMD), s.FontWeight(s.Semibold), s.LetterSpacing(0.2), s.FixedLineHeight(18))
				ui.Text("v" + Version).Style(titleVersion)
			})
		})
		ui.Spacer()
		ui.Row().Style(winControls).Children(func() {
			minBtn := ui.Row().Style(winBtn)
			minBtn.Label("最小化")
			minBtn.OnClick(func() {
				if a.win != nil {
					a.win.Minimize()
				}
			})
			minBtn.Children(func() {
				ui.Icon(iconWinMin).Style(s.Width(12), s.Height(12))
			})

			maxBtn := ui.Row().Style(winBtn)
			maxBtn.Label(func() string {
				if a.winMaximized.Get() {
					return "还原"
				}
				return "最大化"
			})
			maxBtn.OnClick(func() {
				if a.win == nil {
					return
				}
				if a.winMaximized.Peek() {
					a.win.Unmaximize()
				} else {
					a.win.Maximize()
				}
			})
			maxBtn.Children(func() {
				ui.Show(func() bool { return !a.winMaximized.Get() }, func() {
					ui.Icon(iconWinMax).Style(s.Width(12), s.Height(12))
				}, func() {
					ui.Icon(iconWinRestore).Style(s.Width(12), s.Height(12))
				})
			})
			// 标记为最大化按钮，Windows 11 悬停时会显示系统的贴靠布局。
			maxBtn.MaximizeButton()

			closeBtn := ui.Row().Style(winCloseBtn)
			closeBtn.Label("关闭")
			closeBtn.OnClick(func() {
				if a.win != nil {
					a.win.Close()
				}
			})
			closeBtn.Children(func() {
				ui.Icon(iconWinClose).Style(s.Width(12), s.Height(12))
			})
		})
	})
}

func (a *App) tabBar() {
	// tabLabel 用透明加粗副本占位：标签宽度始终按加粗字重计算，
	// 选中 / 未选中只切换可见文字的粗细，不会推动后面的标签。
	tabLabel := func(text func() string, active func() bool, pending func() bool) {
		ui.ZStack().Style(s.Justify(s.Start), s.Align(s.Center)).Children(func() {
			ui.Text(text).Style(
				s.FontWeight(s.Bold), s.TextColor(s.Transparent),
				s.SingleLine(true), s.MaxLines(1),
			)
			ui.Text(text).Style(
				s.SingleLine(true), s.MaxLines(1),
				s.FontWeight(func() s.Weight {
					// 黄色提示标签无论是否选中都保持加粗。
					if active() || (pending != nil && pending()) {
						return s.Bold
					}
					return s.Regular
				}),
				s.TextColor(func() s.Color {
					// 有待提交或与远程不一致时整段标题变为提示黄，代替原先的小圆点。
					if pending != nil && pending() {
						return s.Palette.Warning
					}
					if active() {
						return s.Palette.Accent
					}
					return colSecondary
				}),
			)
		})
	}
	ui.Row().Style(tabBarStyle).Children(func() {
		ui.Row().Style(tabNavWrap).Children(func() {
			homeActive := func() bool { return a.activeID.Get() == welcomeTabID }
			home := ui.Row().Style(tabChip, s.MinWidth(84)).Checked(homeActive).Children(func() {
				ui.Icon(iconHome).Style(s.Width(16), s.Height(16), s.TextColor(func() s.Color {
					if homeActive() {
						return s.Palette.Accent
					}
					return colMuted
				}))
				tabLabel(func() string { return "主页" }, homeActive, nil)
			})
			home.OnClick(func() { a.setActive(welcomeTabID) })

			nav := ui.Row().Style(tabNav).TrackScroll(a.tabNavScroll).Scrollbars(false)
			// 普通鼠标滚轮在横向标签栏上也能左右滚动。
			nav.OnScroll(func(ev ui.ScrollEvent) bool {
				if ev.DX != 0 || ev.DY == 0 {
					return false
				}
				max := a.tabNavScroll.MaxX()
				if max <= 0 {
					return false
				}
				x := a.tabNavScroll.X() + ev.DY
				if x < 0 {
					x = 0
				}
				if x > max {
					x = max
				}
				a.tabNavScroll.ScrollTo(x, 0)
				return true
			})
			nav.Children(func() {
				ui.For(a.tabs, func(t *Tab) string { return t.ID }, func(t *Tab) {
					active := func() bool { return a.activeID.Get() == t.ID }
					pending := func() bool {
						return hasPendingSubmit(t.Repo.Get(), t.Status.Get(), t.Branches.Get())
					}
					// 文字与关闭按钮之间留一点小间距，比默认 8px 更紧凑。
					chip := ui.Row().Style(tabChip, s.Gap(spaceXS)).Checked(active).Tooltip(t.Name).Children(func() {
						tabLabel(func() string { return t.Name }, active, pending)
						ui.Row().Style(tabClose).Label("关闭标签").OnClick(func() { a.closeTab(t.ID) }).Children(func() {
							ui.Icon(iconTabClose).Style(s.Width(11), s.Height(11))
						})
					})
					chip.OnClick(func() { a.setActive(t.ID) })
					// 切换标签时把激活项滚动到可见范围内。
					ui.Effect(func() {
						if a.activeID.Get() == t.ID {
							a.ui(func() {
								chip.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
							})
						}
					})
				})
			})

			add := ui.Row().Style(tabAdd).Label("打开仓库").Tooltip("打开仓库").Children(func() {
				ui.Icon(iconPlus).Style(s.Width(16), s.Height(16))
			})
			add.OnClick(func() { a.openRepositoryFlow() })
		})

		dirty := ui.NewMemo(func() int {
			n := 0
			for _, t := range a.tabs.Get() {
				if hasPendingSubmit(t.Repo.Get(), t.Status.Get(), t.Branches.Get()) {
					n++
				}
			}
			return n
		})

		ui.Row().Style(tabActions).Children(func() {
			order := ui.Button("").Style(toneButtonStyle(toneSoft), s.Height(32))
			order.Label("调整标签顺序")
			order.Children(func() {
				ui.Icon(iconSort).Style(s.Width(15), s.Height(15), s.TextColor(toneSoft.text))
				ui.Text("排序")
			})
			order.Disabled(func() bool { return len(a.tabs.Get()) < 2 })
			order.OnClick(func() { a.dialogTabOrder.Set(true) })

			batch := ui.Button("").Style(toneButtonStyle(toneAccent), s.Height(32))
			batch.Label("批量同步")
			batch.Children(func() {
				ui.Icon(iconFetch).Style(s.Width(15), s.Height(15), s.TextColor(toneAccent.text))
				ui.Text(func() string { return "批量同步" })
				ui.Show(func() bool { return dirty.Get() > 0 }, func() {
					ui.Row().Style(
						s.Height(18), s.Padding(0, 5), s.Radius(radiusPill), s.Align(s.Center),
						s.Background(colWarnBg), s.TextColor(colWarnText),
						s.FontSize(fontSizeXS), s.FontWeight(s.Semibold),
					).Children(func() {
						ui.Text(func() string { return fmt.Sprint(dirty.Get()) })
					})
				})
			})
			batch.Disabled(func() bool {
				return len(a.tabs.Get()) == 0 || a.busy.Get() || a.batchProg.Get().Active
			})
			batch.OnClick(func() { a.refreshAllTabs() })
		})
	})
}

// toastViewport 用应用自己的卡片样式替换主题默认 Toast：
// 底部居中浮层，Surface 底 + 细描边 + 投影，左侧状态图标，右侧关闭按钮。
func (a *App) toastViewport() {
	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(24),
			s.Align(s.Center), s.Gap(spaceSM),
		)
	}, func(t ui.ToastParts) {
		isError := t.Type == "error"
		icon := iconInfo
		iconColor := s.Palette.Accent
		iconBg := colAccentDim
		borderColor := colCardBorder
		if isError {
			icon = iconAlert
			iconColor = colDangerText
			iconBg = colDangerBg
			borderColor = colDangerText.Alpha(0.36)
		}
		t.Root.Style(
			s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(borderColor),
			s.Radius(radiusXL), s.Shadow(shadowDialog), s.MaxWidth(460),
			s.Padding(10, 14), s.MinWidth(0),
		)
		ui.Row().Style(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.MinWidth(0),
		).Children(func() {
			ui.Row().Style(
				s.Width(26), s.Height(26), s.Radius(radiusSM), s.Align(s.Center), s.Justify(s.Center),
				s.Background(iconBg), s.NoShrink(true),
			).Children(func() {
				ui.Icon(icon).Style(s.Width(15), s.Height(15), s.TextColor(iconColor))
			})
			ui.Column().Style(s.Gap(0), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(t.Title).Style(
					s.FontSize(fontSizeSM), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text),
					s.MaxLines(3),
				)
				if t.Description != "" {
					ui.Text(t.Description).Style(
						s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(3),
					)
				}
			})
			closeBtn := t.CloseButton()
			closeBtn.Style(
				s.Width(20), s.Height(20), s.MinWidth(0), s.Padding(0), s.BorderWidth(0),
				s.Radius(radiusSM), s.Background(s.Transparent), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(colHover)),
			).Label("关闭提示").Children(func() {
				ui.Text("×").Style(s.FontSize(fontSizeMD), s.TextColor(colMuted))
			})
		})
	})
}

func (a *App) busyOverlay() {
	ui.Overlay(func() {
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(colOverlay),
		).Hidden(func() bool { return !a.busy.Get() }).Modal().Children(func() {
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD),
				s.Padding(12, 20), s.Radius(radiusXL),
				s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(colCardBorder),
				s.Shadow(shadowDialog),
			).Children(func() {
				ui.Spinner()
				ui.Text(func() string { return a.busyMsg.Get() }).
					Style(s.FontSize(fontSizeMD), s.TextColor(s.Palette.Text))
			})
		})
	})
}

// netStatus 在底部显示非模态网络操作状态，不遮挡窗口其它区域。
func (a *App) netStatus() {
	ui.Row().Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(72), s.Justify(s.Center),
	).Children(func() {
		ui.Show(func() bool { return a.netBusy.Get() }, func() {
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM),
				s.Height(32), s.Padding(0, 14), s.Radius(radiusPill),
				s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(colCardBorder),
				s.Shadow(shadowDialog),
			).Children(func() {
				ui.Spinner().Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.Accent))
				ui.Text(func() string { return a.netMsg.Get() }).Style(
					s.FontSize(fontSizeSM), s.TextColor(s.Palette.Text),
				)
			})
		})
	})
}

func (a *App) progressBar(t *Tab) {
	ui.ProgressBar(func() float64 {
		return float64(t.Progress.Get()) / 100
	}).Label("正在刷新").Style(
		s.Height(2), s.MinHeight(2), s.MinWidth(0), s.Radius(0),
		s.Width(s.Fill), s.NoShrink(true), s.Background(s.Palette.Surface),
	)
}
