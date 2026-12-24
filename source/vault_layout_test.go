package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func putFile(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(p, []byte(body), 0644); e != nil {
		t.Fatal(e)
	}
}
func TestOpenObsidianFolder(t *testing.T) {
	r := t.TempDir()
	putFile(t, r, ".obsidian/app.json", `{"test":true}`)
	putFile(t, r, ".obsidian/plugins/plugin.md", "ignore")
	putFile(t, r, "Home.md", "---\ntags: [home]\n---\n[[Research/A]]")
	putFile(t, r, "Research/A.md", "original")
	putFile(t, r, ".trash/old.md", "ignore")
	putFile(t, r, "OtherVault/.obsidian/app.json", "{}")
	putFile(t, r, "OtherVault/Private.md", "ignore")
	if e := initVault(r); e != nil {
		t.Fatal(e)
	}
	ns, e := notes(r)
	if e != nil || len(ns) != 2 || len(links(ns)) != 1 {
		t.Fatal(ns, e)
	}
	if e := saveNote(r, "Research/A.md", "edited"); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(r, "Research/A.md"))
	if e != nil || string(b) != "edited" {
		t.Fatal(string(b), e)
	}
	if a, e := os.ReadDir(revisionDir(r, "Research/A.md")); e != nil || len(a) != 1 {
		t.Fatal(a, e)
	}
	b, e = os.ReadFile(filepath.Join(r, ".obsidian/app.json"))
	if e != nil || string(b) != `{"test":true}` {
		t.Fatal(string(b), e)
	}
	ns, e = notes(r)
	if e != nil || len(ns) != 2 {
		t.Fatal(ns, e)
	}
}
func TestFlatVaultBackupRestore(t *testing.T) {
	d := t.TempDir()
	r := filepath.Join(d, "vault")
	if e := os.Mkdir(r, 0755); e != nil {
		t.Fatal(e)
	}
	if e := starterVault(r); e != nil {
		t.Fatal(e)
	}
	z := filepath.Join(d, "backup.zip")
	if e := backup(r, z); e != nil {
		t.Fatal(e)
	}
	out := filepath.Join(d, "restored")
	if e := restore(z, out); e != nil {
		t.Fatal(e)
	}
	if !flatVault(out) || !regularDir(filepath.Join(out, "02 - Work")) {
		t.Fatal("lost layout or folders")
	}
	ns, e := notes(out)
	if e != nil || len(ns) != 1 || ns[0].Path != "Home.md" {
		t.Fatal(ns, e)
	}
}
func TestLegacyObsidianConfigDoesNotConvert(t *testing.T) {
	r := t.TempDir()
	if e := initVault(r); e != nil {
		t.Fatal(e)
	}
	putFile(t, r, ".obsidian/app.json", "{}")
	if flatVault(r) {
		t.Fatal("legacy converted")
	}
	if e := flatSetup(r); e == nil {
		t.Fatal("implicit migration")
	}
}
func TestFileInventoryAndAttachmentCollision(t *testing.T) {
	r := t.TempDir()
	if e := flatSetup(r); e != nil {
		t.Fatal(e)
	}
	src := filepath.Join(t.TempDir(), "diagram (1).png")
	if e := os.WriteFile(src, []byte("data"), 0644); e != nil {
		t.Fatal(e)
	}
	a, e := importAttachment(r, src)
	if e != nil {
		t.Fatal(e)
	}
	b, e := importAttachment(r, src)
	if e != nil || a == b {
		t.Fatal(a, b, e)
	}
	putFile(t, r, "Views/Board.canvas", "{}")
	putFile(t, r, "Views/Table.base", "views: []")
	putFile(t, r, ".obsidian/app.json", "{}")
	putFile(t, r, "Note.md", "a")
	f, e := listVaultFiles(r)
	if e != nil || len(f) != 4 {
		t.Fatal(f, e)
	}
	link, e := attachmentMarkdown(filepath.Join(r, "Work", "Note.md"), a)
	if e != nil || !strings.HasPrefix(link, "![") || !strings.Contains(link, "../attachments/diagram%20%281%29.png") {
		t.Fatal(link, e)
	}
}
func TestCanvasExportUsesRealVaultPaths(t *testing.T) {
	for _, flat := range []bool{false, true} {
		r := t.TempDir()
		var e error
		if flat {
			e = flatSetup(r)
		} else {
			e = initVault(r)
		}
		if e != nil {
			t.Fatal(e)
		}
		ns := []Note{{Path: "A.md", Title: "A", Text: "[[B]]"}, {Path: "B.md", Title: "B"}}
		raw, e := exportCanvas(r, ns)
		if e != nil {
			t.Fatal(e)
		}
		var o struct {
			Nodes []struct{ File, ID, Type string }
			Edges []struct{ FromNode, ToNode string }
		}
		if e = json.Unmarshal(raw, &o); e != nil {
			t.Fatal(e)
		}
		want := "notes/A.md"
		if flat {
			want = "A.md"
		}
		if len(o.Nodes) != 2 || len(o.Edges) != 1 || o.Nodes[0].File != want || o.Edges[0].FromNode != o.Nodes[0].ID {
			t.Fatal(string(raw))
		}
	}
}
func TestRecentVaultsAndPrefs(t *testing.T) {
	r := t.TempDir()
	v := readPrefs(filepath.Join(r, "none"))
	v.ActiveVault = r
	v.RecentVaults = recentVaults([]string{"B", "A", "C"}, "A")
	if !reflect.DeepEqual(v.RecentVaults, []string{"A", "B", "C"}) {
		t.Fatal(v.RecentVaults)
	}
	p := filepath.Join(r, "prefs.json")
	if e := writePrefs(p, v); e != nil {
		t.Fatal(e)
	}
	if got := readPrefs(p); got.ActiveVault != r || !reflect.DeepEqual(got.RecentVaults, v.RecentVaults) {
		t.Fatal(got)
	}
}
func TestVaultSetupRejectsNestedAndNonemptyStarter(t *testing.T) {
	r := t.TempDir()
	if e := flatSetup(r); e != nil {
		t.Fatal(e)
	}
	nested := filepath.Join(r, "nested")
	if e := os.Mkdir(nested, 0755); e != nil {
		t.Fatal(e)
	}
	if e := flatSetup(nested); e == nil {
		t.Fatal("nested vault accepted")
	}
	if e := starterVault(r); e == nil {
		t.Fatal("nonempty starter accepted")
	}
}
func TestVaultTargetsRejectTraversalAndSymlinks(t *testing.T) {
	r := t.TempDir()
	if e := flatSetup(r); e != nil {
		t.Fatal(e)
	}
	if e := checkVaultTarget(r, filepath.Join(r, "..", "out")); e == nil {
		t.Fatal("escape")
	}
	ext := t.TempDir()
	if e := os.Symlink(ext, filepath.Join(r, "outside")); e != nil {
		t.Skip(e)
	}
	if e := saveNote(r, "outside/x.md", "unsafe"); e == nil {
		t.Fatal("symlink accepted")
	}
	if e := writeNewFile(r, "outside/test.canvas", []byte("{}")); e == nil {
		t.Fatal("symlink accepted")
	}
}
func TestBaseScope(t *testing.T) {
	r := t.TempDir()
	if !strings.Contains(string(starterBase(r)), `file.inFolder("notes")`) {
		t.Fatal("missing legacy scope")
	}
	if e := flatSetup(r); e != nil {
		t.Fatal(e)
	}
	if strings.Contains(string(starterBase(r)), "inFolder") {
		t.Fatal("flat scope wrong")
	}
}
func TestAttachmentLinksNotGraphNodes(t *testing.T) {
	r := t.TempDir()
	if e := flatSetup(r); e != nil {
		t.Fatal(e)
	}
	putFile(t, r, "attachments/A picture.png", "image")
	putFile(t, r, "Views/Board.canvas", "{}")
	body := "![[A picture.png]]\n[[Views/Board.canvas]]\n[image](../attachments/A%20picture.png)\n[[Other note]]"
	refs := assetReferences(body)
	if len(refs) != 3 {
		t.Fatal(refs)
	}
	for _, a := range refs {
		if _, e := resolveAsset(r, "Work/Note.md", a); e != nil {
			t.Fatal(a, e)
		}
	}
	if len(noteReferences(body)) != 1 {
		t.Fatal(noteReferences(body))
	}
	if _, e := resolveAsset(r, "Note.md", assetReference{Target: "../outside.pdf"}); e == nil {
		t.Fatal("outside file")
	}
}
func TestFrontmatterTags(t *testing.T) {
	for _, body := range []string{"---\ntags: [Work, 'research/deep']\n---\n# Heading", "---\ntags:\n  - Work\n  - research/deep\n---\n# Heading"} {
		if got := noteTags(body); !reflect.DeepEqual(got, []string{"research/deep", "work"}) {
			t.Fatal(got)
		}
	}
	if got := frontmatterTags("tags: [fake]"); len(got) != 0 {
		t.Fatal(got)
	}
}
