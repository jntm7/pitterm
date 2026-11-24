package f1_test

import (
	"context"
	"testing"
	"time"

	"github.com/jntm7/pitterm/f1"
)

// jolpicaBody builds a Jolpica /drivers response from driver objects.
func jolpicaBody(drivers ...m) string {
	return jsonOf(m{"MRData": m{"DriverTable": m{"Drivers": drivers}}})
}

// profile is one Jolpica driver object.
func profile(code, number, nationality, dob string) m {
	return m{"driverId": code, "code": code, "permanentNumber": number, "nationality": nationality, "dateOfBirth": dob}
}

// driversAPI serves one weekend roster (meeting 1, season 2024) and a Jolpica answer.
func driversAPI(t *testing.T, roster []string, jp reply) *fakeAPI {
	t.Helper()
	return newFakeAPI(t, map[string]reply{
		of1("drivers", "meeting_key", "1"): inline(list(roster...)),
		jolpicaKey(2024):                   jp,
	})
}

var driversRace = f1.Race{Season: 2024, Round: 1, Name: "Test GP", MeetingKey: 1}

// --- recorded roster ---

// The recorded Bahrain weekend: 20 drivers, one entry each (the API repeats every driver per session),
// ordered by team name then car number, with Jolpica nationality and birth date filled in.
func TestDriversFromRecordedWeekend(t *testing.T) {
	api := newFakeAPI(t, bahrainRoutes())

	got, err := api.service().Drivers(context.Background(), bahrainRace)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 20 {
		t.Fatalf("got %d drivers, want 20", len(got))
	}

	// team order, then number within a team
	wantOrder := []struct {
		team    string
		numbers [2]int
	}{
		{"Alpine", [2]int{10, 31}}, {"Aston Martin", [2]int{14, 18}}, {"Ferrari", [2]int{16, 55}},
		{"Haas F1 Team", [2]int{20, 27}}, {"Kick Sauber", [2]int{24, 77}}, {"McLaren", [2]int{4, 81}},
		{"Mercedes", [2]int{44, 63}}, {"RB", [2]int{3, 22}}, {"Red Bull Racing", [2]int{1, 11}}, {"Williams", [2]int{2, 23}},
	}
	for i, w := range wantOrder {
		a, b := got[2*i], got[2*i+1]
		if a.TeamName != w.team || b.TeamName != w.team || a.Number != w.numbers[0] || b.Number != w.numbers[1] {
			t.Errorf("rows %d-%d = %s #%d, %s #%d; want %s #%d, #%d", 2*i, 2*i+1, a.TeamName, a.Number, b.TeamName, b.Number, w.team, w.numbers[0], w.numbers[1])
		}
	}

	// every driver is enriched, and Verstappen (#1 in 2024) gets his own profile, not Norris's (Jolpica lists #1 for NOR)
	byNumber := map[int]f1.Driver{}
	for _, d := range got {
		byNumber[d.Number] = d
		if d.Nationality == "" || d.DateOfBirth.IsZero() {
			t.Errorf("#%d %s has no Jolpica profile: %+v", d.Number, d.FullName, d)
		}
	}
	wantVer := f1.Driver{Number: 1, FullName: "Max VERSTAPPEN", Acronym: "VER", TeamName: "Red Bull Racing", TeamColour: "3671c6", Nationality: "Dutch", DateOfBirth: time.Date(1997, 9, 30, 0, 0, 0, 0, time.UTC)}
	if ver := byNumber[1]; ver != wantVer {
		t.Errorf("Verstappen = %+v, want %+v", ver, wantVer)
	}
	if nor := byNumber[4]; nor.Nationality != "British" || nor.DateOfBirth != time.Date(1999, 11, 13, 0, 0, 0, 0, time.UTC) {
		t.Errorf("Norris (#4 in 2024) = %+v, want British born 1999-11-13", nor)
	}
	if ric := byNumber[3]; ric.Nationality != "Australian" {
		t.Errorf("Ricciardo (#3, same Jolpica number as Verstappen) = %+v, want Australian", ric)
	}
}

// --- roster selection ---

// Only the weekend's last session counts, so a driver who only drove Practice 1 (a stand-in) is not on the team.
func TestDriversUseOnlyTheLastSession(t *testing.T) {
	api := driversAPI(t, []string{
		driverRow(10, 1, "Reg ULAR", "Ular", "REG", "Team A"),
		driverRow(10, 50, "Fp One STANDIN", "Standin", "STA", "Team A"),
		driverRow(10, 2, "Sec OND", "Ond", "SEC", "Team B"),
		driverRow(11, 1, "Reg ULAR", "Ular", "REG", "Team A"),
		driverRow(11, 2, "Sec OND", "Ond", "SEC", "Team B"),
	}, failing())

	got, err := api.service().Drivers(context.Background(), driversRace)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 || got[0].Number != 1 || got[1].Number != 2 {
		t.Errorf("got %+v, want only #1 and #2 (the stand-in #50 drove only Practice 1)", got)
	}
}

// The weekend's last session is the latest one by date, even when its session key is not the highest.
// OpenF1 does this on real weekends: in 2023 meeting 1215 (Hungary) Practice 1 has the highest key (9223)
// and /drivers for that session lists 35 entries, so the roster must not be taken from it.
func TestDriversUseChronologicallyLastSessionNotHighestKey(t *testing.T) {
	sess := func(key int, name, start string) string {
		return jsonOf(m{"session_key": key, "meeting_key": 1, "session_name": name, "date_start": start})
	}
	api := newFakeAPI(t, map[string]reply{
		of1("drivers", "meeting_key", "1"): inline(list(
			driverRow(20, 1, "Reg ULAR", "Ular", "REG", "Team A"),
			driverRow(20, 2, "Sec OND", "Ond", "SEC", "Team B"),
			driverRow(99, 1, "Reg ULAR", "Ular", "REG", "Team A"),
			driverRow(99, 2, "Sec OND", "Ond", "SEC", "Team B"),
			driverRow(99, 50, "Old DRIVER", "Driver", "OLD", "Team C"),
		)),
		of1("sessions", "meeting_key", "1"): inline(list(
			sess(99, "Practice 1", "2023-07-21T11:30:00+00:00"),
			sess(20, "Race", "2023-07-23T13:00:00+00:00"),
		)),
		jolpicaKey(2024): failing(),
	})

	got, err := api.service().Drivers(context.Background(), driversRace)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 || got[0].Number != 1 || got[1].Number != 2 {
		t.Errorf("got %+v, want only #1 and #2 from the Race session", got)
	}
}

// Entries with no team are not listed.
func TestDriversWithoutTeamAreSkipped(t *testing.T) {
	api := driversAPI(t, []string{
		driverRow(10, 1, "Reg ULAR", "Ular", "REG", "Team A"),
		driverRow(10, 60, "No TEAM", "Team", "NOT", ""),
		driverRow(10, 61, "Blank TEAM", "Team", "BLK", "   "),
	}, failing())

	got, err := api.service().Drivers(context.Background(), driversRace)

	if err != nil || len(got) != 1 || got[0].Number != 1 {
		t.Errorf("got %+v err=%v, want only #1", got, err)
	}
}

// Names: full name, then last name, then "Driver N".
func TestDriversNameFallbacks(t *testing.T) {
	api := driversAPI(t, []string{
		driverRow(10, 1, "Full NAME", "Name", "AAA", "Team A"),
		driverRow(10, 2, "", "Lastonly", "BBB", "Team B"),
		driverRow(10, 3, "", "", "CCC", "Team C"),
	}, failing())

	got, err := api.service().Drivers(context.Background(), driversRace)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"Full NAME", "Lastonly", "Driver 3"}
	for i, name := range want {
		if got[i].FullName != name {
			t.Errorf("drivers[%d].FullName = %q, want %q", i, got[i].FullName, name)
		}
	}
}

// No roster published yet is an empty list, not an error.
func TestDriversNoneYet(t *testing.T) {
	api := newFakeAPI(t, nil)

	got, err := api.service().Drivers(context.Background(), driversRace)

	if err != nil || len(got) != 0 {
		t.Errorf("got %d drivers err=%v, want empty and no error", len(got), err)
	}
}

// --- Jolpica enrichment ---

// Profiles match by three-letter code first and car number second; the match is case-insensitive.
func TestDriversJolpicaMatching(t *testing.T) {
	tests := []struct {
		name        string
		driver      string // OpenF1 roster row
		profiles    []m
		wantNation  string
		wantBirthYY int // 0 when no profile should match
	}{
		{
			name:        "code match is case-insensitive",
			driver:      driverRow(10, 7, "Ver Stappen", "Stappen", "ver", "Team A"),
			profiles:    []m{profile("VER", "33", "Dutch", "1997-09-30")},
			wantNation:  "Dutch",
			wantBirthYY: 1997,
		},
		{
			name:   "code wins over number: a #1 champion keeps his own profile",
			driver: driverRow(10, 1, "Ver Stappen", "Stappen", "VER", "Team A"),
			profiles: []m{
				profile("VER", "33", "Dutch", "1997-09-30"),
				profile("NOR", "1", "British", "1999-11-13"),
			},
			wantNation:  "Dutch",
			wantBirthYY: 1997,
		},
		{
			name:   "number is the fallback when the code is unknown",
			driver: driverRow(10, 44, "Lew Is", "Is", "XXX", "Team A"),
			profiles: []m{
				profile("HAM", "44", "British", "1985-01-07"),
				profile("RUS", "63", "British", "1998-02-15"),
			},
			wantNation:  "British",
			wantBirthYY: 1985,
		},
		{
			name:        "no code and no number match leaves the profile empty",
			driver:      driverRow(10, 77, "Nob ODY", "Ody", "NOB", "Team A"),
			profiles:    []m{profile("HAM", "44", "British", "1985-01-07")},
			wantNation:  "",
			wantBirthYY: 0,
		},
		{
			name:        "an unparseable birth date keeps the nationality and a zero date",
			driver:      driverRow(10, 5, "Bad Date", "Date", "BAD", "Team A"),
			profiles:    []m{profile("BAD", "5", "Danish", "sometime")},
			wantNation:  "Danish",
			wantBirthYY: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := driversAPI(t, []string{tt.driver}, inline(jolpicaBody(tt.profiles...)))

			got, err := api.service().Drivers(context.Background(), driversRace)
			if err != nil || len(got) != 1 {
				t.Fatalf("got %d drivers err=%v, want 1", len(got), err)
			}
			d := got[0]
			if d.Nationality != tt.wantNation {
				t.Errorf("nationality = %q, want %q", d.Nationality, tt.wantNation)
			}
			if tt.wantBirthYY == 0 {
				if !d.DateOfBirth.IsZero() {
					t.Errorf("date of birth = %v, want zero", d.DateOfBirth)
				}
			} else if d.DateOfBirth.Year() != tt.wantBirthYY {
				t.Errorf("date of birth = %v, want year %d", d.DateOfBirth, tt.wantBirthYY)
			}
		})
	}
}

// The Jolpica season is the race's season, not the current year.
func TestDriversAskJolpicaForTheRacesSeason(t *testing.T) {
	api := newFakeAPI(t, map[string]reply{
		of1("drivers", "meeting_key", "1"): inline(list(driverRow(10, 4, "Lan Do", "Do", "NOR", "Team A"))),
		jolpicaKey(2023):                   inline(jolpicaBody(profile("NOR", "4", "British", "1999-11-13"))),
	})

	got, err := api.service().Drivers(context.Background(), f1.Race{Season: 2023, Round: 1, MeetingKey: 1})

	if err != nil || len(got) != 1 || got[0].Nationality != "British" {
		t.Errorf("got %+v err=%v, want a British driver from the 2023 profile list", got, err)
	}
	if hits := api.hitCount(jolpicaKey(2023)); hits != 1 {
		t.Errorf("2023 profiles requested %d times, want 1", hits)
	}
}

// If Jolpica is down or returns junk, the drivers still come back, just without profile details.
func TestDriversSurviveJolpicaFailure(t *testing.T) {
	tests := []struct {
		name string
		jp   reply
	}{
		{"server error", failing()},
		{"rate limited", reply{status: 429, body: "{}"}},
		{"malformed body", inline("<html>nope</html>")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := driversAPI(t, []string{
				driverRow(10, 1, "Reg ULAR", "Ular", "REG", "Team A"),
				driverRow(10, 2, "Sec OND", "Ond", "SEC", "Team B"),
			}, tt.jp)

			got, err := api.service().Drivers(context.Background(), driversRace)

			if err != nil {
				t.Fatalf("Jolpica failure must not fail Drivers, got %v", err)
			}
			if len(got) != 2 {
				t.Fatalf("got %d drivers, want 2", len(got))
			}
			for _, d := range got {
				if d.Nationality != "" || !d.DateOfBirth.IsZero() {
					t.Errorf("#%d has profile details %q / %v despite the failure", d.Number, d.Nationality, d.DateOfBirth)
				}
			}
		})
	}
}

// A Jolpica route that does not exist at all (404) behaves like any other Jolpica failure.
func TestDriversSurviveMissingJolpica(t *testing.T) {
	api := newFakeAPI(t, map[string]reply{
		of1("drivers", "meeting_key", "1"): inline(list(driverRow(10, 1, "Reg ULAR", "Ular", "REG", "Team A"))),
	})

	got, err := api.service().Drivers(context.Background(), driversRace)

	if err != nil || len(got) != 1 {
		t.Errorf("got %d drivers err=%v, want 1 and no error", len(got), err)
	}
}

// --- SeasonDrivers ---

// SeasonDrivers returns the roster of the latest race that has driver data: later, not-yet-run weekends have none.
func TestSeasonDriversUseLatestRaceWithData(t *testing.T) {
	routes := bahrainRoutes() // only meeting 1229 has a roster
	api := newFakeAPI(t, routes)

	got, err := api.service().SeasonDrivers(context.Background(), 2024)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 20 || got[0].TeamName != "Alpine" {
		t.Errorf("got %d drivers (first %+v), want Bahrain's 20", len(got), got[0])
	}
	// it walked back from the last race and stopped at Bahrain
	for _, meeting := range []string{"1252", "1240", "1230", "1229"} {
		if hits := api.hitCount(of1("drivers", "meeting_key", meeting)); hits != 1 {
			t.Errorf("meeting %s requested %d times, want 1", meeting, hits)
		}
	}
	if hits := api.hitCount(of1("drivers", "meeting_key", "1228")); hits != 0 {
		t.Errorf("testing meeting 1228 requested %d times, want 0", hits)
	}
}

// When several races have data, the latest wins and the search stops there.
func TestSeasonDriversPreferLatestOfSeveral(t *testing.T) {
	routes := seasonRoutes(3)
	routes[of1("drivers", "meeting_key", "101")] = inline(list(driverRow(1, 1, "Early BIRD", "Bird", "EAR", "Team A")))
	routes[of1("drivers", "meeting_key", "102")] = inline(list(driverRow(2, 2, "Mid WAY", "Way", "MID", "Team B")))
	api := newFakeAPI(t, routes)

	got, err := api.service().SeasonDrivers(context.Background(), 2024)
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0].FullName != "Mid WAY" {
		t.Errorf("got %+v, want the roster of race 2", got)
	}
	if hits := api.hitCount(of1("drivers", "meeting_key", "101")); hits != 0 {
		t.Errorf("race 1 roster requested %d times, want 0", hits)
	}
}

// A season with no driver data at all is empty, not an error.
func TestSeasonDriversNoData(t *testing.T) {
	api := newFakeAPI(t, seasonRoutes(2))

	got, err := api.service().SeasonDrivers(context.Background(), 2024)

	if err != nil || len(got) != 0 {
		t.Errorf("got %d drivers err=%v, want empty and no error", len(got), err)
	}
}

// A season with no races is empty, not an error.
func TestSeasonDriversNoRaces(t *testing.T) {
	api := newFakeAPI(t, nil)

	got, err := api.service().SeasonDrivers(context.Background(), 2031)

	if err != nil || len(got) != 0 {
		t.Errorf("got %d drivers err=%v, want empty and no error", len(got), err)
	}
}
