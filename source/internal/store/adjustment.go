package store

import (
	"encoding/json"
	"sort"
	"time"

	bolt "go.etcd.io/bbolt"
)

const bucketAdjustments = "adjustments"

// Kinds of manual session adjustments.
const (
	AdjustAdd  = "add"  // a session that was never recorded
	AdjustEdit = "edit" // replaces energy and price of a recorded session
	AdjustHide = "hide" // leaves a recorded session out
)

// Adjustment is a manual change by the admin to a guest's sessions. The
// recorded data (EVCC, OCPP) stays untouched; adjustments are applied on
// top and can be reverted by deleting them.
type Adjustment struct {
	ID      string `json:"id"`
	GuestID string `json:"guestId"`
	Kind    string `json:"kind"`
	// Target is the key of the recorded session (edit, hide).
	Target string `json:"target,omitempty"`
	// Start is the session's start: the new session's (add) or the
	// target's (edit, hide).
	Start     time.Time `json:"start"`
	KWh       float64   `json:"kWh"`
	PriceEUR  float64   `json:"priceEUR"`
	Note      string    `json:"note,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

func (s *Store) PutAdjustment(a Adjustment) error {
	return s.d().Update(func(tx *bolt.Tx) error {
		return putJSON(tx.Bucket([]byte(bucketAdjustments)), a.ID, a)
	})
}

// DeleteAdjustment removes one adjustment; ErrNotFound if it does not exist.
func (s *Store) DeleteAdjustment(id string) error {
	return s.d().Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketAdjustments))
		if b.Get([]byte(id)) == nil {
			return ErrNotFound
		}
		return b.Delete([]byte(id))
	})
}

func (s *Store) GetAdjustment(id string) (Adjustment, error) {
	var a Adjustment
	err := s.d().View(func(tx *bolt.Tx) error {
		v := tx.Bucket([]byte(bucketAdjustments)).Get([]byte(id))
		if v == nil {
			return ErrNotFound
		}
		return json.Unmarshal(v, &a)
	})
	return a, err
}

// ListAdjustments returns the guest's adjustments, oldest first.
func (s *Store) ListAdjustments(guestID string) ([]Adjustment, error) {
	var out []Adjustment
	err := s.d().View(func(tx *bolt.Tx) error {
		return tx.Bucket([]byte(bucketAdjustments)).ForEach(func(_, v []byte) error {
			var a Adjustment
			if err := json.Unmarshal(v, &a); err != nil {
				return err
			}
			if a.GuestID == guestID {
				out = append(out, a)
			}
			return nil
		})
	})
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, err
}
