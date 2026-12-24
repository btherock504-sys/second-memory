package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func memoryFixture(t *testing.T) string {
	t.Helper()
	r := t.TempDir()
	if e := initVault(r); e != nil {
		t.Fatal(e)
	}
	return r
}
func writeMemoryFixture(t *testing.T, root, path, body string) {
	t.Helper()
	p := filepath.Join(root, path)
	if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(p, []byte(body), 0600); e != nil {
		t.Fatal(e)
	}
}
func officeFixture(t *testing.T, path string, parts map[string]string) {
	t.Helper()
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	for name, body := range parts {
		w, e := z.Create(name)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write([]byte(body)); e != nil {
			t.Fatal(e)
		}
	}
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
}
func TestMemorySearchWholeVault(t *testing.T) {
	r := memoryFixture(t)
	writeMemoryFixture(t, r, "notes/work.md", "old notes")
	writeMemoryFixture(t, r, "attachments/procedure.txt", "Zendesk troubleshooting process")
	writeMemoryFixture(t, r, "attachments/KEY PS.txt", "Zendesk secret")
	writeMemoryFixture(t, r, "history/old.md", "Zendesk old revision")
	writeMemoryFixture(t, r, ".hidden/a.txt", "Zendesk hidden")
	writeMemoryFixture(t, r, "attachments/archive.zip", "Zendesk fake archive")
	officeFixture(t, filepath.Join(r, "attachments", "support.docx"), map[string]string{"word/document.xml": `<w:document xmlns:w="urn:test"><w:p><w:r><w:t>Zendesk response</w:t></w:r></w:p></w:document>`})
	officeFixture(t, filepath.Join(r, "attachments", "table.xlsx"), map[string]string{"xl/sharedStrings.xml": `<sst><si><t>Zendesk escalation</t></si></sst>`, "xl/worksheets/sheet1.xml": `<worksheet><sheetData><row><c r="A1" t="s"><v>0</v></c></row></sheetData></worksheet>`})
	officeFixture(t, filepath.Join(r, "attachments", "slides.pptx"), map[string]string{"ppt/slides/slide1.xml": `<p:sld xmlns:p="urn:p" xmlns:a="urn:a"><a:p><a:r><a:t>Zendesk slides</a:t></a:r></a:p></p:sld>`})
	hits, report, e := searchMemory(r, "Zendesk", 12)
	if e != nil || len(hits) != 4 || report.Scanned != 5 || report.Excluded != 3 || report.Skipped != 1 {
		t.Fatalf("hits=%+v report=%+v err=%v", hits, report, e)
	}
	for _, h := range hits {
		if !strings.Contains(h.Excerpt, "Zendesk") {
			t.Fatal(h)
		}
	}
	if _, _, e = searchMemory(r, "the and", 12); e == nil {
		t.Fatal("expected empty query error")
	}
}
