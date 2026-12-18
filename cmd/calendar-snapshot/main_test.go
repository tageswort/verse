package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEveryCalendarHasReviewLinks(t *testing.T) {
	var configs []profileConfig
	if err := json.Unmarshal(profilesJSON, &configs); err != nil {
		t.Fatal(err)
	}
	for _, year := range []int{2026, 2027} {
		if err := checkReviewURLs(configs, year); err != nil {
			t.Error(err)
		}
	}
	err := checkReviewURLs(configs, 1999)
	if err == nil || !strings.Contains(err.Error(), "calendar fr") || !strings.Contains(err.Error(), "calendar gb-england-wales") {
		t.Errorf("every missing link should be listed at once, got %v", err)
	}
}

func TestCorpusMustBeAtItsRevision(t *testing.T) {
	dir := t.TempDir()
	if err := checkCorpus(dir); err == nil {
		t.Error("a folder without Git was accepted")
	}
	for _, arguments := range [][]string{
		{"init", "-q"},
		{"-c", "user.name=Test", "-c", "user.email=test@example.org", "-c", "core.hooksPath=/dev/null", "commit", "-q", "--allow-empty", "-m", "other"},
	} {
		if output, err := exec.Command("git", append([]string{"-C", dir}, arguments...)...).CombinedOutput(); err != nil {
			t.Fatalf("git: %v\n%s", err, output)
		}
	}
	if err := checkCorpus(dir); err == nil || !strings.Contains(err.Error(), "expected "+corpusRevision) {
		t.Errorf("another commit was accepted: %v", err)
	}
}

func TestFilesAreReplacedTogether(t *testing.T) {
	dir := t.TempDir()
	calendar, names := filepath.Join(dir, "calendar.gz"), filepath.Join(dir, "names.gz")
	for _, path := range []string{calendar, names} {
		if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// A channel can't be written as JSON, so this build fails halfway.
	if err := writeTogether(map[string]any{calendar: "new", names: make(chan int)}); err == nil {
		t.Fatal("a failed build was accepted")
	}
	for _, path := range []string{calendar, names} {
		if content, _ := os.ReadFile(path); string(content) != "old" {
			t.Errorf("%s changed although the build failed", path)
		}
	}
	if err := writeTogether(map[string]any{calendar: "new", names: "new"}); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 2 {
		t.Errorf("temporary files were left behind: %v", entries)
	}
}
