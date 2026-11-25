package tui

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Widgets are the reusable drawing pieces of the screen: column headers, the session tab strip and list rows.
// Each one takes data and a width and returns text lines of exactly that width.

// role is how a column is shown: the user has passed it, the keys are in it, or it previews what is next.
type role int

const (
	roleAncestor role = iota // already passed: dim, with a grey marker on the row that was chosen
	roleActive               // has the keys: red label and underline, charcoal selection bar
	rolePreview              // the highlight's children, with no selection
)

// columnHead draws a column's two header rows, each w wide: the column's icon and a small uppercase label,
// then an underline row. Only the column with the keys gets a short red bar; every other column gets a blank row.
// A column already passed shows its label alone, dimmed.
func columnHead(icon, title string, w int, r role) (label, underline string) {
	text := strings.ToUpper(title)
	style := styleLabelBlurred
	switch r {
	case roleActive:
		style = styleLabelFocused
	case roleAncestor:
		style = styleLabelPassed
	}
	label = " " + icon + " " + style.Render(clip(text, w-4))

	underline = strings.Repeat(" ", w)
	if r == roleActive {
		bar := strings.Repeat("━", min(lipgloss.Width(text), 12, w-1))
		underline = fit("    "+styleUnderline.Render(bar), w)
	}
	return fit(label, w), underline
}

// tabLevel is how much of each inactive tab the strip shows: its icon, number and name, then icon and number,
// then the icon alone. The active tab always shows everything.
type tabLevel int

const (
	tabsFull tabLevel = iota
	tabsIconNumber
	tabsIconOnly
)

// tabName is the text of tab i: an icon, its number and its short name, trimmed to the level for inactive tabs.
func tabName(i int, active bool, level tabLevel) string {
	icon, num := tabIcons[i], strconv.Itoa(i+1)
	switch {
	case active || level == tabsFull:
		return icon + " " + num + " " + hubTabInfo[i].short
	case level == tabsIconNumber:
		return icon + " " + num
	}
	return icon
}

// tabStrip draws the session screen's two-row tab strip across w columns: each view's icon, number and name on
// top, then a dim rule with a red bar under the active one. When the names do not fit, inactive tabs shrink to
// icon and number, then to the icon alone. Widths come from lipgloss.Width, which counts each emoji as two.
func tabStrip(active, w int) (labels, rule string) {
	const indent = 2
	build := func(level tabLevel) (names []string, gap int) {
		gap = 3
		if level != tabsFull {
			gap = 2
		}
		total := indent
		for i := range hubTabInfo {
			name := tabName(i, i == active, level)
			names = append(names, name)
			total += lipgloss.Width(name) + gap
		}
		if total-gap > w {
			return nil, gap
		}
		return names, gap
	}
	var names []string
	var gap int
	for level := tabsFull; level <= tabsIconOnly; level++ {
		if names, gap = build(level); names != nil {
			break
		}
	}
	if names == nil { // even the icons do not fit; clipping the last tabs is all that is left
		names, gap = nil, 2
		for i := range hubTabInfo {
			names = append(names, tabName(i, i == active, tabsIconOnly))
		}
	}

	// the top row holds the names; the rule row runs under them with a red bar beneath the active name
	labels = strings.Repeat(" ", indent)
	rule = styleRule.Render(strings.Repeat("─", indent))
	for i, name := range names {
		width := lipgloss.Width(name)
		if i == active {
			labels += styleTabActive.Render(name)
			rule += styleUnderline.Render(strings.Repeat("━", width))
		} else {
			labels += styleTab.Render(name)
			rule += styleRule.Render(strings.Repeat("─", width))
		}
		if i < len(names)-1 {
			labels += strings.Repeat(" ", gap)
			rule += styleRule.Render(strings.Repeat("─", gap))
		}
	}
	rule += styleRule.Render(strings.Repeat("─", max(w-lipgloss.Width(rule), 0)))
	return fit(labels, w), clip(rule, w)
}

// row is one list entry: its text and, for teams, the hex colour of its swatch.
type row struct{ text, hex string }

// renderList draws the visible rows of a list column. Every row starts with a one-column marker slot.
// In the active column the highlighted row fills it with a red ▌ and sits on a full-width charcoal bar.
// In a column the user has passed, that row keeps a grey marker and every other row is dim.
// A preview has no highlight at all: nothing is chosen there yet.
// gap is the number of blank rows drawn after each row.
func renderList(rows []row, p picker, w, h, gap int, r role) []string {
	var lines []string
	for i := p.top; i < len(rows) && i < p.top+h && len(lines) < h; i++ {
		marker, text := " ", lipgloss.NewStyle()
		switch {
		case r == roleActive && i == p.cur:
			marker, text = styleRowMarkerFocused.Render("▌"), styleRowFocused
		case r == roleAncestor && i == p.cur:
			marker, text = styleRowMarkerPassed.Render("▌"), styleRowPassed
		case r == roleAncestor:
			text = styleRowDim
		}

		// team rows start with a ■ in the team's colour, drawn on the same background as the row
		label, textW := rows[i].text, w-1
		prefix := ""
		if c, ok := parseHex(rows[i].hex); ok {
			prefix = text.Foreground(c).Bold(false).Render("■") + text.Render(" ")
			textW -= 2
		}
		lines = append(lines, marker+prefix+text.Render(fit(label, textW)))
		for g := 0; g < gap && len(lines) < h; g++ {
			lines = append(lines, "")
		}
	}
	return lines
}
