package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

// TestStandardNamedFieldWriteVersionNativeConformance replays the captured
// saved-test and historical execute-anonymous routes independently.
func TestStandardNamedFieldWriteVersionNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "standard-named-field-write-version")
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 63 || strings.Join(rows[0], ",") != "id,api,route,observation" {
		t.Fatalf("unexpected native matrix: %d rows", len(rows)-1)
	}
	files := map[string]string{
		"loose-367d2fb105348697ec0ca233": "VersionProbeb74836222490.cls",
		"loose-3d83cf38172653bf28f497be": "VersionProbe2d32dc696e01.cls",
		"history-historical":             "history-historical.apex",
		"logdate-historical":             "logdate-historical.apex",
	}
	type nativeResult struct {
		Status        string `json:"status"`
		ExceptionType string `json:"exception_type"`
		Message       string `json:"message"`
		Method        string `json:"method"`
	}
	named := map[string]map[string]nativeResult{}
	for _, row := range rows[1:] {
		if len(row) != 4 || files[row[0]] == "" {
			t.Fatalf("invalid native row: %v", row)
		}
		if row[2] != "istest" {
			continue
		}
		var results []nativeResult
		if err := json.Unmarshal([]byte(row[3]), &results); err != nil || len(results) != 1 {
			t.Fatalf("invalid saved test row %v: %v", row, err)
		}
		if named[row[0]] == nil {
			named[row[0]] = map[string]nativeResult{}
		}
		if _, exists := named[row[0]][row[1]]; exists {
			t.Fatalf("duplicate native row %v", row)
		}
		named[row[0]][row[1]] = results[0]
	}
	for _, id := range []string{"loose-367d2fb105348697ec0ca233", "loose-3d83cf38172653bf28f497be"} {
		if len(named[id]) != 19 || named[id]["66.0"].Status != "pass" || named[id]["67.0"].Status != "fail" || named[id]["67.0"].ExceptionType != "System.SObjectException" {
			t.Fatalf("missing exact native boundary for %s: %+v", id, named[id])
		}
	}
	rows = expandFamilyVersionCoverage(rows)
	for _, row := range rows[1:] {
		row := row
		t.Run(row[0]+"/"+row[1]+"/"+row[2], func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(dir, files[row[0]]))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			if row[2] == "anonymous" {
				var expected struct{ Outcome, Value string }
				if err := json.Unmarshal([]byte(row[3]), &expected); err != nil || expected.Outcome != "compile-rejected" {
					t.Fatalf("invalid anonymous row %v: %v", row, err)
				}
				index := typesys.Build(project.Project{Root: root, SourceAPIVersion: row[1]}, schema.Schema{})
				analysis := sema.AnalyzeAnonymous(index, string(source), row[1])
				primary := ""
				for _, d := range analysis.Diagnostics {
					if d.Severity == diagnostic.Error {
						primary = d.NativeMessage
						if primary == "" {
							primary = d.Message
						}
						break
					}
				}
				if primary != expected.Value {
					t.Fatalf("native %q; Glade %q; diagnostics %v", expected.Value, primary, analysis.Diagnostics)
				}
				return
			}
			if row[2] != "istest" {
				t.Fatalf("unknown route %q", row[2])
			}
			class := strings.TrimSuffix(files[row[0]], ".cls")
			path := filepath.Join(root, "force-app", "main", "default", "classes", files[row[0]])
			writeFile(t, path, string(source))
			writeFile(t, path+"-meta.xml", "<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>"+row[1]+"</apiVersion><status>Active</status></ApexClass>")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row[1]))
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one saved-test result: %+v", run.Summary())
			}
			got, want := run.Suites[0].Cases[0], named[row[0]][row[1]]
			if string(got.Status) != want.Status || got.MethodName != want.Method {
				t.Fatalf("native %+v; Glade %+v", want, got)
			}
			if want.Status == "pass" {
				if got.Problem != nil {
					t.Fatalf("unexpected problem: %+v", got.Problem)
				}
			} else if got.Problem == nil || strings.TrimPrefix(got.Problem.Type, "System.") != strings.TrimPrefix(want.ExceptionType, "System.") || got.Problem.Message != want.Message {
				t.Fatalf("native %s: %s; Glade %+v", want.ExceptionType, want.Message, got.Problem)
			}
		})
	}
}
