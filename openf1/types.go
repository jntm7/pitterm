package openf1

import (
	"encoding/json"
	"io"
	"net/http"
)

// Session is one row of /sessions.
type Session struct {
	SessionKey  int    `json:"session_key"`
	MeetingKey  int    `json:"meeting_key"`
	SessionName string `json:"session_name"`
	SessionType string `json:"session_type"`
	CountryName string `json:"country_name"`
	Location    string `json:"location"`
	Year        int    `json:"year"`
	DateStart   string `json:"date_start"`
	DateEnd     string `json:"date_end"`
	IsCancelled bool   `json:"is_cancelled"`
}

// Meeting is one row of /meetings.
type Meeting struct {
	MeetingKey  int    `json:"meeting_key"`
	MeetingName string `json:"meeting_name"`
	CountryName string `json:"country_name"`
	Location    string `json:"location"`
	Year        int    `json:"year"`
	DateStart   string `json:"date_start"`
	IsCancelled bool   `json:"is_cancelled"`
}

// SessionResult is one row of /session_result.
// Duration and GapToLeader are a number for races, a 3-element array for qualifying, a string like "+1 LAP", or null.
type SessionResult struct {
	Position     *int            `json:"position"`
	DriverNumber int             `json:"driver_number"`
	NumberOfLaps int             `json:"number_of_laps"`
	Points       float64         `json:"points"`
	DNF          bool            `json:"dnf"`
	DNS          bool            `json:"dns"`
	DSQ          bool            `json:"dsq"`
	Duration     json.RawMessage `json:"duration"`
	GapToLeader  json.RawMessage `json:"gap_to_leader"`
	SessionKey   int             `json:"session_key"`
}

// ChampionshipDriver is one row of /championship_drivers.
type ChampionshipDriver struct {
	MeetingKey      int     `json:"meeting_key"`
	SessionKey      int     `json:"session_key"`
	DriverNumber    int     `json:"driver_number"`
	PositionCurrent *int    `json:"position_current"`
	PointsCurrent   float64 `json:"points_current"`
}

// ChampionshipTeam is one row of /championship_teams.
type ChampionshipTeam struct {
	MeetingKey      int     `json:"meeting_key"`
	SessionKey      int     `json:"session_key"`
	TeamName        string  `json:"team_name"`
	PositionCurrent *int    `json:"position_current"`
	PointsCurrent   float64 `json:"points_current"`
}

// Driver is one row of /drivers.
type Driver struct {
	MeetingKey   int    `json:"meeting_key"`
	SessionKey   int    `json:"session_key"`
	DriverNumber int    `json:"driver_number"`
	FullName     string `json:"full_name"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	NameAcronym  string `json:"name_acronym"`
	TeamName     string `json:"team_name"`
	TeamColour   string `json:"team_colour"`
}

// Pit is one row of /pit.
type Pit struct {
	Date         string   `json:"date"`
	DriverNumber int      `json:"driver_number"`
	LapNumber    int      `json:"lap_number"`
	PitDuration  *float64 `json:"pit_duration"`
}

// Weather is one row of /weather.
type Weather struct {
	Date             string   `json:"date"`
	AirTemperature   *float64 `json:"air_temperature"`
	TrackTemperature *float64 `json:"track_temperature"`
	Rainfall         *float64 `json:"rainfall"`
}

// Lap is one row of /laps.
type Lap struct {
	DriverNumber int      `json:"driver_number"`
	LapNumber    int      `json:"lap_number"`
	LapDuration  *float64 `json:"lap_duration"`
	IsPitOutLap  bool     `json:"is_pit_out_lap"`
	DateStart    string   `json:"date_start"`
}

// readAll reads a response body, capped at 32 MiB so a bad response cannot exhaust memory.
func readAll(resp *http.Response) ([]byte, error) {
	return io.ReadAll(io.LimitReader(resp.Body, 32<<20))
}
