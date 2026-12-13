package store

import (
	"encoding/json"
	"sort"
	"strconv"
	"time"

	bolt "go.etcd.io/bbolt"
)

const (
	bucketOCPPSessions = "ocpp_sessions"
	bucketOCPPActive   = "ocpp_active"
	ocppSettingsKey    = "ocpp"
)

// OCPPSettings configures reading charging data from Home Assistant's OCPP
// integration (instead of EVCC).
type OCPPSettings struct {
	Enabled bool `json:"enabled"`
	// Device is the entity prefix of the charger, e.g. "charger" for
	// sensor.charger_connector_1_transaction_id.
	Device string `json:"device"`
	// Connectors lists the connector numbers to watch (default [1]).
	Connectors []int `json:"connectors"`
	// GridPowerEntity is an optional HA sensor (W or kW) with the house's
	// grid power. Used to split each session into solar and grid energy.
	GridPowerEntity string `json:"gridPowerEntity"`
	// GridPowerExportPositive: the sensor reports export (feed-in) as
	// positive and import as negative. Default (false): import positive.
	GridPowerExportPositive bool `json:"gridPowerExportPositive"`
	// NightStart/NightEnd ("22:00", "06:00") bound the night tariff window
	// in local time. Empty disables night pricing.
	NightStart string `json:"nightStart"`
	NightEnd   string `json:"nightEnd"`
}

// WithDefaults fills unset fields.
func (o OCPPSettings) WithDefaults() OCPPSettings {
	if o.Device == "" {
		o.Device = "charger"
	}
	if len(o.Connectors) == 0 {
		o.Connectors = []int{1}
	}
	return o
}

// OCPPSession is one finished charging session recorded from OCPP data.
type OCPPSession struct {
	ID           string    `json:"id"`
	Connector    int       `json:"connector"`
	TxID         string    `json:"txId"`
	IDTag        string    `json:"idTag"`
	GuestID      string    `json:"guestId"` // "" = not assigned
	Start        time.Time `json:"start"`
	End          time.Time `json:"end"`
	KWh          float64   `json:"kWh"`
	SolarKWh     float64   `json:"solarKWh"`
	GridNightKWh float64   `json:"gridNightKWh"` // grid energy inside the night window
}

// OCPPActive is the state of a session in progress on one connector. It is
// persisted so a restart of Ladegast does not lose the session.
type OCPPActive struct {
	Connector    int       `json:"connector"`
	TxID         string    `json:"txId"`
	IDTag        string    `json:"idTag"`
	Start        time.Time `json:"start"`
	StartMeter   float64   `json:"startMeter"`
	LastMeter    float64   `json:"lastMeter"`
	LastAt       time.Time `json:"lastAt"`
	PowerKW      float64   `json:"powerKW"`
	SolarKWh     float64   `json:"solarKWh"`
	GridNightKWh float64   `json:"gridNightKWh"`
}

// KWh returns the energy charged so far.
func (a OCPPActive) KWh() float64 { return a.LastMeter - a.StartMeter }

func (s *Store) GetOCPPSettings() (OCPPSettings, error) {
	var out OCPPSettings
	err := s.d().View(func(tx *bolt.Tx) error {
		v := tx.Bucket([]byte(bucketSettings)).Get([]byte(ocppSettingsKey))
		if v == nil {
			return nil
		}
		return json.Unmarshal(v, &out)
	})
	return out.WithDefaults(), err
}

func (s *Store) PutOCPPSettings(in OCPPSettings) error {
	return s.d().Update(func(tx *bolt.Tx) error {
		return putJSON(tx.Bucket([]byte(bucketSettings)), ocppSettingsKey, in)
	})
}

// PutOCPPSession creates or replaces a recorded session.
func (s *Store) PutOCPPSession(o OCPPSession) error {
	return s.d().Update(func(tx *bolt.Tx) error {
		return putJSON(tx.Bucket([]byte(bucketOCPPSessions)), o.ID, o)
	})
}

func (s *Store) GetOCPPSession(id string) (OCPPSession, error) {
	var o OCPPSession
	err := s.d().View(func(tx *bolt.Tx) error {
		v := tx.Bucket([]byte(bucketOCPPSessions)).Get([]byte(id))
		if v == nil {
			return ErrNotFound
		}
		return json.Unmarshal(v, &o)
	})
	return o, err
}

// ListOCPPSessions returns all recorded sessions, newest first.
func (s *Store) ListOCPPSessions() ([]OCPPSession, error) {
	var out []OCPPSession
	err := s.d().View(func(tx *bolt.Tx) error {
		return tx.Bucket([]byte(bucketOCPPSessions)).ForEach(func(_, v []byte) error {
			var o OCPPSession
			if err := json.Unmarshal(v, &o); err != nil {
				return err
			}
			out = append(out, o)
			return nil
		})
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Start.After(out[j].Start) })
	return out, err
}

func (s *Store) GetOCPPActive(connector int) (OCPPActive, bool, error) {
	var a OCPPActive
	found := false
	err := s.d().View(func(tx *bolt.Tx) error {
		v := tx.Bucket([]byte(bucketOCPPActive)).Get([]byte(strconv.Itoa(connector)))
		if v == nil {
			return nil
		}
		found = true
		return json.Unmarshal(v, &a)
	})
	return a, found, err
}

func (s *Store) PutOCPPActive(a OCPPActive) error {
	return s.d().Update(func(tx *bolt.Tx) error {
		return putJSON(tx.Bucket([]byte(bucketOCPPActive)), strconv.Itoa(a.Connector), a)
	})
}

func (s *Store) DeleteOCPPActive(connector int) error {
	return s.d().Update(func(tx *bolt.Tx) error {
		return tx.Bucket([]byte(bucketOCPPActive)).Delete([]byte(strconv.Itoa(connector)))
	})
}

// ListOCPPActive returns all sessions currently in progress.
func (s *Store) ListOCPPActive() ([]OCPPActive, error) {
	var out []OCPPActive
	err := s.d().View(func(tx *bolt.Tx) error {
		return tx.Bucket([]byte(bucketOCPPActive)).ForEach(func(_, v []byte) error {
			var a OCPPActive
			if err := json.Unmarshal(v, &a); err != nil {
				return err
			}
			out = append(out, a)
			return nil
		})
	})
	return out, err
}
