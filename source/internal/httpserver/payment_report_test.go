package httpserver

import (
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mafeko/ladegast/internal/store"
)

func TestPaymentReport_ReportRejectConfirm(t *testing.T) {
	evccSrv := fakeEVCC(t)
	defer evccSrv.Close()
	srv, st, cfg := testServer(t, evccSrv.URL)
	cfg.AdminUsername, cfg.AdminPassword = "admin", "s3cret-password"
	if err := EnsureAdminBootstrap(st, cfg); err != nil {
		t.Fatal(err)
	}
	httpSrv := httptest.NewServer(srv.Handler())
	defer httpSrv.Close()
	base := httpSrv.URL
	admin := newClientWithJar(t)
	mustPostJSON(t, admin, base+"/admin/login", map[string]string{"username": "admin", "password": "s3cret-password"})

	ago := time.Now().Add(-48 * time.Hour)
	_ = st.PutOCPPSession(store.OCPPSession{ID: "s1", TxID: "1", IDTag: "CARD-A", Start: ago, End: ago, KWh: 10})
	id, pin := createGuestVia(t, admin, base, createGuestRequest{Name: "Anna", DataSource: "ocpp", RFIDTags: []string{"CARD-A"}, RateGridPerKWh: 0.4})
	guest := newClientWithJar(t)
	mustPostJSON(t, guest, base+"/public/l/"+id+"/login", map[string]string{"pin": pin})
	gURL := base + "/public/l/" + id

	report := func() *store.PaymentReport {
		t.Helper()
		var resp settlementsResponse
		mustDecode(t, doJSON(t, guest, http.MethodGet, gURL+"/settlements", ""), &resp)
		return resp.PaymentReport
	}
	adminReport := func() *store.PaymentReport {
		t.Helper()
		var gs []adminGuest
		mustDecode(t, doJSON(t, admin, http.MethodGet, base+"/admin/guests", ""), &gs)
		return gs[0].PaymentReport
	}

	if report() != nil {
		t.Fatal("report before reporting")
	}
	if r := doJSON(t, guest, http.MethodPost, gURL+"/payment-report", ""); r.StatusCode != http.StatusCreated {
		t.Fatalf("report status %d", r.StatusCode)
	}
	if rep := adminReport(); !rep.Pending() || math.Abs(rep.AmountEUR-4) > 1e-9 {
		t.Fatalf("admin sees %+v", rep)
	}
	// Reporting twice keeps the first report.
	if r := doJSON(t, guest, http.MethodPost, gURL+"/payment-report", ""); r.StatusCode != http.StatusOK {
		t.Fatalf("second report status %d", r.StatusCode)
	}

	// Admin: not received.
	if r := doJSON(t, admin, http.MethodDelete, base+"/admin/guests/"+id+"/payment-report", ""); r.StatusCode != http.StatusNoContent {
		t.Fatalf("reject status %d", r.StatusCode)
	}
	if rep := report(); rep == nil || rep.RejectedAt == nil {
		t.Fatalf("guest sees %+v", rep)
	}
	if r := doJSON(t, admin, http.MethodDelete, base+"/admin/guests/"+id+"/payment-report", ""); r.StatusCode != http.StatusNotFound {
		t.Fatalf("second reject status %d", r.StatusCode)
	}

	// Report again, withdraw, report again.
	doJSON(t, guest, http.MethodPost, gURL+"/payment-report", "")
	if !report().Pending() {
		t.Fatal("not pending after reporting again")
	}
	doJSON(t, guest, http.MethodDelete, gURL+"/payment-report", "")
	if report() != nil {
		t.Fatal("not withdrawn")
	}
	doJSON(t, guest, http.MethodPost, gURL+"/payment-report", "")

	// Admin confirms: a settlement with the reported amount clears the report.
	if r := doJSON(t, admin, http.MethodPost, base+"/admin/guests/"+id+"/settlements", `{"paidEUR":4}`); r.StatusCode != http.StatusCreated {
		t.Fatalf("settle status %d", r.StatusCode)
	}
	if report() != nil || adminReport() != nil {
		t.Fatal("report not cleared by settlement")
	}
	// Nothing open any more.
	if r := doJSON(t, guest, http.MethodPost, gURL+"/payment-report", ""); r.StatusCode != http.StatusBadRequest {
		t.Fatalf("report with nothing open: status %d", r.StatusCode)
	}
	// Other guests' links cannot report.
	if r := doJSON(t, guest, http.MethodPost, base+"/public/l/other/payment-report", ""); r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("foreign report status %d", r.StatusCode)
	}
}
