package f1_test

import (
	"context"
	"testing"
	"time"

	"github.com/jntm7/pitterm/f1"
)

// --- Seasons ---

// Seasons lists every year from the one containing now down to the first season OpenF1 serves, newest first.
func TestSeasonsBounds(t *testing.T) {
	tests := []struct {
		name string
		now  time.Time
		want []int
	}{
		{"current year is first", time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC), []int{2026, 2025, 2024, 2023}},
		{"first season only", time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC), []int{2023}},
		{"last instant of the first season", time.Date(2023, 12, 31, 23, 59, 59, 0, time.UTC), []int{2023}},
		{"before OpenF1 data exists", time.Date(2022, 6, 1, 0, 0, 0, 0, time.UTC), nil},
		{"new year rolls the list forward", time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), []int{2027, 2026, 2025, 2024, 2023}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := f1.Seasons(tt.now)
			if len(got) != len(tt.want) {
				t.Fatalf("Seasons = %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("Seasons = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

// The oldest listed season is the exported FirstSeason constant, so UI and data layer agree.
func TestSeasonsEndAtFirstSeason(t *testing.T) {
	got := f1.Seasons(time.Date(2030, 5, 1, 0, 0, 0, 0, time.UTC))

	if got[len(got)-1] != f1.FirstSeason {
		t.Errorf("last season = %d, want FirstSeason %d", got[len(got)-1], f1.FirstSeason)
	}
}

// --- Races ---

// The recorded 2024 season: 24 Grand Prix weekends, names from /meetings, pre-season testing left out.
func TestRacesFromRecordedSeason(t *testing.T) {
	api := newFakeAPI(t, bahrainRoutes())

	races, err := api.service().Races(context.Background(), 2024)
	if err != nil {
		t.Fatal(err)
	}
	if len(races) != 24 {
		t.Fatalf("got %d races, want 24", len(races))
	}

	// spot-check the weekends the TUI shows first and last, and one that needs the meeting name
	tests := []struct {
		index int
		want  f1.Race
	}{
		{0, f1.Race{Season: 2024, Round: 1, Name: "Bahrain Grand Prix", Location: "Sakhir", Country: "Bahrain", MeetingKey: 1229, Date: time.Date(2024, 3, 2, 15, 0, 0, 0, time.UTC)}},
		{1, f1.Race{Season: 2024, Round: 2, Name: "Saudi Arabian Grand Prix", Location: "Jeddah", Country: "Saudi Arabia", MeetingKey: 1230, Date: time.Date(2024, 3, 9, 17, 0, 0, 0, time.UTC)}},
		{23, f1.Race{Season: 2024, Round: 24, Name: "Abu Dhabi Grand Prix", Location: "Yas Island", Country: "United Arab Emirates", MeetingKey: 1252, Date: time.Date(2024, 12, 8, 13, 0, 0, 0, time.UTC)}},
	}
	for _, tt := range tests {
		got := races[tt.index]
		if !got.Date.Equal(tt.want.Date) {
			t.Errorf("race %d date = %v, want %v", tt.index, got.Date, tt.want.Date)
		}
		got.Date, tt.want.Date = time.Time{}, time.Time{}
		if got != tt.want {
			t.Errorf("race %d = %+v, want %+v", tt.index, got, tt.want)
		}
	}

	// rounds are 1..24 in date order, and testing (meeting 1228) never appears
	for i, r := range races {
		if r.Round != i+1 {
			t.Errorf("races[%d].Round = %d, want %d", i, r.Round, i+1)
		}
		if i > 0 && r.Date.Before(races[i-1].Date) {
			t.Errorf("races[%d] (%s) is dated before races[%d]", i, r.Name, i-1)
		}
		if r.MeetingKey == 1228 || r.Name == "Pre-Season Testing" {
			t.Errorf("testing weekend listed as race: %+v", r)
		}
	}
}

// Italy hosts two races and the United States three; names come from the meeting, not the country, so every name is distinct.
func TestRacesNamesAreDistinctWhenCountriesRepeat(t *testing.T) {
	api := newFakeAPI(t, bahrainRoutes())

	races, err := api.service().Races(context.Background(), 2024)
	if err != nil {
		t.Fatal(err)
	}

	seen := map[string]bool{}
	for _, r := range races {
		if seen[r.Name] {
			t.Errorf("duplicate race name %q", r.Name)
		}
		seen[r.Name] = true
	}
	for _, want := range []string{"Emilia Romagna Grand Prix", "Italian Grand Prix", "Miami Grand Prix", "United States Grand Prix", "Las Vegas Grand Prix"} {
		if !seen[want] {
			t.Errorf("missing race %q", want)
		}
	}
}

// Synthetic calendars covering the rules that real data rarely exercises.
func TestRacesRules(t *testing.T) {
	tests := []struct {
		name     string
		sessions []string
		meetings []string
		want     []f1.Race // Round, Name and MeetingKey are compared
	}{
		{
			name: "cancelled races are skipped and rounds stay consecutive",
			sessions: []string{
				raceSession(1, "Aland", "Alpha", "2024-03-01T12:00:00+00:00", false),
				raceSession(2, "Bland", "Beta", "2024-03-08T12:00:00+00:00", true),
				raceSession(3, "Cland", "Gamma", "2024-03-15T12:00:00+00:00", false),
			},
			meetings: []string{meetingRow(1, "Alpha GP"), meetingRow(2, "Beta GP"), meetingRow(3, "Gamma GP")},
			want:     []f1.Race{{Round: 1, Name: "Alpha GP", MeetingKey: 1}, {Round: 2, Name: "Gamma GP", MeetingKey: 3}},
		},
		{
			name: "rounds follow the race date, not the API order",
			sessions: []string{
				raceSession(3, "Cland", "Gamma", "2024-03-15T12:00:00+00:00", false),
				raceSession(1, "Aland", "Alpha", "2024-03-01T12:00:00+00:00", false),
				raceSession(2, "Bland", "Beta", "2024-03-08T12:00:00+00:00", false),
			},
			meetings: []string{meetingRow(3, "Gamma GP"), meetingRow(1, "Alpha GP"), meetingRow(2, "Beta GP")},
			want:     []f1.Race{{Round: 1, Name: "Alpha GP", MeetingKey: 1}, {Round: 2, Name: "Beta GP", MeetingKey: 2}, {Round: 3, Name: "Gamma GP", MeetingKey: 3}},
		},
		{
			name: "a missing meeting falls back to the country name",
			sessions: []string{
				raceSession(1, "Italy", "Imola", "2024-03-01T12:00:00+00:00", false),
				raceSession(2, "Spain", "Barcelona", "2024-03-08T12:00:00+00:00", false),
			},
			meetings: []string{meetingRow(2, "Spanish Grand Prix")},
			want:     []f1.Race{{Round: 1, Name: "Italy Grand Prix", MeetingKey: 1}, {Round: 2, Name: "Spanish Grand Prix", MeetingKey: 2}},
		},
		{
			name: "a blank meeting name also falls back to the country name",
			sessions: []string{
				raceSession(1, "Japan", "Suzuka", "2024-03-01T12:00:00+00:00", false),
			},
			meetings: []string{meetingRow(1, "")},
			want:     []f1.Race{{Round: 1, Name: "Japan Grand Prix", MeetingKey: 1}},
		},
		{
			name: "several race sessions in one weekend make one race",
			sessions: []string{
				raceSession(1, "Aland", "Alpha", "2024-03-01T12:00:00+00:00", false),
				raceSession(1, "Aland", "Alpha", "2024-03-02T12:00:00+00:00", false),
			},
			meetings: []string{meetingRow(1, "Alpha GP")},
			want:     []f1.Race{{Round: 1, Name: "Alpha GP", MeetingKey: 1}},
		},
		{
			name: "a cancelled duplicate does not hide the real race",
			sessions: []string{
				raceSession(1, "Aland", "Alpha", "2024-03-01T12:00:00+00:00", true),
				raceSession(1, "Aland", "Alpha", "2024-03-02T12:00:00+00:00", false),
			},
			meetings: []string{meetingRow(1, "Alpha GP")},
			want:     []f1.Race{{Round: 1, Name: "Alpha GP", MeetingKey: 1}},
		},
		{
			name: "meetings with no race session (testing) never become races",
			sessions: []string{
				raceSession(2, "Bland", "Beta", "2024-03-08T12:00:00+00:00", false),
			},
			meetings: []string{meetingRow(1, "Pre-Season Testing"), meetingRow(2, "Beta GP")},
			want:     []f1.Race{{Round: 1, Name: "Beta GP", MeetingKey: 2}},
		},
		{
			name:     "every race cancelled gives an empty season",
			sessions: []string{raceSession(1, "Aland", "Alpha", "2024-03-01T12:00:00+00:00", true)},
			meetings: []string{meetingRow(1, "Alpha GP")},
			want:     nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newFakeAPI(t, map[string]reply{
				of1("sessions", "year", "2024", "session_name", "Race"): inline(list(tt.sessions...)),
				of1("meetings", "year", "2024"):                         inline(list(tt.meetings...)),
			})

			got, err := api.service().Races(context.Background(), 2024)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %d races %+v, want %d", len(got), got, len(tt.want))
			}
			for i, w := range tt.want {
				if got[i].Round != w.Round || got[i].Name != w.Name || got[i].MeetingKey != w.MeetingKey || got[i].Season != 2024 {
					t.Errorf("races[%d] = %+v, want round %d %q meeting %d", i, got[i], w.Round, w.Name, w.MeetingKey)
				}
			}
		})
	}
}

// A season OpenF1 has no data for (404 everywhere) is an empty list, not an error.
func TestRacesEmptySeason(t *testing.T) {
	api := newFakeAPI(t, nil)

	got, err := api.service().Races(context.Background(), 2031)

	if err != nil || len(got) != 0 {
		t.Errorf("got %d races, err=%v; want empty and no error", len(got), err)
	}
}

// Races for the same season is served from the OpenF1 cache the second time.
func TestRacesSecondCallUsesCache(t *testing.T) {
	routes := bahrainRoutes()
	api := newFakeAPI(t, routes)
	svc := api.service()

	for range 2 {
		if _, err := svc.Races(context.Background(), 2024); err != nil {
			t.Fatal(err)
		}
	}

	for _, k := range []string{of1("sessions", "year", "2024", "session_name", "Race"), of1("meetings", "year", "2024")} {
		if got := api.hitCount(k); got != 1 {
			t.Errorf("%s hit %d times, want 1", k, got)
		}
	}
}

// --- Sessions ---

// The recorded Bahrain weekend lists five sessions in running order.
func TestSessionsFromRecordedWeekend(t *testing.T) {
	api := newFakeAPI(t, bahrainRoutes())

	got, err := api.service().Sessions(context.Background(), bahrainRace)
	if err != nil {
		t.Fatal(err)
	}

	want := []f1.Session{
		{Name: "Practice 1", Type: "Practice", MeetingKey: 1229, SessionKey: 9465, Start: time.Date(2024, 2, 29, 11, 30, 0, 0, time.UTC), End: time.Date(2024, 2, 29, 12, 30, 0, 0, time.UTC)},
		{Name: "Practice 2", Type: "Practice", MeetingKey: 1229, SessionKey: 9466, Start: time.Date(2024, 2, 29, 15, 0, 0, 0, time.UTC), End: time.Date(2024, 2, 29, 16, 0, 0, 0, time.UTC)},
		{Name: "Practice 3", Type: "Practice", MeetingKey: 1229, SessionKey: 9467, Start: time.Date(2024, 3, 1, 12, 30, 0, 0, time.UTC), End: time.Date(2024, 3, 1, 13, 30, 0, 0, time.UTC)},
		{Name: "Qualifying", Type: "Qualifying", MeetingKey: 1229, SessionKey: 9468, Start: time.Date(2024, 3, 1, 16, 0, 0, 0, time.UTC), End: time.Date(2024, 3, 1, 17, 0, 0, 0, time.UTC)},
		{Name: "Race", Type: "Race", MeetingKey: 1229, SessionKey: 9472, Start: time.Date(2024, 3, 2, 15, 0, 0, 0, time.UTC), End: time.Date(2024, 3, 2, 17, 0, 0, 0, time.UTC)},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d sessions, want %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		g := got[i]
		if g.Name != w.Name || g.Type != w.Type || g.MeetingKey != w.MeetingKey || g.SessionKey != w.SessionKey || !g.Start.Equal(w.Start) || !g.End.Equal(w.End) {
			t.Errorf("sessions[%d] = %+v, want %+v", i, g, w)
		}
	}
}

// A sprint weekend arrives out of order from the API and must still run practice, sprint qualifying, sprint, qualifying, race.
// Sessions are ordered by start time, which also handles weekends where the key order is odd.
// Blank-named and cancelled sessions are dropped.
func TestSessionsAreInRunningOrderAndSkipBlankOnes(t *testing.T) {
	sess := func(key int, name, start string, cancelled bool) string {
		return jsonOf(m{"session_key": key, "meeting_key": 7, "session_name": name, "session_type": "Race", "date_start": start, "date_end": start, "is_cancelled": cancelled})
	}
	api := newFakeAPI(t, map[string]reply{
		of1("sessions", "meeting_key", "7"): inline(list(
			sess(5, "Race", "2024-05-05T14:00:00+00:00", false),
			sess(1, "Practice 1", "2024-05-03T10:30:00+00:00", false),
			sess(4, "Qualifying", "2024-05-04T14:00:00+00:00", false),
			sess(9, "", "2024-05-03T09:00:00+00:00", false),
			sess(2, "Sprint Qualifying", "2024-05-03T14:30:00+00:00", false),
			sess(8, "   ", "2024-05-03T08:00:00+00:00", false),
			sess(3, "Sprint", "2024-05-04T10:00:00+00:00", false),
			sess(6, "Practice 3", "2024-05-04T08:00:00+00:00", true),
		)),
	})

	got, err := api.service().Sessions(context.Background(), f1.Race{Name: "Test GP", MeetingKey: 7})
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"Practice 1", "Sprint Qualifying", "Sprint", "Qualifying", "Race"}
	if len(got) != len(want) {
		t.Fatalf("got %d sessions %+v, want %v", len(got), got, want)
	}
	for i, name := range want {
		if got[i].Name != name {
			t.Errorf("sessions[%d] = %q, want %q", i, got[i].Name, name)
		}
	}
}

// Sessions with an unparseable start time still list; they carry a zero time.
func TestSessionsWithBadTimestampKeepZeroTime(t *testing.T) {
	api := newFakeAPI(t, map[string]reply{
		of1("sessions", "meeting_key", "7"): inline(list(
			jsonOf(m{"session_key": 1, "meeting_key": 7, "session_name": "Race", "date_start": "not a time", "date_end": ""}),
		)),
	})

	got, err := api.service().Sessions(context.Background(), f1.Race{MeetingKey: 7})

	if err != nil || len(got) != 1 {
		t.Fatalf("got %d sessions err=%v, want 1", len(got), err)
	}
	if !got[0].Start.IsZero() || !got[0].End.IsZero() {
		t.Errorf("times = %v / %v, want zero", got[0].Start, got[0].End)
	}
}

// A weekend with no sessions yet is an empty list, not an error.
func TestSessionsNoneYet(t *testing.T) {
	api := newFakeAPI(t, nil)

	got, err := api.service().Sessions(context.Background(), f1.Race{MeetingKey: 9999})

	if err != nil || len(got) != 0 {
		t.Errorf("got %d sessions, err=%v; want empty and no error", len(got), err)
	}
}
