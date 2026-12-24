package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Legacy vaults keep their existing notes/ and history/ folders. Flat vaults
// store Markdown anywhere below the root and keep our metadata out of Obsidian's.
func regularDir(p string) bool {
	s, e := os.Lstat(p)
	return e == nil && s.IsDir() && s.Mode()&os.ModeSymlink == 0
}
func flatVault(root string) bool {
	s, e := os.Lstat(filepath.Join(root, ".secondmemory", "layout.json"))
	if regularDir(filepath.Join(root, ".secondmemory")) && e == nil && s.Mode().IsRegular() {
		return true
	}
	// Preserve legacy layouts even if the folder was also opened in Obsidian.
	if regularDir(filepath.Join(root, "notes")) && regularDir(filepath.Join(root, "history")) {
		return false
	}
	return regularDir(filepath.Join(root, ".obsidian"))
}
func notesDir(root string) string {
	if flatVault(root) {
		return root
	}
	return filepath.Join(root, "notes")
}
func historyDir(root string) string {
	if flatVault(root) {
		return filepath.Join(root, ".secondmemory", "history")
	}
	return filepath.Join(root, "history")
}
func hiddenFolder(name string) bool { return strings.HasPrefix(name, ".") }
func skipNoteFolder(root, p string) bool {
	return p != notesDir(root) && (hiddenFolder(filepath.Base(p)) || flatVault(p) || (flatVault(root) && p == filepath.Join(root, "attachments")))
}
func safeDir(p string) error {
	if e := os.MkdirAll(p, 0755); e != nil {
		return e
	}
	if !regularDir(p) {
		return fmt.Errorf("Not a regular directory: %s", p)
	}
	return nil
}
func flatSetup(root string) error {
	if !regularDir(root) {
		return fmt.Errorf("Select an existing regular folder")
	}
	// Reject nested vaults, including folders inside a legacy vault.
	for parent := filepath.Dir(root); parent != root; parent = filepath.Dir(parent) {
		if flatVault(parent) || (regularDir(filepath.Join(parent, "notes")) && regularDir(filepath.Join(parent, "history"))) {
			return fmt.Errorf("Choose a folder outside the existing vault: %s", parent)
		}
		if filepath.Dir(parent) == parent {
			break
		}
	}
	// Do not alter Obsidian configuration or convert a legacy vault implicitly.
	if regularDir(filepath.Join(root, "notes")) && regularDir(filepath.Join(root, "history")) && !flatVault(root) {
		return fmt.Errorf("This looks like a legacy Second Memory vault. Use Open existing vault instead.")
	}
	if e := safeDir(filepath.Join(root, ".secondmemory")); e != nil {
		return e
	}
	marker := filepath.Join(".secondmemory", "layout.json")
	if _, e := os.Lstat(filepath.Join(root, marker)); os.IsNotExist(e) {
		if e = writeNewFile(root, marker, []byte(`{"layout":"root-markdown","version":1}`)); e != nil {
			return e
		}
	} else if e != nil {
		return e
	}

	return initVault(root)
}
func checkVaultTarget(root, target string) error {
	rel, e := filepath.Rel(root, target)
	if e != nil || !filepath.IsLocal(rel) {
		return fmt.Errorf("Path must stay inside the vault")
	}
	if !regularDir(root) {
		return fmt.Errorf("Vault is not a regular directory")
	}
	cur := root
	parts := strings.Split(filepath.ToSlash(rel), "/")
	for k, part := range parts {
		cur = filepath.Join(cur, part)
		s, e := os.Lstat(cur)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		if s.Mode()&os.ModeSymlink != 0 || (k < len(parts)-1 && !s.IsDir()) {
			return fmt.Errorf("Unsafe vault path: %s", cur)
		}
	}
	return nil
}
func walkVaultNotes(root string, fn fs.WalkDirFunc) error {
	base := notesDir(root)
	return filepath.WalkDir(base, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() && skipNoteFolder(root, p) {
			return filepath.SkipDir
		}
		return fn(p, d, nil)
	})
}
func recentVaults(old []string, root string) []string {
	out := []string{filepath.Clean(root)}
	for _, v := range old {
		if strings.EqualFold(filepath.Clean(v), out[0]) {
			continue
		}
		if len(out) >= 8 {
			break
		}
		out = append(out, v)
	}
	return out
}

type vaultFile struct{ Path, Kind string }

func listVaultFiles(root string) ([]vaultFile, error) {
	var out []vaultFile
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if p == root {
			return nil
		}
		if d.IsDir() {
			if hiddenFolder(d.Name()) || flatVault(p) || (!flatVault(root) && p == historyDir(root)) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(p))
		kind := "Attachment"
		switch ext {
		case ".md":
			return nil
		case ".canvas":
			kind = "Canvas"
		case ".base":
			kind = "Base"
		case ".smdb":
			kind = "Database"
		}
		rel, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		out = append(out, vaultFile{filepath.ToSlash(rel), kind})
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Path) < strings.ToLower(out[j].Path) })
	return out, err
}

// Copies through a bounded stream rather than loading large attachments in RAM.
func importAttachment(root, src string) (string, error) {
	in, e := os.Open(src)
	if e != nil {
		return "", e
	}
	defer in.Close()
	s, e := in.Stat()
	if e != nil {
		return "", e
	}
	if !s.Mode().IsRegular() {
		return "", fmt.Errorf("Choose a regular file")
	}
	dir := filepath.Join(root, "attachments")
	if e = checkVaultTarget(root, dir); e != nil {
		return "", e
	}
	if e = safeDir(dir); e != nil {
		return "", e
	}
	name := filepath.Base(src)
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for k := 0; k < 1000; k++ {
		n := name
		if k > 0 {
			n = fmt.Sprintf("%s (%d)%s", stem, k, ext)
		}
		dest := filepath.Join(dir, n)
		out, e := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if os.IsExist(e) {
			continue
		}
		if e != nil {
			return "", e
		}
		_, e = io.Copy(out, in)
		ce := out.Close()
		if e == nil {
			e = ce
		}
		if e != nil {
			os.Remove(dest)
			return "", e
		}
		return dest, nil
	}
	return "", fmt.Errorf("Too many files with this name")
}
func attachmentMarkdown(note, target string) (string, error) {
	rel, e := filepath.Rel(filepath.Dir(note), target)
	if e != nil {
		return "", e
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	for j, p := range parts {
		parts[j] = strings.NewReplacer("(", "%28", ")", "%29").Replace(url.PathEscape(p))
	}
	name := strings.NewReplacer("[", "\\[", "]", "\\]").Replace(filepath.Base(target))
	prefix := ""
	switch strings.ToLower(filepath.Ext(target)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg":
		prefix = "!"
	}
	return prefix + "[" + name + "](" + strings.Join(parts, "/") + ")", nil
}
func writeNewFile(root, rel string, data []byte) error {
	p := filepath.Join(root, rel)
	if e := checkVaultTarget(root, p); e != nil {
		return e
	}
	if e := safeDir(filepath.Dir(p)); e != nil {
		return e
	}
	f, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if e != nil {
		return e
	}
	_, e = f.Write(data)
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(p)
	}
	return e
}
func starterVault(root string) error {
	if entries, e := os.ReadDir(root); e != nil {
		return e
	} else if len(entries) != 0 {
		return fmt.Errorf("Choose an empty folder for a new starter vault")
	}
	if e := flatSetup(root); e != nil {
		return e
	}
	for _, d := range []string{"01 - Personal", "02 - Work", "03 - Development", "04 - Learning", "05 - Bible Study", "06 - Projects", "07 - Resources", "99 - Archive"} {
		if e := safeDir(filepath.Join(root, d)); e != nil {
			return e
		}
	}
	return writeNewFile(root, "Home.md", []byte("---\ntags: [home]\n---\n# Welcome to Second Memory\n\n- Create notes in your folders.\n- Connect them using [[Note name]].\n- Open Graph to explore relationships.\n\n## Inbox\n- [ ] Capture your first idea\n"))
}

// Export actual saved notes and links using the public JSON Canvas 1.0 format.
func exportCanvas(root string, ns []Note) ([]byte, error) {
	nodes := []map[string]any{}
	edges := []map[string]any{}
	for j, n := range ns {
		rel, e := filepath.Rel(root, filepath.Join(notesDir(root), n.Path))
		if e != nil {
			return nil, e
		}
		nodes = append(nodes, map[string]any{"id": fmt.Sprintf("n%d", j), "type": "file", "file": filepath.ToSlash(rel), "x": (j % 5) * 340, "y": (j / 5) * 230, "width": 300, "height": 190})
	}
	for j, e := range links(ns) {
		edges = append(edges, map[string]any{"id": fmt.Sprintf("e%d", j), "fromNode": fmt.Sprintf("n%d", e[0]), "toNode": fmt.Sprintf("n%d", e[1])})
	}
	return json.MarshalIndent(map[string]any{"nodes": nodes, "edges": edges}, "", "  ")
}

func starterBase(root string) []byte {
	filter := ""
	if !flatVault(root) {
		filter = "    - 'file.inFolder(\"notes\")'\n"
	}
	return []byte("filters:\n  and:\n    - 'file.ext == \"md\"'\n" + filter + "views:\n  - type: table\n    name: All notes\n    order:\n      - file.name\n      - note.status\n      - note.tags\n")
}

// Recognize common wiki attachment extensions without treating arbitrary dotted
// note titles as attachments. Markdown non-note links use their explicit path.
func knownAsset(target string) bool {
	file := strings.SplitN(strings.SplitN(target, "|", 2)[0], "#", 2)[0]
	switch strings.ToLower(filepath.Ext(file)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".bmp", ".avif", ".pdf", ".mp3", ".wav", ".m4a", ".ogg", ".flac", ".mp4", ".webm", ".mov", ".canvas", ".base", ".smdb", ".docx", ".xlsx", ".pptx", ".zip", ".txt":
		return true
	}
	return false
}

type assetReference struct {
	Target     string
	Wiki       bool
	Start, End int
}

func assetReferences(body string) []assetReference {
	clean := maskNoteCode(body)
	var refs []assetReference
	for _, m := range wiki.FindAllStringSubmatchIndex(clean, -1) {
		if m[0] > 0 && clean[m[0]-1] == '\\' {
			continue
		}
		target := clean[m[2]:m[3]]
		if knownAsset(target) {
			refs = append(refs, assetReference{strings.SplitN(strings.SplitN(target, "|", 2)[0], "#", 2)[0], true, m[0], m[1]})
		}
	}
	for _, m := range markdownReference.FindAllStringSubmatchIndex(clean, -1) {
		if m[0] > 0 && clean[m[0]-1] == '\\' {
			continue
		}
		target := strings.TrimSpace(clean[m[2]:m[3]])
		if strings.HasPrefix(target, "<") && strings.HasSuffix(target, ">") {
			target = target[1 : len(target)-1]
		} else {
			target = strings.SplitN(target, ` "`, 2)[0]
		}
		target = strings.SplitN(target, "#", 2)[0]
		target, e := url.PathUnescape(target)
		if e != nil || strings.ContainsAny(target, ":?") || strings.HasPrefix(target, "/") || strings.HasPrefix(target, `\`) {
			continue
		}
		ext := strings.ToLower(filepath.Ext(target))
		if ext != "" && ext != ".md" {
			refs = append(refs, assetReference{target, false, m[0], m[1]})
		}
	}
	return refs
}
func resolveAsset(root, notePath string, ref assetReference) (string, error) {
	target := filepath.FromSlash(strings.ReplaceAll(ref.Target, `\`, "/"))
	if filepath.IsAbs(target) || strings.Contains(target, ":") {
		return "", fmt.Errorf("Only files inside the vault can be opened")
	}
	candidates := []string{filepath.Join(filepath.Dir(filepath.Join(notesDir(root), notePath)), target)}
	if ref.Wiki {
		candidates = append([]string{filepath.Join(root, target)}, candidates...)
	}
	for _, p := range candidates {
		if e := checkVaultTarget(root, p); e == nil {
			if s, e := os.Lstat(p); e == nil && s.Mode().IsRegular() {
				rel, _ := filepath.Rel(root, p)
				hidden := false
				for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
					if hiddenFolder(part) {
						hidden = true
						break
					}
				}
				if !hidden {
					return p, nil
				}
			}
		}
	}
	if ref.Wiki && !strings.ContainsAny(target, "/\\") {
		files, e := listVaultFiles(root)
		if e != nil {
			return "", e
		}
		var matches []string
		for _, f := range files {
			if strings.EqualFold(filepath.Base(f.Path), target) {
				matches = append(matches, f.Path)
			}
		}
		if len(matches) == 1 {
			return filepath.Join(root, filepath.FromSlash(matches[0])), nil
		}
		if len(matches) > 1 {
			return "", fmt.Errorf("Multiple files match this name. Use a full vault-relative path")
		}
	}
	return "", fmt.Errorf("Linked file not found inside this vault: %s", ref.Target)
}

// Common tags frontmatter forms; no YAML rewriting or general YAML evaluator.
func frontmatterTags(body string) []string {
	lines := strings.Split(strings.ReplaceAll(strings.TrimPrefix(body, "\ufeff"), "\r\n", "\n"), "\n")
	if len(lines) < 3 || strings.TrimSpace(lines[0]) != "---" {
		return nil
	}
	end := -1
	for j := 1; j < len(lines); j++ {
		if strings.TrimSpace(lines[j]) == "---" {
			end = j
			break
		}
	}
	if end < 0 {
		return nil
	}
	var tags []string
	add := func(s string) {
		s = strings.Trim(strings.TrimSpace(s), `"'`)
		s = strings.TrimPrefix(s, "#")
		if s == "" {
			return
		}
		if m := inlineTag.FindStringSubmatch("#" + s); len(m) == 2 && m[1] == s {
			tags = append(tags, strings.ToLower(s))
		}
	}
	for j := 1; j < end; j++ {
		if !strings.HasPrefix(lines[j], "tags:") {
			continue
		}
		value := strings.TrimSpace(strings.TrimPrefix(lines[j], "tags:"))
		if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
			for _, s := range strings.Split(value[1:len(value)-1], ",") {
				add(s)
			}
		} else if value == "" {
			for k := j + 1; k < end; k++ {
				line := strings.TrimSpace(lines[k])
				if !strings.HasPrefix(line, "- ") {
					break
				}
				add(strings.TrimPrefix(line, "- "))
			}
		} else {
			add(value)
		}
		break
	}
	return tags
}
