package f1_test

import (
	"context"
	"testing"

	"github.com/jntm7/pitterm/f1"
)

// driverStandingRow builds one /championship_drivers row. position nil means OpenF1 gave none.
func driverStandingRow(meeting, session, number int, position any, points float64) string {
	return jsonOf(m{"meeting_key": meeting, "session_key": session, "driver_number": number, "position_current": position, "points_current": points})
}

// teamStandingRow builds one /championship_teams row.
func teamStandingRow(meeting, session int, team string, position any, points float64) string {
	return jsonOf(m{"meeting_key": meeting, "session_key": session, "team_name": team, "position_current": position, "points_current": points})
}

// --- driver standings, recorded data ---

// The recorded standings after Bahrain: 20 drivers in championship order with names, teams and points.
func TestDriverStandingsAfterRecordedRace(t *testing.T) {
	api := newFakeAPI(t, bahrainRoutes())

	got, err := api.service().DriverStandings(context.Background(), bahrainRace)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 20 {
		t.Fatalf("got %d rows, want 20", len(got))
	}
	for i, s := range got {
		if s.Position != i+1 {
			t.Errorf("rows[%d].Position = %d, want %d", i, s.Position, i+1)
		}
	}

	tests := []struct {
		index int
		want  f1.DriverStanding
	}{
		{0, f1.DriverStanding{Position: 1, DriverNumber: 1, DriverName: "Max VERSTAPPEN", TeamName: "Red Bull Racing", Points: 26}},
		{1, f1.DriverStanding{Position: 2, DriverNumber: 11, DriverName: "Sergio PEREZ", TeamName: "Red Bull Racing", Points: 18}},
		{9, f1.DriverStanding{Position: 10, DriverNumber: 18, DriverName: "Lance STROLL", TeamName: "Aston Martin", Points: 1}},
		{19, f1.DriverStanding{Position: 20, DriverNumber: 2, DriverName: "Logan SARGEANT", TeamName: "Williams", Points: 0}},
	}
	for _, tt := range tests {
		if got[tt.index] != tt.want {
			t.Errorf("rows[%d] = %+v, want %+v", tt.index, got[tt.index], tt.want)
		}
	}
}

// The recorded constructors' standings after Bahrain: 10 teams in order.
func TestConstructorStandingsAfterRecordedRace(t *testing.T) {
	api := newFakeAPI(t, bahrainRoutes())

	got, err := api.service().ConstructorStandings(context.Background(), bahrainRace)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 10 {
		t.Fatalf("got %d rows, want 10", len(got))
	}

	want := []f1.ConstructorStanding{
		{Position: 1, TeamName: "Red Bull Racing", Points: 44},
		{Position: 2, TeamName: "Ferrari", Points: 27},
		{Position: 3, TeamName: "Mercedes", Points: 16},
		{Position: 4, TeamName: "McLaren", Points: 12},
		{Position: 5, TeamName: "Aston Martin", Points: 3},
		{Position: 6, TeamName: "Kick Sauber", Points: 0},
		{Position: 7, TeamName: "Haas F1 Team", Points: 0},
		{Position: 8, TeamName: "RB", Points: 0},
		{Position: 9, TeamName: "Williams", Points: 0},
		{Position: 10, TeamName: "Alpine", Points: 0},
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("rows[%d] = %+v, want %+v", i, got[i], w)
		}
	}
}

// --- meeting scope (port of the C# "UsesRequestedMeetingIfPresent" tests) ---

// Standings are scoped to the weekend the user picked: when that weekend has its own data,
// earlier weekends' data is neither used nor requested.
func TestDriverStandingsUseSelectedWeekendWhenItHasData(t *testing.T) {
	routes := seasonRoutes(3)
	routes[of1("championship_drivers", "meeting_key", "101")] = inline(list(driverStandingRow(101, 1, 7, 1, 50)))
	routes[of1("championship_drivers", "meeting_key", "102")] = inline(list(driverStandingRow(102, 2, 7, 1, 75)))
	routes[of1("drivers", "meeting_key", "102")] = inline(list(driverRow(2, 7, "Driver A", "A", "AAA", "Team X")))
	api := newFakeAPI(t, routes)

	got, err := api.service().DriverStandings(context.Background(), synthRace(2))
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0].Points != 75 || got[0].DriverName != "Driver A" || got[0].TeamName != "Team X" {
		t.Errorf("got %+v, want a single row of 75 points for Driver A", got)
	}
	if hits := api.hitCount(of1("championship_drivers", "meeting_key", "101")); hits != 0 {
		t.Errorf("earlier weekend requested %d times, want 0", hits)
	}
}

func TestConstructorStandingsUseSelectedWeekendWhenItHasData(t *testing.T) {
	routes := seasonRoutes(3)
	routes[of1("championship_teams", "meeting_key", "101")] = inline(list(teamStandingRow(101, 1, "Team X", 1, 120)))
	routes[of1("championship_teams", "meeting_key", "102")] = inline(list(teamStandingRow(102, 2, "Team X", 1, 150)))
	api := newFakeAPI(t, routes)

	got, err := api.service().ConstructorStandings(context.Background(), synthRace(2))
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0].Points != 150 || got[0].TeamName != "Team X" {
		t.Errorf("got %+v, want a single row of 150 points for Team X", got)
	}
	if hits := api.hitCount(of1("championship_teams", "meeting_key", "101")); hits != 0 {
		t.Errorf("earlier weekend requested %d times, want 0", hits)
	}
}

// --- fallback to an earlier race ---

// OpenF1 has no standings for round 5 yet, so the latest earlier weekend that has them is used.
// The search walks back one weekend at a time and never looks at later weekends.
func TestDriverStandingsFallBackToLatestEarlierRaceWithData(t *testing.T) {
	api := newFakeAPI(t, bahrainRoutes())
	chinese := f1.Race{Season: 2024, Round: 5, Name: "Chinese Grand Prix", MeetingKey: 1233}

	got, err := api.service().DriverStandings(context.Background(), chinese)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 20 || got[0].DriverName != "Max VERSTAPPEN" || got[0].Points != 26 {
		t.Fatalf("got %d rows leader %+v, want Bahrain's 20 rows led by Verstappen on 26", len(got), got[0])
	}
	for _, meeting := range []string{"1233", "1232", "1231", "1230", "1229"} {
		if hits := api.hitCount(of1("championship_drivers", "meeting_key", meeting)); hits != 1 {
			t.Errorf("meeting %s requested %d times, want 1", meeting, hits)
		}
	}
	if hits := api.hitCount(of1("championship_drivers", "meeting_key", "1234")); hits != 0 {
		t.Errorf("later meeting 1234 requested %d times, want 0", hits)
	}
}

func TestConstructorStandingsFallBackToLatestEarlierRaceWithData(t *testing.T) {
	api := newFakeAPI(t, bahrainRoutes())
	chinese := f1.Race{Season: 2024, Round: 5, Name: "Chinese Grand Prix", MeetingKey: 1233}

	got, err := api.service().ConstructorStandings(context.Background(), chinese)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 10 || got[0].TeamName != "Red Bull Racing" || got[0].Points != 44 {
		t.Errorf("got %d rows leader %+v, want Bahrain's 10 rows led by Red Bull on 44", len(got), got[0])
	}
}

// Standings are not published until a race has run, so a future race (the last on the calendar,
// or one past the end of the known calendar) shows the latest standings available.
func TestStandingsForFutureRaceUseLatestAvailable(t *testing.T) {
	tests := []struct {
		name string
		race f1.Race
	}{
		{"last race of the season", f1.Race{Season: 2024, Round: 24, Name: "Abu Dhabi Grand Prix", MeetingKey: 1252}},
		{"round beyond the calendar", f1.Race{Season: 2024, Round: 99, Name: "Not Yet Scheduled", MeetingKey: 9999}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newFakeAPI(t, bahrainRoutes())
			svc := api.service()

			drivers, err := svc.DriverStandings(context.Background(), tt.race)
			if err != nil {
				t.Fatal(err)
			}
			teams, err := svc.ConstructorStandings(context.Background(), tt.race)
			if err != nil {
				t.Fatal(err)
			}

			if len(drivers) != 20 || drivers[0].Points != 26 {
				t.Errorf("drivers: got %d rows, want Bahrain's 20", len(drivers))
			}
			if len(teams) != 10 || teams[0].Points != 44 {
				t.Errorf("teams: got %d rows, want Bahrain's 10", len(teams))
			}
		})
	}
}

// The selected round caps the search: data that exists only for a later weekend is never used.
func TestStandingsNeverUseALaterRace(t *testing.T) {
	routes := seasonRoutes(3)
	routes[of1("championship_drivers", "meeting_key", "103")] = inline(list(driverStandingRow(103, 3, 7, 1, 99)))
	routes[of1("championship_teams", "meeting_key", "103")] = inline(list(teamStandingRow(103, 3, "Team X", 1, 99)))
	api := newFakeAPI(t, routes)

	drivers, err1 := api.service().DriverStandings(context.Background(), synthRace(2))
	teams, err2 := api.service().ConstructorStandings(context.Background(), synthRace(2))

	if err1 != nil || err2 != nil {
		t.Fatalf("errors: %v, %v", err1, err2)
	}
	if len(drivers) != 0 || len(teams) != 0 {
		t.Errorf("got %d driver rows and %d team rows, want none (only round 3 has data)", len(drivers), len(teams))
	}
}

// With no standings anywhere in the season the answer is empty, not an error, after trying every weekend once.
func TestStandingsWithNoDataAnywhere(t *testing.T) {
	api := newFakeAPI(t, seasonRoutes(3))

	drivers, err1 := api.service().DriverStandings(context.Background(), synthRace(3))
	teams, err2 := api.service().ConstructorStandings(context.Background(), synthRace(3))

	if err1 != nil || err2 != nil {
		t.Fatalf("errors: %v, %v", err1, err2)
	}
	if len(drivers) != 0 || len(teams) != 0 {
		t.Errorf("got %d driver rows and %d team rows, want none", len(drivers), len(teams))
	}
	for _, meeting := range []string{"101", "102", "103"} {
		if hits := api.hitCount(of1("championship_drivers", "meeting_key", meeting)); hits != 1 {
			t.Errorf("drivers for meeting %s requested %d times, want 1", meeting, hits)
		}
	}
}

// A zero-value race (round 0) matches no weekend, so nothing is returned and nothing breaks.
func TestStandingsForZeroRaceAreEmpty(t *testing.T) {
	api := newFakeAPI(t, bahrainRoutes())

	got, err := api.service().DriverStandings(context.Background(), f1.Race{Season: 2024})

	if err != nil || len(got) != 0 {
		t.Errorf("got %d rows err=%v, want empty and no error", len(got), err)
	}
}

// --- ordering and naming ---

// Rows are ordered by position whatever order OpenF1 sends; a missing position sorts last and ties keep API order.
func TestDriverStandingsOrdering(t *testing.T) {
	routes := seasonRoutes(1)
	routes[of1("championship_drivers", "meeting_key", "101")] = inline(list(
		driverStandingRow(101, 1, 3, 3, 10),
		driverStandingRow(101, 1, 8, nil, 0),
		driverStandingRow(101, 1, 1, 1, 30),
		driverStandingRow(101, 1, 2, 2, 20),
		driverStandingRow(101, 1, 9, nil, 0),
	))
	routes[of1("drivers", "meeting_key", "101")] = inline(list(
		driverRow(1, 1, "One", "One", "ONE", "Team A"),
		driverRow(1, 2, "", "Two", "TWO", "Team B"),
	))
	api := newFakeAPI(t, routes)

	got, err := api.service().DriverStandings(context.Background(), synthRace(1))
	if err != nil {
		t.Fatal(err)
	}

	wantNumbers := []int{1, 2, 3, 8, 9}
	if len(got) != len(wantNumbers) {
		t.Fatalf("got %d rows, want %d", len(got), len(wantNumbers))
	}
	for i, n := range wantNumbers {
		if got[i].DriverNumber != n {
			t.Errorf("rows[%d] = #%d, want #%d", i, got[i].DriverNumber, n)
		}
	}
	// names: full name, then last name, then "Driver N" with no team
	if got[0].DriverName != "One" || got[0].TeamName != "Team A" {
		t.Errorf("rows[0] = %q / %q, want One / Team A", got[0].DriverName, got[0].TeamName)
	}
	if got[1].DriverName != "Two" || got[1].TeamName != "Team B" {
		t.Errorf("rows[1] = %q / %q, want Two / Team B", got[1].DriverName, got[1].TeamName)
	}
	if got[2].DriverName != "Driver 3" || got[2].TeamName != "" {
		t.Errorf("rows[2] = %q / %q, want Driver 3 and no team", got[2].DriverName, got[2].TeamName)
	}
	if got[3].Position != 0 || got[4].Position != 0 {
		t.Errorf("unranked rows have positions %d and %d, want 0", got[3].Position, got[4].Position)
	}
}

func TestConstructorStandingsOrdering(t *testing.T) {
	routes := seasonRoutes(1)
	routes[of1("championship_teams", "meeting_key", "101")] = inline(list(
		teamStandingRow(101, 1, "Third", 3, 5),
		teamStandingRow(101, 1, "Unranked", nil, 0),
		teamStandingRow(101, 1, "First", 1, 50),
		teamStandingRow(101, 1, "Second", 2, 25),
	))
	api := newFakeAPI(t, routes)

	got, err := api.service().ConstructorStandings(context.Background(), synthRace(1))
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"First", "Second", "Third", "Unranked"}
	if len(got) != len(want) {
		t.Fatalf("got %d rows, want %d", len(got), len(want))
	}
	for i, name := range want {
		if got[i].TeamName != name {
			t.Errorf("rows[%d] = %q, want %q", i, got[i].TeamName, name)
		}
	}
	if got[3].Position != 0 {
		t.Errorf("unranked row position = %d, want 0", got[3].Position)
	}
}

// --- sprint weekends (port of the C# dedup cases) ---

// On a sprint weekend OpenF1 reports standings twice for the same meeting: once after the sprint session
// and once after the race. Each driver must appear once, with the latest (race) standing.
// Recorded from the real API for China 2024 (meeting 1233, sprint session 9672, race session 9673).
func TestDriverStandingsOnSprintWeekendListEachDriverOnce(t *testing.T) {
	routes := bahrainRoutes()
	routes[of1("championship_drivers", "meeting_key", "1233")] = fixture("champ_drivers_sprint_1233.json")
	routes[of1("sessions", "meeting_key", "1233")] = fixture("sessions_1233.json")
	routes[of1("drivers", "meeting_key", "1233")] = fixture("drivers_1233.json")
	api := newFakeAPI(t, routes)
	chinese := f1.Race{Season: 2024, Round: 5, Name: "Chinese Grand Prix", MeetingKey: 1233}

	got, err := api.service().DriverStandings(context.Background(), chinese)
	if err != nil {
		t.Fatal(err)
	}

	// 21 drivers raced in China; each must appear exactly once
	seen := map[int]int{}
	for _, s := range got {
		seen[s.DriverNumber]++
	}
	for number, n := range seen {
		if n != 1 {
			t.Errorf("driver #%d listed %d times, want once", number, n)
		}
	}
	if len(got) != 21 {
		t.Errorf("got %d rows, want 21", len(got))
	}
	// the race session's standing wins: Verstappen has 100 points after the race, 85 after the sprint
	if len(got) > 0 && (got[0].DriverNumber != 1 || got[0].Points != 100) {
		t.Errorf("leader = %+v, want #1 on 100 points (after the race, not the sprint)", got[0])
	}
}

func TestConstructorStandingsOnSprintWeekendListEachTeamOnce(t *testing.T) {
	routes := bahrainRoutes()
	routes[of1("championship_teams", "meeting_key", "1233")] = fixture("champ_teams_sprint_1233.json")
	routes[of1("sessions", "meeting_key", "1233")] = fixture("sessions_1233.json")
	api := newFakeAPI(t, routes)
	chinese := f1.Race{Season: 2024, Round: 5, Name: "Chinese Grand Prix", MeetingKey: 1233}

	got, err := api.service().ConstructorStandings(context.Background(), chinese)
	if err != nil {
		t.Fatal(err)
	}

	seen := map[string]int{}
	for _, s := range got {
		seen[s.TeamName]++
	}
	for team, n := range seen {
		if n != 1 {
			t.Errorf("team %q listed %d times, want once", team, n)
		}
	}
	if len(got) != 10 {
		t.Errorf("got %d rows, want 10", len(got))
	}
	if len(got) > 0 && (got[0].TeamName != "Red Bull Racing" || got[0].Points != 188) {
		t.Errorf("leader = %+v, want Red Bull Racing on 188 (after the race, not the sprint)", got[0])
	}
}

// TestDriverStandingsNameStandInsFromEarlierWeekends covers a one-off stand-in who scored at an earlier
// round: this weekend's roster lacks them, so their name and team come from the round they raced.
func TestDriverStandingsNameStandInsFromEarlierWeekends(t *testing.T) {
	routes := seasonRoutes(3)
	routes[of1("championship_drivers", "meeting_key", "103")] = inline(list(
		driverStandingRow(103, 3, 7, 1, 75),
		driverStandingRow(103, 3, 38, 2, 6),
	))
	routes[of1("drivers", "meeting_key", "103")] = inline(list(driverRow(3, 7, "Driver A", "A", "AAA", "Team X")))
	routes[of1("drivers", "driver_number", "38")] = inline(list(
		jsonOf(m{"meeting_key": 101, "session_key": 1001, "driver_number": 38, "full_name": "Stand In", "team_name": "Team Y"}),
		jsonOf(m{"meeting_key": 200, "session_key": 2001, "driver_number": 38, "full_name": "Stand In", "team_name": "Later Team"}),
	))
	api := newFakeAPI(t, routes)

	got, err := api.service().DriverStandings(context.Background(), synthRace(3))
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 || got[1].DriverName != "Stand In" || got[1].TeamName != "Team Y" {
		t.Errorf("got %+v, want the stand-in named from their entry at or before this weekend", got)
	}
}

// TestDriverStandingsTakeRowsFromTheLastSessionByDate covers a sprint weekend whose race has a lower
// session key than its sprint, and a driver who scored nothing in the race but was passed by someone who did:
// every row must come from the race session, so positions stay unique.
func TestDriverStandingsTakeRowsFromTheLastSessionByDate(t *testing.T) {
	routes := seasonRoutes(1)
	routes[of1("sessions", "meeting_key", "101")] = inline(list(
		jsonOf(m{"session_key": 900, "meeting_key": 101, "session_name": "Sprint", "date_start": "2024-03-01T12:00:00+00:00"}),
		jsonOf(m{"session_key": 800, "meeting_key": 101, "session_name": "Race", "date_start": "2024-03-02T12:00:00+00:00"}),
	))
	routes[of1("championship_drivers", "meeting_key", "101")] = inline(list(
		jsonOf(m{"meeting_key": 101, "session_key": 900, "driver_number": 7, "position_current": 1, "points_current": 8}),
		jsonOf(m{"meeting_key": 101, "session_key": 900, "driver_number": 9, "position_current": 2, "points_current": 5}),
		jsonOf(m{"meeting_key": 101, "session_key": 800, "driver_number": 7, "position_current": 2, "points_current": 8}),
		jsonOf(m{"meeting_key": 101, "session_key": 800, "driver_number": 9, "position_current": 1, "points_current": 30}),
	))
	routes[of1("drivers", "meeting_key", "101")] = inline(list(
		driverRow(800, 7, "Driver Seven", "Seven", "SEV", "Team X"),
		driverRow(800, 9, "Driver Nine", "Nine", "NIN", "Team Y"),
	))
	api := newFakeAPI(t, routes)

	got, err := api.service().DriverStandings(context.Background(), synthRace(1))
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 || got[0].DriverNumber != 9 || got[0].Position != 1 || got[1].DriverNumber != 7 || got[1].Position != 2 {
		t.Errorf("got %+v, want #9 P1 then #7 P2 from the race session", got)
	}
}
