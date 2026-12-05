package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	bolt "go.etcd.io/bbolt"
)

var ErrNotFound = errors.New("not found")

// Guest is a person allowed to charge their vehicle, identified by a
// permanent link (ID, used as the URL slug) protected by a PIN.
type Guest struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	VehicleName     string  `json:"vehicleName"` // EVCC config name
	PINHash         string  `json:"pinHash"`
	RateSolarPerKWh float64 `json:"rateSolarPerKWh"`
	RateGridPerKWh  float64 `json:"rateGridPerKWh"`
	// RateNightPerKWh is the night-time grid rate. For EVCC guests it is
	// shown for information only; for OCPP guests grid energy charged in the
	// night window is billed with it.
	RateNightPerKWh float64 `json:"rateNightPerKWh"`
	// PriceSource is "evcc" to bill EVCC's own session price, or "own"
	// (also the empty value of older records) for the solar/grid rates.
	PriceSource string `json:"priceSource,omitempty"`
	// DataSource is "ocpp" when the guest's sessions come from the OCPP
	// wallbox (matched by RFID card), otherwise ("" or "evcc") from EVCC.
	DataSource string `json:"dataSource,omitempty"`
	// RFIDTags are the OCPP id tags (RFID cards) that belong to the guest.
	RFIDTags          []string     `json:"rfidTags,omitempty"`
	CreatedAt         time.Time    `json:"createdAt"`
	LinkRegeneratedAt time.Time    `json:"linkRegeneratedAt"`
	Settlements       []Settlement `json:"settlements,omitempty"`
}

const (
	PriceSourceOwn  = "own"
	PriceSourceEVCC = "evcc"
)

const (
	DataSourceEVCC = "evcc"
	DataSourceOCPP = "ocpp"
)

// UsesOCPP reports whether the guest's sessions come from the OCPP wallbox.
func (g Guest) UsesOCPP() bool { return g.DataSource == DataSourceOCPP }

// DataSourceOrDefault returns the guest's data source, "evcc" if unset.
func (g Guest) DataSourceOrDefault() string {
	if g.UsesOCPP() {
		return DataSourceOCPP
	}
	return DataSourceEVCC
}

// HasTag reports whether tag is one of the guest's RFID cards (case-insensitive).
func (g Guest) HasTag(tag string) bool {
	for _, t := range g.RFIDTags {
		if tag != "" && strings.EqualFold(t, tag) {
			return true
		}
	}
	return false
}

// UsesEVCCPrice reports whether the guest is billed with EVCC's session price.
func (g Guest) UsesEVCCPrice() bool { return g.PriceSource == PriceSourceEVCC }

// PriceSourceOrDefault returns the guest's price source, "own" if unset.
func (g Guest) PriceSourceOrDefault() string {
	if g.UsesEVCCPrice() {
		return PriceSourceEVCC
	}
	return PriceSourceOwn
}

// Settlement marks the moment a guest paid for all charging up to At. Only
// the timestamp is stored; amounts are derived from EVCC sessions between
// consecutive settlements. Stored inside the Guest so a regenerated link
// carries its history along and deleting the guest removes it.
type Settlement struct {
	ID string    `json:"id"`
	At time.Time `json:"at"`
}

// AddSettlement appends a settlement to the guest's record.
func (s *Store) AddSettlement(guestID string, st Settlement) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketGuests))
		v := b.Get([]byte(guestID))
		if v == nil {
			return ErrNotFound
		}
		var f Guest
		if err := json.Unmarshal(v, &f); err != nil {
			return err
		}
		f.Settlements = append(f.Settlements, st)
		return putJSON(b, f.ID, f)
	})
}

// DeleteSettlement removes one settlement; ErrNotFound if guest or
// settlement does not exist.
func (s *Store) DeleteSettlement(guestID, settlementID string) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketGuests))
		v := b.Get([]byte(guestID))
		if v == nil {
			return ErrNotFound
		}
		var f Guest
		if err := json.Unmarshal(v, &f); err != nil {
			return err
		}
		kept := f.Settlements[:0]
		for _, st := range f.Settlements {
			if st.ID != settlementID {
				kept = append(kept, st)
			}
		}
		if len(kept) == len(f.Settlements) {
			return ErrNotFound
		}
		f.Settlements = kept
		return putJSON(b, f.ID, f)
	})
}

func (s *Store) CreateGuest(f Guest) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketGuests))
		if b.Get([]byte(f.ID)) != nil {
			return fmt.Errorf("guest %q already exists", f.ID)
		}
		return putJSON(b, f.ID, f)
	})
}

func (s *Store) UpdateGuest(f Guest) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketGuests))
		if b.Get([]byte(f.ID)) == nil {
			return ErrNotFound
		}
		return putJSON(b, f.ID, f)
	})
}

func (s *Store) GetGuest(id string) (Guest, error) {
	var f Guest
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketGuests))
		v := b.Get([]byte(id))
		if v == nil {
			return ErrNotFound
		}
		return json.Unmarshal(v, &f)
	})
	return f, err
}

func (s *Store) DeleteGuest(id string) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketGuests))
		if b.Get([]byte(id)) == nil {
			return ErrNotFound
		}
		return b.Delete([]byte(id))
	})
}

func (s *Store) ListGuests() ([]Guest, error) {
	var out []Guest
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketGuests))
		return b.ForEach(func(_, v []byte) error {
			var f Guest
			if err := json.Unmarshal(v, &f); err != nil {
				return err
			}
			out = append(out, f)
			return nil
		})
	})
	return out, err
}

func putJSON(b *bolt.Bucket, key string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return b.Put([]byte(key), data)
}
