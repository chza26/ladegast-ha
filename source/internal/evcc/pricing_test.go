package evcc

import (
	"math"
	"testing"
)

func TestPricingCost(t *testing.T) {
	pct := 40.0
	price := 3.21
	ppk := 0.25
	s := Session{ChargedEnergy: 10, SolarPercentage: &pct, Price: &price, PricePerKWh: &ppk}

	own := Pricing{RateSolarPerKWh: 0.1, RateGridPerKWh: 0.4}
	if got, want := own.Cost(s), 4*0.1+6*0.4; math.Abs(got-want) > 1e-9 {
		t.Errorf("own cost = %v, want %v", got, want)
	}
	ev := Pricing{UseEVCC: true, RateSolarPerKWh: 0.1, RateGridPerKWh: 0.4}
	if got := ev.Cost(s); got != price {
		t.Errorf("evcc cost = %v, want %v (session price)", got, price)
	}
	s.Price = nil
	if got := ev.Cost(s); math.Abs(got-2.5) > 1e-9 {
		t.Errorf("evcc cost without price = %v, want 2.5 (energy x pricePerKWh)", got)
	}
	s.PricePerKWh = nil
	if got := ev.Cost(s); got != 0 {
		t.Errorf("evcc cost without any price = %v, want 0", got)
	}
}

func TestPricingCost_NightPartOfGrid(t *testing.T) {
	pct := 20.0
	s := Session{ChargedEnergy: 10, SolarPercentage: &pct, NightKWh: 5} // 2 solar, 3 day grid, 5 night
	p := Pricing{RateSolarPerKWh: 0.1, RateGridPerKWh: 0.4, RateNightPerKWh: 0.2}
	if got, want := p.Cost(s), 2*0.1+3*0.4+5*0.2; math.Abs(got-want) > 1e-9 {
		t.Errorf("cost = %v, want %v", got, want)
	}
	if sum := Summarize([]Session{s}, p); sum.NightKWh != 5 {
		t.Errorf("summary night = %v, want 5", sum.NightKWh)
	}
}
