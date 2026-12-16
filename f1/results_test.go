package f1_test

import (
	"context"
	"testing"

	"github.com/jntm7/pitterm/f1"
)

// resultRow builds one /session_result row. gap is raw JSON; "" omits the field entirely.
func resultRow(position any, number int, gap string, flags m) string {
	row := m{"driver_number": number, "number_of_laps": 50, "points": 0.0, "position": position}
	for k, v := range flags {
		row[k] = v
	}
	s := jsonOf(row)
	if gap != "" {
		s = s[:len(s)-1] + `,"gap_to_leader":` + gap + "}"
	}
	return s
}

// resultsAPI serves one session's results plus a small roster, for synthetic cases.
func resultsAPI(t *testing.T, rows ...string) *fakeAPI {
	t.Helper()
	return newFakeAPI(t, map[string]reply{
		of1("session_result", "session_key", "77"): inline(list(rows...)),
		of1("drivers", "meeting_key", "5"): inline(list(
			driverRow(70, 1, "Ann ALPHA", "Alpha", "ALP", "Team One"),
			driverRow(70, 2, "", "Bravo", "BRA", "Team Two"),
			driverRow(70, 3, "", "", "CHA", "Team Three"),
		)),
	})
}

var synthSession = f1.Session{Name: "Race", MeetingKey: 5, SessionKey: 77}

// --- recorded race ---

// The recorded Bahrain race: 20 classified drivers, best first, with names, teams, laps, points and gaps.
func TestResultsForRecordedRace(t *testing.T) {
	api := newFakeAPI(t, bahrainRoutes())

	got, err := api.service().Results(context.Background(), bahrainRaceSes)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 20 {
		t.Fatalf("got %d results, want 20", len(got))
	}
	for i, r := range got {
		if r.Position != i+1 {
			t.Errorf("results[%d].Position = %d, want %d", i, r.Position, i+1)
		}
		if r.Status != "" {
			t.Errorf("results[%d] (%s) status = %q, want none: everyone classified", i, r.DriverName, r.Status)
		}
	}

	tests := []struct {
		index int
		want  f1.Result
	}{
		{0, f1.Result{Position: 1, DriverNumber: 1, DriverName: "Max VERSTAPPEN", TeamName: "Red Bull Racing", Laps: 57, Points: 26, GapToLeader: ""}},
		{1, f1.Result{Position: 2, DriverNumber: 11, DriverName: "Sergio PEREZ", TeamName: "Red Bull Racing", Laps: 57, Points: 18, GapToLeader: "+22.457s"}},
		{9, f1.Result{Position: 10, DriverNumber: 18, DriverName: "Lance STROLL", TeamName: "Aston Martin", Laps: 57, Points: 1, GapToLeader: "+93.216s"}},
		{10, f1.Result{Position: 11, DriverNumber: 24, DriverName: "ZHOU Guanyu", TeamName: "Kick Sauber", Laps: 56, Points: 0, GapToLeader: "+1 LAP"}},
		{19, f1.Result{Position: 20, DriverNumber: 2, DriverName: "Logan SARGEANT", TeamName: "Williams", Laps: 55, Points: 0, GapToLeader: "+2 LAPS"}},
	}
	for _, tt := range tests {
		if got[tt.index] != tt.want {
			t.Errorf("results[%d] = %+v, want %+v", tt.index, got[tt.index], tt.want)
		}
	}
}

// --- recorded qualifying ---

// Qualifying gaps come as [Q1, Q2, Q3] arrays; the last segment the driver reached is shown.
// The pole sitter's own gap is zero and renders as blank.
func TestResultsForRecordedQualifying(t *testing.T) {
	api := newFakeAPI(t, bahrainRoutes())

	got, err := api.service().Results(context.Background(), bahrainQualSes)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 20 {
		t.Fatalf("got %d results, want 20", len(got))
	}

	tests := []struct {
		position int
		number   int
		gap      string
		why      string
	}{
		{1, 1, "", "pole sitter: Q3 gap is 0.0"},
		{2, 16, "+0.228s", "Q3 gap, not the better Q2 gap of 0.0"},
		{3, 63, "+0.306s", "Q3 gap"},
		{4, 55, "+0.328s", "Q3 gap, not the Q1 gap of 0.0"},
		{10, 27, "+1.323s", "last Q3 runner"},
		{11, 22, "+0.964s", "out in Q2: last non-null is the Q2 gap"},
		{15, 20, "+1.364s", "out in Q2"},
		{16, 77, "+0.847s", "out in Q1: only the Q1 gap exists"},
		{20, 10, "+1.039s", "out in Q1"},
	}
	for _, tt := range tests {
		r := got[tt.position-1]
		if r.Position != tt.position || r.DriverNumber != tt.number || r.GapToLeader != tt.gap {
			t.Errorf("P%d = #%d gap %q, want #%d gap %q (%s)", tt.position, r.DriverNumber, r.GapToLeader, tt.number, tt.gap, tt.why)
		}
	}
	if got[0].DriverName != "Max VERSTAPPEN" || got[0].TeamName != "Red Bull Racing" {
		t.Errorf("pole = %s / %s, want roster names", got[0].DriverName, got[0].TeamName)
	}
}

// --- gap formats ---

// OpenF1's gap_to_leader is a number, a string, an array of segment gaps, null or absent.
func TestResultsGapFormats(t *testing.T) {
	tests := []struct {
		name string
		raw  string // "" omits the field
		want string
	}{
		{"leader zero", `0`, ""},
		{"seconds", `22.457`, "+22.457s"},
		{"seconds are padded to three places", `1.5`, "+1.500s"},
		{"more than a minute", `93.216`, "+93.216s"},
		{"one lap down", `"+1 LAP"`, "+1 LAP"},
		{"several laps down", `"+2 LAPS"`, "+2 LAPS"},
		{"empty string", `""`, ""},
		{"null", `null`, ""},
		{"field absent", ``, ""},
		{"array uses last segment", `[0.334,0.0,0.228]`, "+0.228s"},
		{"array ending in zero is the leader", `[0.122,0.209,0.0]`, ""},
		{"array skips trailing nulls", `[0.572,0.964,null]`, "+0.964s"},
		{"array with one segment", `[0.847,null,null]`, "+0.847s"},
		{"array of nulls", `[null,null,null]`, ""},
		{"empty array", `[]`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := resultsAPI(t, resultRow(1, 1, tt.raw, nil))

			got, err := api.service().Results(context.Background(), synthSession)
			if err != nil || len(got) != 1 {
				t.Fatalf("got %d results err=%v, want 1", len(got), err)
			}
			if got[0].GapToLeader != tt.want {
				t.Errorf("gap for %q = %q, want %q", tt.raw, got[0].GapToLeader, tt.want)
			}
		})
	}
}

// --- status ---

// DNF, DNS and DSQ become a status label; DSQ outranks the other two when flags overlap.
func TestResultsStatus(t *testing.T) {
	tests := []struct {
		name  string
		flags m
		want  string
	}{
		{"classified", m{}, ""},
		{"did not finish", m{"dnf": true}, "DNF"},
		{"did not start", m{"dns": true}, "DNS"},
		{"disqualified", m{"dsq": true}, "DSQ"},
		{"disqualified after retiring", m{"dsq": true, "dnf": true}, "DSQ"},
		{"did not start beats did not finish", m{"dns": true, "dnf": true}, "DNS"},
		{"flags false", m{"dnf": false, "dns": false, "dsq": false}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := resultsAPI(t, resultRow(1, 1, `0`, tt.flags))

			got, err := api.service().Results(context.Background(), synthSession)
			if err != nil || len(got) != 1 {
				t.Fatalf("got %d results err=%v, want 1", len(got), err)
			}
			if got[0].Status != tt.want {
				t.Errorf("status = %q, want %q", got[0].Status, tt.want)
			}
		})
	}
}

// --- ordering ---

// Drivers with no position (retired, did not start) sort after every classified driver and keep OpenF1's order among themselves.
func TestResultsNilPositionSortsLast(t *testing.T) {
	api := resultsAPI(t,
		resultRow(nil, 5, ``, m{"dnf": true}),
		resultRow(2, 2, `3.2`, nil),
		resultRow(nil, 7, ``, m{"dns": true}),
		resultRow(1, 1, `0`, nil),
		resultRow(3, 3, `9.9`, nil),
	)

	got, err := api.service().Results(context.Background(), synthSession)
	if err != nil {
		t.Fatal(err)
	}

	wantNumbers := []int{1, 2, 3, 5, 7}
	wantPositions := []int{1, 2, 3, 0, 0}
	if len(got) != len(wantNumbers) {
		t.Fatalf("got %d results, want %d", len(got), len(wantNumbers))
	}
	for i := range got {
		if got[i].DriverNumber != wantNumbers[i] || got[i].Position != wantPositions[i] {
			t.Errorf("results[%d] = #%d P%d, want #%d P%d", i, got[i].DriverNumber, got[i].Position, wantNumbers[i], wantPositions[i])
		}
	}
	if got[3].Status != "DNF" || got[4].Status != "DNS" {
		t.Errorf("statuses = %q, %q; want DNF, DNS", got[3].Status, got[4].Status)
	}
}

// --- names ---

// Names and teams come from the weekend's roster: full name first, then last name, then "Driver N".
func TestResultsNamesComeFromRoster(t *testing.T) {
	api := resultsAPI(t,
		resultRow(1, 1, `0`, nil),
		resultRow(2, 2, `1.0`, nil),
		resultRow(3, 3, `2.0`, nil),
		resultRow(4, 99, `3.0`, nil),
	)

	got, err := api.service().Results(context.Background(), synthSession)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		index      int
		name, team string
	}{
		{0, "Ann ALPHA", "Team One"},
		{1, "Bravo", "Team Two"},
		{2, "Driver 3", "Team Three"},
		{3, "Driver 99", ""},
	}
	for _, tt := range tests {
		if got[tt.index].DriverName != tt.name || got[tt.index].TeamName != tt.team {
			t.Errorf("results[%d] = %q / %q, want %q / %q", tt.index, got[tt.index].DriverName, got[tt.index].TeamName, tt.name, tt.team)
		}
	}
}

// --- empty ---

// A session that has not been classified yet (OpenF1 404) is an empty list and does not need the roster.
func TestResultsNotYetAvailable(t *testing.T) {
	api := newFakeAPI(t, map[string]reply{})

	got, err := api.service().Results(context.Background(), synthSession)

	if err != nil || len(got) != 0 {
		t.Errorf("got %d results err=%v, want empty and no error", len(got), err)
	}
	if hits := api.hitCount(of1("drivers", "meeting_key", "5")); hits != 0 {
		t.Errorf("roster requested %d times for an empty session, want 0", hits)
	}
}

// Points are carried through as OpenF1 reports them, including half points.
func TestResultsPointsAreCarriedThrough(t *testing.T) {
	api := resultsAPI(t, `{"position":1,"driver_number":1,"number_of_laps":3,"points":12.5,"gap_to_leader":0}`)

	got, err := api.service().Results(context.Background(), synthSession)

	if err != nil || len(got) != 1 || got[0].Points != 12.5 || got[0].Laps != 3 {
		t.Errorf("got %+v err=%v, want 12.5 points and 3 laps", got, err)
	}
}
