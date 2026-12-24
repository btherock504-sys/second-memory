package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"
)

var dashboard uintptr
var homeMode bool
var homeSection int
var showCompletedTasks bool
var dashScroll, dashMax, dashSelected int
var calendarMonth time.Time
var dashHits []dashHit
var dashboardFont uintptr
var dashHover = -1
var dashHoverTracking bool
var dashSideScroll, dashSideMax, dashSideX, dashPaintScroll, dashViewHeight int
var dashPaintingSide bool
var dashSectionFont uintptr

type dashHit struct {
	r      Rect
	action func()
	side   bool
}

func invalidateDashboard() {
	if dashboard != 0 {
		u("InvalidateRect", dashboard, 0, 1)
	}
}
func setDashboard(on bool) {
	if dashboard == 0 {
		return
	}
	changed := on != homeMode || graphMode
	graphMode = false
	if on && !homeMode {
		dashScroll = 0
		dashSideScroll = 0
		dashSelected = -1
		dashHover = -1
		if historyMode {
			historyMode = false
			fillList()
		}
	}
	homeMode = on
	layout()
	for _, id := range []int{idHome, idEditor, idGraph} {
		u("InvalidateRect", controls[id], 0, 0)
	}
	if changed {
		if on {
			u("SetFocus", dashboard)
		} else {
			u("SetFocus", edit)
		}
	}
	rememberPrefs()
	invalidateDashboard()
}
func layoutDashboard(x, y, ww, hh int, graphVisible bool) {
	if dashboard == 0 {
		return
	}
	for _, h := range []uintptr{editorLabel, title, edit, metrics} {
		show(h, !homeMode && !graphMode)
	}
	for _, id := range []int{idBold, idHeading, idBullet, idInsertLink} {
		show(controls[id], !homeMode && !graphMode && prefs.ShowFormatting)
	}
	for j, id := range []int{idOverview, idTasks, idCalendar, idTemplates} {
		show(controls[id], homeMode)
		width := min(104, (ww-40-18)/4)
		move(controls[id], x+20+j*(width+6), y+15, width, 34)
	}
	if homeMode {
		move(dashboard, x+1, y+60, ww-2, hh-61)
	}
	show(dashboard, homeMode)
	invalidateDashboard()
}

func setHomeSection(section int) {
	homeSection = validHomeSection(section)
	dashScroll, dashSideScroll = 0, 0
	dashSelected, dashHover = -1, -1
	setDashboard(true)
	for _, id := range []int{idOverview, idTasks, idCalendar, idTemplates} {
		u("InvalidateRect", controls[id], 0, 0)
	}
	u("SetFocus", dashboard)
}

func openTemplate(name, body string) {
	if root == "" {
		msg("Open a writable vault first.", 0x30)
		return
	}
	if j := findNote(ns, name); j >= 0 {
		openNote(j)
		return
	}
	newPath, e := noteName(name)
	if e != nil {
		fail(e)
		return
	}
	if _, e = os.Stat(filepath.Join(notesDir(root), newPath)); !os.IsNotExist(e) {
		msg("This note already exists on disk. Refresh the vault first.", 0x30)
		return
	}
	if !confirmDirty() {
		return
	}
	setDashboard(false)
	exitPreview()
	historyMode = false
	current = -1
	currentPath = ""
	savedText = ""
	send(title, 0xcf, 0, 0)
	setText(title, name)
	draftFolder = ""
	setEditor(body)
	fillList()
	stat("Template ready — Save to add it to your vault")
	u("SetFocus", edit)
}
func openDaily(d time.Time) { name, body := dailyTemplate(d); openTemplate(name, body) }
func dashToggle(t taskItem) {
	if root == "" || t.Note < 0 || t.Note >= len(ns) {
		return
	}
	if dirty() {
		msg("Save or discard the open draft in the editor before changing tasks.", 0x30)
		return
	}
	n := ns[t.Note]
	raw, e := os.ReadFile(filepath.Join(notesDir(root), n.Path))
	if e != nil {
		fail(e)
		return
	}
	if string(raw) != n.Text {
		msg("This note changed on disk. Refresh before changing its task.", 0x30)
		return
	}
	body, e := toggleTask(n.Text, t)
	if e != nil {
		fail(e)
		return
	}
	if e = saveNote(root, n.Path, body); e != nil {
		fail(e)
		return
	}
	if e = reload(); e != nil {
		fail(e)
		return
	}
	if current >= 0 {
		savedText = norm(ns[current].Text)
		exitPreview()
		setEditor(savedText)
		updateMetrics()
	}
	stat("Task updated in " + n.Title)
	invalidateDashboard()
}
func dashRect(x, y, ww, hh int) Rect {
	return Rect{int32(scale(x)), int32(scale(y - dashPaintScroll)), int32(scale(x + ww)), int32(scale(y + hh - dashPaintScroll))}
}
func dashText(dc uintptr, s string, x, y, ww, hh int, f, c uintptr) {
	if ww <= 0 || hh <= 0 {
		return
	}
	r := dashRect(x, y, ww, hh)
	if !dashVisible(r) {
		return
	}
	old := g("SelectObject", dc, f)
	drawLabel(dc, s, r, c, 0x4|0x20|0x8000)
	g("SelectObject", dc, old)
}
func dashCard(dc uintptr, x, y, ww, hh int, c uintptr) {
	r := dashRect(x, y, ww, hh)
	if !dashVisible(r) {
		return
	}
	rounded(dc, r, c, lineColor(), 10)
}
func dashVisible(r Rect) bool { return r.B > 0 && r.T < int32(dashViewHeight) }
func dashAction(dc uintptr, x, y, ww, hh int, action func()) {
	r := dashRect(x, y, ww, hh)
	if dashVisible(r) && ((dashSelected == len(dashHits) && u("GetFocus") == dashboard) || dashHover == len(dashHits)) {
		_, _, _, accent := colors()
		// Outline only: avoid covering card text when hovered.
		old := g("SelectObject", dc, g("GetStockObject", 5))
		pen := g("CreatePen", 0, 1, accent)
		op := g("SelectObject", dc, pen)
		g("RoundRect", dc, i(int(r.L)), i(int(r.T)), i(int(r.R)), i(int(r.B)), i(scale(12)), i(scale(12)))
		g("SelectObject", dc, op)
		g("SelectObject", dc, old)
		g("DeleteObject", pen)
	}
	dashHits = append(dashHits, dashHit{r, action, dashPaintingSide})
}
func drawDashboard(h uintptr) {
	var ps Paint
	screen := u("BeginPaint", h, p(unsafe.Pointer(&ps)))
	defer u("EndPaint", h, p(unsafe.Pointer(&ps)))
	var r Rect
	u("GetClientRect", h, p(unsafe.Pointer(&r)))
	ww, hh := int(r.R)*96/dpi, int(r.B)*96/dpi
	if ww < 1 || hh < 1 {
		return
	}
	dc := screen
	mem := g("CreateCompatibleDC", screen)
	bmp := g("CreateCompatibleBitmap", screen, i(int(r.R)), i(int(r.B)))
	if mem != 0 && bmp != 0 {
		dc = mem
		old := g("SelectObject", mem, bmp)
		defer func() {
			g("BitBlt", screen, 0, 0, i(int(r.R)), i(int(r.B)), mem, 0, 0, 0xCC0020)
			g("SelectObject", mem, old)
			g("DeleteObject", bmp)
			g("DeleteDC", mem)
		}()
	} else {
		if bmp != 0 {
			g("DeleteObject", bmp)
		}
		if mem != 0 {
			g("DeleteDC", mem)
		}
	}
	_, panel, fg, accent := colors()
	fill(dc, r, panel)
	if ww < 100 || hh < 100 {
		return
	}
	dashHits = nil
	dashViewHeight = int(r.B)
	dashPaintingSide = false
	dashPaintScroll = dashScroll
	dashSideX, dashSideMax, dashSideScroll = 0, 0, 0
	if dashboardFont == 0 {
		dashboardFont = makeFont("Segoe UI", 28, 600)
		dashSectionFont = makeFont("Segoe UI", 16, 600)
	}
	now := time.Now()
	if calendarMonth.IsZero() {
		calendarMonth = now
	}
	content, cols := simpleHomeColumns(ww)
	pad := (ww - content) / 2
	y := 18
	title, subtitle := "Your second brain.", now.Format("Monday, January 2, 2006")
	switch homeSection {
	case homeTasks:
		title, subtitle = "Your tasks", "Tasks come from the checkboxes in your saved notes."
	case homeCalendar:
		title, subtitle = "Calendar", "Choose a day to open its daily note."
	case homeTemplates:
		title, subtitle = "Start with a template", "Open an existing hub or create a new note draft."
	}
	dashText(dc, title, pad, y, content, 40, dashboardFont, fg)
	y += 46
	dashText(dc, subtitle, pad, y, content, 25, font, muted())
	y += 45

	switch homeSection {
	case homeOverview:
		open := 0
		for _, t := range cachedTasks {
			if !t.Done {
				open++
			}
		}
		dashText(dc, fmt.Sprintf("%d notes  ·  %d open tasks  ·  %d links", len(ns), open, len(edges)), pad, y, content, 24, font, muted())
		y += 42
		actions := []struct {
			title, description string
			run                func()
		}{
			{"Today's note", "Plan, capture or reflect", func() { openDaily(time.Now()) }},
			{"Quick capture", "Save an idea instantly", func() { captureQuick(false) }},
			{"Quick task", "Capture an action", func() { captureQuick(true) }},
			{fmt.Sprintf("Inbox · %d", inboxCount()), "Review captured ideas", func() { openBrainReview("inbox") }},
			{fmt.Sprintf("Unlinked · %d", len(reviewNotes)), "Connect isolated notes", func() { openBrainReview("review") }},
			{"Knowledge graph", "Explore connections", setGraphView},
		}
		actionCols := 2
		if content < 380 {
			actionCols = 1
		}
		cardW := (content - (actionCols-1)*12) / actionCols
		for j, a := range actions {
			xx, yy := pad+(j%actionCols)*(cardW+12), y+(j/actionCols)*84
			dashCard(dc, xx, yy, cardW, 72, raisedColor())
			dashText(dc, a.title, xx+16, yy+10, cardW-32, 26, dashSectionFont, fg)
			dashText(dc, a.description, xx+16, yy+39, cardW-32, 22, smallFont, muted())
			action := a.run
			dashAction(dc, xx, yy, cardW, 72, action)
		}
		y += ((len(actions)+actionCols-1)/actionCols)*84 + 12
		dashText(dc, "Recently edited", pad, y, content, 28, dashSectionFont, fg)
		y += 37
		if len(ns) == 0 {
			dashText(dc, "Use + New note to start writing.", pad, y, content, 28, font, muted())
			y += 42
		} else {
			ids := recentNotes
			for _, j := range ids[:min(4, len(ids))] {
				idx := j
				dashCard(dc, pad, y, content, 64, raisedColor())
				dashText(dc, ns[j].Title, pad+16, y+6, content-32, 27, font, fg)
				dashText(dc, noteSnippet(ns[j].Text), pad+16, y+34, content-32, 21, smallFont, muted())
				dashAction(dc, pad, y, content, 64, func() { openNote(idx) })
				y += 74
			}
		}
		y += 12
		dashText(dc, "Up next", pad, y, content, 28, dashSectionFont, fg)
		y += 36
		count := 0
		for _, t := range cachedTasks {
			if t.Done {
				continue
			}
			y = drawSimpleTask(dc, t, pad, y, content)
			count++
			if count == 3 {
				break
			}
		}
		if count == 0 {
			dashText(dc, "No open tasks. Your space is clear.", pad, y, content, 30, font, muted())
			y += 38
		}
		if open > 0 {
			dashText(dc, "View all tasks  →", pad+8, y, content-16, 36, font, accent)
			dashAction(dc, pad, y, content, 36, func() { setHomeSection(homeTasks) })
			y += 44
		}
	case homeTasks:
		done, open := 0, 0
		for _, t := range cachedTasks {
			if t.Done {
				done++
			} else {
				open++
			}
		}
		dashText(dc, fmt.Sprintf("%d open  ·  %d completed", open, done), pad, y, content, 26, font, muted())
		y += 38
		dashCard(dc, pad, y, min(content, 200), 36, raisedColor())
		dashText(dc, "+ Open task inbox", pad+12, y, min(content, 200)-24, 36, font, accent)
		dashAction(dc, pad, y, min(content, 200), 36, func() { openTemplate("Task inbox", "# Task inbox\n\n- [ ] Add a task\n") })
		y += 56
		if open == 0 {
			dashText(dc, "No open tasks.", pad, y, content, 32, font, muted())
			y += 40
		}
		for _, t := range cachedTasks {
			if !t.Done {
				y = drawSimpleTask(dc, t, pad, y, content)
			}
		}
		if done > 0 {
			label := fmt.Sprintf("Show completed tasks (%d)  ▾", done)
			if showCompletedTasks {
				label = fmt.Sprintf("Hide completed tasks (%d)  ▴", done)
			}
			y += 10
			dashText(dc, label, pad+8, y, content-16, 40, font, accent)
			dashAction(dc, pad, y, content, 40, func() { showCompletedTasks = !showCompletedTasks; invalidateDashboard() })
			y += 50
			if showCompletedTasks {
				for _, t := range cachedTasks {
					if t.Done {
						y = drawSimpleTask(dc, t, pad, y, content)
					}
				}
			}
		}
	case homeCalendar:
		calW := min(content, 644)
		sx := pad + (content-calW)/2
		dashCard(dc, sx, y, calW, 390, raisedColor())
		dashText(dc, calendarMonth.Format("January 2006"), sx+20, y+12, calW-144, 36, dashSectionFont, fg)
		for k, delta := range []int{-1, 1} {
			xx := sx + calW - 104 + k*42
			label := "‹"
			if delta == 1 {
				label = "›"
			}
			dashText(dc, label, xx+12, y+10, 26, 38, headingFont, accent)
			d := delta
			dashAction(dc, xx, y+10, 38, 38, func() {
				calendarMonth = time.Date(calendarMonth.Year(), calendarMonth.Month(), 1, 12, 0, 0, 0, calendarMonth.Location()).AddDate(0, d, 0)
				invalidateDashboard()
			})
		}
		cell := (calW - 40) / 7
		for j, label := range []string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"} {
			dashText(dc, label, sx+20+j*cell, y+62, cell, 28, smallFont, muted())
		}
		for k, date := range monthDays(calendarMonth) {
			xx, yy := sx+20+(k%7)*cell, y+100+(k/7)*42
			color := fg
			if date.Month() != calendarMonth.Month() {
				color = muted()
			}
			if date.Format("2006-01-02") == now.Format("2006-01-02") {
				rounded(dc, dashRect(xx, yy, cell-4, 36), selectionColor(), selectionColor(), 7)
				color = accent
			}
			dashText(dc, fmt.Sprint(date.Day()), xx+8, yy, cell-12, 36, font, color)
			if findNote(ns, "Daily - "+date.Format("2006-01-02")) >= 0 {
				rounded(dc, dashRect(xx+cell/2-2, yy+33, 4, 4), accent, accent, 2)
			}
			d := date
			dashAction(dc, xx, yy, cell-4, 36, func() { openDaily(d) })
		}
		y += 408
		dashText(dc, "Jump to today  →", sx+8, y, calW-16, 38, font, accent)
		dashAction(dc, sx, y, calW, 38, func() { calendarMonth = time.Now(); invalidateDashboard() })
		y += 54
		dashText(dc, "A dot marks a saved daily note.", sx, y, calW, 24, smallFont, muted())
		y += 34
	case homeTemplates:
		cardW := (content - (cols-1)*14) / cols
		for k, m := range modules {
			xx, yy := pad+(k%cols)*(cardW+14), y+(k/cols)*96
			dashCard(dc, xx, yy, cardW, 82, raisedColor())
			dashText(dc, m.Name, xx+16, yy+12, cardW-32, 27, dashSectionFont, fg)
			dashText(dc, m.Description, xx+16, yy+45, cardW-32, 24, smallFont, muted())
			spec := m
			dashAction(dc, xx, yy, cardW, 82, func() { openTemplate(spec.Title, spec.Body) })
		}
		y += ((len(modules) + cols - 1) / cols) * 96
	}
	dashMax = max(0, y+20-hh)
	if dashScroll > dashMax {
		dashScroll = dashMax
		invalidateDashboard()
	}
	if dashMax > 0 {
		height := max(24, hh*hh/(hh+dashMax))
		top := (hh - height) * dashScroll / dashMax
		rounded(dc, Rect{int32(scale(ww - 6)), int32(scale(top + 3)), int32(scale(ww - 3)), int32(scale(top + height - 3))}, lineColor(), lineColor(), 2)
	}
}

func drawSimpleTask(dc uintptr, t taskItem, x, y, width int) int {
	_, _, fg, accent := colors()
	tt := t
	dashCard(dc, x, y, width, 60, raisedColor())
	check := dashRect(x+14, y+17, 23, 23)
	if dashVisible(check) {
		rounded(dc, check, raisedColor(), accent, 5)
	}
	if t.Done {
		dashText(dc, "✓", x+18, y+13, 22, 30, font, accent)
		fg = muted()
	}
	dashAction(dc, x+4, y+4, 42, 52, func() { dashToggle(tt) })
	dashText(dc, t.Text, x+52, y+7, width-68, 27, font, fg)
	if t.Note >= 0 && t.Note < len(ns) {
		dashText(dc, ns[t.Note].Title, x+52, y+34, width-68, 20, smallFont, muted())
	}
	dashAction(dc, x+48, y, width-48, 60, func() { openNote(tt.Note) })
	return y + 70
}

func scrollDashboard(delta int, side bool) {
	if side && dashSideX > 0 {
		dashSideScroll = bound(dashSideScroll+delta, 0, dashSideMax)
	} else {
		dashScroll = bound(dashScroll+delta, 0, dashMax)
	}
	dashHover = -1
}
func dashboardProc(h uintptr, m uint32, wv, lv uintptr) uintptr {
	switch m {
	case WM_PAINT:
		drawDashboard(h)
		return 0
	case WM_ERASEBKGND:
		return 1
	case WM_MOUSEWHEEL:
		delta := int(int16(wv >> 16))
		pt := xy(lv)
		u("ScreenToClient", h, p(unsafe.Pointer(&pt)))
		scrollDashboard(-delta/120*64, dashSideX > 0 && int(pt.X) >= dashSideX)
		dashHover = -1
		invalidateDashboard()
		return 0
	case WM_MOUSEMOVE:
		if !dashHoverTracking {
			dashHoverTracking = trackMouseLeave(h)
		}
		pt := xy(lv)
		j := -1
		for k, a := range dashHits {
			if pt.X >= a.r.L && pt.X < a.r.R && pt.Y >= a.r.T && pt.Y < a.r.B {
				j = k
				break
			}
		}
		if j != dashHover {
			dashHover = j
			invalidateDashboard()
		}
		return 0
	case 0x20: // WM_SETCURSOR
		if dashHover >= 0 {
			u("SetCursor", u("LoadCursorW", 0, 32649))
			return 1
		}
	case 0x2A3: // WM_MOUSELEAVE
		dashHoverTracking = false
		dashHover = -1
		invalidateDashboard()
		return 0
	case WM_LBUTTONDOWN:
		u("SetFocus", h)
		pos := xy(lv)
		for k, a := range dashHits {
			if pos.X >= a.r.L && pos.X < a.r.R && pos.Y >= a.r.T && pos.Y < a.r.B {
				dashSelected = k
				a.action()
				invalidateDashboard()
				break
			}
		}
		return 0
	case 0x100:
		if wv == 13 && dashSelected >= 0 && dashSelected < len(dashHits) {
			dashHits[dashSelected].action()
			return 0
		}
		if wv == 38 || wv == 40 {
			if wv == 40 {
				dashSelected = min(len(dashHits)-1, dashSelected+1)
			} else {
				dashSelected = max(0, dashSelected-1)
			}
			if dashSelected >= 0 && dashSelected < len(dashHits) {
				r := dashHits[dashSelected].r
				var bounds Rect
				u("GetClientRect", h, p(unsafe.Pointer(&bounds)))
				if r.T < 0 {
					scrollDashboard(int(r.T)*96/dpi-10, dashHits[dashSelected].side)
				} else if r.B > bounds.B {
					scrollDashboard(int(r.B-bounds.B)*96/dpi+10, dashHits[dashSelected].side)
				}
			}
			invalidateDashboard()
			return 0
		}
		if wv == 33 || wv == 34 {
			d := 240
			if wv == 33 {
				d = -d
			}
			scrollDashboard(d, dashSelected >= 0 && dashSelected < len(dashHits) && dashHits[dashSelected].side)
			invalidateDashboard()
			return 0
		}
	case 7, 8:
		invalidateDashboard()
	}
	return u("DefWindowProcW", h, uintptr(m), wv, lv)
}

func copySearchContext() {
	q := strings.TrimSpace(text(search))
	if q == "" {
		msg("Enter search keywords in the note navigator first. Only matching saved notes will be copied.", 0x40)
		u("SetFocus", search)
		return
	}
	ids := rankedSearch(ns, q)
	if len(ids) == 0 {
		msg("No matching saved notes.", 0x40)
		return
	}
	if msg(fmt.Sprintf("Copy %d matching saved notes to the clipboard for use with an external AI? Review their contents before sharing.", len(ids)), 4|0x20) != IDYES {
		return
	}
	clipboard(searchContext(ns, q))
}
