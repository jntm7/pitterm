package jolpica_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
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

// status serves an empty JSON body with the given status code.
func status(code int) reply { return reply{status: code, body: "{}"} }

// seasonKey is the route key for one season's driver list: the path plus the sorted query.
func seasonKey(season int) string {
	return fmt.Sprintf("/ergast/f1/%d/drivers/?limit=100", season)
}

// fixtureServer is a fake Jolpica API. Routes are keyed by path plus sorted query and hold a list of replies:
// each request takes the next one and the last repeats. Unrouted requests get 404.
type fixtureServer struct {
	*httptest.Server

	mu     sync.Mutex
	routes map[string][]reply
	hits   map[string]int
	total  int
}

// newFixtureServer starts the fake API and stops it when the test ends.
func newFixtureServer(t *testing.T, routes map[string][]reply) *fixtureServer {
	t.Helper()
	fs := &fixtureServer{routes: routes, hits: map[string]int{}}
	fs.Server = httptest.NewServer(http.HandlerFunc(fs.serve))
	t.Cleanup(fs.Close)
	return fs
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
	return fs.total
}

// serve answers one request from the route table and records it.
func (fs *fixtureServer) serve(w http.ResponseWriter, r *http.Request) {
	k := r.URL.Path + "?" + r.URL.Query().Encode()

	fs.mu.Lock()
	n := fs.hits[k]
	fs.hits[k]++
	fs.total++
	replies, routed := fs.routes[k]
	fs.mu.Unlock()

	if !routed || len(replies) == 0 {
		http.NotFound(w, r)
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
