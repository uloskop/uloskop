package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestStaticRedirectKeepsQuery(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "prihlaseni"), 0o755); err != nil {
		t.Fatal(err)
	}
	a := &App{cfg: Config{WebDir: dir}}
	w := httptest.NewRecorder()
	a.handleStatic(w, httptest.NewRequest(http.MethodGet, "/prihlaseni?dal=/flash/", nil))
	if got := w.Header().Get("Location"); w.Code != http.StatusMovedPermanently || got != "/prihlaseni/?dal=/flash/" {
		t.Fatalf("got %d %q", w.Code, got)
	}
}

func TestCanonicalHost(t *testing.T) {
	a := &App{cfg: Config{PublicURL: "https://uloskop.example"}}
	h := a.withCanonicalHost(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTeapot) }))
	for _, c := range []struct{ method, url, location string }{
		{"GET", "http://www.uloskop.example/flash/?a=1", "https://uloskop.example/flash/?a=1"},
		{"GET", "http://old.example//evil.example/", "https://uloskop.example//evil.example/"},
		{"GET", "http://uloskop.example/flash/", ""},
		{"GET", "http://127.0.0.1:8000/healthz", ""},
		{"POST", "http://old.example/api/v1/ingest", ""},
		{"GET", "http://old.example/api/v1/config", ""},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(c.method, c.url, nil))
		if got := rec.Header().Get("Location"); got != c.location {
			t.Errorf("%s %s: Location %q, want %q", c.method, c.url, got, c.location)
		}
	}
}
