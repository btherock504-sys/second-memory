package main

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type Note struct{ Path, Title, Text string }

var wiki = regexp.MustCompile(`\[\[([^\]\n]+)\]\]`)

func initVault(root string) error {
	if e := safeDir(root); e != nil {
		return e
	}
	for _, d := range []string{notesDir(root), filepath.Join(root, "attachments"), historyDir(root)} {
		if e := checkVaultTarget(root, d); e != nil {
			return e
		}
		if e := safeDir(d); e != nil {
			return e
		}
	}
	return nil
}
func notes(root string) ([]Note, error) {
	var out []Note
	base := notesDir(root)
	err := walkVaultNotes(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.Type().IsRegular() || !strings.EqualFold(filepath.Ext(p), ".md") {
			return nil
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		rel, _ := filepath.Rel(base, p)
		out = append(out, Note{rel, strings.TrimSuffix(filepath.ToSlash(rel), filepath.Ext(rel)), string(b)})
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Title) < strings.ToLower(out[j].Title) })
	return out, err
}
func noteName(t string) (string, error) {
	t = strings.TrimSpace(t)
	if t == "" || strings.ContainsAny(t, `<>:"/\|?*`) || strings.HasSuffix(t, ".") || len(t) > 160 {
		return "", fmt.Errorf("Use a short note name without path separators or reserved characters")
	}
	for _, r := range t {
		if r < 32 {
			return "", fmt.Errorf("Invalid note name")
		}
	}
	t = strings.TrimSuffix(t, ".md")
	if strings.TrimSpace(t) == "" || strings.HasSuffix(t, ".") || strings.HasSuffix(t, " ") {
		return "", fmt.Errorf("Invalid note name")
	}
	u := strings.ToUpper(strings.Split(t, ".")[0])
	if u == "CON" || u == "PRN" || u == "AUX" || u == "NUL" || regexp.MustCompile(`^(COM|LPT)[1-9]$`).MatchString(u) {
		return "", fmt.Errorf("Reserved Windows filename")
	}
	return t + ".md", nil
}
func findNote(ns []Note, s string) int     { return newNoteIndex(ns).Resolve(-1, s) }
func links(ns []Note) [][2]int             { return indexedLinks(ns, newNoteIndex(ns)) }
func revisionDir(root, path string) string { return filepath.Join(historyDir(root), path) }
func saveNote(root, path, body string) error {
	p := filepath.Join(notesDir(root), path)
	if e := checkVaultTarget(root, p); e != nil {
		return e
	}
	if e := checkVaultTarget(root, revisionDir(root, path)); e != nil {
		return e
	}
	old, e := os.ReadFile(p)
	if e == nil {
		if string(old) == body {
			return nil
		}
		d := revisionDir(root, path)
		if e = os.MkdirAll(d, 0755); e != nil {
			return e
		}
		if e = os.WriteFile(filepath.Join(d, time.Now().UTC().Format("20060102-150405.000000000")+".md"), old, 0644); e != nil {
			return e
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	return atomicWrite(p, []byte(body))
}
func atomicWrite(p string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(p), ".second-memory-*")
	if e != nil {
		return e
	}
	name := f.Name()
	defer os.Remove(name)
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(name, p)
}
func backup(root, dest string) error {
	abs, _ := filepath.Abs(dest)
	rel, relErr := filepath.Rel(root, abs)
	if relErr == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return fmt.Errorf("Save backup outside the vault folder")
	}
	f, e := os.CreateTemp(filepath.Dir(dest), ".second-memory-backup-*")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	w := zip.NewWriter(f)
	e = filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if p == root || d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		r, _ := filepath.Rel(root, p)
		if d.IsDir() {
			_, e := w.Create(filepath.ToSlash(r) + "/")
			return e
		}
		if !d.Type().IsRegular() {
			return nil
		}
		z, e := w.Create(filepath.ToSlash(r))
		if e != nil {
			return e
		}
		in, e := os.Open(p)
		if e != nil {
			return e
		}
		defer in.Close()
		_, e = io.Copy(z, in)
		return e
	})
	ce := w.Close()
	fe := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if fe != nil {
		return fe
	}
	return os.Rename(tmp, dest)
}
func restore(src, root string) error {
	r, e := zip.OpenReader(src)
	if e != nil {
		return e
	}
	defer r.Close()
	if _, e = os.Stat(root); !os.IsNotExist(e) {
		return fmt.Errorf("Restore requires a new folder")
	}
	if e = os.MkdirAll(root, 0755); e != nil {
		return e
	}
	ok := false
	defer func() {
		if !ok {
			os.RemoveAll(root)
		}
	}()
	var total uint64
	for _, z := range r.File {
		n := z.Name
		if strings.ContainsAny(n, "\\:") || strings.HasPrefix(n, "/") || !filepath.IsLocal(filepath.FromSlash(n)) || z.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("Unsafe archive path: %s", n)
		}
		for _, s := range strings.Split(n, "/") {
			if s == ".." || s == "." {
				return fmt.Errorf("Unsafe archive path")
			}
		}
		if z.UncompressedSize64 > 512*1024*1024 || total+z.UncompressedSize64 > 2*1024*1024*1024 {
			return fmt.Errorf("Backup exceeds restore limit")
		}
		total += z.UncompressedSize64
		p := filepath.Join(root, filepath.FromSlash(n))
		if z.FileInfo().IsDir() {
			if e = os.MkdirAll(p, 0755); e != nil {
				return e
			}
			continue
		}
		if e = os.MkdirAll(filepath.Dir(p), 0755); e != nil {
			return e
		}
		in, e := z.Open()
		if e != nil {
			return e
		}
		out, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if e != nil {
			in.Close()
			return e
		}
		_, e = io.Copy(out, io.LimitReader(in, int64(z.UncompressedSize64)+1))
		ce := out.Close()
		in.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
	}
	if e = initVault(root); e != nil {
		return e
	}
	ok = true
	return nil
}
