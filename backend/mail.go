package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Mailer struct {
	APIKey    string
	BaseURL   string
	From      string
	SiteName  string
	PublicURL string
	Client    *http.Client
	wg        sync.WaitGroup // lets tests and shutdown wait for mails in flight

	Operator string // gets a warning when half of the daily limit is used
	Daily    int
	now      func() time.Time
	mu       sync.Mutex
	day      string // the provider counts calendar days in UTC
	used     int
	warned   bool
}

// Sign-ups may take 70 % of the day's mails; the rest stays for password resets.
func (m *Mailer) limit(kind string) int {
	if kind == "verify" {
		return m.Daily * 70 / 100
	}
	return m.Daily
}

func (m *Mailer) today() { // call with mu held
	if d := m.now().UTC().Format(time.DateOnly); d != m.day {
		m.day, m.used, m.warned = d, 0, false
	}
}

func (m *Mailer) hasRoom(kind string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.today()
	return m.used < m.limit(kind)
}

func (m *Mailer) reserve(kind string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.today()
	if m.used >= m.limit(kind) {
		return false
	}
	m.used++
	return true
}

// count takes over the provider's own number, which includes mails of other apps on the
// same account and mails from before a restart, and warns the operator once a day.
func (m *Mailer) count(resp *http.Response) {
	m.mu.Lock()
	m.today()
	if n, err := strconv.Atoi(resp.Header.Get("X-Resend-Daily-Quota")); err == nil && n > m.used {
		m.used = n
	}
	warn := !m.warned && m.Operator != "" && m.used >= m.Daily/2 && m.used < m.Daily
	used := m.used
	if warn {
		m.warned = true
		m.used++
	}
	m.mu.Unlock()
	if warn {
		slog.Warn("half of the daily mail limit used", "used", used, "limit", m.Daily)
		m.send(context.Background(), m.Operator, fmt.Sprintf("%s – dnes odešlo už %d e-mailů z %d", m.SiteName, used, m.Daily),
			fmt.Sprintf("Dobrý den,\n\nserver %s dnes odeslal %d e-mailů, denní limit je %d.\n\n"+
				"Po %d e-mailech se zastaví nové registrace e-mailem, zbytek zůstane pro obnovu hesla. "+
				"Počítadlo se vynuluje o půlnoci UTC. Pokud registrací přibývá podezřele rychle, může jít o zneužití.\n",
				m.PublicURL, used, m.Daily, m.limit("verify")))
	}
}

func newMailer(cfg Config) *Mailer {
	return &Mailer{
		APIKey:    cfg.ResendAPIKey,
		BaseURL:   cfg.ResendBaseURL,
		From:      cfg.MailFrom,
		SiteName:  cfg.SiteName,
		PublicURL: cfg.PublicURL,
		Client:    &http.Client{Timeout: 10 * time.Second},
		Operator:  cfg.OperatorEmail,
		Daily:     cfg.MailDailyLimit,
		now:       time.Now,
	}
}

// wantsEnglish reads the page language, which the front end sends with every request.
func wantsEnglish(r *http.Request) bool {
	return strings.HasPrefix(r.Header.Get("Accept-Language"), "en")
}

func (m *Mailer) SendVerification(to, token string, english bool) {
	link := fmt.Sprintf("%s/overeni?token=%s", m.PublicURL, url.QueryEscape(token))
	subject := fmt.Sprintf("%s – ověření e-mailové adresy", m.SiteName)
	text := fmt.Sprintf(
		"Dobrý den,\n\n"+
			"pro dokončení registrace ve službě %s otevřete tento odkaz a zvolte si heslo (platí 48 hodin):\n"+
			"%s\n\n"+
			"Pokud jste o registraci nežádali, tento e-mail můžete ignorovat.\n",
		m.SiteName, link,
	)
	if english {
		link = fmt.Sprintf("%s/en/verify?token=%s", m.PublicURL, url.QueryEscape(token))
		subject = fmt.Sprintf("%s – confirm your e-mail address", m.SiteName)
		text = fmt.Sprintf(
			"Hello,\n\n"+
				"to finish signing up for %s, open this link and choose a password (it works for 48 hours):\n"+
				"%s\n\n"+
				"If you did not ask for an account, you can ignore this e-mail.\n",
			m.SiteName, link,
		)
	}
	// In the background: the HTTP answer must not wait for (or reveal) the mail provider.
	m.wg.Add(1)
	go func() { defer m.wg.Done(); m.send(context.Background(), to, subject, text) }()
}

func (m *Mailer) SendPasswordReset(to, token string, english bool) {
	link := fmt.Sprintf("%s/nove-heslo?token=%s", m.PublicURL, url.QueryEscape(token))
	subject := fmt.Sprintf("%s – obnova hesla", m.SiteName)
	text := fmt.Sprintf(
		"Dobrý den,\n\n"+
			"pro nastavení nového hesla ve službě %s otevřete tento odkaz (platí 1 hodinu):\n"+
			"%s\n\n"+
			"Pokud jste o obnovu hesla nežádali, tento e-mail můžete ignorovat.\n",
		m.SiteName, link,
	)
	if english {
		link = fmt.Sprintf("%s/en/new-password?token=%s", m.PublicURL, url.QueryEscape(token))
		subject = fmt.Sprintf("%s – password reset", m.SiteName)
		text = fmt.Sprintf(
			"Hello,\n\n"+
				"to set a new password for %s, open this link (it works for 1 hour):\n"+
				"%s\n\n"+
				"If you did not ask for a password reset, you can ignore this e-mail.\n",
			m.SiteName, link,
		)
	}
	// In the background: the HTTP answer must not wait for (or reveal) the mail provider.
	m.wg.Add(1)
	go func() { defer m.wg.Done(); m.send(context.Background(), to, subject, text) }()
}

func (m *Mailer) send(ctx context.Context, to, subject, text string) {
	if m.APIKey == "" {
		fmt.Printf("=== E-MAIL (RESEND_API_KEY not set) ===\nFrom: %s\nTo: %s\nSubject: %s\n\n%s=======================================\n",
			m.From, to, subject, text)
		return
	}

	payload := struct {
		From    string   `json:"from"`
		To      []string `json:"to"`
		Subject string   `json:"subject"`
		Text    string   `json:"text"`
	}{
		From:    m.From,
		To:      []string{to},
		Subject: subject,
		Text:    text,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		slog.Error("mail marshal failed", "err", err)
		return
	}

	endpoint := strings.TrimRight(m.BaseURL, "/") + "/emails"
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		slog.Error("mail request build failed", "err", err)
		return
	}
	req.Header.Set("Authorization", "Bearer "+m.APIKey)
	req.Header.Set("Content-Type", "application/json")

	client := m.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}

	resp, err := client.Do(req)
	if err != nil {
		slog.Error("mail send failed", "err", err)
		return
	}
	defer resp.Body.Close()
	defer m.count(resp)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		slog.Error("mail provider returned non-2xx", "status", resp.StatusCode, "body", string(respBody))
		if strings.Contains(string(respBody), "_quota_exceeded") {
			m.mu.Lock()
			m.used = max(m.used, m.Daily)
			m.mu.Unlock()
		}
	}
}
