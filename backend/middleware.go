package main

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"path"
	"strings"
	"sync"
	"time"
)

const (
	defaultBodyLimit = 16 * 1024
	ingestBodyLimit  = 256 * 1024

	cspDefault = "default-src 'self'; img-src 'self' data: https://tile.openstreetmap.org; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'; connect-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"
	cspEmbed   = "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'; connect-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors *"
)

type httpError struct {
	status int
	msg    string
}

func (e *httpError) Error() string { return e.msg }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write json failed", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeServerError(w http.ResponseWriter, msg string, err error) {
	slog.Error(msg, "err", err)
	writeError(w, http.StatusInternalServerError, "Chyba serveru.")
}

func decodeJSON(w http.ResponseWriter, r *http.Request, maxBytes int64, dst any) *httpError {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return &httpError{status: http.StatusRequestEntityTooLarge, msg: "Požadavek je příliš velký."}
		}
		return &httpError{status: http.StatusBadRequest, msg: "Neplatný formát JSON."}
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return &httpError{status: http.StatusBadRequest, msg: "Neplatný formát JSON."}
	}
	return nil
}

// clientIP returns the rate-limit key for the caller. With trustedProxies = n the address is
// the n-th X-Forwarded-For entry from the right: each of our own proxies appends one entry,
// everything further left is written by the client. IPv6 addresses are cut to their /64,
// because one customer line owns a whole /64.
func clientIP(r *http.Request, trustedProxies int) string {
	raw := r.RemoteAddr
	if host, _, err := net.SplitHostPort(raw); err == nil {
		raw = host
	}
	if trustedProxies > 0 {
		parts := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		if i := len(parts) - trustedProxies; i >= 0 {
			if v := strings.TrimSpace(parts[i]); v != "" {
				raw = v
			}
		}
	}
	addr, err := netip.ParseAddr(strings.TrimSpace(raw))
	if err != nil {
		return "invalid"
	}
	addr = addr.Unmap()
	if addr.Is6() {
		prefix, _ := addr.Prefix(64)
		return prefix.String()
	}
	return addr.String()
}

// Each kind of limit (the part of the key before the colon) has its own table, so a flood
// in one cannot affect the others.
const maxRateBuckets = 20000

type rateBucket struct {
	count   int
	resetAt time.Time
}

type rateLimiter struct {
	mu     sync.Mutex
	tables map[string]map[string]rateBucket
	now    func() time.Time
}

func newRateLimiter(nowFn func() time.Time) *rateLimiter {
	if nowFn == nil {
		nowFn = time.Now
	}
	return &rateLimiter{tables: make(map[string]map[string]rateBucket), now: nowFn}
}

func (rl *rateLimiter) allow(key string, limit int, window time.Duration) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	kind, _, _ := strings.Cut(key, ":")
	buckets := rl.tables[kind]
	if buckets == nil {
		buckets = make(map[string]rateBucket)
		rl.tables[kind] = buckets
	}
	now := rl.now()
	b, ok := buckets[key]
	if !ok || !now.Before(b.resetAt) {
		// A full table means a flood from very many addresses. Dropping a random entry keeps
		// memory bounded without refusing everybody who is new.
		if !ok && len(buckets) >= maxRateBuckets {
			for k := range buckets {
				delete(buckets, k)
				break
			}
		}
		buckets[key] = rateBucket{count: 1, resetAt: now.Add(window)}
		return true
	}
	if b.count >= limit {
		return false
	}
	b.count++
	buckets[key] = b
	return true
}

func (rl *rateLimiter) cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.now()
	for _, buckets := range rl.tables {
		for k, b := range buckets {
			if !now.Before(b.resetAt) {
				delete(buckets, k)
			}
		}
	}
}

func (a *App) withSecurityHeaders(next http.Handler) http.Handler {
	csp := cspDefault
	if a.cfg.UmamiURL != "" {
		csp = strings.Replace(csp, "connect-src 'self'", "connect-src 'self' "+a.cfg.UmamiURL, 1)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cleanPath := path.Clean("/" + r.URL.Path)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		if a.cfg.isHTTPS() {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		}
		// only the widget route itself may be framed, not everything under the prefix; an encoded
		// path is excluded, because the router in the browser reads it differently
		if rest, ok := strings.CutPrefix(cleanPath, "/embed/"); ok && r.URL.RawPath == "" && cleanPath == strings.TrimSuffix(r.URL.Path, "/") && rest != "" && !strings.Contains(rest, "/") {
			w.Header().Set("Content-Security-Policy", cspEmbed)
		} else {
			w.Header().Set("Content-Security-Policy", csp)
		}
		if strings.HasPrefix(cleanPath, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

func (a *App) withAPIMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cleanPath := path.Clean("/" + r.URL.Path)
		if !strings.HasPrefix(cleanPath, "/api/") && !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		// The router matches the escaped path, this gate the decoded one. An API path never
		// needs percent-encoding, so refuse it instead of letting the two disagree.
		if r.URL.RawPath != "" || cleanPath != r.URL.Path {
			writeError(w, http.StatusBadRequest, "Neplatná adresa požadavku.")
			return
		}

		// Cross-site checks first, so that another site cannot spend a visitor's rate limit.
		// Browsers say where a request comes from; scales do not send the header.
		if r.Header.Get("Sec-Fetch-Site") == "cross-site" &&
			!(cleanPath == "/api/v1/auth/google/callback" && r.Header.Get("Sec-Fetch-Mode") == "navigate") {
			writeError(w, http.StatusForbidden, "Neplatný původ požadavku.")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && cleanPath != "/api/v1/ingest" {
			mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || mediaType != "application/json" {
				writeError(w, http.StatusForbidden, "Požadavek musí mít Content-Type application/json.")
				return
			}
			if origin := r.Header.Get("Origin"); origin != "" && origin != a.cfg.PublicURL {
				writeError(w, http.StatusForbidden, "Neplatný původ požadavku.")
				return
			}
		}

		ip := clientIP(r, a.cfg.TrustProxy)
		isPost := r.Method == http.MethodPost
		// One organisation can own a whole IPv6 /48 (65 536 of the /64 used as the key), so
		// that gets a limit too, ten times higher.
		wide := ""
		if p, err := netip.ParsePrefix(ip); err == nil {
			wide = netip.PrefixFrom(p.Addr(), 48).Masked().String()
		}
		limit := func(kind string, n int, window time.Duration) bool {
			return a.limiter.allow(kind+":"+ip, n, window) && (wide == "" || a.limiter.allow(kind+"48:"+wide, 10*n, window))
		}
		var allowed bool
		switch {
		case isPost && cleanPath == "/api/v1/auth/register":
			allowed = limit("reg", 5, time.Hour)
		case isPost && cleanPath == "/api/v1/auth/forgot":
			allowed = limit("forgot", 5, time.Hour)
		case isPost && cleanPath == "/api/v1/auth/login":
			allowed = limit("login", 10, 5*time.Minute)
		case strings.HasPrefix(cleanPath, "/api/v1/auth/google"):
			allowed = limit("google", 30, 5*time.Minute)
		case isPost && (cleanPath == "/api/v1/auth/verify" || cleanPath == "/api/v1/auth/reset"):
			allowed = limit("verres", 20, 5*time.Minute)
		case (r.Method == http.MethodGet || r.Method == http.MethodHead) && (cleanPath == "/api/v1/scales" || strings.HasPrefix(cleanPath, "/api/v1/public/") ||
			strings.HasSuffix(cleanPath, "/series") || strings.HasSuffix(cleanPath, "/csv")):
			// these read stored measurements; the public share variants need no login
			allowed = limit("range", 60, time.Minute)
		default:
			allowed = limit("api", 300, time.Minute)
		}
		if !allowed {
			writeError(w, http.StatusTooManyRequests, "Příliš mnoho požadavků, zkuste to později.")
			return
		}
		next.ServeHTTP(w, r)
	})
}
