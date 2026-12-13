package main

import (
	"database/sql"
	"errors"
	"math"
	"net/http"
	"strings"
	"time"
)

const (
	maxIngestReadings = 500
	maxReadingAgeS    = 60 * 86400
)

type ingestReading struct {
	Age int64    `json:"age"`
	Raw *int64   `json:"raw"`
	Kg  *float64 `json:"kg"`
	TC  *float64 `json:"tc"`
	TB  *float64 `json:"tb"`
	VB  *float64 `json:"vb"`
}

type ingestRequest struct {
	Scale    string          `json:"scale"`
	FW       *string         `json:"fw"`
	MAC      *string         `json:"mac"`
	RSSI     *int            `json:"rssi"`
	Boot     *int            `json:"boot"`
	Fails    *int            `json:"fails"`
	Readings []ingestReading `json:"readings"`
}

func clampOrNull(v *float64, minVal, maxVal float64) any {
	if v == nil || math.IsNaN(*v) || math.IsInf(*v, 0) || *v < minVal || *v > maxVal {
		return nil
	}
	return *v
}

func (a *App) handleIngest(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		writeError(w, http.StatusUnauthorized, "Chybí autorizační token.")
		return
	}
	token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	if token == "" {
		writeError(w, http.StatusUnauthorized, "Chybí autorizační token.")
		return
	}

	ctx := r.Context()
	var scaleID string
	var createdAt int64
	var lastSeen sql.NullInt64
	err := a.db.QueryRowContext(
		ctx,
		`SELECT id, created_at, last_seen FROM scales WHERE token_hash = ?`,
		sha256Hex(token),
	).Scan(&scaleID, &createdAt, &lastSeen)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusForbidden, "Neplatný token.")
		return
	}
	if err != nil {
		writeServerError(w, "ingest lookup token failed", err)
		return
	}

	var req ingestRequest
	if herr := decodeJSON(w, r, ingestBodyLimit, &req); herr != nil {
		writeError(w, herr.status, herr.msg)
		return
	}

	if req.Scale != scaleID {
		writeError(w, http.StatusForbidden, "Token neodpovídá této váze.")
		return
	}

	if !a.limiter.allow("ingest:"+scaleID, 1, 5*time.Second) {
		writeError(w, http.StatusTooManyRequests, "Příliš mnoho požadavků, zkuste to později.")
		return
	}

	if len(req.Readings) > maxIngestReadings {
		writeError(w, http.StatusBadRequest, "Příliš mnoho měření v jednom požadavku.")
		return
	}
	for _, rd := range req.Readings {
		if rd.Age < 0 || rd.Age > maxReadingAgeS {
			writeError(w, http.StatusBadRequest, "Neplatné stáří měření.")
			return
		}
	}

	now := a.now().Unix()

	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		writeServerError(w, "ingest begin tx failed", err)
		return
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(
		ctx,
		`INSERT OR IGNORE INTO readings(scale_id, ts, raw, kg, t_cell, t_box, vbat)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
	)
	if err != nil {
		writeServerError(w, "ingest prepare insert failed", err)
		return
	}
	defer stmt.Close()

	// A scale can only have buffered what it measured since it last got through (or since
	// it was registered), plus a day of slack. Without this floor one token could fill
	// 60 days of minutes again and again and exhaust the shared disk.
	backfillFloor := createdAt
	if lastSeen.Valid {
		backfillFloor = lastSeen.Int64
	}
	backfillFloor -= 86400

	var stored int64
	for _, rd := range req.Readings {
		var raw any
		if rd.Raw != nil {
			raw = *rd.Raw
		}
		// Whole minutes: the firmware measures every 15 min, and this caps what one scale
		// token can store at 1440 rows a day however it fills the "age" field.
		ts := now - rd.Age
		ts -= ts % 60
		if ts < backfillFloor {
			continue // skipped, not refused: the firmware would otherwise resend the batch forever
		}
		res, err := stmt.ExecContext(
			ctx,
			scaleID,
			ts,
			raw,
			clampOrNull(rd.Kg, -50, 400),
			clampOrNull(rd.TC, -40, 85),
			clampOrNull(rd.TB, -40, 85),
			clampOrNull(rd.VB, 0, 6),
		)
		if err != nil {
			writeServerError(w, "ingest insert reading failed", err)
			return
		}
		n, _ := res.RowsAffected()
		stored += n
	}

	var fwVal any
	if req.FW != nil && len(*req.FW) <= 20 {
		fwVal = *req.FW
	}
	var macVal any
	if req.MAC != nil && len(*req.MAC) <= 17 {
		macVal = *req.MAC
	}
	var rssiVal any
	if req.RSSI != nil {
		rssiVal = *req.RSSI
	}
	var failsVal any
	if req.Fails != nil {
		failsVal = *req.Fails
	}

	if _, err := tx.ExecContext(
		ctx,
		`UPDATE scales
		 SET last_seen = ?,
		     fw = COALESCE(?, fw),
		     mac = COALESCE(?, mac),
		     rssi = COALESCE(?, rssi),
		     fails = COALESCE(?, fails)
		 WHERE id = ?`,
		now, fwVal, macVal, rssiVal, failsVal, scaleID,
	); err != nil {
		writeServerError(w, "ingest update scale failed", err)
		return
	}

	if err := tx.Commit(); err != nil {
		writeServerError(w, "ingest commit failed", err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"stored":      stored,
		"server_time": now,
	})
}
