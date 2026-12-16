package openf1_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jntm7/pitterm/openf1"
)

// newClient builds a Client against a fixture server with a long TTL, so tests only expire the cache on purpose.
func newClient(fs *fixtureServer) *openf1.Client {
	return openf1.New(fs.baseURL(), 5*time.Second, time.Minute)
}

// rawEquals compares a raw JSON value to its expected compact text.
func rawEquals(raw []byte, want string) bool {
	return string(bytes.TrimSpace(raw)) == want
}

// --- decoding and query encoding of every endpoint ---

// Each case calls one endpoint against a recorded real response. The route key pins the exact
// path and query the client must send: a wrong one makes the server answer 404 and the case fails.
func TestEndpointsDecodeRecordedResponses(t *testing.T) {
	tests := []struct {
		name    string
		routeK  string
		fixture string
		run     func(t *testing.T, c *openf1.Client)
	}{
		{
			name:    "sessions by year and name",
			routeK:  key("sessions", "year", "2024", "session_name", "Race"),
			fixture: "races.json",
			run: func(t *testing.T, c *openf1.Client) {
				got, err := c.Sessions(context.Background(), 2024, "Race")
				if err != nil || len(got) != 24 {
					t.Fatalf("Sessions: len=%d err=%v, want 24 sessions", len(got), err)
				}
				first := got[0]
				if first.SessionKey != 9472 || first.MeetingKey != 1229 || first.SessionName != "Race" ||
					first.Location != "Sakhir" || first.CountryName != "Bahrain" || first.Year != 2024 ||
					first.DateStart != "2024-03-02T15:00:00+00:00" || first.IsCancelled {
					t.Errorf("first session decoded wrong: %+v", first)
				}
			},
		},
		{
			name:    "sessions by meeting",
			routeK:  key("sessions", "meeting_key", "1229"),
			fixture: "sessions_1229.json",
			run: func(t *testing.T, c *openf1.Client) {
				got, err := c.SessionsByMeeting(context.Background(), 1229)
				if err != nil || len(got) != 5 {
					t.Fatalf("SessionsByMeeting: len=%d err=%v, want 5", len(got), err)
				}
				if got[3].SessionName != "Qualifying" || got[3].SessionType != "Qualifying" || got[3].SessionKey != 9468 {
					t.Errorf("qualifying decoded wrong: %+v", got[3])
				}
			},
		},
		{
			name:    "meetings",
			routeK:  key("meetings", "year", "2024"),
			fixture: "meetings.json",
			run: func(t *testing.T, c *openf1.Client) {
				got, err := c.Meetings(context.Background(), 2024)
				if err != nil || len(got) != 25 {
					t.Fatalf("Meetings: len=%d err=%v, want 25", len(got), err)
				}
				if got[0].MeetingName != "Pre-Season Testing" || got[1].MeetingName != "Bahrain Grand Prix" || got[1].MeetingKey != 1229 {
					t.Errorf("meetings decoded wrong: %+v / %+v", got[0], got[1])
				}
			},
		},
		{
			name:    "session result of a race",
			routeK:  key("session_result", "session_key", "9472"),
			fixture: "session_result.json",
			run: func(t *testing.T, c *openf1.Client) {
				got, err := c.SessionResults(context.Background(), 9472)
				if err != nil || len(got) != 20 {
					t.Fatalf("SessionResults: len=%d err=%v, want 20", len(got), err)
				}
				winner := got[0]
				if winner.Position == nil || *winner.Position != 1 || winner.DriverNumber != 1 ||
					winner.NumberOfLaps != 57 || winner.Points != 26 {
					t.Errorf("winner decoded wrong: %+v", winner)
				}
				// race gaps are numbers or "+N LAP" strings; both are kept raw for the caller to format
				if !rawEquals(winner.Duration, "5504.742") || !rawEquals(winner.GapToLeader, "0") {
					t.Errorf("winner raw duration/gap = %s / %s", winner.Duration, winner.GapToLeader)
				}
				if !rawEquals(got[10].GapToLeader, `"+1 LAP"`) {
					t.Errorf("P11 gap = %s, want \"+1 LAP\"", got[10].GapToLeader)
				}
			},
		},
		{
			name:    "session result of qualifying",
			routeK:  key("session_result", "session_key", "9468"),
			fixture: "session_result_quali.json",
			run: func(t *testing.T, c *openf1.Client) {
				got, err := c.SessionResults(context.Background(), 9468)
				if err != nil || len(got) != 20 {
					t.Fatalf("SessionResults: len=%d err=%v, want 20", len(got), err)
				}
				// qualifying durations and gaps are 3-element arrays with nulls for segments not reached
				if !rawEquals(got[0].Duration, "[90.031,89.374,89.179]") {
					t.Errorf("pole duration = %s", got[0].Duration)
				}
				if !rawEquals(got[15].GapToLeader, "[0.847,null,null]") {
					t.Errorf("P16 gap = %s", got[15].GapToLeader)
				}
			},
		},
		{
			name:    "championship drivers",
			routeK:  key("championship_drivers", "meeting_key", "1229"),
			fixture: "champ_drivers.json",
			run: func(t *testing.T, c *openf1.Client) {
				got, err := c.ChampionshipDrivers(context.Background(), 1229)
				if err != nil || len(got) != 20 {
					t.Fatalf("ChampionshipDrivers: len=%d err=%v, want 20", len(got), err)
				}
				if got[0].DriverNumber != 1 || got[0].PointsCurrent != 26 || got[0].PositionCurrent == nil || *got[0].PositionCurrent != 1 || got[0].SessionKey != 9472 {
					t.Errorf("leader decoded wrong: %+v", got[0])
				}
			},
		},
		{
			name:    "championship teams",
			routeK:  key("championship_teams", "meeting_key", "1229"),
			fixture: "champ_teams.json",
			run: func(t *testing.T, c *openf1.Client) {
				got, err := c.ChampionshipTeams(context.Background(), 1229)
				if err != nil || len(got) != 10 {
					t.Fatalf("ChampionshipTeams: len=%d err=%v, want 10", len(got), err)
				}
				if got[0].TeamName != "Red Bull Racing" || got[0].PointsCurrent != 44 {
					t.Errorf("leader decoded wrong: %+v", got[0])
				}
			},
		},
		{
			name:    "drivers",
			routeK:  key("drivers", "meeting_key", "1229"),
			fixture: "drivers.json",
			run: func(t *testing.T, c *openf1.Client) {
				got, err := c.Drivers(context.Background(), 1229)
				if err != nil || len(got) != 100 {
					t.Fatalf("Drivers: len=%d err=%v, want 100 (20 drivers x 5 sessions)", len(got), err)
				}
				d := got[0]
				if d.DriverNumber != 1 || d.FullName != "Max VERSTAPPEN" || d.NameAcronym != "VER" ||
					d.TeamName != "Red Bull Racing" || d.TeamColour != "3671c6" || d.LastName != "Verstappen" {
					t.Errorf("first driver decoded wrong: %+v", d)
				}
			},
		},
		{
			name:    "pit stops",
			routeK:  key("pit", "session_key", "9472"),
			fixture: "pit.json",
			run: func(t *testing.T, c *openf1.Client) {
				got, err := c.PitStops(context.Background(), 9472)
				if err != nil || len(got) != 43 {
					t.Fatalf("PitStops: len=%d err=%v, want 43", len(got), err)
				}
				if got[0].DriverNumber != 27 || got[0].LapNumber != 1 || got[0].PitDuration == nil || *got[0].PitDuration != 36.6 {
					t.Errorf("first stop decoded wrong: %+v", got[0])
				}
			},
		},
		{
			name:    "weather",
			routeK:  key("weather", "session_key", "9472"),
			fixture: "weather.json",
			run: func(t *testing.T, c *openf1.Client) {
				got, err := c.Weather(context.Background(), 9472)
				if err != nil || len(got) != 157 {
					t.Fatalf("Weather: len=%d err=%v, want 157", len(got), err)
				}
				w := got[0]
				if w.AirTemperature == nil || *w.AirTemperature != 18.9 || w.TrackTemperature == nil || *w.TrackTemperature != 26.5 ||
					w.Rainfall == nil || *w.Rainfall != 0 {
					t.Errorf("first sample decoded wrong: %+v", w)
				}
			},
		},
		{
			name:    "laps",
			routeK:  key("laps", "session_key", "9472"),
			fixture: "laps.json",
			run: func(t *testing.T, c *openf1.Client) {
				got, err := c.Laps(context.Background(), 9472)
				if err != nil || len(got) != 169 {
					t.Fatalf("Laps: len=%d err=%v, want 169 (drivers 1, 16 and 2)", len(got), err)
				}
				if got[0].DriverNumber != 1 || got[0].LapNumber != 1 || got[0].LapDuration == nil || *got[0].LapDuration != 97.759 {
					t.Errorf("first lap decoded wrong: %+v", got[0])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := newFixtureServer(t, map[string][]reply{tt.routeK: {ok(tt.fixture)}})
			tt.run(t, newClient(fs))
			if fs.hitCount(tt.routeK) != 1 {
				t.Errorf("route %s hit %d times, want 1", tt.routeK, fs.hitCount(tt.routeK))
			}
		})
	}
}

// null JSON values must decode to nil pointers, not zero values, so callers can tell "unknown" from "0".
func TestNullFieldsDecodeToNil(t *testing.T) {
	fs := newFixtureServer(t, map[string][]reply{
		key("pit", "session_key", "1"):                  {okBody(`[{"driver_number":4,"lap_number":9,"pit_duration":null,"date":"2024-03-02T15:00:00+00:00"}]`)},
		key("session_result", "session_key", "1"):       {okBody(`[{"position":null,"driver_number":4,"dnf":true,"duration":null,"gap_to_leader":null}]`)},
		key("championship_drivers", "meeting_key", "1"): {okBody(`[{"driver_number":4,"position_current":null,"points_current":0}]`)},
		key("laps", "session_key", "1"):                 {okBody(`[{"driver_number":4,"lap_number":1,"lap_duration":null,"is_pit_out_lap":true}]`)},
	})
	c := newClient(fs)
	ctx := context.Background()

	pits, err := c.PitStops(ctx, 1)
	if err != nil || len(pits) != 1 || pits[0].PitDuration != nil {
		t.Errorf("pit: %+v err=%v, want nil PitDuration", pits, err)
	}
	results, err := c.SessionResults(ctx, 1)
	if err != nil || len(results) != 1 || results[0].Position != nil || !results[0].DNF {
		t.Errorf("session result: %+v err=%v, want nil Position and DNF", results, err)
	}
	champ, err := c.ChampionshipDrivers(ctx, 1)
	if err != nil || len(champ) != 1 || champ[0].PositionCurrent != nil {
		t.Errorf("championship: %+v err=%v, want nil PositionCurrent", champ, err)
	}
	laps, err := c.Laps(ctx, 1)
	if err != nil || len(laps) != 1 || laps[0].LapDuration != nil || !laps[0].IsPitOutLap {
		t.Errorf("laps: %+v err=%v, want nil LapDuration and pit out", laps, err)
	}
}

// --- query encoding ---

func TestQueryEncoding(t *testing.T) {
	tests := []struct {
		name      string
		baseSlash bool
		call      func(c *openf1.Client) error
		wantPath  string
		wantQuery map[string]string
	}{
		{
			name:      "year only when no session name",
			call:      func(c *openf1.Client) error { _, err := c.Sessions(context.Background(), 2024, ""); return err },
			wantPath:  "/v1/sessions",
			wantQuery: map[string]string{"year": "2024"},
		},
		{
			name: "session name with a space survives",
			call: func(c *openf1.Client) error {
				_, err := c.Sessions(context.Background(), 2024, "Sprint Qualifying")
				return err
			},
			wantPath:  "/v1/sessions",
			wantQuery: map[string]string{"year": "2024", "session_name": "Sprint Qualifying"},
		},
		{
			name: "reserved characters cannot inject extra parameters",
			call: func(c *openf1.Client) error {
				_, err := c.Sessions(context.Background(), 2024, "A&year=1999#x?y=z")
				return err
			},
			wantPath:  "/v1/sessions",
			wantQuery: map[string]string{"year": "2024", "session_name": "A&year=1999#x?y=z"},
		},
		{
			name:      "trailing slash on the base URL is not doubled",
			baseSlash: true,
			call:      func(c *openf1.Client) error { _, err := c.Meetings(context.Background(), 2023); return err },
			wantPath:  "/v1/meetings",
			wantQuery: map[string]string{"year": "2023"},
		},
		{
			name:      "meeting key",
			call:      func(c *openf1.Client) error { _, err := c.Drivers(context.Background(), 1229); return err },
			wantPath:  "/v1/drivers",
			wantQuery: map[string]string{"meeting_key": "1229"},
		},
		{
			name:      "session key",
			call:      func(c *openf1.Client) error { _, err := c.Laps(context.Background(), 9472); return err },
			wantPath:  "/v1/laps",
			wantQuery: map[string]string{"session_key": "9472"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := newFixtureServer(t, nil)
			base := fs.baseURL()
			if tt.baseSlash {
				base += "/"
			}
			if err := tt.call(openf1.New(base, 5*time.Second, time.Minute)); err != nil {
				t.Fatalf("call failed: %v", err)
			}

			reqs := fs.requests()
			if len(reqs) != 1 {
				t.Fatalf("server saw %d requests, want 1", len(reqs))
			}
			got := reqs[0]
			if got.Path != tt.wantPath {
				t.Errorf("path = %q, want %q", got.Path, tt.wantPath)
			}
			if len(got.Query) != len(tt.wantQuery) {
				t.Errorf("query = %v, want exactly %v", got.Query, tt.wantQuery)
			}
			for k, v := range tt.wantQuery {
				if got.Query.Get(k) != v {
					t.Errorf("query[%s] = %q, want %q", k, got.Query.Get(k), v)
				}
			}
			if got.Accept != "application/json" {
				t.Errorf("Accept = %q, want application/json", got.Accept)
			}
		})
	}
}

// --- caching ---

// Two identical calls inside the TTL make one request; the second answer comes from memory.
func TestCacheHitWithinTTLMakesNoSecondRequest(t *testing.T) {
	k := key("meetings", "year", "2024")
	fs := newFixtureServer(t, map[string][]reply{k: {ok("meetings.json")}})
	c := newClient(fs)

	first, err1 := c.Meetings(context.Background(), 2024)
	second, err2 := c.Meetings(context.Background(), 2024)

	if err1 != nil || err2 != nil {
		t.Fatalf("errors: %v, %v", err1, err2)
	}
	if len(first) != 25 || len(second) != 25 {
		t.Errorf("lengths %d and %d, want 25 both", len(first), len(second))
	}
	if got := fs.hitCount(k); got != 1 {
		t.Errorf("server hit %d times, want 1", got)
	}
}

// Port of the C# "different params call separately" case: each distinct query has its own cache slot.
func TestCacheKeepsDifferentQueriesApart(t *testing.T) {
	raceKey := key("sessions", "year", "2025", "session_name", "Race")
	allKey := key("sessions", "year", "2025")
	fs := newFixtureServer(t, map[string][]reply{
		raceKey: {okBody(`[{"session_key":1,"session_name":"Race"}]`)},
		allKey:  {okBody(`[{"session_key":1,"session_name":"Race"},{"session_key":2,"session_name":"Qualifying"}]`)},
	})
	c := newClient(fs)
	ctx := context.Background()

	races, _ := c.Sessions(ctx, 2025, "Race")
	all, _ := c.Sessions(ctx, 2025, "")
	// repeat both: still served from cache
	c.Sessions(ctx, 2025, "Race")
	c.Sessions(ctx, 2025, "")

	if len(races) != 1 || len(all) != 2 {
		t.Errorf("got %d race sessions and %d total, want 1 and 2", len(races), len(all))
	}
	if fs.hitCount(raceKey) != 1 || fs.hitCount(allKey) != 1 {
		t.Errorf("hits race=%d all=%d, want 1 each", fs.hitCount(raceKey), fs.hitCount(allKey))
	}
}

// After the TTL passes, the next call goes back to the server and sees fresh data.
func TestCacheExpiryRefetches(t *testing.T) {
	k := key("meetings", "year", "2024")
	fs := newFixtureServer(t, map[string][]reply{k: {
		okBody(`[{"meeting_key":1}]`),
		okBody(`[{"meeting_key":1},{"meeting_key":2}]`),
	}})
	c := openf1.New(fs.baseURL(), 5*time.Second, 40*time.Millisecond)

	first, _ := c.Meetings(context.Background(), 2024)
	time.Sleep(120 * time.Millisecond)
	second, err := c.Meetings(context.Background(), 2024)

	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 1 || len(second) != 2 {
		t.Errorf("lengths %d then %d, want 1 then 2 (fresh data after expiry)", len(first), len(second))
	}
	if got := fs.hitCount(k); got != 2 {
		t.Errorf("server hit %d times, want 2", got)
	}
}

// OpenF1 answers 404 when a filter matches nothing; that is "no data", not a failure, and it is cached too.
func TestNotFoundIsEmptyAndCached(t *testing.T) {
	k := key("championship_drivers", "meeting_key", "5")
	fs := newFixtureServer(t, map[string][]reply{
		k: {{status: http.StatusNotFound, body: `{"detail":"No results found."}`}},
	})
	c := newClient(fs)

	first, err1 := c.ChampionshipDrivers(context.Background(), 5)
	second, err2 := c.ChampionshipDrivers(context.Background(), 5)

	if err1 != nil || err2 != nil {
		t.Fatalf("404 must not be an error, got %v and %v", err1, err2)
	}
	if len(first) != 0 || len(second) != 0 {
		t.Errorf("want empty results, got %d and %d rows", len(first), len(second))
	}
	if got := fs.hitCount(k); got != 1 {
		t.Errorf("server hit %d times, want 1 (the 404 is cached)", got)
	}
}

// A 200 with an empty array is also "no data", not an error.
func TestEmptyArrayIsEmptyResult(t *testing.T) {
	fs := newFixtureServer(t, map[string][]reply{key("pit", "session_key", "7"): {okBody(`[]`)}})

	got, err := newClient(fs).PitStops(context.Background(), 7)

	if err != nil || len(got) != 0 {
		t.Errorf("got %d rows, err=%v; want empty and no error", len(got), err)
	}
}

// A 500 is an error and must not be cached: the next call tries again and can succeed.
func TestServerErrorIsReturnedAndNotCached(t *testing.T) {
	k := key("meetings", "year", "2024")
	fs := newFixtureServer(t, map[string][]reply{k: {status(http.StatusInternalServerError), ok("meetings.json")}})
	c := newClient(fs)

	_, err := c.Meetings(context.Background(), 2024)
	if err == nil {
		t.Fatal("first call: want an error for HTTP 500")
	}
	if !strings.Contains(err.Error(), "500") {
		t.Errorf("error %q should mention the status", err)
	}

	got, err := c.Meetings(context.Background(), 2024)
	if err != nil || len(got) != 25 {
		t.Errorf("second call: len=%d err=%v, want recovery with 25 meetings", len(got), err)
	}
	if hits := fs.hitCount(k); hits != 2 {
		t.Errorf("server hit %d times, want 2 (the failure was not cached)", hits)
	}
}

// Other non-200 codes (403, 503) are errors too.
func TestOtherStatusCodesAreErrors(t *testing.T) {
	for _, code := range []int{http.StatusForbidden, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusNoContent} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			fs := newFixtureServer(t, map[string][]reply{key("meetings", "year", "2024"): {status(code)}})

			_, err := newClient(fs).Meetings(context.Background(), 2024)

			if err == nil {
				t.Errorf("HTTP %d: want an error", code)
			}
		})
	}
}

// A body that is not a JSON array is an error.
func TestMalformedJSONIsAnError(t *testing.T) {
	fs := newFixtureServer(t, map[string][]reply{key("meetings", "year", "2024"): {okBody(`<html>bad gateway</html>`)}})

	_, err := newClient(fs).Meetings(context.Background(), 2024)

	if err == nil {
		t.Fatal("want a decode error")
	}
}

// A garbage 200 (say, an HTML error page from a proxy) must not poison the cache:
// once the API recovers, the next call should see good data instead of replaying the garbage for a whole TTL.
func TestMalformedJSONIsNotCached(t *testing.T) {
	k := key("meetings", "year", "2024")
	fs := newFixtureServer(t, map[string][]reply{k: {okBody(`<html>bad gateway</html>`), ok("meetings.json")}})
	c := newClient(fs)

	if _, err := c.Meetings(context.Background(), 2024); err == nil {
		t.Fatal("first call: want a decode error")
	}
	got, err := c.Meetings(context.Background(), 2024)

	if err != nil || len(got) != 25 {
		t.Errorf("second call: len=%d err=%v, want recovery with 25 meetings", len(got), err)
	}
}

// Callers get their own slices: changing one result must not change what a later call returns.
func TestCachedResultsAreIndependentCopies(t *testing.T) {
	fs := newFixtureServer(t, map[string][]reply{key("meetings", "year", "2024"): {okBody(`[{"meeting_key":1,"meeting_name":"A"}]`)}})
	c := newClient(fs)

	first, _ := c.Meetings(context.Background(), 2024)
	first[0].MeetingName = "mutated"
	second, _ := c.Meetings(context.Background(), 2024)

	if second[0].MeetingName != "A" {
		t.Errorf("second call saw %q, want the original \"A\"", second[0].MeetingName)
	}
}

// Parallel callers must not race on the cache (run with -race).
func TestConcurrentCallsAreSafe(t *testing.T) {
	fs := newFixtureServer(t, map[string][]reply{key("meetings", "year", "2024"): {ok("meetings.json")}})
	c := newClient(fs)

	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := c.Meetings(context.Background(), 2024)
			if err != nil || len(got) != 25 {
				t.Errorf("len=%d err=%v, want 25 meetings", len(got), err)
			}
		}()
	}
	wg.Wait()
}

// --- rate limiting ---

// A 429 is retried after a short backoff and the retry's answer is used and cached.
// The client's backoff is 700ms per attempt, so this test takes about a second.
func TestRateLimitIsRetriedThenSucceeds(t *testing.T) {
	t.Parallel()
	k := key("meetings", "year", "2024")
	fs := newFixtureServer(t, map[string][]reply{k: {status(http.StatusTooManyRequests), ok("meetings.json")}})
	c := newClient(fs)

	got, err := c.Meetings(context.Background(), 2024)
	if err != nil || len(got) != 25 {
		t.Fatalf("len=%d err=%v, want success after one retry", len(got), err)
	}
	if hits := fs.hitCount(k); hits != 2 {
		t.Errorf("server hit %d times, want 2 (429 then 200)", hits)
	}

	// the successful retry is cached
	if _, err := c.Meetings(context.Background(), 2024); err != nil {
		t.Fatal(err)
	}
	if hits := fs.hitCount(k); hits != 2 {
		t.Errorf("after cached call server hit %d times, want still 2", hits)
	}
}

// If OpenF1 keeps answering 429, the client gives up with an error after a bounded number of tries.
func TestRateLimitGivesUpAfterRetries(t *testing.T) {
	t.Parallel()
	k := key("meetings", "year", "2024")
	fs := newFixtureServer(t, map[string][]reply{k: {status(http.StatusTooManyRequests)}})

	_, err := newClient(fs).Meetings(context.Background(), 2024)

	if err == nil {
		t.Fatal("want an error when every attempt is rate limited")
	}
	if hits := fs.hitCount(k); hits < 2 || hits > 5 {
		t.Errorf("server hit %d times, want a small bounded number of attempts", hits)
	}
}

// --- cancellation and timeouts ---

// A context that is already cancelled fails fast without touching the network.
func TestCancelledContextDoesNotRequest(t *testing.T) {
	fs := newFixtureServer(t, map[string][]reply{key("meetings", "year", "2024"): {ok("meetings.json")}})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := newClient(fs).Meetings(ctx, 2024)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
	if fs.totalHits() != 0 {
		t.Errorf("server saw %d requests, want 0", fs.totalHits())
	}
}

// Cancelling while the server is slow aborts the call promptly with the context error.
func TestCancelDuringRequestAborts(t *testing.T) {
	k := key("meetings", "year", "2024")
	fs := newFixtureServer(t, map[string][]reply{k: {{block: true}}})
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := newClient(fs).Meetings(ctx, 2024)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("took %v, want a prompt return", elapsed)
	}
}

// Cancelling while the client waits to retry a 429 returns immediately instead of finishing the backoff.
func TestCancelDuringRateLimitBackoffAborts(t *testing.T) {
	t.Parallel()
	k := key("meetings", "year", "2024")
	fs := newFixtureServer(t, map[string][]reply{k: {status(http.StatusTooManyRequests), ok("meetings.json")}})
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := newClient(fs).Meetings(ctx, 2024)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 600*time.Millisecond {
		t.Errorf("took %v, want return well before the 700ms backoff ends", elapsed)
	}
	if hits := fs.hitCount(k); hits != 1 {
		t.Errorf("server hit %d times, want 1 (no retry after cancel)", hits)
	}
}

// The client's own timeout turns a hung server into an error, and the failure is not cached.
func TestClientTimeoutIsAnError(t *testing.T) {
	k := key("meetings", "year", "2024")
	fs := newFixtureServer(t, map[string][]reply{k: {{block: true}, ok("meetings.json")}})
	c := openf1.New(fs.baseURL(), 80*time.Millisecond, time.Minute)

	if _, err := c.Meetings(context.Background(), 2024); err == nil {
		t.Fatal("want a timeout error")
	}
	got, err := c.Meetings(context.Background(), 2024)
	if err != nil || len(got) != 25 {
		t.Errorf("second call: len=%d err=%v, want recovery", len(got), err)
	}
}
