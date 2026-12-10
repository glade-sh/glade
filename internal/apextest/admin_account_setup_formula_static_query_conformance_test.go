package apextest

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// The default test-runner administrator has no field grant for the Account
// Checkbox formula that reads a hierarchy custom setting. Each org.tsv row is
// one native @IsTest outcome of the static query at that class API version.
func TestAdminAccountSetupFormulaStaticQueryNativeRows(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "admin_account_setup_formula_static_query")
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) != 1+19 || lines[0] != "api\troute\tmethod\tstatus\texception_type\tmessage" {
		t.Fatalf("unexpected org.tsv shape: %d lines, header %q", len(lines), lines[0])
	}
	source := filepath.Join(dir, "project")
	for _, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 6 || row[1] != "istest" || (row[3] != "fail" && row[3] != "pass") {
			t.Fatalf("unexpected org.tsv row: %q", line)
		}
		api, method, status, wantType, wantMessage := row[0], row[2], row[3], row[4], row[5]
		t.Run(api+"/"+method, func(t *testing.T) {
			root := t.TempDir()
			err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				content, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				rel, err := filepath.Rel(source, path)
				if err != nil {
					return err
				}
				writeFile(t, filepath.Join(root, rel), strings.ReplaceAll(string(content), "67.0", api))
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"SetupFlagStaticQueryTest"}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one test case: %+v", run.Suites)
			}
			result := run.Suites[0].Cases[0]
			problem := result.Problem
			if status == "pass" {
				if wantType != "-" || wantMessage != "-" {
					t.Fatalf("native passing row needs hyphens for exception fields: %q", line)
				}
				if result.Status != testreport.StatusPass || problem != nil {
					t.Fatalf("NATIVE org.tsv %s %s: passed; Glade %s: %+v", api, method, result.Status, problem)
				}
				return
			}
			if problem == nil {
				t.Fatalf("NATIVE org.tsv %s %s: %s: %s; glade passed", api, method, wantType, wantMessage)
			}
			if problem.Type != wantType || problem.Message != wantMessage {
				t.Fatalf("NATIVE org.tsv %s %s: %s: %s; glade %s: %s", api, method, wantType, wantMessage, problem.Type, problem.Message)
			}
		})
	}
}
