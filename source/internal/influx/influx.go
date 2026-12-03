// Package influx reads the house battery's state of charge from an
// InfluxDB v2 instance (e.g. the one EVCC writes to). It is optional;
// without it Ladegast bills with EVCC's own solar share.
package influx

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	URL, Org, Bucket, Token string
	Measurement, Field      string
}

type Point struct {
	Time time.Time
	Soc  float64
}

type Client struct {
	cfg  Config
	http *http.Client
}

func New(cfg Config) *Client {
	if cfg.Measurement == "" {
		cfg.Measurement = "batterySoc"
	}
	if cfg.Field == "" {
		cfg.Field = "value"
	}
	cfg.URL = strings.TrimSuffix(cfg.URL, "/")
	return &Client{cfg: cfg, http: &http.Client{Timeout: 15 * time.Second}}
}

// flux quotes s as a Flux string literal.
func flux(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, `${`, `\${`)
	return `"` + s + `"`
}

// Soc returns battery SoC points in [from-lookback, to], oldest first, down-
// sampled to one point per minute. The lookback lets callers know the value
// at `from` even if no point was written exactly then.
func (c *Client) Soc(ctx context.Context, from, to time.Time, lookback time.Duration) ([]Point, error) {
	q := fmt.Sprintf(`from(bucket: %s)
  |> range(start: %s, stop: %s)
  |> filter(fn: (r) => r._measurement == %s and r._field == %s)
  |> aggregateWindow(every: 1m, fn: last, createEmpty: false)
  |> keep(columns: ["_time", "_value"])`,
		flux(c.cfg.Bucket),
		from.Add(-lookback).UTC().Format(time.RFC3339),
		to.Add(time.Minute).UTC().Format(time.RFC3339),
		flux(c.cfg.Measurement), flux(c.cfg.Field))

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.cfg.URL+"/api/v2/query?org="+url.QueryEscape(c.cfg.Org), strings.NewReader(q))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Token "+c.cfg.Token)
	req.Header.Set("Content-Type", "application/vnd.flux")
	req.Header.Set("Accept", "application/csv")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("influx request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("influx returned status %d", resp.StatusCode)
	}
	return parseCSV(resp.Body)
}

// Ping runs a trivial authenticated query to validate URL, org and token.
func (c *Client) Ping(ctx context.Context) error {
	_, err := c.Soc(ctx, time.Now(), time.Now(), time.Minute)
	return err
}

// parseCSV reads Influx annotated CSV: possibly several tables, each with
// its own header row, "#" annotation rows and blank separators.
func parseCSV(r io.Reader) ([]Point, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	var out []Point
	timeCol, valCol := -1, -1
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse influx csv: %w", err)
		}
		if len(rec) == 0 || (len(rec) == 1 && rec[0] == "") || strings.HasPrefix(rec[0], "#") {
			continue
		}
		if tc := indexOf(rec, "_time"); tc >= 0 {
			timeCol, valCol = tc, indexOf(rec, "_value")
			continue
		}
		if timeCol < 0 || valCol < 0 || valCol >= len(rec) || timeCol >= len(rec) {
			continue
		}
		t, err := time.Parse(time.RFC3339Nano, rec[timeCol])
		if err != nil {
			continue
		}
		v, err := strconv.ParseFloat(rec[valCol], 64)
		if err != nil {
			continue
		}
		out = append(out, Point{t, v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time.Before(out[j].Time) })
	return out, nil
}

func indexOf(rec []string, name string) int {
	for i, f := range rec {
		if f == name {
			return i
		}
	}
	return -1
}

// BelowFraction returns the share (0..1) of [from, to] during which the SoC
// was strictly below threshold. Values are held until the next point; the
// last point before `from` provides the starting value. ok is false when no
// SoC value covers the window at all.
func BelowFraction(points []Point, from, to time.Time, threshold float64) (frac float64, ok bool) {
	total := to.Sub(from)
	if total <= 0 || len(points) == 0 {
		return 0, false
	}
	// index of the last point at or before from
	i := sort.Search(len(points), func(j int) bool { return points[j].Time.After(from) }) - 1
	var below, covered time.Duration
	cur := from
	for {
		var val float64
		have := false
		if i >= 0 {
			val, have = points[i].Soc, true
		}
		next := to
		if i+1 < len(points) && points[i+1].Time.Before(to) {
			next = points[i+1].Time
		}
		if have {
			d := next.Sub(cur)
			covered += d
			if val < threshold {
				below += d
			}
		}
		if !next.Before(to) {
			break
		}
		cur = next
		i++
	}
	if covered == 0 {
		return 0, false
	}
	return float64(below) / float64(covered), true
}
