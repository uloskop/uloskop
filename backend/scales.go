package main

import (
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type scaleRow struct {
	ID         string
	Name       string
	ShareID    sql.NullString
	LastSeen   sql.NullInt64
	FW         sql.NullString
	RSSI       sql.NullInt64
	ApiaryID   sql.NullInt64
	ApiaryName sql.NullString
	ApiaryLat  sql.NullFloat64
	ApiaryLon  sql.NullFloat64
}

// scaleSelect reads a scale with its apiary; the user_id match keeps another user's apiary out.
const scaleSelect = `SELECT s.id, s.name, s.share_id, s.last_seen, s.fw, s.rssi, a.id, a.name, a.lat, a.lon
	 FROM scales s LEFT JOIN apiaries a ON a.id = s.apiary_id AND a.user_id = s.user_id`

func (s *scaleRow) scanDest() []any {
	return []any{&s.ID, &s.Name, &s.ShareID, &s.LastSeen, &s.FW, &s.RSSI, &s.ApiaryID, &s.ApiaryName, &s.ApiaryLat, &s.ApiaryLon}
}

func (s scaleRow) apiary() *apiaryJSON {
	if !s.ApiaryID.Valid {
		return nil
	}
	return &apiaryJSON{ID: s.ApiaryID.Int64, Name: s.ApiaryName.String, Lat: nullFloat64Ptr(s.ApiaryLat), Lon: nullFloat64Ptr(s.ApiaryLon)}
}

type sparkSeries struct {
	Ts  []int64    `json:"ts"`
	Net []*float64 `json:"net"`
}

type scaleSummary struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Apiary     *apiaryJSON `json:"apiary"`
	Shared     bool        `json:"shared"`
	ShareID    *string     `json:"share_id"`
	Status     string      `json:"status"`
	LastSeen   *int64      `json:"last_seen"`
	FW         *string     `json:"fw"`
	RSSI       *int        `json:"rssi"`
	Kg         *float64    `json:"kg"`
	TCell      *float64    `json:"t_cell"`
	TBox       *float64    `json:"t_box"`
	VBat       *float64    `json:"vbat"`
	BatteryPct *int        `json:"battery_pct"`
	Change24h  *float64    `json:"change_24h"`
	Change7d   *float64    `json:"change_7d"`
	Spark      sparkSeries `json:"spark"`
}

type publicScaleSummary struct {
	Name       string      `json:"name"`
	Location   string      `json:"location"`
	Shared     bool        `json:"shared"`
	Status     string      `json:"status"`
	LastSeen   *int64      `json:"last_seen"`
	Kg         *float64    `json:"kg"`
	TCell      *float64    `json:"t_cell"`
	TBox       *float64    `json:"t_box"`
	VBat       *float64    `json:"vbat"`
	BatteryPct *int        `json:"battery_pct"`
	Change24h  *float64    `json:"change_24h"`
	Change7d   *float64    `json:"change_7d"`
	Spark      sparkSeries `json:"spark"`
	Site       string      `json:"site"`
}

type seriesResponse struct {
	ID     string     `json:"id"`
	Name   string     `json:"name"`
	Days   float64    `json:"days"`
	Events []Event    `json:"events"`
	Ts     []int64    `json:"ts"`
	Kg     []*float64 `json:"kg"`
	Net    []*float64 `json:"net"`
	TCell  []*float64 `json:"t_cell"`
	TBox   []*float64 `json:"t_box"`
	VBat   []*float64 `json:"vbat"`
}

type publicSeriesResponse struct {
	Name   string     `json:"name"`
	Days   float64    `json:"days"`
	Events []Event    `json:"events"`
	Ts     []int64    `json:"ts"`
	Kg     []*float64 `json:"kg"`
	Net    []*float64 `json:"net"`
	TCell  []*float64 `json:"t_cell"`
	TBox   []*float64 `json:"t_box"`
	VBat   []*float64 `json:"vbat"`
}

func nullStringPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	v := ns.String
	return &v
}

func nullInt64Ptr(ni sql.NullInt64) *int64 {
	if !ni.Valid {
		return nil
	}
	v := ni.Int64
	return &v
}

func nullIntPtr(ni sql.NullInt64) *int {
	if !ni.Valid {
		return nil
	}
	v := int(ni.Int64)
	return &v
}

func nullFloat64Ptr(nf sql.NullFloat64) *float64 {
	if !nf.Valid {
		return nil
	}
	v := nf.Float64
	return &v
}

func validateScaleName(s string) (string, bool) {
	trimmed := strings.TrimSpace(s)
	n := utf8.RuneCountInString(trimmed)
	return trimmed, n >= 1 && n <= 60
}

func parseDays(r *http.Request, def, maxDays float64) (float64, bool) {
	raw := r.URL.Query().Get("days")
	if raw == "" {
		return def, true
	}
	d, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(d) || math.IsInf(d, 0) || d <= 0 || d > maxDays {
		return 0, false
	}
	return d, true
}

func (a *App) buildScaleSummary(ctx context.Context, s scaleRow) (scaleSummary, error) {
	now := a.now().Unix()

	status := "ceka"
	if s.LastSeen.Valid {
		if now-s.LastSeen.Int64 > a.cfg.StaleAfterS {
			status = "nehlasi"
		} else {
			status = "ok"
		}
	}

	var latestKg, latestTCell, latestTBox, latestVBat sql.NullFloat64
	err := a.db.QueryRowContext(
		ctx,
		`SELECT kg, t_cell, t_box, vbat FROM readings WHERE scale_id = ? ORDER BY ts DESC LIMIT 1`,
		s.ID,
	).Scan(&latestKg, &latestTCell, &latestTBox, &latestVBat)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return scaleSummary{}, err
	}

	cutoff := now - 8*86400
	rows, err := a.db.QueryContext(
		ctx,
		`SELECT ts, kg FROM readings WHERE scale_id = ? AND ts >= ? ORDER BY ts ASC`,
		s.ID, cutoff,
	)
	if err != nil {
		return scaleSummary{}, err
	}
	defer rows.Close()

	ts := make([]int64, 0)
	kg := make([]*float64, 0)
	for rows.Next() {
		var t int64
		var k sql.NullFloat64
		if err := rows.Scan(&t, &k); err != nil {
			return scaleSummary{}, err
		}
		ts = append(ts, t)
		kg = append(kg, nullFloat64Ptr(k))
	}
	if err := rows.Err(); err != nil {
		return scaleSummary{}, err
	}

	net, _ := netWeight(ts, kg, a.cfg.Location)
	change24h := changeOver(ts, net, 24*3600)
	change7d := changeOver(ts, net, 7*24*3600)
	sparkTs, sparkCols := downsample(ts, [][]*float64{net}, 120)

	vbat := nullFloat64Ptr(latestVBat)
	return scaleSummary{
		ID:         s.ID,
		Name:       s.Name,
		Apiary:     s.apiary(),
		Shared:     s.ShareID.Valid && s.ShareID.String != "",
		ShareID:    nullStringPtr(s.ShareID),
		Status:     status,
		LastSeen:   nullInt64Ptr(s.LastSeen),
		FW:         nullStringPtr(s.FW),
		RSSI:       nullIntPtr(s.RSSI),
		Kg:         nullFloat64Ptr(latestKg),
		TCell:      nullFloat64Ptr(latestTCell),
		TBox:       nullFloat64Ptr(latestTBox),
		VBat:       vbat,
		BatteryPct: batteryPercent(vbat),
		Change24h:  change24h,
		Change7d:   change7d,
		Spark: sparkSeries{
			Ts:  sparkTs,
			Net: sparkCols[0],
		},
	}, nil
}

// maxReadings bounds the memory of one request.
// shortcut: older rows are left out above this (17 years at 15 minutes, 14 months at one a
// minute), stream the CSV if someone really measures every minute for years.
const maxReadings = 600000

func (a *App) loadReadings(ctx context.Context, scaleID string, days float64) ([]int64, []*float64, []*float64, []*float64, []*float64, error) {
	cutoff := a.now().Unix() - int64(days*86400)
	select { // two long ranges at a time, the others wait
	case a.readSem <- struct{}{}:
		defer func() { <-a.readSem }()
	case <-ctx.Done():
		return nil, nil, nil, nil, nil, ctx.Err()
	}
	rows, err := a.db.QueryContext(
		ctx,
		`SELECT * FROM (SELECT ts, kg, t_cell, t_box, vbat FROM readings WHERE scale_id = ? AND ts >= ? ORDER BY ts DESC LIMIT ?) ORDER BY ts ASC`,
		scaleID, cutoff, maxReadings,
	)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}
	defer rows.Close()

	ts := make([]int64, 0)
	kg := make([]*float64, 0)
	tCell := make([]*float64, 0)
	tBox := make([]*float64, 0)
	vbat := make([]*float64, 0)

	for rows.Next() {
		var t int64
		var k, tc, tb, vb sql.NullFloat64
		if err := rows.Scan(&t, &k, &tc, &tb, &vb); err != nil {
			return nil, nil, nil, nil, nil, err
		}
		ts = append(ts, t)
		kg = append(kg, nullFloat64Ptr(k))
		tCell = append(tCell, nullFloat64Ptr(tc))
		tBox = append(tBox, nullFloat64Ptr(tb))
		vbat = append(vbat, nullFloat64Ptr(vb))
	}
	if err := rows.Err(); err != nil {
		return nil, nil, nil, nil, nil, err
	}
	return ts, kg, tCell, tBox, vbat, nil
}

func (a *App) handleListScales(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := a.requireAuth(w, r)
	if !ok {
		return
	}

	ctx := r.Context()
	rows, err := a.db.QueryContext(
		ctx,
		scaleSelect+` WHERE s.user_id = ? ORDER BY s.created_at ASC, s.id ASC`,
		userID,
	)
	if err != nil {
		writeServerError(w, "list scales query failed", err)
		return
	}
	defer rows.Close()

	var scaleRows []scaleRow
	for rows.Next() {
		var s scaleRow
		if err := rows.Scan(s.scanDest()...); err != nil {
			writeServerError(w, "list scales scan failed", err)
			return
		}
		scaleRows = append(scaleRows, s)
	}
	if err := rows.Err(); err != nil {
		writeServerError(w, "list scales rows err", err)
		return
	}
	rows.Close()

	out := make([]scaleSummary, 0, len(scaleRows))
	for _, s := range scaleRows {
		summary, err := a.buildScaleSummary(ctx, s)
		if err != nil {
			writeServerError(w, "build scale summary failed", err)
			return
		}
		out = append(out, summary)
	}

	writeJSON(w, http.StatusOK, out)
}

func (a *App) handleCreateScale(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := a.requireAuth(w, r)
	if !ok {
		return
	}

	var req struct {
		Name     string `json:"name"`
		ApiaryID *int64 `json:"apiary_id"`
	}
	if herr := decodeJSON(w, r, defaultBodyLimit, &req); herr != nil {
		writeError(w, herr.status, herr.msg)
		return
	}

	name, validName := validateScaleName(req.Name)
	if !validName {
		writeError(w, http.StatusBadRequest, "Název váhy musí mít 1 až 60 znaků.")
		return
	}
	ctx := r.Context()
	if req.ApiaryID != nil {
		ap, err := a.loadApiary(ctx, userID, *req.ApiaryID)
		if err != nil {
			writeServerError(w, "create scale apiary lookup failed", err)
			return
		}
		if ap == nil {
			writeError(w, http.StatusNotFound, "Stanoviště nebylo nalezeno.")
			return
		}
	}

	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		writeServerError(w, "create scale begin tx failed", err)
		return
	}
	defer func() { _ = tx.Rollback() }()

	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM scales WHERE user_id = ?`, userID).Scan(&count); err != nil {
		writeServerError(w, "create scale count failed", err)
		return
	}
	if count >= a.cfg.MaxScalesPerUser {
		writeError(w, http.StatusForbidden, "Dosáhli jste maximálního počtu vah.")
		return
	}

	rawToken, err := randomToken(32)
	if err != nil {
		writeServerError(w, "create scale token failed", err)
		return
	}
	tokenHash := sha256Hex(rawToken)
	now := a.now().Unix()

	var scaleID string
	for attempt := 0; attempt < 5; attempt++ {
		id, err := generateScaleID()
		if err != nil {
			writeServerError(w, "create scale id failed", err)
			return
		}
		_, err = tx.ExecContext(
			ctx,
			`INSERT INTO scales(id, user_id, name, apiary_id, token_hash, share_id, created_at)
			 VALUES (?, ?, ?, ?, ?, NULL, ?)`,
			id, userID, name, req.ApiaryID, tokenHash, now,
		)
		if err == nil {
			scaleID = id
			break
		}
		if !strings.Contains(err.Error(), "UNIQUE") {
			writeServerError(w, "create scale insert failed", err)
			return
		}
	}
	if scaleID == "" {
		writeServerError(w, "create scale id collision", errors.New("could not generate unique scale id"))
		return
	}

	if err := tx.Commit(); err != nil {
		writeServerError(w, "create scale commit failed", err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"id":    scaleID,
		"token": rawToken,
	})
}

func (a *App) handlePatchScale(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := a.requireAuth(w, r)
	if !ok {
		return
	}
	scaleID := r.PathValue("id")

	var req struct {
		Name     *string         `json:"name"`
		ApiaryID optional[int64] `json:"apiary_id"`
		Shared   *bool           `json:"shared"`
	}
	if herr := decodeJSON(w, r, defaultBodyLimit, &req); herr != nil {
		writeError(w, herr.status, herr.msg)
		return
	}

	ctx := r.Context()
	var (
		curName     string
		curApiaryID sql.NullInt64
		curShareID  sql.NullString
	)
	err := a.db.QueryRowContext(
		ctx,
		`SELECT name, apiary_id, share_id FROM scales WHERE id = ? AND user_id = ?`,
		scaleID, userID,
	).Scan(&curName, &curApiaryID, &curShareID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Váha nebyla nalezena.")
		return
	}
	if err != nil {
		writeServerError(w, "patch scale lookup failed", err)
		return
	}

	if req.Name != nil {
		trimmed, valid := validateScaleName(*req.Name)
		if !valid {
			writeError(w, http.StatusBadRequest, "Název váhy musí mít 1 až 60 znaků.")
			return
		}
		curName = trimmed
	}
	if req.ApiaryID.Set {
		curApiaryID = sql.NullInt64{}
		if req.ApiaryID.V != nil {
			curApiaryID = sql.NullInt64{Int64: *req.ApiaryID.V, Valid: true}
		}
	}
	var apiary *apiaryJSON
	if curApiaryID.Valid {
		apiary, err = a.loadApiary(ctx, userID, curApiaryID.Int64)
		if err != nil {
			writeServerError(w, "patch scale apiary lookup failed", err)
			return
		}
		if apiary == nil {
			writeError(w, http.StatusNotFound, "Stanoviště nebylo nalezeno.")
			return
		}
	}
	if req.Shared != nil {
		if *req.Shared {
			if !curShareID.Valid || curShareID.String == "" {
				sid, err := randomToken(16)
				if err != nil {
					writeServerError(w, "patch scale share_id failed", err)
					return
				}
				curShareID = sql.NullString{String: sid, Valid: true}
			}
		} else {
			curShareID = sql.NullString{Valid: false}
		}
	}

	if _, err := a.db.ExecContext(
		ctx,
		`UPDATE scales SET name = ?, apiary_id = ?, share_id = ? WHERE id = ? AND user_id = ?`,
		curName, curApiaryID, curShareID, scaleID, userID,
	); err != nil {
		writeServerError(w, "patch scale update failed", err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":       scaleID,
		"name":     curName,
		"apiary":   apiary,
		"shared":   curShareID.Valid && curShareID.String != "",
		"share_id": nullStringPtr(curShareID),
	})
}

func (a *App) handleRotateScaleToken(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := a.requireAuth(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, defaultBodyLimit)
	scaleID := r.PathValue("id")

	rawToken, err := randomToken(32)
	if err != nil {
		writeServerError(w, "rotate token generate failed", err)
		return
	}

	res, err := a.db.ExecContext(
		r.Context(),
		`UPDATE scales SET token_hash = ? WHERE id = ? AND user_id = ?`,
		sha256Hex(rawToken), scaleID, userID,
	)
	if err != nil {
		writeServerError(w, "rotate token update failed", err)
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeError(w, http.StatusNotFound, "Váha nebyla nalezena.")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"token": rawToken})
}

func (a *App) handleDeleteScale(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := a.requireAuth(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, defaultBodyLimit)
	scaleID := r.PathValue("id")

	res, err := a.db.ExecContext(
		r.Context(),
		`DELETE FROM scales WHERE id = ? AND user_id = ?`,
		scaleID, userID,
	)
	if err != nil {
		writeServerError(w, "delete scale failed", err)
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeError(w, http.StatusNotFound, "Váha nebyla nalezena.")
		return
	}

	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleScaleSeries(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := a.requireAuth(w, r)
	if !ok {
		return
	}
	scaleID := r.PathValue("id")

	days, valid := parseDays(r, 7, 800)
	if !valid {
		writeError(w, http.StatusBadRequest, "Neplatný parametr days.")
		return
	}

	ctx := r.Context()
	var name string
	err := a.db.QueryRowContext(
		ctx,
		`SELECT name FROM scales WHERE id = ? AND user_id = ?`,
		scaleID, userID,
	).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Váha nebyla nalezena.")
		return
	}
	if err != nil {
		writeServerError(w, "series lookup scale failed", err)
		return
	}

	ts, kg, tCell, tBox, vbat, err := a.loadReadings(ctx, scaleID, days)
	if err != nil {
		writeServerError(w, "series load readings failed", err)
		return
	}

	net, events := netWeight(ts, kg, a.cfg.Location)
	dsTs, dsCols := downsample(ts, [][]*float64{kg, net, tCell, tBox, vbat}, 1500)

	writeJSON(w, http.StatusOK, seriesResponse{
		ID:     scaleID,
		Name:   name,
		Days:   days,
		Events: events,
		Ts:     dsTs,
		Kg:     dsCols[0],
		Net:    dsCols[1],
		TCell:  dsCols[2],
		TBox:   dsCols[3],
		VBat:   dsCols[4],
	})
}

func formatOptFloat(v *float64) string {
	if v == nil {
		return ""
	}
	return strconv.FormatFloat(*v, 'f', -1, 64)
}

func (a *App) handleScaleCSV(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := a.requireAuth(w, r)
	if !ok {
		return
	}
	// an export stays in memory until the client has read it all
	if !a.limiter.allow(fmt.Sprintf("csv:%d", userID), 10, 5*time.Minute) {
		writeError(w, http.StatusTooManyRequests, "Příliš mnoho požadavků, zkuste to později.")
		return
	}
	scaleID := r.PathValue("id")

	days, valid := parseDays(r, 30, 3650)
	if !valid {
		writeError(w, http.StatusBadRequest, "Neplatný parametr days.")
		return
	}

	ctx := r.Context()
	var dbScaleID string
	err := a.db.QueryRowContext(
		ctx,
		`SELECT id FROM scales WHERE id = ? AND user_id = ?`,
		scaleID, userID,
	).Scan(&dbScaleID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Váha nebyla nalezena.")
		return
	}
	if err != nil {
		writeServerError(w, "csv lookup scale failed", err)
		return
	}

	ts, kg, tCell, tBox, vbat, err := a.loadReadings(ctx, dbScaleID, days)
	if err != nil {
		writeServerError(w, "csv load readings failed", err)
		return
	}

	net, _ := netWeight(ts, kg, a.cfg.Location)

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.csv"`, dbScaleID))
	w.WriteHeader(http.StatusOK)

	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"time_utc", "unix", "weight_kg", "net_weight_kg", "t_load_cell_c", "t_box_c", "battery_v"})
	for i := range ts {
		_ = cw.Write([]string{
			time.Unix(ts[i], 0).UTC().Format("2006-01-02T15:04:05Z"),
			strconv.FormatInt(ts[i], 10),
			formatOptFloat(kg[i]),
			formatOptFloat(net[i]),
			formatOptFloat(tCell[i]),
			formatOptFloat(tBox[i]),
			formatOptFloat(vbat[i]),
		})
	}
	cw.Flush()
}

func (a *App) handlePublicScale(w http.ResponseWriter, r *http.Request) {
	shareID := r.PathValue("share_id")
	if shareID == "" {
		writeError(w, http.StatusNotFound, "Sdílená váha nebyla nalezena.")
		return
	}

	ctx := r.Context()
	var s scaleRow
	err := a.db.QueryRowContext(
		ctx,
		scaleSelect+` WHERE s.share_id = ?`,
		shareID,
	).Scan(s.scanDest()...)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Sdílená váha nebyla nalezena.")
		return
	}
	if err != nil {
		writeServerError(w, "public scale lookup failed", err)
		return
	}

	summary, err := a.buildScaleSummary(ctx, s)
	if err != nil {
		writeServerError(w, "public scale summary failed", err)
		return
	}

	writeJSON(w, http.StatusOK, publicScaleSummary{
		Name:       summary.Name,
		Location:   s.ApiaryName.String, // the apiary name only, never its coordinates
		Shared:     summary.Shared,
		Status:     summary.Status,
		LastSeen:   summary.LastSeen,
		Kg:         summary.Kg,
		TCell:      summary.TCell,
		TBox:       summary.TBox,
		VBat:       summary.VBat,
		BatteryPct: summary.BatteryPct,
		Change24h:  summary.Change24h,
		Change7d:   summary.Change7d,
		Spark:      summary.Spark,
		Site:       a.cfg.SiteName,
	})
}

func (a *App) handlePublicScaleSeries(w http.ResponseWriter, r *http.Request) {
	shareID := r.PathValue("share_id")
	if shareID == "" {
		writeError(w, http.StatusNotFound, "Sdílená váha nebyla nalezena.")
		return
	}

	days, valid := parseDays(r, 7, 800)
	if !valid {
		writeError(w, http.StatusBadRequest, "Neplatný parametr days.")
		return
	}

	ctx := r.Context()
	var (
		scaleID string
		name    string
	)
	err := a.db.QueryRowContext(
		ctx,
		`SELECT id, name FROM scales WHERE share_id = ?`,
		shareID,
	).Scan(&scaleID, &name)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Sdílená váha nebyla nalezena.")
		return
	}
	if err != nil {
		writeServerError(w, "public series lookup failed", err)
		return
	}

	ts, kg, tCell, tBox, vbat, err := a.loadReadings(ctx, scaleID, days)
	if err != nil {
		writeServerError(w, "public series load readings failed", err)
		return
	}

	net, events := netWeight(ts, kg, a.cfg.Location)
	dsTs, dsCols := downsample(ts, [][]*float64{kg, net, tCell, tBox, vbat}, 1500)

	writeJSON(w, http.StatusOK, publicSeriesResponse{
		Name:   name,
		Days:   days,
		Events: events,
		Ts:     dsTs,
		Kg:     dsCols[0],
		Net:    dsCols[1],
		TCell:  dsCols[2],
		TBox:   dsCols[3],
		VBat:   dsCols[4],
	})
}
