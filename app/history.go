package main

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/z-git-tools/mygo/internal/models"
)

type refDisplay struct {
	primaryLabel string
	primaryRef   string
	others       []string
}

// historyScrollProbe 汇总滚动与分页状态，供 Watch 判断是否该自动续载。
type historyScrollProbe struct {
	Y, MaxY     float32
	Count       int
	More        bool
	Loading     bool
	LoadingMore bool
}

// historyLocateProbe 汇总定位请求与提交列表状态，供 Watch 完成滚动定位。
type historyLocateProbe struct {
	Hash        string
	Count       int
	More        bool
	Loading     bool
	LoadingMore bool
}

// graphRenderState 保存当前提交列表的连线布局，供所有行在绘制时共享。
// ui.For 追加分页时会保留旧行的元素，旧行若把布局快照闭包进 DrawOver，
// 就永远按「父提交尚未加载」的旧布局绘制，分页交界处连线因此错位。
// 所以行只记住自己的哈希，行号与线段在每次绘制时从这里取最新的。
type graphRenderState struct {
	layout *graphLayout
	index  map[string]int
}

func (g *graphRenderState) set(layout *graphLayout, list []models.CommitInfo) {
	g.layout = layout
	g.index = make(map[string]int, len(list))
	for i, c := range list {
		g.index[c.Hash] = i
	}
}

func isRemoteRef(ref string) bool {
	if strings.HasPrefix(ref, "remotes/") || strings.HasPrefix(ref, "refs/remotes/") {
		return true
	}
	if strings.HasPrefix(ref, "refs/heads/") || strings.HasPrefix(ref, "refs/tags/") {
		return false
	}
	label := formatRefLabel(ref)
	parts := strings.SplitN(label, "/", 2)
	return len(parts) == 2 && parts[0] != "" && parts[1] != ""
}

func isLocalRef(ref string) bool {
	if strings.HasPrefix(ref, "remotes/") || strings.HasPrefix(ref, "refs/remotes/") ||
		strings.HasPrefix(ref, "refs/tags/") || strings.HasPrefix(ref, "tag:") {
		return false
	}
	return !isRemoteRef(ref)
}

func isCurrentBranchRef(ref, current string) bool {
	if strings.TrimSpace(current) == "" {
		return false
	}
	label := formatRefLabel(ref)
	return label == current || strings.HasSuffix(label, "/"+current)
}

// isCurrentBranchCommit 判断本次提交是否位于当前本地分支的末端。
// 带斜杠的本地分支名与远程引用难以靠前缀区分，先按完整标签与当前分支名比对。
func isCurrentBranchCommit(refs []string, current string) bool {
	current = strings.TrimSpace(current)
	if current == "" {
		return false
	}
	for _, ref := range refs {
		if strings.HasPrefix(ref, "refs/tags/") || strings.HasPrefix(ref, "tag:") {
			continue
		}
		if formatRefLabel(ref) == current {
			return true
		}
	}
	return false
}

func getRefDisplay(refs []string, current string) refDisplay {
	seen := map[string]string{}
	var order []string
	for _, ref := range refs {
		label := formatRefLabel(ref)
		existing, ok := seen[label]
		if !ok {
			seen[label] = ref
			order = append(order, label)
			continue
		}
		if isLocalRef(ref) && !isLocalRef(existing) {
			seen[label] = ref
		}
	}
	type item struct{ label, ref string }
	items := make([]item, 0, len(order))
	for _, label := range order {
		items = append(items, item{label: label, ref: seen[label]})
	}
	priority := func(it item) int {
		if current != "" && isLocalRef(it.ref) && it.label == current {
			return 0
		}
		if current != "" && isCurrentBranchRef(it.ref, current) {
			return 1
		}
		if isLocalRef(it.ref) {
			return 2
		}
		return 3
	}
	for i := 1; i < len(items); i++ {
		for j := i; j > 0 && priority(items[j]) < priority(items[j-1]); j-- {
			items[j], items[j-1] = items[j-1], items[j]
		}
	}
	out := refDisplay{}
	if len(items) > 0 {
		out.primaryLabel = items[0].label
		out.primaryRef = items[0].ref
		for _, it := range items[1:] {
			out.others = append(out.others, it.label)
		}
	}
	return out
}

func refColour(ref, current string) s.Color {
	if isCurrentBranchRef(ref, current) {
		return s.Palette.Success
	}
	if isRemoteRef(ref) {
		return colRefRemote
	}
	return colRefTag
}

func commitMessageFirstLine(msg string) string {
	if i := strings.IndexAny(msg, "\r\n"); i >= 0 {
		return msg[:i]
	}
	return msg
}

func (a *App) historyView(t *Tab) {
	filtered := ui.NewMemoFunc(func() []models.CommitInfo {
		q := strings.ToLower(strings.TrimSpace(t.Filter.Get()))
		list := t.Commits.Get()
		if q == "" {
			return list
		}
		out := make([]models.CommitInfo, 0, len(list))
		for _, c := range list {
			if strings.Contains(strings.ToLower(c.Message), q) ||
				strings.Contains(strings.ToLower(c.Author), q) ||
				strings.Contains(strings.ToLower(c.ShortHash), q) ||
				strings.Contains(strings.ToLower(strings.Join(c.Refs, " ")), q) {
				out = append(out, c)
			}
		}
		return out
	}, nil)
	gr := &graphRenderState{}
	layout := ui.NewMemoFunc(func() *graphLayout {
		list := filtered.Get()
		l := buildGraph(list)
		gr.set(l, list)
		return l
	}, nil)
	graphWidth := ui.NewMemoFunc(func() float32 { return layout.Get().Width }, nil)
	rowEls := map[string]ui.Element{}

	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		ui.Row().Style(historyHeader).Children(func() {
			ui.DynamicOn(func() float32 { return graphWidth.Get() }, func(w float32) {
				ui.Text("描述").Style(historyColTitle, s.Grow(1), s.MinWidth(0), s.Padding(0, 12, 0, w+8))
			})
			ui.Text("日期").Style(historyColTitle, s.Width(130))
			ui.Text("提交人").Style(historyColTitle, s.Width(120))
		})
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).TrackScroll(t.HistoryScroll).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ui.Show(func() bool { return len(filtered.Get()) == 0 }, func() {
					ui.Column().Style(historyEmptyBox).Children(func() {
						ui.Row().Style(
							s.Width(48), s.Height(48), s.Radius(radiusXL), s.Background(colAccentDim),
							s.Align(s.Center), s.Justify(s.Center),
						).Children(func() {
							ui.Icon(iconHistory).Style(s.Width(22), s.Height(22), s.TextColor(s.Palette.Accent))
						})
						ui.Show(func() bool { return t.Loading.Get() }, func() {
							ui.Spinner()
							ui.Text("加载历史记录...").Style(s.FontSize(fontSizeMD), s.TextColor(colMuted))
						}, func() {
							ui.Text("暂无提交记录").Style(s.FontSize(fontSizeMD), s.TextColor(colMuted))
						})
					})
				})
				ui.For(filtered, func(c models.CommitInfo) string { return c.Hash }, func(c models.CommitInfo) {
					row := a.historyRow(t, c, gr, graphWidth)
					rowEls[c.Hash] = row
				})
			})
		})
		// 全部载完后只留一行结束提示，翻页完全交给滚动到底部自动触发。
		ui.Show(func() bool {
			return !t.LogMore.Get() && len(t.Commits.Get()) > commitPageSize && !t.Loading.Get()
		}, func() {
			ui.Row().Style(s.Direction(s.Horizontal), s.Justify(s.Center), s.Padding(10, 0, 4, 0)).Children(func() {
				ui.Text("已加载全部提交").Style(s.FontSize(fontSizeSM), s.TextColor(colMuted))
			})
		})
	})

	// 滚动到底部时自动追加下一页。
	scroll := t.HistoryScroll
	ui.Watch(func() historyScrollProbe {
		return historyScrollProbe{
			Y: scroll.Y(), MaxY: scroll.MaxY(), Count: len(t.Commits.Get()),
			More: t.LogMore.Get(), Loading: t.Loading.Get(), LoadingMore: t.LoadingMore.Get(),
		}
	}, func(v, _ historyScrollProbe) {
		if !v.More || v.Loading || v.LoadingMore || v.Count == 0 {
			return
		}
		if v.MaxY <= 0 || v.Y < v.MaxY-24 {
			return
		}
		a.reloadCommitsMore(t)
	})

	ui.Watch(func() historyLocateProbe {
		return historyLocateProbe{
			Hash: t.Locate.Get(), Count: len(t.Commits.Get()),
			More: t.LogMore.Get(), Loading: t.Loading.Get(), LoadingMore: t.LoadingMore.Get(),
		}
	}, func(v, _ historyLocateProbe) {
		if v.Hash == "" || v.Count == 0 || v.Loading {
			return
		}
		// 定位请求可能带的是短哈希（标签），换成完整哈希后再查行。
		hash := resolveCommitHash(t.Commits.Peek(), v.Hash)
		if hash == "" {
			hash = v.Hash
		}
		if el, ok := rowEls[hash]; ok {
			el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center})
			t.SelectedCommit.Set(hash)
			t.Locate.Set("")
			return
		}
		if !commitLoaded(t, v.Hash) {
			// 目标提交还在尚未加载的下一页：继续追加，加载完本 Watch 会重跑。
			if v.LoadingMore {
				return
			}
			if !v.More {
				t.SelectedCommit.Set("")
				t.Locate.Set("")
				a.toast("未在历史记录中找到对应位置")
				return
			}
			a.reloadCommitsMore(t)
			return
		}
		// 提交列表刚更新时行元素可能还没建好，下一帧再定位一次。
		if a.ctx == nil {
			return
		}
		req := v.Hash
		a.ctx.After(20*time.Millisecond, func() {
			if t.Locate.Peek() != req && t.Locate.Peek() != hash {
				return
			}
			full := resolveCommitHash(t.Commits.Peek(), req)
			if full == "" {
				return
			}
			el, ok := rowEls[full]
			if !ok {
				return
			}
			el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center})
			t.SelectedCommit.Set(full)
			t.Locate.Set("")
		})
	})
}

func (a *App) historyRow(t *Tab, c models.CommitInfo, gr *graphRenderState, graphWidth *ui.Memo[float32]) ui.Element {
	current := t.Repo.Peek().CurrentBranch
	refs := getRefDisplay(c.Refs, current)
	pal := ui.NewMemoFunc(func() [3]s.Color {
		return authorPalette(c.Author, c.Email, t.GitUser.Get())
	}, nil)
	row := ui.Row().Style(historyRowStyle,
		s.Padding(func() s.Edges { return s.Pad(0, 12, 0, graphWidth.Get()) }),
		s.Background(func() s.Color {
			if t.SelectedCommit.Get() == c.Hash {
				return colAccentSel
			}
			if isCurrentBranchCommit(c.Refs, t.Repo.Get().CurrentBranch) {
				return colLocalHead
			}
			return s.Transparent
		}),
	).Children(func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(spaceSM), s.MinWidth(0), s.Grow(1),
			s.Padding(0, 12, 0, 8)).Children(func() {
			if refs.primaryLabel != "" {
				c := refColour(refs.primaryRef, current)
				label := refs.primaryLabel
				if len(refs.others) > 0 {
					label += fmt.Sprintf(" +%d", len(refs.others))
				}
				ui.Row().Style(refTagStyle,
					s.Background(c.Alpha(0.14)), s.TextColor(c), s.BorderColor(c.Alpha(0.32))).
					Tooltip(strings.Join(append([]string{refs.primaryLabel}, refs.others...), "\n")).
					Children(func() {
						ui.Text(label).Style(s.SingleLine(true))
					})
			}
			ui.Text(commitMessageFirstLine(c.Message)).Style(s.FontSize(fontSizeMD), s.SingleLine(true), s.MaxLines(1))
		})
		ui.Text(shortDate(c.Date)).Style(s.Width(130), s.FontSize(fontSizeSM), s.TextColor(colSecondary))
		ui.Row().Style(s.Width(120), s.Direction(s.Horizontal), s.Align(s.Center)).Children(func() {
			ui.Row().Style(authorPill, s.Background(func() s.Color { return pal.Get()[0] })).Children(func() {
				ui.Text(c.Author).Style(
					s.FontSize(fontSizeXS), s.FontWeight(s.Medium), s.SingleLine(true),
					s.TextColor(func() s.Color { return pal.Get()[2] }),
				).Tooltip(c.Author + " <" + c.Email + ">")
			})
		})
	})
	row.AccessSelected(func() bool { return t.SelectedCommit.Get() == c.Hash })
	a.drawGraphRow(row, gr, c.Hash, t, c.Refs)
	// 当前分支或选中行变化时重绘节点，保证空心圆与行底色同步。
	dotState := ui.NewMemo(func() [2]bool {
		return [2]bool{
			isCurrentBranchCommit(c.Refs, t.Repo.Get().CurrentBranch),
			t.SelectedCommit.Get() == c.Hash,
		}
	})
	ui.Watch(dotState.Get, func(_, _ [2]bool) { row.Repaint() })
	row.OnClick(func() { t.SelectedCommit.Set(c.Hash) })
	row.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Clicks == 2 {
			a.openCommitDetail(t, c.Hash)
		}
	})
	row.Tooltip(c.Message + "\n" + c.ShortHash)
	row.ContextMenu(func(m *ui.Menu) {
		hash := c.Hash
		m.Item("查看提交详情").OnClick(func() { a.openCommitDetail(t, hash) })
		m.Item("复制提交哈希").OnClick(func() { a.copyPath(hash) })
		m.Item("检出此提交").OnClick(func() { a.checkoutCommit(t, hash) })
		m.Separator()
		m.Item("合并此提交到当前分支").OnClick(func() { a.mergeCommit(t, hash) })
		m.Separator()
		m.Item("在此提交创建分支…").OnClick(func() { a.openCreateBranch(t, hash) })
		m.Item("在此提交创建标签…").OnClick(func() { a.openCreateTag(t, hash) })
		m.Separator()
		m.Item("重置当前分支到此提交…").Danger().OnClick(func() { a.resetBranchTo(t, hash) })
	})
	return row
}
