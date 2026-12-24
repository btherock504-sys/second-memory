package main

import (
	"fmt"
	"os"
	"path/filepath"
	"unicode/utf16"
)

const (
	idOpenMarkdown   = 320
	idStarterVault   = 321
	idVaultBrowse    = 322
	idVaultRoot      = 323
	idCanvasExport   = 324
	idBaseCreate     = 325
	idLinkAttachment = 326
	idRecentVault    = 340
)

var ndFiles []vaultFile

func revealVaultFile(path string) {
	if e := checkVaultTarget(root, path); e != nil {
		fail(e)
		return
	}
	if s, e := os.Stat(path); e != nil || !s.Mode().IsRegular() {
		msg("The file is no longer available. Refresh and try again.", 0x30)
		return
	}
	// Reveal rather than execute arbitrary imported files.
	if r := call(shell, "ShellExecuteW", hwnd, ptr(w("open")), ptr(w("explorer.exe")), ptr(w(`/select,"`+path+`"`)), 0, 1); r <= 32 {
		msg("Could not open Windows Explorer.", 0x30)
	}
}
func handleVaultCommand(id int) bool {
	if id >= idRecentVault && id < idRecentVault+8 {
		j := id - idRecentVault
		if j < len(prefs.RecentVaults) && confirmDirty() {
			v := prefs.RecentVaults[j]
			if !regularDir(v) {
				msg("This vault folder is unavailable. Check your drive or sync folder.", 0x30)
			} else {
				openVault(v)
			}
		}
		return true
	}
	switch id {
	case idOpenMarkdown, idStarterVault:
		if !confirmDirty() {
			return true
		}
		prompt := "Choose a Markdown or Obsidian vault folder"
		if id == idStarterVault {
			prompt = "Choose an EMPTY folder for your new starter vault"
		}
		v := chooseFolder(prompt)
		if v == "" {
			return true
		}
		v, e := filepath.Abs(v)
		if e != nil {
			fail(e)
			return true
		}
		if id == idStarterVault {
			e = starterVault(v)
		} else {
			e = flatSetup(v)
		}
		if e != nil {
			fail(e)
			return true
		}
		openVault(v)
	case idVaultRoot:
		if root != "" {
			call(shell, "ShellExecuteW", hwnd, ptr(w("open")), ptr(w(root)), 0, 0, 1)
		}
	case idVaultBrowse, idLinkAttachment:
		if root == "" {
			return true
		}
		var e error
		ndFiles, e = listVaultFiles(root)
		if e != nil {
			fail(e)
			return true
		}
		if len(ndFiles) == 0 {
			msg("No attachments, canvases or bases found. Add files using Note → Attach a file.", 0x40)
			return true
		}
		mode := "files"
		if id == idLinkAttachment {
			mode = "filelink"
		}
		rel, ok := runNoteDialog(mode, "")
		if !ok {
			return true
		}
		target := filepath.Join(root, filepath.FromSlash(rel))
		if e = checkVaultTarget(root, target); e != nil {
			fail(e)
			return true
		}
		if id == idVaultBrowse {
			if !openViewFile(rel) {
				revealVaultFile(target)
			}
			return true
		}
		if currentPath == "" && !save() {
			return true
		}
		link, e := attachmentMarkdown(filepath.Join(notesDir(root), currentPath), target)
		if e != nil {
			fail(e)
			return true
		}
		setDashboard(false)
		exitPreview()
		setEditor(editorText() + "\n\n" + link + "\n")
		stat("Link inserted; Save to keep it")
	case idCanvasExport, idBaseCreate:
		if root == "" {
			return true
		}
		if !confirmDirty() {
			return true
		}
		if e := reload(); e != nil {
			fail(e)
			return true
		}
		var data []byte
		var e error
		ext, stem := ".canvas", "Knowledge graph"
		if id == idCanvasExport {
			data, e = exportCanvas(root, ns)
		} else {
			ext, stem = ".base", "Notes table"
			data = starterBase(root)
		}
		if e != nil {
			fail(e)
			return true
		}
		// Keep every existing file intact; no overwrite even when a name collides.
		for k := 0; k < 1000; k++ {
			name := stem + ext
			if k > 0 {
				name = fmt.Sprintf("%s (%d)%s", stem, k, ext)
			}
			rel := filepath.Join("Views", name)
			e = writeNewFile(root, rel, data)
			if os.IsExist(e) {
				continue
			}
			if e != nil {
				fail(e)
				return true
			}
			stat("Created " + rel)
			openViewFile(filepath.ToSlash(rel))
			return true
		}
		msg("Too many views with the same name.", 0x30)
	default:
		return false
	}
	return true
}

func followAssetAt(offset int) bool {
	body := text(edit)
	for _, r := range assetReferences(body) {
		a := len(utf16.Encode([]rune(body[:r.Start])))
		b := len(utf16.Encode([]rune(body[:r.End])))
		if offset < a || offset >= b {
			continue
		}
		path := currentPath
		if path == "" {
			path = filepath.Join(draftFolder, "Untitled.md")
		}
		target, e := resolveAsset(root, path, r)
		if e != nil {
			fail(e)
		} else {
			rel, er := filepath.Rel(root, target)
			if er != nil || !openViewFile(rel) {
				revealVaultFile(target)
			}
		}
		return true
	}
	return false
}
