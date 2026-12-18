// calendar-export writes the bundled calendar as static JSON for the website.
//
// Each calendar and each language gets its own file, so a reader only downloads
// the ones in use.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"

	"github.com/tageswort/verse/data"
)

func main() {
	log.SetFlags(0)
	out := flag.String("out", "", "directory for the JSON files, such as ../tageswort-web/public/api/calendar")
	flag.Parse()
	if *out == "" {
		log.Fatal("give -out as the directory for the JSON files")
	}
	count, err := export(*out)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote %d files to %s", count, *out)
}

func export(out string) (int, error) {
	years, err := data.Years()
	if err != nil {
		return 0, err
	}
	files := make(map[string]json.RawMessage)
	for _, year := range years {
		var calendar struct {
			APIVersion       string            `json:"api_version"`
			CitationRevision string            `json:"citation_revision"`
			Profiles         []json.RawMessage `json:"profiles"`
		}
		if err := data.ReadJSON(fmt.Sprintf("liturgy-%d.json.gz", year), &calendar); err != nil {
			return 0, err
		}
		var names map[string]json.RawMessage
		if err := data.ReadJSON(fmt.Sprintf("event-names-%d.json.gz", year), &names); err != nil {
			return 0, err
		}
		root := filepath.Join(out, fmt.Sprint(year))
		for _, content := range calendar.Profiles {
			var profile struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(content, &profile); err != nil {
				return 0, err
			}
			// Each file says which build it comes from, so a plan made from it can say so too.
			source, err := json.Marshal(map[string]string{"api_version": calendar.APIVersion, "citation_revision": calendar.CitationRevision})
			if err != nil {
				return 0, err
			}
			files[filepath.Join(root, profile.ID+".json")] = slices.Concat(source[:len(source)-1], []byte(","), bytes.TrimLeft(content, " \t\r\n{"))
		}
		for language, content := range names {
			files[filepath.Join(root, "names", language+".json")] = content
		}
	}
	for path, content := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return 0, err
		}
		if err := os.WriteFile(path, append(content, '\n'), 0o644); err != nil {
			return 0, err
		}
	}
	return len(files), nil
}
