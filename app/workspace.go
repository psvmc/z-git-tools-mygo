package main

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/z-git-tools/mygo/internal/models"
)

func (a *App) workspaceView(t *Tab) {
	ui.Column().Style(workspaceRoot).Children(func() {
		a.progressBar(t)
		a.toolbarView(t)
		a.workspaceNotice(t)
		ui.Row().Style(workspaceBody).Children(func() {
			a.sidebarView(t)
			ui.Column().Style(contentPane).Children(func() {
				ui.DynamicOn(func() string { return t.View.Get() }, func(view string) {
					if view == "history" {
						a.historyView(t)
						return
					}
					a.statusView(t)
				})
			})
		})
	})
}

func (a *App) toolbarView(t *Tab) {
	ui.Row().Style(toolbarStyle).Children(func() {
		disabled := func() bool {
			return a.busy.Get() || t.Fetching.Get() || t.Pushing.Get() || t.Pulling.Get()
		}

		push := toneButtonBusy("推送", toneAccent, iconPush, func() bool { return t.Pushing.Get() })
		push.Disabled(disabled)
		push.OnClick(func() {
			if len(t.Remotes.Get()) == 0 {
				a.openRemoteSettings(t)
				return
			}
			a.openPushDialog(t)
		})

		// 获取与拉取保留各自的功能色，其余网络与本地操作统一中性色。
		fetch := toneButtonBusy("获取", toneFetch, iconFetch, func() bool { return t.Fetching.Get() })
		fetch.Disabled(disabled)
		fetch.OnClick(func() { a.doFetch(t) })

		pull := toneButtonBusy("拉取", tonePull, iconPull, func() bool { return t.Pulling.Get() })
		pull.Disabled(disabled)
		pull.OnClick(func() { a.doPull(t) })

		branch := toneButton("分支", toneSoft, iconBranch)
		branch.Disabled(disabled)
		branch.OnClick(func() { a.openCreateBranch(t, "") })

		discard := toneButton("丢弃", toneDanger, iconTrash)
		discard.Disabled(disabled)
		discard.OnClick(func() { a.openDiscardDialog(t) })

		ui.Spacer()

		gitUser := toneButton("用户信息", toneSoft, iconUser)
		gitUser.Disabled(disabled)
		gitUser.OnClick(func() { a.openGitUserDialog(t) })

		logBtn := toneButton("提交日志", toneSoft, iconDoc)
		logBtn.Style(s.MinWidth(96))
		logBtn.Disabled(disabled)
		logBtn.Tooltip("按提交人和时间区间查看提交消息")
		logBtn.OnClick(func() { a.openCommitLog(t) })

		ui.Box().Style(toolbarDivider)
		// 工具图标统一中性色，悬停与点击反馈由按钮样式提供。
		// 手动刷新走 Loading（顶部进度条 + 按钮动画），定时自动刷新只显示按钮动画。
		toneIconBtn(toneSoft, iconRefresh, "刷新", func() bool {
			return t.Loading.Get() || t.AutoRefreshing.Get()
		}, func() { a.refreshActive(true) })
		toneIconBtn(toneSoft, iconFolder, "打开项目文件夹", nil, func() { a.openInFolder(t) })
		toneIconBtn(toneSoft, iconKey, "Git 凭据", nil, func() { a.openCredentialDialogForActive() })
		toneIconBtn(toneSoft, iconRemote, "远程仓库", nil, func() { a.openRemoteSettings(t) })
	})
}

// toneIconBtn 是工具栏上的纯图标按钮，带功能色调，和左侧文字按钮的配色语言一致。
// busy 不为 nil 时（刷新），忙碌期间把图标换成辐条指示器：刷新图标重心不在中心，
// 16px 下自转会左右上下晃，辐条指示器径向对称，转起来平稳。
func toneIconBtn(tone buttonTone, icon *ui.SVG, tip string, busy func() bool, fn func()) {
	b := ui.Row().Style(
		s.Width(30), s.Height(30), s.Radius(radiusMD), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer), btnBorder,
		s.Background(tone.bg), btnBorderLine(tone.border),
		s.Hover(s.Background(tone.bgHover), s.BorderColor(tone.borderHover)),
		s.Pressed(s.Background(tone.bgPressed)),
	).Label(tip).Tooltip(tip).Children(func() {
		if busy == nil {
			ui.Icon(icon).Style(s.Width(16), s.Height(16), s.TextColor(tone.text))
			return
		}
		ui.Show(busy, func() {
			ui.Spinner().Style(s.Width(15), s.Height(15), s.TextColor(tone.text)).Label("正在刷新")
		})
		ui.Show(func() bool { return !busy() }, func() {
			ui.Icon(icon).Style(s.Width(16), s.Height(16), s.TextColor(tone.text))
		})
	})
	b.OnClick(fn)
}

func (a *App) workspaceNotice(t *Tab) {
	ui.Show(func() bool {
		return t.Error.Get() != "" || t.FetchError.Get() != "" || t.SyncError.Get() != ""
	}, func() {
		ui.Column().Style(s.Padding(8, 12)).Children(func() {
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD),
				s.Padding(8, 12), s.Radius(radiusMD),
				s.Background(colWarnBg), s.BorderWidth(1), s.BorderColor(colWarnBorder)).Children(func() {
				ui.Text(func() string {
					switch {
					case t.Error.Get() != "":
						return t.Error.Get()
					case t.FetchError.Get() != "":
						return "获取失败：" + t.FetchError.Get()
					default:
						return "自动同步失败：" + t.SyncError.Get()
					}
				}).Style(s.FontSize(fontSizeSM), s.TextColor(colWarnText), s.MaxLines(2))
				ui.Spacer()
				retry := toneMiniButton("重试", toneSoft)
				retry.OnClick(func() { a.retryActive() })
			})
		})
	})
}

func (a *App) sidebarView(t *Tab) {
	changeTotal := ui.NewMemo(func() int { return changeCount(t.Status.Get()) })
	ui.Column().Style(sideStyle).Children(func() {
		ui.Text("工作区").Style(sideSectionTitle)

		ui.Row().Style(sideMenuRow).
			Checked(func() bool { return t.View.Get() == "status" }).
			Children(func() {
				ui.Icon(iconStatus).Style(s.Width(16), s.Height(16), s.TextColor(func() s.Color {
					if t.View.Get() == "status" {
						return s.Palette.Accent
					}
					return colMuted
				}))
				ui.Text("文件状态")
				ui.Spacer()
				ui.Show(func() bool { return changeTotal.Get() > 0 }, func() {
					ui.Row().Style(
						s.Height(18), s.Padding(0, 6), s.Radius(radiusSM), s.Align(s.Center),
						s.Background(colWarnBg), s.TextColor(colWarnText),
						s.FontSize(fontSizeXS), s.FontWeight(s.Semibold),
					).Children(func() {
						ui.Text(func() string { return fmt.Sprint(changeTotal.Get()) })
					})
				})
			}).OnClick(func() { t.View.Set("status") })

		ui.Row().Style(sideMenuRow).
			Checked(func() bool { return t.View.Get() == "history" }).
			Children(func() {
				ui.Icon(iconHistory).Style(s.Width(16), s.Height(16), s.TextColor(func() s.Color {
					if t.View.Get() == "history" {
						return s.Palette.Accent
					}
					return colMuted
				}))
				ui.Text("历史记录")
			}).OnClick(func() { t.View.Set("history") })

		var filterInput ui.Element
		ui.Column().Style(sideFilterBox).Children(func() {
			ui.Row().Style(filterInputBox).Children(func() {
				ui.Icon(iconSearch).Style(s.Width(14), s.Height(14), s.TextColor(colMuted), s.NoShrink(true))
				filterInput = ui.TextInput(t.Filter).Placeholder("筛选分支或标签").
					Style(s.Grow(1), s.MinWidth(0), s.Height(30), s.FontSize(fontSizeSM),
						s.BorderWidth(0), s.Background(s.Transparent))
				// 空框时显示 Ctrl+F 快捷键徽章；有内容时换成清空按钮。
				ui.Show(func() bool { return t.Filter.Get() == "" }, func() {
					ui.Row().Style(filterHint).Children(func() {
						ui.Text("Ctrl F").Style(s.FontSize(fontSizeXS), s.TextColor(colMuted))
					})
				})
				ui.Show(func() bool { return t.Filter.Get() != "" }, func() {
					clear := ui.Row().Style(
						s.Width(18), s.Height(18), s.Radius(radiusPill), s.Align(s.Center), s.Justify(s.Center),
						s.Cursor(s.CursorPointer), s.Background(colHover), s.NoShrink(true),
					).Label("清空筛选").Tooltip("清空筛选").Children(func() {
						ui.Text("×").Style(s.FontSize(fontSizeMD), s.TextColor(colMuted))
					})
					clear.OnClick(func() { t.Filter.Set("") })
				})
			})
		})
		// Ctrl+F 聚焦筛选框。
		ui.Shortcut(ui.Ctrl, ui.KeyF, func() { filterInput.Focus() })

		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Gap(spaceXS), s.Padding(6, 8)).Children(func() {
				a.sideCollapsible("分支", t.ExpandedBranches, func() {
					ui.For(func() []models.BranchInfo {
						return filterBranches(t.Branches.Get(), t.Filter.Get(), false)
					}, func(b models.BranchInfo) string { return b.Name }, func(b models.BranchInfo) {
						a.branchRow(t, b)
					})
				})
				a.sideCollapsible("标签", t.ExpandedTags, func() {
					ui.For(func() []models.TagInfo {
						return filterTags(t.Tags.Get(), t.Filter.Get())
					}, func(tag models.TagInfo) string { return tag.Name }, func(tag models.TagInfo) {
						a.tagRow(t, tag)
					})
				})
				a.sideCollapsible("远程", t.ExpandedRemotes, func() {
					ui.For(func() []models.BranchInfo {
						return filterBranches(t.Branches.Get(), t.Filter.Get(), true)
					}, func(b models.BranchInfo) string { return b.Name }, func(b models.BranchInfo) {
						a.branchRow(t, b)
					})
				})
			})
		})
	})
}

// sideCollapsible 是侧边栏的分组折叠标题。用 CollapsibleBase 自己搭标题行，
// 让 chevron 与文字在固定高度的行里真正垂直居中（默认 Collapsible 的箭头偏上）。
func (a *App) sideCollapsible(label string, open *ui.Signal[bool], fn func()) {
	parts := ui.CollapsibleBase(open)
	parts.Trigger.Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM),
		s.MinHeight(28), s.Padding(0, 8), s.Radius(radiusSM),
		s.Cursor(s.CursorPointer), s.FontSize(fontSizeMD), s.TextColor(colSecondary),
		s.Hover(s.Background(colHover)),
	).Children(func() {
		ui.Icon(func() *ui.SVG {
			if open.Get() {
				return iconChevronDown
			}
			return iconChevronRight
		}).Style(s.Width(14), s.Height(14), s.NoShrink(true), s.TextColor(colMuted))
		ui.Text(label).Style(s.SingleLine(true))
	})
	parts.Panel(func(panel ui.Element) {
		// 列表相对标题向右缩进一点，形成分组层级。
		panel.Style(s.Padding(0, 0, 0, 12))
		fn()
	})
}

func filterBranches(list []models.BranchInfo, filter string, remote bool) []models.BranchInfo {
	q := strings.ToLower(strings.TrimSpace(filter))
	var out []models.BranchInfo
	for _, b := range list {
		if b.IsRemote != remote {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(branchDisplayName(b.Name)), q) {
			continue
		}
		out = append(out, b)
	}
	return out
}

func filterTags(list []models.TagInfo, filter string) []models.TagInfo {
	q := strings.ToLower(strings.TrimSpace(filter))
	var out []models.TagInfo
	for _, tag := range list {
		if q != "" && !strings.Contains(strings.ToLower(tag.Name), q) {
			continue
		}
		out = append(out, tag)
	}
	return out
}

func (a *App) branchRow(t *Tab, b models.BranchInfo) {
	label := branchDisplayName(b.Name)
	var cancel func()
	row := ui.Row().Style(sideRow).
		Checked(func() bool { return b.IsCurrent }).
		Children(func() {
			ui.Icon(iconBranch).Style(s.Width(13), s.Height(13),
				s.TextColor(func() s.Color {
					if b.IsCurrent {
						return s.Palette.Accent
					}
					return colMuted
				}))
			ui.Text(label).Style(s.FontSize(fontSizeSM), s.SingleLine(true), s.Grow(1))
			ui.Show(func() bool { return b.Ahead > 0 }, func() {
				tonePill(fmt.Sprintf("↑%d", b.Ahead), buttonTone{
					bg: colInfoBg, border: colInfoBg, text: colInfoText, textHover: colInfoText,
				})
			})
			ui.Show(func() bool { return b.Behind > 0 }, func() {
				tonePill(fmt.Sprintf("↓%d", b.Behind), buttonTone{
					bg: colWarnBg, border: colWarnBg, text: colWarnText, textHover: colWarnText,
				})
			})
		})
	row.Tooltip(func() string {
		if b.Upstream != "" {
			return b.Name + "  →  " + b.Upstream
		}
		return b.Name
	})
	row.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerPress {
			return
		}
		if ev.Clicks == 1 {
			if cancel != nil {
				cancel()
			}
			cancel = ui.Current().After(250*time.Millisecond, func() {
				a.locateRef(t, label, "")
			})
			return
		}
		if cancel != nil {
			cancel()
			cancel = nil
		}
		a.checkoutBranch(t, b.Name)
	})
	row.ContextMenu(func(m *ui.Menu) {
		if !b.IsRemote {
			m.Item("切换到此分支").OnClick(func() { a.checkoutBranch(t, b.Name) })
			m.Separator()
			m.Item("重命名…").OnClick(func() { a.openRenameBranch(t, b.Name) })
			m.Item("删除分支…").Disabled(b.IsCurrent).Danger().OnClick(func() { a.confirmDeleteBranch(t, b.Name) })
			return
		}
		m.Item("切换到此分支").OnClick(func() { a.checkoutBranch(t, b.Name) })
		m.Separator()
		m.Item("删除远程分支…").Disabled(strings.HasSuffix(b.Name, "/HEAD")).
			OnClick(func() { a.confirmDeleteRemoteBranch(t, b.Name) })
	})
}

func (a *App) tagRow(t *Tab, tag models.TagInfo) {
	var cancel func()
	row := ui.Row().Style(sideRow).Children(func() {
		ui.Icon(iconTag).Style(s.Width(13), s.Height(13), s.TextColor(colRefTag))
		ui.Text(tag.Name).Style(s.FontSize(fontSizeSM), s.SingleLine(true), s.Grow(1))
		ui.Show(func() bool { return len(tag.Remotes) > 0 }, func() {
			tonePill("远程", buttonTone{
				bg: colInfoBg, border: colInfoBg, text: colInfoText, textHover: colInfoText,
			})
		})
	})
	row.Tooltip(func() string {
		if tag.Message != "" {
			return tag.Name + "：" + tag.Message
		}
		return tag.Name + "：" + tag.Hash
	})
	row.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerPress || ev.Clicks != 1 {
			return
		}
		if cancel != nil {
			cancel()
		}
		cancel = ui.Current().After(250*time.Millisecond, func() {
			a.locateRef(t, tag.Name, tag.Hash)
		})
	})
	row.ContextMenu(func(m *ui.Menu) {
		m.Item("在历史中定位").OnClick(func() { a.locateRef(t, tag.Name, tag.Hash) })
		m.Separator()
		m.Item("推送标签").Disabled(len(t.Remotes.Peek()) == 0).OnClick(func() { a.pushTag(t, tag.Name) })
		m.Item("删除标签…").Danger().OnClick(func() { a.openDeleteTag(t, tag.Name) })
	})
}

func (a *App) locateRef(t *Tab, name, hash string) {
	t.View.Set("history")
	t.Filter.Set("")
	if hash == "" {
		for _, c := range t.Commits.Peek() {
			for _, ref := range c.Refs {
				label := formatRefLabel(ref)
				if label == name || strings.HasSuffix(label, "/"+name) || strings.HasSuffix(name, "/"+label) {
					hash = c.Hash
					break
				}
			}
			if hash != "" {
				break
			}
		}
	}
	if hash == "" {
		for _, tag := range t.Tags.Peek() {
			if tag.Name == name {
				hash = tag.Hash
				break
			}
		}
	}
	if hash == "" {
		a.toast("未在历史记录中找到对应位置")
		return
	}
	// 标签给的是短哈希（注解标签还可能是 tag 对象哈希），这里换成完整提交哈希。
	if full := resolveCommitHash(t.Commits.Peek(), hash); full != "" {
		hash = full
	}
	// 目标提交可能还在首屏之外：历史视图会按需追加分页，找到后滚动并选中。
	t.SelectedCommit.Set(hash)
	t.Locate.Set("")
	t.Locate.Set(hash)
}

// resolveCommitHash 在已加载的提交里按完整哈希或短哈希前缀找到完整哈希。
func resolveCommitHash(commits []models.CommitInfo, hash string) string {
	if hash == "" {
		return ""
	}
	for _, c := range commits {
		if c.Hash == hash {
			return c.Hash
		}
	}
	for _, c := range commits {
		if strings.HasPrefix(c.Hash, hash) {
			return c.Hash
		}
	}
	return ""
}

// commitLoaded 报告 hash（完整或短哈希）是否在当前已加载的提交列表里。
func commitLoaded(t *Tab, hash string) bool {
	return resolveCommitHash(t.Commits.Peek(), hash) != ""
}

func (a *App) statusView(t *Tab) {
	// 列表与计数按状态缓存，避免每次重绘都重新构造切片/统计去重集合。
	staged := ui.NewMemoFunc(func() []fileChangeRow {
		list := t.Status.Get().Staged
		if len(list) == 0 {
			return nil
		}
		out := make([]fileChangeRow, len(list))
		for i, f := range list {
			out[i] = fileChangeRow{File: f, Staged: true}
		}
		return out
	}, nil)
	unstaged := ui.NewMemoFunc(func() []fileChangeRow {
		st := t.Status.Get()
		total := len(st.Unstaged) + len(st.Untracked)
		if total == 0 {
			return nil
		}
		out := make([]fileChangeRow, 0, total)
		for _, f := range st.Unstaged {
			out = append(out, fileChangeRow{File: f, Staged: false})
		}
		for _, f := range st.Untracked {
			out = append(out, fileChangeRow{File: f, Staged: false})
		}
		return out
	}, nil)
	conflicts := ui.NewMemoFunc(func() []fileChangeRow {
		list := t.Status.Get().Conflicts
		if len(list) == 0 {
			return nil
		}
		out := make([]fileChangeRow, len(list))
		for i, f := range list {
			out[i] = fileChangeRow{File: f, Staged: false}
		}
		return out
	}, nil)
	stagedRows := func() []fileChangeRow { return staged.Get() }
	unstagedRows := func() []fileChangeRow { return unstaged.Get() }
	conflictRows := func() []fileChangeRow { return conflicts.Get() }

	ui.Column().Style(panelStyle).Children(func() {
		// 两边都空时仍各占一半撑满内容区；只有一边有内容时，空的一边才收窄让位。
		bothEmpty := func() bool { return len(staged.Get()) == 0 && len(unstaged.Get()) == 0 }

		files := ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
		files.Children(func() {
			a.fileSection(t, "已暂存", stagedRows,
				func() bool { return len(staged.Get()) > 0 || bothEmpty() },
				"暂无已暂存文件", "全部取消", "取消暂存", toneSoft, toneSoft,
				func(bool) { a.unstageSelectedOrAll(t, true) }, func(bool) { a.unstageSelectedOrAll(t, false) })

			a.fileSection(t, "待暂存", unstagedRows,
				func() bool { return len(unstaged.Get()) > 0 || bothEmpty() },
				"工作区干净", "全部暂存", "暂存选中", toneSoft, toneSoft,
				func(bool) { a.stageSelectedOrAll(t, true) }, func(bool) { a.stageSelectedOrAll(t, false) })

			ui.Show(func() bool { return len(conflicts.Get()) > 0 }, func() {
				a.fileSection(t, "冲突", conflictRows, func() bool { return true },
					"", "全部暂存", "暂存选中", toneSoft, toneSoft,
					func(bool) { a.stageSelectedOrAll(t, true) }, func(bool) { a.stageSelectedOrAll(t, false) })
			})
		})
		a.commitPanel(t)
	})
}

func (a *App) fileSection(t *Tab, title string, list func() []fileChangeRow, grow func() bool, empty,
	allLabel, selLabel string, allTone, selTone buttonTone,
	allFn, selFn func(bool)) {
	ui.Column().Style(
		// grow 为真时占满剩余高度；否则收成固定小高度，把空间让给有文件的列表。
		s.Dynamic(func() s.Attr {
			if grow() {
				return s.Of(s.Grow(1), s.MinHeight(0))
			}
			return s.Of(s.Height(160), s.NoShrink(true))
		}),
		s.Width(s.Fill),
		s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colHairline),
	).Children(func() {
		ui.Row().Style(panelHeader).Children(func() {
			ui.Text(title).Style(panelTitle,
				s.TextColor(func() s.Color {
					if title == "冲突" {
						return s.Palette.Danger
					}
					return colSecondary
				}))
			ui.Row().Style(countBadge,
				s.When(title == "冲突", s.Background(colDangerBg), s.TextColor(colDangerText)),
			).Children(func() {
				ui.Text(func() string { return fmt.Sprint(len(list())) })
			})
			// 文件状态色图例：悬停 ? 即可看到各字母与颜色的含义。
			if title == "已暂存" || title == "待暂存" {
				// 徽章用 Row 容器居中子元素：Align/Justify 是容器属性，直接设在 Text 上对字形无效。
				ui.Row().Style(
					s.Width(15), s.Height(15), s.Radius(radiusPill), s.Align(s.Center), s.Justify(s.Center),
					s.Background(colHover), s.Cursor(s.CursorPointer),
				).Tooltip("文件状态：M 修改 · A 新增 · D 删除 · R 重命名 · C 复制 · ? 未跟踪 · ! 冲突").Children(func() {
					ui.Text("?").Style(s.FontSize(fontSizeXS), s.FontWeight(s.Semibold), s.TextColor(colMuted))
				})
			}
			ui.Spacer()
			// 空列表时隐藏批量操作按钮，避免一排置灰按钮占据视觉空间。
			ui.Show(func() bool { return len(list()) > 0 }, func() {
				all := toneMiniButton(allLabel, allTone)
				all.OnClick(func() { allFn(true) })
				sel := toneMiniButton(selLabel, selTone)
				sel.Disabled(func() bool {
					sel := t.Selected.Get()
					for _, r := range list() {
						if sel[r.File.Path] {
							return false
						}
					}
					return true
				})
				sel.OnClick(func() { selFn(false) })
			})
		})
		if title == "冲突" {
			ui.Text("双击打开编辑器；解决冲突后必须暂存，再提交完成合并").
				Style(s.FontSize(fontSizeXS), s.TextColor(colSecondary), s.Padding(0, 12, 6, 12),
					s.Background(colSidebar))
		}
		ui.Show(func() bool { return len(list()) == 0 }, func() {
			// 空状态：图标徽章 + 主标题 + 副标题，按分区给出更贴合的引导。
			// 用 Grow(1) 的普通 Column 撑满内容区并真正垂直居中；ScrollView 内按内容高度布局，无法居中。
			badgeIcon, hint := iconCheck, ""
			switch title {
			case "已暂存":
				badgeIcon = iconDoc
				hint = "从待暂存中选择文件加入"
			case "待暂存":
				hint = "工作区很干净，无待暂存更改"
			}
			ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill),
				s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Center),
				s.Gap(spaceSM), s.Padding(16, 12)).Children(func() {
				ui.Row().Style(
					s.Width(44), s.Height(44), s.Radius(radiusXL),
					s.Background(colAccentDim), s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					ui.Icon(badgeIcon).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.Accent))
				})
				ui.Text(empty).Style(s.FontSize(fontSizeMD), s.FontWeight(s.Medium), s.TextColor(colSecondary))
				if hint != "" {
					ui.Text(hint).Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.SingleLine(true), s.MaxLines(1))
				}
			})
		}, func() {
			ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Gap(0), s.Padding(4, 0)).Children(func() {
					ui.For(list, func(r fileChangeRow) string {
						return fmt.Sprintf("%v|%s|%s|%v", title, r.File.Path, r.File.Status, r.File.PartiallyStaged)
					}, func(r fileChangeRow) {
						a.fileRow(t, r)
					})
				})
			})
		})
	})
}

func (a *App) fileRow(t *Tab, r fileChangeRow) {
	selected := func() bool { return t.Selected.Get()[r.File.Path] }
	// 大文件（≥ 1 MB）在工作区的字节数；查不到表示是正常大小的文件。
	largeSize := func() (int64, bool) {
		size, ok := t.FileSizes.Get()[r.File.Path]
		return size, ok
	}
	row := ui.Row().Style(fileRowStyle).Checked(selected).Children(func() {
		fileStatusBadge(r.File.Status)
		ui.Row().Style(fileNameRow).Children(func() {
			ui.Text(r.File.Path).Style(filePathText, s.MinWidth(0),
				s.TextColor(func() s.Color {
					if _, ok := largeSize(); ok {
						return colWarnText
					}
					return s.Palette.Text
				}))
			ui.Show(func() bool { _, ok := largeSize(); return ok }, func() {
				fileSizeBadge(func() string {
					size, _ := largeSize()
					return formatSize(size)
				})
			})
		})
		ui.Show(func() bool { return r.File.PartiallyStaged }, func() {
			ui.Text("部分暂存").Style(s.FontSize(fontSizeXS), s.TextColor(colWarnText))
		})
		if r.File.Status == "conflict" {
			b := toneGhostButton("编辑", toneSoft)
			b.OnClick(func() { a.openFileInEditor(t, r.File.Path) })
		} else if r.Staged {
			b := toneGhostButton("取消暂存", toneSoft)
			b.OnClick(func() { a.unstageFiles(t, []string{r.File.Path}, false) })
		} else {
			b := toneGhostButton("暂存", toneSoft)
			b.OnClick(func() { a.stageFiles(t, []string{r.File.Path}, false) })
		}
	})
	row.OnClick(func() { a.toggleFile(t, r.File.Path) })
	row.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Clicks == 2 {
			if r.File.Status == "conflict" {
				a.openFileInEditor(t, r.File.Path)
				return
			}
			a.openFileDiff(t, r.File.Path, r.Staged, r.File.Status == "untracked")
		}
	})
	row.ContextMenu(func(m *ui.Menu) {
		m.Item("查看差异").OnClick(func() { a.openFileDiff(t, r.File.Path, r.Staged, r.File.Status == "untracked") })
		if !r.Staged {
			m.Item("暂存").OnClick(func() { a.stageFiles(t, []string{r.File.Path}, false) })
			m.Item("丢弃更改…").Danger().OnClick(func() {
				a.discardPaths(t, []string{r.File.Path})
			})
		} else {
			m.Item("取消暂存").OnClick(func() { a.unstageFiles(t, []string{r.File.Path}, false) })
		}
		m.Separator()
		m.Item("在编辑器中打开").OnClick(func() { a.openFileInEditor(t, r.File.Path) })
		m.Item("复制路径").OnClick(func() { a.copyPath(r.File.Path) })
	})
}

func fileStatusColor(status string) s.Color {
	switch status {
	case "modified":
		return colStatusModified
	case "added", "untracked":
		return colStatusAdded
	case "deleted", "conflict":
		return colStatusDeleted
	case "renamed", "copied":
		return colStatusRenamed
	default:
		return colSecondary
	}
}

// fileStatusBadge 是文件列表中统一的字母徽章：工作区、丢弃弹窗与提交详情共用。
func fileStatusBadge(status string) ui.Element {
	colour := fileStatusColor(status)
	return ui.Row().Style(fileStatusBox, s.Background(colour.Alpha(0.14)), s.TextColor(colour)).
		Children(func() {
			ui.Text(fileStatusText(status))
		})
}

// fileSizeBadge 是文件后的大文件大小胶囊：工作区与大文件提醒弹窗共用。
func fileSizeBadge(size func() string) ui.Element {
	return ui.Row().Style(fileSizeTag).Children(func() {
		ui.Text(size)
	})
}

func (a *App) commitPanel(t *Tab) {
	stagedCount := ui.NewMemo(func() int { return stagedChangeCount(t.Status.Get()) })
	partialStagedCount := ui.NewMemo(func() int {
		n := 0
		for _, f := range t.Status.Get().Unstaged {
			if f.PartiallyStaged {
				n++
			}
		}
		return n
	})
	ui.Column().Style(commitPanelStyle).Children(func() {
		ui.Row().Style(commitHeader).Children(func() {
			ui.Text("提交信息").Style(s.FontSize(fontSizeMD), s.FontWeight(s.Semibold))
			ui.Show(func() bool { return t.Repo.Get().IsMerging }, func() {
				ui.Row().Style(statusTag, s.Background(colWarnBg), s.TextColor(colWarnText)).Children(func() {
					ui.Text("合并中")
				})
			})
			ui.Show(func() bool { return len(t.Status.Get().Conflicts) > 0 }, func() {
				ui.Row().Style(statusTag, s.Background(colDangerBg), s.TextColor(colDangerText)).Children(func() {
					ui.Text(func() string { return fmt.Sprintf("%d 个冲突待解决", len(t.Status.Get().Conflicts)) })
				})
			})
			ui.Spacer()
			ui.Text("Ctrl + Enter").Style(s.FontSize(fontSizeXS), s.TextColor(colMuted))
		})
		ui.TextArea(t.Draft).Placeholder("描述本次更改...").
			Style(s.Grow(1), s.Width(s.Fill), s.FontSize(fontSizeSM), s.Padding(8, 10),
				s.Radius(radiusMD), s.BorderWidth(1), s.BorderColor(colFieldBorder),
				s.Background(s.Palette.Surface), s.PlaceholderColor(colMuted),
				s.Focused(s.BorderColor(colAccentBorder))).Disabled(func() bool {
			// 这里必须用 Get 订阅状态：用 Peek 不会建立绑定，状态异步到达后
			// 输入框会一直停在初始的禁用态，导致提交信息根本没法输入。
			st := t.Status.Get()
			return len(st.Conflicts) > 0 || stagedCount.Get() == 0
		})
		ui.Row().Style(commitFooter).Children(func() {
			ui.Row().Style(s.Direction(s.Horizontal), s.Gap(spaceXS), s.Align(s.Center)).Children(func() {
				ui.Text("已暂存").Style(s.FontSize(fontSizeSM), s.TextColor(colSecondary))
				ui.Text(func() string {
					return fmt.Sprint(stagedCount.Get())
				}).Style(s.FontSize(fontSizeSM), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
				ui.Text("个文件").Style(s.FontSize(fontSizeSM), s.TextColor(colSecondary))
				ui.Show(func() bool { return partialStagedCount.Get() > 0 }, func() {
					ui.Text(func() string {
						return fmt.Sprintf("，%d 个部分暂存", partialStagedCount.Get())
					}).Style(s.FontSize(fontSizeSM), s.TextColor(colSecondary))
				})
			})
			ui.Spacer()
			commitBtn := ui.PrimaryButton("").Style(
				s.Height(30), s.MinWidth(64), s.Radius(radiusMD), s.FontSize(fontSizeSM), btnFontWeight,
				s.Cursor(s.CursorPointer),
			)
			commitBtn.Disabled(func() bool { return !canCommit(t) })
			commitBtn.OnClick(func() { a.commitActive(false) })
			commitBtn.Label("提交")
			commitBtn.Children(func() {
				ui.Icon(iconCheck).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.AccentText))
				ui.Text("提交")
			})

			hasRemote := func() bool {
				for _, r := range t.Remotes.Get() {
					if strings.TrimSpace(r.URL) != "" {
						return true
					}
				}
				return false
			}
			ui.Show(hasRemote, func() {
				btn := ui.Button("").Style(toneButtonStyle(toneAccent), s.MinWidth(96))
				btn.Disabled(func() bool { return !canCommit(t) })
				btn.OnClick(func() { a.commitActive(true) })
				btn.Label("提交并推送")
				btn.Children(func() {
					ui.Icon(iconPush).Style(s.Width(14), s.Height(14), s.TextColor(toneAccent.text))
					ui.Text("提交并推送")
				})
			})
		})
	})
	ui.Shortcut(ui.Cmd, ui.KeyEnter, func() {
		if canCommit(t) {
			a.commitActive(false)
		}
	})
	ui.Watch(func() models.RepoInfo { return t.Repo.Get() }, func(repo, prev models.RepoInfo) {
		if repo.IsMerging && !prev.IsMerging && strings.TrimSpace(t.Draft.Peek()) == "" &&
			repo.SuggestedCommitMessage != "" {
			t.Draft.Set(repo.SuggestedCommitMessage)
		}
		if !repo.IsMerging && prev.IsMerging {
			t.Draft.Set("")
		}
	})
}

// canCommit 判断当前能否提交。这里必须用 Get 读取信号：它会出现在
// Disabled 之类的绑定里，用 Peek 建不起依赖，按钮会一直停在初始禁用态。
func canCommit(t *Tab) bool {
	st := t.Status.Get()
	if len(st.Conflicts) > 0 || stagedChangeCount(st) == 0 {
		return false
	}
	if strings.TrimSpace(t.Draft.Get()) != "" {
		return true
	}
	return t.Repo.Get().IsMerging
}
