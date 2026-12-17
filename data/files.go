// Package data contains the versioned inputs for Verse's PostgreSQL seed and calendar export.
package data

import (
	"compress/gzip"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
)

// Files contains the Bible, the calendar snapshots with their event names, and the database schema.
//
//go:embed eng-web-c.vpl.txt.gz liturgy-*.json.gz event-names-*.json.gz postgres/schema.sql
var Files embed.FS

// Years lists the bundled calendar years in order.
func Years() ([]int, error) {
	names, err := fs.Glob(Files, "liturgy-*.json.gz")
	if err != nil {
		return nil, err
	}
	years := make([]int, len(names))
	for i, name := range names {
		if _, err := fmt.Sscanf(name, "liturgy-%d.json.gz", &years[i]); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	return years, nil
}

// ReadJSON decodes a bundled gzip file that holds one JSON value.
func ReadJSON(name string, value any) error {
	file, err := Files.Open(name)
	if err != nil {
		return err
	}
	defer file.Close()
	content, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer content.Close()
	decoder := json.NewDecoder(content)
	if err := decoder.Decode(value); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("%s: invalid data after the JSON value", name)
	}
	return nil
}
