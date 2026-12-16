package tui

import (
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// clip cuts s to at most w display columns, ending in "…" when it had to cut.
// It measures terminal cells, not bytes or runes, so accents and wide glyphs are safe.
func clip(s string, w int) string {
	if w <= 0 {
		return ""
	}
	return ansi.Truncate(s, w, "…")
}

// fit clips s to w columns and pads it with spaces on the right to exactly w.
func fit(s string, w int) string {
	s = clip(s, w)
	return s + strings.Repeat(" ", max(w-lipgloss.Width(s), 0))
}

// fitRight clips s to w columns and pads it with spaces on the left to exactly w.
func fitRight(s string, w int) string {
	s = clip(s, w)
	return strings.Repeat(" ", max(w-lipgloss.Width(s), 0)) + s
}

// wrap breaks s into lines no wider than w columns.
func wrap(s string, w int) []string {
	if w <= 0 {
		return nil
	}
	return strings.Split(lipgloss.NewStyle().Width(w).Render(s), "\n")
}

// dateOrTBD formats t in the user's time zone, or "TBD" when the date is unknown.
func dateOrTBD(t time.Time, layout string) string {
	if t.IsZero() {
		return "TBD"
	}
	return t.Local().Format(layout)
}

// timeOrDash formats the clock time of t in the user's time zone, or "--:--" when it is unknown.
func timeOrDash(t time.Time) string {
	if t.IsZero() {
		return "--:--"
	}
	return t.Local().Format("15:04")
}

// parseHex turns "e80020" or "#e80020" into a colour; ok is false for anything that is not six hex digits.
func parseHex(hex string) (lipgloss.Color, bool) {
	hex = strings.TrimPrefix(hex, "#")
	if _, err := strconv.ParseUint(hex, 16, 32); err != nil || len(hex) != 6 {
		return "", false
	}
	return lipgloss.Color("#" + hex), true
}
