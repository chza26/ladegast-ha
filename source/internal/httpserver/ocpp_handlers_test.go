package httpserver

import (
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mafeko/ladegast/internal/store"
)

func TestOCPPGuest_SessionsAssignmentCostAndLive(t *testing.T) {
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

	start := time.Now().Add(-3 * time.Hour)
	// Recorded before the card was known: 10 kWh, 4 solar, 2 of the 6 grid at night.
	_ = st.PutOCPPSession(store.OCPPSession{ID: "s1", Connector: 1, TxID: "1", IDTag: "CARD-A",
		Start: start, End: start.Add(time.Hour), KWh: 10, SolarKWh: 4, GridNightKWh: 2})
	_ = st.PutOCPPSession(store.OCPPSession{ID: "s2", Connector: 1, TxID: "2", IDTag: "CARD-X",
		Start: start, End: start.Add(time.Hour), KWh: 5})

	// OCPP guest without vehicle name; the card claims the unassigned session.
	id, pin := createGuestVia(t, admin, base, createGuestRequest{Name: "Anna", DataSource: "ocpp",
		RFIDTags: []string{" card-a ", "CARD-A"}, RateSolarPerKWh: 0.1, RateGridPerKWh: 0.4, RateNightPerKWh: 0.2})
	if s, _ := st.GetOCPPSession("s1"); s.GuestID != id {
		t.Fatalf("s1 guest = %q, want claimed by %q", s.GuestID, id)
	}

	// Unassigned list holds only the foreign card's session; assign it by hand.
	var unassigned []ocppSessionView
	resp, _ := admin.Get(base + "/admin/ocpp/sessions?unassigned=1")
	mustDecode(t, resp, &unassigned)
	if len(unassigned) != 1 || unassigned[0].ID != "s2" {
		t.Fatalf("unassigned = %+v, want s2", unassigned)
	}
	if r := doJSON(t, admin, http.MethodPut, base+"/admin/ocpp/sessions/s2/guest", `{"guestId":"`+id+`"}`); r.StatusCode != http.StatusOK {
		t.Fatalf("assign status = %d", r.StatusCode)
	}

	// A session in progress with the guest's card.
	_ = st.PutOCPPActive(store.OCPPActive{Connector: 1, TxID: "3", IDTag: "CARD-A", Start: time.Now().Add(-30 * time.Minute),
		StartMeter: 100, LastMeter: 103, LastAt: time.Now(), PowerKW: 6})

	guest := newClientWithJar(t)
	mustPostJSON(t, guest, base+"/public/l/"+id+"/login", map[string]string{"pin": pin})

	var sessions []struct {
		ChargedKWh, SolarKWh, GridKWh, NightKWh, CostEUR float64
		Running                                          bool
	}
	resp, _ = guest.Get(base + "/public/l/" + id + "/sessions")
	mustDecode(t, resp, &sessions)
	if len(sessions) != 3 {
		t.Fatalf("sessions = %+v, want 2 recorded + 1 running", sessions)
	}
	var total float64
	running := 0
	for _, s := range sessions {
		total += s.CostEUR
		if s.Running {
			running++
		}
	}
	// s1: 4*0.1 + 4*0.4 + 2*0.2 = 2.4; s2: 5*0.4 = 2.0; running: 3*0.4 = 1.2
	if running != 1 || math.Abs(total-5.6) > 1e-9 {
		t.Errorf("total cost = %v (running %d), want 5.6 with 1 running", total, running)
	}

	var live liveView
	resp, _ = guest.Get(base + "/public/l/" + id + "/live")
	mustDecode(t, resp, &live)
	if !live.Charging || live.KWh != 3 || live.PowerKW != 6 || live.CostEUR == nil || math.Abs(*live.CostEUR-1.2) > 1e-9 {
		t.Errorf("live = %+v, want charging 3 kWh 6 kW 1.20 EUR", live)
	}

	var status ocppStatusView
	resp, _ = admin.Get(base + "/admin/ocpp/status")
	mustDecode(t, resp, &status)
	if len(status.Active) != 1 || status.Active[0].GuestName != "Anna" || len(status.KnownTags) != 2 {
		t.Errorf("status = %+v, want 1 active session for Anna and 2 known cards", status)
	}
}

func TestOCPPSettings_Validation(t *testing.T) {
	client, base := adminClient(t)
	ok := doJSON(t, client, http.MethodPut, base+"/admin/ocpp/settings",
		`{"enabled":false,"device":"sensor.charger","connectors":[1,2],"nightStart":"22:00","nightEnd":"06:00"}`)
	var got store.OCPPSettings
	mustDecode(t, ok, &got)
	if got.Device != "charger" || len(got.Connectors) != 2 {
		t.Errorf("saved = %+v, want device charger and 2 connectors", got)
	}
	for _, body := range []string{
		`{"nightStart":"22:00"}`,
		`{"nightStart":"25:00","nightEnd":"06:00"}`,
		`{"connectors":[0]}`,
	} {
		if r := doJSON(t, client, http.MethodPut, base+"/admin/ocpp/settings", body); r.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", body, r.StatusCode)
		}
	}
}
