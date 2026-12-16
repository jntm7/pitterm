package tui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/jntm7/pitterm/f1"
)

// Everything in this file is pure: data and a width in, text lines out. That keeps it easy to test.

// col describes one table column: its header, its width and whether it is right-aligned.
type col struct {
	head  string
	w     int
	right bool
}

// medalW is the width of the medal slot that podium tables add after the position column.
const medalW = 2

// medalExtra is the width a podium table's medal slot and its separator add, for callers to
// take off the room they hand to flexible columns.
func medalExtra(sep string) int { return medalW + len(sep) }

// table draws a header (bold) with a dim rule under it, then the rows with every second row shaded.
// With podium set, the first column holds positions and 1, 2 and 3 get gold, silver and bronze accents,
// plus a medal in a fixed 2-column slot after the position (a blank slot on every other row, so columns line up).
func table(cols []col, rows [][]string, sep string, podium bool) []string {
	if podium {
		cols = append([]col{cols[0], {"", medalW, false}}, cols[1:]...)
	}
	cell := func(c col, s string) string {
		if c.right {
			return fitRight(s, c.w)
		}
		return fit(s, c.w)
	}

	// header and its rule share the exact width of the rows
	heads := make([]string, len(cols))
	width := len(sep) * (len(cols) - 1)
	for i, c := range cols {
		heads[i] = styleTableHdr.Render(cell(c, c.head))
		width += c.w
	}
	lines := []string{strings.Join(heads, sep), styleRule.Render(strings.Repeat("─", width))}

	for i, r := range rows {
		base := lipgloss.NewStyle()
		if i%2 == 1 {
			base = base.Background(colorZebra)
		}
		medal, isPodium := podiumColour(r[0])
		if podium {
			r = append([]string{r[0], podiumMedal(r[0])}, r[1:]...)
		}
		cells := make([]string, len(cols))
		for j, c := range cols {
			st := base
			if podium && isPodium && j == 0 {
				st = st.Foreground(medal).Bold(true)
			} else if podium && isPodium && j == 2 { // column 1 is the medal slot
				st = st.Bold(true)
			}
			cells[j] = st.Render(cell(c, r[j]))
		}
		lines = append(lines, strings.Join(cells, base.Render(sep)))
	}
	return lines
}

// podiumColour is the accent for a position cell of "1", "2" or "3".
func podiumColour(pos string) (lipgloss.Color, bool) {
	switch strings.TrimSpace(pos) {
	case "1":
		return colorGold, true
	case "2":
		return colorSilver, true
	case "3":
		return colorBronze, true
	}
	return "", false
}

// podiumMedal is the medal icon for a position cell of "1", "2" or "3", or "" for any other row.
func podiumMedal(pos string) string {
	switch strings.TrimSpace(pos) {
	case "1":
		return iconGold
	case "2":
		return iconSilver
	case "3":
		return iconBronze
	}
	return ""
}

// fact is one line of a label/value list. The icon is optional.
type fact struct{ icon, label, value string }

// kv lays out facts with the labels in grey and aligned in one column.
// When any fact has an icon, every line gets a 2-column icon slot (blank for facts without one),
// so labels and values stay aligned whether or not a line has an icon.
func kv(facts []fact) []string {
	keyW, withIcons := 0, false
	for _, f := range facts {
		keyW = max(keyW, lipgloss.Width(f.label))
		withIcons = withIcons || f.icon != ""
	}
	lines := make([]string, len(facts))
	for i, f := range facts {
		slot := ""
		if withIcons {
			slot = fit(f.icon, 2) + " "
		}
		lines[i] = slot + styleMuted.Render(fit(f.label, keyW)) + "  " + f.value
	}
	return lines
}

// sepFor picks the gap between table columns: wide when there is room, tight when there is not.
func sepFor(w int) string {
	if w >= 72 {
		return "  "
	}
	return " "
}

// flex splits avail columns between two flexible table columns, giving each at least min(4, half).
func flex(avail, maxA, maxB int) (int, int) {
	avail = max(avail, 8)
	a := min(maxA, avail*55/100)
	b := min(maxB, avail-a)
	return a, b
}

// localTime formats t in the user's time zone, or "N/A" when unknown.
func localTime(t time.Time, layout string) string {
	if t.IsZero() {
		return "N/A"
	}
	return t.Local().Format(layout)
}

// intro is the two-line heading above a table: a bold title, then a grey detail line and a blank row.
func intro(title, detail string) []string {
	return []string{styleHead.Render(title), styleMuted.Render(detail), ""}
}

// sessionInfoLines is the Session Info tab: icons mark the location and the start and end times.
func sessionInfoLines(race f1.Race, s f1.Session) []string {
	return append(intro(orNA(race.Name), fmt.Sprintf("%d · Round %d · %s", race.Season, race.Round, s.Name)), kv([]fact{
		{"", "Session", s.Name},
		{"", "Grand Prix", orNA(race.Name)},
		{iconPin, "Location", orNA(race.Location)},
		{"", "Season", strconv.Itoa(race.Season)},
		{"", "Round", strconv.Itoa(race.Round)},
		{iconStart, "Start", localTime(s.Start, "2006-01-02 15:04 -07:00")},
		{iconFlag, "End", localTime(s.End, "2006-01-02 15:04 -07:00")},
	})...)
}

// orNA returns s, or "N/A" when it is blank.
func orNA(s string) string {
	if strings.TrimSpace(s) == "" {
		return "N/A"
	}
	return s
}

// formatPoints prints points without a trailing ".0" (25, 12.5).
func formatPoints(p float64) string {
	return strconv.FormatFloat(p, 'f', -1, 64)
}

// formatPosition prints a classified position, or "-" when the driver has none.
func formatPosition(p int) string {
	if p <= 0 {
		return "-"
	}
	return strconv.Itoa(p)
}

// resultsLines is the Race Results tab: Pos, Driver, Team, Laps, Gap/Status, Pts, with medals for the podium.
func resultsLines(race f1.Race, s f1.Session, rows []f1.Result, w int) []string {
	const posW, lapsW, gapW, ptsW = 3, 4, 10, 5
	sep := sepFor(w)
	driverW, teamW := flex(w-(posW+lapsW+gapW+ptsW)-5*len(sep)-medalExtra(sep), 22, 20)

	var body [][]string
	for _, r := range rows {
		gap := r.Status
		switch {
		case gap != "":
		case r.GapToLeader != "":
			gap = r.GapToLeader
		case r.Position == 1:
			gap = "Leader"
		}
		body = append(body, []string{
			formatPosition(r.Position), r.DriverName, r.TeamName,
			strconv.Itoa(r.Laps), gap, formatPoints(r.Points),
		})
	}
	return append(intro(orNA(race.Name), fmt.Sprintf("%d · Round %d · %s results", race.Season, race.Round, s.Name)), table([]col{
		{"Pos", posW, true}, {"Driver", driverW, false}, {"Team", teamW, false},
		{"Laps", lapsW, true}, {"Gap/Status", gapW, false}, {"Pts", ptsW, true},
	}, body, sep, true)...)
}

// driverStandingsLines is the Driver Standings tab.
func driverStandingsLines(race f1.Race, rows []f1.DriverStanding, w int) []string {
	const posW, ptsW = 3, 6
	sep := sepFor(w)
	driverW, teamW := flex(w-(posW+ptsW)-3*len(sep)-medalExtra(sep), 22, 22)

	var body [][]string
	for _, r := range rows {
		body = append(body, []string{formatPosition(r.Position), r.DriverName, r.TeamName, formatPoints(r.Points)})
	}
	return append(intro("Driver Championship", fmt.Sprintf("%d · after %s", race.Season, orNA(race.Name))), table([]col{
		{"Pos", posW, true}, {"Driver", driverW, false}, {"Team", teamW, false}, {"Points", ptsW, true},
	}, body, sep, true)...)
}

// constructorStandingsLines is the Constructor Standings tab.
func constructorStandingsLines(race f1.Race, rows []f1.ConstructorStanding, w int) []string {
	const posW, ptsW = 3, 6
	sep := sepFor(w)
	teamW := min(28, max(w-(posW+ptsW)-2*len(sep)-medalExtra(sep), 8))

	var body [][]string
	for _, r := range rows {
		body = append(body, []string{formatPosition(r.Position), r.TeamName, formatPoints(r.Points)})
	}
	return append(intro("Constructor Championship", fmt.Sprintf("%d · after %s", race.Season, orNA(race.Name))), table([]col{
		{"Pos", posW, true}, {"Team", teamW, false}, {"Points", ptsW, true},
	}, body, sep, true)...)
}

// weatherLines is the Weather tab: averages over the session plus the latest reading.
// A flame marks track temperature; rain or dry-weather icons mark the rain lines.
func weatherLines(samples []f1.WeatherSample) []string {
	var air, track float64
	rainy := 0
	latest := samples[0]
	for _, s := range samples {
		air += s.AirTemperature
		track += s.TrackTemperature
		if s.Rainfall {
			rainy++
		}
		if s.Time.After(latest.Time) {
			latest = s
		}
	}
	n := float64(len(samples))
	rain := "No"
	if latest.Rainfall {
		rain = "Yes"
	}
	// rain icon when any sample was wet (first block) or the latest reading is wet (second block), else dry icon
	rainySamplesIcon, rainfallIcon := iconDry, iconDry
	if rainy > 0 {
		rainySamplesIcon = iconRain
	}
	if latest.Rainfall {
		rainfallIcon = iconRain
	}
	lines := []string{styleSubhead.Render("SESSION AVERAGE")}
	lines = append(lines, kv([]fact{
		{iconAir, "Air", fmt.Sprintf("%.1f °C", air/n)},
		{iconFlag, "Track", fmt.Sprintf("%.1f °C", track/n)},
		{rainySamplesIcon, "Rainy samples", fmt.Sprintf("%d of %d", rainy, len(samples))},
	})...)
	lines = append(lines, "", styleSubhead.Render("LATEST READING"))
	return append(lines, kv([]fact{
		{iconClock, "Time", localTime(latest.Time, "2006-01-02 15:04")},
		{iconAir, "Air", fmt.Sprintf("%.1f °C", latest.AirTemperature)},
		{iconFlag, "Track", fmt.Sprintf("%.1f °C", latest.TrackTemperature)},
		{rainfallIcon, "Rainfall", rain},
	})...)
}

// pitStopLines is the Pit Stops tab: total, the fastest stop, then stops per driver.
// A wrench marks the total and a lightning bolt marks the fastest stop (only when there is one).
func pitStopLines(stops []f1.PitStop, w int) []string {
	type tally struct {
		number, count int
		name, team    string
	}
	byDriver := map[int]*tally{}
	var fastest *f1.PitStop
	for i, p := range stops {
		t := byDriver[p.DriverNumber]
		if t == nil {
			t = &tally{number: p.DriverNumber}
			byDriver[p.DriverNumber] = t
		}
		t.count++
		if t.name == "" {
			t.name = p.DriverName
		}
		if t.team == "" {
			t.team = p.TeamName
		}
		if p.Duration > 0 && (fastest == nil || p.Duration < fastest.Duration) {
			fastest = &stops[i]
		}
	}
	tallies := make([]*tally, 0, len(byDriver))
	for _, t := range byDriver {
		tallies = append(tallies, t)
	}
	sort.Slice(tallies, func(i, j int) bool {
		if tallies[i].count != tallies[j].count {
			return tallies[i].count > tallies[j].count
		}
		return tallies[i].number < tallies[j].number
	})

	fastestText, fastestIcon := "N/A", ""
	if fastest != nil {
		fastestIcon = iconFastest
		name := fastest.DriverName
		if strings.TrimSpace(name) == "" {
			name = "Unknown Driver"
		}
		fastestText = fmt.Sprintf("%s — %.3fs", name, fastest.Duration)
	}
	lines := kv([]fact{
		{iconWrench, "Total pit events", strconv.Itoa(len(stops))},
		{fastestIcon, "Fastest pit", fastestText},
	})

	const countW = 5
	sep := sepFor(w)
	nameW, teamW := flex(w-countW-2*len(sep), 22, 20)
	var body [][]string
	for _, t := range tallies {
		body = append(body, []string{orUnknown(t.name), orUnknown(t.team), strconv.Itoa(t.count)})
	}
	lines = append(lines, "", styleSubhead.Render("STOPS BY DRIVER"))
	return append(lines, table([]col{
		{"Driver", nameW, false}, {"Team", teamW, false}, {"Stops", countW, true},
	}, body, sep, false)...)
}

// orUnknown returns s, or "Unknown" when it is blank.
func orUnknown(s string) string {
	if strings.TrimSpace(s) == "" {
		return "Unknown"
	}
	return s
}

// teamsDriversLines is the Teams & Drivers tab: each team with a swatch in its colour, then its drivers.
func teamsDriversLines(race f1.Race, drivers []f1.Driver, w int) []string {
	byTeam := map[string][]f1.Driver{}
	var teams []string
	for _, d := range drivers {
		if _, ok := byTeam[d.TeamName]; !ok {
			teams = append(teams, d.TeamName)
		}
		byTeam[d.TeamName] = append(byTeam[d.TeamName], d)
	}
	sort.Slice(teams, func(i, j int) bool { return strings.ToLower(teams[i]) < strings.ToLower(teams[j]) })

	nameW := max(min(24, w-12), 8)
	lines := intro(orNA(race.Name), fmt.Sprintf("%d · %d teams", race.Season, len(teams)))
	for _, team := range teams {
		members := byTeam[team]
		lines = append(lines, swatch(members[0].TeamColour)+" "+styleHead.Render(team))
		for _, d := range members {
			lines = append(lines, fmt.Sprintf("  %s  %s  %s", styleMuted.Render(fmt.Sprintf("%3d", d.Number)), fit(d.Acronym, 4), fit(d.FullName, nameW)))
		}
		lines = append(lines, "")
	}
	return lines
}

// swatch is a ■ in the team's colour; it falls back to grey when the colour is missing or malformed.
func swatch(hex string) string {
	c, ok := parseHex(hex)
	if !ok {
		return styleMuted.Render("■")
	}
	return lipgloss.NewStyle().Foreground(c).Render("■")
}

// driverDetailsLines is the driver card: the name with the team colour, then one labelled fact per line.
// A globe marks nationality and a cake marks the birth date.
func driverDetailsLines(d f1.Driver, now time.Time) []string {
	dob, age := "N/A", "N/A"
	if !d.DateOfBirth.IsZero() {
		dob = d.DateOfBirth.Format("2006-01-02")
		age = strconv.Itoa(ageOn(d.DateOfBirth, now))
	}
	head := swatch(d.TeamColour) + " " + styleHead.Render(d.FullName)
	sub := styleMuted.Render(fmt.Sprintf("#%d · %s", d.Number, orNA(d.Acronym)))
	return append([]string{head, sub, ""}, kv([]fact{
		{"", "Team", orNA(d.TeamName)},
		{iconWorld, "Nationality", orNA(d.Nationality)},
		{iconBirthday, "Born", dob},
		{"", "Age", age},
		{"", "Number", strconv.Itoa(d.Number)},
		{"", "Code", orNA(d.Acronym)},
	})...)
}

// ageOn is the whole years between dob and now.
func ageOn(dob, now time.Time) int {
	age := now.Year() - dob.Year()
	if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}
	return age
}
