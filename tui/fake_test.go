package tui

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jntm7/pitterm/f1"
)

// fakeSource is a Source that returns canned data, or an error for any method named in fail.
type fakeSource struct {
	fail         map[string]error
	races        []f1.Race
	sessions     []f1.Session
	results      []f1.Result
	driverStands []f1.DriverStanding
	conStands    []f1.ConstructorStanding
	weather      []f1.WeatherSample
	pits         []f1.PitStop
	drivers      []f1.Driver
	sessionCalls int // how many times Sessions was called, to prove fast scrolling does not flood the API
}

func (f *fakeSource) err(method string) error { return f.fail[method] }

func (f *fakeSource) Races(context.Context, int) ([]f1.Race, error) { return f.races, f.err("Races") }
func (f *fakeSource) Sessions(context.Context, f1.Race) ([]f1.Session, error) {
	f.sessionCalls++
	return f.sessions, f.err("Sessions")
}
func (f *fakeSource) Results(context.Context, f1.Session) ([]f1.Result, error) {
	return f.results, f.err("Results")
}
func (f *fakeSource) DriverStandings(context.Context, f1.Race) ([]f1.DriverStanding, error) {
	return f.driverStands, f.err("DriverStandings")
}
func (f *fakeSource) ConstructorStandings(context.Context, f1.Race) ([]f1.ConstructorStanding, error) {
	return f.conStands, f.err("ConstructorStandings")
}
func (f *fakeSource) Weather(context.Context, f1.Session) ([]f1.WeatherSample, error) {
	return f.weather, f.err("Weather")
}
func (f *fakeSource) PitStops(context.Context, f1.Session) ([]f1.PitStop, error) {
	return f.pits, f.err("PitStops")
}
func (f *fakeSource) Drivers(context.Context, f1.Race) ([]f1.Driver, error) {
	return f.drivers, f.err("Drivers")
}
func (f *fakeSource) SeasonDrivers(context.Context, int) ([]f1.Driver, error) {
	return f.drivers, f.err("SeasonDrivers")
}

// newFake returns a source with a small, realistic data set, accents included.
func newFake() *fakeSource {
	start := time.Date(2024, 3, 2, 12, 0, 0, 0, time.UTC) // midday UTC stays Mar 2 in every time zone
	return &fakeSource{
		fail: map[string]error{},
		races: []f1.Race{
			{Season: 2024, Round: 1, Name: "Bahrain Grand Prix", Location: "Sakhir", Country: "Bahrain", MeetingKey: 1229, Date: start},
			{Season: 2024, Round: 2, Name: "Saudi Arabian Grand Prix", Location: "Jeddah", Country: "Saudi Arabia", MeetingKey: 1230, Date: start.AddDate(0, 0, 14)},
		},
		sessions: []f1.Session{
			{Name: "Practice 1", MeetingKey: 1229, SessionKey: 9472, Start: start.AddDate(0, 0, -2)},
			{Name: "Race", MeetingKey: 1229, SessionKey: 9472 + 5, Start: start, End: start.Add(2 * time.Hour)},
		},
		results: []f1.Result{
			{Position: 1, DriverNumber: 1, DriverName: "Max VERSTAPPEN", TeamName: "Red Bull Racing", Laps: 57, Points: 25},
			{Position: 2, DriverNumber: 11, DriverName: "Sergio PÉREZ", TeamName: "Red Bull Racing", Laps: 57, Points: 18, GapToLeader: "+22.457s"},
			{DriverNumber: 27, DriverName: "Nico HÜLKENBERG", TeamName: "Haas F1 Team", Laps: 12, Status: "DNF"},
		},
		driverStands: []f1.DriverStanding{{Position: 1, DriverName: "Max VERSTAPPEN", TeamName: "Red Bull Racing", Points: 25}},
		conStands:    []f1.ConstructorStanding{{Position: 1, TeamName: "Red Bull Racing", Points: 43}},
		weather: []f1.WeatherSample{
			{Time: time.Date(2024, 3, 2, 15, 0, 0, 0, time.UTC), AirTemperature: 24, TrackTemperature: 30},
			{Time: time.Date(2024, 3, 2, 16, 0, 0, 0, time.UTC), AirTemperature: 22, TrackTemperature: 28, Rainfall: true},
		},
		pits: []f1.PitStop{
			{DriverNumber: 1, DriverName: "Max VERSTAPPEN", TeamName: "Red Bull Racing", Lap: 14, Duration: 23.4},
			{DriverNumber: 11, DriverName: "Sergio PÉREZ", TeamName: "Red Bull Racing", Lap: 15, Duration: 22.9},
		},
		drivers: []f1.Driver{
			{Number: 1, FullName: "Max VERSTAPPEN", Acronym: "VER", TeamName: "Red Bull Racing", TeamColour: "3671c6", Nationality: "Dutch", DateOfBirth: time.Date(1997, 9, 30, 0, 0, 0, 0, time.UTC)},
			{Number: 11, FullName: "Sergio PÉREZ", Acronym: "PER", TeamName: "Red Bull Racing", TeamColour: "3671c6", Nationality: "Mexican"},
			{Number: 16, FullName: "Charles LECLERC", Acronym: "LEC", TeamName: "Ferrari", TeamColour: "e80020", Nationality: "Monegasque"},
		},
	}
}

// key turns a name like "enter" or "q" into the tea.KeyMsg Bubble Tea would send.
func key(name string) tea.KeyMsg {
	named := map[string]tea.KeyType{
		"enter": tea.KeyEnter, "esc": tea.KeyEsc, "tab": tea.KeyTab, "up": tea.KeyUp, "down": tea.KeyDown,
		"left": tea.KeyLeft, "right": tea.KeyRight, "pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown, "home": tea.KeyHome, "end": tea.KeyEnd, "backspace": tea.KeyBackspace, "shift+tab": tea.KeyShiftTab, "ctrl+c": tea.KeyCtrlC,
	}
	if t, ok := named[name]; ok {
		return tea.KeyMsg{Type: t}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(name)}
}

// drive feeds a model messages and runs the commands they return, passing each result back in.
type driver struct {
	t *testing.T
	m Model
}

// newDriver returns a model at size w x h with the first races fetch already delivered.
// The debounce is zero, so a settled highlight fetches at once.
func newDriver(t *testing.T, src Source, w, h int) *driver {
	t.Helper()
	d := &driver{t: t, m: New(src)}
	d.m.debounce = 0
	d.send(tea.WindowSizeMsg{Width: w, Height: h})
	d.exec(d.m.fetchRaces(d.m.racesSeason))
	return d
}

// send delivers one message and runs whatever fetches it triggers.
func (d *driver) send(msg tea.Msg) {
	d.t.Helper()
	next, cmd := d.m.Update(msg)
	d.m = next.(Model)
	d.exec(cmd)
}

// press sends each named key in turn.
func (d *driver) press(names ...string) {
	d.t.Helper()
	for _, n := range names {
		d.send(key(n))
	}
}

// exec runs a command and delivers its message, unpacking batches. Quit is ignored.
func (d *driver) exec(cmd tea.Cmd) {
	d.t.Helper()
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case nil, tea.QuitMsg:
	case tea.BatchMsg:
		for _, c := range msg {
			d.exec(c)
		}
	default:
		d.send(msg)
	}
}

// screenText is the rendered view without styling.
func (d *driver) screenText() string { return d.m.View() }

func (d *driver) mustContain(want ...string) {
	d.t.Helper()
	got := d.screenText()
	for _, w := range want {
		if !strings.Contains(got, w) {
			d.t.Errorf("view missing %q:\n%s", w, got)
		}
	}
}

func (d *driver) mustNotContain(unwanted ...string) {
	d.t.Helper()
	got := d.screenText()
	for _, w := range unwanted {
		if strings.Contains(got, w) {
			d.t.Errorf("view should not contain %q:\n%s", w, got)
		}
	}
}

func errf(format string, a ...any) error { return fmt.Errorf(format, a...) }

func mustDate(y, m, d int) time.Time { return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC) }

func mustParse(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t
}
