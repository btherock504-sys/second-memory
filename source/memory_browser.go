package main

import (
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

//go:embed browser.html
var browserHTML []byte

//go:embed browser.js
var browserJS []byte

//go:embed browser.css
var browserCSS []byte

//go:embed assets/logo.png
var browserLogo []byte

type memoryBrowser struct {
	server *http.Server
	url    string
}

func startMemoryBrowser(root string) (*memoryBrowser, error) {
	if !regularDir(root) {
		return nil, fmt.Errorf("Open a vault first")
	}
	tokenBytes := make([]byte, 32)
	if _, e := rand.Read(tokenBytes); e != nil {
		return nil, e
	}
	token := hex.EncodeToString(tokenBytes)
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return nil, e
	}
	host := listener.Addr().String()
	origin := "http://" + host
	gate := make(chan struct{}, 1)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
		if r.Host != host {
			http.Error(w, "Invalid host", 403)
			return
		}
		if r.Method == "GET" {
			var data []byte
			var ct string
			switch r.URL.Path {
			case "/":
				data, ct = browserHTML, "text/html; charset=utf-8"
			case "/browser.js":
				data, ct = browserJS, "text/javascript; charset=utf-8"
			case "/browser.css":
				data, ct = browserCSS, "text/css; charset=utf-8"
			case "/logo.png":
				data, ct = browserLogo, "image/png"
			default:
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", ct)
			w.Write(data)
			return
		}
		if r.Method != "POST" || r.Header.Get("Origin") != origin || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Memory-Session")), []byte(token)) != 1 || r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Unauthorized local session", 403)
			return
		}
		select {
		case gate <- struct{}{}:
			defer func() { <-gate }()
		default:
			http.Error(w, "Another operation is running", 429)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 300<<10)
		defer r.Body.Close()
		var input struct {
			Query string `json:"query"`
			Body  string `json:"body"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF {
			http.Error(w, "Invalid request", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		switch r.URL.Path {
		case "/api/info":
			json.NewEncoder(w).Encode(map[string]string{"vault": filepath.Base(root)})
		case "/api/search":
			if len(input.Query) > 6000 {
				http.Error(w, "Search too long", 400)
				return
			}
			hits, report, e := searchMemory(root, strings.TrimSpace(input.Query), 12)
			if e != nil {
				http.Error(w, "Search could not be completed. Enter specific words and check vault availability.", 400)
				return
			}
			json.NewEncoder(w).Encode(map[string]any{"hits": hits, "report": report})
		case "/api/capture":
			if strings.TrimSpace(input.Body) == "" || len(input.Body) > 256<<10 {
				http.Error(w, "Enter text up to 256 KiB", 400)
				return
			}
			path, e := captureNote(root, input.Body, false, time.Now())
			if e != nil {
				http.Error(w, "Could not create a capture in the vault", 500)
				return
			}
			json.NewEncoder(w).Encode(map[string]string{"path": filepath.ToSlash(path)})
		default:
			http.NotFound(w, r)
		}
	})
	s := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 120 * time.Second, IdleTimeout: 20 * time.Second, MaxHeaderBytes: 16 << 10}
	go s.Serve(listener)
	return &memoryBrowser{s, origin + "/#" + token}, nil
}
func (b *memoryBrowser) close() {
	if b != nil {
		b.server.Close()
	}
}
