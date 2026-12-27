package main

import (
	"slices"
	"strings"
	"testing"
)

func TestWeekdaysBesideMemorials(t *testing.T) {
	byDate := map[string][]apiEvent{
		"2026-01-02": {{Key: "StsBasilGreg", Grade: 3, Season: "CHRISTMAS"}},
		"2027-05-16": {{Key: "Pentecost", Grade: 7}},
		"2027-05-17": {{Key: "MaryMotherChurch", Grade: 3}},
		"2027-05-30": {{Key: "OrdSunday9", Grade: 5}},
		"2027-06-01": {{Key: "StJustinMartyr", Grade: 3}},
		"2027-06-03": {{Key: "OrdWeekday9Thursday"}, {Key: "Local", Grade: 3}},
		"2027-06-05": {{Key: "ImmaculateHeart", Grade: 2}, {Key: "StBoniface", Grade: 2}},
	}
	if err := addWeekdays(byDate); err != nil {
		t.Fatal(err)
	}
	expected := map[string]string{
		"2026-01-02": "ChristmasWeekdayJan2 StsBasilGreg", "2027-05-16": "Pentecost", "2027-05-17": "MaryMotherChurch", "2027-05-30": "OrdSunday9",
		"2027-06-01": "OrdWeekday9Tuesday StJustinMartyr", "2027-06-03": "OrdWeekday9Thursday Local",
		"2027-06-05": "OrdWeekday9Saturday ImmaculateHeart StBoniface",
	}
	for date, want := range expected {
		var keys []string
		for _, item := range byDate[date] {
			keys = append(keys, item.Key)
		}
		if got := strings.Join(keys, " "); got != want {
			t.Errorf("%s: expected %s, got %s", date, want, got)
		}
	}
	if name := byDate["2026-01-02"][0].Name; name != "Friday - Christmas Weekday" {
		t.Errorf("got %q", name)
	}
}

func TestReadingsOfAMemorial(t *testing.T) {
	set := func(name string, labels ...string) readings {
		var result readings
		for _, label := range labels {
			result = append(result, reading{label: label, citation: name + " " + label})
		}
		return result
	}
	weekday := event{Key: "Weekday", Readings: set("weekday", massReadings...)}
	for _, test := range []struct {
		memorial  event
		used      string
		from      int
		suggested bool
	}{
		{event{Key: "StAgnes", Rank: 3, Readings: set("saint", massReadings...)}, "weekday weekday weekday weekday", 4, true},
		{event{Key: "StPeterClaver", Rank: 3}, "weekday weekday weekday weekday", 4, false},
		{event{Key: "StBarnabasAp", Rank: 3, Readings: set("saint", massReadings...)}, "saint saint weekday weekday", 2, true},
		{event{Key: "StMartha", Rank: 3, Readings: set("saint", massReadings...)}, "weekday weekday saint saint", 2, true},
		{event{Key: "OurLadyOfSorrows", Rank: 3, Readings: set("saint", "first_reading", "responsorial_psalm", "gospel")}, "weekday weekday saint", 2, true},
		{event{Key: "ThanksgivingDay", Rank: 3}, "", 0, false},
		{event{Key: "StVincentDeacon", Rank: 2, Readings: set("saint", massReadings...)}, "saint saint saint saint", 0, false},
	} {
		events, err := withWeekdayReadings([]event{weekday, test.memorial})
		if err != nil {
			t.Fatal(err)
		}
		var used []string
		for _, item := range events[1].Readings {
			used = append(used, strings.Fields(item.citation)[0])
		}
		if got := strings.Join(used, " "); got != test.used || len(events[1].WeekdayReadings) != test.from || (events[1].SuggestedReadings != nil) != test.suggested {
			t.Errorf("%s: got %q, %v, %v", test.memorial.Key, got, events[1].WeekdayReadings, events[1].SuggestedReadings)
		}
		if !slices.Equal(events[0].WeekdayReadings, nil) || len(events[0].Readings) != 4 {
			t.Errorf("%s changed the weekday", test.memorial.Key)
		}
	}
	if _, err := withWeekdayReadings([]event{{Key: "StAgnes", Rank: 3}}); err == nil {
		t.Error("a memorial without its weekday should be reported")
	}
}

// On the weekdays of Lent and from 17 to 31 December the Mass of the day stays, and a memorial gives at most its collect.
func TestCommemorations(t *testing.T) {
	assigned := readings{{label: "gospel", citation: "Matthew 16:13-19"}}
	weekday := event{Key: "Weekday", Readings: assigned}
	for _, item := range []struct {
		date, season string
		saint        event
		rank         int
	}{
		{"2027-03-17", "LENT", event{Key: "StPatrick", Rank: 1, Readings: assigned}, 1},
		{"2027-02-27", "LENT", event{Key: "StGregoryNarek", Rank: 2, Readings: assigned}, 1},
		{"2026-12-21", "ADVENT", event{Key: "StPeterCanisius", Rank: 3, Readings: assigned}, 1},
		{"2026-12-29", "CHRISTMAS", event{Key: "StThomasBecket", Rank: 1, Readings: assigned}, 1},
		{"2026-12-16", "ADVENT", event{Key: "Local", Rank: 2, Readings: assigned}, 2},
		{"2027-01-23", "ORDINARY_TIME", event{Key: "StVincentDeacon", Rank: 2, Readings: assigned}, 2},
		{"2027-03-17", "LENT", event{Key: "StPatrick", Rank: 6, Readings: assigned}, 6},
	} {
		events, err := withCommemorations([]event{weekday, item.saint}, item.date, item.season)
		if err != nil {
			t.Fatal(err)
		}
		if saint := events[1]; saint.Rank != item.rank || (len(saint.Readings) == 0) != (item.rank == 1) {
			t.Errorf("%s: got %+v", item.date, saint)
		}
		if len(events[0].Readings) != 1 || item.saint.Readings == nil {
			t.Errorf("%s: the weekday changed", item.date)
		}
	}
	if _, err := withCommemorations([]event{{Key: "StPatrick", Rank: 1}}, "2027-03-17", "LENT"); err == nil {
		t.Error("a commemoration without its weekday should be reported")
	}
}
