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
	// PriceHistory holds the guest's former prices, oldest first. A session
	// is priced with the first entry whose Until lies after its start, or
	// with the current rates if there is none.
	PriceHistory []PricePeriod `json:"priceHistory,omitempty"`
	// PaymentReport is the guest's "Ich habe überwiesen" notice, until the
	// admin settles (confirms) it. A rejected report stays so the guest sees
	// that the money has not arrived.
	PaymentReport *PaymentReport `json:"paymentReport,omitempty"`
}

// PaymentReport: the guest says they have transferred AmountEUR.
type PaymentReport struct {
	ReportedAt time.Time  `json:"reportedAt"`
	AmountEUR  float64    `json:"amountEUR"`
	RejectedAt *time.Time `json:"rejectedAt,omitempty"`
}

// Pending reports whether the report still waits for the admin.
func (r *PaymentReport) Pending() bool { return r != nil && r.RejectedAt == nil }

// SetPaymentReport stores, replaces or (with nil) removes the guest's report.
func (s *Store) SetPaymentReport(guestID string, r *PaymentReport) error {
	return s.modifyGuest(guestID, func(f *Guest) error {
		f.PaymentReport = r
		return nil
	})
}

// RejectPaymentReport marks a pending report as "not received".
func (s *Store) RejectPaymentReport(guestID string, at time.Time) error {
	return s.modifyGuest(guestID, func(f *Guest) error {
		if !f.PaymentReport.Pending() {
			return ErrNotFound
		}
		f.PaymentReport.RejectedAt = &at
		return nil
	})
}

// PricePeriod is a former price of a guest: valid for sessions that started
// before Until (and after the previous period's Until).
type PricePeriod struct {
	Until           time.Time `json:"until"`
	RateSolarPerKWh float64   `json:"rateSolarPerKWh"`
	RateGridPerKWh  float64   `json:"rateGridPerKWh"`
	RateNightPerKWh float64   `json:"rateNightPerKWh"`
	PriceSource     string    `json:"priceSource,omitempty"`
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

// Settlement marks the moment a guest paid for all charging up to At.
// Stored inside the Guest so a regenerated link carries its history along
// and deleting the guest removes it.
type Settlement struct {
	ID string    `json:"id"`
	At time.Time `json:"at"`
	// Totals are frozen when the settlement is made, so a later price change
	// or a session vanishing from EVCC never changes a paid amount. Nil for
	// older records until they are frozen on first read.
	Totals *SettlementTotals `json:"totals,omitempty"`
	// PaidEUR is what the guest actually transferred. Nil (older records)
	// means exactly the amount due. A difference is carried over into the
	// next period: underpaid stays open, overpaid becomes credit.
	PaidEUR *float64 `json:"paidEUR,omitempty"`
}

// SettlementTotals is what a settlement covered: everything charged since
// the previous settlement.
type SettlementTotals struct {
	ChargedKWh float64 `json:"chargedKWh"`
	SolarKWh   float64 `json:"solarKWh"`
	GridKWh    float64 `json:"gridKWh"`
	NightKWh   float64 `json:"nightKWh"`
	AmountEUR  float64 `json:"amountEUR"`
}

// modifyGuest loads a guest, applies fn and stores the result in one
// transaction; ErrNotFound if the guest does not exist.
func (s *Store) modifyGuest(guestID string, fn func(*Guest) error) error {
	return s.d().Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketGuests))
		v := b.Get([]byte(guestID))
		if v == nil {
			return ErrNotFound
		}
		var f Guest
		if err := json.Unmarshal(v, &f); err != nil {
			return err
		}
		if err := fn(&f); err != nil {
			return err
		}
		return putJSON(b, f.ID, f)
	})
}

// AddSettlement appends a settlement to the guest's record.
func (s *Store) AddSettlement(guestID string, st Settlement) error {
	return s.modifyGuest(guestID, func(f *Guest) error {
		f.Settlements = append(f.Settlements, st)
		f.PaymentReport = nil // settled: the report is answered
		return nil
	})
}

// FreezeSettlements stores computed totals for settlements that have none
// yet. Settlements that already have totals are left alone.
func (s *Store) FreezeSettlements(guestID string, totals map[string]SettlementTotals) error {
	return s.modifyGuest(guestID, func(f *Guest) error {
		for i, st := range f.Settlements {
			if t, ok := totals[st.ID]; ok && st.Totals == nil {
				f.Settlements[i].Totals = &t
			}
		}
		return nil
	})
}

// DeleteSettlement removes one settlement; ErrNotFound if guest or
// settlement does not exist. The following settlement then also covers the
// deleted one's period, so its frozen totals are dropped and recomputed.
func (s *Store) DeleteSettlement(guestID, settlementID string) error {
	return s.modifyGuest(guestID, func(f *Guest) error {
		var removed *Settlement
		kept := make([]Settlement, 0, len(f.Settlements))
		for _, st := range f.Settlements {
			if st.ID == settlementID {
				removed = &st
				continue
			}
			kept = append(kept, st)
		}
		if removed == nil {
			return ErrNotFound
		}
		next := -1
		for i, st := range kept {
			if st.At.After(removed.At) && (next < 0 || st.At.Before(kept[next].At)) {
				next = i
			}
		}
		if next >= 0 {
			kept[next].Totals = nil
		}
		f.Settlements = kept
		return nil
	})
}

func (s *Store) CreateGuest(f Guest) error {
	return s.d().Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketGuests))
		if b.Get([]byte(f.ID)) != nil {
			return fmt.Errorf("guest %q already exists", f.ID)
		}
		return putJSON(b, f.ID, f)
	})
}

func (s *Store) UpdateGuest(f Guest) error {
	return s.d().Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketGuests))
		if b.Get([]byte(f.ID)) == nil {
			return ErrNotFound
		}
		return putJSON(b, f.ID, f)
	})
}

func (s *Store) GetGuest(id string) (Guest, error) {
	var f Guest
	err := s.d().View(func(tx *bolt.Tx) error {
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
	return s.d().Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketGuests))
		if b.Get([]byte(id)) == nil {
			return ErrNotFound
		}
		return b.Delete([]byte(id))
	})
}

func (s *Store) ListGuests() ([]Guest, error) {
	var out []Guest
	err := s.d().View(func(tx *bolt.Tx) error {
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
