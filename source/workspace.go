package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

type workspacePrefs struct {
	ActiveVault      string                     `json:"active_vault,omitempty"`
	RecentVaults     []string                   `json:"recent_vaults,omitempty"`
	LastView         string                     `json:"last_view,omitempty"`
	Graph            *graphOptions              `json:"graph_options,omitempty"`
	CollapsedFolders map[string]map[string]bool `json:"collapsed_folders,omitempty"`
	UIRevision       int                        `json:"ui_revision,omitempty"`
	StartHome        bool                       `json:"start_home,omitempty"`
	ShowFormatting   bool                       `json:"show_formatting,omitempty"`
	AIProfile        string                     `json:"ai_profile,omitempty"`
	MonoEditor       bool                       `json:"mono_editor,omitempty"`
	Light            bool                       `json:"light"`
	Focus            bool                       `json:"focus"`
	Links            bool                       `json:"links"`
	FontSize         int                        `json:"font_size"`
	LastNotes        map[string]string          `json:"last_notes"`
}

func readPrefs(path string) workspacePrefs {
	v := workspacePrefs{UIRevision: 1, Focus: true, FontSize: 16, LastNotes: map[string]string{}}
	b, err := os.ReadFile(path)
	if err != nil {
		return v
	}
	var decoded workspacePrefs
	if json.Unmarshal(b, &decoded) != nil {
		return v
	}
	if decoded.FontSize < 12 || decoded.FontSize > 24 {
		decoded.FontSize = 16
	}
	if decoded.LastNotes == nil {
		decoded.LastNotes = map[string]string{}
	}
	// One-time visual migration only: existing notes and API profiles are untouched.
	if decoded.UIRevision < 1 {
		decoded.UIRevision = 1
		decoded.Focus = true
	}
	return decoded
}
func writePrefs(path string, v workspacePrefs) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return atomicWrite(path, b)
}
func vaultKey(base, root string) string {
	rel, err := filepath.Rel(base, root)
	if err == nil && filepath.IsLocal(rel) {
		return filepath.ToSlash(rel)
	}
	return filepath.Clean(root)
}
func rankedSearch(ns []Note, query string) []int {
	terms := strings.Fields(strings.ToLower(query))
	type hit struct{ index, score int }
	var hits []hit
	for j, n := range ns {
		title, body := strings.ToLower(n.Title), strings.ToLower(n.Text)
		score, matched := 0, true
		for _, term := range terms {
			if strings.Contains(title, term) {
				score += 10
				if strings.HasPrefix(title, term) {
					score += 4
				}
			} else if strings.Contains(body, term) {
				score++
			} else {
				matched = false
				break
			}
		}
		if matched {
			if len(terms) > 0 && title == strings.Join(terms, " ") {
				score += 30
			}
			hits = append(hits, hit{j, score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	result := make([]int, 0, len(hits))
	for _, h := range hits {
		result = append(result, h.index)
	}
	return result
}
func noteSnippet(body string) string {
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), "#"))
		if line == "" || strings.HasPrefix(line, "```") {
			continue
		}
		return strings.Join(strings.Fields(line), " ")
	}
	return "Empty note"
}

type linkRow struct {
	Label  string
	Target int
}

func relatedNotes(ns []Note, current int, body string) []linkRow {
	var out []linkRow
	seen := map[int]bool{}
	missing := map[string]bool{}
	index := newNoteIndex(ns)
	for _, ref := range noteReferences(body) {
		j := index.Resolve(current, ref.Target)
		if j >= 0 {
			if j != current && !seen[j] {
				out = append(out, linkRow{"TO  ·  " + ns[j].Title, j})
				seen[j] = true
			}
		} else if !missing[strings.ToLower(ref.Target)] {
			out = append(out, linkRow{"MISSING  ·  " + ref.Target, -1})
			missing[strings.ToLower(ref.Target)] = true
		}
	}
	if current >= 0 && current < len(ns) {
		for j, n := range ns {
			if j == current {
				continue
			}
			for _, ref := range noteReferences(n.Text) {
				if index.Resolve(j, ref.Target) == current {
					out = append(out, linkRow{"FROM  ·  " + n.Title, j})
					break
				}
			}
		}
	}
	return out
}

// Compare with the loaded contents before writing. A removed note is a conflict too.
func checkDiskVersion(root, path, expected string) error {
	if e := checkVaultTarget(root, filepath.Join(notesDir(root), path)); e != nil {
		return e
	}
	b, err := os.ReadFile(filepath.Join(notesDir(root), path))
	if err != nil {
		return fmt.Errorf("Cannot verify the saved note: %w. Copy your draft or refresh before retrying", err)
	}
	if strings.ReplaceAll(string(b), "\r\n", "\n") != expected {
		return fmt.Errorf("This note changed on disk after it was opened. Copy your draft before refreshing; the external version has not been overwritten")
	}
	return nil
}
func bodyMetrics(body string) (int, int) {
	return len(strings.Fields(body)), utf8.RuneCountInString(body)
}
