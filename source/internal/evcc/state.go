package evcc

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Loadpoint is the live state of one EVCC loadpoint, from GET /api/state.
// Only the fields Ladegast shows are read (see loadpointFrom).
type Loadpoint struct {
	Title        string
	Connected    bool
	Charging     bool
	Enabled      bool
	Mode         string
	VehicleName  string
	VehicleTitle string
	// ChargePower in W; SessionEnergy / ChargedEnergy in Wh (older EVCC
	// versions only have chargedEnergy).
	ChargePower            float64
	SessionEnergy          float64
	ChargedEnergy          float64
	SessionSolarPercentage *float64
	SessionPrice           *float64
	PlanActive             bool
	SmartCostLimit         *float64
}

// EnergyKWh is the energy charged in the current session.
func (l Loadpoint) EnergyKWh() float64 {
	if l.SessionEnergy > 0 {
		return l.SessionEnergy / 1000
	}
	return l.ChargedEnergy / 1000
}

// HasVehicle reports whether the loadpoint's vehicle is the given one,
// by config name or display title (sessions use the title).
func (l Loadpoint) HasVehicle(name string) bool {
	name = strings.TrimSpace(name)
	return name != "" && (strings.EqualFold(l.VehicleName, name) || strings.EqualFold(l.VehicleTitle, name))
}

// Loadpoints returns the live state of all loadpoints.
func (c *Client) Loadpoints(ctx context.Context) ([]Loadpoint, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/state", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	// Older EVCC versions wrap the state in {"result": ...}. Fields are read
	// leniently: a field of an unexpected type must not break the rest.
	var body struct {
		Loadpoints []map[string]any
		Result     *struct {
			Loadpoints []map[string]any
		}
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("decode state response: %w", err)
	}
	raw := body.Loadpoints
	if body.Result != nil && len(raw) == 0 {
		raw = body.Result.Loadpoints
	}
	out := make([]Loadpoint, 0, len(raw))
	for _, m := range raw {
		out = append(out, loadpointFrom(m))
	}
	return out, nil
}

func loadpointFrom(m map[string]any) Loadpoint {
	str := func(k string) string { v, _ := m[k].(string); return v }
	flag := func(k string) bool { v, _ := m[k].(bool); return v }
	num := func(k string) float64 { v, _ := m[k].(float64); return v }
	opt := func(k string) *float64 {
		if v, ok := m[k].(float64); ok {
			return &v
		}
		return nil
	}
	return Loadpoint{
		Title: str("title"), Connected: flag("connected"), Charging: flag("charging"), Enabled: flag("enabled"),
		Mode: str("mode"), VehicleName: str("vehicleName"), VehicleTitle: str("vehicleTitle"),
		ChargePower: num("chargePower"), SessionEnergy: num("sessionEnergy"), ChargedEnergy: num("chargedEnergy"),
		SessionSolarPercentage: opt("sessionSolarPercentage"), SessionPrice: opt("sessionPrice"),
		PlanActive: flag("planActive"), SmartCostLimit: opt("smartCostLimit"),
	}
}
