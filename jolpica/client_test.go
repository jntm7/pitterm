package jolpica_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jntm7/pitterm/jolpica"
)

// newClient builds a Client against a fixture server.
func newClient(fs *fixtureServer) *jolpica.Client {
	return jolpica.New(fs.URL, 5*time.Second)
}

// --- decoding ---

// The recorded 2024 response decodes into 25 profiles with every field the TUI reads.
func TestDriversBySeasonDecodesRecordedResponse(t *testing.T) {
	fs := newFixtureServer(t, map[string][]reply{seasonKey(2024): {ok("jolpica.json")}})

	drivers, err := newClient(fs).DriversBySeason(context.Background(), 2024)
	if err != nil {
		t.Fatal(err)
	}
	if len(drivers) != 25 {
		t.Fatalf("got %d drivers, want 25", len(drivers))
	}

	// look up a few drivers by code and compare every decoded field
	byCode := map[string]jolpica.Driver{}
	for _, d := range drivers {
		byCode[d.Code] = d
	}
	tests := []struct {
		code string
		want jolpica.Driver
	}{
		{"VER", jolpica.Driver{DriverID: "max_verstappen", PermanentNumber: "3", Code: "VER", GivenName: "Max", FamilyName: "Verstappen", DateOfBirth: "1997-09-30", Nationality: "Dutch"}},
		{"HUL", jolpica.Driver{DriverID: "hulkenberg", PermanentNumber: "27", Code: "HUL", GivenName: "Nico", FamilyName: "Hülkenberg", DateOfBirth: "1987-08-19", Nationality: "German"}},
		{"ANT", jolpica.Driver{DriverID: "antonelli", PermanentNumber: "12", Code: "ANT", GivenName: "Andrea Kimi", FamilyName: "Antonelli", DateOfBirth: "2006-08-25", Nationality: "Italian"}},
	}
	for _, tt := range tests {
		if got := byCode[tt.code]; got != tt.want {
			t.Errorf("%s decoded as %+v, want %+v", tt.code, got, tt.want)
		}
	}
}

// The request asks for the whole season in one page: path /ergast/f1/{season}/drivers/ with limit=100.
// The fixture route key pins both, so a wrong path or query would 404 and fail the call.
func TestDriversBySeasonRequestsOnePageForTheSeason(t *testing.T) {
	fs := newFixtureServer(t, map[string][]reply{seasonKey(2023): {ok("jolpica.json")}})

	if _, err := newClient(fs).DriversBySeason(context.Background(), 2023); err != nil {
		t.Fatal(err)
	}
	if got := fs.hitCount(seasonKey(2023)); got != 1 {
		t.Errorf("route %s hit %d times, want 1", seasonKey(2023), got)
	}
}

// A trailing slash on the base URL must not produce a double slash in the path.
func TestBaseURLTrailingSlashIsTrimmed(t *testing.T) {
	fs := newFixtureServer(t, map[string][]reply{seasonKey(2024): {ok("jolpica.json")}})

	drivers, err := jolpica.New(fs.URL+"/", 5*time.Second).DriversBySeason(context.Background(), 2024)

	if err != nil || len(drivers) != 25 {
		t.Errorf("len=%d err=%v, want 25 drivers", len(drivers), err)
	}
}

// A season with no drivers decodes to an empty list, not an error.
func TestEmptySeasonIsEmptyResult(t *testing.T) {
	fs := newFixtureServer(t, map[string][]reply{
		seasonKey(2030): {okBody(`{"MRData":{"DriverTable":{"season":"2030","Drivers":[]}}}`)},
	})

	drivers, err := newClient(fs).DriversBySeason(context.Background(), 2030)

	if err != nil || len(drivers) != 0 {
		t.Errorf("len=%d err=%v, want empty and no error", len(drivers), err)
	}
}

// --- caching ---

// The second call for a season comes from memory, with the same data.
func TestSeasonIsCachedAfterFirstFetch(t *testing.T) {
	fs := newFixtureServer(t, map[string][]reply{seasonKey(2024): {ok("jolpica.json")}})
	c := newClient(fs)

	first, err1 := c.DriversBySeason(context.Background(), 2024)
	second, err2 := c.DriversBySeason(context.Background(), 2024)

	if err1 != nil || err2 != nil {
		t.Fatalf("errors: %v, %v", err1, err2)
	}
	if len(first) != 25 || len(second) != 25 {
		t.Errorf("lengths %d and %d, want 25 both", len(first), len(second))
	}
	if got := fs.hitCount(seasonKey(2024)); got != 1 {
		t.Errorf("server hit %d times, want 1", got)
	}
}

// Each season has its own cache slot: asking for 2025 after 2024 hits the server again, then both stay cached.
func TestCacheIsPerSeason(t *testing.T) {
	fs := newFixtureServer(t, map[string][]reply{
		seasonKey(2024): {okBody(`{"MRData":{"DriverTable":{"Drivers":[{"driverId":"a","code":"AAA"}]}}}`)},
		seasonKey(2025): {okBody(`{"MRData":{"DriverTable":{"Drivers":[{"driverId":"b","code":"BBB"},{"driverId":"c","code":"CCC"}]}}}`)},
	})
	c := newClient(fs)
	ctx := context.Background()

	d24, _ := c.DriversBySeason(ctx, 2024)
	d25, _ := c.DriversBySeason(ctx, 2025)
	// repeat both: still cached
	c.DriversBySeason(ctx, 2024)
	c.DriversBySeason(ctx, 2025)

	if len(d24) != 1 || d24[0].Code != "AAA" {
		t.Errorf("2024 = %+v, want just AAA", d24)
	}
	if len(d25) != 2 || d25[0].Code != "BBB" {
		t.Errorf("2025 = %+v, want BBB and CCC", d25)
	}
	if fs.hitCount(seasonKey(2024)) != 1 || fs.hitCount(seasonKey(2025)) != 1 {
		t.Errorf("hits 2024=%d 2025=%d, want 1 each", fs.hitCount(seasonKey(2024)), fs.hitCount(seasonKey(2025)))
	}
}

// Parallel callers must not race on the cache (run with -race).
func TestConcurrentCallsAreSafe(t *testing.T) {
	fs := newFixtureServer(t, map[string][]reply{seasonKey(2024): {ok("jolpica.json")}})
	c := newClient(fs)

	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := c.DriversBySeason(context.Background(), 2024)
			if err != nil || len(got) != 25 {
				t.Errorf("len=%d err=%v, want 25 drivers", len(got), err)
			}
		}()
	}
	wg.Wait()
}

// --- errors ---

// Any non-200 status is an error, and the failure is not cached, so a retry can succeed.
func TestNon200IsAnErrorAndNotCached(t *testing.T) {
	tests := []struct {
		name string
		code int
	}{
		{"server error", 500},
		{"rate limited", 429},
		{"not found", 404},
		{"unavailable", 503},
		{"no content", 204},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := newFixtureServer(t, map[string][]reply{seasonKey(2024): {status(tt.code), ok("jolpica.json")}})
			c := newClient(fs)

			if _, err := c.DriversBySeason(context.Background(), 2024); err == nil {
				t.Fatalf("HTTP %d: want an error", tt.code)
			}
			got, err := c.DriversBySeason(context.Background(), 2024)
			if err != nil || len(got) != 25 {
				t.Errorf("retry: len=%d err=%v, want recovery with 25 drivers", len(got), err)
			}
			if hits := fs.hitCount(seasonKey(2024)); hits != 2 {
				t.Errorf("server hit %d times, want 2 (the failure was not cached)", hits)
			}
		})
	}
}

// A body that is not JSON is an error and is not cached.
func TestMalformedJSONIsAnErrorAndNotCached(t *testing.T) {
	fs := newFixtureServer(t, map[string][]reply{seasonKey(2024): {okBody(`<html>oops</html>`), ok("jolpica.json")}})
	c := newClient(fs)

	if _, err := c.DriversBySeason(context.Background(), 2024); err == nil {
		t.Fatal("want a decode error")
	}
	got, err := c.DriversBySeason(context.Background(), 2024)

	if err != nil || len(got) != 25 {
		t.Errorf("retry: len=%d err=%v, want recovery with 25 drivers", len(got), err)
	}
}

// --- cancellation and timeouts ---

// A context that is already cancelled fails without touching the network.
func TestCancelledContextDoesNotRequest(t *testing.T) {
	fs := newFixtureServer(t, map[string][]reply{seasonKey(2024): {ok("jolpica.json")}})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := newClient(fs).DriversBySeason(ctx, 2024)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
	if fs.totalHits() != 0 {
		t.Errorf("server saw %d requests, want 0", fs.totalHits())
	}
}

// Cancelling while the server is slow aborts the call promptly.
func TestCancelDuringRequestAborts(t *testing.T) {
	fs := newFixtureServer(t, map[string][]reply{seasonKey(2024): {{block: true}}})
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := newClient(fs).DriversBySeason(ctx, 2024)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("took %v, want a prompt return", elapsed)
	}
}

// The client's own timeout turns a hung server into an error, and the failure is not cached.
func TestClientTimeoutIsAnError(t *testing.T) {
	fs := newFixtureServer(t, map[string][]reply{seasonKey(2024): {{block: true}, ok("jolpica.json")}})
	c := jolpica.New(fs.URL, 80*time.Millisecond)

	if _, err := c.DriversBySeason(context.Background(), 2024); err == nil {
		t.Fatal("want a timeout error")
	}
	got, err := c.DriversBySeason(context.Background(), 2024)
	if err != nil || len(got) != 25 {
		t.Errorf("second call: len=%d err=%v, want recovery", len(got), err)
	}
}
