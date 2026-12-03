package httpserver

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/mafeko/ladegast/internal/evcc"
	"github.com/mafeko/ladegast/internal/influx"
	"github.com/mafeko/ladegast/internal/store"
)

const (
	socLookback    = 15 * time.Minute // find the SoC value valid at session start
	socConcurrency = 4
	socFinishedAge = 10 * time.Minute // only cache sessions finished at least this long ago
)

// batteryCache memoises, per finished session and settings fingerprint, the
// share of the session spent below the battery threshold.
type batteryCache struct {
	mu sync.Mutex
	m  map[string]float64
}

func (c *batteryCache) get(k string) (float64, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.m[k]
	return v, ok
}

func (c *batteryCache) put(k string, v float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[string]float64{}
	}
	c.m[k] = v
}

func influxConfig(in store.Influx) influx.Config {
	return influx.Config{URL: in.URL, Org: in.Org, Bucket: in.Bucket, Token: in.Token, Measurement: in.Measurement, Field: in.Field}
}

// adjustSessions bills PV energy as grid energy for the part of each session
// during which the house battery was below the configured minimum SoC: that
// PV would otherwise have charged the battery, and the energy would have to
// be bought back later. The SoC history comes from the optional InfluxDB.
// Without it (or on any error) sessions keep EVCC's own solar share.
func (s *Server) adjustSessions(ctx context.Context, sessions []evcc.Session) []evcc.Session {
	set, err := s.store.GetSettings()
	if err != nil || set.BatteryMinSoc <= 0 || !set.Influx.Configured() || len(sessions) == 0 {
		return sessions
	}
	cl := influx.New(influxConfig(set.Influx))
	fp := fmt.Sprintf("%v|%s|%s|%s|%s|%s", set.BatteryMinSoc, set.Influx.URL, set.Influx.Bucket, set.Influx.Measurement, set.Influx.Field, set.Influx.Org)

	out := make([]evcc.Session, len(sessions))
	copy(out, sessions)
	sem := make(chan struct{}, socConcurrency)
	var wg sync.WaitGroup
	for i := range out {
		sess := out[i]
		if sess.SolarPercentage == nil || *sess.SolarPercentage <= 0 || !sess.Finished.After(sess.Created) {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			frac, ok := s.belowFraction(ctx, cl, fp, sess, set.BatteryMinSoc)
			if !ok {
				return
			}
			adj := *sess.SolarPercentage * (1 - frac)
			out[i].SolarPercentage = &adj
		}()
	}
	wg.Wait()
	return out
}

func (s *Server) belowFraction(ctx context.Context, cl *influx.Client, fp string, sess evcc.Session, min float64) (float64, bool) {
	cacheable := time.Since(sess.Finished) > socFinishedAge
	key := fmt.Sprintf("%d|%d|%d|%s", sess.ID, sess.Created.UnixNano(), sess.Finished.UnixNano(), fp)
	if cacheable {
		if v, ok := s.battery.get(key); ok {
			return v, true
		}
	}
	pts, err := cl.Soc(ctx, sess.Created, sess.Finished, socLookback)
	if err != nil {
		log.Printf("battery soc lookup failed: %v", err)
		return 0, false
	}
	frac, ok := influx.BelowFraction(pts, sess.Created, sess.Finished, min)
	if ok && cacheable {
		s.battery.put(key, frac)
	}
	return frac, ok
}

// --- admin settings API ---

type influxView struct {
	URL         string `json:"url"`
	Org         string `json:"org"`
	Bucket      string `json:"bucket"`
	Measurement string `json:"measurement"`
	Field       string `json:"field"`
	TokenSet    bool   `json:"tokenSet"`
}

type settingsView struct {
	BatteryMinSoc float64    `json:"batteryMinSoc"`
	Influx        influxView `json:"influx"`
}

func viewOf(set store.Settings) settingsView {
	return settingsView{
		BatteryMinSoc: set.BatteryMinSoc,
		Influx: influxView{URL: set.Influx.URL, Org: set.Influx.Org, Bucket: set.Influx.Bucket,
			Measurement: set.Influx.Measurement, Field: set.Influx.Field, TokenSet: set.Influx.Token != ""},
	}
}

func (s *Server) handleAdminGetSettings(w http.ResponseWriter, r *http.Request) {
	set, err := s.store.GetSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, viewOf(set))
}

func (s *Server) handleAdminPutSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		BatteryMinSoc float64 `json:"batteryMinSoc"`
		Influx        struct {
			URL         string `json:"url"`
			Org         string `json:"org"`
			Bucket      string `json:"bucket"`
			Measurement string `json:"measurement"`
			Field       string `json:"field"`
			Token       string `json:"token"` // empty = keep the stored token
		} `json:"influx"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.BatteryMinSoc < 0 || body.BatteryMinSoc > 100 {
		writeError(w, http.StatusBadRequest, "batteryMinSoc must be between 0 and 100")
		return
	}
	old, err := s.store.GetSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	in := store.Influx{URL: body.Influx.URL, Org: body.Influx.Org, Bucket: body.Influx.Bucket,
		Measurement: body.Influx.Measurement, Field: body.Influx.Field, Token: body.Influx.Token}
	if in.Token == "" {
		in.Token = old.Influx.Token
	}
	if body.BatteryMinSoc > 0 && !in.Configured() {
		writeError(w, http.StatusBadRequest, "influx url, org, bucket and token are required for a battery minimum")
		return
	}
	if in.Configured() {
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		if err := influx.New(influxConfig(in)).Ping(ctx); err != nil {
			writeError(w, http.StatusBadRequest, "could not query InfluxDB with these settings")
			return
		}
	}
	set := store.Settings{BatteryMinSoc: body.BatteryMinSoc, Influx: in}
	if err := s.store.PutSettings(set); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, viewOf(set))
}
