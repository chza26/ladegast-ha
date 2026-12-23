package httpserver

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// EVCC guests: plugged in and recognized by EVCC ("BYD Henne – Verbunden"),
// charging later: the guest sees the waiting state, then the live charge.
func TestLive_FromEVCCLoadpoint(t *testing.T) {
	var mu sync.Mutex
	state := ""
	evccSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/state":
			mu.Lock()
			defer mu.Unlock()
			_, _ = w.Write([]byte(state))
		default:
			_, _ = w.Write([]byte("[]"))
		}
	}))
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
	id, pin := createGuestVia(t, admin, base, createGuestRequest{Name: "Henne", VehicleName: "BYD Henne", RateGridPerKWh: 0.3})
	guest := newClientWithJar(t)
	mustPostJSON(t, guest, base+"/public/l/"+id+"/login", map[string]string{"pin": pin})

	live := func(json string) liveView {
		t.Helper()
		mu.Lock()
		state = json
		mu.Unlock()
		srv.lpCache.mu.Lock()
		srv.lpCache.at = time.Time{} // skip the cache
		srv.lpCache.mu.Unlock()
		var v liveView
		resp, _ := guest.Get(base + "/public/l/" + id + "/live")
		mustDecode(t, resp, &v)
		return v
	}

	// Connected, waiting for a cheap tariff (EVCC "Smart").
	v := live(`{"loadpoints":[{"title":"Wallbox go-e","connected":true,"charging":false,"enabled":false,"mode":"pv",
		"vehicleName":"db:3","vehicleTitle":"BYD Henne","chargePower":0,"sessionEnergy":0,"smartCostLimit":0.25}]}`)
	if !v.Waiting || v.Reason != "cheap" {
		t.Errorf("waiting: %+v", v)
	}
	// Charging: 11 kW, 4.5 kWh, all grid at 0.30.
	v = live(`{"loadpoints":[{"connected":true,"charging":true,"enabled":true,"mode":"pv","vehicleTitle":"BYD Henne",
		"chargePower":11000,"sessionEnergy":4500,"sessionSolarPercentage":0}]}`)
	if v.Waiting || !v.Charging || v.PowerKW != 11 || v.KWh != 4.5 || v.CostEUR == nil || *v.CostEUR < 1.349 || *v.CostEUR > 1.351 {
		t.Errorf("charging: %+v", v)
	}
	// Released by EVCC, but the car takes nothing.
	if v = live(`{"loadpoints":[{"connected":true,"charging":false,"enabled":true,"mode":"now","vehicleTitle":"BYD Henne"}]}`); v.Reason != "car" {
		t.Errorf("car: %+v", v)
	}
	// Another vehicle, or not connected: nothing.
	if v = live(`{"loadpoints":[{"connected":true,"charging":true,"vehicleTitle":"Kombi","chargePower":7000}]}`); v.Charging || v.Waiting {
		t.Errorf("other vehicle: %+v", v)
	}
	if v = live(`{"loadpoints":[{"connected":false,"vehicleTitle":"BYD Henne"}]}`); v.Charging || v.Waiting {
		t.Errorf("not connected: %+v", v)
	}
	// Older EVCC: wrapped in "result", energy in chargedEnergy, odd field types.
	v = live(`{"result":{"loadpoints":[{"connected":true,"charging":true,"vehicleName":"BYD Henne","chargePower":3700,
		"chargedEnergy":1200,"smartCostLimit":{"x":1},"mode":3}]}}`)
	if !v.Charging || v.Waiting || v.KWh != 1.2 {
		t.Errorf("older EVCC: %+v", v)
	}
	// The dashboard announces live data for EVCC guests.
	var dash struct {
		Guest guestInfo `json:"guest"`
	}
	resp, _ := guest.Get(base + "/public/l/" + id + "/dashboard")
	mustDecode(t, resp, &dash)
	if !dash.Guest.Live {
		t.Error("dashboard: live not offered")
	}
}
