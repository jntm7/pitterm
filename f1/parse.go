package f1

import (
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/jntm7/pitterm/openf1"
)

// parseTime reads an OpenF1 ISO-8601 timestamp; it returns the zero time when the value is missing or malformed.
func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

// deref returns the value behind p, or the zero value when p is nil.
func deref[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

// positionKey sorts unclassified (0) positions after every real one.
func positionKey(pos int) int {
	if pos <= 0 {
		return math.MaxInt
	}
	return pos
}

// driverName prefers OpenF1's full name and falls back to "Driver N".
func driverName(d openf1.Driver, number int) string {
	switch {
	case d.FullName != "":
		return d.FullName
	case d.LastName != "":
		return d.LastName
	default:
		return fmt.Sprintf("Driver %d", number)
	}
}

// resultStatus names why a driver was not classified normally.
func resultStatus(r openf1.SessionResult) string {
	switch {
	case r.DSQ:
		return "DSQ"
	case r.DNS:
		return "DNS"
	case r.DNF:
		return "DNF"
	default:
		return ""
	}
}

// formatGap renders OpenF1's polymorphic gap_to_leader: a number of seconds, a string like "+1 LAP",
// or (qualifying) an array of per-segment gaps of which the last non-null one counts.
// The leader's zero gap renders as "".
func formatGap(raw json.RawMessage) string {
	var secs float64
	if json.Unmarshal(raw, &secs) == nil {
		return formatSeconds(secs)
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	var segments []*float64
	if json.Unmarshal(raw, &segments) == nil {
		for i := len(segments) - 1; i >= 0; i-- {
			if segments[i] != nil {
				return formatSeconds(*segments[i])
			}
		}
	}
	return ""
}

// formatSeconds renders a positive gap as "+1.234s" and zero as "".
func formatSeconds(secs float64) string {
	if secs == 0 {
		return ""
	}
	return fmt.Sprintf("+%.3fs", secs)
}
