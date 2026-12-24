package main

import (
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const (
	idNewCanvas    = 360
	idOpenCanvas   = 361
	idDatabase     = 362
	idOpenDatabase = 363
	vClose         = 900
	vSave          = 901
	vText          = 902
	vGroup         = 903
	vAddNote       = 904
	vConnect       = 905
	vDelete        = 906
	vFit           = 907
	vColor         = 908
	vApply         = 909
	vOpenNote      = 910
	vDisconnect    = 911
	vNoteList      = 912
	vContent       = 913
	vSearch        = 914
	vProperty      = 915
	vSort          = 916
	vDirection     = 917
	vTable         = 918
	vStatusEdit    = 919
	vRefresh       = 920
	vHint          = 921
	vDetail        = 922
	vHeader        = 923
	vLabel         = 924
	vBoard         = 925
	vHelp          = 926
)

var vw, board uintptr
var vf map[int]uintptr
var viewKind, viewRel, viewOpenPath string
var viewOriginal []byte
var viewBusy bool
var cv *canvasDoc
var cvDirty bool
var cvSelected, cvConnect, cvMode string
var cvScale float64
var cvX, cvY float64
var cvDrag string
var cvStart Point
var cvOrigX, cvOrigY int
var cvOrigPanX, cvOrigPanY float64
var cvDragChanged bool
var cvEdgeSelected string
var cvNotes []Note
var cvNotePreview map[string]string
var db dbView
var dbNotes []Note
var dbResults []dbRow
var dbChanged bool
var dbChangedPaths map[string]bool
var dbSelection int

func registerViewWindows() {
	register("SecondMemoryViewEditor", syscall.NewCallback(viewProc))
	register("SecondMemoryCanvasBoard", syscall.NewCallback(canvasProc))
	register("SecondMemoryDatabaseHeader", syscall.NewCallback(dbHeaderProc))
}
func viewMessage(s string, flags uintptr) uintptr {
	return u("MessageBoxW", vw, ptr(w(s)), ptr(w("Second Memory")), flags)
}
func viewError(e error) {
	if e != nil {
		viewMessage(e.Error(), 0x30)
	}
}
func viewHint(s string)               { setText(vf[vHint], s) }
func viewButton(id int, label string) { vf[id] = create("BUTTON", label, WS_TABSTOP|0xb, id, vw) }
func viewControl(id int, cls, label string, style uint32) uintptr {
	h := create(cls, label, style, id, vw)
	vf[id] = h
	return h
}
func viewPlace(id, x, y, ww, hh int) { move(vf[id], x, y, ww, hh) }
func viewSize() (int, int) {
	var r Rect
	u("GetClientRect", vw, p(unsafe.Pointer(&r)))
	return int(r.R) * 96 / dpi, int(r.B) * 96 / dpi
}
func viewLayout() {
	if vw == 0 || vf[vClose] == 0 {
		return
	}
	ww, hh := viewSize()
	if ww < 1 || hh < 1 {
		return
	}
	viewPlace(vClose, ww-92, 10, 80, 32)
	viewPlace(vSave, ww-192, 10, 92, 32)
	if viewKind == "canvas" {
		top := 54
		toolbarY := 10
		if ww < 820 {
			toolbarY = 48
			top = 92
		}
		x := 12
		for _, b := range []struct{ id, w int }{{vText, 94}, {vGroup, 76}, {vConnect, 85}, {vDisconnect, 100}, {vDelete, 74}, {vFit, 58}, {vColor, 68}} {
			viewPlace(b.id, x, toolbarY, b.w, 32)
			x += b.w + 5
		}
		side := min(270, max(190, ww/4))
		bw := ww - side - 34
		viewPlace(vBoard, 12, top, bw, hh-top-36)
		sx := bw + 24
		viewPlace(vDetail, sx, top, side, 25)
		contentH := max(55, (hh-top-190)/3)
		viewPlace(vContent, sx, top+30, side, contentH)
		y := top + 30 + contentH + 8
		viewPlace(vApply, sx, y, (side-6)/2, 32)
		viewPlace(vOpenNote, sx+(side+6)/2, y, (side-6)/2, 32)
		y += 44
		viewPlace(vLabel, sx, y, side, 24)
		y += 26
		viewPlace(vNoteList, sx, y, side, max(36, hh-y-80))
		viewPlace(vAddNote, sx, hh-66, side, 32)
		viewPlace(vHint, 12, hh-29, ww-24, 24)
	} else {
		viewPlace(vRefresh, 12, 10, 90, 32)
		viewPlace(vOpenNote, 110, 10, 108, 32)
		viewPlace(vSort, 228, 10, 148, 32)
		viewPlace(vDirection, 382, 10, 94, 32)
		viewPlace(vSearch, 12, 54, max(140, ww-270), 32)
		viewPlace(vLabel, ww-244, 55, 76, 28)
		viewPlace(vProperty, ww-162, 54, 150, 32)
		viewPlace(vHeader, 12, 96, ww-24, 30)
		viewPlace(vTable, 12, 126, ww-24, hh-228)
		viewPlace(vDetail, 12, hh-90, 150, 28)
		viewPlace(vStatusEdit, 164, hh-91, max(110, ww-316), 32)
		viewPlace(vApply, ww-144, hh-91, 132, 32)
		viewPlace(vHint, 12, hh-31, ww-24, 24)
	}
}
func setCanvasDirty() { cvDirty = true; setText(vf[vSave], "Save *"); u("InvalidateRect", board, 0, 0) }
func canvasStatus() {
	hint := "Drag cards or empty space · Wheel zoom · Select card to edit · Bottom-right handle resizes"
	if cvMode != "" {
		hint = "Select the destination card to " + cvMode + " · Esc cancels"
	}
	if cvEdgeSelected != "" {
		hint = "Connection selected · Delete removes the link"
	}
	viewHint(hint)
}
func cvSelect(id string) {
	cvSelected = id
	cvEdgeSelected = ""
	n := cv.node(id)
	viewBusy = true
	defer func() { viewBusy = false }()
	if n == nil {
		setText(vf[vDetail], "Select a card")
		setText(vf[vContent], "")
		u("EnableWindow", vf[vApply], 0)
		u("EnableWindow", vf[vOpenNote], 0)
	} else {
		kind := n.str("type")
		setText(vf[vDetail], strings.ToUpper(kind)+" CARD")
		value := ""
		editable := uintptr(1)
		open := uintptr(0)
		switch kind {
		case "text":
			value = n.str("text")
		case "group":
			value = n.str("label")
		case "link":
			value = n.str("url")
		case "file":
			value = n.str("file")
			editable = 0
			if strings.EqualFold(filepath.Ext(value), ".md") {
				open = 1
			}
		default:
			value = "Unsupported card type; preserved as-is"
			editable = 0
		}
		setText(vf[vContent], strings.ReplaceAll(norm(value), "\n", "\r\n"))
		u("EnableWindow", vf[vApply], editable)
		u("EnableWindow", vf[vOpenNote], open)
	}
	u("InvalidateRect", board, 0, 0)
	canvasStatus()
}
func cvApply() {
	n := cv.node(cvSelected)
	if n == nil {
		return
	}
	key := ""
	switch n.str("type") {
	case "text":
		key = "text"
	case "group":
		key = "label"
	case "link":
		key = "url"
	}
	if key == "" {
		return
	}
	s := norm(text(vf[vContent]))
	if len(s) > maxViewBytes/2 {
		viewError(fmt.Errorf("Card text is too large"))
		return
	}
	if norm(n.str(key)) != s {
		n.put(key, s)
		setCanvasDirty()
	}
	canvasStatus()
}
func cvPending() bool {
	n := cv.node(cvSelected)
	if n == nil {
		return false
	}
	key := ""
	switch n.str("type") {
	case "text":
		key = "text"
	case "group":
		key = "label"
	case "link":
		key = "url"
	}
	return key != "" && norm(n.str(key)) != norm(text(vf[vContent]))
}
func cvResolvePending() bool {
	if !cvPending() {
		return true
	}
	switch viewMessage("Apply your card text changes?", MB_YESNOCANCEL|0x20) {
	case IDYES:
		cvApply()
		return !cvPending()
	case IDNO:
		cvSelect(cvSelected)
		if !cvDirty {
			setText(vf[vSave], "Save")
		}
		return true
	}
	return false
}
func cvFit() {
	var r Rect
	u("GetClientRect", board, p(unsafe.Pointer(&r)))
	if r.R <= 0 || r.B <= 0 {
		return
	}
	if len(cv.Nodes) == 0 {
		cvScale = float64(scale(1))
		cvX = float64(r.R) / 2
		cvY = float64(r.B) / 2
		u("InvalidateRect", board, 0, 0)
		return
	}
	a, b, c, d := 1000000, 1000000, -1000000, -1000000
	for _, n := range cv.Nodes {
		a = min(a, n.num("x"))
		b = min(b, n.num("y"))
		c = max(c, n.num("x")+n.num("width"))
		d = max(d, n.num("y")+n.num("height"))
	}
	cvScale = math.Max(.025, math.Min(float64(dpi)/96, math.Min(float64(max(20, int(r.R)-scale(60)))/float64(max(1, c-a)), float64(max(20, int(r.B)-scale(60)))/float64(max(1, d-b)))))
	cvX = float64(r.R)/2 - float64(a+c)/2*cvScale
	cvY = float64(r.B)/2 - float64(b+d)/2*cvScale
	u("InvalidateRect", board, 0, 0)
}
func cvAdd(kind, value string) {
	if !cvResolvePending() {
		return
	}
	var r Rect
	u("GetClientRect", board, p(unsafe.Pointer(&r)))
	x := bound(int((float64(r.R)/2-cvX)/cvScale)-150, -999000, 999000)
	y := bound(int((float64(r.B)/2-cvY)/cvScale)-90, -999000, 999000)
	for tries := 0; tries < 30 && cv.hit(float64(x+150), float64(y+90)) != ""; tries++ {
		x = bound(x+42, -999000, 999000)
		y = bound(y+38, -999000, 999000)
	}
	id, e := cv.add(kind, value, x, y)
	if e != nil {
		viewError(e)
		return
	}
	cvMode = ""
	cvConnect = ""
	cvSelect(id)
	setCanvasDirty()
	cr := canvasRect(cv.node(id))
	if cr.L < 0 || cr.T < 0 || cr.R > r.R || cr.B > r.B {
		cvFit()
	}
	if kind != "file" {
		u("SetFocus", vf[vContent])
		send(vf[vContent], 0xb1, 0, ^uintptr(0))
	}
}
func cvSave() bool {
	if cvPending() {
		cvApply()
		if cvPending() {
			return false
		}
	}
	if !cvDirty {
		return true
	}
	b, e := cv.encode()
	if e == nil {
		e = saveView(root, viewRel, viewOriginal, b)
	}
	if e != nil {
		viewError(e)
		return false
	}
	viewOriginal = b
	cvDirty = false
	setText(vf[vSave], "Save")
	viewHint("Saved · " + viewRel)
	return true
}
func cvClose() bool {
	if !cvDirty && !cvPending() {
		return true
	}
	switch viewMessage("Save changes to this Canvas before closing?", MB_YESNOCANCEL|0x20) {
	case IDYES:
		return cvSave()
	case IDNO:
		return true
	}
	return false
}
func canvasRect(n canvasItem) Rect {
	return Rect{int32(cvX + float64(n.num("x"))*cvScale), int32(cvY + float64(n.num("y"))*cvScale), int32(cvX + float64(n.num("x")+n.num("width"))*cvScale), int32(cvY + float64(n.num("y")+n.num("height"))*cvScale)}
}
func cvCenter(r Rect) (float64, float64) { return float64(r.L+r.R) / 2, float64(r.T+r.B) / 2 }
func cvEdgePoints(e canvasItem, nodes map[string]Rect) (float64, float64, float64, float64) {
	a, b := nodes[e.str("fromNode")], nodes[e.str("toNode")]
	x, y := cvCenter(a)
	tx, ty := cvCenter(b)
	dx, dy := tx-x, ty-y
	boundary := func(r Rect, side string, cx, cy, dx, dy float64) (float64, float64) {
		switch side {
		case "top":
			return cx, float64(r.T)
		case "bottom":
			return cx, float64(r.B)
		case "left":
			return float64(r.L), cy
		case "right":
			return float64(r.R), cy
		}
		ratio := math.Min(float64(r.R-r.L)/2/math.Max(.001, math.Abs(dx)), float64(r.B-r.T)/2/math.Max(.001, math.Abs(dy)))
		return cx + dx*ratio, cy + dy*ratio
	}
	x, y = boundary(a, e.str("fromSide"), x, y, dx, dy)
	tx, ty = boundary(b, e.str("toSide"), tx, ty, -dx, -dy)
	return x, y, tx, ty
}
func cvRects() map[string]Rect {
	m := make(map[string]Rect, len(cv.Nodes))
	for _, n := range cv.Nodes {
		m[n.str("id")] = canvasRect(n)
	}
	return m
}
func cvEdgeHit(x, y float64) string {
	rects := cvRects()
	best := float64(scale(8))
	id := ""
	for _, e := range cv.Edges {
		a, b, c, d := cvEdgePoints(e, rects)
		dx, dy := c-a, d-b
		den := dx*dx + dy*dy
		if den < 1 {
			continue
		}
		t := math.Max(0, math.Min(1, ((x-a)*dx+(y-b)*dy)/den))
		dist := math.Hypot(x-a-t*dx, y-b-t*dy)
		if dist < best {
			best = dist
			id = e.str("id")
		}
	}
	return id
}
func cvLine(dc uintptr, x, y, tx, ty float64, c uintptr, width int, arrow bool) {
	pen := g("CreatePen", 0, i(width), c)
	old := g("SelectObject", dc, pen)
	g("MoveToEx", dc, i(int(x)), i(int(y)), 0)
	g("LineTo", dc, i(int(tx)), i(int(ty)))
	if arrow {
		a := math.Atan2(ty-y, tx-x)
		l := float64(scale(9))
		for _, v := range []float64{a - .55, a + .55} {
			g("MoveToEx", dc, i(int(tx)), i(int(ty)), 0)
			g("LineTo", dc, i(int(tx-l*math.Cos(v))), i(int(ty-l*math.Sin(v))))
		}
	}
	g("SelectObject", dc, old)
	g("DeleteObject", pen)
}
func cvColor(n canvasItem) uintptr {
	_, _, _, accent := colors()
	switch n.str("color") {
	case "1":
		return graphPalette(4)
	case "2":
		return graphPalette(3)
	case "3":
		return graphPalette(7)
	case "4":
		return graphPalette(2)
	case "5":
		return graphPalette(1)
	case "6":
		return graphPalette(0)
	}
	return accent
}
func cvDraw(h uintptr) {
	var ps Paint
	dc := u("BeginPaint", h, p(unsafe.Pointer(&ps)))
	defer u("EndPaint", h, p(unsafe.Pointer(&ps)))
	var r Rect
	u("GetClientRect", h, p(unsafe.Pointer(&r)))
	if r.R <= 0 || r.B <= 0 || cv == nil {
		return
	}
	mem := g("CreateCompatibleDC", dc)
	bmp := g("CreateCompatibleBitmap", dc, uintptr(r.R), uintptr(r.B))
	if mem == 0 || bmp == 0 {
		if mem != 0 {
			g("DeleteDC", mem)
		}
		if bmp != 0 {
			g("DeleteObject", bmp)
		}
		return
	}
	old := g("SelectObject", mem, bmp)
	defer func() {
		g("BitBlt", dc, 0, 0, uintptr(r.R), uintptr(r.B), mem, 0, 0, 0xcc0020)
		g("SelectObject", mem, old)
		g("DeleteObject", bmp)
		g("DeleteDC", mem)
	}()
	bg := graphCanvasColor()
	_, panel, fg, accent := colors()
	fill(mem, r, bg)
	step := math.Max(14, 32*cvScale)
	for x := math.Mod(cvX, step); x < float64(r.R); x += step {
		for y := math.Mod(cvY, step); y < float64(r.B); y += step {
			g("SetPixelV", mem, i(int(x)), i(int(y)), lineColor())
		}
	}
	rects := cvRects()
	oldFont := g("SelectObject", mem, font)
	defer g("SelectObject", mem, oldFont)
	drawNode := func(n canvasItem) {
		id := n.str("id")
		nr := rects[id]
		if nr.R < 0 || nr.B < 0 || nr.L > r.R || nr.T > r.B {
			return
		}
		selected := id == cvSelected || id == cvConnect
		border := lineColor()
		if n.str("color") != "" {
			border = cvColor(n)
		}
		if selected {
			border = accent
		}
		surface := panel
		if n.str("type") == "group" {
			surface = blendColor(panel, bg, .35)
		}
		rounded(mem, nr, surface, border, 8)
		if nr.R-nr.L < int32(scale(36)) || nr.B-nr.T < int32(scale(20)) {
			return
		}
		label, body := strings.ToUpper(n.str("type")), ""
		switch n.str("type") {
		case "file":
			label = "NOTE"
			body = n.str("file")
			if snippet := cvNotePreview[strings.ToLower(filepath.ToSlash(body))]; snippet != "" {
				body += "\n\n" + snippet
			}
		case "text":
			body = n.str("text")
		case "group":
			label = n.str("label")
		case "link":
			body = n.str("url")
		default:
			body = "Preserved card"
		}
		head := nr
		head.L += int32(scale(9))
		head.R -= int32(scale(9))
		head.T += int32(scale(5))
		head.B = min32(head.B, head.T+int32(scale(22)))
		drawLabel(mem, label, head, cvColor(n), 0x20|0x4|0x8000)
		bodyRect := nr
		bodyRect.L += int32(scale(9))
		bodyRect.R -= int32(scale(9))
		bodyRect.T += int32(scale(32))
		bodyRect.B -= int32(scale(8))
		if bodyRect.B > bodyRect.T && bodyRect.R > bodyRect.L {
			if len(body) > 1600 {
				body = string([]rune(body)[:min(500, len([]rune(body)))]) + "…"
			}
			drawLabel(mem, body, bodyRect, fg, 0x10|0x8000)
		}
		if selected {
			frame(mem, nr, accent)
			sz := int32(scale(10))
			fill(mem, Rect{nr.R - sz, nr.B - sz, nr.R, nr.B}, accent)
		}
	}
	for _, n := range cv.Nodes {
		if n.str("type") == "group" {
			drawNode(n)
		}
	}
	for _, e := range cv.Edges {
		x, y, tx, ty := cvEdgePoints(e, rects)
		c := muted()
		width := 1
		if e.str("id") == cvEdgeSelected || e.str("fromNode") == cvSelected || e.str("toNode") == cvSelected {
			c = accent
			width = 2
		}
		cvLine(mem, x, y, tx, ty, c, width, e.str("toEnd") != "none")
		if e.str("fromEnd") == "arrow" {
			cvLine(mem, tx, ty, x, y, c, width, true)
		}
		if e.str("label") != "" {
			mx, my := int32((x+tx)/2), int32((y+ty)/2)
			drawLabel(mem, e.str("label"), Rect{mx - 80, my - 12, mx + 80, my + 12}, fg, 0x1|0x4|0x20|0x8000)
		}
	}
	for _, n := range cv.Nodes {
		if n.str("type") != "group" {
			drawNode(n)
		}
	}
	if len(cv.Nodes) == 0 {
		drawLabel(mem, "Your Canvas is empty. Add a text card, group or saved note.", r, muted(), 0x1|0x4|0x20|0x8000)
	}
}
func min32(a, b int32) int32 {
	if a < b {
		return a
	}
	return b
}
func mousePoint(v uintptr) Point {
	return Point{int32(int16(v & 0xffff)), int32(int16((v >> 16) & 0xffff))}
}
func canvasProc(h uintptr, m uint32, wv, lv uintptr) uintptr {
	switch m {
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		cvDraw(h)
		return 0
	case WM_LBUTTONDOWN:
		if cv == nil {
			return 0
		}
		pt := mousePoint(lv)
		u("SetFocus", h)
		id := cv.hit((float64(pt.X)-cvX)/cvScale, (float64(pt.Y)-cvY)/cvScale) // groups sit behind cards
		for j := len(cv.Nodes) - 1; j >= 0; j-- {
			n := cv.Nodes[j]
			if n.str("type") == "group" {
				continue
			}
			r := canvasRect(n)
			if pt.X >= r.L && pt.X <= r.R && pt.Y >= r.T && pt.Y <= r.B {
				id = n.str("id")
				break
			}
		}
		if cvMode != "" {
			if id != "" && id != cvConnect {
				if cvMode == "connect" {
					if e := cv.connect(cvConnect, id); e != nil {
						viewError(e)
					} else {
						setCanvasDirty()
					}
				} else {
					found := false
					for _, e := range cv.Edges {
						if e.str("fromNode") == cvConnect && e.str("toNode") == id || e.str("fromNode") == id && e.str("toNode") == cvConnect {
							cv.removeEdge(e.str("id"))
							setCanvasDirty()
							found = true
							break
						}
					}
					if !found {
						viewHint("No connection between these cards")
					}
				}
				cvMode = ""
				cvConnect = ""
				cvSelect(id)
			}
			return 0
		}
		if !cvResolvePending() {
			return 0
		}
		cvSelect(id)
		cvStart = pt
		cvDragChanged = false
		if id == "" {
			edge := cvEdgeHit(float64(pt.X), float64(pt.Y))
			if edge != "" {
				cvEdgeSelected = edge
				canvasStatus()
				u("InvalidateRect", h, 0, 0)
				return 0
			}
			cvDrag = "pan"
			cvOrigPanX, cvOrigPanY = cvX, cvY
		} else {
			n := cv.node(id)
			r := canvasRect(n)
			if pt.X >= r.R-int32(scale(12)) && pt.Y >= r.B-int32(scale(12)) {
				cvDrag = "resize"
				cvOrigX, cvOrigY = n.num("width"), n.num("height")
			} else {
				cvDrag = "move"
				cvOrigX, cvOrigY = n.num("x"), n.num("y")
			}
		}
		u("SetCapture", h)
		return 0
	case WM_MOUSEMOVE:
		if cvDrag != "" {
			pt := mousePoint(lv)
			dx, dy := float64(pt.X-cvStart.X), float64(pt.Y-cvStart.Y)
			if cvDrag == "pan" {
				cvX = cvOrigPanX + dx
				cvY = cvOrigPanY + dy
			} else if n := cv.node(cvSelected); n != nil {
				if math.Abs(dx)+math.Abs(dy) > 2 || cvDragChanged {
					cvDragChanged = true
					if cvDrag == "move" {
						n.put("x", bound(cvOrigX+int(dx/cvScale), -1000000, 1000000))
						n.put("y", bound(cvOrigY+int(dy/cvScale), -1000000, 1000000))
					} else {
						n.put("width", bound(cvOrigX+int(dx/cvScale), 100, 100000))
						n.put("height", bound(cvOrigY+int(dy/cvScale), 70, 100000))
					}
					setCanvasDirty()
				}
			}
			u("InvalidateRect", h, 0, 0)
		}
		return 0
	case WM_LBUTTONUP, 0x215:
		if cvDrag != "" {
			cvDrag = ""
			if m == WM_LBUTTONUP {
				u("ReleaseCapture")
			}
		}
		return 0
	case WM_MOUSEWHEEL:
		pt := mousePoint(lv)
		u("ScreenToClient", h, p(unsafe.Pointer(&pt)))
		delta := int16(wv >> 16)
		old := cvScale
		cvScale = math.Max(.025, math.Min(5, cvScale*math.Pow(1.15, float64(delta)/120)))
		cvX = float64(pt.X) - (float64(pt.X)-cvX)*cvScale/old
		cvY = float64(pt.Y) - (float64(pt.Y)-cvY)*cvScale/old
		u("InvalidateRect", h, 0, 0)
		return 0
	}
	return u("DefWindowProcW", h, uintptr(m), wv, lv)
}

func dbSelected() int {
	k := int(send(vf[vTable], LB_GETCURSEL, 0, 0))
	if k < 0 || k >= len(dbResults) {
		return -1
	}
	return dbResults[k].Index
}
func dbPick() {
	j := dbSelected()
	dbSelection = j
	val := ""
	enabled := uintptr(0)
	if j >= 0 {
		val = noteProperty(dbNotes[j].Text, "status")
		enabled = 1
	}
	viewBusy = true
	setText(vf[vStatusEdit], val)
	viewBusy = false
	u("EnableWindow", vf[vApply], enabled)
	u("EnableWindow", vf[vOpenNote], enabled)
}
func dbRefreshRows() {
	if viewBusy {
		return
	}
	viewBusy = true
	db.Query = text(vf[vSearch])
	prop := strings.TrimSpace(text(vf[vProperty]))
	if validProperty(prop) {
		db.Property = prop
	}
	previous := dbSelection
	dbResults = databaseRows(dbNotes, db)
	send(vf[vTable], 0xb, 0, 0)
	send(vf[vTable], LB_RESETCONTENT, 0, 0)
	selected := -1
	for k, r := range dbResults {
		send(vf[vTable], LB_ADDSTRING, 0, ptr(w(r.Name)))
		if r.Index == previous {
			selected = k
		}
	}
	if selected < 0 && len(dbResults) > 0 {
		selected = 0
	}
	if selected >= 0 {
		send(vf[vTable], LB_SETCURSEL, uintptr(selected), 0)
	}
	send(vf[vTable], 0xb, 1, 0)
	u("InvalidateRect", vf[vTable], 0, 1)
	u("InvalidateRect", vf[vHeader], 0, 1)
	setText(vf[vSort], "Sort: "+db.Sort)
	if db.Desc {
		setText(vf[vDirection], "Descending")
	} else {
		setText(vf[vDirection], "Ascending")
	}
	viewHint(fmt.Sprintf("%d of %d notes · Filter: status:open  tag:research  path:Work  prop:high", len(dbResults), len(dbNotes)))
	viewBusy = false
	dbPick()
}
func dbLoad() {
	a, e := notes(root)
	if e != nil {
		viewError(e)
		return
	}
	dbNotes = a
	dbSelection = -1
	dbRefreshRows()
}
func dbSave() {
	if !validProperty(strings.TrimSpace(text(vf[vProperty]))) {
		viewError(fmt.Errorf("Enter a simple property name, e.g. priority or due"))
		return
	}
	db.Property = strings.TrimSpace(text(vf[vProperty]))
	b, e := json.MarshalIndent(db, "", "  ")
	if e == nil {
		if strings.HasSuffix(strings.ToLower(viewRel), ".smdb") {
			e = saveView(root, viewRel, viewOriginal, b)
		} else {
			viewRel, e = createView(root, "Notes database", ".smdb", b)
		}
	}
	if e != nil {
		viewError(e)
		return
	}
	viewOriginal = b
	setText(vw, "Database · "+filepath.Base(viewRel))
	viewHint("Saved database view · " + viewRel)
}
func dbApply() {
	j := dbSelected()
	if j < 0 {
		return
	}
	n := dbNotes[j]
	if strings.EqualFold(n.Path, currentPath) && dirty() {
		viewError(fmt.Errorf("Save or discard your active note draft before changing its status"))
		return
	}
	body, e := saveDatabaseStatus(root, n, text(vf[vStatusEdit]))
	if e != nil {
		viewError(e)
		return
	}
	if body == n.Text {
		return
	}
	dbNotes[j].Text = body
	dbChanged = true
	dbChangedPaths[strings.ToLower(n.Path)] = true
	dbRefreshRows()
	viewHint("Status saved to Markdown · Previous version retained in history")
}
func dbColumns(r Rect) []Rect {
	width := r.R - r.L
	fractions := []int32{0, 28, 48, 64, 84, 100}
	a := make([]Rect, 5)
	for j := range a {
		a[j] = Rect{r.L + width*fractions[j]/100 + int32(scale(7)), r.T, r.L + width*fractions[j+1]/100 - int32(scale(5)), r.B}
	}
	return a
}
func dbDrawRow(d *DrawItem) {
	_, panel, fg, _ := colors()
	bg := panel
	if d.State&1 != 0 {
		bg = selectionColor()
	}
	fill(d.DC, d.R, bg)
	if d.Item == 0xffffffff || int(d.Item) >= len(dbResults) {
		return
	}
	r := dbResults[d.Item]
	old := g("SelectObject", d.DC, font)
	for j, s := range []string{r.Name, r.Folder, r.Status, r.Tags, r.Property} {
		if s == "" {
			s = "—"
		}
		drawLabel(d.DC, s, dbColumns(d.R)[j], fg, 0x20|0x4|0x8000)
	}
	g("SelectObject", d.DC, old)
	fill(d.DC, Rect{d.R.L, d.R.B - 1, d.R.R, d.R.B}, lineColor())
	if d.State&0x10 != 0 {
		u("DrawFocusRect", d.DC, p(unsafe.Pointer(&d.R)))
	}
}
func dbHeaderProc(h uintptr, m uint32, wv, lv uintptr) uintptr {
	if m == WM_ERASEBKGND {
		return 1
	}
	if m == WM_PAINT {
		var ps Paint
		dc := u("BeginPaint", h, p(unsafe.Pointer(&ps)))
		var r Rect
		u("GetClientRect", h, p(unsafe.Pointer(&r)))
		r.R -= int32(u("GetSystemMetrics", 2))
		fill(dc, ps.R, raisedColor())
		old := g("SelectObject", dc, smallFont)
		for j, s := range []string{"NAME", "FOLDER", "STATUS", "TAGS", strings.ToUpper(db.Property)} {
			drawLabel(dc, s, dbColumns(r)[j], muted(), 0x20|0x4|0x8000)
		}
		g("SelectObject", dc, old)
		u("EndPaint", h, p(unsafe.Pointer(&ps)))
		return 0
	}
	if m == WM_LBUTTONDOWN {
		var r Rect
		u("GetClientRect", h, p(unsafe.Pointer(&r)))
		r.R -= int32(u("GetSystemMetrics", 2))
		x := mousePoint(lv).X
		for j, a := range dbColumns(r) {
			if x >= a.L && x <= a.R {
				key := []string{"name", "folder", "status", "tags", "property"}[j]
				if db.Sort == key {
					db.Desc = !db.Desc
				} else {
					db.Sort = key
					db.Desc = false
				}
				dbRefreshRows()
				break
			}
		}
		return 0
	}
	return u("DefWindowProcW", h, uintptr(m), wv, lv)
}
func viewClose() {
	if viewKind == "canvas" && !cvClose() {
		return
	}
	u("DestroyWindow", vw)
}
func viewAction(id, code int) {
	if viewBusy {
		return
	}
	switch id {
	case vClose:
		viewClose()
		return
	case vSave:
		if viewKind == "canvas" {
			cvSave()
		} else {
			dbSave()
		}
		return
	case vOpenNote:
		if viewKind == "canvas" {
			n := cv.node(cvSelected)
			if n == nil || n.str("type") != "file" {
				return
			}
			target, e := viewTarget(root, n.str("file"))
			if e != nil {
				viewError(e)
				return
			}
			rel, e := filepath.Rel(notesDir(root), target)
			if e != nil || !filepath.IsLocal(rel) || !strings.EqualFold(filepath.Ext(rel), ".md") {
				viewError(fmt.Errorf("Only saved Markdown note cards open in the editor"))
				return
			}
			if !cvClose() {
				return
			}
			viewOpenPath = rel
			u("DestroyWindow", vw)
		} else {
			j := dbSelected()
			if j >= 0 {
				viewOpenPath = dbNotes[j].Path
				u("DestroyWindow", vw)
			}
		}
		return
	}
	if viewKind == "canvas" {
		switch id {
		case vText:
			cvAdd("text", "New idea")
		case vGroup:
			cvAdd("group", "Group")
		case vAddNote:
			k := int(send(vf[vNoteList], LB_GETCURSEL, 0, 0))
			if k >= 0 && k < len(cvNotes) {
				rel, e := filepath.Rel(root, filepath.Join(notesDir(root), cvNotes[k].Path))
				if e != nil {
					viewError(e)
				} else {
					cvAdd("file", filepath.ToSlash(rel))
				}
			}
		case vNoteList:
			if code == 2 {
				viewAction(vAddNote, 0)
			}
		case vContent:
			if code == EN_CHANGE && cvPending() {
				setText(vf[vSave], "Save *")
			}
		case vApply:
			cvApply()
		case vConnect, vDisconnect:
			if cvSelected == "" {
				viewHint("Select a source card first")
				return
			}
			if !cvResolvePending() {
				return
			}
			cvConnect = cvSelected
			cvMode = "connect"
			if id == vDisconnect {
				cvMode = "disconnect"
			}
			canvasStatus()
		case vDelete:
			if cvEdgeSelected != "" {
				cv.removeEdge(cvEdgeSelected)
				cvEdgeSelected = ""
				setCanvasDirty()
				canvasStatus()
				return
			}
			if cvSelected != "" && viewMessage("Remove the selected card and its connections? The original note file will not be deleted.", 4|0x20) == IDYES {
				cv.removeNode(cvSelected)
				cvSelect("")
				setCanvasDirty()
			}
		case vColor:
			if n := cv.node(cvSelected); n != nil {
				c := n.str("color")
				next := "1"
				for j := 1; j <= 6; j++ {
					if c == fmt.Sprint(j) {
						if j == 6 {
							next = ""
						} else {
							next = fmt.Sprint(j + 1)
						}
						break
					}
				}
				if next == "" {
					delete(n, "color")
				} else {
					n.put("color", next)
				}
				setCanvasDirty()
			}
		case vFit:
			cvFit()
		}
		return
	}
	switch id {
	case vSearch, vProperty:
		if code == EN_CHANGE {
			dbRefreshRows()
		}
	case vTable:
		if code == 1 {
			dbPick()
		} else if code == 2 {
			viewAction(vOpenNote, 0)
		}
	case vSort:
		keys := []string{"name", "folder", "status", "tags", "property"}
		for j, k := range keys {
			if k == db.Sort {
				db.Sort = keys[(j+1)%len(keys)]
				break
			}
		}
		dbRefreshRows()
	case vDirection:
		db.Desc = !db.Desc
		dbRefreshRows()
	case vApply:
		dbApply()
	case vRefresh:
		dbLoad()
	}
}
func viewProc(h uintptr, m uint32, wv, lv uintptr) uintptr {
	switch m {
	case WM_CLOSE:
		viewClose()
		return 0
	case WM_SIZE:
		viewLayout()
		return 0
	case WM_COMMAND:
		viewAction(int(wv&0xffff), int(wv>>16))
		return 0
	case 0x2b:
		d := (*DrawItem)(unsafe.Pointer(lv))
		if d.H == vf[vTable] {
			dbDrawRow(d)
		} else {
			drawItem(d)
		}
		return 1
	case WM_ERASEBKGND:
		var r Rect
		u("GetClientRect", h, p(unsafe.Pointer(&r)))
		bg, _, _, _ := colors()
		fill(wv, r, bg)
		return 1
	case WM_CTLCOLOREDIT, WM_CTLCOLORLISTBOX, WM_CTLCOLORSTATIC:
		bg, panel, fg, _ := colors()
		if m == WM_CTLCOLORSTATIC {
			panel = bg
		}
		g("SetTextColor", wv, fg)
		g("SetBkColor", wv, panel)
		if m == WM_CTLCOLORSTATIC {
			return bgBrush
		}
		return brush
	case 0x24: // minimum size for the two-column Canvas controls
		type minmax struct{ Reserved, MaxSize, MaxPosition, MinTrack, MaxTrack Point }
		mm := (*minmax)(unsafe.Pointer(lv))
		mm.MinTrack = Point{int32(scale(690)), int32(scale(490))}
		return 0
	}
	return u("DefWindowProcW", h, uintptr(m), wv, lv)
}
func runView(kind, rel string) {
	if root == "" {
		return
	}
	viewRel = rel
	viewKind = kind
	viewOpenPath = ""
	viewOriginal = nil
	viewBusy = true
	dbChanged = false
	dbChangedPaths = map[string]bool{}
	var e error
	if rel != "" {
		viewOriginal, e = readView(root, rel)
		if e != nil {
			fail(e)
			return
		}
	}
	if kind == "canvas" {
		cv, e = decodeCanvas(viewOriginal)
		if e != nil {
			fail(e)
			return
		}
		cvDirty = false
		cvSelected, cvConnect, cvMode, cvDrag, cvEdgeSelected = "", "", "", "", ""
		cvScale = float64(dpi) / 96
		cvX, cvY = 100, 100
		cvNotes, e = notes(root)
		if e != nil {
			fail(e)
			return
		}
		cvNotePreview = map[string]string{}
		for _, n := range cvNotes {
			rel, er := filepath.Rel(root, filepath.Join(notesDir(root), n.Path))
			if er == nil {
				cvNotePreview[strings.ToLower(filepath.ToSlash(rel))] = noteSnippet(n.Text)
			}
		}
	} else {
		db = defaultDB()
		if strings.HasSuffix(strings.ToLower(rel), ".smdb") {
			db, e = decodeDB(viewOriginal)
		} else if rel != "" && strings.TrimSpace(norm(string(viewOriginal))) != strings.TrimSpace(norm(string(starterBase(root)))) {
			e = fmt.Errorf("This Bases file contains a configuration outside Second Memory's supported starter format. Use Notes database for a native view; the original .base file remains untouched")
		}
		if e != nil {
			fail(e)
			return
		}
		dbNotes, e = notes(root)
		if e != nil {
			fail(e)
			return
		}
		dbSelection = -1
	}
	var work Rect
	u("SystemParametersInfoW", 0x30, 0, p(unsafe.Pointer(&work)), 0)
	width, height := min(scale(1160), int(work.R-work.L)), min(scale(770), int(work.B-work.T))
	if width <= 0 || height <= 0 {
		width, height = scale(1080), scale(700)
	}
	caption := "Notes database"
	if kind == "canvas" {
		caption = "Canvas · " + filepath.Base(rel)
	} else if rel != "" {
		caption = "Database · " + filepath.Base(rel)
	}
	vf = map[int]uintptr{}
	vw = u("CreateWindowExW", 1, ptr(w("SecondMemoryViewEditor")), ptr(w(caption)), 0x00CF0000|0x02000000, i(int(work.L)+max(0, (int(work.R-work.L)-width)/2)), i(int(work.T)+max(0, (int(work.B-work.T)-height)/2)), i(width), i(height), hwnd, 0, call(kernel, "GetModuleHandleW", 0), 0)
	if vw == 0 {
		fail(fmt.Errorf("Could not open workspace window"))
		return
	}
	if proc := dwm.NewProc("DwmSetWindowAttribute"); proc.Find() == nil {
		var mode int32
		if dark {
			mode = 1
		}
		proc.Call(vw, 20, p(unsafe.Pointer(&mode)), 4)
	}
	viewButton(vClose, "Close")
	viewButton(vSave, "Save")
	viewControl(vHint, "STATIC", "", 0)
	send(vf[vHint], WM_SETFONT, smallFont, 1)
	if kind == "canvas" {
		for _, b := range []struct {
			id    int
			label string
		}{{vText, "+ Text card"}, {vGroup, "+ Group"}, {vConnect, "Connect"}, {vDisconnect, "Remove link"}, {vDelete, "Delete"}, {vFit, "Fit"}, {vColor, "Color"}, {vApply, "Apply text"}, {vOpenNote, "Open note"}, {vAddNote, "Add selected note"}} {
			viewButton(b.id, b.label)
		}
		board = viewControl(vBoard, "SecondMemoryCanvasBoard", "", WS_TABSTOP)
		viewControl(vDetail, "STATIC", "Select a card", 0)
		viewControl(vContent, "EDIT", "", WS_TABSTOP|WS_VSCROLL|ES_MULTILINE|ES_AUTOVSCROLL|ES_WANTRETURN)
		send(vf[vContent], 0xc5, maxViewBytes/2, 0)
		viewControl(vLabel, "STATIC", "ADD A SAVED NOTE", 0)
		viewControl(vNoteList, "LISTBOX", "", WS_TABSTOP|WS_VSCROLL|LBS_NOTIFY)
		for _, n := range cvNotes {
			send(vf[vNoteList], LB_ADDSTRING, 0, ptr(w(n.Title)))
		}
		if len(cvNotes) > 0 {
			send(vf[vNoteList], LB_SETCURSEL, 0, 0)
		}
		cvSelect("")
	} else {
		setText(vf[vSave], "Save view")
		for _, b := range []struct {
			id    int
			label string
		}{{vRefresh, "Refresh"}, {vOpenNote, "Open note"}, {vSort, "Sort: name"}, {vDirection, "Ascending"}, {vApply, "Set status"}} {
			viewButton(b.id, b.label)
		}
		viewControl(vSearch, "EDIT", db.Query, WS_TABSTOP|128)
		send(vf[vSearch], 0x1501, 1, ptr(w("Filter notes by name, status, tag or path")))
		viewControl(vLabel, "STATIC", "Property", 0)
		viewControl(vProperty, "EDIT", db.Property, WS_TABSTOP|128)
		viewControl(vHeader, "SecondMemoryDatabaseHeader", "", 0)
		viewControl(vTable, "LISTBOX", "", WS_VSCROLL|WS_TABSTOP|LBS_NOTIFY|0x10|0x40|0x100)
		send(vf[vTable], 0x1a0, 0, uintptr(scale(34)))
		viewControl(vDetail, "STATIC", "Selected note status", 0)
		viewControl(vStatusEdit, "EDIT", "", WS_TABSTOP|128)
	}
	viewBusy = false
	viewLayout()
	if kind == "canvas" {
		cvFit()
	} else {
		dbRefreshRows()
	}
	u("EnableWindow", hwnd, 0)
	u("ShowWindow", vw, 5)
	if kind == "canvas" {
		u("SetFocus", board)
	} else {
		u("SetFocus", vf[vSearch])
	}
	var m Msg
	for u("IsWindow", vw) != 0 {
		result := u("GetMessageW", p(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(result) <= 0 {
			u("PostQuitMessage", m.W)
			break
		}
		if m.M == 0x100 {
			ctrl := u("GetKeyState", 0x11)&0x8000 != 0
			switch {
			case ctrl && m.W == 'S':
				viewAction(vSave, 0)
				continue
			case m.W == 27:
				if kind == "canvas" && cvMode != "" {
					cvMode = ""
					cvConnect = ""
					canvasStatus()
					u("InvalidateRect", board, 0, 0)
				} else {
					viewClose()
				}
				continue
			case m.W == 9:
				order := []uintptr{}
				for _, id := range []int{vText, vGroup, vConnect, vDisconnect, vDelete, vFit, vColor, vBoard, vContent, vApply, vNoteList, vAddNote, vRefresh, vSearch, vProperty, vSort, vDirection, vTable, vStatusEdit, vOpenNote, vSave, vClose} {
					if vf[id] != 0 {
						order = append(order, vf[id])
					}
				}
				focusNextControl(order, u("GetKeyState", 0x10)&0x8000 != 0)
				continue
			case m.W == 46 && m.H == board && kind == "canvas":
				viewAction(vDelete, 0)
				continue
			case m.W == 13 && m.H == vf[vTable] && kind != "canvas":
				viewAction(vOpenNote, 0)
				continue
			}
		}
		u("TranslateMessage", p(unsafe.Pointer(&m)))
		u("DispatchMessageW", p(unsafe.Pointer(&m)))
	}
	if u("IsWindow", vw) != 0 {
		u("DestroyWindow", vw)
	}
	vw = 0
	board = 0
	u("EnableWindow", hwnd, 1)
	u("SetForegroundWindow", hwnd)
	if dbChanged {
		wasDirty := dirty()
		oldPath := currentPath
		if e := reload(); e != nil {
			fail(e)
		} else if !wasDirty && dbChangedPaths[strings.ToLower(oldPath)] && current >= 0 {
			showNote(current)
		}
		invalidateDashboard()
	}
	if viewOpenPath != "" {
		for j, n := range ns {
			if n.Path == viewOpenPath {
				openNote(j)
				return
			}
		}
		if e := reload(); e == nil {
			for j, n := range ns {
				if n.Path == viewOpenPath {
					openNote(j)
					return
				}
			}
		}
		msg("This note is no longer available. Refresh the vault.", 0x30)
	}
}
func openViewFile(rel string) bool {
	switch strings.ToLower(filepath.Ext(rel)) {
	case ".canvas":
		runView("canvas", rel)
		return true
	case ".base", ".smdb":
		runView("database", rel)
		return true
	}
	return false
}
func handleViewCommand(id int) bool {
	switch id {
	case idNewCanvas:
		if root == "" {
			return true
		}
		b, e := emptyCanvas().encode()
		if e != nil {
			fail(e)
			return true
		}
		rel, e := createView(root, "Untitled canvas", ".canvas", b)
		if e != nil {
			fail(e)
		} else {
			runView("canvas", rel)
		}
	case idDatabase:
		runView("database", "")
	case idOpenCanvas, idOpenDatabase:
		if root == "" {
			return true
		}
		files, e := listVaultFiles(root)
		if e != nil {
			fail(e)
			return true
		}
		ndFiles = nil
		for _, f := range files {
			ext := strings.ToLower(filepath.Ext(f.Path))
			if id == idOpenCanvas && ext == ".canvas" || id == idOpenDatabase && (ext == ".smdb" || ext == ".base") {
				ndFiles = append(ndFiles, f)
			}
		}
		if len(ndFiles) == 0 {
			msg("No saved views yet. Create a new Canvas or save a database view first.", 0x40)
			return true
		}
		rel, ok := runNoteDialog("views", "")
		if ok {
			openViewFile(rel)
		}
	default:
		return false
	}
	return true
}
