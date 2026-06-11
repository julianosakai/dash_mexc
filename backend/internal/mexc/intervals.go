package mexc

import (
	"fmt"
	"time"
)

// intervalSpec maps the dashboard's canonical interval names to the strings
// each MEXC API expects plus the candle duration.
type intervalSpec struct {
	spot     string
	futures  string
	duration time.Duration
}

var intervals = map[string]intervalSpec{
	"1m":  {"1m", "Min1", time.Minute},
	"5m":  {"5m", "Min5", 5 * time.Minute},
	"15m": {"15m", "Min15", 15 * time.Minute},
	"30m": {"30m", "Min30", 30 * time.Minute},
	"1h":  {"60m", "Min60", time.Hour},
	"4h":  {"4h", "Hour4", 4 * time.Hour},
	"8h":  {"8h", "Hour8", 8 * time.Hour},
	"1d":  {"1d", "Day1", 24 * time.Hour},
	"1w":  {"1W", "Week1", 7 * 24 * time.Hour},
}

// ValidInterval reports whether the canonical interval name is supported.
func ValidInterval(interval string) bool {
	_, ok := intervals[interval]
	return ok
}

// IntervalDuration returns the duration of one candle for the interval.
func IntervalDuration(interval string) (time.Duration, bool) {
	spec, ok := intervals[interval]
	if !ok {
		return 0, false
	}
	return spec.duration, true
}

func spotInterval(interval string) (string, error) {
	spec, ok := intervals[interval]
	if !ok {
		return "", fmt.Errorf("unsupported interval %q", interval)
	}
	return spec.spot, nil
}

func futuresInterval(interval string) (string, error) {
	spec, ok := intervals[interval]
	if !ok {
		return "", fmt.Errorf("unsupported interval %q", interval)
	}
	return spec.futures, nil
}
