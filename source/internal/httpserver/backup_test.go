package httpserver

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mafeko/ladegast/internal/backup"
)

func TestBackups_CreateDeleteRestore(t *testing.T) {
	evccSrv := fakeEVCC(t)
	defer evccSrv.Close()
	srv, st, cfg := testServer(t, evccSrv.URL)
	cfg.AdminUsername, cfg.AdminPassword = "admin", "s3cret-password"
	if err := EnsureAdminBootstrap(st, cfg); err != nil {
		t.Fatal(err)
	}
	srv.SetBackups(backup.New(t.TempDir(), st))
	httpSrv := httptest.NewServer(srv.Handler())
	defer httpSrv.Close()
	base := httpSrv.URL
	admin := newClientWithJar(t)
	mustPostJSON(t, admin, base+"/admin/login", map[string]string{"username": "admin", "password": "s3cret-password"})

	id, _ := createGuestVia(t, admin, base, createGuestRequest{Name: "Anna", DataSource: "ocpp", RFIDTags: []string{"CARD-A"}, RateGridPerKWh: 0.4})

	list := func() backupsResponse {
		t.Helper()
		var resp backupsResponse
		mustDecode(t, doJSON(t, admin, http.MethodGet, base+"/admin/backups", ""), &resp)
		return resp
	}
	if r := doJSON(t, admin, http.MethodPost, base+"/admin/backups", ""); r.StatusCode != http.StatusCreated {
		t.Fatalf("create status %d", r.StatusCode)
	}
	manual := list().Items[0]
	if manual.Reason != "manuell" || manual.Stats == nil || manual.Stats.Guests != 1 {
		t.Fatalf("manual backup = %+v", manual)
	}

	// Deleting a guest saves a copy first.
	if r := doJSON(t, admin, http.MethodDelete, base+"/admin/guests/"+id, ""); r.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status %d", r.StatusCode)
	}
	if got := list().Items; len(got) != 2 || got[0].Reason != "gast-geloescht" || got[0].Stats.Guests != 1 {
		t.Fatalf("after delete: %+v", got)
	}
	if gs, _ := st.ListGuests(); len(gs) != 0 {
		t.Fatal("guest not deleted")
	}

	// Download.
	r := doJSON(t, admin, http.MethodGet, base+"/admin/backups/"+manual.Name, "")
	body, _ := io.ReadAll(r.Body)
	if r.StatusCode != http.StatusOK || int64(len(body)) != manual.Size ||
		!strings.Contains(r.Header.Get("Content-Disposition"), manual.Name) {
		t.Fatalf("download: %d, %d bytes", r.StatusCode, len(body))
	}

	// Restore brings the guest back and keeps the state before.
	if r := doJSON(t, admin, http.MethodPost, base+"/admin/backups/"+manual.Name+"/restore", ""); r.StatusCode != http.StatusOK {
		t.Fatalf("restore status %d", r.StatusCode)
	}
	if gs, _ := st.ListGuests(); len(gs) != 1 || gs[0].Name != "Anna" {
		t.Fatalf("after restore: %+v", gs)
	}
	if got := list().Items; len(got) != 3 || got[0].Reason != "vor-wiederherstellung" || got[0].Stats.Guests != 0 {
		t.Fatalf("safety backup: %+v", got)
	}
	// The store keeps working after the swap.
	createGuestVia(t, admin, base, createGuestRequest{Name: "Ben", DataSource: "ocpp", RFIDTags: []string{"CARD-B"}, RateGridPerKWh: 0.4})
	if gs, _ := st.ListGuests(); len(gs) != 2 {
		t.Fatalf("after new guest: %d", len(gs))
	}

	// Names are never paths.
	for _, name := range []string{"..%2Fladegast.db", "ladegast.db", "ladegast-20261213-030000-auto.db"} {
		if r := doJSON(t, admin, http.MethodPost, base+"/admin/backups/"+name+"/restore", ""); r.StatusCode < 400 {
			t.Errorf("restore %s: status %d", name, r.StatusCode)
		}
	}
}
