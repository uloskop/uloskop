package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type sentMail struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	Text    string   `json:"text"`
}

type testEnv struct {
	t          *testing.T
	app        *App
	handler    http.Handler
	mailMu     sync.Mutex
	mails      []sentMail
	mailStatus int
	mailSrv    *httptest.Server
	webDir     string
	now        time.Time
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "sub", "test.db")
	webDir := filepath.Join(tmpDir, "web")
	if err := os.MkdirAll(filepath.Join(webDir, "_nuxt"), 0o755); err != nil {
		t.Fatalf("mkdir webDir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), []byte("<html>home</html>"), 0o644); err != nil {
		t.Fatalf("write index.html: %v", err)
	}
	if err := os.WriteFile(filepath.Join(webDir, "200.html"), []byte("<html>spa</html>"), 0o644); err != nil {
		t.Fatalf("write 200.html: %v", err)
	}
	if err := os.WriteFile(filepath.Join(webDir, "_nuxt", "app.js"), []byte("console.log(1)"), 0o644); err != nil {
		t.Fatalf("write app.js: %v", err)
	}

	env := &testEnv{
		t:          t,
		mailStatus: http.StatusOK,
		webDir:     webDir,
		now:        time.Date(2026, time.May, 20, 12, 0, 0, 0, time.UTC),
	}

	env.mailSrv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/emails" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer test-resend-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var m sentMail
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		env.mailMu.Lock()
		env.mails = append(env.mails, m)
		status := env.mailStatus
		env.mailMu.Unlock()
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"id":"email_123"}`))
	}))
	t.Cleanup(env.mailSrv.Close)

	loc, err := time.LoadLocation("Europe/Prague")
	if err != nil {
		t.Fatalf("load Prague tz: %v", err)
	}

	db, err := openDB(dbPath)
	if err != nil {
		t.Fatalf("openDB: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	cfg := Config{
		Addr:             ":8000",
		DBPath:           dbPath,
		PublicURL:        "https://vahy.example.cz",
		SiteName:         "Úloskop",
		ResendAPIKey:     "test-resend-key",
		ResendBaseURL:    env.mailSrv.URL,
		MailFrom:         "Úloskop <uloskop@jan-kadlec.cz>",
		WebDir:           webDir,
		MailDailyLimit:   100,
		OperatorEmail:    "spravce@example.cz",
		MaxScalesPerUser: 10,
		TrustProxy:       0,
		StaleAfterS:      10800,
		TZName:           "Europe/Prague",
		Location:         loc,
	}

	app := newApp(cfg, db)
	app.now = func() time.Time { return env.now }
	app.limiter = newRateLimiter(app.now)
	app.mailer.now = app.now

	env.app = app
	env.handler = app.routes()
	return env
}

func (e *testEnv) lastMail() sentMail {
	e.t.Helper()
	e.app.mailer.wg.Wait()
	e.mailMu.Lock()
	defer e.mailMu.Unlock()
	if len(e.mails) == 0 {
		e.t.Fatal("expected at least one sent mail, got 0")
	}
	return e.mails[len(e.mails)-1]
}

// mailTo returns the newest mail for one recipient; mails are sent in the background,
// so their order across recipients is not fixed.
func (e *testEnv) mailTo(to string) sentMail {
	e.t.Helper()
	e.app.mailer.wg.Wait()
	e.mailMu.Lock()
	defer e.mailMu.Unlock()
	for i := len(e.mails) - 1; i >= 0; i-- {
		if len(e.mails[i].To) == 1 && e.mails[i].To[0] == to {
			return e.mails[i]
		}
	}
	e.t.Fatalf("no mail for %s", to)
	return sentMail{}
}

func (e *testEnv) mailCount() int {
	e.app.mailer.wg.Wait()
	e.mailMu.Lock()
	defer e.mailMu.Unlock()
	return len(e.mails)
}

var tokenURLRe = regexp.MustCompile(`token=([^\s]+)`)

func extractTokenFromMail(t *testing.T, text string) string {
	t.Helper()
	m := tokenURLRe.FindStringSubmatch(text)
	if len(m) < 2 {
		t.Fatalf("could not find token in mail text:\n%s", text)
	}
	tok, err := url.QueryUnescape(m[1])
	if err != nil {
		t.Fatalf("unescape token: %v", err)
	}
	return tok
}

func (e *testEnv) doJSON(method, target string, body any, cookies []*http.Cookie, headers map[string]string) *httptest.ResponseRecorder {
	e.t.Helper()
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			e.t.Fatalf("marshal body: %v", err)
		}
		rdr = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, target, rdr)
	req.RemoteAddr = "192.0.2.10:12345"
	if method != http.MethodGet {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rr := httptest.NewRecorder()
	e.handler.ServeHTTP(rr, req)
	return rr
}

func (e *testEnv) registerAndLogin(email, password string) []*http.Cookie {
	e.t.Helper()
	rr := e.doJSON(http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    email,
		"password": password,
	}, nil, nil)
	if rr.Code != http.StatusOK {
		e.t.Fatalf("register %s: status %d body %s", email, rr.Code, rr.Body.String())
	}
	tok := extractTokenFromMail(e.t, e.mailTo(email).Text)
	rr = e.doJSON(http.MethodPost, "/api/v1/auth/verify", map[string]string{"token": tok, "password": password}, nil, nil)
	if rr.Code != http.StatusOK {
		e.t.Fatalf("verify %s: status %d body %s", email, rr.Code, rr.Body.String())
	}
	rr = e.doJSON(http.MethodPost, "/api/v1/auth/login", map[string]string{"email": email, "password": password}, nil, nil)
	cookies := rr.Result().Cookies()
	if rr.Code != http.StatusOK || len(cookies) == 0 {
		e.t.Fatalf("login %s: status %d body %s", email, rr.Code, rr.Body.String())
	}
	return cookies
}

// 1. register -> verification mail captured -> verify -> /me works -> logout -> login.
func TestAuthRegisterVerifyLogoutLogin(t *testing.T) {
	env := newTestEnv(t)

	rr := env.doJSON(http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    "vcelar@example.cz",
		"password": "tajne-heslo-123",
	}, nil, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("register status = %d, body = %s", rr.Code, rr.Body.String())
	}

	mail := env.lastMail()
	if len(mail.To) != 1 || mail.To[0] != "vcelar@example.cz" {
		t.Fatalf("unexpected mail recipient: %+v", mail.To)
	}
	if !strings.Contains(mail.Text, "https://vahy.example.cz/overeni?token=") {
		t.Fatalf("verification link missing from mail: %s", mail.Text)
	}
	if !strings.Contains(mail.Text, "Úloskop") {
		t.Fatalf("site name missing from mail: %s", mail.Text)
	}
	verifyTok := extractTokenFromMail(t, mail.Text)

	// Re-registering verified user later should send nothing, let's verify first.
	rr = env.doJSON(http.MethodPost, "/api/v1/auth/verify", map[string]string{"token": verifyTok, "password": "tajne-heslo-123"}, nil, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("verify status = %d, body = %s", rr.Code, rr.Body.String())
	}
	// Verification must not sign anyone in: the link could have come from somebody else.
	for _, c := range rr.Result().Cookies() {
		if c.Name == "uv_session" && c.Value != "" {
			t.Fatalf("verify set a session cookie: %+v", c)
		}
	}
	rr = env.doJSON(http.MethodPost, "/api/v1/auth/login", map[string]string{"email": "vcelar@example.cz", "password": "tajne-heslo-123"}, nil, nil)
	cookies := rr.Result().Cookies()
	if rr.Code != http.StatusOK || len(cookies) == 0 || cookies[0].Name != "uv_session" || !cookies[0].HttpOnly || !cookies[0].Secure {
		t.Fatalf("login after verify: status %d cookies %+v", rr.Code, cookies)
	}

	// Single-use token: second verify must fail 400.
	rr = env.doJSON(http.MethodPost, "/api/v1/auth/verify", map[string]string{"token": verifyTok, "password": "tajne-heslo-123"}, nil, nil)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("reused verify token status = %d, want 400", rr.Code)
	}

	// Re-registering already verified email returns 200 ok and sends NO mail.
	beforeMails := env.mailCount()
	rr = env.doJSON(http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    "vcelar@example.cz",
		"password": "jine-heslo-12345",
	}, nil, nil)
	if rr.Code != http.StatusOK || env.mailCount() != beforeMails {
		t.Fatalf("re-register verified user: status=%d mails=%d (want %d)", rr.Code, env.mailCount(), beforeMails)
	}

	// /me works
	rr = env.doJSON(http.MethodGet, "/api/v1/me", nil, cookies, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("/me status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var me map[string]string
	_ = json.Unmarshal(rr.Body.Bytes(), &me)
	if me["email"] != "vcelar@example.cz" {
		t.Fatalf("/me email = %q, want vcelar@example.cz", me["email"])
	}

	// logout
	rr = env.doJSON(http.MethodPost, "/api/v1/auth/logout", nil, cookies, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("logout status = %d, body = %s", rr.Code, rr.Body.String())
	}

	// /me must fail after logout even if old cookie is replayed
	rr = env.doJSON(http.MethodGet, "/api/v1/me", nil, cookies, nil)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("/me after logout status = %d, want 401", rr.Code)
	}

	// login
	rr = env.doJSON(http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "vcelar@example.cz",
		"password": "tajne-heslo-123",
	}, nil, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", rr.Code, rr.Body.String())
	}
	newCookies := rr.Result().Cookies()
	rr = env.doJSON(http.MethodGet, "/api/v1/me", nil, newCookies, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("/me after login status = %d", rr.Code)
	}
}

// 2. login fails with the same body for unknown user / wrong password / unverified user.
func TestLoginUniformError(t *testing.T) {
	env := newTestEnv(t)

	// Register unverified user
	rr := env.doJSON(http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    "unverified@example.cz",
		"password": "heslo-unverified-1",
	}, nil, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("register unverified: %d", rr.Code)
	}

	// Register & verify another user
	env.registerAndLogin("verified@example.cz", "heslo-verified-1")

	rUnknown := env.doJSON(http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "nobody@example.cz",
		"password": "whatever-password",
	}, nil, nil)
	rWrongPw := env.doJSON(http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "verified@example.cz",
		"password": "spatne-heslo-123",
	}, nil, nil)
	rUnverified := env.doJSON(http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "unverified@example.cz",
		"password": "heslo-unverified-1",
	}, nil, nil)

	for name, r := range map[string]*httptest.ResponseRecorder{
		"unknown":    rUnknown,
		"wrong_pw":   rWrongPw,
		"unverified": rUnverified,
	} {
		if r.Code != http.StatusUnauthorized {
			t.Fatalf("%s: status = %d, want 401", name, r.Code)
		}
	}

	b1, b2, b3 := rUnknown.Body.String(), rWrongPw.Body.String(), rUnverified.Body.String()
	if b1 != b2 || b2 != b3 {
		t.Fatalf("login error bodies differ:\nunknown:    %s\nwrong_pw:   %s\nunverified: %s", b1, b2, b3)
	}
	if !strings.Contains(b1, loginErrMsg) {
		t.Fatalf("unexpected login error message: %s", b1)
	}
}

// 3. forgot -> reset -> old session is dead, new password works.
func TestForgotAndResetInvalidatesSessions(t *testing.T) {
	env := newTestEnv(t)

	oldCookies := env.registerAndLogin("reset@example.cz", "stare-heslo-123")

	rr := env.doJSON(http.MethodPost, "/api/v1/auth/forgot", map[string]string{
		"email": "reset@example.cz",
	}, nil, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("forgot status = %d, body = %s", rr.Code, rr.Body.String())
	}

	mail := env.lastMail()
	if !strings.Contains(mail.Text, "https://vahy.example.cz/nove-heslo?token=") {
		t.Fatalf("reset link missing from mail: %s", mail.Text)
	}
	resetTok := extractTokenFromMail(t, mail.Text)

	rr = env.doJSON(http.MethodPost, "/api/v1/auth/reset", map[string]string{
		"token":    resetTok,
		"password": "nove-heslo-4567",
	}, nil, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("reset status = %d, body = %s", rr.Code, rr.Body.String())
	}

	// Old session must be dead.
	rr = env.doJSON(http.MethodGet, "/api/v1/me", nil, oldCookies, nil)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("old session after reset: status = %d, want 401", rr.Code)
	}

	// Old password fails.
	rr = env.doJSON(http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "reset@example.cz",
		"password": "stare-heslo-123",
	}, nil, nil)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("old password login: status = %d, want 401", rr.Code)
	}

	// New password works.
	rr = env.doJSON(http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "reset@example.cz",
		"password": "nove-heslo-4567",
	}, nil, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("new password login: status = %d, body = %s", rr.Code, rr.Body.String())
	}
}

// 4. Two users A and B: B gets 404 on A's scale for series, csv, patch, token, delete.
func TestCrossUserIsolation(t *testing.T) {
	env := newTestEnv(t)

	cookiesA := env.registerAndLogin("usera@example.cz", "heslo-user-a-123")
	cookiesB := env.registerAndLogin("userb@example.cz", "heslo-user-b-123")

	rr := env.doJSON(http.MethodPost, "/api/v1/scales", map[string]string{
		"name":     "Úl 1",
		"location": "Zahrada",
	}, cookiesA, nil)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create scale A: status %d body %s", rr.Code, rr.Body.String())
	}
	var created struct {
		ID    string `json:"id"`
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &created)

	checks := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/v1/scales/" + created.ID + "/series?days=7", nil},
		{http.MethodGet, "/api/v1/scales/" + created.ID + "/csv?days=30", nil},
		{http.MethodPatch, "/api/v1/scales/" + created.ID, map[string]any{"name": "Hack"}},
		{http.MethodPost, "/api/v1/scales/" + created.ID + "/token", nil},
		{http.MethodDelete, "/api/v1/scales/" + created.ID, nil},
	}

	for _, c := range checks {
		r := env.doJSON(c.method, c.path, c.body, cookiesB, nil)
		if r.Code != http.StatusNotFound {
			t.Errorf("user B %s %s: status = %d, want 404 (body: %s)", c.method, c.path, r.Code, r.Body.String())
		}
	}

	// Non-existent scale also returns 404.
	r := env.doJSON(http.MethodGet, "/api/v1/scales/vaha-nonexist/series", nil, cookiesA, nil)
	if r.Code != http.StatusNotFound {
		t.Errorf("non-existent scale series: status = %d, want 404", r.Code)
	}
}

// 5. create scale -> ingest with its token -> series and csv contain the reading;
// wrong token 403; token of scale X with "scale":"<Y>" 403; out-of-range kg stored as null.
func TestIngestSeriesAndCSV(t *testing.T) {
	env := newTestEnv(t)
	cookies := env.registerAndLogin("ingest@example.cz", "heslo-ingest-123")

	createScale := func(name string) (string, string) {
		rr := env.doJSON(http.MethodPost, "/api/v1/scales", map[string]string{"name": name}, cookies, nil)
		if rr.Code != http.StatusCreated {
			t.Fatalf("create scale %s: %d %s", name, rr.Code, rr.Body.String())
		}
		var out struct {
			ID    string `json:"id"`
			Token string `json:"token"`
		}
		_ = json.Unmarshal(rr.Body.Bytes(), &out)
		return out.ID, out.Token
	}

	idX, tokX := createScale("Váha X")
	idY, _ := createScale("Váha Y")

	// Missing token -> 401
	rr := env.doJSON(http.MethodPost, "/api/v1/ingest", map[string]any{"scale": idX, "readings": []any{}}, nil, nil)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("missing token: status = %d, want 401", rr.Code)
	}

	// Wrong token -> 403
	rr = env.doJSON(http.MethodPost, "/api/v1/ingest", map[string]any{"scale": idX, "readings": []any{}}, nil, map[string]string{
		"Authorization": "Bearer totally-wrong-token",
	})
	if rr.Code != http.StatusForbidden {
		t.Fatalf("wrong token: status = %d, want 403", rr.Code)
	}

	// Token of scale X with scale Y -> 403
	rr = env.doJSON(http.MethodPost, "/api/v1/ingest", map[string]any{"scale": idY, "readings": []any{}}, nil, map[string]string{
		"Authorization": "Bearer " + tokX,
	})
	if rr.Code != http.StatusForbidden {
		t.Fatalf("mismatched scale id: status = %d, want 403", rr.Code)
	}

	// Valid ingest with one normal reading and one out-of-range kg reading + extra unknown firmware field
	ingestPayload := map[string]any{
		"scale":        idX,
		"fw":           "1.0.4",
		"mac":          "1C:DB:D4:F6:A5:DC",
		"rssi":         -61,
		"boot":         12,
		"fails":        0,
		"future_field": "ignored",
		"readings": []map[string]any{
			{"age": 900, "raw": 123456, "kg": 20.123, "tc": nil, "tb": 21.5, "vb": 3.912},
			{"age": 300, "raw": 999999, "kg": 999.5, "tc": 22.0, "tb": 21.8, "vb": 3.900},
		},
	}
	rr = env.doJSON(http.MethodPost, "/api/v1/ingest", ingestPayload, nil, map[string]string{
		"Authorization": "Bearer " + tokX,
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("valid ingest: status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var ingResp struct {
		OK         bool  `json:"ok"`
		Stored     int   `json:"stored"`
		ServerTime int64 `json:"server_time"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &ingResp)
	if !ingResp.OK || ingResp.Stored != 2 || ingResp.ServerTime != env.now.Unix() {
		t.Fatalf("unexpected ingest response: %+v", ingResp)
	}

	// Per-scale rate limit: immediate second ingest -> 429
	rr = env.doJSON(http.MethodPost, "/api/v1/ingest", ingestPayload, nil, map[string]string{
		"Authorization": "Bearer " + tokX,
	})
	if rr.Code != http.StatusTooManyRequests {
		t.Fatalf("second immediate ingest: status = %d, want 429", rr.Code)
	}

	// Series contains both readings, second has kg=null
	rr = env.doJSON(http.MethodGet, "/api/v1/scales/"+idX+"/series?days=7", nil, cookies, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("series: status = %d body = %s", rr.Code, rr.Body.String())
	}
	var ser seriesResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &ser); err != nil {
		t.Fatalf("unmarshal series: %v", err)
	}
	if len(ser.Ts) != 2 {
		t.Fatalf("expected 2 points in series, got %d", len(ser.Ts))
	}
	if ser.Kg[0] == nil || *ser.Kg[0] != 20.123 {
		t.Fatalf("expected kg[0]=20.123, got %v", ser.Kg[0])
	}
	if ser.Kg[1] != nil {
		t.Fatalf("expected out-of-range kg[1] to be nil, got %v", *ser.Kg[1])
	}
	if ser.TCell[0] != nil || ser.TCell[1] == nil || *ser.TCell[1] != 22.0 {
		t.Fatalf("unexpected t_cell: %v", ser.TCell)
	}

	// CSV contains header + 2 rows, empty cell for null kg
	rr = env.doJSON(http.MethodGet, "/api/v1/scales/"+idX+"/csv?days=30", nil, cookies, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("csv: status = %d body = %s", rr.Code, rr.Body.String())
	}
	if ct := rr.Header().Get("Content-Type"); ct != "text/csv; charset=utf-8" {
		t.Fatalf("csv Content-Type = %q", ct)
	}
	if cd := rr.Header().Get("Content-Disposition"); cd != `attachment; filename="`+idX+`.csv"` {
		t.Fatalf("csv Content-Disposition = %q", cd)
	}
	recs, err := csv.NewReader(strings.NewReader(rr.Body.String())).ReadAll()
	if err != nil {
		t.Fatalf("parse csv: %v", err)
	}
	if len(recs) != 3 {
		t.Fatalf("expected 3 csv lines (header+2), got %d: %v", len(recs), recs)
	}
	if strings.Join(recs[0], ",") != "time_utc,unix,weight_kg,net_weight_kg,t_load_cell_c,t_box_c,battery_v" {
		t.Fatalf("unexpected csv header: %v", recs[0])
	}
	if recs[1][2] != "20.123" || recs[1][4] != "" {
		t.Fatalf("unexpected csv row 1: %v", recs[1])
	}
	if recs[2][2] != "" || recs[2][3] != "" || recs[2][4] != "22" {
		t.Fatalf("unexpected csv row 2 (out-of-range kg should be empty): %v", recs[2])
	}
}

// 6. share on -> /public/{share} works and has no id/fw keys; share off -> 404.
func TestPublicShare(t *testing.T) {
	env := newTestEnv(t)
	cookies := env.registerAndLogin("share@example.cz", "heslo-share-123")

	rr := env.doJSON(http.MethodPost, "/api/v1/scales", map[string]string{
		"name":     "Sdílený úl",
		"location": "Louka",
	}, cookies, nil)
	var created struct {
		ID    string `json:"id"`
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &created)

	// Ingest a reading so fw/rssi/mac are populated in DB
	rr = env.doJSON(http.MethodPost, "/api/v1/ingest", map[string]any{
		"scale": created.ID,
		"fw":    "1.0.4",
		"mac":   "AA:BB:CC:DD:EE:FF",
		"rssi":  -55,
		"readings": []map[string]any{
			{"age": 60, "raw": 1000, "kg": 31.2, "tc": 20.0, "tb": 21.0, "vb": 4.0},
		},
	}, nil, map[string]string{"Authorization": "Bearer " + created.Token})
	if rr.Code != http.StatusOK {
		t.Fatalf("ingest: %d %s", rr.Code, rr.Body.String())
	}

	// Enable share
	rr = env.doJSON(http.MethodPatch, "/api/v1/scales/"+created.ID, map[string]any{"shared": true}, cookies, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("patch shared=true: %d %s", rr.Code, rr.Body.String())
	}
	var patched struct {
		Shared  bool    `json:"shared"`
		ShareID *string `json:"share_id"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &patched)
	if !patched.Shared || patched.ShareID == nil || *patched.ShareID == "" {
		t.Fatalf("expected share_id, got %+v", patched)
	}
	shareID := *patched.ShareID

	// GET /api/v1/public/{share_id} without auth
	rr = env.doJSON(http.MethodGet, "/api/v1/public/"+shareID, nil, nil, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("public scale: %d %s", rr.Code, rr.Body.String())
	}
	var rawObj map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &rawObj); err != nil {
		t.Fatalf("unmarshal public scale: %v", err)
	}
	for _, forbidden := range []string{"id", "share_id", "fw", "rssi", "mac"} {
		if _, exists := rawObj[forbidden]; exists {
			t.Errorf("public scale leaked forbidden key %q", forbidden)
		}
	}
	if rawObj["site"] != "Úloskop" {
		t.Errorf("public scale site = %v, want Úloskop", rawObj["site"])
	}

	// GET /api/v1/public/{share_id}/series without auth
	rr = env.doJSON(http.MethodGet, "/api/v1/public/"+shareID+"/series?days=7", nil, nil, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("public series: %d %s", rr.Code, rr.Body.String())
	}
	var serObj map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &serObj)
	if _, exists := serObj["id"]; exists {
		t.Errorf("public series leaked id key")
	}

	// Disable share -> old link dies (404)
	rr = env.doJSON(http.MethodPatch, "/api/v1/scales/"+created.ID, map[string]any{"shared": false}, cookies, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("patch shared=false: %d", rr.Code)
	}
	rr = env.doJSON(http.MethodGet, "/api/v1/public/"+shareID, nil, nil, nil)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("public scale after share off: status = %d, want 404", rr.Code)
	}
	rr = env.doJSON(http.MethodGet, "/api/v1/public/"+shareID+"/series", nil, nil, nil)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("public series after share off: status = %d, want 404", rr.Code)
	}
}

// 7. CSRF: POST without JSON content type -> 403; with foreign Origin -> 403.
func TestCSRFProtection(t *testing.T) {
	env := newTestEnv(t)

	// POST without JSON Content-Type
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"a@b.cz","password":"x"}`))
	req.RemoteAddr = "192.0.2.20:1111"
	req.Header.Set("Content-Type", "text/plain")
	rr := httptest.NewRecorder()
	env.handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("POST without application/json: status = %d, want 403", rr.Code)
	}

	// POST with foreign Origin
	rr = env.doJSON(http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "a@b.cz",
		"password": "x",
	}, nil, map[string]string{
		"Origin": "https://evil.example.com",
	})
	if rr.Code != http.StatusForbidden {
		t.Fatalf("POST with foreign Origin: status = %d, want 403", rr.Code)
	}

	// POST with matching Origin passes CSRF (reaches login handler -> 401)
	rr = env.doJSON(http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "a@b.cz",
		"password": "x",
	}, nil, map[string]string{
		"Origin": "https://vahy.example.cz",
	})
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("POST with matching Origin: status = %d, want 401", rr.Code)
	}
}

// 8. Rate limit: 11th login in the window -> 429.
func TestLoginRateLimit(t *testing.T) {
	env := newTestEnv(t)

	for i := 1; i <= 10; i++ {
		rr := env.doJSON(http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email":    "nobody@example.cz",
			"password": "wrong-password-123",
		}, nil, nil)
		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: status = %d, want 401", i, rr.Code)
		}
	}

	rr := env.doJSON(http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "nobody@example.cz",
		"password": "wrong-password-123",
	}, nil, nil)
	if rr.Code != http.StatusTooManyRequests {
		t.Fatalf("11th attempt: status = %d, want 429 (body: %s)", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "Příliš mnoho požadavků") {
		t.Fatalf("unexpected 429 body: %s", rr.Body.String())
	}
}

// 10. Static: /embed/x has frame-ancestors *, / has frame-ancestors 'none';
// /../../etc/passwd style paths do not escape WEB_DIR.
func TestStaticHeadersAndTraversal(t *testing.T) {
	env := newTestEnv(t)

	// / has frame-ancestors 'none' and Cache-Control: no-cache
	req := httptest.NewRequest(http.MethodGet, "https://vahy.example.cz/", nil)
	rr := httptest.NewRecorder()
	env.handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "home") {
		t.Fatalf("GET /: status=%d body=%q", rr.Code, rr.Body.String())
	}
	if csp := rr.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "frame-ancestors 'none'") {
		t.Fatalf("GET / CSP = %q, want frame-ancestors 'none'", csp)
	}
	if cc := rr.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("GET / Cache-Control = %q, want no-cache", cc)
	}
	if xcto := rr.Header().Get("X-Content-Type-Options"); xcto != "nosniff" {
		t.Fatalf("GET / X-Content-Type-Options = %q", xcto)
	}

	// /embed/x serves SPA 200.html with frame-ancestors *
	req = httptest.NewRequest(http.MethodGet, "https://vahy.example.cz/embed/x", nil)
	rr = httptest.NewRecorder()
	env.handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "spa") {
		t.Fatalf("GET /embed/x: status=%d body=%q", rr.Code, rr.Body.String())
	}
	if csp := rr.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "frame-ancestors *") {
		t.Fatalf("GET /embed/x CSP = %q, want frame-ancestors *", csp)
	}

	// /_nuxt/app.js gets immutable cache header
	req = httptest.NewRequest(http.MethodGet, "https://vahy.example.cz/_nuxt/app.js", nil)
	rr = httptest.NewRecorder()
	env.handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || rr.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Fatalf("GET /_nuxt/app.js: status=%d cc=%q", rr.Code, rr.Header().Get("Cache-Control"))
	}

	// Path traversal attempts do not escape WEB_DIR
	for _, p := range []string{"/../../etc/passwd", "/%2e%2e/%2e%2e/etc/passwd", "/embed/../../etc/passwd"} {
		req = httptest.NewRequest(http.MethodGet, "https://vahy.example.cz"+p, nil)
		rr = httptest.NewRecorder()
		env.handler.ServeHTTP(rr, req)
		if strings.Contains(rr.Body.String(), "root:") {
			t.Fatalf("path traversal %q leaked /etc/passwd!", p)
		}
		// Ensure /embed/../../etc/passwd does not get frame-ancestors *
		if strings.HasPrefix(p, "/embed/..") {
			if csp := rr.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "frame-ancestors 'none'") {
				t.Fatalf("traversal %q got CSP %q, want frame-ancestors 'none'", p, csp)
			}
		}
	}
}

func TestAdditionalConstraints(t *testing.T) {
	env := newTestEnv(t)

	// /healthz and /api/v1/config
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rr := httptest.NewRecorder()
	env.handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || rr.Body.String() != "ok" {
		t.Fatalf("/healthz: status=%d body=%q", rr.Code, rr.Body.String())
	}

	rr = env.doJSON(http.MethodGet, "/api/v1/config", nil, nil, nil)
	if rr.Code != http.StatusOK || rr.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("/api/v1/config: status=%d cc=%q", rr.Code, rr.Header().Get("Cache-Control"))
	}

	// Mail failure does not change HTTP response
	env.mailMu.Lock()
	env.mailStatus = http.StatusInternalServerError
	env.mailMu.Unlock()

	rr = env.doJSON(http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    "mailfail@example.cz",
		"password": "heslo-mailfail-1",
	}, nil, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("register during mail failure: status=%d, want 200", rr.Code)
	}

	env.mailMu.Lock()
	env.mailStatus = http.StatusOK
	env.mailMu.Unlock()

	// Account deletion cascades scales and sessions
	cookies := env.registerAndLogin("del@example.cz", "heslo-delete-123")
	rr = env.doJSON(http.MethodPost, "/api/v1/scales", map[string]string{"name": "Dočasná"}, cookies, nil)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create scale before delete: %d", rr.Code)
	}

	// Wrong password rejected
	rr = env.doJSON(http.MethodPost, "/api/v1/me/delete", map[string]string{"password": "spatne-heslo"}, cookies, nil)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("me/delete wrong pw: status=%d, want 403", rr.Code)
	}

	// Correct password deletes account
	rr = env.doJSON(http.MethodPost, "/api/v1/me/delete", map[string]string{"password": "heslo-delete-123"}, cookies, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("me/delete ok: status=%d body=%s", rr.Code, rr.Body.String())
	}
	rr = env.doJSON(http.MethodGet, "/api/v1/me", nil, cookies, nil)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("/me after delete: status=%d, want 401", rr.Code)
	}

	// TRUST_PROXY uses the LAST X-Forwarded-For entry
	req = httptest.NewRequest(http.MethodGet, "/api/v1/config", nil)
	req.RemoteAddr = "10.0.0.1:9999"
	req.Header.Set("X-Forwarded-For", "1.2.3.4, 5.6.7.8")
	if got := clientIP(req, 0); got != "10.0.0.1" {
		t.Fatalf("clientIP(trustProxy=false) = %q, want 10.0.0.1", got)
	}
	if got := clientIP(req, 1); got != "5.6.7.8" {
		t.Fatalf("clientIP(trustProxy=true) = %q, want 5.6.7.8", got)
	}

	// Trailing JSON garbage rejected
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"a@b.cz","password":"x"} trailing`))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "192.0.2.99:1234"
	rr = httptest.NewRecorder()
	env.handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("trailing JSON garbage: status=%d, want 400", rr.Code)
	}

	// Token rotation invalidates old token and activates new token; GET /scales returns full summary; MAX_SCALES_PER_USER enforced
	env.app.cfg.MaxScalesPerUser = 2
	cookies2 := env.registerAndLogin("limits@example.cz", "heslo-limits-123")
	rr = env.doJSON(http.MethodPost, "/api/v1/scales", map[string]string{"name": "V1", "location": "Sad"}, cookies2, nil)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create scale 1: %d", rr.Code)
	}
	var sc1 struct {
		ID    string `json:"id"`
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &sc1)

	rr = env.doJSON(http.MethodPost, "/api/v1/scales", map[string]string{"name": "V2"}, cookies2, nil)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create scale 2: %d", rr.Code)
	}
	rr = env.doJSON(http.MethodPost, "/api/v1/scales", map[string]string{"name": "V3"}, cookies2, nil)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("create scale 3 beyond max: status=%d, want 403", rr.Code)
	}

	// Rotate token on sc1
	rr = env.doJSON(http.MethodPost, "/api/v1/scales/"+sc1.ID+"/token", nil, cookies2, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("rotate token: %d %s", rr.Code, rr.Body.String())
	}
	var rot struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &rot)
	if rot.Token == "" || rot.Token == sc1.Token {
		t.Fatalf("expected new rotated token")
	}

	// Old token must fail 403
	rr = env.doJSON(http.MethodPost, "/api/v1/ingest", map[string]any{"scale": sc1.ID, "readings": []any{}}, nil, map[string]string{
		"Authorization": "Bearer " + sc1.Token,
	})
	if rr.Code != http.StatusForbidden {
		t.Fatalf("old rotated token: status=%d, want 403", rr.Code)
	}

	// New token succeeds
	rr = env.doJSON(http.MethodPost, "/api/v1/ingest", map[string]any{
		"scale": sc1.ID,
		"fw":    "1.0.4",
		"rssi":  -65,
		"readings": []map[string]any{
			{"age": 0, "raw": 500, "kg": 25.0, "tc": 20.0, "tb": 21.0, "vb": 3.90},
		},
	}, nil, map[string]string{
		"Authorization": "Bearer " + rot.Token,
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("new rotated token ingest: status=%d body=%s", rr.Code, rr.Body.String())
	}

	// GET /scales shows status "ok" for sc1 and "ceka" for V2
	rr = env.doJSON(http.MethodGet, "/api/v1/scales", nil, cookies2, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /scales: %d %s", rr.Code, rr.Body.String())
	}
	var list []scaleSummary
	if err := json.Unmarshal(rr.Body.Bytes(), &list); err != nil {
		t.Fatalf("unmarshal scales: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 scales, got %d", len(list))
	}
	byID := map[string]scaleSummary{}
	for _, s := range list {
		byID[s.ID] = s
	}
	if s1 := byID[sc1.ID]; s1.Status != "ok" || s1.BatteryPct == nil || *s1.BatteryPct != 60 {
		t.Fatalf("unexpected scale 1 summary: %+v", s1)
	}
	for id, s := range byID {
		if id != sc1.ID && s.Status != "ceka" {
			t.Fatalf("unexpected scale 2 status: %q, want ceka", s.Status)
		}
	}

	// Advance clock past STALE_AFTER_S -> status becomes "nehlasi"
	env.now = env.now.Add(4 * time.Hour)
	rr = env.doJSON(http.MethodGet, "/api/v1/scales", nil, cookies2, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /scales stale: %d", rr.Code)
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &list)
	var s1After scaleSummary
	for _, s := range list {
		if s.ID == sc1.ID {
			s1After = s
		}
	}
	if s1After.Status != "nehlasi" {
		t.Fatalf("expected stale scale status nehlasi, got %q", s1After.Status)
	}
}

// A second registration for an unverified address must not be able to choose the password:
// the password comes only with the mailed token, and using one token kills the others.
func TestRegisterCannotPlantPassword(t *testing.T) {
	env := newTestEnv(t)
	reg := func() string {
		rr := env.doJSON(http.MethodPost, "/api/v1/auth/register", map[string]string{"email": "obet@example.cz", "password": "utocnikovo-heslo"}, nil, nil)
		if rr.Code != http.StatusOK {
			t.Fatalf("register: %d", rr.Code)
		}
		return extractTokenFromMail(t, env.lastMail().Text)
	}
	first, second := reg(), reg()

	rr := env.doJSON(http.MethodPost, "/api/v1/auth/login", map[string]string{"email": "obet@example.cz", "password": "utocnikovo-heslo"}, nil, nil)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("login before verification: %d, want 401", rr.Code)
	}
	rr = env.doJSON(http.MethodPost, "/api/v1/auth/verify", map[string]string{"token": first}, nil, nil)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("verify without password: %d, want 400", rr.Code)
	}
	rr = env.doJSON(http.MethodPost, "/api/v1/auth/verify", map[string]string{"token": first, "password": "heslo-majitele-1"}, nil, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("verify: %d %s", rr.Code, rr.Body.String())
	}
	rr = env.doJSON(http.MethodPost, "/api/v1/auth/verify", map[string]string{"token": second, "password": "utocnikovo-heslo"}, nil, nil)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("second token after verification: %d, want 400", rr.Code)
	}
	rr = env.doJSON(http.MethodPost, "/api/v1/auth/login", map[string]string{"email": "obet@example.cz", "password": "utocnikovo-heslo"}, nil, nil)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("login with planted password: %d, want 401", rr.Code)
	}

	// the same mailbox is not mailed more than 3 times an hour
	before := env.mailCount()
	env.doJSON(http.MethodPost, "/api/v1/auth/forgot", map[string]string{"email": "obet@example.cz"}, nil, nil)
	env.doJSON(http.MethodPost, "/api/v1/auth/forgot", map[string]string{"email": "obet@example.cz"}, nil, nil)
	if got := env.mailCount(); got != before+1 {
		t.Fatalf("mails after two more requests: %d, want %d", got, before+1)
	}
}

// Foreign keys must be on for every pooled connection, not just the first one:
// the cascade is what removes a deleted account's scales, readings and sessions.
func TestForeignKeysOnEveryConnection(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	var conns []*sql.Conn
	for i := 0; i < 4; i++ {
		c, err := env.app.db.Conn(ctx)
		if err != nil {
			t.Fatalf("conn %d: %v", i, err)
		}
		conns = append(conns, c)
		var on int
		if err := c.QueryRowContext(ctx, `PRAGMA foreign_keys`).Scan(&on); err != nil || on != 1 {
			t.Fatalf("conn %d: foreign_keys=%d err=%v, want 1", i, on, err)
		}
	}
	for _, c := range conns {
		_ = c.Close()
	}
}

// Asking to register an address that already has an account must not eat the
// mail budget its owner needs for a password reset.
func TestRegisterDoesNotBlockPasswordReset(t *testing.T) {
	env := newTestEnv(t)
	env.registerAndLogin("majitel@example.cz", "heslo-majitele-1")
	for i := 0; i < 4; i++ {
		env.doJSON(http.MethodPost, "/api/v1/auth/register", map[string]string{"email": "majitel@example.cz"}, nil, nil)
	}
	before := env.mailCount()
	env.doJSON(http.MethodPost, "/api/v1/auth/forgot", map[string]string{"email": "majitel@example.cz"}, nil, nil)
	if got := env.mailCount(); got != before+1 {
		t.Fatalf("reset mail not sent: %d mails, want %d", got, before+1)
	}
}

func TestGateAndEmbedHardening(t *testing.T) {
	env := newTestEnv(t)
	// encoded dot segments must not slip past the API gate
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/scales/%2e%2e", strings.NewReader("{}"))
	rr := httptest.NewRecorder()
	env.handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("encoded dot segment: %d, want 400", rr.Code)
	}
	// only /embed/<one segment> may be framed
	for p, want := range map[string]string{"/embed/abc": "frame-ancestors *", "/embed/a/b": "frame-ancestors 'none'", "/embed/": "frame-ancestors 'none'"} {
		rr = httptest.NewRecorder()
		env.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "https://vahy.example.cz"+p, nil))
		if !strings.Contains(rr.Header().Get("Content-Security-Policy"), want) {
			t.Fatalf("%s: CSP %q, want %s", p, rr.Header().Get("Content-Security-Policy"), want)
		}
	}
	// a foreign site cannot spend the visitor's login budget: refused before it is counted
	for i := 0; i < 30; i++ {
		rr = env.doJSON(http.MethodPost, "/api/v1/auth/login", map[string]string{"email": "x@example.cz", "password": "x"}, nil, map[string]string{"Origin": "https://evil.example"})
		if rr.Code != http.StatusForbidden {
			t.Fatalf("cross-site login %d: %d, want 403", i, rr.Code)
		}
	}
	// two proxies in front: the address is the second entry from the right
	r2 := httptest.NewRequest(http.MethodGet, "https://vahy.example.cz/", nil)
	r2.Header.Set("X-Forwarded-For", "9.9.9.9, 1.2.3.4, 10.0.0.2")
	if got := clientIP(r2, 2); got != "1.2.3.4" {
		t.Fatalf("clientIP with 2 proxies = %q", got)
	}
}

// A scale token must not be able to store more than what the scale could have buffered.
func TestIngestBackfillFloor(t *testing.T) {
	env := newTestEnv(t)
	cookies := env.registerAndLogin("floor@example.cz", "heslo-floor-1234")
	rr := env.doJSON(http.MethodPost, "/api/v1/scales", map[string]string{"name": "A"}, cookies, nil)
	var sc struct{ ID, Token string }
	_ = json.Unmarshal(rr.Body.Bytes(), &sc)
	body := map[string]any{"scale": sc.ID, "readings": []map[string]any{{"age": 600, "kg": 20.0}, {"age": 40 * 86400, "kg": 20.0}}}
	rr = env.doJSON(http.MethodPost, "/api/v1/ingest", body, nil, map[string]string{"Authorization": "Bearer " + sc.Token})
	var out struct{ Stored int }
	_ = json.Unmarshal(rr.Body.Bytes(), &out)
	if rr.Code != http.StatusOK || out.Stored != 1 {
		t.Fatalf("ingest: %d %s, want 200 with stored=1", rr.Code, rr.Body.String())
	}
}

func decodeAs[T any](t *testing.T, rr *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rr.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %s: %v", rr.Body.String(), err)
	}
	return v
}

func TestApiaryCRUDAndScaleAssignment(t *testing.T) {
	env := newTestEnv(t)
	cookies := env.registerAndLogin("stanoviste@example.cz", "heslo-stanoviste-1")

	rr := env.doJSON(http.MethodPost, "/api/v1/apiaries", map[string]any{"name": "  Za stodolou ", "lat": 49.12345678, "lon": 16.5}, cookies, nil)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create apiary: %d %s", rr.Code, rr.Body.String())
	}
	ap := decodeAs[apiaryJSON](t, rr)
	if ap.Name != "Za stodolou" || ap.Lat == nil || *ap.Lat != 49.123457 || ap.Lon == nil || *ap.Lon != 16.5 {
		t.Fatalf("created apiary = %+v", ap)
	}
	apPath := "/api/v1/apiaries/" + strconv.FormatInt(ap.ID, 10)

	rr = env.doJSON(http.MethodPost, "/api/v1/scales", map[string]any{"name": "Úl 1", "apiary_id": ap.ID}, cookies, nil)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create scale with apiary: %d %s", rr.Code, rr.Body.String())
	}
	sc := decodeAs[createdScaleResp](t, rr)

	list := decodeAs[[]scaleSummary](t, env.doJSON(http.MethodGet, "/api/v1/scales", nil, cookies, nil))
	if len(list) != 1 || list[0].Apiary == nil || list[0].Apiary.ID != ap.ID || *list[0].Apiary.Lat != 49.123457 {
		t.Fatalf("scale list apiary = %+v", list)
	}

	// rename only: coordinates stay
	rr = env.doJSON(http.MethodPatch, apPath, map[string]any{"name": "Sad"}, cookies, nil)
	if got := decodeAs[apiaryJSON](t, rr); rr.Code != http.StatusOK || got.Name != "Sad" || got.Lat == nil {
		t.Fatalf("rename apiary: %d %s", rr.Code, rr.Body.String())
	}
	// explicit nulls remove the coordinates
	rr = env.doJSON(http.MethodPatch, apPath, map[string]any{"lat": nil, "lon": nil}, cookies, nil)
	if got := decodeAs[apiaryJSON](t, rr); rr.Code != http.StatusOK || got.Lat != nil || got.Lon != nil || got.Name != "Sad" {
		t.Fatalf("clear coords: %d %s", rr.Code, rr.Body.String())
	}
	if got := decodeAs[[]apiaryJSON](t, env.doJSON(http.MethodGet, "/api/v1/apiaries", nil, cookies, nil)); len(got) != 1 || got[0].Lat != nil {
		t.Fatalf("list apiaries = %+v", got)
	}

	// unassign and reassign via scale PATCH
	rr = env.doJSON(http.MethodPatch, "/api/v1/scales/"+sc.ID, map[string]any{"apiary_id": nil}, cookies, nil)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"apiary":null`) {
		t.Fatalf("unassign: %d %s", rr.Code, rr.Body.String())
	}
	rr = env.doJSON(http.MethodPatch, "/api/v1/scales/"+sc.ID, map[string]any{"apiary_id": ap.ID}, cookies, nil)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"name":"Sad"`) {
		t.Fatalf("reassign: %d %s", rr.Code, rr.Body.String())
	}
	// a PATCH without apiary_id keeps it
	env.doJSON(http.MethodPatch, "/api/v1/scales/"+sc.ID, map[string]any{"name": "Úl 2"}, cookies, nil)

	// delete the apiary: the scale stays, unassigned
	if rr = env.doJSON(http.MethodDelete, apPath, nil, cookies, nil); rr.Code != http.StatusOK {
		t.Fatalf("delete apiary: %d %s", rr.Code, rr.Body.String())
	}
	list = decodeAs[[]scaleSummary](t, env.doJSON(http.MethodGet, "/api/v1/scales", nil, cookies, nil))
	if len(list) != 1 || list[0].Apiary != nil || list[0].Name != "Úl 2" {
		t.Fatalf("after apiary delete: %+v", list)
	}
	if rr = env.doJSON(http.MethodDelete, apPath, nil, cookies, nil); rr.Code != http.StatusNotFound {
		t.Fatalf("second delete: %d, want 404", rr.Code)
	}
}

type createdScaleResp struct{ ID, Token string }

func TestApiaryValidation(t *testing.T) {
	env := newTestEnv(t)
	cookies := env.registerAndLogin("validace@example.cz", "heslo-validace-1")

	bad := []map[string]any{
		{"name": "   "},
		{"name": strings.Repeat("ř", 81)},
		{"name": "A", "lat": 91.0, "lon": 10.0},
		{"name": "A", "lat": 10.0, "lon": -180.5},
		{"name": "A", "lat": 10.0},
		{"name": "A", "lat": nil, "lon": 10.0},
		{"name": "A", "lat": "49", "lon": 16},
	}
	for _, b := range bad {
		if rr := env.doJSON(http.MethodPost, "/api/v1/apiaries", b, cookies, nil); rr.Code != http.StatusBadRequest {
			t.Errorf("create %v: %d, want 400 (%s)", b, rr.Code, rr.Body.String())
		}
	}
	if rr := env.doJSON(http.MethodPost, "/api/v1/apiaries", map[string]any{"name": strings.Repeat("ř", 80), "lat": -90, "lon": 180}, cookies, nil); rr.Code != http.StatusCreated {
		t.Fatalf("boundary values: %d %s", rr.Code, rr.Body.String())
	}
	ap := decodeAs[[]apiaryJSON](t, env.doJSON(http.MethodGet, "/api/v1/apiaries", nil, cookies, nil))[0]
	apPath := "/api/v1/apiaries/" + strconv.FormatInt(ap.ID, 10)
	for _, b := range []map[string]any{{"lat": 10.0}, {"lat": 100.0, "lon": 1.0}, {"name": ""}} {
		if rr := env.doJSON(http.MethodPatch, apPath, b, cookies, nil); rr.Code != http.StatusBadRequest {
			t.Errorf("patch %v: %d, want 400", b, rr.Code)
		}
	}
	if rr := env.doJSON(http.MethodPatch, "/api/v1/apiaries/abc", map[string]any{"name": "X"}, cookies, nil); rr.Code != http.StatusNotFound {
		t.Errorf("patch non-numeric id: %d, want 404", rr.Code)
	}
	if rr := env.doJSON(http.MethodPost, "/api/v1/scales", map[string]any{"name": "X", "apiary_id": 999999}, cookies, nil); rr.Code != http.StatusNotFound {
		t.Errorf("create scale with unknown apiary: %d, want 404", rr.Code)
	}

	for i := 1; i < maxApiariesPerUser; i++ {
		if rr := env.doJSON(http.MethodPost, "/api/v1/apiaries", map[string]any{"name": "S" + strconv.Itoa(i)}, cookies, nil); rr.Code != http.StatusCreated {
			t.Fatalf("create apiary %d: %d", i, rr.Code)
		}
	}
	if rr := env.doJSON(http.MethodPost, "/api/v1/apiaries", map[string]any{"name": "Navíc"}, cookies, nil); rr.Code != http.StatusForbidden {
		t.Fatalf("over the cap: %d, want 403", rr.Code)
	}
}

func TestApiaryCrossUserIsolation(t *testing.T) {
	env := newTestEnv(t)
	cookiesA := env.registerAndLogin("vcelara@example.cz", "heslo-vcelare-a1")
	cookiesB := env.registerAndLogin("vcelarb@example.cz", "heslo-vcelare-b1")

	apA := decodeAs[apiaryJSON](t, env.doJSON(http.MethodPost, "/api/v1/apiaries", map[string]any{"name": "Tajné místo", "lat": 50.1, "lon": 14.4}, cookiesA, nil))
	pathA := "/api/v1/apiaries/" + strconv.FormatInt(apA.ID, 10)

	if got := decodeAs[[]apiaryJSON](t, env.doJSON(http.MethodGet, "/api/v1/apiaries", nil, cookiesB, nil)); len(got) != 0 {
		t.Fatalf("B sees A's apiaries: %+v", got)
	}
	if rr := env.doJSON(http.MethodPatch, pathA, map[string]any{"name": "Hack", "lat": nil, "lon": nil}, cookiesB, nil); rr.Code != http.StatusNotFound {
		t.Errorf("B patch A's apiary: %d, want 404", rr.Code)
	}
	if rr := env.doJSON(http.MethodDelete, pathA, nil, cookiesB, nil); rr.Code != http.StatusNotFound {
		t.Errorf("B delete A's apiary: %d, want 404", rr.Code)
	}
	if rr := env.doJSON(http.MethodPost, "/api/v1/scales", map[string]any{"name": "B1", "apiary_id": apA.ID}, cookiesB, nil); rr.Code != http.StatusNotFound {
		t.Errorf("B create scale in A's apiary: %d, want 404", rr.Code)
	}
	scB := decodeAs[createdScaleResp](t, env.doJSON(http.MethodPost, "/api/v1/scales", map[string]any{"name": "B2"}, cookiesB, nil))
	if rr := env.doJSON(http.MethodPatch, "/api/v1/scales/"+scB.ID, map[string]any{"apiary_id": apA.ID}, cookiesB, nil); rr.Code != http.StatusNotFound {
		t.Errorf("B attach A's apiary: %d, want 404", rr.Code)
	}
	if rr := env.doJSON(http.MethodGet, "/api/v1/scales", nil, cookiesB, nil); strings.Contains(rr.Body.String(), "Tajné") || strings.Contains(rr.Body.String(), "50.1") {
		t.Errorf("B's scale list leaks A's apiary: %s", rr.Body.String())
	}

	got := decodeAs[[]apiaryJSON](t, env.doJSON(http.MethodGet, "/api/v1/apiaries", nil, cookiesA, nil))
	if len(got) != 1 || got[0].Name != "Tajné místo" || got[0].Lat == nil {
		t.Fatalf("A's apiary changed: %+v", got)
	}
}

func TestPublicShareHidesApiaryCoordinates(t *testing.T) {
	env := newTestEnv(t)
	cookies := env.registerAndLogin("verejne@example.cz", "heslo-verejne-12")
	ap := decodeAs[apiaryJSON](t, env.doJSON(http.MethodPost, "/api/v1/apiaries", map[string]any{"name": "Louka", "lat": 49.987654, "lon": 15.123456}, cookies, nil))
	sc := decodeAs[createdScaleResp](t, env.doJSON(http.MethodPost, "/api/v1/scales", map[string]any{"name": "Sdílený", "apiary_id": ap.ID}, cookies, nil))
	rr := env.doJSON(http.MethodPatch, "/api/v1/scales/"+sc.ID, map[string]any{"shared": true}, cookies, nil)
	share := decodeAs[struct {
		ShareID string `json:"share_id"`
	}](t, rr).ShareID

	for _, p := range []string{"/api/v1/public/" + share, "/api/v1/public/" + share + "/series"} {
		rr = env.doJSON(http.MethodGet, p, nil, nil, nil)
		body := rr.Body.String()
		if rr.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", p, rr.Code, body)
		}
		for _, leak := range []string{"lat", "lon", "apiary", "49.98", "15.12"} {
			if strings.Contains(body, leak) {
				t.Errorf("%s leaks %q: %s", p, leak, body)
			}
		}
	}
	pub := decodeAs[map[string]any](t, env.doJSON(http.MethodGet, "/api/v1/public/"+share, nil, nil, nil))
	if pub["location"] != "Louka" {
		t.Errorf("public location = %v, want the apiary name", pub["location"])
	}
}

func TestMigrateLocationToApiaries(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite", "file:"+dbPath)
	if err != nil {
		t.Fatal(err)
	}
	// the schema before apiaries existed
	for _, q := range []string{
		`CREATE TABLE users(id INTEGER PRIMARY KEY AUTOINCREMENT, email TEXT NOT NULL UNIQUE COLLATE NOCASE, pw_hash TEXT NOT NULL, verified_at INTEGER, created_at INTEGER NOT NULL)`,
		`CREATE TABLE scales(id TEXT PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, name TEXT NOT NULL,
			location TEXT NOT NULL DEFAULT '', token_hash TEXT NOT NULL UNIQUE, share_id TEXT UNIQUE, created_at INTEGER NOT NULL,
			last_seen INTEGER, fw TEXT, mac TEXT, rssi INTEGER, fails INTEGER)`,
		`INSERT INTO users(id, email, pw_hash, created_at) VALUES (1, 'a@x.cz', 'h', 1), (2, 'b@x.cz', 'h', 1)`,
		`INSERT INTO scales(id, user_id, name, location, token_hash, created_at) VALUES
			('s1', 1, 'Úl 1', 'Zahrada', 't1', 1), ('s2', 1, 'Úl 2', ' Zahrada ', 't2', 2),
			('s3', 1, 'Úl 3', 'Les', 't3', 3), ('s4', 1, 'Úl 4', '', 't4', 4), ('s5', 2, 'Úl 5', 'Zahrada', 't5', 5)`,
	} {
		if _, err := old.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	_ = old.Close()

	check := func() {
		db, err := openDB(dbPath)
		if err != nil {
			t.Fatalf("openDB: %v", err)
		}
		defer db.Close()
		var n int
		_ = db.QueryRow(`SELECT COUNT(*) FROM apiaries`).Scan(&n)
		if n != 3 {
			t.Fatalf("apiaries = %d, want 3 (Zahrada+Les for user 1, Zahrada for user 2)", n)
		}
		rows, _ := db.Query(`SELECT s.id, s.location, COALESCE(a.name, ''), COALESCE(a.user_id, 0) FROM scales s LEFT JOIN apiaries a ON a.id = s.apiary_id ORDER BY s.id`)
		defer rows.Close()
		want := map[string][2]string{"s1": {"Zahrada", "1"}, "s2": {"Zahrada", "1"}, "s3": {"Les", "1"}, "s4": {"", "0"}, "s5": {"Zahrada", "2"}}
		for rows.Next() {
			var id, loc, name string
			var uid int
			_ = rows.Scan(&id, &loc, &name, &uid)
			if w := want[id]; w[0] != name || w[1] != strconv.Itoa(uid) {
				t.Errorf("scale %s: apiary %q of user %d, want %v", id, name, uid, w)
			}
			if id == "s1" && loc != "Zahrada" {
				t.Errorf("old location column lost: %q", loc)
			}
		}
		var same int
		_ = db.QueryRow(`SELECT COUNT(DISTINCT apiary_id) FROM scales WHERE id IN ('s1','s2')`).Scan(&same)
		if same != 1 {
			t.Errorf("s1 and s2 should share one apiary")
		}
	}
	check()
	check() // second start must not migrate again
}
