package main

import (
	"path/filepath"
	"testing"
)

func TestScaleLocationHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.db")
	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	exec := func(q string) {
		t.Helper()
		if _, err := db.Exec(q); err != nil {
			t.Fatal(q, err)
		}
	}
	// back dates the rows so far, because changes within one day replace each other
	back := func() { exec(`UPDATE scale_locations SET since = since - 86400`) }
	want := func(n int, lat any) {
		t.Helper()
		var count int
		var last any
		if err := db.QueryRow(`SELECT COUNT(*), (SELECT lat FROM scale_locations WHERE scale_id = 's' ORDER BY since DESC LIMIT 1) FROM scale_locations WHERE scale_id = 's'`).Scan(&count, &last); err != nil {
			t.Fatal(err)
		}
		if count != n || last != lat {
			t.Fatalf("got %d rows, last lat %v; want %d, %v", count, last, n, lat)
		}
	}
	exec(`INSERT INTO users(id, email, pw_hash, created_at) VALUES (1, 'a@example.cz', 'x', 1)`)
	exec(`INSERT INTO apiaries(id, user_id, name, lat, lon, created_at) VALUES (1, 1, 'A', 49.5, 14.5, 1), (2, 1, 'B', 50.5, 15.5, 1)`)
	exec(`INSERT INTO scales(id, user_id, name, apiary_id, token_hash, created_at) VALUES ('s', 1, 'S', 1, 'h', 7)`)
	want(1, 49.5)
	back()
	exec(`UPDATE scales SET name = 'T', apiary_id = 1`) // not a move
	exec(`UPDATE apiaries SET name = 'C', lat = 49.5, lon = 14.5 WHERE id = 1`)
	want(1, 49.5)
	exec(`UPDATE scales SET apiary_id = 2`)
	want(2, 50.5)
	back()
	exec(`UPDATE apiaries SET lat = 51.5 WHERE id = 2`)
	want(3, 51.5)
	exec(`UPDATE apiaries SET lat = 52.5 WHERE id = 2`) // the same day again
	want(3, 52.5)
	back()
	exec(`DELETE FROM apiaries WHERE id = 2`)
	want(4, nil)

	// moved and removed within the same second, as when an apiary is deleted right after
	exec(`INSERT INTO apiaries(id, user_id, name, lat, lon, created_at) VALUES (3, 1, 'D', 48.5, 13.5, 1)`)
	exec(`UPDATE scales SET apiary_id = 3`)
	exec(`DELETE FROM apiaries WHERE id = 3`)

	// a database from before the table gets the current place, once
	exec(`UPDATE scales SET apiary_id = 1`)
	exec(`DELETE FROM scale_locations`)
	for range 2 {
		_ = db.Close()
		if db, err = openDB(path); err != nil {
			t.Fatal(err)
		}
		want(1, 49.5)
	}
	defer func() { _ = db.Close() }()

	exec(`DELETE FROM users WHERE id = 1`)
	want(0, nil)
}
