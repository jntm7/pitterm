package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/jntm7/pitterm/f1"
)

// everyScreen walks the app through each screen of both branches and each view of the session screen,
// calling check on each frame. It jumps between views with the number keys.
func everyScreen(t *testing.T, w, h int, check func(name string, d *driver)) {
	d := newDriver(t, newFake(), w, h)
	check("seasons", d)
	d.press("enter")
	check("races", d)
	d.press("enter")
	check("sessions", d)
	d.press("down", "enter")
	for i := range hubTabInfo {
		d.press(itoa(i + 1))
		check("session "+hubTabInfo[i].label, d)
	}
	d.press("esc")
	check("sessions again", d)
	d.press("esc", "esc", "tab")
	check("teams preview", d)
	d.press("enter")
	check("teams", d)
	d.press("enter")
	check("drivers", d)
}

func TestViewSizes(t *testing.T) {
	for _, size := range []struct{ w, h int }{{60, 20}, {80, 24}, {90, 28}, {120, 35}, {160, 45}, {220, 50}} {
		everyScreen(t, size.w, size.h, func(name string, d *driver) {
			view := d.m.View()
			lines := strings.Split(view, "\n")
			if len(lines) != size.h {
				t.Errorf("%dx%d %s: %d lines, want %d", size.w, size.h, name, len(lines), size.h)
			}
			for i, l := range lines {
				// the top bar and footer are deliberately shorter than the screen; every other row fills it
				if got := lipgloss.Width(l); got > size.w || (i > 0 && i < len(lines)-1 && got != size.w) {
					t.Errorf("%dx%d %s line %d is %d columns wide:\n%s", size.w, size.h, name, i, got, l)
				}
			}
			if !strings.Contains(view, "PITTERM") || !strings.Contains(view, "quit") {
				t.Errorf("%dx%d %s: top bar or footer missing", size.w, size.h, name)
			}
		})
	}
}

func TestResize(t *testing.T) {
	d := atSession(t)
	d.press("2")
	for _, size := range [][2]int{{80, 24}, {200, 60}, {59, 30}, {120, 19}, {90, 30}, {60, 20}, {160, 45}} {
		d.send(tea_size(size[0], size[1]))
		_ = d.m.View()
	}
	if !d.m.inSession || d.m.tab != tabResults {
		t.Errorf("resizing lost the session screen: open=%v view=%d", d.m.inSession, d.m.tab)
	}
	d.mustContain("HÜLKENBERG")
}

func TestTooSmall(t *testing.T) {
	for _, size := range [][2]int{{59, 30}, {100, 19}, {40, 10}} {
		d := newDriver(t, newFake(), size[0], size[1])
		d.mustContain("Terminal too small")
		d.mustNotContain("PITTERM")
	}
	d := newDriver(t, newFake(), 60, 20)
	d.mustNotContain("Terminal too small")
}

// The top bar reads "PITTERM  │  crumbs" and never outgrows the screen.
func TestTopBarFitsTheScreen(t *testing.T) {
	for _, w := range []int{60, 80, 120, 160} {
		d := newDriver(t, newFake(), w, 30)
		d.press("enter", "enter", "down", "enter")
		bar := strings.Split(d.m.View(), "\n")[0]
		if !strings.HasPrefix(bar, " PITTERM  │  ") {
			t.Errorf("%d wide: top bar %q does not start with the wordmark", w, bar)
		}
		if got := lipgloss.Width(bar); got > w {
			t.Errorf("%d wide: top bar is %d columns", w, got)
		}
	}
}

// The ♥ @jntm7 credit sits flush right on wide screens and gives way to the path on narrow ones.
func TestTopBarCredit(t *testing.T) {
	d := newDriver(t, newFake(), 140, 30)
	d.press("enter", "enter")
	bar := strings.Split(d.m.View(), "\n")[0]
	if !strings.HasSuffix(ansi.Strip(bar), "♥ @jntm7 ") || lipgloss.Width(bar) != 140 {
		t.Errorf("140 wide: top bar %q should end with the credit at the right edge", ansi.Strip(bar))
	}
	d = newDriver(t, newFake(), 60, 30)
	d.press("tab", "enter", "down", "enter")
	if bar := ansi.Strip(strings.Split(d.m.View(), "\n")[0]); strings.Contains(bar, "@jntm7") {
		t.Errorf("60 wide: credit %q should give way to the path", bar)
	}
}

// Season years are indented and listed on consecutive rows.
func TestSeasonsPaddedAndConsecutive(t *testing.T) {
	d := newDriver(t, newFake(), 120, 30)
	d.mustContain("▌  " + itoa(d.m.seasons[0]))
	lines := strings.Split(d.m.View(), "\n")
	for i, l := range lines {
		if strings.Contains(l, "▌  "+itoa(d.m.seasons[0])) {
			if !strings.Contains(lines[i+1], "  "+itoa(d.m.seasons[1])) {
				t.Errorf("row after %d is %q, want %d", d.m.seasons[0], lines[i+1], d.m.seasons[1])
			}
		}
	}
}

// Each session row leads with its kind's icon, so rows stay aligned whatever the session.
func TestSessionIcons(t *testing.T) {
	for name, want := range map[string]string{
		"Practice 1": "🔧", "Practice 3": "🔧", "Sprint Qualifying": "🎯", "Sprint Shootout": "🎯",
		"Sprint": "⚡", "Qualifying": "🎯", "Race": "🏁", "Day 1": "  ",
	} {
		if got := sessionIcon(name); got != want {
			t.Errorf("sessionIcon(%q) = %q, want %q", name, got, want)
		}
		if got := lipgloss.Width(sessionIcon(name)); got != 2 {
			t.Errorf("sessionIcon(%q) is %d columns, want 2", name, got)
		}
	}
}

func TestTopBarAndFooter(t *testing.T) {
	d := newDriver(t, newFake(), 140, 45)
	season := itoa(d.m.seasons[0])
	d.mustContain("PITTERM  │  📅 Seasons", "📅 SEASONS", "🏁 RACES", "🕒 SESSIONS", season, " R01  🇧🇭 Bahrain GP", "Sakhir", "Mar 02",
		"↑↓/jk move", "→/l/⏎ open", "tab teams", "q quit", "1 / ")
	d.mustNotContain("Formula 1 history", "[ ", "g/G", "PgUp")
	d.mustContain("♥ @jntm7")

	d.press("enter")
	d.mustNotContain("rounds")
	d.mustContain("📅 "+season+" › 🏁 Races", "RACES", "SESSIONS", "Practice 1", "←/h/esc back")

	d.press("enter")
	d.mustContain("📅 "+season+" › 🏁 Bahrain GP › 🕒 Sessions", "Practice 1", "Race")

	d.press("down", "enter")
	d.mustContain("📅 "+season+" › 🏁 Bahrain GP › 🕒 Race", "←→/hl views", "↑↓/jk scroll", "esc back", "1-7 jump", "tab next")
}

// The navigation screen is exactly Seasons | Races | Sessions, at every depth: no Views column and no content.
func TestNavScreenIsThreeColumns(t *testing.T) {
	for _, size := range []struct{ w, h int }{{160, 45}, {120, 35}, {80, 24}, {60, 20}} {
		d := newDriver(t, newFake(), size.w, size.h)
		for depth := 0; depth <= 2; depth++ {
			var ids []colID
			for _, v := range d.m.layout() {
				ids = append(ids, v.id)
			}
			if len(ids) != 3 || ids[0] != colSeasons || ids[1] != colRaces || ids[2] != colSessions {
				t.Fatalf("%dx%d depth %d: columns %v, want seasons, races, sessions", size.w, size.h, depth, ids)
			}
			d.mustContain("SEASONS", "RACES", "SESSIONS")
			d.mustNotContain("VIEWS", "SESSION INFO", "RACE RESULTS", "1 Info")
			d.press("enter")
		}
	}
}

// Columns keep a comfortable natural width, and shrink only when the terminal cannot show them all.
func TestNavColumnsDoNotCollapse(t *testing.T) {
	widths := func(d *driver) map[colID]int {
		out := map[colID]int{}
		for _, v := range d.m.layout() {
			out[v.id] = v.w
		}
		return out
	}
	for _, w := range []int{160, 120} {
		d := newDriver(t, newFake(), w, 35)
		for depth := 0; depth <= 2; depth++ {
			got := widths(d)
			seasons, _ := colSizes(colSeasons)
			races, _ := colSizes(colRaces)
			sessions, _ := colSizes(colSessions)
			if got[colSeasons] != seasons || got[colRaces] != races || got[colSessions] != sessions {
				t.Errorf("%d wide, depth %d: widths %v, want the natural %d/%d/%d", w, depth, got, seasons, races, sessions)
			}
			d.press("enter")
		}
		d.press("esc", "esc")
		d.mustContain("Sakhir", "Mar 02", "🏁 Race", "Sat ", ":")
	}

	// at 80 columns everything shrinks, but never below its minimum, and the three still fit
	d := newDriver(t, newFake(), 80, 24)
	d.press("enter", "enter")
	got := widths(d)
	if sum := got[colSeasons] + got[colRaces] + got[colSessions] + 2; sum > 80 {
		t.Errorf("80 wide: columns take %d", sum)
	}
	for _, id := range []colID{colSeasons, colRaces, colSessions} {
		if _, least := colSizes(id); got[id] < least {
			t.Errorf("80 wide: column %d is %d wide, under its minimum %d", id, got[id], least)
		}
	}
	d.mustContain("Bahrain GP", "🔧 Practice 1", "Thu ")
}

// Column widths come from the terminal width alone: moving focus between Seasons, Races and Sessions, or in the
// teams branch between Seasons, Teams and Drivers, never resizes a column.
func TestColumnWidthsIgnoreFocus(t *testing.T) {
	widthsOf := func(d *driver) map[colID]int {
		out := map[colID]int{}
		for _, v := range d.m.layout() {
			out[v.id] = v.w
		}
		return out
	}
	for _, w := range []int{160, 120, 80} {
		races := newDriver(t, newFake(), w, 30)
		seasonsFocus := widthsOf(races)
		races.press("enter")
		racesFocus := widthsOf(races)
		races.press("enter")
		sessionsFocus := widthsOf(races)
		for _, id := range []colID{colSeasons, colRaces, colSessions} {
			if seasonsFocus[id] == 0 || seasonsFocus[id] != racesFocus[id] || racesFocus[id] != sessionsFocus[id] {
				t.Errorf("%d wide: column %d is %d, %d, %d wide with the focus in Seasons, Races, Sessions",
					w, id, seasonsFocus[id], racesFocus[id], sessionsFocus[id])
			}
		}

		// the same rendered header: Races starts at the same screen column whichever column has the keys
		teams := newDriver(t, newFake(), w, 30)
		teams.press("tab")
		first := widthsOf(teams)
		teams.press("enter")
		second := widthsOf(teams)
		teams.press("enter")
		third := widthsOf(teams)
		for _, id := range []colID{colSeasons, colTeams} {
			if first[id] == 0 || first[id] != second[id] || second[id] != third[id] {
				t.Errorf("%d wide, teams: column %d is %d, %d, %d wide across Seasons, Teams, Drivers focus", w, id, first[id], second[id], third[id])
			}
		}
		if second[colDrivers] != third[colDrivers] {
			t.Errorf("%d wide, teams: Drivers is %d then %d wide", w, second[colDrivers], third[colDrivers])
		}
	}
}

// → and l stop at the sessions column. Only Enter opens the session screen.
func TestOnlyEnterOpensASession(t *testing.T) {
	for _, k := range []string{"right", "l"} {
		d := atSessions(t)
		d.press("down", k)
		if d.m.inSession || d.m.depth != 2 {
			t.Errorf("%s on a session: open=%v depth=%d, want nothing to happen", k, d.m.inSession, d.m.depth)
		}
		d.mustContain("SESSIONS", "⏎ open")
		d.mustNotContain("→/l", "1 Info")
		d.press("enter")
		if !d.m.inSession {
			t.Errorf("Enter after %s did not open the session", k)
		}

		// → and l still go deeper from Seasons to Races to Sessions
		d = home(t)
		d.press(k, k)
		if d.m.depth != 2 || d.m.inSession {
			t.Errorf("%s %s from Seasons: depth=%d open=%v, want the sessions column", k, k, d.m.depth, d.m.inSession)
		}
	}
	d := home(t)
	d.mustContain("→/l/⏎ open")
}

// The teams branch keeps its columns at natural width too, and drops the oldest only when even squeezed ones do not fit.
func TestTeamsColumnsDoNotCollapse(t *testing.T) {
	for _, w := range []int{160, 120} {
		d := newDriver(t, newFake(), w, 35)
		d.press("tab", "enter", "enter")
		got := map[colID]int{}
		for _, v := range d.m.layout() {
			got[v.id] = v.w
		}
		for _, id := range []colID{colSeasons, colTeams, colDrivers} {
			if natural, _ := colSizes(id); got[id] != natural {
				t.Errorf("%d wide: column %d is %d wide, want %d", w, id, got[id], natural)
			}
		}
		d.mustContain("SEASONS", "TEAMS", "DRIVERS", "DETAILS", "Charles LECLERC")
	}

	// at 80 the four columns still fit; under 80 the oldest give way, and the top bar still names them
	d := newDriver(t, newFake(), 80, 24)
	d.press("tab", "enter", "enter")
	d.mustContain("SEASONS", "TEAMS", "DRIVERS", "DETAILS", "Charles LECLERC")
	d = newDriver(t, newFake(), 74, 24)
	d.press("tab", "enter", "enter")
	d.mustContain("TEAMS", "DRIVERS", "DETAILS")
	d.mustNotContain("SEASONS")
	d.mustContain("📅 " + itoa(d.m.seasons[0]) + " › 👥 Ferrari › 👤 Drivers")
}

func TestTeamsBranch(t *testing.T) {
	d := newDriver(t, newFake(), 140, 45)
	d.press("tab", "enter", "down") // Red Bull Racing sorts after Ferrari
	d.mustContain("TEAMS", "■ Ferrari", "Red Bull Racing", "DRIVERS", "VER", "Max VERSTAPPEN")
	d.press("enter")
	d.mustContain("DRIVERS", "Red Bull Racing", "DETAILS", "Max VERSTAPPEN",
		"Nationality  Dutch", "Born         1997-09-30", "Age")
	d.press("down")
	d.mustContain("Sergio PÉREZ", "Born         N/A")
	d.mustContain("📅 "+itoa(d.m.seasons[0])+" › 👥 Red Bull Racing › 👤 Drivers", "↑↓/jk move", "←/h/esc back", "2 / 2")
}

func TestListScrollsToKeepCursorVisible(t *testing.T) {
	src := newFake()
	src.races = nil
	for i := 1; i <= 40; i++ {
		src.races = append(src.races, f1.Race{Season: 2024, Round: i, Name: "Grand Prix " + itoa(i), MeetingKey: i})
	}
	d := newDriver(t, src, 80, 24)
	d.press("enter")
	for range 30 {
		d.press("down")
	}
	d.mustContain("R31     GP 31")
	d.mustNotContain("R01     GP 1 ")
	for range 9 {
		d.press("j")
	}
	d.mustContain("R40     GP 40")
	d.press("G", "pgup", "home") // the removed jump keys do nothing
	d.mustContain("R40     GP 40")
}

func TestFooterShowsRetryOnlyOnFailure(t *testing.T) {
	d := newDriver(t, newFake(), 140, 45)
	d.mustNotContain(" retry")
	src := newFake()
	src.fail["Races"] = errf("boom")
	d = newDriver(t, src, 140, 45)
	d.mustContain("r", "retry")
}

func TestSessionDateIsLocal(t *testing.T) {
	old := time.Local
	time.Local = time.FixedZone("test", -5*3600)
	defer func() { time.Local = old }()
	src := newFake()
	// 02:00 UTC on Mar 3 is still Mar 2 at UTC-5
	src.sessions = []f1.Session{{Name: "Race", MeetingKey: 1229, SessionKey: 1, Start: time.Date(2024, 3, 3, 2, 0, 0, 0, time.UTC)}}
	d := atRaces(t, src)
	d.mustContain("Mar 02", "21:00")
}

// Enter on a session opens the session screen at any width: a full-width tab strip, then the content, and none of
// the columns.
func TestEnterOpensSessionScreen(t *testing.T) {
	for _, size := range []struct{ w, h int }{{160, 45}, {120, 35}, {80, 24}} {
		d := atSessionScreen(t, newFake(), size.w, size.h)
		if !d.m.inSession || d.m.depth != 2 {
			t.Fatalf("%dx%d: open=%v depth=%d after Enter on a session", size.w, size.h, d.m.inSession, d.m.depth)
		}
		lines := strings.Split(d.m.View(), "\n")
		d.mustContain("1 Info", "Location    Sakhir")
		d.mustNotContain("SEASONS", "RACES", "SESSIONS", "VIEWS")
		for _, l := range lines[4 : len(lines)-1] {
			if strings.Contains(l, "│") {
				t.Fatalf("%dx%d: the session screen drew a column gutter: %q", size.w, size.h, l)
			}
		}
		for _, icon := range tabIcons {
			if !strings.Contains(lines[2], icon) {
				t.Errorf("%dx%d: tab strip %q lacks icon %s", size.w, size.h, lines[2], icon)
			}
		}
		d.press("2")
		d.mustContain("HÜLKENBERG", "Gap/Status") // the results table fits even at 80 columns
	}
}

// The content is left-aligned under the first tab and never wider than maxContentWidth.
func TestSessionContentWidth(t *testing.T) {
	for _, tc := range []struct{ w, want int }{{60, 56}, {80, 76}, {124, 120}, {220, maxContentWidth}} {
		d := atSessionScreen(t, newFake(), tc.w, 35)
		if got := d.m.contentWidth(); got != tc.want {
			t.Errorf("%d wide: content width = %d, want %d", tc.w, got, tc.want)
		}
	}
	d := atSessionScreen(t, newFake(), 220, 35)
	lines := strings.Split(d.m.View(), "\n")
	if got := column(lines[2], "📋"); got != hubMargin {
		t.Errorf("first tab at column %d, want %d", got, hubMargin)
	}
	for _, l := range lines[4 : len(lines)-1] {
		if text := strings.TrimLeft(l, " "); text != "" {
			if lead := len(l) - len(text); lead != hubMargin {
				t.Errorf("first content line starts at column %d, want %d: %q", lead, hubMargin, l)
			}
			break
		}
	}
}

// Inactive tabs shrink to icon and number, then to the icon alone, when the names do not fit.
func TestTabStripShrinksOnNarrowTerminals(t *testing.T) {
	full, _ := tabStrip(0, 120)
	if !strings.Contains(full, "🏁 2 Results") || !strings.Contains(full, "👥 7 Teams") {
		t.Errorf("a 120-column strip should name every tab: %q", full)
	}
	mid, rule := tabStrip(1, 80)
	for _, line := range []string{mid, rule} {
		if got := lipgloss.Width(line); got != 80 {
			t.Errorf("strip row is %d columns wide, want 80: %q", got, line)
		}
	}
	if !strings.Contains(mid, "📋 1  ") || !strings.Contains(mid, "🏁 2 Results") || strings.Contains(mid, "Weather") {
		t.Errorf("an 80-column strip should keep only the active name: %q", mid)
	}
	if strings.Count(rule, "━") != lipgloss.Width("🏁 2 Results") {
		t.Errorf("red bar is %d long, want %d: %q", strings.Count(rule, "━"), lipgloss.Width("🏁 2 Results"), rule)
	}
	tight, rule := tabStrip(1, 40)
	if strings.Contains(tight, "1") || !strings.Contains(tight, "🏁 2 Results") || lipgloss.Width(tight) != 40 || lipgloss.Width(rule) != 40 {
		t.Errorf("a 40-column strip should be icons around the active tab: %q (%d)", tight, lipgloss.Width(tight))
	}
}

// The red bar sits under the active tab and nowhere else, and follows it as the view changes.
func TestTabBarFollowsTheActiveTab(t *testing.T) {
	d := atSessionScreen(t, newFake(), 140, 30)
	d.press("2")
	lines := strings.Split(d.m.View(), "\n")
	want := column(lines[2], "🏁 2 Results")
	if bar := column(lines[3], "━"); bar != want || strings.Count(lines[3], "━") != lipgloss.Width("🏁 2 Results") {
		t.Errorf("bar at %d (%d long), want under the active tab at %d:\n%s\n%s", bar, strings.Count(lines[3], "━"), want, lines[2], lines[3])
	}
	d.press("l")
	lines = strings.Split(d.m.View(), "\n")
	if bar, want := column(lines[3], "━"), column(lines[2], "⛅ 3 Weather"); bar != want {
		t.Errorf("bar at %d after l, want %d (under 3 Weather):\n%s\n%s", bar, want, lines[2], lines[3])
	}
	d.mustContain("SESSION AVERAGE", "↑↓/jk scroll", "esc back")
}

// On the session screen ←/→ and h/l switch views (stopping at the ends), Tab and shift+Tab cycle them with
// wrap-around, 1-7 jump, ↑/↓ and k/j scroll, and Esc and Backspace go back with the session still highlighted.
func TestSessionScreenKeys(t *testing.T) {
	d := atSessionScreen(t, longResults(), 100, 30)
	view := func() int { return int(d.m.tab) }

	d.press("right", "l")
	if view() != 2 {
		t.Errorf("right, l: view = %d, want 2", view())
	}
	d.press("left", "h", "h", "left")
	if view() != 0 || !d.m.inSession {
		t.Errorf("left, h, h, left: view=%d open=%v, want view 0 and still on the session screen", view(), d.m.inSession)
	}
	for range 10 {
		d.press("right")
	}
	if view() != len(hubTabInfo)-1 {
		t.Errorf("view = %d after many rights, want the last", view())
	}

	// tab and shift+tab cycle, wrapping at both ends
	d.press("tab")
	if view() != 0 {
		t.Errorf("tab from the last view: view = %d, want 0", view())
	}
	d.press("tab", "tab")
	if view() != 2 {
		t.Errorf("tab, tab: view = %d, want 2", view())
	}
	d.press("shift+tab", "shift+tab", "shift+tab")
	if view() != len(hubTabInfo)-1 {
		t.Errorf("shift+tab from the first view: view = %d, want the last", view())
	}
	if d.m.depth != 2 || d.m.lens != lensRaces {
		t.Errorf("tab moved the user: depth=%d lens=%d", d.m.depth, d.m.lens)
	}

	d.press("2")
	if view() != 1 {
		t.Errorf("2: view = %d, want 1", view())
	}
	d.press("down", "j")
	if d.m.scroll != 2 || view() != 1 {
		t.Errorf("down, j: scroll=%d view=%d, want scroll 2, view 1", d.m.scroll, view())
	}

	// esc and backspace go back to the sessions with the same one highlighted, and the view is kept for next time
	for _, k := range []string{"esc", "backspace"} {
		d := atSessionScreen(t, newFake(), 100, 30)
		before := d.m.sessionP.cur
		d.press("3", k)
		if d.m.inSession || d.m.depth != 2 || d.m.active() != colSessions {
			t.Errorf("%s: open=%v depth=%d, want the sessions column", k, d.m.inSession, d.m.depth)
		}
		if d.m.sessionP.cur != before || d.m.sessionP.cur != 1 {
			t.Errorf("%s: session cursor %d, want %d kept", k, d.m.sessionP.cur, before)
		}
		d.mustContain("SESSIONS", "▌🏁 Race", "Practice 1")
		d.mustNotContain("1 Info")
		d.press("enter")
		if d.m.tab != tabWeather || !d.m.inSession {
			t.Errorf("reopening: view=%d open=%v, want view 2", d.m.tab, d.m.inSession)
		}
	}

	// q and r still work there
	if _, cmd := d.m.Update(key("q")); cmd == nil || cmd() != tea.Quit() {
		t.Error("q did not quit from the session screen")
	}
	src := newFake()
	src.fail["Weather"] = errf("weather for Race: openf1: boom")
	d = atSessionScreen(t, src, 100, 30)
	d.press("3")
	d.mustContain("✗ load failed", "r retry")
	delete(src.fail, "Weather")
	d.press("r")
	d.mustContain("SESSION AVERAGE")
	d.mustNotContain("✗")
}

// Every arrow key has a vim twin that does exactly the same thing, on every screen:
// h is ←, j is ↓, k is ↑ and l is →.
func TestVimKeysTwinTheArrows(t *testing.T) {
	longSession := func(t *testing.T) *driver {
		d := atSessionScreen(t, longResults(), 120, 30)
		d.press("2")
		return d
	}
	screens := []struct {
		name  string
		setup func(*testing.T) *driver
	}{
		{"seasons", home},
		{"races", func(t *testing.T) *driver { return atRaces(t, newFake()) }},
		{"sessions", atSessions},
		{"session screen", longSession},
		{"teams", func(t *testing.T) *driver { d := home(t); d.press("tab", "enter"); return d }},
		{"drivers", func(t *testing.T) *driver { d := home(t); d.press("tab", "enter", "enter"); return d }},
	}
	pairs := [][2]string{{"left", "h"}, {"right", "l"}, {"up", "k"}, {"down", "j"}}
	for _, sc := range screens {
		for _, pair := range pairs {
			// from the screen as it opens, and again after one step down so ↑ and ← have somewhere to go
			for _, pre := range [][]string{nil, {"down", "down"}} {
				arrow, vim := sc.setup(t), sc.setup(t)
				arrow.press(pre...)
				vim.press(pre...)
				arrow.press(pair[0])
				vim.press(pair[1])
				a, v := arrow.m, vim.m
				if a.View() != v.View() || a.depth != v.depth || a.lens != v.lens || a.inSession != v.inSession ||
					a.tab != v.tab || a.scroll != v.scroll {
					t.Errorf("%s after %v: %q and %q end in different states\n%s\n--- vs ---\n%s",
						sc.name, pre, pair[0], pair[1], a.View(), v.View())
				}
			}
		}
	}
}

// The footer's right end shows the cursor on a list and the scroll position in the content.
func TestFooterStatus(t *testing.T) {
	d := home(t)
	d.mustContain("1 / ")
	d.press("enter", "down")
	d.mustContain("2 / 2")

	d = atSessionScreen(t, longResults(), 140, 30)
	d.press("2")
	d.mustContain("0%")
	d.press("j", "j", "j")
	d.mustNotContain(" 0%")
	d.mustContain("%")
}

// The teams branch drops a column to fit; the top bar must still name every earlier choice.
func TestTopBarKeepsTheTrailWhenColumnsHide(t *testing.T) {
	d := newDriver(t, newFake(), 74, 24)
	d.press("tab", "enter", "enter")
	d.mustContain("📅 " + itoa(d.m.seasons[0]) + " › 👥 Ferrari › 👤 Drivers")
	d.mustNotContain("SEASONS")
}

// The table pairs gold, silver and bronze with positions one to three, in results and in both standings.
func TestPodiumAccents(t *testing.T) {
	cols := []col{{"Pos", 3, true}, {"Driver", 8, false}}
	rows := [][]string{{"1", "A"}, {"2", "B"}, {"3", "C"}, {"4", "D"}, {"-", "E"}}
	lines := table(cols, rows, " ", true)
	if len(lines) != len(rows)+2 {
		t.Fatalf("%d lines, want header, rule and %d rows", len(lines), len(rows))
	}
	for pos, want := range map[string]lipgloss.Color{"1": colorGold, "2": colorSilver, "3": colorBronze} {
		got, ok := podiumColour(pos)
		if !ok || got != want {
			t.Errorf("podiumColour(%q) = %v, %v, want %v", pos, got, ok, want)
		}
	}
	for _, pos := range []string{"4", "-", "10", ""} {
		if _, ok := podiumColour(pos); ok {
			t.Errorf("podiumColour(%q) should have no accent", pos)
		}
	}
}

// column is the display column where sub starts in line, or -1.
func column(line, sub string) int {
	i := strings.Index(line, sub)
	if i < 0 {
		return -1
	}
	return lipgloss.Width(line[:i])
}
