package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

func TestScheduledLimitC09NativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "scheduled_limit_c09")
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	apis := nativeAPIs50Through68()
	if err != nil || len(rows) != len(apis)+1 {
		t.Fatalf("invalid native rows: %v", err)
	}
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		if len(row) != 3 || !slices.Contains(apis, row[0]) || seen[row[0]] || row[1] != "case0" {
			t.Fatalf("invalid native case: %v", row)
		}
		seen[row[0]] = true
		t.Run(row[0], func(t *testing.T) {
			api := strings.TrimSuffix(row[0], ".0")
			root := t.TempDir()
			writeScheduledLimitProject(t, dir, root, row[0])
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native source diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: []string{"DootGT" + api + "C6C09"}, SelectedMethod: row[1], NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected selected method: %+v", run.Summary())
			}
			result := run.Suites[0].Cases[0]
			if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
				t.Fatalf("missing capture assertion: %+v", result.Problem)
			}
			got, err := parseCaptureObservation(result.Problem.Message, "C09_"+api+"_6_0")
			if err != nil {
				t.Fatal(err)
			}
			id, ok := got["org"].(string)
			if !ok || !regexp.MustCompile(`^00D[A-Za-z0-9]{12}(?:[A-Za-z0-9]{3})?$`).MatchString(id) {
				t.Fatal("invalid organization ID shape")
			}
			delete(got, "org")
			var want map[string]any
			if err := json.Unmarshal([]byte(row[2]), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("native=%v; Glade=%v", want, got)
			}
		})
	}
}

// API 67 retains its original, narrower getter projection. For other APIs the
// capture deploys the full API 62 probe with its version identifiers updated.
func writeScheduledLimitProject(t *testing.T, dir, root, api string) {
	t.Helper()
	template := "62"
	if api == "67.0" {
		template = "67"
	}
	major := strings.TrimSuffix(api, ".0")
	source := filepath.Join(dir, "api"+template)
	entries, err := os.ReadDir(source)
	if err != nil {
		t.Fatal(err)
	}
	version := strings.NewReplacer(template+"C6C09", major+"C6C09",
		"C09_"+template+"_6_", "C09_"+major+"_6_", template+".0", api)
	for _, entry := range entries {
		body, err := os.ReadFile(filepath.Join(source, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(root, "force-app", "main", "default", "classes", version.Replace(entry.Name())), version.Replace(string(body)))
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"","sourceApiVersion":"`+api+`"}`)
}
