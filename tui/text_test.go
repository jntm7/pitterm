package tui

import (
	"strconv"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"github.com/jntm7/pitterm/f1"
)

func itoa(n int) string { return strconv.Itoa(n) }

func tea_size(w, h int) tea.Msg { return tea.WindowSizeMsg{Width: w, Height: h} }

func TestFit(t *testing.T) {
	tests := []struct {
		name string
		in   string
		w    int
		want string
	}{
		{"short pads", "Max", 6, "Max   "},
		{"exact", "Lando", 5, "Lando"},
		{"long truncates with ellipsis", "Nico HÜLKENBERG", 8, "Nico HÜ…"},
		{"accents count as one column", "Sergio PÉREZ", 12, "Sergio PÉREZ"},
		{"accents truncated by cells not bytes", "Kimi Räikkönen", 10, "Kimi Räik…"},
		{"wide glyphs count two", "角田裕毅", 5, "角田…"},
		{"zero width", "x", 0, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := fit(tc.in, tc.w)
			if tc.w > 0 && lipgloss.Width(got) != tc.w {
				t.Errorf("fit(%q, %d) = %q is %d columns, want %d", tc.in, tc.w, got, lipgloss.Width(got), tc.w)
			}
			if strings.TrimRight(got, " ") != strings.TrimRight(tc.want, " ") {
				t.Errorf("fit(%q, %d) = %q, want %q", tc.in, tc.w, got, tc.want)
			}
		})
	}
	if got := fitRight("12.5", 6); got != "  12.5" {
		t.Errorf("fitRight = %q", got)
	}
}

// TestTablesAlignWithAccents checks every table row is as wide as its header, whatever the driver names.
func TestTablesAlignWithAccents(t *testing.T) {
	results := []f1.Result{
		{Position: 1, DriverName: "Sergio PÉREZ", TeamName: "Red Bull Racing", Laps: 71, Points: 25},
		{Position: 2, DriverName: "Nico HÜLKENBERG", TeamName: "Haas F1 Team", Laps: 71, Points: 18, GapToLeader: "+1 LAP"},
		{DriverName: "Kimi RÄIKKÖNEN", TeamName: "Alfa Romeo Racing Orlen", Laps: 3, Status: "DNF"},
		{Position: 4, DriverName: "Zhou GUANYU 周冠宇 (Alfa)", TeamName: "Kick Sauber", Laps: 71, Points: 12.5},
	}
	for _, w := range []int{36, 48, 70, 87} {
		lines := resultsLines(f1.Race{Season: 2024, Name: "Bahrain Grand Prix"}, f1.Session{Name: "Race"}, results, w)

		// every line from the header down is part of the table
		start := -1
		for i, l := range lines {
			if strings.Contains(l, "Pos") {
				start = i
				break
			}
		}
		if start < 0 {
			t.Fatalf("w=%d: no header row", w)
		}
		table := lines[start:]
		if len(table) != len(results)+2 {
			t.Fatalf("w=%d: %d table lines, want %d", w, len(table), len(results)+2)
		}
		for _, l := range table {
			if lipgloss.Width(l) != lipgloss.Width(table[0]) {
				t.Errorf("w=%d: uneven table widths: %d vs %d (%q)", w, lipgloss.Width(l), lipgloss.Width(table[0]), l)
			}
		}
	}
}

func TestResultsColumns(t *testing.T) {
	lines := strings.Join(resultsLines(f1.Race{Season: 2024, Name: "Bahrain Grand Prix"}, f1.Session{Name: "Race"}, newFake().results, 100), "\n")
	for _, want := range []string{"Pos", "Driver", "Team", "Laps", "Gap/Status", "Pts", "Leader", "+22.457s", "DNF", "25"} {
		if !strings.Contains(lines, want) {
			t.Errorf("results table missing %q:\n%s", want, lines)
		}
	}
}

func TestStandingsTitles(t *testing.T) {
	race := f1.Race{Season: 2024, Name: "Bahrain Grand Prix"}
	for name, lines := range map[string][]string{
		"drivers":      driverStandingsLines(race, newFake().driverStands, 80),
		"constructors": constructorStandingsLines(race, newFake().conStands, 80),
	} {
		if !strings.Contains(strings.Join(lines, "\n"), "after Bahrain Grand Prix") {
			t.Errorf("%s standings missing the After line", name)
		}
	}
}

func TestSwatch(t *testing.T) {
	for _, hex := range []string{"3671c6", "#e80020", "", "zzzzzz", "fff"} {
		if got := swatch(hex); !strings.Contains(got, "■") {
			t.Errorf("swatch(%q) = %q has no ■", hex, got)
		}
	}
}

func TestAgeOn(t *testing.T) {
	dob := mustDate(1997, 9, 30)
	tests := []struct {
		now  string
		want int
	}{{"2024-09-29", 26}, {"2024-09-30", 27}, {"2025-01-01", 27}}
	for _, tc := range tests {
		if got := ageOn(dob, mustParse(tc.now)); got != tc.want {
			t.Errorf("ageOn at %s = %d, want %d", tc.now, got, tc.want)
		}
	}
}

// contentIcons lists every icon used on content lines.
var contentIcons = []string{
	iconFastest, iconRain, iconDry, iconAir, iconClock, iconFlag, iconStart, iconPin,
	iconWrench, iconWorld, iconBirthday, iconGold, iconSilver, iconBronze,
}

// lineWith returns the first line containing want, failing the test when there is none.
func lineWith(t *testing.T, lines []string, want string) string {
	t.Helper()
	for _, l := range lines {
		if strings.Contains(l, want) {
			return l
		}
	}
	t.Fatalf("no line contains %q:\n%s", want, strings.Join(lines, "\n"))
	return ""
}

// TestIconsAreTwoColumns checks each icon is 2 columns wide by both width libraries and has no U+FE0F.
func TestIconsAreTwoColumns(t *testing.T) {
	for _, ic := range contentIcons {
		if got := lipgloss.Width(ic); got != 2 {
			t.Errorf("lipgloss.Width(%q) = %d, want 2", ic, got)
		}
		if got := runewidth.StringWidth(ic); got != 2 {
			t.Errorf("runewidth.StringWidth(%q) = %d, want 2", ic, got)
		}
		if strings.ContainsRune(ic, '\uFE0F') {
			t.Errorf("icon %q contains U+FE0F", ic)
		}
	}
}

// allContentLines renders every content builder at width w, for checks that cover all views.
func allContentLines(w int) map[string][]string {
	f := newFake()
	race := f.races[0]
	return map[string][]string{
		"session info": sessionInfoLines(race, f.sessions[1]),
		"results":      resultsLines(race, f1.Session{Name: "Race"}, f.results, w),
		"drivers":      driverStandingsLines(race, f.driverStands, w),
		"constructors": constructorStandingsLines(race, f.conStands, w),
		"weather":      weatherLines(f.weather),
		"pit stops":    pitStopLines(f.pits, w),
		"teams":        teamsDriversLines(race, f.drivers, w),
		"driver card":  driverDetailsLines(f.drivers[0], mustParse("2024-09-29")),
	}
}

// TestNoVariationSelectorInContent checks no rendered content line contains U+FE0F.
func TestNoVariationSelectorInContent(t *testing.T) {
	for _, w := range []int{70, 100} {
		for name, lines := range allContentLines(w) {
			for _, l := range lines {
				if strings.ContainsRune(l, '\uFE0F') {
					t.Errorf("%s at w=%d: line has U+FE0F: %q", name, w, l)
				}
			}
		}
	}
}

func TestSessionInfoIcons(t *testing.T) {
	f := newFake()
	lines := sessionInfoLines(f.races[0], f.sessions[1])
	for label, icon := range map[string]string{"Location": iconPin, "Start": iconStart, "End": iconFlag} {
		if l := lineWith(t, lines, label); !strings.Contains(l, icon) {
			t.Errorf("%s line %q missing %s", label, l, icon)
		}
	}
	// lines without an icon keep a blank slot, so every label starts in the same column
	if l := lineWith(t, lines, "Season"); !strings.HasPrefix(l, "   ") {
		t.Errorf("Season line %q should start with a blank icon slot", l)
	}
}

func TestWeatherIcons(t *testing.T) {
	f := newFake() // two samples, the latest one wet
	lines := weatherLines(f.weather)
	for _, label := range []string{"Rainy samples", "Rainfall"} {
		if l := lineWith(t, lines, label); !strings.Contains(l, iconRain) || strings.Contains(l, iconDry) {
			t.Errorf("%s line %q should have only the rain icon", label, l)
		}
	}
	if n := strings.Count(strings.Join(lines, "\n"), iconFlag); n != 2 {
		t.Errorf("want the chequered flag on both Track lines, got %d", n)
	}

	dry := weatherLines([]f1.WeatherSample{{Time: f.weather[0].Time, AirTemperature: 20, TrackTemperature: 30}})
	for _, label := range []string{"Rainy samples", "Rainfall"} {
		if l := lineWith(t, dry, label); !strings.Contains(l, iconDry) || strings.Contains(l, iconRain) {
			t.Errorf("dry %s line %q should have only the dry icon", label, l)
		}
	}
}

func TestPitStopIcons(t *testing.T) {
	f := newFake()
	lines := pitStopLines(f.pits, 80)
	if l := lineWith(t, lines, "Total pit events"); !strings.Contains(l, iconWrench) {
		t.Errorf("total line %q missing %s", l, iconWrench)
	}
	if l := lineWith(t, lines, "Fastest pit"); !strings.Contains(l, iconFastest) {
		t.Errorf("fastest line %q missing %s", l, iconFastest)
	}

	// no stop has a duration: nothing is fastest, so no bolt
	untimed := pitStopLines([]f1.PitStop{{DriverNumber: 1, DriverName: "Max VERSTAPPEN", TeamName: "Red Bull Racing"}}, 80)
	if l := lineWith(t, untimed, "Fastest pit"); strings.Contains(l, iconFastest) {
		t.Errorf("untimed fastest line %q should have no bolt", l)
	}
}

func TestDriverCardIcons(t *testing.T) {
	f := newFake()
	lines := driverDetailsLines(f.drivers[0], mustParse("2024-09-29"))
	if l := lineWith(t, lines, "Nationality"); !strings.Contains(l, iconWorld) {
		t.Errorf("nationality line %q missing %s", l, iconWorld)
	}
	if l := lineWith(t, lines, "Born"); !strings.Contains(l, iconBirthday) {
		t.Errorf("born line %q missing %s", l, iconBirthday)
	}
	if l := lineWith(t, lines, "Code"); strings.ContainsAny(l, iconWorld+iconBirthday) {
		t.Errorf("code line %q should have no icon", l)
	}
}

// podiumRows has accented names on the podium and a row without a position, so some rows have medals and some do not.
var podiumRows = []f1.Result{
	{Position: 1, DriverName: "Sergio PÉREZ", TeamName: "Red Bull Racing", Laps: 71, Points: 25},
	{Position: 2, DriverName: "Nico HÜLKENBERG", TeamName: "Haas F1 Team", Laps: 71, Points: 18, GapToLeader: "+1 LAP"},
	{Position: 3, DriverName: "Kimi RÄIKKÖNEN", TeamName: "Alfa Romeo Racing Orlen", Laps: 71, Points: 15},
	{Position: 4, DriverName: "Max VERSTAPPEN", TeamName: "Red Bull Racing", Laps: 71, Points: 12},
	{DriverName: "Lando NORRIS", TeamName: "McLaren", Laps: 3, Status: "DNF"},
}

// checkPodiumTable checks medals sit on the first three rows, every row has the same width as the header,
// and the driver name starts in the same column on every row.
func checkPodiumTable(t *testing.T, name string, table []string, names []string, medals []string) {
	t.Helper()
	rows := table[2:] // skip the header and its rule
	if len(rows) != len(names) {
		t.Fatalf("%s: %d rows, want %d", name, len(rows), len(names))
	}
	nameCol := -1
	for i, row := range rows {
		if got := lipgloss.Width(row); got != lipgloss.Width(table[0]) {
			t.Errorf("%s row %d: width %d, want %d (%q)", name, i, got, lipgloss.Width(table[0]), row)
		}
		at := strings.Index(row, names[i])
		if at < 0 {
			t.Fatalf("%s row %d: %q not found in %q", name, i, names[i], row)
		}
		if col := lipgloss.Width(row[:at]); nameCol < 0 {
			nameCol = col
		} else if col != nameCol {
			t.Errorf("%s row %d: name starts at column %d, want %d", name, i, col, nameCol)
		}
		for _, m := range []string{iconGold, iconSilver, iconBronze} {
			want := i < len(medals) && medals[i] == m
			if got := strings.Contains(row, m); got != want {
				t.Errorf("%s row %d: contains %s = %v, want %v (%q)", name, i, m, got, want, row)
			}
		}
	}
}

func TestPodiumMedalsAlign(t *testing.T) {
	race := f1.Race{Season: 2024, Name: "Bahrain Grand Prix"}
	medals := []string{iconGold, iconSilver, iconBronze}
	names := []string{"Sergio PÉREZ", "Nico HÜLKENBERG", "Kimi RÄIKKÖNEN", "Max VERSTAPPEN", "Lando NORRIS"}

	var driverStands []f1.DriverStanding
	var conStands []f1.ConstructorStanding
	for i, r := range podiumRows[:4] {
		driverStands = append(driverStands, f1.DriverStanding{Position: i + 1, DriverName: r.DriverName, TeamName: r.TeamName, Points: r.Points})
		conStands = append(conStands, f1.ConstructorStanding{Position: i + 1, TeamName: r.TeamName, Points: r.Points})
	}

	for _, w := range []int{70, 100} {
		results := resultsLines(race, f1.Session{Name: "Race"}, podiumRows, w)
		checkPodiumTable(t, "results", results[3:], names, medals)

		drivers := driverStandingsLines(race, driverStands, w)
		checkPodiumTable(t, "drivers", drivers[3:], names[:4], medals)

		cons := constructorStandingsLines(race, conStands, w)
		teams := []string{"Red Bull Racing", "Haas F1 Team", "Alfa Romeo Racing Orlen", "Red Bull Racing"}
		checkPodiumTable(t, "constructors", cons[3:], teams, medals)
	}
}
