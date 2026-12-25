package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr               string
	DBPath             string
	PublicURL          string
	SiteName           string
	ResendAPIKey       string
	ResendBaseURL      string
	MailFrom           string
	MailDailyLimit     int
	OperatorEmail      string
	GoogleClientID     string
	GoogleClientSecret string
	GoogleTokenURL     string
	WeatherURL         string // empty turns weather off
	UmamiURL           string // empty turns page statistics off
	UmamiWebsiteID     string
	WebDir             string
	MaxScalesPerUser   int
	TrustProxy         int // number of our own reverse proxies in front (0 = none)
	StaleAfterS        int64
	TZName             string
	Location           *time.Location
}

func envOr(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func loadConfig() (Config, error) {
	cfg := Config{
		Addr:               envOr("ADDR", ":8000"),
		DBPath:             envOr("DB_PATH", "data/uloskop.db"),
		PublicURL:          strings.TrimRight(envOr("PUBLIC_URL", "http://localhost:8000"), "/"),
		SiteName:           envOr("SITE_NAME", "Úloskop"),
		ResendAPIKey:       os.Getenv("RESEND_API_KEY"),
		ResendBaseURL:      "https://api.resend.com",
		MailFrom:           envOr("MAIL_FROM", "Úloskop <uloskop@jan-kadlec.cz>"),
		MailDailyLimit:     100, // the free plan of Resend
		OperatorEmail:      os.Getenv("OPERATOR_EMAIL"),
		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		GoogleTokenURL:     "https://oauth2.googleapis.com/token",
		WeatherURL:         "https://opendata.chmi.cz/meteorology/climate",
		WebDir:             envOr("WEB_DIR", "../web/.output/public"),
		MaxScalesPerUser:   10,
		StaleAfterS:        10800,
		TZName:             envOr("TZ_NAME", "Europe/Prague"),
	}

	if v := os.Getenv("MAX_SCALES_PER_USER"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return Config{}, fmt.Errorf("invalid MAX_SCALES_PER_USER: %q", v)
		}
		cfg.MaxScalesPerUser = n
	}

	if v := os.Getenv("MAIL_DAILY_LIMIT"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 10 {
			return Config{}, fmt.Errorf("invalid MAIL_DAILY_LIMIT: %q", v)
		}
		cfg.MailDailyLimit = n
	}

	if raw, id := os.Getenv("UMAMI_URL"), os.Getenv("UMAMI_WEBSITE_ID"); raw != "" && id != "" {
		origin, ok := umamiOrigin(raw)
		if !ok {
			return Config{}, fmt.Errorf("invalid UMAMI_URL: %q (address without a path)", raw)
		}
		cfg.UmamiURL, cfg.UmamiWebsiteID = origin, id
	}

	if v := os.Getenv("TRUST_PROXY"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 5 {
			return Config{}, fmt.Errorf("invalid TRUST_PROXY: %q (number of trusted proxies, 0-5)", v)
		}
		cfg.TrustProxy = n
	}

	if v := os.Getenv("STALE_AFTER_S"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 1 {
			return Config{}, fmt.Errorf("invalid STALE_AFTER_S: %q", v)
		}
		cfg.StaleAfterS = n
	}

	loc, err := time.LoadLocation(cfg.TZName)
	if err != nil {
		return Config{}, fmt.Errorf("invalid TZ_NAME %q: %w", cfg.TZName, err)
	}
	cfg.Location = loc

	return cfg, nil
}

func (c Config) isHTTPS() bool {
	return strings.HasPrefix(c.PublicURL, "https://")
}
