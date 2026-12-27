package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

//go:embed proper.json
var properJSON []byte

const (
	commemoration    = 1
	optionalMemorial = 2
	memorial         = 3
	feast            = 4
	solemnity        = 6
)

// properDay is a celebration that a region keeps on a day or with a rank of its own, such as
// Saint Matthias on 24 February in the German-speaking countries. The day is a month and a day.
type properDay struct {
	Key  string `json:"key"`
	Day  string `json:"day"`
	Rank int    `json:"rank"`
	// Readings are given only when the regional lectionary has others than the general one.
	Readings readings `json:"readings"`
	// Sources names where each set comes from when the readings are several complete sets.
	Sources map[string]readingSource `json:"sources"`
}

// readingSource says who uses a set of readings, if that is known, and where it is published.
type readingSource struct {
	Name      string `json:"name,omitempty"`
	Publisher string `json:"publisher"`
	URL       string `json:"url"`
}

func properCalendars() (map[string][]properDay, error) {
	var calendars map[string][]properDay
	if err := json.Unmarshal(properJSON, &calendars); err != nil {
		return nil, fmt.Errorf("proper.json: %w", err)
	}
	return calendars, nil
}

// observeProper puts the celebrations of a regional calendar on their days. Each one leaves the day
// it has in the source, which becomes a weekday again when nothing else is left. A Sunday or a
// higher celebration takes precedence, and then the celebration is left out in that year. A solemnity moves to
// another day instead, and that day has to be chosen first.
func observeProper(byDate map[string][]apiEvent, days []properDay, year int, name func(key string) string) error {
	for _, proper := range days {
		for date, events := range byDate {
			rest := slices.DeleteFunc(slices.Clone(events), func(item apiEvent) bool { return item.Key == proper.Key })
			if len(rest) == len(events) {
				continue
			}
			if len(rest) == 0 && date == fmt.Sprintf("%d-%s", year, proper.Day) && proper.Rank >= memorial {
				// The celebration only changes its rank and takes this place again below.
				rest = []apiEvent{{Season: events[0].Season}}
			}
			if len(rest) == 0 {
				weekday, err := seasonWeekday(byDate, date, events[0].Season)
				if err != nil {
					return err
				}
				rest = []apiEvent{weekday}
			}
			byDate[date] = rest
		}
	}
	for _, proper := range days {
		date := fmt.Sprintf("%d-%s", year, proper.Day)
		events := byDate[date]
		if len(events) == 0 {
			return fmt.Errorf("no events on %s", date)
		}
		highest := slices.MaxFunc(events, func(a, b apiEvent) int { return a.Grade - b.Grade }).Grade
		if highest == proper.Rank && proper.Rank >= memorial {
			return fmt.Errorf("%s and %s have the same rank on %s", proper.Key, events[0].Key, date)
		}
		if highest > proper.Rank && highest >= memorial {
			if proper.Rank >= solemnity {
				return fmt.Errorf("%s gives way to %s on %s and needs another day", proper.Key, events[0].Key, date)
			}
			continue
		}
		item := apiEvent{Key: proper.Key, Name: name(proper.Key), Grade: proper.Rank, Date: date, Season: events[0].Season,
			regional: proper.Readings, sources: proper.Sources}
		if item.Name == "" {
			return fmt.Errorf("%s has no English name", proper.Key)
		}
		if proper.Rank == optionalMemorial {
			byDate[date] = append(slices.Clone(events), item)
		} else {
			byDate[date] = []apiEvent{item}
		}
	}
	return nil
}

// withoutReplaced leaves out what the day's feast, Sunday, or solemnity replaces, since the source sometimes
// lists the weekday or a lower feast beside it. A celebration without readings here, such as Saint Willibrord
// in the Netherlands, leaves the others in place, so the day still has readings.
func withoutReplaced(events []event) []event {
	first := slices.MaxFunc(events, func(a, b event) int { return a.Rank - b.Rank })
	if first.Rank < feast || len(first.Readings) == 0 {
		return events
	}
	return slices.DeleteFunc(slices.Clone(events), func(item event) bool { return item.Rank < first.Rank })
}

var (
	seasonSunday    = regexp.MustCompile(`^(OrdSunday|Advent|Easter)(\d+)$`)
	numberedWeekday = regexp.MustCompile(`^(Ord|Advent|Easter)Weekday(\d+)[A-Z]`)
)

// seasonWeekday names a weekday after the Sunday before it, or after another weekday of the same week
// when a solemnity such as Corpus Christi has taken that Sunday.
func seasonWeekday(byDate map[string][]apiEvent, date, season string) (apiEvent, error) {
	day, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return apiEvent{}, err
	}
	if day.Weekday() == time.Sunday {
		return apiEvent{}, fmt.Errorf("%s is a Sunday", date)
	}
	sunday := day.AddDate(0, 0, -int(day.Weekday()))
	for offset := range 7 {
		for _, item := range byDate[sunday.AddDate(0, 0, offset).Format(time.DateOnly)] {
			match := numberedWeekday.FindStringSubmatch(item.Key)
			if offset == 0 {
				match = seasonSunday.FindStringSubmatch(item.Key)
			}
			if match == nil {
				continue
			}
			key := strings.TrimSuffix(match[1], "Sunday")
			name := key
			if key == "Ord" {
				name = "Ordinary Time"
			}
			return apiEvent{Key: key + "Weekday" + match[2] + day.Weekday().String(), Date: date, Season: season, weekday: true,
				Name: fmt.Sprintf("%s of the %s Week of %s", day.Weekday(), englishOrdinal(match[2]), name)}, nil
		}
	}
	return apiEvent{}, fmt.Errorf("%s isn't in a numbered week", date)
}
