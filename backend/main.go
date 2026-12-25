package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path"
	"strings"
	"syscall"
	"time"
)

type App struct {
	cfg      Config
	db       *sql.DB
	mailer   *Mailer
	limiter  *rateLimiter
	argonSem chan struct{} // password checks at sign-in
	hashSem  chan struct{} // new passwords, kept apart so that a flood of sign-ins cannot block a reset
	readSem  chan struct{}
	weather  *weatherSync
	now      func() time.Time
}

func newApp(cfg Config, db *sql.DB) *App {
	nowFn := time.Now
	return &App{
		cfg:      cfg,
		db:       db,
		mailer:   newMailer(cfg),
		limiter:  newRateLimiter(nowFn),
		argonSem: make(chan struct{}, 3),
		hashSem:  make(chan struct{}, 1),
		readSem:  make(chan struct{}, 2),
		weather:  newWeatherSync(),
		now:      nowFn,
	}
}

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("GET /api/v1/config", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"site":       a.cfg.SiteName,
			"public_url": a.cfg.PublicURL,
			"google":     a.cfg.googleEnabled(),
		})
	})

	// Auth
	mux.HandleFunc("POST /api/v1/auth/register", a.handleRegister)
	mux.HandleFunc("POST /api/v1/auth/verify", a.handleVerify)
	mux.HandleFunc("POST /api/v1/auth/login", a.handleLogin)
	mux.HandleFunc("POST /api/v1/auth/logout", a.handleLogout)
	mux.HandleFunc("POST /api/v1/auth/forgot", a.handleForgot)
	mux.HandleFunc("POST /api/v1/auth/reset", a.handleReset)
	mux.HandleFunc("GET /api/v1/auth/google", a.handleGoogleStart)
	mux.HandleFunc("GET /api/v1/auth/google/callback", a.handleGoogleCallback)
	mux.HandleFunc("GET /api/v1/me", a.handleMe)
	mux.HandleFunc("POST /api/v1/me/delete", a.handleMeDelete)

	// Scales
	mux.HandleFunc("GET /api/v1/scales", a.handleListScales)
	mux.HandleFunc("POST /api/v1/scales", a.handleCreateScale)
	mux.HandleFunc("PATCH /api/v1/scales/{id}", a.handlePatchScale)
	mux.HandleFunc("POST /api/v1/scales/{id}/token", a.handleRotateScaleToken)
	mux.HandleFunc("DELETE /api/v1/scales/{id}", a.handleDeleteScale)
	mux.HandleFunc("GET /api/v1/scales/{id}/series", a.handleScaleSeries)
	mux.HandleFunc("GET /api/v1/scales/{id}/csv", a.handleScaleCSV)

	// Apiaries
	mux.HandleFunc("GET /api/v1/apiaries", a.handleListApiaries)
	mux.HandleFunc("POST /api/v1/apiaries", a.handleCreateApiary)
	mux.HandleFunc("PATCH /api/v1/apiaries/{id}", a.handlePatchApiary)
	mux.HandleFunc("DELETE /api/v1/apiaries/{id}", a.handleDeleteApiary)
	mux.HandleFunc("GET /api/v1/apiaries/{id}/weather", a.handleApiaryWeather)

	// Public share
	mux.HandleFunc("GET /api/v1/public/{share_id}", a.handlePublicScale)
	mux.HandleFunc("GET /api/v1/public/{share_id}/series", a.handlePublicScaleSeries)

	// Ingest
	mux.HandleFunc("POST /api/v1/ingest", a.handleIngest)

	// Catch-all for unknown API routes so they never fall back to SPA HTML.
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "Nenalezeno.")
	})

	mux.HandleFunc("GET /stats.js", a.handleStatsJS)

	// Static front end + SPA fallback.
	mux.HandleFunc("/", a.handleStatic)

	return a.withSecurityHeaders(a.withCanonicalHost(a.withAPIMiddleware(mux)))
}

// withCanonicalHost sends pages opened at another address of this server (www, an old domain)
// to PUBLIC_URL, the only one where login works. The API stays reachable everywhere, because
// scales keep the address they were set up with.
func (a *App) withCanonicalHost(next http.Handler) http.Handler {
	_, host, _ := strings.Cut(a.cfg.PublicURL, "://")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := (r.Method == http.MethodGet || r.Method == http.MethodHead) &&
			r.URL.Path != "/healthz" && !strings.HasPrefix(r.URL.Path, "/api/")
		if a.cfg.isHTTPS() && page && !strings.EqualFold(r.Host, host) {
			http.Redirect(w, r, a.cfg.PublicURL+r.URL.RequestURI(), http.StatusFound)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *App) handleStatic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	dir := http.Dir(a.cfg.WebDir)
	cleanPath := path.Clean("/" + r.URL.Path)

	f, err := dir.Open(cleanPath)
	if err == nil {
		stat, statErr := f.Stat()
		if statErr == nil && stat.IsDir() {
			_ = f.Close()
			if !strings.HasSuffix(r.URL.Path, "/") {
				// relative links inside /navod/ and /flash/ need the trailing slash
				target := url.URL{Path: cleanPath + "/", RawQuery: r.URL.RawQuery}
				http.Redirect(w, r, target.String(), http.StatusMovedPermanently)
				return
			}
			indexPath := path.Join(cleanPath, "index.html")
			f, err = dir.Open(indexPath)
			if err == nil {
				stat, statErr = f.Stat()
				cleanPath = indexPath
			}
		}
		if err == nil && statErr == nil && !stat.IsDir() {
			defer f.Close()
			if strings.HasPrefix(cleanPath, "/_nuxt/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else if strings.HasSuffix(cleanPath, ".html") {
				w.Header().Set("Cache-Control", "no-cache")
			}
			http.ServeContent(w, r, stat.Name(), stat.ModTime(), f)
			return
		}
		if f != nil {
			_ = f.Close()
		}
	}

	fallback, err := dir.Open("/200.html")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer fallback.Close()

	stat, err := fallback.Stat()
	if err != nil || stat.IsDir() {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, "200.html", stat.ModTime(), fallback)
}

func (a *App) startBackgroundCleanup(ctx context.Context) {
	go func() {
		limiterTicker := time.NewTicker(time.Minute)
		dbTicker := time.NewTicker(10 * time.Minute)
		defer limiterTicker.Stop()
		defer dbTicker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-limiterTicker.C:
				a.limiter.cleanup()
			case <-dbTicker.C:
				if err := backupDB(ctx, a.db, a.cfg.DBPath, a.now()); err != nil && !errors.Is(err, context.Canceled) {
					slog.Error("daily backup failed", "err", err)
				}
				if err := cleanupExpiredTokensAndSessions(ctx, a.db, a.now().Unix()); err != nil && !errors.Is(err, context.Canceled) {
					slog.Error("periodic db cleanup failed", "err", err)
				}
			}
		}
	}()
}

func main() {
	cfg, err := loadConfig()
	if err != nil {
		slog.Error("config error", "err", err)
		os.Exit(1)
	}

	db, err := openDB(cfg.DBPath)
	if err != nil {
		slog.Error("database init failed", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	app := newApp(cfg, db)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app.startBackgroundCleanup(ctx)
	app.startWeather(ctx)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           app.routes(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", cfg.Addr, "public_url", cfg.PublicURL)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			slog.Error("server error", "err", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		slog.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			slog.Error("graceful shutdown failed", "err", err)
		}
		app.mailer.wg.Wait() // each mail has its own 10 s timeout
	}
}
