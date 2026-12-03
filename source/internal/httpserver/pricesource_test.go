package httpserver

import (
	"net/http"
	"testing"
)

func TestAdminGuest_PriceSourceAndNightRate(t *testing.T) {
	client, base := adminClient(t)
	id, _ := createGuestVia(t, client, base, createGuestRequest{
		Name: "Alex", VehicleName: "vehicle_1", RateSolarPerKWh: 0.1, RateGridPerKWh: 0.3,
		RateNightPerKWh: 0.22, PriceSource: "evcc",
	})

	resp, err := client.Get(base + "/admin/guests")
	if err != nil {
		t.Fatal(err)
	}
	var guests []adminGuest
	mustDecode(t, resp, &guests)
	if len(guests) != 1 || guests[0].ID != id || guests[0].PriceSource != "evcc" || guests[0].RateNightPerKWh != 0.22 {
		t.Fatalf("guests = %+v, want one with priceSource=evcc rateNight=0.22", guests)
	}

	// Older records/requests without a source default to "own".
	createGuestVia(t, client, base, createGuestRequest{Name: "B", VehicleName: "vehicle_2"})
	resp, _ = client.Get(base + "/admin/guests")
	mustDecode(t, resp, &guests)
	for _, g := range guests {
		if g.Name == "B" && g.PriceSource != "own" {
			t.Errorf("default priceSource = %q, want own", g.PriceSource)
		}
	}

	bad := mustPostJSON(t, client, base+"/admin/guests", createGuestRequest{Name: "C", VehicleName: "v", PriceSource: "magic"})
	if bad.StatusCode != http.StatusBadRequest {
		t.Errorf("invalid priceSource status = %d, want 400", bad.StatusCode)
	}
	neg := mustPostJSON(t, client, base+"/admin/guests", createGuestRequest{Name: "D", VehicleName: "v", RateNightPerKWh: -1})
	if neg.StatusCode != http.StatusBadRequest {
		t.Errorf("negative night rate status = %d, want 400", neg.StatusCode)
	}
}
