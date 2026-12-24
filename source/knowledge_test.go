package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestKnowledgeResolverPathsAndAmbiguity(t *testing.T) {
	notes := []Note{{Title: "Projects/Start"}, {Title: "Projects/Idea"}, {Title: "Study/Idea"}, {Title: "Root"}}
	x := newNoteIndex(notes)
	for _, tc := range []struct {
		from int
		ref  string
		want int
	}{{0, "Idea", 1}, {-1, "Idea", -1}, {0, "Study/Idea.md#Heading|Label", 2}, {0, "../Study/Idea", 2}, {0, "Root", 3}, {0, "#Local heading", 0}, {-1, "Missing", -1}, {-1, "Projects/IDEA", 1}} {
		if got := x.Resolve(tc.from, tc.ref); got != tc.want {
			t.Fatalf("%d %q: got %d want %d", tc.from, tc.ref, got, tc.want)
		}
	}
}
func TestKnowledgeReferencesExcludeCodeAndExternalURLs(t *testing.T) {
	text := "[[Real|Alias]] `[[Inline code]]`\n```md\n[[Fenced code]]\n```\n~~~\n[[Other code]]\n~~~\n[Idea](Projects/My%20note.md) [Web](https://example.test/a.md) [File](file:///a.md) [PDF](Report.pdf) \\[[Escaped]]\n[Version](My.note.md)"
	refs := noteReferences(text)
	var got []string
	for _, r := range refs {
		got = append(got, r.Target)
		if r.Start < 0 || r.End > len(text) || r.Start >= r.End {
			t.Fatal(r)
		}
	}
	want := []string{"Real|Alias", "Projects/My note.md", "My.note.md"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}
func TestKnowledgeLinksSupportWikisAndMarkdown(t *testing.T) {
	notes := []Note{{Title: "Projects/A", Text: "[[B]] [Root](../Root.md) [[B|again]] `[[Ghost]]`"}, {Title: "Projects/B", Text: "[A](A.md)"}, {Title: "Elsewhere/B"}, {Title: "Root"}}
	if got := links(notes); !reflect.DeepEqual(got, [][2]int{{0, 1}, {0, 3}, {1, 0}}) {
		t.Fatal(got)
	}
	rows := relatedNotes(notes, 0, notes[0].Text)
	if len(rows) != 3 || rows[0].Target != 1 || rows[1].Target != 3 || rows[2].Target != 1 {
		t.Fatal(rows)
	}
}
func TestKnowledgeReferenceOffsetsUseUTF16(t *testing.T) {
	text := "🧠 café\r\n[[Work/Idea|label]] end"
	pos := len(utf16.Encode([]rune("🧠 café\r\n[[Work/")))
	r, ok := referenceAtUTF16(text, pos)
	if !ok || r.Target != "Work/Idea|label" {
		t.Fatal(r, ok)
	}
	if _, ok := referenceAtUTF16(text, 1); ok {
		t.Fatal("found a link before its start")
	}
	if _, ok := referenceAtUTF16(text, len(utf16.Encode([]rune(text)))); ok {
		t.Fatal("found a link after its end")
	}
}
func TestKnowledgeNestedNotePaths(t *testing.T) {
	for _, bad := range []string{"../outside", "Work/../outside", "/absolute", "C:/outside", "Work//empty", "Work/CON", "Work/ trailing", "Work/end.", "Work/LPT1.md", "Work/./Note", `Work\..\outside`} {
		if _, err := validNotePath(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	for _, good := range []string{"Work/Plan", "Study/日本語.md", `Work\Project\Plan`} {
		p, err := validNotePath(good)
		if err != nil || !strings.HasSuffix(p, ".md") {
			t.Fatal(good, p, err)
		}
	}
}
func TestKnowledgeFolderCreationAndSaving(t *testing.T) {
	root := t.TempDir()
	if err := initVault(root); err != nil {
		t.Fatal(err)
	}
	if err := saveNote(root, "Existing.md", "keep me"); err != nil {
		t.Fatal(err)
	}
	if err := createNoteFolder(root, "Projects/Research"); err != nil {
		t.Fatal(err)
	}
	p, err := validNotePath("Projects/Research/Idea")
	if err != nil {
		t.Fatal(err)
	}
	if err = ensureNoteParents(root, p); err != nil {
		t.Fatal(err)
	}
	if err = saveNote(root, p, "[[Existing]]"); err != nil {
		t.Fatal(err)
	}
	ns, err := notes(root)
	if err != nil || len(ns) != 2 || len(links(ns)) != 1 {
		t.Fatal(ns, err)
	}
	raw, err := os.ReadFile(filepath.Join(root, "notes", "Existing.md"))
	if err != nil || string(raw) != "keep me" {
		t.Fatal("changed existing note")
	}
	if got := vaultFolders(root); !reflect.DeepEqual(got, []string{"Projects", "Projects/Research"}) {
		t.Fatal(got)
	}
}
func TestKnowledgeFolderRejectsSymlink(t *testing.T) {
	root := t.TempDir()
	if err := initVault(root); err != nil {
		t.Fatal(err)
	}
	external := t.TempDir()
	if err := os.Symlink(external, filepath.Join(root, "notes", "Escape")); err != nil {
		t.Skip("symlinks unavailable")
	}
	if err := ensureNoteParents(root, filepath.Join("Escape", "Note.md")); err == nil {
		t.Fatal("accepted symlink traversal")
	}
}
func TestKnowledgeExplorerHierarchyAndSearch(t *testing.T) {
	ns := []Note{{Title: "Z"}, {Title: "Work/B", Text: "needle"}, {Title: "Work/Research/A"}, {Title: "Learning/A"}}
	rows := explorerRows(ns, []string{"Empty"}, map[string]bool{"Work": true}, "")
	var got []string
	for _, r := range rows {
		prefix := "n:"
		if r.IsFolder {
			prefix = "d:"
		}
		got = append(got, prefix+r.Label)
	}
	if !reflect.DeepEqual(got, []string{"d:Empty", "d:Learning", "n:A", "d:Work", "n:Z"}) {
		t.Fatal(got)
	}
	found := explorerRows(ns, nil, map[string]bool{"Work": true}, "needle")
	if len(found) != 1 || found[0].Note != 1 || found[0].IsFolder {
		t.Fatal(found)
	}
	expanded := explorerRows(ns, nil, nil, "")
	nested := false
	for _, r := range expanded {
		if r.Note == 2 && !r.IsFolder {
			nested = r.Depth == 2
		}
	}
	if !nested {
		t.Fatal("nested note lost its folder depth")
	}
}
