package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Sign-in with Google: OpenID Connect authorization code flow with PKCE.

const (
	googleCookieName = "uv_google"
	googleCookiePath = "/api/v1/auth/google"
	googleAuthURL    = "https://accounts.google.com/o/oauth2/v2/auth"
)

// The only pages a sign-in may return to. The first one is the default.
var googleReturnPages = []string{"/app", "/flash/", "/en/app", "/en/flash/"}

var errGoogleUsePassword = errors.New("existing account must sign in with its password")

type googleClaims struct {
	Iss           string `json:"iss"`
	Aud           string `json:"aud"`
	Exp           int64  `json:"exp"`
	Sub           string `json:"sub"`
	Nonce         string `json:"nonce"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	HD            string `json:"hd"`
}

func (c Config) googleEnabled() bool {
	return c.GoogleClientID != "" && c.GoogleClientSecret != ""
}

func (c Config) googleRedirectURL() string {
	return c.PublicURL + googleCookiePath + "/callback"
}

func (a *App) setGoogleCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: googleCookieName, Value: value, Path: googleCookiePath, MaxAge: maxAge,
		HttpOnly: true, Secure: a.cfg.isHTTPS(), SameSite: http.SameSiteLaxMode,
	})
}

func (a *App) handleGoogleStart(w http.ResponseWriter, r *http.Request) {
	if !a.cfg.googleEnabled() {
		writeError(w, http.StatusNotFound, "Přihlášení přes Google není na tomto serveru zapnuté.")
		return
	}
	// One secret per attempt, kept in the browser that started it. State, nonce and the
	// PKCE verifier are derived from it.
	secret, err := randomToken(32)
	if err != nil {
		writeServerError(w, "google generate secret failed", err)
		return
	}
	page := max(0, slices.Index(googleReturnPages, r.URL.Query().Get("dal")))
	a.setGoogleCookie(w, fmt.Sprintf("%s.%d", secret, page), 600)

	challenge := sha256.Sum256([]byte(sha256Hex("pkce:" + secret)))
	q := url.Values{
		"client_id":             {a.cfg.GoogleClientID},
		"redirect_uri":          {a.cfg.googleRedirectURL()},
		"response_type":         {"code"},
		"scope":                 {"openid email"},
		"state":                 {sha256Hex("state:" + secret)},
		"nonce":                 {sha256Hex("nonce:" + secret)},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(challenge[:])},
		"code_challenge_method": {"S256"},
		"prompt":                {"select_account"},
	}
	http.Redirect(w, r, googleAuthURL+"?"+q.Encode(), http.StatusFound)
}

func (a *App) handleGoogleCallback(w http.ResponseWriter, r *http.Request) {
	if !a.cfg.googleEnabled() {
		writeError(w, http.StatusNotFound, "Přihlášení přes Google není na tomto serveru zapnuté.")
		return
	}
	c, err := r.Cookie(googleCookieName)
	a.setGoogleCookie(w, "", -1)
	target, secret := googleReturnPages[0], ""
	if err == nil {
		var page string
		secret, page, _ = strings.Cut(c.Value, ".")
		if i, convErr := strconv.Atoi(page); convErr == nil && i >= 0 && i < len(googleReturnPages) {
			target = googleReturnPages[i]
		}
	}
	fail := func(reason string) {
		login := "/prihlaseni/"
		if strings.HasPrefix(target, "/en/") {
			login = "/en/login/"
		}
		http.Redirect(w, r, login+"?chyba="+reason, http.StatusFound)
	}
	if secret == "" {
		fail("google")
		return
	}
	q := r.URL.Query()
	if subtle.ConstantTimeCompare([]byte(q.Get("state")), []byte(sha256Hex("state:"+secret))) != 1 || q.Get("code") == "" {
		fail("google")
		return
	}

	claims, err := a.googleExchange(r.Context(), q.Get("code"), sha256Hex("pkce:"+secret))
	if err == nil {
		err = a.checkGoogleClaims(claims, sha256Hex("nonce:"+secret))
	}
	if err != nil {
		slog.Error("google sign-in failed", "err", err)
		fail("google")
		return
	}
	userID, err := a.googleUser(r.Context(), claims)
	if errors.Is(err, errGoogleUsePassword) {
		fail("google-heslo")
		return
	}
	if err != nil {
		slog.Error("google account lookup failed", "err", err)
		fail("google")
		return
	}
	if !a.startSession(w, r, userID, "") {
		return
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func (a *App) googleExchange(ctx context.Context, code, verifier string) (googleClaims, error) {
	var claims googleClaims
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"code_verifier": {verifier},
		"client_id":     {a.cfg.GoogleClientID},
		"client_secret": {a.cfg.GoogleClientSecret},
		"redirect_uri":  {a.cfg.googleRedirectURL()},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.cfg.GoogleTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return claims, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return claims, err
	}
	defer resp.Body.Close()
	var body struct {
		IDToken string `json:"id_token"`
		Error   string `json:"error"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&body); err != nil {
		return claims, fmt.Errorf("token response %d: %w", resp.StatusCode, err)
	}
	if resp.StatusCode != http.StatusOK {
		return claims, fmt.Errorf("token response %d: %s", resp.StatusCode, body.Error)
	}
	// The token comes straight from Google over TLS, so its signature need not be checked
	// (OpenID Connect Core 3.1.3.7, point 6).
	parts := strings.Split(body.IDToken, ".")
	if len(parts) != 3 {
		return claims, errors.New("malformed id_token")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return claims, fmt.Errorf("decode id_token: %w", err)
	}
	return claims, json.Unmarshal(raw, &claims)
}

func (a *App) checkGoogleClaims(c googleClaims, nonce string) error {
	switch {
	case c.Iss != "https://accounts.google.com" && c.Iss != "accounts.google.com":
		return errors.New("wrong issuer")
	case c.Aud != a.cfg.GoogleClientID:
		return errors.New("wrong audience")
	case c.Exp <= a.now().Unix():
		return errors.New("expired id_token")
	case subtle.ConstantTimeCompare([]byte(c.Nonce), []byte(nonce)) != 1:
		return errors.New("wrong nonce")
	case c.Sub == "":
		return errors.New("missing sub")
	case !c.EmailVerified || !validEmail(c.Email):
		return errors.New("e-mail not verified")
	}
	return nil
}

// googleUser finds the account by Google's permanent user id, otherwise links or creates
// one by e-mail.
func (a *App) googleUser(ctx context.Context, c googleClaims) (int64, error) {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var id int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM users WHERE google_sub = ?`, c.Sub).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}

	email, now := strings.ToLower(c.Email), a.now().Unix()
	var verifiedAt sql.NullInt64
	var sub sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT id, verified_at, google_sub FROM users WHERE email = ?`, email).Scan(&id, &verifiedAt, &sub)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		res, err := tx.ExecContext(ctx,
			`INSERT INTO users(email, pw_hash, verified_at, created_at, google_sub) VALUES (?, '', ?, ?, ?)`, email, now, now, c.Sub)
		if err != nil {
			return 0, err
		}
		if id, err = res.LastInsertId(); err != nil {
			return 0, err
		}
		return id, tx.Commit()
	case err != nil:
		return 0, err
	}
	// Google vouches for the current owner of a mailbox only for Gmail and Workspace. Any
	// other address was checked once, maybe years ago, so it must not open an account.
	authoritative := strings.HasSuffix(email, "@gmail.com") || c.HD != ""
	if sub.Valid || (verifiedAt.Valid && !authoritative) {
		return 0, errGoogleUsePassword
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE users SET google_sub = ?, verified_at = COALESCE(verified_at, ?) WHERE id = ?`, c.Sub, now, id); err != nil {
		return 0, err
	}
	if !verifiedAt.Valid {
		if _, err := tx.ExecContext(ctx, `DELETE FROM email_tokens WHERE user_id = ?`, id); err != nil {
			return 0, err
		}
	}
	// Unlike a Gmail address, a company address can be given to another person. Whoever had
	// it before must not keep a password or an open session in the account.
	if !strings.HasSuffix(email, "@gmail.com") {
		for _, q := range []string{
			`UPDATE users SET pw_hash = '' WHERE id = ?`, `DELETE FROM sessions WHERE user_id = ?`,
			`DELETE FROM devices WHERE user_id = ?`, `DELETE FROM email_tokens WHERE user_id = ?`,
		} {
			if _, err := tx.ExecContext(ctx, q, id); err != nil {
				return 0, err
			}
		}
	}
	return id, tx.Commit()
}
