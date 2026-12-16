package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/jntm7/pitterm/f1"
)

// Each fetch below is a tea.Cmd: it runs off the UI loop and returns one message.
// The message carries the key it was requested for, so Update can drop answers the user has moved past.

type teamsMsg struct {
	season  int
	drivers []f1.Driver
	err     error
}

type racesMsg struct {
	season int
	races  []f1.Race
	err    error
}

type sessionsMsg struct {
	meeting  int
	sessions []f1.Session
	err      error
}

// contentMsg is a view's data, keyed by session and view. render is nil when the data came back empty.
type contentMsg struct {
	key    contentKey
	render func(width int) []string
	err    error
}

// fetchTeams loads the roster of a season.
func (m Model) fetchTeams(season int) tea.Cmd {
	ctx, src := m.ctx, m.src
	return func() tea.Msg {
		drivers, err := src.SeasonDrivers(ctx, season)
		return teamsMsg{season: season, drivers: drivers, err: err}
	}
}

// fetchRaces loads the races of a season.
func (m Model) fetchRaces(season int) tea.Cmd {
	ctx, src := m.ctx, m.src
	return func() tea.Msg {
		races, err := src.Races(ctx, season)
		return racesMsg{season: season, races: races, err: err}
	}
}

// fetchSessions loads the sessions of a race weekend.
func (m Model) fetchSessions(race f1.Race) tea.Cmd {
	ctx, src := m.ctx, m.src
	return func() tea.Msg {
		sessions, err := src.Sessions(ctx, race)
		return sessionsMsg{meeting: race.MeetingKey, sessions: sessions, err: err}
	}
}

// fetchContent loads the data behind one hub view and wraps it in a width-aware renderer.
func (m Model) fetchContent(race f1.Race, session f1.Session, tab hubTab) tea.Cmd {
	ctx, src := m.ctx, m.src
	return func() tea.Msg {
		msg := contentMsg{key: contentKey{session.SessionKey, tab}}
		switch tab {
		case tabResults:
			rows, err := src.Results(ctx, session)
			msg.err = err
			if len(rows) > 0 {
				msg.render = func(w int) []string { return resultsLines(race, session, rows, w) }
			}
		case tabWeather:
			rows, err := src.Weather(ctx, session)
			msg.err = err
			if len(rows) > 0 {
				msg.render = func(int) []string { return weatherLines(rows) }
			}
		case tabPitStops:
			rows, err := src.PitStops(ctx, session)
			msg.err = err
			if len(rows) > 0 {
				msg.render = func(w int) []string { return pitStopLines(rows, w) }
			}
		case tabDriverStandings:
			rows, err := src.DriverStandings(ctx, race)
			msg.err = err
			if len(rows) > 0 {
				msg.render = func(w int) []string { return driverStandingsLines(race, rows, w) }
			}
		case tabConstructorStandings:
			rows, err := src.ConstructorStandings(ctx, race)
			msg.err = err
			if len(rows) > 0 {
				msg.render = func(w int) []string { return constructorStandingsLines(race, rows, w) }
			}
		case tabTeams:
			rows, err := src.Drivers(ctx, race)
			msg.err = err
			if len(rows) > 0 {
				msg.render = func(w int) []string { return teamsDriversLines(race, rows, w) }
			}
		}
		return msg
	}
}
