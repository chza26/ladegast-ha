package ocpp

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/mafeko/ladegast/internal/hass"
	"github.com/mafeko/ladegast/internal/store"
)

// fakeHA serves states by entity id, mimicking the Charge Amps HALO via
// the Home Assistant OCPP integration.
type fakeHA map[string]hass.State

func (f fakeHA) State(_ context.Context, id string) (hass.State, error) {
	s, ok := f[id]
	if !ok {
		return hass.State{}, hass.ErrNotFound
	}
	return s, nil
}

func (f fakeHA) set(id, state, unit string) {
	f[id] = hass.State{EntityID: id, State: state, Attributes: map[string]any{"unit_of_measurement": unit}}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestRecorder_SessionWithSolarGridAndNight(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.CreateGuest(store.Guest{ID: "g1", Name: "Anna", DataSource: "ocpp", RFIDTags: []string{"0482969A451691"}}); err != nil {
		t.Fatal(err)
	}
	if err := st.PutOCPPSettings(store.OCPPSettings{Enabled: true, Device: "charger", Connectors: []int{1},
		GridPowerEntity: "sensor.netz", NightStart: "22:00", NightEnd: "06:00"}); err != nil {
		t.Fatal(err)
	}

	ha := fakeHA{}
	ha.set("sensor.charger_status", "Available", "")
	ha.set("sensor.charger_id_tag", "0482969A451691", "")
	ha.set("sensor.charger_connector_1_transaction_id", "0", "")
	ha.set("sensor.charger_connector_1_energy_active_import_register", "833.545", "kWh")
	ha.set("sensor.netz", "0", "W")

	clock := time.Date(2026, 12, 5, 20, 0, 0, 0, time.Local)
	r := NewRecorder(st, ha)
	r.now = func() time.Time { return clock }
	poll := func(d time.Duration) {
		t.Helper()
		clock = clock.Add(d)
		if err := r.Poll(context.Background()); err != nil {
			t.Fatalf("poll: %v", err)
		}
	}

	poll(0) // idle: nothing recorded
	if a, _ := st.ListOCPPActive(); len(a) != 0 {
		t.Fatalf("active while idle: %+v", a)
	}

	// Transaction starts.
	ha.set("sensor.charger_status", "Charging", "")
	ha.set("sensor.charger_connector_1_transaction_id", "4711", "")
	ha.set("sensor.charger_connector_1_energy_meter_start", "833.545", "kWh")
	poll(time.Minute)

	// 1 h at 10 kW, house imports 4 kW from the grid -> 6 kWh solar, 4 kWh grid.
	ha.set("sensor.netz", "4000", "W")
	ha.set("sensor.charger_connector_1_energy_active_import_register", "843.545", "kWh")
	poll(time.Hour) // 21:01

	// Night: 1 h at 5 kW, everything from the grid (import 6 kW).
	clock = time.Date(2026, 12, 5, 23, 0, 0, 0, time.Local)
	ha.set("sensor.netz", "6000", "W")
	ha.set("sensor.charger_connector_1_energy_active_import_register", "848.545", "kWh")
	poll(0) // big gap since last reading: midpoint 22:00:30 is in the night window

	if a, found, _ := st.GetOCPPActive(1); !found || !near(a.KWh(), 15) {
		t.Fatalf("active = %+v found=%v, want 15 kWh", a, found)
	}

	// Transaction ends.
	ha.set("sensor.charger_connector_1_transaction_id", "0", "")
	poll(time.Minute)

	sessions, _ := st.ListOCPPSessions()
	if len(sessions) != 1 {
		t.Fatalf("sessions = %+v, want 1", sessions)
	}
	s := sessions[0]
	if s.GuestID != "g1" || s.IDTag != "0482969A451691" || s.TxID != "4711" {
		t.Errorf("session = %+v, want guest g1, tag, tx 4711", s)
	}
	if !near(s.KWh, 15) || !near(s.SolarKWh, 6) || !near(s.GridNightKWh, 5) {
		t.Errorf("energy = %.3f total, %.3f solar, %.3f night; want 15, 6, 5", s.KWh, s.SolarKWh, s.GridNightKWh)
	}
	if a, _ := st.ListOCPPActive(); len(a) != 0 {
		t.Errorf("active after end: %+v", a)
	}
}

func TestRecorder_UnknownTagStaysUnassignedAndNoGridSensorMeansGrid(t *testing.T) {
	st, _ := store.Open(t.TempDir())
	defer st.Close()
	_ = st.PutOCPPSettings(store.OCPPSettings{Enabled: true})

	ha := fakeHA{}
	ha.set("sensor.charger_status", "Charging", "")
	ha.set("sensor.charger_id_tag", "UNKNOWN1", "")
	ha.set("sensor.charger_connector_1_transaction_id", "9", "")
	ha.set("sensor.charger_connector_1_energy_active_import_register", "100", "kWh")

	clock := time.Date(2026, 12, 5, 12, 0, 0, 0, time.Local)
	r := NewRecorder(st, ha)
	r.now = func() time.Time { return clock }
	_ = r.Poll(context.Background())
	clock = clock.Add(30 * time.Minute)
	ha.set("sensor.charger_connector_1_energy_active_import_register", "104", "kWh")
	_ = r.Poll(context.Background())
	ha.set("sensor.charger_connector_1_transaction_id", "0", "")
	_ = r.Poll(context.Background())

	sessions, _ := st.ListOCPPSessions()
	if len(sessions) != 1 || sessions[0].GuestID != "" || !near(sessions[0].KWh, 4) || sessions[0].SolarKWh != 0 {
		t.Fatalf("sessions = %+v, want one unassigned 4 kWh grid session", sessions)
	}
}

func TestRecorder_WrongDeviceReportsError(t *testing.T) {
	st, _ := store.Open(t.TempDir())
	defer st.Close()
	_ = st.PutOCPPSettings(store.OCPPSettings{Enabled: true, Device: "wallbox"})
	r := NewRecorder(st, fakeHA{})
	if err := r.Poll(context.Background()); err == nil || r.Status().LastError == "" {
		t.Fatalf("want error for missing sensor, got %v / %+v", err, r.Status())
	}
}

func TestWindow(t *testing.T) {
	w, _ := parseWindow("22:00", "06:00")
	at := func(h, m int) time.Time { return time.Date(2026, 1, 1, h, m, 0, 0, time.Local) }
	for _, c := range []struct {
		t    time.Time
		want bool
	}{{at(21, 59), false}, {at(22, 0), true}, {at(3, 0), true}, {at(5, 59), true}, {at(6, 0), false}, {at(12, 0), false}} {
		if got := w.contains(c.t); got != c.want {
			t.Errorf("contains(%s) = %v, want %v", c.t.Format("15:04"), got, c.want)
		}
	}
	day, _ := parseWindow("08:00", "12:00")
	if !day.contains(at(9, 0)) || day.contains(at(13, 0)) {
		t.Error("daytime window wrong")
	}
	if _, err := parseWindow("25:00", "06:00"); err == nil {
		t.Error("want error for invalid time")
	}
}
