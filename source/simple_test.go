package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSimpleDefaultPreferences(t *testing.T) {
	p := readPrefs(filepath.Join(t.TempDir(), "missing.json"))
	if p.UIRevision != 1 || !p.Focus || p.StartHome || p.ShowFormatting || p.FontSize != 16 {
		t.Fatalf("unexpected defaults: %+v", p)
	}
}

func TestSimpleMigrationPreservesExistingSettings(t *testing.T) {
	file := filepath.Join(t.TempDir(), "settings.json")
	old := `{"light":true,"focus":false,"links":true,"font_size":20,"mono_editor":true,"last_notes":{"Vault":"Existing.md"}}`
	if err := os.WriteFile(file, []byte(old), 0600); err != nil {
		t.Fatal(err)
	}
	p := readPrefs(file)
	if !p.Light || !p.Links || !p.MonoEditor || p.FontSize != 20 || p.LastNotes["Vault"] != "Existing.md" {
		t.Fatalf("lost old preferences: %+v", p)
	}
	if !p.Focus || p.UIRevision != 1 {
		t.Fatalf("did not apply quiet first-run layout: %+v", p)
	}
	// Reading preferences does not write to disk or touch user documents.
	raw, err := os.ReadFile(file)
	if err != nil || string(raw) != old {
		t.Fatal("read unexpectedly modified the settings file")
	}
}

func TestSimplePreferencesRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	p := readPrefs(path)
	p.Focus = false
	p.ShowFormatting = true
	p.StartHome = true
	p.AIProfile = "Personal connection"
	p.LastNotes["Vault"] = "My note.md"
	if err := writePrefs(path, p); err != nil {
		t.Fatal(err)
	}
	got := readPrefs(path)
	if !reflect.DeepEqual(p, got) {
		t.Fatalf("round trip changed preferences: %+v -> %+v", p, got)
	}
}

func TestSimpleWorkspaceKeepsWritingSpace(t *testing.T) {
	for w := 600; w <= 2400; w++ {
		for _, home := range []bool{true, false} {
			for _, focus := range []bool{true, false} {
				z := workspaceLayout(w, 600, home, focus)
				if z.MiniGraph {
					t.Fatal("a hidden-by-default graph appeared on Home")
				}
				if z.MainW < 300 {
					t.Fatalf("writing area too narrow at %d: %+v", w, z)
				}
				if w < 1160 && z.Graph {
					t.Fatal("graph squeezed a narrow window")
				}
				if z.Graph && z.MainW < 420 {
					t.Fatal("graph left insufficient writing space")
				}
				if !home && !focus && w >= 1160 && !z.Graph {
					t.Fatal("requested graph not available")
				}
			}
		}
	}
}

func TestSimpleHomeSections(t *testing.T) {
	for n := -4; n <= 8; n++ {
		got := validHomeSection(n)
		if n >= 0 && n <= 3 && got != n {
			t.Fatal("valid home page changed")
		}
		if (n < 0 || n > 3) && got != homeOverview {
			t.Fatal("invalid home page not reset")
		}
	}
}

func TestSimpleHomeCardColumns(t *testing.T) {
	for w := 300; w <= 2000; w++ {
		content, cols := simpleHomeColumns(w)
		if content > w || content > 820 || cols < 1 || cols > 2 {
			t.Fatal(w, content, cols)
		}
		if cols == 2 && (content-14)/2 < 250 {
			t.Fatal("template cards too narrow")
		}
	}
}

func TestSimpleAIProfileNames(t *testing.T) {
	if got := aiProfileName("", "Provider", "model-1"); got != "Provider · model-1" {
		t.Fatal(got)
	}
	if got := aiProfileName("  My writing assistant  ", "Provider", "model"); got != "My writing assistant" {
		t.Fatal(got)
	}
	got := aiProfileName(strings.Repeat("é", 120), "Provider", "model")
	if !utf8.ValidString(got) || len([]rune(got)) != 80 {
		t.Fatal("invalid Unicode or name length")
	}
}

func TestSimpleAIAdvancedOptions(t *testing.T) {
	for _, preset := range aiPresets {
		p := aiProfile{Provider: preset.Name, Endpoint: preset.Endpoint, Limit: 2048}
		expected := preset.Endpoint == ""
		if aiNeedsAdvanced(p) != expected {
			t.Fatalf("wrong preset expansion for %s", preset.Name)
		}
		p.Limit = 4096
		if !aiNeedsAdvanced(p) {
			t.Fatal("non-default limit hidden")
		}
		p.Limit = 2048
		p.Endpoint = "https://custom.example/v1/chat/completions"
		if !aiNeedsAdvanced(p) {
			t.Fatal("custom destination hidden")
		}
	}
}

func TestSimpleAIFormHasNoVerticalOverlap(t *testing.T) {
	for height := 480; height <= 1400; height++ {
		z := aiVerticalLayout(height)
		if z.ConnectionInput+z.InputH > z.ProviderLabel || z.ProviderInput+z.InputH > z.KeyLabel || z.KeyInput+z.InputH > z.Advanced {
			t.Fatalf("setup fields overlap at %d: %+v", height, z)
		}
		if z.Advanced+30 > z.NameLabel || z.NameInput+z.InputH > z.EndpointLabel || z.EndpointInput+z.InputH > z.Footer {
			t.Fatalf("advanced fields overlap at %d: %+v", height, z)
		}
		if z.Footer+z.ButtonH > z.Status || z.Status+z.StatusH > height {
			t.Fatalf("footer overlaps at %d: %+v", height, z)
		}
		if z.AnswerH < 40 || z.AnswerTop+z.AnswerH > z.QuestionLabel || z.QuestionLabel+18 > z.QuestionTop || z.QuestionTop+z.QuestionH > z.Footer {
			t.Fatalf("chat overlaps at %d: %+v", height, z)
		}
	}
}

func TestSimpleAIReviewAndSendStates(t *testing.T) {
	cases := []struct {
		q                      string
		reviewed, busy, answer bool
		label                  string
		send, save             bool
	}{
		{"", false, false, false, "Review request", false, false},
		{"   ", false, false, true, "Review request", false, true},
		{"Question", false, false, false, "Review request", true, false},
		{"Question", true, false, false, "Send to provider", true, false},
		{"Question", true, false, true, "Send to provider", true, false},
		{"Question", false, true, true, "Waiting…", false, false},
		{"Question", true, true, true, "Waiting…", false, false},
		{"Next question", false, false, true, "Review request", true, true},
	}
	for _, c := range cases {
		got := aiActionsFor(c.q, c.reviewed, c.busy, c.answer)
		if got.Label != c.label || got.CanSend != c.send || got.CanSaveAnswer != c.save {
			t.Fatalf("wrong action state: %+v, want %+v", got, c)
		}
	}
}
