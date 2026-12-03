package httpserver

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIngress_OnlySupervisorAndTrustedAdmin(t *testing.T) {
	evccSrv := fakeEVCC(t)
	defer evccSrv.Close()
	srv, st, _ := testServer(t, evccSrv.URL)
	createGuestDirect(t, st, "123456")
	h := srv.IngressHandler()

	// Supervisor: admin API works without any login cookie.
	req := httptest.NewRequest(http.MethodGet, "/admin/guests", nil)
	req.RemoteAddr = supervisorIP + ":40000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"name"`) {
		t.Fatalf("supervisor admin request = %d %s, want 200 with guests", rec.Code, rec.Body.String())
	}

	// Anyone else (e.g. the LAN, since the port is on the host network): 404.
	for _, addr := range []string{"192.168.1.20:5000", "127.0.0.1:5000", "172.30.32.1:5000"} {
		req := httptest.NewRequest(http.MethodGet, "/admin/guests", nil)
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("request from %s = %d, want 404", addr, rec.Code)
		}
	}

	// The normal handler still requires an admin login.
	req = httptest.NewRequest(http.MethodGet, "/admin/guests", nil)
	req.RemoteAddr = "192.168.1.20:5000"
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("normal handler without cookie = %d, want 401", rec.Code)
	}
}

func TestIngress_IndexCarriesBasePath(t *testing.T) {
	evccSrv := fakeEVCC(t)
	defer evccSrv.Close()
	srv, _, _ := testServer(t, evccSrv.URL)

	get := func(h http.Handler, remote, ingressPath string) string {
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req.RemoteAddr = remote
		if ingressPath != "" {
			req.Header.Set("X-Ingress-Path", ingressPath)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		body, _ := io.ReadAll(rec.Body)
		return string(body)
	}

	in := get(srv.IngressHandler(), supervisorIP+":1", "/api/hassio_ingress/AbC_12-x")
	if !strings.Contains(in, `<base href="/api/hassio_ingress/AbC_12-x/">`) || !strings.Contains(in, `"ingress":true`) {
		t.Errorf("ingress index = %q, want ingress base and flag", in)
	}

	bad := get(srv.IngressHandler(), supervisorIP+":1", `/api/hassio_ingress/x"><script>`)
	if !strings.Contains(bad, `<base href="/">`) {
		t.Errorf("index with malformed ingress path = %q, want base /", bad)
	}

	normal := get(srv.Handler(), "192.168.1.20:5", "/api/hassio_ingress/AbC")
	if !strings.Contains(normal, `<base href="/">`) || !strings.Contains(normal, `"ingress":false`) {
		t.Errorf("normal index = %q, want base / and ingress false", normal)
	}
}
