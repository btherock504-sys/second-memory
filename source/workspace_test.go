package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestRankedSearch(t *testing.T) {
	ns := []Note{{Title: "Alpha", Text: "beta"}, {Title: "Beta alpha", Text: ""}, {Title: "Other", Text: "alpha beta"}, {Title: "No match", Text: "alpha"}}
	if got := rankedSearch(ns, "alpha beta"); !reflect.DeepEqual(got, []int{1, 0, 2}) {
		t.Fatal(got)
	}
	if got := rankedSearch(ns, " "); len(got) != 4 {
		t.Fatal(got)
	}
}
func TestRelatedNotes(t *testing.T) {
	ns := []Note{{Title: "A", Text: "[[B]]"}, {Title: "B", Text: "[[A]]"}}
	rows := relatedNotes(ns, 0, "[[B]] [[B|alias]] [[Missing]]")
	if len(rows) != 3 || rows[0].Target != 1 || rows[1].Target != -1 || rows[2].Target != 1 {
		t.Fatal(rows)
	}
}
func TestPrefs(t *testing.T) {
	p := filepath.Join(t.TempDir(), "prefs.json")
	v := readPrefs(p)
	if v.FontSize != 16 {
		t.Fatal(v)
	}
	v.Light = true
	v.MonoEditor = true
	v.FontSize = 20
	v.LastNotes["Vault"] = "A.md"
	if err := writePrefs(p, v); err != nil {
		t.Fatal(err)
	}
	if got := readPrefs(p); !reflect.DeepEqual(got, v) {
		t.Fatal(got)
	}
	os.WriteFile(p, []byte("broken"), 0600)
	if got := readPrefs(p); got.FontSize != 16 || got.Light {
		t.Fatal(got)
	}
}
func TestDiskVersion(t *testing.T) {
	r := t.TempDir()
	if err := initVault(r); err != nil {
		t.Fatal(err)
	}
	if err := saveNote(r, "A.md", "old\r\ntext"); err != nil {
		t.Fatal(err)
	}
	if err := checkDiskVersion(r, "A.md", "old\ntext"); err != nil {
		t.Fatal(err)
	}
	if err := checkDiskVersion(r, "A.md", "other"); err == nil {
		t.Fatal("missed conflict")
	}
	os.Remove(filepath.Join(r, "notes", "A.md"))
	if err := checkDiskVersion(r, "A.md", "old\ntext"); err == nil {
		t.Fatal("missed deletion")
	}
}
