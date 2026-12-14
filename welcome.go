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
	welcomeSubtitle = s.Of(s.FontSize(12), s.TextColor(colMuted), s.Margin(6, 0, 0, 0))
	welcomeActions  = s.Of(s.Padding(20, 0, 0, 0), s.BorderWidth(1, 0, 0, 0), s.BorderColor(colBorderLight))
	welcomeBtnCol   = s.Of(s.Direction(s.Vertical), s.Gap(10))
	welcomeFooter   = s.Of(s.Direction(s.Vertical), s.Gap(8), s.Margin(20, 0, 0, 0))
	recentCountPill = s.Of(
		s.Height(20), s.Padding(0, 6), s.Radius(99), s.Align(s.Center), s.Justify(s.Center),
		s.Background(colAccentDim), s.TextColor(s.Palette.Accent), s.FontSize(11), s.FontWeight(s.Semibold),
	)
	recentDirtyPill = s.Of(
		s.Height(16), s.Padding(0, 5), s.Radius(8), s.Align(s.Center), s.Justify(s.Center),
		s.Background(colWarnBg), s.TextColor(colWarnText), s.FontSize(10), s.FontWeight(s.Semibold),
	)
	recentSearch = s.Of(s.Width(200), s.Height(30), s.Radius(8), s.FontSize(12))
	recentBody   = s.Of(s.Padding(16, 24, 24, 24))
	recentList   = s.Of(s.Direction(s.Vertical), s.Gap(6), s.Width(s.Fill))
	recentTitle  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8))
	recentPathLn = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6))
	recentBtn    = s.Of(
		s.Width(22), s.Height(22), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent), s.TextColor(colMuted), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colHover), s.TextColor(s.Palette.Text)),
	)
	recentEmptyBox = s.Of(s.Grow(1), s.MinHeight(240), s.Align(s.Center), s.Justify(s.Center),
		s.Gap(10), s.Width(s.Fill))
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
		for _, p := range shown.Get() {
			if stat[p].Dirty && !stat[p].Missing {
				n++
			}
		}
		return n
	})

	ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		a.welcomeSidebar()

		ui.Column().Style(welcomeMain).Children(func() {
			ui.Row().Style(recentHeader).Children(func() {
				ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Icon(iconHistory).Style(s.Width(15), s.Height(15), s.TextColor(colMuted))
					ui.Text("最近打开").Style(s.FontSize(13), s.FontWeight(s.Semibold))
					ui.Show(func() bool { return len(a.recent.Get()) > 0 }, func() {
						ui.Row().Style(recentCountPill).Children(func() {
							ui.Text(func() string { return fmt.Sprint(len(a.recent.Get())) })
						})
					})
				})
				ui.Spacer()
				ui.Show(func() bool { return len(a.recent.Get()) > 0 }, func() {
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.TextInput(search).Placeholder("搜索仓库...").Style(recentSearch)
						btn := toneButtonBusy("刷新", toneFetch, iconRefresh, func() bool { return a.recentBusy.Get() })
						btn.Children(func() {
							ui.Show(func() bool { return dirtyCount.Get() > 0 }, func() {
								ui.Row().Style(recentDirtyPill).Children(func() {
									ui.Text(func() string { return fmt.Sprint(dirtyCount.Get()) })
								})
							})
						})
						btn.OnClick(func() { a.refreshRecentStatus(true) })
						btn.Tooltip("检查最近仓库本地改动与文件夹是否存在")
					})
				})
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
								s.Width(56), s.Height(56), s.Radius(16), s.Background(colAccentDim),
								s.Align(s.Center), s.Justify(s.Center),
							).Children(func() {
								ui.Icon(iconFolder).Style(s.Width(26), s.Height(26), s.TextColor(s.Palette.Accent))
							})
							ui.Text(func() string {
								if strings.TrimSpace(search.Get()) != "" {
									return "没有匹配的仓库"
								}
								return "还没有最近打开的仓库"
							}).Style(s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
							ui.Show(func() bool { return strings.TrimSpace(search.Get()) == "" }, func() {
								ui.Text("打开一个本地仓库，或从远程克隆一个").
									Style(s.FontSize(12), s.TextColor(colMuted), s.Margin(0, 0, 4, 0))
								ui.Row().Style(primaryBtnStyle).Label("打开本地仓库").
									OnClick(func() { a.openRepositoryFlow() }).Children(func() {
									ui.Icon(iconFolder).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.AccentText))
									ui.Text("打开本地仓库")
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
	s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(6),
	s.Height(36), s.Padding(0, 18), s.Radius(9), s.Cursor(s.CursorPointer),
	s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
	s.FontSize(13), s.FontWeight(s.Medium),
	s.Hover(s.Background(s.Palette.AccentHover)),
	s.Pressed(s.Background(s.Palette.AccentPressed)),
)

// toneBlockButton 是参考项目 secondary + block 按钮的等价实现。
func toneBlockButton[V ui.StringValue](label V, tone buttonTone, icon *ui.SVG) ui.Element {
	b := ui.Button("").Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(6),
		s.Width(s.Fill), s.Height(34), s.Padding(0, 11), s.Radius(8),
		s.BorderWidth(1), s.BorderColor(tone.border), s.Background(tone.bg),
		s.TextColor(tone.text), s.FontSize(12), s.FontWeight(s.Medium),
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

		attrs := []s.Attr{s.Background(s.Palette.Surface), s.BorderColor(colBorderLight)}
		switch {
		case missing:
			attrs = []s.Attr{s.Background(s.LightDark(s.RGBA(148, 163, 184, 0.06), s.RGBA(148, 163, 184, 0.08))),
				s.BorderColor(s.LightDark(s.RGBA(148, 163, 184, 0.35), s.RGBA(148, 163, 184, 0.35)))}
		case dirty && open:
			attrs = []s.Attr{s.Background(s.LightDark(s.RGBA(245, 158, 11, 0.04), s.RGBA(245, 158, 11, 0.06))),
				s.BorderColor(s.LightDark(s.RGBA(245, 158, 11, 0.32), s.RGBA(245, 158, 11, 0.32)))}
		case dirty:
			attrs = []s.Attr{s.BorderColor(s.LightDark(s.RGBA(245, 158, 11, 0.28), s.RGBA(245, 158, 11, 0.32)))}
		case open:
			attrs = []s.Attr{s.Background(s.LightDark(s.RGBA(34, 184, 168, 0.04), s.RGBA(45, 212, 191, 0.06))),
				s.BorderColor(colAccentBorder)}
		}

		row := ui.Row().Style(recentRow).Style(attrs...).Children(func() {
			iconBg := colAccentDim
			iconColor := s.Palette.Accent
			if missing {
				iconBg = s.LightDark(s.RGBA(148, 163, 184, 0.16), s.RGBA(148, 163, 184, 0.16))
				iconColor = colMuted
			}
			ui.Row().Style(recentIconBox, s.Background(iconBg)).Children(func() {
				ui.Icon(iconFolder).Style(s.Width(15), s.Height(15), s.TextColor(iconColor))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Row().Style(recentTitle).Children(func() {
					ui.Text(name).Style(repoName,
						s.When(missing, s.TextColor(colMuted), s.Strikethrough(true)),
					).Tooltip(path)
					if missing {
						pill("已删除", colDangerText, colDangerBg)
					} else if dirty {
						ui.Row().Style(statusTag, s.Background(colWarnBg), s.TextColor(colWarnText)).Children(func() {
							ui.Box().Style(s.Width(5), s.Height(5), s.Radius(99), s.Background(s.Palette.Warning))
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
						ui.Icon(iconCopy).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.Accent))
					})
					copyBtn.OnClick(func() { a.copyPath(path) })
				})
			})
			if !open || missing {
				del := ui.Row().Style(recentBtn).Label("删除记录").Tooltip("删除记录").Children(func() {
					ui.Icon(iconTrash).Style(s.Width(14), s.Height(14))
				})
				del.OnClick(func() { a.removeRecentRepo(path) })
			}
		})
		row.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress && ev.Clicks == 2 {
				if st, _ := welcomeRecentStatus(path, statByPath.Peek()); st == "missing" {
					a.toast("本地文件夹不存在或不是 Git 仓库")
					return
				}
				a.setActive(welcomeTabID)
				a.openTabByPath(path, true)
			}
		})
		row.Tooltip("双击打开「" + name + "」")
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
				clone := toneBlockButton("克隆远程仓库", toneClone, iconClone)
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
			}, toneBranch, iconBranch)
			branch.OnClick(func() { a.openDefaultMainBranch() })
			branch.Tooltip("设置本应用与 Git 全局的 init.defaultBranch")

			settings := toneBlockButton("系统设置", tonePush, iconSettings)
			settings.OnClick(func() {
				a.systemSettingsDraft()
				a.dialogSysSettings.Set(true)
			})
			settings.Tooltip("主题切换与默认文件编辑器")
		})
	})
}
