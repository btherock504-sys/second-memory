package main

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

// Search saved files locally, never execute attachments or transmit content.
// Caps bound work on unusually large vaults and compressed documents.
const memoryFileLimit = 8 << 20
const memoryTotalLimit = 64 << 20
const memoryVisitLimit = 10000
const memoryReadLimit = 256 << 20

type memoryReport struct {
	Scanned  int  `json:"scanned"`
	Skipped  int  `json:"skipped"`
	Excluded int  `json:"excluded"`
	Failed   int  `json:"failed"`
	Limited  bool `json:"limited"`
}
type memoryHit struct {
	Path    string `json:"path"`
	Excerpt string `json:"excerpt"`
	Score   int    `json:"-"`
}

func sensitiveName(name string) bool {
	n := strings.ToLower(name)
	for _, v := range []string{"password", "passwd", "credential", "secret", "api key", "api_key", "apikey", "key ps", "private key", "account", "token", ".env", "settings.json"} {
		if strings.Contains(n, v) {
			return true
		}
	}
	return false
}
func memoryKind(p string) string {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".md", ".txt", ".csv", ".tsv", ".log", ".json", ".yaml", ".yml", ".xml", ".bat", ".cmd", ".ps1", ".sh", ".go", ".py", ".js", ".ts", ".html", ".css", ".ini", ".sql":
		return "text"
	case ".docx", ".pptx", ".xlsx":
		return "office"
	}
	return ""
}
func readBounded(r io.Reader, n int64) ([]byte, error) {
	b, e := io.ReadAll(io.LimitReader(r, n+1))
	if e != nil {
		return nil, e
	}
	if int64(len(b)) > n {
		return nil, fmt.Errorf("size limit exceeded")
	}
	return b, nil
}

// XML parsing only: no macros, external relationships, formula evaluation, or executable content.
func officeText(path string) (string, error) {
	z, e := zip.OpenReader(path)
	if e != nil {
		return "", e
	}
	defer z.Close()
	ext := strings.ToLower(filepath.Ext(path))
	var b strings.Builder
	var shared []string
	var total uint64
	files := append([]*zip.File(nil), z.File...)
	sort.SliceStable(files, func(i, j int) bool {
		if files[i].Name == "xl/sharedStrings.xml" {
			return files[j].Name != "xl/sharedStrings.xml"
		}
		if files[j].Name == "xl/sharedStrings.xml" {
			return false
		}
		return files[i].Name < files[j].Name
	})
	for _, f := range files {
		name := f.Name
		match := ext == ".docx" && (name == "word/document.xml" || strings.HasPrefix(name, "word/header") && strings.HasSuffix(name, ".xml") || strings.HasPrefix(name, "word/footer") && strings.HasSuffix(name, ".xml")) || ext == ".pptx" && strings.HasPrefix(name, "ppt/slides/slide") && strings.HasSuffix(name, ".xml") || ext == ".xlsx" && (name == "xl/sharedStrings.xml" || strings.HasPrefix(name, "xl/worksheets/sheet") && strings.HasSuffix(name, ".xml"))
		if !match {
			continue
		}
		if f.UncompressedSize64 > memoryFileLimit || total+f.UncompressedSize64 > memoryFileLimit {
			return "", fmt.Errorf("office expansion limit")
		}
		total += f.UncompressedSize64
		r, e := f.Open()
		if e != nil {
			return "", e
		}
		data, e := readBounded(r, memoryFileLimit)
		r.Close()
		if e != nil {
			return "", e
		}
		switch {
		case name == "xl/sharedStrings.xml":
			var s struct {
				Items []struct {
					T    string `xml:"t"`
					Runs []struct {
						T string `xml:"t"`
					} `xml:"r"`
				} `xml:"si"`
			}
			if e = xml.Unmarshal(data, &s); e != nil {
				return "", e
			}
			for _, item := range s.Items {
				v := item.T
				for _, run := range item.Runs {
					v += run.T
				}
				shared = append(shared, v)
			}
		case ext == ".xlsx":
			var sheet struct {
				Rows []struct {
					Cells []struct {
						Ref    string `xml:"r,attr"`
						Type   string `xml:"t,attr"`
						Value  string `xml:"v"`
						Inline struct {
							T    string `xml:"t"`
							Runs []struct {
								T string `xml:"t"`
							} `xml:"r"`
						} `xml:"is"`
					} `xml:"c"`
				} `xml:"sheetData>row"`
			}
			if e = xml.Unmarshal(data, &sheet); e != nil {
				return "", e
			}
			fmt.Fprintln(&b, "\n", name)
			for _, row := range sheet.Rows {
				for _, cell := range row.Cells {
					v := cell.Value
					if cell.Type == "s" {
						var ix int
						if _, e := fmt.Sscan(v, &ix); e != nil || ix < 0 || ix >= len(shared) {
							v = "[invalid shared string]"
						} else {
							v = shared[ix]
						}
					}
					if cell.Type == "inlineStr" {
						v = cell.Inline.T
						for _, run := range cell.Inline.Runs {
							v += run.T
						}
					}
					if b.Len()+len(v)+len(cell.Ref)+4 > memoryFileLimit {
						return "", fmt.Errorf("extracted text limit")
					}
					fmt.Fprintf(&b, "%s: %s\t", cell.Ref, v)
				}
				b.WriteByte('\n')
			}
		default:
			d := xml.NewDecoder(strings.NewReader(string(data)))
			fmt.Fprintln(&b, "\n", name)
			for {
				tok, e := d.Token()
				if e == io.EOF {
					break
				}
				if e != nil {
					return "", e
				}
				switch t := tok.(type) {
				case xml.StartElement:
					if t.Name.Local == "t" {
						var v string
						if e := d.DecodeElement(&v, &t); e != nil {
							return "", e
						}
						b.WriteString(v)
					}
				case xml.EndElement:
					if t.Name.Local == "p" || t.Name.Local == "tr" {
						b.WriteByte('\n')
					}
				}
			}
		}
		if b.Len() > memoryFileLimit {
			return "", fmt.Errorf("extracted text limit")
		}
	}
	if strings.TrimSpace(b.String()) == "" {
		return "", fmt.Errorf("no supported text")
	}
	return b.String(), nil
}
func memoryText(p, kind string) (string, error) {
	if kind == "office" {
		return officeText(p)
	}
	f, e := os.Open(p)
	if e != nil {
		return "", e
	}
	defer f.Close()
	b, e := readBounded(f, memoryFileLimit)
	if e != nil {
		return "", e
	}
	if !utf8.Valid(b) || strings.ContainsRune(string(b), 0) {
		return "", fmt.Errorf("not UTF-8 text")
	}
	return string(b), nil
}
func searchMemory(root, q string, limit int) ([]memoryHit, memoryReport, error) {
	var report memoryReport
	hits := []memoryHit{}
	terms := aiTerms(q)
	if len(terms) > 24 {
		terms = terms[:24]
	}
	q = strings.Join(terms, " ")
	if len(terms) == 0 {
		return hits, report, fmt.Errorf("Enter specific search terms")
	}
	if !regularDir(root) {
		return hits, report, fmt.Errorf("Vault is unavailable")
	}
	if limit < 1 || limit > 20 {
		limit = 12
	}
	var bytes, readBytes int64
	visited := 0
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		visited++
		if visited > memoryVisitLimit {
			report.Limited = true
			return fs.SkipAll
		}
		if e != nil {
			report.Failed++
			return nil
		}
		if p == root {
			return nil
		}
		if d.IsDir() {
			if hiddenFolder(d.Name()) || sensitiveName(d.Name()) || p == historyDir(root) || flatVault(p) {
				report.Excluded++
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || hiddenFolder(d.Name()) || sensitiveName(d.Name()) {
			report.Excluded++
			return nil
		}
		kind := memoryKind(p)
		if kind == "" {
			report.Skipped++
			return nil
		}
		info, e := d.Info()
		if e != nil {
			report.Failed++
			return nil
		}
		if info.Size() > memoryFileLimit {
			report.Skipped++
			return nil
		}
		if readBytes+info.Size() > memoryReadLimit {
			report.Limited = true
			return fs.SkipAll
		}
		readBytes += info.Size()
		if e = checkVaultTarget(root, p); e != nil {
			report.Excluded++
			return nil
		}
		body, e := memoryText(p, kind)
		if e != nil {
			report.Failed++
			return nil
		}
		if bytes+int64(len(body)) > memoryTotalLimit {
			report.Limited = true
			return fs.SkipAll
		}
		bytes += int64(len(body))
		report.Scanned++
		rel, e := filepath.Rel(root, p)
		if e != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		name, lower := strings.ToLower(rel), strings.ToLower(body)
		score := 0
		for _, t := range terms {
			if strings.Contains(name, t) {
				score += 8
			}
			if strings.Contains(lower, t) {
				score += 2
			}
		}
		if score > 0 {
			hits = append(hits, memoryHit{rel, aiPassage(body, q, 2200), score})
		}
		return nil
	})
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits, report, err
}
func memoryNotes(hits []memoryHit) []Note {
	out := make([]Note, 0, len(hits))
	for _, h := range hits {
		out = append(out, Note{h.Path, h.Path, h.Excerpt})
	}
	return out
}
