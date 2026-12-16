package main

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	welcomeBrand    = s.Of(s.Padding(4, 4, 24, 4))
	welcomeSubtitle = s.Of(s.FontSize(fontSizeSM), s.TextColor(colMuted), s.Margin(6, 0, 0, 0))
	welcomeActions  = s.Of(s.Padding(20, 0, 0, 0), s.BorderWidth(0.5, 0, 0, 0), s.BorderColor(colBorderLight))
	welcomeBtnCol   = s.Of(s.Direction(s.Vertical), s.Gap(spaceMD))
	welcomeFooter   = s.Of(s.Direction(s.Vertical), s.Gap(spaceSM), s.Margin(20, 0, 0, 0))
	recentStatPill  = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceXS),
		s.Height(20), s.Padding(0, 7), s.Radius(radiusPill), s.FontSize(fontSizeXS),
	)
	recentStatDot   = s.Of(s.Width(5), s.Height(5), s.Radius(radiusPill), s.NoShrink(true))
	recentSearchBox = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM),
		s.Width(280), s.Height(32), s.Padding(0, 9), s.Radius(radiusMD),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(colFieldBorder),
		s.FocusWithin(s.BorderColor(colAccentBorder)),
	)
	recentClear = s.Of(
		s.Width(18), s.Height(18), s.Radius(radiusPill), s.Align(s.Center), s.Justify(s.Center),
		s.Background(colHover), s.Cursor(s.CursorPointer), s.NoShrink(true),
	)
	recentBody   = s.Of(s.Padding(16, 24, 24, 24))
	recentList   = s.Of(s.Direction(s.Vertical), s.Gap(spaceSM), s.Width(s.Fill))
	recentTitle  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM))
	recentPathLn = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM))
	recentBtn    = s.Of(
		s.Width(22), s.Height(22), s.Radius(radiusSM), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent), s.TextColor(colMuted), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colHover), s.TextColor(s.Palette.Text)),
	)
	recentEmptyBox = s.Of(s.Grow(1), s.MinHeight(240), s.Align(s.Center), s.Justify(s.Center),
		s.Gap(spaceMD), s.Width(s.Fill))
)

func (a *App) welcomeView() {
	search := ui.NewSignal("")
	statByPath := ui.NewMemoFunc(func() map[string]modelsRecentStatus {
		out := map[string]modelsRecentStatus{}
		for _, st := range a.recentStat.Get() {
			out[st.Path] = modelsRecentStatus{Missing: st.Missing, Dirty: st.HasLocalChanges, Err: st.Error}
		}
		return out
	}, nil)
	shown := ui.NewMemoFunc(func() []string {
		q := strings.ToLower(strings.TrimSpace(search.Get()))
		list := a.recent.Get()
		stat := statByPath.Get()
		openSet := map[string]bool{}
		for _, t := range a.tabs.Get() {
			openSet[t.Path] = true
		}
		// 已打开 > 有改动 > 其他 > 已删除；同组内保持最近打开的顺序。
		rank := func(path string) int {
			st := stat[path]
			if st.Missing {
				return 3
			}
			if openSet[path] {
				return 0
			}
			if st.Dirty {
				return 1
			}
			return 2
		}
		out := make([]string, 0, len(list))
		for _, p := range list {
			if q != "" && !strings.Contains(strings.ToLower(p), q) && !strings.Contains(strings.ToLower(filepath.Base(p)), q) {
				continue
			}
			out = append(out, p)
		}
		sort.SliceStable(out, func(i, j int) bool { return rank(out[i]) < rank(out[j]) })
		return out
	}, nil)
	dirtyCount := ui.NewMemo(func() int {
		stat := statByPath.Get()
		n := 0
		for _, p := range a.recent.Get() {
			if stat[p].Dirty && !stat[p].Missing {
				n++
			}
		}
		return n
	})
	totalCount := ui.NewMemo(func() int { return len(a.recent.Get()) })
	openCount := ui.NewMemo(func() int {
		openSet := map[string]bool{}
		for _, t := range a.tabs.Get() {
			openSet[t.Path] = true
		}
		n := 0
		for _, p := range a.recent.Get() {
			if openSet[p] {
				n++
			}
		}
		return n
	})
	missingCount := ui.NewMemo(func() int {
		stat := statByPath.Get()
		n := 0
		for _, p := range a.recent.Get() {
			if stat[p].Missing {
				n++
			}
		}
		return n
	})

	ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		a.welcomeSidebar()

		ui.Column().Style(welcomeMain).Children(func() {
			var searchInput ui.Element
			hasSearchInput := false
			statPill := func(label string, value *ui.Memo[int], dotColor, textColor, bgColor s.Color) {
				ui.Row().Style(
					recentStatPill, s.Background(bgColor), s.TextColor(textColor),
				).Children(func() {
					ui.Box().Style(recentStatDot, s.Background(dotColor))
					ui.Text(label).Style(s.FontSize(fontSizeXS), s.TextColor(textColor))
					ui.Text(func() string { return fmt.Sprint(value.Get()) }).
						Style(s.FontSize(fontSizeXS), s.FontWeight(s.Semibold), s.TextColor(textColor))
				})
			}
			ui.Row().Style(recentHeader).Children(func() {
				ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM)).Children(func() {
					ui.Icon(iconHistory).Style(s.Width(15), s.Height(15), s.TextColor(colMuted))
					ui.Text("最近打开").Style(s.FontSize(fontSizeMD), s.FontWeight(s.Semibold))
					ui.Show(func() bool { return totalCount.Get() > 0 }, func() {
						ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceXS)).Children(func() {
							statPill("全部", totalCount, s.Palette.Accent, s.Palette.Accent, colAccentDim)
							ui.Show(func() bool { return openCount.Get() > 0 }, func() {
								statPill("已打开", openCount, colInfoText, colInfoText, colInfoBg)
							})
							ui.Show(func() bool { return dirtyCount.Get() > 0 }, func() {
								statPill("有改动", dirtyCount, s.Palette.Warning, colWarnText, colWarnBg)
							})
							ui.Show(func() bool { return missingCount.Get() > 0 }, func() {
								statPill("缺失", missingCount, s.Palette.Danger, colDangerText, colDangerBg)
							})
						})
					})
				})
				ui.Spacer()
				ui.Show(func() bool { return len(a.recent.Get()) > 0 }, func() {
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM)).Children(func() {
						ui.Row().Style(recentSearchBox).Children(func() {
							ui.Icon(iconSearch).Style(s.Width(14), s.Height(14), s.TextColor(colMuted), s.NoShrink(true))
							searchInput = ui.TextInput(search).Placeholder("搜索仓库名称或路径").
								Style(s.Grow(1), s.MinWidth(0), s.Height(30), s.FontSize(fontSizeSM),
									s.BorderWidth(0), s.Background(s.Transparent))
							hasSearchInput = true
							ui.Show(func() bool { return search.Get() == "" }, func() {
								ui.Row().Style(filterHint).Children(func() {
									ui.Text("Ctrl F").Style(s.FontSize(fontSizeXS), s.TextColor(colMuted))
								})
							})
							ui.Show(func() bool { return search.Get() != "" }, func() {
								clear := ui.Row().Style(recentClear).Label("清空搜索").Tooltip("清空搜索").Children(func() {
									ui.Text("×").Style(s.FontSize(fontSizeMD), s.TextColor(colMuted))
								})
								clear.OnClick(func() { search.Set("") })
							})
						})
						btn := toneButtonBusy("刷新", toneSoft, iconRefresh, func() bool { return a.recentBusy.Get() })
						btn.OnClick(func() { a.refreshRecentStatus(true) })
						btn.Tooltip("检查最近仓库本地改动与文件夹是否存在")
					})
				})
			})
			// 主页搜索框聚焦快捷键。
			ui.Shortcut(ui.Ctrl, ui.KeyF, func() {
				if hasSearchInput {
					searchInput.Focus()
				}
			})

			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(recentBody, s.Width(s.Fill)).Children(func() {
					ui.Show(func() bool { return len(shown.Get()) > 0 }, func() {
						ui.Column().Style(recentList).Children(func() {
							ui.For(shown, func(p string) string { return p }, func(path string) {
								a.recentRow(path, statByPath)
							})
						})
					}, func() {
						ui.Column().Style(recentEmptyBox).Children(func() {
							ui.Row().Style(
								s.Width(56), s.Height(56), s.Radius(radiusXL), s.Background(colAccentDim),
								s.Align(s.Center), s.Justify(s.Center),
							).Children(func() {
								ui.Icon(iconFolder).Style(s.Width(26), s.Height(26), s.TextColor(s.Palette.Accent))
							})
							ui.Text(func() string {
								if strings.TrimSpace(search.Get()) != "" {
									return "没有匹配的仓库"
								}
								return "还没有最近打开的仓库"
							}).Style(s.FontSize(fontSizeLG), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
							ui.Show(func() bool { return strings.TrimSpace(search.Get()) == "" }, func() {
								ui.Text("打开一个本地仓库，或从远程克隆一个").
									Style(s.FontSize(fontSizeSM), s.TextColor(colMuted), s.Margin(0, 0, 4, 0))
								ui.Row().Style(primaryBtnStyle).Label("打开本地仓库").
									OnClick(func() { a.openRepositoryFlow() }).Children(func() {
									ui.Icon(iconFolder).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.AccentText))
									ui.Text("打开本地仓库")
								})
							}, func() {
								ui.Text("换个关键词试试，或清除当前搜索条件").
									Style(s.FontSize(fontSizeSM), s.TextColor(colMuted), s.Margin(0, 0, 4, 0))
								ui.Row().Style(primaryBtnStyle).Label("清除搜索").
									OnClick(func() { search.Set("") }).Children(func() {
									ui.Icon(iconSearch).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.AccentText))
									ui.Text("清除搜索")
								})
							})
						})
					})
				})
			})
		})
	})
}

type modelsRecentStatus struct {
	Missing bool
	Dirty   bool
	Err     string
}

func welcomeRecentStatus(path string, stat map[string]modelsRecentStatus) (status string, label string) {
	st, ok := stat[path]
	if !ok {
		return "", ""
	}
	if st.Missing {
		return "missing", "已删除"
	}
	if st.Dirty {
		return "dirty", "有改动"
	}
	return "clean", ""
}

// primaryBtnStyle 是参考项目 NButton type="primary" 的等价样式。
var primaryBtnStyle = s.Of(
	s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(spaceSM),
	s.Height(36), s.Padding(0, 18), s.Radius(radiusMD), s.Cursor(s.CursorPointer),
	s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
	s.FontSize(fontSizeMD), btnFontWeight,
	s.Hover(s.Background(s.Palette.AccentHover)),
	s.Pressed(s.Background(s.Palette.AccentPressed)),
)

// toneBlockButton 是参考项目 secondary + block 按钮的等价实现。
func toneBlockButton[V ui.StringValue](label V, tone buttonTone, icon *ui.SVG) ui.Element {
	b := ui.Button("").Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(spaceSM),
		s.Width(s.Fill), s.Height(34), s.Padding(0, 11), s.Radius(radiusMD), s.Cursor(s.CursorPointer),
		btnBorder, btnBorderLine(tone.border), s.Background(tone.bg),
		s.TextColor(tone.text), s.FontSize(fontSizeSM), btnFontWeight,
		s.Hover(s.Background(tone.bgHover), s.BorderColor(tone.borderHover), s.TextColor(tone.textHover)),
		s.Pressed(s.Background(tone.bgPressed)),
	)
	b.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(15), s.Height(15), s.TextColor(tone.text))
		}
		ui.Text(label)
	})
	return b
}

func (a *App) recentRow(path string, statByPath *ui.Memo[map[string]modelsRecentStatus]) {
	name := filepath.Base(path)
	ui.Dynamic(func() {
		stat, _ := welcomeRecentStatus(path, statByPath.Get())
		missing := stat == "missing"
		dirty := stat == "dirty"
		var openTab *Tab
		for _, t := range a.tabs.Get() {
			if t.Path == path {
				openTab = t
				break
			}
		}
		open := openTab != nil

		openRecent := func() {
			if st, _ := welcomeRecentStatus(path, statByPath.Peek()); st == "missing" {
				a.toast("本地文件夹不存在或不是 Git 仓库")
				return
			}
			a.setActive(welcomeTabID)
			a.openTabByPath(path, true)
		}
		attrs := []s.Attr{s.Background(s.Palette.Surface), s.BorderColor(colBorderLight)}
		switch {
		case missing:
			attrs = []s.Attr{s.Background(colMissingBg), s.BorderColor(colMissingBorder)}
		case dirty && open:
			attrs = []s.Attr{s.Background(colDirtyOpenBg), s.BorderColor(colDirtyOpenBorder)}
		case dirty:
			attrs = []s.Attr{s.BorderColor(colDirtyBorder)}
		case open:
			attrs = []s.Attr{s.Background(colOpenBg), s.BorderColor(colAccentBorder)}
		}

		row := ui.Row().Style(recentRow).Style(attrs...).Children(func() {
			iconBg := colAccentDim
			iconColor := s.Palette.Accent
			if missing {
				iconBg = colMissingIconBg
				iconColor = colMuted
			}
			ui.Row().Style(recentIconBox, s.Background(iconBg)).Children(func() {
				ui.Icon(iconFolder).Style(s.Width(15), s.Height(15), s.TextColor(iconColor))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(spaceXS)).Children(func() {
				ui.Row().Style(recentTitle).Children(func() {
					ui.Text(name).Style(repoName,
						s.When(missing, s.TextColor(colMuted), s.Strikethrough(true)),
					).Tooltip(path)
					if missing {
						pill("已删除", colDangerText, colDangerBg)
					} else if dirty {
						ui.Row().Style(statusTag, s.Gap(spaceXS), s.Background(colWarnBg), s.TextColor(colWarnText)).Children(func() {
							ui.Box().Style(s.Width(5), s.Height(5), s.Radius(radiusPill), s.Background(s.Palette.Warning))
							ui.Text("有改动")
						})
					}
					if open && !missing {
						pill("已打开", s.Palette.Accent, colAccentDim)
					}
				})
				ui.Row().Style(recentPathLn).Children(func() {
					ui.Text(path).Style(repoPath,
						s.When(missing, s.TextColor(colMuted)),
					).Tooltip(path)
					copyBtn := ui.Row().Style(recentBtn).Label("复制路径").Tooltip("复制路径").Children(func() {
						ui.Icon(iconCopy).Style(s.Width(13), s.Height(13), s.TextColor(colSecondary))
					})
					copyBtn.OnClick(func() { a.copyPath(path) })
				})
			})
			if !missing {
				openLabel := "打开"
				if open {
					openLabel = "前往"
				}
				openBtn := toneGhostButton(openLabel, toneAccent)
				openBtn.Tooltip("打开仓库")
				openBtn.OnClick(openRecent)
			}
			if !open || missing {
				del := ui.Row().Style(recentBtn).Label("删除记录").Tooltip("删除记录").Children(func() {
					ui.Icon(iconTrash).Style(s.Width(14), s.Height(14))
				})
				del.OnClick(func() { a.removeRecentRepo(path) })
			}
		})
		row.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress && ev.Clicks == 2 {
				openRecent()
			}
		})
		row.Tooltip("双击或点击右侧按钮打开「" + name + "」")
	})
}

func pill(label string, textColor, bgColor s.Color) {
	ui.Row().Style(statusTag, s.Background(bgColor), s.TextColor(textColor)).Children(func() {
		ui.Text(label)
	})
}

func (a *App) welcomeSidebar() {
	ui.Column().Style(welcomeSide).Children(func() {
		ui.Column().Style(welcomeBrand).Children(func() {
			ui.Row().Style(heroIcon).Children(func() {
				ui.Icon(iconBranch).Style(s.Width(28), s.Height(28), s.TextColor(s.Palette.Accent))
			})
			ui.Text("ZGit").Style(brandTitle)
			ui.Text("简洁清爽的 Git 仓库管理").Style(welcomeSubtitle)
		})

		ui.Column().Style(welcomeActions, s.Grow(1)).Children(func() {
			ui.Text("快速开始").Style(sideSectionTitle, s.Padding(0, 4, 10, 4))
			ui.Column().Style(welcomeBtnCol).Children(func() {
				open := ui.Row().Style(primaryBtnStyle, s.Width(s.Fill)).Label("打开本地仓库").
					OnClick(func() { a.openRepositoryFlow() })
				open.Children(func() {
					ui.Icon(iconFolder).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.AccentText))
					ui.Text("打开本地仓库")
				})
				clone := toneBlockButton("克隆远程仓库", toneSoft, iconClone)
				clone.OnClick(func() { a.cloneDialogDefaults() })
			})
		})

		ui.Column().Style(welcomeFooter).Children(func() {
			branch := toneBlockButton(func() string {
				label := strings.TrimSpace(a.settings.Get().DefaultMainBranch)
				if label == "" {
					label = "main"
				}
				return "默认主分支：" + label
			}, toneSoft, iconBranch)
			branch.OnClick(func() { a.openDefaultMainBranch() })
			branch.Tooltip("设置本应用与 Git 全局的 init.defaultBranch")

			settings := toneBlockButton("系统设置", toneSoft, iconSettings)
			settings.OnClick(func() {
				a.systemSettingsDraft()
				a.dialogSysSettings.Set(true)
			})
			settings.Tooltip("主题切换与默认文件编辑器")
		})
	})
}
