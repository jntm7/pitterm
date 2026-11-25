package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jntm7/pitterm/f1"
)

// home returns a driver on the first screen: seasons active, the newest season's races previewed.
func home(t *testing.T) *driver { return newDriver(t, newFake(), 140, 45) }

// atRaces returns a driver in the races column with the races loaded.
func atRaces(t *testing.T, src Source) *driver {
	d := newDriver(t, src, 140, 45)
	d.press("enter")
	return d
}

// atSessions returns a driver in the sessions column of the first race.
func atSessions(t *testing.T) *driver {
	d := atRaces(t, newFake())
	d.press("enter")
	return d
}

// atSession returns a driver on the session screen of the Race session, on a wide terminal.
func atSession(t *testing.T) *driver { return atSessionScreen(t, newFake(), 140, 45) }

// atSessionScreen returns a driver that has opened the Race session on a w x h terminal.
func atSessionScreen(t *testing.T, src Source, w, h int) *driver {
	d := newDriver(t, src, w, h)
	d.press("enter", "enter", "down", "enter")
	return d
}

func TestTransitions(t *testing.T) {
	tests := []struct {
		name      string
		keys      []string
		wantLens  lens
		wantDepth int
		wantOpen  bool // the session screen is showing
	}{
		{"start on seasons", nil, lensRaces, 0, false},
		{"enter opens races", []string{"enter"}, lensRaces, 1, false},
		{"right opens races", []string{"right"}, lensRaces, 1, false},
		{"l opens races", []string{"l"}, lensRaces, 1, false},
		{"j and k move the highlight", []string{"j", "j", "k"}, lensRaces, 0, false},
		{"enter twice opens sessions", []string{"enter", "enter"}, lensRaces, 2, false},
		{"enter on a session opens the session screen", []string{"enter", "enter", "enter"}, lensRaces, 2, true},
		{"l on a session does nothing", []string{"enter", "enter", "l"}, lensRaces, 2, false},
		{"right on a session does nothing", []string{"enter", "enter", "right"}, lensRaces, 2, false},
		{"the session screen is the last stop", []string{"enter", "enter", "enter", "enter", "right"}, lensRaces, 2, true},
		{"esc leaves the session screen", []string{"enter", "enter", "enter", "esc"}, lensRaces, 2, false},
		{"backspace leaves the session screen", []string{"enter", "enter", "enter", "backspace"}, lensRaces, 2, false},
		{"esc at seasons does nothing", []string{"esc"}, lensRaces, 0, false},
		{"left at seasons does nothing", []string{"left"}, lensRaces, 0, false},
		{"esc steps back one column", []string{"enter", "enter", "esc"}, lensRaces, 1, false},
		{"left steps back one column", []string{"enter", "enter", "left"}, lensRaces, 1, false},
		{"h steps back one column", []string{"enter", "enter", "h"}, lensRaces, 1, false},
		{"tab at seasons switches to teams", []string{"tab"}, lensTeams, 0, false},
		{"tab twice switches back", []string{"tab", "tab"}, lensRaces, 0, false},
		{"teams: enter opens teams", []string{"tab", "enter"}, lensTeams, 1, false},
		{"teams: enter twice opens drivers", []string{"tab", "enter", "enter"}, lensTeams, 2, false},
		{"teams: drivers are the last column", []string{"tab", "enter", "enter", "enter"}, lensTeams, 2, false},
		{"teams: esc steps back", []string{"tab", "enter", "enter", "esc"}, lensTeams, 1, false},
		{"tab in teams column switches to races", []string{"tab", "enter", "tab"}, lensRaces, 1, false},
		{"tab in sessions does nothing", []string{"enter", "enter", "tab"}, lensRaces, 2, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := home(t)
			// the sessions fixture lists Practice 1 first; move to the Race session before going deeper than sessions
			for _, k := range tc.keys {
				if k == "enter" && d.m.depth == 2 && d.m.lens == lensRaces && !d.m.inSession {
					d.press("down")
				}
				d.press(k)
			}
			if d.m.lens != tc.wantLens || d.m.depth != tc.wantDepth || d.m.inSession != tc.wantOpen {
				t.Errorf("after %v: lens=%d depth=%d open=%v, want lens=%d depth=%d open=%v",
					tc.keys, d.m.lens, d.m.depth, d.m.inSession, tc.wantLens, tc.wantDepth, tc.wantOpen)
			}
		})
	}
}

func TestJKMoveTheHighlight(t *testing.T) {
	d := home(t)
	d.press("j", "j")
	if d.m.seasonP.cur != 2 {
		t.Errorf("season cursor = %d after j j, want 2", d.m.seasonP.cur)
	}
	d.press("k")
	if d.m.seasonP.cur != 1 {
		t.Errorf("season cursor = %d after k, want 1", d.m.seasonP.cur)
	}
}

func TestSessionsFollowTheHighlightedRace(t *testing.T) {
	d := atRaces(t, newFake())
	d.mustContain("Practice 1", "Race") // previewed before the user steps into sessions
	d.press("down")
	if d.m.sessionsMeeting != 1230 {
		t.Errorf("sessionsMeeting = %d after moving to race 2, want 1230", d.m.sessionsMeeting)
	}
}

func TestBackKeepsEarlierCursors(t *testing.T) {
	d := atSessions(t)
	d.press("down", "esc", "esc")
	if d.m.depth != 0 {
		t.Fatalf("depth = %d, want 0", d.m.depth)
	}
	d.press("enter", "enter")
	if d.m.sessionP.cur != 1 {
		t.Errorf("session cursor = %d, want 1: the same race's sessions keep their cursor", d.m.sessionP.cur)
	}
	d.press("esc", "down", "enter")
	if d.m.sessionP.cur != 0 {
		t.Errorf("session cursor = %d, want 0: another race has other sessions", d.m.sessionP.cur)
	}
}

func TestHomeRacesFollowSeason(t *testing.T) {
	d := home(t)
	first := d.m.racesSeason
	d.press("down")
	if d.m.racesSeason == first || d.m.racesSeason != d.m.seasons[1] {
		t.Fatalf("racesSeason = %d after down, want %d", d.m.racesSeason, d.m.seasons[1])
	}
	d.mustContain("Bahrain GP", "Saudi Arabian GP")
}

func TestTeamsFollowSeasonAndOpenDrivers(t *testing.T) {
	d := home(t)
	d.press("tab")
	d.mustContain("TEAMS", "Ferrari", "Red Bull Racing")
	d.press("down")
	if d.m.teamsSeason != d.m.seasons[1] {
		t.Fatalf("teamsSeason = %d, want %d", d.m.teamsSeason, d.m.seasons[1])
	}
}

func TestQuit(t *testing.T) {
	for _, name := range []string{"q", "ctrl+c"} {
		for _, setup := range []func(*testing.T) *driver{home, atSession} {
			d := setup(t)
			_, cmd := d.m.Update(key(name))
			if cmd == nil || cmd() != tea.Quit() {
				t.Errorf("%q did not quit", name)
			}
			if d.m.ctx.Err() == nil {
				t.Errorf("%q did not cancel in-flight fetches", name)
			}
		}
	}
}

func TestSessionViewsAndContent(t *testing.T) {
	tests := []struct {
		key  string
		want []string
	}{
		{"1", []string{"Location    Sakhir", "Grand Prix"}},
		{"2", []string{"HÜLKENBERG", "Gap/Status", "Race results"}},
		{"3", []string{"SESSION AVERAGE", "LATEST READING", "23.0 °C"}},
		{"4", []string{"Fastest pit", "Sergio PÉREZ — 22.900s", "STOPS BY DRIVER"}},
		{"5", []string{"Driver Championship", "after Bahrain Grand Prix"}},
		{"6", []string{"Constructor Championship", "after Bahrain Grand Prix"}},
		{"7", []string{"■ Ferrari"}},
	}
	for _, tc := range tests {
		d := atSession(t)
		d.press(tc.key)
		d.mustContain(tc.want...)
	}
	if got := len(hubTabInfo); got != 7 {
		t.Errorf("hub has %d views, want 7 (no Laps view)", got)
	}
	atSession(t).mustNotContain("Laps")
}

// 1-7 jump straight to a view; 0, 8 and digits outside a session mean nothing.
func TestNumberKeysJumpToView(t *testing.T) {
	d := atSession(t)
	for i, tab := range hubTabInfo {
		d.press(itoa(i + 1))
		if int(d.m.tab) != i || !d.m.inSession {
			t.Errorf("key %d: view=%d open=%v, want view=%d", i+1, d.m.tab, d.m.inSession, i)
		}
		d.mustContain(itoa(i+1) + " " + tab.short)
	}
	d.press("2", "8", "0")
	if d.m.tab != tabResults {
		t.Errorf("8 and 0 moved the view to %d", d.m.tab)
	}
	h := home(t)
	h.press("3")
	if h.m.tab != tabSessionInfo || h.m.depth != 0 || h.m.inSession {
		t.Errorf("3 on the seasons column changed view=%d depth=%d", h.m.tab, h.m.depth)
	}
}

// longResults is a source whose results are longer than any screen, to give the content something to scroll.
func longResults() *fakeSource {
	src := newFake()
	for i := 0; i < 60; i++ {
		src.results = append(src.results, f1.Result{Position: 3 + i, DriverName: "Driver", TeamName: "Team"})
	}
	return src
}

// ↑/↓ and k/j scroll the content one row at a time and stop at both ends; the other cursor keys do nothing.
func TestContentScroll(t *testing.T) {
	d := atSessionScreen(t, longResults(), 140, 45)
	d.press("2")
	if d.m.content.render == nil {
		t.Fatal("results content did not load")
	}
	d.press("down", "j")
	if d.m.scroll != 2 {
		t.Errorf("down, j: scroll = %d, want 2", d.m.scroll)
	}
	d.press("up", "k", "k", "up")
	if d.m.scroll != 0 {
		t.Errorf("up past the top: scroll = %d, want 0", d.m.scroll)
	}
	limit := d.m.maxScroll(d.m.bodyHeight())
	for range limit + 5 {
		d.press("j")
	}
	if d.m.scroll != limit || limit == 0 {
		t.Errorf("scroll = %d after holding j, want the max %d", d.m.scroll, limit)
	}
	d.mustContain("100%")

	// the removed jump keys now do nothing, and switching view starts the next one at the top
	d.press("g", "G", "pgup", "pgdown", "home", "end")
	if d.m.scroll != limit {
		t.Errorf("g, G, PgUp, PgDn, Home, End moved scroll to %d, want it unchanged at %d", d.m.scroll, limit)
	}
	d.press("right")
	if d.m.scroll != 0 {
		t.Errorf("scroll = %d after switching view, want 0", d.m.scroll)
	}
}
