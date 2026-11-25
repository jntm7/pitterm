package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jntm7/pitterm/f1"
)

// title is the name of a column, shown in capitals at its top.
func (m Model) title(id colID) string {
	switch id {
	case colSeasons:
		return "Seasons"
	case colRaces:
		return "Races"
	case colSessions:
		return "Sessions"
	case colTeams:
		return "Teams"
	case colDrivers:
		return "Drivers"
	}
	return "Details"
}

// column draws one column: its two header rows and h body rows, each exactly v.w wide.
func (m Model) column(v colView, h int) (label, underline string, body []string) {
	label, underline = columnHead(colIcons[v.id], m.title(v.id), v.w, v.role)
	body = m.body(v, h)
	for i := range body {
		body[i] = fit(body[i], v.w)
	}
	for len(body) < h {
		body = append(body, strings.Repeat(" ", v.w))
	}
	return label, underline, body[:h]
}

// body is the rows under a column header: a list, or for the driver card a page of text.
func (m Model) body(v colView, h int) []string {
	if v.id == colDetails {
		d, ok := m.curDriver()
		if !ok {
			return pad([]string{styleMuted.Render("No drivers found for this team.")})
		}
		return pad(driverDetailsLines(d, m.now()))
	}

	// every other column is a list; it may be replaced by a loading, error or empty message
	rows, p, state := m.list(v.id, v.w-1)
	if state != nil {
		return pad(state)
	}
	gap := 0
	if v.id == colSeasons {
		gap = 1 // a blank row between years gives the short seasons list some air
	}
	return renderList(rows, p, v.w, h, gap, v.role)
}

// pad indents text lines by one column, the same gap list rows leave for their marker.
func pad(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = " " + l
	}
	return out
}

// contentLines is what the session screen shows in w columns: a loading, error or empty message,
// or its page of text scrolled to the reader's place.
func (m Model) contentLines(w int) []string {
	info := hubTabInfo[m.tab]
	thing := strings.ToLower(info.label)
	if lines, handled := m.statusLines(m.content.st, m.content.err, thing, info.empty, w, m.content.render != nil); handled {
		return lines
	}
	lines := m.content.render(w)
	return lines[min(m.scroll, len(lines)):]
}

// list builds the rows of a list column for a text width w, the column's cursor, and a state message
// when a fetch is loading, failed or empty and there are no rows to draw.
func (m Model) list(id colID, w int) (rows []row, p picker, state []string) {
	switch id {
	case colSeasons:
		// years are indented 2 columns past the selection marker, for some room beside the divider
		for _, y := range m.seasons {
			rows = append(rows, row{text: "  " + strconv.Itoa(y)})
		}
		return rows, m.seasonP, nil

	case colRaces:
		for _, r := range m.races.items {
			rows = append(rows, row{text: raceRow(r, w)})
		}
		return rows, m.raceP, m.listState(m.races.st, m.races.err, fmt.Sprintf("races for %d", m.racesSeason), "No race data available yet.", w, len(rows))

	case colSessions:
		if m.sessionsMeeting == 0 {
			return nil, picker{}, []string{styleMuted.Render("Pick a race to see its sessions.")}
		}
		for _, s := range m.sessions.items {
			rows = append(rows, row{text: sessionRow(s, w)})
		}
		return rows, m.sessionP, m.listState(m.sessions.st, m.sessions.err, "sessions", "No session data available yet.", w, len(rows))

	case colTeams:
		for _, name := range m.teamNames() {
			rows = append(rows, row{text: name, hex: m.teamColour(name)})
		}
		return rows, m.teamP, m.listState(m.teams.st, m.teams.err, fmt.Sprintf("teams for %d", m.teamsSeason), "No team data available yet.", w, len(rows))
	}

	// drivers
	if m.driverTeam == "" {
		return nil, picker{}, []string{styleMuted.Render("Pick a team to see its drivers.")}
	}
	for _, d := range m.driversOf(m.driverTeam) {
		rows = append(rows, row{text: driverRow(d.Acronym, d.Number, d.FullName, w)})
	}
	if len(rows) == 0 {
		return nil, picker{}, []string{styleMuted.Render("No drivers found for this team.")}
	}
	return rows, m.driverP, nil
}

// listState is statusLines for a list: nil when there are rows to draw.
func (m Model) listState(st status, err error, thing, empty string, w, n int) []string {
	lines, handled := m.statusLines(st, err, thing, empty, w, n > 0)
	if !handled {
		return nil
	}
	return lines
}

// statusLines draws the loading, error or empty state of a fetch.
// A failure is a one-line "✗ Couldn't load <thing>" with the error text in grey below it.
// The data layer's errors already name what failed, so the error is shown as it is, never folded into the headline.
// handled is false when the data is there and the caller should draw it.
func (m Model) statusLines(st status, err error, thing, empty string, w int, hasData bool) (lines []string, handled bool) {
	switch {
	case st == loading:
		return []string{m.spin.View() + " " + styleMuted.Render("Loading…")}, true
	case st == failed:
		for _, l := range wrap("✗ Couldn't load "+thing, w) {
			lines = append(lines, styleError.Render(l))
		}
		for _, l := range wrap(err.Error(), w) {
			lines = append(lines, styleMuted.Render(l))
		}
		return append(lines, "", styleMuted.Render("Press r to retry")), true
	case st == loaded && !hasData:
		return []string{styleMuted.Render(empty)}, true
	case st == idle:
		return nil, true
	}
	return nil, false
}

// shortRace abbreviates "Grand Prix" to "GP" so race names fit narrower columns and the top bar.
func shortRace(name string) string {
	return strings.Replace(name, "Grand Prix", "GP", 1)
}

// raceRow shows a race in w columns, adding round, place and date as room allows.
// It starts with a space so, after the selection marker, the round sits 2 columns in from the divider.
func raceRow(r f1.Race, w int) string {
	return " " + raceText(r, w-1)
}

// raceText is a race row without its leading space.
func raceText(r f1.Race, w int) string {
	name := flag(r.Country) + " " + shortRace(r.Name)
	switch {
	case w < 22:
		return strings.TrimSuffix(name, " GP")
	case w >= 49:
		return fmt.Sprintf("R%02d  %s  %s  %s", r.Round, fit(name, 20), fit(r.Location, 14), dateOrTBD(r.Date, "Jan 02"))
	case w >= 40:
		return fmt.Sprintf("R%02d  %s  %s", r.Round, fit(name, min(w-14, 30)), dateOrTBD(r.Date, "Jan 02"))
	}
	return fmt.Sprintf("R%02d  %s", r.Round, name)
}

// sessionRow shows a session's icon and name, then its weekday and start time when there is room.
// The race row beside it already gives the date, so the weekday is enough to place the session.
func sessionRow(s f1.Session, w int) string {
	name := sessionIcon(s.Name) + " " + s.Name
	if w >= 31 {
		return fmt.Sprintf("%s  %s %s", fit(name, w-11), dateOrTBD(s.Start, "Mon"), timeOrDash(s.Start))
	}
	return name
}

// driverRow shows a driver in w columns: the code alone, then the number, then the full name.
func driverRow(code string, number int, name string, w int) string {
	switch {
	case w >= 26:
		return fmt.Sprintf("%s  %3d  %s", fit(code, 4), number, name)
	case w >= 12:
		return fmt.Sprintf("%s  %3d", fit(code, 4), number)
	}
	return code
}
