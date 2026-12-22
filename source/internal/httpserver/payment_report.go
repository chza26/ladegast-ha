package httpserver

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/mafeko/ladegast/internal/store"
)

// "Ich habe überwiesen": the guest reports a transfer of the open amount;
// the admin confirms it (as a settlement) or answers "nicht erhalten".

func (s *Server) registerPaymentReportRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST "+s.publicPath("/l/{uuid}/payment-report"), s.requireGuest(s.handleGuestReportPayment))
	mux.HandleFunc("DELETE "+s.publicPath("/l/{uuid}/payment-report"), s.requireGuest(s.handleGuestWithdrawPayment))
	mux.HandleFunc("DELETE "+s.adminPath("/guests/{id}/payment-report"), s.requireAdmin(s.handleAdminRejectPayment))
}

func (s *Server) handleGuestReportPayment(w http.ResponseWriter, r *http.Request, guest store.Guest) {
	if guest.PaymentReport.Pending() {
		writeJSON(w, http.StatusOK, guest.PaymentReport) // already reported
		return
	}
	own, err := s.guestSessions(r.Context(), guest, 0)
	if err != nil {
		writeEVCCError(w, err)
		return
	}
	resp, _ := settlementsFor(guest, own)
	amount := roundCents(resp.Open.AmountEUR)
	if amount < 0.01 {
		writeError(w, http.StatusBadRequest, "nothing to pay")
		return
	}
	rep := &store.PaymentReport{ReportedAt: time.Now(), AmountEUR: amount}
	if err := s.store.SetPaymentReport(guest.ID, rep); err != nil {
		log.Printf("payment report %s: %v", guest.ID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	log.Printf("zahlung: %s meldet %.2f € überwiesen", guest.Name, amount)
	writeJSON(w, http.StatusCreated, rep)
}

// handleGuestWithdrawPayment takes back a report (or dismisses a rejected one).
func (s *Server) handleGuestWithdrawPayment(w http.ResponseWriter, r *http.Request, guest store.Guest) {
	if err := s.store.SetPaymentReport(guest.ID, nil); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleAdminRejectPayment(w http.ResponseWriter, r *http.Request) {
	err := s.store.RejectPaymentReport(r.PathValue("id"), time.Now())
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "payment report not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
