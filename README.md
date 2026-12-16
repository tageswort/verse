# Verse

Verse is the planned Go library and CLI for Tageswort's daily reflection verse. The library will select a verse from a pool using a civil date and weighted themes, and explain the selection using the matching themes. Liturgical context and lectionary references will accompany the reflection in their own fields.

Callers can calculate weighted themes in their own code and pass the values to Verse. The same date, weights, and verse pool will produce the same selection. The public CLI will ship with example inputs and run offline.

## PostgreSQL data

The seed bundles the World English Bible (Catholic) and 2027 Roman Rite calendar baselines for NZ, Germany, and two US Ascension schedules. See [data sources and coverage](data/SOURCES.md).

The schema keys Bible text by edition, book, chapter, and verse. Calendar days use a profile and civil date, with the events and reading options in a JSONB column. Reviewed themes and published reflections have their own tables. A published reflection has one row per profile, date, and language and carries the verse text as published.

A calendar profile identifies a Christian tradition and can specify a country. Each tradition and country pair can have a default profile and regional variants. The profile's approved Bible editions are recorded separately, so readers can choose a language independently of the calendar. Calendar seasons and reading cycles are optional fields because traditions can use different systems.

Run the seed against a PostgreSQL database where your role can create the `verse` schema. The Go command reads the embedded data and streams a single import transaction. PostgreSQL connection settings come from the local `psql` configuration or environment.

```sh
set -o pipefail
go run ./cmd/verse-seed | psql -X -v ON_ERROR_STOP=1
```

Running the seed again updates the bundled source records. Reviewed themes and published reflections have their own write path.

Verse's code uses the [MIT License](LICENSE). The source documents in [data](data/SOURCES.md) describe the terms for the bundled data.
