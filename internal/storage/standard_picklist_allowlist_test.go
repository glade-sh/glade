package storage

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// The reviewed picklist allowlist holds public standard values only. The
// glade-tools sanitizer rejects a custom entity (a known custom suffix or two
// namespace separators), and the catalog's missing-label placeholder is not a
// value; scripts/generate-standard-picklist-allowlist.py applies the same filter.
func TestStandardPicklistAllowlistHoldsNoCustomOrPlaceholderValues(t *testing.T) {
	var values []string
	readGzipJSONFile(t, "testdata/standard_picklist_values.json.gz", &values)
	if len(values) < 50000 {
		t.Fatalf("allowlist has %d values", len(values))
	}
	suffix := regexp.MustCompile(`(?i)__(?:c|e|mdt|x|kav|b|r|s|share|history|feed|tag|ka|pe|changeevent|viewstat|votestat)$`)
	for _, value := range values {
		if suffix.MatchString(value) || strings.Count(value, "__") >= 2 || strings.Contains(value, "MISSING LABEL") {
			t.Errorf("allowlist holds a custom-entity or placeholder value: %q", value)
		}
	}
}

func readGzipJSONFile(t *testing.T, path string, into any) {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	stream, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	if err := json.NewDecoder(stream).Decode(into); err != nil {
		t.Fatal(err)
	}
}
