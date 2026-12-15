package apextest

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
)

// USER_MODE queries by a user who cannot read some fields: the exception
// type, message and QueryException.getInaccessibleFields() map for 104 query
// shapes (field counts, WHERE, ORDER BY, GROUP BY, HAVING, LIMIT, aggregates,
// relationships, child subqueries, TYPEOF), static and dynamic, at API 62, 67
// and 68. The relationship ORDER BY denial is also checked at every API from 50 to 68.
func TestUserModeInaccessibleShapesNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "user_mode_inaccessible_shapes")
	const header = "source_api,class,method,capture_id,observation"
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), header)
	rows = append(rows, readReleaseGateTSV(t, filepath.Join(dir, "org-api50-61.tsv"), header)...)
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		wantCount := 1
		if major < 62 {
			wantCount = 7
		}
		if major == 62 || major == 67 || major == 68 {
			wantCount = 104
		}
		runConformanceAPIVersion(t, api, func(t *testing.T) {
			root := inaccessibleShapesProject(t, dir, api)
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native source diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			seen := make(map[string]bool)
			for _, row := range rows {
				if len(row) != 5 {
					t.Fatal("malformed native row")
				}
				if row[0] != api {
					continue
				}
				if seen[row[2]] {
					t.Fatalf("duplicate native method %q", row[2])
				}
				seen[row[2]] = true
				t.Run(row[2], func(t *testing.T) {
					run := Run(index, Options{SelectedClasses: []string{row[1]}, SelectedMethod: row[2], NoDiskCache: true, Parallelism: 1})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
						t.Fatalf("expected selected method: %+v", run.Summary())
					}
					result := run.Suites[0].Cases[0]
					if major < 62 && row[2] != "rel_order" {
						wantMessage := "Assertion Failed: CAPTURE|" + row[3] + "|" + row[4]
						if result.Problem == nil || result.Problem.Message != wantMessage {
							t.Fatalf("native=%s\nGlade =%v", wantMessage, result.Problem)
						}
					}
					compareInaccessibleShape(t, result, row)
				})
			}
			if !seen["rel_order"] || len(seen) != wantCount {
				t.Fatalf("incomplete source API observations: %d", len(seen))
			}
		})
	}
}

func inaccessibleShapesProject(t *testing.T, dir, api string) string {
	t.Helper()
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
	return root
}

func compareInaccessibleShape(t *testing.T, result testreport.Case, row []string) {
	t.Helper()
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
}

// Each historical row identifies the newer fixture observation whose complete
// static and dynamic exception payloads matched that native capture.
func TestUserModeInaccessibleShapesHistoricalAPIs(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "user_mode_inaccessible_shapes")
	observations := make(map[string][]string)
	for _, row := range readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "source_api,class,method,capture_id,observation") {
		observations[row[0]+"/"+row[2]] = row
	}
	refs := readReleaseGateTSV(t, filepath.Join(dir, "legacy_api", "native-versions.tsv"), "method,source_api,matches_source_api,evidence,message_sha256")
	for version := 50; version <= 61; version++ {
		api := fmt.Sprintf("%d.0", version)
		runConformanceAPIVersion(t, api, func(t *testing.T) {
			index := loadTestIndex(t, inaccessibleShapesProject(t, dir, api))
			if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native source diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			report := Run(index, Options{SelectedClasses: []string{"V35IaShapesTest"}, NoDiskCache: true, Parallelism: 1})
			if len(report.Suites) != 1 {
				t.Fatalf("expected fixture class: %+v", report.Summary())
			}
			results := make(map[string]testreport.Case)
			for _, c := range report.Suites[0].Cases {
				results[c.MethodName] = c
			}
			if results["baseline"].Status != testreport.StatusPass {
				t.Fatalf("fixture baseline: %+v", results["baseline"])
			}
			seen := map[string]bool{}
			for _, ref := range refs {
				if ref[1] != api {
					continue
				}
				method := ref[0]
				row, ok := observations[ref[2]+"/"+method]
				if !ok || seen[method] || ref[3] == "" {
					t.Fatalf("invalid native reference: %v", ref)
				}
				seen[method] = true
				t.Run(method, func(t *testing.T) {
					result := results[method]
					compareInaccessibleShape(t, result, row)
					if result.Problem.Type != "System.AssertException" || fmt.Sprintf("%x", sha256.Sum256([]byte(result.Problem.Message))) != ref[4] {
						t.Fatalf("exception differs from native capture %s: %s: %s", ref[3], result.Problem.Type, result.Problem.Message)
					}
				})
			}
			if len(seen) != 54 {
				t.Fatalf("expected 54 captured methods, got %d", len(seen))
			}
		})
	}
}
