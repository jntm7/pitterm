package tui

import (
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jntm7/pitterm/f1"
)

// The rows the highlights are on. ok is false when the list behind a highlight is not loaded or is empty.

// season is the highlighted season.
func (m Model) season() int { return m.seasons[m.seasonP.cur] }

// curRace is the highlighted race.
func (m Model) curRace() (f1.Race, bool) {
	if m.races.st != loaded || len(m.races.items) == 0 {
		return f1.Race{}, false
	}
	return m.races.items[m.raceP.cur], true
}

// curSession is the highlighted session.
func (m Model) curSession() (f1.Session, bool) {
	if m.sessions.st != loaded || len(m.sessions.items) == 0 {
		return f1.Session{}, false
	}
	return m.sessions.items[m.sessionP.cur], true
}

// curTeam is the highlighted team.
func (m Model) curTeam() (string, bool) {
	names := m.teamNames()
	if len(names) == 0 {
		return "", false
	}
	return names[m.teamP.cur], true
}

// curDriver is the highlighted driver of the highlighted team.
func (m Model) curDriver() (f1.Driver, bool) {
	drivers := m.driversOf(m.driverTeam)
	if len(drivers) == 0 {
		return f1.Driver{}, false
	}
	return drivers[m.driverP.cur], true
}

// settleKind says which resource a settleMsg is about.
type settleKind int

const (
	settleRaces settleKind = iota
	settleSessions
	settleContent
	settleTeams
)

// settleMsg arrives debounce after a highlight moved. If the highlight is still there, the fetch starts.
type settleMsg struct {
	kind settleKind
	key  contentKey // races, sessions and teams use key.session for their id
}

// settle schedules a settleMsg after the debounce delay.
func (m Model) settle(s settleMsg) tea.Cmd {
	return tea.Tick(m.debounce, func(time.Time) tea.Msg { return s })
}

// sync makes the previews match the highlights. For each resource it compares the key the screen wants
// with the key it holds; on a mismatch it empties the resource, shows "loading" and schedules a debounced fetch.
// It is safe to call after every event: when nothing moved it does nothing.
func (m *Model) sync() tea.Cmd {
	var cmds []tea.Cmd

	// teams branch: the roster follows the highlighted season, the driver list follows the highlighted team
	if m.lens == lensTeams {
		if s := m.season(); m.teamsSeason != s {
			m.teamsSeason, m.driverTeam = s, ""
			m.teams.begin()
			m.teamP = picker{}
			cmds = append(cmds, m.settle(settleMsg{kind: settleTeams, key: contentKey{session: s}}))
		}
		if name, _ := m.curTeam(); name != m.driverTeam {
			m.driverTeam = name
			m.driverP = picker{}
		}
		return tea.Batch(cmds...)
	}

	// races branch: races follow the season, sessions follow the race
	if s := m.season(); m.racesSeason != s {
		m.racesSeason = s
		m.races.begin()
		m.raceP = picker{}
		m.sessionsMeeting = 0
		m.sessions = load[f1.Session]{}
		cmds = append(cmds, m.settle(settleMsg{kind: settleRaces, key: contentKey{session: s}}))
	}
	if race, ok := m.curRace(); ok && m.sessionsMeeting != race.MeetingKey {
		m.sessionsMeeting = race.MeetingKey
		m.sessions.begin()
		m.sessionP = picker{}
		cmds = append(cmds, m.settle(settleMsg{kind: settleSessions, key: contentKey{session: race.MeetingKey}}))
	}

	// content follows the view, but only while a session is open.
	// Session info needs no fetch, so it shows at once.
	if session, ok := m.curSession(); ok && m.inSession {
		if key := (contentKey{session.SessionKey, m.tab}); m.contentKey != key {
			m.contentKey = key
			m.scroll = 0
			if key.tab == tabSessionInfo {
				race, _ := m.curRace()
				m.content = content{st: loaded, render: func(int) []string { return sessionInfoLines(race, session) }}
			} else {
				m.content = content{st: loading}
				cmds = append(cmds, m.settle(settleMsg{kind: settleContent, key: key}))
			}
		}
	}
	return tea.Batch(cmds...)
}

// onSettle starts the fetch a settleMsg asked for, if the highlight has not moved on and the data is still wanted.
func (m *Model) onSettle(s settleMsg) tea.Cmd {
	switch s.kind {
	case settleRaces:
		if s.key.session == m.racesSeason && m.races.st == loading {
			return m.fetchRaces(m.racesSeason)
		}
	case settleSessions:
		if race, ok := m.curRace(); ok && s.key.session == m.sessionsMeeting && m.sessions.st == loading {
			return m.fetchSessions(race)
		}
	case settleContent:
		race, _ := m.curRace()
		if session, ok := m.curSession(); ok && s.key == m.contentKey && m.content.st == loading {
			return m.fetchContent(race, session, s.key.tab)
		}
	case settleTeams:
		if s.key.session == m.teamsSeason && m.teams.st == loading {
			return m.fetchTeams(m.teamsSeason)
		}
	}
	return nil
}

// retry reloads whatever failed: it forgets the failed resource's key, so sync starts it again.
func (m *Model) retry() tea.Cmd {
	if m.races.st == failed {
		m.racesSeason = 0
	}
	if m.sessions.st == failed {
		m.sessionsMeeting = 0
	}
	if m.content.st == failed {
		m.contentKey = contentKey{}
	}
	if m.teams.st == failed {
		m.teamsSeason = 0
	}
	return m.sync()
}

// teamNames lists the distinct team names of the loaded roster, sorted.
func (m Model) teamNames() []string {
	seen := map[string]bool{}
	var names []string
	for _, d := range m.teams.items {
		if !seen[d.TeamName] {
			seen[d.TeamName] = true
			names = append(names, d.TeamName)
		}
	}
	sort.Slice(names, func(i, j int) bool { return strings.ToLower(names[i]) < strings.ToLower(names[j]) })
	return names
}

// teamColour is the first colour the roster gives a team.
func (m Model) teamColour(team string) string {
	for _, d := range m.teams.items {
		if d.TeamName == team && d.TeamColour != "" {
			return d.TeamColour
		}
	}
	return ""
}

// driversOf lists a team's drivers by number, one entry per number.
func (m Model) driversOf(team string) []f1.Driver {
	var drivers []f1.Driver
	seen := map[int]bool{}
	for _, d := range m.teams.items {
		if strings.EqualFold(d.TeamName, team) && !seen[d.Number] {
			seen[d.Number] = true
			drivers = append(drivers, d)
		}
	}
	sort.SliceStable(drivers, func(i, j int) bool { return drivers[i].Number < drivers[j].Number })
	return drivers
}
