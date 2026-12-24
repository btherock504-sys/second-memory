package main

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var navRows []explorerRow
var folders []string
var selectedFolder, draftFolder string
var visits []string
var visitIndex = -1
var navigating bool

func collapsedFolders() map[string]bool {
	if prefs.CollapsedFolders == nil {
		prefs.CollapsedFolders = map[string]map[string]bool{}
	}
	key := vaultKey(appDir, root)
	if prefs.CollapsedFolders[key] == nil {
		prefs.CollapsedFolders[key] = map[string]bool{}
	}
	return prefs.CollapsedFolders[key]
}
func expandNoteFolders(title string) {
	folder := path.Dir(strings.ReplaceAll(title, `\`, "/"))
	for folder != "." && folder != "" {
		delete(collapsedFolders(), folder)
		folder = path.Dir(folder)
	}
}
func fillExplorer() {
	if historyMode {
		return
	}
	busy = true
	defer func() { busy = false }()
	query := text(search)
	shown = rankedSearch(ns, query)
	navRows = explorerRows(ns, folders, collapsedFolders(), query)
	searchMatches = map[int]bool{}
	for _, j := range shown {
		searchMatches[j] = true
	}
	send(list, 0xb, 0, 0)
	send(list, LB_RESETCONTENT, 0, 0)
	height := 32
	if strings.TrimSpace(query) != "" {
		height = 52
	}
	send(list, 0x1a0, 0, uintptr(scale(height)))
	for k, row := range navRows {
		prefix := ""
		if row.IsFolder {
			prefix = "▾ "
			if collapsedFolders()[row.Folder] {
				prefix = "▸ "
			}
		}
		send(list, LB_ADDSTRING, 0, ptr(w(prefix+row.Label)))
		if !row.IsFolder && row.Note == current {
			send(list, LB_SETCURSEL, uintptr(k), 0)
		}
	}
	send(list, 0xb, 1, 0)
	u("InvalidateRect", list, 0, 1)
	if strings.TrimSpace(query) == "" {
		setText(sideLabel, fmt.Sprintf("FILES  ·  %d notes", len(ns)))
		setText(sideHint, "Ctrl+O open · Ctrl+K insert link")
	} else {
		setText(sideLabel, fmt.Sprintf("SEARCH  ·  %d matches", len(shown)))
		setText(sideHint, "Enter opens the first result")
	}
	if len(ns) == 0 {
		setText(sideHint, "Create your first note with + New")
	}
	setText(controls[idHistory], "History")
	redraw()
}
func drawExplorerRow(d *DrawItem, name string, r Rect, fg uintptr) bool {
	if d.H != list || historyMode || int(d.Item) >= len(navRows) {
		return false
	}
	row := navRows[d.Item]
	if strings.TrimSpace(text(search)) != "" && !row.IsFolder {
		top := r
		top.B = top.T + int32(scale(25))
		drawLabel(d.DC, name, top, fg, 0x4|0x20|0x8000)
		sub := r
		sub.T += int32(scale(26))
		old := g("SelectObject", d.DC, smallFont)
		drawLabel(d.DC, noteSnippet(ns[row.Note].Text), sub, muted(), 0x4|0x20|0x8000)
		g("SelectObject", d.DC, old)
		return true
	}
	r.L += int32(scale(row.Depth * 13))
	if row.IsFolder {
		drawLabel(d.DC, name, r, fg, 0x4|0x20|0x8000)
	} else {
		c := graphGroupColor(noteGroup(ns[row.Note], "folder"))
		mid := (r.T + r.B) / 2
		rounded(d.DC, Rect{r.L + 2, mid - int32(scale(3)), r.L + int32(scale(8)), mid + int32(scale(3))}, c, c, 3)
		r.L += int32(scale(17))
		drawLabel(d.DC, row.Label, r, fg, 0x4|0x20|0x8000)
	}
	return true
}
func toggleFolder(row explorerRow) {
	selectedFolder = row.Folder
	collapsed := collapsedFolders()
	collapsed[row.Folder] = !collapsed[row.Folder]
	fillList()
	for k, r := range navRows {
		if r.IsFolder && r.Folder == row.Folder {
			send(list, LB_SETCURSEL, uintptr(k), 0)
			break
		}
	}
	rememberPrefs()
}
func selectExplorer(k, code int) {
	if k < 0 || k >= len(navRows) {
		return
	}
	row := navRows[k]
	if row.IsFolder {
		selectedFolder = row.Folder
		if code == 2 {
			toggleFolder(row)
		}
		return
	}
	if (code == 1 || code == 2) && (row.Note != current || homeMode || graphMode) {
		openNote(row.Note)
	}
}
func newFolder() {
	initial := selectedFolder
	if initial != "" {
		initial += "/"
	}
	name, ok := runNoteDialog("folder", initial)
	if !ok {
		return
	}
	if err := createNoteFolder(root, name); err != nil {
		fail(err)
		return
	}
	selectedFolder = filepath.ToSlash(filepath.Clean(filepath.FromSlash(name)))
	delete(collapsedFolders(), selectedFolder)
	folders = vaultFolders(root)
	fillList()
	stat("Folder ready: " + name)
	rememberPrefs()
}
func recordVisit(file string) {
	if navigating || file == "" {
		return
	}
	if visitIndex >= 0 && visitIndex < len(visits) && visits[visitIndex] == file {
		return
	}
	if visitIndex+1 < len(visits) {
		visits = visits[:visitIndex+1]
	}
	visits = append(visits, file)
	if len(visits) > 100 {
		visits = visits[len(visits)-100:]
	}
	visitIndex = len(visits) - 1
	updateVisitButtons()
}
func updateVisitButtons() {
	back, forward := uintptr(0), uintptr(0)
	if visitIndex > 0 {
		back = 1
	}
	if visitIndex >= 0 && visitIndex+1 < len(visits) {
		forward = 1
	}
	u("EnableWindow", controls[idBack], back)
	u("EnableWindow", controls[idForward], forward)
}
func navigateVisit(delta int) {
	next := visitIndex + delta
	if next < 0 || next >= len(visits) {
		return
	}
	target := visits[next]
	for j, n := range ns {
		if n.Path == target {
			navigating = true
			openNote(j)
			navigating = false
			if currentPath == target {
				visitIndex = next
			}
			updateVisitButtons()
			return
		}
	}
	stat("This previously opened note is no longer in the vault")
}
func followReference(target string) {
	index := newNoteIndex(ns)
	j := index.Resolve(current, target)
	if j >= 0 {
		openNote(j)
		return
	}
	name := linkFile(target)
	if _, err := validNotePath(name); err != nil {
		fail(err)
		return
	}
	if msg("This note does not exist yet:\n\n"+name+"\n\nCreate it as a new draft?", 4|0x20) != IDYES {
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
	draftFolder = ""
	send(title, 0xcf, 0, 0)
	setText(title, name)
	setEditor("")
	fillList()
	updateMetrics()
	u("SetFocus", edit)
	stat("New linked note — write, then Save")
}
func followCaretLink() {
	if graphMode || homeMode {
		return
	}
	var a, b uint32
	send(edit, 0xb0, p(unsafe.Pointer(&a)), p(unsafe.Pointer(&b)))
	if followAssetAt(int(a)) {
		return
	}
	if ref, ok := referenceAtUTF16(text(edit), int(a)); ok {
		followReference(ref.Target)
	} else {
		stat("Place the caret inside [[a note link]], then press Ctrl+Enter")
	}
}
func insertNoteLink(auto bool) {
	if homeMode || graphMode {
		setDashboard(false)
	}
	exitPreview()
	var a, b uint32
	send(edit, 0xb0, p(unsafe.Pointer(&a)), p(unsafe.Pointer(&b)))
	if auto && a >= 2 {
		a -= 2
	}
	target, ok := runNoteDialog("link", "")
	if !ok {
		u("SetFocus", edit)
		return
	}
	send(edit, 0xb1, uintptr(a), uintptr(b))
	send(edit, 0xc2, 1, ptr(w("[["+target+"]]")))
	u("SetFocus", edit)
	updateMetrics()
}
func quickSwitch() {
	target, ok := runNoteDialog("open", "")
	if !ok {
		return
	}
	if j := findNote(ns, target); j >= 0 {
		openNote(j)
	}
}
func handleNavigationCommand(id, code int) bool {
	switch id {
	case idFolder:
		newFolder()
	case idQuickSwitch:
		quickSwitch()
	case idLinkPick:
		insertNoteLink(false)
	case idFollowLink:
		followCaretLink()
	case idBack:
		navigateVisit(-1)
	case idForward:
		navigateVisit(1)
	default:
		return false
	}
	return true
}
func navigationMessage(msg *Msg) bool {
	ctrl := u("GetKeyState", 0x11)&0x8000 != 0
	if msg.H == edit && msg.M == WM_LBUTTONDOWN && ctrl {
		result := send(edit, 0xd7, 0, msg.L)
		if result == ^uintptr(0) {
			return true
		}
		line := int((result >> 16) & 0xffff)
		lineStart := int(send(edit, 0xbb, uintptr(line), 0))
		low := int(result & 0xffff)
		offset := lineStart + (low-(lineStart&0xffff)+65536)%65536
		if followAssetAt(offset) {
			return true
		}
		if ref, ok := referenceAtUTF16(text(edit), offset); ok {
			followReference(ref.Target)
		}
		return true
	}
	if msg.M == 0x100 || msg.M == 0x104 {
		if msg.W == 0x74 {
			handle(idRefresh, 0)
			return true
		}
		if ctrl {
			switch msg.W {
			case 79:
				quickSwitch()
				return true
			case 75:
				insertNoteLink(false)
				return true
			case 13:
				followCaretLink()
				return true
			}
		}
		if u("GetKeyState", 0x12)&0x8000 != 0 {
			if msg.W == 37 {
				navigateVisit(-1)
				return true
			}
			if msg.W == 39 {
				navigateVisit(1)
				return true
			}
		}
		if msg.H == list && !historyMode {
			k := int(send(list, LB_GETCURSEL, 0, 0))
			if k < 0 || k >= len(navRows) {
				return false
			}
			row := navRows[k]
			if msg.W == 13 {
				if row.IsFolder {
					toggleFolder(row)
				} else {
					openNote(row.Note)
				}
				return true
			}
			if row.IsFolder && ((msg.W == 39 && collapsedFolders()[row.Folder]) || (msg.W == 37 && !collapsedFolders()[row.Folder])) {
				toggleFolder(row)
				return true
			}
		}
		if msg.H == graphFilter && msg.W == 27 {
			setText(graphFilter, "")
			rememberPrefs()
			return true
		}
	}
	if msg.H == list && msg.M == WM_LBUTTONDOWN && !historyMode {
		at := send(list, 0x1a9, 0, msg.L)
		k := int(at & 0xffff)
		if at>>16 == 0 && k < len(navRows) && navRows[k].IsFolder {
			u("SetFocus", list)
			toggleFolder(navRows[k])
			return true
		}
	}
	// Autocomplete only typed [[, never pasted or programmatically loaded notes.
	if msg.H == edit && msg.M == 0x102 && msg.W == '[' && !preview && !ctrl {
		u("DispatchMessageW", p(unsafe.Pointer(msg)))
		var a, b uint32
		send(edit, 0xb0, p(unsafe.Pointer(&a)), p(unsafe.Pointer(&b)))
		buf := utf16.Encode([]rune(text(edit)))
		if a == b && a >= 2 && int(a) <= len(buf) && buf[a-2] == '[' && buf[a-1] == '[' {
			insertNoteLink(true)
		}
		return true
	}
	return false
}

// A small native modal picker; no webview, plugin runtime, or added dependency.
var noteDialog, ndInput, ndList, ndOK, ndCancel, ndHint uintptr
var ndMode, ndResult string
var ndAccepted bool
var ndMatches []int

func ndRefresh() {
	if ndMode == "folder" || ndMode == "capture" || ndMode == "capture-task" {
		return
	}
	if ndMode == "files" || ndMode == "filelink" || ndMode == "views" {
		ndMatches = nil
		q := strings.ToLower(strings.TrimSpace(text(ndInput)))
		send(ndList, LB_RESETCONTENT, 0, 0)
		for j, f := range ndFiles {
			if strings.Contains(strings.ToLower(f.Path+" "+f.Kind), q) {
				ndMatches = append(ndMatches, j)
				if len(ndMatches) <= 250 {
					send(ndList, LB_ADDSTRING, 0, ptr(w(f.Kind+" · "+f.Path)))
				}
			}
		}
		if len(ndMatches) > 0 {
			send(ndList, LB_SETCURSEL, 0, 0)
		}
		setText(ndHint, fmt.Sprintf("%d matches · Enter to select · Esc cancel", len(ndMatches)))
		return
	}
	ndMatches = filterReview(ns, rankedSearch(ns, text(ndInput)), reviewNotes, ndMode)
	send(ndList, LB_RESETCONTENT, 0, 0)
	for k, j := range ndMatches {
		if k >= 250 {
			break
		}
		send(ndList, LB_ADDSTRING, 0, ptr(w(ns[j].Title)))
	}
	if len(ndMatches) > 0 {
		send(ndList, LB_SETCURSEL, 0, 0)
	}
	hint := fmt.Sprintf("%d matches · ↑/↓ choose · Enter confirm · Esc cancel", len(ndMatches))
	if len(ndMatches) == 0 && ndMode == "link" {
		hint = "No match — insert a link now, create its note when you follow it."
	}
	setText(ndHint, hint)
}
func ndAccept() {
	if ndMode == "capture" || ndMode == "capture-task" {
		captureInDialog()
		return
	}
	result := strings.TrimSpace(text(ndInput))
	if ndMode != "folder" {
		k := int(send(ndList, LB_GETCURSEL, 0, 0))
		if k >= 0 && k < min(250, len(ndMatches)) {
			if ndMode == "files" || ndMode == "filelink" || ndMode == "views" {
				result = ndFiles[ndMatches[k]].Path
			} else {
				result = ns[ndMatches[k]].Title
			}
		} else if ndMode == "review" || ndMode == "inbox" || ndMode == "open" || ndMode == "files" || ndMode == "filelink" || ndMode == "views" {
			return
		}
	}
	if result == "" {
		return
	}
	if ndMode == "folder" || (ndMode == "link" && len(ndMatches) == 0) {
		if _, err := validNotePath(result); err != nil {
			u("MessageBoxW", noteDialog, ptr(w(err.Error())), ptr(w("Check the name")), 0x30)
			return
		}
	}
	ndResult = result
	ndAccepted = true
	u("DestroyWindow", noteDialog)
}
func noteDialogProc(h uintptr, m uint32, wv, lv uintptr) uintptr {
	switch m {
	case WM_CLOSE:
		u("DestroyWindow", h)
		return 0
	case WM_COMMAND:
		id, code := int(wv&0xffff), int(wv>>16)
		if id == 1 {
			ndAccept()
		} else if id == 2 {
			u("DestroyWindow", h)
		} else if id == 701 && code == EN_CHANGE {
			ndRefresh()
		} else if id == 702 && code == 2 {
			ndAccept()
		}
		return 0
	case 0x2b:
		drawItem((*DrawItem)(unsafe.Pointer(lv)))
		return 1
	case WM_ERASEBKGND:
		var r Rect
		u("GetClientRect", h, p(unsafe.Pointer(&r)))
		_, panel, _, _ := colors()
		fill(wv, r, panel)
		return 1
	case WM_CTLCOLOREDIT, WM_CTLCOLORLISTBOX, WM_CTLCOLORSTATIC:
		_, panel, fg, _ := colors()
		g("SetTextColor", wv, fg)
		g("SetBkColor", wv, panel)
		return brush
	}
	return u("DefWindowProcW", h, uintptr(m), wv, lv)
}
func runNoteDialog(mode, initial string) (string, bool) {
	ndMode, ndResult, ndAccepted = mode, "", false
	caption, help, action := "Open a note", "Find a saved note by title or content.", "Open"
	capture := mode == "capture" || mode == "capture-task"
	if capture {
		caption, help, action = "Quick capture", "Capture an idea without leaving your open note.", "Save to inbox"
		if mode == "capture-task" {
			caption, help = "Quick task", "Enter one task per line. Saved as Markdown checkboxes."
		}
	}
	if mode == "inbox" {
		caption, help = "Capture inbox", "Find and open an item from your capture inbox."
	}
	if mode == "review" {
		caption, help = "Review unlinked notes", "Notes with no resolved connections to other notes."
	}
	if mode == "views" {
		caption, help, action = "Open a saved view", "Select a Canvas or database view.", "Open"
	}
	if mode == "files" {
		caption, help, action = "Vault files", "Search attachments, Canvas and Bases files.", "Open view / reveal file"
	}
	if mode == "filelink" {
		caption, help, action = "Link a vault file", "Choose a file already stored in this vault.", "Insert link"
	}
	if mode == "link" {
		caption, help, action = "Link to a note", "Choose a note, or enter a new note path.", "Insert link"
	}
	if mode == "folder" {
		caption, help, action = "Create a folder", "Use a name or nested path, such as Projects/Research.", "Create"
	}
	var parent Rect
	u("GetWindowRect", hwnd, p(unsafe.Pointer(&parent)))
	width, height := scale(540), scale(390)
	if mode == "folder" {
		height = scale(220)
	}
	noteDialog = u("CreateWindowExW", 1, ptr(w("SecondMemoryNotePicker")), ptr(w(caption)), 0x00C80000, i(int(parent.L)+max(0, (int(parent.R-parent.L)-width)/2)), i(int(parent.T)+max(0, (int(parent.B-parent.T)-height)/2)), i(width), i(height), hwnd, 0, call(kernel, "GetModuleHandleW", 0), 0)
	if noteDialog == 0 {
		return "", false
	}
	label := create("STATIC", help, 0, 700, noteDialog)
	move(label, 20, 16, 480, 25)
	inputStyle := uint32(WS_TABSTOP | 128)
	if capture {
		inputStyle = WS_TABSTOP | WS_VSCROLL | ES_MULTILINE | ES_AUTOVSCROLL | ES_WANTRETURN
	}
	ndInput = create("EDIT", "", inputStyle, 701, noteDialog)
	inputHeight := 30
	if capture {
		inputHeight = 225
	}
	move(ndInput, 20, 49, 480, inputHeight)
	if capture {
		send(ndInput, 0xc5, 256*1024, 0)
	} else {
		send(ndInput, 0x1501, 1, ptr(w("Search notes or enter a name")))
	}
	ndList = create("LISTBOX", "", WS_VSCROLL|WS_TABSTOP|LBS_NOTIFY, 702, noteDialog)
	move(ndList, 20, 92, 480, 174)
	show(ndList, mode != "folder" && !capture)
	ndHint = create("STATIC", "", 0, 703, noteDialog)
	send(ndHint, WM_SETFONT, smallFont, 1)
	move(ndHint, 20, 274, 480, 26)
	show(ndHint, mode != "folder" && !capture)
	y := 306
	if mode == "folder" {
		y = 118
	}
	ndOK = create("BUTTON", action, WS_TABSTOP|0xb, 1, noteDialog)
	move(ndOK, 244, y, 152, 32)
	ndCancel = create("BUTTON", "Cancel", WS_TABSTOP|0xb, 2, noteDialog)
	move(ndCancel, 404, y, 96, 32)
	setText(ndInput, initial)
	ndRefresh()
	u("EnableWindow", hwnd, 0)
	u("ShowWindow", noteDialog, 5)
	u("SetFocus", ndInput)
	send(ndInput, 0xb1, 0, ^uintptr(0))
	var message Msg
	for u("IsWindow", noteDialog) != 0 {
		result := u("GetMessageW", p(unsafe.Pointer(&message)), 0, 0, 0)
		if int32(result) <= 0 {
			u("PostQuitMessage", message.W)
			break
		}
		if message.M == 0x100 {
			switch message.W {
			case 27:
				u("DestroyWindow", noteDialog)
				continue
			case 13:
				if capture && message.H == ndInput && u("GetKeyState", 0x11)&0x8000 == 0 {
					break
				}
				if message.H == ndCancel {
					u("DestroyWindow", noteDialog)
				} else {
					ndAccept()
				}
				continue
			case 9:
				focusNextControl([]uintptr{ndInput, ndList, ndOK, ndCancel}, u("GetKeyState", 0x10)&0x8000 != 0)
				continue
			case 38, 40:
				if message.H == ndInput && mode != "folder" && !capture {
					k := int(send(ndList, LB_GETCURSEL, 0, 0))
					if message.W == 38 {
						k--
					} else {
						k++
					}
					k = bound(k, 0, max(0, min(250, len(ndMatches))-1))
					send(ndList, LB_SETCURSEL, uintptr(k), 0)
					continue
				}
			}
		}
		u("TranslateMessage", p(unsafe.Pointer(&message)))
		u("DispatchMessageW", p(unsafe.Pointer(&message)))
	}
	if u("IsWindow", noteDialog) != 0 {
		u("DestroyWindow", noteDialog)
	}
	u("EnableWindow", hwnd, 1)
	u("SetForegroundWindow", hwnd)
	noteDialog = 0
	return ndResult, ndAccepted
}
func registerKnowledgeWindows() {
	register("SecondMemoryGraphLegend", syscall.NewCallback(graphLegendProc))
	register("SecondMemoryNotePicker", syscall.NewCallback(noteDialogProc))
}
