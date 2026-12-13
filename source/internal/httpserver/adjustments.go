package httpserver

import (
	"errors"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mafeko/ladegast/internal/evcc"
	"github.com/mafeko/ladegast/internal/idgen"
	"github.com/mafeko/ladegast/internal/store"
)

// applyAdjustments applies the admin's manual changes to recorded sessions:
// edits replace energy and price, hides drop the session (or flag it when
// includeHidden), adds append sessions that were never recorded. For year
// != 0 only added sessions of that year are included, like the recorded ones.
func applyAdjustments(sessions []evcc.Session, adj []store.Adjustment, year int, includeHidden bool) []evcc.Session {
	byTarget := map[string]store.Adjustment{}
	var adds []store.Adjustment
	for _, a := range adj { // oldest first: a later change wins
		switch a.Kind {
		case store.AdjustAdd:
			adds = append(adds, a)
		case store.AdjustEdit, store.AdjustHide:
			byTarget[a.Target] = a
		}
	}

	out := make([]evcc.Session, 0, len(sessions)+len(adds))
	for _, s := range sessions {
		a, ok := byTarget[s.Key]
		if !ok || s.Key == "" {
			out = append(out, s)
			continue
		}
		s.AdjustmentID = a.ID
		s.Note = a.Note
		if a.Kind == store.AdjustHide {
			if includeHidden {
				s.Hidden = true
				out = append(out, s)
			}
			continue
		}
		setManualValues(&s, a)
		s.Corrected = true
		out = append(out, s)
	}
	for _, a := range adds {
		if year != 0 && a.Start.Year() != year {
			continue
		}
		s := evcc.Session{Created: a.Start, Finished: a.Start, Key: "manual:" + a.ID, Manual: true, Note: a.Note, AdjustmentID: a.ID}
		setManualValues(&s, a)
		out = append(out, s)
	}
	return out
}

// setManualValues sets energy and a fixed price. A manual entry has no
// solar/grid split: it counts as grid energy at the given price.
func setManualValues(s *evcc.Session, a store.Adjustment) {
	zero, price := 0.0, a.PriceEUR
	s.ChargedEnergy = a.KWh
	s.SolarPercentage = &zero
	s.NightKWh = 0
	s.FixedCost = &price
}

type adjustmentRequest struct {
	Kind     string    `json:"kind"`
	Target   string    `json:"target"`
	Start    time.Time `json:"start"`
	KWh      float64   `json:"kWh"`
	PriceEUR float64   `json:"priceEUR"`
	Note     string    `json:"note"`
}

// lastSettlement returns the time of the guest's latest settlement (zero if none).
func lastSettlement(g store.Guest) time.Time {
	var last time.Time
	for _, st := range g.Settlements {
		if st.At.After(last) {
			last = st.At
		}
	}
	return last
}

const errSettled = "session lies in a settled period"

// handleAdminCreateAdjustment adds a session by hand, or corrects or hides a
// recorded one. Only sessions after the last settlement can be changed, so
// paid amounts stay consistent.
func (s *Server) handleAdminCreateAdjustment(w http.ResponseWriter, r *http.Request) {
	guest, err := s.store.GetGuest(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "guest not found")
		return
	}
	var body adjustmentRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	body.Note = strings.TrimSpace(body.Note)
	if utf8.RuneCountInString(body.Note) > 200 {
		writeError(w, http.StatusBadRequest, "note too long")
		return
	}
	if body.Kind != store.AdjustHide {
		if !(body.KWh > 0 && body.KWh <= 1000) || !(body.PriceEUR >= 0 && body.PriceEUR <= 10000) || math.IsNaN(body.PriceEUR) {
			writeError(w, http.StatusBadRequest, "invalid energy or price")
			return
		}
	}
	settled := lastSettlement(guest)
	a := store.Adjustment{ID: idgen.UUID(), GuestID: guest.ID, Kind: body.Kind, KWh: body.KWh,
		PriceEUR: math.Round(body.PriceEUR*100) / 100, Note: body.Note, CreatedAt: time.Now()}

	switch body.Kind {
	case store.AdjustAdd:
		if body.Start.IsZero() || body.Start.After(time.Now().Add(time.Minute)) {
			writeError(w, http.StatusBadRequest, "invalid start time")
			return
		}
		if !body.Start.After(settled) {
			writeError(w, http.StatusBadRequest, errSettled)
			return
		}
		a.Start = body.Start
	case store.AdjustEdit, store.AdjustHide:
		sessions, err := s.guestSessionsWith(r.Context(), guest, 0, true)
		if err != nil {
			writeEVCCError(w, err)
			return
		}
		var target *evcc.Session
		for i := range sessions {
			if body.Target != "" && sessions[i].Key == body.Target && !sessions[i].Manual {
				target = &sessions[i]
			}
		}
		if target == nil {
			writeError(w, http.StatusNotFound, "session not found")
			return
		}
		if !target.Created.After(settled) {
			writeError(w, http.StatusBadRequest, errSettled)
			return
		}
		a.Target, a.Start = target.Key, target.Created
		// Replace an earlier correction of the same session.
		if target.AdjustmentID != "" {
			_ = s.store.DeleteAdjustment(target.AdjustmentID)
		}
	default:
		writeError(w, http.StatusBadRequest, "kind must be add, edit or hide")
		return
	}
	if err := s.store.PutAdjustment(a); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

// handleAdminDeleteAdjustment reverts a manual change: an added session
// disappears, a corrected or hidden one shows its recorded values again.
func (s *Server) handleAdminDeleteAdjustment(w http.ResponseWriter, r *http.Request) {
	guest, err := s.store.GetGuest(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "guest not found")
		return
	}
	a, err := s.store.GetAdjustment(r.PathValue("aid"))
	if errors.Is(err, store.ErrNotFound) || (err == nil && a.GuestID != guest.ID) {
		writeError(w, http.StatusNotFound, "adjustment not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !a.Start.After(lastSettlement(guest)) {
		writeError(w, http.StatusBadRequest, errSettled)
		return
	}
	if err := s.store.DeleteAdjustment(a.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
