package main

import (
	"log"
	"net/http"

	"github.com/mafeko/ladegast/internal/config"
	"github.com/mafeko/ladegast/internal/evcc"
	"github.com/mafeko/ladegast/internal/httpserver"
	"github.com/mafeko/ladegast/internal/store"
	"github.com/mafeko/ladegast/internal/webui"
)

// version is set at build time: -ldflags "-X main.version=2026.12.1".
var version = "dev"

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	cfg.Version = version

	st, err := store.Open(cfg.DataDir)
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	defer st.Close()

	if err := httpserver.EnsureAdminBootstrap(st, cfg); err != nil {
		log.Fatalf("admin bootstrap: %v", err)
	}

	assets, err := webui.Assets()
	if err != nil {
		log.Fatalf("frontend assets: %v", err)
	}

	evccClient := evcc.NewClient(cfg.EVCCBaseURL, cfg.EVCCAPIKey)
	srv := httpserver.New(cfg, st, evccClient, assets)

	if cfg.IngressAddr != "" {
		go func() {
			log.Printf("ladegast ingress listening on %s", cfg.IngressAddr)
			if err := http.ListenAndServe(cfg.IngressAddr, srv.IngressHandler()); err != nil {
				log.Fatalf("ingress server: %v", err)
			}
		}()
	}

	log.Printf("ladegast %s listening on %s (public=%s admin=%s)", version, cfg.ListenAddr, cfg.PublicPathPrefix, cfg.AdminPathPrefix)
	if err := http.ListenAndServe(cfg.ListenAddr, srv.Handler()); err != nil {
		log.Fatalf("http server: %v", err)
	}
}
