package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const schemaSQL = `
CREATE TABLE IF NOT EXISTS users(
	id INTEGER PRIMARY KEY AUTOINCREMENT, -- an id is never handed to a later account
	email TEXT NOT NULL UNIQUE COLLATE NOCASE,
	pw_hash TEXT NOT NULL,
	verified_at INTEGER,
	created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS email_tokens(
	token_hash TEXT PRIMARY KEY,
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	kind TEXT NOT NULL CHECK(kind IN ('verify','reset')),
	expires_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions(
	token_hash TEXT PRIMARY KEY,
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	created_at INTEGER NOT NULL,
	expires_at INTEGER NOT NULL
);

-- browsers that signed in before; they have their own limit of password attempts
CREATE TABLE IF NOT EXISTS devices(
	token_hash TEXT PRIMARY KEY,
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS scales(
	id TEXT PRIMARY KEY,
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	name TEXT NOT NULL,
	location TEXT NOT NULL DEFAULT '',
	token_hash TEXT NOT NULL UNIQUE,
	share_id TEXT UNIQUE,
	created_at INTEGER NOT NULL,
	last_seen INTEGER,
	fw TEXT,
	mac TEXT,
	rssi INTEGER,
	fails INTEGER
);

CREATE TABLE IF NOT EXISTS readings(
	scale_id TEXT NOT NULL REFERENCES scales(id) ON DELETE CASCADE,
	ts INTEGER NOT NULL,
	raw INTEGER,
	kg REAL,
	t_cell REAL,
	t_box REAL,
	vbat REAL,
	PRIMARY KEY(scale_id, ts)
) WITHOUT ROWID;

CREATE TABLE IF NOT EXISTS apiaries(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	name TEXT NOT NULL,
	lat REAL,
	lon REAL,
	created_at INTEGER NOT NULL
);

-- hourly weather of the stations nearest to apiaries
CREATE TABLE IF NOT EXISTS weather_stations(
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	lat REAL NOT NULL,
	lon REAL NOT NULL
);

CREATE TABLE IF NOT EXISTS weather(
	station TEXT NOT NULL,
	ts INTEGER NOT NULL,
	obs INTEGER NOT NULL,
	t REAL,
	hum REAL,
	wind REAL,
	rain REAL,
	PRIMARY KEY(station, ts)
) WITHOUT ROWID;

-- days whose history is already loaded
CREATE TABLE IF NOT EXISTS weather_days(
	station TEXT NOT NULL,
	day TEXT NOT NULL,
	PRIMARY KEY(station, day)
) WITHOUT ROWID;

CREATE INDEX IF NOT EXISTS idx_apiaries_user_id ON apiaries(user_id);
CREATE INDEX IF NOT EXISTS idx_scales_user_id ON scales(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_devices_user_id ON devices(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);
CREATE INDEX IF NOT EXISTS idx_email_tokens_user_id ON email_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_email_tokens_expires_at ON email_tokens(expires_at);
`

// scale_locations keeps where each scale stood and since when (NULL = unknown), so old
// readings stay matched to the right weather. Triggers catch every way a location changes,
// including ON DELETE SET NULL when an apiary is removed. A scale gets at most one row per
// day (UTC): a later change on the same day rewrites it, so the table cannot be flooded.
const locationsSQL = `
CREATE TABLE IF NOT EXISTS scale_locations(
	scale_id TEXT NOT NULL REFERENCES scales(id) ON DELETE CASCADE,
	since INTEGER NOT NULL,
	lat REAL,
	lon REAL,
	PRIMARY KEY(scale_id, since)
) WITHOUT ROWID;

DROP TRIGGER IF EXISTS scale_location_created;
CREATE TRIGGER scale_location_created AFTER INSERT ON scales WHEN NEW.apiary_id IS NOT NULL BEGIN
	INSERT INTO scale_locations SELECT NEW.id, unixepoch(), lat, lon FROM apiaries WHERE id = NEW.apiary_id
		ON CONFLICT DO UPDATE SET lat = excluded.lat, lon = excluded.lon;
END;

DROP TRIGGER IF EXISTS scale_location_moved;
CREATE TRIGGER scale_location_moved AFTER UPDATE OF apiary_id ON scales WHEN OLD.apiary_id IS NOT NEW.apiary_id BEGIN
	INSERT INTO scale_locations VALUES (NEW.id, COALESCE((SELECT MAX(since) FROM scale_locations WHERE scale_id = NEW.id AND since >= unixepoch('now', 'start of day')), unixepoch()),
		(SELECT lat FROM apiaries WHERE id = NEW.apiary_id), (SELECT lon FROM apiaries WHERE id = NEW.apiary_id))
		ON CONFLICT DO UPDATE SET lat = excluded.lat, lon = excluded.lon;
END;

DROP TRIGGER IF EXISTS scale_location_apiary_moved;
CREATE TRIGGER scale_location_apiary_moved AFTER UPDATE OF lat, lon ON apiaries
WHEN OLD.lat IS NOT NEW.lat OR OLD.lon IS NOT NEW.lon BEGIN
	INSERT INTO scale_locations SELECT id, COALESCE((SELECT MAX(since) FROM scale_locations WHERE scale_id = scales.id AND since >= unixepoch('now', 'start of day')), unixepoch()), NEW.lat, NEW.lon FROM scales WHERE apiary_id = NEW.id
		ON CONFLICT DO UPDATE SET lat = excluded.lat, lon = excluded.lon;
END;

-- (ON CONFLICT, because a foreign key
-- action ignores INSERT OR REPLACE)

-- scales from before this table: assume they always stood where they are now
INSERT INTO scale_locations
SELECT s.id, s.created_at, a.lat, a.lon FROM scales s JOIN apiaries a ON a.id = s.apiary_id
WHERE a.lat IS NOT NULL AND NOT EXISTS (SELECT 1 FROM scale_locations l WHERE l.scale_id = s.id);
`

func openDB(dbPath string) (*sql.DB, error) {
	if dbPath != ":memory:" && !strings.HasPrefix(dbPath, "file:") {
		dir := filepath.Dir(dbPath)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("create db directory: %w", err)
			}
		}
	}

	// Pragmas go in the DSN so that EVERY pooled connection gets them. Set with db.Exec
	// they reached one connection only, and foreign keys (the cascade that deletes an
	// account's data) were silently off on the next one.
	dsn := dbPath
	if !strings.HasPrefix(dsn, "file:") {
		dsn = "file:" + dsn
	}
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	// _txlock=immediate: transactions take the write lock up front and wait (busy_timeout)
	// instead of failing when two of them try to upgrade from a read lock.
	dsn += sep + "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_txlock=immediate"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// WAL lets readers run beside the single writer, so one long chart or CSV query
	// does not make every other request wait.
	db.SetMaxOpenConns(8)

	if _, err := db.Exec(schemaSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}
	if err := migrateApiaries(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate apiaries: %w", err)
	}
	if _, err := db.Exec(locationsSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init scale locations: %w", err)
	}
	if err := migrateGoogle(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate google: %w", err)
	}

	return db, nil
}

const keptBackups = 7

// backupDB writes one copy of the database a day into backups/ next to it and keeps the last week.
// shortcut: the copies are on the same disk, so they do not survive losing the server; copy them elsewhere for that.
func backupDB(ctx context.Context, db *sql.DB, dbPath string, now time.Time) error {
	dir := filepath.Join(filepath.Dir(dbPath), "backups")
	target := filepath.Join(dir, "uloskop-"+now.UTC().Format("2006-01-02")+".db")
	if _, err := os.Stat(target); err == nil {
		return nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// written under another name first, so that a crash never leaves half a backup under the final one
	tmp := filepath.Join(dir, "unfinished.tmp")
	if err := os.Remove(tmp); err != nil && !os.IsNotExist(err) {
		return err
	}
	if _, err := db.ExecContext(ctx, `VACUUM INTO ?`, tmp); err != nil {
		return err
	}
	if err := os.Rename(tmp, target); err != nil {
		return err
	}
	old, err := filepath.Glob(filepath.Join(dir, "uloskop-*.db")) // sorted by name, so by date
	if err != nil {
		return err
	}
	for i := 0; i < len(old)-keptBackups; i++ {
		if err := os.Remove(old[i]); err != nil {
			return err
		}
	}
	return nil
}

// migrateApiaries adds scales.apiary_id once and turns each user's distinct free-text
// location into an apiary. The old location column stays so an older build still runs.
func migrateApiaries(db *sql.DB) error {
	var has int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('scales') WHERE name = 'apiary_id'`).Scan(&has); err != nil {
		return err
	}
	if has == 0 {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback() }()
		for _, q := range []string{
			`ALTER TABLE scales ADD COLUMN apiary_id INTEGER REFERENCES apiaries(id) ON DELETE SET NULL`,
			`INSERT INTO apiaries(user_id, name, created_at)
			 SELECT user_id, trim(location), MIN(created_at) FROM scales
			 WHERE trim(location) <> '' GROUP BY user_id, trim(location) ORDER BY MIN(created_at)`,
			`UPDATE scales SET apiary_id = (SELECT MIN(a.id) FROM apiaries a WHERE a.user_id = scales.user_id AND a.name = trim(scales.location))
			 WHERE trim(location) <> ''`,
		} {
			if _, err := tx.Exec(q); err != nil {
				return err
			}
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	_, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_scales_apiary_id ON scales(apiary_id)`)
	return err
}

// migrateGoogle adds users.google_sub, the permanent id of a linked Google account.
func migrateGoogle(db *sql.DB) error {
	var has int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('users') WHERE name = 'google_sub'`).Scan(&has); err != nil {
		return err
	}
	if has == 0 {
		if _, err := db.Exec(`ALTER TABLE users ADD COLUMN google_sub TEXT`); err != nil {
			return err
		}
	}
	_, err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_google_sub ON users(google_sub)`)
	return err
}

func cleanupExpiredTokensAndSessions(ctx context.Context, db *sql.DB, nowUnix int64) error {
	if _, err := db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= ?`, nowUnix); err != nil {
		return fmt.Errorf("cleanup sessions: %w", err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM devices WHERE expires_at <= ?`, nowUnix); err != nil {
		return fmt.Errorf("cleanup devices: %w", err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM email_tokens WHERE expires_at <= ?`, nowUnix); err != nil {
		return fmt.Errorf("cleanup email_tokens: %w", err)
	}
	// sign-ups that were never confirmed (the link is valid 48 h)
	if _, err := db.ExecContext(ctx, `DELETE FROM users WHERE verified_at IS NULL AND created_at <= ?`, nowUnix-7*86400); err != nil {
		return fmt.Errorf("cleanup unverified users: %w", err)
	}
	return nil
}
