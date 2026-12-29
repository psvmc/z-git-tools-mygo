package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/z-git-tools/mygo/internal/models"
)

const (
	graphGridX   = float32(14)
	graphGridY   = float32(32)
	graphOffsetX = float32(12)
	graphOffsetY = float32(16)
	graphNullID  = -1
)

type graphPoint struct {
	X, Y float32
}

type graphLine struct {
	P1, P2      graphPoint
	LockedFirst bool
}

type graphBranch struct {
	colour int
	end    int
	lines  []graphLine
}

func (b *graphBranch) addLine(p1, p2 graphPoint, locked bool) {
	b.lines = append(b.lines, graphLine{P1: p1, P2: p2, LockedFirst: locked})
}

type graphConn struct {
	connectsTo *graphVertex
	onBranch   *graphBranch
}

type graphVertex struct {
	id          int
	x, nextX    int
	parents     []*graphVertex
	children    []*graphVertex
	nextParent  int
	onBranch    *graphBranch
	connections []*graphConn
}

func (v *graphVertex) addParent(p *graphVertex) { v.parents = append(v.parents, p) }
func (v *graphVertex) addChild(c *graphVertex)  { v.children = append(v.children, c) }
func (v *graphVertex) isMerge() bool            { return len(v.parents) > 1 }
func (v *graphVertex) isNotOnBranch() bool      { return v.onBranch == nil }
func (v *graphVertex) getPoint() graphPoint     { return graphPoint{X: float32(v.x), Y: float32(v.id)} }
func (v *graphVertex) getNextPoint() graphPoint {
	return graphPoint{X: float32(v.nextX), Y: float32(v.id)}
}
func (v *graphVertex) getNextParent() *graphVertex {
	if v.nextParent < len(v.parents) {
		return v.parents[v.nextParent]
	}
	return nil
}
func (v *graphVertex) registerParentProcessed() { v.nextParent++ }

func (v *graphVertex) addToBranch(b *graphBranch, x int) {
	if v.onBranch == nil {
		v.onBranch = b
		v.x = x
	}
}

func (v *graphVertex) getPointConnectingTo(target *graphVertex, b *graphBranch) (graphPoint, bool) {
	for i, c := range v.connections {
		if c != nil && c.connectsTo == target && c.onBranch == b {
			return graphPoint{X: float32(i), Y: float32(v.id)}, true
		}
	}
	return graphPoint{}, false
}

func (v *graphVertex) registerUnavailablePoint(x int, connectsTo *graphVertex, b *graphBranch) {
	if x == v.nextX {
		v.nextX = x + 1
		for len(v.connections) <= x {
			v.connections = append(v.connections, nil)
		}
		v.connections[x] = &graphConn{connectsTo: connectsTo, onBranch: b}
	}
}

func (v *graphVertex) colour() int {
	if v.onBranch != nil {
		return v.onBranch.colour
	}
	return 0
}

type graphEngine struct {
	vertices         []*graphVertex
	branches         []*graphBranch
	availableColours []int
}

func (g *graphEngine) availableColour(startAt int) int {
	for i, released := range g.availableColours {
		if startAt > released {
			return i
		}
	}
	g.availableColours = append(g.availableColours, 0)
	return len(g.availableColours) - 1
}

func (g *graphEngine) determinePath(startAt int) {
	i := startAt
	vertex := g.vertices[i]
	parent := vertex.getNextParent()
	last := vertex.getNextPoint()
	if !vertex.isNotOnBranch() {
		last = vertex.getPoint()
	}

	if parent != nil && parent.id != graphNullID && vertex.isMerge() &&
		!vertex.isNotOnBranch() && !parent.isNotOnBranch() {
		parentBranch := parent.onBranch
		found := false
		for i = startAt + 1; i < len(g.vertices); i++ {
			cur := g.vertices[i]
			curPoint, ok := cur.getPointConnectingTo(parent, parentBranch)
			if ok {
				found = true
			} else {
				curPoint = cur.getNextPoint()
			}
			locked := true
			if !found && cur != parent {
				locked = last.X < curPoint.X
			}
			parentBranch.addLine(last, curPoint, locked)
			cur.registerUnavailablePoint(int(curPoint.X), parent, parentBranch)
			last = curPoint
			if found {
				vertex.registerParentProcessed()
				break
			}
		}
		if !found {
			vertex.registerParentProcessed()
		}
		return
	}

	branch := &graphBranch{colour: g.availableColour(startAt)}
	vertex.addToBranch(branch, int(last.X))
	vertex.registerUnavailablePoint(int(last.X), vertex, branch)

	for i = startAt + 1; i < len(g.vertices); i++ {
		cur := g.vertices[i]
		var curPoint graphPoint
		if parent == cur && !parent.isNotOnBranch() {
			curPoint = cur.getPoint()
		} else {
			curPoint = cur.getNextPoint()
		}
		branch.addLine(last, curPoint, last.X < curPoint.X)
		cur.registerUnavailablePoint(int(curPoint.X), parent, branch)
		last = curPoint
		if parent == cur {
			vertex.registerParentProcessed()
			parentOnBranch := !parent.isNotOnBranch()
			parent.addToBranch(branch, int(curPoint.X))
			vertex = parent
			parent = vertex.getNextParent()
			if parent == nil || parentOnBranch {
				break
			}
		}
	}
	if i == len(g.vertices) && parent != nil && parent.id == graphNullID {
		vertex.registerParentProcessed()
	}
	branch.end = i
	g.branches = append(g.branches, branch)
	g.availableColours[branch.colour] = i
}

type graphDot struct {
	X, Y    float32
	Radius  float32
	Colour  int
	IsMerge bool
}

type graphSeg struct {
	X1, Y1, X2, Y2 float32
	Colour         int
}

type graphLayout struct {
	Width    float32
	Height   float32
	Segments [][]graphSeg
	// DotsByRow 把节点按行预先分组，行绘制时只遍历本行的点，避免每行都扫描全部节点。
	DotsByRow [][]graphDot
}

func buildGraph(commits []models.CommitInfo) *graphLayout {
	layout := &graphLayout{Width: graphGridX * 2, Height: 0}
	if len(commits) == 0 {
		return layout
	}
	vertices := make([]*graphVertex, len(commits))
	for i := range commits {
		vertices[i] = &graphVertex{id: i}
	}
	index := make(map[string]int, len(commits))
	for i, c := range commits {
		index[c.Hash] = i
	}
	nullVertex := &graphVertex{id: graphNullID}
	for i, c := range commits {
		for _, ph := range c.Parents {
			if pi, ok := index[ph]; ok {
				if pi > i {
					vertices[i].addParent(vertices[pi])
					vertices[pi].addChild(vertices[i])
				}
			} else {
				vertices[i].addParent(nullVertex)
			}
		}
	}
	engine := &graphEngine{vertices: vertices}
	i := 0
	guard := 0
	maxIter := len(vertices)*max(len(vertices), 1) + 1
	for i < len(vertices) && guard < maxIter {
		guard++
		if vertices[i].getNextParent() != nil || vertices[i].isNotOnBranch() {
			engine.determinePath(i)
		} else {
			i++
		}
	}

	layout.Height = float32(len(vertices)) * graphGridY
	layout.Segments = make([][]graphSeg, len(vertices))
	d := graphGridY * 0.38
	for _, b := range engine.branches {
		colour := b.colour % len(graphColors)
		for _, line := range b.lines {
			x1 := line.P1.X*graphGridX + graphOffsetX
			y1 := line.P1.Y*graphGridY + graphOffsetY
			x2 := line.P2.X*graphGridX + graphOffsetX
			y2 := line.P2.Y*graphGridY + graphOffsetY
			var pts []graphPoint
			switch {
			case x1 == x2:
				pts = []graphPoint{{x1, y1}, {x2, y2}}
			case line.LockedFirst:
				pts = []graphPoint{{x1, y1}, {x2, y2 - d}, {x2, y2}}
			default:
				pts = []graphPoint{{x1, y1}, {x1, y1 + d}, {x2, y2}}
			}
			for k := 0; k+1 < len(pts); k++ {
				addSegments(layout, pts[k], pts[k+1], colour)
			}
		}
	}
	maxX := 0
	for _, v := range vertices {
		if v.nextX > maxX {
			maxX = v.nextX
		}
	}
	width := graphOffsetX*2 + float32(max(0, maxX-1))*graphGridX
	if width < graphGridX*2 {
		width = graphGridX * 2
	}
	layout.Width = width
	layout.DotsByRow = make([][]graphDot, len(vertices))

	for _, v := range vertices {
		if v.isNotOnBranch() {
			continue
		}
		p := v.getPoint()
		r := float32(4)
		if v.isMerge() {
			r = 5
		}
		dot := graphDot{
			X: p.X*graphGridX + graphOffsetX, Y: p.Y*graphGridY + graphOffsetY,
			Radius: r, Colour: v.colour() % len(graphColors), IsMerge: v.isMerge(),
		}
		row := int(dot.Y / graphGridY)
		if row >= 0 && row < len(layout.DotsByRow) {
			layout.DotsByRow[row] = append(layout.DotsByRow[row], dot)
		}
	}
	return layout
}

// addSegments 把像素折线的一小段按行裁开，放进对应行，供每行自行绘制。
func addSegments(layout *graphLayout, a, b graphPoint, colour int) {
	minY, maxY := a.Y, b.Y
	if minY > maxY {
		minY, maxY = maxY, minY
	}
	first := int(minY / graphGridY)
	last := int((maxY - 0.001) / graphGridY)
	if last < first {
		last = first
	}
	for row := first; row <= last && row < len(layout.Segments); row++ {
		if row < 0 {
			continue
		}
		top := float32(row) * graphGridY
		bottom := top + graphGridY
		ca, cb, ok := clipSeg(a, b, top, bottom)
		if !ok {
			continue
		}
		layout.Segments[row] = append(layout.Segments[row], graphSeg{
			X1: ca.X, Y1: ca.Y - top, X2: cb.X, Y2: cb.Y - top, Colour: colour,
		})
	}
}

func clipSeg(a, b graphPoint, top, bottom float32) (graphPoint, graphPoint, bool) {
	dy := b.Y - a.Y
	if dy == 0 {
		if a.Y < top || a.Y > bottom {
			return a, b, false
		}
		return a, b, true
	}
	t0 := (top - a.Y) / dy
	t1 := (bottom - a.Y) / dy
	if t0 > t1 {
		t0, t1 = t1, t0
	}
	if t0 < 0 {
		t0 = 0
	}
	if t1 > 1 {
		t1 = 1
	}
	if t0 > t1 {
		return a, b, false
	}
	p := func(t float32) graphPoint {
		return graphPoint{X: a.X + (b.X-a.X)*t, Y: a.Y + dy*t}
	}
	return p(t0), p(t1), true
}

// drawGraphRow 在行上绘制连线。行元素在追加分页时不会重建，因此布局与
// 行号都在绘制时从共享的 graphRenderState 取，保证分页交界处的线段一致。
// 当前分支所在的节点画成空心圆，用于在图上标记当前分支位置。
func (a *App) drawGraphRow(el ui.Element, gr *graphRenderState, hash string, t *Tab, refs []string) {
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if gr == nil || gr.layout == nil {
			return
		}
		layout := gr.layout
		row, ok := gr.index[hash]
		if !ok || row < 0 || row >= len(layout.Segments) {
			return
		}
		if row < 0 || row >= len(layout.DotsByRow) {
			return
		}
		current := ""
		selected := false
		if t != nil {
			current = t.Repo.Peek().CurrentBranch
			selected = t.SelectedCommit.Peek() == hash
		}
		localHead := isCurrentBranchCommit(refs, current)
		for _, seg := range layout.Segments[row] {
			colour := graphColors[seg.Colour%len(graphColors)]
			strokeSegment(p, r.X+seg.X1, r.Y+seg.Y1, r.X+seg.X2, r.Y+seg.Y2, 2, colour)
		}
		for _, dot := range layout.DotsByRow[row] {
			cy := r.Y + dot.Y - float32(row)*graphGridY
			box := ui.Rect{X: r.X + dot.X - dot.Radius, Y: cy - dot.Radius,
				W: dot.Radius * 2, H: dot.Radius * 2}
			colour := graphColors[dot.Colour%len(graphColors)]
			if localHead {
				// 先用不透明底色盖住穿过圆心的连线，再叠行底色与主题色圆环。
				p.Fill(box, s.Palette.Surface, dot.Radius)
				if selected {
					p.Fill(box, colAccentSel, dot.Radius)
				} else {
					p.Fill(box, colLocalHead, dot.Radius)
				}
				p.Border(box, colour, 2, dot.Radius)
				continue
			}
			p.Fill(box, colour, dot.Radius)
			p.Border(box, white, 1.5, dot.Radius)
		}
	})
}

// strokeSegment 画一条任意方向的 2px 线：水平/垂直线用 Painter.Line 保证
// 像素对齐，斜线用 StrokePolyline 抗锯齿描边，避免出现阶梯状锯齿。
func strokeSegment(p *ui.Painter, x1, y1, x2, y2, w float32, c s.Color) {
	if x1 == x2 || y1 == y2 {
		p.Line(x1, y1, x2, y2, w, c)
		return
	}
	p.StrokePolyline([][2]float32{{x1, y1}, {x2, y2}}, w, c)
}
