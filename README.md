# Verse

Verse is the planned Go library and CLI for Tageswort's daily reflection verse. The library will select a verse from a pool using a civil date and weighted themes, and explain the selection using the matching themes. Liturgical context and lectionary references will accompany the reflection in their own fields.

Callers can calculate weighted themes in their own code and pass the values to Verse. The same date, weights, and verse pool will produce the same selection. The public CLI will ship with example inputs and run offline.

## PostgreSQL data

The seed bundles the World English Bible (Catholic) and Roman Rite calendar baselines for 19 countries in 2026 and 2027, with event names in nine languages. See [data sources and coverage](data/SOURCES.md).

The schema keys Bible text by edition, book, chapter, and verse. Calendar days use a profile and civil date, with the events and reading options in a JSONB column. Reviewed themes and published reflections have their own tables. Both can cover several verses of a chapter, with `last_verse` marking the end of the passage. A published reflection has one row per profile, date, and language and carries the verse text as published.

A calendar profile identifies a Christian tradition and can specify a country. Each tradition and country pair can have a default profile and regional variants. The profile's approved Bible editions are recorded separately, so readers can choose a language independently of the calendar. Calendar seasons and reading cycles are optional fields because traditions can use different systems.

Run the seed against a PostgreSQL database where your role can create the `verse` schema. The Go command reads the embedded data and streams a single import transaction. PostgreSQL connection settings come from the local `psql` configuration or environment.

```sh
set -o pipefail
go run ./cmd/verse-seed | psql -X -v ON_ERROR_STOP=1
```

Running the seed again updates the bundled source records. Reviewed themes and published reflections have their own write path.

## Calendar data

Export the bundled calendars as static JSON, with one file for each year and calendar, and one for each year and language:

```sh
go run ./cmd/calendar-export -out ../tageswort-web/public/api/calendar
```

To add a country, describe it in `cmd/calendar-snapshot/profiles.json` with the dates its bishops' conference uses for Epiphany, Ascension, and Corpus Christi, and add the same rule to `data/calendar_test.go`. Celebrations that a region keeps every year on another day or with another rank go in `cmd/calendar-snapshot/proper.json`. Names that need a correction go in `cmd/calendar-snapshot/names.json`. Then rebuild the snapshot from a checkout of the citation corpus. This step needs a network connection.

```sh
git clone https://github.com/Liturgical-Calendar/LiturgicalCalendarAPI /tmp/litcal
git -C /tmp/litcal checkout b231590995b44772bb8f34dc196902e12f1cca14
go run ./cmd/calendar-snapshot -year 2027 -corpus /tmp/litcal
go test ./...
```

Build each bundled year this way. The command checks that the corpus is a clean checkout of that commit. A new year needs four additions: the `local` dates in `cmd/calendar-snapshot/profiles.json`, for celebrations that a country keeps on its own date or moves to a Sunday, the links to the new calendars of France and of England and Wales in `cmd/calendar-snapshot/profiles.json`, the Easter date in `data/calendar_test.go`, and the last year in the website's `calendar.js`. The command and the tests say which one is missing.

Verse's code uses the [MIT License](LICENSE). The source documents in [data](data/SOURCES.md) describe the terms for the bundled data.
