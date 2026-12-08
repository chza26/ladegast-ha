package httpserver

import (
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mafeko/ladegast/internal/store"
)

// Paid amounts never change, and a price change only affects sessions
// that started after it took effect.
func TestSettlementsFrozenAndPriceHistory(t *testing.T) {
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

	now := time.Now()
	ago := func(d time.Duration) time.Time { return now.Add(-d) }
	day := 24 * time.Hour
	put := func(id string, start time.Time, kwh float64) {
		_ = st.PutOCPPSession(store.OCPPSession{ID: id, Connector: 1, TxID: id, IDTag: "CARD-A", Start: start, End: start.Add(time.Hour), KWh: kwh})
	}
	put("s1", ago(10*day), 10)
	id, _ := createGuestVia(t, admin, base, createGuestRequest{Name: "Anna", DataSource: "ocpp", RFIDTags: []string{"CARD-A"}, RateGridPerKWh: 0.4})

	settle := func(at time.Time) *http.Response {
		return doJSON(t, admin, http.MethodPost, base+"/admin/guests/"+id+"/settlements", fmt.Sprintf(`{"at":%q}`, at.Format(time.RFC3339)))
	}
	if r := settle(ago(5 * day)); r.StatusCode != http.StatusCreated {
		t.Fatalf("settle status %d", r.StatusCode)
	}
	if g, _ := st.GetGuest(id); g.Settlements[0].Totals == nil || g.Settlements[0].Totals.AmountEUR != 4 {
		t.Fatalf("settlement not frozen at 4 EUR: %+v", g.Settlements[0].Totals)
	}
	if r := settle(ago(6 * day)); r.StatusCode != http.StatusBadRequest {
		t.Errorf("settlement before the last one: status %d, want 400", r.StatusCode)
	}

	put("s2", ago(3*day), 5)
	put("s3", ago(2*time.Hour), 2)
	update := func(rate float64, from time.Time) *http.Response {
		return doJSON(t, admin, http.MethodPut, base+"/admin/guests/"+id,
			fmt.Sprintf(`{"name":"Anna","dataSource":"ocpp","rfidTags":["CARD-A"],"rateGridPerKWh":%v,"pricesValidFrom":%q}`, rate, from.Format(time.RFC3339)))
	}
	r := update(0.5, ago(day))
	var g adminGuest
	mustDecode(t, r, &g)
	if len(g.PriceHistory) != 1 || g.PriceHistory[0].RateGridPerKWh != 0.4 {
		t.Fatalf("price history = %+v, want the old 0.40", g.PriceHistory)
	}
	if r := update(0.6, ago(2*day)); r.StatusCode != http.StatusBadRequest {
		t.Errorf("price change before the last one: status %d, want 400", r.StatusCode)
	}

	var resp settlementsResponse
	mustDecode(t, doJSON(t, admin, http.MethodGet, base+"/admin/guests/"+id+"/view-as/settlements", ""), &resp)
	// settlement stays 4.00 (10 kWh at the old 0.40); open: s2 5 kWh at 0.40 + s3 2 kWh at 0.50
	if resp.Settlements[0].AmountEUR != 4 || math.Abs(resp.Open.AmountEUR-3) > 1e-9 {
		t.Errorf("settled %.2f open %.2f, want 4.00 and 3.00", resp.Settlements[0].AmountEUR, resp.Open.AmountEUR)
	}
}
