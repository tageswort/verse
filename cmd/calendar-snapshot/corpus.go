package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// readings keeps the order of the source, which is the order of the service.
type readings []reading

type reading struct {
	label    string
	citation string
	group    readings
}

func (r *readings) UnmarshalJSON(content []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(content))
	if token, err := decoder.Token(); err != nil {
		return err
	} else if token != json.Delim('{') {
		return fmt.Errorf("expected an object of readings")
	}
	*r = readings{}
	for decoder.More() {
		label, err := decoder.Token()
		if err != nil {
			return err
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return err
		}
		item := reading{label: label.(string)}
		if value[0] == '{' {
			err = json.Unmarshal(value, &item.group)
		} else {
			err = json.Unmarshal(value, &item.citation)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", item.label, err)
		}
		*r = append(*r, item)
	}
	return nil
}

func (r readings) MarshalJSON() ([]byte, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	out.WriteByte('{')
	for i, item := range r {
		if i > 0 {
			out.WriteByte(',')
		}
		if err := encoder.Encode(item.label); err != nil {
			return nil, err
		}
		out.WriteByte(':')
		var value any = item.citation
		if item.group != nil {
			value = item.group
		}
		if err := encoder.Encode(value); err != nil {
			return nil, err
		}
	}
	out.WriteByte('}')
	return out.Bytes(), nil
}

func (r readings) withoutBlanks() readings {
	var kept readings
	for _, item := range r {
		item.group = item.group.withoutBlanks()
		if item.group != nil || strings.TrimSpace(item.citation) != "" {
			kept = append(kept, item)
		}
	}
	return kept
}

func (r readings) find(label string) (readings, bool) {
	for _, item := range r {
		if item.label == label {
			return item.group, item.group != nil
		}
	}
	return nil, false
}

// misprints are citations of the corpus that no Bible can have, with what the book prints. The bishops of the
// United States print this one in their calendar for 2027 (Monday of the 27th week, Year I).
var misprints = map[string]string{"Jonah 1:1-2:1-2, 11": "Jonah 1:1-2:2, 11"}

// overlay replaces the citations that a conference prints differently.
func (r readings) overlay(changes readings) readings {
	merged := append(readings(nil), r...)
	for _, change := range changes {
		for i := range merged {
			if merged[i].label != change.label {
				continue
			}
			if change.group != nil {
				merged[i].group = merged[i].group.overlay(change.group)
			} else {
				merged[i].citation = cmp.Or(misprints[change.citation], change.citation)
			}
		}
	}
	return merged
}

type corpusReader struct {
	root  string
	cache map[string]map[string]readings
}

func (corpus *corpusReader) lectionary(sunday, weekday string, config profileConfig) (map[string]readings, error) {
	key := strings.Join([]string{sunday, weekday, config.ID}, "/")
	if found := corpus.cache[key]; found != nil {
		return found, nil
	}
	yearKey := "year_" + strings.ToLower(sunday)
	result := make(map[string]readings)
	for _, section := range []string{"feriale_tempus_adventus", "feriale_tempus_nativitatis", "feriale_tempus_quadragesimae",
		"feriale_tempus_paschatis", "sanctorum", "feriale_per_annum_" + weekday, "dominicale_et_festivum_" + sunday} {
		var base, overrides map[string]readings
		if err := corpus.read("lectionary/"+section+"/en.json", &base); err != nil {
			return nil, err
		}
		if config.english() && config.Locale != "" {
			err := corpus.read("lectionary/"+section+"/overrides/"+config.Locale+".json", &overrides)
			if err != nil && !os.IsNotExist(err) {
				return nil, err
			}
		}
		for event, assigned := range base {
			if cycle, ok := assigned.find(yearKey); ok {
				assigned = cycle
			}
			changes := overrides[event]
			if cycle, ok := changes.find(yearKey); ok {
				changes = cycle
			}
			result[event] = assigned.overlay(changes)
		}
	}
	for _, path := range append([]string{"decrees/lectionary/en.json"}, config.Lectionaries...) {
		var extra map[string]readings
		if err := corpus.read(path, &extra); err != nil {
			return nil, err
		}
		for event, assigned := range extra {
			result[event] = assigned
		}
	}
	if corpus.cache == nil {
		corpus.cache = make(map[string]map[string]readings)
	}
	corpus.cache[key] = result
	return result, nil
}

func (corpus corpusReader) read(path string, value any) error {
	content, err := os.ReadFile(filepath.Join(corpus.root, filepath.FromSlash(path)))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(content, value); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}
