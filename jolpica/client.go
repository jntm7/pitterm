// Package jolpica fetches driver profiles from the Jolpica F1 API (the Ergast successor).
package jolpica

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Driver is one driver profile from /ergast/f1/{season}/drivers.
type Driver struct {
	DriverID        string `json:"driverId"`
	PermanentNumber string `json:"permanentNumber"`
	Code            string `json:"code"`
	GivenName       string `json:"givenName"`
	FamilyName      string `json:"familyName"`
	DateOfBirth     string `json:"dateOfBirth"`
	Nationality     string `json:"nationality"`
}

// Client fetches driver profiles and caches them per season for the life of the process.
type Client struct {
	baseURL string
	http    *http.Client

	mu    sync.Mutex
	cache map[int][]Driver
}

// New returns a Client for baseURL (e.g. "https://api.jolpi.ca") with the given request timeout.
func New(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: timeout},
		cache:   map[int][]Driver{},
	}
}

// DriversBySeason returns every driver who entered the given season.
func (c *Client) DriversBySeason(ctx context.Context, season int) ([]Driver, error) {
	// serve from cache; past seasons never change and the current one changes rarely
	c.mu.Lock()
	if d, ok := c.cache[season]; ok {
		c.mu.Unlock()
		return d, nil
	}
	c.mu.Unlock()

	// request the full season roster in one page
	u := fmt.Sprintf("%s/ergast/f1/%d/drivers/?limit=100", c.baseURL, season)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("jolpica: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("jolpica: %s returned %s", req.URL.Path, resp.Status)
	}

	// decode the nested MRData envelope
	var body struct {
		MRData struct {
			DriverTable struct {
				Drivers []Driver `json:"Drivers"`
			} `json:"DriverTable"`
		} `json:"MRData"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&body); err != nil {
		return nil, fmt.Errorf("jolpica: decode: %w", err)
	}
	drivers := body.MRData.DriverTable.Drivers

	c.mu.Lock()
	c.cache[season] = drivers
	c.mu.Unlock()
	return drivers, nil
}
