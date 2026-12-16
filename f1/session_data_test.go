package f1_test

import (
	"context"
	"testing"
	"time"

	"github.com/jntm7/pitterm/f1"
)

// synthetic session data uses session key 77 in meeting 5, with the roster from resultsAPI-style drivers
var dataSession = f1.Session{Name: "Race", MeetingKey: 5, SessionKey: 77}

// dataRoster serves a two-driver roster for meeting 5.
func dataRoster() reply {
	return inline(list(
		driverRow(70, 1, "Ann ALPHA", "Alpha", "ALP", "Team One"),
		driverRow(70, 2, "Bob BRAVO", "Bravo", "BRA", "Team Two"),
	))
}

// --- weather ---

// The recorded Bahrain race weather: every sample, oldest first, with temperatures and dry track.
func TestWeatherFromRecordedRace(t *testing.T) {
	api := newFakeAPI(t, bahrainRoutes())

	got, err := api.service().Weather(context.Background(), bahrainRaceSes)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 157 {
		t.Fatalf("got %d samples, want 157", len(got))
	}

	first := got[0]
	if !first.Time.Equal(time.Date(2024, 3, 2, 14, 3, 56, 523000000, time.UTC)) || first.AirTemperature != 18.9 || first.TrackTemperature != 26.5 || first.Rainfall {
		t.Errorf("first sample = %+v, want 14:03:56.523 UTC, 18.9 air, 26.5 track, dry", first)
	}
	for i := 1; i < len(got); i++ {
		if got[i].Time.Before(got[i-1].Time) {
			t.Fatalf("sample %d (%v) is before sample %d (%v)", i, got[i].Time, i-1, got[i-1].Time)
		}
		if got[i].Rainfall {
			t.Errorf("sample %d reports rain, but the race was dry", i)
		}
	}
}

// Samples are sorted by time, rain is any rainfall above zero, and missing readings become zero.
func TestWeatherMapping(t *testing.T) {
	sample := func(date string, air, track, rain any) string {
		return jsonOf(m{"date": date, "air_temperature": air, "track_temperature": track, "rainfall": rain})
	}
	api := newFakeAPI(t, map[string]reply{
		of1("weather", "session_key", "77"): inline(list(
			sample("2024-05-05T14:03:00+00:00", 22.5, 30.1, 1),
			sample("2024-05-05T14:01:00+00:00", 21.0, 29.0, 0),
			sample("2024-05-05T14:02:00+00:00", nil, nil, nil),
			sample("2024-05-05T14:04:00+00:00", 23.0, 31.0, 0.5),
		)),
	})

	got, err := api.service().Weather(context.Background(), dataSession)
	if err != nil {
		t.Fatal(err)
	}

	want := []f1.WeatherSample{
		{AirTemperature: 21.0, TrackTemperature: 29.0, Rainfall: false},
		{AirTemperature: 0, TrackTemperature: 0, Rainfall: false}, // null readings
		{AirTemperature: 22.5, TrackTemperature: 30.1, Rainfall: true},
		{AirTemperature: 23.0, TrackTemperature: 31.0, Rainfall: true},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d samples, want %d", len(got), len(want))
	}
	for i, w := range want {
		g := got[i]
		if g.AirTemperature != w.AirTemperature || g.TrackTemperature != w.TrackTemperature || g.Rainfall != w.Rainfall {
			t.Errorf("samples[%d] = %+v, want %+v", i, g, w)
		}
		if i > 0 && g.Time.Before(got[i-1].Time) {
			t.Errorf("samples[%d] is out of time order", i)
		}
	}
}

// A session with no weather yet is an empty list.
func TestWeatherNoneYet(t *testing.T) {
	api := newFakeAPI(t, nil)

	got, err := api.service().Weather(context.Background(), dataSession)

	if err != nil || len(got) != 0 {
		t.Errorf("got %d samples err=%v, want empty and no error", len(got), err)
	}
}

// --- pit stops ---

// The recorded Bahrain race: 43 stops in time order, each with driver and team names.
func TestPitStopsFromRecordedRace(t *testing.T) {
	api := newFakeAPI(t, bahrainRoutes())

	got, err := api.service().PitStops(context.Background(), bahrainRaceSes)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 43 {
		t.Fatalf("got %d stops, want 43", len(got))
	}

	want := f1.PitStop{DriverNumber: 27, DriverName: "Nico HULKENBERG", TeamName: "Haas F1 Team", Lap: 1, Duration: 36.6}
	first := got[0]
	if first.DriverNumber != want.DriverNumber || first.DriverName != want.DriverName || first.TeamName != want.TeamName ||
		first.Lap != want.Lap || first.Duration != want.Duration || !first.Time.Equal(time.Date(2024, 3, 2, 15, 6, 11, 115000000, time.UTC)) {
		t.Errorf("first stop = %+v, want %+v at 15:06:11.115", first, want)
	}
	for i := 1; i < len(got); i++ {
		if got[i].Time.Before(got[i-1].Time) {
			t.Fatalf("stop %d is before stop %d", i, i-1)
		}
	}
	for _, s := range got {
		if s.DriverName == "" || s.TeamName == "" {
			t.Errorf("stop by #%d has no name or team: %+v", s.DriverNumber, s)
		}
	}
}

// Stops are sorted by time, a null duration becomes zero, and an unknown driver is "Driver N".
func TestPitStopsMapping(t *testing.T) {
	stop := func(date string, number, lap int, dur any) string {
		return jsonOf(m{"date": date, "driver_number": number, "lap_number": lap, "pit_duration": dur})
	}
	api := newFakeAPI(t, map[string]reply{
		of1("pit", "session_key", "77"): inline(list(
			stop("2024-05-05T14:40:00+00:00", 2, 30, 24.5),
			stop("2024-05-05T14:10:00+00:00", 1, 10, nil),
			stop("2024-05-05T14:20:00+00:00", 99, 15, 31.2),
		)),
		of1("drivers", "meeting_key", "5"): dataRoster(),
	})

	got, err := api.service().PitStops(context.Background(), dataSession)
	if err != nil {
		t.Fatal(err)
	}

	want := []struct {
		number int
		name   string
		team   string
		lap    int
		dur    float64
	}{
		{1, "Ann ALPHA", "Team One", 10, 0},
		{99, "Driver 99", "", 15, 31.2},
		{2, "Bob BRAVO", "Team Two", 30, 24.5},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d stops, want %d", len(got), len(want))
	}
	for i, w := range want {
		g := got[i]
		if g.DriverNumber != w.number || g.DriverName != w.name || g.TeamName != w.team || g.Lap != w.lap || g.Duration != w.dur {
			t.Errorf("stops[%d] = %+v, want %+v", i, g, w)
		}
	}
}

// A session with no pit stops is an empty list and does not need the roster.
func TestPitStopsNoneYet(t *testing.T) {
	api := newFakeAPI(t, nil)

	got, err := api.service().PitStops(context.Background(), dataSession)

	if err != nil || len(got) != 0 {
		t.Errorf("got %d stops err=%v, want empty and no error", len(got), err)
	}
	if hits := api.hitCount(of1("drivers", "meeting_key", "5")); hits != 0 {
		t.Errorf("roster requested %d times, want 0", hits)
	}
}

// --- laps ---

// The recorded Bahrain race trimmed to drivers 1, 16 and 2: laps come back grouped by driver number, then lap number,
// though the file interleaves the three drivers lap by lap.
func TestLapsFromRecordedRace(t *testing.T) {
	api := newFakeAPI(t, bahrainRoutes())

	got, err := api.service().Laps(context.Background(), bahrainRaceSes)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 169 {
		t.Fatalf("got %d laps, want 169", len(got))
	}

	// walk the result: driver numbers must be non-decreasing and laps 1..N within each driver
	type tally struct{ laps, pitOut int }
	perDriver := map[int]*tally{}
	var order []int
	for i, l := range got {
		if i > 0 {
			prev := got[i-1]
			if l.DriverNumber < prev.DriverNumber || (l.DriverNumber == prev.DriverNumber && l.Number != prev.Number+1) {
				t.Fatalf("lap %d (#%d lap %d) follows #%d lap %d", i, l.DriverNumber, l.Number, prev.DriverNumber, prev.Number)
			}
		}
		if perDriver[l.DriverNumber] == nil {
			perDriver[l.DriverNumber] = &tally{}
			order = append(order, l.DriverNumber)
		}
		perDriver[l.DriverNumber].laps++
		if l.PitOut {
			perDriver[l.DriverNumber].pitOut++
		}
	}

	wantOrder := []int{1, 2, 16}
	wantTally := map[int]tally{1: {57, 2}, 2: {55, 3}, 16: {57, 2}}
	if len(order) != 3 || order[0] != 1 || order[1] != 2 || order[2] != 16 {
		t.Fatalf("driver order = %v, want %v", order, wantOrder)
	}
	for number, w := range wantTally {
		if *perDriver[number] != w {
			t.Errorf("driver #%d: %d laps and %d pit-out laps, want %d and %d", number, perDriver[number].laps, perDriver[number].pitOut, w.laps, w.pitOut)
		}
	}

	first := got[0]
	if first.DriverNumber != 1 || first.DriverName != "Max VERSTAPPEN" || first.TeamName != "Red Bull Racing" || first.Number != 1 || first.Duration != 97.759 {
		t.Errorf("first lap = %+v, want Verstappen lap 1 in 97.759", first)
	}
}

// A lap with no time (lap 1, pit-out) has duration zero; an unknown driver is "Driver N".
func TestLapsMapping(t *testing.T) {
	lap := func(number, lap int, dur any, pitOut bool) string {
		return jsonOf(m{"driver_number": number, "lap_number": lap, "lap_duration": dur, "is_pit_out_lap": pitOut})
	}
	api := newFakeAPI(t, map[string]reply{
		of1("laps", "session_key", "77"): inline(list(
			lap(2, 2, 91.5, false),
			lap(1, 2, 90.25, false),
			lap(2, 1, nil, true),
			lap(99, 1, 100.0, false),
			lap(1, 1, nil, false),
		)),
		of1("drivers", "meeting_key", "5"): dataRoster(),
	})

	got, err := api.service().Laps(context.Background(), dataSession)
	if err != nil {
		t.Fatal(err)
	}

	want := []f1.Lap{
		{DriverNumber: 1, DriverName: "Ann ALPHA", TeamName: "Team One", Number: 1, Duration: 0},
		{DriverNumber: 1, DriverName: "Ann ALPHA", TeamName: "Team One", Number: 2, Duration: 90.25},
		{DriverNumber: 2, DriverName: "Bob BRAVO", TeamName: "Team Two", Number: 1, Duration: 0, PitOut: true},
		{DriverNumber: 2, DriverName: "Bob BRAVO", TeamName: "Team Two", Number: 2, Duration: 91.5},
		{DriverNumber: 99, DriverName: "Driver 99", TeamName: "", Number: 1, Duration: 100},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d laps, want %d", len(got), len(want))
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("laps[%d] = %+v, want %+v", i, got[i], w)
		}
	}
}

// A session with no laps is an empty list and does not need the roster.
func TestLapsNoneYet(t *testing.T) {
	api := newFakeAPI(t, nil)

	got, err := api.service().Laps(context.Background(), dataSession)

	if err != nil || len(got) != 0 {
		t.Errorf("got %d laps err=%v, want empty and no error", len(got), err)
	}
	if hits := api.hitCount(of1("drivers", "meeting_key", "5")); hits != 0 {
		t.Errorf("roster requested %d times, want 0", hits)
	}
}
