package evcc

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestSessions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("Authorization header = %q", got)
		}
		if r.URL.Path != "/api/sessions" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if r.URL.Query().Get("year") != "2026" {
			t.Errorf("year query = %q", r.URL.Query().Get("year"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[{"id":1,"created":"2026-10-17T10:00:00Z","finished":"2026-10-17T12:00:00Z","loadpoint":"warp4","vehicle":"vehicle_1","chargedEnergy":10,"solarPercentage":50}]`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "test-key")
	sessions, err := c.Sessions(context.Background(), 2026, 0)
	if err != nil {
		t.Fatalf("Sessions: %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("len(sessions) = %d, want 1", len(sessions))
	}
	if sessions[0].Vehicle != "vehicle_1" {
		t.Errorf("Vehicle = %q, want vehicle_1", sessions[0].Vehicle)
	}
	if sessions[0].SolarKWh() != 5 {
		t.Errorf("SolarKWh = %v, want 5", sessions[0].SolarKWh())
	}
	if sessions[0].GridKWh() != 5 {
		t.Errorf("GridKWh = %v, want 5", sessions[0].GridKWh())
	}
}

func TestSessions_ErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "bad-key")
	if _, err := c.Sessions(context.Background(), 0, 0); err == nil {
		t.Fatal("expected error for 401 response, got nil")
	}
}

func TestSessions_InvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`not json`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "test-key")
	if _, err := c.Sessions(context.Background(), 0, 0); err == nil {
		t.Fatal("expected decode error, got nil")
	}
}

func TestSessions_NetworkError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	srv.Close() // closed before use: connection will be refused

	c := NewClient(srv.URL, "test-key")
	if _, err := c.Sessions(context.Background(), 0, 0); err == nil {
		t.Fatal("expected network error, got nil")
	}
}

func TestSessions_MonthFilter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("month") != "10" {
			t.Errorf("month query = %q, want 10", r.URL.Query().Get("month"))
		}
		if r.URL.Query().Get("year") != "" {
			t.Errorf("year query = %q, want empty", r.URL.Query().Get("year"))
		}
		w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "test-key")
	if _, err := c.Sessions(context.Background(), 0, 10); err != nil {
		t.Fatalf("Sessions: %v", err)
	}
}

func TestSetVehicleMode(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		w.Write([]byte(`{"mode":"smart"}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "test-key")
	if err := c.SetVehicleMode(context.Background(), "vehicle_1", ModeSmart); err != nil {
		t.Fatalf("SetVehicleMode: %v", err)
	}
	if gotPath != "/api/vehicles/vehicle_1/mode/smart" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestSetVehicleMode_RejectsUnknownMode(t *testing.T) {
	c := NewClient("http://example.invalid", "test-key")
	if err := c.SetVehicleMode(context.Background(), "vehicle_1", Mode("off")); err == nil {
		t.Fatal("expected error for disallowed mode, got nil")
	}
}

func TestSetVehicleMode_RequiresVehicleName(t *testing.T) {
	c := NewClient("http://example.invalid", "test-key")
	if err := c.SetVehicleMode(context.Background(), "", ModeNow); err == nil {
		t.Fatal("expected error for empty vehicle name, got nil")
	}
}

func TestSetVehicleMode_ErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "test-key")
	if err := c.SetVehicleMode(context.Background(), "vehicle_1", ModeNow); err == nil {
		t.Fatal("expected error for 404 response, got nil")
	}
}

func TestSetVehicleMode_EscapesVehicleName(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		w.Write([]byte(`{"mode":"now"}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "test-key")
	if err := c.SetVehicleMode(context.Background(), "my car/weird name", ModeNow); err != nil {
		t.Fatalf("SetVehicleMode: %v", err)
	}
	want := "/api/vehicles/" + url.PathEscape("my car/weird name") + "/mode/now"
	if gotPath != want {
		t.Errorf("path = %q, want %q", gotPath, want)
	}
}

func TestSessions_NoAPIKeyNoAuthHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h := r.Header.Get("Authorization"); h != "" {
			t.Errorf("Authorization = %q, want none", h)
		}
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()
	if _, err := NewClient(srv.URL, "").Sessions(context.Background(), 0, 0); err != nil {
		t.Fatal(err)
	}
}
