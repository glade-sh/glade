package project

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"testing"
)

func TestDeveloperScratchCountryDefault(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	country, defaults, ok := ScratchCountryDefaults(root)
	if !ok {
		t.Fatal("Developer scratch definition has no country defaults")
	}
	f, err := os.Open("testdata/default_scratch_country/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 58 {
		t.Fatalf("native country rows = %d, err = %v", len(rows)-1, err)
	}
	for _, row := range rows[1:] {
		if country != row[2] || country != row[3] || defaults.Locale != row[4] || defaults.TimeZone != row[5] {
			t.Errorf("%s API %s: got %q, %q, %q; native %v", row[0], row[1], country, defaults.Locale, defaults.TimeZone, row[2:6])
		}
	}
}
