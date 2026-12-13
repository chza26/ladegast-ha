package httpserver

import (
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mafeko/ladegast/internal/store"
)

func TestAdjustments_AddEditHideRevert(t *testing.T) {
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

	day := 24 * time.Hour
	ago := func(d time.Duration) time.Time { return time.Now().Add(-d) }
	_ = st.PutOCPPSession(store.OCPPSession{ID: "s1", TxID: "1", IDTag: "CARD-A", Start: ago(10 * day), End: ago(10 * day), KWh: 10})
	_ = st.PutOCPPSession(store.OCPPSession{ID: "s2", TxID: "2", IDTag: "CARD-A", Start: ago(3 * day), End: ago(3 * day), KWh: 5})
	id, pin := createGuestVia(t, admin, base, createGuestRequest{Name: "Anna", DataSource: "ocpp", RFIDTags: []string{"CARD-A"}, RateGridPerKWh: 0.4})
	doJSON(t, admin, http.MethodPost, base+"/admin/guests/"+id+"/settlements", fmt.Sprintf(`{"at":%q}`, ago(5*day).Format(time.RFC3339)))

	open := func() float64 {
		var resp settlementsResponse
		mustDecode(t, doJSON(t, admin, http.MethodGet, base+"/admin/guests/"+id+"/view-as/settlements", ""), &resp)
		return resp.Open.AmountEUR
	}
	adjust := func(body string) *http.Response {
		return doJSON(t, admin, http.MethodPost, base+"/admin/guests/"+id+"/adjustments", body)
	}
	check := func(step string, want float64) {
		t.Helper()
		if got := open(); math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: open = %.2f, want %.2f", step, got, want)
		}
	}
	check("start", 2) // s2: 5 kWh * 0.40

	if r := adjust(`{"kind":"edit","target":"ocpp:s2","kWh":6,"priceEUR":3,"note":"Zähler falsch"}`); r.StatusCode != http.StatusCreated {
		t.Fatalf("edit status %d", r.StatusCode)
	}
	check("edit", 3)
	if r := adjust(fmt.Sprintf(`{"kind":"add","start":%q,"kWh":2,"priceEUR":1.1}`, ago(day).Format(time.RFC3339))); r.StatusCode != http.StatusCreated {
		t.Fatalf("add status %d", r.StatusCode)
	}
	check("add", 4.1)

	var hidden store.Adjustment
	mustDecode(t, adjust(`{"kind":"hide","target":"ocpp:s2"}`), &hidden)
	check("hide replaces the edit", 1.1)

	var list []sessionView
	mustDecode(t, doJSON(t, admin, http.MethodGet, base+"/admin/guests/"+id+"/sessions", ""), &list)
	if len(list) != 3 || !list[1].Hidden || !list[0].Manual {
		t.Errorf("admin list = %+v, want manual, hidden s2 and s1", list)
	}

	if r := doJSON(t, admin, http.MethodDelete, base+"/admin/guests/"+id+"/adjustments/"+hidden.ID, ""); r.StatusCode != http.StatusNoContent {
		t.Fatalf("revert status %d", r.StatusCode)
	}
	check("revert", 3.1)

	for _, body := range []string{
		`{"kind":"edit","target":"ocpp:s1","kWh":1,"priceEUR":1}`,
		fmt.Sprintf(`{"kind":"add","start":%q,"kWh":1,"priceEUR":1}`, ago(7*day).Format(time.RFC3339)),
		`{"kind":"edit","target":"ocpp:nope","kWh":1,"priceEUR":1}`,
		`{"kind":"add","kWh":0,"priceEUR":1}`,
	} {
		if r := adjust(body); r.StatusCode < 400 {
			t.Errorf("%s: status %d, want an error", body, r.StatusCode)
		}
	}

	// The guest sees the badges but neither notes nor keys.
	guest := newClientWithJar(t)
	mustPostJSON(t, guest, base+"/public/l/"+id+"/login", map[string]string{"pin": pin})
	resp, _ := guest.Get(base + "/public/l/" + id + "/sessions")
	raw, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(raw), `"manual":true`) || strings.Contains(string(raw), "Zähler") || strings.Contains(string(raw), `"key"`) {
		t.Errorf("guest sessions = %s", raw)
	}
}
