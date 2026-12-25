package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

const maxApiariesPerUser = 50

type apiaryJSON struct {
	ID   int64    `json:"id"`
	Name string   `json:"name"`
	Lat  *float64 `json:"lat"`
	Lon  *float64 `json:"lon"`
}

// optional tells a missing JSON key (Set false) from an explicit null (Set true, V nil).
type optional[T any] struct {
	Set bool
	V   *T
}

func (o *optional[T]) UnmarshalJSON(b []byte) error {
	o.Set = true
	return json.Unmarshal(b, &o.V)
}

func validateApiaryName(s string) (string, bool) {
	trimmed := strings.TrimSpace(s)
	n := utf8.RuneCountInString(trimmed)
	return trimmed, n >= 1 && n <= 80
}

// validateCoords checks both-or-neither and the ranges, and rounds to 6 decimals (~10 cm).
func validateCoords(lat, lon *float64) (sql.NullFloat64, sql.NullFloat64, string) {
	if lat == nil && lon == nil {
		return sql.NullFloat64{}, sql.NullFloat64{}, ""
	}
	if lat == nil || lon == nil {
		return sql.NullFloat64{}, sql.NullFloat64{}, "Zadejte zeměpisnou šířku i délku, nebo ani jednu."
	}
	ok := func(v, lim float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= -lim && v <= lim }
	if !ok(*lat, 90) || !ok(*lon, 180) {
		return sql.NullFloat64{}, sql.NullFloat64{}, "Souřadnice jsou mimo rozsah (šířka −90 až 90, délka −180 až 180)."
	}
	round := func(v float64) sql.NullFloat64 { return sql.NullFloat64{Float64: math.Round(v*1e6) / 1e6, Valid: true} }
	return round(*lat), round(*lon), ""
}

// loadApiary returns nil without error when the apiary does not exist or is not the user's.
func (a *App) loadApiary(ctx context.Context, userID, id int64) (*apiaryJSON, error) {
	var ap apiaryJSON
	var lat, lon sql.NullFloat64
	err := a.db.QueryRowContext(ctx, `SELECT id, name, lat, lon FROM apiaries WHERE id = ? AND user_id = ?`, id, userID).
		Scan(&ap.ID, &ap.Name, &lat, &lon)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	ap.Lat, ap.Lon = nullFloat64Ptr(lat), nullFloat64Ptr(lon)
	return &ap, nil
}

func apiaryIDFromPath(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusNotFound, "Stanoviště nebylo nalezeno.")
		return 0, false
	}
	return id, true
}

func (a *App) handleListApiaries(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := a.requireAuth(w, r)
	if !ok {
		return
	}
	rows, err := a.db.QueryContext(r.Context(),
		`SELECT id, name, lat, lon FROM apiaries WHERE user_id = ? ORDER BY name COLLATE NOCASE, id`, userID)
	if err != nil {
		writeServerError(w, "list apiaries failed", err)
		return
	}
	defer rows.Close()
	out := make([]apiaryJSON, 0)
	for rows.Next() {
		var ap apiaryJSON
		var lat, lon sql.NullFloat64
		if err := rows.Scan(&ap.ID, &ap.Name, &lat, &lon); err != nil {
			writeServerError(w, "list apiaries scan failed", err)
			return
		}
		ap.Lat, ap.Lon = nullFloat64Ptr(lat), nullFloat64Ptr(lon)
		out = append(out, ap)
	}
	if err := rows.Err(); err != nil {
		writeServerError(w, "list apiaries rows err", err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *App) handleCreateApiary(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := a.requireAuth(w, r)
	if !ok {
		return
	}
	var req struct {
		Name string   `json:"name"`
		Lat  *float64 `json:"lat"`
		Lon  *float64 `json:"lon"`
	}
	if herr := decodeJSON(w, r, defaultBodyLimit, &req); herr != nil {
		writeError(w, herr.status, herr.msg)
		return
	}
	name, valid := validateApiaryName(req.Name)
	if !valid {
		writeError(w, http.StatusBadRequest, "Název stanoviště musí mít 1 až 80 znaků.")
		return
	}
	lat, lon, msg := validateCoords(req.Lat, req.Lon)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	ctx := r.Context()
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		writeServerError(w, "create apiary begin tx failed", err)
		return
	}
	defer func() { _ = tx.Rollback() }()
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM apiaries WHERE user_id = ?`, userID).Scan(&count); err != nil {
		writeServerError(w, "create apiary count failed", err)
		return
	}
	if count >= maxApiariesPerUser {
		writeError(w, http.StatusForbidden, "Dosáhli jste maximálního počtu stanovišť.")
		return
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO apiaries(user_id, name, lat, lon, created_at) VALUES (?, ?, ?, ?, ?)`,
		userID, name, lat, lon, a.now().Unix())
	if err != nil {
		writeServerError(w, "create apiary insert failed", err)
		return
	}
	id, _ := res.LastInsertId()
	if err := tx.Commit(); err != nil {
		writeServerError(w, "create apiary commit failed", err)
		return
	}
	a.kickWeather()
	writeJSON(w, http.StatusCreated, apiaryJSON{ID: id, Name: name, Lat: nullFloat64Ptr(lat), Lon: nullFloat64Ptr(lon)})
}

func (a *App) handlePatchApiary(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := a.requireAuth(w, r)
	if !ok {
		return
	}
	id, ok := apiaryIDFromPath(w, r)
	if !ok {
		return
	}
	var req struct {
		Name *string           `json:"name"`
		Lat  optional[float64] `json:"lat"`
		Lon  optional[float64] `json:"lon"`
	}
	if herr := decodeJSON(w, r, defaultBodyLimit, &req); herr != nil {
		writeError(w, herr.status, herr.msg)
		return
	}

	ctx := r.Context()
	cur, err := a.loadApiary(ctx, userID, id)
	if err != nil {
		writeServerError(w, "patch apiary lookup failed", err)
		return
	}
	if cur == nil {
		writeError(w, http.StatusNotFound, "Stanoviště nebylo nalezeno.")
		return
	}
	if req.Name != nil {
		name, valid := validateApiaryName(*req.Name)
		if !valid {
			writeError(w, http.StatusBadRequest, "Název stanoviště musí mít 1 až 80 znaků.")
			return
		}
		cur.Name = name
	}
	if req.Lat.Set != req.Lon.Set {
		writeError(w, http.StatusBadRequest, "Zadejte zeměpisnou šířku i délku, nebo ani jednu.")
		return
	}
	moved := false
	if req.Lat.Set {
		lat, lon, msg := validateCoords(req.Lat.V, req.Lon.V)
		if msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
		newLat, newLon := nullFloat64Ptr(lat), nullFloat64Ptr(lon)
		moved = !sameCoord(cur.Lat, newLat) || !sameCoord(cur.Lon, newLon)
		cur.Lat, cur.Lon = newLat, newLon
	}
	if _, err := a.db.ExecContext(ctx, `UPDATE apiaries SET name = ?, lat = ?, lon = ? WHERE id = ? AND user_id = ?`,
		cur.Name, cur.Lat, cur.Lon, id, userID); err != nil {
		writeServerError(w, "patch apiary update failed", err)
		return
	}
	if moved {
		a.kickWeather()
	}
	writeJSON(w, http.StatusOK, cur)
}

func sameCoord(a, b *float64) bool {
	return a == b || (a != nil && b != nil && *a == *b)
}

func (a *App) handleDeleteApiary(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := a.requireAuth(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, defaultBodyLimit)
	id, ok := apiaryIDFromPath(w, r)
	if !ok {
		return
	}
	// scales.apiary_id is ON DELETE SET NULL: the scales stay, unassigned
	res, err := a.db.ExecContext(r.Context(), `DELETE FROM apiaries WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		writeServerError(w, "delete apiary failed", err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeError(w, http.StatusNotFound, "Stanoviště nebylo nalezeno.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
