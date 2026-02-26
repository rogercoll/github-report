package timeutil

import (
	"testing"
	"time"
)

func TestParse_absoluteDate(t *testing.T) {
	got, err := Parse("2026-02-15")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestParse_relativeDays(t *testing.T) {
	before := time.Now().AddDate(0, 0, -2)
	got, err := Parse("2d")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	diff := got.Sub(before)
	if diff < -time.Second || diff > time.Second {
		t.Errorf("2d: got %v, expected ~%v", got, before)
	}
}

func TestParse_relativeWeeks(t *testing.T) {
	before := time.Now().AddDate(0, 0, -7)
	got, err := Parse("1w")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	diff := got.Sub(before)
	if diff < -time.Second || diff > time.Second {
		t.Errorf("1w: got %v, expected ~%v", got, before)
	}
}

func TestParse_relativeMonths(t *testing.T) {
	before := time.Now().AddDate(0, -3, 0)
	got, err := Parse("3m")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	diff := got.Sub(before)
	if diff < -time.Second || diff > time.Second {
		t.Errorf("3m: got %v, expected ~%v", got, before)
	}
}

func TestParse_relativeHours(t *testing.T) {
	before := time.Now().Add(-5 * time.Hour)
	got, err := Parse("5h")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	diff := got.Sub(before)
	if diff < -time.Second || diff > time.Second {
		t.Errorf("5h: got %v, expected ~%v", got, before)
	}
}

func TestParse_invalid(t *testing.T) {
	cases := []string{"", "x", "abc", "2x", "2026/01/01"}
	for _, c := range cases {
		if _, err := Parse(c); err == nil {
			t.Errorf("expected error for %q, got nil", c)
		}
	}
}
