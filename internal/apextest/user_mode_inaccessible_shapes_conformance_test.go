package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// USER_MODE queries by a user who cannot read some fields: the exception
// type, message and QueryException.getInaccessibleFields() map for 104 query
// shapes (field counts, WHERE, ORDER BY, GROUP BY, HAVING, LIMIT, aggregates,
// relationships, child subqueries, TYPEOF), static and dynamic, at API 62, 67
// and 68. The relationship ORDER BY denial is also checked at every API from 50 to 68.
func TestUserModeInaccessibleShapesNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "user_mode_inaccessible_shapes")
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("invalid native observations: %v", err)
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		wantCount := 1
		if major == 62 || major == 67 || major == 68 {
			wantCount = 104
		}
		runConformanceAPIVersion(t, api, func(t *testing.T) {
			root := t.TempDir()
			project := filepath.Join(dir, "project")
			err := filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				rel, err := filepath.Rel(project, path)
				if err != nil {
					return err
				}
				if strings.HasSuffix(path, ".xml") || strings.HasSuffix(path, "sfdx-project.json") {
					body = []byte(strings.ReplaceAll(string(body), "62.0", api))
				}
				writeFile(t, filepath.Join(root, rel), string(body))
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native source diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			seen := 0
			for _, row := range rows[1:] {
				if len(row) != 5 {
					t.Fatal("malformed native row")
				}
				if row[0] != api || (wantCount == 1 && row[2] != "rel_order") {
					continue
				}
				seen++
				t.Run(row[2], func(t *testing.T) {
					run := Run(index, Options{SelectedClasses: []string{row[1]}, SelectedMethod: row[2], NoDiskCache: true, Parallelism: 1})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
						t.Fatalf("expected selected method: %+v", run.Summary())
					}
					result := run.Suites[0].Cases[0]
					if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
						t.Fatalf("missing capture assertion: %+v", result.Problem)
					}
					got, err := parseCaptureObservation(result.Problem.Message, row[3])
					if err != nil {
						t.Fatal(err)
					}
					var want map[string]any
					if err := json.Unmarshal([]byte(row[4]), &want); err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(got, want) {
						gotJSON, _ := json.Marshal(got)
						t.Fatalf("native=%s\nGlade =%s", row[4], gotJSON)
					}
				})
			}
			if seen != wantCount {
				t.Fatalf("incomplete source API observations: %d", seen)
			}
		})
	}
}
