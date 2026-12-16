// Package tui is PitTerm's Bubble Tea interface.
package tui

import (
	"context"

	"github.com/jntm7/pitterm/f1"
)

// Source is the F1 data the TUI reads. *f1.Service implements it; tests use a fake.
type Source interface {
	Races(ctx context.Context, season int) ([]f1.Race, error)
	Sessions(ctx context.Context, race f1.Race) ([]f1.Session, error)
	Results(ctx context.Context, session f1.Session) ([]f1.Result, error)
	DriverStandings(ctx context.Context, race f1.Race) ([]f1.DriverStanding, error)
	ConstructorStandings(ctx context.Context, race f1.Race) ([]f1.ConstructorStanding, error)
	Weather(ctx context.Context, session f1.Session) ([]f1.WeatherSample, error)
	PitStops(ctx context.Context, session f1.Session) ([]f1.PitStop, error)
	Drivers(ctx context.Context, race f1.Race) ([]f1.Driver, error)
	SeasonDrivers(ctx context.Context, season int) ([]f1.Driver, error)
}

// compile-time check that the real service satisfies Source
var _ Source = (*f1.Service)(nil)
