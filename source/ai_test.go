package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testProfile(provider, endpoint string) aiProfile {
	return aiProfile{Name: "test", Provider: provider, Endpoint: endpoint, Model: "test-model", Key: "test-secret", Limit: 1024}
}
func TestAIProtocols(t *testing.T) {
	cases := []struct{ provider, header, expect, response string }{
		{"OpenAI", "Authorization", "Bearer test-secret", `{"choices":[{"message":{"content":"works"}}]}`},
		{"Anthropic Claude", "x-api-key", "test-secret", `{"content":[{"type":"thinking","text":"hidden"},{"type":"text","text":"works"}]}`},
		{"Google Gemini", "x-goog-api-key", "test-secret", `{"candidates":[{"content":{"parts":[{"text":"hidden","thought":true},{"text":"works"}]}}]}`},
	}
	for _, c := range cases {
		t.Run(c.provider, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" || r.Header.Get(c.header) != c.expect {
					t.Errorf("bad method or authentication")
				}
				b, _ := io.ReadAll(r.Body)
				var v map[string]any
				if json.Unmarshal(b, &v) != nil || !strings.Contains(string(b), "test question") || strings.Contains(string(b), "test-secret") {
					t.Errorf("bad payload")
				}
				switch c.provider {
				case "OpenAI":
					if v["max_completion_tokens"] != float64(1024) {
						t.Error("token cap absent")
					}
				case "Anthropic Claude":
					if v["max_tokens"] != float64(1024) || r.Header.Get("anthropic-version") == "" {
						t.Error("Claude contract absent")
					}
				case "Google Gemini":
					if v["generationConfig"].(map[string]any)["maxOutputTokens"] != float64(1024) || !strings.HasSuffix(r.URL.Path, "test-model:generateContent") {
						t.Error("Gemini contract absent")
					}
				}
				io.WriteString(w, c.response)
			}))
			defer srv.Close()
			endpoint := srv.URL + "/request"
			if c.provider == "Google Gemini" {
				endpoint = srv.URL + "/models/{model}:generateContent"
			}
			out, e := aiCall(context.Background(), aiClient(), testProfile(c.provider, endpoint), "test question")
			if e != nil || out != "works" {
				t.Fatalf("%q %v", out, e)
			}
		})
	}
}
func TestAIRejectInsecureEndpoints(t *testing.T) {
	for _, s := range []string{"http://example.com/v1", "https://u:p@example.com/v1", "https://example.com/v1?key=secret", "https://example.com/v1#fragment", "file:///tmp/a", "//example.com/v1"} {
		if _, e := aiURL(testProfile("OpenAI", s)); e == nil {
			t.Errorf("allowed %s", s)
		}
	}
	p := testProfile("Ollama (local)", "http://127.0.0.1:11434/v1/chat/completions")
	p.Key = ""
	if _, e := aiURL(p); e != nil {
		t.Fatal(e)
	}
}
func TestAIStatusSanitized(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(401); io.WriteString(w, "test-secret") }))
	defer srv.Close()
	_, e := aiCall(context.Background(), aiClient(), testProfile("OpenAI", srv.URL), "hello")
	if e == nil || !strings.Contains(e.Error(), "401") || strings.Contains(e.Error(), "test-secret") {
		t.Fatalf("bad status error: %v", e)
	}
}
func TestAIRejectRedirect(t *testing.T) {
	hit := false
	dst := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit = true }))
	defer dst.Close()
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, dst.URL, http.StatusTemporaryRedirect)
	}))
	defer src.Close()
	_, e := aiCall(context.Background(), aiClient(), testProfile("OpenAI", src.URL), "hello")
	if e == nil || hit {
		t.Fatal("redirect followed")
	}
}
func TestAICancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, e := aiCall(ctx, aiClient(), testProfile("OpenAI", "http://127.0.0.1:12345"), "hello")
	if e == nil || !strings.Contains(e.Error(), "cancelled") {
		t.Fatal(e)
	}
}
func TestAITimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		io.WriteString(w, `{}`)
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	_, e := aiCall(ctx, aiClient(), testProfile("OpenAI", srv.URL), "hello")
	if e == nil {
		t.Fatal("no timeout")
	}
}
func TestAIContextBounded(t *testing.T) {
	ns := []Note{{Title: "Unrelated", Text: "private unrelated"}, {Title: "Network", Text: strings.Repeat("界", 2500)}, {Title: "Support", Text: "network configuration"}}
	hits := aiRelevant(ns, "What network configuration?")
	if len(hits) != 2 || hits[0].Title != "Network" {
		t.Fatalf("bad ranking: %v", hits)
	}
	p, s := aiPrompt("network", hits)
	if strings.Contains(p, "private unrelated") || !strings.Contains(p, "[Excerpt truncated]") || s != "[1] Network\n[2] Support" {
		t.Fatal("bad context")
	}
	p, s = aiPrompt("hello", nil)
	if s != "" || strings.Contains(p, "VAULT EXCERPTS") {
		t.Fatal("unexpected context")
	}
}
func TestAIEmptyAndTruncated(t *testing.T) {
	if _, e := aiDecode("OpenAI", []byte(`{"choices":[]}`)); e == nil {
		t.Fatal("empty response accepted")
	}
	v, e := aiDecode("OpenAI", []byte(`{"choices":[{"message":{"content":"partial"},"finish_reason":"length"}]}`))
	if e != nil || !strings.Contains(v, "output limit") {
		t.Fatalf("%q %v", v, e)
	}
}
