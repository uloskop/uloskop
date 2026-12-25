package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"regexp"
	"time"
)

// Weather comes from the open data of the Czech Hydrometeorological Institute (CC BY 4.0).
// Whole station files are downloaded and the nearest station is picked here, so the
// coordinates of an apiary never leave this server.

const (
	weatherMaxKm      = 60
	weatherInterval   = 20 * time.Minute
	weatherKickGap    = 2 * time.Minute // at least this long between syncs asked for by users
	weatherMaxHistory = 365 * 86400     // how far back a new apiary is filled in; stored weather is never deleted
	weatherMinHistory = 30 * 86400
	weatherNowMaxAge  = 6 * 3600
	weatherFileLimit  = 32 << 20
)

var (
	errWeatherMissing   = errors.New("no such weather file")
	errWeatherUnchanged = errors.New("weather file unchanged")
	stationIDPattern    = regexp.MustCompile(`^[0-9A-Za-z-]{1,40}$`)
)

type weatherStation struct {
	ID   string
	Name string
	Km   float64
}

type weatherHour struct {
	obs           int64 // time of the newest reading in the hour
	t, hum, wind  *float64
	rain          *float64
	humTs, windTs int64
}

type weatherSync struct {
	client        *http.Client
	kick          chan struct{}
	pause         time.Duration     // between downloads, to be polite
	modified      map[string]string // Last-Modified of files that are rewritten every hour
	stationsAfter time.Time
	missing       map[string]time.Time // older files not published yet, asked for again after 6 hours
}

func newWeatherSync() *weatherSync {
	return &weatherSync{
		client:   &http.Client{Timeout: time.Minute},
		kick:     make(chan struct{}, 1),
		pause:    300 * time.Millisecond,
		modified: map[string]string{},
		missing:  map[string]time.Time{},
	}
}

// kickWeather asks for a sync soon, e.g. after an apiary got a position.
func (a *App) kickWeather() {
	select {
	case a.weather.kick <- struct{}{}:
	default:
	}
}

func (a *App) startWeather(ctx context.Context) {
	if a.cfg.WeatherURL == "" {
		return
	}
	go func() {
		ticker := time.NewTicker(weatherInterval)
		defer ticker.Stop()
		for {
			if err := a.syncWeather(ctx); err != nil && ctx.Err() == nil {
				slog.Error("weather sync failed", "err", err)
			}
			finished := time.Now()
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				continue
			case <-a.weather.kick:
			}
			// Requests of users must not keep the sync running without a pause.
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Until(finished.Add(weatherKickGap))):
			}
		}
	}()
}

// weatherFile downloads one file and returns its rows.
func (a *App) weatherFile(ctx context.Context, path string, conditional bool) ([][]any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.cfg.WeatherURL+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "beehive-scale-server")
	if m := a.weather.modified[path]; conditional && m != "" {
		req.Header.Set("If-Modified-Since", m)
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(a.weather.pause):
	}
	res, err := a.weather.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusNotModified:
		return nil, errWeatherUnchanged
	case http.StatusNotFound:
		return nil, errWeatherMissing
	default:
		return nil, fmt.Errorf("weather file %s: status %d", path, res.StatusCode)
	}
	var file struct {
		Data struct {
			Data struct {
				Values [][]any `json:"values"`
			} `json:"data"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, weatherFileLimit)).Decode(&file); err != nil {
		return nil, fmt.Errorf("weather file %s: %w", path, err)
	}
	if conditional {
		a.weather.modified[path] = res.Header.Get("Last-Modified")
	}
	return file.Data.Data.Values, nil
}

// syncStations stores the stations that measure both temperature and rain every 10 minutes.
func (a *App) syncStations(ctx context.Context) error {
	if a.now().Before(a.weather.stationsAfter) {
		return nil
	}
	var places, elements [][]any
	err := errWeatherMissing
	for back := 0; back < 3 && errors.Is(err, errWeatherMissing); back++ { // today's list appears after midnight
		day := a.now().UTC().AddDate(0, 0, -back).Format("20060102")
		if places, err = a.weatherFile(ctx, "/now/metadata/meta1-"+day+".json", false); err == nil {
			elements, err = a.weatherFile(ctx, "/now/metadata/meta2-"+day+".json", false)
		}
	}
	if err != nil {
		return err
	}
	temp, rain := map[string]bool{}, map[string]bool{}
	for _, r := range elements { // OBS_TYPE, WSI, element, …
		if len(r) < 3 || r[0] != "10M" {
			continue
		}
		id, _ := r[1].(string)
		temp[id] = temp[id] || r[2] == "T"
		rain[id] = rain[id] || r[2] == "SRA10M"
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM weather_stations`); err != nil {
		return err
	}
	n := 0
	for _, r := range places { // WSI, GH_ID, name, longitude, latitude, …
		if len(r) < 5 {
			continue
		}
		id, _ := r[0].(string)
		name, _ := r[2].(string)
		lon, okLon := r[3].(float64)
		lat, okLat := r[4].(float64)
		if !temp[id] || !rain[id] || !okLon || !okLat || !stationIDPattern.MatchString(id) {
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO weather_stations(id, name, lat, lon) VALUES (?, ?, ?, ?)`, id, name, lat, lon); err != nil {
			return err
		}
		n++
	}
	if n == 0 {
		return errors.New("weather station list is empty") // keeps the previous list
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	a.weather.stationsAfter = a.now().Add(24 * time.Hour)
	return nil
}

func distanceKm(lat1, lon1, lat2, lon2 float64) float64 {
	rad := math.Pi / 180
	s := math.Pow(math.Sin((lat2-lat1)*rad/2), 2) +
		math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Pow(math.Sin((lon2-lon1)*rad/2), 2)
	return 2 * 6371 * math.Asin(math.Min(1, math.Sqrt(s)))
}

// nearestStation returns nil when no station is close enough; loaded is false before the first sync.
func (a *App) nearestStation(ctx context.Context, lat, lon float64) (best *weatherStation, loaded bool, err error) {
	rows, err := a.db.QueryContext(ctx, `SELECT id, name, lat, lon FROM weather_stations`)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var s weatherStation
		var sLat, sLon float64
		if err := rows.Scan(&s.ID, &s.Name, &sLat, &sLon); err != nil {
			return nil, false, err
		}
		loaded = true
		s.Km = distanceKm(lat, lon, sLat, sLon)
		if s.Km <= weatherMaxKm && (best == nil || s.Km < best.Km) {
			best = &s
		}
	}
	return best, loaded, rows.Err()
}

func (a *App) syncWeather(ctx context.Context) error {
	rows, err := a.db.QueryContext(ctx, `
		SELECT a.lat, a.lon, (SELECT MIN(r.ts) FROM scales s JOIN readings r ON r.scale_id = s.id WHERE s.apiary_id = a.id)
		FROM apiaries a WHERE a.lat IS NOT NULL AND a.lon IS NOT NULL`)
	if err != nil {
		return err
	}
	type place struct {
		lat, lon float64
		first    sql.NullInt64
	}
	var places []place
	for rows.Next() {
		var p place
		if err := rows.Scan(&p.lat, &p.lon, &p.first); err != nil {
			rows.Close()
			return err
		}
		places = append(places, p)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	if len(places) == 0 {
		return nil
	}
	if err := a.syncStations(ctx); err != nil {
		slog.Error("weather stations not refreshed", "err", err) // the stored list still works
	}

	now := a.now().Unix()
	since := map[string]int64{} // station -> how far back its apiaries need weather
	for _, p := range places {
		st, _, err := a.nearestStation(ctx, p.lat, p.lon)
		if err != nil {
			return err
		}
		if st == nil {
			continue
		}
		from := now - weatherMinHistory
		if p.first.Valid {
			from = min(from, p.first.Int64)
		}
		from = max(from, now-weatherMaxHistory)
		if old, ok := since[st.ID]; !ok || from < old {
			since[st.ID] = from
		}
	}
	// Current weather of every station first, history after it.
	var errs []error
	for id := range since {
		errs = append(errs, a.syncRecentDays(ctx, id))
	}
	for id, from := range since {
		errs = append(errs, a.backfillWeather(ctx, id, from))
	}
	return errors.Join(errs...)
}

// syncRecentDays reads the files of the last three days, which the institute rewrites every hour.
func (a *App) syncRecentDays(ctx context.Context, station string) error {
	for back := 0; back < 3; back++ {
		day := a.now().UTC().AddDate(0, 0, -back).Format("20060102")
		rows, err := a.weatherFile(ctx, "/now/data/10m-"+station+"-"+day+".json", true)
		if errors.Is(err, errWeatherMissing) || errors.Is(err, errWeatherUnchanged) {
			continue
		}
		if err != nil {
			return err
		}
		if err := a.storeWeather(ctx, station, rows, nil); err != nil {
			delete(a.weather.modified, "/now/data/10m-"+station+"-"+day+".json")
			return err
		}
	}
	return nil
}

// backfillWeather loads older days once: whole months where published, single days otherwise.
func (a *App) backfillWeather(ctx context.Context, station string, from int64) error {
	done := map[string]bool{}
	rows, err := a.db.QueryContext(ctx, `SELECT day FROM weather_days WHERE station = ?`, station)
	if err != nil {
		return err
	}
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			rows.Close()
			return err
		}
		done[d] = true
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}

	today := a.now().UTC().Truncate(24 * time.Hour)
	noMonth := map[string]bool{}
	const dir = "/recent/data/10min/"
	for d := today.AddDate(0, 0, -3); d.Unix() > from-86400; d = d.AddDate(0, 0, -1) {
		day, month := d.Format("20060102"), d.Format("200601")
		if done[day] {
			continue
		}
		if month != today.Format("200601") && !noMonth[month] {
			rows, err := a.weatherFile(ctx, dir+d.Format("01")+"/10m-"+station+"-"+month+".json", false)
			if err == nil {
				var days []string
				for x := time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC); x.Month() == d.Month(); x = x.AddDate(0, 0, 1) {
					days = append(days, x.Format("20060102"))
					done[x.Format("20060102")] = true
				}
				if err := a.storeWeather(ctx, station, rows, days); err != nil {
					return err
				}
				continue
			}
			if !errors.Is(err, errWeatherMissing) {
				return err
			}
			noMonth[month] = true
		}
		file := dir + "10m-" + station + "-" + day + ".json"
		if a.now().Before(a.weather.missing[file]) {
			continue
		}
		delete(a.weather.missing, file)
		rows, err := a.weatherFile(ctx, file, false)
		if errors.Is(err, errWeatherMissing) {
			if today.Sub(d) < 45*24*time.Hour {
				a.weather.missing[file] = a.now().Add(6 * time.Hour)
				continue // may still be published
			}
			rows, err = nil, nil
		}
		if err != nil {
			return err
		}
		if err := a.storeWeather(ctx, station, rows, []string{day}); err != nil {
			return err
		}
	}
	return nil
}

// weatherHours folds 10-minute rows into hours: the last temperature, humidity and wind, the sum of rain.
func weatherHours(rows [][]any) map[int64]*weatherHour {
	out := map[int64]*weatherHour{}
	for _, r := range rows { // STATION, ELEMENT, DT, VAL, FLAG, QUALITY
		if len(r) < 4 {
			continue
		}
		element, _ := r[1].(string)
		if element != "T" && element != "H" && element != "F" && element != "SRA10M" {
			continue
		}
		text, _ := r[2].(string)
		at, err := time.Parse(time.RFC3339, text)
		v, ok := r[3].(float64) // a missing value is an empty string
		if err != nil || !ok {
			continue
		}
		ts := at.Unix()
		h := out[ts-ts%3600]
		if h == nil {
			h = &weatherHour{}
			out[ts-ts%3600] = h
		}
		switch element {
		case "T":
			if v >= -60 && v <= 60 && ts >= h.obs {
				h.t, h.obs = &v, ts
			}
		case "H":
			if v >= 0 && v <= 100 && ts >= h.humTs {
				h.hum, h.humTs = &v, ts
			}
		case "F":
			if v >= 0 && v <= 100 && ts >= h.windTs {
				h.wind, h.windTs = &v, ts
			}
		case "SRA10M":
			if v >= 0 && v <= 100 {
				sum := v
				if h.rain != nil {
					sum += *h.rain
				}
				h.rain = &sum
			}
		}
	}
	return out
}

func (a *App) storeWeather(ctx context.Context, station string, rows [][]any, days []string) error {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for ts, h := range weatherHours(rows) {
		if h.obs == 0 {
			h.obs = ts
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO weather(station, ts, obs, t, hum, wind, rain) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			station, ts, h.obs, h.t, h.hum, h.wind, h.rain); err != nil {
			return err
		}
	}
	for _, d := range days {
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO weather_days(station, day) VALUES (?, ?)`, station, d); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type weatherNowJSON struct {
	Ts      int64    `json:"ts"`
	T       *float64 `json:"t"`
	Hum     *float64 `json:"hum"`
	Wind    *float64 `json:"wind"`
	Rain24h *float64 `json:"rain_24h"`
}

type weatherJSON struct {
	Station    *string         `json:"station"`
	DistanceKm float64         `json:"distance_km"`
	Pending    bool            `json:"pending"` // the first download has not finished yet
	Now        *weatherNowJSON `json:"now"`
	Ts         []int64         `json:"ts"`
	T          []*float64      `json:"t"`
	Rain       []*float64      `json:"rain"`
}

func (a *App) handleApiaryWeather(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := a.requireAuth(w, r)
	if !ok {
		return
	}
	id, ok := apiaryIDFromPath(w, r)
	if !ok {
		return
	}
	days, valid := parseDays(r, 7, 800)
	if !valid {
		writeError(w, http.StatusBadRequest, "Neplatný parametr days.")
		return
	}
	ap, err := a.loadApiary(r.Context(), userID, id)
	if err != nil {
		writeServerError(w, "weather load apiary failed", err)
		return
	}
	if ap == nil {
		writeError(w, http.StatusNotFound, "Stanoviště nebylo nalezeno.")
		return
	}
	out := weatherJSON{Ts: []int64{}, T: []*float64{}, Rain: []*float64{}}
	if ap.Lat == nil || ap.Lon == nil || a.cfg.WeatherURL == "" {
		writeJSON(w, http.StatusOK, out)
		return
	}
	st, loaded, err := a.nearestStation(r.Context(), *ap.Lat, *ap.Lon)
	if err != nil {
		writeServerError(w, "weather nearest station failed", err)
		return
	}
	if st == nil {
		out.Pending = !loaded
		writeJSON(w, http.StatusOK, out)
		return
	}
	out.Station, out.DistanceKm = &st.Name, math.Round(st.Km*10)/10

	now := a.now().Unix()
	rows, err := a.db.QueryContext(r.Context(),
		`SELECT ts, obs, t, hum, wind, rain FROM weather WHERE station = ? AND ts >= ? ORDER BY ts`,
		st.ID, now-int64(max(days, 1)*86400))
	if err != nil {
		writeServerError(w, "weather query failed", err)
		return
	}
	defer rows.Close()
	var rain24 *float64
	for rows.Next() {
		var ts, obs int64
		var t, hum, wind, rain sql.NullFloat64
		if err := rows.Scan(&ts, &obs, &t, &hum, &wind, &rain); err != nil {
			writeServerError(w, "weather scan failed", err)
			return
		}
		out.Ts = append(out.Ts, obs) // the temperature is the one measured then
		out.T = append(out.T, nullFloat64Ptr(t))
		out.Rain = append(out.Rain, nullFloat64Ptr(rain))
		if rain.Valid && ts >= now-86400 {
			sum := rain.Float64
			if rain24 != nil {
				sum += *rain24
			}
			rain24 = &sum
		}
		if t.Valid && obs >= now-weatherNowMaxAge {
			out.Now = &weatherNowJSON{Ts: obs, T: nullFloat64Ptr(t), Hum: nullFloat64Ptr(hum), Wind: nullFloat64Ptr(wind)}
		}
	}
	if err := rows.Err(); err != nil {
		writeServerError(w, "weather rows err", err)
		return
	}
	if out.Now != nil {
		out.Now.Rain24h = rain24
	}
	out.Pending = len(out.Ts) == 0
	writeJSON(w, http.StatusOK, out)
}
