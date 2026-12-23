package httpserver

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mafeko/ladegast/internal/store"
)

// An EVCC guest who starts charging with an RFID card sees the session live,
// like the admin does; with EVCC's price the cost is left out until EVCC
// has the session.
func TestLive_EVCCGuestWithCard(t *testing.T) {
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

	_ = st.PutOCPPActive(store.OCPPActive{Connector: 1, TxID: "9", IDTag: "CARD-H", Start: time.Now().Add(-20 * time.Minute),
		StartMeter: 10, LastMeter: 12, LastAt: time.Now(), PowerKW: 7})

	check := func(name string, req createGuestRequest, wantCharging, wantCost bool) {
		t.Helper()
		id, pin := createGuestVia(t, admin, base, req)
		guest := newClientWithJar(t)
		mustPostJSON(t, guest, base+"/public/l/"+id+"/login", map[string]string{"pin": pin})

		var dash struct {
			Guest guestInfo `json:"guest"`
		}
		resp, _ := guest.Get(base + "/public/l/" + id + "/dashboard")
		mustDecode(t, resp, &dash)
		if dash.Guest.HasCard != (len(req.RFIDTags) > 0) {
			t.Errorf("%s: hasCard = %v", name, dash.Guest.HasCard)
		}
		var live liveView
		resp, _ = guest.Get(base + "/public/l/" + id + "/live")
		mustDecode(t, resp, &live)
		if live.Charging != wantCharging || (live.CostEUR != nil) != wantCost {
			t.Errorf("%s: live = %+v, want charging %v, cost shown %v", name, live, wantCharging, wantCost)
		}
		if wantCharging && live.KWh != 2 {
			t.Errorf("%s: kWh = %v, want 2", name, live.KWh)
		}
	}
	check("evcc guest, own rates", createGuestRequest{Name: "Henne", VehicleName: "vehicle_1", RFIDTags: []string{"CARD-H"}, RateGridPerKWh: 0.3}, true, true)
	check("evcc guest, evcc price", createGuestRequest{Name: "Huhn", VehicleName: "vehicle_2", RFIDTags: []string{"CARD-H"}, PriceSource: "evcc"}, true, false)
	check("evcc guest without card", createGuestRequest{Name: "Ben", VehicleName: "vehicle_3"}, false, false)
}
