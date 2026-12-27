package main

import (
	"fmt"
	"regexp"
	"slices"
	"time"
)

// ownReadings names the memorials with readings of their own that must be used, and which ones those are.
// Every other memorial takes the readings of the weekday, although the Lectionary also suggests some for the
// saint (Introduction to the Lectionary for Mass, no. 83, and General Instruction, no. 357).
var ownReadings = map[string][]string{
	"StsTimothyTitus":      {"first_reading", "responsorial_psalm"},
	"StBarnabasAp":         {"first_reading", "responsorial_psalm"},
	"StMartha":             {"gospel_acclamation", "gospel"},
	"BeheadingJohnBaptist": {"gospel_acclamation", "gospel"},
	"OurLadyOfSorrows":     {"gospel_acclamation", "gospel"},
	"GuardianAngels":       {"gospel_acclamation", "gospel"},
	"MaryMotherChurch":     massReadings,
}

// observances have the rank of a memorial in the source, but they are days of a country and no saint's day.
// Their Mass can take the readings of the weekday or others.
var observances = []string{"IndependenceDay", "LabourDay", "PrayerUnborn", "ThanksgivingDay"}

// addWeekdays puts the weekday beside the memorials that take readings from it, because the source leaves it
// out on the day of an obligatory memorial, and on a day when two of them become optional.
func addWeekdays(byDate map[string][]apiEvent) error {
	for date, events := range byDate {
		highest := slices.MaxFunc(events, func(a, b apiEvent) int { return a.Grade - b.Grade })
		if highest.Grade > memorial || len(ownReadings[highest.Key]) == len(massReadings) ||
			slices.ContainsFunc(events, func(item apiEvent) bool { return item.Grade == 0 }) {
			continue
		}
		weekday, err := christmasWeekday(date, highest.Season)
		if weekday.Key == "" && err == nil {
			weekday, err = seasonWeekday(byDate, date, highest.Season)
		}
		if err != nil {
			return fmt.Errorf("the weekday of %s: %w", highest.Key, err)
		}
		byDate[date] = slices.Insert(slices.Clone(events), 0, weekday)
	}
	return nil
}

var beforeEpiphany = regexp.MustCompile(`^\d{4}-01-0([2-5])$`)

// christmasWeekday names a weekday from 2 to 5 January. No general memorial falls on a later one.
func christmasWeekday(date, season string) (apiEvent, error) {
	match := beforeEpiphany.FindStringSubmatch(date)
	if match == nil {
		return apiEvent{}, nil
	}
	day, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return apiEvent{}, err
	}
	return apiEvent{Key: "ChristmasWeekdayJan" + match[1], Date: date, Season: season, weekday: true,
		Name: day.Weekday().String() + " - Christmas Weekday"}, nil
}

// keepsItsMass says whether the Mass of the day stays when a memorial falls on it: on the weekdays of Lent and from
// 17 to 31 December, that is on the last days of Advent and in the Octave of Christmas.
func keepsItsMass(date, season string) bool {
	return season == "LENT" || date[len("2026-"):] >= "12-17"
}

// withCommemorations makes the memorials on such a day commemorations, which have the lowest rank above the weekday.
// Only the collect can be taken from them (General Instruction of the Roman Missal, no. 355a), so they have no readings.
func withCommemorations(events []event, date, season string) ([]event, error) {
	if !keepsItsMass(date, season) {
		return events, nil
	}
	changed := slices.Clone(events)
	for i, item := range events {
		if item.Rank == 0 || item.Rank > memorial {
			continue
		}
		if !slices.ContainsFunc(events, func(other event) bool { return other.Rank == 0 && len(other.Readings) > 0 }) {
			return nil, fmt.Errorf("%s has no weekday beside it", item.Key)
		}
		changed[i].Rank, changed[i].Readings, changed[i].ReadingSources = commemoration, nil, nil
	}
	return changed, nil
}

// massReadings are the parts of a weekday Mass, in their order.
var massReadings = []string{"first_reading", "responsorial_psalm", "gospel_acclamation", "gospel"}

// withWeekdayReadings gives an obligatory memorial the readings of its day: those of the weekday, and its own
// where it has any. The ones that are only suggested for the saint stay beside them.
func withWeekdayReadings(events []event) ([]event, error) {
	at := slices.IndexFunc(events, func(item event) bool { return item.Rank == 0 })
	changed := slices.Clone(events)
	for i, item := range events {
		own := ownReadings[item.Key]
		if item.Rank != memorial || len(own) == len(massReadings) || slices.Contains(observances, item.Key) {
			continue
		}
		if at < 0 {
			return nil, fmt.Errorf("%s has no weekday beside it", item.Key)
		}
		var used readings
		var fromWeekday []string
		for _, label := range massReadings {
			from := events[at]
			if slices.Contains(own, label) {
				from = item
			}
			part := slices.IndexFunc(from.Readings, func(part reading) bool { return part.label == label && part.group == nil })
			if part < 0 && label != "gospel_acclamation" {
				return nil, fmt.Errorf("%s has no %s for %s", from.Key, label, item.Key)
			}
			if part < 0 {
				continue
			}
			used = append(used, from.Readings[part])
			if from.Key != item.Key {
				fromWeekday = append(fromWeekday, label)
			}
		}
		changed[i].Readings, changed[i].WeekdayReadings, changed[i].SuggestedReadings = used, fromWeekday, item.Readings
	}
	return changed, nil
}
