package data

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

type calendarEvent struct {
	Key       string                                           `json:"key"`
	Name      string                                           `json:"name"`
	Rank      int                                              `json:"rank"`
	Readings  map[string]any                                   `json:"readings"`
	Sources   map[string]struct{ Name, Publisher, URL string } `json:"reading_sources"`
	Weekday   []string                                         `json:"weekday_readings"`
	Suggested map[string]any                                   `json:"suggested_readings"`
}

type calendarFile struct {
	Profiles []struct {
		ID      string `json:"id"`
		Country string `json:"country"`
		Days    []struct {
			Date   string          `json:"date"`
			Events []calendarEvent `json:"events"`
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
				main := slices.MaxFunc(day.Events, func(a, b calendarEvent) int { return a.Rank - b.Rank })
				if main.Rank < 3 && strings.HasSuffix(want, " 0") {
					// Beside optional memorials only, the day is the weekday.
					main = day.Events[0]
				}
				if fmt.Sprintf("%s %d", main.Key, main.Rank) != want {
					t.Errorf("%s %s: expected %s, got %s %d", profile.ID, day.Date, want, main.Key, main.Rank)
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
		"be 2026-02-07": "OrdWeekday4Saturday 0, StsPaulMiki 3",
		"be 2027-02-06": "OrdWeekday4Saturday 0, StAmand 3",
		"be 2027-02-07": "OrdSunday5 5",
		"be 2026-05-10": "Easter6 7",
		"be 2027-05-10": "EasterWeekday7Monday 0, StDamienVeuster 3",
		"be 2026-11-03": "OrdWeekday31Tuesday 0, StHubert 3",
		"be 2027-11-03": "OrdWeekday31Wednesday 0, StHubert 3",
		"fr 2026-02-06": "OrdWeekday4Friday 0, StsPaulMiki 3",
		"ph 2026-01-09": "JesusNazareno 5",
		"ph 2027-01-09": "JesusNazareno 5",
		"ph 2026-09-28": "StsLawrenceRuiz 4",
		"ph 2027-09-28": "StsLawrenceRuiz 4",
		"nz 2026-09-28": "OrdWeekday26Monday 0, StWenceslaus 2, StsLawrenceRuiz 2",
		"ph 2026-10-21": "StPedroCalungsod 4",
		"ph 2027-10-21": "StPedroCalungsod 4",
		"ph 2026-02-06": "OrdWeekday4Friday 0, StsPaulMiki 3",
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

// Days that the bishops of the country publish: AELF for be, ca, ch-fr, and fr, and the USCCB's calendar for 2027.
// Saint Barnabas in 2026 follows the USCCB, because AELF gives his own first reading only in 2027.
var memorialReadings = map[string]string{
	"be 2026-02-07":    "StsPaulMiki: 1 Kings 3:4-13 | Mark 6:30-34",
	"be 2026-11-03":    "StHubert: Philippians 2:5-11 | Luke 14:15-24",
	"be 2027-05-10":    "StDamienVeuster: Acts 19:1-8 | John 16:29-33",
	"fr 2026-01-02":    "StsBasilGreg: 1 John 2:22-28 | John 1:19-28",
	"fr 2026-02-06":    "StsPaulMiki: Sirach 47:2-11 | Mark 6:14-29",
	"us 2026-06-11":    "StBarnabasAp: Acts 11:21b-26; 13:1-3 | Matthew 5:20-26",
	"us 2027-01-04":    "StElizabethSeton: 1 John 3:22-4:6 | Matthew 4:12-17, 23-25",
	"us 2027-01-21":    "StAgnes: Hebrews 7:25-8:6 | Mark 3:7-12",
	"us 2027-01-26":    "StsTimothyTitus: 2 Timothy 1:1-8|Titus 1:1-5 | Mark 3:31-35",
	"ch-fr 2027-05-17": "MaryMotherChurch: Genesis 3: 9-15, 20|Acts 1: 12-14 | John 19: 25-34",
	"us 2027-06-11":    "StBarnabasAp: Acts 11:21b-26; 13:1-3 | Matthew 5:27-32",
	"us 2027-07-14":    "KateriTekakwitha: Exodus 3:1-6, 9-12 | Matthew 11:25-27",
	"us 2027-07-26":    "StsJoachimAnne: Exodus 32:15-24, 30-34 | Matthew 13:31-35",
	"us 2027-07-29":    "StMartha: Exodus 40:16-21, 34-38 | John 11:19-27|Luke 10:38-42",
	"fr 2026-08-29":    "BeheadingJohnBaptist: 1 Corinthians 1:26-31 | Mark 6:17-29",
	"us 2027-09-15":    "OurLadyOfSorrows: 1 Timothy 3:14-16 | John 19:25-27|Luke 2:33-35",
	"us 2027-10-02":    "GuardianAngels: Baruch 4:5-12, 27-29 | Matthew 18:1-5, 10",
	"us 2027-10-04":    "StFrancisAssisi: Jonah 1:1-2:2, 11 | Luke 10:25-37",
	"us 2027-10-07":    "OurLadyOfTheRosary: Malachi 3:13-20b | Luke 11:5-13",
	"ca 2027-10-16":    "StMargueritedYouville: Romans 4:13, 16-18 | Luke 12:8-12",
	"us 2027-11-22":    "StCecilia: Daniel 1:1-6, 8-20 | Luke 21:1-4",
}

func TestReadingsOfMemorials(t *testing.T) {
	compared := 0
	eachEvent(t, func(where string, item calendarEvent, day []calendarEvent) {
		if want, ok := memorialReadings[where]; ok && item.Rank == 3 {
			compared++
			if got := fmt.Sprintf("%s: %v | %v", item.Key, item.Readings["first_reading"], item.Readings["gospel"]); got != want {
				t.Errorf("%s: expected %s, got %s", where, want, got)
			}
		}
		switch item.Key {
		case "IndependenceDay", "LabourDay", "PrayerUnborn", "ThanksgivingDay", "MaryMotherChurch":
			return
		}
		if item.Rank != 3 {
			if item.Weekday != nil || item.Suggested != nil {
				t.Errorf("%s: %s is no obligatory memorial", where, item.Key)
			}
			return
		}
		if day[0].Rank != 0 || len(item.Weekday) < 2 {
			t.Errorf("%s: %s has no weekday beside it", where, item.Key)
			return
		}
		for _, label := range []string{"first_reading", "responsorial_psalm", "gospel"} {
			if item.Readings[label] == nil {
				t.Errorf("%s: %s has no %s", where, item.Key, label)
			}
		}
		for _, label := range item.Weekday {
			if item.Readings[label] != day[0].Readings[label] {
				t.Errorf("%s: the %s of %s isn't the one of the weekday", where, label, item.Key)
			}
		}
	})
	if compared != len(memorialReadings) {
		t.Errorf("compared %d of %d days", compared, len(memorialReadings))
	}
}

// When two obligatory memorials meet, both become optional, so the weekday belongs to the choice.
func TestWeekdayOnDaysWithOnlyOptionalMemorials(t *testing.T) {
	eachEvent(t, func(where string, item calendarEvent, day []calendarEvent) {
		if highest(day) < 3 && !slices.ContainsFunc(day, func(other calendarEvent) bool { return other.Rank == 0 && len(other.Readings) > 0 }) {
			t.Errorf("%s: %s has no weekday beside it", where, item.Key)
		}
	})
}

// On the weekdays of Lent and from 17 to 31 December only the collect can come from a saint, so the day has one
// Mass and one set of readings. The dates for 2027 were compared with the calendar of the bishops of the US.
func TestCommemorations(t *testing.T) {
	lent := map[string][2]string{"2026": {"2026-02-18", "2026-04-01"}, "2027": {"2027-02-10", "2027-03-24"}}
	closed := map[string][2]string{"2026": {"2026-03-29", "2026-04-04"}, "2027": {"2027-03-21", "2027-03-27"}}
	expected := map[string]string{
		"us 2026-12-21": "AdventWeekdayDec21 StPeterCanisius", "us 2027-12-23": "AdventWeekdayDec23 StJohnKanty",
		"us 2026-12-29": "ChristmasWeekdayDec29 StThomasBecket", "us 2027-03-17": "LentWeekday5Wednesday StPatrick",
		"nl 2026-12-21": "AdventWeekdayDec21 StPeterCanisius", "us 2027-03-03": "LentWeekday3Wednesday StKatharineDrexel",
		"us 2027-02-11": "ThursdayAfterAshWednesday OurLadyOfLourdes", "de 2027-02-27": "LentWeekday2Saturday StGregoryNarek",
	}
	found := map[string]bool{}
	eachEvent(t, func(where string, item calendarEvent, day []calendarEvent) {
		date := where[strings.LastIndex(where, " ")+1:]
		year := date[:4]
		keeps := date >= lent[year][0] && date <= lent[year][1] || date[5:] >= "12-17"
		if item.Rank == 0 || item.Rank > 3 {
			return
		}
		if (item.Rank == 1) != keeps {
			t.Errorf("%s: %s has rank %d", where, item.Key, item.Rank)
		}
		if item.Rank != 1 {
			return
		}
		if item.Readings != nil || item.Weekday != nil || item.Suggested != nil {
			t.Errorf("%s: the commemoration of %s has readings", where, item.Key)
		}
		if len(day) != 2 || day[0].Rank != 0 || len(day[0].Readings) < 3 {
			t.Errorf("%s: %s has no weekday beside it", where, item.Key)
			return
		}
		if date == lent[year][0] || date >= closed[year][0] && date <= closed[year][1] {
			t.Errorf("%s: %s falls on Ash Wednesday or in Holy Week", where, item.Key)
		}
		if want, ok := expected[where]; ok {
			found[where] = want == day[0].Key+" "+item.Key
		}
	})
	for where := range expected {
		if !found[where] {
			t.Errorf("%s: expected %s", where, expected[where])
		}
	}
}

// Four countries keep Saint Patrick as a feast or a solemnity in Lent, and England does the same with Saint Thomas Becket
// in the Octave of Christmas. The Mass of the weekday gives way there.
func TestSaintPatrickAndSaintThomasBecket(t *testing.T) {
	expected := map[string]string{
		"ie 03-17": "StPatrick 6: Sirach 39:6-10 | 2 Timothy 4:1-8 | Matthew 13:24-32",
		"au 03-17": "StPatrick 6: Jeremiah 1:4-9 | Acts 13:46-49 | Luke 10:1-12, 17-20",
		"nz 03-17": "StPatrick 4: Jeremiah 1:4-9|Acts 13:46-49 | <nil> | Luke 10:1-12, 17-20",

		"gb-england-wales 03-17": "StPatrick 4: 1 Peter 4:7-11 | <nil> | Luke 5:1-11",
		"gb-england-wales 12-29": "StThomasBecket 4: Colossians 1:24-29 | <nil> | Luke 22:24-30",
	}
	found := 0
	eachEvent(t, func(where string, item calendarEvent, day []calendarEvent) {
		profile, date, _ := strings.Cut(where, " ")
		want := expected[profile+" "+date[5:]]
		if want == "" {
			return
		}
		found++
		got := fmt.Sprintf("%s %d: %v | %v | %v", item.Key, item.Rank, item.Readings["first_reading"], item.Readings["second_reading"], item.Readings["gospel"])
		if got != want || len(day) != 1 {
			t.Errorf("%s: expected %s, got %s", where, want, got)
		}
	})
	if found != 2*len(expected) {
		t.Errorf("found %d of %d days", found, 2*len(expected))
	}
}

func highest(day []calendarEvent) int {
	return slices.MaxFunc(day, func(a, b calendarEvent) int { return a.Rank - b.Rank }).Rank
}

// TestNationalFeasts checks the days on which a country keeps its own celebration instead of the weekday.
func TestNationalFeasts(t *testing.T) {
	expected := map[string]string{
		"br 2027-07-16": "OurLadyOfMountCarmel 4: Zechariah 2:14-17 | <nil> | Matthew 12:46-50",
		"br 2027-08-23": "StRoseLima 4: 2 Corinthians 10:17-11:2 | <nil> | Matthew 13:44-46",
		"br 2026-10-12": "AparecidaPatronBrazil 6: Esther 5:1b-2; 7:2b-3 | Revelation 12:1, 5, 13a, 15-16a | John 2:1-11",
		"br 2027-10-12": "AparecidaPatronBrazil 6: Esther 5:1b-2; 7:2b-3 | Revelation 12:1, 5, 13a, 15-16a | John 2:1-11",
		"br 2026-12-12": "OurLadyOfGuadalupe 4: Galatians 4:4-7 | <nil> | Luke 1:39-47",
		"es 2026-05-28": "EternalHighPriestSpain 4: Genesis 22:9-18|Hebrews 10:4-10 | <nil> | Matthew 26:36-42",
		"es 2027-05-20": "EternalHighPriestSpain 4: Jeremiah 31:31-34|Hebrews 10:11-18 | <nil> | Mark 14:12a, 22-25",
		"es 2027-10-12": "OurLadyOfThePillar 4: 1 Chronicles 15:3-4, 15-16; 16:1-2|Acts 1:12-14 | <nil> | Luke 11:27-28",
		"es 2027-10-15": "StTeresaJesus 4: Sirach 15:1-6 | <nil> | Matthew 11:25-30",
		"mx 2027-02-05": "StPhilipJesus 4: 2 Corinthians 4:7-15|Wisdom 3:1-9 | <nil> | Luke 9:23-26",
		"mx 2027-05-03": "HolyCrossMexico 4: Acts 2:14, 22-24, 32-36|Philippians 2:6-11 | <nil> | John 3:13-17",
		"mx 2026-05-04": "StsPhilipJames 4: 1 Corinthians 15:1-8a | <nil> | John 14:6-14",
		"mx 2027-05-04": "StsPhilipJames 4: 1 Corinthians 15:1-8a | <nil> | John 14:6-14",
		"mx 2027-05-20": "EternalHighPriestMexico 4: Isaiah 52:13-53:12|Hebrews 10:12-23 | <nil> | Luke 22:14-20",
		"mx 2027-08-30": "StRoseLima 4: 2 Corinthians 10:17-11:2 | <nil> | Matthew 13:44-46",
		"ph 2026-05-28": "EternalHighPriest 4: Genesis 22:9-18|Hebrews 10:4-10 | <nil> | Matthew 26:36-42",
		"ph 2027-05-20": "EternalHighPriest 4: Jeremiah 31:31-34|Hebrews 10:11-18 | <nil> | Mark 14:22-25",
		"au 2026-05-25": "HelpChristiansAustralia 6: Genesis 3:9-15, 20 | Ephesians 3:14-19 | Luke 8:19-21",
		"au 2027-05-24": "HelpChristiansAustralia 6: Genesis 3:9-15, 20 | Ephesians 3:14-19 | Luke 8:19-21",
		"au 2026-08-08": "StMaryMacKillop 4: 1 Kings 17:8-16|Colossians 3:12-17 | <nil> | Matthew 6:25-34",
		"au 2027-04-26": "StMarkEvangelist 4: 1 Peter 5:5b-14 | <nil> | Mark 16:15-20",
		"nz 2027-04-26": "StMarkEvangelist 4: 1 Peter 5:5b-14 | <nil> | Mark 16:15-20",
		"nz 2027-04-28": "StPeterChanel 4: 1 Corinthians 1:18-25 | <nil> | Mark 1:14-20",
		"ie 2027-02-01": "StBrigidKildare 4: Job 31:16-20, 24-25, 31-32|Ephesians 3:14-21 | <nil> | Luke 6:32-38",
		"ie 2027-06-09": "StColumba 4: Romans 12:1-2, 9-13|2 Corinthians 5:14-21 | <nil> | Matthew 8:18-27",
		"ie 2027-11-06": "AllSaintsIreland 4: Hebrews 11:2; 12:1-4, 15; 13:1|Sirach 44:1-15 | <nil> | Luke 6:20-26",
		"id 2027-10-01": "StThereseChildJesus 4: Isaiah 66:10-14c | <nil> | Matthew 18:1-5",
		"id 2027-12-03": "StFrancisXavier 4: 1 Corinthians 9:16-19, 22-23 | <nil> | Mark 16:15-20",
	}
	// A Sunday takes precedence, and a feast that moved leaves its old day to the weekday.
	first := map[string]string{
		"au 2027-08-08": "OrdSunday19", "ie 2026-02-01": "OrdSunday4", "br 2027-12-12": "Advent3", "mx 2026-05-03": "Easter5",
		"au 2026-04-26": "Easter4", "au 2026-04-25": "EasterWeekday3Saturday", "mx 2027-08-23": "OrdWeekday21Monday",
	}
	found := 0
	eachEvent(t, func(where string, item calendarEvent, day []calendarEvent) {
		if want := first[where]; want != "" && item.Key == day[0].Key {
			found++
			if item.Key != want {
				t.Errorf("%s: expected %s, got %s", where, want, item.Key)
			}
		}
		want := expected[where]
		if want == "" {
			return
		}
		found++
		got := fmt.Sprintf("%s %d: %v | %v | %v", item.Key, item.Rank, item.Readings["first_reading"], item.Readings["second_reading"], item.Readings["gospel"])
		if got != want || len(day) != 1 {
			t.Errorf("%s: expected %s, got %s", where, want, got)
		}
	})
	if found != len(expected)+len(first) {
		t.Errorf("found %d of %d days", found, len(expected)+len(first))
	}
}

// The three published sets for Saint Pedro Calungsod stay together, each with its source.
// The source keeps three saints on their general days in the United States, where the bishops move them.
func TestMovedMemorialsInTheUnitedStates(t *testing.T) {
	saints := []string{"StVincentDeacon", "StCamillusDeLellis", "StPaulCross"}
	// In 2027, 18 July is a Sunday.
	moved := []string{"2026-01-23", "2026-07-18", "2026-10-20", "2027-01-23", "2027-10-20"}
	general := []string{"2026-01-22", "2026-07-14", "2026-10-19", "2027-01-22", "2027-07-14", "2027-10-19"}
	for id, want := range map[string][]string{"us": moved, "us-ascension-thursday": moved, "nz": general} {
		var got []string
		for _, year := range []int{2026, 2027} {
			var calendar calendarFile
			if err := ReadJSON(fmt.Sprintf("liturgy-%d.json.gz", year), &calendar); err != nil {
				t.Fatal(err)
			}
			for _, profile := range calendar.Profiles {
				if profile.ID != id {
					continue
				}
				for _, day := range profile.Days {
					if slices.ContainsFunc(day.Events, func(item calendarEvent) bool { return slices.Contains(saints, item.Key) }) {
						got = append(got, day.Date)
						if day.Events[0].Rank != 0 {
							t.Errorf("%s %s: the weekday should stand first, got %s", id, day.Date, day.Events[0].Key)
						}
					}
				}
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: expected %v, got %v", id, want, got)
		}
	}
}

func TestReadingSetsOfCalungsod(t *testing.T) {
	expected := map[string]string{
		"schema_one":   "Sirach 51:1-8 | Psalm 34:2-3, 4-5, 6-7, 8-9 | <nil> | Luke 9:23-26 | Archdiocese of Manila",
		"schema_two":   "Sirach 51:1-8 | Psalm 124:2-3, 4-5, 7b-8 | 2 Corinthians 6:4-10 | John 12:24-26 | Diocese of Cubao",
		"schema_three": "Wisdom 3:1-9 | Psalm 34:2-3, 4-5, 6-7, 8-9 | <nil> | Matthew 10:28-33 | ",
	}
	found := 0
	eachEvent(t, func(where string, item calendarEvent, _ []calendarEvent) {
		if len(item.Sources) > 0 && len(item.Sources) != len(item.Readings) {
			t.Errorf("%s: %s has %d sets and %d sources", where, item.Key, len(item.Readings), len(item.Sources))
		}
		if item.Key != "StPedroCalungsod" {
			return
		}
		found++
		for label, want := range expected {
			set, _ := item.Readings[label].(map[string]any)
			source := item.Sources[label]
			got := fmt.Sprintf("%v | %v | %v | %v | %s", set["first_reading"], set["responsorial_psalm"], set["second_reading"], set["gospel"], source.Name)
			if got != want || !strings.HasPrefix(source.URL, "https://") || source.Publisher == "" {
				t.Errorf("%s %s: expected %s, got %s from %q", where, label, want, got, source.URL)
			}
		}
	})
	if found != 2 {
		t.Errorf("found him %d times", found)
	}
}

// eachEvent goes through every event of both years with the profile and date it stands on.
func eachEvent(t *testing.T, check func(where string, item calendarEvent, day []calendarEvent)) {
	t.Helper()
	years, err := Years()
	if err != nil {
		t.Fatal(err)
	}
	for _, year := range years {
		var calendar calendarFile
		if err := ReadJSON(fmt.Sprintf("liturgy-%d.json.gz", year), &calendar); err != nil {
			t.Fatal(err)
		}
		for _, profile := range calendar.Profiles {
			for _, day := range profile.Days {
				for _, item := range day.Events {
					check(profile.ID+" "+day.Date, item, day.Events)
				}
			}
		}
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
