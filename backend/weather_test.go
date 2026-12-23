package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWeatherSyncAndAPI(t *testing.T) {
	env := newTestEnv(t) // now = 2026-05-20 12:00 UTC
	ctx := context.Background()
	hits := map[string]int{}
	files := map[string]string{
		"/now/metadata/meta1-20260519.json": `["near","","Blízká",14.50,49.00,400,""],["dry","","Bez srážek",14.401,49.0,400,""],["far","","Daleká",18.0,49.8,400,""]`,
		"/now/metadata/meta2-20260519.json": `["10M","near","T"],["10M","near","SRA10M"],["10M","dry","T"],["1H","dry","SRA10M"],["10M","far","T"],["10M","far","SRA10M"]`,
		"/now/data/10m-near-20260520.json": `["near","T","2026-05-20T11:00:00Z",15.0,"",5],["near","T","2026-05-20T11:10:00Z",16.5,"",5],
			["near","SRA10M","2026-05-20T11:00:00Z",0.2,"",5],["near","SRA10M","2026-05-20T11:10:00Z",0.3,"",5],["near","H","2026-05-20T11:10:00Z","","",4]`,
		"/recent/data/10min/04/10m-near-202604.json": `["near","T","2026-04-25T10:00:00Z",7.0,"",0]`,
		"/recent/data/10min/10m-near-20260510.json":  `["near","T","2026-05-10T10:00:00Z",9.0,"",0]`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits[r.URL.Path]++
		if strings.Contains(r.URL.String(), "14.4") || strings.Contains(r.UserAgent(), "14.4") {
			t.Errorf("apiary position sent out: %s", r.URL)
		}
		rows, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Last-Modified", "Wed, 20 May 2026 12:00:00 GMT")
		if r.Header.Get("If-Modified-Since") != "" {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		fmt.Fprintf(w, `{"data":{"type":"DataCollection","data":{"header":"x","values":[%s]}}}`, rows)
	}))
	defer srv.Close()
	env.app.cfg.WeatherURL = srv.URL
	env.app.weather.pause = 0

	if _, err := env.app.db.Exec(`INSERT INTO users(id, email, pw_hash, verified_at, created_at) VALUES (1,'a@example.cz','x',1,1),(2,'b@example.cz','x',1,1);
		INSERT INTO apiaries(id, user_id, name, lat, lon, created_at) VALUES (1,1,'Zahrada',49.0,14.4,1),(2,1,'Bez polohy',NULL,NULL,1),(3,1,'Moře',0,0,1)`); err != nil {
		t.Fatal(err)
	}
	get := func(user, apiary int) (int, weatherJSON) {
		t.Helper()
		token := fmt.Sprintf("session-%d", user)
		if _, err := env.app.db.Exec(`INSERT OR IGNORE INTO sessions(token_hash, user_id, created_at, expires_at) VALUES (?, ?, 0, 99999999999)`, sha256Hex(token), user); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("GET", fmt.Sprintf("/api/v1/apiaries/%d/weather?days=30", apiary), nil)
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
		rec := httptest.NewRecorder()
		env.handler.ServeHTTP(rec, req)
		var out weatherJSON
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}

	if code, w := get(1, 1); code != 200 || !w.Pending || w.Station != nil {
		t.Fatalf("before sync: %d %+v", code, w)
	}
	for range 2 {
		if err := env.app.syncWeather(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if n := hits["/recent/data/10min/04/10m-near-202604.json"]; n != 1 {
		t.Errorf("month downloaded %d times, want 1", n)
	}
	if n := hits["/recent/data/10min/10m-near-20260510.json"]; n != 1 {
		t.Errorf("day downloaded %d times, want 1", n)
	}

	code, w := get(1, 1)
	if code != 200 || w.Pending || w.Station == nil || *w.Station != "Blízká" || len(w.Ts) != 3 {
		t.Fatalf("after sync: %d %+v", code, w)
	}
	if w.Now == nil || *w.Now.T != 16.5 || w.Now.Hum != nil || *w.Now.Rain24h != 0.5 || w.Now.Ts != env.now.Unix()-50*60 {
		t.Errorf("now: %+v", w.Now)
	}
	if *w.T[0] != 7 || *w.T[1] != 9 || w.Rain[0] != nil || *w.Rain[2] != 0.5 || w.Ts[2] != env.now.Unix()-50*60 {
		t.Errorf("history: %+v", w)
	}
	if code, w := get(1, 2); code != 200 || w.Station != nil || w.Pending {
		t.Errorf("no position: %d %+v", code, w)
	}
	if code, w := get(1, 3); code != 200 || w.Station != nil || w.Pending {
		t.Errorf("no station nearby: %d %+v", code, w)
	}
	if code, _ := get(2, 1); code != 404 {
		t.Errorf("someone else's apiary: %d", code)
	}
}
