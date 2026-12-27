package main

import "testing"

func TestRegionalCalendar(t *testing.T) {
	byDate := map[string][]apiEvent{
		"2027-02-24": {{Key: "LentWeekday2Wednesday", Season: "LENT"}},
		"2027-05-23": {{Key: "Trinity", Grade: 7, Season: "ORDINARY_TIME"}},
		"2027-05-28": {{Key: "StBoniface", Grade: 3, Season: "ORDINARY_TIME"}},
		"2027-05-09": {{Key: "Easter7", Grade: 7, Season: "EASTER"}},
		"2027-05-10": {{Key: "EasterWeekday7Monday", Season: "EASTER"}, {Key: "StJohnAvila", Grade: 2, Season: "EASTER"}},
		"2027-05-14": {{Key: "StMatthiasAp", Grade: 4, Season: "EASTER"}},
		"2027-07-11": {{Key: "OrdSunday15", Grade: 5, Season: "ORDINARY_TIME"}},
		"2027-11-16": {{Key: "OrdWeekday33Tuesday", Season: "ORDINARY_TIME"}, {Key: "StGertrudeGreat", Grade: 2}},
		"2027-11-14": {{Key: "OrdSunday33", Grade: 5, Season: "ORDINARY_TIME"}},
		"2027-11-17": {{Key: "StElizabethHungary", Grade: 3, Season: "ORDINARY_TIME"}},
		"2027-11-19": {{Key: "OrdWeekday33Friday", Season: "ORDINARY_TIME"}},
	}
	days := []properDay{{Key: "StMatthiasAp", Day: "02-24", Rank: 4}, {Key: "StBenedict", Day: "07-11", Rank: 4}, {Key: "StBoniface", Day: "05-28", Rank: 4},
		{Key: "StGertrudeGreat", Day: "11-17", Rank: 2}, {Key: "StElizabethHungary", Day: "11-19", Rank: 3},
		{Key: "StDamienVeuster", Day: "05-10", Rank: 3}}
	name := func(key string) string { return "Saint " + key }
	if err := observeProper(byDate, days, 2027, name); err != nil {
		t.Fatal(err)
	}
	expected := map[string][]string{
		"2027-02-24": {"StMatthiasAp"},
		"2027-05-10": {"StDamienVeuster"},
		"2027-05-14": {"EasterWeekday7Friday"},
		"2027-05-28": {"StBoniface"},
		"2027-07-11": {"OrdSunday15"},
		"2027-11-16": {"OrdWeekday33Tuesday"},
		"2027-11-17": {"OrdWeekday33Wednesday", "StGertrudeGreat"},
		"2027-11-19": {"StElizabethHungary"},
	}
	for date, keys := range expected {
		events := byDate[date]
		if len(events) != len(keys) {
			t.Errorf("%s: expected %v, got %+v", date, keys, events)
			continue
		}
		for i, key := range keys {
			if events[i].Key != key {
				t.Errorf("%s: expected %v, got %+v", date, keys, events)
			}
		}
	}
	if weekday := byDate["2027-05-14"][0]; weekday.Name != "Friday of the 7th Week of Easter" || weekday.Season != "EASTER" {
		t.Errorf("got %+v", weekday)
	}
	if err := observeProper(byDate, []properDay{{Key: "StLucy", Day: "02-24", Rank: 4}}, 2027, name); err == nil {
		t.Error("two feasts on one day should be reported")
	}
}

// In 2024 Saint Patrick fell on a Sunday of Lent. A feast is left out then, but a solemnity is kept on another day.
func TestSolemnityOnASundayOfLent(t *testing.T) {
	days := func() map[string][]apiEvent {
		return map[string][]apiEvent{"2024-03-17": {{Key: "Lent5", Grade: 7, Season: "LENT"}}}
	}
	name := func(key string) string { return key }
	byDate := days()
	if err := observeProper(byDate, []properDay{{Key: "StPatrick", Day: "03-17", Rank: 4}}, 2024, name); err != nil || byDate["2024-03-17"][0].Key != "Lent5" {
		t.Errorf("got %+v, %v", byDate, err)
	}
	if err := observeProper(days(), []properDay{{Key: "StPatrick", Day: "03-17", Rank: 6}}, 2024, name); err == nil {
		t.Error("a solemnity without a day should be reported")
	}
}

// Where Corpus Christi takes the Sunday, the other days of the week still say which week it is.
func TestWeekdayAfterASolemnityOnSunday(t *testing.T) {
	byDate := map[string][]apiEvent{
		"2027-05-30": {{Key: "CorpusChristi", Grade: 7}},
		"2027-05-31": {{Key: "Visitation", Grade: 4}},
		"2027-06-01": {{Key: "StJustin", Grade: 3}},
		"2027-06-02": {{Key: "OrdWeekday9Wednesday"}},
	}
	weekday, err := seasonWeekday(byDate, "2027-05-31", "ORDINARY_TIME")
	if err != nil || weekday.Key != "OrdWeekday9Monday" || weekday.Name != "Monday of the 9th Week of Ordinary Time" {
		t.Errorf("got %+v, %v", weekday, err)
	}
	delete(byDate, "2027-06-02")
	if _, err := seasonWeekday(byDate, "2027-05-31", "ORDINARY_TIME"); err == nil {
		t.Error("a week without a number should be reported")
	}
}

func TestFeastsReplaceTheirDay(t *testing.T) {
	assigned := readings{{label: "gospel", citation: "Matthew 16:13-19"}}
	weekday, memorial := event{Key: "Weekday", Readings: assigned}, event{Key: "Memorial", Rank: 3, Readings: assigned}
	chair, sunday := event{Key: "ChairStPeter", Rank: 4, Readings: assigned}, event{Key: "OrdSunday17", Rank: 5, Readings: assigned}
	for _, item := range []struct {
		events   []event
		expected int
		first    string
	}{
		{[]event{weekday, chair}, 1, "ChairStPeter"},
		{[]event{chair, sunday}, 1, "OrdSunday17"},
		{[]event{weekday, memorial}, 2, "Weekday"},
		{[]event{weekday, {Key: "Willibrord", Rank: 6}}, 2, "Weekday"},
	} {
		if got := withoutReplaced(item.events); len(got) != item.expected || got[0].Key != item.first {
			t.Errorf("expected %d events from %s, got %+v", item.expected, item.first, got)
		}
	}
}
