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
}

func newMailer(cfg Config) *Mailer {
	return &Mailer{
		APIKey:    cfg.ResendAPIKey,
		BaseURL:   cfg.ResendBaseURL,
		From:      cfg.MailFrom,
		SiteName:  cfg.SiteName,
		PublicURL: cfg.PublicURL,
		Client:    &http.Client{Timeout: 10 * time.Second},
	}
}

func (m *Mailer) SendVerification(to, token string) {
	link := fmt.Sprintf("%s/overeni?token=%s", m.PublicURL, url.QueryEscape(token))
	subject := fmt.Sprintf("%s – ověření e-mailové adresy", m.SiteName)
	text := fmt.Sprintf(
		"Dobrý den,\n\n"+
			"pro dokončení registrace ve službě %s otevřete tento odkaz a zvolte si heslo (platí 48 hodin):\n"+
			"%s\n\n"+
			"Pokud jste o registraci nežádali, tento e-mail můžete ignorovat.\n",
		m.SiteName, link,
	)
	// In the background: the HTTP answer must not wait for (or reveal) the mail provider.
	m.wg.Add(1)
	go func() { defer m.wg.Done(); m.send(context.Background(), to, subject, text) }()
}

func (m *Mailer) SendPasswordReset(to, token string) {
	link := fmt.Sprintf("%s/nove-heslo?token=%s", m.PublicURL, url.QueryEscape(token))
	subject := fmt.Sprintf("%s – obnova hesla", m.SiteName)
	text := fmt.Sprintf(
		"Dobrý den,\n\n"+
			"pro nastavení nového hesla ve službě %s otevřete tento odkaz (platí 1 hodinu):\n"+
			"%s\n\n"+
			"Pokud jste o obnovu hesla nežádali, tento e-mail můžete ignorovat.\n",
		m.SiteName, link,
	)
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

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		slog.Error("mail provider returned non-2xx", "status", resp.StatusCode, "body", string(respBody))
	}
}
