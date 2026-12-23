package httpserver

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mafeko/ladegast/internal/hass"
	"github.com/mafeko/ladegast/internal/ocpp"
	"github.com/mafeko/ladegast/internal/store"
)

type fakeWallbox map[string]string

func (f fakeWallbox) State(_ context.Context, id string) (hass.State, error) {
	v, ok := f[id]
	if !ok {
		return hass.State{}, hass.ErrNotFound
	}
	return hass.State{EntityID: id, State: v, Attributes: map[string]any{"unit_of_measurement": "kWh"}}, nil
}

// Plugged in, card held, charging starts later (night tariff): the guest
// sees "angemeldet, wartet" instead of nothing or "lädt mit 0 kW".
func TestLive_WaitingForStart(t *testing.T) {
	evccSrv := fakeEVCC(t)
	defer evccSrv.Close()
	srv, st, cfg := testServer(t, evccSrv.URL)
	cfg.AdminUsername, cfg.AdminPassword = "admin", "s3cret-password"
	if err := EnsureAdminBootstrap(st, cfg); err != nil {
		t.Fatal(err)
	}
	// A night window that has surely not begun: starts in two hours.
	soon := time.Now().Add(2 * time.Hour).Format("15:04")
	later := time.Now().Add(4 * time.Hour).Format("15:04")
	_ = st.PutOCPPSettings(store.OCPPSettings{Enabled: true, Device: "wb", Connectors: []int{1}, NightStart: soon, NightEnd: later})
	wb := fakeWallbox{
		"sensor.wb_status":                                    "SuspendedEVSE",
		"sensor.wb_id_tag":                                    "CARD-H",
		"sensor.wb_connector_1_transaction_id":                "0",
		"sensor.wb_connector_1_energy_active_import_register": "100",
	}
	rec := ocpp.NewRecorder(st, wb)
	srv.SetOCPP(rec)
	httpSrv := httptest.NewServer(srv.Handler())
	defer httpSrv.Close()
	base := httpSrv.URL
	admin := newClientWithJar(t)
	mustPostJSON(t, admin, base+"/admin/login", map[string]string{"username": "admin", "password": "s3cret-password"})
	id, pin := createGuestVia(t, admin, base, createGuestRequest{Name: "Henne", VehicleName: "vehicle_1", RFIDTags: []string{"card-h"}, RateGridPerKWh: 0.3})
	otherID, otherPIN := createGuestVia(t, admin, base, createGuestRequest{Name: "Ben", VehicleName: "vehicle_2", RFIDTags: []string{"CARD-B"}, RateGridPerKWh: 0.3})

	live := func(id, pin string) liveView {
		t.Helper()
		c := newClientWithJar(t)
		mustPostJSON(t, c, base+"/public/l/"+id+"/login", map[string]string{"pin": pin})
		var v liveView
		resp, _ := c.Get(base + "/public/l/" + id + "/live")
		mustDecode(t, resp, &v)
		return v
	}
	poll := func() {
		t.Helper()
		if err := rec.Poll(context.Background()); err != nil {
			t.Fatal(err)
		}
	}

	// 1) Card recognized, no transaction yet.
	poll()
	if v := live(id, pin); !v.Waiting || v.Charging || v.NightStart != soon {
		t.Errorf("before transaction: %+v", v)
	}
	if v := live(otherID, otherPIN); v.Waiting || v.Charging {
		t.Errorf("other guest sees %+v", v)
	}

	// 2) Transaction started, no power yet.
	wb["sensor.wb_connector_1_transaction_id"] = "7"
	poll()
	if v := live(id, pin); !v.Waiting || !v.Charging || v.PowerKW != 0 {
		t.Errorf("transaction without power: %+v", v)
	}

	// 3) The car itself takes no power.
	wb["sensor.wb_status"] = "SuspendedEV"
	poll()
	if v := live(id, pin); !v.Waiting || v.Reason != "car" {
		t.Errorf("suspended by car: %+v", v)
	}

	// 4) Charging.
	wb["sensor.wb_status"] = "Charging"
	wb["sensor.wb_connector_1_energy_active_import_register"] = "101"
	time.Sleep(10 * time.Millisecond)
	poll()
	if v := live(id, pin); v.Waiting || !v.Charging || v.KWh != 1 {
		t.Errorf("charging: %+v", v)
	}

	// 5) Unplugged after the session: nothing.
	wb["sensor.wb_status"] = "Available"
	wb["sensor.wb_connector_1_transaction_id"] = "0"
	poll()
	if v := live(id, pin); v.Waiting || v.Charging {
		t.Errorf("after unplugging: %+v", v)
	}
}
