// calendar-snapshot builds the bundled liturgical calendar and event names.
//
// It combines the dated events of the Liturgical Calendar API with the citation
// corpus from a checkout of the same project. See data/SOURCES.md.
package main

import (
	"cmp"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// corpusRevision is the upstream commit that the corpus checkout must be at.
const corpusRevision = "b231590995b44772bb8f34dc196902e12f1cca14"

//go:embed profiles.json
var profilesJSON []byte

type profileConfig struct {
	ID                       string   `json:"id"`
	Country                  string   `json:"country"`
	Default                  bool     `json:"default"`
	Scope                    string   `json:"scope"`
	Epiphany                 string   `json:"epiphany"`
	Ascension                string   `json:"ascension"`
	CorpusChristi            string   `json:"corpus_christi"`
	Nation                   string   `json:"nation"`
	Locale                   string   `json:"locale"`
	ThursdayAscensionDiocese string   `json:"thursday_ascension_diocese"`
	Lectionaries             []string `json:"lectionaries"`
	// Local gives the dates on which the country keeps a celebration of local.json, or one
	// that its bishops' conference has moved from its own weekday to a Sunday.
	Local map[string]string `json:"local"`
	// Proper names the calendars of proper.json that the country follows besides the general one.
	Proper []string `json:"proper"`
	// ReviewURL is an address with an optional {year}, or an object of addresses by year.
	ReviewURL json.RawMessage `json:"review_url"`
}

type snapshot struct {
	Year             int       `json:"year"`
	APIVersion       string    `json:"api_version"`
	CitationRevision string    `json:"citation_revision"`
	Profiles         []profile `json:"profiles"`
}

type profile struct {
	ID                 string `json:"id"`
	Country            string `json:"country"`
	Tradition          string `json:"tradition"`
	Default            bool   `json:"default"`
	Scope              string `json:"scope"`
	SourceURL          string `json:"source_url"`
	AlternateSourceURL string `json:"alternate_source_url,omitempty"`
	ReviewURL          string `json:"review_url"`
	Days               []day  `json:"days"`
}

type day struct {
	Date         string  `json:"date"`
	Season       string  `json:"season"`
	SundayCycle  string  `json:"sunday_cycle"`
	WeekdayCycle string  `json:"weekday_cycle"`
	Events       []event `json:"events"`
}

type event struct {
	Key      string   `json:"key"`
	Name     string   `json:"name"`
	Rank     int      `json:"rank"`
	Readings readings `json:"readings,omitempty"`
	// ReadingSources belongs to readings that are several complete sets, by the label of the set.
	ReadingSources map[string]readingSource `json:"reading_sources,omitempty"`
	// WeekdayReadings lists the readings of a memorial that come from the weekday beside it.
	WeekdayReadings []string `json:"weekday_readings,omitempty"`
	// SuggestedReadings are those the Lectionary suggests for the saint. They can replace the ones of the weekday.
	SuggestedReadings readings `json:"suggested_readings,omitempty"`
}

type apiEvent struct {
	Key      string          `json:"event_key"`
	Name     string          `json:"name"`
	Grade    int             `json:"grade"`
	Date     string          `json:"date"`
	Season   string          `json:"liturgical_season"`
	Vigil    bool            `json:"is_vigil_mass"`
	Readings json.RawMessage `json:"readings"`
	// replaces is the key of the day's first event when a local celebration takes its place.
	replaces string
	// regional holds the readings of a regional lectionary when they differ from the general ones.
	regional readings
	sources  map[string]readingSource
	// weekday marks a weekday that the builder added and named in English.
	weekday bool
}

type apiCalendar struct {
	Events   []apiEvent `json:"litcal"`
	Metadata struct {
		Version string `json:"version"`
	} `json:"metadata"`
}

func main() {
	log.SetFlags(0)
	year := flag.Int("year", 0, "civil year")
	corpus := flag.String("corpus", "", "checkout of LiturgicalCalendarAPI at "+corpusRevision)
	api := flag.String("api", "https://litcal.johnromanodorazio.com/api/v5", "Liturgical Calendar API base URL")
	out := flag.String("out", "data", "output directory")
	flag.Parse()
	if *year == 0 || *corpus == "" {
		log.Fatal("give -year and -corpus, a checkout of the citation corpus")
	}
	if err := build(*year, *corpus, strings.TrimRight(*api, "/"), *out); err != nil {
		log.Fatal(err)
	}
}

func build(year int, corpusDir, api, out string) error {
	var configs []profileConfig
	if err := json.Unmarshal(profilesJSON, &configs); err != nil {
		return fmt.Errorf("profiles.json: %w", err)
	}
	if err := checkReviewURLs(configs, year); err != nil {
		return err
	}
	if err := checkCorpus(corpusDir); err != nil {
		return err
	}
	client := &calendarClient{base: api, year: year, loaded: make(map[string]*apiCalendar)}
	corpus := corpusReader{root: filepath.Join(corpusDir, "jsondata/sourcedata/rite/roman")}

	var err error
	result := snapshot{Year: year, CitationRevision: corpusRevision}
	raw := make([]*apiCalendar, len(configs))
	for i, config := range configs {
		if raw[i], err = client.load(config.sourceURL(api, year)); err != nil {
			return err
		}
		if version := raw[i].Metadata.Version; result.APIVersion == "" {
			result.APIVersion = version
		} else if version != result.APIVersion {
			return fmt.Errorf("API version changed from %s to %s during the build", result.APIVersion, version)
		}
	}
	names, err := newNameBuilder(corpus, client)
	if err != nil {
		return err
	}
	for i, config := range configs {
		if config.english() {
			names.addEnglish(raw[i])
		}
	}
	for i, config := range configs {
		built, err := buildProfile(config, raw[i], year, client, corpus, names)
		if err != nil {
			return fmt.Errorf("calendar %s: %w", config.ID, err)
		}
		result.Profiles = append(result.Profiles, built)
	}
	localized, err := names.localize(result)
	if err != nil {
		return err
	}
	return writeTogether(map[string]any{
		filepath.Join(out, fmt.Sprintf("liturgy-%d.json.gz", year)):     result,
		filepath.Join(out, fmt.Sprintf("event-names-%d.json.gz", year)): localized,
	})
}

// checkReviewURLs lists every calendar without a review link for the year, before anything is downloaded.
func checkReviewURLs(configs []profileConfig, year int) error {
	var missing []error
	for _, config := range configs {
		if _, err := config.reviewURL(year); err != nil {
			missing = append(missing, fmt.Errorf("calendar %s: %w", config.ID, err))
		}
	}
	return errors.Join(missing...)
}

// checkCorpus makes sure that the citations come from the revision the snapshot names.
func checkCorpus(dir string) error {
	git := func(arguments ...string) (string, error) {
		output, err := exec.Command("git", append([]string{"-C", dir}, arguments...)...).Output()
		return strings.TrimSpace(string(output)), err
	}
	revision, err := git("rev-parse", "HEAD")
	if err != nil {
		return fmt.Errorf("%s isn't a Git checkout of the citation corpus: %w", dir, err)
	}
	if revision != corpusRevision {
		return fmt.Errorf("the corpus in %s is at %s, expected %s", dir, revision, corpusRevision)
	}
	changes, err := git("status", "--porcelain", "--", "jsondata")
	if err != nil {
		return err
	}
	if changes != "" {
		return fmt.Errorf("the corpus in %s has local changes:\n%s", dir, changes)
	}
	return nil
}

// writeTogether writes every file under a temporary name first and renames them only when
// all are complete, so the calendar and its event names always come from one build.
func writeTogether(files map[string]any) error {
	staged := make(map[string]string, len(files))
	defer func() {
		for _, temporary := range staged {
			os.Remove(temporary)
		}
	}()
	for path, value := range files {
		temporary := path + ".new"
		staged[path] = temporary
		if err := writeGzip(temporary, value); err != nil {
			return err
		}
	}
	for path, temporary := range staged {
		if err := os.Rename(temporary, path); err != nil {
			return err
		}
	}
	return nil
}

func (config profileConfig) english() bool {
	return config.Nation == "" || strings.HasPrefix(config.Locale, "en")
}

func (config profileConfig) sourceURL(api string, year int) string {
	if config.Nation != "" {
		return nationURL(api, config.Nation, config.Locale, year)
	}
	return generalURL(api, "en", config.Epiphany, config.Ascension, config.CorpusChristi, year)
}

func nationURL(api, nation, locale string, year int) string {
	return fmt.Sprintf("%s/calendar/nation/%s/%d?year_type=CIVIL&locale=%s", api, nation, year, url.QueryEscape(locale))
}

func generalURL(api, locale, epiphany, ascension, corpusChristi string, year int) string {
	return fmt.Sprintf("%s/calendar/%d?year_type=CIVIL&locale=%s&epiphany=%s&ascension=%s&corpus_christi=%s",
		api, year, locale, epiphany, ascension, corpusChristi)
}

func (config profileConfig) reviewURL(year int) (string, error) {
	var address string
	if json.Unmarshal(config.ReviewURL, &address) == nil {
		return strings.ReplaceAll(address, "{year}", fmt.Sprint(year)), nil
	}
	var addresses map[string]string
	if err := json.Unmarshal(config.ReviewURL, &addresses); err != nil {
		return "", err
	}
	if address = addresses[fmt.Sprint(year)]; address == "" {
		return "", fmt.Errorf("add a review_url for %d to profiles.json", year)
	}
	return address, nil
}

func buildProfile(config profileConfig, source *apiCalendar, year int, client *calendarClient, corpus corpusReader, names *nameBuilder) (profile, error) {
	reviewURL, err := config.reviewURL(year)
	if err != nil {
		return profile{}, err
	}
	result := profile{ID: config.ID, Country: config.Country, Tradition: "roman-catholic", Default: config.Default,
		Scope: config.Scope, SourceURL: config.sourceURL(client.base, year), ReviewURL: reviewURL}
	byDate := groupByDate(source.Events)

	if config.ThursdayAscensionDiocese != "" {
		result.AlternateSourceURL = fmt.Sprintf("%s/calendar/diocese/%s/%d?year_type=CIVIL&locale=%s",
			client.base, config.ThursdayAscensionDiocese, year, config.Locale)
		diocese, err := client.load(result.AlternateSourceURL)
		if err != nil {
			return result, err
		}
		easter, err := eventDate(source.Events, "Easter")
		if err != nil {
			return result, err
		}
		alternate := groupByDate(diocese.Events)
		for _, offset := range []int{39, 42} {
			date := easter.AddDate(0, 0, offset).Format(time.DateOnly)
			byDate[date] = alternate[date]
		}
	}

	celebrations, err := localCelebrations()
	if err != nil {
		return result, err
	}
	if err := observeLocally(byDate, config.Local, celebrations, year); err != nil {
		return result, err
	}
	calendars, err := properCalendars()
	if err != nil {
		return result, err
	}
	// The general calendar comes first, because it corrects the source for every country.
	for _, name := range append([]string{"general"}, config.Proper...) {
		if calendars[name] == nil {
			return result, fmt.Errorf("proper.json has no calendar %q", name)
		}
		if err := observeProper(byDate, calendars[name], year, names.englishName); err != nil {
			return result, err
		}
	}
	if err := addWeekdays(byDate); err != nil {
		return result, fmt.Errorf("%s: %w", config.ID, err)
	}

	advent, err := eventDate(source.Events, "Advent1")
	if err != nil {
		return result, err
	}
	for date := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC); date.Year() == year; date = date.AddDate(0, 0, 1) {
		liturgicalYear := year
		if !date.Before(advent) {
			liturgicalYear++
		}
		key := date.Format(time.DateOnly)
		events := byDate[key]
		if len(events) == 0 {
			return result, fmt.Errorf("no events on %s", key)
		}
		entry := day{Date: key, Season: events[0].Season,
			SundayCycle: string("CAB"[liturgicalYear%3]), WeekdayCycle: []string{"II", "I"}[liturgicalYear%2]}
		citations, err := corpus.lectionary(entry.SundayCycle, entry.WeekdayCycle, config)
		if err != nil {
			return result, err
		}
		for _, item := range events {
			assigned := citations[item.Key].withoutBlanks()
			if item.regional != nil {
				assigned = item.regional
			}
			if assigned == nil && config.english() {
				// The API returns a string here when it only names a common.
				var fallback readings
				if json.Unmarshal(item.Readings, &fallback) == nil {
					assigned = fallback.withoutBlanks()
				}
			}
			name := cmp.Or(names.corrections()[item.Key], sourceMark.ReplaceAllString(item.Name, ""))
			if local, ok := celebrations[item.Key]; ok {
				assigned = local.readingsFor(entry.SundayCycle)
				if local.KeepsSecondReading && date.Weekday() == time.Sunday {
					if assigned, err = assigned.withSecondReading(citations[item.replaces]); err != nil {
						return result, fmt.Errorf("%s on %s: %w", item.Key, key, err)
					}
				}
			} else if !config.english() && !item.weekday {
				if name = names.englishName(item.Key); name == "" {
					return result, fmt.Errorf("add an English name for %s (%s) to names.json", item.Key, item.Name)
				}
			}
			entry.Events = append(entry.Events, event{Key: eventKey(item.Key, key), Name: name, Rank: item.Grade, Readings: assigned,
				ReadingSources: item.sources})
		}
		if entry.Events, err = withCommemorations(withoutReplaced(entry.Events), key, entry.Season); err != nil {
			return result, fmt.Errorf("%s on %s: %w", config.ID, key, err)
		}
		if entry.Events, err = withWeekdayReadings(entry.Events); err != nil {
			return result, fmt.Errorf("%s on %s: %w", config.ID, key, err)
		}
		result.Days = append(result.Days, entry)
	}
	return result, nil
}

// sourceMark is the country that the source writes in front of some names, as in "[ US ] Saint John Neumann".
var sourceMark = regexp.MustCompile(`^\[ [A-Z]+ \] `)

// eventKey tells two saints apart that share a key in the source: Isidore of Seville, and Isidore the
// Farmer, whom the United States keep on 15 May.
func eventKey(key, date string) string {
	if key == "StIsidore" && strings.HasSuffix(date, "-05-15") {
		return "StIsidoreFarmer"
	}
	return key
}

func groupByDate(events []apiEvent) map[string][]apiEvent {
	days := make(map[string][]apiEvent)
	for _, item := range events {
		if !item.Vigil && len(item.Date) >= len(time.DateOnly) {
			date := item.Date[:len(time.DateOnly)]
			days[date] = append(days[date], item)
		}
	}
	return days
}

func eventDate(events []apiEvent, key string) (time.Time, error) {
	for _, item := range events {
		if item.Key == key && !item.Vigil {
			return time.Parse(time.DateOnly, item.Date[:len(time.DateOnly)])
		}
	}
	return time.Time{}, fmt.Errorf("the source calendar has no %s", key)
}

// calendarClient keeps each response so profiles with the same settings share one request.
type calendarClient struct {
	base   string
	year   int
	loaded map[string]*apiCalendar
}

func (client *calendarClient) load(address string) (*apiCalendar, error) {
	if calendar := client.loaded[address]; calendar != nil {
		return calendar, nil
	}
	request, err := http.NewRequest(http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/json")
	response, err := (&http.Client{Timeout: 2 * time.Minute}).Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s returned HTTP %d", address, response.StatusCode)
	}
	var calendar apiCalendar
	if err := json.NewDecoder(io.LimitReader(response.Body, 16<<20)).Decode(&calendar); err != nil {
		return nil, fmt.Errorf("%s: %w", address, err)
	}
	if len(calendar.Events) == 0 {
		return nil, fmt.Errorf("%s returned an empty calendar", address)
	}
	client.loaded[address] = &calendar
	return &calendar, nil
}

func writeGzip(path string, value any) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	// The zero header time keeps identical input producing identical files.
	compressed, err := gzip.NewWriterLevel(file, gzip.BestCompression)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(compressed)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return err
	}
	if err := compressed.Close(); err != nil {
		return err
	}
	return file.Close()
}
