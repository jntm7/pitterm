// Package openf1 is a small cached client for the OpenF1 REST API (https://openf1.org).
package openf1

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

// Client fetches OpenF1 resources and caches successful responses for a fixed TTL.
type Client struct {
	baseURL string
	http    *http.Client
	ttl     time.Duration
	retries int
	backoff time.Duration

	mu    sync.Mutex
	cache map[string]cacheEntry
}

// cacheEntry holds the raw JSON body of one response and when it expires.
type cacheEntry struct {
	body    []byte
	expires time.Time
}

// New returns a Client for baseURL (e.g. "https://api.openf1.org/v1") with the given request timeout and cache TTL.
func New(baseURL string, timeout, ttl time.Duration) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: timeout},
		ttl:     ttl,
		retries: 2,
		backoff: 700 * time.Millisecond,
		cache:   map[string]cacheEntry{},
	}
}

// Sessions returns every session of a season, optionally only those named sessionName (e.g. "Race").
func (c *Client) Sessions(ctx context.Context, year int, sessionName string) ([]Session, error) {
	q := url.Values{"year": {strconv.Itoa(year)}}
	if sessionName != "" {
		q.Set("session_name", sessionName)
	}
	return get[Session](ctx, c, "sessions", q)
}

// SessionsByMeeting returns the sessions of one race weekend.
func (c *Client) SessionsByMeeting(ctx context.Context, meetingKey int) ([]Session, error) {
	return get[Session](ctx, c, "sessions", url.Values{"meeting_key": {strconv.Itoa(meetingKey)}})
}

// Meetings returns every meeting (race weekend or test) of a season.
func (c *Client) Meetings(ctx context.Context, year int) ([]Meeting, error) {
	return get[Meeting](ctx, c, "meetings", url.Values{"year": {strconv.Itoa(year)}})
}

// SessionResults returns the classification of one session.
func (c *Client) SessionResults(ctx context.Context, sessionKey int) ([]SessionResult, error) {
	return get[SessionResult](ctx, c, "session_result", url.Values{"session_key": {strconv.Itoa(sessionKey)}})
}

// ChampionshipDrivers returns the drivers' standings after a meeting.
func (c *Client) ChampionshipDrivers(ctx context.Context, meetingKey int) ([]ChampionshipDriver, error) {
	return get[ChampionshipDriver](ctx, c, "championship_drivers", url.Values{"meeting_key": {strconv.Itoa(meetingKey)}})
}

// ChampionshipTeams returns the constructors' standings after a meeting.
func (c *Client) ChampionshipTeams(ctx context.Context, meetingKey int) ([]ChampionshipTeam, error) {
	return get[ChampionshipTeam](ctx, c, "championship_teams", url.Values{"meeting_key": {strconv.Itoa(meetingKey)}})
}

// Drivers returns driver entries for a meeting; OpenF1 repeats each driver once per session.
func (c *Client) Drivers(ctx context.Context, meetingKey int) ([]Driver, error) {
	return get[Driver](ctx, c, "drivers", url.Values{"meeting_key": {strconv.Itoa(meetingKey)}})
}

// DriverEntries returns every entry OpenF1 has for one car number, across all meetings.
func (c *Client) DriverEntries(ctx context.Context, driverNumber int) ([]Driver, error) {
	return get[Driver](ctx, c, "drivers", url.Values{"driver_number": {strconv.Itoa(driverNumber)}})
}

// PitStops returns the pit lane visits of one session.
func (c *Client) PitStops(ctx context.Context, sessionKey int) ([]Pit, error) {
	return get[Pit](ctx, c, "pit", url.Values{"session_key": {strconv.Itoa(sessionKey)}})
}

// Weather returns the weather samples of one session.
func (c *Client) Weather(ctx context.Context, sessionKey int) ([]Weather, error) {
	return get[Weather](ctx, c, "weather", url.Values{"session_key": {strconv.Itoa(sessionKey)}})
}

// Laps returns every lap of one session.
func (c *Client) Laps(ctx context.Context, sessionKey int) ([]Lap, error) {
	return get[Lap](ctx, c, "laps", url.Values{"session_key": {strconv.Itoa(sessionKey)}})
}

// get fetches resource?query and decodes the JSON array into []T.
// OpenF1 answers 404 when a filter matches nothing, so 404 means an empty list, not an error.
func get[T any](ctx context.Context, c *Client, resource string, query url.Values) ([]T, error) {
	u := c.baseURL + "/" + resource + "?" + query.Encode()
	body, err := c.fetch(ctx, u)
	if err != nil {
		return nil, err
	}
	if body == nil {
		c.store(u, nil)
		return nil, nil
	}
	var items []T
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, fmt.Errorf("openf1 %s: decode: %w", resource, err)
	}
	c.store(u, body)
	return items, nil
}

// errNotFound marks a 404 so fetch can cache it as an empty result.
var errNotFound = errors.New("not found")

// fetch returns the body for u from cache or the network; a nil body with nil error means 404.
// It does not cache: get stores a body only once it decodes, so a garbage 200 is never cached.
func (c *Client) fetch(ctx context.Context, u string) ([]byte, error) {
	// serve from cache while fresh
	c.mu.Lock()
	if e, ok := c.cache[u]; ok && time.Now().Before(e.expires) {
		c.mu.Unlock()
		return e.body, nil
	}
	c.mu.Unlock()

	// request, retrying when OpenF1 rate limits us
	body, err := c.request(ctx, u)
	for attempt := 1; attempt <= c.retries && errors.Is(err, errRateLimited); attempt++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(c.backoff * time.Duration(attempt)):
		}
		body, err = c.request(ctx, u)
	}
	if errors.Is(err, errNotFound) {
		body, err = nil, nil
	}
	return body, err
}

// store caches a decoded-OK body (nil for an empty 404 result) for the TTL.
func (c *Client) store(u string, body []byte) {
	c.mu.Lock()
	c.cache[u] = cacheEntry{body: body, expires: time.Now().Add(c.ttl)}
	c.mu.Unlock()
}

// errRateLimited marks a 429 so fetch can retry.
var errRateLimited = errors.New("rate limited")

// request performs one GET and maps the status code to a body or an error.
func (c *Client) request(ctx context.Context, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("openf1: %w", err)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusNotFound:
		return nil, errNotFound
	case resp.StatusCode == http.StatusTooManyRequests:
		return nil, fmt.Errorf("openf1: %w", errRateLimited)
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("openf1: %s returned %s", req.URL.Path, resp.Status)
	}
	return readAll(resp)
}
