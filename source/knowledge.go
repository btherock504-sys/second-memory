package main

import (
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf16"
)

// The index is derived from Markdown, not a new database. A duplicate basename
// is never resolved arbitrarily; a full path or an unambiguous sibling wins.
type noteIndex struct {
	Notes []Note
	Full  map[string]int
	Base  map[string][]int
}

func linkFile(s string) string {
	s = strings.SplitN(strings.SplitN(s, "|", 2)[0], "#", 2)[0]
	s = strings.ReplaceAll(strings.TrimSpace(s), `\`, "/")
	if strings.HasSuffix(strings.ToLower(s), ".md") {
		s = s[:len(s)-3]
	}
	return s
}
func newNoteIndex(ns []Note) *noteIndex {
	x := &noteIndex{Notes: ns, Full: map[string]int{}, Base: map[string][]int{}}
	for j, n := range ns {
		key := strings.ToLower(linkFile(n.Title))
		x.Full[key] = j
		b := path.Base(key)
		x.Base[b] = append(x.Base[b], j)
	}
	return x
}
func (x *noteIndex) Resolve(from int, target string) int {
	target = strings.ToLower(linkFile(target))
	if target == "" {
		if from >= 0 && from < len(x.Notes) {
			return from
		}
		return -1
	}
	if j, ok := x.Full[target]; ok {
		return j
	}
	if from >= 0 && from < len(x.Notes) {
		relative := path.Clean(path.Join(path.Dir(strings.ReplaceAll(x.Notes[from].Title, `\`, "/")), target))
		if !strings.HasPrefix(relative, "../") {
			if j, ok := x.Full[strings.ToLower(relative)]; ok {
				return j
			}
		}
	}
	if !strings.Contains(target, "/") && len(x.Base[target]) == 1 {
		return x.Base[target][0]
	}
	return -1
}

type noteReference struct {
	Target     string
	Start, End int
}

var markdownReference = regexp.MustCompile(`\[[^\]\n]*\]\((<[^>\n]+>|[^)\n]+)\)`)

// Mask code while retaining byte offsets for editor link activation. This is
// intentionally a lightweight Markdown scanner, not a full CommonMark renderer.
func maskNoteCode(text string) string {
	b := []byte(text)
	fence := byte(0)
	fenceLen := 0
	offset := 0
	for _, line := range strings.SplitAfter(text, "\n") {
		trimmed := strings.TrimSpace(line)
		ch := byte(0)
		count := 0
		if len(trimmed) > 0 && (trimmed[0] == '`' || trimmed[0] == '~') {
			ch = trimmed[0]
			for count < len(trimmed) && trimmed[count] == ch {
				count++
			}
		}
		fenced := fence != 0
		if fence == 0 && count >= 3 {
			fence = ch
			fenceLen = count
			fenced = true
		} else if fence != 0 && ch == fence && count >= fenceLen && strings.TrimSpace(trimmed[count:]) == "" {
			fence = 0
			fenced = true
		}
		if fenced {
			for k := offset; k < offset+len(line); k++ {
				if b[k] != '\n' && b[k] != '\r' {
					b[k] = ' '
				}
			}
		} else {
			for k := 0; k < len(line); k++ {
				if line[k] != '`' || (k > 0 && line[k-1] == '\\') {
					continue
				}
				n := 1
				for k+n < len(line) && line[k+n] == '`' {
					n++
				}
				end := strings.Index(line[k+n:], strings.Repeat("`", n))
				if end >= 0 {
					end = k + n + end + n
					for q := k; q < end; q++ {
						b[offset+q] = ' '
					}
					k = end - 1
				}
			}
		}
		offset += len(line)
	}
	return string(b)
}
func noteReferences(body string) []noteReference {
	clean := maskNoteCode(body)
	var refs []noteReference
	for _, m := range wiki.FindAllStringSubmatchIndex(clean, -1) {
		if m[0] > 0 && clean[m[0]-1] == '\\' {
			continue
		}
		if !knownAsset(clean[m[2]:m[3]]) {
			refs = append(refs, noteReference{clean[m[2]:m[3]], m[0], m[1]})
		}
	}
	for _, m := range markdownReference.FindAllStringSubmatchIndex(clean, -1) {
		if m[0] > 0 && (clean[m[0]-1] == '!' || clean[m[0]-1] == '\\') {
			continue
		}
		target := strings.TrimSpace(clean[m[2]:m[3]])
		if strings.HasPrefix(target, "<") && strings.HasSuffix(target, ">") {
			target = target[1 : len(target)-1]
		} else {
			target = strings.SplitN(target, ` "`, 2)[0]
		}
		decoded, err := url.PathUnescape(target)
		if err != nil {
			continue
		}
		if strings.Contains(decoded, ":") || strings.HasPrefix(decoded, "//") || strings.Contains(decoded, "?") {
			continue
		}
		filePart := strings.SplitN(decoded, "#", 2)[0]
		ext := strings.ToLower(path.Ext(filePart))
		if ext != "" && ext != ".md" {
			continue
		} // attachments are not note nodes
		refs = append(refs, noteReference{decoded, m[0], m[1]})
	}
	sort.SliceStable(refs, func(i, j int) bool { return refs[i].Start < refs[j].Start })
	return refs
}
func indexedLinks(ns []Note, index *noteIndex) [][2]int {
	var out [][2]int
	for i, n := range ns {
		seen := map[int]bool{}
		for _, r := range noteReferences(n.Text) {
			j := index.Resolve(i, r.Target)
			if j >= 0 && j != i && !seen[j] {
				out = append(out, [2]int{i, j})
				seen[j] = true
			}
		}
	}
	return out
}
func referenceAtUTF16(body string, pos int) (noteReference, bool) {
	for _, r := range noteReferences(body) {
		start := len(utf16.Encode([]rune(body[:r.Start])))
		end := start + len(utf16.Encode([]rune(body[r.Start:r.End])))
		if pos >= start && pos < end {
			return r, true
		}
	}
	return noteReference{}, false
}

func validNotePath(name string) (string, error) {
	name = strings.ReplaceAll(strings.TrimSpace(name), `\`, "/")
	if name == "" || strings.HasPrefix(name, "/") || len(name) > 220 {
		return "", fmt.Errorf("Use a relative note path such as Projects/My note")
	}
	parts := strings.Split(name, "/")
	for i, part := range parts {
		if part == "" || strings.HasPrefix(part, ".") || part != strings.TrimSpace(part) {
			return "", fmt.Errorf("Folder names cannot be empty, dot paths, or have surrounding spaces")
		}
		clean, err := noteName(part)
		if err != nil {
			return "", err
		}
		if i == len(parts)-1 {
			parts[i] = clean
		} else if strings.HasSuffix(part, ".") {
			return "", fmt.Errorf("Invalid folder name")
		}
	}
	return filepath.FromSlash(strings.Join(parts, "/")), nil
}
func ensureNoteParents(root, notePath string) error {
	// Reject links/reparse-like symlinks in every component we traverse.
	base := notesDir(root)
	if e := checkVaultTarget(root, filepath.Join(base, notePath)); e != nil {
		return e
	}
	parent := filepath.Dir(notePath)
	if !filepath.IsLocal(notePath) {
		return fmt.Errorf("Note path must stay inside the vault")
	}
	cur := base
	components := []string{}
	if parent != "." {
		components = strings.Split(filepath.ToSlash(parent), "/")
	}
	for _, part := range append([]string{""}, components...) {
		if part != "" {
			cur = filepath.Join(cur, part)
		}
		info, err := os.Lstat(cur)
		if os.IsNotExist(err) {
			if err = os.Mkdir(cur, 0755); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return fmt.Errorf("A note folder is not a regular directory: %s", cur)
		}
	}
	return nil
}
func createNoteFolder(root, name string) error {
	p, err := validNotePath(strings.TrimRight(name, "/\\") + "/__folder_check__")
	if err != nil {
		return err
	}
	return ensureNoteParents(root, p)
}
func vaultFolders(root string) []string {
	var out []string
	base := notesDir(root)
	_ = walkVaultNotes(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && p != base {
			rel, e := filepath.Rel(base, p)
			if e == nil {
				out = append(out, filepath.ToSlash(rel))
			}
		}
		return nil
	})
	return out
}

type explorerRow struct {
	Label, Folder string
	Note, Depth   int
	IsFolder      bool
}

func explorerRows(ns []Note, extraFolders []string, collapsed map[string]bool, query string) []explorerRow {
	if strings.TrimSpace(query) != "" {
		var out []explorerRow
		for _, j := range rankedSearch(ns, query) {
			out = append(out, explorerRow{Label: ns[j].Title, Note: j})
		}
		return out
	}
	type dir struct {
		name, full string
		children   map[string]*dir
		files      []int
	}
	root := &dir{children: map[string]*dir{}}
	var add func(string) *dir
	add = func(folder string) *dir {
		d := root
		full := ""
		for _, part := range strings.Split(folder, "/") {
			if part == "" || part == "." {
				continue
			}
			if full != "" {
				full += "/"
			}
			full += part
			if d.children[part] == nil {
				d.children[part] = &dir{name: part, full: full, children: map[string]*dir{}}
			}
			d = d.children[part]
		}
		return d
	}
	for _, folder := range extraFolders {
		add(folder)
	}
	for j, n := range ns {
		folder := path.Dir(strings.ReplaceAll(n.Title, `\`, "/"))
		add(folder).files = append(add(folder).files, j)
	}
	var out []explorerRow
	var walk func(*dir, int)
	walk = func(d *dir, depth int) {
		keys := make([]string, 0, len(d.children))
		for k := range d.children {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return strings.ToLower(keys[i]) < strings.ToLower(keys[j]) })
		for _, k := range keys {
			child := d.children[k]
			out = append(out, explorerRow{child.name, child.full, -1, depth, true})
			if !collapsed[child.full] {
				walk(child, depth+1)
			}
		}
		sort.SliceStable(d.files, func(i, j int) bool {
			return strings.ToLower(path.Base(ns[d.files[i]].Title)) < strings.ToLower(path.Base(ns[d.files[j]].Title))
		})
		for _, j := range d.files {
			out = append(out, explorerRow{path.Base(ns[j].Title), d.full, j, depth, false})
		}
	}
	walk(root, 0)
	return out
}
