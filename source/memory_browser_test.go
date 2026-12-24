package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBrowserMemorySession(t *testing.T) {
	root := memoryFixture(t)
	writeMemoryFixture(t, root, "notes/one.md", "unique sample memory")
	b, e := startMemoryBrowser(root)
	if e != nil {
		t.Fatal(e)
	}
	defer b.close()
	u, _ := url.Parse(b.url)
	token := u.Fragment
	origin := u.Scheme + "://" + u.Host
	request := func(path, body, key, from, host string) (int, string) {
		t.Helper()
		r, e := http.NewRequest("POST", origin+path, strings.NewReader(body))
		if e != nil {
			t.Fatal(e)
		}
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Memory-Session", key)
		r.Header.Set("Origin", from)
		if host != "" {
			r.Host = host
		}
		res, e := http.DefaultClient.Do(r)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		data, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(data)
	}
	for _, args := range [][3]string{{"", origin, ""}, {token, "https://evil.example", ""}, {token, origin, "evil.example"}} {
		if code, _ := request("/api/search", `{"query":"unique"}`, args[0], args[1], args[2]); code != 403 {
			t.Fatalf("unexpected status %d", code)
		}
	}
	code, data := request("/api/search", `{"query":"unique"}`, token, origin, "")
	if code != 200 || !strings.Contains(data, "unique sample memory") {
		t.Fatalf("search %d %s", code, data)
	}
	code, data = request("/api/capture", `{"body":"New browser note"}`, token, origin, "")
	var result map[string]string
	if code != 200 || json.Unmarshal([]byte(data), &result) != nil {
		t.Fatalf("capture %d %s", code, data)
	}
	saved, e := os.ReadFile(filepath.Join(notesDir(root), result["path"]))
	if e != nil || string(saved) != "New browser note\n" {
		t.Fatalf("capture file %q %v", saved, e)
	}
	res, e := http.Get(origin + "/")
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || res.Header.Get("Content-Security-Policy") == "" {
		t.Fatal("missing page security headers")
	}
}
