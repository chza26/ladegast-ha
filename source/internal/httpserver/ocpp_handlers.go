package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mafeko/ladegast/internal/evcc"
	"github.com/mafeko/ladegast/internal/ocpp"
	"github.com/mafeko/ladegast/internal/store"
)

// SetOCPP attaches the OCPP recorder (optional; nil when Home Assistant's
// API is not available).
func (s *Server) SetOCPP(r *ocpp.Recorder) { s.ocpp = r }

func (s *Server) registerOCPPRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+s.publicPath("/l/{uuid}/live"), s.requireGuest(s.handleGuestLive))
	mux.HandleFunc("GET "+s.adminPath("/guests/{id}/view-as/live"), s.requireAdmin(s.handleAdminViewAsLive))
	mux.HandleFunc("GET "+s.adminPath("/ocpp/settings"), s.requireAdmin(s.handleAdminGetOCPPSettings))
	mux.HandleFunc("PUT "+s.adminPath("/ocpp/settings"), s.requireAdmin(s.handleAdminPutOCPPSettings))
	mux.HandleFunc("GET "+s.adminPath("/ocpp/status"), s.requireAdmin(s.handleAdminOCPPStatus))
	mux.HandleFunc("GET "+s.adminPath("/ocpp/sessions"), s.requireAdmin(s.handleAdminOCPPSessions))
	mux.HandleFunc("PUT "+s.adminPath("/ocpp/sessions/{sid}/guest"), s.requireAdmin(s.handleAdminAssignOCPPSession))
}

// guestSessions returns the guest's sessions from their data source. For
// EVCC guests year limits the request (0 = all); OCPP sessions come from
// Ladegast's own database, including a session in progress.
func (s *Server) guestSessions(ctx context.Context, guest store.Guest, year int) ([]evcc.Session, error) {
	return s.guestSessionsWith(ctx, guest, year, false)
}

// guestSessionsWith returns the guest's sessions (all years for year 0)
// with the admin's manual adjustments applied. includeHidden keeps hidden
// sessions in the list, flagged, for the admin.
func (s *Server) guestSessionsWith(ctx context.Context, guest store.Guest, year int, includeHidden bool) ([]evcc.Session, error) {
	raw, err := s.recordedSessions(ctx, guest, year)
	if err != nil {
		return nil, err
	}
	adj, err := s.store.ListAdjustments(guest.ID)
	if err != nil {
		return nil, err
	}
	return applyAdjustments(raw, adj, year, includeHidden), nil
}

func (s *Server) recordedSessions(ctx context.Context, guest store.Guest, year int) ([]evcc.Session, error) {
	if !guest.UsesOCPP() {
		sessions, err := s.evcc.Sessions(ctx, year, 0)
		if err != nil {
			return nil, err
		}
		own := s.adjustSessions(ctx, evcc.FilterByVehicle(sessions, guest.VehicleName))
		for i := range own {
			if own[i].ID != 0 {
				own[i].Key = fmt.Sprintf("evcc:%d", own[i].ID)
			} else {
				own[i].Key = "evcc:t" + own[i].Created.UTC().Format(time.RFC3339)
			}
		}
		return own, nil
	}
	recorded, err := s.store.ListOCPPSessions()
	if err != nil {
		return nil, err
	}
	var out []evcc.Session
	for _, o := range recorded {
		if o.GuestID == guest.ID && (year == 0 || o.Start.Year() == year) {
			sess := ocppToSession(o.Start, o.End, o.KWh, o.SolarKWh, o.GridNightKWh, false)
			sess.Key = "ocpp:" + o.ID
			out = append(out, sess)
		}
	}
	for _, a := range s.activeFor(guest) {
		out = append(out, ocppToSession(a.Start, a.LastAt, a.KWh(), a.SolarKWh, a.GridNightKWh, true))
	}
	return out, nil
}

func ocppToSession(start, end time.Time, kwh, solar, night float64, running bool) evcc.Session {
	pct := 0.0
	if kwh > 0 {
		pct = solar / kwh * 100
	}
	return evcc.Session{Created: start, Finished: end, ChargedEnergy: kwh, SolarPercentage: &pct, NightKWh: night, Running: running}
}

// activeFor returns sessions in progress started with one of the guest's cards.
// activeFor lists the guest's running wallbox sessions, matched by RFID
// card. This also works for EVCC guests who start charging with a card:
// they see the live state, while billing still comes from EVCC.
func (s *Server) activeFor(guest store.Guest) []store.OCPPActive {
	if len(guest.RFIDTags) == 0 {
		return nil
	}
	active, err := s.store.ListOCPPActive()
	if err != nil {
		return nil
	}
	var out []store.OCPPActive
	for _, a := range active {
		if guest.HasTag(a.IDTag) {
			out = append(out, a)
		}
	}
	return out
}

// --- live view ---

type liveView struct {
	Charging bool `json:"charging"`
	// Waiting: the car is plugged in and the guest's card was recognized,
	// but no power flows yet (e.g. charging starts with the night tariff).
	Waiting bool `json:"waiting,omitempty"`
	// Reason says why no power flows: "car" (the car takes none: full, or a
	// charging time set in the car), or for EVCC loadpoints "plan" (EVCC
	// charging plan), "cheap" (waits for a cheap tariff) or "pv" (waits for
	// solar surplus). Empty: the wallbox has not started yet.
	Reason string `json:"reason,omitempty"`
	// NightStart (HH:MM) hints when the night tariff begins, if it has not.
	NightStart string    `json:"nightStart,omitempty"`
	Since      time.Time `json:"since,omitzero"`
	KWh        float64   `json:"kWh"`
	PowerKW    float64   `json:"powerKW"`
	// CostEUR is the cost so far; omitted when the guest is billed with
	// EVCC's price, which is only known once EVCC has the session.
	CostEUR *float64 `json:"costEUR,omitempty"`
}

// waitingStatuses are OCPP connector states with a car plugged in that is
// not (yet) charging.
var waitingStatuses = map[string]bool{"preparing": true, "suspendedevse": true, "suspendedev": true}

func (s *Server) liveFor(ctx context.Context, guest store.Guest) liveView {
	status := ""
	lastTag := ""
	if s.ocpp != nil {
		st := s.ocpp.Status()
		status, lastTag = strings.ToLower(strings.TrimSpace(st.ChargerStatus)), st.LastIDTag
	}
	waitingHints := func(v *liveView) {
		v.Waiting = true
		if status == "suspendedev" {
			v.Reason = "car"
		}
		if set, err := s.store.GetOCPPSettings(); err == nil && set.NightStart != "" &&
			!ocpp.InWindow(set.NightStart, set.NightEnd, time.Now()) {
			v.NightStart = set.NightStart
		}
	}

	active := s.activeFor(guest)
	if len(active) == 0 {
		// Card recognized, but the wallbox has not started a transaction.
		if guest.HasTag(lastTag) && waitingStatuses[status] {
			var v liveView
			waitingHints(&v)
			return v
		}
		// EVCC guests: the loadpoint EVCC has assigned their vehicle to.
		if !guest.UsesOCPP() {
			if lp, ok := s.evccLoadpointFor(ctx, guest); ok {
				return s.liveFromEVCC(guest, lp)
			}
		}
		return liveView{}
	}
	a := active[0]
	sess := ocppToSession(a.Start, a.LastAt, a.KWh(), a.SolarKWh, a.GridNightKWh, true)
	live := liveView{Charging: true, Since: a.Start, KWh: a.KWh(), PowerKW: a.PowerKW}
	if guest.PriceSourceOrDefault() != store.PriceSourceEVCC || guest.UsesOCPP() {
		cost := pricingOf(guest).Cost(sess)
		live.CostEUR = &cost
	}
	if a.PowerKW < 0.05 && status != "charging" {
		waitingHints(&live)
	}
	return live
}

func (s *Server) handleGuestLive(w http.ResponseWriter, r *http.Request, guest store.Guest) {
	writeJSON(w, http.StatusOK, s.liveFor(r.Context(), guest))
}

func (s *Server) handleAdminViewAsLive(w http.ResponseWriter, r *http.Request) {
	guest, err := s.store.GetGuest(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "guest not found")
		return
	}
	writeJSON(w, http.StatusOK, s.liveFor(r.Context(), guest))
}

// --- admin: settings & status ---

func (s *Server) handleAdminGetOCPPSettings(w http.ResponseWriter, r *http.Request) {
	set, err := s.store.GetOCPPSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, set)
}

func (s *Server) handleAdminPutOCPPSettings(w http.ResponseWriter, r *http.Request) {
	var in store.OCPPSettings
	if !decodeJSON(w, r, &in) {
		return
	}
	in.Device = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(in.Device), "sensor."))
	in.GridPowerEntity = strings.TrimSpace(in.GridPowerEntity)
	for _, c := range in.Connectors {
		if c < 1 || c > 10 {
			writeError(w, http.StatusBadRequest, "connectors must be between 1 and 10")
			return
		}
	}
	if (in.NightStart == "") != (in.NightEnd == "") {
		writeError(w, http.StatusBadRequest, "invalid night window")
		return
	}
	if in.NightStart != "" {
		if _, err := ocpp.ParseClock(in.NightStart); err != nil {
			writeError(w, http.StatusBadRequest, "invalid night window")
			return
		}
		if _, err := ocpp.ParseClock(in.NightEnd); err != nil {
			writeError(w, http.StatusBadRequest, "invalid night window")
			return
		}
	}
	in = in.WithDefaults()
	if err := s.store.PutOCPPSettings(in); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if s.ocpp != nil && in.Enabled {
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		_ = s.ocpp.Poll(ctx) // refresh the status shown right after saving
	}
	writeJSON(w, http.StatusOK, in)
}

type ocppStatusView struct {
	Available bool                `json:"available"` // Home Assistant API reachable at all
	Status    ocpp.Status         `json:"status"`
	Active    []activeSessionView `json:"active"`
	KnownTags []string            `json:"knownTags"`
}

type activeSessionView struct {
	Connector int       `json:"connector"`
	IDTag     string    `json:"idTag"`
	GuestName string    `json:"guestName"`
	Since     time.Time `json:"since"`
	KWh       float64   `json:"kWh"`
	PowerKW   float64   `json:"powerKW"`
}

func (s *Server) handleAdminOCPPStatus(w http.ResponseWriter, r *http.Request) {
	view := ocppStatusView{Available: s.ocpp != nil, Active: []activeSessionView{}, KnownTags: []string{}}
	if s.ocpp != nil {
		view.Status = s.ocpp.Status()
	}
	guests, _ := s.store.ListGuests()
	active, _ := s.store.ListOCPPActive()
	for _, a := range active {
		view.Active = append(view.Active, activeSessionView{Connector: a.Connector, IDTag: a.IDTag,
			GuestName: guestNameForTag(guests, a.IDTag), Since: a.Start, KWh: a.KWh(), PowerKW: a.PowerKW})
	}
	// Cards seen so far, so the admin can pick one instead of typing it.
	seen := map[string]bool{}
	add := func(t string) {
		if t != "" && !seen[strings.ToUpper(t)] {
			seen[strings.ToUpper(t)] = true
			view.KnownTags = append(view.KnownTags, t)
		}
	}
	add(view.Status.LastIDTag)
	for _, a := range active {
		add(a.IDTag)
	}
	if sessions, err := s.store.ListOCPPSessions(); err == nil {
		for _, o := range sessions {
			add(o.IDTag)
		}
	}
	writeJSON(w, http.StatusOK, view)
}

func guestNameForTag(guests []store.Guest, tag string) string {
	for _, g := range guests {
		if g.HasTag(tag) {
			return g.Name
		}
	}
	return ""
}

// --- admin: recorded sessions ---

type ocppSessionView struct {
	store.OCPPSession
	GuestName string `json:"guestName"`
}

func (s *Server) handleAdminOCPPSessions(w http.ResponseWriter, r *http.Request) {
	sessions, err := s.store.ListOCPPSessions()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	guests, _ := s.store.ListGuests()
	names := map[string]string{}
	for _, g := range guests {
		names[g.ID] = g.Name
	}
	onlyUnassigned := r.URL.Query().Get("unassigned") == "1"
	out := make([]ocppSessionView, 0, len(sessions))
	for _, o := range sessions {
		name, ok := names[o.GuestID]
		if o.GuestID != "" && !ok {
			o.GuestID = "" // guest was deleted
		}
		if onlyUnassigned && o.GuestID != "" {
			continue
		}
		out = append(out, ocppSessionView{OCPPSession: o, GuestName: name})
	}
	writeJSON(w, http.StatusOK, out)
}

// handleAdminAssignOCPPSession assigns a recorded session to a guest
// ({"guestId": "..."}) or unassigns it ({"guestId": ""}).
func (s *Server) handleAdminAssignOCPPSession(w http.ResponseWriter, r *http.Request) {
	var body struct {
		GuestID string `json:"guestId"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	sess, err := s.store.GetOCPPSession(r.PathValue("sid"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "session not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if body.GuestID != "" {
		if _, err := s.store.GetGuest(body.GuestID); err != nil {
			writeError(w, http.StatusNotFound, "guest not found")
			return
		}
	}
	sess.GuestID = body.GuestID
	if err := s.store.PutOCPPSession(sess); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, sess)
}

// claimUnassignedSessions gives the guest all unassigned recorded sessions
// started with one of their cards (after a card was added to the guest).
func (s *Server) claimUnassignedSessions(guest store.Guest) {
	if !guest.UsesOCPP() || len(guest.RFIDTags) == 0 {
		return
	}
	sessions, err := s.store.ListOCPPSessions()
	if err != nil {
		return
	}
	for _, o := range sessions {
		if o.GuestID == "" && guest.HasTag(o.IDTag) {
			o.GuestID = guest.ID
			_ = s.store.PutOCPPSession(o)
		}
	}
}

// normalizeTags trims, drops empties and duplicates.
func normalizeTags(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, t := range in {
		t = strings.TrimSpace(t)
		if t == "" || seen[strings.ToUpper(t)] {
			continue
		}
		seen[strings.ToUpper(t)] = true
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

// --- EVCC loadpoints ---

// evccLoadpointFor finds the connected EVCC loadpoint with the guest's
// vehicle. The state is cached briefly: every open guest page polls it.
func (s *Server) evccLoadpointFor(ctx context.Context, guest store.Guest) (evcc.Loadpoint, bool) {
	if s.evcc == nil || guest.VehicleName == "" {
		return evcc.Loadpoint{}, false
	}
	lps, err := s.evccLoadpoints(ctx)
	if err != nil {
		return evcc.Loadpoint{}, false
	}
	for _, lp := range lps {
		if lp.Connected && lp.HasVehicle(guest.VehicleName) {
			return lp, true
		}
	}
	return evcc.Loadpoint{}, false
}

func (s *Server) evccLoadpoints(ctx context.Context) ([]evcc.Loadpoint, error) {
	s.lpCache.mu.Lock()
	defer s.lpCache.mu.Unlock()
	if time.Since(s.lpCache.at) < 10*time.Second {
		return s.lpCache.lps, s.lpCache.err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	s.lpCache.lps, s.lpCache.err = s.evcc.Loadpoints(ctx)
	s.lpCache.at = time.Now()
	return s.lpCache.lps, s.lpCache.err
}

type loadpointCache struct {
	mu  sync.Mutex
	at  time.Time
	lps []evcc.Loadpoint
	err error
}

func (s *Server) liveFromEVCC(guest store.Guest, lp evcc.Loadpoint) liveView {
	kWh := lp.EnergyKWh()
	v := liveView{Charging: true, KWh: kWh, PowerKW: lp.ChargePower / 1000}
	sess := evcc.Session{Created: time.Now(), ChargedEnergy: kWh, SolarPercentage: lp.SessionSolarPercentage, Price: lp.SessionPrice}
	if guest.PriceSourceOrDefault() != store.PriceSourceEVCC || lp.SessionPrice != nil {
		cost := pricingOf(guest).Cost(sess)
		v.CostEUR = &cost
	}
	if lp.Charging && lp.ChargePower >= 50 {
		return v
	}
	v.Waiting = true
	switch {
	case lp.Enabled:
		v.Reason = "car" // EVCC released the charger, but the car takes nothing
	case lp.PlanActive:
		v.Reason = "plan"
	case lp.SmartCostLimit != nil:
		v.Reason = "cheap"
	case lp.Mode == "pv" || lp.Mode == "minpv":
		v.Reason = "pv"
	}
	if set, err := s.store.GetOCPPSettings(); err == nil && set.NightStart != "" &&
		!ocpp.InWindow(set.NightStart, set.NightEnd, time.Now()) {
		v.NightStart = set.NightStart
	}
	return v
}
