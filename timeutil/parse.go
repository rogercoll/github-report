package timeutil

import (
	"fmt"
	"strconv"
	"time"
)

// Parse interprets a time string as either a relative duration (e.g., "2d",
// "1w", "3h") or an absolute date in YYYY-MM-DD format.
func Parse(s string) (time.Time, error) {
	if t, err := parseRelative(s); err == nil {
		return t, nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, fmt.Errorf(
			"expected relative duration (e.g. 2d, 1w, 3m) or date (YYYY-MM-DD), got %q", s,
		)
	}
	return t, nil
}

func parseRelative(s string) (time.Time, error) {
	if len(s) < 2 {
		return time.Time{}, fmt.Errorf("too short: %q", s)
	}
	unit := s[len(s)-1]
	n, err := strconv.Atoi(s[:len(s)-1])
	if err != nil {
		return time.Time{}, err
	}
	now := time.Now()
	switch unit {
	case 'h':
		return now.Add(-time.Duration(n) * time.Hour), nil
	case 'd':
		return now.AddDate(0, 0, -n), nil
	case 'w':
		return now.AddDate(0, 0, -7*n), nil
	case 'm':
		return now.AddDate(0, -n, 0), nil
	default:
		return time.Time{}, fmt.Errorf("unknown unit %q in %q (use h, d, w, or m)", string(unit), s)
	}
}
