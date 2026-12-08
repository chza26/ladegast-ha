package httpserver

import (
	"errors"
	"log"
	"net/http"
	"sort"
	"time"

	"github.com/mafeko/ladegast/internal/evcc"
	"github.com/mafeko/ladegast/internal/idgen"
	"github.com/mafeko/ladegast/internal/store"
)

type settlementView struct {
	ID         string    `json:"id"`
	At         time.Time `json:"at"`
	ChargedKWh float64   `json:"chargedKWh"`
	SolarKWh   float64   `json:"solarKWh"`
	GridKWh    float64   `json:"gridKWh"`
	AmountEUR  float64   `json:"amountEUR"`
}

// openAmount is what has been charged since the last settlement (or ever,
// if there is none) and is therefore still unpaid.
type openAmount struct {
	Since      *time.Time `json:"since"`
	ChargedKWh float64    `json:"chargedKWh"`
	SolarKWh   float64    `json:"solarKWh"`
	GridKWh    float64    `json:"gridKWh"`
	AmountEUR  float64    `json:"amountEUR"`
}

type settlementsResponse struct {
	Settlements []settlementView `json:"settlements"`
	Open        openAmount       `json:"open"`
}

// settlementsFor lists the guest's settlements (oldest first) and the open
// amount since the last one. A settlement's totals are its frozen values;
// settlements without them (older records) are computed from the sessions
// between the previous settlement and this one, and returned in toFreeze so
// the caller can store them.
func settlementsFor(guest store.Guest, sessions []evcc.Session) (resp settlementsResponse, toFreeze map[string]store.SettlementTotals) {
	sts := append([]store.Settlement(nil), guest.Settlements...)
	sort.Slice(sts, func(i, j int) bool { return sts[i].At.Before(sts[j].At) })

	pricing := pricingOf(guest)
	between := func(from, to time.Time) store.SettlementTotals {
		var in []evcc.Session
		for _, sess := range sessions {
			if !sess.Created.Before(from) && (to.IsZero() || sess.Created.Before(to)) {
				in = append(in, sess)
			}
		}
		sum := evcc.Summarize(in, pricing)
		return store.SettlementTotals{ChargedKWh: sum.ChargedKWh, SolarKWh: sum.SolarKWh, GridKWh: sum.GridKWh,
			NightKWh: sum.NightKWh, AmountEUR: sum.CostEUR}
	}

	resp = settlementsResponse{Settlements: make([]settlementView, 0, len(sts))}
	toFreeze = map[string]store.SettlementTotals{}
	var prev time.Time
	for _, st := range sts {
		var t store.SettlementTotals
		if st.Totals != nil {
			t = *st.Totals
		} else {
			t = between(prev, st.At)
			toFreeze[st.ID] = t
		}
		resp.Settlements = append(resp.Settlements, settlementView{
			ID: st.ID, At: st.At, ChargedKWh: t.ChargedKWh,
			SolarKWh: t.SolarKWh, GridKWh: t.GridKWh, AmountEUR: t.AmountEUR,
		})
		prev = st.At
	}
	open := between(prev, time.Time{})
	resp.Open = openAmount{ChargedKWh: open.ChargedKWh, SolarKWh: open.SolarKWh, GridKWh: open.GridKWh, AmountEUR: open.AmountEUR}
	if !prev.IsZero() {
		resp.Open.Since = &prev
	}
	return resp, toFreeze
}

func (s *Server) writeSettlements(w http.ResponseWriter, r *http.Request, guest store.Guest) {
	own, err := s.guestSessions(r.Context(), guest, 0)
	if err != nil {
		writeEVCCError(w, err)
		return
	}
	resp, toFreeze := settlementsFor(guest, own)
	if len(toFreeze) > 0 {
		if err := s.store.FreezeSettlements(guest.ID, toFreeze); err != nil {
			log.Printf("freeze settlements of %s: %v", guest.ID, err)
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleGuestSettlements(w http.ResponseWriter, r *http.Request, guest store.Guest) {
	s.writeSettlements(w, r, guest)
}

func (s *Server) handleAdminViewAsSettlements(w http.ResponseWriter, r *http.Request) {
	guest, err := s.store.GetGuest(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "guest not found")
		return
	}
	s.writeSettlements(w, r, guest)
}

// handleAdminCreateSettlement records that the guest has paid up to now, or
// up to the optional {"at": RFC3339} time in the body.
func (s *Server) handleAdminCreateSettlement(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		At time.Time `json:"at"`
	}
	if err := decodeOptionalJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	now := time.Now()
	if body.At.IsZero() {
		body.At = now
	}
	if body.At.After(now.Add(time.Minute)) {
		writeError(w, http.StatusBadRequest, "settlement time must not be in the future")
		return
	}
	guest, err := s.store.GetGuest(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "guest not found")
		return
	}
	for _, prev := range guest.Settlements {
		if !body.At.After(prev.At) {
			writeError(w, http.StatusBadRequest, "settlement must be after the last settlement")
			return
		}
	}
	st := store.Settlement{ID: idgen.UUID(), At: body.At}
	// Freeze the amount now. If the sessions cannot be read (EVCC down), it
	// is frozen on the next successful read instead.
	if own, err := s.guestSessions(r.Context(), guest, 0); err == nil {
		guest.Settlements = append(guest.Settlements, st)
		_, computed := settlementsFor(guest, own)
		if t, ok := computed[st.ID]; ok {
			st.Totals = &t
		}
	}
	if err := s.store.AddSettlement(id, st); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "guest not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, st)
}

func (s *Server) handleAdminDeleteSettlement(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteSettlement(r.PathValue("id"), r.PathValue("sid")); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "settlement not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
