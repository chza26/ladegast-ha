package evcc

import "time"

// Session mirrors a single charging session as returned by EVCC's
// GET /api/sessions. Fields not needed by Ladegast are omitted even
// though EVCC's response contains more.
type Session struct {
	ID              int       `json:"id"`
	Created         time.Time `json:"created"`
	Finished        time.Time `json:"finished"`
	Loadpoint       string    `json:"loadpoint"`
	Vehicle         string    `json:"vehicle"`
	ChargedEnergy   float64   `json:"chargedEnergy"`
	SolarPercentage *float64  `json:"solarPercentage"`
	// Price and PricePerKWh are EVCC's own cost figures, computed with the
	// tariff configured in EVCC (including dynamic tariffs). For a running
	// session EVCC updates them live.
	Price       *float64 `json:"price"`
	PricePerKWh *float64 `json:"pricePerKWh"`

	// NightKWh is the part of the grid energy charged inside the night
	// tariff window. Only known for sessions recorded via OCPP.
	NightKWh float64 `json:"-"`
	// Running marks a session still in progress (OCPP only).
	Running bool `json:"-"`

	// Key identifies a recorded session for manual corrections, e.g.
	// "evcc:42" or "ocpp:<id>". Empty for running sessions.
	Key string `json:"-"`
	// FixedCost, when set by a manual entry or correction, replaces the
	// computed price.
	FixedCost *float64 `json:"-"`
	// Manual marks a session added by hand, Corrected one changed by hand,
	// Hidden one left out (only listed to the admin).
	Manual, Corrected, Hidden bool   `json:"-"`
	Note                      string `json:"-"`
	AdjustmentID              string `json:"-"`
}

// EVCCCost returns the session's cost as calculated by EVCC: Price if set,
// otherwise ChargedEnergy * PricePerKWh, otherwise 0.
func (s Session) EVCCCost() float64 {
	if s.Price != nil {
		return *s.Price
	}
	if s.PricePerKWh != nil {
		return s.ChargedEnergy * (*s.PricePerKWh)
	}
	return 0
}

// SolarKWh returns the portion of ChargedEnergy attributed to solar
// production. EVCC reports no separate grid field, so the remainder is the
// grid share (see GridKWh).
func (s Session) SolarKWh() float64 {
	if s.SolarPercentage == nil {
		return 0
	}
	return s.ChargedEnergy * (*s.SolarPercentage) / 100
}

// GridKWh returns the portion of ChargedEnergy drawn from the grid.
func (s Session) GridKWh() float64 {
	return s.ChargedEnergy - s.SolarKWh()
}
