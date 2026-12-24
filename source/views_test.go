package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCanvasEditRoundTrip(t *testing.T) {
	d := emptyCanvas()
	a, e := d.add("text", "Idea", 10, 20)
	if e != nil {
		t.Fatal(e)
	}
	b, e := d.add("file", "notes/Test.md", 400, 20)
	if e != nil {
		t.Fatal(e)
	}
	g, e := d.add("group", "Planning", 0, 0)
	if e != nil {
		t.Fatal(e)
	}
	if e = d.connect(a, b); e != nil {
		t.Fatal(e)
	}
	if d.connect(a, b) == nil || d.connect(a, a) == nil {
		t.Fatal("accepted invalid connection")
	}
	d.node(a).put("x", 25)
	d.node(a).put("width", 350)
	d.node(a).put("color", "5")
	d.node(a).put("customField", map[string]any{"test": true})
	d.raw.put("pluginData", "retain")
	data, e := d.encode()
	if e != nil {
		t.Fatal(e)
	}
	out, e := decodeCanvas(data)
	if e != nil {
		t.Fatal(e)
	}
	if out.node(a).num("x") != 25 || out.node(a).num("width") != 350 || out.node(a).str("color") != "5" || out.raw.str("pluginData") != "retain" || !bytes.Contains(out.node(a)["customField"], []byte("test")) {
		t.Fatal("lost card data")
	}
	if out.hit(410, 30) != g {
		t.Fatal("incorrect hit ordering")
	}
	out.removeNode(b)
	if len(out.Edges) != 0 || len(out.Nodes) != 2 {
		t.Fatal("dangling connection")
	}
	data, e = out.encode()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = decodeCanvas(data); e != nil {
		t.Fatal(e)
	}
}
func TestCanvasRejectMalformed(t *testing.T) {
	for _, input := range []string{`null`, `{}`, `{"nodes":null,"edges":[]}`, `{"nodes":[{"id":"a","type":"text","x":null,"y":0,"width":300,"height":200}],"edges":[]}`, `{"nodes":[{"id":"a","type":"text","x":0,"y":0,"width":0,"height":20}],"edges":[]}`, `{"nodes":[],"edges":[{"id":"x","fromNode":"a","toNode":"b"}]}`} {
		if _, e := decodeCanvas([]byte(input)); e == nil {
			t.Fatalf("accepted %s", input)
		}
	}
}
func TestCanvasUnknownFieldsPreserved(t *testing.T) {
	data := []byte(`{"metadata":{"name":"X"},"nodes":[{"id":"a","type":"file","file":"A.md","subpath":"#Heading","x":0,"y":0,"width":200,"height":100,"extension":{"x":true}},{"id":"b","type":"link","url":"https://example.com","x":300,"y":0,"width":100,"height":100}],"edges":[{"id":"c","fromNode":"a","toNode":"b","fromSide":"right","toSide":"left","label":"relates","color":"2","plugin":true}]}`)
	d, e := decodeCanvas(data)
	if e != nil {
		t.Fatal(e)
	}
	d.node("a").put("y", 20)
	out, e := d.encode()
	if e != nil {
		t.Fatal(e)
	}
	again, e := decodeCanvas(out)
	if e != nil {
		t.Fatal(e)
	}
	if again.node("a").str("subpath") != "#Heading" || again.Edges[0].str("label") != "relates" || again.Edges[0].str("fromSide") != "right" || !bytes.Contains(again.Edges[0]["plugin"], []byte("true")) {
		t.Fatal("lost imported fields")
	}
}
func TestSavedViewConflictAndCollision(t *testing.T) {
	root := t.TempDir()
	b, _ := emptyCanvas().encode()
	a, e := createView(root, "Board", ".canvas", b)
	if e != nil {
		t.Fatal(e)
	}
	second, e := createView(root, "Board", ".canvas", b)
	if e != nil || a == second {
		t.Fatal(a, second, e)
	}
	if e = saveView(root, a, b, []byte("changed")); e != nil {
		t.Fatal(e)
	}
	if e = saveView(root, a, b, []byte("overwritten")); e == nil {
		t.Fatal("overwrote external change")
	}
	actual, e := readView(root, a)
	if e != nil || string(actual) != "changed" {
		t.Fatal(string(actual), e)
	}
	if _, e = readView(root, "../escape.canvas"); e == nil {
		t.Fatal("accepted external path")
	}
}
func TestDatabaseRowsFilterAndSort(t *testing.T) {
	ns := []Note{{"Work/B.md", "Work/B", "---\nstatus: open\npriority: high\ntags: [Research]\n---\n# B\n#research #design"}, {"A.md", "A", "---\nstatus: done\npriority: low\n---\n# A"}, {"Work/C.md", "Work/C", "---\nstatus: open\npriority: medium\n---\n# C"}}
	v := defaultDB()
	v.Query = "status:open path:work"
	v.Sort = "property"
	v.Desc = true
	rows := databaseRows(ns, v)
	if len(rows) != 2 || rows[0].Name != "C" || rows[1].Name != "B" || rows[1].Tags != "design, research" {
		t.Fatalf("unexpected rows %+v", rows)
	}
	v.Query = "tag:research prop:high"
	if r := databaseRows(ns, v); len(r) != 1 || r[0].Name != "B" {
		t.Fatalf("unexpected query %+v", r)
	}
}
func TestDatabaseViewDefinition(t *testing.T) {
	v := dbView{1, "tag:work", "folder", true, "due"}
	b, _ := json.Marshal(v)
	got, e := decodeDB(b)
	if e != nil || !reflect.DeepEqual(got, v) {
		t.Fatal(got, e)
	}
	for _, b := range []string{`{"version":2,"sort":"name","property":"due"}`, `{"version":1,"sort":"formula","property":"due"}`, `{"version":1,"sort":"name","property":"bad key"}`} {
		if _, e = decodeDB([]byte(b)); e == nil {
			t.Fatal("accepted invalid saved view")
		}
	}
}
func TestStatusEditPreservesBodyAndProperties(t *testing.T) {
	before := "\ufeff---\r\ntags: [work]\r\npriority: high\r\nstatus: 'in progress'\r\n---\r\n# Title\r\n[[Other]]\r\n"
	after, e := replaceStatus(before, "Done")
	if e != nil {
		t.Fatal(e)
	}
	if after != strings.Replace(before, "status: 'in progress'", `status: "Done"`, 1) {
		t.Fatal(after)
	}
	if noteProperty(after, "status") != "Done" {
		t.Fatal("status not readable")
	}
	after, e = replaceStatus("# Hello\nContent", "new")
	if e != nil || after != "---\nstatus: \"new\"\n---\n# Hello\nContent" {
		t.Fatal(after, e)
	}
}
func TestStatusEditRejectsComplexFrontmatter(t *testing.T) {
	for _, before := range []string{"---\nstatus: [open, done]\n---\n", "---\nstatus: >\n  pending\n---\n", "---\nstatus: open\nstatus: done\n---\n", "---\n\"status\": open\n---\n", "---\n[one,two]\n---\n", "---\nstatus: open # preserve comment\n---\n", "---\nstatus: open\n"} {
		if _, e := replaceStatus(before, "done"); e == nil {
			t.Fatalf("unsafe modification: %q", before)
		}
	}
}
func TestDatabaseStatusRevisionAndConflict(t *testing.T) {
	root := t.TempDir()
	if e := initVault(root); e != nil {
		t.Fatal(e)
	}
	n := Note{"Test.md", "Test", "---\r\nstatus: open\r\n---\r\n# Test\r\n"}
	path := filepath.Join(notesDir(root), n.Path)
	if e := os.WriteFile(path, []byte(n.Text), 0644); e != nil {
		t.Fatal(e)
	}
	body, e := saveDatabaseStatus(root, n, "done")
	if e != nil || !strings.Contains(body, "\r\nstatus: \"done\"\r\n") {
		t.Fatal(body, e)
	}
	if _, e = saveDatabaseStatus(root, n, "stale"); e == nil {
		t.Fatal("overwrote changed note")
	}
	files, e := os.ReadDir(revisionDir(root, n.Path))
	if e != nil || len(files) != 1 {
		t.Fatal(files, e)
	}
	original, e := os.ReadFile(filepath.Join(revisionDir(root, n.Path), files[0].Name()))
	if e != nil || string(original) != n.Text {
		t.Fatal("revision mismatch", e)
	}
	actual, e := os.ReadFile(path)
	if e != nil || string(actual) != body {
		t.Fatal("saved note mismatch", e)
	}
}
func TestNativeDatabaseFileListed(t *testing.T) {
	root := t.TempDir()
	if e := initVault(root); e != nil {
		t.Fatal(e)
	}
	b, _ := json.Marshal(defaultDB())
	rel, e := createView(root, "Notes database", ".smdb", b)
	if e != nil {
		t.Fatal(e)
	}
	files, e := listVaultFiles(root)
	if e != nil || len(files) != 1 || files[0].Path != rel || files[0].Kind != "Database" {
		t.Fatal(files, e)
	}
	if !knownAsset(rel) {
		t.Fatal("not recognized as attachment")
	}
}
