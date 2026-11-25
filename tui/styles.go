package tui

import "github.com/charmbracelet/lipgloss"

// Palette: F1 red for accents, white text, a charcoal bar behind the selected row, greys for everything quiet.
var (
	colorRed       = lipgloss.Color("#E10600")
	colorBrightRed = lipgloss.Color("9")
	colorWhite     = lipgloss.Color("15")
	colorLight     = lipgloss.Color("250")
	colorCharcoal  = lipgloss.Color("#34363C")
	colorZebra     = lipgloss.Color("#1C1D21")
	colorGrey      = lipgloss.Color("244")
	colorPassed    = lipgloss.Color("241") // columns the user has already left
	colorDimGrey   = lipgloss.Color("238") // rules and separators

	// podium accents for positions 1-3
	colorGold   = lipgloss.Color("#E5B80B")
	colorSilver = lipgloss.Color("#B4BAC4")
	colorBronze = lipgloss.Color("#CD7F32")
)

var (
	// column labels: a small uppercase label, red and bold (with a red underline) when the column has the keys,
	// grey for a preview and dimmer still for a column already passed
	styleLabelFocused = lipgloss.NewStyle().Foreground(colorRed).Bold(true)
	styleLabelBlurred = lipgloss.NewStyle().Foreground(colorGrey).Bold(true)
	styleLabelPassed  = lipgloss.NewStyle().Foreground(colorPassed).Bold(true)
	styleUnderline    = lipgloss.NewStyle().Foreground(colorRed)

	// thin rules: the line under the top bar and the vertical lines between columns
	styleRule = lipgloss.NewStyle().Foreground(colorDimGrey)

	// list rows: the highlighted row of the focused column is bold white on a charcoal bar with a red marker;
	// in a column the user has left it keeps a grey marker and plain white text so the path stays visible
	styleRowFocused       = lipgloss.NewStyle().Foreground(colorWhite).Background(colorCharcoal).Bold(true)
	styleRowMarkerFocused = lipgloss.NewStyle().Foreground(colorRed).Background(colorCharcoal)
	styleRowPassed        = lipgloss.NewStyle().Foreground(colorWhite)
	styleRowMarkerPassed  = lipgloss.NewStyle().Foreground(colorGrey)
	styleRowDim           = lipgloss.NewStyle().Foreground(colorPassed)

	// top bar: red app name, grey crumbs and a bold current place
	styleAppName   = lipgloss.NewStyle().Foreground(colorRed).Bold(true)
	styleHeart     = lipgloss.NewStyle().Foreground(colorRed)
	styleCrumb     = lipgloss.NewStyle().Foreground(colorGrey)
	styleCrumbLast = lipgloss.NewStyle().Foreground(colorWhite).Bold(true)
	styleCrumbSep  = lipgloss.NewStyle().Foreground(colorDimGrey)

	// footer: light key names, dim descriptions
	styleKey  = lipgloss.NewStyle().Foreground(colorLight).Bold(true)
	styleHint = lipgloss.NewStyle().Foreground(colorGrey)

	// session tab strip: the active tab is bold white over a red bar, the others are grey
	styleTabActive = lipgloss.NewStyle().Foreground(colorWhite).Bold(true)
	styleTab       = lipgloss.NewStyle().Foreground(colorGrey)

	// content text
	styleHead     = lipgloss.NewStyle().Foreground(colorWhite).Bold(true)
	styleTableHdr = lipgloss.NewStyle().Foreground(colorLight).Bold(true)
	styleSubhead  = lipgloss.NewStyle().Foreground(colorGrey).Bold(true)
	styleMuted    = lipgloss.NewStyle().Foreground(colorGrey)
	styleError    = lipgloss.NewStyle().Foreground(colorBrightRed)
)
