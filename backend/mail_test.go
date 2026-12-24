package main

import (
	"net/http"
	"strings"
	"testing"
)

func TestEnglishMails(t *testing.T) {
	env := newTestEnv(t)
	english := map[string]string{"Accept-Language": "en"}
	address := map[string]string{"email": "keeper@example.com"}

	env.doJSON(http.MethodPost, "/api/v1/auth/register", address, nil, english)
	mail := env.lastMail().Text
	if !strings.Contains(mail, "https://vahy.example.cz/en/verify?token=") || !strings.HasPrefix(mail, "Hello") {
		t.Fatalf("verification mail: %s", mail)
	}
	env.doJSON(http.MethodPost, "/api/v1/auth/verify", map[string]string{"token": extractTokenFromMail(t, mail), "password": "secret-honey-1"}, nil, nil)

	env.doJSON(http.MethodPost, "/api/v1/auth/forgot", address, nil, english)
	mail = env.lastMail().Text
	if !strings.Contains(mail, "https://vahy.example.cz/en/new-password?token=") || !strings.HasPrefix(mail, "Hello") {
		t.Fatalf("reset mail: %s", mail)
	}
}
