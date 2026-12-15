package main

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/z-git-tools/mygo/internal/models"
)

func formRow(label string, content func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(spaceSM)).Children(func() {
		ui.Text(label).Style(s.FontSize(fontSizeSM), s.FontWeight(s.Medium), s.TextColor(colSecondary))
		ui.Column().Style(s.Gap(spaceSM), s.Width(s.Fill)).Children(content)
	})
}

// dialogBounds 设置弹窗面板尺寸，并用百分比上限保证内容在小窗口里不被裁掉。
// 面板统一用 Surface 底 + 更大的双层投影，和浮层卡片形成一致的层级。
func dialogBounds(panel ui.Element, w, h float32) {
	attrs := []s.Attr{
		s.Width(s.Px(w)), s.MaxWidth(s.Percent(94)),
		s.Background(s.Palette.Surface), s.BorderColor(colCardBorder),
		s.Radius(radiusXL), s.Shadow(shadowDialog),
	}
	if h > 0 {
		attrs = append(attrs, s.Height(s.Px(h)))
	}
	attrs = append(attrs, s.MaxHeight(s.Percent(92)))
	panel.Style(attrs...)
}

func dialogButtons(cancel func(), okLabel string, ok func(), disabled func() bool) {
	dialogButtonsLeading(nil, cancel, okLabel, ok, disabled)
}

// dialogButtonsLeading 与 dialogButtons 相同，但可在页脚左侧放一个操作
// （如“添加远程仓库”），取消/确定仍靠右。
func dialogButtonsLeading(leading func(), cancel func(), okLabel string, ok func(), disabled func() bool) {
	ui.Row().Style(dlgFooter).Children(func() {
		if leading != nil {
			leading()
			ui.Spacer()
		}
		ui.Button("取消").Style(
			s.Height(30), s.Padding(0, 14), s.Radius(radiusMD), s.Cursor(s.CursorPointer),
			btnBorder, btnBorderLine(toneSoft.border), s.Background(toneSoft.bg),
			s.TextColor(toneSoft.text), s.FontSize(fontSizeSM), btnFontWeight,
			s.Hover(s.Background(toneSoft.bgHover), s.BorderColor(toneSoft.borderHover)),
			s.Pressed(s.Background(toneSoft.bgPressed)),
		).OnClick(cancel)
		btn := ui.PrimaryButton(okLabel).Style(s.Height(30), s.Padding(0, 16), s.Radius(radiusMD), s.FontSize(fontSizeSM), btnFontWeight, s.Cursor(s.CursorPointer))
		if disabled != nil {
			btn.Disabled(disabled)
		}
		btn.OnClick(ok)
	})
}

func (a *App) mountDialogs() {
	a.cloneDialog()
	a.pushDialog()
	a.remoteSettingsDialog()
	a.systemSettingsDialog()
	a.defaultMainDialog()
	a.commitLogDialog()
	// 提交详情里可以再打开文件差异，所以让文件差异的层建在提交详情之后，
	// 保证后打开的差异弹窗显示在最上层。
	a.commitDetailDialog()
	a.diffDialog()
	a.branchDialogs()
	a.tagDialogs()
	a.discardDialog()
	a.replaceTabDialog()
	a.tabOrderDialog()
	a.gitUserDialog()
	a.credentialDialog()
	a.batchResultDialog()
	a.largeFilesDialog()
	a.updateDialog()
	a.errorDialog()
	a.batchProgressOverlay()
	a.commitPushOverlay()
	a.updateOverlay()
}

func (a *App) cloneDialog() {
	ui.Dialog(a.dialogClone, func(panel ui.Element) {
		dialogBounds(panel, 520, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("克隆远程仓库")
		ui.Text("克隆远程仓库").Style(dlgTitle)
		ui.Text("将远程仓库克隆到本地目录。文件夹名称留空时使用仓库名。").Style(smallText)
		formRow("仓库地址", func() {
			ui.TextInput(a.cloneURL).Placeholder("https://github.com/user/repo.git").Style(formInput)
		})
		formRow("目标目录", func() {
			ui.Row().Style(dialogRow, s.Width(s.Fill)).Children(func() {
				ui.TextInput(a.cloneParent).Style(s.Grow(1))
				ui.Button("浏览…").Style(plainButtonStyle).OnClick(func() {
					a.pickDirectory("选择克隆目标目录", func(path string) { a.cloneParent.Set(path) })
				})
			})
		})
		formRow("文件夹名称", func() {
			ui.TextInput(a.cloneFolder).Placeholder("留空则自动使用仓库名").Style(formInput)
		})
		dialogButtons(func() { a.dialogClone.Set(false) }, "克隆", func() {
			a.cloneRepository(a.cloneURL.Peek(), a.cloneParent.Peek(), a.cloneFolder.Peek())
		}, func() bool {
			// 绑定的禁用判断要用 Get 建立依赖，Peek 会让按钮一直停在打开时的状态。
			return strings.TrimSpace(a.cloneURL.Get()) == "" || strings.TrimSpace(a.cloneParent.Get()) == ""
		})
	})
}

func (a *App) pushDialog() {
	ui.Dialog(a.dialogPush, func(panel ui.Element) {
		dialogBounds(panel, 760, 560)
		panel.Style(s.Gap(spaceMD))
		panel.Label("推送")
		ui.Text("推送到远程").Style(dlgTitle)
		t := a.active()
		selectedCount := ui.NewMemo(func() int {
			n := 0
			for _, r := range a.pushRows {
				if r.selected.Get() {
					n++
				}
			}
			return n
		})
		if t != nil {
			names := remoteNames(t.Remotes.Peek())
			formRow("远程", func() {
				ui.Row().Style(dialogRow).Children(func() {
					ui.Select(a.pushRemote, names).Style(s.Width(220), s.Cursor(s.CursorPointer))
					ui.Text(func() string { return a.pushRemote.Get() }).Style(smallText)
				})
			})
			ui.Row().Style(dialogRow).Children(func() {
				ui.Button("全选").Style(plainButtonStyle).OnClick(func() {
					for _, r := range a.pushRows {
						r.selected.Set(true)
					}
				})
				ui.Button("全不选").Style(plainButtonStyle).OnClick(func() {
					for _, r := range a.pushRows {
						r.selected.Set(false)
					}
				})
				ui.Spacer()
				ui.Text(func() string { return fmt.Sprintf("已选择 %d 个分支", selectedCount.Get()) }).Style(smallText)
			})
			ui.Row().Style(panelHeader).Children(func() {
				ui.Text("").Style(s.Width(24))
				ui.Text("本地分支").Style(s.Width(200), s.FontSize(fontSizeXS), s.TextColor(s.Palette.TextMuted))
				ui.Text("远程分支").Style(s.Width(220), s.FontSize(fontSizeXS), s.TextColor(s.Palette.TextMuted))
				ui.Text("跟踪").Style(s.FontSize(fontSizeXS), s.TextColor(s.Palette.TextMuted))
			})
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.For(a.pushRows, func(r *pushRow) string { return r.local }, func(r *pushRow) {
						ui.Row().Style(fileRowStyle, s.Padding(2, 6)).Children(func() {
							ui.Row().Style(checkBox).Checked(r.selected).
								OnClick(func() { r.selected.Set(!r.selected.Peek()) }).Children(func() {
								ui.Show(func() bool { return r.selected.Get() }, func() {
									ui.Icon(iconCheck).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.AccentText))
								})
							})
							ui.Text(r.local).Style(s.Width(200), s.FontSize(fontSizeSM), s.SingleLine(true))
							ui.TextInput(r.remote).Style(s.Width(220), s.FontSize(fontSizeSM))
							ui.Checkbox(r.track, "").Style(s.Cursor(s.CursorPointer))
						})
					})
				})
			})
			ui.Row().Style(dialogRow).Children(func() {
				ui.Checkbox(a.pushTags, "推送所有标签").Style(s.Cursor(s.CursorPointer))
				ui.Checkbox(a.pushForce, "强制推送").Style(s.Cursor(s.CursorPointer))
				ui.Text("强制推送使用 --force-with-lease").Style(smallText)
			})
		} else {
			ui.Column().Style(s.Grow(1), s.Width(s.Fill))
		}
		dialogButtons(func() { a.dialogPush.Set(false) }, "推送", func() {
			if t != nil {
				a.submitPush(t)
			}
		}, func() bool {
			if t == nil {
				return true
			}
			return strings.TrimSpace(a.pushRemote.Get()) == "" || selectedCount.Get() == 0
		})
	})
}

func remoteNames(list []models.RemoteInfo) []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range list {
		if seen[r.Name] {
			continue
		}
		seen[r.Name] = true
		out = append(out, r.Name)
	}
	return out
}

func (a *App) remoteSettingsDialog() {
	ui.Dialog(a.dialogRemoteSettings, func(panel ui.Element) {
		dialogBounds(panel, 620, 560)
		panel.Style(s.Gap(spaceLG))
		panel.Label("仓库设置")

		// 标题区：图标徽章 + 标题 + 说明，和设置类弹窗的设计语言一致。
		ui.Row().Style(dialogRow).Children(func() {
			ui.Row().Style(
				s.Width(36), s.Height(36), s.Radius(radiusLG),
				s.Background(colAccentDim), s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Icon(iconFetch).Style(s.Width(19), s.Height(19), s.TextColor(s.Palette.Accent))
			})
			ui.Column().Style(s.Gap(spaceXS)).Children(func() {
				ui.Text("远程仓库").Style(dlgTitle)
				ui.Text("管理此仓库的远程地址；名称与地址均不能为空，修改名称会先删除旧远程再添加。").Style(smallText)
			})
		})

		// 每个远程做成独立卡片：顶部是名称与删除，内部是带边框的名称/地址输入框。
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(spaceMD)).Children(func() {
				// 打开时焦点落在第一张卡片的地址框：AutoFocus 只在首次显示时触发一次，
				// 且仅挂在第一行，避免多行时互相抢焦点。
				focusURL := true
				ui.For(a.remoteRows, func(r *remoteRowState) string { return fmt.Sprint(r) }, func(r *remoteRowState) {
					ui.Show(func() bool { return !r.deleted.Get() }, func() {
						ui.Column().Style(remoteCardStyle).Children(func() {
							ui.Row().Style(dialogRow).Children(func() {
								ui.Icon(iconFetch).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.Accent))
								ui.Text(func() string {
									if n := strings.TrimSpace(r.name.Get()); n != "" {
										return n
									}
									return "新远程"
								}).Style(s.FontSize(fontSizeMD), s.FontWeight(s.Semibold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
								del := toneMiniButton("删除", toneDanger)
								del.OnClick(func() { r.deleted.Set(true) })
							})
							formRow("名称", func() {
								ui.TextInput(r.name).Placeholder("例如 origin").Style(formInput)
							})
							formRow("地址", func() {
								url := ui.TextInput(r.url).Placeholder("https://github.com/user/repo.git").Style(formInput)
								if focusURL {
									// Focus 对尚未显示的控件会延后到它出现时再取焦点，
									// 适合包在 Show 里的卡片；仅第一行，避免多行抢焦点。
									url.Focus()
									focusURL = false
								}
							})
						})
					})
				})
				// 没有任何有效远程时给出引导，避免只剩一个空列表区域。
				ui.Show(func() bool {
					for _, r := range a.remoteRows.Get() {
						if !r.deleted.Get() {
							return false
						}
					}
					return true
				}, func() {
					ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center),
						s.Gap(spaceSM), s.Padding(24, 12)).Children(func() {
						ui.Icon(iconFetch).Style(s.Width(28), s.Height(28), s.TextColor(colMuted))
						ui.Text("还没有远程仓库").Style(s.FontSize(fontSizeMD), s.FontWeight(s.Medium), s.TextColor(colSecondary))
						ui.Text("点击下方「添加远程仓库」开始配置").Style(smallText)
					})
				})
			})
		})

		// 「添加远程仓库」放在页脚左侧，取消/保存仍靠右。
		dialogButtonsLeading(func() {
			add := toneButton("添加远程仓库", toneSoft, iconPlus)
			add.OnClick(func() { a.addRemoteRow() })
		}, func() { a.dialogRemoteSettings.Set(false) }, "保存", func() {
			if t := a.active(); t != nil {
				a.saveRemoteRows(t)
			}
		}, nil)
	})
}

// dialogSection 是参考项目设置弹窗里的“标题 + 说明 + 控件”分区。
// 分区之间留线条与留白，长表单扫读时能一眼分清段落。
func dialogSection(title, hint string, content func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(spaceSM), s.Padding(10, 0, 0, 0),
		s.BorderWidth(0.5, 0, 0, 0), s.BorderColor(colHairline)).Children(func() {
		ui.Text(title).Style(s.FontSize(fontSizeMD), s.FontWeight(s.Semibold))
		if hint != "" {
			ui.Text(hint).Style(s.FontSize(fontSizeSM), s.TextColor(colMuted), s.MaxLines(3))
		}
		content()
	})
}

func (a *App) systemSettingsDialog() {
	ui.Dialog(a.dialogSysSettings, func(panel ui.Element) {
		dialogBounds(panel, 560, 0)
		panel.Style(s.Gap(spaceLG))
		panel.Label("系统设置")
		ui.Text("系统设置").Style(dlgTitle)
		dialogSection("主题", "", func() {
			ui.RadioGroup(func() {
				ui.Radio(a.sysTheme, "light", "亮色").Style(s.Cursor(s.CursorPointer))
				ui.Radio(a.sysTheme, "dark", "暗色").Style(s.Cursor(s.CursorPointer))
			}).Style(s.Direction(s.Horizontal), s.Gap(spaceLG))
		})
		dialogSection("自动刷新间隔", "定时刷新所有已打开仓库标签本地状态的间隔（秒），最小 3 秒。", func() {
			ui.Row().Style(dialogRow).Children(func() {
				ui.TextInput(a.sysInterval).Style(s.Width(120))
				ui.Text("秒").Style(smallText)
			})
		})
		dialogSection("默认文件编辑器", "冲突文件双击时将使用此编辑器打开。请填写可执行文件路径。", func() {
			ui.Row().Style(dialogRow, s.Width(s.Fill)).Children(func() {
				ui.TextInput(a.sysEditor).Placeholder("例如 C:\\Program Files\\...\\Code.exe").Style(s.Grow(1))
				ui.Button("浏览").Style(
					s.Height(30), s.Padding(0, 14), s.Radius(radiusMD), s.Cursor(s.CursorPointer),
					btnBorder, btnBorderLine(toneSoft.border), s.Background(toneSoft.bg),
					s.TextColor(toneSoft.text), s.FontSize(fontSizeSM), btnFontWeight,
					s.Hover(s.Background(toneSoft.bgHover), s.BorderColor(toneSoft.borderHover)),
				).OnClick(func() { a.checkEditorPath() })
			})
		})
		dialogSection("软件更新", "当前版本 v"+Version+"。检查 GitHub Releases 是否有新版本，下载完成后应用会自动重启。", func() {
			ui.Row().Style(dialogRow, s.Width(s.Fill)).Children(func() {
				ui.Button("检查更新").Style(
					s.Height(30), s.Padding(0, 14), s.Radius(radiusMD), s.Cursor(s.CursorPointer),
					btnBorder, btnBorderLine(toneSoft.border), s.Background(toneSoft.bg),
					s.TextColor(toneSoft.text), s.FontSize(fontSizeSM), btnFontWeight,
					s.Hover(s.Background(toneSoft.bgHover), s.BorderColor(toneSoft.borderHover)),
				).OnClick(func() {
					a.dialogSysSettings.Set(false)
					a.checkUpdate(true)
				})
				ui.Text(func() string {
					if v := a.skippedUpdateVersion(); v != "" {
						return "已跳过 v" + v
					}
					return ""
				}).Style(smallText)
			})
		})
		// 版本号与作者署名并排放在底部：信息都在，又不会把弹窗撑高。
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Width(s.Fill)).Children(func() {
			ui.Text("v"+Version).Style(s.Font("monospace"), s.FontSize(fontSizeXS), s.TextColor(colMuted))
			ui.Text("·").Style(s.FontSize(fontSizeXS), s.TextColor(colMuted))
			ui.Text("作者").Style(s.FontSize(fontSizeXS), s.TextColor(colMuted))
			ui.Text(AuthorName).Style(
				s.FontSize(fontSizeXS), s.FontWeight(s.Medium),
				s.TextColor(s.Palette.Accent), s.Cursor(s.CursorPointer),
				s.Hover(s.TextColor(s.Palette.AccentHover), s.Underline(true)),
			).Tooltip(AuthorSite).OnClick(func() {
				if a.ctx != nil {
					a.ctx.OpenURL(AuthorSite)
				}
			})
			ui.Spacer()
			ui.Text("默认主分支在首页设置").Style(s.FontSize(fontSizeXS), s.TextColor(colMuted))
		})
		dialogButtons(func() { a.dialogSysSettings.Set(false) }, "保存", func() { a.saveSystemSettings() }, nil)
	})
}

func (a *App) defaultMainDialog() {
	ui.Dialog(a.dialogDefaultMain, func(panel ui.Element) {
		dialogBounds(panel, 460, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("默认主分支")
		ui.Text("默认主分支").Style(dlgTitle)
		ui.Text("新建仓库与未配置上游时使用的主分支名；保存时会写入 git 全局 init.defaultBranch。").Style(smallText)
		formRow("分支名称", func() {
			ui.TextInput(a.defaultMainDraft).OnSubmit(func() { a.saveDefaultMainBranch(a.defaultMainDraft.Peek()) }).
				Placeholder("main").Style(s.Width(220))
		})
		ui.Text(func() string {
			g := a.defaultMainGlobal.Get()
			if g == "" {
				g = "（未设置）"
			}
			return "当前 Git 全局 init.defaultBranch：" + g
		}).Style(smallText)
		dialogButtons(func() { a.dialogDefaultMain.Set(false) }, "保存", func() {
			a.saveDefaultMainBranch(a.defaultMainDraft.Peek())
		}, func() bool { return strings.TrimSpace(a.defaultMainDraft.Get()) == "" })
	})
}

func (a *App) commitLogDialog() {
	ui.Dialog(a.dialogCommitLog, func(panel ui.Element) {
		dialogBounds(panel, 780, 620)
		panel.Style(s.Gap(spaceMD))
		panel.Label("提交日志")
		t := a.active()
		ui.Text("提交日志").Style(dlgTitle)
		ui.Text("按提交人和时间区间查看提交消息。").Style(smallText)
		if t != nil {
			formRow("提交人", func() {
				ui.Row().Style(dialogRow).Children(func() {
					ui.Dynamic(func() {
						authors := a.logAuthors.Get()
						opts := make([]string, 0, len(authors))
						for _, au := range authors {
							opts = append(opts, au.Name+"|"+au.Email)
						}
						ui.SelectNamed(a.logAuthor, opts, authorNameOf).Style(s.Width(240), s.Cursor(s.CursorPointer)).OnChange(func() {
							if a.dialogCommitLog.Peek() {
								a.viewCommitLog(t)
							}
						})
					})
				})
			})
			formRow("时间区间", func() {
				ui.Row().Style(dialogRow).Children(func() {
					ui.TextInput(a.logStart).Placeholder("YYYY-MM-DD").Style(s.Width(130))
					ui.Text("至").Style(smallText)
					ui.TextInput(a.logUntil).Placeholder("YYYY-MM-DD").Style(s.Width(130))
					ui.Text("默认本周一至今").Style(smallText)
				})
			})
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				s.Radius(radiusSM), s.Padding(8)).Children(func() {
				ui.Text(func() string {
					if a.logBusy.Get() {
						return "加载提交日志…"
					}
					text := a.logText.Get()
					if text == "" {
						return "点击「查看」加载所选条件的提交消息。"
					}
					return text
				}).Style(s.Font("monospace"), s.FontSize(fontSizeSM))
			})
		} else {
			ui.Column().Style(s.Grow(1), s.Width(s.Fill))
		}
		ui.Row().Style(dlgFooter).Children(func() {
			ui.Text(func() string {
				if a.logText.Get() == "" {
					return ""
				}
				return "共 " + fmt.Sprint(len(strings.Split(strings.TrimSpace(a.logText.Get()), "\n"))) + " 行"
			}).Style(smallText)
			ui.Spacer()
			ui.Button("查看").Style(plainButtonStyle).OnClick(func() {
				if t != nil {
					a.viewCommitLog(t)
				}
			})
			ui.PrimaryButton("关闭").Style(btnFontWeight, s.Cursor(s.CursorPointer)).OnClick(func() { a.dialogCommitLog.Set(false) })
		})
	})
}

func (a *App) diffDialog() {
	ui.DialogFor(a.dialogDiff, func(req *diffRequest, panel ui.Element) {
		dialogBounds(panel, 980, 700)
		panel.Style(s.Gap(spaceSM))
		panel.Label("文件差异")
		title := req.Path
		if req.Hash != "" {
			title += "  ·  " + req.Hash[:min(7, len(req.Hash))]
		}
		ui.Row().Style(dialogRow).Children(func() {
			ui.Text(req.Title).Style(dlgTitle, s.MaxLines(1))
			ui.Spacer()
			ui.Button("复制差异").Style(plainButtonStyle).OnClick(func() { a.copyText(req.Content) })
		})
		ui.Text(func() string {
			if req.Staged {
				return "查看已暂存更改与 HEAD 的差异"
			}
			if req.Hash != "" {
				return "查看该提交中的文件差异"
			}
			return "查看工作区与已暂存内容的差异"
		}).Style(smallText)
		if req.Err != "" {
			ui.Text(req.Err).Style(s.TextColor(s.Palette.Danger))
			return
		}
		if strings.TrimSpace(req.Content) == "" {
			ui.Text("无差异内容").Style(mutedText).Style(s.Padding(20))
			return
		}
		ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			a.diffView(req.Content)
		})
	})
}

func (a *App) diffView(text string) {
	files, err := editor.ParsePatch(text)
	if err == nil && len(files) > 0 {
		state := &editor.DiffState{}
		state.SetPatch(files[0])
		editor.DiffView(state).Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0))
		return
	}
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.Padding(10),
		s.Background(s.Palette.Background), s.Radius(radiusMD),
		s.BorderWidth(1), s.BorderColor(colHairline)).Children(func() {
		ui.Text(text).Style(s.Font("monospace"), s.FontSize(fontSizeSM), s.MaxLines(100000))
	})
}

func (a *App) commitDetailDialog() {
	ui.DialogFor(a.dialogCommitDetail, func(d *commitDetail, panel ui.Element) {
		dialogBounds(panel, 880, 680)
		panel.Style(s.Gap(spaceSM))
		panel.Label("提交详情")
		t := a.active()
		ui.Text("提交详情 · " + d.Commit.ShortHash).Style(dlgTitle)
		ui.Text(d.Commit.Message).Style(s.FontSize(fontSizeSM), s.MaxLines(6))
		ui.Row().Style(dialogRow).Children(func() {
			ui.Text(d.Commit.Author).Style(smallText)
			ui.Text(d.Commit.Email).Style(smallText)
			ui.Text(shortDate(d.Commit.Date)).Style(smallText)
			ui.Spacer()
			ui.Text(fmt.Sprintf("%d 个文件  +%d  -%d", d.Changes.FileCount, d.Changes.Additions, d.Changes.Deletions)).
				Style(smallText)
		})
		if d.Err != "" {
			ui.Text(d.Err).Style(s.TextColor(s.Palette.Danger))
		}
		if t != nil && d.Err == "" {
			ui.Row().Style(panelHeader).Children(func() {
				ui.Text("文件").Style(s.Grow(1), s.FontSize(fontSizeXS), s.TextColor(s.Palette.TextMuted))
				ui.Text("增删").Style(s.Width(100), s.FontSize(fontSizeXS), s.TextColor(s.Palette.TextMuted))
			})
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					for _, f := range d.Changes.Files {
						f := f
						row := ui.Row().Style(fileRowStyle).Children(func() {
							ui.Text(fileStatusText(f.Status)).Style(s.Width(16), s.FontSize(fontSizeXS), s.FontWeight(s.Bold),
								s.TextColor(fileStatusColor(f.Status)))
							ui.Text(f.Path).Style(s.FontSize(fontSizeSM), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
							ui.Text(fmt.Sprintf("+%d -%d", f.Additions, f.Deletions)).Style(s.Width(100), s.FontSize(fontSizeXS))
						})
						row.OnClick(func() { a.openCommitFileDiff(t, d.Hash, f.Path) })
						row.Tooltip(f.Path)
					}
				})
			})
		} else {
			ui.Column().Style(s.Grow(1), s.Width(s.Fill))
		}
		ui.Row().Style(dlgFooter).Children(func() {
			ui.Button("复制哈希").Style(plainButtonStyle).OnClick(func() { a.copyText(d.Hash) })
			ui.Spacer()
			ui.PrimaryButton("关闭").Style(btnFontWeight, s.Cursor(s.CursorPointer)).OnClick(func() { a.dialogCommitDetail.Set(nil) })
		})
	})
}

func (a *App) branchDialogs() {
	ui.Dialog(a.dialogCreateBranch, func(panel ui.Element) {
		dialogBounds(panel, 420, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("创建分支")
		title := "创建分支"
		if at := a.branchAt.Peek(); at != "" {
			title = "在 " + at[:min(7, len(at))] + " 创建分支"
		}
		submit := func() {
			if t := a.active(); t != nil && strings.TrimSpace(a.branchName.Peek()) != "" {
				a.createBranch(t, a.branchName.Peek(), a.branchAt.Peek())
			}
		}
		ui.Text(title).Style(dlgTitle)
		formRow("分支名称", func() {
			ui.TextInput(a.branchName).OnSubmit(func() { submit() }).
				Placeholder("例如 feature/login").Style(formInput).Focus()
		})
		ui.Text("新分支将基于当前 HEAD 创建；不会自动切换。").Style(smallText)
		dialogButtons(func() { a.dialogCreateBranch.Set(false) }, "创建", submit,
			func() bool { return strings.TrimSpace(a.branchName.Get()) == "" })
	})

	ui.Dialog(a.dialogRenameBranch, func(panel ui.Element) {
		dialogBounds(panel, 420, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("重命名分支")
		ui.Text("重命名分支「" + a.renameOld.Peek() + "」").Style(dlgTitle)
		submit := func() {
			if t := a.active(); t != nil {
				a.renameBranch(t, a.renameOld.Peek(), a.renameNew.Peek())
			}
		}
		formRow("新名称", func() {
			ui.TextInput(a.renameNew).OnSubmit(func() { submit() }).Style(formInput).Focus()
		})
		dialogButtons(func() { a.dialogRenameBranch.Set(false) }, "重命名", submit, func() bool {
			return strings.TrimSpace(a.renameNew.Get()) == "" || a.renameNew.Get() == a.renameOld.Get()
		})
	})
}

func (a *App) tagDialogs() {
	ui.Dialog(a.dialogCreateTag, func(panel ui.Element) {
		dialogBounds(panel, 460, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("创建标签")
		title := "创建标签"
		if at := a.tagAt.Peek(); at != "" {
			title = "在 " + at[:min(7, len(at))] + " 创建标签"
		}
		ui.Text(title).Style(dlgTitle)
		submit := func() {
			if t := a.active(); t != nil && strings.TrimSpace(a.tagName.Peek()) != "" {
				a.createTag(t, a.tagName.Peek(), a.tagMessage.Peek(), a.tagAt.Peek())
			}
		}
		formRow("标签名称", func() {
			ui.TextInput(a.tagName).OnSubmit(func() { submit() }).
				Placeholder("例如 v1.0.0").Style(formInput).Focus()
		})
		formRow("标签说明", func() {
			ui.TextArea(a.tagMessage).Placeholder("不填说明 = 轻量标签，填写 = 附注标签").Style(s.Height(80), s.Width(s.Fill))
		})
		ui.Text("有远程仓库时会自动推送标签。").Style(smallText)
		dialogButtons(func() { a.dialogCreateTag.Set(false) }, "创建", submit,
			func() bool { return strings.TrimSpace(a.tagName.Get()) == "" })
	})

	ui.Dialog(a.dialogDeleteTag, func(panel ui.Element) {
		dialogBounds(panel, 440, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("删除标签")
		ui.Text("删除标签「" + a.deleteTagName.Peek() + "」").Style(dlgTitle)
		ui.Text("确定删除本地标签？").Style(mutedText)
		ui.Show(func() bool { return len(a.deleteTagRemotes.Get()) > 0 }, func() {
			ui.Checkbox(a.deleteTagRemote, "同步删除远端标签（"+strings.Join(a.deleteTagRemotes.Get(), ", ")+"）").
				Style(s.Cursor(s.CursorPointer))
		})
		dialogButtons(func() { a.dialogDeleteTag.Set(false) }, "删除", func() {
			if t := a.active(); t != nil {
				a.dialogDeleteTag.Set(false)
				a.deleteTag(t, a.deleteTagName.Peek(), a.deleteTagRemote.Peek() && len(a.deleteTagRemotes.Peek()) > 0)
			}
		}, nil)
	})
}

func (a *App) discardDialog() {
	ui.Dialog(a.dialogDiscard, func(panel ui.Element) {
		dialogBounds(panel, 560, 560)
		panel.Style(s.Gap(spaceSM))
		panel.Label("丢弃更改")
		t := a.active()
		ui.Text("丢弃更改").Style(dlgTitle)
		ui.Text("选择要丢弃的未暂存或未跟踪文件，操作不可恢复。").Style(smallText)
		selectedCount := ui.NewMemo(func() int {
			n := 0
			for _, on := range a.discardSelected.Get() {
				if on {
					n++
				}
			}
			return n
		})
		if t != nil {
			ui.TextInput(a.discardSearch).Placeholder("搜索文件...").Style(s.Width(s.Fill))
			candidates := func() []models.FileChange {
				st := t.Status.Get()
				q := strings.ToLower(strings.TrimSpace(a.discardSearch.Get()))
				var out []models.FileChange
				for _, f := range append(append([]models.FileChange{}, st.Unstaged...), st.Untracked...) {
					if q != "" && !strings.Contains(strings.ToLower(f.Path), q) {
						continue
					}
					out = append(out, f)
				}
				return out
			}
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.For(candidates, func(f models.FileChange) string { return f.Path }, func(f models.FileChange) {
						on := func() bool { return a.discardSelected.Get()[f.Path] }
						row := ui.Row().Style(fileRowStyle).Checked(on).Children(func() {
							ui.Row().Style(checkBox).Checked(on).Children(func() {
								ui.Show(on, func() {
									ui.Icon(iconCheck).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.AccentText))
								})
							})
							ui.Text(fileStatusText(f.Status)).Style(s.Width(16), s.FontSize(fontSizeXS), s.FontWeight(s.Bold),
								s.TextColor(fileStatusColor(f.Status)))
							ui.Text(f.Path).Style(s.FontSize(fontSizeSM), s.SingleLine(true), s.Grow(1))
						})
						row.OnClick(func() {
							sel := a.discardSelected.Peek()
							next := make(map[string]bool, len(sel)+1)
							for k, v := range sel {
								next[k] = v
							}
							next[f.Path] = !next[f.Path]
							if !next[f.Path] {
								delete(next, f.Path)
							}
							a.discardSelected.Set(next)
						})
					})
				})
			})
			ui.Row().Style(dialogRow).Children(func() {
				ui.Button("全选当前列表").Style(plainButtonStyle).OnClick(func() {
					sel := map[string]bool{}
					for _, f := range candidates() {
						sel[f.Path] = true
					}
					a.discardSelected.Set(sel)
				})
				ui.Button("清空选择").Style(plainButtonStyle).OnClick(func() { a.discardSelected.Set(map[string]bool{}) })
				ui.Spacer()
				ui.Text(func() string { return fmt.Sprintf("已选 %d 个文件", selectedCount.Get()) }).Style(smallText)
			})
		} else {
			ui.Column().Style(s.Grow(1), s.Width(s.Fill))
		}
		dialogButtons(func() { a.dialogDiscard.Set(false) }, "丢弃选中", func() {
			var paths []string
			for p, on := range a.discardSelected.Peek() {
				if on {
					paths = append(paths, p)
				}
			}
			a.dialogDiscard.Set(false)
			if t != nil {
				a.discardPaths(t, paths)
			}
		}, func() bool { return t == nil || selectedCount.Get() == 0 })
	})
}

func (a *App) replaceTabDialog() {
	ui.Dialog(a.dialogReplaceTab, func(panel ui.Element) {
		dialogBounds(panel, 520, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("标签已达上限")
		ui.Text("标签已达上限").Style(dlgTitle)
		ui.Text(func() string {
			return fmt.Sprintf("最多同时打开 %d 个仓库标签。选择一个要替换的标签，它会被关闭，然后打开下面这个仓库。", maxRepoTabs)
		}).Style(smallText)
		// 待打开路径在弹窗打开前就已写入，这里只做一次读取；
		// 用 Peek 避免在绑定外订阅信号（mygo 会对此告警）。
		if p := a.replacePendingPath.Peek(); strings.TrimSpace(p) != "" {
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.MinWidth(0)).
				Children(func() {
					ui.Text("待打开").Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.NoShrink(true))
					ui.Text(filepath.Base(p)).Style(s.FontSize(fontSizeSM), s.FontWeight(s.Medium),
						s.SingleLine(true), s.Grow(1), s.MinWidth(0)).Tooltip(p)
				})
			ui.Text(p).Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.SingleLine(true), s.MaxLines(1)).
				Tooltip(p)
		}
		ui.Column().Style(s.Direction(s.Vertical), s.Gap(spaceXS), s.Width(s.Fill)).Children(func() {
			ui.For(func() []*Tab { return a.tabs.Get() }, func(t *Tab) string { return t.ID }, func(t *Tab) {
				on := func() bool { return a.replaceTargetTab.Get() == t.ID }
				row := ui.Row().Style(fileRowStyle, s.Height(46), s.Padding(6, 10), s.Gap(spaceMD)).Checked(on).
					Children(func() {
						ui.Row().Style(checkBox).Checked(on).Children(func() {
							ui.Show(on, func() {
								ui.Icon(iconCheck).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.AccentText))
							})
						})
						ui.Column().Style(s.Direction(s.Vertical), s.Gap(spaceXS), s.Grow(1), s.MinWidth(0)).
							Children(func() {
								ui.Text(t.Name).Style(s.FontSize(fontSizeSM), s.FontWeight(s.Medium), s.SingleLine(true))
								ui.Text(t.Path).Style(s.FontSize(fontSizeXS), s.TextColor(colMuted),
									s.SingleLine(true), s.MaxLines(1))
							})
						ui.Show(func() bool { return a.activeID.Get() == t.ID }, func() {
							ui.Text("当前").Style(s.FontSize(fontSizeXS), s.TextColor(s.Palette.Accent))
						})
					})
				row.OnClick(func() { a.replaceTargetTab.Set(t.ID) })
				row.Tooltip(t.Path)
			})
		})
		dialogButtons(func() {
			a.dialogReplaceTab.Set(false)
			a.replaceTargetTab.Set("")
			a.replacePendingPath.Set("")
		}, "替换", a.confirmReplaceTab, func() bool { return a.replaceTargetTab.Get() == "" })
	})
}

func (a *App) tabOrderDialog() {
	ui.Dialog(a.dialogTabOrder, func(panel ui.Element) {
		dialogBounds(panel, 520, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("调整标签顺序")
		ui.Text("调整标签顺序").Style(dlgTitle)
		ui.Text("按住标签上下拖动，即可调整它们在顶部标签栏中的顺序，松开后立即生效。").Style(smallText)
		list := ui.List(a.tabs, func(t *Tab) string { return t.ID }, func(t *Tab, r ui.ListRow) {
			ui.Icon(iconSort).Style(s.Width(14), s.Height(14), s.TextColor(colMuted))
			ui.Text(func() string { return strconv.Itoa(r.Index() + 1) }).
				Style(s.Width(16), s.FontSize(fontSizeXS), s.TextColor(colMuted))
			ui.Column().Style(s.Direction(s.Vertical), s.Gap(spaceXS), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(t.Name).Style(s.FontSize(fontSizeLG), s.FontWeight(s.Medium), s.SingleLine(true))
				ui.Text(t.Path).Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.SingleLine(true), s.MaxLines(1))
			})
			ui.Show(func() bool { return a.activeID.Get() == t.ID }, func() {
				ui.Text("当前").Style(s.FontSize(fontSizeXS), s.TextColor(s.Palette.Accent))
			})
		}).RowLabel(func(t *Tab) string { return t.Name }).RowStyle(tabOrderRow).Style(
			s.Width(s.Fill),
			// 上下留白给拖拽占位线（连同圆点）让位，否则拖到末尾时线被列表底边裁掉一半。
			s.Padding(tabOrderInset, 0),
			s.Height(func() s.Length {
				n := len(a.tabs.Get())
				if n < 1 {
					n = 1
				}
				return s.Px(float32(n)*tabOrderRowHeight + 2*tabOrderInset)
			}),
		)
		list.Reorder(func(rows []int, to int) {
			a.tabs.Set(ui.MoveItems(a.tabs.Get(), rows, to))
			a.persistTabs()
		})
		ui.Row().Style(dlgFooter).Children(func() {
			ui.Text("顺序会随会话保存。").Style(smallText)
			ui.Spacer()
			ui.PrimaryButton("完成").Style(s.Height(30), s.Padding(0, 16), s.Radius(radiusMD), s.FontSize(fontSizeSM), btnFontWeight, s.Cursor(s.CursorPointer)).
				OnClick(func() { a.dialogTabOrder.Set(false) })
		})
	})
}

func (a *App) gitUserDialog() {
	ui.Dialog(a.dialogGitUser, func(panel ui.Element) {
		dialogBounds(panel, 460, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("Git 用户信息")
		ui.Text("全局 Git 用户").Style(dlgTitle)
		ui.Text("写入 git config --global user.name / user.email，用于提交作者信息。").Style(smallText)
		save := func() { a.saveGitUser(a.gitUserName.Peek(), a.gitUserEmail.Peek()) }
		formRow("用户名", func() {
			ui.TextInput(a.gitUserName).OnSubmit(func() { save() }).Style(formInput).Focus()
		})
		formRow("邮箱", func() {
			ui.TextInput(a.gitUserEmail).OnSubmit(func() { save() }).Style(formInput)
		})
		dialogButtons(func() { a.dialogGitUser.Set(false) }, "保存", save, func() bool {
			return strings.TrimSpace(a.gitUserName.Get()) == "" || strings.TrimSpace(a.gitUserEmail.Get()) == ""
		})
	})
}

func (a *App) credentialDialog() {
	ui.Dialog(a.dialogCredential, func(panel ui.Element) {
		dialogBounds(panel, 540, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("Git 凭据")
		ui.Text("输入 Git 凭据").Style(dlgTitle)
		ui.Text("许多平台（GitHub、Gitee 等）不再接受账号密码，请使用个人访问令牌（Token）。").Style(smallText)
		formRow("主机", func() {
			ui.Text(a.credHost.Get()).Style(s.Font("monospace"), s.FontSize(fontSizeSM))
		})
		save := func() { a.storeCredential(a.credHost.Peek(), a.credUser.Peek(), a.credPass.Peek()) }
		formRow("用户名", func() {
			ui.TextInput(a.credUser).OnSubmit(func() { save() }).Style(formInput).Focus()
		})
		formRow("密码 / Token", func() {
			ui.TextInput(a.credPass).OnSubmit(func() { save() }).Password(true).Style(formInput)
		})
		ui.Text("凭据将通过 git credential approve 保存").Style(smallText)
		// 与远程仓库设置一致：辅助操作放页脚左侧，取消/保存固定在弹窗最底部右侧。
		dialogButtonsLeading(func() {
			ui.Button("打开系统凭据管理器").Style(plainButtonStyle).OnClick(func() { a.openCredentialManager() })
		}, func() { a.dialogCredential.Set(false) }, "保存并重试", save, func() bool {
			return strings.TrimSpace(a.credUser.Get()) == "" || a.credPass.Get() == ""
		})
	})
}

func (a *App) batchResultDialog() {
	ui.Dialog(a.dialogBatchResult, func(panel ui.Element) {
		dialogBounds(panel, 620, 560)
		panel.Style(s.Gap(spaceSM))
		panel.Label("批量同步结果")
		ui.Text("批量同步结果").Style(dlgTitle)
		res := a.batchResults.Peek()
		if res != nil {
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Gap(spaceMD), s.Width(s.Fill)).Children(func() {
					a.batchSection("刷新失败", res.RefreshFailed, false)
					a.batchSection("Fetch 失败（本地已更新，远程未拉取）", res.FetchFailed, false)
					a.batchSection("自动同步失败（远程领先，未快进）", res.SyncFailed, false)
					a.batchSection("状态不一致（有待提交或与远程不一致）", res.Inconsistent, true)
				})
			})
		} else {
			ui.Column().Style(s.Grow(1), s.Width(s.Fill))
		}
		ui.Row().Style(dlgFooter).Children(func() {
			ui.PrimaryButton("知道了").Style(btnFontWeight, s.Cursor(s.CursorPointer)).OnClick(func() { a.closeBatchResult("") })
		})
	})
}

func (a *App) batchSection(title string, list []batchFailure, clickable bool) {
	if len(list) == 0 {
		return
	}
	ui.Text(fmt.Sprintf("%s（%d）", title, len(list))).Style(s.FontWeight(s.Semibold), s.FontSize(fontSizeSM),
		s.TextColor(s.Palette.Warning))
	for _, f := range list {
		f := f
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(spaceSM), s.Padding(2, 8)).Children(func() {
			name := ui.Text(f.Repo).Style(s.Width(120), s.SingleLine(true), s.FontSize(fontSizeSM), s.FontWeight(s.Semibold))
			if clickable {
				name.Style(s.Cursor(s.CursorPointer), s.Hover(s.TextColor(s.Palette.Accent)))
				name.OnClick(func() { a.closeBatchResult(f.Repo) })
			}
			ui.Text(f.Message).Style(s.FontSize(fontSizeXS), s.TextColor(s.Palette.TextMuted), s.MaxLines(3), s.Grow(1))
		})
	}
}

func (a *App) largeFilesDialog() {
	ui.Dialog(a.dialogLargeFiles, func(panel ui.Element) {
		dialogBounds(panel, 520, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("大文件提醒")
		ui.Text("检测到大文件").Style(dlgTitle)
		ui.Text("以下文件不小于 1 MB，提交后会让仓库变大，确定继续？").Style(smallText)
		files := a.largeFiles.Peek()
		for i, f := range files {
			if i >= largeFileShown {
				ui.Text(fmt.Sprintf("… 另有 %d 个文件", len(files)-i)).Style(smallText)
				break
			}
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM)).Children(func() {
				ui.Text(f.Path).Style(s.FontSize(fontSizeSM), s.SingleLine(true), s.Grow(1))
				ui.Text(formatSize(f.Size)).Style(s.FontSize(fontSizeXS), s.TextColor(s.Palette.Warning))
			})
		}
		ui.Row().Style(dlgFooter).Children(func() {
			ui.Button("取消").Style(plainButtonStyle).OnClick(func() { a.dialogLargeFiles.Set(false); a.largeFileConfirm = nil })
			ui.PrimaryButton("仍然继续").Style(btnFontWeight, s.Cursor(s.CursorPointer)).OnClick(func() {
				fn := a.largeFileConfirm
				a.dialogLargeFiles.Set(false)
				a.largeFileConfirm = nil
				if fn != nil {
					fn()
				}
			})
		})
	})
}

func (a *App) errorDialog() {
	ui.Dialog(a.dialogError, func(panel ui.Element) {
		dialogBounds(panel, 620, 480)
		panel.Style(s.Gap(spaceMD))
		panel.Label("操作失败")
		ui.Text("操作失败").Style(dlgTitle, s.TextColor(s.Palette.Danger))
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.Padding(10), s.Background(s.Palette.Background),
			s.Radius(radiusMD), s.BorderWidth(1), s.BorderColor(colHairline)).Children(func() {
			ui.Text(func() string { return cleanGitOutput(a.errorText.Get()) }).
				Style(s.Font("monospace"), s.FontSize(fontSizeSM))
		})
		ui.Row().Style(dlgFooter).Children(func() {
			ui.Button("复制错误").Style(plainButtonStyle).OnClick(func() { a.copyText(a.errorText.Peek()) })
			ui.Spacer()
			ui.PrimaryButton("关闭").Style(btnFontWeight, s.Cursor(s.CursorPointer)).OnClick(func() { a.dialogError.Set(false) })
		})
	})
}

func cleanGitOutput(s string) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.ReplaceAll(line, "\x1b", "")
		line = strings.ReplaceAll(line, "\r", "")
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func formatSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	value := float64(n) / float64(div)
	prec := 2
	if value >= 100 {
		prec = 0
	} else if value >= 10 {
		prec = 1
	}
	return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%.*f", prec, value), "0"), ".") + " " + []string{"KB", "MB", "GB", "TB"}[exp]
}

func (a *App) batchProgressOverlay() {
	ui.Overlay(func() {
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center), s.Background(colOverlaySoft),
		).Hidden(func() bool { return !a.batchProg.Get().Active }).Modal().Children(func() {
			ui.Column().Style(s.Width(400), s.Padding(22), s.Gap(spaceMD), s.Radius(radiusXL),
				s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(colCardBorder),
				s.Shadow(shadowDialog)).Children(func() {
				ui.Text(func() string {
					if a.batchProg.Get().Current == 0 {
						return "正在同步"
					}
					return "批量同步"
				}).Style(s.FontWeight(s.Bold), s.FontSize(fontSizeLG))
				ui.Text(func() string {
					p := a.batchProg.Get()
					return fmt.Sprintf("%d / %d", min(p.Current+1, p.Total), p.Total)
				}).Style(s.FontSize(fontSizeDisplay), s.FontWeight(s.Bold))
				ui.Text(func() string { return a.batchProg.Get().Name }).Style(smallText)
				ui.ProgressBar(func() float64 {
					p := a.batchProg.Get()
					if p.Total == 0 {
						return 0
					}
					return float64(p.Current+1) / float64(p.Total)
				})
			})
		})
	})
}

func (a *App) commitPushOverlay() {
	steps := []string{"提交", "推送", "刷新"}
	ui.Overlay(func() {
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center), s.Background(colOverlay),
		).Hidden(func() bool { return !a.dialogCommitPush.Get() }).Modal().Children(func() {
			ui.Column().Style(
				s.Width(460), s.Padding(22), s.Gap(spaceLG), s.Radius(radiusXL),
				s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(colCardBorder),
				s.Shadow(shadowDialog),
			).Children(func() {
				ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD)).Children(func() {
					ui.Row().Style(
						s.Width(36), s.Height(36), s.Radius(radiusLG), s.Background(colAccentDim),
						s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
					).Children(func() {
						ui.Icon(iconPush).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.Accent))
					})
					ui.Column().Style(s.Gap(spaceXS), s.MinWidth(0)).Children(func() {
						ui.Text("提交并推送").Style(s.FontSize(fontSizeLG), s.FontWeight(s.Semibold))
						ui.Text("正在依次提交、推送并刷新状态，完成前请不要关闭窗口。").
							Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(2))
					})
				})

				// 步骤用胶囊表示进度：已完成打勾、进行中强调色、未开始灰字。
				ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM)).Children(func() {
					for i, label := range steps {
						ui.Row().Style(
							s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM),
							s.Height(28), s.Padding(0, 11), s.Radius(radiusPill), s.BorderWidth(1),
							s.FontSize(fontSizeSM), s.FontWeight(s.Medium),
							s.BorderColor(func() s.Color {
								switch {
								case a.commitPushStep.Get() > i:
									return colAccentBorder
								case a.commitPushStep.Get() == i:
									return s.Palette.Accent
								}
								return colBorderLight
							}),
							s.Background(func() s.Color {
								switch {
								case a.commitPushStep.Get() > i:
									return colAccentDim
								case a.commitPushStep.Get() == i:
									return colAccentSel
								}
								return s.Transparent
							}),
							s.TextColor(func() s.Color {
								if a.commitPushStep.Get() >= i {
									return s.Palette.Accent
								}
								return colMuted
							}),
						).Children(func() {
							ui.Show(func() bool { return a.commitPushStep.Get() > i }, func() {
								ui.Icon(iconCheck).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.Accent))
							}, func() {
								ui.Box().Style(
									s.Width(6), s.Height(6), s.Radius(radiusPill),
									s.Background(func() s.Color {
										if a.commitPushStep.Get() == i {
											return s.Palette.Accent
										}
										return colMuted
									}),
								)
							})
							ui.Text(label)
						})
						if i < len(steps)-1 {
							ui.Box().Style(
								s.Width(12), s.Height(2), s.Radius(radiusPill),
								s.Background(func() s.Color {
									if a.commitPushStep.Get() > i {
										return s.Palette.Accent
									}
									return colBorderLight
								}),
							)
						}
					}
				})

				ui.Text(func() string { return a.commitPushText.Get() }).Style(
					s.FontSize(fontSizeSM), s.TextColor(colSecondary), s.MinHeight(18),
				)
			})
		})
	})
}

// updateDialog 是发现新版本时的确认弹窗，布局参考原项目 UpdateConfirmDialog：
// 版本对比、更新日志、跳过该版本 / 稍后 / 立即更新。
func (a *App) updateDialog() {
	ui.Dialog(a.dialogUpdate, func(panel ui.Element) {
		dialogBounds(panel, 660, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("发现新版本")
		ui.Text("发现新版本").Style(dlgTitle)
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD)).Children(func() {
			ui.Text(func() string {
				info := a.updatePending.Get()
				if info == nil {
					return ""
				}
				return "v" + Version + " → v" + info.Version
			}).Style(s.FontSize(fontSizeXL), s.FontWeight(s.Semibold))
			ui.Text(func() string {
				info := a.updatePending.Get()
				if info == nil {
					return ""
				}
				return "ZGit " + info.Version
			}).Style(smallText)
		})
		ui.Column().Style(s.Gap(spaceSM), s.Width(s.Fill)).Children(func() {
			ui.Text("更新日志").Style(s.FontSize(fontSizeMD), s.FontWeight(s.Semibold))
			ui.ScrollView().Style(
				s.Width(s.Fill), s.MinHeight(160), s.MaxHeight(300),
				s.BorderWidth(1), s.BorderColor(colHairline), s.Radius(radiusLG),
				s.Background(s.Palette.Background),
			).Children(func() {
				ui.Text(func() string {
					info := a.updatePending.Get()
					if info == nil || strings.TrimSpace(info.Notes) == "" {
						return "本次更新包含若干改进与修复，详情见 GitHub Releases。"
					}
					return strings.TrimSpace(info.Notes)
				}).Style(s.FontSize(fontSizeMD), s.Width(s.Fill), s.Padding(12, 14))
			})
		})
		ui.Text("是否立即下载并安装更新？安装完成后应用将自动重启。").Style(smallText)
		ui.Row().Style(dlgFooter).Children(func() {
			ui.Button("跳过该版本").Style(
				s.Height(30), s.Padding(0, 14), s.Radius(radiusMD), s.Cursor(s.CursorPointer),
				btnBorder, btnBorderLine(toneSoft.border), s.Background(toneSoft.bg),
				s.TextColor(toneSoft.text), s.FontSize(fontSizeSM), btnFontWeight,
				s.Hover(s.Background(toneSoft.bgHover), s.BorderColor(toneSoft.borderHover)),
			).OnClick(func() { a.skipUpdate() })
			ui.Spacer()
			ui.Button("稍后").Style(
				s.Height(30), s.Padding(0, 14), s.Radius(radiusMD), s.Cursor(s.CursorPointer),
				btnBorder, btnBorderLine(toneSoft.border), s.Background(toneSoft.bg),
				s.TextColor(toneSoft.text), s.FontSize(fontSizeSM), btnFontWeight,
				s.Hover(s.Background(toneSoft.bgHover), s.BorderColor(toneSoft.borderHover)),
			).OnClick(func() { a.dialogUpdate.Set(false) })
			ui.PrimaryButton("立即更新").Style(s.Height(30), s.Padding(0, 16), s.Radius(radiusMD), s.FontSize(fontSizeSM), btnFontWeight, s.Cursor(s.CursorPointer)).
				OnClick(func() { a.installUpdate() })
		})
	})
}

// updateOverlay 展示更新下载进度。
func (a *App) updateOverlay() {
	ui.Overlay(func() {
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center), s.Background(colOverlay),
		).Hidden(func() bool { return !a.updateBusy.Get() }).Modal().Children(func() {
			ui.Column().Style(
				s.Width(420), s.Padding(22), s.Gap(spaceLG), s.Radius(radiusXL),
				s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(colCardBorder),
				s.Shadow(shadowDialog),
			).Children(func() {
				ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD)).Children(func() {
					ui.Row().Style(
						s.Width(36), s.Height(36), s.Radius(radiusLG), s.Background(colAccentDim),
						s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
					).Children(func() {
						ui.Icon(iconDownload).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.Accent))
					})
					ui.Column().Style(s.Gap(spaceXS), s.MinWidth(0)).Children(func() {
						ui.Text("正在下载更新").Style(s.FontSize(fontSizeLG), s.FontWeight(s.Semibold))
						ui.Text("下载并校验完成后会替换当前版本并自动重启。").
							Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(2))
					})
				})
				ui.ProgressBar(func() float64 {
					p := a.updateProg.Get()
					if p.Total <= 0 {
						return 0
					}
					return float64(p.Done) / float64(p.Total)
				})
				ui.Text(func() string {
					p := a.updateProg.Get()
					if p.Total <= 0 {
						return "正在准备下载…"
					}
					percent := int(float64(p.Done) * 100 / float64(p.Total))
					return fmt.Sprintf("%d%% · %s / %s", percent, formatSize(p.Done), formatSize(p.Total))
				}).Style(s.FontSize(fontSizeSM), s.TextColor(colSecondary), s.MinHeight(18))
			})
		})
	})
}
