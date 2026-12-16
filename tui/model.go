package tui

import (
	"context"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/jntm7/pitterm/f1"
)

// lens is which branch of the tree hangs under a season: its races, or its teams.
type lens int

const (
	lensRaces lens = iota // Seasons > Races > Sessions, then Enter opens the session screen
	lensTeams             // Seasons > Teams > Drivers > Details
)

// colID names one column of the Miller-column browser.
type colID int

const (
	colSeasons colID = iota
	colRaces
	colSessions
	colTeams
	colDrivers
	colDetails
)

// racePath and teamPath are the columns of each branch, left to right.
// The user is always "in" one of them (depth); the columns after it show previews.
var (
	racePath = []colID{colSeasons, colRaces, colSessions}
	teamPath = []colID{colSeasons, colTeams, colDrivers, colDetails}
)

// hubTab is one view of the session screen.
type hubTab int

const (
	tabSessionInfo hubTab = iota
	tabResults
	tabWeather
	tabPitStops
	tabDriverStandings
	tabConstructorStandings
	tabTeams
)

// hubTabInfo holds the text for each view: its full label, the short name on the tab strip,
// and its empty-state message.
var hubTabInfo = [...]struct{ label, short, empty string }{
	tabSessionInfo:          {"Session Info", "Info", "No session information available yet."},
	tabResults:              {"Race Results", "Results", "No race results available for this session yet."},
	tabWeather:              {"Weather", "Weather", "No weather data available for this session yet."},
	tabPitStops:             {"Pit Stops", "Pit Stops", "No pit stop data available for this session yet."},
	tabDriverStandings:      {"Driver Standings", "Drivers", "No driver standings available for this race yet."},
	tabConstructorStandings: {"Constructor Standings", "Constructors", "No constructor standings available for this race yet."},
	tabTeams:                {"Teams & Drivers", "Teams", "No driver roster data available yet."},
}

// status is where one fetch is in its life.
type status int

const (
	idle status = iota
	loading
	loaded
	failed
)

// load is a fetched list plus how the fetch went, so "loading", "failed" and "empty" never look alike.
type load[T any] struct {
	st    status
	items []T
	err   error
}

// begin marks the fetch as started and drops the old data.
func (l *load[T]) begin() { *l = load[T]{st: loading} }

// finish records the fetch result.
func (l *load[T]) finish(items []T, err error) {
	if err != nil {
		*l = load[T]{st: failed, err: err}
		return
	}
	*l = load[T]{st: loaded, items: items}
}

// content is the session screen's data. render builds its lines for a given width, so a resize needs no refetch.
// A loaded content with a nil render means the data came back empty.
type content struct {
	st     status
	err    error
	render func(width int) []string
}

// contentKey says which session and view the content belongs to.
type contentKey struct {
	session int
	tab     hubTab
}

// debounce is how long a highlight must rest before its preview is fetched.
// Holding a key down scrolls through many rows; only the row you stop on costs a request.
const debounce = 150 * time.Millisecond

// Model is the whole app state. Bubble Tea calls Update with every event and View to draw it.
type Model struct {
	src      Source
	ctx      context.Context // lives as long as the program; cancelled on quit so in-flight fetches stop
	cancel   context.CancelFunc
	now      func() time.Time
	debounce time.Duration

	width, height int
	spin          spinner.Model

	// where the user is: which branch, which column of it has the keys, and whether a session is open
	lens      lens
	depth     int
	inSession bool // the session screen (tab strip and content) replaces the columns

	// seasons column
	seasons []int
	seasonP picker

	// races branch. Each load is keyed by the thing it belongs to (racesSeason, sessionsMeeting,
	// contentKey), so a late answer for a row the highlight has left is dropped.
	racesSeason     int
	races           load[f1.Race]
	raceP           picker
	sessionsMeeting int
	sessions        load[f1.Session]
	sessionP        picker
	tab             hubTab // the view shown on the session screen
	contentKey      contentKey
	content         content
	scroll          int

	// teams branch
	teamsSeason int
	teams       load[f1.Driver]
	teamP       picker
	driverTeam  string // the team the driver list belongs to; the cursor resets when it changes
	driverP     picker
}

// New returns the app model that reads its data from src.
func New(src Source) Model {
	ctx, cancel := context.WithCancel(context.Background())
	seasons := f1.Seasons(time.Now())
	m := Model{
		src:         src,
		ctx:         ctx,
		cancel:      cancel,
		now:         time.Now,
		debounce:    debounce,
		spin:        spinner.New(spinner.WithSpinner(spinner.MiniDot), spinner.WithStyle(styleError)),
		seasons:     seasons,
		racesSeason: seasons[0],
	}
	m.races.begin()
	return m
}

// Init starts the spinner and loads the races of the newest season at once.
func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spin.Tick, m.fetchRaces(m.racesSeason))
}

// Update handles one event: a key, a resize, a spinner tick, a settled highlight or a finished fetch.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case spinner.TickMsg:
		m.spin, cmd = m.spin.Update(msg)
	case tea.KeyMsg:
		cmd = m.onKey(msg)
	case settleMsg:
		cmd = m.onSettle(msg)

	// finished fetches: each is applied only if it still matches what the highlight wants
	case teamsMsg:
		if msg.season == m.teamsSeason {
			m.teams.finish(msg.drivers, msg.err)
		}
	case racesMsg:
		if msg.season == m.racesSeason {
			m.races.finish(msg.races, msg.err)
		}
	case sessionsMsg:
		if msg.meeting == m.sessionsMeeting {
			m.sessions.finish(msg.sessions, msg.err)
		}
	case contentMsg:
		if msg.key == m.contentKey {
			m.content = content{st: loaded, render: msg.render}
			if msg.err != nil {
				m.content = content{st: failed, err: msg.err}
			}
		}
	}

	// every change may move a highlight: keep cursors in range, re-derive what the previews need, then clamp again
	m.fixLists()
	cmd = tea.Batch(cmd, m.sync())
	m.fixLists()
	return m, cmd
}

// quit stops in-flight fetches and ends the program.
func (m *Model) quit() tea.Cmd {
	m.cancel()
	return tea.Quit
}

// path is the column list of the branch the user is in.
func (m Model) path() []colID {
	if m.lens == lensTeams {
		return teamPath
	}
	return racePath
}

// maxDepth is the deepest column the keys can reach in either branch. Driver details are a read-only preview,
// and the session screen is opened from the sessions column.
const maxDepth = 2

// active is the column that has the keys.
func (m Model) active() colID { return m.path()[m.depth] }

// fixLists keeps every cursor and scroll position inside its list after any change.
func (m *Model) fixLists() {
	h := m.bodyHeight()
	m.seasonP.clamp(len(m.seasons), h)
	m.raceP.clamp(len(m.races.items), h)
	m.sessionP.clamp(len(m.sessions.items), h)
	m.teamP.clamp(len(m.teamNames()), h)
	m.driverP.clamp(len(m.driversOf(m.driverTeam)), h)
	m.scroll = max(min(m.scroll, m.maxScroll(h)), 0)
}

// maxScroll is how far the content can scroll for a viewport h rows tall.
func (m Model) maxScroll(h int) int {
	if m.content.render == nil {
		return 0
	}
	return max(len(m.content.render(m.contentWidth()))-h, 0)
}
