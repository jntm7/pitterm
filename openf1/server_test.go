package openf1_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// reply is one canned HTTP answer. file names a recorded fixture in ../f1/testdata,
// body is an inline body, and block makes the server hang until the client gives up.
type reply struct {
	status int
	file   string
	body   string
	block  bool
}

// ok serves a recorded fixture with status 200.
func ok(file string) reply { return reply{status: http.StatusOK, file: file} }

// okBody serves an inline JSON body with status 200.
func okBody(body string) reply { return reply{status: http.StatusOK, body: body} }

// status serves an empty body with the given status code.
func status(code int) reply { return reply{status: code, body: "{}"} }

// seenRequest is what the server saw for one incoming request.
type seenRequest struct {
	Path   string
	Query  url.Values
	Accept string
}

// fixtureServer is a fake OpenF1 API. Routes are keyed by path plus sorted query.
// A route holds a list of replies: each request takes the next one and the last repeats,
// so {429, 200} means "rate limit once, then succeed".
// Unrouted requests get OpenF1's real "nothing matched" answer: 404 {"detail":"No results found."}.
type fixtureServer struct {
	*httptest.Server

	mu     sync.Mutex
	routes map[string][]reply
	hits   map[string]int
	seen   []seenRequest
}

// newFixtureServer starts the fake API and stops it when the test ends.
func newFixtureServer(t *testing.T, routes map[string][]reply) *fixtureServer {
	t.Helper()
	fs := &fixtureServer{routes: routes, hits: map[string]int{}}
	fs.Server = httptest.NewServer(http.HandlerFunc(fs.serve))
	t.Cleanup(fs.Close)
	return fs
}

// baseURL is the URL to hand to openf1.New, mirroring the real "/v1" prefix.
func (fs *fixtureServer) baseURL() string { return fs.URL + "/v1" }

// key builds the route key for a resource and its query pairs, e.g. key("sessions", "year", "2024").
func key(resource string, kv ...string) string {
	q := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		q.Set(kv[i], kv[i+1])
	}
	return "/v1/" + resource + "?" + q.Encode()
}

// hitCount returns how many requests arrived for a route key.
func (fs *fixtureServer) hitCount(k string) int {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	return fs.hits[k]
}

// totalHits returns how many requests arrived in all.
func (fs *fixtureServer) totalHits() int {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	return len(fs.seen)
}

// requests returns a copy of every request seen so far, in arrival order.
func (fs *fixtureServer) requests() []seenRequest {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	return append([]seenRequest(nil), fs.seen...)
}

// serve answers one request from the route table and records it.
func (fs *fixtureServer) serve(w http.ResponseWriter, r *http.Request) {
	k := r.URL.Path + "?" + r.URL.Query().Encode()

	fs.mu.Lock()
	fs.seen = append(fs.seen, seenRequest{Path: r.URL.Path, Query: r.URL.Query(), Accept: r.Header.Get("Accept")})
	n := fs.hits[k]
	fs.hits[k]++
	replies, routed := fs.routes[k]
	fs.mu.Unlock()

	// unrouted: behave like OpenF1 when a filter matches nothing
	if !routed || len(replies) == 0 {
		http.Error(w, `{"detail":"No results found."}`, http.StatusNotFound)
		return
	}
	rep := replies[min(n, len(replies)-1)]

	// hang until the client disconnects (or a safety timeout) to exercise cancellation
	if rep.block {
		select {
		case <-r.Context().Done():
		case <-time.After(10 * time.Second):
		}
		return
	}

	body := rep.body
	if rep.file != "" {
		raw, err := os.ReadFile(filepath.Join("..", "f1", "testdata", rep.file))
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
