package store

import (
	"encoding/json"

	bolt "go.etcd.io/bbolt"
)

const settingsKey = "app"

// Influx holds the optional InfluxDB v2 connection used to look up the
// house battery's state of charge. The Token is stored as given (the bbolt
// file is 0600); it is never returned by the API.
type Influx struct {
	URL         string `json:"url"`
	Org         string `json:"org"`
	Bucket      string `json:"bucket"`
	Token       string `json:"token"`
	Measurement string `json:"measurement"` // default "batterySoc" (EVCC's own InfluxDB output)
	Field       string `json:"field"`       // default "value"
}

// Configured reports whether enough is set to query InfluxDB.
func (i Influx) Configured() bool {
	return i.URL != "" && i.Org != "" && i.Bucket != "" && i.Token != ""
}

// Settings are operator-editable options stored in the database.
type Settings struct {
	// BatteryMinSoc is the battery state of charge (percent) below which PV
	// energy is billed as grid energy, because it would otherwise have
	// charged the house battery. 0 disables the correction.
	BatteryMinSoc float64 `json:"batteryMinSoc"`
	Influx        Influx  `json:"influx"`
}

func (s *Store) GetSettings() (Settings, error) {
	var out Settings
	err := s.d().View(func(tx *bolt.Tx) error {
		v := tx.Bucket([]byte(bucketSettings)).Get([]byte(settingsKey))
		if v == nil {
			return nil
		}
		return json.Unmarshal(v, &out)
	})
	return out, err
}

func (s *Store) PutSettings(in Settings) error {
	return s.d().Update(func(tx *bolt.Tx) error {
		return putJSON(tx.Bucket([]byte(bucketSettings)), settingsKey, in)
	})
}

// GetMeta and PutMeta store small internal values (e.g. the version that
// last ran) in the settings bucket, next to the operator settings.
func (s *Store) GetMeta(key string) (string, error) {
	var out string
	err := s.d().View(func(tx *bolt.Tx) error {
		out = string(tx.Bucket([]byte(bucketSettings)).Get([]byte("meta:" + key)))
		return nil
	})
	return out, err
}

func (s *Store) PutMeta(key, value string) error {
	return s.d().Update(func(tx *bolt.Tx) error {
		return tx.Bucket([]byte(bucketSettings)).Put([]byte("meta:"+key), []byte(value))
	})
}
