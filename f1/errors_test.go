package f1_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jntm7/pitterm/f1"
)

// Keys of the upstream calls the Service methods depend on.
var (
	raceSessionsKey = of1("sessions", "year", "2024", "session_name", "Race")
	meetingsKey     = of1("meetings", "year", "2024")
	weekendKey      = of1("sessions", "meeting_key", "1229")
	raceResultKey   = of1("session_result", "session_key", "9472")
	champDriversKey = of1("championship_drivers", "meeting_key", "1229")
	champTeamsKey   = of1("championship_teams", "meeting_key", "1229")
	rosterKey       = of1("drivers", "meeting_key", "1229")
	pitKey          = of1("pit", "session_key", "9472")
	weatherKey      = of1("weather", "session_key", "9472")
	lapsKey         = of1("laps", "session_key", "9472")
)

// An upstream OpenF1 failure (HTTP 500) must reach the caller as an error from every Service method,
// never as an empty list that looks like "no data". The Go rewrite returns errors instead of swallowing them.
func TestUpstreamFailureSurfacesAsError(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name   string
		broken string // route that answers 500
		call   func(s *f1.Service) error
	}{
		{"Races: sessions down", raceSessionsKey, func(s *f1.Service) error { _, err := s.Races(ctx, 2024); return err }},
		{"Races: meetings down", meetingsKey, func(s *f1.Service) error { _, err := s.Races(ctx, 2024); return err }},
		{"Sessions: weekend down", weekendKey, func(s *f1.Service) error { _, err := s.Sessions(ctx, bahrainRace); return err }},
		{"Results: results down", raceResultKey, func(s *f1.Service) error { _, err := s.Results(ctx, bahrainRaceSes); return err }},
		{"Results: roster down", rosterKey, func(s *f1.Service) error { _, err := s.Results(ctx, bahrainRaceSes); return err }},
		{"DriverStandings: calendar down", raceSessionsKey, func(s *f1.Service) error { _, err := s.DriverStandings(ctx, bahrainRace); return err }},
		{"DriverStandings: standings down", champDriversKey, func(s *f1.Service) error { _, err := s.DriverStandings(ctx, bahrainRace); return err }},
		{"DriverStandings: roster down", rosterKey, func(s *f1.Service) error { _, err := s.DriverStandings(ctx, bahrainRace); return err }},
		{"ConstructorStandings: calendar down", meetingsKey, func(s *f1.Service) error { _, err := s.ConstructorStandings(ctx, bahrainRace); return err }},
		{"ConstructorStandings: standings down", champTeamsKey, func(s *f1.Service) error { _, err := s.ConstructorStandings(ctx, bahrainRace); return err }},
		{"Weather: weather down", weatherKey, func(s *f1.Service) error { _, err := s.Weather(ctx, bahrainRaceSes); return err }},
		{"PitStops: pit down", pitKey, func(s *f1.Service) error { _, err := s.PitStops(ctx, bahrainRaceSes); return err }},
		{"PitStops: roster down", rosterKey, func(s *f1.Service) error { _, err := s.PitStops(ctx, bahrainRaceSes); return err }},
		{"Laps: laps down", lapsKey, func(s *f1.Service) error { _, err := s.Laps(ctx, bahrainRaceSes); return err }},
		{"Laps: roster down", rosterKey, func(s *f1.Service) error { _, err := s.Laps(ctx, bahrainRaceSes); return err }},
		{"Drivers: roster down", rosterKey, func(s *f1.Service) error { _, err := s.Drivers(ctx, bahrainRace); return err }},
		{"SeasonDrivers: calendar down", raceSessionsKey, func(s *f1.Service) error { _, err := s.SeasonDrivers(ctx, 2024); return err }},
		{"SeasonDrivers: latest roster down", of1("drivers", "meeting_key", "1252"), func(s *f1.Service) error { _, err := s.SeasonDrivers(ctx, 2024); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			routes := bahrainRoutes()
			routes[tt.broken] = failing()
			api := newFakeAPI(t, routes)

			err := tt.call(api.service())

			if err == nil {
				t.Fatalf("want an error when %s answers 500, got nil", tt.broken)
			}
			if !strings.Contains(err.Error(), "500") {
				t.Errorf("error %q should carry the HTTP status", err)
			}
		})
	}
}

// A failure partway through the fallback walk is reported, not hidden behind an older race's data.
func TestStandingsFallbackFailureIsAnError(t *testing.T) {
	routes := bahrainRoutes()
	routes[of1("championship_drivers", "meeting_key", "1231")] = failing()
	routes[of1("championship_teams", "meeting_key", "1231")] = failing()
	api := newFakeAPI(t, routes)
	australia := f1.Race{Season: 2024, Round: 3, Name: "Australian Grand Prix", MeetingKey: 1231}

	_, errDrivers := api.service().DriverStandings(context.Background(), australia)
	_, errTeams := api.service().ConstructorStandings(context.Background(), australia)

	if errDrivers == nil || errTeams == nil {
		t.Errorf("errors = %v, %v; want both set when an intermediate weekend fails", errDrivers, errTeams)
	}
}

// A cancelled context stops every call and the context error stays recognizable to the caller.
func TestCancelledContextSurfacesAsError(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context, s *f1.Service) error
	}{
		{"Races", func(ctx context.Context, s *f1.Service) error { _, err := s.Races(ctx, 2024); return err }},
		{"Sessions", func(ctx context.Context, s *f1.Service) error { _, err := s.Sessions(ctx, bahrainRace); return err }},
		{"Results", func(ctx context.Context, s *f1.Service) error { _, err := s.Results(ctx, bahrainRaceSes); return err }},
		{"DriverStandings", func(ctx context.Context, s *f1.Service) error {
			_, err := s.DriverStandings(ctx, bahrainRace)
			return err
		}},
		{"ConstructorStandings", func(ctx context.Context, s *f1.Service) error {
			_, err := s.ConstructorStandings(ctx, bahrainRace)
			return err
		}},
		{"Weather", func(ctx context.Context, s *f1.Service) error { _, err := s.Weather(ctx, bahrainRaceSes); return err }},
		{"PitStops", func(ctx context.Context, s *f1.Service) error { _, err := s.PitStops(ctx, bahrainRaceSes); return err }},
		{"Laps", func(ctx context.Context, s *f1.Service) error { _, err := s.Laps(ctx, bahrainRaceSes); return err }},
		{"Drivers", func(ctx context.Context, s *f1.Service) error { _, err := s.Drivers(ctx, bahrainRace); return err }},
		{"SeasonDrivers", func(ctx context.Context, s *f1.Service) error { _, err := s.SeasonDrivers(ctx, 2024); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newFakeAPI(t, bahrainRoutes())
			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			err := tt.call(ctx, api.service())

			if !errors.Is(err, context.Canceled) {
				t.Errorf("err = %v, want it to wrap context.Canceled", err)
			}
		})
	}
}
