package main

import "testing"

func TestSolemnityMovesToSunday(t *testing.T) {
	byDate := map[string][]apiEvent{
		"2027-10-31": {{Key: "OrdSunday31", Season: "ORDINARY_TIME"}},
		"2027-11-01": {{Key: "AllSaints", Name: "All Saints", Grade: 6}},
		"2027-01-17": {{Key: "OrdSunday2", Season: "ORDINARY_TIME"}},
	}
	celebrations, err := localCelebrations()
	if err != nil {
		t.Fatal(err)
	}
	observed := map[string]string{"2027-10-31": "AllSaints", "2027-01-17": "SantoNino", "2026-01-18": "SantoNino"}
	if err := observeLocally(byDate, observed, celebrations, 2027); err != nil {
		t.Fatal(err)
	}
	for date, key := range map[string]string{"2027-10-31": "AllSaints", "2027-11-01": "OrdWeekday31Monday", "2027-01-17": "SantoNino"} {
		if events := byDate[date]; len(events) != 1 || events[0].Key != key {
			t.Errorf("%s: expected %s, got %+v", date, key, events)
		}
	}
	if name := byDate["2027-11-01"][0].Name; name != "Monday of the 31st Week of Ordinary Time" {
		t.Errorf("got %q", name)
	}
	if err := observeLocally(byDate, map[string]string{"2027-01-17": "Unknown"}, celebrations, 2027); err == nil {
		t.Error("an unknown celebration should be reported")
	}
}

func TestEnglishOrdinals(t *testing.T) {
	for number, expected := range map[string]string{"1": "1st", "2": "2nd", "11": "11th", "13": "13th", "19": "19th", "22": "22nd", "33": "33rd"} {
		if got := englishOrdinal(number); got != expected {
			t.Errorf("got %s, expected %s", got, expected)
		}
	}
}

func TestSecondReadingOfTheSunday(t *testing.T) {
	assigned := readings{{label: "first_reading", citation: "Isaiah 7:10-14"}, {label: "second_reading", citation: "Galatians 4:4-7"}}
	sunday := readings{{label: "second_reading", citation: "Philippians 4:4-7"}}
	changed, err := assigned.withSecondReading(sunday)
	if err != nil {
		t.Fatal(err)
	}
	if changed[0].citation != "Isaiah 7:10-14" || changed[1].citation != "Philippians 4:4-7" {
		t.Errorf("got %+v", changed)
	}
	if assigned[1].citation != "Galatians 4:4-7" {
		t.Error("the readings of the celebration itself changed")
	}
	if _, err := assigned.withSecondReading(readings{}); err == nil {
		t.Error("expected an error without a second reading on the Sunday")
	}
}

func TestTheTwoIsidores(t *testing.T) {
	if got := eventKey("StIsidore", "2027-05-15"); got != "StIsidoreFarmer" {
		t.Errorf("15 May: got %s", got)
	}
	if got := eventKey("StIsidore", "2027-04-04"); got != "StIsidore" {
		t.Errorf("4 April: got %s", got)
	}
}
