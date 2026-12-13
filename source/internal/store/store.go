// Package store persists Ladegast's own entities (guests, admins, login
// rate-limiting, operator settings) in a local bbolt file. Charging data
// itself is never stored here — it is read live from EVCC (see
// internal/evcc).
package store

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	bolt "go.etcd.io/bbolt"
)

var buckets = []string{bucketGuests, bucketAdmins, bucketRateLimit, bucketSettings, bucketOCPPSessions, bucketOCPPActive, bucketAdjustments}

const (
	bucketGuests    = "guests"
	bucketAdmins    = "admins"
	bucketRateLimit = "rate_limit"
	bucketSettings  = "settings"

	// legacyBucketGuests is the pre-rename name of bucketGuests; existing
	// databases are migrated on Open.
	legacyBucketGuests = "friends"
)

type Store struct {
	db     atomic.Pointer[bolt.DB]
	path   string
	swapMu sync.Mutex // serializes restores
}

// d returns the current database; it changes only when a backup is restored.
func (s *Store) d() *bolt.DB { return s.db.Load() }

// Open opens (creating if necessary) the bbolt database file inside dataDir.
func Open(dataDir string) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	path := filepath.Join(dataDir, "ladegast.db")
	db, err := openDB(path)
	if err != nil {
		return nil, err
	}
	s := &Store{path: path}
	s.db.Store(db)
	return s, nil
}

func openDB(path string) (*bolt.DB, error) {
	db, err := bolt.Open(path, 0o600, &bolt.Options{Timeout: 5 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	err = db.Update(func(tx *bolt.Tx) error {
		if err := migrateLegacyGuests(tx); err != nil {
			return err
		}
		for _, name := range buckets {
			if _, err := tx.CreateBucketIfNotExists([]byte(name)); err != nil {
				return fmt.Errorf("create bucket %q: %w", name, err)
			}
		}
		return nil
	})
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func (s *Store) Close() error {
	return s.d().Close()
}

// WriteBackup writes a consistent copy of the whole database to w while
// the database stays in use.
func (s *Store) WriteBackup(w io.Writer) (int64, error) {
	var n int64
	err := s.d().View(func(tx *bolt.Tx) error {
		var err error
		n, err = tx.WriteTo(w)
		return err
	})
	return n, err
}

// CheckBackup reports whether the file is a readable Ladegast database.
func CheckBackup(path string) error {
	_, err := InspectBackup(path)
	return err
}

// BackupStats are counts shown next to a backup in the admin area.
type BackupStats struct {
	Guests       int `json:"guests"`
	OCPPSessions int `json:"ocppSessions"`
	Adjustments  int `json:"adjustments"`
}

// InspectBackup opens a backup file read-only, checks that it is a Ladegast
// database and counts what it holds.
func InspectBackup(path string) (BackupStats, error) {
	var st BackupStats
	db, err := bolt.Open(path, 0o600, &bolt.Options{ReadOnly: true, Timeout: time.Second})
	if err != nil {
		return st, fmt.Errorf("not a database: %w", err)
	}
	defer db.Close()
	err = db.View(func(tx *bolt.Tx) error {
		g := tx.Bucket([]byte(bucketGuests))
		if g == nil {
			g = tx.Bucket([]byte(legacyBucketGuests))
		}
		if g == nil {
			return fmt.Errorf("not a Ladegast database")
		}
		st.Guests = g.Stats().KeyN
		if b := tx.Bucket([]byte(bucketOCPPSessions)); b != nil {
			st.OCPPSessions = b.Stats().KeyN
		}
		if b := tx.Bucket([]byte(bucketAdjustments)); b != nil {
			st.Adjustments = b.Stats().KeyN
		}
		return nil
	})
	return st, err
}

// RestoreFrom replaces the database with the backup file at path, without
// a restart: the file is copied over the live one and reopened; requests in
// flight finish on the old database first.
func (s *Store) RestoreFrom(path string) error {
	if err := CheckBackup(path); err != nil {
		return err
	}
	s.swapMu.Lock()
	defer s.swapMu.Unlock()

	tmp := s.path + ".restore"
	if err := copyFile(path, tmp); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.path); err != nil {
		os.Remove(tmp)
		return err
	}
	db, err := openDB(s.path)
	if err != nil {
		return err
	}
	old := s.db.Swap(db)
	return old.Close() // waits for open transactions
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Sync(); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// migrateLegacyGuests moves the contents of the old "friends" bucket into
// "guests" (once) so databases created before the rename keep their data.
func migrateLegacyGuests(tx *bolt.Tx) error {
	old := tx.Bucket([]byte(legacyBucketGuests))
	if old == nil {
		return nil
	}
	if tx.Bucket([]byte(bucketGuests)) != nil {
		return nil // already migrated; leave the legacy bucket untouched
	}
	dst, err := tx.CreateBucket([]byte(bucketGuests))
	if err != nil {
		return fmt.Errorf("create bucket %q: %w", bucketGuests, err)
	}
	if err := old.ForEach(func(k, v []byte) error { return dst.Put(k, v) }); err != nil {
		return fmt.Errorf("migrate guests: %w", err)
	}
	return tx.DeleteBucket([]byte(legacyBucketGuests))
}
