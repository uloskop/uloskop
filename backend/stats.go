package main

import (
	_ "embed"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

//go:embed stats.js
var statsJS string

// handleStatsJS serves our own page counter; without UMAMI_URL and UMAMI_WEBSITE_ID it is empty.
func (a *App) handleStatsJS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	if a.cfg.UmamiURL == "" {
		return
	}
	_, _ = w.Write([]byte(strings.NewReplacer(
		"'UMAMI_URL'", strconv.Quote(a.cfg.UmamiURL), "'UMAMI_WEBSITE_ID'", strconv.Quote(a.cfg.UmamiWebsiteID),
	).Replace(statsJS)))
}

// umamiOrigin checks the address, because it goes into the Content-Security-Policy.
func umamiOrigin(raw string) (string, bool) {
	u, err := url.Parse(strings.TrimRight(raw, "/"))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || strings.ContainsAny(u.Host, " ;,'\"") || u.Path != "" || u.RawQuery != "" || u.User != nil {
		return "", false
	}
	return u.Scheme + "://" + u.Host, true
}
