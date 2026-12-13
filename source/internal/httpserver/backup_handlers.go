package httpserver

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/mafeko/ladegast/internal/backup"
	"github.com/mafeko/ladegast/internal/store"
)

// SetBackups enables the backup area in the admin UI.
func (s *Server) SetBackups(m *backup.Manager) { s.backups = m }

// safetyBackup makes a backup before a risky change. It only logs failures:
// a full disk must not block deleting a guest.
func (s *Server) safetyBackup(reason string) {
	if s.backups == nil {
		return
	}
	if _, err := s.backups.Create(reason); err != nil {
		log.Printf("backup (%s): %v", reason, err)
	}
}

func (s *Server) registerBackupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+s.adminPath("/backups"), s.requireAdmin(s.handleAdminListBackups))
	mux.HandleFunc("POST "+s.adminPath("/backups"), s.requireAdmin(s.handleAdminCreateBackup))
	mux.HandleFunc("GET "+s.adminPath("/backups/{name}"), s.requireAdmin(s.handleAdminDownloadBackup))
	mux.HandleFunc("POST "+s.adminPath("/backups/{name}/restore"), s.requireAdmin(s.handleAdminRestoreBackup))
}

type backupView struct {
	backup.Info
	Stats *store.BackupStats `json:"stats,omitempty"`
}

type backupsResponse struct {
	Enabled bool         `json:"enabled"`
	Dir     string       `json:"dir"`
	Items   []backupView `json:"items"`
	Now     time.Time    `json:"now"`
}

func (s *Server) handleAdminListBackups(w http.ResponseWriter, r *http.Request) {
	resp := backupsResponse{Items: []backupView{}, Now: time.Now()}
	if s.backups == nil {
		writeJSON(w, http.StatusOK, resp)
		return
	}
	resp.Enabled = true
	resp.Dir = s.backups.Dir()
	list, err := s.backups.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "backup dir not readable")
		return
	}
	for _, b := range list {
		v := backupView{Info: b}
		if p, err := s.backups.Path(b.Name); err == nil {
			if st, err := store.InspectBackup(p); err == nil {
				v.Stats = &st
			}
		}
		resp.Items = append(resp.Items, v)
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleAdminCreateBackup(w http.ResponseWriter, r *http.Request) {
	if s.backups == nil {
		writeError(w, http.StatusNotFound, "backups not enabled")
		return
	}
	b, err := s.backups.Create(backup.ReasonManual)
	if err != nil {
		log.Printf("backup: %v", err)
		writeError(w, http.StatusInternalServerError, "backup failed")
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func (s *Server) backupPath(w http.ResponseWriter, r *http.Request) (string, bool) {
	if s.backups == nil {
		writeError(w, http.StatusNotFound, "backups not enabled")
		return "", false
	}
	p, err := s.backups.Path(r.PathValue("name"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid backup name")
		return "", false
	}
	if _, err := os.Stat(p); err != nil {
		writeError(w, http.StatusNotFound, "backup not found")
		return "", false
	}
	return p, true
}

func (s *Server) handleAdminDownloadBackup(w http.ResponseWriter, r *http.Request) {
	p, ok := s.backupPath(w, r)
	if !ok {
		return
	}
	f, err := os.Open(p)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer f.Close()
	fi, _ := f.Stat()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+r.PathValue("name")+`"`)
	w.Header().Set("Content-Length", strconv.FormatInt(fi.Size(), 10))
	http.ServeContent(w, r, "", fi.ModTime(), f)
}

// handleAdminRestoreBackup replaces the database with a backup. The current
// state is saved first, so a restore can itself be undone.
func (s *Server) handleAdminRestoreBackup(w http.ResponseWriter, r *http.Request) {
	p, ok := s.backupPath(w, r)
	if !ok {
		return
	}
	if err := store.CheckBackup(p); err != nil {
		writeError(w, http.StatusBadRequest, "not a ladegast backup")
		return
	}
	safety, err := s.backups.Create("vor-wiederherstellung")
	if err != nil {
		log.Printf("backup before restore: %v", err)
		writeError(w, http.StatusInternalServerError, "safety backup failed")
		return
	}
	if err := s.store.RestoreFrom(p); err != nil {
		log.Printf("restore %s: %v", p, err)
		writeError(w, http.StatusInternalServerError, "restore failed")
		return
	}
	log.Printf("backup: %s wiederhergestellt (vorheriger Stand: %s)", r.PathValue("name"), safety.Name)
	writeJSON(w, http.StatusOK, map[string]string{"restored": r.PathValue("name"), "safety": safety.Name})
}
