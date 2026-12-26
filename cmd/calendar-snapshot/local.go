package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"time"
)

//go:embed local.json
var localJSON []byte

// localCelebration is a celebration of one country that the source calendar doesn't know.
// Its readings are given by Sunday cycle, or under "" when they are the same every year.
type localCelebration struct {
	Name     string              `json:"name"`
	Rank     int                 `json:"rank"`
	Readings map[string]readings `json:"readings"`
	// KeepsSecondReading is for a celebration that takes the second reading from the Sunday it replaces.
	KeepsSecondReading bool `json:"keeps_second_reading"`
}

func (celebration localCelebration) readingsFor(cycle string) readings {
	if assigned := celebration.Readings[cycle]; assigned != nil {
		return assigned
	}
	return celebration.Readings[""]
}

// withSecondReading returns the readings with the second one of a Sunday.
func (assigned readings) withSecondReading(sunday readings) (readings, error) {
	const label = "second_reading"
	at := slices.IndexFunc(sunday, func(item reading) bool { return item.label == label })
	if at < 0 {
		return nil, fmt.Errorf("the Sunday has no second reading")
	}
	changed := slices.Clone(assigned)
	for i, item := range changed {
		if item.label == label {
			changed[i] = sunday[at]
			return changed, nil
		}
	}
	return nil, fmt.Errorf("the celebration has no second reading")
}

func localCelebrations() (map[string]localCelebration, error) {
	var celebrations map[string]localCelebration
	if err := json.Unmarshal(localJSON, &celebrations); err != nil {
		return nil, fmt.Errorf("local.json: %w", err)
	}
	return celebrations, nil
}

var ordinarySunday = regexp.MustCompile(`^OrdSunday(\d+)$`)

// observeLocally puts the celebrations of the country on their dates. They replace what the
// source has on that day. A solemnity that the source keeps on its own weekday moves, and
// that weekday becomes an ordinary one again.
func observeLocally(byDate map[string][]apiEvent, observed map[string]string, celebrations map[string]localCelebration, year int) error {
	moved := make(map[string][]apiEvent)
	for date, key := range observed {
		day, err := time.Parse(time.DateOnly, date)
		if err != nil {
			return err
		}
		if day.Year() != year {
			continue
		}
		if len(byDate[date]) == 0 {
			return fmt.Errorf("no events on %s", date)
		}
		if local, ok := celebrations[key]; ok {
			moved[date] = []apiEvent{{Key: key, Name: local.Name, Grade: local.Rank, Date: date, Season: byDate[date][0].Season, replaces: byDate[date][0].Key}}
			continue
		}
		original := ""
		for other, events := range byDate {
			if slices.ContainsFunc(events, func(item apiEvent) bool { return item.Key == key }) {
				original = other
			}
		}
		if original == "" || original == date {
			return fmt.Errorf("%s can't move to %s from %q", key, date, original)
		}
		index := slices.IndexFunc(byDate[original], func(item apiEvent) bool { return item.Key == key })
		moved[date] = []apiEvent{byDate[original][index]}
		rest := slices.Delete(slices.Clone(byDate[original]), index, index+1)
		if len(rest) == 0 {
			weekday, err := ordinaryWeekday(byDate, original)
			if err != nil {
				return err
			}
			rest = []apiEvent{weekday}
		}
		moved[original] = rest
	}
	for date, events := range moved {
		byDate[date] = events
	}
	return nil
}

// ordinaryWeekday names a weekday in Ordinary Time after the Sunday before it.
func ordinaryWeekday(byDate map[string][]apiEvent, date string) (apiEvent, error) {
	day, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return apiEvent{}, err
	}
	sunday := day.AddDate(0, 0, -int(day.Weekday())).Format(time.DateOnly)
	for _, item := range byDate[sunday] {
		if match := ordinarySunday.FindStringSubmatch(item.Key); match != nil && day.Weekday() != time.Sunday {
			return apiEvent{Key: "OrdWeekday" + match[1] + day.Weekday().String(), Date: date, Season: item.Season,
				Name: fmt.Sprintf("%s of the %s Week of Ordinary Time", day.Weekday(), englishOrdinal(match[1]))}, nil
		}
	}
	return apiEvent{}, fmt.Errorf("%s isn't a weekday after a Sunday in Ordinary Time", date)
}

func englishOrdinal(number string) string {
	suffix := "th"
	if len(number) == 1 || number[0] != '1' {
		switch number[len(number)-1] {
		case '1':
			suffix = "st"
		case '2':
			suffix = "nd"
		case '3':
			suffix = "rd"
		}
	}
	return number + suffix
}
