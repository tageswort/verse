CREATE SCHEMA IF NOT EXISTS verse;

CREATE TABLE IF NOT EXISTS verse.bible_editions (
    id text PRIMARY KEY,
    title text NOT NULL,
    language text NOT NULL,
    source_url text NOT NULL,
    source_sha256 text NOT NULL
);

CREATE TABLE IF NOT EXISTS verse.bible_verses (
    edition_id text REFERENCES verse.bible_editions (id),
    book text,
    chapter integer CHECK (chapter > 0),
    verse integer CHECK (verse > 0),
    text text CHECK (text <> ''),
    PRIMARY KEY (edition_id, book, chapter, verse)
);

CREATE TABLE IF NOT EXISTS verse.verse_themes (
    edition_id text,
    book text,
    chapter integer,
    verse integer,
    last_verse integer CHECK (last_verse > verse),
    theme text,
    PRIMARY KEY (edition_id, book, chapter, verse, theme),
    FOREIGN KEY (edition_id, book, chapter, verse)
        REFERENCES verse.bible_verses (edition_id, book, chapter, verse)
);

CREATE TABLE IF NOT EXISTS verse.calendar_profiles (
    id text PRIMARY KEY,
    tradition text NOT NULL CHECK (tradition <> ''),
    country text CHECK (country ~ '^[A-Z]{2}$'),
    is_default boolean NOT NULL DEFAULT false
);

CREATE UNIQUE INDEX IF NOT EXISTS calendar_profiles_country_default
    ON verse.calendar_profiles (tradition, country) WHERE is_default;

CREATE TABLE IF NOT EXISTS verse.calendar_bible_editions (
    profile text REFERENCES verse.calendar_profiles (id),
    edition_id text REFERENCES verse.bible_editions (id),
    PRIMARY KEY (profile, edition_id)
);

CREATE TABLE IF NOT EXISTS verse.calendar_sources (
    profile text REFERENCES verse.calendar_profiles (id),
    civil_year integer,
    scope text NOT NULL,
    source_url text NOT NULL,
    alternate_source_url text,
    review_url text NOT NULL,
    api_version text,
    citation_revision text,
    PRIMARY KEY (profile, civil_year)
);

CREATE TABLE IF NOT EXISTS verse.calendar_days (
    profile text,
    civil_date date,
    civil_year integer GENERATED ALWAYS AS (EXTRACT(YEAR FROM civil_date)::integer) STORED,
    season text,
    sunday_cycle text,
    weekday_cycle text,
    events jsonb NOT NULL CHECK (jsonb_typeof(events) = 'array'),
    PRIMARY KEY (profile, civil_date),
    FOREIGN KEY (profile, civil_year)
        REFERENCES verse.calendar_sources (profile, civil_year)
);

ALTER TABLE verse.calendar_sources
    DROP CONSTRAINT IF EXISTS calendar_sources_scope_check,
    ALTER COLUMN api_version DROP NOT NULL,
    ALTER COLUMN citation_revision DROP NOT NULL;

ALTER TABLE verse.calendar_days
    DROP CONSTRAINT IF EXISTS calendar_days_sunday_cycle_check,
    DROP CONSTRAINT IF EXISTS calendar_days_weekday_cycle_check,
    ALTER COLUMN season DROP NOT NULL,
    ALTER COLUMN sunday_cycle DROP NOT NULL,
    ALTER COLUMN weekday_cycle DROP NOT NULL;

CREATE TABLE IF NOT EXISTS verse.daily_reflections (
    profile text,
    civil_date date,
    language text,
    edition_id text NOT NULL,
    book text NOT NULL,
    chapter integer NOT NULL,
    verse integer NOT NULL,
    last_verse integer CHECK (last_verse > verse),
    verse_text text NOT NULL,
    why text NOT NULL,
    PRIMARY KEY (profile, civil_date, language),
    FOREIGN KEY (profile, civil_date) REFERENCES verse.calendar_days (profile, civil_date),
    FOREIGN KEY (edition_id, book, chapter, verse)
        REFERENCES verse.bible_verses (edition_id, book, chapter, verse)
);

-- A passage can run from verse to last_verse in one chapter. Databases seeded
-- before this column existed receive it here.
ALTER TABLE verse.verse_themes
    ADD COLUMN IF NOT EXISTS last_verse integer CHECK (last_verse > verse);
ALTER TABLE verse.daily_reflections
    ADD COLUMN IF NOT EXISTS last_verse integer CHECK (last_verse > verse);
