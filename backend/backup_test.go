package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBackupDB(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.db")
	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO users(email, pw_hash, created_at) VALUES ('a@example.com', 'x', 1)`); err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	for i := range 9 {
		for range 2 { // the second call on the same day does nothing
			if err := backupDB(context.Background(), db, path, day.AddDate(0, 0, i)); err != nil {
				t.Fatal(err)
			}
		}
	}
	dir := filepath.Join(filepath.Dir(path), "backups")
	files, _ := os.ReadDir(dir)
	if len(files) != keptBackups || files[0].Name() != "uloskop-2026-12-27.db" {
		t.Fatalf("kept %d backups, first %v", len(files), files[0])
	}
	restored, err := openDB(filepath.Join(dir, files[6].Name()))
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	var email string
	if err := restored.QueryRow(`SELECT email FROM users`).Scan(&email); err != nil || email != "a@example.com" {
		t.Fatalf("backup does not hold the data: %q %v", email, err)
	}
}
