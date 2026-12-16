// Package f1 turns raw OpenF1 and Jolpica responses into the F1 data the TUI shows.
package f1

import "time"

// FirstSeason is the earliest season the OpenF1 free tier serves.
const FirstSeason = 2023

// Race is one Grand Prix weekend in a season.
type Race struct {
	Season     int
	Round      int
	Name       string // e.g. "Bahrain Grand Prix"
	Location   string // circuit town, e.g. "Sakhir"
	Country    string
	MeetingKey int
	Date       time.Time // start of the race session; zero when unknown
}

// Session is one on-track session (practice, qualifying, sprint, race) of a race weekend.
type Session struct {
	Name       string // e.g. "Practice 1", "Qualifying", "Race"
	Type       string // OpenF1 session_type: "Practice", "Qualifying" or "Race"
	MeetingKey int
	SessionKey int
	Start      time.Time
	End        time.Time
}

// Result is one driver's classified finish in a session.
type Result struct {
	Position     int // 0 when not classified
	DriverNumber int
	DriverName   string
	TeamName     string
	Laps         int
	Points       float64
	GapToLeader  string // "+1.234s", "+1 LAP", or "" for the leader
	Status       string // "", "DNF", "DNS" or "DSQ"
}

// DriverStanding is one row of the drivers' championship.
type DriverStanding struct {
	Position     int
	DriverNumber int
	DriverName   string
	TeamName     string
	Points       float64
}

// ConstructorStanding is one row of the constructors' championship.
type ConstructorStanding struct {
	Position int
	TeamName string
	Points   float64
}

// WeatherSample is one weather reading taken during a session.
type WeatherSample struct {
	Time             time.Time
	AirTemperature   float64
	TrackTemperature float64
	Rainfall         bool
}

// PitStop is one pit lane visit.
type PitStop struct {
	DriverNumber int
	DriverName   string
	TeamName     string
	Lap          int
	Duration     float64 // pit lane time in seconds; 0 when unknown
	Time         time.Time
}

// Lap is one completed lap by one driver.
type Lap struct {
	DriverNumber int
	DriverName   string
	TeamName     string
	Number       int
	Duration     float64 // seconds; 0 when the lap has no time (e.g. lap 1 or pit out)
	PitOut       bool
}

// Driver is one driver on a team's roster for a race weekend, with profile details from Jolpica when available.
type Driver struct {
	Number      int
	FullName    string
	Acronym     string
	TeamName    string
	TeamColour  string // hex without "#", e.g. "3671c6"
	Nationality string
	DateOfBirth time.Time // zero when unknown
}
