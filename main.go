// PitTerm is a terminal browser for Formula 1 history: seasons, races, sessions, results and standings.
package main

import (
	"fmt"
	"io"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jntm7/pitterm/f1"
	"github.com/jntm7/pitterm/jolpica"
	"github.com/jntm7/pitterm/openf1"
	"github.com/jntm7/pitterm/tui"
)

// version is set at release time with -ldflags "-X main.version=...".
var version = "dev"

// The data sources and how long PitTerm waits for them and keeps their answers.
const (
	openF1URL  = "https://api.openf1.org/v1"
	jolpicaURL = "https://api.jolpi.ca"
	timeout    = 10 * time.Second
	cacheTTL   = 30 * time.Minute
)

const usage = `PitTerm - browse Formula 1 history in your terminal.

Usage:
  pitterm [flags]

Flags:
  -h, --help       show this help and exit
  -v, --version    print the version and exit
`

// run is main without the os.Exit, so tests can call it. It returns the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	// flags first: --version and --help must work without a terminal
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

	// wire the data layer and start the UI
	service := f1.NewService(openf1.New(openF1URL, timeout, cacheTTL), jolpica.New(jolpicaURL, timeout))
	if _, err := tea.NewProgram(tui.New(service), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintf(stderr, "pitterm: %v\n", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
