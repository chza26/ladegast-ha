package influx

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const sampleCSV = `#datatype,string,long,dateTime:RFC3339,dateTime:RFC3339,dateTime:RFC3339,double
#group,false,false,true,true,false,false
#default,_result,,,,,
,result,table,_start,_stop,_time,_value
,,0,2026-06-01T11:00:00Z,2026-06-01T13:00:00Z,2026-06-01T11:59:00Z,50
,,0,2026-06-01T11:00:00Z,2026-06-01T13:00:00Z,2026-06-01T12:02:00Z,90

,result,table,_start,_stop,_time,_value
,,1,2026-06-01T11:00:00Z,2026-06-01T13:00:00Z,2026-06-01T12:03:00Z,95
`

func TestSocQueriesAndParses(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/query" || r.URL.Query().Get("org") != "my org" ||
			r.Header.Get("Authorization") != "Token tok" || r.Header.Get("Content-Type") != "application/vnd.flux" {
			t.Errorf("bad request: %s %v", r.URL, r.Header)
		}
		b := make([]byte, 2048)
		n, _ := r.Body.Read(b)
		if !strings.Contains(string(b[:n]), `r._measurement == "batterySoc"`) {
			t.Errorf("query = %s", b[:n])
		}
		_, _ = w.Write([]byte(sampleCSV))
	}))
	defer srv.Close()
	from := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	pts, err := New(Config{URL: srv.URL + "/", Org: "my org", Bucket: "b", Token: "tok"}).Soc(context.Background(), from, from.Add(time.Hour), time.Hour)
	if err != nil || len(pts) != 3 || pts[0].Soc != 50 || pts[2].Soc != 95 {
		t.Fatalf("pts=%+v err=%v", pts, err)
	}
}

func TestSocHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(401) }))
	defer srv.Close()
	if _, err := New(Config{URL: srv.URL}).Soc(context.Background(), time.Now(), time.Now(), time.Minute); err == nil {
		t.Fatal("want error")
	}
}

func TestBelowFraction(t *testing.T) {
	base := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	at := func(m int) time.Time { return base.Add(time.Duration(m) * time.Minute) }
	pts := []Point{{at(-5), 50}, {at(2), 90}}
	// 0-2 min at 50 (below 80), 2-4 min at 90
	f, ok := BelowFraction(pts, at(0), at(4), 80)
	if !ok || math.Abs(f-0.5) > 1e-9 {
		t.Fatalf("f=%v ok=%v", f, ok)
	}
	if f, _ := BelowFraction(pts, at(2), at(4), 80); f != 0 {
		t.Fatalf("f=%v want 0", f)
	}
	if f, _ := BelowFraction(pts, at(0), at(1), 80); f != 1 {
		t.Fatalf("f=%v want 1", f)
	}
	if _, ok := BelowFraction(nil, at(0), at(4), 80); ok {
		t.Fatal("want !ok without points")
	}
	// no point before the window: only covered part counts
	late := []Point{{at(2), 50}}
	if f, ok := BelowFraction(late, at(0), at(4), 80); !ok || f != 1 {
		t.Fatalf("f=%v ok=%v", f, ok)
	}
}
