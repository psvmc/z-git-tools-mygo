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
	dialogFooter(leading, "取消", cancel, okLabel, ok, disabled)
}

// dialogPrimaryButton 是对话框页脚统一的主按钮：30px 高、8px 圆角、Medium 字重。
func dialogPrimaryButton(label string, ok func(), disabled func() bool) ui.Element {
	btn := ui.PrimaryButton(label).Style(
		s.Height(30), s.Padding(0, 16), s.Radius(radiusMD), s.FontSize(fontSizeSM),
		btnFontWeight, s.Cursor(s.CursorPointer),
	)
	if disabled != nil {
		btn.Disabled(disabled)
	}
	if ok != nil {
		btn.OnClick(ok)
	}
	return btn
}

// dialogFooter 允许自定义次要按钮文案（如更新弹窗的“稍后”），其余样式与位置统一。
func dialogFooter(leading func(), cancelLabel string, cancel func(), okLabel string, ok func(), disabled func() bool) {
	ui.Row().Style(dlgFooter).Children(func() {
		if leading != nil {
			leading()
			ui.Spacer()
		}
		ui.Button(cancelLabel).Style(
			s.Height(30), s.Padding(0, 14), s.Radius(radiusMD), s.Cursor(s.CursorPointer),
			btnBorder, btnBorderLine(toneSoft.border), s.Background(toneSoft.bg),
			s.TextColor(toneSoft.text), s.FontSize(fontSizeSM), btnFontWeight,
			s.Hover(s.Background(toneSoft.bgHover), s.BorderColor(toneSoft.borderHover)),
			s.Pressed(s.Background(toneSoft.bgPressed)),
		).OnClick(cancel)
		dialogPrimaryButton(okLabel, ok, disabled)
	})
}

// dialogHeader 是弹窗统一的“图标徽章 + 标题 + 说明”标题区，默认使用主题色徽章。
func dialogHeader(icon *ui.SVG, title, desc string) {
	dialogHeaderTone(icon, title, desc, s.Palette.Accent, colAccentDim)
}

// dialogHeaderTone 允许危险 / 警示类弹窗替换徽章配色，排版保持一致。
func dialogHeaderTone(icon *ui.SVG, title, desc string, iconColor, iconBg s.Color) {
	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD)).Children(func() {
		ui.Row().Style(
			s.Width(40), s.Height(40), s.Radius(radiusLG), s.Background(iconBg),
			s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		).Children(func() {
			ui.Icon(icon).Style(s.Width(20), s.Height(20), s.TextColor(iconColor))
		})
		ui.Column().Style(s.Gap(spaceXS), s.MinWidth(0)).Children(func() {
			ui.Text(title).Style(dlgTitle, s.MaxLines(2))
			if desc != "" {
				ui.Text(desc).Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(2))
			}
		})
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
		dialogBounds(panel, 620, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("克隆远程仓库")
		submit := func() {
			if a.cloneBusy.Get() {
				return
			}
			if strings.TrimSpace(a.cloneURL.Peek()) == "" || strings.TrimSpace(a.cloneParent.Peek()) == "" {
				return
			}
			a.cloneRepository(a.cloneURL.Peek(), a.cloneParent.Peek(), a.cloneFolder.Peek())
		}

		// 标题区：图标徽章 + 标题/说明。
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD)).Children(func() {
			ui.Row().Style(
				s.Width(40), s.Height(40), s.Radius(radiusLG), s.Background(colAccentDim),
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			).Children(func() {
				ui.Icon(iconClone).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.Accent))
			})
			ui.Column().Style(s.Gap(spaceXS), s.MinWidth(0)).Children(func() {
				ui.Text("克隆远程仓库").Style(dlgTitle)
				ui.Text("将远程仓库克隆到本地目录，文件夹名称留空时自动使用仓库名。").
					Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(2))
			})
		})
		ui.Show(func() bool { return a.cloneBusy.Get() }, func() {
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM),
				s.Padding(8, 12), s.Radius(radiusMD), s.Background(colAccentDim),
			).Children(func() {
				ui.Spinner().Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.Accent))
				ui.Text("正在克隆仓库，窗口仍可操作…").Style(s.FontSize(fontSizeSM), s.TextColor(s.Palette.Accent))
			})
		})
		dialogSection(iconClone, "远程地址", "支持 HTTPS / SSH 地址，例如 https://github.com/user/repo.git。", func() {
			ui.TextInput(a.cloneURL).Placeholder("https://github.com/user/repo.git").
				OnSubmit(submit).Style(settingsInput, s.Width(s.Fill)).Focus()
		})
		dialogSection(iconFolder, "本地目录", "会记住本次设置的目标目录，下次打开克隆弹窗时自动沿用。", func() {
			ui.Column().Style(s.Gap(spaceXS), s.Width(s.Fill)).Children(func() {
				ui.Text("目标目录").Style(
					s.FontSize(fontSizeXS), s.FontWeight(s.Medium), s.TextColor(colSecondary),
				)
				ui.Row().Style(
					s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Width(s.Fill),
				).Children(func() {
					ui.TextInput(a.cloneParent).OnSubmit(submit).
						Style(settingsInput, s.Grow(1), s.MinWidth(0))
					browse := toneButton("浏览", toneSoft, iconFolder)
					browse.OnClick(func() {
						a.pickDirectory("选择克隆目标目录", func(path string) { a.cloneParent.Set(path) })
					})
				})
			})
			ui.Column().Style(s.Gap(spaceXS), s.Width(s.Fill)).Children(func() {
				ui.Text("文件夹名称").Style(
					s.FontSize(fontSizeXS), s.FontWeight(s.Medium), s.TextColor(colSecondary),
				)
				ui.TextInput(a.cloneFolder).Placeholder("留空则自动使用仓库名").
					OnSubmit(submit).Style(settingsInput, s.Width(s.Fill))
			})
		})
		dialogButtons(func() { a.dialogClone.Set(false) }, "克隆", submit, func() bool {
			// 绑定的禁用判断要用 Get 建立依赖，Peek 会让按钮一直停在打开时的状态。
			return a.cloneBusy.Get() || strings.TrimSpace(a.cloneURL.Get()) == "" || strings.TrimSpace(a.cloneParent.Get()) == ""
		})
	})
}

func (a *App) pushDialog() {
	ui.Dialog(a.dialogPush, func(panel ui.Element) {
		dialogBounds(panel, 780, 560)
		panel.Style(s.Gap(spaceMD))
		panel.Label("推送")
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

		// 标题区：图标徽章 + 标题/说明。
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD)).Children(func() {
			ui.Row().Style(
				s.Width(40), s.Height(40), s.Radius(radiusLG), s.Background(colAccentDim),
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			).Children(func() {
				ui.Icon(iconPush).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.Accent))
			})
			ui.Column().Style(s.Gap(spaceXS), s.MinWidth(0)).Children(func() {
				ui.Text("推送到远程").Style(dlgTitle)
				ui.Text("选择远程仓库与要推送的分支，可按需推送标签或强制推送。").
					Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(2))
			})
		})
		if t != nil {
			names := remoteNames(t.Remotes.Peek())
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Width(s.Fill),
				s.Padding(10, 12), s.Radius(radiusLG), s.BorderWidth(1),
				s.BorderColor(colHairline), s.Background(colSidebar),
			).Children(func() {
				ui.Column().Style(s.Gap(spaceXS), s.Width(280), s.NoShrink(true)).Children(func() {
					ui.Text("远程仓库").Style(
						s.FontSize(fontSizeXS), s.FontWeight(s.Medium), s.TextColor(colSecondary),
					)
					ui.Select(a.pushRemote, names).Style(
						s.Width(s.Fill), s.Height(32), s.Cursor(s.CursorPointer),
					)
				})
				ui.Spacer()
				ui.Row().Style(
					s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceXS), s.Height(22), s.Padding(0, 8),
					s.Radius(radiusPill), s.Background(colAccentDim), s.TextColor(s.Palette.Accent),
					s.FontSize(fontSizeXS), s.FontWeight(s.Medium), s.NoShrink(true),
				).Children(func() {
					ui.Box().Style(s.Width(5), s.Height(5), s.Radius(radiusPill), s.Background(s.Palette.Accent))
					ui.Text(func() string { return fmt.Sprintf("已选 %d 个分支", selectedCount.Get()) })
				})
				all := toneMiniButton("全选", toneSoft)
				all.OnClick(func() {
					for _, r := range a.pushRows {
						r.selected.Set(true)
					}
				})
				none := toneMiniButton("全不选", toneSoft)
				none.OnClick(func() {
					for _, r := range a.pushRows {
						r.selected.Set(false)
					}
				})
			})
			// 分支列表使用固定行高 List 虚拟化：分支很多时也只构建可见行。
			ui.Show(func() bool { return len(a.pushRows) > 0 }, func() {
				ui.Column().Style(
					s.Grow(1), s.MinHeight(0), s.Width(s.Fill),
					s.Radius(radiusLG), s.BorderWidth(1), s.BorderColor(colHairline),
					s.Background(s.Palette.Surface),
				).Children(func() {
					ui.Row().Style(
						s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM),
						s.Height(30), s.Padding(0, 10), s.BorderWidth(0, 0, 0.5, 0),
						s.BorderColor(colHairline), s.Background(colSidebar), s.NoShrink(true),
					).Children(func() {
						ui.Text("").Style(s.Width(24))
						ui.Text("本地分支").Style(s.Grow(1), s.FontSize(fontSizeXS),
							s.FontWeight(s.Semibold), s.TextColor(colMuted))
						ui.Text("远程分支").Style(s.Width(240), s.FontSize(fontSizeXS),
							s.FontWeight(s.Semibold), s.TextColor(colMuted))
						ui.Row().Style(s.Width(44), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							ui.Text("跟踪").Style(s.FontSize(fontSizeXS),
								s.FontWeight(s.Semibold), s.TextColor(colMuted))
						})
					})
					ui.List(a.pushRows, func(r *pushRow) string { return r.local }, func(r *pushRow, _ ui.ListRow) {
						ui.Row().Style(s.Width(24), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							ui.Row().Style(checkBox).Checked(r.selected).
								OnClick(func() { r.selected.Set(!r.selected.Peek()) }).Children(func() {
								ui.Show(func() bool { return r.selected.Get() }, func() {
									ui.Icon(iconCheck).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.AccentText))
								})
							})
						})
						ui.Text(r.local).Style(
							s.Grow(1), s.MinWidth(0), s.FontSize(fontSizeSM),
							s.TextColor(func() s.Color {
								if r.selected.Get() {
									return s.Palette.Text
								}
								return colSecondary
							}),
							s.SingleLine(true), s.MaxLines(1),
						).Tooltip(r.local)
						ui.TextInput(r.remote).Style(pushRemoteInput)
						ui.Row().Style(s.Width(44), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							ui.Checkbox(r.track, "").Style(s.Cursor(s.CursorPointer))
						})
					}).RowHeight(pushRowHeight).RowStyle(pushRowStyle).
						RowLabel(func(r *pushRow) string { return r.local }).
						Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
				})
			}, func() {
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center),
					s.Gap(spaceSM), s.Radius(radiusLG), s.BorderWidth(1), s.BorderColor(colHairline),
					s.Background(colSidebar)).Children(func() {
					ui.Icon(iconBranch).Style(s.Width(26), s.Height(26), s.TextColor(colMuted))
					ui.Text("没有可推送的本地分支").Style(
						s.FontSize(fontSizeSM), s.FontWeight(s.Medium), s.TextColor(colSecondary),
					)
				})
			})
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD), s.Width(s.Fill),
				s.Padding(8, 10), s.Radius(radiusMD), s.BorderWidth(1),
				s.BorderColor(colHairline), s.Background(colSidebar),
			).Children(func() {
				ui.Checkbox(a.pushTags, "推送所有标签").Style(s.Cursor(s.CursorPointer))
				ui.Checkbox(a.pushForce, "强制推送").Style(s.Cursor(s.CursorPointer))
				ui.Spacer()
				ui.Text("强制推送使用 --force-with-lease").
					Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(1))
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
		dialogBounds(panel, 760, 540)
		panel.Style(s.Gap(spaceMD))
		panel.Label("远程仓库")
		t := a.active()
		remoteCount := ui.NewMemo(func() int {
			n := 0
			for _, r := range a.remoteRows.Get() {
				if !r.deleted.Get() {
					n++
				}
			}
			return n
		})
		fieldLabel := s.Of(s.FontSize(fontSizeXS), s.FontWeight(s.Medium), s.TextColor(colSecondary))
		fieldBox := s.Of(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Width(s.Fill),
			s.Height(34), s.Padding(0, 10), s.Radius(radiusMD), s.BorderWidth(1),
			s.BorderColor(colFieldBorder), s.Background(s.Palette.Surface),
			s.FocusWithin(s.BorderColor(colAccentBorder)),
		)
		fieldInput := s.Of(
			s.Grow(1), s.MinWidth(0), s.Height(30), s.FontSize(fontSizeSM),
			s.BorderWidth(0), s.Background(s.Transparent),
		)

		// 标题区：图标徽章 + 标题/说明 + 远程数量与当前仓库徽标。
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD), s.Width(s.Fill)).Children(func() {
			ui.Row().Style(
				s.Width(40), s.Height(40), s.Radius(radiusLG),
				s.Background(colAccentDim), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			).Children(func() {
				ui.Icon(iconRemote).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.Accent))
			})
			ui.Column().Style(s.Gap(spaceXS), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text("远程仓库").Style(dlgTitle)
				ui.Text("管理此仓库的远程地址；名称与地址均不能为空，修改名称会先移除旧远程再重新添加。").
					Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(2))
			})
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceXS), s.NoShrink(true)).Children(func() {
				ui.Row().Style(
					s.Direction(s.Horizontal), s.Align(s.Center), s.Height(24), s.Padding(0, 8),
					s.Radius(radiusPill), s.Background(colAccentDim), s.TextColor(s.Palette.Accent),
					s.FontSize(fontSizeXS), s.FontWeight(s.Medium), s.NoShrink(true),
				).Children(func() {
					ui.Text(func() string { return fmt.Sprintf("%d 个远程", remoteCount.Get()) })
				})
				if t != nil {
					ui.Row().Style(
						s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceXS), s.Height(24), s.Padding(0, 8),
						s.Radius(radiusPill), s.BorderWidth(1), s.BorderColor(colHairline), s.Background(colSidebar),
						s.NoShrink(true),
					).Children(func() {
						ui.Icon(iconFolder).Style(s.Width(12), s.Height(12), s.TextColor(colMuted))
						ui.Text(t.Name).Style(
							s.FontSize(fontSizeXS), s.TextColor(colSecondary),
							s.SingleLine(true), s.MaxLines(1), s.MaxWidth(180),
						)
					}).Tooltip(t.Path)
				}
			})
		})

		// 每个远程做成独立卡片：顶部是名称与删除，内部是统一描边的名称/地址输入框。
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(spaceMD), s.Padding(0, 2)).Children(func() {
				// 打开时焦点落在第一张卡片的地址框：AutoFocus 只在首次显示时触发一次，
				// 且仅挂在第一行，避免多行时互相抢焦点。
				focusURL := true
				ui.For(a.remoteRows, func(r *remoteRowState) string { return fmt.Sprint(r) }, func(r *remoteRowState) {
					ui.Show(func() bool { return !r.deleted.Get() }, func() {
						ui.Column().Style(remoteCardStyle).Children(func() {
							ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Width(s.Fill)).Children(func() {
								ui.Row().Style(
									s.Width(30), s.Height(30), s.Radius(radiusSM),
									s.Background(colAccentDim), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
								).Children(func() {
									ui.Icon(iconServer).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Accent))
								})
								ui.Column().Style(s.Gap(0), s.Grow(1), s.MinWidth(0)).Children(func() {
									ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.MinWidth(0)).Children(func() {
										ui.Text(func() string {
											if n := strings.TrimSpace(r.name.Get()); n != "" {
												return n
											}
											return "新远程"
										}).Style(
											s.FontSize(fontSizeMD), s.FontWeight(s.Semibold),
											s.SingleLine(true), s.MaxLines(1),
										)
										if r.original == "" {
											ui.Row().Style(
												s.Direction(s.Horizontal), s.Align(s.Center), s.Height(18), s.Padding(0, 6),
												s.Radius(radiusPill), s.Background(colInfoBg), s.TextColor(colInfoText),
												s.FontSize(fontSizeXS), s.FontWeight(s.Medium), s.NoShrink(true),
											).Children(func() {
												ui.Text("新建")
											})
										}
									})
									ui.Text(func() string {
										if r.original == "" {
											return "填写名称与地址后点击保存"
										}
										return "已配置的远程仓库"
									}).Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.SingleLine(true), s.MaxLines(1))
								})
								del := ui.Row().Style(
									s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceXS),
									s.Height(26), s.Padding(0, 8), s.Radius(radiusSM), s.Cursor(s.CursorPointer),
									btnBorder, btnBorderLine(toneDanger.border), s.Background(s.Transparent),
									s.TextColor(toneDanger.text), s.FontSize(fontSizeXS), btnFontWeight,
									s.Hover(s.Background(toneDanger.bg), s.BorderColor(toneDanger.borderHover)),
									s.Pressed(s.Background(toneDanger.bgPressed)),
								).Label("删除远程仓库").Tooltip("移除该远程仓库").Children(func() {
									ui.Icon(iconTrash).Style(s.Width(12), s.Height(12), s.TextColor(toneDanger.text))
									ui.Text("删除")
								})
								del.OnClick(func() { r.deleted.Set(true) })
							})
							ui.Row().Style(
								s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(spaceMD), s.Width(s.Fill),
							).Children(func() {
								ui.Column().Style(s.Gap(spaceXS), s.Width(190), s.NoShrink(true)).Children(func() {
									ui.Text("名称").Style(fieldLabel)
									ui.Row().Style(fieldBox).Children(func() {
										ui.Icon(iconTag).Style(s.Width(14), s.Height(14), s.TextColor(colMuted), s.NoShrink(true))
										ui.TextInput(r.name).Placeholder("例如 origin").Style(fieldInput)
									})
								})
								ui.Column().Style(s.Gap(spaceXS), s.Grow(1), s.MinWidth(0)).Children(func() {
									ui.Text("地址").Style(fieldLabel)
									ui.Row().Style(fieldBox).Children(func() {
										ui.Icon(iconLink).Style(s.Width(14), s.Height(14), s.TextColor(colMuted), s.NoShrink(true))
										urlInput := ui.TextInput(r.url).Placeholder("https://github.com/user/repo.git").
											Style(fieldInput)
										if focusURL {
											// Focus 对尚未显示的控件会延后到它出现时再取焦点，
											// 适合包在 Show 里的卡片；仅第一行，避免多行抢焦点。
											urlInput.Focus()
											focusURL = false
										}
									})
								})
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
					ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center),
						s.Gap(spaceSM), s.Padding(36, 12), s.Radius(radiusLG),
						s.BorderWidth(1), s.BorderColor(colHairline), s.Background(colSidebar)).Children(func() {
						ui.Row().Style(
							s.Width(44), s.Height(44), s.Radius(radiusXL), s.Background(colAccentDim),
							s.Align(s.Center), s.Justify(s.Center),
						).Children(func() {
							ui.Icon(iconServer).Style(s.Width(22), s.Height(22), s.TextColor(s.Palette.Accent))
						})
						ui.Text("还没有远程仓库").Style(s.FontSize(fontSizeMD), s.FontWeight(s.Medium), s.TextColor(colSecondary))
						ui.Text("点击左下角「添加远程仓库」开始配置").Style(smallText)
					})
				})
			})
		})

		// 「添加远程仓库」放在页脚左侧，取消/保存仍靠右；图标与窗口顶部保持一致。
		dialogButtonsLeading(func() {
			add := toneButton("添加远程仓库", toneSoft, iconPlus)
			add.Tooltip("添加新的远程仓库")
			add.OnClick(func() { a.addRemoteRow() })
		}, func() { a.dialogRemoteSettings.Set(false) }, "保存", func() {
			if t := a.active(); t != nil {
				a.saveRemoteRows(t)
			}
		}, nil)
	})
}

// dialogSection 是设置弹窗里的“图标标题 + 说明 + 控件”卡片分区。
func dialogSection(icon *ui.SVG, title, hint string, content func()) {
	ui.Column().Style(
		s.Width(s.Fill), s.Gap(spaceSM), s.Padding(14),
		s.Radius(radiusLG), s.BorderWidth(1), s.BorderColor(colHairline), s.Background(colSidebar),
	).Children(func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM)).Children(func() {
			ui.Row().Style(
				s.Width(26), s.Height(26), s.Radius(radiusSM), s.Background(colAccentDim),
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			).Children(func() {
				ui.Icon(icon).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.Accent))
			})
			ui.Text(title).Style(s.FontSize(fontSizeMD), s.FontWeight(s.Semibold))
		})
		if hint != "" {
			ui.Text(hint).Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(3))
		}
		content()
	})
}

func (a *App) systemSettingsDialog() {
	ui.Dialog(a.dialogSysSettings, func(panel ui.Element) {
		dialogBounds(panel, 780, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("系统设置")
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD)).Children(func() {
			ui.Row().Style(
				s.Width(40), s.Height(40), s.Radius(radiusLG), s.Background(colAccentDim),
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			).Children(func() {
				ui.Icon(iconSettings).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.Accent))
			})
			ui.Column().Style(s.Gap(spaceXS), s.MinWidth(0)).Children(func() {
				ui.Text("系统设置").Style(dlgTitle)
				ui.Text("调整界面主题、刷新频率、默认编辑器与软件更新").
					Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(2))
			})
		})
		// 主题与刷新间隔并排，编辑器独占一行；更新入口放到下方版本号右侧。
		ui.Column().Style(
			s.Direction(s.Vertical), s.Gap(spaceMD), s.Width(s.Fill),
		).Children(func() {
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(spaceMD), s.Width(s.Fill),
			).Children(func() {
				ui.Column().Style(
					s.Direction(s.Vertical), s.Grow(1), s.Basis(s.Px(0)), s.MinWidth(0),
				).Children(func() {
					dialogSection(iconSun, "主题", "", func() {
						themeCard := func(value, label, desc string, icon *ui.SVG) {
							checked := func() bool { return a.sysTheme.Get() == value }
							card := ui.Row().Style(
								s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Grow(1),
								s.Padding(10, 12), s.Radius(radiusMD), s.Cursor(s.CursorPointer),
								s.BorderWidth(1), s.BorderColor(func() s.Color {
									if checked() {
										return colAccentBorder
									}
									return colHairline
								}),
								s.Background(func() s.Color {
									if checked() {
										return colAccentSel
									}
									return s.Palette.Surface
								}),
								s.Hover(s.BorderColor(colAccentBorder), s.Background(colRowHover)),
							).Children(func() {
								ui.Row().Style(
									s.Width(30), s.Height(30), s.Radius(radiusSM), s.Align(s.Center), s.Justify(s.Center),
									s.Background(func() s.Color {
										if checked() {
											return colAccentDim
										}
										return colHover
									}), s.NoShrink(true),
								).Children(func() {
									ui.Icon(icon).Style(s.Width(16), s.Height(16), s.TextColor(func() s.Color {
										if checked() {
											return s.Palette.Accent
										}
										return colSecondary
									}))
								})
								ui.Column().Style(s.Gap(0), s.Grow(1), s.MinWidth(0)).Children(func() {
									ui.Text(label).Style(s.FontSize(fontSizeSM), s.FontWeight(s.Medium),
										s.TextColor(func() s.Color {
											if checked() {
												return s.Palette.Accent
											}
											return s.Palette.Text
										}))
									ui.Text(desc).Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.SingleLine(true), s.MaxLines(1))
								})
								ui.Show(checked, func() {
									ui.Icon(iconCheck).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.Accent))
								})
							})
							card.OnClick(func() { a.sysTheme.Set(value) })
						}
						ui.Row().Style(s.Direction(s.Horizontal), s.Gap(spaceSM), s.Width(s.Fill)).Children(func() {
							themeCard("light", "亮色", "明亮清爽", iconSun)
							themeCard("dark", "暗色", "夜间护眼", iconMoon)
						})
					})
				})
				ui.Column().Style(
					s.Direction(s.Vertical), s.Grow(1), s.Basis(s.Px(0)), s.MinWidth(0),
				).Children(func() {
					dialogSection(iconRefresh, "自动刷新间隔", "点击选择定时刷新所有已打开仓库标签本地状态的间隔。", func() {
						ui.Row().Style(dialogRow, s.Width(s.Fill), s.Gap(spaceSM)).Children(func() {
							for _, preset := range []struct{ label, value string }{
								{"3 秒", "3"}, {"5 秒", "5"}, {"10 秒", "10"}, {"30 秒", "30"},
							} {
								p := preset
								checked := func() bool { return a.sysInterval.Get() == p.value }
								chip := ui.Row().Style(
									s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
									s.Height(32), s.Padding(0, 14), s.Radius(radiusMD),
									s.Cursor(s.CursorPointer), btnBorder,
									s.BorderColor(func() s.Color {
										if checked() {
											return s.Palette.Accent
										}
										return colHairline
									}),
									s.Background(func() s.Color {
										if checked() {
											return colAccentSel
										}
										return s.Palette.Surface
									}),
									s.TextColor(func() s.Color {
										if checked() {
											return s.Palette.Accent
										}
										return colSecondary
									}),
									s.FontSize(fontSizeSM),
									s.FontWeight(func() s.Weight {
										if checked() {
											return s.Semibold
										}
										return s.Regular
									}),
									s.Hover(s.BorderColor(colAccentBorder), s.Background(colRowHover)),
								).Checked(checked).Children(func() {
									ui.Text(p.label)
								})
								chip.OnClick(func() { a.sysInterval.Set(p.value) })
							}
						})
					})
				})
			})
			dialogSection(iconDoc, "默认文件编辑器", "冲突文件双击时将使用此编辑器打开。请填写可执行文件路径。", func() {
				ui.Row().Style(dialogRow, s.Width(s.Fill)).Children(func() {
					ui.TextInput(a.sysEditor).Placeholder("例如 C:\\Program Files\\...\\Code.exe").
						Style(settingsInput, s.Grow(1), s.MinWidth(0))
					browse := toneButton("浏览", toneSoft, iconFolder)
					browse.OnClick(func() { a.checkEditorPath() })
				})
			})
		})
		// 版本号、更新入口与作者署名并排放在底部：信息都在，又不会把弹窗撑高。
		ui.Row().Style(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Width(s.Fill),
			s.Padding(10, 0, 0, 0), s.BorderWidth(0.5, 0, 0, 0), s.BorderColor(colHairline),
		).Children(func() {
			ui.Text("v"+Version).Style(s.Font("monospace"), s.FontSize(fontSizeXS), s.TextColor(colMuted))
			ui.Show(func() bool { return a.skippedUpdateVersion() != "" }, func() {
				ui.Row().Style(
					s.Direction(s.Horizontal), s.Align(s.Center), s.Height(20), s.Padding(0, 7),
					s.Radius(radiusPill), s.Background(colWarnBg), s.TextColor(colWarnText),
					s.FontSize(fontSizeXS), s.FontWeight(s.Medium),
				).Children(func() {
					ui.Text(func() string { return "已跳过 v" + a.skippedUpdateVersion() })
				})
			})
			check := toneButton("检查更新", toneSoft, iconRefresh)
			check.Tooltip("检查 GitHub Releases 是否有新版本，下载完成后应用会自动重启")
			check.OnClick(func() {
				a.dialogSysSettings.Set(false)
				a.checkUpdate(true)
			})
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
		dialogBounds(panel, 600, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("默认主分支")
		submit := func() {
			if strings.TrimSpace(a.defaultMainDraft.Peek()) != "" {
				a.saveDefaultMainBranch(a.defaultMainDraft.Peek())
			}
		}

		// 标题区：图标徽章 + 标题/说明。
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD)).Children(func() {
			ui.Row().Style(
				s.Width(40), s.Height(40), s.Radius(radiusLG), s.Background(colAccentDim),
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			).Children(func() {
				ui.Icon(iconBranch).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.Accent))
			})
			ui.Column().Style(s.Gap(spaceXS), s.MinWidth(0)).Children(func() {
				ui.Text("默认主分支").Style(dlgTitle)
				ui.Text("新建仓库与未配置上游时使用的主分支名，保存时会同步写入 Git 全局配置。").
					Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(2))
			})
		})
		dialogSection(iconBranch, "分支名称", "一般保持 main 即可；兼容旧仓库时可选择 master。", func() {
			ui.TextInput(a.defaultMainDraft).OnSubmit(submit).
				Placeholder("main").Style(settingsInput, s.Width(s.Fill)).Focus()
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Width(s.Fill)).Children(func() {
				ui.Text("常用").Style(s.FontSize(fontSizeXS), s.TextColor(colMuted))
				for _, name := range []string{"main", "master"} {
					n := name
					chip := toneMiniButton(n, toneSoft)
					chip.Tooltip("使用 " + n)
					chip.OnClick(func() { a.defaultMainDraft.Set(n) })
				}
			})
		})
		dialogSection(iconSettings, "Git 全局配置", "保存时会写入 git config --global init.defaultBranch，之后新建仓库默认使用该分支。", func() {
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceXS),
				s.Height(30), s.Padding(0, 10), s.Radius(radiusMD), s.Width(s.Fill),
				s.BorderWidth(1), s.BorderColor(colHairline), s.Background(s.Palette.Surface),
			).Children(func() {
				ui.Text("init.defaultBranch").Style(
					s.Font("monospace"), s.FontSize(fontSizeXS), s.TextColor(colMuted),
				)
				ui.Text("=").Style(s.Font("monospace"), s.FontSize(fontSizeXS), s.TextColor(colMuted))
				ui.Text(func() string {
					g := strings.TrimSpace(a.defaultMainGlobal.Get())
					if g == "" {
						return "未设置"
					}
					return g
				}).Style(
					s.Font("monospace"), s.FontSize(fontSizeSM), s.FontWeight(s.Medium),
					s.TextColor(func() s.Color {
						if strings.TrimSpace(a.defaultMainGlobal.Get()) == "" {
							return colWarnText
						}
						return s.Palette.Accent
					}),
				)
			})
		})
		dialogButtons(func() { a.dialogDefaultMain.Set(false) }, "保存", submit, func() bool {
			return strings.TrimSpace(a.defaultMainDraft.Get()) == ""
		})
	})
}

func (a *App) commitLogDialog() {
	ui.Dialog(a.dialogCommitLog, func(panel ui.Element) {
		dialogBounds(panel, 820, 620)
		panel.Style(s.Gap(spaceMD))
		panel.Label("提交日志")
		t := a.active()
		fieldLabel := s.Of(s.FontSize(fontSizeXS), s.FontWeight(s.Medium), s.TextColor(colSecondary))

		// 标题区：图标徽章 + 标题/说明。
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD)).Children(func() {
			ui.Row().Style(
				s.Width(40), s.Height(40), s.Radius(radiusLG), s.Background(colAccentDim),
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			).Children(func() {
				ui.Icon(iconDoc).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.Accent))
			})
			ui.Column().Style(s.Gap(spaceXS), s.MinWidth(0)).Children(func() {
				ui.Text("提交日志").Style(dlgTitle)
				ui.Text("按提交人与时间区间查看提交消息，方便整理日报 / 周报。").
					Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(2))
			})
		})
		if t != nil {
			dialogSection(iconSearch, "筛选条件", "修改提交人后自动刷新；调整日期区间后可点击「查看」重新查询。", func() {
				ui.Row().Style(
					s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(spaceMD), s.Width(s.Fill),
				).Children(func() {
					ui.Column().Style(s.Gap(spaceXS), s.Width(250), s.NoShrink(true)).Children(func() {
						ui.Text("提交人").Style(fieldLabel)
						ui.Dynamic(func() {
							authors := a.logAuthors.Get()
							opts := make([]string, 0, len(authors))
							for _, au := range authors {
								opts = append(opts, au.Name+"|"+au.Email)
							}
							ui.SelectNamed(a.logAuthor, opts, authorNameOf).Style(
								s.Width(s.Fill), s.Height(32), s.Cursor(s.CursorPointer),
							).OnChange(func() {
								if a.dialogCommitLog.Peek() {
									a.viewCommitLog(t)
								}
							})
						})
					})
					ui.Column().Style(s.Gap(spaceXS), s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text("时间区间").Style(fieldLabel)
						ui.Row().Style(
							s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Width(s.Fill),
						).Children(func() {
							ui.TextInput(a.logStart).Placeholder("YYYY-MM-DD").
								OnSubmit(func() { a.viewCommitLog(t) }).
								Style(settingsInput, s.Width(140))
							ui.Text("至").Style(s.FontSize(fontSizeSM), s.TextColor(colSecondary))
							ui.TextInput(a.logUntil).Placeholder("YYYY-MM-DD").
								OnSubmit(func() { a.viewCommitLog(t) }).
								Style(settingsInput, s.Width(140))
							ui.Spacer()
							ui.Text("默认本周一至今").Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(1))
						})
					})
				})
			})
			// 日志输出卡片：顶部状态栏 + 可滚动文本区。
			ui.Column().Style(
				s.Grow(1), s.MinHeight(0), s.Width(s.Fill),
				s.Radius(radiusLG), s.BorderWidth(1), s.BorderColor(colHairline),
				s.Background(s.Palette.Surface),
			).Children(func() {
				ui.Row().Style(
					s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Height(34),
					s.Padding(0, 12), s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colHairline),
					s.Background(colSidebar), s.NoShrink(true),
				).Children(func() {
					ui.Icon(iconDoc).Style(s.Width(14), s.Height(14), s.TextColor(colMuted))
					ui.Text("提交消息").Style(s.FontSize(fontSizeXS), s.FontWeight(s.Semibold), s.TextColor(colSecondary))
					ui.Spacer()
					ui.Show(func() bool { return a.logBusy.Get() }, func() {
						ui.Spinner().Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.Accent))
					})
					copyBtn := toneMiniButton("复制", toneSoft)
					copyBtn.Tooltip("复制全部提交消息")
					copyBtn.Disabled(func() bool {
						return a.logBusy.Get() || strings.TrimSpace(a.logText.Get()) == ""
					})
					copyBtn.OnClick(func() {
						text := strings.TrimSpace(a.logText.Get())
						if text != "" {
							a.copyText(text)
						}
					})
				})
				ui.ScrollView().Style(
					s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(12, 14),
					s.Background(s.Palette.Surface),
				).Children(func() {
					ui.Text(func() string {
						if a.logBusy.Get() {
							return "正在加载提交日志…"
						}
						text := a.logText.Get()
						if text == "" {
							return "点击下方「查看」加载所选条件的提交消息。"
						}
						return text
					}).Style(s.Font("monospace"), s.FontSize(fontSizeSM),
						s.TextColor(func() s.Color {
							if a.logBusy.Get() || a.logText.Get() == "" {
								return colMuted
							}
							return s.Palette.Text
						}))
				})
			})
		} else {
			ui.Column().Style(s.Grow(1), s.Width(s.Fill))
		}
		ui.Row().Style(dlgFooter).Children(func() {
			ui.Text(func() string {
				if strings.TrimSpace(a.logText.Get()) == "" {
					return "默认本周一至今，可按需调整日期后查看"
				}
				return "共 " + fmt.Sprint(len(strings.Split(strings.TrimSpace(a.logText.Get()), "\n"))) + " 行"
			}).Style(smallText)
			ui.Spacer()
			viewBtn := toneButton("查看", toneAccent, iconSearch)
			viewBtn.Disabled(func() bool { return a.logBusy.Get() || t == nil })
			viewBtn.OnClick(func() {
				if t != nil {
					a.viewCommitLog(t)
				}
			})
			dialogPrimaryButton("关闭", func() { a.dialogCommitLog.Set(false) }, nil)
		})
	})
}

func (a *App) diffDialog() {
	ui.DialogFor(a.dialogDiff, func(req *diffRequest, panel ui.Element) {
		dialogBounds(panel, 980, 700)
		panel.Style(s.Gap(spaceSM))
		panel.Label("文件差异")
		desc := "查看工作区与已暂存内容的差异"
		if req.Staged {
			desc = "查看已暂存更改与 HEAD 的差异"
		} else if req.Hash != "" {
			desc = "查看该提交中的文件差异"
		}
		dialogHeader(iconDoc, req.Title, desc)
		if req.Loading {
			ui.Column().Style(
				s.Grow(1), s.MinHeight(0), s.Width(s.Fill),
				s.Align(s.Center), s.Justify(s.Center), s.Gap(spaceMD),
			).Children(func() {
				ui.Spinner().Style(s.Width(22), s.Height(22), s.TextColor(s.Palette.Accent))
				ui.Text("正在加载差异…").Style(s.FontSize(fontSizeSM), s.TextColor(colSecondary))
			})
		} else if req.Err != "" {
			ui.Column().Style(
				s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(12, 14),
				s.Radius(radiusLG), s.BorderWidth(1), s.BorderColor(colHairline),
				s.Background(colDangerBg),
			).Children(func() {
				ui.Text(req.Err).Style(s.FontSize(fontSizeSM), s.TextColor(colDangerText))
			})
		} else if strings.TrimSpace(req.Content) == "" {
			ui.Column().Style(
				s.Grow(1), s.MinHeight(0), s.Width(s.Fill),
				s.Align(s.Center), s.Justify(s.Center), s.Gap(spaceSM),
			).Children(func() {
				ui.Row().Style(
					s.Width(44), s.Height(44), s.Radius(radiusXL), s.Background(colAccentDim),
					s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					ui.Icon(iconDoc).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.Accent))
				})
				ui.Text("无差异内容").Style(
					s.FontSize(fontSizeSM), s.FontWeight(s.Medium), s.TextColor(colSecondary),
				)
			})
		} else {
			ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
				a.diffView(req.Content)
			})
		}
		ui.Row().Style(dlgFooter).Children(func() {
			copyBtn := toneButton("复制差异", toneSoft, iconCopy)
			copyBtn.Disabled(func() bool { return req.Loading })
			copyBtn.OnClick(func() { a.copyText(req.Content) })
			ui.Spacer()
			dialogPrimaryButton("关闭", func() { a.dialogDiff.Set(nil) }, nil)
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
		panel.Style(s.Gap(spaceMD))
		panel.Label("提交详情")
		t := a.active()
		dialogHeader(iconHistory, "提交详情 · "+d.Commit.ShortHash, "查看该提交的作者、时间与文件改动。")
		if d.Loading {
			ui.Column().Style(
				s.Grow(1), s.MinHeight(0), s.Width(s.Fill),
				s.Align(s.Center), s.Justify(s.Center), s.Gap(spaceMD),
			).Children(func() {
				ui.Spinner().Style(s.Width(22), s.Height(22), s.TextColor(s.Palette.Accent))
				ui.Text("正在加载提交改动…").Style(s.FontSize(fontSizeSM), s.TextColor(colSecondary))
			})
			ui.Row().Style(dlgFooter).Children(func() {
				dialogPrimaryButton("关闭", func() { a.dialogCommitDetail.Set(nil) }, nil)
			})
			return
		}
		ui.Column().Style(
			s.Width(s.Fill), s.Gap(spaceSM), s.Padding(12), s.Radius(radiusLG),
			s.BorderWidth(1), s.BorderColor(colHairline), s.Background(colSidebar),
		).Children(func() {
			ui.Text(d.Commit.Message).Style(s.FontSize(fontSizeSM), s.FontWeight(s.Medium), s.MaxLines(6))
			ui.Row().Style(dialogRow).Children(func() {
				ui.Text(d.Commit.Author).Style(smallText)
				ui.Text(d.Commit.Email).Style(smallText)
				ui.Text(shortDate(d.Commit.Date)).Style(smallText)
				ui.Spacer()
				ui.Text(fmt.Sprintf("%d 个文件  +%d  -%d", d.Changes.FileCount, d.Changes.Additions, d.Changes.Deletions)).
					Style(smallText)
			})
		})
		if d.Err != "" {
			ui.Column().Style(
				s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(12, 14),
				s.Radius(radiusLG), s.BorderWidth(1), s.BorderColor(colHairline),
				s.Background(colDangerBg),
			).Children(func() {
				ui.Text(d.Err).Style(s.FontSize(fontSizeSM), s.TextColor(colDangerText))
			})
		} else if t != nil {
			ui.Column().Style(
				s.Grow(1), s.MinHeight(0), s.Width(s.Fill),
				s.Radius(radiusLG), s.BorderWidth(1), s.BorderColor(colHairline),
				s.Background(s.Palette.Surface),
			).Children(func() {
				ui.Row().Style(
					s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Height(34),
					s.Padding(0, 12), s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colHairline),
					s.Background(colSidebar), s.NoShrink(true),
				).Children(func() {
					ui.Text("文件").Style(s.Grow(1), s.FontSize(fontSizeXS), s.FontWeight(s.Semibold), s.TextColor(colMuted))
					ui.Text("增删").Style(s.Width(100), s.FontSize(fontSizeXS), s.FontWeight(s.Semibold), s.TextColor(colMuted))
				})
				ui.Show(func() bool { return len(d.Changes.Files) == 0 }, func() {
					ui.Column().Style(
						s.Grow(1), s.MinHeight(0), s.Width(s.Fill),
						s.Align(s.Center), s.Justify(s.Center), s.Padding(16),
					).Children(func() {
						ui.Text("该提交没有文件改动").Style(s.FontSize(fontSizeSM), s.TextColor(colMuted))
					})
				}, func() {
					// 文件列表固定行高虚拟化，提交涉及大量文件时只构建可见行。
					ui.List(d.Changes.Files, func(f models.CommitFileChange) string { return f.Path },
						func(f models.CommitFileChange, r ui.ListRow) {
							row := f
							fileStatusBadge(row.Status)
							ui.Text(row.Path).Style(
								s.FontSize(fontSizeSM), s.SingleLine(true), s.Grow(1), s.MinWidth(0),
							)
							ui.Text(fmt.Sprintf("+%d -%d", row.Additions, row.Deletions)).Style(
								s.Width(100), s.FontSize(fontSizeXS), s.TextColor(colSecondary), s.NoShrink(true),
							)
							r.Element().OnClick(func() { a.openCommitFileDiff(t, d.Hash, row.Path) })
							r.Element().Tooltip(row.Path)
						}).RowHeight(30).RowStyle(commitFileRowStyle).
						RowLabel(func(f models.CommitFileChange) string { return f.Path }).
						Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
				})
			})
		} else {
			ui.Column().Style(s.Grow(1), s.Width(s.Fill))
		}
		ui.Row().Style(dlgFooter).Children(func() {
			copyBtn := toneButton("复制哈希", toneSoft, iconCopy)
			copyBtn.OnClick(func() { a.copyText(d.Hash) })
			ui.Spacer()
			dialogPrimaryButton("关闭", func() { a.dialogCommitDetail.Set(nil) }, nil)
		})
	})
}

func (a *App) branchDialogs() {
	ui.Dialog(a.dialogCreateBranch, func(panel ui.Element) {
		dialogBounds(panel, 520, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("创建分支")
		title := "创建分支"
		desc := "新分支将基于当前 HEAD 创建，创建后不会自动切换。"
		if at := a.branchAt.Peek(); at != "" {
			title = "在 " + at[:min(7, len(at))] + " 创建分支"
			desc = "将基于该提交创建新分支，创建后不会自动切换。"
		}
		submit := func() {
			if t := a.active(); t != nil && strings.TrimSpace(a.branchName.Peek()) != "" {
				a.createBranch(t, a.branchName.Peek(), a.branchAt.Peek())
			}
		}
		dialogHeader(iconBranch, title, desc)
		dialogSection(iconBranch, "分支名称", "支持 / 分隔的命名方式，例如 feature/login。", func() {
			ui.TextInput(a.branchName).OnSubmit(func() { submit() }).
				Placeholder("例如 feature/login").Style(settingsInput, s.Width(s.Fill)).Focus()
		})
		dialogButtons(func() { a.dialogCreateBranch.Set(false) }, "创建", submit,
			func() bool { return strings.TrimSpace(a.branchName.Get()) == "" })
	})

	ui.Dialog(a.dialogRenameBranch, func(panel ui.Element) {
		dialogBounds(panel, 520, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("重命名分支")
		submit := func() {
			if t := a.active(); t != nil {
				a.renameBranch(t, a.renameOld.Peek(), a.renameNew.Peek())
			}
		}
		dialogHeader(iconBranch, "重命名分支", "将分支「"+a.renameOld.Peek()+"」重命名为新名称。")
		dialogSection(iconBranch, "新名称", "仅修改本地分支名称，不会修改远程分支。", func() {
			ui.TextInput(a.renameNew).OnSubmit(func() { submit() }).
				Style(settingsInput, s.Width(s.Fill)).Focus()
		})
		dialogButtons(func() { a.dialogRenameBranch.Set(false) }, "重命名", submit, func() bool {
			return strings.TrimSpace(a.renameNew.Get()) == "" || a.renameNew.Get() == a.renameOld.Get()
		})
	})
}

func (a *App) tagDialogs() {
	ui.Dialog(a.dialogCreateTag, func(panel ui.Element) {
		dialogBounds(panel, 520, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("创建标签")
		title := "创建标签"
		desc := "为当前提交创建标签；有远程仓库时会自动推送标签。"
		if at := a.tagAt.Peek(); at != "" {
			title = "在 " + at[:min(7, len(at))] + " 创建标签"
			desc = "为该提交创建标签；有远程仓库时会自动推送标签。"
		}
		submit := func() {
			if t := a.active(); t != nil && strings.TrimSpace(a.tagName.Peek()) != "" {
				a.createTag(t, a.tagName.Peek(), a.tagMessage.Peek(), a.tagAt.Peek())
			}
		}
		fieldLabel := s.Of(s.FontSize(fontSizeXS), s.FontWeight(s.Medium), s.TextColor(colSecondary))
		dialogHeader(iconTag, title, desc)
		dialogSection(iconTag, "标签信息", "不填说明 = 轻量标签，填写说明 = 附注标签。", func() {
			ui.Column().Style(s.Gap(spaceXS), s.Width(s.Fill)).Children(func() {
				ui.Text("标签名称").Style(fieldLabel)
				ui.TextInput(a.tagName).OnSubmit(func() { submit() }).
					Placeholder("例如 v1.0.0").Style(settingsInput, s.Width(s.Fill)).Focus()
			})
			ui.Column().Style(s.Gap(spaceXS), s.Width(s.Fill)).Children(func() {
				ui.Text("标签说明").Style(fieldLabel)
				ui.TextArea(a.tagMessage).Placeholder("留空创建轻量标签，填写则创建附注标签").
					Style(
						s.Width(s.Fill), s.Height(84), s.FontSize(fontSizeSM), s.Padding(8, 10),
						s.Radius(radiusMD), s.BorderWidth(1), s.BorderColor(colFieldBorder),
						s.Background(s.Palette.Surface), s.PlaceholderColor(colMuted),
						s.Focused(s.BorderColor(colAccentBorder)),
					)
			})
		})
		dialogButtons(func() { a.dialogCreateTag.Set(false) }, "创建", submit,
			func() bool { return strings.TrimSpace(a.tagName.Get()) == "" })
	})

	ui.Dialog(a.dialogDeleteTag, func(panel ui.Element) {
		dialogBounds(panel, 520, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("删除标签")
		dialogHeaderTone(iconTrash, "删除标签", "删除标签「"+a.deleteTagName.Peek()+"」后不可恢复。",
			colDangerText, colDangerBg)
		ui.Show(func() bool { return len(a.deleteTagRemotes.Get()) > 0 }, func() {
			dialogSection(iconRemote, "同步删除远程标签",
				"以下远程仓库存在同名标签："+strings.Join(a.deleteTagRemotes.Get(), ", "), func() {
					ui.Checkbox(a.deleteTagRemote, "同时删除远程仓库上的同名标签").
						Style(s.Cursor(s.CursorPointer), s.FontSize(fontSizeSM))
				})
		}, func() {
			ui.Text("该标签未关联远程仓库，将仅删除本地标签。").Style(smallText)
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
		dialogBounds(panel, 600, 580)
		panel.Style(s.Gap(spaceSM))
		panel.Label("丢弃更改")
		t := a.active()
		selectedCount := ui.NewMemo(func() int {
			n := 0
			for _, on := range a.discardSelected.Get() {
				if on {
					n++
				}
			}
			return n
		})
		dialogHeaderTone(iconTrash, "丢弃更改",
			"选择要丢弃的未暂存或未跟踪文件，操作不可恢复。", colDangerText, colDangerBg)
		if t != nil {
			ui.Row().Style(filterInputBox, s.Width(s.Fill)).Children(func() {
				ui.Icon(iconSearch).Style(s.Width(14), s.Height(14), s.TextColor(colMuted), s.NoShrink(true))
				ui.TextInput(a.discardSearch).Placeholder("搜索文件...").
					Style(s.Grow(1), s.MinWidth(0), s.Height(30), s.FontSize(fontSizeSM),
						s.BorderWidth(0), s.Background(s.Transparent))
			})
			candidates := ui.NewMemoFunc(func() []models.FileChange {
				st := t.Status.Get()
				q := strings.ToLower(strings.TrimSpace(a.discardSearch.Get()))
				out := make([]models.FileChange, 0, len(st.Unstaged)+len(st.Untracked))
				for _, list := range [][]models.FileChange{st.Unstaged, st.Untracked} {
					for _, f := range list {
						if q != "" && !strings.Contains(strings.ToLower(f.Path), q) {
							continue
						}
						out = append(out, f)
					}
				}
				return out
			}, nil)
			candidateList := func() []models.FileChange { return candidates.Get() }
			ui.Column().Style(
				s.Grow(1), s.MinHeight(0), s.Width(s.Fill),
				s.Radius(radiusLG), s.BorderWidth(1), s.BorderColor(colHairline),
				s.Background(s.Palette.Surface),
			).Children(func() {
				ui.Row().Style(
					s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Height(34),
					s.Padding(0, 12), s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colHairline),
					s.Background(colSidebar), s.NoShrink(true),
				).Children(func() {
					ui.Icon(iconTrash).Style(s.Width(14), s.Height(14), s.TextColor(colMuted))
					ui.Text("待丢弃文件").Style(s.FontSize(fontSizeXS), s.FontWeight(s.Semibold), s.TextColor(colSecondary))
					ui.Row().Style(countBadge).Children(func() {
						ui.Text(func() string { return fmt.Sprint(len(candidates.Get())) })
					})
					ui.Spacer()
					ui.Show(func() bool { return selectedCount.Get() > 0 }, func() {
						ui.Text(func() string { return fmt.Sprintf("已选 %d 个文件", selectedCount.Get()) }).
							Style(s.FontSize(fontSizeXS), s.TextColor(s.Palette.Accent))
					})
					allBtn := toneMiniButton("全选", toneSoft)
					allBtn.Tooltip("全选当前列表")
					allBtn.Disabled(func() bool { return len(candidates.Get()) == 0 })
					allBtn.OnClick(func() {
						sel := map[string]bool{}
						for _, f := range candidates.Get() {
							sel[f.Path] = true
						}
						a.discardSelected.Set(sel)
					})
					clearBtn := toneMiniButton("清空选择", toneSoft)
					clearBtn.Disabled(func() bool { return selectedCount.Get() == 0 })
					clearBtn.OnClick(func() { a.discardSelected.Set(map[string]bool{}) })
				})
				ui.Show(func() bool { return len(candidates.Get()) == 0 }, func() {
					ui.Column().Style(
						s.Grow(1), s.MinHeight(0), s.Width(s.Fill),
						s.Align(s.Center), s.Justify(s.Center), s.Gap(spaceSM),
					).Children(func() {
						ui.Row().Style(
							s.Width(44), s.Height(44), s.Radius(radiusXL), s.Background(colAccentDim),
							s.Align(s.Center), s.Justify(s.Center),
						).Children(func() {
							ui.Icon(iconCheck).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.Accent))
						})
						ui.Text("没有可丢弃的文件").Style(
							s.FontSize(fontSizeSM), s.FontWeight(s.Medium), s.TextColor(colSecondary),
						)
					})
				}, func() {
					ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
						ui.Column().Style(s.Width(s.Fill)).Children(func() {
							ui.For(candidateList, func(f models.FileChange) string { return f.Path }, func(f models.FileChange) {
								on := func() bool { return a.discardSelected.Get()[f.Path] }
								row := ui.Row().Style(fileRowStyle).Checked(on).Children(func() {
									ui.Row().Style(checkBox).Checked(on).Children(func() {
										ui.Show(on, func() {
											ui.Icon(iconCheck).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.AccentText))
										})
									})
									fileStatusBadge(f.Status)
									ui.Text(f.Path).Style(
										s.FontSize(fontSizeSM), s.SingleLine(true), s.Grow(1), s.MinWidth(0),
									).Tooltip(f.Path)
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
				})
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
		dialogBounds(panel, 560, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("标签已达上限")
		dialogHeader(iconHome, "标签已达上限",
			fmt.Sprintf("最多同时打开 %d 个仓库标签。请选择一个要替换的标签，它会被关闭，然后打开下面这个仓库。", maxRepoTabs))
		// 待打开路径在弹窗打开前就已写入，这里只做一次读取；
		// 用 Peek 避免在绑定外订阅信号（mygo 会对此告警）。
		if p := a.replacePendingPath.Peek(); strings.TrimSpace(p) != "" {
			ui.Column().Style(
				s.Width(s.Fill), s.Gap(spaceXS), s.Padding(10, 12), s.Radius(radiusLG),
				s.BorderWidth(1), s.BorderColor(colHairline), s.Background(colSidebar),
			).Children(func() {
				ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.MinWidth(0)).
					Children(func() {
						ui.Text("待打开").Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.NoShrink(true))
						ui.Text(filepath.Base(p)).Style(s.FontSize(fontSizeSM), s.FontWeight(s.Medium),
							s.SingleLine(true), s.Grow(1), s.MinWidth(0)).Tooltip(p)
					})
				ui.Text(p).Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.SingleLine(true), s.MaxLines(1)).
					Tooltip(p)
			})
		}
		ui.Column().Style(
			s.Width(s.Fill), s.Gap(0), s.Radius(radiusLG), s.BorderWidth(1),
			s.BorderColor(colHairline), s.Background(s.Palette.Surface),
		).Children(func() {
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Height(34),
				s.Padding(0, 12), s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colHairline),
				s.Background(colSidebar), s.NoShrink(true),
			).Children(func() {
				ui.Icon(iconHome).Style(s.Width(14), s.Height(14), s.TextColor(colMuted))
				ui.Text("已打开的标签").Style(
					s.FontSize(fontSizeXS), s.FontWeight(s.Semibold), s.TextColor(colSecondary),
				)
				ui.Row().Style(countBadge).Children(func() {
					ui.Text(func() string { return fmt.Sprint(len(a.tabs.Get())) })
				})
				ui.Spacer()
				ui.Text("选择要替换的标签").Style(s.FontSize(fontSizeXS), s.TextColor(colMuted))
			})
			ui.Column().Style(s.Direction(s.Vertical), s.Gap(0), s.Width(s.Fill)).Children(func() {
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
								tonePill("当前", toneAccent)
							})
						})
					row.OnClick(func() { a.replaceTargetTab.Set(t.ID) })
					row.Tooltip(t.Path)
				})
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
		dialogBounds(panel, 560, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("调整标签顺序")

		// 标题区：图标徽章 + 标题/说明。
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD)).Children(func() {
			ui.Row().Style(
				s.Width(40), s.Height(40), s.Radius(radiusLG), s.Background(colAccentDim),
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			).Children(func() {
				ui.Icon(iconSort).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.Accent))
			})
			ui.Column().Style(s.Gap(spaceXS), s.MinWidth(0)).Children(func() {
				ui.Text("调整标签顺序").Style(dlgTitle)
				ui.Text("拖动标签卡片即可改变它们在顶部标签栏中的先后顺序。").
					Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(2))
			})
		})

		// 操作提示已放在标题说明里，不再额外显示第二条提示条。
		list := ui.List(a.tabs, func(t *Tab) string { return t.ID }, func(t *Tab, r ui.ListRow) {
			isCurrent := func() bool { return a.activeID.Get() == t.ID }
			ui.Row().Style(
				s.Width(26), s.Height(26), s.Radius(radiusSM), s.Align(s.Center), s.Justify(s.Center),
				s.NoShrink(true),
				s.Background(func() s.Color {
					if isCurrent() {
						return colAccentDim
					}
					return colHover
				}),
			).Children(func() {
				ui.Icon(iconSort).Style(s.Width(14), s.Height(14), s.TextColor(func() s.Color {
					if isCurrent() {
						return s.Palette.Accent
					}
					return colMuted
				}))
			})
			ui.Text(func() string { return strconv.Itoa(r.Index() + 1) }).
				Style(s.Width(18), s.FontSize(fontSizeXS), s.TextColor(colMuted))
			ui.Column().Style(s.Direction(s.Vertical), s.Gap(0), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(t.Name).Style(s.FontSize(fontSizeMD), s.FontWeight(s.Medium),
					s.SingleLine(true), s.MaxLines(1))
				ui.Text(t.Path).Style(s.FontSize(fontSizeXS), s.TextColor(colMuted),
					s.SingleLine(true), s.MaxLines(1))
			})
			ui.Show(isCurrent, func() {
				ui.Row().Style(
					s.Direction(s.Horizontal), s.Align(s.Center), s.Height(20), s.Padding(0, 8),
					s.Radius(radiusPill), s.Background(colAccentDim), s.TextColor(s.Palette.Accent),
					s.FontSize(fontSizeXS), s.FontWeight(s.Medium), s.NoShrink(true),
				).Children(func() {
					ui.Text("当前")
				})
			})
			r.Element().Tooltip(t.Path)
		}).RowLabel(func(t *Tab) string { return t.Name }).RowStyle(tabOrderRow).Style(
			s.Width(s.Fill),
			s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(colHairline), s.Radius(radiusLG),
			// 上下留白给拖拽占位线（连同圆点）让位，否则拖到末尾时线被列表底边裁掉一半。
			s.Padding(tabOrderInset, 6),
			s.Height(func() s.Length {
				n := len(a.tabs.Get())
				if n < 1 {
					n = 1
				}
				return s.Px(float32(n)*tabOrderRowHeight + 2*tabOrderInset + 4)
			}),
		)
		list.Reorder(func(rows []int, to int) {
			a.tabs.Set(ui.MoveItems(a.tabs.Get(), rows, to))
			a.persistTabs()
		})
		ui.Row().Style(dlgFooter).Children(func() {
			ui.Text(func() string { return fmt.Sprintf("共 %d 个标签", len(a.tabs.Get())) }).Style(smallText)
			ui.Spacer()
			dialogPrimaryButton("完成", func() { a.dialogTabOrder.Set(false) }, nil)
		})
	})
}

func (a *App) gitUserDialog() {
	ui.Dialog(a.dialogGitUser, func(panel ui.Element) {
		dialogBounds(panel, 580, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("Git 用户信息")
		save := func() { a.saveGitUser(a.gitUserName.Peek(), a.gitUserEmail.Peek()) }
		fieldLabel := s.Of(s.FontSize(fontSizeXS), s.FontWeight(s.Medium), s.TextColor(colSecondary))
		var emailInput ui.Element

		// 标题区：图标徽章 + 标题/说明。
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD)).Children(func() {
			ui.Row().Style(
				s.Width(40), s.Height(40), s.Radius(radiusLG), s.Background(colAccentDim),
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			).Children(func() {
				ui.Icon(iconUser).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.Accent))
			})
			ui.Column().Style(s.Gap(spaceXS), s.MinWidth(0)).Children(func() {
				ui.Text("全局 Git 用户").Style(dlgTitle)
				ui.Text("写入 git config --global user.name / user.email，用于提交作者信息。").
					Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(2))
			})
		})
		dialogSection(iconSettings, "身份信息", "保存后会同步写入 Git 全局配置，影响本机所有仓库的提交作者信息。", func() {
			ui.Column().Style(s.Gap(spaceXS), s.Width(s.Fill)).Children(func() {
				ui.Text("用户名").Style(fieldLabel)
				ui.TextInput(a.gitUserName).
					OnSubmit(func() { emailInput.Focus() }).
					Placeholder("例如 张三").
					Style(settingsInput, s.Width(s.Fill)).Focus()
			})
			ui.Column().Style(s.Gap(spaceXS), s.Width(s.Fill)).Children(func() {
				ui.Text("邮箱").Style(fieldLabel)
				emailInput = ui.TextInput(a.gitUserEmail).
					OnSubmit(save).
					Placeholder("例如 you@example.com").
					Style(settingsInput, s.Width(s.Fill))
			})
		})
		dialogSection(iconInfo, "作者预览", "提交记录中显示的作者格式如下。", func() {
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Width(s.Fill),
				s.Padding(8, 10), s.Radius(radiusMD), s.BorderWidth(1),
				s.BorderColor(colHairline), s.Background(s.Palette.Surface),
			).Children(func() {
				ui.Text(func() string {
					name := strings.TrimSpace(a.gitUserName.Get())
					email := strings.TrimSpace(a.gitUserEmail.Get())
					switch {
					case name == "" && email == "":
						return "填写用户名与邮箱后显示提交作者"
					case name == "":
						return email
					case email == "":
						return name
					default:
						return name + " <" + email + ">"
					}
				}).Style(
					s.FontSize(fontSizeSM),
					s.TextColor(func() s.Color {
						if strings.TrimSpace(a.gitUserName.Get()) == "" || strings.TrimSpace(a.gitUserEmail.Get()) == "" {
							return colMuted
						}
						return s.Palette.Text
					}),
					s.SingleLine(true), s.MaxLines(1), s.MinWidth(0), s.Grow(1),
				)
			})
		})
		dialogButtons(func() { a.dialogGitUser.Set(false) }, "保存", save, func() bool {
			return strings.TrimSpace(a.gitUserName.Get()) == "" || strings.TrimSpace(a.gitUserEmail.Get()) == ""
		})
	})
}

func (a *App) credentialDialog() {
	ui.Dialog(a.dialogCredential, func(panel ui.Element) {
		dialogBounds(panel, 580, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("Git 凭据")
		save := func() { a.storeCredential(a.credHost.Peek(), a.credUser.Peek(), a.credPass.Peek()) }
		fieldLabel := s.Of(s.FontSize(fontSizeXS), s.FontWeight(s.Medium), s.TextColor(colSecondary))
		var passInput ui.Element

		// 切换目标主机时清空已填写的账号与令牌，避免把 A 主机的凭据保存到 B 主机。
		ui.Watch(a.credHost.Get, func(host, prev string) {
			if prev == "" || host == prev {
				return
			}
			a.credUser.Set("")
			a.credPass.Set("")
		})

		// 标题区：图标徽章 + 标题/说明。
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD)).Children(func() {
			ui.Row().Style(
				s.Width(40), s.Height(40), s.Radius(radiusLG), s.Background(colAccentDim),
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			).Children(func() {
				ui.Icon(iconKey).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.Accent))
			})
			ui.Column().Style(s.Gap(spaceXS), s.MinWidth(0)).Children(func() {
				ui.Text("输入 Git 凭据").Style(dlgTitle)
				ui.Text("GitHub、Gitee 等平台已不再接受账号密码，请使用个人访问令牌（Token）。").
					Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(2))
			})
		})
		hosts := a.credHosts.Get()
		hostHint := "此凭据将用于该 HTTPS 主机的认证。"
		if len(hosts) > 1 {
			hostHint = fmt.Sprintf("当前仓库配置了 %d 个 HTTPS 主机，切换目标主机后可分别保存各自凭据。", len(hosts))
		}
		dialogSection(iconFetch, "目标主机", hostHint, func() {
			if len(hosts) > 1 {
				ui.Select(a.credHost, hosts).Label("选择目标主机").Style(
					s.Width(s.Fill), s.Height(34), s.Cursor(s.CursorPointer),
				)
				return
			}
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Width(s.Fill),
				s.Padding(8, 10), s.Radius(radiusMD), s.BorderWidth(1),
				s.BorderColor(colHairline), s.Background(s.Palette.Surface),
			).Children(func() {
				ui.Text(func() string {
					host := strings.TrimSpace(a.credHost.Get())
					if host == "" {
						return "未识别主机"
					}
					return host
				}).Style(
					s.Font("monospace"), s.FontSize(fontSizeSM), s.FontWeight(s.Medium),
					s.TextColor(func() s.Color {
						if strings.TrimSpace(a.credHost.Get()) == "" {
							return colMuted
						}
						return s.Palette.Text
					}),
					s.SingleLine(true), s.MaxLines(1), s.MinWidth(0), s.Grow(1),
				)
			})
		})
		dialogSection(iconUser, "账号与令牌", "保存后通过 git credential approve 写入系统凭据管理器，后续 fetch / pull / push 自动使用。", func() {
			ui.Column().Style(s.Gap(spaceXS), s.Width(s.Fill)).Children(func() {
				ui.Text("用户名").Style(fieldLabel)
				ui.TextInput(a.credUser).
					OnSubmit(func() { passInput.Focus() }).
					Placeholder("Git 用户名或账号").
					Style(settingsInput, s.Width(s.Fill)).Focus()
			})
			ui.Column().Style(s.Gap(spaceXS), s.Width(s.Fill)).Children(func() {
				ui.Text("密码 / Token").Style(fieldLabel)
				passInput = ui.TextInput(a.credPass).
					OnSubmit(save).
					Password(true).
					Placeholder("个人访问令牌（Token）").
					Style(settingsInput, s.Width(s.Fill))
			})
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceXS), s.Width(s.Fill),
			).Children(func() {
				ui.Icon(iconInfo).Style(s.Width(13), s.Height(13), s.TextColor(colMuted), s.NoShrink(true))
				ui.Text("凭据仅写入系统凭据管理器，不会保存到本应用配置中。").
					Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(2))
			})
		})
		// 与远程仓库设置一致：辅助操作放页脚左侧，取消/保存固定在弹窗最底部右侧。
		dialogButtonsLeading(func() {
			managerBtn := toneButton("打开系统凭据管理器", toneSoft, iconSettings)
			managerBtn.OnClick(func() { a.openCredentialManager() })
		}, func() { a.dialogCredential.Set(false) }, "保存并重试", save, func() bool {
			return strings.TrimSpace(a.credUser.Get()) == "" || a.credPass.Get() == ""
		})
	})
}

func (a *App) batchResultDialog() {
	ui.Dialog(a.dialogBatchResult, func(panel ui.Element) {
		dialogBounds(panel, 680, 560)
		panel.Style(s.Gap(spaceMD))
		panel.Label("批量同步结果")
		res := a.batchResults.Peek()
		if res != nil {
			failedRepos := res.Total - res.Healthy
			if failedRepos < 0 {
				failedRepos = 0
			}
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD)).Children(func() {
				ui.Row().Style(
					s.Width(40), s.Height(40), s.Radius(radiusLG), s.Align(s.Center), s.Justify(s.Center),
					s.Background(colWarnBg), s.NoShrink(true),
				).Children(func() {
					ui.Icon(iconAlert).Style(s.Width(20), s.Height(20), s.TextColor(colWarnText))
				})
				ui.Column().Style(s.Gap(spaceXS), s.MinWidth(0)).Children(func() {
					ui.Text("批量同步完成").Style(s.FontSize(fontSizeXL), s.FontWeight(s.Semibold))
					ui.Text(fmt.Sprintf("共处理 %d 个仓库，%d 个正常，%d 个需要关注", res.Total, res.Healthy, failedRepos)).
						Style(s.FontSize(fontSizeSM), s.TextColor(colSecondary), s.MaxLines(2))
				})
			})
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Width(s.Fill)).Children(func() {
				a.batchStatCard(iconFetch, "处理总数", res.Total, s.Palette.Accent, colAccentDim)
				a.batchStatCard(iconCheck, "状态正常", res.Healthy, colSuccessText, colSuccessBg)
				a.batchStatCard(iconAlert, "需要关注", failedRepos, colWarnText, colWarnBg)
			})
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Gap(spaceSM), s.Width(s.Fill), s.Padding(0, 2)).Children(func() {
					a.batchSection("刷新失败", res.RefreshFailed, false,
						"仓库无法读取，请检查目录是否存在或是否为 Git 仓库。", iconAlert, colDangerText, colDangerBg)
					a.batchSection("获取失败", res.FetchFailed, false,
						"本地状态已更新，但远程获取失败，可稍后重试获取。", iconFetch, colWarnText, colWarnBg)
					a.batchSection("自动同步失败", res.SyncFailed, false,
						"远程领先但未能自动快进，请打开仓库手动拉取或处理。", iconPull, colWarnText, colWarnBg)
					a.batchSection("状态不一致", res.Inconsistent, true,
						"存在待提交更改或与远程不一致，点击仓库可切换到对应标签页。", iconInfo, colInfoText, colInfoBg)
				})
			})
		} else {
			ui.Text("批量同步结果").Style(dlgTitle)
			ui.Column().Style(s.Grow(1), s.Width(s.Fill))
		}
		ui.Row().Style(dlgFooter).Children(func() {
			if res != nil && len(res.Inconsistent) > 0 {
				ui.Text("点击状态不一致的仓库行可切换到对应标签").Style(smallText)
				ui.Spacer()
			} else {
				ui.Spacer()
			}
			dialogPrimaryButton("完成", func() { a.closeBatchResult("") }, nil)
		})
	})
}

// batchStatCard 是批量结果顶部的汇总小卡片：左侧色块图标，右侧标签与数值。
func (a *App) batchStatCard(icon *ui.SVG, label string, value int, textColor, bgColor s.Color) {
	ui.Row().Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Grow(1), s.Padding(10, 12),
		s.Radius(radiusMD), s.BorderWidth(1), s.BorderColor(colHairline), s.Background(colSidebar),
	).Children(func() {
		ui.Row().Style(
			s.Width(28), s.Height(28), s.Radius(radiusSM), s.Align(s.Center), s.Justify(s.Center),
			s.Background(bgColor), s.NoShrink(true),
		).Children(func() {
			ui.Icon(icon).Style(s.Width(15), s.Height(15), s.TextColor(textColor))
		})
		ui.Column().Style(s.Gap(0), s.MinWidth(0)).Children(func() {
			ui.Text(label).Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.SingleLine(true), s.MaxLines(1))
			ui.Text(fmt.Sprint(value)).Style(s.FontSize(fontSizeXL), s.FontWeight(s.Semibold), s.TextColor(textColor))
		})
	})
}

func (a *App) batchSection(title string, list []batchFailure, clickable bool, hint string,
	icon *ui.SVG, textColor, bgColor s.Color) {
	if len(list) == 0 {
		return
	}
	ui.Column().Style(
		s.Direction(s.Vertical), s.Gap(spaceSM), s.Width(s.Fill), s.Padding(12),
		s.Radius(radiusLG), s.BorderWidth(1), s.BorderColor(colHairline), s.Background(colSidebar),
	).Children(func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM)).Children(func() {
			ui.Row().Style(
				s.Width(24), s.Height(24), s.Radius(radiusSM), s.Align(s.Center), s.Justify(s.Center),
				s.Background(bgColor), s.NoShrink(true),
			).Children(func() {
				ui.Icon(icon).Style(s.Width(13), s.Height(13), s.TextColor(textColor))
			})
			ui.Text(title).Style(s.FontSize(fontSizeMD), s.FontWeight(s.Semibold))
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Height(18), s.Padding(0, 7),
				s.Radius(radiusPill), s.Background(bgColor), s.BorderWidth(0.5),
				s.BorderColor(textColor.Alpha(0.28)),
				s.FontSize(fontSizeXS), s.FontWeight(s.Semibold), s.TextColor(textColor),
			).Children(func() {
				ui.Text(fmt.Sprint(len(list)))
			})
		})
		ui.Text(hint).Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(2))
		for _, item := range list {
			f := item
			row := ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Width(s.Fill),
				s.Padding(8, 10), s.Radius(radiusMD), s.BorderWidth(1), s.BorderColor(colHairline),
				s.Background(s.Palette.Surface),
			).Children(func() {
				ui.Box().Style(
					s.Width(6), s.Height(6), s.Radius(radiusPill), s.Background(textColor), s.NoShrink(true),
				)
				ui.Text(f.Repo).Style(
					s.Width(132), s.FontSize(fontSizeSM), s.FontWeight(s.Semibold), s.SingleLine(true), s.MaxLines(1),
				).Tooltip(f.Repo)
				ui.Text(cleanGitOutput(f.Message)).Style(
					s.FontSize(fontSizeXS), s.TextColor(colSecondary), s.Grow(1), s.MinWidth(0), s.MaxLines(4),
				)
				if clickable {
					ui.Icon(iconChevronRight).Style(s.Width(14), s.Height(14), s.TextColor(colMuted), s.NoShrink(true))
				}
			})
			if clickable {
				row.Style(s.Cursor(s.CursorPointer), s.Hover(s.Background(colRowHover), s.BorderColor(colAccentBorder)))
				row.OnClick(func() { a.closeBatchResult(f.Repo) })
				row.Tooltip("点击切换到 " + f.Repo)
			} else {
				row.Tooltip(cleanGitOutput(f.Message))
			}
		}
	})
}

func (a *App) largeFilesDialog() {
	ui.Dialog(a.dialogLargeFiles, func(panel ui.Element) {
		dialogBounds(panel, 560, 0)
		panel.Style(s.Gap(spaceMD))
		panel.Label("大文件提醒")
		dialogHeaderTone(iconAlert, "检测到大文件",
			"以下文件不小于 1 MB，提交后会让仓库变大，确定继续？", colWarnText, colWarnBg)
		files := a.largeFiles.Peek()
		ui.Column().Style(
			s.Width(s.Fill), s.Radius(radiusLG), s.BorderWidth(1), s.BorderColor(colHairline),
			s.Background(s.Palette.Surface),
		).Children(func() {
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Height(34),
				s.Padding(0, 12), s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colHairline),
				s.Background(colSidebar), s.NoShrink(true),
			).Children(func() {
				ui.Icon(iconAlert).Style(s.Width(14), s.Height(14), s.TextColor(colWarnText))
				ui.Text("大文件列表").Style(s.FontSize(fontSizeXS), s.FontWeight(s.Semibold), s.TextColor(colSecondary))
				ui.Row().Style(countBadge, s.Background(colWarnBg), s.TextColor(colWarnText)).Children(func() {
					ui.Text(fmt.Sprint(len(files)))
				})
				ui.Spacer()
				ui.Text("≥ 1 MB").Style(s.FontSize(fontSizeXS), s.TextColor(colMuted))
			})
			// 文件多时列表固定最大可见高度并可滚动，不再截断为“另有 N 个”。
			visible := len(files)
			if visible > largeFileVisibleRows {
				visible = largeFileVisibleRows
			}
			if visible < 1 {
				visible = 1
			}
			listHeight := float32(visible * largeFileRowHeight)
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(listHeight)).Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					for _, f := range files {
						ui.Row().Style(
							s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Height(largeFileRowHeight),
							s.Padding(0, 12), s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colHairline),
						).Children(func() {
							ui.Icon(iconDoc).Style(s.Width(14), s.Height(14), s.TextColor(colMuted), s.NoShrink(true))
							ui.Text(f.Path).Style(
								s.FontSize(fontSizeSM), s.SingleLine(true), s.Grow(1), s.MinWidth(0),
							).Tooltip(f.Path)
							fileSizeBadge(func() string { return formatSize(f.Size) })
						})
					}
				})
			})
		})
		dialogButtons(func() { a.dialogLargeFiles.Set(false); a.largeFileConfirm = nil }, "仍然继续", func() {
			fn := a.largeFileConfirm
			a.dialogLargeFiles.Set(false)
			a.largeFileConfirm = nil
			if fn != nil {
				fn()
			}
		}, nil)
	})
}

func (a *App) errorDialog() {
	ui.Dialog(a.dialogError, func(panel ui.Element) {
		dialogBounds(panel, 620, 480)
		panel.Style(s.Gap(spaceMD))
		panel.Label("操作失败")
		dialogHeaderTone(iconAlert, "操作失败",
			"执行 Git 操作时返回了错误信息，可复制后排查或反馈。", colDangerText, colDangerBg)
		ui.Column().Style(
			s.Grow(1), s.MinHeight(0), s.Width(s.Fill),
			s.Radius(radiusLG), s.BorderWidth(1), s.BorderColor(colHairline), s.Background(s.Palette.Surface),
		).Children(func() {
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Height(34),
				s.Padding(0, 12), s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colHairline),
				s.Background(colSidebar), s.NoShrink(true),
			).Children(func() {
				ui.Icon(iconAlert).Style(s.Width(14), s.Height(14), s.TextColor(colDangerText))
				ui.Text("错误详情").Style(s.FontSize(fontSizeXS), s.FontWeight(s.Semibold), s.TextColor(colSecondary))
				ui.Spacer()
				copyBtn := toneMiniButton("复制错误", toneSoft)
				copyBtn.Tooltip("复制全部错误信息")
				copyBtn.OnClick(func() { a.copyText(a.errorText.Peek()) })
			})
			ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(12, 14)).Children(func() {
				ui.Text(func() string { return cleanGitOutput(a.errorText.Get()) }).
					Style(s.Font("monospace"), s.FontSize(fontSizeSM))
			})
		})
		ui.Row().Style(dlgFooter).Children(func() {
			dialogPrimaryButton("关闭", func() { a.dialogError.Set(false) }, nil)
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

func batchProgressDone(p batchProgress) int {
	if p.Total <= 0 {
		return 0
	}
	done := p.Current + 1
	if done > p.Total {
		done = p.Total
	}
	return done
}

func (a *App) batchProgressOverlay() {
	ui.Overlay(func() {
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center), s.Background(colOverlay),
		).Hidden(func() bool { return !a.batchProg.Get().Active }).Modal().Children(func() {
			ui.Column().Style(
				s.Width(440), s.Padding(24), s.Gap(spaceLG), s.Radius(radiusXL),
				s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(colCardBorder),
				s.Shadow(shadowDialog),
			).Children(func() {
				ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD)).Children(func() {
					ui.Row().Style(
						s.Width(38), s.Height(38), s.Radius(radiusLG), s.Background(colAccentDim),
						s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
					).Children(func() {
						ui.Icon(iconFetch).Style(s.Width(19), s.Height(19), s.TextColor(s.Palette.Accent))
					})
					ui.Column().Style(s.Gap(spaceXS), s.MinWidth(0)).Children(func() {
						ui.Text("正在批量同步").Style(s.FontSize(fontSizeLG), s.FontWeight(s.Semibold))
						ui.Text("依次获取远程更新并同步所有已打开的仓库").
							Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(2))
					})
				})
				ui.Column().Style(s.Gap(spaceSM), s.Width(s.Fill)).Children(func() {
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center)).Children(func() {
						ui.Text("同步进度").Style(s.FontSize(fontSizeXS), s.TextColor(colMuted))
						ui.Spacer()
						ui.Text(func() string {
							p := a.batchProg.Get()
							done := batchProgressDone(p)
							percent := 0
							if p.Total > 0 {
								percent = int(float64(done) * 100 / float64(p.Total))
							}
							return fmt.Sprintf("%d / %d · %d%%", done, p.Total, percent)
						}).Style(s.FontSize(fontSizeXS), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
					})
					ui.Row().Style(
						s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Width(s.Fill),
						s.Padding(10, 12), s.Radius(radiusMD), s.BorderWidth(1),
						s.BorderColor(colHairline), s.Background(colSidebar),
					).Children(func() {
						ui.Row().Style(
							s.Width(28), s.Height(28), s.Radius(radiusSM), s.Align(s.Center), s.Justify(s.Center),
							s.Background(colAccentDim), s.NoShrink(true),
						).Children(func() {
							ui.Icon(iconFolder).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.Accent))
						})
						ui.Column().Style(s.Gap(0), s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Text("当前仓库").Style(s.FontSize(fontSizeXS), s.TextColor(colMuted))
							ui.Text(func() string {
								name := strings.TrimSpace(a.batchProg.Get().Name)
								if name == "" {
									return "准备中…"
								}
								return name
							}).Style(s.FontSize(fontSizeSM), s.FontWeight(s.Medium), s.SingleLine(true), s.MaxLines(1))
						})
						ui.Spinner().Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Accent))
					})
					ui.ProgressBar(func() float64 {
						p := a.batchProg.Get()
						if p.Total <= 0 {
							return 0
						}
						return float64(batchProgressDone(p)) / float64(p.Total)
					}).Style(
						s.Height(6), s.MinHeight(6), s.MinWidth(0), s.Width(s.Fill),
						s.Radius(radiusPill), s.Background(colBorderLight),
					)
					ui.Text("请保持应用运行，全部处理完成后会自动展示同步结果").
						Style(s.FontSize(fontSizeXS), s.TextColor(colMuted))
				})
			})
		})
	})
}

func (a *App) commitPushOverlay() {
	steps := []string{"提交", "推送", "刷新"}
	stepNow := func() int {
		step := a.commitPushStep.Get()
		if step < 0 {
			return 0
		}
		if step >= len(steps) {
			return len(steps) - 1
		}
		return step
	}
	progress := func() float64 {
		step := a.commitPushStep.Get()
		if step < 0 {
			return 0
		}
		if step >= len(steps) {
			return 1
		}
		return float64(step+1) / float64(len(steps))
	}
	ui.Overlay(func() {
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center), s.Background(colOverlay),
		).Hidden(func() bool { return !a.dialogCommitPush.Get() }).Modal().Children(func() {
			ui.Column().Style(
				s.Width(560), s.MaxWidth(s.Percent(94)), s.Padding(32), s.Gap(spaceXXL),
				s.Radius(radiusXL), s.Background(s.Palette.Surface),
				s.BorderWidth(1), s.BorderColor(colCardBorder), s.Shadow(shadowDialog),
			).Children(func() {
				// 标题区：大号图标徽章 + 标题说明 + 进行中状态胶囊。
				ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceLG), s.Width(s.Fill)).
					Children(func() {
						ui.Row().Style(
							s.Width(56), s.Height(56), s.Radius(radiusXL), s.Background(colAccentDim),
							s.BorderWidth(1), s.BorderColor(colAccentBorder),
							s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
						).Children(func() {
							ui.Icon(iconPush).Style(s.Width(28), s.Height(28), s.TextColor(s.Palette.Accent))
						})
						ui.Column().Style(s.Gap(spaceXS), s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Text("提交并推送").Style(
								s.FontSize(fontSizeBrand), s.FontWeight(s.Semibold), s.LetterSpacing(0.2),
							)
							ui.Text("正在依次提交、推送并刷新状态，请保持窗口开启。").
								Style(s.FontSize(fontSizeSM), s.TextColor(colSecondary), s.MaxLines(2))
						})
						ui.Row().Style(
							s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceXS),
							s.Height(26), s.Padding(0, 10), s.Radius(radiusPill),
							s.Background(colAccentDim), s.TextColor(s.Palette.Accent),
							s.FontSize(fontSizeXS), s.FontWeight(s.Medium), s.NoShrink(true),
						).Children(func() {
							ui.Box().Style(
								s.Width(6), s.Height(6), s.Radius(radiusPill), s.Background(s.Palette.Accent),
							)
							ui.Text("进行中")
						})
					})

				// 步骤卡片：大号圆形图标 + 步骤名，步与步之间用箭头衔接。
				ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
					for i, label := range steps {
						ui.Column().Style(
							s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Center),
							s.Gap(spaceSM), s.Grow(1), s.Height(78), s.Padding(0, 8),
							s.Radius(radiusLG), s.BorderWidth(1),
							s.BorderColor(func() s.Color {
								switch {
								case a.commitPushStep.Get() > i:
									return colAccentBorder
								case a.commitPushStep.Get() == i:
									return s.Palette.Accent
								}
								return colHairline
							}),
							s.Background(func() s.Color {
								switch {
								case a.commitPushStep.Get() > i:
									return colAccentDim
								case a.commitPushStep.Get() == i:
									return colAccentSel
								}
								return colSidebar
							}),
						).Children(func() {
							ui.Row().Style(
								s.Width(30), s.Height(30), s.Radius(radiusPill),
								s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
								s.BorderWidth(1),
								s.BorderColor(func() s.Color {
									if a.commitPushStep.Get() >= i {
										return s.Palette.Accent
									}
									return colBorderLight
								}),
								s.Background(func() s.Color {
									switch {
									case a.commitPushStep.Get() > i:
										return s.Palette.Accent
									case a.commitPushStep.Get() == i:
										return colAccentDim
									}
									return s.Transparent
								}),
							).Children(func() {
								ui.Show(func() bool { return a.commitPushStep.Get() > i }, func() {
									ui.Icon(iconCheck).Style(
										s.Width(15), s.Height(15), s.TextColor(s.Palette.AccentText),
									)
								}, func() {
									ui.Text(fmt.Sprint(i+1)).Style(
										s.FontSize(fontSizeSM), s.FontWeight(s.Semibold),
										s.TextColor(func() s.Color {
											if a.commitPushStep.Get() == i {
												return s.Palette.Accent
											}
											return colMuted
										}),
									)
								})
							})
							ui.Text(label).Style(
								s.FontSize(fontSizeMD), s.FontWeight(s.Medium),
								s.TextColor(func() s.Color {
									if a.commitPushStep.Get() >= i {
										return s.Palette.Accent
									}
									return colMuted
								}),
							)
						})
						if i < len(steps)-1 {
							ui.Icon(iconChevronRight).Style(
								s.Width(16), s.Height(16), s.Margin(0, 4),
								s.TextColor(func() s.Color {
									if a.commitPushStep.Get() > i {
										return s.Palette.Accent
									}
									return colBorderLight
								}),
								s.NoShrink(true),
							)
						}
					}
				})

				// 进度区：进度标题 + 百分比 + 粗进度条 + 当前操作卡片。
				ui.Column().Style(s.Gap(spaceMD), s.Width(s.Fill)).Children(func() {
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
						ui.Text("执行进度").Style(
							s.FontSize(fontSizeXS), s.FontWeight(s.Medium), s.TextColor(colSecondary),
						)
						ui.Spacer()
						ui.Text(func() string { return fmt.Sprintf("%d%%", int(progress()*100)) }).
							Style(s.FontSize(fontSizeSM), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
					})
					ui.ProgressBar(progress).Style(
						s.Height(8), s.MinHeight(8), s.MinWidth(0), s.Width(s.Fill),
						s.Radius(radiusPill), s.Background(colBorderLight),
					)
					ui.Row().Style(
						s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD), s.Width(s.Fill),
						s.Padding(12, 14), s.Radius(radiusLG), s.BorderWidth(1),
						s.BorderColor(colHairline), s.Background(colSidebar),
					).Children(func() {
						ui.Row().Style(
							s.Width(36), s.Height(36), s.Radius(radiusMD), s.Background(colAccentDim),
							s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
						).Children(func() {
							ui.Spinner().Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.Accent))
						})
						ui.Column().Style(s.Gap(0), s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Text("当前操作").Style(s.FontSize(fontSizeXS), s.TextColor(colMuted))
							ui.Text(func() string { return a.commitPushText.Get() }).Style(
								s.FontSize(fontSizeMD), s.FontWeight(s.Medium),
								s.SingleLine(true), s.MaxLines(1),
							)
						})
						ui.Text(func() string { return fmt.Sprintf("%d / %d", stepNow()+1, len(steps)) }).
							Style(
								s.FontSize(fontSizeMD), s.FontWeight(s.Semibold),
								s.TextColor(s.Palette.Accent), s.NoShrink(true),
							)
					})
				})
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
		dialogHeader(iconDownload, "发现新版本", "检测到新的 ZGit 版本，下载安装并校验完成后应用会自动重启。")
		ui.Row().Style(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD), s.Width(s.Fill),
			s.Padding(10, 12), s.Radius(radiusLG), s.BorderWidth(1), s.BorderColor(colHairline),
			s.Background(colSidebar),
		).Children(func() {
			ui.Row().Style(
				s.Width(28), s.Height(28), s.Radius(radiusSM), s.Background(colAccentDim),
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			).Children(func() {
				ui.Icon(iconDownload).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.Accent))
			})
			ui.Text(func() string {
				info := a.updatePending.Get()
				if info == nil {
					return ""
				}
				return "v" + Version + "  →  v" + info.Version
			}).Style(s.FontSize(fontSizeXL), s.FontWeight(s.Semibold))
			ui.Spacer()
			ui.Text(func() string {
				info := a.updatePending.Get()
				if info == nil {
					return ""
				}
				return "ZGit " + info.Version
			}).Style(smallText)
		})
		dialogSection(iconDoc, "更新日志", "是否立即下载并安装更新？安装完成后应用将自动重启。", func() {
			ui.ScrollView().Style(
				s.Width(s.Fill), s.MinHeight(160), s.MaxHeight(280),
				s.BorderWidth(1), s.BorderColor(colHairline), s.Radius(radiusMD),
				s.Background(s.Palette.Surface),
			).Children(func() {
				ui.Text(func() string {
					info := a.updatePending.Get()
					if info == nil || strings.TrimSpace(info.Notes) == "" {
						return "本次更新包含若干改进与修复，详情见 GitHub Releases。"
					}
					return strings.TrimSpace(info.Notes)
				}).Style(s.FontSize(fontSizeSM), s.Width(s.Fill), s.Padding(10, 12))
			})
		})
		dialogFooter(func() {
			skip := toneButton("跳过该版本", toneSoft, iconTabClose)
			skip.Tooltip("不再提示该版本")
			skip.OnClick(func() { a.skipUpdate() })
		}, "稍后", func() { a.dialogUpdate.Set(false) }, "立即更新", func() { a.installUpdate() }, nil)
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
				s.Width(440), s.Padding(24), s.Gap(spaceLG), s.Radius(radiusXL),
				s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(colCardBorder),
				s.Shadow(shadowDialog),
			).Children(func() {
				ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD)).Children(func() {
					ui.Row().Style(
						s.Width(38), s.Height(38), s.Radius(radiusLG), s.Background(colAccentDim),
						s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
					).Children(func() {
						ui.Icon(iconDownload).Style(s.Width(19), s.Height(19), s.TextColor(s.Palette.Accent))
					})
					ui.Column().Style(s.Gap(spaceXS), s.MinWidth(0)).Children(func() {
						ui.Text("正在下载更新").Style(s.FontSize(fontSizeLG), s.FontWeight(s.Semibold))
						ui.Text("下载并校验完成后会替换当前版本并自动重启。").
							Style(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.MaxLines(2))
					})
				})
				ui.Column().Style(s.Gap(spaceSM), s.Width(s.Fill)).Children(func() {
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center)).Children(func() {
						ui.Text("下载进度").Style(s.FontSize(fontSizeXS), s.TextColor(colMuted))
						ui.Spacer()
						ui.Text(func() string {
							p := a.updateProg.Get()
							if p.Total <= 0 {
								return "准备中"
							}
							percent := int(float64(p.Done) * 100 / float64(p.Total))
							return fmt.Sprintf("%d%%", percent)
						}).Style(s.FontSize(fontSizeXS), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
					})
					ui.ProgressBar(func() float64 {
						p := a.updateProg.Get()
						if p.Total <= 0 {
							return 0
						}
						return float64(p.Done) / float64(p.Total)
					}).Style(
						s.Height(6), s.MinHeight(6), s.MinWidth(0), s.Width(s.Fill),
						s.Radius(radiusPill), s.Background(colBorderLight),
					)
					ui.Row().Style(
						s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD), s.Width(s.Fill),
						s.Padding(10, 12), s.Radius(radiusMD), s.BorderWidth(1),
						s.BorderColor(colHairline), s.Background(colSidebar),
					).Children(func() {
						ui.Spinner().Style(
							s.Width(16), s.Height(16), s.TextColor(s.Palette.Accent), s.NoShrink(true),
						)
						ui.Text(func() string {
							p := a.updateProg.Get()
							if p.Total <= 0 {
								return "正在准备下载…"
							}
							return fmt.Sprintf("%s / %s", formatSize(p.Done), formatSize(p.Total))
						}).Style(
							s.Grow(1), s.MinWidth(0), s.FontSize(fontSizeSM), s.FontWeight(s.Medium),
							s.SingleLine(true), s.MaxLines(1),
						)
						ui.Text("更新包").Style(
							s.FontSize(fontSizeXS), s.FontWeight(s.Semibold),
							s.TextColor(s.Palette.Accent), s.NoShrink(true),
						)
					})
				})
			})
		})
	})
}
