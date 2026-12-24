package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestVaultLifecycle(t *testing.T) {
	d := t.TempDir()
	r := filepath.Join(d, "Vault")
	if e := initVault(r); e != nil {
		t.Fatal(e)
	}
	if e := saveNote(r, "A.md", "[[B]]\nold"); e != nil {
		t.Fatal(e)
	}
	if e := saveNote(r, "B.md", "note B"); e != nil {
		t.Fatal(e)
	}
	if e := saveNote(r, "A.md", "[[B]]\nnew"); e != nil {
		t.Fatal(e)
	}
	a, e := notes(r)
	if e != nil || len(a) != 2 || len(links(a)) != 1 || a[0].Text != "[[B]]\nnew" {
		t.Fatalf("notes: %v %v", a, e)
	}
	h, e := os.ReadDir(revisionDir(r, "A.md"))
	if e != nil || len(h) != 1 {
		t.Fatalf("revision: %v %v", h, e)
	}
	b, e := os.ReadFile(filepath.Join(revisionDir(r, "A.md"), h[0].Name()))
	if e != nil || string(b) != "[[B]]\nold" {
		t.Fatalf("old content: %s %v", b, e)
	}
	if e = os.WriteFile(filepath.Join(r, "attachments", "test.txt"), []byte("attachment"), 0644); e != nil {
		t.Fatal(e)
	}
	z := filepath.Join(d, "backup.zip")
	if e = backup(r, z); e != nil {
		t.Fatal(e)
	}
	out := filepath.Join(d, "restored")
	if e = restore(z, out); e != nil {
		t.Fatal(e)
	}
	for _, f := range []string{"notes/A.md", "notes/B.md", "attachments/test.txt", "history/A.md/" + h[0].Name()} {
		a, e := os.ReadFile(filepath.Join(r, f))
		if e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(filepath.Join(out, f))
		if e != nil || string(a) != string(b) {
			t.Fatalf("restore mismatch %s", f)
		}
	}
	if e = backup(r, filepath.Join(r, "bad.zip")); e == nil {
		t.Fatal("accepted recursive backup")
	}
	if e = restore(z, out); e == nil {
		t.Fatal("overwrote existing vault")
	}
}
func TestUnsafeArchive(t *testing.T) {
	d := t.TempDir()
	f, e := os.Create(filepath.Join(d, "bad.zip"))
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	w, e := z.Create("../escape.md")
	if e != nil {
		t.Fatal(e)
	}
	w.Write([]byte("bad"))
	z.Close()
	f.Close()
	if e = restore(f.Name(), filepath.Join(d, "restored")); e == nil {
		t.Fatal("accepted traversal")
	}
	if _, e = os.Stat(filepath.Join(d, "escape.md")); !os.IsNotExist(e) {
		t.Fatal("unexpected file outside vault")
	}
}
func TestNames(t *testing.T) {
	for _, s := range []string{"", "../x", "CON", "NUL.txt", "a:b", ".md"} {
		if _, e := noteName(s); e == nil {
			t.Fatalf("accepted %q", s)
		}
	}
	if x, e := noteName("Lab 18"); e != nil || x != "Lab 18.md" {
		t.Fatal(x, e)
	}
}
