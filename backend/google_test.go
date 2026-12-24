package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type googleTest struct {
	*testEnv
	claims map[string]any // what "Google" answers; nonce and exp are filled in
}

func newGoogleTest(t *testing.T) *googleTest {
	g := &googleTest{testEnv: newTestEnv(t)}
	var nonce string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("client_secret") != "gsecret" || r.Form.Get("code_verifier") == "" ||
			r.Form.Get("redirect_uri") != "https://vahy.example.cz/api/v1/auth/google/callback" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
			return
		}
		nonce = strings.TrimPrefix(r.Form.Get("code"), "code-")
		c := map[string]any{"iss": "https://accounts.google.com", "aud": "gid", "exp": g.now.Unix() + 60, "nonce": nonce, "email_verified": true}
		for k, v := range g.claims {
			c[k] = v
		}
		raw, _ := json.Marshal(c)
		_ = json.NewEncoder(w).Encode(map[string]string{"id_token": "h." + base64.RawURLEncoding.EncodeToString(raw) + ".s"})
	}))
	t.Cleanup(srv.Close)
	g.app.cfg.GoogleClientID, g.app.cfg.GoogleClientSecret, g.app.cfg.GoogleTokenURL = "gid", "gsecret", srv.URL
	return g
}

// signIn runs the whole round trip and returns where it ends and the session cookies.
func (g *googleTest) signIn(query string, claims map[string]any) (string, []*http.Cookie) {
	g.t.Helper()
	g.claims = claims
	rr := g.doJSON(http.MethodGet, "/api/v1/auth/google"+query, nil, nil, nil)
	loc, err := url.Parse(rr.Header().Get("Location"))
	if rr.Code != http.StatusFound || err != nil || loc.Host != "accounts.google.com" {
		g.t.Fatalf("start: %d %s", rr.Code, rr.Header().Get("Location"))
	}
	q := loc.Query()
	back := url.Values{"state": {q.Get("state")}, "code": {"code-" + q.Get("nonce")}}
	rr = g.doJSON(http.MethodGet, "/api/v1/auth/google/callback?"+back.Encode(), nil, rr.Result().Cookies(), nil)
	var session []*http.Cookie
	for _, c := range rr.Result().Cookies() {
		if c.Name == sessionCookieName {
			session = append(session, c)
		}
	}
	return rr.Header().Get("Location"), session
}

func (g *googleTest) email(cookies []*http.Cookie) string {
	g.t.Helper()
	return decodeAs[struct{ Email string }](g.t, g.doJSON(http.MethodGet, "/api/v1/me", nil, cookies, nil)).Email
}

func TestGoogleSignInCreatesAccount(t *testing.T) {
	g := newGoogleTest(t)
	to, s := g.signIn("?dal=/flash/", map[string]any{"sub": "1", "email": "Novy@Gmail.com"})
	if to != "/flash/" || g.email(s) != "novy@gmail.com" {
		t.Fatalf("to %q email %q", to, g.email(s))
	}
	// the Google id decides, even when the address at Google changes
	to, s = g.signIn("?dal=https://zly.example/", map[string]any{"sub": "1", "email": "jiny@gmail.com"})
	if to != "/app" || g.email(s) != "novy@gmail.com" {
		t.Fatalf("second sign-in: to %q email %q", to, g.email(s))
	}
	// no password: signing in with one is refused, deleting the account works without it
	if rr := g.doJSON(http.MethodPost, "/api/v1/auth/login", map[string]string{"email": "novy@gmail.com", "password": ""}, nil, nil); rr.Code != http.StatusUnauthorized {
		t.Fatalf("password login: %d", rr.Code)
	}
	if rr := g.doJSON(http.MethodPost, "/api/v1/me/delete", map[string]string{}, s, nil); rr.Code != http.StatusOK {
		t.Fatalf("delete: %d %s", rr.Code, rr.Body.String())
	}
}

func TestGoogleSignInExistingAccount(t *testing.T) {
	g := newGoogleTest(t)
	g.registerAndLogin("stary@gmail.com", "heslo-stary-123")
	g.registerAndLogin("stary@example.cz", "heslo-stary-123")
	if to, s := g.signIn("", map[string]any{"sub": "1", "email": "stary@gmail.com"}); to != "/app" || g.email(s) != "stary@gmail.com" {
		t.Fatalf("gmail account not linked: %q", to)
	}
	for name, c := range map[string]map[string]any{
		"address Google does not host": {"sub": "2", "email": "stary@example.cz"},
		"second Google account":        {"sub": "3", "email": "stary@gmail.com"},
	} {
		if to, s := g.signIn("", c); to != "/prihlaseni/?chyba=google-heslo" || len(s) != 0 {
			t.Errorf("%s: %q, %d session cookies", name, to, len(s))
		}
	}
}

func TestGoogleSignInEnglish(t *testing.T) {
	g := newGoogleTest(t)
	for _, page := range []string{"/en/app", "/en/flash/"} {
		if to, s := g.signIn("?dal="+page, map[string]any{"sub": "1", "email": "new@gmail.com"}); to != page || len(s) == 0 {
			t.Errorf("%s: ended at %q", page, to)
		}
	}
	if to, _ := g.signIn("?dal=/en/app", map[string]any{"sub": ""}); to != "/en/login/?chyba=google" {
		t.Errorf("failed sign-in ended at %q", to)
	}
}

func TestGoogleSignInRejects(t *testing.T) {
	g := newGoogleTest(t)
	for name, bad := range map[string]map[string]any{
		"unverified": {"email_verified": false}, "issuer": {"iss": "https://zly.example"}, "audience": {"aud": "other"},
		"expired": {"exp": 1}, "nonce": {"nonce": "x"}, "no sub": {"sub": ""},
	} {
		c := map[string]any{"sub": "9", "email": "kdo@gmail.com"}
		for k, v := range bad {
			c[k] = v
		}
		if to, s := g.signIn("", c); to != "/prihlaseni/?chyba=google" || len(s) != 0 {
			t.Errorf("%s accepted: %q", name, to)
		}
	}
	// a callback from another browser (no cookie), or with a wrong state
	start := g.doJSON(http.MethodGet, "/api/v1/auth/google", nil, nil, nil)
	for _, cookies := range [][]*http.Cookie{nil, start.Result().Cookies()} {
		rr := g.doJSON(http.MethodGet, "/api/v1/auth/google/callback?state=x&code=y", nil, cookies, nil)
		if rr.Header().Get("Location") != "/prihlaseni/?chyba=google" {
			t.Errorf("forged callback: %d %q", rr.Code, rr.Header().Get("Location"))
		}
	}
	g.app.cfg.GoogleClientID = ""
	if rr := g.doJSON(http.MethodGet, "/api/v1/auth/google", nil, nil, nil); rr.Code != http.StatusNotFound {
		t.Errorf("disabled: %d", rr.Code)
	}
}
