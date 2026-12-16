package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 标签排序弹窗的行高与列表上下留白：末尾的拖拽占位线画在内容底边，
// 线两端的圆点还会再超出 5px，列表上下各留 8px 才不会贴着自身矩形被裁掉。
const (
	tabOrderRowHeight = 44
	tabOrderInset     = 8
	pushRowHeight     = 40
	// titleBarHeight 是自绘标题栏的高度，与 WindowOptions.TitleBarHeight 保持一致。
	titleBarHeight = 36
)

// 设计令牌：间距按 4/8/12/16/20/24、圆角按 4/6/8/10/12/99 收敛，
// 字号收敛到 11/12/13/14/16（另保留品牌标题与大号数字），
// 各视图优先引用这些常量，避免散落的魔法数字。
const (
	spaceXS  = 4
	spaceSM  = 8
	spaceMD  = 12
	spaceLG  = 16
	spaceXL  = 20
	spaceXXL = 24

	radiusXS   = 4
	radiusSM   = 6
	radiusMD   = 8
	radiusLG   = 10
	radiusXL   = 12
	radiusPill = 99

	fontSizeXS      = 11
	fontSizeSM      = 12
	fontSizeMD      = 13
	fontSizeLG      = 14
	fontSizeXL      = 16
	fontSizeBrand   = 21
	fontSizeDisplay = 24
)

// 设计变量与参考项目 frontend/src/styles/global.css 保持一致：
// 亮色 bg #f5f7fa、sidebar #fafbfc、border #e4e9f0/#eef1f6、accent #22b8a8；
// 暗色 bg #0f172a、surface #1e293b、accent #2dd4bf。
var (
	colSecondary   = s.LightDark(s.Hex("#64748b"), s.Hex("#94a3b8"))
	colMuted       = s.LightDark(s.Hex("#94a3b8"), s.Hex("#64748b"))
	colBorderLight = s.LightDark(s.Hex("#e8edf4"), s.Hex("#243147"))
	// 分隔线与卡片描边用低透明度中性色，比纯色边线更轻，层次也更干净。
	colHairline     = s.LightDark(s.RGBA(15, 23, 42, 0.06), s.RGBA(148, 163, 184, 0.10))
	colCardBorder   = s.LightDark(s.RGBA(15, 23, 42, 0.08), s.RGBA(148, 163, 184, 0.16))
	colFieldBorder  = s.LightDark(s.Hex("#dbe3ee"), s.RGBA(148, 163, 184, 0.26))
	colSidebar      = s.LightDark(s.Hex("#f8fafc"), s.Hex("#172033"))
	colTabInactive  = s.LightDark(s.Hex("#eef2f8"), s.RGBA(148, 163, 184, 0.14))
	colTabHover     = s.LightDark(s.Hex("#e2e9f4"), s.RGBA(148, 163, 184, 0.22))
	colTabBorderHi  = s.LightDark(s.RGBA(15, 23, 42, 0.14), s.RGBA(148, 163, 184, 0.28))
	colAccentBorder = s.LightDark(s.RGBA(34, 184, 168, 0.30), s.RGBA(45, 212, 191, 0.32))
	colHover        = s.LightDark(s.RGBA(15, 23, 42, 0.04), s.RGBA(148, 163, 184, 0.08))
	colAccentDim    = s.LightDark(s.RGBA(34, 184, 168, 0.09), s.RGBA(45, 212, 191, 0.11))
	colAccentSel    = s.LightDark(s.RGBA(34, 184, 168, 0.14), s.RGBA(45, 212, 191, 0.13))
	colRowHover     = s.LightDark(s.RGBA(34, 184, 168, 0.06), s.RGBA(45, 212, 191, 0.08))
	colLocalHead    = s.LightDark(s.Hex("#ecfdf5"), s.RGBA(45, 212, 191, 0.12))
	colWarnText     = s.LightDark(s.Hex("#b45309"), s.Hex("#fbbf24"))
	colWarnBg       = s.LightDark(s.RGBA(245, 158, 11, 0.12), s.RGBA(245, 158, 11, 0.12))
	colWarnBorder   = s.LightDark(s.RGBA(245, 158, 11, 0.28), s.RGBA(245, 158, 11, 0.30))
	colSuccessText  = s.LightDark(s.Hex("#047857"), s.Hex("#6ee7b7"))
	colSuccessBg    = s.LightDark(s.RGBA(16, 185, 129, 0.10), s.RGBA(16, 185, 129, 0.14))
	colInfoText     = s.LightDark(s.Hex("#1d4ed8"), s.Hex("#93c5fd"))
	colInfoBg       = s.LightDark(s.RGBA(59, 130, 246, 0.10), s.RGBA(59, 130, 246, 0.14))
	colDangerText   = s.LightDark(s.Hex("#b91c1c"), s.Hex("#fca5a5"))
	colDangerBg     = s.LightDark(s.RGBA(239, 68, 68, 0.10), s.RGBA(239, 68, 68, 0.12))
	white           = s.Hex("#ffffff")

	// 遮罩、提交引用与文件状态等语义色统一收拢在这里。
	colOverlay        = s.RGBA(0, 0, 0, 0.32)
	colOverlaySoft    = s.RGBA(0, 0, 0, 0.25)
	colWinClose       = s.Hex("#e81123")
	colWinClosePress  = s.Hex("#c50f1f")
	colRefRemote      = s.Hex("#3b82f6")
	colRefTag         = s.Hex("#f59e0b")
	colStatusModified = s.LightDark(s.Hex("#d97706"), s.Hex("#fbbf24"))
	colStatusAdded    = s.LightDark(s.Hex("#059669"), s.Hex("#4ade80"))
	colStatusDeleted  = s.LightDark(s.Hex("#dc2626"), s.Hex("#f87171"))
	colStatusRenamed  = s.LightDark(s.Hex("#2563eb"), s.Hex("#60a5fa"))

	// 主页最近仓库行的状态底色与描边。
	colMissingBg       = s.LightDark(s.RGBA(148, 163, 184, 0.05), s.RGBA(148, 163, 184, 0.08))
	colMissingBorder   = s.RGBA(148, 163, 184, 0.32)
	colMissingIconBg   = s.RGBA(148, 163, 184, 0.16)
	colDirtyOpenBg     = s.LightDark(s.RGBA(245, 158, 11, 0.04), s.RGBA(245, 158, 11, 0.06))
	colDirtyOpenBorder = s.RGBA(245, 158, 11, 0.30)
	colDirtyBorder     = s.RGBA(245, 158, 11, 0.26)
	colOpenBg          = s.LightDark(s.RGBA(34, 184, 168, 0.04), s.RGBA(45, 212, 191, 0.06))
)

// 卡片与浮层的柔和阴影，亮色浅灰、暗色近黑，统一在这里定义便于复用处一致。
// 以包级变量共享，分组件的样式按引用持有时不会反复分配。
var (
	shadowCard = []s.BoxShadow{{
		Y: 1, Blur: 2, Color: s.LightDark(s.RGBA(15, 23, 42, 0.05), s.RGBA(0, 0, 0, 0.30)),
	}}
	shadowRaised = []s.BoxShadow{
		{Y: 1, Blur: 2, Color: s.LightDark(s.RGBA(15, 23, 42, 0.06), s.RGBA(0, 0, 0, 0.38))},
		{Y: 6, Blur: 18, Color: s.LightDark(s.RGBA(15, 23, 42, 0.07), s.RGBA(0, 0, 0, 0.30))},
	}
	// shadowDialog 给弹窗和浮层更大的投影，让它们在窗口里真正“浮”起来。
	shadowDialog = []s.BoxShadow{
		{Y: 4, Blur: 14, Color: s.LightDark(s.RGBA(15, 23, 42, 0.08), s.RGBA(0, 0, 0, 0.45))},
		{Y: 24, Blur: 64, Color: s.LightDark(s.RGBA(15, 23, 42, 0.14), s.RGBA(0, 0, 0, 0.52))},
	}
)

// 按钮色调整体收敛为三种：中性（次要操作）、主色（关键操作）、危险（破坏性操作），
// 避免界面上同时出现过多高饱和色块。
type buttonTone struct {
	bg, bgHover, bgPressed s.Color
	border, borderHover    s.Color
	text, textHover        s.Color
}

var (
	toneSoft = buttonTone{
		bg:          s.LightDark(s.Hex("#f8fafc"), s.RGBA(51, 65, 85, 0.55)),
		bgHover:     s.LightDark(s.Hex("#f1f5f9"), s.RGBA(71, 85, 105, 0.72)),
		bgPressed:   s.LightDark(s.Hex("#e2e8f0"), s.RGBA(71, 85, 105, 0.88)),
		border:      s.LightDark(s.Hex("#e2e8f0"), s.RGBA(100, 116, 139, 0.40)),
		borderHover: s.LightDark(s.Hex("#cbd5e1"), s.RGBA(148, 163, 184, 0.45)),
		text:        s.LightDark(s.Hex("#475569"), s.Hex("#cbd5e1")),
		textHover:   s.LightDark(s.Hex("#334155"), s.Hex("#e2e8f0")),
	}
	toneAccent = buttonTone{
		bg:          colAccentDim,
		bgHover:     colAccentSel,
		bgPressed:   s.LightDark(s.RGBA(34, 184, 168, 0.20), s.RGBA(45, 212, 191, 0.18)),
		border:      colAccentBorder,
		borderHover: s.Palette.Accent,
		text:        s.Palette.Accent,
		textHover:   s.Palette.Accent,
	}
	toneFetch = buttonTone{
		bg:          s.LightDark(s.Hex("#ecfeff"), s.RGBA(34, 211, 238, 0.10)),
		bgHover:     s.LightDark(s.Hex("#cffafe"), s.RGBA(34, 211, 238, 0.16)),
		bgPressed:   s.LightDark(s.Hex("#a5f3fc"), s.RGBA(34, 211, 238, 0.22)),
		border:      s.LightDark(s.Hex("#a5f3fc"), s.RGBA(34, 211, 238, 0.22)),
		borderHover: s.LightDark(s.Hex("#67e8f9"), s.RGBA(34, 211, 238, 0.32)),
		text:        s.LightDark(s.Hex("#0891b2"), s.Hex("#67e8f9")),
		textHover:   s.LightDark(s.Hex("#0e7490"), s.Hex("#a5f3fc")),
	}
	tonePull = buttonTone{
		bg:          s.LightDark(s.Hex("#eef2ff"), s.RGBA(99, 102, 241, 0.12)),
		bgHover:     s.LightDark(s.Hex("#e0e7ff"), s.RGBA(99, 102, 241, 0.18)),
		bgPressed:   s.LightDark(s.Hex("#c7d2fe"), s.RGBA(99, 102, 241, 0.24)),
		border:      s.LightDark(s.Hex("#c7d2fe"), s.RGBA(99, 102, 241, 0.24)),
		borderHover: s.LightDark(s.Hex("#a5b4fc"), s.RGBA(129, 140, 248, 0.34)),
		text:        s.LightDark(s.Hex("#4f46e5"), s.Hex("#a5b4fc")),
		textHover:   s.LightDark(s.Hex("#4338ca"), s.Hex("#c7d2fe")),
	}
	toneDanger = buttonTone{
		bg:          s.LightDark(s.Hex("#fff1f2"), s.RGBA(244, 63, 94, 0.10)),
		bgHover:     s.LightDark(s.Hex("#ffe4e6"), s.RGBA(244, 63, 94, 0.16)),
		bgPressed:   s.LightDark(s.Hex("#fecdd3"), s.RGBA(244, 63, 94, 0.22)),
		border:      s.LightDark(s.Hex("#fecdd3"), s.RGBA(244, 63, 94, 0.24)),
		borderHover: s.LightDark(s.Hex("#fda4af"), s.RGBA(251, 113, 133, 0.34)),
		text:        s.LightDark(s.Hex("#e11d48"), s.Hex("#fda4af")),
		textHover:   s.LightDark(s.Hex("#be123c"), s.Hex("#fecdd3")),
	}
)

// 所有按钮共用同一字重与更轻的边线：字重统一为 Medium，边线 0.5px。
// mygo 把边线宽度下限钳到 1 设备像素，所以再淡化边线颜色，让它在 1× 屏上也显细。
var (
	btnFontWeight = s.FontWeight(s.Medium)
	btnBorder     = s.BorderWidth(0.5)
)

// btnBorderLine 返回淡化后的按钮边线颜色，视觉上更细、不抢内容。
func btnBorderLine(c s.Color) s.Attr { return s.BorderColor(c.Alpha(0.55)) }

// btnPlainBorder 是沿用 mygo 默认外观的普通按钮所用的淡化边线。
var btnPlainBorder = btnBorderLine(s.Palette.Border)

// plainButtonStyle 是沿用 mygo 默认外观的普通按钮样式，统一显示手型光标。
var plainButtonStyle = s.Of(btnFontWeight, btnBorder, btnPlainBorder, s.Cursor(s.CursorPointer))

// toneButtonStyle 是 toneButton 一类按钮的共用外观。
func toneButtonStyle(tone buttonTone) s.Attr {
	return s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Height(30), s.Padding(0, 11),
		s.Cursor(s.CursorPointer), s.Radius(radiusMD), btnBorder, btnBorderLine(tone.border),
		s.Background(tone.bg), s.TextColor(tone.text), s.FontSize(fontSizeSM), btnFontWeight,
		s.Hover(s.Background(tone.bgHover), s.BorderColor(tone.borderHover), s.TextColor(tone.textHover)),
		s.Pressed(s.Background(tone.bgPressed), s.BorderColor(tone.borderHover)),
	)
}

// toneButton 是参考项目 secondary + btn-tone-* 的等价实现。
func toneButton(label string, tone buttonTone, icon *ui.SVG) ui.Element {
	b := ui.Button("").Style(toneButtonStyle(tone))
	b.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(15), s.Height(15), s.TextColor(tone.text))
		}
		ui.Text(label)
	})
	return b
}

// toneButtonBusy 与 toneButton 外观一致，但 busy 时把图标换成辐条指示器，
// 让用户看到按钮正在处理。图标与指示器共用固定尺寸槽位，切换时按钮宽度不变。
func toneButtonBusy(label string, tone buttonTone, icon *ui.SVG, busy func() bool) ui.Element {
	b := ui.Button("").Style(toneButtonStyle(tone))
	b.Children(func() {
		if icon != nil {
			ui.Row().Style(s.Width(15), s.Height(15), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
				ui.Show(busy, func() {
					ui.Spinner().Style(s.Width(14), s.Height(14), s.TextColor(tone.text))
				})
				ui.Show(func() bool { return !busy() }, func() {
					ui.Icon(icon).Style(s.Width(15), s.Height(15), s.TextColor(tone.text))
				})
			})
		}
		ui.Text(label)
	})
	return b
}

// toneMiniButton 是文件行与分区标题里的 tiny 按钮。
func toneMiniButton(label string, tone buttonTone) ui.Element {
	return ui.Button(label).Style(
		s.Height(24), s.Padding(0, 9), s.Radius(radiusSM), s.Cursor(s.CursorPointer),
		btnBorder, btnBorderLine(tone.border), s.Background(tone.bg),
		s.TextColor(tone.text), s.FontSize(fontSizeXS), btnFontWeight,
		s.Hover(s.Background(tone.bgHover), s.BorderColor(tone.borderHover), s.TextColor(tone.textHover)),
		s.Pressed(s.Background(tone.bgPressed)),
	)
}

// tonePill 是圆角状态徽标。
func tonePill(label string, tone buttonTone) ui.Element {
	return ui.Row().Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Height(20), s.Padding(0, 8),
		s.Radius(radiusPill), s.Background(tone.bg), s.TextColor(tone.text), s.FontSize(fontSizeXS),
	).Children(func() {
		ui.Text(label)
	})
}

// toneGhostButton 是文件行里的轻量操作按钮：默认无边框，悬停时才显出色调，
// 避免每行右侧都挂一块高饱和按钮把列表压得拥挤。
func toneGhostButton(label string, tone buttonTone) ui.Element {
	return ui.Button(label).Style(
		s.Height(24), s.Padding(0, 9), s.Radius(radiusSM), s.Cursor(s.CursorPointer),
		btnBorder, s.BorderColor(s.Transparent), s.Background(s.Transparent),
		s.TextColor(colSecondary), s.FontSize(fontSizeXS), btnFontWeight,
		s.Hover(s.Background(tone.bg), btnBorderLine(tone.border), s.TextColor(tone.text)),
		s.Pressed(s.Background(tone.bgPressed)),
	)
}

var (
	appRoot = s.Of(
		s.Direction(s.Vertical), s.Width(s.Fill), s.Height(s.Fill),
		s.Background(s.Palette.Background), s.FontSize(fontSizeMD),
	)

	// 自绘标题栏：和标签栏、工具栏共用 Surface 底色，底部用细线与内容分区。
	titleBarStyle = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Height(titleBarHeight),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colHairline),
		s.NoShrink(true),
	)
	titleBrand = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM),
		s.Height(s.Fill), s.Padding(0, 12),
	)
	titleBrandText = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Baseline), s.Gap(spaceSM),
	)
	titleBrandMark = s.Of(
		s.Width(22), s.Height(22), s.Radius(radiusSM),
		s.Align(s.Center), s.Justify(s.Center),
		s.Background(colAccentDim), s.NoShrink(true),
	)
	titleVersion = s.Of(
		s.FontSize(fontSizeXS), s.TextColor(colMuted), s.FixedLineHeight(18),
	)
	winControls = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Height(s.Fill), s.NoShrink(true),
	)
	winBtn = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.Width(46), s.Height(titleBarHeight), s.Cursor(s.CursorPointer),
		s.Background(s.Transparent), s.TextColor(colSecondary),
		s.Hover(s.Background(colHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(colTabHover)),
	)
	winCloseBtn = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.Width(46), s.Height(titleBarHeight), s.Cursor(s.CursorPointer),
		s.Background(s.Transparent), s.TextColor(colSecondary),
		s.Hover(s.Background(colWinClose), s.TextColor(s.Palette.AccentText)),
		s.Pressed(s.Background(colWinClosePress), s.TextColor(s.Palette.AccentText)),
	)

	// 顶部标签栏是独立的一层浅色带，激活标签用浮起的白色卡片 + 主色描边强调；
	// 标签栏底部用一条细线与下方工具栏分区。
	tabBarStyle = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Height(48),
		s.Background(colSidebar),
		s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colHairline),
		s.NoShrink(true),
	)
	tabNav = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Grow(1), s.MinWidth(0),
		s.Padding(8, 10), s.Gap(spaceSM))
	tabChip = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Padding(0, 12), s.Height(32),
		s.MaxWidth(240), s.Radius(radiusMD), s.Cursor(s.CursorPointer),
		s.Background(colTabInactive), s.BorderWidth(1), s.BorderColor(colTabInactive),
		s.TextColor(colSecondary), s.FontSize(fontSizeMD), s.FontWeight(s.Medium),
		s.Hover(s.Background(colTabHover), s.BorderColor(colTabHover), s.TextColor(s.Palette.Text)),
		s.Checked(s.Background(s.Palette.Surface), s.BorderColor(colAccentBorder),
			s.TextColor(s.Palette.Accent), s.FontWeight(s.Semibold), s.Shadow(shadowCard)),
	)
	// homeTabChip 与 tabChip 一致，但选中时保持字重不变，仅改变底色、描边和文字颜色。
	homeTabChip = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Padding(0, 12), s.Height(32),
		s.MaxWidth(240), s.Radius(radiusMD), s.Cursor(s.CursorPointer),
		s.Background(colTabInactive), s.BorderWidth(1), s.BorderColor(colTabInactive),
		s.TextColor(colSecondary), s.FontSize(fontSizeMD), s.FontWeight(s.Medium),
		s.Hover(s.Background(colTabHover), s.BorderColor(colTabHover), s.TextColor(s.Palette.Text)),
		s.Checked(s.Background(s.Palette.Surface), s.BorderColor(colAccentBorder),
			s.TextColor(s.Palette.Accent), s.Shadow(shadowCard)),
	)
	tabAdd = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Width(32), s.Height(32),
		s.Radius(radiusMD), s.Cursor(s.CursorPointer),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(colBorderLight),
		s.TextColor(colMuted),
		s.Hover(s.Background(colAccentDim), s.BorderColor(colAccentBorder), s.TextColor(s.Palette.Accent)),
		s.Pressed(s.Background(colAccentSel)),
	)
	tabClose = s.Of(
		s.Width(20), s.Height(20), s.Radius(radiusXS), s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(colMuted), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.RGBA(239, 68, 68, 0.12)), s.TextColor(s.Palette.Danger)),
	)
	dirtyDot   = s.Of(s.Width(6), s.Height(6), s.Radius(radiusPill), s.Background(s.Palette.Warning))
	tabActions = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Padding(0, 14),
		s.BorderWidth(0, 0, 0, 0.5), s.BorderColor(colHairline), s.NoShrink(true),
	)
	// 标签栏右侧的“排序”“批量同步”按钮：排序中性、同步用主色强调。
	toolbarStyle = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Height(48), s.Padding(0, 16),
		s.Gap(spaceSM), s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colHairline), s.NoShrink(true),
	)
	// 工具栏最右侧的图标按钮由 toneIconBtn 按功能上色。
	toolbarDivider = s.Of(s.Width(0.5), s.Height(18), s.Margin(0, 6), s.Background(colHairline))

	workspaceRoot = s.Of(s.Direction(s.Vertical), s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
	workspaceBody = s.Of(s.Direction(s.Horizontal), s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
	contentPane   = s.Of(s.Direction(s.Vertical), s.Grow(1), s.MinWidth(0), s.MinHeight(0),
		s.AlignSelf(s.Stretch), s.Background(s.Palette.Surface))

	sideStyle = s.Of(
		s.Width(248), s.MinWidth(248), s.Height(s.Fill), s.Padding(12, 0, 8, 0),
		s.Gap(0), s.Background(colSidebar),
		s.BorderWidth(0, 0.5, 0, 0), s.BorderColor(colHairline), s.NoShrink(true),
	)
	sideSectionTitle = s.Of(s.Padding(14, 16, 8, 16), s.FontSize(fontSizeXS), s.FontWeight(s.Semibold),
		s.TextColor(colMuted), s.LetterSpacing(0.4))
	sideMenuRow = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Height(34), s.Padding(0, 8),
		s.Margin(2, 8), s.Radius(radiusMD), s.Cursor(s.CursorPointer), s.FontSize(fontSizeMD), s.TextColor(colSecondary),
		s.Hover(s.Background(colHover)),
		s.Checked(s.Background(colAccentDim), s.TextColor(s.Palette.Accent), s.FontWeight(s.Semibold)),
	)
	// 只留内边距：底部分隔线会和搜索框自身下边框叠成两条，显得四边粗细不一致。
	sideFilterBox = s.Of(s.Padding(6, 12, 10, 12))
	// filterInputBox 是侧栏的搜索框：Surface 底 + 描边 + 聚焦高亮，
	// 左侧放大镜、右侧快捷键徽章/清空按钮都收在这一条里。
	filterInputBox = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM),
		s.Height(32), s.Padding(0, 9), s.Radius(radiusMD),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(colFieldBorder),
		s.FocusWithin(s.BorderColor(colAccentBorder)),
	)
	filterHint = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Height(18), s.Padding(0, 6), s.Radius(radiusXS),
		s.Background(colHover), s.NoShrink(true),
	)
	sideRow = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Padding(4, 8),
		s.MinHeight(27), s.Radius(radiusSM), s.Cursor(s.CursorPointer), s.FontSize(fontSizeSM),
		s.Hover(s.Background(colHover)),
		s.Checked(s.Background(colAccentSel), s.TextColor(s.Palette.Accent), s.FontWeight(s.Semibold)),
	)
	mutedText = s.TextColor(colMuted)
	smallText = s.Of(s.FontSize(fontSizeXS), s.TextColor(colSecondary))

	panelStyle  = s.Of(s.Direction(s.Vertical), s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
	panelHeader = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.Padding(0, 12),
		s.MinHeight(34), s.Background(colSidebar),
		s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colHairline), s.NoShrink(true),
	)
	panelTitle = s.Of(s.FontWeight(s.Semibold), s.FontSize(fontSizeSM), s.TextColor(colSecondary))
	countBadge = s.Of(
		s.Height(18), s.Padding(0, 7), s.Radius(radiusPill), s.FontSize(fontSizeXS), s.FontWeight(s.Semibold),
		s.Background(colAccentDim), s.TextColor(s.Palette.Accent),
	)
	fileRowStyle = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Height(30), s.Gap(spaceSM),
		s.Padding(0, 8), s.Margin(1, 4), s.Radius(radiusSM), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colHover)),
		s.Checked(s.Background(colAccentSel)),
	)
	filePathText = s.Of(s.SingleLine(true), s.FontSize(fontSizeSM))
	// fileNameRow 让文件名占满剩余宽度，大小标签紧跟在文件名后面。
	fileNameRow = s.Of(s.Grow(1), s.MinWidth(0), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM))
	// fileSizeTag 是文件名后的大小标签，与标黄的文件名同一套警示色。
	// 与提交人胶囊一样用 Row 承载文字：Text 固定高度时文字从顶部排，
	// 行设 Align(Center) 才能垂直居中；NoShrink 让长路径时标签不被压缩。
	fileSizeTag = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Height(18),
		s.Padding(0, 7), s.Radius(radiusPill), s.FontSize(fontSizeXS), s.FontWeight(s.Semibold),
		s.Background(colWarnBg), s.TextColor(colWarnText), s.NoShrink(true),
	)
	fileStatusBox = s.Of(
		s.Width(18), s.Height(18), s.Radius(radiusXS),
		s.Align(s.Center), s.Justify(s.Center), s.FontSize(fontSizeXS), s.FontWeight(s.Bold),
	)
	checkBox = s.Of(
		s.Width(14), s.Height(14), s.Radius(radiusXS), s.BorderWidth(1),
		s.BorderColor(colTabBorderHi), s.Background(s.Palette.Surface),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Checked(s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent)),
	)

	commitPanelStyle = s.Of(
		s.Direction(s.Vertical), s.Gap(0), s.Padding(0, 14), s.Height(168), s.NoShrink(true),
		s.Background(colSidebar),
	)
	commitHeader = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM),
		s.Padding(11, 0, 9, 0), s.NoShrink(true))
	commitFooter = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD),
		s.Padding(11, 0, 11, 0), s.NoShrink(true))

	historyHeader = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Height(34), s.Padding(0, 12),
		s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colHairline),
		s.Background(colSidebar), s.NoShrink(true),
	)
	historyRowStyle = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Height(32), s.Padding(0, 12),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(colRowHover)),
		s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colHairline),
		s.Checked(s.Background(colAccentSel)),
	)
	historyColTitle = s.Of(s.FontSize(fontSizeXS), s.FontWeight(s.Semibold), s.TextColor(colMuted),
		s.LetterSpacing(0.3))
	historyEmptyBox = s.Of(s.Grow(1), s.MinHeight(160), s.Width(s.Fill),
		s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Center), s.Gap(spaceMD))
	refTagStyle = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.Height(20), s.Padding(0, 7), s.Radius(radiusSM), s.FontSize(fontSizeXS),
		s.SingleLine(true), s.MaxWidth(120), s.MaxLines(1), s.BorderWidth(1),
		// 用 Row 承载文字才能让文字在固定高度胶囊里真正垂直居中。
	)
	// 提交人胶囊用 Row 承载文字：Text 自身设了固定高度时文字从顶部排，
	// 不会垂直居中；行设 Align(Center) 后文字才能落在胶囊中线上。
	authorPill = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Height(21),
		s.Padding(0, 8), s.Radius(radiusPill), s.NoShrink(true),
	)
	dialogRow = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM))
	// 排序弹窗的一行标签：整行可拖动，所以挂上抓取光标；
	// RowStyle 会覆盖列表默认的行样式，悬浮底色要显式加上。
	tabOrderRow = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM),
		s.Height(tabOrderRowHeight), s.Padding(0, 8), s.Radius(radiusMD), s.Cursor(s.CursorGrab),
		s.Hover(s.Background(colRowHover)),
	)
	// 推送弹窗分支列表：固定行高以支持虚拟化，行间细线 + 悬停高亮。
	pushRowStyle = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM),
		s.Height(pushRowHeight), s.Padding(0, 10),
		s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colHairline),
		s.Hover(s.Background(colRowHover)),
	)
	pushRemoteInput = s.Of(
		s.Width(240), s.Height(28), s.FontSize(fontSizeSM), s.Radius(radiusSM),
		s.Padding(0, 8), s.BorderColor(colFieldBorder), s.Background(s.Palette.Surface),
		s.Focused(s.BorderColor(colAccentBorder)),
	)
	// 提交详情文件列表：固定行高虚拟化，和推送分支行同一套列表语言。
	commitFileRowStyle = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM),
		s.Height(30), s.Padding(0, 8), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colRowHover)),
	)
	formInput = s.Of(s.Width(s.Fill), s.Height(30), s.FontSize(fontSizeSM), s.Radius(radiusMD),
		s.BorderColor(colFieldBorder),
		s.Focused(s.BorderColor(colAccentBorder)),
	)
	// settingsInput 是设置类弹窗里的统一输入框：稍高的点击区域 + 浅色底。
	settingsInput = s.Of(
		s.Height(34), s.FontSize(fontSizeSM), s.Radius(radiusMD), s.Padding(0, 10),
		s.BorderColor(colFieldBorder), s.Background(s.Palette.Surface),
		s.Focused(s.BorderColor(colAccentBorder)),
	)
	// remoteCardStyle 是远程仓库设置里每一项的卡片：浅底 + 描边 + 圆角，
	// 把更新/状态头与并排名称/地址字段收进独立容器，和多行裸输入框的表格观感区分开。
	remoteCardStyle = s.Of(
		s.Direction(s.Vertical), s.Width(s.Fill), s.Gap(spaceMD), s.Padding(14),
		s.Radius(radiusLG), s.Background(colSidebar), s.BorderWidth(1), s.BorderColor(colHairline),
	)
	dlgFooter = s.Of(s.Direction(s.Horizontal), s.Gap(spaceMD), s.Justify(s.End), s.Width(s.Fill), s.Padding(4, 0, 0, 0))
	dlgTitle  = s.Of(s.FontSize(fontSizeXL), s.FontWeight(s.Semibold))

	// 欢迎页与参考项目 --sidebar-width / padding 一致。
	welcomeSide = s.Of(
		s.Width(248), s.MinWidth(248), s.Height(s.Fill), s.Padding(26, 20, 24, 20),
		s.Gap(0), s.Background(colSidebar), s.NoShrink(true),
		s.BorderWidth(0, 0.5, 0, 0), s.BorderColor(colHairline),
	)
	brandTitle = s.Of(s.FontSize(fontSizeBrand), s.FontWeight(s.Semibold), s.LetterSpacing(0.2))
	heroIcon   = s.Of(s.Width(54), s.Height(54), s.Radius(radiusXL), s.Background(colAccentDim),
		s.Align(s.Center), s.Justify(s.Center))
	welcomeMain = s.Of(s.Direction(s.Vertical), s.Grow(1), s.MinWidth(0), s.Height(s.Fill),
		s.Background(s.Palette.Surface))
	recentHeader = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceLG),
		s.Padding(14, 24), s.Height(50), s.NoShrink(true),
		s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(colHairline))
	recentRow = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceMD), s.Padding(12, 14),
		s.Radius(radiusLG), s.Cursor(s.CursorPointer),
		s.BorderWidth(1), s.BorderColor(colCardBorder), s.Background(s.Palette.Surface),
		s.Shadow(shadowCard),
		s.Hover(s.Background(colAccentSel), s.BorderColor(colAccentBorder)),
	)
	recentIconBox = s.Of(s.Width(34), s.Height(34), s.Radius(radiusMD), s.Background(colAccentDim),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))
	repoName  = s.Of(s.FontWeight(s.Medium), s.FontSize(fontSizeMD), s.SingleLine(true))
	repoPath  = s.Of(s.FontSize(fontSizeXS), s.TextColor(colMuted), s.SingleLine(true), s.MaxLines(1))
	statusTag = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.Height(18), s.Padding(0, 7), s.Radius(radiusPill), s.FontSize(fontSizeXS), s.MaxLines(1),
	)
)
