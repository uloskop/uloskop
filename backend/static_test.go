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
