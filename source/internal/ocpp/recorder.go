// Package ocpp records charging sessions from Home Assistant's OCPP
// integration. It polls the charger's sensors, detects the start and end of
// a transaction, follows the energy meter in between and splits the energy
// into solar and grid (using the house's grid power) and day/night.
package ocpp

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mafeko/ladegast/internal/hass"
	"github.com/mafeko/ladegast/internal/store"
)

// startTagWindow: during the first minutes of a session the RFID tag is
// re-read, in case the id_tag sensor updates after the transaction id.
const startTagWindow = 2 * time.Minute

// StateReader is the part of the Home Assistant client the recorder needs.
type StateReader interface {
	State(ctx context.Context, entityID string) (hass.State, error)
}

// Status describes the last poll, for the admin UI.
type Status struct {
	Enabled       bool      `json:"enabled"`
	LastPoll      time.Time `json:"lastPoll"`
	LastError     string    `json:"lastError"`
	ChargerStatus string    `json:"chargerStatus"`
	LastIDTag     string    `json:"lastIdTag"`
	GridPowerKW   *float64  `json:"gridPowerKW"`
}

type Recorder struct {
	store *store.Store
	ha    StateReader
	now   func() time.Time

	mu     sync.Mutex
	status Status
}

func NewRecorder(st *store.Store, ha StateReader) *Recorder {
	return &Recorder{store: st, ha: ha, now: time.Now}
}

// Status returns the result of the last poll.
func (r *Recorder) Status() Status {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.status
}

// Run polls every interval until ctx is done.
func (r *Recorder) Run(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		if err := r.Poll(ctx); err != nil {
			log.Printf("ocpp: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Poll reads the charger once and updates/finishes sessions.
func (r *Recorder) Poll(ctx context.Context) error {
	set, err := r.store.GetOCPPSettings()
	if err != nil {
		return err
	}
	st := Status{Enabled: set.Enabled, LastPoll: r.now()}
	defer func() {
		r.mu.Lock()
		r.status = st
		r.mu.Unlock()
	}()
	if !set.Enabled {
		return nil
	}
	err = r.poll(ctx, set, &st)
	if err != nil {
		st.LastError = err.Error()
	}
	return err
}

func (r *Recorder) poll(ctx context.Context, set store.OCPPSettings, st *Status) error {
	dev := set.Device
	now := r.now()

	if s, err := r.ha.State(ctx, "sensor."+dev+"_status"); err == nil {
		st.ChargerStatus = s.State
	} else if errors.Is(err, hass.ErrNotFound) {
		return fmt.Errorf("Sensor sensor.%s_status nicht gefunden – Gerätename prüfen", dev)
	} else {
		return err
	}

	tag := ""
	if s, err := r.ha.State(ctx, "sensor."+dev+"_id_tag"); err == nil && s.Known() {
		tag = strings.TrimSpace(s.State)
	}
	st.LastIDTag = tag

	gridKW, gridOK := 0.0, false
	if set.GridPowerEntity != "" {
		s, err := r.ha.State(ctx, set.GridPowerEntity)
		if err != nil {
			return fmt.Errorf("Netzbezug-Sensor %s: %w", set.GridPowerEntity, err)
		}
		if v, ok := hass.PowerKW(s); ok {
			if set.GridPowerExportPositive {
				v = -v
			}
			gridKW, gridOK = v, true
			st.GridPowerKW = &v
		}
	}

	night, err := parseWindow(set.NightStart, set.NightEnd)
	if err != nil {
		return err
	}

	var errs []error
	for _, n := range set.Connectors {
		if err := r.pollConnector(ctx, dev, n, tag, gridKW, gridOK, night, now); err != nil {
			errs = append(errs, fmt.Errorf("Anschluss %d: %w", n, err))
		}
	}
	return errors.Join(errs...)
}

func (r *Recorder) pollConnector(ctx context.Context, dev string, n int, tag string, gridKW float64, gridOK bool, night window, now time.Time) error {
	prefix := fmt.Sprintf("sensor.%s_connector_%d_", dev, n)
	txS, err := r.ha.State(ctx, prefix+"transaction_id")
	if err != nil {
		return err
	}
	tx := strings.TrimSpace(txS.State)
	active := txS.Known() && tx != "0"

	meter, meterOK := 0.0, false
	if s, err := r.ha.State(ctx, prefix+"energy_active_import_register"); err == nil {
		meter, meterOK = hass.EnergyKWh(s)
	}

	act, found, err := r.store.GetOCPPActive(n)
	if err != nil {
		return err
	}

	if found && (!active || act.TxID != tx) {
		if meterOK {
			accumulate(&act, meter, gridKW, gridOK, night, now)
		}
		if err := r.finish(act, now); err != nil {
			return err
		}
		found = false
	}
	if !active {
		return nil
	}

	if !found {
		start := now
		if s, err := r.ha.State(ctx, prefix+"time_session"); err == nil {
			if mins, ok := s.Number(); ok && mins > 0 && mins < 7*24*60 {
				start = now.Add(-time.Duration(mins * float64(time.Minute)))
			}
		}
		startMeter, ok := 0.0, false
		if s, err := r.ha.State(ctx, prefix+"energy_meter_start"); err == nil {
			startMeter, ok = hass.EnergyKWh(s)
		}
		if !ok || (meterOK && startMeter > meter) {
			if !meterOK {
				return errors.New("Zählerstand unbekannt, Ladung wird beim nächsten Abruf erfasst")
			}
			startMeter = meter
		}
		act = store.OCPPActive{Connector: n, TxID: tx, IDTag: tag, Start: start, StartMeter: startMeter, LastMeter: startMeter, LastAt: now}
	} else if tag != "" && (act.IDTag == "" || now.Sub(act.Start) < startTagWindow) {
		act.IDTag = tag
	}

	if meterOK {
		accumulate(&act, meter, gridKW, gridOK, night, now)
	}
	return r.store.PutOCPPActive(act)
}

// accumulate adds the energy charged since the last reading and splits it
// into solar and grid: the grid covers the car's power up to the house's
// current grid import, the rest is solar.
func accumulate(a *store.OCPPActive, meter, gridKW float64, gridOK bool, night window, now time.Time) {
	dE := meter - a.LastMeter
	dt := now.Sub(a.LastAt).Hours()
	if dE < 0 { // meter reset or replaced
		a.LastMeter, a.LastAt = meter, now
		return
	}
	pEV := 0.0
	if dt > 0 {
		pEV = dE / dt
	}
	if dE == 0 {
		a.PowerKW = 0
		a.LastAt = now
		return
	}
	gridFrac := 1.0
	if gridOK {
		switch {
		case pEV > 0:
			gridFrac = clamp(gridKW/pEV, 0, 1)
		case gridKW <= 0:
			gridFrac = 0
		}
	}
	gridE := dE * gridFrac
	a.SolarKWh += dE - gridE
	if night.contains(a.LastAt.Add(now.Sub(a.LastAt) / 2)) {
		a.GridNightKWh += gridE
	}
	a.LastMeter, a.LastAt, a.PowerKW = meter, now, pEV
}

func (r *Recorder) finish(a store.OCPPActive, now time.Time) error {
	guestID := ""
	if a.IDTag != "" {
		guests, err := r.store.ListGuests()
		if err != nil {
			return err
		}
		for _, g := range guests {
			if g.HasTag(a.IDTag) {
				guestID = g.ID
				break
			}
		}
	}
	sess := store.OCPPSession{
		ID:           fmt.Sprintf("%d-%s-%d", a.Connector, a.TxID, a.Start.Unix()),
		Connector:    a.Connector,
		TxID:         a.TxID,
		IDTag:        a.IDTag,
		GuestID:      guestID,
		Start:        a.Start,
		End:          now,
		KWh:          a.KWh(),
		SolarKWh:     a.SolarKWh,
		GridNightKWh: a.GridNightKWh,
	}
	if sess.KWh > 0.01 { // ignore plug-ins without energy
		if err := r.store.PutOCPPSession(sess); err != nil {
			return err
		}
		log.Printf("ocpp: Ladevorgang gespeichert: Anschluss %d, %.2f kWh, Karte %q", a.Connector, sess.KWh, a.IDTag)
	}
	return r.store.DeleteOCPPActive(a.Connector)
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// window is a daily time range in local time, e.g. 22:00-06:00. The zero
// value contains nothing.
type window struct {
	set        bool
	start, end int // minutes after midnight
}

func parseWindow(start, end string) (window, error) {
	if start == "" && end == "" {
		return window{}, nil
	}
	s, err := ParseClock(start)
	if err != nil {
		return window{}, err
	}
	e, err := ParseClock(end)
	if err != nil {
		return window{}, err
	}
	return window{set: s != e, start: s, end: e}, nil
}

// ParseClock parses "HH:MM" into minutes after midnight.
func ParseClock(v string) (int, error) {
	h, m, ok := strings.Cut(strings.TrimSpace(v), ":")
	hh, err1 := strconv.Atoi(h)
	mm, err2 := strconv.Atoi(m)
	if !ok || err1 != nil || err2 != nil || hh < 0 || hh > 23 || mm < 0 || mm > 59 {
		return 0, fmt.Errorf("ungültige Uhrzeit %q (erwartet HH:MM)", v)
	}
	return hh*60 + mm, nil
}

func (w window) contains(t time.Time) bool {
	if !w.set {
		return false
	}
	t = t.Local()
	m := t.Hour()*60 + t.Minute()
	if w.start < w.end {
		return m >= w.start && m < w.end
	}
	return m >= w.start || m < w.end
}

// InWindow reports whether t lies in the HH:MM window start–end (which may
// span midnight); false if no window is set or it is invalid.
func InWindow(start, end string, t time.Time) bool {
	w, err := parseWindow(start, end)
	return err == nil && w.contains(t)
}
