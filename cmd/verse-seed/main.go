// verse-seed writes a transactional PostgreSQL import to standard output.
package main

import (
	"bufio"
	"compress/gzip"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/tageswort/verse/data"
)

const bibleEdition = "eng-web-c"

type snapshot struct {
	Year             int       `json:"year"`
	APIVersion       string    `json:"api_version"`
	CitationRevision string    `json:"citation_revision"`
	Profiles         []profile `json:"profiles"`
}

type profile struct {
	ID                 string `json:"id"`
	Scope              string `json:"scope"`
	SourceURL          string `json:"source_url"`
	AlternateSourceURL string `json:"alternate_source_url"`
	ReviewURL          string `json:"review_url"`
	Days               []day  `json:"days"`
}

type day struct {
	Date         string          `json:"date"`
	Season       string          `json:"season"`
	SundayCycle  string          `json:"sunday_cycle"`
	WeekdayCycle string          `json:"weekday_cycle"`
	Events       json.RawMessage `json:"events"`
}

func main() {
	log.SetFlags(0)
	if err := seed(os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func seed(out io.Writer) error {
	bible, err := bibleRows()
	if err != nil {
		return err
	}
	sources, days, err := calendarRows()
	if err != nil {
		return err
	}
	schema, err := data.Files.ReadFile("postgres/schema.sql")
	if err != nil {
		return err
	}

	buf := bufio.NewWriter(out)
	fmt.Fprintln(buf, "BEGIN;")
	buf.Write(schema)
	fmt.Fprint(buf, `
INSERT INTO verse.bible_editions (id, title, language, source_url, source_sha256)
VALUES ('eng-web-c', 'World English Bible (Catholic)', 'en',
        'https://ebible.org/Scriptures/eng-web-c_vpl.zip',
        '1f2da2988d08868f689bec6424a9435dcac726ed2a88e987cac2c07c759dde20')
ON CONFLICT (id) DO UPDATE
SET title = EXCLUDED.title, language = EXCLUDED.language,
    source_url = EXCLUDED.source_url, source_sha256 = EXCLUDED.source_sha256;

WITH new_profiles AS (
    INSERT INTO verse.calendar_profiles (id, tradition, country, is_default)
    VALUES ('nz', 'roman-catholic', 'NZ', true),
           ('de', 'roman-catholic', 'DE', true),
           ('us', 'roman-catholic', 'US', true),
           ('us-ascension-thursday', 'roman-catholic', 'US', false)
    ON CONFLICT (id) DO NOTHING
    RETURNING id
)
INSERT INTO verse.calendar_bible_editions (profile, edition_id)
SELECT id, 'eng-web-c' FROM new_profiles;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'verse.calendar_sources'::regclass
          AND conname = 'calendar_sources_profile_fkey'
    ) THEN
        ALTER TABLE verse.calendar_sources
            ADD CONSTRAINT calendar_sources_profile_fkey
            FOREIGN KEY (profile) REFERENCES verse.calendar_profiles (id);
    END IF;
END;
$$;

`)

	if err := copyRows(buf, "bible_verses", "edition_id, book, chapter, verse, text",
		"edition_id, book, chapter, verse", "text = EXCLUDED.text", bible); err != nil {
		return err
	}
	if err := copyRows(buf, "calendar_sources",
		"profile, civil_year, scope, source_url, alternate_source_url, review_url, api_version, citation_revision",
		"profile, civil_year",
		"scope = EXCLUDED.scope, source_url = EXCLUDED.source_url, alternate_source_url = EXCLUDED.alternate_source_url, review_url = EXCLUDED.review_url, api_version = EXCLUDED.api_version, citation_revision = EXCLUDED.citation_revision",
		sources); err != nil {
		return err
	}
	if err := copyRows(buf, "calendar_days", "profile, civil_date, season, sunday_cycle, weekday_cycle, events",
		"profile, civil_date",
		"season = EXCLUDED.season, sunday_cycle = EXCLUDED.sunday_cycle, weekday_cycle = EXCLUDED.weekday_cycle, events = EXCLUDED.events",
		days); err != nil {
		return err
	}
	fmt.Fprintln(buf, "COMMIT;")
	return buf.Flush()
}

func copyRows(out io.Writer, table, columns, key, updates string, rows [][]string) error {
	fmt.Fprintf(out, "CREATE TEMP TABLE seed_%s (LIKE verse.%s) ON COMMIT DROP;\n", table, table)
	fmt.Fprintf(out, "COPY seed_%s (%s) FROM STDIN WITH (FORMAT csv);\n", table, columns)
	writer := csv.NewWriter(out)
	if err := writer.WriteAll(rows); err != nil {
		return err
	}
	fmt.Fprintln(out, `\.`)
	_, err := fmt.Fprintf(out, "INSERT INTO verse.%s (%s) SELECT %s FROM seed_%s ON CONFLICT (%s) DO UPDATE SET %s;\n",
		table, columns, columns, table, key, updates)
	return err
}

func bibleRows() ([][]string, error) {
	contents, err := data.Files.Open("eng-web-c.vpl.txt.gz")
	if err != nil {
		return nil, err
	}
	defer contents.Close()
	source, err := gzip.NewReader(contents)
	if err != nil {
		return nil, err
	}
	defer source.Close()

	var rows [][]string
	books := make(map[string]bool)
	seen := make(map[string]bool)
	var blanks int
	scanner := bufio.NewScanner(source)
	for scanner.Scan() {
		book, line, ok := strings.Cut(scanner.Text(), " ")
		ref, text, _ := strings.Cut(line, " ")
		chapter, verse, hasRef := strings.Cut(ref, ":")
		chapterNumber, chapterErr := strconv.Atoi(chapter)
		verseNumber, verseErr := strconv.Atoi(verse)
		if !ok || !hasRef || len(book) != 3 ||
			chapterErr != nil || verseErr != nil || chapterNumber < 1 || verseNumber < 1 {
			return nil, fmt.Errorf("invalid Bible source at line %d", len(rows)+1)
		}
		if strings.TrimSpace(text) == "" {
			// An empty CSV field imports as NULL, keeping the edition's numbering.
			text = ""
			blanks++
		}
		key := book + " " + ref
		if seen[key] {
			return nil, fmt.Errorf("duplicate Bible reference %s", key)
		}
		seen[key] = true
		books[book] = true
		rows = append(rows, []string{bibleEdition, book, chapter, verse, text})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(books) != 73 || len(rows) != 35408 || blanks != 29 {
		return nil, fmt.Errorf("unexpected Bible coverage: %d books, %d references, %d empty verses", len(books), len(rows), blanks)
	}
	return rows, nil
}

func calendarRows() ([][]string, [][]string, error) {
	contents, err := data.Files.Open("liturgy-2027.json.gz")
	if err != nil {
		return nil, nil, err
	}
	defer contents.Close()
	source, err := gzip.NewReader(contents)
	if err != nil {
		return nil, nil, err
	}
	defer source.Close()
	var calendar snapshot
	decoder := json.NewDecoder(source)
	if err := decoder.Decode(&calendar); err != nil {
		return nil, nil, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, nil, fmt.Errorf("invalid data after calendar snapshot")
	}
	if calendar.Year != 2027 || len(calendar.Profiles) != 4 || calendar.APIVersion == "" || calendar.CitationRevision == "" {
		return nil, nil, fmt.Errorf("expected a versioned 2027 snapshot with four calendar profiles")
	}

	var sources, days [][]string
	profiles := make(map[string]bool)
	start := time.Date(calendar.Year, time.January, 1, 0, 0, 0, 0, time.UTC)
	for _, profile := range calendar.Profiles {
		if profile.ID == "" || profiles[profile.ID] || profile.ReviewURL == "" ||
			profile.SourceURL == "" || len(profile.Days) != 365 {
			return nil, nil, fmt.Errorf("invalid calendar profile %q", profile.ID)
		}
		profiles[profile.ID] = true
		sources = append(sources, []string{profile.ID, strconv.Itoa(calendar.Year), profile.Scope,
			profile.SourceURL, profile.AlternateSourceURL, profile.ReviewURL, calendar.APIVersion, calendar.CitationRevision})
		for offset, day := range profile.Days {
			expected := start.AddDate(0, 0, offset).Format(time.DateOnly)
			if day.Date != expected || day.Season == "" || len(day.Events) <= 2 || day.Events[0] != '[' {
				return nil, nil, fmt.Errorf("invalid row for calendar %s on %s", profile.ID, expected)
			}
			days = append(days, []string{profile.ID, day.Date, day.Season, day.SundayCycle, day.WeekdayCycle, string(day.Events)})
		}
	}
	return sources, days, nil
}
