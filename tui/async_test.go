package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jntm7/pitterm/f1"
)

func TestStaleMessagesAreDropped(t *testing.T) {
	late := []f1.Driver{{Number: 99, FullName: "Late Arrival", Acronym: "LAT", TeamName: "Ghost Team"}}

	t.Run("teams for a season the highlight left", func(t *testing.T) {
		d := newDriver(t, newFake(), 140, 45)
		d.press("tab")
		stale := d.m.teamsSeason
		d.press("down")
		d.send(teamsMsg{season: stale, drivers: late})
		d.mustNotContain("Ghost Team")
		d.send(teamsMsg{season: d.m.teamsSeason, drivers: late})
		d.mustContain("Ghost Team")
	})

	t.Run("races for a season the highlight left", func(t *testing.T) {
		d := home(t)
		stale := d.m.racesSeason
		d.press("down")
		d.send(racesMsg{season: stale, races: []f1.Race{{Season: 1, Round: 1, Name: "Ghost Grand Prix", MeetingKey: 1}}})
		d.mustNotContain("Ghost Grand Prix")
	})

	t.Run("sessions for another meeting", func(t *testing.T) {
		d := atSessions(t)
		d.send(sessionsMsg{meeting: 4242, sessions: []f1.Session{{Name: "Ghost Session", MeetingKey: 4242}}})
		d.mustNotContain("Ghost Session")
	})

	t.Run("sessions for a race the highlight left", func(t *testing.T) {
		d := atRaces(t, newFake())
		d.press("down")
		d.send(sessionsMsg{meeting: 1229, sessions: []f1.Session{{Name: "Ghost Session", MeetingKey: 1229}}})
		d.mustNotContain("Ghost Session")
	})

	t.Run("content for another view or session", func(t *testing.T) {
		d := atSession(t)
		d.press("2") // Race Results view
		session := d.m.sessions.items[d.m.sessionP.cur].SessionKey
		ghost := func(int) []string { return []string{"GHOST CONTENT"} }
		d.send(contentMsg{key: contentKey{session, tabWeather}, render: ghost})
		d.send(contentMsg{key: contentKey{1, tabResults}, render: ghost})
		d.mustNotContain("GHOST CONTENT")
		d.send(contentMsg{key: contentKey{session, tabResults}, render: ghost})
		d.mustContain("GHOST CONTENT")
	})
}

// Holding a key scrolls past many rows. Only the row the highlight rests on may cost a request.
func TestFastScrollingFetchesOnlyTheRestingRow(t *testing.T) {
	src := newFake()
	src.races = nil
	for i := 1; i <= 10; i++ {
		src.races = append(src.races, f1.Race{Season: 2024, Round: i, Name: "Grand Prix " + itoa(i), MeetingKey: 100 + i})
	}
	d := atRaces(t, src)
	d.m.debounce = time.Millisecond
	src.sessionCalls = 0

	// five key presses arrive before any settle timer fires
	var pending []tea.Cmd
	for range 5 {
		next, cmd := d.m.Update(key("down"))
		d.m = next.(Model)
		pending = append(pending, cmd)
	}
	for _, cmd := range pending {
		d.exec(cmd)
	}
	if src.sessionCalls != 1 {
		t.Errorf("Sessions called %d times for one resting row, want 1", src.sessionCalls)
	}
	d.mustContain("Practice 1")
}

func TestErrorVersusEmpty(t *testing.T) {
	tests := []struct {
		name      string
		setup     func() *fakeSource
		keys      []string
		want      []string
		wantRetry bool
	}{
		{"teams error", func() *fakeSource { s := newFake(); s.fail["SeasonDrivers"] = errf("boom"); return s }, []string{"tab"},
			[]string{"✗ Couldn't load teams for", "boom", "r to retry"}, true},
		{"teams empty", func() *fakeSource { s := newFake(); s.drivers = nil; return s }, []string{"tab"},
			[]string{"No team data available yet."}, false},
		{"races error", func() *fakeSource { s := newFake(); s.fail["Races"] = errf("503 unavailable"); return s }, nil,
			[]string{"✗ Couldn't load races for", "503 unavailable", "r to retry"}, true},
		{"races empty", func() *fakeSource { s := newFake(); s.races = nil; return s }, nil,
			[]string{"No race data available yet."}, false},
		{"sessions error", func() *fakeSource { s := newFake(); s.fail["Sessions"] = errf("timeout"); return s }, []string{"enter"},
			[]string{"✗ Couldn't load sessions", "timeout", "r to retry"}, true},
		{"sessions empty", func() *fakeSource { s := newFake(); s.sessions = nil; return s }, []string{"enter"},
			[]string{"No session data available yet."}, false},
		{"results error", func() *fakeSource { s := newFake(); s.fail["Results"] = errf("bad gateway"); return s }, []string{"enter", "enter", "down", "enter", "2"},
			[]string{"✗ Couldn't load race results", "bad gateway", "r to retry"}, true},
		{"results empty", func() *fakeSource { s := newFake(); s.results = nil; return s }, []string{"enter", "enter", "down", "enter", "2"},
			[]string{"No race results available for this session yet."}, false},
		{"weather empty", func() *fakeSource { s := newFake(); s.weather = nil; return s }, []string{"enter", "enter", "down", "enter", "3"},
			[]string{"No weather data available for this session yet."}, false},
		{"standings empty", func() *fakeSource { s := newFake(); s.driverStands = nil; return s }, []string{"enter", "enter", "down", "enter", "5"},
			[]string{"No driver standings available for this race yet."}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := newDriver(t, tc.setup(), 140, 45)
			d.press(tc.keys...)
			d.mustContain(tc.want...)
			hasRetry := strings.Contains(d.screenText(), "r to retry")
			if hasRetry != tc.wantRetry {
				t.Errorf("retry hint shown = %v, want %v", hasRetry, tc.wantRetry)
			}
		})
	}
}

func TestRetryReloads(t *testing.T) {
	src := newFake()
	src.fail["Races"] = errf("boom")
	d := newDriver(t, src, 140, 45)
	d.mustContain("r to retry")

	// the failure clears, r loads again
	delete(src.fail, "Races")
	d.press("r")
	d.mustContain(" R01  🇧🇭 Bahrain GP")
	d.mustNotContain("r to retry")
}

func TestRetryContentTab(t *testing.T) {
	src := newFake()
	src.fail["Weather"] = errf("boom")
	d := atSession(t)
	d.m.src = src
	d.press("3")
	d.mustContain("✗ Couldn't load weather", "boom")
	delete(src.fail, "Weather")
	d.press("r")
	d.mustContain("SESSION AVERAGE")
}

func TestLoadingShown(t *testing.T) {
	// the first fetch is never executed, so the races preview stays on its spinner
	d := &driver{t: t, m: New(newFake())}
	d.send(tea_size(140, 45))
	d.mustContain("Loading…")
}

// A failure shows "✗ Couldn't load <thing>" alone on one line and the data layer's error, unchanged, below it.
// The data layer's errors already name what failed, so folding them into the headline said it twice.
func TestErrorShowsHeadlineThenRawError(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		raw      string
		headline string
		w, h     int
		keys     []string
	}{
		{"races", "Races", `races 2024: openf1: Get "http://x/sessions": connection refused`, "✗ Couldn't load races for " + itoa(f1.Seasons(time.Now())[0]), 140, 45, nil},
		{"sessions", "Sessions", "sessions for Bahrain Grand Prix: openf1: timeout", "✗ Couldn't load sessions", 140, 45, []string{"enter"}},
		{"results at 140 columns", "Results", "results for Race: openf1: rate limited", "✗ Couldn't load race results", 140, 45, []string{"enter", "enter", "down", "enter", "2"}},
		{"results at 120 columns", "Results", "results for Race: openf1: rate limited", "✗ Couldn't load race results", 120, 35, []string{"enter", "enter", "down", "enter", "2"}},
		{"results at 80 columns", "Results", "results for Race: openf1: rate limited", "✗ Couldn't load race results", 80, 24, []string{"enter", "enter", "down", "enter", "2"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := newFake()
			src.fail[tc.method] = errf("%s", tc.raw)
			d := newDriver(t, src, tc.w, tc.h)
			d.press(tc.keys...)
			screen := d.screenText()

			lines := strings.Split(screen, "\n")
			head := -1
			for i, l := range lines {
				if strings.Contains(l, tc.headline) {
					head = i
					break
				}
			}
			if head < 0 {
				t.Fatalf("no %q line:\n%s", tc.headline, screen)
			}
			after := lines[head][strings.Index(lines[head], tc.headline)+len(tc.headline):]
			// other columns may share the line, so only the text up to the next gutter counts
			if rest := strings.TrimSpace(strings.SplitN(after, "│", 2)[0]); rest != "" {
				t.Errorf("headline continues with %q, want it alone on its line", rest)
			}

			// the raw error is below the headline, whole, and the old doubled form is gone
			below := strings.Join(lines[head+1:], "\n")
			for _, word := range strings.Fields(tc.raw) {
				if !strings.Contains(below, word) {
					t.Errorf("raw error word %q is not below the headline:\n%s", word, screen)
				}
			}
			if strings.Contains(screen, tc.headline+":") || strings.Contains(screen, "load "+tc.raw) {
				t.Errorf("the error text is repeated after the headline:\n%s", screen)
			}
			d.mustContain("Press r to retry", "✗ load failed")
		})
	}
}
