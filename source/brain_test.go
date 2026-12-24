package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestQuickCapturePreservesExistingNotes(t *testing.T) {
	root := t.TempDir()
	if e := initVault(root); e != nil {
		t.Fatal(e)
	}
	if e := saveNote(root, "Existing.md", "original"); e != nil {
		t.Fatal(e)
	}
	now := time.Date(2026, 1, 1, 9, 5, 0, 0, time.UTC)
	first, e := captureNote(root, "Research: links / sources\nSecond line", false, now)
	if e != nil {
		t.Fatal(e)
	}
	second, e := captureNote(root, "Research: links / sources\nDifferent content", false, now)
	if e != nil || first == second {
		t.Fatal(first, second, e)
	}
	b, e := os.ReadFile(filepath.Join(notesDir(root), first))
	if e != nil || string(b) != "Research: links / sources\nSecond line\n" {
		t.Fatal(string(b), e)
	}
	b, e = os.ReadFile(filepath.Join(notesDir(root), "Existing.md"))
	if e != nil || string(b) != "original" {
		t.Fatal(string(b), e)
	}
	ns, e := notes(root)
	if e != nil || len(ns) != 3 {
		t.Fatal(ns, e)
	}
}
func TestQuickTaskFlatVault(t *testing.T) {
	root := t.TempDir()
	if e := flatSetup(root); e != nil {
		t.Fatal(e)
	}
	p, e := captureNote(root, "Read notes\r\n\r\nSend report", true, time.Now())
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(root, p))
	if e != nil || string(b) != "- [ ] Read notes\n- [ ] Send report\n" {
		t.Fatal(string(b), e)
	}
	ns, e := notes(root)
	if e != nil || len(ns) != 1 || !inboxNote(ns[0]) || len(collectTasks(ns)) != 2 {
		t.Fatal(ns, e)
	}
}
func TestQuickCaptureInvalidAndUnsafe(t *testing.T) {
	root := t.TempDir()
	if e := initVault(root); e != nil {
		t.Fatal(e)
	}
	for _, b := range []string{"  ", strings.Repeat("x", 256*1024+1)} {
		if _, e := captureNote(root, b, false, time.Now()); e == nil {
			t.Fatal("accepted invalid capture")
		}
	}
	if e := os.Symlink(t.TempDir(), filepath.Join(notesDir(root), "00 - Inbox")); e != nil {
		t.Skip(e)
	}
	if _, e := captureNote(root, "Test", false, time.Now()); e == nil {
		t.Fatal("unsafe inbox accepted")
	}
}
func TestRecentActualModifiedTime(t *testing.T) {
	root := t.TempDir()
	if e := initVault(root); e != nil {
		t.Fatal(e)
	}
	for j, name := range []string{"A.md", "B.md", "C.md"} {
		if e := saveNote(root, name, "note"); e != nil {
			t.Fatal(e)
		}
		at := time.Unix(10000+int64(j)*10, 0)
		if e := os.Chtimes(filepath.Join(notesDir(root), name), at, at); e != nil {
			t.Fatal(e)
		}
	}
	ns, e := notes(root)
	if e != nil {
		t.Fatal(e)
	}
	if got := recentNoteIndices(root, ns); !reflect.DeepEqual(got, []int{2, 1, 0}) {
		t.Fatal(got)
	}
}
func TestReviewFiltersResolvedLinks(t *testing.T) {
	ns := []Note{{Path: "A.md", Title: "A", Text: "[[B]]"}, {Path: "B.md", Title: "B"}, {Path: "00 - Inbox/C.md", Title: "00 - Inbox/C", Text: "[[Missing]]"}, {Path: "D.md", Title: "D", Text: "[[D]]"}}
	isolated := unlinkedNoteIndices(ns, links(ns))
	if !reflect.DeepEqual(isolated, []int{2, 3}) {
		t.Fatal(isolated)
	}
	matches := []int{3, 1, 2, 0}
	if got := filterReview(ns, matches, isolated, "review"); !reflect.DeepEqual(got, []int{3, 2}) {
		t.Fatal(got)
	}
	if got := filterReview(ns, matches, isolated, "inbox"); !reflect.DeepEqual(got, []int{2}) {
		t.Fatal(got)
	}
}
func TestAIPassageFindsLateRelevantText(t *testing.T) {
	body := strings.Repeat("Unrelated text. ", 300) + "The migration deadline is January 10. " + strings.Repeat(" filler", 500)
	p, _ := aiPrompt("What is the migration deadline?", []Note{{Title: "Project", Text: body}})
	if !strings.Contains(p, "The migration deadline is January 10.") || !strings.Contains(p, "[Earlier content omitted]") {
		t.Fatal("missing focused passage")
	}
	if len([]rune(aiPassage(body, "migration deadline", 2200))) > 2260 {
		t.Fatal("excerpt too large")
	}
	if got := aiPassage("Short text", "question", 2200); got != "Short text" {
		t.Fatal(got)
	}
}
func TestCaptureReviewRoundTrip(t *testing.T) {
	root := t.TempDir()
	if e := initVault(root); e != nil {
		t.Fatal(e)
	}
	p, e := captureNote(root, "Idea\n[[Research]]", false, time.Now())
	if e != nil {
		t.Fatal(e)
	}
	original, e := os.ReadFile(filepath.Join(notesDir(root), p))
	if e != nil {
		t.Fatal(e)
	}
	n := Note{Path: p, Title: "Idea", Text: string(original)}
	body, e := setCaptureReviewed(root, n, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = setCaptureReviewed(root, n, false); e == nil {
		t.Fatal("stale capture modified")
	}
	n.Text = body
	if inboxNote(n) || !strings.HasSuffix(body, string(original)) {
		t.Fatal(body)
	}
	body, e = setCaptureReviewed(root, n, false)
	if e != nil {
		t.Fatal(e)
	}
	n.Text = body
	if !inboxNote(n) {
		t.Fatal(body)
	}
	rev, e := os.ReadDir(revisionDir(root, p))
	if e != nil || len(rev) != 2 {
		t.Fatal(rev, e)
	}
}
