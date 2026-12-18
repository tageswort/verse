package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestExport(t *testing.T) {
	out := t.TempDir()
	count, err := export(out)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2*(19+8) {
		t.Errorf("wrote %d files, expected 19 calendars and 8 languages for each of two years", count)
	}
	content, err := os.ReadFile(filepath.Join(out, "2027", "at.json"))
	if err != nil {
		t.Fatal(err)
	}
	var calendar struct {
		ID   string            `json:"id"`
		Days []json.RawMessage `json:"days"`
	}
	if err := json.Unmarshal(content, &calendar); err != nil {
		t.Fatal(err)
	}
	if calendar.ID != "at" || len(calendar.Days) != 365 {
		t.Errorf("at.json holds calendar %q with %d days", calendar.ID, len(calendar.Days))
	}
	if _, err := os.Stat(filepath.Join(out, "2027", "names", "de.json")); err != nil {
		t.Error(err)
	}
}
