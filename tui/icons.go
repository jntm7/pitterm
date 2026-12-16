package tui

import "strings"

// Icons are emoji with default emoji presentation (no U+FE0F variation selector), so lipgloss,
// go-runewidth and terminals all agree they are 2 columns wide and borders stay aligned.
const (
	// content line icons
	iconFastest  = "⚡" // fastest pit stop
	iconRain     = "☔" // rainfall
	iconDry      = "⛅" // no rainfall
	iconAir      = "💨" // air temperature
	iconClock    = "🕒" // time of a reading
	iconFlag     = "🏁" // session end, track temperature
	iconStart    = "🚦" // session start
	iconPin      = "📍" // location
	iconWrench   = "🔧" // pit stop total
	iconWorld    = "🌍" // nationality
	iconBirthday = "🎂" // date of birth
	iconGold     = "🥇"
	iconSilver   = "🥈"
	iconBronze   = "🥉"
)

// colIcons gives each navigation column its icon, shown before its header label
// and before that column's part of the top-bar path.
var colIcons = [...]string{
	colSeasons:  "📅",
	colRaces:    "🏁",
	colSessions: "🕒",
	colTeams:    "👥",
	colDrivers:  "👤",
	colDetails:  "📇",
}

// tabIcons gives each hub view its icon, shown before its name in the tab strip.
var tabIcons = [...]string{
	tabSessionInfo:          "📋",
	tabResults:              "🏁",
	tabWeather:              "⛅",
	tabPitStops:             "🔧",
	tabDriverStandings:      "🏆",
	tabConstructorStandings: "🏭",
	tabTeams:                "👥",
}

// countryCodes maps the country names OpenF1 uses for race venues to ISO 3166 two-letter codes, for flags.
var countryCodes = map[string]string{
	"Australia":            "AU",
	"Austria":              "AT",
	"Azerbaijan":           "AZ",
	"Bahrain":              "BH",
	"Belgium":              "BE",
	"Brazil":               "BR",
	"Canada":               "CA",
	"China":                "CN",
	"Hungary":              "HU",
	"Italy":                "IT",
	"Japan":                "JP",
	"Mexico":               "MX",
	"Monaco":               "MC",
	"Netherlands":          "NL",
	"Qatar":                "QA",
	"Saudi Arabia":         "SA",
	"Singapore":            "SG",
	"Spain":                "ES",
	"United Arab Emirates": "AE",
	"United Kingdom":       "GB",
	"United States":        "US",
}

// flag turns a country name into its flag emoji: the two letters of its ISO code, each shifted into the
// Unicode "regional indicator" range, which terminals draw as one 2-column flag. An unknown country gets
// two spaces, so race rows stay aligned.
func flag(country string) string {
	code, ok := countryCodes[country]
	if !ok {
		return "  "
	}
	var out []rune
	for _, c := range code {
		out = append(out, 0x1F1E6+(c-'A'))
	}
	return string(out)
}

// sessionIcon picks an icon from a session's name: practice, sprint qualifying or shootout, sprint,
// qualifying, race. An unknown name gets two spaces, so session rows stay aligned.
func sessionIcon(name string) string {
	switch {
	case strings.HasPrefix(name, "Practice"):
		return "🔧"
	case strings.HasPrefix(name, "Sprint ") && name != "Sprint":
		return "🎯"
	case name == "Sprint":
		return "⚡"
	case name == "Qualifying":
		return "🎯"
	case name == "Race":
		return "🏁"
	}
	return "  "
}
