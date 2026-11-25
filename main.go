// PitTerm is a terminal browser for Formula 1 history: seasons, races, sessions, results and standings.
package main

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jntm7/pitterm/f1"
	"github.com/jntm7/pitterm/jolpica"
	"github.com/jntm7/pitterm/openf1"
	"github.com/jntm7/pitterm/tui"
)

// version is set at release time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `PitTerm - browse Formula 1 history in your terminal.

Usage:
  pitterm [flags]

Flags:
  -h, --help       show this help and exit
  -v, --version    print the version and exit

Environment variables (all optional):
  PITTERM_API_BASE_URL                  OpenF1 API URL (default https://api.openf1.org/v1)
  PITTERM_DRIVER_PROFILE_API_BASE_URL   Jolpica API URL for driver profiles (default https://api.jolpi.ca)
  PITTERM_REQUEST_TIMEOUT_SECONDS       per-request timeout in seconds, above 0 (default 10)
  PITTERM_CACHE_TTL_MINUTES             response cache lifetime in minutes, above 0 (default 30)
`

// config is PitTerm's settings, read from the environment.
type config struct {
	apiBaseURL     string
	profileBaseURL string
	timeout        time.Duration
	cacheTTL       time.Duration
}

// loadConfig reads and validates the settings, using defaults for anything unset.
// It reports every problem at once so the user can fix them in one go.
func loadConfig(getenv func(string) string) (config, error) {
	var errs []error
	apiURL, err := envURL(getenv, "PITTERM_API_BASE_URL", "https://api.openf1.org/v1")
	errs = append(errs, err)
	profileURL, err := envURL(getenv, "PITTERM_DRIVER_PROFILE_API_BASE_URL", "https://api.jolpi.ca")
	errs = append(errs, err)
	seconds, err := envPositiveInt(getenv, "PITTERM_REQUEST_TIMEOUT_SECONDS", 10)
	errs = append(errs, err)
	minutes, err := envPositiveInt(getenv, "PITTERM_CACHE_TTL_MINUTES", 30)
	errs = append(errs, err)
	if err := errors.Join(errs...); err != nil {
		return config{}, err
	}
	return config{
		apiBaseURL:     apiURL,
		profileBaseURL: profileURL,
		timeout:        time.Duration(seconds) * time.Second,
		cacheTTL:       time.Duration(minutes) * time.Minute,
	}, nil
}

// envURL reads an absolute http(s) URL from the environment.
func envURL(getenv func(string) string, name, def string) (string, error) {
	v := getenv(name)
	if v == "" {
		return def, nil
	}
	u, err := url.Parse(v)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("%s must be an absolute http or https URL, got %q", name, v)
	}
	return v, nil
}

// envPositiveInt reads a whole number above zero from the environment.
func envPositiveInt(getenv func(string) string, name string, def int) (int, error) {
	v := getenv(name)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s must be a whole number above 0, got %q", name, v)
	}
	return n, nil
}

// run is main without the os.Exit, so tests can call it. It returns the exit code.
func run(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	// flags first: --version and --help must work without a terminal or a valid environment
	for _, a := range args {
		switch a {
		case "-v", "--version":
			fmt.Fprintf(stdout, "pitterm %s\n", version)
			return 0
		case "-h", "--help":
			fmt.Fprint(stdout, usage)
			return 0
		default:
			fmt.Fprintf(stderr, "pitterm: unknown argument %q\n\n%s", a, usage)
			return 2
		}
	}

	// settings
	cfg, err := loadConfig(getenv)
	if err != nil {
		fmt.Fprintf(stderr, "pitterm: invalid configuration:\n%v\n", err)
		return 1
	}

	// wire the data layer and start the UI
	service := f1.NewService(
		openf1.New(cfg.apiBaseURL, cfg.timeout, cfg.cacheTTL),
		jolpica.New(cfg.profileBaseURL, cfg.timeout),
	)
	if _, err := tea.NewProgram(tui.New(service), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintf(stderr, "pitterm: %v\n", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}
