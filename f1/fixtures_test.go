package f1_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jntm7/pitterm/f1"
	"github.com/jntm7/pitterm/jolpica"
	"github.com/jntm7/pitterm/openf1"
)

// reply is one canned HTTP answer: a recorded fixture from testdata/, an inline body, or a bare status.
type reply struct {
	status int
	file   string
	body   string
}

// fixture serves a recorded file from testdata/ with status 200.
func fixture(file string) reply { return reply{status: http.StatusOK, file: file} }

// inline serves a JSON body built in the test with status 200.
func inline(body string) reply { return reply{status: http.StatusOK, body: body} }

// failing serves an HTTP 500, the way an upstream outage looks.
func failing() reply { return reply{status: http.StatusInternalServerError, body: "{}"} }

// of1 builds the route key for an OpenF1 resource and its query pairs,
// e.g. of1("sessions", "year", "2024", "session_name", "Race").
func of1(resource string, kv ...string) string {
	q := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		q.Set(kv[i], kv[i+1])
	}
	return "/v1/" + resource + "?" + q.Encode()
}

// jolpicaKey is the route key for one season's Jolpica driver list.
func jolpicaKey(season int) string {
	return fmt.Sprintf("/ergast/f1/%d/drivers/?limit=100", season)
}

// fakeAPI serves OpenF1 (under /v1) and Jolpica (under /ergast) from one test server.
// Routes are keyed by path plus sorted query and every request is counted, so tests can assert
// how often an endpoint was called. An unrouted request gets OpenF1's real "nothing matched"
// answer, 404 {"detail":"No results found."}, which Jolpica callers see as a failure.
type fakeAPI struct {
	srv *httptest.Server

	mu     sync.Mutex
	routes map[string]reply
	hits   map[string]int
}

// newFakeAPI starts the server and stops it when the test ends.
func newFakeAPI(t *testing.T, routes map[string]reply) *fakeAPI {
	t.Helper()
	a := &fakeAPI{routes: routes, hits: map[string]int{}}
	a.srv = httptest.NewServer(http.HandlerFunc(a.serve))
	t.Cleanup(a.srv.Close)
	return a
}

// service returns a Service wired to the fake API through real openf1 and jolpica clients.
func (a *fakeAPI) service() *f1.Service {
	of := openf1.New(a.srv.URL+"/v1", 5*time.Second, time.Minute)
	jp := jolpica.New(a.srv.URL, 5*time.Second)
	return f1.NewService(of, jp)
}

// hitCount returns how many requests arrived for a route key.
func (a *fakeAPI) hitCount(k string) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.hits[k]
}

// serve answers one request from the route table and counts it.
func (a *fakeAPI) serve(w http.ResponseWriter, r *http.Request) {
	k := r.URL.Path + "?" + r.URL.Query().Encode()

	a.mu.Lock()
	a.hits[k]++
	rep, ok := a.routes[k]
	a.mu.Unlock()

	if !ok {
		http.Error(w, `{"detail":"No results found."}`, http.StatusNotFound)
		return
	}
	body := rep.body
	if rep.file != "" {
		raw, err := os.ReadFile(filepath.Join("testdata", rep.file))
		if err != nil {
			http.Error(w, fmt.Sprintf("fixture: %v", err), http.StatusInternalServerError)
			return
		}
		body = string(raw)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(rep.status)
	fmt.Fprint(w, body)
}

// bahrainRoutes is the full recorded 2024 data: the season calendar plus everything for the Bahrain weekend
// (meeting 1229, qualifying session 9468, race session 9472) and the 2024 Jolpica driver list.
func bahrainRoutes() map[string]reply {
	return map[string]reply{
		of1("sessions", "year", "2024", "session_name", "Race"): fixture("races.json"),
		of1("meetings", "year", "2024"):                         fixture("meetings.json"),
		of1("sessions", "meeting_key", "1229"):                  fixture("sessions_1229.json"),
		of1("session_result", "session_key", "9472"):            fixture("session_result.json"),
		of1("session_result", "session_key", "9468"):            fixture("session_result_quali.json"),
		of1("championship_drivers", "meeting_key", "1229"):      fixture("champ_drivers.json"),
		of1("championship_teams", "meeting_key", "1229"):        fixture("champ_teams.json"),
		of1("drivers", "meeting_key", "1229"):                   fixture("drivers.json"),
		of1("pit", "session_key", "9472"):                       fixture("pit.json"),
		of1("weather", "session_key", "9472"):                   fixture("weather.json"),
		of1("laps", "session_key", "9472"):                      fixture("laps.json"),
		jolpicaKey(2024):                                        fixture("jolpica.json"),
	}
}

// Races and sessions of the recorded Bahrain weekend, as the TUI would hold them after selecting them.
var (
	bahrainRace    = f1.Race{Season: 2024, Round: 1, Name: "Bahrain Grand Prix", MeetingKey: 1229}
	bahrainRaceSes = f1.Session{Name: "Race", MeetingKey: 1229, SessionKey: 9472}
	bahrainQualSes = f1.Session{Name: "Qualifying", MeetingKey: 1229, SessionKey: 9468}
)

// jsonOf encodes v as JSON for an inline fixture.
func jsonOf(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// list joins JSON values into a JSON array.
func list(items ...string) string { return "[" + strings.Join(items, ",") + "]" }

// m is shorthand for a JSON object under construction.
type m = map[string]any

// raceSession is one row of /sessions?session_name=Race.
func raceSession(meeting int, country, location, date string, cancelled bool) string {
	return jsonOf(m{
		"session_key": meeting * 10, "meeting_key": meeting, "session_name": "Race", "session_type": "Race",
		"country_name": country, "location": location, "date_start": date, "year": 2024, "is_cancelled": cancelled,
	})
}

// meetingRow is one row of /meetings.
func meetingRow(key int, name string) string {
	return jsonOf(m{"meeting_key": key, "meeting_name": name, "year": 2024})
}

// driverRow is one row of /drivers.
func driverRow(session, number int, full, last, acronym, team string) string {
	return jsonOf(m{
		"session_key": session, "meeting_key": 1, "driver_number": number, "full_name": full,
		"last_name": last, "name_acronym": acronym, "team_name": team, "team_colour": "abcdef",
	})
}

// seasonRoutes serves a synthetic 2024 calendar of n races on consecutive days.
// Race i (1-based) has meeting key 100+i, session key 1000+i and the name "GP i".
func seasonRoutes(n int) map[string]reply {
	var sessions, meetings []string
	for i := 1; i <= n; i++ {
		date := fmt.Sprintf("2024-03-%02dT15:00:00+00:00", i)
		sessions = append(sessions, jsonOf(m{
			"session_key": 1000 + i, "meeting_key": 100 + i, "session_name": "Race", "session_type": "Race",
			"country_name": fmt.Sprintf("Country %d", i), "location": fmt.Sprintf("Town %d", i), "date_start": date, "year": 2024,
		}))
		meetings = append(meetings, meetingRow(100+i, fmt.Sprintf("GP %d", i)))
	}
	return map[string]reply{
		of1("sessions", "year", "2024", "session_name", "Race"): inline(list(sessions...)),
		of1("meetings", "year", "2024"):                         inline(list(meetings...)),
	}
}

// synthRace is race i of seasonRoutes, as the TUI would hold it.
func synthRace(i int) f1.Race {
	return f1.Race{Season: 2024, Round: i, Name: fmt.Sprintf("GP %d", i), MeetingKey: 100 + i}
}
