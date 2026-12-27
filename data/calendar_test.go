package data

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

type calendarFile struct {
	Profiles []struct {
		ID      string `json:"id"`
		Country string `json:"country"`
		Days    []struct {
			Date   string `json:"date"`
			Events []struct {
				Key      string         `json:"key"`
				Name     string         `json:"name"`
				Rank     int            `json:"rank"`
				Readings map[string]any `json:"readings"`
			} `json:"events"`
		} `json:"days"`
	} `json:"profiles"`
}

// expectedDates gives the rule of each bishops' conference for the solemnities that can move to a Sunday.
var expectedDates = map[string]struct{ epiphanyOn6January, ascensionOnThursday, corpusChristiOnThursday bool }{
	"at":                          {true, true, true},
	"au":                          {false, false, false},
	"be":                          {false, true, false},
	"br":                          {false, false, true},
	"ca":                          {false, false, false},
	"ch":                          {false, true, true},
	"ch-corpus-christi-sunday":    {false, true, false},
	"ch-epiphany-january":         {true, true, true},
	"ch-fr":                       {false, true, true},
	"ch-fr-corpus-christi-sunday": {false, true, false},
	"ch-it":                       {true, true, true},
	"de":                          {true, true, true},
	"es":                          {true, false, false},
	"fr":                          {false, true, false},
	"gb-england-wales":            {true, true, false},
	"id":                          {false, true, false},
	"ie":                          {true, false, false},
	"it":                          {true, false, false},
	"mx":                          {false, false, true},
	"nl":                          {false, true, false},
	"nz":                          {false, false, false},
	"ph":                          {false, false, false},
	"pt":                          {false, false, true},
	"us":                          {false, false, false},
	"us-ascension-thursday":       {false, true, false},
}

// Sundays whose highest celebration has no citations in the source. The Liturgy Helper
// can't prepare them until the readings of that celebration are added after a review.
var sundaysWithoutReadings = map[string]string{
	"nl 2026-10-25": "VerjaardagWijdingKerken",
	"nl 2027-11-07": "Willibrord",
	"pt 2027-02-07": "FiveWoundsLord",
}

// localCelebrations are the days on which a country keeps a celebration of its own, or keeps
// a solemnity on a Sunday instead of its weekday. They were checked against the calendars of
// England and Wales and GCatholic, and need the same check for every new year.
var localCelebrations = map[string]string{
	"br 2026-06-28": "StsPeterPaulAp", "br 2026-06-29": "OrdWeekday13Monday",
	"br 2026-08-16": "Assumption", "br 2026-08-15": "OrdWeekday19Saturday",
	"br 2027-07-04": "StsPeterPaulAp", "br 2027-06-29": "OrdWeekday13Tuesday",
	"br 2027-11-07": "AllSaints", "br 2027-11-01": "OrdWeekday31Monday",
	"es 2026-07-25": "StJamesPatronSpain", "es 2027-07-25": "StJamesPatronSpain",
	"gb-england-wales 2026-06-28": "StsPeterPaulAp", "gb-england-wales 2026-06-29": "OrdWeekday13Monday",
	"gb-england-wales 2026-08-16": "Assumption", "gb-england-wales 2026-08-15": "OrdWeekday19Saturday",
	"gb-england-wales 2027-10-31": "AllSaints", "gb-england-wales 2027-11-01": "OrdWeekday31Monday",
	"id 2026-08-16": "Assumption", "id 2026-08-15": "OrdWeekday19Saturday",
	"mx 2026-12-12": "GuadalupePatronMexico", "mx 2027-12-12": "GuadalupePatronMexico",
	"ph 2026-01-18": "SantoNino", "ph 2027-01-17": "SantoNino",
	"pt 2027-02-07": "FiveWoundsLord",
}

func TestLocalCelebrations(t *testing.T) {
	years, err := Years()
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, year := range years {
		var calendar calendarFile
		if err := ReadJSON(fmt.Sprintf("liturgy-%d.json.gz", year), &calendar); err != nil {
			t.Fatal(err)
		}
		for _, profile := range calendar.Profiles {
			for _, day := range profile.Days {
				expected := localCelebrations[profile.ID+" "+day.Date]
				if expected == "" {
					continue
				}
				found++
				if len(day.Events) != 1 || day.Events[0].Key != expected {
					t.Errorf("%s %s: expected only %s, got %+v", profile.ID, day.Date, expected, day.Events)
				}
			}
		}
	}
	if found != len(localCelebrations) {
		t.Errorf("found %d of %d days", found, len(localCelebrations))
	}
}

// A solemnity on a Sunday of Advent keeps the second reading of that Sunday, as the bishops of Mexico decreed for 2021.
func TestGuadalupeOnASundayOfAdvent(t *testing.T) {
	expected := map[int]string{2026: "Galatians 4:4-7", 2027: "Philippians 4:4-7"}
	for year, reading := range expected {
		var calendar calendarFile
		if err := ReadJSON(fmt.Sprintf("liturgy-%d.json.gz", year), &calendar); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, profile := range calendar.Profiles {
			for _, day := range profile.Days {
				if profile.ID != "mx" || day.Date != fmt.Sprintf("%d-12-12", year) {
					continue
				}
				found = true
				if got := day.Events[0].Readings["second_reading"]; got != reading {
					t.Errorf("%s: expected %s, got %v", day.Date, reading, got)
				}
			}
		}
		if !found {
			t.Errorf("no 12 December %d in the calendar of Mexico", year)
		}
	}
}

// The German-speaking countries keep some feasts on days or with ranks of their own. Only Germany keeps
// Saint Boniface as a feast. Europe keeps its patrons as feasts, and every country Saint Mary Magdalene.
func TestRegionalCalendars(t *testing.T) {
	expected := map[string]string{
		"de 2026-02-24": "StMatthiasAp 4", "at 2027-02-24": "StMatthiasAp 4", "nz 2027-05-14": "StMatthiasAp 4",
		"de 2027-05-14": "EasterWeekday7Friday 0", "at 2027-05-31": "OrdWeekday9Monday 0", "nz 2027-05-31": "Visitation 4",
		"de 2026-07-02": "Visitation 4", "at 2027-07-02": "Visitation 4", "de 2027-04-29": "StCatherineSiena 4",
		"de 2027-06-05": "StBoniface 4", "at 2026-06-05": "StBoniface 3", "at 2027-06-05": "ImmaculateHeart 2",
		"de 2027-07-11": "OrdSunday15 5", "de 2026-08-09": "OrdSunday19 5", "at 2027-08-09": "StEdithStein 4",
		"de 2026-11-19": "StElizabethHungary 3", "at 2026-11-17": "OrdWeekday33Tuesday 0", "nz 2026-11-17": "StElizabethHungary 3",
	}
	countries := map[string]bool{"at": true, "be": true, "ch": true, "ch-corpus-christi-sunday": true, "ch-epiphany-january": true, "ch-fr": true,
		"ch-fr-corpus-christi-sunday": true, "ch-it": true, "de": true, "es": true, "fr": true, "gb-england-wales": true, "ie": true, "it": true, "nl": true, "pt": true}
	for id := range expectedDates {
		expected[id+" 2026-07-22"], expected[id+" 2027-07-22"] = "StMaryMagdalene 4", "StMaryMagdalene 4"
		if countries[id] {
			expected[id+" 2026-02-14"], expected[id+" 2027-04-29"] = "StsCyrilMethodius 4", "StCatherineSiena 4"
			expected[id+" 2026-07-11"], expected[id+" 2027-07-23"] = "StBenedict 4", "StBridget 4"
			expected[id+" 2027-08-09"] = "StEdithStein 4"
		} else {
			expected[id+" 2026-02-14"], expected[id+" 2026-07-11"] = "StsCyrilMethodius 3", "StBenedict 3"
		}
	}
	for id := range expectedDates {
		if strings.HasPrefix(id, "ch") {
			expected[id+" 2026-09-25"], expected[id+" 2027-09-25"] = "StNicholasFlue 6", "StNicholasFlue 6"
		}
	}
	// German-speaking Switzerland follows the regional calendar, the other two regions the general one.
	expected["ch 2027-02-24"], expected["ch-fr 2027-02-24"], expected["ch-it 2027-05-14"] = "StMatthiasAp 4", "LentWeekday2Wednesday 0", "StMatthiasAp 4"
	expected["ch 2026-07-02"], expected["ch-fr 2027-05-31"], expected["ch-it 2027-05-31"] = "Visitation 4", "Visitation 4", "Visitation 4"
	expected["ch 2026-09-30"], expected["ch-it 2026-09-30"], expected["ch 2027-06-05"] = "OrdWeekday26Wednesday 0", "StJerome 3", "ImmaculateHeart 2"
	expected["gb-england-wales 2026-10-09"], expected["gb-england-wales 2027-10-09"] = "StJohnNewman 4", "StJohnNewman 4"
	expected["ca 2026-09-26"], expected["us 2026-12-12"], expected["ca 2026-07-26"] = "StsJeanBrebeuf 4", "OurLadyOfGuadalupe 4", "OrdSunday17 5"
	for id := range expectedDates {
		expected[id+" 2027-02-22"] = "ChairStPeter 4"
	}
	found := 0
	for _, year := range []int{2026, 2027} {
		var calendar calendarFile
		if err := ReadJSON(fmt.Sprintf("liturgy-%d.json.gz", year), &calendar); err != nil {
			t.Fatal(err)
		}
		for _, profile := range calendar.Profiles {
			for _, day := range profile.Days {
				want := expected[profile.ID+" "+day.Date]
				if want == "" {
					continue
				}
				found++
				if first := day.Events[0]; fmt.Sprintf("%s %d", first.Key, first.Rank) != want {
					t.Errorf("%s %s: expected %s, got %s %d", profile.ID, day.Date, want, first.Key, first.Rank)
				}
			}
		}
	}
	if found != len(expected) {
		t.Errorf("found %d of %d days", found, len(expected))
	}
}

// Belgium keeps Saint Damien as a memorial with the readings of the weekday. In 2026 his day is a Sunday.
func TestBelgiumAndPhilippines(t *testing.T) {
	expected := map[string]string{
		"be 2026-02-06": "OrdWeekday4Friday 0, StAmand 3",
		"be 2026-02-07": "StsPaulMiki 3",
		"be 2027-02-06": "OrdWeekday4Saturday 0, StAmand 3",
		"be 2027-02-07": "OrdSunday5 5",
		"be 2026-05-10": "Easter6 7",
		"be 2027-05-10": "EasterWeekday7Monday 0, StDamienVeuster 3",
		"be 2026-11-03": "OrdWeekday31Tuesday 0, StHubert 3",
		"be 2027-11-03": "OrdWeekday31Wednesday 0, StHubert 3",
		"fr 2026-02-06": "StsPaulMiki 3",
		"ph 2026-01-09": "JesusNazareno 5",
		"ph 2027-01-09": "JesusNazareno 5",
		"ph 2026-09-28": "StsLawrenceRuiz 4",
		"ph 2027-09-28": "StsLawrenceRuiz 4",
		"nz 2026-09-28": "OrdWeekday26Monday 0, StWenceslaus 2, StsLawrenceRuiz 2",
		"ph 2026-10-21": "StPedroCalungsod 4",
		"ph 2027-10-21": "StPedroCalungsod 4",
		"ph 2026-02-06": "StsPaulMiki 3",
	}
	for _, year := range []int{2026, 2027} {
		var calendar calendarFile
		if err := ReadJSON(fmt.Sprintf("liturgy-%d.json.gz", year), &calendar); err != nil {
			t.Fatal(err)
		}
		for _, profile := range calendar.Profiles {
			for _, day := range profile.Days {
				want, ok := expected[profile.ID+" "+day.Date]
				if !ok {
					continue
				}
				delete(expected, profile.ID+" "+day.Date)
				var got []string
				for _, item := range day.Events {
					got = append(got, fmt.Sprintf("%s %d", item.Key, item.Rank))
				}
				if strings.Join(got, ", ") != want {
					t.Errorf("%s on %s: expected %s, got %s", profile.ID, day.Date, want, strings.Join(got, ", "))
				}
			}
		}
	}
	if len(expected) > 0 {
		t.Errorf("not in the calendar: %v", expected)
	}
}

// Saint John Henry Newman has been in the General Roman Calendar since the decree of 9 November 2025.
func TestNewmanInEveryCalendar(t *testing.T) {
	for _, year := range []int{2026, 2027} {
		var calendar calendarFile
		if err := ReadJSON(fmt.Sprintf("liturgy-%d.json.gz", year), &calendar); err != nil {
			t.Fatal(err)
		}
		for _, profile := range calendar.Profiles {
			rank, gospel := 2, any(nil)
			if profile.ID == "gb-england-wales" {
				rank = 4
			}
			found := 0
			for _, day := range profile.Days {
				for _, event := range day.Events {
					if event.Key == "StJohnNewman" && day.Date == fmt.Sprintf("%d-10-09", year) && event.Rank == rank {
						found++
						gospel = event.Readings["gospel"]
					}
				}
			}
			if found != 1 || gospel != "Matthew 13:47-52" {
				t.Errorf("%s %d: found him %d times, with the gospel %v", profile.ID, year, found, gospel)
			}
		}
	}
}

func TestTransferredSolemnities(t *testing.T) {
	easters := map[int]time.Time{
		2026: time.Date(2026, time.April, 5, 0, 0, 0, 0, time.UTC),
		2027: time.Date(2027, time.March, 28, 0, 0, 0, 0, time.UTC),
	}
	years, err := Years()
	if err != nil {
		t.Fatal(err)
	}
	if len(years) != len(easters) {
		t.Fatalf("got calendars for %v, expected %d years", years, len(easters))
	}
	for _, year := range years {
		t.Run(fmt.Sprint(year), func(t *testing.T) { checkSolemnities(t, year, easters[year]) })
	}
}

func checkSolemnities(t *testing.T, year int, easter time.Time) {
	var calendar calendarFile
	if err := ReadJSON(fmt.Sprintf("liturgy-%d.json.gz", year), &calendar); err != nil {
		t.Fatal(err)
	}
	if len(calendar.Profiles) != len(expectedDates) {
		t.Errorf("got %d calendars, expected %d", len(calendar.Profiles), len(expectedDates))
	}
	epiphanySunday := time.Date(year, time.January, 2, 0, 0, 0, 0, time.UTC)
	for epiphanySunday.Weekday() != time.Sunday {
		epiphanySunday = epiphanySunday.AddDate(0, 0, 1)
	}
	either := func(fixed bool, date, sunday time.Time) string {
		if fixed {
			return date.Format(time.DateOnly)
		}
		return sunday.Format(time.DateOnly)
	}
	for _, profile := range calendar.Profiles {
		dates := make(map[string][]string)
		for _, day := range profile.Days {
			hasReadings := false
			for _, event := range day.Events {
				dates[event.Key] = append(dates[event.Key], day.Date)
				hasReadings = hasReadings || len(event.Readings) > 0
				if event.Name == "" {
					t.Errorf("%s %s: %s has no name", profile.ID, day.Date, event.Key)
				}
			}
			if !hasReadings && sundaysWithoutReadings[profile.ID+" "+day.Date] == "" {
				t.Errorf("%s has no readings on %s", profile.ID, day.Date)
			}
		}
		for _, day := range profile.Days {
			date, err := time.Parse(time.DateOnly, day.Date)
			if err != nil {
				t.Fatal(err)
			}
			if date.Weekday() != time.Sunday || len(day.Events) == 0 {
				continue
			}
			// The website shows the first event of the highest rank.
			primary := day.Events[0]
			for _, event := range day.Events[1:] {
				if event.Rank > primary.Rank {
					primary = event
				}
			}
			known, isKnown := sundaysWithoutReadings[profile.ID+" "+day.Date]
			if missing := len(primary.Readings) == 0; missing != isKnown || isKnown && known != primary.Key {
				t.Errorf("%s %s: readings of %s missing: %t, listed as missing: %q", profile.ID, day.Date, primary.Key, missing, known)
			}
		}
		rule := expectedDates[profile.ID]
		for key, expected := range map[string]string{
			"Easter":        easter.Format(time.DateOnly),
			"Epiphany":      either(rule.epiphanyOn6January, time.Date(year, time.January, 6, 0, 0, 0, 0, time.UTC), epiphanySunday),
			"Ascension":     either(rule.ascensionOnThursday, easter.AddDate(0, 0, 39), easter.AddDate(0, 0, 42)),
			"CorpusChristi": either(rule.corpusChristiOnThursday, easter.AddDate(0, 0, 60), easter.AddDate(0, 0, 63)),
		} {
			if len(dates[key]) != 1 || dates[key][0] != expected {
				t.Errorf("%s has %s on %v, expected %s", profile.ID, key, dates[key], expected)
			}
		}
	}
}

func TestEventNamesCoverSharedCalendar(t *testing.T) {
	years, err := Years()
	if err != nil {
		t.Fatal(err)
	}
	for _, year := range years {
		var calendar calendarFile
		if err := ReadJSON(fmt.Sprintf("liturgy-%d.json.gz", year), &calendar); err != nil {
			t.Fatal(err)
		}
		var names map[string]map[string]string
		if err := ReadJSON(fmt.Sprintf("event-names-%d.json.gz", year), &names); err != nil {
			t.Fatal(err)
		}
		for _, language := range []string{"de", "es", "fil", "fr", "id", "it", "nl", "pt"} {
			for key, name := range names[language] {
				// The source hides a soft hyphen in some names, where a search doesn't find them.
				if strings.ContainsAny(name, "\u00ad'") || strings.Contains(name, " del 8 ") {
					t.Errorf("%d %s %s: %q", year, language, key, name)
				}
			}
			for _, profile := range calendar.Profiles {
				for _, day := range profile.Days {
					for _, event := range day.Events {
						if names[language][event.Key] == "" {
							t.Errorf("%s in %d has no %s name for %s", profile.ID, year, language, event.Key)
						}
					}
				}
			}
		}
	}
}
