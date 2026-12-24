package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCollectTasks(t *testing.T) {
	ns := []Note{{Title: "A", Text: "# A\n- [ ] First\n```md\n- [ ] Example\n```\n  * [X] Second\n~~~\n- [ ] Hidden\n~~~\n"}}
	a := collectTasks(ns)
	if len(a) != 2 || a[0].Line != 1 || a[0].Done || !a[1].Done || a[1].Text != "Second" {
		t.Fatal(a)
	}
}
func TestToggleTask(t *testing.T) {
	body := "Header\r\n  - [ ] Task\r\nOther\r\n"
	task := collectTasks([]Note{{Text: body}})[0]
	got, e := toggleTask(body, task)
	if e != nil || got != "Header\r\n  - [x] Task\r\nOther\r\n" {
		t.Fatal(got, e)
	}
	if _, e = toggleTask(got, task); e == nil {
		t.Fatal("accepted stale task")
	}
	task = collectTasks([]Note{{Text: got}})[0]
	got, e = toggleTask(got, task)
	if e != nil || got != body {
		t.Fatal(got, e)
	}
}
func TestTaskPersistence(t *testing.T) {
	root := t.TempDir()
	if e := initVault(root); e != nil {
		t.Fatal(e)
	}
	if e := saveNote(root, "A.md", "- [ ] Test\n"); e != nil {
		t.Fatal(e)
	}
	ns, e := notes(root)
	if e != nil {
		t.Fatal(e)
	}
	a := collectTasks(ns)
	body, e := toggleTask(ns[0].Text, a[0])
	if e != nil {
		t.Fatal(e)
	}
	if e = saveNote(root, "A.md", body); e != nil {
		t.Fatal(e)
	}
	ns, e = notes(root)
	if e != nil || !collectTasks(ns)[0].Done {
		t.Fatal(ns, e)
	}
	h, e := os.ReadDir(filepath.Join(root, "history", "A.md"))
	if e != nil || len(h) != 1 {
		t.Fatal(h, e)
	}
}
func TestCalendar(t *testing.T) {
	d := time.Date(2024, 2, 29, 12, 0, 0, 0, time.UTC)
	a := monthDays(d)
	if len(a) != 42 || a[0].Weekday() != time.Sunday || a[0].Format("2006-01-02") != "2024-01-28" || a[32].Format("2006-01-02") != "2024-02-29" {
		t.Fatal(a)
	}
	title, body := dailyTemplate(d)
	if title != "Daily - 2024-02-29" || !strings.Contains(body, "Thursday, February 29, 2024") {
		t.Fatal(title, body)
	}
}
func TestModuleTemplates(t *testing.T) {
	seen := map[string]bool{}
	for _, m := range modules {
		if seen[m.Title] || !strings.HasPrefix(m.Body, "# "+m.Title) {
			t.Fatal(m.Title)
		}
		seen[m.Title] = true
		if _, e := noteName(m.Title); e != nil {
			t.Fatal(e)
		}
	}
	if len(seen) != 8 {
		t.Fatal(seen)
	}
}
func TestSearchContext(t *testing.T) {
	ns := []Note{{Title: "Alpha", Text: "match"}, {Title: "Private", Text: "unrelated"}}
	s := searchContext(ns, "match")
	if !strings.Contains(s, "# Alpha") || strings.Contains(s, "Private") {
		t.Fatal(s)
	}
}
func TestMixedLineEndings(t *testing.T) {
	body := "Header\r\n- [ ] Task\nOther\r\n"
	task := collectTasks([]Note{{Text: body}})[0]
	got, e := toggleTask(body, task)
	if e != nil || got != "Header\r\n- [x] Task\nOther\r\n" {
		t.Fatal(got, e)
	}
}
