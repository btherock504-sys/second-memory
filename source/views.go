package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

const maxViewBytes = 8 << 20

type canvasItem map[string]json.RawMessage

func (m canvasItem) str(k string) string { var v string; _ = json.Unmarshal(m[k], &v); return v }
func (m canvasItem) num(k string) int    { var v int; _ = json.Unmarshal(m[k], &v); return v }
func (m canvasItem) put(k string, v any) { m[k], _ = json.Marshal(v) }

type canvasDoc struct {
	raw          canvasItem
	Nodes, Edges []canvasItem
}

func emptyCanvas() *canvasDoc { return &canvasDoc{canvasItem{}, []canvasItem{}, []canvasItem{}} }
func decodeCanvas(b []byte) (*canvasDoc, error) {
	if len(b) > maxViewBytes {
		return nil, fmt.Errorf("Canvas exceeds the 8 MB editor limit")
	}
	d := emptyCanvas()
	if e := json.Unmarshal(b, &d.raw); e != nil {
		return nil, e
	}
	if d.raw == nil {
		return nil, fmt.Errorf("Expected a Canvas object")
	}
	if e := json.Unmarshal(d.raw["nodes"], &d.Nodes); e != nil {
		return nil, fmt.Errorf("Invalid Canvas nodes: %w", e)
	}
	if e := json.Unmarshal(d.raw["edges"], &d.Edges); e != nil {
		return nil, fmt.Errorf("Invalid Canvas edges: %w", e)
	}
	if d.Nodes == nil || d.Edges == nil {
		return nil, fmt.Errorf("Canvas nodes and edges must be arrays")
	}
	if len(d.Nodes) > 2000 || len(d.Edges) > 8000 {
		return nil, fmt.Errorf("Canvas exceeds the editor limit (2,000 cards or 8,000 edges)")
	}
	ids := map[string]bool{}
	nodes := map[string]bool{}
	for _, n := range d.Nodes {
		id := n.str("id")
		if id == "" || ids[id] || n.str("type") == "" {
			return nil, fmt.Errorf("Invalid or duplicate Canvas card ID")
		}
		ids[id] = true
		nodes[id] = true
		for _, k := range []string{"x", "y", "width", "height"} {
			var v int
			if e := json.Unmarshal(n[k], &v); e != nil || bytes.Equal(n[k], []byte("null")) || v < -1000000 || v > 1000000 || ((k == "width" || k == "height") && (v < 1 || v > 100000)) {
				return nil, fmt.Errorf("Invalid Canvas card geometry: %s", id)
			}
		}
	}
	for _, e := range d.Edges {
		id := e.str("id")
		if id == "" || ids[id] || !nodes[e.str("fromNode")] || !nodes[e.str("toNode")] {
			return nil, fmt.Errorf("Invalid Canvas edge ID or endpoint")
		}
		ids[id] = true
	}
	return d, nil
}
func (d *canvasDoc) encode() ([]byte, error) {
	d.raw.put("nodes", d.Nodes)
	d.raw.put("edges", d.Edges)
	b, e := json.MarshalIndent(d.raw, "", "  ")
	if e == nil && len(b) > maxViewBytes {
		return nil, fmt.Errorf("Canvas exceeds the 8 MB editor limit")
	}
	return b, e
}
func viewID() (string, error) {
	var b [16]byte
	_, e := rand.Read(b[:])
	return hex.EncodeToString(b[:]), e
}
func (d *canvasDoc) node(id string) canvasItem {
	for _, n := range d.Nodes {
		if n.str("id") == id {
			return n
		}
	}
	return nil
}
func (d *canvasDoc) add(kind, content string, x, y int) (string, error) {
	if len(d.Nodes) >= 2000 {
		return "", fmt.Errorf("Canvas card limit reached")
	}
	id, e := viewID()
	if e != nil {
		return "", e
	}
	n := canvasItem{}
	n.put("id", id)
	n.put("type", kind)
	n.put("x", x)
	n.put("y", y)
	n.put("width", 300)
	n.put("height", 180)
	switch kind {
	case "text":
		n.put("text", content)
	case "file":
		n.put("file", content)
	case "group":
		n.put("label", content)
		n.put("width", 460)
		n.put("height", 300)
	case "link":
		n.put("url", content)
	default:
		return "", fmt.Errorf("Unsupported new card type")
	}
	d.Nodes = append(d.Nodes, n)
	return id, nil
}
func (d *canvasDoc) connect(from, to string) error {
	if from == to || d.node(from) == nil || d.node(to) == nil {
		return fmt.Errorf("Select two different cards")
	}
	for _, e := range d.Edges {
		if e.str("fromNode") == from && e.str("toNode") == to {
			return fmt.Errorf("These cards are already connected")
		}
	}
	if len(d.Edges) >= 8000 {
		return fmt.Errorf("Canvas edge limit reached")
	}
	id, e := viewID()
	if e != nil {
		return e
	}
	v := canvasItem{}
	v.put("id", id)
	v.put("fromNode", from)
	v.put("toNode", to)
	v.put("toEnd", "arrow")
	d.Edges = append(d.Edges, v)
	return nil
}
func (d *canvasDoc) removeNode(id string) {
	for j, n := range d.Nodes {
		if n.str("id") == id {
			d.Nodes = append(d.Nodes[:j], d.Nodes[j+1:]...)
			break
		}
	}
	edges := d.Edges[:0]
	for _, e := range d.Edges {
		if e.str("fromNode") != id && e.str("toNode") != id {
			edges = append(edges, e)
		}
	}
	d.Edges = edges
}
func (d *canvasDoc) removeEdge(id string) {
	for j, e := range d.Edges {
		if e.str("id") == id {
			d.Edges = append(d.Edges[:j], d.Edges[j+1:]...)
			return
		}
	}
}
func (d *canvasDoc) hit(x, y float64) string {
	for j := len(d.Nodes) - 1; j >= 0; j-- {
		n := d.Nodes[j]
		if x >= float64(n.num("x")) && x <= float64(n.num("x")+n.num("width")) && y >= float64(n.num("y")) && y <= float64(n.num("y")+n.num("height")) {
			return n.str("id")
		}
	}
	return ""
}
func viewTarget(root, rel string) (string, error) {
	if !filepath.IsLocal(filepath.FromSlash(rel)) {
		return "", fmt.Errorf("View path must stay inside vault")
	}
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		if hiddenFolder(part) {
			return "", fmt.Errorf("Hidden vault files cannot be edited as views")
		}
	}
	target := filepath.Join(root, filepath.FromSlash(rel))
	if e := checkVaultTarget(root, target); e != nil {
		return "", e
	}
	return target, nil
}
func readView(root, rel string) ([]byte, error) {
	target, e := viewTarget(root, rel)
	if e != nil {
		return nil, e
	}
	s, e := os.Lstat(target)
	if e != nil {
		return nil, e
	}
	if !s.Mode().IsRegular() || s.Size() > maxViewBytes {
		return nil, fmt.Errorf("View must be a regular file under 8 MB")
	}
	f, e := os.Open(target)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, maxViewBytes+1))
	if e == nil && len(b) > maxViewBytes {
		return nil, fmt.Errorf("View exceeds size limit")
	}
	return b, e
}
func saveView(root, rel string, original, data []byte) error {
	if len(data) > maxViewBytes {
		return fmt.Errorf("View exceeds size limit")
	}
	old, e := readView(root, rel)
	if e != nil {
		return e
	}
	if !bytes.Equal(old, original) {
		return fmt.Errorf("This view was changed externally. Reopen it before saving; your changes were not written")
	}
	target, e := viewTarget(root, rel)
	if e != nil {
		return e
	}
	return atomicWrite(target, data)
}
func createView(root, stem, ext string, data []byte) (string, error) {
	for j := 0; j < 1000; j++ {
		name := stem + ext
		if j > 0 {
			name = fmt.Sprintf("%s (%d)%s", stem, j, ext)
		}
		rel := filepath.Join("Views", name)
		e := writeNewFile(root, rel, data)
		if os.IsExist(e) {
			continue
		}
		return filepath.ToSlash(rel), e
	}
	return "", fmt.Errorf("Too many views with this name")
}

// Native saved database definitions are separate from .base files. Never
// pretend to evaluate arbitrary Obsidian formulas or rewrite imported YAML.
type dbView struct {
	Version  int    `json:"version"`
	Query    string `json:"query"`
	Sort     string `json:"sort"`
	Desc     bool   `json:"descending"`
	Property string `json:"property"`
}

func defaultDB() dbView { return dbView{Version: 1, Sort: "name", Property: "priority"} }
func decodeDB(b []byte) (dbView, error) {
	var v dbView
	e := json.Unmarshal(b, &v)
	if e != nil {
		return v, e
	}
	if v.Version != 1 {
		return v, fmt.Errorf("Unsupported database view version")
	}
	switch v.Sort {
	case "name", "folder", "status", "tags", "property":
	default:
		return v, fmt.Errorf("Unsupported database sort")
	}
	if !validProperty(v.Property) {
		return v, fmt.Errorf("Invalid property name")
	}
	return v, nil
}
func validProperty(s string) bool {
	if s == "" || len(s) > 80 {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' {
			return false
		}
	}
	return true
}

// Only ordinary single-line YAML scalar properties are interpreted. Complex
// values are left untouched; unknown YAML is not reserialized.
func fmBounds(body string) ([]string, int, bool) {
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	if len(lines) == 0 || strings.TrimPrefix(lines[0], "\ufeff") != "---" {
		return lines, 0, false
	}
	for j := 1; j < len(lines); j++ {
		if lines[j] == "---" || lines[j] == "..." {
			return lines, j, true
		}
	}
	return lines, -1, true
}
func simpleScalar(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", false
	}
	if s[0] == '"' {
		v, e := strconv.Unquote(s)
		return v, e == nil
	}
	if s[0] == '\'' {
		if len(s) < 2 || s[len(s)-1] != '\'' {
			return "", false
		}
		inner := s[1 : len(s)-1]
		if strings.Contains(strings.ReplaceAll(inner, "''", ""), "'") {
			return "", false
		}
		return strings.ReplaceAll(inner, "''", "'"), true
	}
	if strings.ContainsAny(s, "[]{}|>&*!#\"'`\t") || strings.Contains(s, ": ") || s[0] == '?' || s[0] == '%' || s[0] == '@' {
		return "", false
	}
	return s, true
}
func noteProperty(body, key string) string {
	lines, end, has := fmBounds(body)
	if !has || end < 1 {
		return ""
	}
	prefix := key + ":"
	for j := 1; j < end; j++ {
		if strings.HasPrefix(lines[j], prefix) {
			v, ok := simpleScalar(strings.TrimPrefix(lines[j], prefix))
			if ok {
				return v
			}
			return ""
		}
	}
	return ""
}

var scalarKey = regexp.MustCompile(`^[\pL\pN_-]+:`)

func replaceStatus(body, value string) (string, error) {
	return replaceScalarProperty(body, "status", value)
}
func replaceScalarProperty(body, key, value string) (string, error) {
	if !validProperty(key) {
		return "", fmt.Errorf("Invalid property name")
	}
	prefix := key + ":"
	value = strings.TrimSpace(value)
	if len(value) > 200 || strings.ContainsAny(value, "\r\n\x00") {
		return "", fmt.Errorf("Use a short single-line status")
	}
	lines, end, has := fmBounds(body)
	if has && end < 1 {
		return "", fmt.Errorf("Unclosed frontmatter; edit this note manually")
	}
	newline := "\n"
	if strings.Contains(body, "\r\n") {
		if strings.Contains(strings.ReplaceAll(body, "\r\n", ""), "\n") {
			return "", fmt.Errorf("Mixed line endings; edit the note manually")
		}
		newline = "\r\n"
	}
	encoded, _ := json.Marshal(value)
	entry := prefix + " " + string(encoded)
	if !has {
		bom := ""
		if strings.HasPrefix(body, "\ufeff") {
			bom = "\ufeff"
			body = strings.TrimPrefix(body, bom)
		}
		return bom + "---" + newline + entry + newline + "---" + newline + body, nil
	}
	at := -1
	seenKey := false
	for j := 1; j < end; j++ {
		line := lines[j]
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		if strings.HasPrefix(line, " ") {
			if !seenKey {
				return "", fmt.Errorf("Indented root frontmatter; edit manually")
			}
			continue
		}
		if !scalarKey.MatchString(line) {
			return "", fmt.Errorf("Frontmatter uses complex keys or a non-mapping structure; edit this note manually")
		}
		seenKey = true
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		if at >= 0 {
			return "", fmt.Errorf("Duplicate property; edit manually")
		}
		value := strings.TrimSpace(strings.TrimPrefix(line, prefix))
		if value != "" {
			if _, ok := simpleScalar(value); !ok {
				return "", fmt.Errorf("Property is not a supported scalar; edit manually")
			}
		}
		for k := j + 1; k < end; k++ {
			next := lines[k]
			if strings.TrimSpace(next) == "" || strings.HasPrefix(strings.TrimSpace(next), "#") {
				continue
			}
			if strings.HasPrefix(next, " ") || strings.HasPrefix(next, "\t") {
				return "", fmt.Errorf("Multiline property; edit manually")
			}
			break
		}
		at = j
	}
	if at >= 0 {
		lines[at] = entry
	} else {
		lines = append(lines[:end], append([]string{entry}, lines[end:]...)...)
	}
	return strings.Join(lines, newline), nil
}

type dbRow struct {
	Index                                int
	Name, Folder, Status, Tags, Property string
}

func databaseRows(ns []Note, v dbView) []dbRow {
	out := []dbRow{}
	for j, n := range ns {
		folder := filepath.ToSlash(filepath.Dir(n.Path))
		if folder == "." {
			folder = ""
		}
		tags := append([]string{}, frontmatterTags(n.Text)...)
		for _, m := range inlineTag.FindAllStringSubmatch(maskNoteCode(n.Text), -1) {
			if len(m) > 1 {
				tags = append(tags, strings.ToLower(m[1]))
			}
		}
		seen := map[string]bool{}
		unique := []string{}
		for _, t := range tags {
			if !seen[t] {
				seen[t] = true
				unique = append(unique, t)
			}
		}
		sort.Strings(unique)
		r := dbRow{j, filepath.Base(n.Title), folder, noteProperty(n.Text, "status"), strings.Join(unique, ", "), noteProperty(n.Text, v.Property)}
		match := true
		for _, term := range strings.Fields(strings.ToLower(v.Query)) {
			field, word, ok := strings.Cut(term, ":")
			hay := strings.ToLower(n.Title + " " + r.Status + " " + r.Tags + " " + r.Property)
			if ok {
				switch field {
				case "status":
					hay = strings.ToLower(r.Status)
				case "tag":
					hay = strings.ToLower(r.Tags)
				case "path":
					hay = strings.ToLower(r.Folder)
				case "prop":
					hay = strings.ToLower(r.Property)
				default:
					word = term
				}
			} else {
				word = term
			}
			if !strings.Contains(hay, word) {
				match = false
				break
			}
		}
		if match {
			out = append(out, r)
		}
	}
	key := func(r dbRow) string {
		switch v.Sort {
		case "folder":
			return r.Folder
		case "status":
			return r.Status
		case "tags":
			return r.Tags
		case "property":
			return r.Property
		}
		return r.Name
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := strings.ToLower(key(out[i])), strings.ToLower(key(out[j]))
		if a == b {
			return strings.ToLower(ns[out[i].Index].Title) < strings.ToLower(ns[out[j].Index].Title)
		}
		if v.Desc {
			return a > b
		}
		return a < b
	})
	return out
}

// Compare exact bytes, including line endings, before adding a revision.
func saveDatabaseStatus(root string, n Note, value string) (string, error) {
	target := filepath.Join(notesDir(root), n.Path)
	if e := checkVaultTarget(root, target); e != nil {
		return "", e
	}
	old, e := os.ReadFile(target)
	if e != nil {
		return "", e
	}
	if string(old) != n.Text {
		return "", fmt.Errorf("Note changed on disk. Refresh the database before editing status")
	}
	body, e := replaceStatus(n.Text, value)
	if e != nil {
		return "", e
	}
	if body != n.Text {
		if e = saveNote(root, n.Path, body); e != nil {
			return "", e
		}
	}
	return body, nil
}
