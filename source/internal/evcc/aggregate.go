package evcc

import "fmt"

// Summary totals a set of sessions in Ladegast's own currency terms, using
// per-guest rates rather than EVCC's own (possibly dynamic) tariff.
type Summary struct {
	ChargedKWh float64 `json:"chargedKWh"`
	SolarKWh   float64 `json:"solarKWh"`
	GridKWh    float64 `json:"gridKWh"`
	NightKWh   float64 `json:"nightKWh"` // part of GridKWh billed at the night rate
	CostEUR    float64 `json:"costEUR"`
}

// FilterByVehicle returns only the sessions belonging to the given EVCC
// vehicle name, so one guest never sees another guest's charging data.
func FilterByVehicle(sessions []Session, vehicleName string) []Session {
	var out []Session
	for _, s := range sessions {
		if s.Vehicle == vehicleName {
			out = append(out, s)
		}
	}
	return out
}

// Pricing decides how a session's cost is computed: either with Ladegast's
// own per-kWh rates (solar/grid) or by taking EVCC's session price as is.
type Pricing struct {
	UseEVCC         bool
	RateSolarPerKWh float64
	RateGridPerKWh  float64
	RateNightPerKWh float64
}

// Coster prices a single session.
type Coster interface {
	Cost(s Session) float64
}

// Cost returns the price of one session under p.
func (p Pricing) Cost(s Session) float64 {
	if s.FixedCost != nil {
		return *s.FixedCost
	}
	if p.UseEVCC {
		return s.EVCCCost()
	}
	night := s.NightKWh
	return s.SolarKWh()*p.RateSolarPerKWh + (s.GridKWh()-night)*p.RateGridPerKWh + night*p.RateNightPerKWh
}

// Summarize totals charged/solar/grid energy and cost for sessions.
func Summarize(sessions []Session, p Coster) Summary {
	var sum Summary
	for _, s := range sessions {
		sum.ChargedKWh += s.ChargedEnergy
		sum.SolarKWh += s.SolarKWh()
		sum.GridKWh += s.GridKWh()
		sum.NightKWh += s.NightKWh
		sum.CostEUR += p.Cost(s)
	}
	return sum
}

// Period is a granularity for grouping sessions in the dashboard.
type Period string

const (
	PeriodDay   Period = "day"
	PeriodWeek  Period = "week"
	PeriodMonth Period = "month"
	PeriodYear  Period = "year"
)

// Bucket returns the group key for a single session under the given
// period, e.g. "2026-10-17" (day), "2026-W42" (week), "2026-10" (month),
// "2026" (year).
func Bucket(period Period, s Session) string {
	t := s.Created
	switch period {
	case PeriodDay:
		return t.Format("2006-01-02")
	case PeriodWeek:
		year, week := t.ISOWeek()
		return fmt.Sprintf("%d-W%02d", year, week)
	case PeriodMonth:
		return t.Format("2006-01")
	case PeriodYear:
		return t.Format("2006")
	default:
		return t.Format("2006-01-02")
	}
}

// GroupBy buckets sessions by period and returns one Summary per bucket key.
func GroupBy(sessions []Session, period Period, p Coster) map[string]Summary {
	byKey := make(map[string][]Session)
	for _, s := range sessions {
		key := Bucket(period, s)
		byKey[key] = append(byKey[key], s)
	}
	out := make(map[string]Summary, len(byKey))
	for key, group := range byKey {
		out[key] = Summarize(group, p)
	}
	return out
}
