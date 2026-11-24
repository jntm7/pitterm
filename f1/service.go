package f1

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jntm7/pitterm/jolpica"
	"github.com/jntm7/pitterm/openf1"
)

// Service answers every question the TUI asks, combining OpenF1 and Jolpica data.
type Service struct {
	openf1  *openf1.Client
	jolpica *jolpica.Client
}

// NewService returns a Service backed by the given API clients.
func NewService(of *openf1.Client, jp *jolpica.Client) *Service {
	return &Service{openf1: of, jolpica: jp}
}

// Seasons lists the seasons OpenF1 serves, newest first, up to the year of now.
func Seasons(now time.Time) []int {
	var years []int
	for y := now.Year(); y >= FirstSeason; y-- {
		years = append(years, y)
	}
	return years
}

// Races returns a season's Grand Prix weekends in calendar order, numbered from round 1.
// Testing and cancelled weekends are left out because they have no race session.
func (s *Service) Races(ctx context.Context, season int) ([]Race, error) {
	// fetch race sessions, then meeting names
	raceSessions, err := s.openf1.Sessions(ctx, season, "Race")
	if err != nil {
		return nil, fmt.Errorf("races %d: %w", season, err)
	}
	meetings, err := s.openf1.Meetings(ctx, season)
	if err != nil {
		return nil, fmt.Errorf("races %d: %w", season, err)
	}
	names := map[int]string{}
	for _, m := range meetings {
		names[m.MeetingKey] = m.MeetingName
	}

	// one race per meeting; the first race session wins (sprint weekends list only one "Race")
	var races []Race
	seen := map[int]bool{}
	for _, rs := range raceSessions {
		if rs.IsCancelled || seen[rs.MeetingKey] {
			continue
		}
		seen[rs.MeetingKey] = true
		name := names[rs.MeetingKey]
		if name == "" {
			name = strings.TrimSpace(cmp.Or(rs.CountryName, rs.Location) + " Grand Prix")
		}
		races = append(races, Race{
			Season:     season,
			Name:       name,
			Location:   rs.Location,
			Country:    rs.CountryName,
			MeetingKey: rs.MeetingKey,
			Date:       parseTime(rs.DateStart),
		})
	}

	// order by date and number the rounds
	slices.SortStableFunc(races, func(a, b Race) int { return a.Date.Compare(b.Date) })
	for i := range races {
		races[i].Round = i + 1
	}
	return races, nil
}

// Sessions returns the sessions of a race weekend in running order (practice, sprint, qualifying, race).
func (s *Service) Sessions(ctx context.Context, race Race) ([]Session, error) {
	rows, err := s.openf1.SessionsByMeeting(ctx, race.MeetingKey)
	if err != nil {
		return nil, fmt.Errorf("sessions for %s: %w", race.Name, err)
	}
	var sessions []Session
	for _, r := range rows {
		if r.IsCancelled || strings.TrimSpace(r.SessionName) == "" {
			continue
		}
		sessions = append(sessions, Session{
			Name:       r.SessionName,
			Type:       r.SessionType,
			MeetingKey: r.MeetingKey,
			SessionKey: r.SessionKey,
			Start:      parseTime(r.DateStart),
			End:        parseTime(r.DateEnd),
		})
	}
	slices.SortStableFunc(sessions, func(a, b Session) int { return a.Start.Compare(b.Start) })
	return sessions, nil
}

// Results returns a session's classification, best finisher first, with unclassified drivers last.
func (s *Service) Results(ctx context.Context, session Session) ([]Result, error) {
	rows, err := s.openf1.SessionResults(ctx, session.SessionKey)
	if err != nil {
		return nil, fmt.Errorf("results for %s: %w", session.Name, err)
	}
	if len(rows) == 0 {
		return nil, nil
	}
	roster, err := s.roster(ctx, session.MeetingKey)
	if err != nil {
		return nil, fmt.Errorf("results for %s: %w", session.Name, err)
	}

	results := make([]Result, 0, len(rows))
	for _, r := range rows {
		d := roster[r.DriverNumber]
		res := Result{
			DriverNumber: r.DriverNumber,
			DriverName:   driverName(d, r.DriverNumber),
			TeamName:     d.TeamName,
			Laps:         r.NumberOfLaps,
			Points:       r.Points,
			GapToLeader:  formatGap(r.GapToLeader),
			Status:       resultStatus(r),
		}
		if r.Position != nil {
			res.Position = *r.Position
		}
		results = append(results, res)
	}

	// classified drivers by position, then the rest in OpenF1's order
	slices.SortStableFunc(results, func(a, b Result) int {
		return cmp.Compare(positionKey(a.Position), positionKey(b.Position))
	})
	return results, nil
}

// DriverStandings returns the drivers' championship after race.
// When OpenF1 has no standings for that weekend yet, it uses the latest earlier weekend that has them.
func (s *Service) DriverStandings(ctx context.Context, race Race) ([]DriverStanding, error) {
	var rows []openf1.ChampionshipDriver
	meetingKey, err := s.latestWithStandings(ctx, race, func(key int) (bool, error) {
		var err error
		rows, err = s.openf1.ChampionshipDrivers(ctx, key)
		return len(rows) > 0, err
	})
	if err != nil || meetingKey == 0 {
		return nil, err
	}
	roster, err := s.roster(ctx, meetingKey)
	if err != nil {
		return nil, fmt.Errorf("driver standings: %w", err)
	}

	// a stand-in who scored earlier is missing from this weekend's roster; name them from their latest entry
	for _, r := range rows {
		if _, ok := roster[r.DriverNumber]; ok {
			continue
		}
		entries, err := s.openf1.DriverEntries(ctx, r.DriverNumber)
		if err != nil {
			return nil, fmt.Errorf("driver standings: %w", err)
		}
		if d, ok := latestEntryUpTo(entries, meetingKey); ok {
			roster[r.DriverNumber] = d
		}
	}
	rank, err := s.sessionRank(ctx, meetingKey)
	if err != nil {
		return nil, fmt.Errorf("driver standings: %w", err)
	}

	standings := make([]DriverStanding, 0, len(rows))
	for _, r := range latestPerKey(rows, func(r openf1.ChampionshipDriver) string { return fmt.Sprint(r.DriverNumber) },
		func(r openf1.ChampionshipDriver) int { return rank(r.SessionKey) }) {
		d := roster[r.DriverNumber]
		standings = append(standings, DriverStanding{
			Position:     deref(r.PositionCurrent),
			DriverNumber: r.DriverNumber,
			DriverName:   driverName(d, r.DriverNumber),
			TeamName:     d.TeamName,
			Points:       r.PointsCurrent,
		})
	}
	slices.SortStableFunc(standings, func(a, b DriverStanding) int {
		return cmp.Compare(positionKey(a.Position), positionKey(b.Position))
	})
	return standings, nil
}

// ConstructorStandings returns the constructors' championship after race, with the same fallback as DriverStandings.
func (s *Service) ConstructorStandings(ctx context.Context, race Race) ([]ConstructorStanding, error) {
	var rows []openf1.ChampionshipTeam
	meetingKey, err := s.latestWithStandings(ctx, race, func(key int) (bool, error) {
		var err error
		rows, err = s.openf1.ChampionshipTeams(ctx, key)
		return len(rows) > 0, err
	})
	if err != nil || meetingKey == 0 {
		return nil, err
	}
	rank, err := s.sessionRank(ctx, meetingKey)
	if err != nil {
		return nil, fmt.Errorf("constructor standings: %w", err)
	}

	standings := make([]ConstructorStanding, 0, len(rows))
	for _, r := range latestPerKey(rows, func(r openf1.ChampionshipTeam) string { return strings.ToLower(r.TeamName) },
		func(r openf1.ChampionshipTeam) int { return rank(r.SessionKey) }) {
		standings = append(standings, ConstructorStanding{
			Position: deref(r.PositionCurrent),
			TeamName: r.TeamName,
			Points:   r.PointsCurrent,
		})
	}
	slices.SortStableFunc(standings, func(a, b ConstructorStanding) int {
		return cmp.Compare(positionKey(a.Position), positionKey(b.Position))
	})
	return standings, nil
}

// latestPerKey keeps one standings row per driver or team: the one from the weekend's latest session.
// Sprint weekends list every entry once per points-scoring session.
func latestPerKey[T any](rows []T, key func(T) string, rank func(T) int) []T {
	index := map[string]int{}
	var kept []T
	for _, r := range rows {
		i, ok := index[key(r)]
		switch {
		case !ok:
			index[key(r)] = len(kept)
			kept = append(kept, r)
		case rank(r) > rank(kept[i]):
			kept[i] = r
		}
	}
	return kept
}

// sessionRank orders a meeting's session keys by start time, because OpenF1 does not always number
// sessions chronologically. A key missing from the session list ranks by its number, below every listed one.
func (s *Service) sessionRank(ctx context.Context, meetingKey int) (func(sessionKey int) int, error) {
	sessions, err := s.Sessions(ctx, Race{MeetingKey: meetingKey})
	if err != nil {
		return nil, err
	}
	order := map[int]int{}
	for i, ses := range sessions {
		order[ses.SessionKey] = i + 1
	}
	return func(sessionKey int) int {
		return order[sessionKey]<<32 | sessionKey
	}, nil
}

// latestEntryUpTo picks the entry from the latest meeting at or before meetingKey, or else the earliest one after it.
func latestEntryUpTo(entries []openf1.Driver, meetingKey int) (openf1.Driver, bool) {
	var best openf1.Driver
	found := false
	for _, e := range entries {
		better := !found ||
			(e.MeetingKey <= meetingKey && (best.MeetingKey > meetingKey || e.MeetingKey > best.MeetingKey)) ||
			(e.MeetingKey > meetingKey && best.MeetingKey > meetingKey && e.MeetingKey < best.MeetingKey)
		if better {
			best, found = e, true
		}
	}
	return best, found
}

// latestWithStandings tries race and then each earlier race of its season until fetch reports data.
// It returns the meeting key that had data, or 0 when none did.
func (s *Service) latestWithStandings(ctx context.Context, race Race, fetch func(meetingKey int) (bool, error)) (int, error) {
	races, err := s.Races(ctx, race.Season)
	if err != nil {
		return 0, fmt.Errorf("standings: %w", err)
	}
	for i := len(races) - 1; i >= 0; i-- {
		if races[i].Round > race.Round {
			continue
		}
		ok, err := fetch(races[i].MeetingKey)
		if err != nil {
			return 0, fmt.Errorf("standings after %s: %w", races[i].Name, err)
		}
		if ok {
			return races[i].MeetingKey, nil
		}
	}
	return 0, nil
}

// Weather returns a session's weather samples in time order.
func (s *Service) Weather(ctx context.Context, session Session) ([]WeatherSample, error) {
	rows, err := s.openf1.Weather(ctx, session.SessionKey)
	if err != nil {
		return nil, fmt.Errorf("weather for %s: %w", session.Name, err)
	}
	samples := make([]WeatherSample, 0, len(rows))
	for _, r := range rows {
		samples = append(samples, WeatherSample{
			Time:             parseTime(r.Date),
			AirTemperature:   deref(r.AirTemperature),
			TrackTemperature: deref(r.TrackTemperature),
			Rainfall:         deref(r.Rainfall) > 0,
		})
	}
	slices.SortStableFunc(samples, func(a, b WeatherSample) int { return a.Time.Compare(b.Time) })
	return samples, nil
}

// PitStops returns a session's pit lane visits in time order, with driver and team names filled in.
func (s *Service) PitStops(ctx context.Context, session Session) ([]PitStop, error) {
	rows, err := s.openf1.PitStops(ctx, session.SessionKey)
	if err != nil {
		return nil, fmt.Errorf("pit stops for %s: %w", session.Name, err)
	}
	if len(rows) == 0 {
		return nil, nil
	}
	roster, err := s.roster(ctx, session.MeetingKey)
	if err != nil {
		return nil, fmt.Errorf("pit stops for %s: %w", session.Name, err)
	}
	stops := make([]PitStop, 0, len(rows))
	for _, r := range rows {
		d := roster[r.DriverNumber]
		stops = append(stops, PitStop{
			DriverNumber: r.DriverNumber,
			DriverName:   driverName(d, r.DriverNumber),
			TeamName:     d.TeamName,
			Lap:          r.LapNumber,
			Duration:     deref(r.PitDuration),
			Time:         parseTime(r.Date),
		})
	}
	slices.SortStableFunc(stops, func(a, b PitStop) int { return a.Time.Compare(b.Time) })
	return stops, nil
}

// Laps returns every lap of a session ordered by driver number then lap number, with names filled in.
func (s *Service) Laps(ctx context.Context, session Session) ([]Lap, error) {
	rows, err := s.openf1.Laps(ctx, session.SessionKey)
	if err != nil {
		return nil, fmt.Errorf("laps for %s: %w", session.Name, err)
	}
	if len(rows) == 0 {
		return nil, nil
	}
	roster, err := s.roster(ctx, session.MeetingKey)
	if err != nil {
		return nil, fmt.Errorf("laps for %s: %w", session.Name, err)
	}
	laps := make([]Lap, 0, len(rows))
	for _, r := range rows {
		d := roster[r.DriverNumber]
		laps = append(laps, Lap{
			DriverNumber: r.DriverNumber,
			DriverName:   driverName(d, r.DriverNumber),
			TeamName:     d.TeamName,
			Number:       r.LapNumber,
			Duration:     deref(r.LapDuration),
			PitOut:       r.IsPitOutLap,
		})
	}
	slices.SortStableFunc(laps, func(a, b Lap) int {
		return cmp.Or(cmp.Compare(a.DriverNumber, b.DriverNumber), cmp.Compare(a.Number, b.Number))
	})
	return laps, nil
}

// Drivers returns the roster of a race weekend ordered by team then number,
// with nationality and date of birth from Jolpica for that race's season.
// A Jolpica failure only drops the profile details; it is not an error.
func (s *Service) Drivers(ctx context.Context, race Race) ([]Driver, error) {
	rows, err := s.openf1.Drivers(ctx, race.MeetingKey)
	if err != nil {
		return nil, fmt.Errorf("drivers for %s: %w", race.Name, err)
	}

	// keep the weekend's chronologically last session only, so practice stand-ins are not listed as team drivers
	sessions, err := s.Sessions(ctx, race)
	if err != nil {
		return nil, fmt.Errorf("drivers for %s: %w", race.Name, err)
	}
	lastSession := 0
	if len(sessions) > 0 {
		lastSession = sessions[len(sessions)-1].SessionKey
	}
	if !slices.ContainsFunc(rows, func(d openf1.Driver) bool { return d.SessionKey == lastSession }) {
		for _, d := range rows {
			lastSession = max(lastSession, d.SessionKey)
		}
	}
	drivers := make([]Driver, 0, 20)
	for _, d := range rows {
		if d.SessionKey != lastSession || strings.TrimSpace(d.TeamName) == "" {
			continue
		}
		drivers = append(drivers, Driver{
			Number:     d.DriverNumber,
			FullName:   driverName(d, d.DriverNumber),
			Acronym:    d.NameAcronym,
			TeamName:   d.TeamName,
			TeamColour: d.TeamColour,
		})
	}
	slices.SortFunc(drivers, func(a, b Driver) int {
		return cmp.Or(cmp.Compare(a.TeamName, b.TeamName), cmp.Compare(a.Number, b.Number))
	})

	// enrich with Jolpica profiles, matching on the three-letter code first since race numbers change (e.g. #1 champions)
	profiles, err := s.jolpica.DriversBySeason(ctx, race.Season)
	if err != nil {
		return drivers, nil
	}
	byCode := map[string]jolpica.Driver{}
	byNumber := map[string]jolpica.Driver{}
	for _, p := range profiles {
		byCode[strings.ToUpper(p.Code)] = p
		byNumber[p.PermanentNumber] = p
	}
	for i, d := range drivers {
		p, ok := byCode[strings.ToUpper(d.Acronym)]
		if !ok {
			p, ok = byNumber[fmt.Sprint(d.Number)]
		}
		if !ok {
			continue
		}
		drivers[i].Nationality = p.Nationality
		drivers[i].DateOfBirth, _ = time.Parse(time.DateOnly, p.DateOfBirth)
	}
	return drivers, nil
}

// SeasonDrivers returns the roster of the season's latest race that already has driver data.
func (s *Service) SeasonDrivers(ctx context.Context, season int) ([]Driver, error) {
	races, err := s.Races(ctx, season)
	if err != nil {
		return nil, err
	}
	for i := len(races) - 1; i >= 0; i-- {
		drivers, err := s.Drivers(ctx, races[i])
		if err != nil {
			return nil, err
		}
		if len(drivers) > 0 {
			return drivers, nil
		}
	}
	return nil, nil
}

// roster maps driver number to that driver's first OpenF1 entry for a meeting.
func (s *Service) roster(ctx context.Context, meetingKey int) (map[int]openf1.Driver, error) {
	rows, err := s.openf1.Drivers(ctx, meetingKey)
	if err != nil {
		return nil, err
	}
	roster := map[int]openf1.Driver{}
	for _, d := range rows {
		if _, ok := roster[d.DriverNumber]; !ok {
			roster[d.DriverNumber] = d
		}
	}
	return roster, nil
}
