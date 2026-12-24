package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
)

// Capture creates a separate Markdown file, never appending to or replacing an existing note.
func captureNote(root, body string, task bool, now time.Time) (string, error) {
	body = strings.TrimSpace(strings.ReplaceAll(body, "\r\n", "\n"))
	if body == "" {
		return "", fmt.Errorf("Write something to capture first")
	}
	if len(body) > 256*1024 {
		return "", fmt.Errorf("Capture is limited to 256 KiB; use the note editor for longer notes")
	}
	first := strings.SplitN(body, "\n", 2)[0]
	first = strings.TrimSpace(strings.TrimLeft(first, "#- *"))
	var title strings.Builder
	for _, r := range []rune(first) {
		if title.Len() >= 60 {
			break
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || r == ' ' {
			title.WriteRune(r)
		} else {
			title.WriteRune(' ')
		}
	}
	label := strings.Join(strings.Fields(title.String()), " ")
	if label == "" {
		label = "Quick capture"
	}
	if task {
		var lines []string
		for _, line := range strings.Split(body, "\n") {
			line = strings.TrimSpace(line)
			if line != "" {
				lines = append(lines, "- [ ] "+line)
			}
		}
		body = strings.Join(lines, "\n")
	}
	stamp := now.Format("2006-01-02 150405.000")
	for n := 0; n < 100; n++ {
		suffix := ""
		if n > 0 {
			suffix = fmt.Sprintf(" (%d)", n+1)
		}
		path := filepath.Join("00 - Inbox", stamp+" - "+label+suffix+".md")
		if e := ensureNoteParents(root, path); e != nil {
			return "", e
		}
		rel, e := filepath.Rel(root, filepath.Join(notesDir(root), path))
		if e != nil {
			return "", e
		}
		e = writeNewFile(root, rel, []byte(body+"\n"))
		if os.IsExist(e) {
			continue
		}
		if e != nil {
			return "", e
		}
		return path, nil
	}
	return "", fmt.Errorf("Too many captures with the same name; retry")
}

func captureFolderNote(n Note) bool {
	return strings.HasPrefix(strings.ToLower(filepath.ToSlash(n.Path)), "00 - inbox/")
}

// Recent items use real file modification times, not alphabetical order or fabricated history.
func recentNoteIndices(root string, ns []Note) []int {
	type entry struct {
		index int
		at    time.Time
	}
	var entries []entry
	for j, n := range ns {
		if f, e := os.Stat(filepath.Join(notesDir(root), n.Path)); e == nil && f.Mode().IsRegular() {
			entries = append(entries, entry{j, f.ModTime()})
		}
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].at.After(entries[j].at) })
	out := make([]int, len(entries))
	for j, e := range entries {
		out[j] = e.index
	}
	return out
}

// An unlinked note has neither an incoming nor an outgoing resolved link to another note.
func unlinkedNoteIndices(ns []Note, edges [][2]int) []int {
	connected := make([]bool, len(ns))
	for _, edge := range edges {
		a, b := edge[0], edge[1]
		if a >= 0 && a < len(ns) && b >= 0 && b < len(ns) && a != b {
			connected[a] = true
			connected[b] = true
		}
	}
	var out []int
	for j := range ns {
		if !connected[j] {
			out = append(out, j)
		}
	}
	return out
}
func filterReview(ns []Note, matches, review []int, mode string) []int {
	if mode != "review" && mode != "inbox" {
		return matches
	}
	allowed := map[int]bool{}
	for _, j := range review {
		allowed[j] = true
	}
	var out []int
	for _, j := range matches {
		if j >= 0 && j < len(ns) && ((mode == "review" && allowed[j]) || (mode == "inbox" && inboxNote(ns[j]))) {
			out = append(out, j)
		}
	}
	return out
}

// Select a contiguous passage that covers more distinct query terms than the
// opening excerpt. No additional text is sent; the existing approval preview
// still displays the exact excerpt. Ties favor earlier context.
func aiPassage(body, question string, limit int) string {
	if limit <= 0 {
		return ""
	}
	r := []rune(body)
	if len(r) <= limit {
		return body
	}
	terms := aiTerms(question)
	if len(terms) == 0 {
		return clipRunes(body, limit)
	}
	score := func(part []rune) int {
		lower := strings.ToLower(string(part))
		n := 0
		for _, term := range terms {
			if strings.Contains(lower, term) {
				n++
			}
		}
		return n
	}
	bestStart, bestScore := 0, score(r[:limit])
	if bestScore == len(terms) {
		return clipRunes(body, limit)
	}
	// Overlap ensures a relevant phrase crossing a window boundary is still found.
	step := maxIntBrain(1, limit/3)
	for start := step; start < len(r); start += step {
		if start+limit > len(r) {
			start = len(r) - limit
		}
		sc := score(r[start : start+limit])
		if sc > bestScore {
			bestStart, bestScore = start, sc
		}
		if bestScore == len(terms) || start+limit == len(r) {
			break
		}
	}
	if bestStart == 0 {
		return clipRunes(body, limit)
	}
	// Explicit omission markers distinguish an excerpt from a complete note.
	const earlier = "[Earlier content omitted]\n"
	const later = "\n[Excerpt truncated]"
	start := bestStart
	end := start + limit
	result := earlier + string(r[start:end])
	if end < len(r) {
		result += later
	}
	return result
}
func maxIntBrain(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func inboxNote(n Note) bool {
	return captureFolderNote(n) && noteProperty(n.Text, "secondmemory_reviewed") != "yes"
}
func setCaptureReviewed(root string, n Note, reviewed bool) (string, error) {
	if !captureFolderNote(n) {
		return "", fmt.Errorf("This note is not in the capture inbox")
	}
	if e := checkDiskVersion(root, n.Path, strings.ReplaceAll(n.Text, "\r\n", "\n")); e != nil {
		return "", e
	}
	value := "no"
	if reviewed {
		value = "yes"
	}
	body, e := replaceScalarProperty(n.Text, "secondmemory_reviewed", value)
	if e != nil {
		return "", e
	}
	if e = saveNote(root, n.Path, body); e != nil {
		return "", e
	}
	return body, nil
}
