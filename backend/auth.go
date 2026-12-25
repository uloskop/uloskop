package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

const (
	sessionCookieName = "uv_session"
	sessionTTL        = 30 * 24 * time.Hour
	deviceCookieName  = "uv_device"
	deviceTTL         = 365 * 24 * time.Hour
	verifyTokenTTL    = 48 * time.Hour
	resetTokenTTL     = time.Hour

	argonTime    = 2
	argonMemory  = 64 * 1024
	argonThreads = 2
	argonSaltLen = 16
	argonKeyLen  = 32

	// Pre-formatted dummy argon2id hash with identical parameters (m=65536,t=2,p=2,
	// 16-byte salt, 32-byte key) for timing equalization on unknown login email.
	dummyArgonHash = "$argon2id$v=19$m=65536,t=2,p=2$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

	loginErrMsg = "Nesprávný e-mail nebo heslo, nebo účet ještě není ověřený."

	busyMsg      = "Server je teď přetížený, zkuste to prosím za chvíli."
	mailLimitMsg = "Dnešní limit e-mailů je vyčerpaný, zkuste to prosím zítra."

	scaleIDAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"
)

var (
	errBusy   = errors.New("too many password checks at once")
	argonWait = 5 * time.Second
)

func randomToken(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func generateScaleID() (string, error) {
	maxIdx := big.NewInt(int64(len(scaleIDAlphabet)))
	var sb strings.Builder
	sb.Grow(5 + 8)
	sb.WriteString("vaha-")
	for i := 0; i < 8; i++ {
		n, err := rand.Int(rand.Reader, maxIdx)
		if err != nil {
			return "", err
		}
		sb.WriteByte(scaleIDAlphabet[n.Int64()])
	}
	return sb.String(), nil
}

func (a *App) hashPassword(ctx context.Context, password string) (string, error) {
	select {
	case a.hashSem <- struct{}{}:
		defer func() { <-a.hashSem }()
	case <-ctx.Done():
		return "", ctx.Err()
	}

	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		argonMemory,
		argonTime,
		argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

func (a *App) verifyPassword(ctx context.Context, password, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false, errors.New("invalid hash format")
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, errors.New("unsupported argon2 version")
	}
	var memory, iterations uint32
	var threads uint8
	for _, kv := range strings.Split(parts[3], ",") {
		pair := strings.SplitN(kv, "=", 2)
		if len(pair) != 2 {
			return false, errors.New("invalid argon2 params")
		}
		v, err := strconv.ParseUint(pair[1], 10, 32)
		if err != nil {
			return false, errors.New("invalid argon2 param value")
		}
		switch pair[0] {
		case "m":
			memory = uint32(v)
		case "t":
			iterations = uint32(v)
		case "p":
			threads = uint8(v)
		default:
			return false, errors.New("unknown argon2 param")
		}
	}
	if memory == 0 || iterations == 0 || threads == 0 {
		return false, errors.New("missing argon2 params")
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, err
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expected) == 0 {
		return false, errors.New("invalid hash bytes")
	}

	select {
	case a.argonSem <- struct{}{}:
		defer func() { <-a.argonSem }()
	case <-time.After(argonWait):
		return false, errBusy
	case <-ctx.Done():
		return false, ctx.Err()
	}

	computed := argon2.IDKey([]byte(password), salt, iterations, memory, threads, uint32(len(expected)))
	return subtle.ConstantTimeCompare(computed, expected) == 1, nil
}

func validEmail(email string) bool {
	if len(email) == 0 || len(email) > 254 {
		return false
	}
	if strings.Count(email, "@") != 1 {
		return false
	}
	at := strings.IndexByte(email, '@')
	if at == 0 || at == len(email)-1 {
		return false
	}
	// refuses forms that mean another address, such as a1<somebody@example.cz>
	if parsed, err := mail.ParseAddress(email); err != nil || parsed.Address != email {
		return false
	}
	for _, r := range email {
		if r <= 0x20 || r == 0x7f || unicode.IsSpace(r) || unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func validPassword(pw string) bool {
	if len(pw) > 800 {
		return false
	}
	n := utf8.RuneCountInString(pw)
	return n >= 10 && n <= 200
}

func (a *App) setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   a.cfg.isHTTPS(),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionTTL.Seconds()),
		Expires:  a.now().Add(sessionTTL),
	})
}

func (a *App) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   a.cfg.isHTTPS(),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}

func (a *App) authenticate(r *http.Request) (int64, string, bool, error) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil || c.Value == "" {
		return 0, "", false, nil
	}
	var (
		userID int64
		email  string
	)
	err = a.db.QueryRowContext(
		r.Context(),
		`SELECT u.id, u.email
		 FROM sessions s
		 JOIN users u ON u.id = s.user_id
		 WHERE s.token_hash = ? AND s.expires_at > ?`,
		sha256Hex(c.Value),
		a.now().Unix(),
	).Scan(&userID, &email)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", false, nil
	}
	if err != nil {
		return 0, "", false, err
	}
	return userID, email, true, nil
}

func (a *App) requireAuth(w http.ResponseWriter, r *http.Request) (int64, string, bool) {
	userID, email, ok, err := a.authenticate(r)
	if err != nil {
		writeServerError(w, "authenticate failed", err)
		return 0, "", false
	}
	if !ok {
		writeError(w, http.StatusUnauthorized, "Nejste přihlášeni.")
		return 0, "", false
	}
	return userID, email, true
}

// Registration only proves control of the mailbox; the password is chosen on the
// verification page. Accepting a password here would let anyone who knows the address
// plant their own password on an account the owner then confirms.
func (a *App) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if herr := decodeJSON(w, r, defaultBodyLimit, &req); herr != nil {
		writeError(w, herr.status, herr.msg)
		return
	}
	if !validEmail(req.Email) {
		writeError(w, http.StatusBadRequest, "Neplatná e-mailová adresa.")
		return
	}
	// Said to everyone alike, before any lookup, so it reveals nothing about the address.
	if !a.mailer.hasRoom("verify") {
		writeError(w, http.StatusServiceUnavailable, mailLimitMsg)
		return
	}
	email, english := strings.ToLower(req.Email), wantsEnglish(r)
	a.inBackground(r, "register", func(ctx context.Context) error { return a.register(ctx, email, english) })
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// inBackground runs work whose duration would tell the caller whether an account exists.
func (a *App) inBackground(r *http.Request, name string, work func(context.Context) error) {
	ctx := context.WithoutCancel(r.Context())
	a.mailer.wg.Add(1)
	go func() {
		defer a.mailer.wg.Done()
		ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		if err := work(ctx); err != nil {
			slog.Error(name+" failed", "err", err)
		}
	}()
}

func (a *App) register(ctx context.Context, email string, english bool) error {
	rawToken, err := randomToken(32)
	if err != nil {
		return err
	}
	now := a.now().Unix()
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var userID int64
	var verifiedAt sql.NullInt64
	err = tx.QueryRowContext(ctx, `SELECT id, verified_at FROM users WHERE email = ?`, email).Scan(&userID, &verifiedAt)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		res, err := tx.ExecContext(ctx, `INSERT INTO users(email, pw_hash, verified_at, created_at) VALUES (?, '', NULL, ?)`, email, now)
		if err != nil {
			return err
		}
		if userID, err = res.LastInsertId(); err != nil {
			return err
		}
	case err != nil:
		return err
	case verifiedAt.Valid:
		return nil // existing account: send nothing
	}

	// One mailbox gets at most 3 of our mails per hour, whoever asks. Checked only here,
	// where a mail would really go out, so that requests for an existing account cannot
	// use up the budget its owner needs for a password reset.
	if !a.mailAllowed(email, "verify") {
		return nil // the deferred rollback drops a just-inserted user
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO email_tokens(token_hash, user_id, kind, expires_at) VALUES (?, ?, 'verify', ?)`,
		sha256Hex(rawToken), userID, now+int64(verifyTokenTTL.Seconds()),
	); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	a.mailer.SendVerification(email, rawToken, english)
	return nil
}

// setPasswordWithToken consumes a single-use e-mail token of the given kind, stores the
// new password, marks the user verified and drops all their sessions. It writes the
// error response itself and reports whether it succeeded.
func (a *App) setPasswordWithToken(w http.ResponseWriter, r *http.Request, kind, badTokenMsg string) (int64, bool) {
	var req struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if herr := decodeJSON(w, r, defaultBodyLimit, &req); herr != nil {
		writeError(w, herr.status, herr.msg)
		return 0, false
	}
	if req.Token == "" {
		writeError(w, http.StatusBadRequest, badTokenMsg)
		return 0, false
	}
	if !validPassword(req.Password) {
		writeError(w, http.StatusBadRequest, "Heslo musí mít 10 až 200 znaků.")
		return 0, false
	}

	ctx := r.Context()
	now := a.now().Unix()
	tokenHash := sha256Hex(req.Token)

	var userID int64
	err := a.db.QueryRowContext(ctx,
		`SELECT user_id FROM email_tokens WHERE token_hash = ? AND kind = ? AND expires_at > ?`,
		tokenHash, kind, now,
	).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusBadRequest, badTokenMsg)
		return 0, false
	}
	if err != nil {
		writeServerError(w, "token lookup failed", err)
		return 0, false
	}

	pwHash, err := a.hashPassword(ctx, req.Password)
	if err != nil {
		writeServerError(w, "hash password failed", err)
		return 0, false
	}

	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		writeServerError(w, "set password begin tx failed", err)
		return 0, false
	}
	defer func() { _ = tx.Rollback() }()

	// The delete is the single-use check: two requests with one token cannot both pass.
	res, err := tx.ExecContext(ctx, `DELETE FROM email_tokens WHERE token_hash = ? AND kind = ? AND expires_at > ?`, tokenHash, kind, now)
	if err != nil {
		writeServerError(w, "token delete failed", err)
		return 0, false
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeError(w, http.StatusBadRequest, badTokenMsg)
		return 0, false
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM email_tokens WHERE user_id = ?`, userID); err != nil {
		writeServerError(w, "token cleanup failed", err)
		return 0, false
	}
	// The mailbox decides who owns the account, so a Google link made before ends too.
	// Google sign-in with a Gmail or Workspace address links itself again.
	if _, err := tx.ExecContext(ctx,
		`UPDATE users SET pw_hash = ?, google_sub = NULL, verified_at = COALESCE(verified_at, ?) WHERE id = ?`, pwHash, now, userID,
	); err != nil {
		writeServerError(w, "set password update failed", err)
		return 0, false
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, userID); err != nil {
		writeServerError(w, "set password delete sessions failed", err)
		return 0, false
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM devices WHERE user_id = ?`, userID); err != nil {
		writeServerError(w, "set password delete devices failed", err)
		return 0, false
	}
	if err := tx.Commit(); err != nil {
		writeServerError(w, "set password commit failed", err)
		return 0, false
	}
	return userID, true
}

// mailAllowed spends the mail budget: 3 per mailbox per hour and the daily total, so
// that sign-up cannot be used to flood strangers or burn the provider quota.
func (a *App) mailAllowed(email, kind string) bool {
	return a.limiter.allow("mail:"+mailboxKey(email), 3, time.Hour) && a.mailer.reserve(kind)
}

// mailboxKey maps the usual aliases of one mailbox (a tag after +, dots at Gmail) to one key.
func mailboxKey(email string) string {
	at := strings.LastIndexByte(email, '@')
	name, domain := email[:at], email[at:]
	if base, _, _ := strings.Cut(name, "+"); base != "" {
		name = base
	}
	if domain == "@gmail.com" || domain == "@googlemail.com" {
		name, domain = strings.ReplaceAll(name, ".", ""), "@gmail.com"
	}
	return name + domain
}

// knownDevice reports whether the browser has a cookie from an earlier sign-in to this account.
func (a *App) knownDevice(r *http.Request, email string) (string, bool) {
	c, err := r.Cookie(deviceCookieName)
	if err != nil || c.Value == "" {
		return "", false
	}
	hash := sha256Hex(c.Value)
	var one int
	err = a.db.QueryRowContext(r.Context(),
		`SELECT 1 FROM devices d JOIN users u ON u.id = d.user_id WHERE d.token_hash = ? AND u.email = ? AND d.expires_at > ?`,
		hash, email, a.now().Unix()).Scan(&one)
	return hash, err == nil
}

// rememberDevice gives the browser its own sign-in attempts, so that a stranger who keeps
// guessing the password cannot lock the owner out. The cookie alone signs nobody in.
func (a *App) rememberDevice(w http.ResponseWriter, r *http.Request, userID int64) {
	token, err := randomToken(32)
	if err == nil {
		if c, cerr := r.Cookie(deviceCookieName); cerr == nil {
			_, _ = a.db.ExecContext(r.Context(), `DELETE FROM devices WHERE token_hash = ?`, sha256Hex(c.Value))
		}
		_, err = a.db.ExecContext(r.Context(), `INSERT INTO devices(token_hash, user_id, expires_at) VALUES (?, ?, ?)`,
			sha256Hex(token), userID, a.now().Add(deviceTTL).Unix())
	}
	if err != nil {
		slog.Error("remember device failed", "err", err) // the sign-in itself still works
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     deviceCookieName,
		Value:    token,
		Path:     "/api/v1/auth/",
		HttpOnly: true,
		Secure:   a.cfg.isHTTPS(),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(deviceTTL.Seconds()),
	})
}

// startSession signs the user in. After a password login pwHash is the hash that was checked:
// if a password reset replaced it meanwhile, no session is made.
func (a *App) startSession(w http.ResponseWriter, r *http.Request, userID int64, pwHash string) bool {
	sessionToken, err := randomToken(32)
	if err != nil {
		writeServerError(w, "generate session token failed", err)
		return false
	}
	now := a.now().Unix()
	res, err := a.db.ExecContext(r.Context(),
		`INSERT INTO sessions(token_hash, user_id, created_at, expires_at)
		 SELECT ?, id, ?, ? FROM users WHERE id = ? AND (? = '' OR pw_hash = ?)`,
		sha256Hex(sessionToken), now, now+int64(sessionTTL.Seconds()), userID, pwHash, pwHash,
	)
	if err != nil {
		writeServerError(w, "insert session failed", err)
		return false
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeError(w, http.StatusUnauthorized, loginErrMsg)
		return false
	}
	a.setSessionCookie(w, sessionToken)
	a.rememberDevice(w, r, userID)
	return true
}

func (a *App) handleVerify(w http.ResponseWriter, r *http.Request) {
	// No session here, like after a password reset: a link is something another person
	// can hand you, and it must not silently sign you in to an account that is theirs.
	userID, ok := a.setPasswordWithToken(w, r, "verify", "Neplatný nebo vypršelý ověřovací odkaz.")
	if !ok {
		return
	}
	a.rememberDevice(w, r, userID)
	a.clearSessionCookie(w)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if herr := decodeJSON(w, r, defaultBodyLimit, &req); herr != nil {
		writeError(w, herr.status, herr.msg)
		return
	}

	ctx := r.Context()
	email := strings.ToLower(req.Email)

	// Per account as well as per address (middleware): guessing one account's password
	// from many addresses is otherwise unlimited. Unknown accounts are counted the same way.
	// A browser the owner has used before has attempts of its own.
	if len(email) > 254 {
		writeError(w, http.StatusUnauthorized, loginErrMsg)
		return
	}
	key := "login-acct:" + email
	if device, ok := a.knownDevice(r, email); ok {
		key = "login-device:" + device
	}
	if !a.limiter.allow(key, 20, 15*time.Minute) {
		writeError(w, http.StatusTooManyRequests, "Příliš mnoho požadavků, zkuste to později.")
		return
	}

	var (
		userID     int64
		pwHash     string
		verifiedAt sql.NullInt64
	)
	err := a.db.QueryRowContext(
		ctx,
		`SELECT id, pw_hash, verified_at FROM users WHERE email = ?`,
		email,
	).Scan(&userID, &pwHash, &verifiedAt)
	if errors.Is(err, sql.ErrNoRows) {
		if _, err := a.verifyPassword(ctx, req.Password, dummyArgonHash); errors.Is(err, errBusy) {
			writeError(w, http.StatusServiceUnavailable, busyMsg)
			return
		}
		writeError(w, http.StatusUnauthorized, loginErrMsg)
		return
	}
	if err != nil {
		writeServerError(w, "login lookup user failed", err)
		return
	}

	hasPassword := verifiedAt.Valid && pwHash != "" // an account made through Google has none
	if !hasPassword {
		pwHash = dummyArgonHash // still spend the same time
	}
	match, err := a.verifyPassword(ctx, req.Password, pwHash)
	if errors.Is(err, errBusy) {
		writeError(w, http.StatusServiceUnavailable, busyMsg)
		return
	}
	if err != nil {
		writeServerError(w, "login verify password failed", err)
		return
	}
	if !match || !hasPassword {
		writeError(w, http.StatusUnauthorized, loginErrMsg)
		return
	}

	if !a.startSession(w, r, userID, pwHash) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleLogout(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, defaultBodyLimit)
	if c, err := r.Cookie(sessionCookieName); err == nil && c.Value != "" {
		if _, err := a.db.ExecContext(r.Context(), `DELETE FROM sessions WHERE token_hash = ?`, sha256Hex(c.Value)); err != nil {
			writeServerError(w, "logout delete session failed", err)
			return
		}
	}
	a.clearSessionCookie(w)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleForgot(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if herr := decodeJSON(w, r, defaultBodyLimit, &req); herr != nil {
		writeError(w, herr.status, herr.msg)
		return
	}

	if !a.mailer.hasRoom("reset") {
		writeError(w, http.StatusServiceUnavailable, mailLimitMsg)
		return
	}
	email, english := strings.ToLower(req.Email), wantsEnglish(r)
	a.inBackground(r, "forgot", func(ctx context.Context) error { return a.forgot(ctx, email, english) })
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) forgot(ctx context.Context, email string, english bool) error {
	var userID int64
	var userEmail string
	err := a.db.QueryRowContext(ctx, `SELECT id, email FROM users WHERE email = ? AND verified_at IS NOT NULL`, email).Scan(&userID, &userEmail)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if !a.mailAllowed(userEmail, "reset") {
		return nil
	}
	rawToken, err := randomToken(32)
	if err != nil {
		return err
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM email_tokens WHERE user_id = ? AND kind = 'reset'`, userID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO email_tokens(token_hash, user_id, kind, expires_at) VALUES (?, ?, 'reset', ?)`,
		sha256Hex(rawToken), userID, a.now().Add(resetTokenTTL).Unix(),
	); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	a.mailer.SendPasswordReset(userEmail, rawToken, english)
	return nil
}

func (a *App) handleReset(w http.ResponseWriter, r *http.Request) {
	userID, ok := a.setPasswordWithToken(w, r, "reset", "Neplatný nebo vypršelý odkaz pro obnovu hesla.")
	if !ok {
		return
	}
	a.rememberDevice(w, r, userID)
	a.clearSessionCookie(w)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleMe(w http.ResponseWriter, r *http.Request) {
	userID, email, ok := a.requireAuth(w, r)
	if !ok {
		return
	}
	var hasPassword bool
	if err := a.db.QueryRowContext(r.Context(), `SELECT pw_hash <> '' FROM users WHERE id = ?`, userID).Scan(&hasPassword); err != nil {
		writeServerError(w, "me lookup failed", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"email": email, "has_password": hasPassword})
}

func (a *App) handleMeDelete(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := a.requireAuth(w, r)
	if !ok {
		return
	}

	var req struct {
		Password string `json:"password"`
	}
	if herr := decodeJSON(w, r, defaultBodyLimit, &req); herr != nil {
		writeError(w, herr.status, herr.msg)
		return
	}

	// a stolen session must not be a way to guess the password without limit
	if !a.limiter.allow(fmt.Sprintf("pwcheck:%d", userID), 10, 15*time.Minute) {
		writeError(w, http.StatusTooManyRequests, "Příliš mnoho požadavků, zkuste to později.")
		return
	}

	ctx := r.Context()
	var pwHash string
	if err := a.db.QueryRowContext(ctx, `SELECT pw_hash FROM users WHERE id = ?`, userID).Scan(&pwHash); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusUnauthorized, "Nejste přihlášeni.")
			return
		}
		writeServerError(w, "me delete lookup failed", err)
		return
	}

	if pwHash != "" { // an account made through Google has no password to ask for
		match, err := a.verifyPassword(ctx, req.Password, pwHash)
		if err != nil {
			writeServerError(w, "me delete verify password failed", err)
			return
		}
		if !match {
			writeError(w, http.StatusForbidden, "Nesprávné heslo.")
			return
		}
	}

	if _, err := a.db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, userID); err != nil {
		writeServerError(w, "me delete user failed", err)
		return
	}

	a.clearSessionCookie(w)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
