package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var gdi = syscall.NewLazyDLL("gdi32.dll")
var shell = syscall.NewLazyDLL("shell32.dll")
var comdlg = syscall.NewLazyDLL("comdlg32.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")
var ole = syscall.NewLazyDLL("ole32.dll")

func call(d *syscall.LazyDLL, n string, a ...uintptr) uintptr {
	r, _, _ := d.NewProc(n).Call(a...)
	return r
}
func u(n string, a ...uintptr) uintptr { return call(user, n, a...) }
func g(n string, a ...uintptr) uintptr { return call(gdi, n, a...) }
func w(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	return p
}
func ptr(p *uint16) uintptr      { return uintptr(unsafe.Pointer(p)) }
func p(v unsafe.Pointer) uintptr { return uintptr(v) }
func i(v int) uintptr            { return uintptr(v) }
func rgb(r, g, b int) uintptr    { return uintptr(r | g<<8 | b<<16) }

type Point struct{ X, Y int32 }
type Rect struct{ L, T, R, B int32 }
type Msg struct {
	H       uintptr
	M       uint32
	W, L    uintptr
	Time    uint32
	P       Point
	Private uint32
}
type Paint struct {
	DC              uintptr
	Erase           int32
	R               Rect
	Restore, Update int32
	Reserved        [32]byte
}
type WC struct {
	Style                         uint32
	Proc                          uintptr
	ClsExtra, WndExtra            int32
	Instance, Icon, Cursor, Brush uintptr
	Menu, Name                    *uint16
}

const (
	WM_DESTROY         = 2
	WM_SIZE            = 5
	WM_PAINT           = 15
	WM_CLOSE           = 16
	WM_COMMAND         = 273
	WM_CTLCOLOREDIT    = 307
	WM_CTLCOLORLISTBOX = 308
	WM_CTLCOLORSTATIC  = 312
	WM_LBUTTONDOWN     = 513
	WM_LBUTTONUP       = 514
	WM_MOUSEMOVE       = 512
	WM_MOUSEWHEEL      = 522
	WM_ERASEBKGND      = 20
	WM_SETFONT         = 48
	WS_CHILD           = 0x40000000
	WS_VISIBLE         = 0x10000000
	WS_TABSTOP         = 0x10000
	WS_VSCROLL         = 0x200000
	WS_BORDER          = 0x800000
	ES_MULTILINE       = 4
	ES_AUTOVSCROLL     = 64
	ES_WANTRETURN      = 4096
	LBS_NOTIFY         = 1
	LB_RESETCONTENT    = 0x184
	LB_ADDSTRING       = 0x180
	LB_GETCURSEL       = 0x188
	LB_SETCURSEL       = 0x186
	EN_CHANGE          = 0x300
	MB_YESNOCANCEL     = 3
	IDYES              = 6
	IDNO               = 7
	IDCANCEL           = 2
)
const (
	idOpen       = 101
	idNew        = 102
	idSave       = 103
	idImport     = 104
	idAttach     = 105
	idFiles      = 106
	idHistory    = 107
	idBackup     = 108
	idRestore    = 109
	idCopy       = 110
	idCopyAll    = 111
	idRefresh    = 112
	idTheme      = 113
	idLocal      = 114
	idReset      = 115
	idSearch     = 201
	idList       = 202
	idTitle      = 203
	idEdit       = 204
	idPreview    = 116
	idVaultMenu  = 117
	idFocus      = 118
	idLinks      = 119
	idClear      = 120
	idFontUp     = 121
	idFontDown   = 122
	idLinkList   = 205
	idBold       = 123
	idHeading    = 124
	idBullet     = 125
	idInsertLink = 126
	idHome       = 127
	idMono       = 128
	idEditor     = 129
	idNoteMenu   = 131
	idFormat     = 132
	idAISettings = 133
	idHelp       = 134
	idStartHome  = 135
	idSearchCopy = 136
	idOverview   = 140
	idTasks      = 141
	idCalendar   = 142
	idTemplates  = 143
)

var hwnd, graph, search, list, title, edit, status, sideLabel, graphLabel, pathLabel uintptr
var controls = map[int]uintptr{}
var font, mono, brush, bgBrush, headingFont, brandFont, smallFont uintptr
var brand, tagline, editorLabel, metrics, sideHint, graphHint uintptr
var focusMode bool
var miniGraph bool
var searchBrush, hoverButton uintptr
var cachedTasks []taskItem
var dwm = syscall.NewLazyDLL("dwmapi.dll")
var linksMode bool
var linkList uintptr
var linkRows []linkRow
var prefs workspacePrefs
var prefsPath, appDir string
var prefsWarn bool
var editorSize = 16
var edges [][2]int
var searchMatches map[int]bool
var dpi = 96
var panelRects []Rect
var dark = true
var root string
var ns []Note
var shown []int
var current = -1
var currentPath = ""
var savedText = ""
var busy = false
var local = false
var historyMode = false
var historyFiles []string
var preview = false
var draft string
var graphPoints []Point
var zoom = 1.0
var panX, panY float64
var dragging = false
var dragStart Point
var dragPX, dragPY float64

func colors() (uintptr, uintptr, uintptr, uintptr) {
	if dark {
		return rgb(20, 21, 26), rgb(31, 33, 40), rgb(238, 239, 244), rgb(190, 163, 246)
	}
	return rgb(239, 241, 245), rgb(255, 255, 255), rgb(28, 32, 41), rgb(101, 62, 169)
}
func muted() uintptr {
	if dark {
		return rgb(166, 173, 188)
	}
	return rgb(88, 96, 112)
}
func lineColor() uintptr {
	if dark {
		return rgb(51, 55, 65)
	}
	return rgb(215, 220, 230)
}
func raisedColor() uintptr {
	if dark {
		return rgb(41, 45, 55)
	}
	return rgb(246, 248, 251)
}
func selectionColor() uintptr {
	if dark {
		return rgb(57, 44, 77)
	}
	return rgb(237, 228, 250)
}
func applyWindowMaterial() {
	proc := dwm.NewProc("DwmSetWindowAttribute")
	if proc.Find() != nil || hwnd == 0 {
		return
	}
	var v int32
	if dark {
		v = 1
	}
	proc.Call(hwnd, 20, p(unsafe.Pointer(&v)), 4)
	// The system draws the native frame; unsupported attributes are harmless.
	v = 2
	proc.Call(hwnd, 33, p(unsafe.Pointer(&v)), 4)
}
func scale(n int) int { return (n*dpi + 48) / 96 }
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func setText(h uintptr, s string) { u("SetWindowTextW", h, ptr(w(s))) }
func text(h uintptr) string {
	l := u("GetWindowTextLengthW", h)
	b := make([]uint16, l+1)
	u("GetWindowTextW", h, p(unsafe.Pointer(&b[0])), l+1)
	return syscall.UTF16ToString(b)
}
func norm(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }
func editorText() string {
	if preview {
		return draft
	}
	return norm(text(edit))
}
func setEditor(s string) {
	busy = true
	setText(edit, strings.ReplaceAll(norm(s), "\n", "\r\n"))
	busy = false
}
func send(h uintptr, m uint32, a, b uintptr) uintptr { return u("SendMessageW", h, uintptr(m), a, b) }
func msg(s string, flags uintptr) uintptr {
	return u("MessageBoxW", hwnd, ptr(w(s)), ptr(w("Second Memory")), flags)
}
func fail(e error) {
	if e != nil {
		msg(e.Error(), 0x10)
	}
}
func stat(s string) { setText(status, s); updateMetrics() }
func updateMetrics() {
	if metrics == 0 || edit == 0 || title == 0 {
		return
	}
	body := editorText()
	state := "All changes saved"
	if currentPath == "" {
		state = "New note"
	}
	if dirty() {
		state = "Unsaved changes"
	}
	if preview {
		state = "Reading preview"
	}
	setText(editorLabel, state)
	words, chars := bodyMetrics(body)
	setText(metrics, fmt.Sprintf("%d words  ·  %d characters", words, chars))
	enabled := uintptr(0)
	if dirty() {
		enabled = 1
	}
	u("EnableWindow", controls[idSave], enabled)
	refreshLinks()
	u("InvalidateRect", editorLabel, 0, 1)
}

func create(cls, label string, style uint32, id int, parent uintptr) uintptr {
	h := u("CreateWindowExW", 0, ptr(w(cls)), ptr(w(label)), uintptr(WS_CHILD|WS_VISIBLE|style), 0, 0, 0, 0, parent, uintptr(id), call(kernel, "GetModuleHandleW", 0), 0)
	send(h, WM_SETFONT, font, 1)
	return h
}
func move(h uintptr, x, y, ww, hh int) {
	if h == 0 {
		return
	}
	u("MoveWindow", h, i(scale(x)), i(scale(y)), i(scale(max(1, ww))), i(scale(max(1, hh))), 1)
}
func show(h uintptr, yes bool) {
	if yes {
		u("ShowWindow", h, 5)
	} else {
		u("ShowWindow", h, 0)
	}
}
func layout() {
	var r Rect
	u("GetClientRect", hwnd, p(unsafe.Pointer(&r)))
	ww, hh := int(r.R)*96/dpi, int(r.B)*96/dpi
	if ww < 1 || hh < 1 {
		return
	}
	z := workspaceLayout(ww, hh, homeMode, focusMode)
	if graphMode {
		z = knowledgeWorkspaceLayout(ww, hh)
	}
	pad, top, bottom, left, mx, mid, gx, right := z.Pad, z.Top, z.Bottom, z.Left, z.MainX, z.MainW, z.RightX, z.Right
	miniGraph = false
	panelRects = nil
	addPanel := func(x, y, w, h int) {
		panelRects = append(panelRects, Rect{int32(scale(x)), int32(scale(y)), int32(scale(x + w)), int32(scale(y + h))})
	}
	addPanel(pad, top, left, bottom-top)
	addPanel(mx, top, mid, bottom-top)
	if right > 0 {
		addPanel(gx, top, right, bottom-top)
	}
	move(brand, pad+42, 18, left-46, 30)
	show(tagline, false)
	x := mx
	for _, b := range []struct{ id, w int }{{idHome, 62}, {idEditor, 64}, {idGraph, 68}, {idAI, 84}} {
		move(controls[b.id], x, 18, b.w, 34)
		x += b.w + 6
	}
	move(controls[idVaultMenu], ww-pad-78, 18, 78, 34)
	for _, id := range []int{idTheme, idFocus, idImport, idAttach, idHistory, idCopy, idCopyAll, idPreview} {
		show(controls[id], false)
	}
	move(status, pad+4, hh-25, ww*72/100-pad, 20)
	move(pathLabel, ww*72/100, hh-25, ww*28/100-pad, 20)
	move(controls[idNew], pad+14, top+14, left-102, 34)
	move(controls[idFolder], pad+left-80, top+14, 66, 34)
	move(search, pad+14, top+64, left-66, 30)
	move(controls[idClear], pad+left-46, top+64, 32, 30)
	move(sideLabel, pad+16, top+108, left-32, 20)
	move(list, pad+6, top+136, left-12, bottom-top-168)
	move(sideHint, pad+12, bottom-23, left-24, 18)
	writing := !homeMode && !graphMode
	move(controls[idBack], mx+14, top+14, 28, 32)
	move(controls[idForward], mx+46, top+14, 28, 32)
	show(controls[idBack], writing)
	show(controls[idForward], writing)
	updateVisitButtons()
	move(editorLabel, mx+84, top+21, max(60, mid-270), 20)
	move(controls[idNoteMenu], mx+mid-178, top+14, 82, 32)
	move(controls[idSave], mx+mid-86, top+14, 66, 32)
	show(controls[idSave], writing)
	show(controls[idNoteMenu], writing)
	move(title, mx+20, top+64, mid-40, 38)
	bodyY := top + 119
	if prefs.ShowFormatting {
		bodyY += 42
	}
	x = mx + 20
	for _, b := range []struct{ id, w int }{{idBold, 52}, {idHeading, 76}, {idBullet, 62}, {idInsertLink, 60}} {
		move(controls[b.id], x, top+115, b.w, 30)
		x += b.w + 7
	}
	move(edit, mx+20, bodyY, mid-40, bottom-bodyY-34)
	move(metrics, mx+20, bottom-24, mid-40, 18)
	visible := graphMode || z.Graph
	show(graphLabel, visible)
	show(graph, graphMode || (z.Graph && !linksMode))
	show(linkList, (graphMode && right > 0) || (z.Graph && linksMode))
	show(controls[idLinks], !graphMode && z.Graph)
	show(graphHint, visible)
	show(controls[idLocal], graphMode || (z.Graph && !linksMode))
	show(controls[idReset], graphMode || (z.Graph && !linksMode))
	show(controls[idGraphOptions], graphMode || (z.Graph && !linksMode))
	show(graphFilter, graphMode)
	show(graphLegend, graphMode && right > 0)
	show(graphDetails, graphMode && right > 0)
	if local {
		setText(controls[idLocal], fmt.Sprintf("Nearby · %d", graphOpts.Depth))
	} else {
		setText(controls[idLocal], "All notes")
	}
	setText(controls[idReset], "Fit")
	if graphMode {
		setText(graphLabel, "KNOWLEDGE GRAPH")
		move(graphLabel, mx+16, top+21, max(85, mid-276), 20)
		move(controls[idLocal], mx+mid-258, top+14, 104, 30)
		move(controls[idReset], mx+mid-146, top+14, 48, 30)
		move(controls[idGraphOptions], mx+mid-90, top+14, 74, 30)
		move(graphFilter, mx+16, top+58, mid-32, 30)
		move(graph, mx+1, top+101, mid-2, bottom-top-132)
		setText(graphHint, "Drag to pan · Scroll to zoom · Click to open")
		move(graphHint, mx+16, bottom-24, mid-32, 18)
		if right > 0 {
			legendH := min(266, max(150, (bottom-top)/2-16))
			move(graphLegend, gx+14, top+12, right-28, legendH)
			move(graphDetails, gx+14, top+legendH+24, right-28, 38)
			label := "NOTE CONNECTIONS"
			if current >= 0 && current < len(ns) {
				label = "CONNECTIONS\r\n" + ns[current].Title
			}
			setText(graphDetails, label)
			move(linkList, gx+5, top+legendH+72, right-10, bottom-top-legendH-84)
		}
	} else if z.Graph {
		move(graphLabel, gx+14, top+17, right-118, 22)
		move(controls[idLinks], gx+right-102, top+12, 88, 30)
		move(controls[idLocal], gx+12, top+54, 104, 30)
		move(controls[idReset], gx+122, top+54, 42, 30)
		move(controls[idGraphOptions], gx+170, top+54, right-182, 30)
		move(graph, gx+8, top+94, right-16, bottom-top-126)
		move(linkList, gx+8, top+54, right-16, bottom-top-86)
		move(graphHint, gx+14, bottom-24, right-28, 18)
	}
	layoutDashboard(mx, top, mid, bottom-top, z.Graph)
	graphTimerState()
	u("InvalidateRect", hwnd, 0, 1)
	redraw()
}

func redraw() { u("InvalidateRect", graph, 0, 1) }
func updateTheme() {
	bg, panel, _, _ := colors()
	if brush != 0 {
		g("DeleteObject", brush)
	}
	if bgBrush != 0 {
		g("DeleteObject", bgBrush)
	}
	if searchBrush != 0 {
		g("DeleteObject", searchBrush)
	}
	searchBrush = g("CreateSolidBrush", raisedColor())
	bgBrush = g("CreateSolidBrush", bg)
	applyWindowMaterial()
	brush = g("CreateSolidBrush", panel)
	u("InvalidateRect", hwnd, 0, 1)
	for _, h := range []uintptr{search, list, title, edit, sideLabel, graphLabel, pathLabel, status, brand, tagline, editorLabel, metrics, sideHint, graphHint, linkList, graphFilter, graphLegend, graphDetails} {
		u("InvalidateRect", h, 0, 1)
	}
	for _, h := range controls {
		u("InvalidateRect", h, 0, 1)
	}
	if dark {
		setText(controls[idTheme], "Light mode")
	} else {
		setText(controls[idTheme], "Dark mode")
	}
	redraw()
	invalidateDashboard()
}
func fillList() { fillExplorer() }
func refreshLinks() {
	if linkList == 0 || (!linksMode && !graphMode) {
		return
	}
	linkRows = relatedNotes(ns, current, editorText())
	send(linkList, 0xb, 0, 0)
	send(linkList, LB_RESETCONTENT, 0, 0)
	for _, row := range linkRows {
		send(linkList, LB_ADDSTRING, 0, ptr(w(row.Label)))
	}
	send(linkList, 0xb, 1, 0)
	u("InvalidateRect", linkList, 0, 1)
	if !homeMode && !graphMode {
		setText(graphLabel, fmt.Sprintf("Links · %d", len(linkRows)))
	}
	if len(linkRows) == 0 {
		setText(graphHint, "Add [[note title]] to make a link")
	} else {
		setText(graphHint, "Double-click a linked note to open")
	}
}
func updateView() {
	if focusMode {
		setText(controls[idFocus], "Show graph")
	} else {
		setText(controls[idFocus], "Focus mode")
	}
	if linksMode {
		setText(controls[idLinks], "Graph")
		refreshLinks()
	} else {
		setText(controls[idLinks], "Links")
		setText(graphLabel, "GRAPH")
		setText(graphHint, "Click node · Drag to pan · Scroll")
	}
	layout()
	redraw()
}
func rememberPrefs() {
	if prefsPath == "" {
		return
	}
	prefs.LastView = "notes"
	if homeMode {
		prefs.LastView = "home"
	}
	if graphMode {
		prefs.LastView = "graph"
	}
	graphCopy := graphOpts
	prefs.Graph = &graphCopy
	prefs.Light = !dark
	prefs.Focus = focusMode
	prefs.Links = linksMode
	prefs.FontSize = editorSize
	if root != "" && currentPath != "" {
		prefs.LastNotes[vaultKey(appDir, root)] = currentPath
	}
	if e := writePrefs(prefsPath, prefs); e != nil && !prefsWarn {
		prefsWarn = true
		stat("Preferences could not be saved; vault notes are unaffected")
	}
}
func editorFace() string {
	if prefs.MonoEditor {
		return "Consolas"
	}
	return "Segoe UI"
}
func changeFont(delta int) {
	editorSize = max(12, min(24, editorSize+delta))
	old := mono
	mono = makeFont(editorFace(), editorSize, 400)
	send(edit, WM_SETFONT, mono, 1)
	g("DeleteObject", old)
	updateMetrics()
	rememberPrefs()
}
func formatSelection(before, after string) {
	exitPreview()
	var a, b uint32
	send(edit, 0xb0, p(unsafe.Pointer(&a)), p(unsafe.Pointer(&b)))
	buf := utf16.Encode([]rune(text(edit)))
	if a > b || int(b) > len(buf) {
		return
	}
	sel := string(utf16.Decode(buf[a:b]))
	if sel == "" && before == "[[" {
		sel = "Note title"
	}
	send(edit, 0xc2, 1, ptr(w(before+sel+after)))
	if a == b {
		start := a + uint32(len(utf16.Encode([]rune(before))))
		send(edit, 0xb1, uintptr(start), uintptr(start+uint32(len(utf16.Encode([]rune(sel))))))
	}
	u("SetFocus", edit)
	updateMetrics()
}
func reload() error {
	a, e := notes(root)
	if e != nil {
		return e
	}
	ns = a
	edges = links(ns)
	refreshBrain()
	cachedTasks = collectTasks(ns)
	folders = vaultFolders(root)
	current = -1
	for j, n := range ns {
		if n.Path == currentPath {
			current = j
			break
		}
	}
	rebuildKnowledgeGraph()
	fillList()
	return nil
}
func dirty() bool {
	return editorText() != savedText || (currentPath == "" && strings.TrimSpace(text(title)) != "" && text(title) != "Untitled")
}
func confirmDirty() bool {
	if !dirty() {
		return true
	}
	switch msg("Save changes to this note before continuing?", MB_YESNOCANCEL|0x20) {
	case IDYES:
		return save()
	case IDNO:
		return true
	}
	return false
}
func exitPreview() {
	if preview {
		preview = false
		send(edit, 0xcf, 0, 0)
		setEditor(draft)
		setText(controls[idPreview], "Preview")
		updateMetrics()
	}
}
func showNote(j int) {
	if j < 0 || j >= len(ns) {
		return
	}
	setDashboard(false)
	exitPreview()
	historyMode = false
	current = j
	currentPath = ns[j].Path
	savedText = norm(ns[j].Text)
	setText(title, ns[j].Title)
	send(title, 0xcf, 1, 0)
	setEditor(savedText)
	draftFolder = ""
	selectedFolder = filepath.ToSlash(filepath.Dir(currentPath))
	if selectedFolder == "." {
		selectedFolder = ""
	}
	expandNoteFolders(ns[j].Title)
	fillList()
	recordVisit(currentPath)
	refreshGraphSelection()
	stat("Saved on this computer")
	rememberPrefs()
}
func openNote(j int) {
	if j < 0 || j >= len(ns) {
		return
	}
	target := ns[j].Path
	if confirmDirty() {
		for k, n := range ns {
			if n.Path == target {
				showNote(k)
				return
			}
		}
	} else {
		fillList()
	}
}
func newNote() {
	if !confirmDirty() {
		return
	}
	setDashboard(false)
	exitPreview()
	historyMode = false
	draftFolder = selectedFolder
	current = -1
	currentPath = ""
	savedText = ""
	send(title, 0xcf, 0, 0)
	setText(title, "Untitled")
	setEditor("")
	fillList()
	u("SetFocus", title)
	send(title, 0xb1, 0, ^uintptr(0))
	refreshGraphSelection()
	stat("Give your note a title, write, then Save")
}
func save() bool {
	if root == "" {
		msg("Open a writable vault before saving.", 0x30)
		return false
	}
	body := editorText()
	path := currentPath
	if path == "" {
		var e error
		name := text(title)
		if draftFolder != "" && !strings.ContainsAny(name, "/\\") {
			name = draftFolder + "/" + name
		}
		path, e = validNotePath(name)
		if e != nil {
			fail(e)
			return false
		}
		if _, e = os.Stat(filepath.Join(notesDir(root), path)); !os.IsNotExist(e) {
			msg("A note with this name already exists. Choose a different title.", 0x30)
			return false
		}
	}
	if currentPath != "" {
		if e := checkDiskVersion(root, path, savedText); e != nil {
			fail(e)
			return false
		}
	}
	if e := ensureNoteParents(root, path); e != nil {
		fail(e)
		return false
	}
	if e := saveNote(root, path, body); e != nil {
		fail(e)
		return false
	}
	currentPath = path
	savedText = body
	historyMode = false
	send(title, 0xcf, 1, 0)
	if e := reload(); e != nil {
		fail(e)
		return false
	}
	if current >= 0 {
		setText(title, ns[current].Title)
	}
	recordVisit(path)
	selectedFolder = filepath.ToSlash(filepath.Dir(path))
	if selectedFolder == "." {
		selectedFolder = ""
	}
	expandNoteFolders(strings.TrimSuffix(filepath.ToSlash(path), ".md"))
	fillList()
	stat("Saved to disk: " + path)
	invalidateDashboard()
	rememberPrefs()
	return true
}
func chooseFolder(prompt string) string {
	type BI struct {
		Owner, Root, Display uintptr
		Title                *uint16
		Flags                uint32
		Callback, Param      uintptr
		Image                int32
	}
	b := make([]uint16, 260)
	v := BI{Owner: hwnd, Display: p(unsafe.Pointer(&b[0])), Title: w(prompt), Flags: 0x41}
	a := call(shell, "SHBrowseForFolderW", p(unsafe.Pointer(&v)))
	if a == 0 {
		return ""
	}
	defer call(ole, "CoTaskMemFree", a)
	buf := make([]uint16, 32768)
	if call(shell, "SHGetPathFromIDListW", a, p(unsafe.Pointer(&buf[0]))) == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

type OFN struct {
	Size                 uint32
	Owner, Instance      uintptr
	Filter, Custom       *uint16
	MaxCust, FilterIndex uint32
	File                 *uint16
	MaxFile              uint32
	FileTitle            *uint16
	MaxTitle             uint32
	Initial, Title       *uint16
	Flags                uint32
	Offset, Ext          uint16
	DefExt               *uint16
	Cust, Hook           uintptr
	Template             *uint16
	Reserved             uintptr
	Res2, FlagsEx        uint32
}

func fileDialog(saving bool, filter, def, initial string) string {
	b := make([]uint16, 32768)
	copy(b, utf16.Encode([]rune(initial)))
	f := utf16.Encode([]rune(filter + "\x00"))
	v := OFN{Owner: hwnd, Filter: &f[0], FilterIndex: 1, File: &b[0], MaxFile: uint32(len(b)), Flags: 0x80000 | 0x800 | 0x8, DefExt: w(def)}
	v.Size = uint32(unsafe.Sizeof(v))
	fn := "GetOpenFileNameW"
	if saving {
		fn = "GetSaveFileNameW"
		v.Flags |= 2
	} else {
		v.Flags |= 0x1000
	}
	if call(comdlg, fn, p(unsafe.Pointer(&v))) == 0 {
		return ""
	}
	return syscall.UTF16ToString(b)
}
func openVault(s string) {
	openVaultChecked(s)
}
func openVaultChecked(s string) bool {
	if s == "" {
		return false
	}
	a, e := filepath.Abs(s)
	if e != nil {
		fail(e)
		return false
	}
	if e = initVault(a); e != nil {
		fail(e)
		return false
	}
	loaded, e := notes(a)
	if e != nil {
		fail(e)
		return false
	}
	stopBrowserMemory()
	root = a
	prefs.ActiveVault = a
	prefs.RecentVaults = recentVaults(prefs.RecentVaults, a)
	visits = nil
	visitIndex = -1
	selectedFolder = ""
	draftFolder = ""
	forceModel = nil
	forceNames = nil
	folders = vaultFolders(root)
	currentPath = ""
	current = -1
	savedText = ""
	historyMode = false
	exitPreview()
	setEditor("")
	setText(title, "")
	setText(pathLabel, "Vault: "+filepath.Base(root))
	ns = loaded
	edges = links(ns)
	refreshBrain()
	cachedTasks = collectTasks(ns)
	rebuildKnowledgeGraph()
	setText(search, "")
	fillList()
	j := -1
	last := prefs.LastNotes[vaultKey(appDir, root)]
	for k, n := range ns {
		if n.Path == last {
			j = k
			break
		}
	}
	if j < 0 {
		j = findNote(ns, "Home")
	}
	if j < 0 && len(ns) > 0 {
		j = 0
	}
	if j >= 0 {
		showNote(j)
	} else {
		newNote()
	}
	rememberPrefs()
	return true
}
func clipboard(s string) {
	if u("OpenClipboard", hwnd) == 0 {
		msg("Clipboard unavailable. Try again.", 0x30)
		return
	}
	defer u("CloseClipboard")
	u("EmptyClipboard")
	b := utf16.Encode([]rune(strings.ReplaceAll(s, "\x00", "")))
	b = append(b, 0)
	h := call(kernel, "GlobalAlloc", 2, uintptr(len(b)*2))
	if h == 0 {
		return
	}
	v := call(kernel, "GlobalLock", h)
	if v == 0 {
		call(kernel, "GlobalFree", h)
		return
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(v)), len(b)), b)
	call(kernel, "GlobalUnlock", h)
	if u("SetClipboardData", 13, h) == 0 {
		call(kernel, "GlobalFree", h)
		return
	}
	stat("Copied to clipboard — paste into a new ChatGPT conversation")
}
func copyContext(all bool) {
	s := "Read this portable checkpoint as working context. Verify current state; do not assume attachments or original chat are restored.\n\n# " + text(title) + "\n\n" + editorText()
	if all {
		seen := map[int]bool{current: true}
		for _, name := range []string{"AI preferences", "ACI lab helper"} {
			j := findNote(ns, name)
			if j >= 0 && !seen[j] {
				seen[j] = true
				s += "\n\n---\n# " + ns[j].Title + "\n\n" + ns[j].Text
			}
		}
		index := newNoteIndex(ns)
		for _, ref := range noteReferences(editorText()) {
			j := index.Resolve(current, ref.Target)
			if j >= 0 && !seen[j] {
				seen[j] = true
				s += "\n\n---\n# " + ns[j].Title + "\n\n" + ns[j].Text
			}
		}
	}
	clipboard(s)
}
func attach() {
	if currentPath == "" && !save() {
		return
	}
	f := fileDialog(false, "All files\x00*.*\x00", "", "")
	if f == "" {
		return
	}
	dest, e := importAttachment(root, f)
	if e != nil {
		fail(e)
		return
	}
	link, e := attachmentMarkdown(filepath.Join(notesDir(root), currentPath), dest)
	if e != nil {
		fail(e)
		return
	}
	exitPreview()
	setEditor(editorText() + "\n\n" + link + "\n")
	stat("Attachment copied; save the note to keep its link")
}
func history() {
	if currentPath == "" {
		stat("Save the note first")
		return
	}
	if historyMode {
		historyMode = false
		fillList()
		return
	}
	if !confirmDirty() {
		return
	}
	a, e := os.ReadDir(revisionDir(root, currentPath))
	if e != nil && !os.IsNotExist(e) {
		fail(e)
		return
	}
	historyMode = true
	historyFiles = nil
	busy = true
	send(list, LB_RESETCONTENT, 0, 0)
	for j := len(a) - 1; j >= 0; j-- {
		if !a[j].IsDir() {
			historyFiles = append(historyFiles, a[j].Name())
			send(list, LB_ADDSTRING, 0, ptr(w(a[j].Name())))
		}
	}
	setText(sideLabel, fmt.Sprintf("History  ·  %d versions", len(historyFiles)))
	setText(sideHint, "Esc returns to your notes")
	setText(controls[idHistory], "Back to notes")
	busy = false
	stat("History: double-click a revision to load it as a draft; Save commits it")
}
func handle(id, code int) {
	if handleViewCommand(id) || handleVaultCommand(id) || handleGraphCommand(id, code) || handleNavigationCommand(id, code) {
		return
	}
	switch id {
	case idBrowserMemory:
		openBrowserMemory()
	case idStopBrowserMemory:
		stopBrowserMemory()
		stat("Browser Companion stopped")
	case idMarkCapture:
		markCurrentCapture()
	case idCapture:
		captureQuick(false)
	case idCaptureTask:
		captureQuick(true)
	case idInbox:
		openBrainReview("inbox")
	case idReviewNotes:
		openBrainReview("review")
	case idAI:
		openAI()
	case idAISettings:
		openAI()
		aiPage(true)
	case idNoteMenu:
		noteMenu()
	case idFormat:
		prefs.ShowFormatting = !prefs.ShowFormatting
		layout()
		rememberPrefs()
	case idStartHome:
		prefs.StartHome = !prefs.StartHome
		rememberPrefs()
		stat("Startup view updated")
	case idSearchCopy:
		copySearchContext()
	case idHelp:
		quickGuide()
	case idOverview, idTasks, idCalendar, idTemplates:
		setHomeSection(id - idOverview)
	case idHome:
		setDashboard(true)
	case idEditor:
		setDashboard(false)
	case idClear:
		setText(search, "")
		u("SetFocus", search)
	case idLinks:
		if homeMode {
			setDashboard(false)
		}
		linksMode = !linksMode
		focusMode = false
		updateView()
		rememberPrefs()
	case idLinkList:
		if code == 2 {
			k := int(send(linkList, LB_GETCURSEL, 0, 0))
			if k >= 0 && k < len(linkRows) {
				j := linkRows[k].Target
				if j >= 0 && j != current {
					openNote(j)
				} else if j < 0 {
					followReference(strings.TrimPrefix(linkRows[k].Label, "MISSING  ·  "))
				}
			}
		}
	case idMono:
		prefs.MonoEditor = !prefs.MonoEditor
		changeFont(0)
	case idFontUp:
		changeFont(1)
	case idFontDown:
		changeFont(-1)
	case idBold:
		formatSelection("**", "**")
	case idHeading:
		formatSelection("## ", "")
	case idBullet:
		formatSelection("- ", "")
	case idInsertLink:
		insertNoteLink(false)
	case idSearch:
		if code == EN_CHANGE && !busy {
			historyMode = false
			fillList()
		}
	case idList:
		if busy {
			return
		}
		k := int(send(list, LB_GETCURSEL, 0, 0))
		if k < 0 {
			return
		}
		if historyMode {
			if code == 2 && k < len(historyFiles) {
				if !confirmDirty() {
					return
				}
				b, e := os.ReadFile(filepath.Join(revisionDir(root, currentPath), historyFiles[k]))
				if e != nil {
					fail(e)
					return
				}
				exitPreview()
				setEditor(string(b))
				stat("Revision loaded as draft; Save to restore, or Refresh to discard")
			}
		} else {
			selectExplorer(k, code)
		}
	case idTitle:
		if code == EN_CHANGE && !busy {
			updateMetrics()
		}
	case idEdit:
		if code == EN_CHANGE && !busy && !preview {
			stat("Unsaved changes · Ctrl+S to save")
		}
	case idVaultMenu:
		vaultMenu()
	case idFocus:
		if homeMode {
			setDashboard(false)
		}
		if focusMode {
			var r Rect
			u("GetClientRect", hwnd, p(unsafe.Pointer(&r)))
			if int(r.R)*96/dpi < 1160 {
				stat("Maximize the window to show the graph beside your note")
				return
			}
		}
		focusMode = !focusMode
		updateView()
		rememberPrefs()
		u("SetFocus", edit)
	case idOpen:
		if confirmDirty() {
			v := chooseFolder("Choose an existing Second Memory vault folder")
			if v != "" {
				openVault(v)
			}
		}
	case idNew:
		newNote()
	case idSave:
		save()
	case idImport:
		if !confirmDirty() {
			return
		}
		f := fileDialog(false, "Markdown and text\x00*.md;*.txt\x00All files\x00*.*\x00", "", "")
		if f == "" {
			return
		}
		b, e := os.ReadFile(f)
		if e != nil {
			fail(e)
			return
		}
		setDashboard(false)
		exitPreview()
		current = -1
		currentPath = ""
		savedText = ""
		historyMode = false
		send(title, 0xcf, 0, 0)
		setText(title, strings.TrimSuffix(filepath.Base(f), filepath.Ext(f)))
		setEditor(string(b))
		fillList()
		stat("Imported as draft — choose a title and Save")
	case idAttach:
		setDashboard(false)
		attach()
	case idFiles:
		call(shell, "ShellExecuteW", hwnd, ptr(w("open")), ptr(w(filepath.Join(root, "attachments"))), 0, 0, 1)
	case idHistory:
		setDashboard(false)
		history()
	case idBackup:
		if !confirmDirty() {
			return
		}
		f := fileDialog(true, "ZIP backup\x00*.zip\x00", "zip", "SecondMemory-"+time.Now().Format("20060102-150405")+".zip")
		if f != "" {
			if e := backup(root, f); e != nil {
				fail(e)
			} else {
				stat("Backup saved: " + f)
			}
		}
	case idRestore:
		if !confirmDirty() {
			return
		}
		f := fileDialog(false, "ZIP backup\x00*.zip\x00", "zip", "")
		if f == "" {
			return
		}
		parent := chooseFolder("Choose parent folder for a NEW restored vault")
		if parent == "" {
			return
		}
		dest := filepath.Join(parent, "RestoredVault-"+time.Now().Format("20060102-150405"))
		if e := restore(f, dest); e != nil {
			fail(e)
		} else {
			openVault(dest)
			stat("Restored into new vault: " + dest)
		}
	case idCopy:
		setDashboard(false)
		copyContext(false)
	case idCopyAll:
		setDashboard(false)
		copyContext(true)
	case idRefresh:
		if confirmDirty() {
			historyMode = false
			if e := reload(); e != nil {
				fail(e)
				return
			}
			if current >= 0 {
				showNote(current)
			} else if len(ns) > 0 {
				showNote(0)
			} else {
				newNote()
			}
		}
	case idTheme:
		dark = !dark
		updateTheme()
		rememberPrefs()
	case idLocal:
		if homeMode {
			setGraphView()
		}
		local = !local
		fitGraph()
		refreshGraphSelection()
		layout()
		rememberPrefs()
	case idReset:
		fitGraph()
	case idPreview:
		if preview {
			exitPreview()
			return
		}
		draft = editorText()
		preview = true
		s := draft
		var a []string
		for _, line := range strings.Split(s, "\n") {
			line = strings.TrimLeft(line, "#")
			line = strings.ReplaceAll(line, "**", "")
			line = strings.ReplaceAll(line, "`", "")
			a = append(a, line)
		}
		setEditor(strings.Join(a, "\n"))
		send(edit, 0xcf, 1, 0)
		setText(controls[idPreview], "Edit note")
		stat("Basic text preview — click Edit note to return")
	}
}
func vaultMenu() { showWorkspaceMenu() }

func drawText(dc uintptr, x, y int, s string, c uintptr) {
	g("SetTextColor", dc, c)
	b := utf16.Encode([]rune(s))
	if len(b) > 0 {
		g("TextOutW", dc, i(x), i(y), p(unsafe.Pointer(&b[0])), uintptr(len(b)))
	}
}
func trackMouseLeave(h uintptr) bool {
	type track struct {
		Size, Flags uint32
		H           uintptr
		Hover       uint32
	}
	v := track{Flags: 2, H: h}
	v.Size = uint32(unsafe.Sizeof(v))
	return u("TrackMouseEvent", p(unsafe.Pointer(&v))) != 0
}
func xy(l uintptr) Point { return Point{int32(int16(l & 0xffff)), int32(int16((l >> 16) & 0xffff))} }

type DrawItem struct {
	Type, ID, Item, Action, State uint32
	H, DC                         uintptr
	R                             Rect
	Data                          uintptr
}

func fill(dc uintptr, r Rect, c uintptr) {
	b := g("CreateSolidBrush", c)
	u("FillRect", dc, p(unsafe.Pointer(&r)), b)
	g("DeleteObject", b)
}
func rounded(dc uintptr, r Rect, c, border uintptr, radius int) {
	if r.R <= r.L || r.B <= r.T {
		return
	}
	brush := g("CreateSolidBrush", c)
	pen := g("CreatePen", 0, 1, border)
	ob := g("SelectObject", dc, brush)
	op := g("SelectObject", dc, pen)
	g("RoundRect", dc, i(int(r.L)), i(int(r.T)), i(int(r.R)), i(int(r.B)), i(scale(radius*2)), i(scale(radius*2)))
	g("SelectObject", dc, ob)
	g("SelectObject", dc, op)
	g("DeleteObject", brush)
	g("DeleteObject", pen)
}
func frame(dc uintptr, r Rect, c uintptr) {
	b := g("CreateSolidBrush", c)
	u("FrameRect", dc, p(unsafe.Pointer(&r)), b)
	g("DeleteObject", b)
}
func drawLabel(dc uintptr, s string, r Rect, c uintptr, flags uintptr) {
	g("SetTextColor", dc, c)
	g("SetBkMode", dc, 1)
	u("DrawTextW", dc, ptr(w(s)), ^uintptr(0), p(unsafe.Pointer(&r)), flags|0x800)
}
func drawItem(d *DrawItem) {
	bg, panel, fg, accent := colors()
	if d.Type == 4 { // owner-drawn button
		bc := panel
		tc := fg
		border := lineColor()
		primary := d.ID == idNew || d.ID == idSave || d.ID == aSend || d.ID == aSave
		if (d.ID == idHome && homeMode) || (d.ID == idEditor && !homeMode && !graphMode) || (d.ID == idGraph && graphMode) || (d.ID == aSettings && aiSettingsPage) || (d.ID == aAssistant && !aiSettingsPage) || (d.ID >= idOverview && d.ID <= idTemplates && int(d.ID)-idOverview == homeSection) {
			bc = selectionColor()
			border = bc
			tc = accent
		}
		if primary {
			bc = accent
			border = accent
			if dark {
				tc = rgb(18, 22, 31)
			} else {
				tc = rgb(255, 255, 255)
			}
		}
		if d.H == hoverButton && !primary {
			bc = raisedColor()
			border = accent
		}
		if d.State&4 != 0 {
			bc = panel
			tc = muted()
			border = lineColor()
		}
		if d.State&1 != 0 {
			bc = lineColor()
			tc = fg
		}
		fill(d.DC, d.R, bg)
		if d.ID == idNew || d.ID == idSave || d.ID == idNoteMenu || (d.ID >= idOverview && d.ID <= idTemplates) || d.ID == idClear || d.ID == idPreview || d.ID == idBold || d.ID == idHeading || d.ID == idBullet || d.ID == idInsertLink || d.ID == idLinks || d.ID == idLocal || d.ID == idReset {
			fill(d.DC, d.R, panel)
		}
		rounded(d.DC, d.R, bc, border, 8)
		old := g("SelectObject", d.DC, font)
		drawLabel(d.DC, text(d.H), d.R, tc, 0x1|0x4|0x20|0x8000)
		g("SelectObject", d.DC, old)
		if d.State&0x10 != 0 {
			r := d.R
			r.L += 3
			r.T += 3
			r.R -= 3
			r.B -= 3
			u("DrawFocusRect", d.DC, p(unsafe.Pointer(&r)))
		}
	} else if d.Type == 2 { // note and revision list
		fill(d.DC, d.R, panel)
		if d.Item == 0xffffffff {
			return
		}
		l := send(d.H, 0x18a, uintptr(d.Item), 0)
		if l == ^uintptr(0) || l > 65535 {
			return
		}
		buf := make([]uint16, l+1)
		send(d.H, 0x189, uintptr(d.Item), p(unsafe.Pointer(&buf[0])))
		name := syscall.UTF16ToString(buf)
		r := d.R
		r.L += int32(scale(4))
		r.R -= int32(scale(4))
		r.T += int32(scale(2))
		r.B -= int32(scale(2))
		if d.State&1 != 0 {
			rounded(d.DC, r, selectionColor(), selectionColor(), 7)
			fg = accent
		}
		r.L += int32(scale(11))
		r.R -= int32(scale(5))
		old := g("SelectObject", d.DC, font)
		if !drawExplorerRow(d, name, r, fg) {
			drawLabel(d.DC, name, r, fg, 0x4|0x20|0x8000)
		}
		g("SelectObject", d.DC, old)
		if d.State&0x10 != 0 {
			u("DrawFocusRect", d.DC, p(unsafe.Pointer(&r)))
		}
	}
}
func mainProc(h uintptr, m uint32, wv, lv uintptr) uintptr {
	switch m {
	case 0x24: // WM_GETMINMAXINFO: keep the writing pane and navigation usable
		type MMI struct{ Reserved, MaxSize, MaxPos, MinTrack, MaxTrack Point }
		v := (*MMI)(unsafe.Pointer(lv))
		v.MinTrack = Point{int32(scale(680)), int32(scale(500))}
		return 0
	case 0x2b:
		drawItem((*DrawItem)(unsafe.Pointer(lv)))
		return 1
	case 0x2c: // WM_MEASUREITEM (listbox)
		type Measure struct {
			Type, ID, Item, Width, Height uint32
			Data                          uintptr
		}
		v := (*Measure)(unsafe.Pointer(lv))
		if v.Type == 2 {
			v.Height = uint32(scale(52))
			return 1
		}
	case WM_SIZE:
		if edit != 0 {
			layout()
			redraw()
		}
		return 0
	case WM_COMMAND:
		handle(int(wv&0xffff), int((wv>>16)&0xffff))
		return 0
	case WM_CTLCOLOREDIT, WM_CTLCOLORLISTBOX, WM_CTLCOLORSTATIC:
		bg, panel, fg, _ := colors()
		if lv == search || lv == graphFilter {
			g("SetTextColor", wv, fg)
			g("SetBkColor", wv, raisedColor())
			return searchBrush
		}
		if lv == brand || lv == tagline || lv == pathLabel || lv == status {
			if lv != brand {
				fg = muted()
			}
			g("SetTextColor", wv, fg)
			g("SetBkColor", wv, bg)
			return bgBrush
		}
		if lv == metrics || lv == sideHint || lv == graphHint || lv == editorLabel {
			fg = muted()
		}
		g("SetTextColor", wv, fg)
		g("SetBkColor", wv, panel)
		return brush
	case WM_ERASEBKGND:
		var r Rect
		u("GetClientRect", h, p(unsafe.Pointer(&r)))
		bg, _, _, _ := colors()
		b := g("CreateSolidBrush", bg)
		u("FillRect", wv, p(unsafe.Pointer(&r)), b)
		g("DeleteObject", b)
		_, panel, _, _ := colors()
		for _, r := range panelRects {
			rounded(wv, r, panel, lineColor(), 12)
		}
		if brandIcon != 0 {
			u("DrawIconEx", wv, i(scale(20)), i(scale(12)), brandIcon, i(scale(36)), i(scale(36)), 0, 0, 3)
		}
		return 1
	case WM_CLOSE:
		if confirmDirty() {
			rememberPrefs()
			u("DestroyWindow", h)
		}
		return 0
	case WM_DESTROY:
		stopBrowserMemory()
		u("PostQuitMessage", 0)
		return 0
	}
	return u("DefWindowProcW", h, uintptr(m), wv, lv)
}
func register(name string, cb uintptr) {
	v := WC{Style: 3, Proc: cb, Instance: call(kernel, "GetModuleHandleW", 0), Cursor: u("LoadCursorW", 0, 32512), Icon: brandIcon, Name: w(name)}
	if u("RegisterClassW", p(unsafe.Pointer(&v))) == 0 {
		panic("Could not register window class")
	}
}
func makeFont(face string, height, weight int) uintptr {
	return g("CreateFontW", i(-scale(height)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, ptr(w(face)))
}
func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	call(ole, "CoInitializeEx", 0, 2)
	defer call(ole, "CoUninitialize")
	call(user, "SetProcessDPIAware")
	screen := u("GetDC", 0)
	if screen != 0 {
		n := int(g("GetDeviceCaps", screen, 88))
		if n >= 96 && n <= 384 {
			dpi = n
		}
		u("ReleaseDC", 0, screen)
	}
	font = makeFont("Segoe UI", 15, 400)
	exe, e := os.Executable()
	if e != nil {
		return
	}
	appDir = filepath.Dir(exe)
	prefsPath = filepath.Join(appDir, "SecondMemory.settings.json")
	prefs = readPrefs(prefsPath)
	dark = !prefs.Light
	focusMode = prefs.Focus
	linksMode = prefs.Links
	editorSize = prefs.FontSize
	mono = makeFont(editorFace(), editorSize, 400)
	headingFont = makeFont("Segoe UI", 24, 600)
	brandFont = makeFont("Segoe UI", 18, 600)
	loadBrandIcon()
	smallFont = makeFont("Segoe UI", 13, 400)
	register("SecondMemoryNative", syscall.NewCallback(mainProc))
	register("SecondMemoryGraph", syscall.NewCallback(graphProc))
	register("SecondMemoryDashboard", syscall.NewCallback(dashboardProc))
	registerAI()
	registerKnowledgeWindows()
	registerViewWindows()
	// Start within the usable desktop, including taskbar and system scaling.
	var work Rect
	u("SystemParametersInfoW", 0x30, 0, p(unsafe.Pointer(&work)), 0)
	width, height := min(scale(1180), int(work.R-work.L)), min(scale(800), int(work.B-work.T))
	if width <= 0 || height <= 0 {
		width, height = scale(1250), scale(800)
	}
	hwnd = u("CreateWindowExW", 0, ptr(w("SecondMemoryNative")), ptr(w("Second Memory  |  Second Brain Edition 12")), 0x00CF0000|0x02000000, i(int(work.L)+max(0, (int(work.R-work.L)-width)/2)), i(int(work.T)+max(0, (int(work.B-work.T)-height)/2)), i(width), i(height), 0, 0, call(kernel, "GetModuleHandleW", 0), 0)
	if hwnd == 0 {
		panic("Could not create main window")
	}
	for _, v := range []struct {
		id int
		t  string
	}{{idHome, "Home"}, {idEditor, "Notes"}, {idGraph, "Graph"}, {idGraphOptions, "Options"}, {idFolder, "Folder"}, {idBack, "‹"}, {idForward, "›"}, {idAI, "Ask AI"}, {idVaultMenu, "More  ▾"}, {idNew, "+ New"}, {idSave, "Save"}, {idNoteMenu, "Note  ▾"}, {idOverview, "Overview"}, {idTasks, "Tasks"}, {idCalendar, "Calendar"}, {idTemplates, "Templates"}, {idImport, "Import"}, {idAttach, "Attach"}, {idHistory, "History"}, {idCopy, "Copy AI"}, {idCopyAll, "Copy context"}, {idTheme, "Light mode"}, {idFocus, "Focus mode"}, {idPreview, "Preview"}, {idLocal, "Global graph"}, {idReset, "Reset view"}, {idLinks, "Links"}, {idClear, "×"}, {idBold, "Bold"}, {idHeading, "Heading"}, {idBullet, "Bullet"}, {idInsertLink, "Link"}} {
		controls[v.id] = create("BUTTON", v.t, WS_TABSTOP|0xb, v.id, hwnd)
	}
	brand = create("STATIC", "Second Memory", 0, 0, hwnd)
	send(brand, WM_SETFONT, brandFont, 1)
	tagline = create("STATIC", "Personal workspace", 0, 0, hwnd)
	send(tagline, WM_SETFONT, smallFont, 1)
	pathLabel = create("STATIC", "VAULT", 0x4000, 0, hwnd)
	search = create("EDIT", "", WS_TABSTOP|128, idSearch, hwnd)
	send(search, 0x1501, 1, ptr(w("Search notes")))
	sideLabel = create("STATIC", "NOTES", 0, 0, hwnd)
	sideHint = create("STATIC", "Ctrl+F to find a note", 0, 0, hwnd)
	send(sideHint, WM_SETFONT, smallFont, 1)
	list = create("LISTBOX", "", WS_VSCROLL|WS_TABSTOP|LBS_NOTIFY|0x10|0x40|0x100, idList, hwnd)
	send(list, 0x1a0, 0, uintptr(scale(52)))
	editorLabel = create("STATIC", "MARKDOWN EDITOR", 0x4000, 0, hwnd)
	send(editorLabel, WM_SETFONT, smallFont, 1)
	title = create("EDIT", "", WS_TABSTOP|128, idTitle, hwnd)
	send(title, WM_SETFONT, headingFont, 1)
	edit = create("EDIT", "", WS_VSCROLL|WS_TABSTOP|ES_MULTILINE|ES_AUTOVSCROLL|ES_WANTRETURN, idEdit, hwnd)
	send(edit, WM_SETFONT, mono, 1)
	send(edit, 0xc5, 0x7ffffffe, 0)
	margin := uintptr(scale(8))
	send(edit, 0xd3, 3, margin|(margin<<16))
	send(search, 0xd3, 3, margin|(margin<<16))
	metrics = create("STATIC", "", 0, 0, hwnd)
	send(metrics, WM_SETFONT, smallFont, 1)
	graphLabel = create("STATIC", "KNOWLEDGE GRAPH", 0, 0, hwnd)
	graph = create("SecondMemoryGraph", "", WS_TABSTOP, 0, hwnd)
	linkList = create("LISTBOX", "", WS_VSCROLL|WS_TABSTOP|LBS_NOTIFY|0x10|0x40|0x100, idLinkList, hwnd)
	send(linkList, 0x1a0, 0, uintptr(scale(34)))
	graphHint = create("STATIC", "Click a node · Drag to pan · Scroll", 0, 0, hwnd)
	send(graphHint, WM_SETFONT, smallFont, 1)
	send(graphLabel, WM_SETFONT, smallFont, 1)
	send(sideLabel, WM_SETFONT, smallFont, 1)
	send(pathLabel, WM_SETFONT, smallFont, 1)
	status = create("STATIC", "Ready", 0x4000, 0, hwnd)
	send(status, WM_SETFONT, smallFont, 1)
	graphFilter = create("EDIT", "", WS_TABSTOP|128, idGraphFilter, hwnd)
	send(graphFilter, 0x1501, 1, ptr(w("Filter: text · path:Work · tag:research")))
	send(graphFilter, 0xd3, 3, margin|(margin<<16))
	graphLegend = create("SecondMemoryGraphLegend", "", 0, 0, hwnd)
	graphDetails = create("STATIC", "NOTE CONNECTIONS", 0, 0, hwnd)
	send(graphDetails, WM_SETFONT, smallFont, 1)
	dashboard = create("SecondMemoryDashboard", "", WS_TABSTOP, 0, hwnd)
	show(dashboard, false)
	startView := prefs.LastView
	if prefs.Graph != nil {
		graphOpts = sanitizeGraphOptions(*prefs.Graph)
	}
	setText(graphFilter, graphOpts.Filter)
	updateTheme()
	updateView()
	initialVault := prefs.ActiveVault
	if initialVault == "" || !regularDir(initialVault) {
		initialVault = filepath.Join(appDir, "Vault")
	}
	if !openVaultChecked(initialVault) && initialVault != filepath.Join(appDir, "Vault") {
		openVault(filepath.Join(appDir, "Vault"))
	}
	if prefs.StartHome || startView == "home" {
		setDashboard(true)
	} else if startView == "notes" {
		setDashboard(false)
	} else {
		setGraphView()
	}
	u("ShowWindow", hwnd, 5)
	graphTimerState()
	u("UpdateWindow", hwnd)
	if graphMode {
		u("SetFocus", graph)
	} else if homeMode {
		u("SetFocus", dashboard)
	} else {
		u("SetFocus", edit)
	}
	var msg Msg
	for {
		r := u("GetMessageW", p(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if aiHandleMessage(&msg) {
			continue
		}
		if navigationMessage(&msg) {
			continue
		}
		if msg.M == WM_MOUSEMOVE {
			candidate := uintptr(0)
			for _, b := range controls {
				if msg.H == b {
					candidate = b
					break
				}
			}
			if candidate != hoverButton {
				old := hoverButton
				hoverButton = candidate
				if old != 0 {
					u("InvalidateRect", old, 0, 0)
				}
				if candidate != 0 {
					trackMouseLeave(candidate)
					u("InvalidateRect", candidate, 0, 0)
				}
			}
		} else if msg.M == 0x2A3 && msg.H == hoverButton {
			old := hoverButton
			hoverButton = 0
			u("InvalidateRect", old, 0, 0)
		}
		if msg.M == 0x100 && msg.W == 81 && u("GetKeyState", 0x11)&0x8000 != 0 {
			if u("GetKeyState", 0x10)&0x8000 != 0 {
				captureQuick(true)
			} else {
				captureQuick(false)
			}
			continue
		}
		if msg.M == 0x100 && msg.W == 112 {
			quickGuide()
			continue
		}
		if msg.M == 0x100 && msg.W == 27 && historyMode {
			historyMode = false
			fillList()
			stat("Your notes")
			continue
		}
		if msg.M == 0x100 && (msg.W == 13 || msg.W == 32) && isMainButton(msg.H) {
			handle(int(u("GetDlgCtrlID", msg.H)), 0)
			continue
		}
		if msg.M == 0x100 && u("GetKeyState", 0x11)&0x8000 != 0 && msg.W == 73 {
			openAI()
			continue
		}
		if msg.M == 0x100 && u("GetKeyState", 0x11)&0x8000 != 0 && msg.W == 72 {
			setDashboard(!homeMode)
			continue
		}
		if msg.M == 0x100 && u("GetKeyState", 0x11)&0x8000 != 0 && msg.W == 70 {
			u("SetFocus", search)
			send(search, 0xb1, 0, ^uintptr(0))
			continue
		}
		if msg.M == 0x100 && u("GetKeyState", 0x11)&0x8000 != 0 && msg.W == 71 {
			if graphMode {
				setDashboard(false)
			} else {
				setGraphView()
			}
			continue
		}
		if msg.M == 0x100 && u("GetKeyState", 0x11)&0x8000 != 0 && msg.W == 83 {
			save()
			continue
		}
		if msg.M == 0x100 && u("GetKeyState", 0x11)&0x8000 != 0 && msg.W == 78 {
			newNote()
			continue
		}
		if msg.M == 0x100 && msg.H == search {
			if msg.W == 13 && len(shown) > 0 {
				if shown[0] != current || homeMode || graphMode {
					openNote(shown[0])
				}
				u("SetFocus", edit)
				continue
			}
			if msg.W == 27 {
				setText(search, "")
				continue
			}
		}
		if msg.M == 0x100 && u("GetKeyState", 0x11)&0x8000 != 0 {
			switch msg.W {
			case 187, 107:
				changeFont(1)
				continue
			case 189, 109:
				changeFont(-1)
				continue
			case 66:
				if msg.H == edit {
					formatSelection("**", "**")
					continue
				}
			}
		}
		if msg.M == 0x100 && msg.W == 9 && (msg.H != edit || u("GetKeyState", 0x11)&0x8000 != 0) {
			if focusNextControl(mainTabOrder(), u("GetKeyState", 0x10)&0x8000 != 0) {
				continue
			}
		}
		u("TranslateMessage", p(unsafe.Pointer(&msg)))
		u("DispatchMessageW", p(unsafe.Pointer(&msg)))
	}
	g("DeleteObject", font)
	g("DeleteObject", mono)
	g("DeleteObject", headingFont)
	g("DeleteObject", brandFont)
	g("DeleteObject", smallFont)
	if dashboardFont != 0 {
		g("DeleteObject", dashboardFont)
	}
	g("DeleteObject", brush)
	g("DeleteObject", bgBrush)
	g("DeleteObject", searchBrush)
	if dashSectionFont != 0 {
		g("DeleteObject", dashSectionFont)
	}
}
