package main

import (
	"strings"
	"unsafe"
)

type simpleMenuItem struct {
	id      int
	label   string
	checked bool
}

func appendSimpleMenu(menu uintptr, items []simpleMenuItem) {
	for _, item := range items {
		if item.id == 0 {
			u("AppendMenuW", menu, 0x800, 0, 0)
			continue
		}
		flags := uintptr(0)
		if item.checked {
			flags |= 0x8
		}
		u("AppendMenuW", menu, flags, uintptr(item.id), ptr(w(item.label)))
	}
}

func appendSimpleSubmenu(menu uintptr, label string, items []simpleMenuItem) {
	sub := u("CreatePopupMenu")
	if sub == 0 {
		return
	}
	appendSimpleMenu(sub, items)
	if u("AppendMenuW", menu, 0x10, sub, ptr(w(label))) == 0 {
		u("DestroyMenu", sub)
	}
}

func trackSimpleMenu(menu, anchor uintptr) {
	if menu == 0 {
		return
	}
	defer u("DestroyMenu", menu)
	var r Rect
	u("GetWindowRect", anchor, p(unsafe.Pointer(&r)))
	id := u("TrackPopupMenu", menu, 0x100|0x2, i(int(r.L)), i(int(r.B)+4), 0, hwnd, 0)
	if id != 0 {
		handle(int(id), 0)
	}
}

func noteMenu() {
	menu := u("CreatePopupMenu")
	previewLabel := "Read preview"
	if preview {
		previewLabel = "Return to editing"
	}
	appendSimpleMenu(menu, []simpleMenuItem{
		{idLinkPick, "Insert note link…\tCtrl+K", false},
		{idFollowLink, "Follow link at caret\tCtrl+Enter", false},
		{0, "", false},
		{idPreview, previewLabel, false},
		{idFormat, "Show formatting toolbar", prefs.ShowFormatting},
		{0, "", false},
		{idAttach, "Attach a file…", false},
		{idLinkAttachment, "Link an existing vault file…", false},
		{idHistory, "Note history…", false},
		{0, "", false},
		{idCopy, "Copy note for AI", false},
		{idCopyAll, "Copy note and connected notes for AI", false},
	})
	if current >= 0 && current < len(ns) && captureFolderNote(ns[current]) {
		label := "Return capture to inbox"
		if inboxNote(ns[current]) {
			label = "Mark capture reviewed"
		}
		appendSimpleMenu(menu, []simpleMenuItem{{0, "", false}, {idMarkCapture, label, false}})
	}
	trackSimpleMenu(menu, controls[idNoteMenu])
}

func showWorkspaceMenu() {
	menu := u("CreatePopupMenu")
	if menu == 0 {
		return
	}
	appendSimpleMenu(menu, []simpleMenuItem{{idBrowserMemory, "Open Browser Companion…", false}, {idStopBrowserMemory, "Stop Browser Companion", false}, {idAISettings, "AI connections…", false}, {0, "", false}})
	appendSimpleSubmenu(menu, "Capture and review", []simpleMenuItem{{idCapture, "Quick capture…\tCtrl+Q", false}, {idCaptureTask, "Quick task…\tCtrl+Shift+Q", false}, {idInbox, "Capture inbox…", false}, {idReviewNotes, "Review unlinked notes…", false}})
	appendSimpleSubmenu(menu, "Canvas and database", []simpleMenuItem{
		{idNewCanvas, "New blank Canvas…", false}, {idOpenCanvas, "Open Canvas…", false}, {idCanvasExport, "Create Canvas from graph…", false}, {0, "", false}, {idDatabase, "Notes database…", false}, {idOpenDatabase, "Open saved database…", false}, {idBaseCreate, "Create Obsidian Bases starter…", false},
	})
	appendSimpleSubmenu(menu, "View", []simpleMenuItem{
		{idGraph, "Open full graph\tCtrl+G", graphMode},
		{idQuickSwitch, "Quick switcher…\tCtrl+O", false},
		{idFocus, "Show graph beside notes", !focusMode},
		{idLinks, "Show backlinks instead of graph", linksMode},
		{idLocal, "Show only connected notes in graph", local},
		{idReset, "Reset graph zoom and position", false},
		{0, "", false},
		{idStartHome, "Open on Home at startup", prefs.StartHome},
	})
	appendSimpleSubmenu(menu, "Appearance", []simpleMenuItem{
		{idTheme, "Light appearance", !dark},
		{idFontUp, "Larger editor text\tCtrl++", false},
		{idFontDown, "Smaller editor text\tCtrl+-", false},
		{idMono, "Use a code font in the editor", prefs.MonoEditor},
	})
	appendSimpleSubmenu(menu, "Vault and backups", []simpleMenuItem{
		{idOpen, "Open existing vault…", false},
		{idOpenMarkdown, "Open Markdown / Obsidian folder…", false},
		{idStarterVault, "Create starter vault…", false},
		{idVaultBrowse, "Browse vault files…", false},
		{idVaultRoot, "Open vault folder in Explorer", false},
		{idImport, "Import a note…", false},
		{idRefresh, "Refresh from disk\tF5", false},
		{idFiles, "Open attachments folder", false},
		{0, "", false},
		{idBackup, "Create backup…", false},
		{idRestore, "Restore backup to a new vault…", false},
	})
	if len(prefs.RecentVaults) > 0 {
		var items []simpleMenuItem
		for j, v := range prefs.RecentVaults {
			if j >= 8 {
				break
			}
			items = append(items, simpleMenuItem{idRecentVault + j, strings.ReplaceAll(v, "&", "&&"), strings.EqualFold(root, v)})
		}
		appendSimpleSubmenu(menu, "Recent vaults", items)
	}
	appendSimpleMenu(menu, []simpleMenuItem{
		{0, "", false},
		{idTemplates, "Note templates", false},
		{idSearchCopy, "Copy search results for AI", false},
		{0, "", false},
		{idHelp, "Quick guide\tF1", false},
	})
	trackSimpleMenu(menu, controls[idVaultMenu])
}

func isMainButton(h uintptr) bool {
	for _, candidate := range controls {
		if candidate == h && u("IsWindowVisible", h) != 0 && u("IsWindowEnabled", h) != 0 {
			return true
		}
	}
	return false
}

func quickGuide() {
	msg("SECOND MEMORY — KNOWLEDGE WORKSPACE\n\n"+
		"CAPTURE: Ctrl+Q captures an idea; Ctrl+Shift+Q captures tasks. Home shows your inbox and unlinked notes for review.\n\n"+
		"FILES: Browse collapsible folders on the left. + New makes a note in the selected folder; Folder creates a folder.\n\n"+
		"GRAPH: Open Graph or press Ctrl+G. Click a node to open it. Drag a node to reposition, drag the canvas to pan, and scroll to zoom. Fit resets the view. Options controls colors, nearby depth, labels and unlinked notes.\n\n"+
		"LINKS: Type [[ to choose a note, or press Ctrl+K. Ctrl+click a link or place the caret inside it and press Ctrl+Enter. Missing notes can be created as drafts.\n\n"+
		"FIND: Ctrl+F searches files. Ctrl+O opens the quick switcher. Graph has its own filter with text, path:Work or tag:research.\n\n"+
		"NAVIGATE: Back/forward buttons and Alt+Left/Right follow your reading history. Your active draft is kept when switching between Notes, Graph and Home.\n\n"+
		"VIEWS: More → Canvas and database opens visual boards and live note tables. Save a board or view explicitly.\n\n"+
		"AI: Ask AI retains your configurable connections and review-before-send privacy controls.\n\n"+
		"SAVE: Ctrl+S explicitly saves. Unsaved changes are marked above the title. More contains themes, vaults and backups.\n\n"+
		"This app uses local Markdown. It does not run Obsidian plugins or provide Obsidian Sync.", 0x40)
}

func focusNextControl(order []uintptr, backwards bool) bool {
	visible := make([]uintptr, 0, len(order))
	for _, h := range order {
		if h != 0 && u("IsWindowVisible", h) != 0 && u("IsWindowEnabled", h) != 0 {
			visible = append(visible, h)
		}
	}
	if len(visible) == 0 {
		return false
	}
	currentFocus := u("GetFocus")
	index := -1
	for j, h := range visible {
		if h == currentFocus {
			index = j
			break
		}
	}
	if backwards {
		if index < 0 {
			index = 0
		}
		index = (index - 1 + len(visible)) % len(visible)
	} else {
		index = (index + 1) % len(visible)
	}
	u("SetFocus", visible[index])
	return true
}

func mainTabOrder() []uintptr {
	order := []uintptr{controls[idHome], controls[idEditor], controls[idGraph], controls[idAI], controls[idVaultMenu], controls[idNew], controls[idFolder], search, controls[idClear], list}
	if graphMode {
		return append(order, controls[idLocal], controls[idReset], controls[idGraphOptions], graphFilter, graph, linkList)
	}
	if homeMode {
		return append(order, controls[idOverview], controls[idTasks], controls[idCalendar], controls[idTemplates], dashboard)
	}
	return append(order, controls[idBack], controls[idForward], controls[idNoteMenu], controls[idSave], title, controls[idBold], controls[idHeading], controls[idBullet], controls[idInsertLink], edit, controls[idLinks], controls[idLocal], controls[idReset], controls[idGraphOptions], linkList, graph)
}

func aiTabOrder() []uintptr {
	ids := []int{aAssistant, aSettings, aSaved}
	if aiSettingsPage {
		ids = append(ids, aNew, aProvider, aModel, aKey, aShowKey, aAdvanced, aName, aLimit, aEndpoint, aSave, aTest, aRemove, aCancel, aClose)
	} else {
		ids = append(ids, aScope, aFollow, aOutput, aQuestion, aSend, aCancel, aDraft, aActions)
	}
	order := make([]uintptr, 0, len(ids))
	for _, id := range ids {
		order = append(order, aiFields[id])
	}
	return order
}
