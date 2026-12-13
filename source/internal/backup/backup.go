// Package backup keeps dated copies of Ladegast's database: one every night,
// plus copies before updates, deletions and restores. Old automatic copies
// are pruned: the last 7 days and one per month for 12 months are kept.
package backup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Source writes a consistent copy of the database.
type Source interface {
	WriteBackup(w io.Writer) (int64, error)
}

// Reasons recorded in a backup's file name.
const (
	ReasonAuto   = "auto"
	ReasonManual = "manuell"
)

// Keep this many automatic daily backups, one per month for this many
// months, and this many of all other kinds.
const (
	keepDaily   = 7
	keepMonthly = 12
	keepOther   = 20
)

// Info describes one backup file.
type Info struct {
	Name   string    `json:"name"`
	Time   time.Time `json:"time"`
	Reason string    `json:"reason"`
	Size   int64     `json:"size"`
}

// ladegast-20261213-030000-auto.db
var nameRe = regexp.MustCompile(`^ladegast-(\d{8}-\d{6})-([a-z0-9.\-]+)\.db$`)

// ValidName reports whether name is a backup file name (never a path).
func ValidName(name string) bool { return nameRe.MatchString(name) }

type Manager struct {
	dir string
	src Source
	now func() time.Time
	mu  sync.Mutex
}

func New(dir string, src Source) *Manager {
	return &Manager{dir: dir, src: src, now: time.Now}
}

func (m *Manager) Dir() string { return m.dir }

// Path returns the file path of a backup, or an error for invalid names.
func (m *Manager) Path(name string) (string, error) {
	if !ValidName(name) {
		return "", errors.New("invalid backup name")
	}
	return filepath.Join(m.dir, name), nil
}

// Create writes a new backup and prunes old ones. reason ends up in the
// file name (lower case letters, digits, dots and dashes).
func (m *Manager) Create(reason string) (Info, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	reason = sanitize(reason)
	if err := os.MkdirAll(m.dir, 0o700); err != nil {
		return Info{}, fmt.Errorf("backup dir: %w", err)
	}
	// Names have second precision: keep them unique and in order.
	t := m.now().Truncate(time.Second)
	if last, ok := m.Last(); ok && !t.After(last.Time) {
		t = last.Time.Add(time.Second)
	}
	name := fmt.Sprintf("ladegast-%s-%s.db", t.Format("20060102-150405"), reason)
	final := filepath.Join(m.dir, name)
	tmp := final + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return Info{}, err
	}
	n, err := m.src.WriteBackup(f)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, final)
	}
	if err != nil {
		os.Remove(tmp)
		return Info{}, fmt.Errorf("write backup: %w", err)
	}
	m.pruneLocked()
	return Info{Name: name, Time: t, Reason: reason, Size: n}, nil
}

// List returns all backups, newest first.
func (m *Manager) List() ([]Info, error) {
	entries, err := os.ReadDir(m.dir)
	if errors.Is(err, os.ErrNotExist) {
		return []Info{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := []Info{}
	for _, e := range entries {
		match := nameRe.FindStringSubmatch(e.Name())
		if match == nil || e.IsDir() {
			continue
		}
		t, err := time.ParseInLocation("20060102-150405", match[1], time.Local)
		if err != nil {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, Info{Name: e.Name(), Time: t, Reason: match[2], Size: fi.Size()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time.After(out[j].Time) })
	return out, nil
}

// Delete removes one backup.
func (m *Manager) Delete(name string) error {
	p, err := m.Path(name)
	if err != nil {
		return err
	}
	return os.Remove(p)
}

// pruneLocked deletes automatic backups beyond the last 7 days and the
// newest one of each of the last 12 months, and other kinds beyond the
// newest 20.
func (m *Manager) pruneLocked() {
	all, err := m.List()
	if err != nil {
		return
	}
	keep := map[string]bool{}
	days, months := map[string]bool{}, map[string]bool{}
	others := 0
	for _, b := range all { // newest first
		if b.Reason != ReasonAuto {
			if others < keepOther {
				keep[b.Name] = true
			}
			others++
			continue
		}
		day, month := b.Time.Format("2006-01-02"), b.Time.Format("2006-01")
		if !days[day] && len(days) < keepDaily {
			days[day] = true
			keep[b.Name] = true
		}
		if !months[month] && len(months) < keepMonthly {
			months[month] = true
			keep[b.Name] = true
		}
	}
	for _, b := range all {
		if !keep[b.Name] {
			if err := os.Remove(filepath.Join(m.dir, b.Name)); err == nil {
				log.Printf("backup: alte Sicherung %s gelöscht", b.Name)
			}
		}
	}
}

// Last returns the newest backup of any kind, if there is one.
func (m *Manager) Last() (Info, bool) {
	all, err := m.List()
	if err != nil || len(all) == 0 {
		return Info{}, false
	}
	return all[0], true
}

// Run makes the nightly backup: one per day, at or after 03:00, and right
// away if the newest automatic backup is more than a day old (e.g. the
// machine was off at night).
func (m *Manager) Run(ctx context.Context) {
	check := func() {
		now := m.now()
		last := m.lastAuto()
		due := last.IsZero() || now.Sub(last) > 25*time.Hour ||
			(now.Hour() >= 3 && last.Format("2006-01-02") != now.Format("2006-01-02"))
		if due {
			if b, err := m.Create(ReasonAuto); err != nil {
				log.Printf("backup: %v", err)
			} else {
				log.Printf("backup: %s angelegt", b.Name)
			}
		}
	}
	check()
	t := time.NewTicker(10 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			check()
		}
	}
}

func (m *Manager) lastAuto() time.Time {
	all, _ := m.List()
	for _, b := range all {
		if b.Reason == ReasonAuto {
			return b.Time
		}
	}
	return time.Time{}
}

func sanitize(reason string) string {
	reason = strings.ToLower(reason)
	var b strings.Builder
	for _, r := range reason {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '.', r == '-':
			b.WriteRune(r)
		case r == ' ' || r == '_':
			b.WriteRune('-')
		}
	}
	if b.Len() == 0 {
		return ReasonManual
	}
	return b.String()
}
