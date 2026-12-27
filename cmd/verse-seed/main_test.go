package main

import "testing"

func TestCalendarRows(t *testing.T) {
	profiles, sources, days, err := calendarRows()
	if err != nil {
		t.Fatal(err)
	}
	// 2026 and 2027 both have 365 days.
	if len(profiles) != 25 || len(sources) != 2*25 || len(days) != 2*25*365 {
		t.Fatalf("got %d profiles, %d sources, and %d days", len(profiles), len(sources), len(days))
	}
}
