package httpserver

import (
	"context"
	"net"
	"net/http"
	"regexp"
)

// supervisorIP is the address Home Assistant's Supervisor uses when it
// proxies an add-on's ingress panel. Only it may talk to the ingress port:
// with host networking that port is otherwise reachable from the LAN.
var supervisorIP = "172.30.32.2"

// ingressPathRe matches the X-Ingress-Path header the Supervisor sends,
// e.g. /api/hassio_ingress/AbC123-_xyz. Anything else is ignored so the
// value can be embedded in the page safely.
var ingressPathRe = regexp.MustCompile(`^/api/hassio_ingress/[A-Za-z0-9_-]+$`)

type ctxKey int

const ingressCtxKey ctxKey = 1

// IngressHandler serves the admin UI and API for Home Assistant's sidebar
// panel. Home Assistant has already authenticated the user (an HA admin,
// since the panel is admin-only), so requests are treated as logged in.
func (s *Server) IngressHandler() http.Handler {
	mux := http.NewServeMux()
	s.registerPublicRoutes(mux)
	s.registerAdminRoutes(mux)
	s.registerOCPPRoutes(mux)
	if s.assets != nil {
		s.registerFrontendRoutes(mux, s.assets)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil || host != supervisorIP {
			http.NotFound(w, r)
			return
		}
		next := r.WithContext(context.WithValue(r.Context(), ingressCtxKey, true))
		mux.ServeHTTP(w, next)
	})
}

func isIngress(r *http.Request) bool {
	v, _ := r.Context().Value(ingressCtxKey).(bool)
	return v
}

// basePath is the URL path under which the browser sees the app: "/"
// normally, the Supervisor's ingress path (with trailing slash) in the panel.
func basePath(r *http.Request) string {
	if isIngress(r) {
		if p := r.Header.Get("X-Ingress-Path"); ingressPathRe.MatchString(p) {
			return p + "/"
		}
	}
	return "/"
}
