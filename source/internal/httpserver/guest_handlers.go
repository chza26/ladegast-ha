package httpserver

import (
	"net"
	"net/http"
	"sort"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/mafeko/ladegast/internal/evcc"
	"github.com/mafeko/ladegast/internal/store"
)

func (s *Server) registerPublicRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+s.publicPath("/l/{uuid}/status"), s.handleGuestStatus)
	mux.HandleFunc("POST "+s.publicPath("/l/{uuid}/login"), s.handleGuestLogin)
	mux.HandleFunc("POST "+s.publicPath("/l/{uuid}/logout"), s.requireGuest(s.handleGuestLogout))
	mux.HandleFunc("GET "+s.publicPath("/l/{uuid}/dashboard"), s.requireGuest(s.handleGuestDashboard))
	mux.HandleFunc("GET "+s.publicPath("/l/{uuid}/sessions"), s.requireGuest(s.handleGuestSessions))
	mux.HandleFunc("GET "+s.publicPath("/l/{uuid}/settlements"), s.requireGuest(s.handleGuestSettlements))
	mux.HandleFunc("POST "+s.publicPath("/l/{uuid}/mode"), s.requireGuest(s.handleGuestSetMode))
}

// requireGuest wraps a handler so it only runs when the guest session
// cookie's subject matches the {uuid} in the request path.
func (s *Server) requireGuest(next func(http.ResponseWriter, *http.Request, store.Guest)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uuid := r.PathValue("uuid")
		subject := s.sessionSubject(r, guestCookieName)
		if subject == "" || subject != uuid {
			writeError(w, http.StatusUnauthorized, "not authenticated")
			return
		}
		guest, err := s.store.GetGuest(uuid)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "not authenticated")
			return
		}
		next(w, r, guest)
	}
}

func (s *Server) handleGuestStatus(w http.ResponseWriter, r *http.Request) {
	uuid := r.PathValue("uuid")
	if _, err := s.store.GetGuest(uuid); err != nil {
		writeError(w, http.StatusNotFound, "unknown link")
		return
	}
	authenticated := s.sessionSubject(r, guestCookieName) == uuid
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": authenticated})
}

func (s *Server) handleGuestLogin(w http.ResponseWriter, r *http.Request) {
	uuid := r.PathValue("uuid")
	var body struct {
		PIN string `json:"pin"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	rateLimitKey := clientIP(r) + ":" + uuid
	now := time.Now()
	count, err := s.store.CountRecentFailures(rateLimitKey, now, s.cfg.RateLimitWindow)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if count >= s.cfg.RateLimitMaxAttempts {
		writeError(w, http.StatusTooManyRequests, "too many attempts, try again later")
		return
	}

	guest, err := s.store.GetGuest(uuid)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(guest.PINHash), []byte(body.PIN)) != nil {
		_ = s.store.RecordFailedAttempt(rateLimitKey, now, s.cfg.RateLimitWindow)
		writeError(w, http.StatusUnauthorized, "invalid PIN")
		return
	}

	_ = s.store.ResetAttempts(rateLimitKey)
	if err := s.setSessionCookie(w, guestCookieName, guest.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"name": guest.Name})
}

func (s *Server) handleGuestLogout(w http.ResponseWriter, r *http.Request, _ store.Guest) {
	s.clearSessionCookie(w, guestCookieName)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleGuestDashboard(w http.ResponseWriter, r *http.Request, guest store.Guest) {
	summary, err := s.dashboardSummary(r, guest)
	if err != nil {
		writeEVCCError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

type dashboard struct {
	Guest     guestInfo    `json:"guest"`
	Today     evcc.Summary `json:"today"`
	ThisWeek  evcc.Summary `json:"thisWeek"`
	ThisMonth evcc.Summary `json:"thisMonth"`
	ThisYear  evcc.Summary `json:"thisYear"`
}

type guestInfo struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	RateSolarPerKWh float64 `json:"rateSolarPerKWh"`
	RateGridPerKWh  float64 `json:"rateGridPerKWh"`
	RateNightPerKWh float64 `json:"rateNightPerKWh"`
	PriceSource     string  `json:"priceSource"`
	DataSource      string  `json:"dataSource"`
	// HasCard: the guest has an RFID card, so a running wallbox session can
	// be shown live (also for EVCC guests).
	HasCard bool `json:"hasCard"`
	// Live: the page should poll the live state (wallbox card or EVCC vehicle).
	Live bool `json:"live"`
}

// guestPricing prices a guest's sessions by their start time: with the
// price that was valid then (see store.Guest.PriceHistory).
type guestPricing struct{ g store.Guest }

// pricingOf returns how the guest's sessions are priced.
func pricingOf(g store.Guest) guestPricing { return guestPricing{g} }

// At returns the pricing valid for a session that started at t.
func (p guestPricing) At(t time.Time) evcc.Pricing {
	for _, h := range p.g.PriceHistory {
		if t.Before(h.Until) {
			return pricingFrom(p.g, h.PriceSource, h.RateSolarPerKWh, h.RateGridPerKWh, h.RateNightPerKWh)
		}
	}
	return pricingFrom(p.g, p.g.PriceSource, p.g.RateSolarPerKWh, p.g.RateGridPerKWh, p.g.RateNightPerKWh)
}

// Cost implements evcc.Coster.
func (p guestPricing) Cost(s evcc.Session) float64 { return p.At(s.Created).Cost(s) }

// pricingFrom builds a pricing from rates. OCPP sessions carry no EVCC
// price, so those guests always use their own rates.
func pricingFrom(g store.Guest, source string, solar, grid, night float64) evcc.Pricing {
	return evcc.Pricing{UseEVCC: source == store.PriceSourceEVCC && !g.UsesOCPP(), RateSolarPerKWh: solar,
		RateGridPerKWh: grid, RateNightPerKWh: night}
}

func (s *Server) dashboardSummary(r *http.Request, guest store.Guest) (dashboard, error) {
	now := time.Now()
	own, err := s.guestSessions(r.Context(), guest, now.Year())
	if err != nil {
		return dashboard{}, err
	}

	summarize := func(from time.Time) evcc.Summary {
		var in []evcc.Session
		for _, sess := range own {
			if !sess.Created.Before(from) {
				in = append(in, sess)
			}
		}
		return evcc.Summarize(in, pricingOf(guest))
	}

	return dashboard{
		Guest: guestInfo{ID: guest.ID, Name: guest.Name, RateSolarPerKWh: guest.RateSolarPerKWh, RateGridPerKWh: guest.RateGridPerKWh,
			RateNightPerKWh: guest.RateNightPerKWh, PriceSource: guest.PriceSourceOrDefault(), DataSource: guest.DataSourceOrDefault(),
			HasCard: len(guest.RFIDTags) > 0, Live: guest.UsesOCPP() || len(guest.RFIDTags) > 0 || guest.VehicleName != ""},
		Today:     summarize(startOfDay(now)),
		ThisWeek:  summarize(startOfWeek(now)),
		ThisMonth: summarize(startOfMonth(now)),
		ThisYear:  summarize(startOfYear(now)),
	}, nil
}

// handleGuestSessions returns the guest's complete charging history. The
// frontend caches it and filters by time range client-side, so the range
// picker never triggers another EVCC call.
func (s *Server) handleGuestSessions(w http.ResponseWriter, r *http.Request, guest store.Guest) {
	own, err := s.guestSessions(r.Context(), guest, 0)
	if err != nil {
		writeEVCCError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sessionViews(guest, own, false))
}

type sessionView struct {
	Created    time.Time `json:"created"`
	Finished   time.Time `json:"finished"`
	ChargedKWh float64   `json:"chargedKWh"`
	SolarKWh   float64   `json:"solarKWh"`
	GridKWh    float64   `json:"gridKWh"`
	NightKWh   float64   `json:"nightKWh"`
	Running    bool      `json:"running,omitempty"`
	CostEUR    float64   `json:"costEUR"`
	Manual     bool      `json:"manual,omitempty"`    // added by hand
	Corrected  bool      `json:"corrected,omitempty"` // changed by hand
	// Admin only: what is needed to change or revert a session.
	Key          string `json:"key,omitempty"`
	Hidden       bool   `json:"hidden,omitempty"`
	AdjustmentID string `json:"adjustmentId,omitempty"`
	Note         string `json:"note,omitempty"`
}

// sessionViews renders sessions newest first. Notes and keys are only for
// the admin.
func sessionViews(guest store.Guest, sessions []evcc.Session, admin bool) []sessionView {
	sort.Slice(sessions, func(i, j int) bool { return sessions[i].Created.After(sessions[j].Created) })
	views := make([]sessionView, 0, len(sessions))
	pricing := pricingOf(guest)
	for _, sess := range sessions {
		v := sessionView{
			Created:    sess.Created,
			Finished:   sess.Finished,
			ChargedKWh: sess.ChargedEnergy,
			SolarKWh:   sess.SolarKWh(),
			GridKWh:    sess.GridKWh(),
			NightKWh:   sess.NightKWh,
			Running:    sess.Running,
			CostEUR:    pricing.Cost(sess),
			Manual:     sess.Manual,
			Corrected:  sess.Corrected,
		}
		if admin {
			v.Key, v.Hidden, v.AdjustmentID, v.Note = sess.Key, sess.Hidden, sess.AdjustmentID, sess.Note
		}
		views = append(views, v)
	}
	return views
}

// handleAdminGuestSessions lists all sessions of a guest for editing,
// hidden ones included.
func (s *Server) handleAdminGuestSessions(w http.ResponseWriter, r *http.Request) {
	guest, err := s.store.GetGuest(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "guest not found")
		return
	}
	all, err := s.guestSessionsWith(r.Context(), guest, 0, true)
	if err != nil {
		writeEVCCError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sessionViews(guest, all, true))
}

func (s *Server) handleGuestSetMode(w http.ResponseWriter, r *http.Request, guest store.Guest) {
	var body struct {
		Mode string `json:"mode"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	mode := evcc.Mode(body.Mode)
	if mode != evcc.ModeSmart && mode != evcc.ModeNow {
		writeError(w, http.StatusBadRequest, "mode must be smart or now")
		return
	}
	if err := s.evcc.SetVehicleMode(r.Context(), guest.VehicleName, mode); err != nil {
		writeError(w, http.StatusBadGateway, "could not set mode")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"mode": string(mode)})
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
