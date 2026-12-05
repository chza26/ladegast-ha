// Package hass is a minimal client for Home Assistant's REST API, used to
// read the OCPP integration's sensors. Inside a Home Assistant add-on it
// talks to the Supervisor's proxy with the add-on's SUPERVISOR_TOKEN.
package hass

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ErrNotFound means Home Assistant does not know the entity.
var ErrNotFound = errors.New("entity not found")

// State is one entity's state.
type State struct {
	EntityID   string         `json:"entity_id"`
	State      string         `json:"state"`
	Attributes map[string]any `json:"attributes"`
}

// Unit returns the unit_of_measurement attribute ("" if none).
func (s State) Unit() string {
	u, _ := s.Attributes["unit_of_measurement"].(string)
	return u
}

// Number parses the state as a float. ok is false for unknown/unavailable
// or non-numeric states.
func (s State) Number() (float64, bool) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s.State), 64)
	return v, err == nil
}

// Known reports whether the state carries a value.
func (s State) Known() bool {
	switch strings.ToLower(strings.TrimSpace(s.State)) {
	case "", "unknown", "unavailable", "none":
		return false
	}
	return true
}

// Client reads entity states. It tries its base URLs in order and keeps
// the first one that answers (the Supervisor's hostname does not resolve
// in every network mode, so its IP is a fallback).
type Client struct {
	bases      []string
	token      string
	httpClient *http.Client

	mu   sync.Mutex
	good string
}

// New returns a client for the given API base URLs (e.g.
// "http://supervisor/core/api") and bearer token.
func New(token string, bases ...string) *Client {
	trimmed := make([]string, 0, len(bases))
	for _, b := range bases {
		if b = strings.TrimSuffix(strings.TrimSpace(b), "/"); b != "" {
			trimmed = append(trimmed, b)
		}
	}
	return &Client{bases: trimmed, token: token, httpClient: &http.Client{Timeout: 10 * time.Second}}
}

// Configured reports whether the client can be used at all.
func (c *Client) Configured() bool { return c != nil && len(c.bases) > 0 && c.token != "" }

// State returns the state of one entity.
func (c *Client) State(ctx context.Context, entityID string) (State, error) {
	var st State
	err := c.get(ctx, "/states/"+url.PathEscape(entityID), &st)
	return st, err
}

// States returns all entity states.
func (c *Client) States(ctx context.Context) ([]State, error) {
	var out []State
	err := c.get(ctx, "/states", &out)
	return out, err
}

func (c *Client) get(ctx context.Context, path string, v any) error {
	if !c.Configured() {
		return errors.New("home assistant API not configured")
	}
	c.mu.Lock()
	order := append([]string(nil), c.bases...)
	if c.good != "" {
		order = append([]string{c.good}, order...)
	}
	c.mu.Unlock()

	var lastErr error
	for _, base := range order {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue // try the next base URL
		}
		c.mu.Lock()
		c.good = base
		c.mu.Unlock()
		defer resp.Body.Close()
		switch {
		case resp.StatusCode == http.StatusNotFound:
			return ErrNotFound
		case resp.StatusCode >= 300:
			return fmt.Errorf("home assistant returned status %d for %s", resp.StatusCode, path)
		}
		return json.NewDecoder(resp.Body).Decode(v)
	}
	return fmt.Errorf("home assistant request failed: %w", lastErr)
}

// PowerKW converts a power sensor's state to kW using its unit (W or kW).
func PowerKW(s State) (float64, bool) {
	v, ok := s.Number()
	if !ok {
		return 0, false
	}
	switch strings.ToLower(s.Unit()) {
	case "w":
		return v / 1000, true
	case "mw":
		return v * 1000, true
	default: // kW or unitless: assume kW
		return v, true
	}
}

// EnergyKWh converts an energy sensor's state to kWh using its unit.
func EnergyKWh(s State) (float64, bool) {
	v, ok := s.Number()
	if !ok {
		return 0, false
	}
	switch strings.ToLower(s.Unit()) {
	case "wh":
		return v / 1000, true
	case "mwh":
		return v * 1000, true
	default:
		return v, true
	}
}
