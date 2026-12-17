package main

import "testing"

func TestCalendarRows(t *testing.T) {
	profiles, sources, days, err := calendarRows()
	if err != nil {
		t.Fatal(err)
	}
	// 2026 and 2027 both have 365 days.
	if len(profiles) != 19 || len(sources) != 2*19 || len(days) != 2*19*365 {
		t.Fatalf("got %d profiles, %d sources, and %d days", len(profiles), len(sources), len(days))
	}
}
