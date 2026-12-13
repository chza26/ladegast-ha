package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
	_ "time/tzdata" // local time (night tariff) also in minimal containers

	"github.com/mafeko/ladegast/internal/backup"
	"github.com/mafeko/ladegast/internal/config"
	"github.com/mafeko/ladegast/internal/evcc"
	"github.com/mafeko/ladegast/internal/hass"
	"github.com/mafeko/ladegast/internal/httpserver"
	"github.com/mafeko/ladegast/internal/ocpp"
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

	// Backups: a copy before the first start of a new version, then nightly.
	backups := backup.New(cfg.BackupDir, st)
	if last, _ := st.GetMeta("version"); last != version {
		if last != "" && version != "dev" {
			if b, err := backups.Create("update-" + version); err != nil {
				log.Printf("backup before update: %v", err)
			} else {
				log.Printf("backup: %s vor dem Update von %s angelegt", b.Name, last)
			}
		}
		if err := st.PutMeta("version", version); err != nil {
			log.Printf("store version: %v", err)
		}
	}
	go backups.Run(context.Background())

	if err := httpserver.EnsureAdminBootstrap(st, cfg); err != nil {
		log.Fatalf("admin bootstrap: %v", err)
	}

	assets, err := webui.Assets()
	if err != nil {
		log.Fatalf("frontend assets: %v", err)
	}

	evccClient := evcc.NewClient(cfg.EVCCBaseURL, cfg.EVCCAPIKey)
	srv := httpserver.New(cfg, st, evccClient, assets)
	srv.SetBackups(backups)

	// OCPP via Home Assistant: only when the HA API is available (inside the
	// add-on). Whether it records anything is switched in the admin area.
	if token := os.Getenv("LADEGAST_HA_TOKEN"); token != "" {
		urls := strings.Split(os.Getenv("LADEGAST_HA_URL"), ",")
		if len(urls) == 1 && urls[0] == "" {
			urls = []string{"http://supervisor/core/api", "http://172.30.32.2/core/api"}
		}
		rec := ocpp.NewRecorder(st, hass.New(token, urls...))
		srv.SetOCPP(rec)
		go rec.Run(context.Background(), 15*time.Second)
		log.Printf("ocpp: Home-Assistant-Anbindung bereit")
	}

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
