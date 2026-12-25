package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMailBudget(t *testing.T) {
	env := newTestEnv(t)
	m := env.app.mailer
	register := func(i int) int {
		// a new client address each time, only the daily budget is tested
		env.app.limiter = newRateLimiter(env.app.now)
		return env.doJSON("POST", "/api/v1/auth/register", map[string]string{"email": fmt.Sprintf("u%d@example.cz", i)}, nil, nil).Code
	}
	operatorMails := func() (n int) {
		m.wg.Wait()
		env.mailMu.Lock()
		defer env.mailMu.Unlock()
		for _, mail := range env.mails {
			if mail.To[0] == "spravce@example.cz" {
				n++
			}
		}
		return n
	}
	env.registerAndLogin("majitel@example.cz", "heslo-majitele-1") // 1
	for i := 2; i < 50; i++ {
		register(i)
		m.wg.Wait()
	}
	if n := operatorMails(); n != 0 {
		t.Fatalf("warned after 49 mails (%d)", n)
	}
	for i := 50; i < 69; i++ { // 50th mail, then the warning itself counts too
		if code := register(i); code != http.StatusOK {
			t.Fatalf("mail %d: %d", i, code)
		}
		m.wg.Wait()
	}
	if n := operatorMails(); n != 1 {
		t.Fatalf("operator got %d warnings, want 1", n)
	}
	register(69)
	m.wg.Wait()
	if code := register(70); code != http.StatusServiceUnavailable {
		t.Fatalf("sign-up over 70 mails: %d, want 503", code)
	}
	before := env.mailCount()
	if code := env.doJSON("POST", "/api/v1/auth/forgot", map[string]string{"email": "majitel@example.cz"}, nil, nil).Code; code != http.StatusOK {
		t.Fatalf("reset after sign-ups ran out: %d", code)
	}
	if env.mailCount() != before+1 {
		t.Fatal("reset mail was not sent")
	}
	env.now = env.now.Add(24 * time.Hour)
	if code := register(71); code != http.StatusOK {
		t.Fatalf("next day: %d", code)
	}
}

// The provider's own count wins, e.g. after a restart of the server.
func TestMailBudgetFromProvider(t *testing.T) {
	env := newTestEnv(t)
	resp := &http.Response{Header: http.Header{"X-Resend-Daily-Quota": {"99"}}}
	env.app.mailer.count(resp)
	if env.app.mailer.hasRoom("verify") || env.app.mailer.used != 100 { // 99 and the warning
		t.Fatalf("used %d", env.app.mailer.used)
	}
}

func TestMailboxKeyAndAddress(t *testing.T) {
	for in, want := range map[string]string{
		"jan.novak+vahy@gmail.com": "jannovak@gmail.com", "jannovak@googlemail.com": "jannovak@gmail.com",
		"jan.novak+a@seznam.cz": "jan.novak@seznam.cz", "+a@seznam.cz": "+a@seznam.cz",
	} {
		if got := mailboxKey(in); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
	for in, want := range map[string]bool{"a1<obet@example.cz>": false, "obet@example.cz": true, "jan.o'neil+x@example.cz": true, "(x)obet@example.cz": false, "včelař@example.cz": true} {
		if validEmail(in) != want {
			t.Errorf("validEmail(%s) = %v", in, !want)
		}
	}
}

// A stranger guessing the password must not lock out a browser the owner has used.
func TestKnownBrowserIsNotLockedOut(t *testing.T) {
	env := newTestEnv(t)
	cookies := env.registerAndLogin("majitel@example.cz", "heslo-majitele-1")
	login := func(pw, ip string, cookies []*http.Cookie) int {
		req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(`{"email":"majitel@example.cz","password":"`+pw+`"}`))
		req.RemoteAddr = ip + ":1"
		req.Header.Set("Content-Type", "application/json")
		for _, c := range cookies {
			req.AddCookie(c)
		}
		rr := httptest.NewRecorder()
		env.handler.ServeHTTP(rr, req)
		return rr.Code
	}
	for i := range 25 {
		login("spatne-heslo-1", fmt.Sprintf("198.51.100.%d", i), nil)
	}
	if code := login("heslo-majitele-1", "203.0.113.1", nil); code != http.StatusTooManyRequests {
		t.Fatalf("unknown browser: %d, want 429", code)
	}
	if code := login("heslo-majitele-1", "203.0.113.2", cookies); code != http.StatusOK {
		t.Fatalf("known browser: %d, want 200", code)
	}
	// the cookie of one account gives nothing on another one
	req := httptest.NewRequest("POST", "/", nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	if _, ok := env.app.knownDevice(req, "jiny@example.cz"); ok {
		t.Fatal("device cookie accepted for another account")
	}
}

func TestResetEndsGoogleLinkAndRunningLogin(t *testing.T) {
	env := newTestEnv(t)
	env.registerAndLogin("majitel@example.cz", "heslo-majitele-1")
	var id int64
	var oldHash string
	if err := env.app.db.QueryRow(`UPDATE users SET google_sub = 'utocnik' RETURNING id, pw_hash`).Scan(&id, &oldHash); err != nil {
		t.Fatal(err)
	}
	env.doJSON("POST", "/api/v1/auth/forgot", map[string]string{"email": "majitel@example.cz"}, nil, nil)
	token := extractTokenFromMail(t, env.lastMail().Text)
	if rr := env.doJSON("POST", "/api/v1/auth/reset", map[string]string{"token": token, "password": "nove-heslo-123"}, nil, nil); rr.Code != http.StatusOK {
		t.Fatal(rr.Code, rr.Body)
	}
	var linked int
	if err := env.app.db.QueryRow(`SELECT COUNT(*) FROM users WHERE google_sub IS NOT NULL`).Scan(&linked); err != nil || linked != 0 {
		t.Fatal("Google link survived the reset", err)
	}
	// a login that checked the old password just before the reset
	rr := httptest.NewRecorder()
	if env.app.startSession(rr, httptest.NewRequest("POST", "/", nil), id, oldHash) || rr.Code != http.StatusUnauthorized {
		t.Fatalf("session made with the old password: %d", rr.Code)
	}
}

func TestRequestLimits(t *testing.T) {
	env := newTestEnv(t)
	do := func(method, target, ip string, headers ...string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, target, nil)
		req.RemoteAddr = "[" + ip + "]:1"
		for i := 0; i < len(headers); i += 2 {
			req.Header.Set(headers[i], headers[i+1])
		}
		rr := httptest.NewRecorder()
		env.handler.ServeHTTP(rr, req)
		return rr
	}
	for range 60 {
		do("HEAD", "/api/v1/public/x/series", "2001:db8::1")
	}
	if code := do("GET", "/api/v1/public/x/series", "2001:db8::1").Code; code != http.StatusTooManyRequests {
		t.Errorf("HEAD not counted: %d", code)
	}
	// many /64 networks of one /48
	for i := range 600 {
		do("GET", "/api/v1/public/x/series", fmt.Sprintf("2001:db8:1:%x::1", i))
	}
	if code := do("GET", "/api/v1/public/x/series", "2001:db8:1:ffff::1").Code; code != http.StatusTooManyRequests {
		t.Errorf("/48 not limited: %d", code)
	}
	if code := do("GET", "/api/v1/public/x/series", "2001:db8:2::1").Code; code != http.StatusNotFound {
		t.Errorf("another /48: %d", code)
	}
	if code := do("GET", "/api/v1/scales", "2001:db8:3::1", "Sec-Fetch-Site", "cross-site").Code; code != http.StatusForbidden {
		t.Errorf("cross-site read: %d", code)
	}
	if code := do("GET", "/api/v1/auth/google/callback", "2001:db8:3::1", "Sec-Fetch-Site", "cross-site", "Sec-Fetch-Mode", "navigate").Code; code == http.StatusForbidden {
		t.Error("return from Google refused")
	}
	for p, framed := range map[string]bool{"/embed/abc": true, "/app/vaha/..%2F..%2F..%2Fembed%2Fx": false, "/s/..%2Fembed%2Fx": false} {
		if got := strings.Contains(do("GET", "https://vahy.example.cz"+p, "2001:db8:4::1").Header().Get("Content-Security-Policy"), "frame-ancestors *"); got != framed {
			t.Errorf("%s: framing allowed = %v", p, got)
		}
	}

	rl := newRateLimiter(env.app.now)
	for i := range maxRateBuckets + 10 {
		if !rl.allow(fmt.Sprintf("api:%d", i), 1, time.Hour) {
			t.Fatal("new client refused when the table is full")
		}
	}
	if n := len(rl.tables["api"]); n != maxRateBuckets {
		t.Errorf("table has %d entries", n)
	}
}

func TestWeatherIsNotAskedTwice(t *testing.T) {
	env := newTestEnv(t)
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits++; http.NotFound(w, r) }))
	defer srv.Close()
	env.app.cfg.WeatherURL = srv.URL
	env.app.weather.pause = 0
	fill := func() int {
		hits = 0
		if err := env.app.backfillWeather(context.Background(), "near", env.now.Unix()-10*86400); err != nil {
			t.Fatal(err)
		}
		return hits
	}
	first, second := fill(), fill()
	env.now = env.now.Add(7 * time.Hour)
	if later := fill(); first == 0 || second != 0 || later != first {
		t.Errorf("downloads: %d, %d, after 7 h %d", first, second, later)
	}
	// only a real move asks for a sync
	cookies := env.registerAndLogin("a@example.cz", "heslo-majitele-1")
	id := decodeAs[apiaryJSON](t, env.doJSON("POST", "/api/v1/apiaries", map[string]any{"name": "A", "lat": 49.0, "lon": 14.4}, cookies, nil)).ID
	<-env.app.weather.kick
	patch := func(lat float64) int {
		env.doJSON("PATCH", fmt.Sprintf("/api/v1/apiaries/%d", id), map[string]any{"name": "B", "lat": lat, "lon": 14.4}, cookies, nil)
		return len(env.app.weather.kick)
	}
	if patch(49.0) != 0 || patch(49.1) != 1 {
		t.Error("sync asked for without a move, or not after one")
	}
}

func TestBusyLoginDoesNotBlockReset(t *testing.T) {
	env := newTestEnv(t)
	argonWait = 10 * time.Millisecond
	defer func() { argonWait = 5 * time.Second }()
	for range cap(env.app.argonSem) {
		env.app.argonSem <- struct{}{}
	}
	if code := env.doJSON("POST", "/api/v1/auth/login", map[string]string{"email": "x@example.cz", "password": "spatne-heslo-1"}, nil, nil).Code; code != http.StatusServiceUnavailable {
		t.Errorf("login: %d, want 503", code)
	}
	if _, err := env.app.hashPassword(context.Background(), "nove-heslo-123"); err != nil {
		t.Error(err)
	}
}

// A company address may have a new owner; a Gmail address never does.
func TestGoogleLinkEndsOldAccessOfCompanyAddress(t *testing.T) {
	env := newTestEnv(t)
	for email, kept := range map[string]bool{"jan@firma.example": false, "jan@gmail.com": true} {
		cookies := env.registerAndLogin(email, "heslo-majitele-1")
		if _, err := env.app.googleUser(context.Background(), googleClaims{Sub: "g-" + email, Email: email, EmailVerified: true, HD: "firma.example"}); err != nil {
			t.Fatal(err)
		}
		code := env.doJSON("GET", "/api/v1/me", nil, cookies, nil).Code
		var hasPassword bool
		if err := env.app.db.QueryRow(`SELECT pw_hash <> '' FROM users WHERE email = ?`, email).Scan(&hasPassword); err != nil {
			t.Fatal(err)
		}
		if (code == http.StatusOK) != kept || hasPassword != kept {
			t.Errorf("%s: old session %d, password kept %v", email, code, hasPassword)
		}
	}
}

func TestStats(t *testing.T) {
	env := newTestEnv(t)
	get := func(h http.Handler, p string) *httptest.ResponseRecorder {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("GET", "https://vahy.example.cz"+p, nil))
		return rr
	}
	if rr := get(env.handler, "/stats.js"); rr.Code != http.StatusOK || rr.Body.Len() != 0 {
		t.Errorf("not configured: %d, %d bytes", rr.Code, rr.Body.Len())
	}
	env.app.cfg.UmamiURL, env.app.cfg.UmamiWebsiteID = "https://umami.example.cz", "id-1"
	h := env.app.routes()
	if body := get(h, "/stats.js").Body.String(); !strings.Contains(body, `"https://umami.example.cz" + '/api/send'`) || !strings.Contains(body, `website: "id-1"`) {
		t.Error(body)
	}
	if csp := get(h, "/").Header().Get("Content-Security-Policy"); !strings.Contains(csp, "connect-src 'self' https://umami.example.cz;") {
		t.Error(csp)
	}
	for in, want := range map[string]bool{"https://umami.example.cz/": true, "https://x.cz; script-src *": false, "umami.example.cz": false, "https://x.cz/path": false} {
		if _, ok := umamiOrigin(in); ok != want {
			t.Errorf("%s: %v", in, ok)
		}
	}
}
