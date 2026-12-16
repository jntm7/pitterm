package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	minWidth, minHeight = 60, 20
	chromeRows          = 5 // top bar, rule, column labels, label underline, footer

	// the session screen: the content sits hubMargin columns in from the left edge, under the tab strip's
	// first tab, and never grows wider than maxContentWidth however wide the terminal is
	hubMargin       = 2
	maxContentWidth = 120
)

// colView is one column on screen: which column, how wide, and how it is shown.
type colView struct {
	id   colID
	w    int
	role role
}

// bodyHeight is how many rows the columns can show under their header.
func (m Model) bodyHeight() int {
	if m.height == 0 {
		return 10
	}
	return max(m.height-chromeRows, 1)
}

// View draws the whole screen: top bar and rule, the columns (or the session screen), then the footer.
func (m Model) View() string {
	if m.width == 0 {
		return ""
	}
	if m.width < minWidth || m.height < minHeight {
		msg := fmt.Sprintf("Terminal too small (%dx%d).\nPitTerm needs at least %dx%d.", m.width, m.height, minWidth, minHeight)
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, msg)
	}
	head, underline, body := m.columnsScreen(m.bodyHeight())
	if m.inSession {
		head, underline, body = m.sessionScreen(m.bodyHeight())
	}
	rows := []string{m.topBar(), styleRule.Render(strings.Repeat("─", m.width)), head, underline}
	rows = append(rows, body...)
	return strings.Join(append(rows, m.footer()), "\n")
}

// columnsScreen draws every visible column and stitches them together row by row with thin rules between.
// Every row is padded to the full terminal width.
func (m Model) columnsScreen(h int) (head, underline string, body []string) {
	var heads, unders []string
	body = make([]string, h)
	cells := make([][]string, h)
	for _, v := range m.layout() {
		label, under, rows := m.column(v, h)
		heads, unders = append(heads, label), append(unders, under)
		for i := range cells {
			cells[i] = append(cells[i], rows[i])
		}
	}
	join := func(parts []string) string { return fit(strings.Join(parts, styleRule.Render("│")), m.width) }
	for i := range body {
		body[i] = join(cells[i])
	}
	return join(heads), join(unders), body
}

// sessionScreen draws the session screen: the tab strip across the top, then the content below it.
// The content is left-aligned under the first tab and capped at maxContentWidth.
func (m Model) sessionScreen(h int) (head, underline string, body []string) {
	head, underline = tabStrip(int(m.tab), m.width)
	margin := strings.Repeat(" ", hubMargin)
	lines := m.contentLines(m.contentWidth())
	body = make([]string, h)
	for i := range body {
		line := ""
		if i < len(lines) {
			line = margin + lines[i]
		}
		body[i] = fit(line, m.width)
	}
	return head, underline, body
}

// colSizes is how wide a column likes to be and the least it can be squeezed to while staying readable.
// Seasons are narrow, races are the widest (round, name, place and date), sessions need a name, date and time.
func colSizes(id colID) (natural, least int) {
	switch id {
	case colSeasons:
		return 18, 11 // 11 still fits the "📅 SEASONS" header
	case colRaces:
		return 53, 27 // a full row is 50 wide, plus the selection marker and 2 columns of breathing room
	case colSessions:
		return 32, 20
	case colTeams:
		return 28, 17
	case colDrivers:
		return 34, 26
	}
	return 33, 22 // the driver card
}

// fitWidths gives each of ids a width for a terminal total columns wide. Every column starts at its natural width.
// If that is too wide, columns shrink one after another from the left, each down to its minimum, until the row fits;
// ok is false when even the minimums do not. If there is room to spare, the driver card (always last) takes it,
// and any other column simply leaves it blank. Nothing here looks at where the keys are, so widths never change
// when focus moves.
func fitWidths(ids []colID, total int) (widths []int, ok bool) {
	used := len(ids) - 1 // the rules between columns count too
	for _, id := range ids {
		w, _ := colSizes(id)
		widths = append(widths, w)
		used += w
	}
	for i, id := range ids {
		_, least := colSizes(id)
		cut := max(min(widths[i]-least, used-total), 0)
		widths[i] -= cut
		used -= cut
	}
	if last := len(ids) - 1; used < total && ids[last] == colDetails {
		widths[last] += total - used
		used = total
	}
	return widths, used <= total
}

// layout picks the visible columns and their widths. The widths come from the terminal width alone: the races
// branch always shows Seasons, Races and Sessions, and the teams branch sizes all four of its columns and shows the
// ones up to one past the active column. Only a teams terminal under 80 columns, too narrow even for the minimums,
// falls back to sizing just the visible columns and hiding the oldest ones; the top bar still names them.
func (m Model) layout() []colView {
	path := m.path()
	last := len(path) - 1
	if m.lens == lensTeams {
		last = min(m.depth+1, last)
	}

	start, widths := 0, []int(nil)
	if full, ok := fitWidths(path, m.width); ok {
		widths = full[:last+1]
	} else {
		for ; ; start++ {
			var ok bool
			if widths, ok = fitWidths(path[start:last+1], m.width); ok || start >= m.depth {
				break
			}
		}
	}

	var views []colView
	for i, id := range path[start : last+1] {
		r := rolePreview
		switch col := start + i; {
		case col < m.depth:
			r = roleAncestor
		case col == m.depth:
			r = roleActive
		}
		views = append(views, colView{id: id, w: widths[i], role: r})
	}
	return views
}

// contentWidth is how many columns the session content can fill: the screen between margins, capped.
func (m Model) contentWidth() int {
	if m.width == 0 {
		return 80
	}
	return max(min(m.width-2*hubMargin, maxContentWidth), 1)
}

// topBar is the racing car, the app name, a chequered flag and the path to where the user is, in one line.
// Every width is measured with lipgloss.Width, so each emoji counts as the two columns it takes.
func (m Model) topBar() string {
	left := " " + styleAppName.Render("PITTERM") + styleCrumbSep.Render("  │  ")
	crumbs := m.crumbs()
	room := m.width - 3 - lipgloss.Width(left)

	// the author credit sits at the right edge, but only while the whole path still fits beside it
	credit := styleHeart.Render("♥") + styleCrumb.Render(" @jntm7")
	if gap := m.width - lipgloss.Width(left) - crumbsWidth(crumbs) - lipgloss.Width(credit) - 1; gap >= 2 {
		return left + renderCrumbs(crumbs) + strings.Repeat(" ", gap) + credit + " "
	}

	// show as much of the path as fits, dropping the oldest parts first
	prefix := ""
	for len(crumbs) > 1 && crumbsWidth(crumbs)+lipgloss.Width(prefix) > room {
		crumbs = crumbs[1:]
		prefix = "… › "
	}
	path := renderCrumbs(crumbs)
	if prefix != "" {
		path = styleCrumb.Render("…") + styleCrumbSep.Render(" › ") + path
	}
	return left + clip(path, room)
}

// crumbs names the path, each part led by its column's icon: the row chosen in every column before the active one,
// then the active column's title.
// On the session screen the path ends at the session; the tab strip already names the view.
func (m Model) crumbs() []string {
	path, depth := m.path(), m.depth
	if m.inSession {
		depth = len(path)
	}
	var out []string
	for _, id := range path[:depth] {
		out = append(out, colIcons[id]+" "+m.chosen(id))
	}
	if depth < len(path) {
		id := path[depth]
		out = append(out, colIcons[id]+" "+m.title(id))
	}
	return out
}

// chosen is the label of the highlighted row of a column.
func (m Model) chosen(id colID) string {
	switch id {
	case colSeasons:
		return strconv.Itoa(m.season())
	case colRaces:
		r, _ := m.curRace()
		return shortRace(r.Name)
	case colSessions:
		s, _ := m.curSession()
		return s.Name
	case colTeams:
		name, _ := m.curTeam()
		return name
	}
	return ""
}

// renderCrumbs joins path parts with dim chevrons; the last part is bold white.
func renderCrumbs(crumbs []string) string {
	parts := make([]string, len(crumbs))
	for i, c := range crumbs {
		parts[i] = styleCrumb.Render(c)
		if i == len(crumbs)-1 {
			parts[i] = styleCrumbLast.Render(c)
		}
	}
	return strings.Join(parts, styleCrumbSep.Render(" › "))
}

// crumbsWidth is the display width of the path before styling is counted.
func crumbsWidth(crumbs []string) int {
	return lipgloss.Width(strings.Join(crumbs, " › "))
}

// footer is one dim line: key hints on the left, the status right-aligned.
// When the hints are too wide, those just before quit are dropped so quit always shows.
func (m Model) footer() string {
	status := m.status()
	room := m.width - 2 - lipgloss.Width(status) - 2

	hints := m.hints()
	bar := func(items [][2]string) string {
		parts := make([]string, len(items))
		for i, s := range items {
			parts[i] = styleKey.Render(s[0]) + " " + styleHint.Render(s[1])
		}
		return strings.Join(parts, styleHint.Render("   "))
	}
	line := bar(hints)
	for lipgloss.Width(line) > room && len(hints) > 2 {
		hints = append(hints[:len(hints)-2], hints[len(hints)-1])
		line = bar(hints)
	}
	gap := max(m.width-2-lipgloss.Width(line)-lipgloss.Width(status), 1)
	return clip(" "+line+strings.Repeat(" ", gap)+status, m.width)
}

// hints lists the key hints for the active column. The least important come last, just before quit,
// because those are dropped first when the line is too wide. Retry shows, first, only while something has failed.
func (m Model) hints() [][2]string {
	var h [][2]string
	if m.inSession {
		h = [][2]string{{"←→/hl", "views"}, {"↑↓/jk", "scroll"}, {"esc", "back"}, {"1-7", "jump"}, {"tab", "next"}}
	} else {
		h = [][2]string{{"↑↓/jk", "move"}}
		switch {
		case m.depth < maxDepth:
			h = append(h, [2]string{"→/l/⏎", "open"})
		case m.lens == lensRaces:
			h = append(h, [2]string{"⏎", "open"}) // only Enter opens a session
		}
		if m.depth > 0 {
			h = append(h, [2]string{"←/h/esc", "back"})
		}
		if m.depth <= 1 {
			h = append(h, [2]string{"tab", m.otherLens()})
		}
	}
	if m.anyIn(failed) {
		h = append([][2]string{{"r", "retry"}}, h...)
	}
	return append(h, [2]string{"q", "quit"})
}

// otherLens names the branch Tab would switch to.
func (m Model) otherLens() string {
	if m.lens == lensTeams {
		return "races"
	}
	return "teams"
}

// status is the right end of the footer: a spinner while something shown is loading, a warning after a failure,
// otherwise where the highlight sits in its list, or how far the content is scrolled.
func (m Model) status() string {
	switch {
	case m.anyIn(loading):
		return m.spin.View() + " " + styleMuted.Render("loading")
	case m.anyIn(failed):
		return styleError.Render("✗ load failed")
	}
	if m.inSession {
		if limit := m.maxScroll(m.bodyHeight()); limit > 0 {
			return styleMuted.Render(fmt.Sprintf("%d%%", 100*m.scroll/limit))
		}
		return ""
	}
	switch m.active() {
	case colSeasons:
		return place(m.seasonP, len(m.seasons))
	case colRaces:
		return place(m.raceP, len(m.races.items))
	case colSessions:
		return place(m.sessionP, len(m.sessions.items))
	case colTeams:
		return place(m.teamP, len(m.teamNames()))
	}
	return place(m.driverP, len(m.driversOf(m.driverTeam)))
}

// place formats a cursor as "3 / 24" in grey; an empty list shows nothing.
func place(p picker, n int) string {
	if n == 0 {
		return ""
	}
	return styleMuted.Render(fmt.Sprintf("%d / %d", p.cur+1, n))
}

// anyIn reports whether a column on screen, previews included, is in state st.
// On the session screen only its content counts.
func (m Model) anyIn(st status) bool {
	if m.inSession {
		return m.content.st == st
	}
	for _, v := range m.layout() {
		if m.fetchState(v.id) == st {
			return true
		}
	}
	return false
}

// fetchState is where a column's fetch is. Columns with nothing to fetch are always loaded.
func (m Model) fetchState(id colID) status {
	switch id {
	case colRaces:
		return m.races.st
	case colSessions:
		return m.sessions.st
	case colTeams:
		return m.teams.st
	}
	return loaded
}
