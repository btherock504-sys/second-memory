package main

import (
	"fmt"
	"math"
	"path"
	"sort"
	"strings"
	"unsafe"
)

const (
	idGraph        = 160
	idGraphOptions = 161
	idFolder       = 162
	idFollowLink   = 163
	idQuickSwitch  = 164
	idBack         = 165
	idForward      = 166
	idLinkPick     = 167
	idGraphOrphans = 170
	idGraphLabels  = 171
	idGroupFolder  = 172
	idGroupTag     = 173
	idGroupNone    = 174
	idGraphDepth1  = 175
	idGraphDepth2  = 176
	idGraphDepth3  = 177
	idGraphPause   = 178
	idGraphSmall   = 179
	idGraphNormal  = 180
	idGraphLarge   = 181
	idGraphFilter  = 211
)

var graphMode bool
var graphOpts = defaultGraphOptions()
var forceModel *forceGraph
var forceNames []string
var graphIDs []int
var graphGroups []string
var graphHover = -1
var graphPin = -1
var graphPressed = -1
var graphMoved bool
var graphPaused bool
var graphAutoFit = true
var graphCenter graphVector
var graphBaseScale = 1.0
var graphFilter, graphLegend, graphDetails uintptr
var graphTicks bool
var graphWidth, graphHeight int

func rebuildKnowledgeGraph() {
	previous := map[string]graphVector{}
	if forceModel != nil {
		for j, name := range forceNames {
			if j < len(forceModel.Positions) {
				previous[name] = forceModel.Positions[j]
			}
		}
	}
	forceModel = newForceGraph(ns, edges, previous)
	forceNames = make([]string, len(ns))
	for j, n := range ns {
		forceNames[j] = n.Title
	}
	// A small warm start avoids a crowded first frame. Remaining work is bounded
	// and timer-driven; the timer stops after convergence or when the graph hides.
	if len(ns) < 2000 {
		for j := 0; j < 12; j++ {
			forceModel.Step(-1)
		}
	}
	graphHover, graphPin, graphPressed = -1, -1, -1
	refreshGraphSelection()
	graphTimerState()
}
func refreshGraphSelection() {
	graphIDs = graphSelection(ns, edges, current, local, graphOpts)
	graphGroups = make([]string, len(ns))
	for j, n := range ns {
		graphGroups[j] = noteGroup(n, graphOpts.ColorBy)
	}
	graphAutoFit = true
	if graphLegend != 0 {
		u("InvalidateRect", graphLegend, 0, 1)
	}
	if graphMode {
		refreshLinks()
	}
	redraw()
}
func setGraphView() {
	homeMode = false
	graphMode = true
	historyMode = false
	fillList()
	refreshGraphSelection()
	layout()
	rememberPrefs()
	u("SetFocus", graph)
	for _, id := range []int{idHome, idEditor, idGraph} {
		u("InvalidateRect", controls[id], 0, 0)
	}
	stat("Graph · Click a note to open · Drag a node or the canvas · Scroll to zoom")
}
func fitGraph() {
	zoom, panX, panY = 1, 0, 0
	graphAutoFit = true
	redraw()
}
func graphTimerState() {
	visible := graph != 0 && u("IsWindowVisible", graph) != 0 && u("IsIconic", hwnd) == 0
	running := visible && !graphPaused && forceModel != nil && len(forceModel.Positions) > 1 && forceModel.Steps < 240
	if running && !graphTicks {
		u("SetTimer", graph, 8, 33, 0)
		graphTicks = true
	}
	if !running && graphTicks {
		u("KillTimer", graph, 8)
		graphTicks = false
	}
}
func graphPalette(index int) uintptr {
	darkColors := [][3]int{{157, 143, 231}, {103, 186, 224}, {103, 202, 166}, {233, 181, 99}, {231, 133, 157}, {133, 161, 234}, {204, 144, 222}, {180, 198, 121}}
	lightColors := [][3]int{{112, 79, 187}, {37, 116, 162}, {35, 130, 100}, {157, 106, 29}, {178, 67, 105}, {68, 101, 178}, {146, 70, 166}, {106, 123, 41}}
	palette := darkColors
	if !dark {
		palette = lightColors
	}
	v := palette[index%len(palette)]
	return rgb(v[0], v[1], v[2])
}
func graphGroupColor(group string) uintptr {
	return graphPalette(int(stableHash(strings.ToLower(group)) % 8))
}
func graphCanvasColor() uintptr {
	if dark {
		return rgb(29, 28, 42)
	}
	return rgb(250, 250, 253)
}
func blendColor(a, b uintptr, amount float64) uintptr {
	ch := func(v uintptr, shift uint) float64 { return float64((v >> shift) & 255) }
	return rgb(int(ch(a, 0)*amount+ch(b, 0)*(1-amount)), int(ch(a, 8)*amount+ch(b, 8)*(1-amount)), int(ch(a, 16)*amount+ch(b, 16)*(1-amount)))
}
func graphProject(ww, hh int) map[int]Point {
	out := map[int]Point{}
	if forceModel == nil {
		return out
	}
	if graphAutoFit {
		x1, y1, x2, y2 := graphBounds(forceModel.Positions, graphIDs)
		graphCenter = graphVector{(x1 + x2) / 2, (y1 + y2) / 2}
		availW, availH := math.Max(80, float64(ww-scale(110))), math.Max(80, float64(hh-scale(100)))
		graphBaseScale = math.Min(availW/math.Max(120, x2-x1), availH/math.Max(120, y2-y1))
		graphBaseScale = math.Min(float64(scale(2)), graphBaseScale)
	}
	for _, j := range graphIDs {
		v := forceModel.Positions[j]
		out[j] = Point{int32(float64(ww)/2 + (v.X-graphCenter.X)*graphBaseScale*zoom + panX), int32(float64(hh-scale(28))/2 + (v.Y-graphCenter.Y)*graphBaseScale*zoom + panY)}
	}
	return out
}
func graphDraw(h uintptr) {
	var ps Paint
	dc := u("BeginPaint", h, p(unsafe.Pointer(&ps)))
	defer u("EndPaint", h, p(unsafe.Pointer(&ps)))
	var r Rect
	u("GetClientRect", h, p(unsafe.Pointer(&r)))
	ww, hh := int(r.R), int(r.B)
	graphWidth, graphHeight = ww, hh
	if ww <= 0 || hh <= 0 {
		return
	}
	mem := g("CreateCompatibleDC", dc)
	bmp := g("CreateCompatibleBitmap", dc, i(ww), i(hh))
	if mem == 0 || bmp == 0 {
		if mem != 0 {
			g("DeleteDC", mem)
		}
		if bmp != 0 {
			g("DeleteObject", bmp)
		}
		return
	}
	oldBmp := g("SelectObject", mem, bmp)
	defer func() { g("SelectObject", mem, oldBmp); g("DeleteObject", bmp); g("DeleteDC", mem) }()
	canvas := graphCanvasColor()
	fill(mem, r, canvas)
	_, _, fg, accent := colors()
	g("SetBkMode", mem, 1)
	oldFont := g("SelectObject", mem, smallFont)
	defer g("SelectObject", mem, oldFont)
	pos := graphProject(ww, hh)
	graphPoints = make([]Point, len(ns))
	for j := range graphPoints {
		graphPoints[j] = Point{-100000, -100000}
	}
	for j, pt := range pos {
		graphPoints[j] = pt
	}
	highlighted := graphHover
	if highlighted < 0 {
		highlighted = current
	}
	neighbors := map[int]bool{highlighted: true}
	if forceModel != nil {
		for _, edge := range forceModel.Edges {
			if edge[0] == highlighted {
				neighbors[edge[1]] = true
			}
			if edge[1] == highlighted {
				neighbors[edge[0]] = true
			}
		}
	}
	edgeColor := blendColor(muted(), canvas, .27)
	normalPen := g("CreatePen", 0, 1, edgeColor)
	activePen := g("CreatePen", 0, uintptr(max(1, scale(1))), blendColor(accent, canvas, .65))
	oldPen := g("SelectObject", mem, normalPen)
	edgeCount := 0
	if forceModel != nil {
		for _, edge := range forceModel.Edges {
			a, ok := pos[edge[0]]
			b, ok2 := pos[edge[1]]
			if !ok || !ok2 {
				continue
			}
			edgeCount++
			if (a.X < 0 && b.X < 0) || (a.Y < 0 && b.Y < 0) || (a.X > r.R && b.X > r.R) || (a.Y > r.B && b.Y > r.B) {
				continue
			}
			pen := normalPen
			if edge[0] == highlighted || edge[1] == highlighted {
				pen = activePen
			}
			g("SelectObject", mem, pen)
			g("MoveToEx", mem, i(int(a.X)), i(int(a.Y)), 0)
			g("LineTo", mem, i(int(b.X)), i(int(b.Y)))
		}
	}
	g("SelectObject", mem, oldPen)
	g("DeleteObject", normalPen)
	g("DeleteObject", activePen)
	// Reuse GDI brushes across nodes instead of allocating one per edge or node.
	brushes := map[uintptr]uintptr{}
	brushFor := func(c uintptr) uintptr {
		if b := brushes[c]; b != 0 {
			return b
		}
		b := g("CreateSolidBrush", c)
		brushes[c] = b
		return b
	}
	op := g("SelectObject", mem, g("GetStockObject", 8))
	ob := g("SelectObject", mem, g("GetStockObject", 5)) // NULL_PEN / NULL_BRUSH
	for _, j := range graphIDs {
		pt := pos[j]
		if pt.X < -40 || pt.Y < -40 || pt.X > r.R+40 || pt.Y > r.B+40 {
			continue
		}
		degree := 0
		if forceModel != nil {
			degree = forceModel.Degree[j]
		}
		radius := int(graphRadius(degree, len(graphIDs), graphOpts.NodeSize) * float64(dpi) / 96 * math.Sqrt(zoom))
		radius = bound(radius, 2, 32)
		col := graphGroupColor(graphGroups[j])
		if graphOpts.ColorBy == "none" {
			col = muted()
		}
		if graphHover >= 0 && !neighbors[j] {
			col = blendColor(col, canvas, .3)
		}
		if j == highlighted {
			g("SelectObject", mem, brushFor(blendColor(col, canvas, .20)))
			ring := radius + scale(5)
			g("Ellipse", mem, i(int(pt.X)-ring), i(int(pt.Y)-ring), i(int(pt.X)+ring+1), i(int(pt.Y)+ring+1))
		}
		g("SelectObject", mem, brushFor(col))
		g("Ellipse", mem, i(int(pt.X)-radius), i(int(pt.Y)-radius), i(int(pt.X)+radius+1), i(int(pt.Y)+radius+1))
		showLabel := j == graphHover || j == current || (graphOpts.ShowLabels && (len(graphIDs) <= 55 || zoom >= 2.3))
		if showLabel {
			label := path.Base(ns[j].Title)
			half := scale(90)
			lr := Rect{pt.X - int32(half), pt.Y + int32(radius+scale(5)), pt.X + int32(half), pt.Y + int32(radius+scale(24))}
			tc := muted()
			if j == highlighted {
				tc = fg
			}
			drawLabel(mem, label, lr, tc, 0x1|0x20|0x8000)
		}
	}
	g("SelectObject", mem, op)
	g("SelectObject", mem, ob)
	for _, b := range brushes {
		g("DeleteObject", b)
	}
	if len(graphIDs) == 0 {
		message := "No notes match this graph filter."
		if len(ns) == 0 {
			message = "Your knowledge graph starts with a note.\nCreate two notes and connect them with [[Note title]]."
		} else if local && current < 0 {
			message = "Open a saved note to explore its nearby connections."
		}
		rr := Rect{int32(scale(24)), int32(hh/2 - scale(40)), int32(ww - scale(24)), int32(hh/2 + scale(60))}
		drawLabel(mem, message, rr, muted(), 0x1|0x10)
	}
	footer := Rect{0, int32(hh - scale(29)), int32(ww), int32(hh)}
	fill(mem, footer, canvas)
	label := fmt.Sprintf("%d notes  ·  %d links  ·  %d%%", len(graphIDs), edgeCount, int(zoom*100))
	if graphHover >= 0 && graphHover < len(ns) {
		label = ns[graphHover].Title + fmt.Sprintf("  ·  %d connections", forceModel.Degree[graphHover])
	}
	drawLabel(mem, label, Rect{int32(scale(12)), footer.T + int32(scale(3)), int32(ww - scale(12)), footer.B}, muted(), 0x20|0x8000)
	g("BitBlt", dc, 0, 0, i(ww), i(hh), mem, 0, 0, 0xCC0020)
}
func hitGraph(pt Point) int {
	best := -1
	dist := math.Inf(1)
	for _, j := range graphIDs {
		if j >= len(graphPoints) {
			continue
		}
		v := graphPoints[j]
		radius := scale(10)
		if forceModel != nil {
			radius = max(radius, int(graphRadius(forceModel.Degree[j], len(graphIDs), graphOpts.NodeSize)*float64(dpi)/96*math.Sqrt(zoom))+3)
		}
		dx, dy := float64(pt.X-v.X), float64(pt.Y-v.Y)
		d := dx*dx + dy*dy
		if d < float64(radius*radius) && d < dist {
			best, dist = j, d
		}
	}
	return best
}
func graphZoomAt(factor float64, pt Point) {
	before := zoom
	zoom = math.Max(.15, math.Min(9, zoom*factor))
	ratio := zoom / before
	panX = float64(pt.X) - float64(graphWidth)/2 - (float64(pt.X)-float64(graphWidth)/2-panX)*ratio
	cy := float64(graphHeight-scale(28)) / 2
	panY = float64(pt.Y) - cy - (float64(pt.Y)-cy-panY)*ratio
	graphAutoFit = false
	redraw()
}
func graphProc(h uintptr, m uint32, wv, lv uintptr) uintptr {
	switch m {
	case WM_PAINT:
		graphDraw(h)
		return 0
	case WM_ERASEBKGND:
		return 1
	case WM_SIZE:
		graphAutoFit = true
		u("InvalidateRect", h, 0, 1)
		return 0
	case 0x113:
		if wv == 8 && forceModel != nil {
			if u("IsWindowVisible", graph) == 0 || u("IsIconic", hwnd) != 0 {
				graphTimerState()
				return 0
			}
			energy := forceModel.Step(graphPin)
			if forceModel.Steps > 65 && energy < .003 {
				forceModel.Steps = 240
			}
			if forceModel.Steps >= 240 {
				graphAutoFit = false
			}
			graphTimerState()
			redraw()
		}
		return 0
	case WM_LBUTTONDOWN:
		u("SetFocus", h)
		dragStart = xy(lv)
		dragPX, dragPY = panX, panY
		graphPressed = hitGraph(dragStart)
		graphMoved = false
		dragging = true
		u("SetCapture", h)
		return 0
	case WM_MOUSEMOVE:
		pt := xy(lv)
		if dragging {
			dx, dy := pt.X-dragStart.X, pt.Y-dragStart.Y
			if math.Abs(float64(dx))+math.Abs(float64(dy)) > float64(scale(4)) {
				graphMoved = true
			}
			if graphMoved {
				graphAutoFit = false
				if graphPressed >= 0 && forceModel != nil {
					graphPin = graphPressed
					s := math.Max(.0001, graphBaseScale*zoom)
					forceModel.Positions[graphPin] = graphVector{(float64(pt.X)-float64(graphWidth)/2-panX)/s + graphCenter.X, (float64(pt.Y)-float64(graphHeight-scale(28))/2-panY)/s + graphCenter.Y}
					forceModel.Velocity[graphPin] = graphVector{}
				} else {
					panX = dragPX + float64(dx)
					panY = dragPY + float64(dy)
				}
				redraw()
			}
		} else {
			next := hitGraph(pt)
			if next != graphHover {
				graphHover = next
				trackMouseLeave(h)
				redraw()
			}
		}
		return 0
	case 0x2a3:
		graphHover = -1
		redraw()
		return 0
	case WM_LBUTTONUP:
		if dragging {
			// ReleaseCapture synchronously sends WM_CAPTURECHANGED. Snapshot
			// the click first; that callback clears the drag state.
			j, moved := graphPressed, graphMoved
			dragging = false
			graphPin, graphPressed = -1, -1
			u("ReleaseCapture")
			if !moved && j >= 0 {
				openNote(j)
			}
		}
		return 0
	case 0x215:
		dragging = false
		graphPin, graphPressed = -1, -1
		return 0 // lost capture
	case WM_MOUSEWHEEL:
		pt := xy(lv)
		u("ScreenToClient", h, p(unsafe.Pointer(&pt)))
		factor := 1.15
		if int16(wv>>16) < 0 {
			factor = 1 / 1.15
		}
		graphZoomAt(factor, pt)
		return 0
	case 0x205:
		showGraphMenu()
		return 0
	case 0x100:
		switch wv {
		case 37:
			panX += float64(scale(30))
		case 39:
			panX -= float64(scale(30))
		case 38:
			panY += float64(scale(30))
		case 40:
			panY -= float64(scale(30))
		case 187, 107:
			graphZoomAt(1.15, Point{int32(graphWidth / 2), int32(graphHeight / 2)})
			return 0
		case 189, 109:
			graphZoomAt(1/1.15, Point{int32(graphWidth / 2), int32(graphHeight / 2)})
			return 0
		case 48, 36:
			fitGraph()
			return 0
		case 32:
			handle(idGraphPause, 0)
			return 0
		case 13:
			if graphHover >= 0 {
				openNote(graphHover)
			} else if current >= 0 {
				openNote(current)
			}
			return 0
		default:
			return u("DefWindowProcW", h, uintptr(m), wv, lv)
		}
		graphAutoFit = false
		redraw()
		return 0
	}
	return u("DefWindowProcW", h, uintptr(m), wv, lv)
}
func showGraphMenu() {
	menu := u("CreatePopupMenu")
	appendSimpleMenu(menu, []simpleMenuItem{{idLocal, "Nearby connections only", local}, {idGraphOrphans, "Hide unlinked notes", graphOpts.HideOrphans}, {idGraphLabels, "Show note labels when space permits", graphOpts.ShowLabels}, {0, "", false}})
	appendSimpleSubmenu(menu, "Color groups", []simpleMenuItem{{idGroupFolder, "By top-level folder", graphOpts.ColorBy == "folder"}, {idGroupTag, "By first alphabetical tag", graphOpts.ColorBy == "tag"}, {idGroupNone, "Single color", graphOpts.ColorBy == "none"}})
	appendSimpleSubmenu(menu, "Nearby graph depth", []simpleMenuItem{{idGraphDepth1, "1 link away", graphOpts.Depth == 1}, {idGraphDepth2, "2 links away", graphOpts.Depth == 2}, {idGraphDepth3, "3 links away", graphOpts.Depth == 3}})
	appendSimpleSubmenu(menu, "Node size", []simpleMenuItem{{idGraphSmall, "Small", graphOpts.NodeSize == 75}, {idGraphNormal, "Normal", graphOpts.NodeSize == 100}, {idGraphLarge, "Large", graphOpts.NodeSize == 140}})
	appendSimpleMenu(menu, []simpleMenuItem{{0, "", false}, {idGraphPause, "Pause layout motion", graphPaused}, {idReset, "Fit graph in window", false}})
	trackSimpleMenu(menu, controls[idGraphOptions])
}
func handleGraphCommand(id, code int) bool {
	switch id {
	case idGraph:
		setGraphView()
		return true
	case idGraphFilter:
		if code == EN_CHANGE {
			graphOpts.Filter = text(graphFilter)
			refreshGraphSelection()
		}
		return true
	case idGraphOptions:
		showGraphMenu()
		return true
	case idGraphOrphans:
		graphOpts.HideOrphans = !graphOpts.HideOrphans
	case idGraphLabels:
		graphOpts.ShowLabels = !graphOpts.ShowLabels
	case idGroupFolder:
		graphOpts.ColorBy = "folder"
	case idGroupTag:
		graphOpts.ColorBy = "tag"
	case idGroupNone:
		graphOpts.ColorBy = "none"
	case idGraphDepth1, idGraphDepth2, idGraphDepth3:
		graphOpts.Depth = id - idGraphDepth1 + 1
	case idGraphSmall:
		graphOpts.NodeSize = 75
	case idGraphNormal:
		graphOpts.NodeSize = 100
	case idGraphLarge:
		graphOpts.NodeSize = 140
	case idGraphPause:
		graphPaused = !graphPaused
		graphTimerState()
		redraw()
		return true
	default:
		return false
	}
	refreshGraphSelection()
	rememberPrefs()
	return true
}
func graphLegendProc(h uintptr, m uint32, wv, lv uintptr) uintptr {
	if m == WM_ERASEBKGND {
		return 1
	}
	if m == WM_PAINT {
		var ps Paint
		dc := u("BeginPaint", h, p(unsafe.Pointer(&ps)))
		defer u("EndPaint", h, p(unsafe.Pointer(&ps)))
		var r Rect
		u("GetClientRect", h, p(unsafe.Pointer(&r)))
		_, panel, fg, _ := colors()
		fill(dc, r, panel)
		old := g("SelectObject", dc, smallFont)
		defer g("SelectObject", dc, old)
		drawText(dc, scale(4), scale(5), "COLOR GROUPS", muted())
		groups := map[string]int{}
		for _, j := range graphIDs {
			groups[graphGroups[j]]++
		}
		keys := make([]string, 0, len(groups))
		for k := range groups {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		y := 32
		limit := max(0, (int(r.B)/scale(1)-64)/25)
		if limit > 8 {
			limit = 8
		}
		for k, key := range keys {
			if k >= limit {
				drawText(dc, scale(5), scale(y), fmt.Sprintf("+ %d more groups", len(keys)-k), muted())
				break
			}
			c := graphGroupColor(key)
			if graphOpts.ColorBy == "none" {
				c = muted()
			}
			rounded(dc, Rect{int32(scale(5)), int32(scale(y + 5)), int32(scale(13)), int32(scale(y + 13))}, c, c, 4)
			rr := Rect{int32(scale(24)), int32(scale(y)), r.R - int32(scale(4)), int32(scale(y + 23))}
			drawLabel(dc, fmt.Sprintf("%s  ·  %d", key, groups[key]), rr, fg, 0x20|0x8000)
			y += 25
		}
		if len(keys) == 0 {
			drawText(dc, scale(5), scale(34), "No matching notes", muted())
		}
		return 0
	}
	return u("DefWindowProcW", h, uintptr(m), wv, lv)
}
