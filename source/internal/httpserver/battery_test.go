package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mafeko/ladegast/internal/evcc"
	"github.com/mafeko/ladegast/internal/store"
)

func fakeInflux(t *testing.T, csv string, hits *int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits != nil {
			*hits++
		}
		_, _ = w.Write([]byte(csv))
	}))
}

const socCSV = ",result,table,_time,_value\n,,0,2026-10-17T09:59:00Z,50\n,,0,2026-10-17T11:00:00Z,95\n"

func TestAdjustSessions_BatteryBelowMinBillsAsGrid(t *testing.T) {
	hits := 0
	inf := fakeInflux(t, socCSV, &hits)
	defer inf.Close()
	srv, st, _ := testServer(t, "http://unused")
	if err := st.PutSettings(store.Settings{BatteryMinSoc: 80, Influx: store.Influx{URL: inf.URL, Org: "o", Bucket: "b", Token: "t"}}); err != nil {
		t.Fatal(err)
	}
	pct := 60.0
	sess := evcc.Session{ID: 1, Created: time.Date(2026, 10, 17, 10, 0, 0, 0, time.UTC), Finished: time.Date(2026, 10, 17, 12, 0, 0, 0, time.UTC), ChargedEnergy: 10, SolarPercentage: &pct}

	for i := 0; i < 2; i++ { // second run is served from cache
		got := srv.adjustSessions(context.Background(), []evcc.Session{sess})
		// below 80% for 10:00-11:00 of 2h -> half of solar remains
		if v := *got[0].SolarPercentage; v < 29.99 || v > 30.01 {
			t.Fatalf("solar = %v, want 30", v)
		}
	}
	if hits != 1 {
		t.Fatalf("influx hits = %d, want 1 (cached)", hits)
	}
	if pct != 60 {
		t.Fatal("input mutated")
	}
}

func TestAdjustSessions_DisabledOrFailingKeepsEVCCValue(t *testing.T) {
	srv, st, _ := testServer(t, "http://unused")
	pct := 60.0
	sess := evcc.Session{ID: 1, Created: time.Now().Add(-5 * time.Hour), Finished: time.Now().Add(-3 * time.Hour), SolarPercentage: &pct}

	// not configured
	if got := srv.adjustSessions(context.Background(), []evcc.Session{sess}); *got[0].SolarPercentage != 60 {
		t.Fatal("unconfigured must not adjust")
	}
	// configured but Influx down
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer bad.Close()
	_ = st.PutSettings(store.Settings{BatteryMinSoc: 80, Influx: store.Influx{URL: bad.URL, Org: "o", Bucket: "b", Token: "t"}})
	if got := srv.adjustSessions(context.Background(), []evcc.Session{sess}); *got[0].SolarPercentage != 60 {
		t.Fatal("influx failure must not adjust")
	}
}

func TestAdminSettings(t *testing.T) {
	inf := fakeInflux(t, socCSV, nil)
	defer inf.Close()
	client, base := adminClient(t)

	resp := doJSON(t, client, "GET", base+"/admin/settings", "")
	var got settingsView
	mustDecode(t, resp, &got)
	if got.BatteryMinSoc != 0 || got.Influx.TokenSet {
		t.Fatalf("defaults = %+v", got)
	}

	// threshold without influx is rejected
	resp = doJSON(t, client, "PUT", base+"/admin/settings", `{"batteryMinSoc":80}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
	resp = doJSON(t, client, "PUT", base+"/admin/settings", `{"batteryMinSoc":101}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}

	body := `{"batteryMinSoc":80,"influx":{"url":"` + inf.URL + `","org":"o","bucket":"b","token":"secret"}}`
	resp = doJSON(t, client, "PUT", base+"/admin/settings", body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	// update without token keeps it; token never echoed
	resp = doJSON(t, client, "PUT", base+"/admin/settings", `{"batteryMinSoc":70,"influx":{"url":"`+inf.URL+`","org":"o","bucket":"b"}}`)
	var after settingsView
	mustDecode(t, resp, &after)
	if after.BatteryMinSoc != 70 || !after.Influx.TokenSet {
		t.Fatalf("after = %+v", after)
	}
	resp = doJSON(t, client, "GET", base+"/admin/settings", "")
	raw := new(strings.Builder)
	buf := make([]byte, 1024)
	n, _ := resp.Body.Read(buf)
	raw.Write(buf[:n])
	if strings.Contains(raw.String(), "secret") {
		t.Fatal("token leaked")
	}
}

func TestAdminSettings_RequiresAuth(t *testing.T) {
	srv, _, _ := testServer(t, "http://unused")
	h := httptest.NewServer(srv.Handler())
	defer h.Close()
	resp, _ := http.Get(h.URL + "/admin/settings")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", resp.StatusCode)
	}
}
