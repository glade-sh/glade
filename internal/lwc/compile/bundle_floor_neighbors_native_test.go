package compile

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestBundleFloorNeighborsNativeConformance replays native deploy outcomes
// for the sweep's source shapes and their captured bundle versions.
func TestBundleFloorNeighborsNativeConformance(t *testing.T) {
	requireLWCCompilerToolchain(t)
	f, err := os.Open(filepath.Join("testdata", "conformance", "bundle_floor_neighbors", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 135 || strings.Join(rows[0], ",") != "fixture,api,native,local" {
		t.Fatalf("invalid native table: %d rows: %v", len(rows), err)
	}
	rows = rows[1:]
	api := regexp.MustCompile(`<apiVersion>[^<]+</apiVersion>`)
	results := compileConformanceBatch(t, "68.0", len(rows), func(root string, index int) {
		row := rows[index]
		source := filepath.Join("testdata", row[0])
		target := filepath.Join(root, "force-app", "main", "default", "lwc", filepath.Base(row[0]))
		entries, err := os.ReadDir(source)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if entry.IsDir() {
				t.Fatalf("unexpected fixture directory %s", entry.Name())
			}
			body, err := os.ReadFile(filepath.Join(source, entry.Name()))
			if err != nil {
				t.Fatal(err)
			}
			if strings.HasSuffix(entry.Name(), ".js-meta.xml") {
				body = api.ReplaceAll(body, []byte("<apiVersion>"+row[1]+"</apiVersion>"))
			}
			writeCompileFixtureFile(t, filepath.Join(target, entry.Name()), string(body))
		}
	})
	for index, row := range rows {
		result := results[index]
		t.Run(fmt.Sprintf("%s/%s", filepath.Base(row[0]), row[1]), func(t *testing.T) {
			text := errText(result.Err, result.Diagnostics) + "\n" + strings.Join(result.ReportedDiagnostics, "\n")
			if row[3] == "ok" {
				if result.Err != nil || len(result.Diagnostics) != 0 {
					t.Fatalf("native outcome %s; expected local success, got %s", row[2], text)
				}
			} else if result.Err == nil || !strings.Contains(text, row[3]) {
				t.Fatalf("native outcome %s; expected local %s, got %s", row[2], row[3], text)
			}
		})
	}
}
