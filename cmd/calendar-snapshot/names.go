package main

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

//go:embed names.json
var namesJSON []byte

type languageNames struct {
	// API lists locales the calendar API can name itself, as "fr" or "CA:fr_CA".
	API []string `json:"api"`
	// Weekdays, Monday to Saturday, and Patterns name the weekdays of each season.
	Weekdays []string          `json:"weekdays"`
	Patterns map[string]string `json:"patterns"`
	// Ordinals count weeks and days from the first, for languages that do not write "2nd" with a number alone.
	Ordinals []string `json:"ordinals"`
	// Rules correct recurring wording in the API and the corpus. Names replace single entries.
	Rules [][2]string       `json:"rules"`
	Names map[string]string `json:"names"`
	// Corrections replace English names that are out of date in the source, in every calendar.
	Corrections map[string]string `json:"corrections"`
}

type nameBuilder struct {
	corpus    corpusReader
	client    *calendarClient
	languages map[string]languageNames
	// english holds names from the English calendars, and corpusEnglish the rest.
	english       map[string]string
	corpusEnglish map[string]string
}

func newNameBuilder(corpus corpusReader, client *calendarClient) (*nameBuilder, error) {
	names := &nameBuilder{corpus: corpus, client: client, english: make(map[string]string)}
	if err := json.Unmarshal(namesJSON, &names.languages); err != nil {
		return nil, fmt.Errorf("names.json: %w", err)
	}
	known, err := names.sourceNames("en", languageNames{})
	if err != nil {
		return nil, err
	}
	names.corpusEnglish = known
	return names, nil
}

func (names *nameBuilder) addEnglish(calendar *apiCalendar) {
	for _, item := range calendar.Events {
		if names.english[item.Key] == "" {
			names.english[item.Key] = sourceMark.ReplaceAllString(item.Name, "")
		}
	}
}

func (names *nameBuilder) corrections() map[string]string {
	return names.languages["en"].Corrections
}

// englishName names an event of a calendar that the API only publishes in another language.
func (names *nameBuilder) englishName(key string) string {
	return cmp.Or(names.corrections()[key], names.languages["en"].Names[key], names.english[key], names.corpusEnglish[key])
}

// localize names every bundled event it can. Readers see the English name for the rest.
func (names *nameBuilder) localize(calendars snapshot) (map[string]map[string]string, error) {
	var keys []string
	for _, calendar := range calendars.Profiles {
		for _, day := range calendar.Days {
			for _, item := range day.Events {
				keys = append(keys, item.Key)
			}
		}
	}
	slices.Sort(keys)
	keys = slices.Compact(keys)

	result := make(map[string]map[string]string)
	for language, config := range names.languages {
		if language == "en" {
			continue
		}
		known, err := names.sourceNames(language, config)
		if err != nil {
			return nil, err
		}
		translated := make(map[string]string)
		var missing []string
		for _, key := range keys {
			name := config.Names[key]
			if name == "" {
				name = config.weekday(key)
			}
			if name == "" {
				name = known[key]
			}
			if name == "" {
				missing = append(missing, key)
				continue
			}
			// The API writes a straight apostrophe, as in "l'Avent".
			translated[key] = strings.ReplaceAll(name, "'", "’")
		}
		result[language] = translated
		log.Printf("%s: %d names, %d in English: %s", language, len(translated), len(missing), strings.Join(missing, " "))
	}
	return result, nil
}

func (names *nameBuilder) sourceNames(language string, config languageNames) (map[string]string, error) {
	rules := make([]*regexp.Regexp, len(config.Rules))
	for i, rule := range config.Rules {
		pattern, err := regexp.Compile(rule[0])
		if err != nil {
			return nil, fmt.Errorf("names.json: %w", err)
		}
		rules[i] = pattern
	}
	correct := func(name string) string {
		for i, rule := range rules {
			name = rule.ReplaceAllString(name, config.Rules[i][1])
		}
		return name
	}
	known := make(map[string]string)
	for _, source := range config.API {
		address := generalURL(names.client.base, source, "SUNDAY_JAN2_JAN8", "SUNDAY", "SUNDAY", names.client.year)
		if nation, locale, ok := strings.Cut(source, ":"); ok {
			address = nationURL(names.client.base, nation, locale, names.client.year)
		}
		calendar, err := names.client.load(address)
		if err != nil {
			return nil, err
		}
		for _, item := range calendar.Events {
			if known[item.Key] == "" {
				known[item.Key] = correct(item.Name)
			}
		}
	}
	for _, pattern := range []string{"missals/*/i18n/" + language + ".json", "decrees/i18n/" + language + ".json"} {
		paths, err := filepath.Glob(filepath.Join(names.corpus.root, filepath.FromSlash(pattern)))
		if err != nil {
			return nil, err
		}
		if len(paths) == 0 && len(config.API) > 0 {
			return nil, fmt.Errorf("the corpus has no %s", pattern)
		}
		for _, path := range paths {
			relative, err := filepath.Rel(names.corpus.root, path)
			if err != nil {
				return nil, err
			}
			var entries map[string]string
			if err := names.corpus.read(relative, &entries); err != nil {
				return nil, err
			}
			for key, name := range entries {
				if known[key] != "" || name == "" {
					continue
				}
				known[key] = correct(name)
			}
		}
	}
	return known, nil
}

var (
	englishWeekdays = []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	weekOf          = regexp.MustCompile(`^(Ord|Advent|Lent|Easter)Weekday(\d+)([A-Z][a-z]+)$`)
	shortDay        = regexp.MustCompile(`^(Mon|Tue|Wed|Thu|Fri|Sat)(OctaveEaster|HolyWeek)$`)
	afterAsh        = regexp.MustCompile(`^([A-Z][a-z]+)AfterAshWednesday$`)
	christmasDay    = regexp.MustCompile(`^(?:DayAfterEpiphany|ChristmasWeekday)([A-Z][a-z]+day)$`)
	january         = regexp.MustCompile(`^(?:DayAfterEpiphany|ChristmasWeekday)Jan(\d+)$`)
	sunday          = regexp.MustCompile(`^(OrdSunday|Advent|Lent|Easter)(\d+)$`)
	december        = regexp.MustCompile(`^(Advent|Christmas)WeekdayDec(\d+)$`)
)

// weekday composes names the corpus leaves to its own code.
func (config languageNames) weekday(key string) string {
	if len(config.Patterns) == 0 {
		return ""
	}
	fill := func(pattern, day, number string) string {
		if config.Patterns[pattern] == "" {
			return ""
		}
		index := slices.IndexFunc(englishWeekdays, func(name string) bool { return day != "" && strings.HasPrefix(name, day) })
		if day != "" {
			if index < 0 {
				return ""
			}
			day = config.Weekdays[index]
		}
		return strings.NewReplacer("{day}", day, "{n}", number, "{nth}", config.ordinal(number), "{roman}", roman(number)).Replace(config.Patterns[pattern])
	}
	if match := sunday.FindStringSubmatch(key); match != nil {
		return fill(strings.TrimSuffix(match[1], "Sunday")+"Sunday", "", match[2])
	}
	if match := weekOf.FindStringSubmatch(key); match != nil {
		return fill(match[1], match[3], match[2])
	}
	if match := shortDay.FindStringSubmatch(key); match != nil {
		return fill(map[string]string{"OctaveEaster": "EasterOctave", "HolyWeek": "HolyWeek"}[match[2]], match[1], "")
	}
	if match := afterAsh.FindStringSubmatch(key); match != nil {
		return fill("AfterAsh", match[1], "")
	}
	if match := christmasDay.FindStringSubmatch(key); match != nil {
		return fill("Christmas", match[1], "")
	}
	if match := january.FindStringSubmatch(key); match != nil {
		return fill("Jan", "", match[1])
	}
	if match := december.FindStringSubmatch(key); match != nil {
		if match[1] == "Advent" {
			return fill("Dec", "", match[2])
		}
		var number int
		fmt.Sscan(match[2], &number)
		return fill("ChristmasOctave", "", fmt.Sprint(number-24))
	}
	if strings.HasPrefix(key, "SatMemBVM") {
		return config.Patterns["SaturdayMary"]
	}
	return ""
}

// ordinal writes a number the way the language counts, as in "Ika-4 na Linggo".
func (config languageNames) ordinal(number string) string {
	if value, err := strconv.Atoi(number); err == nil && value >= 1 && value <= len(config.Ordinals) {
		return config.Ordinals[value-1]
	}
	return number
}

// roman writes week numbers the way some languages print them, as in "Pekan Biasa XXXIV".
func roman(number string) string {
	var value int
	if _, err := fmt.Sscan(number, &value); err != nil || value < 1 {
		return number
	}
	var out strings.Builder
	for _, step := range []struct {
		value  int
		symbol string
	}{{40, "XL"}, {10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"}} {
		for ; value >= step.value; value -= step.value {
			out.WriteString(step.symbol)
		}
	}
	return out.String()
}
