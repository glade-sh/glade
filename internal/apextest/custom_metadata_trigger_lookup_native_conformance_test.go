package apextest

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE: testdata/conformance/custom_metadata_trigger_lookup/org.tsv:2-5.
func TestCustomMetadataTriggerLookupNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/custom_metadata_trigger_lookup"
	f, err := os.Open(filepath.Join(fixture, "org.tsv"))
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
	seen := make(map[string]bool)
	for _, row := range rows[1:] {
		id, api, route := row[0], row[1], row[2]
		key := api + "/" + route
		if seen[key] {
			t.Fatalf("duplicate row %s", key)
		}
		seen[key] = true
		const unavailable = "System.TypeException: Unsupported sobject type and/or version"
		switch id {
		case "trigger":
			if route != "anonymous" || row[3] != "True" ||
				!(row[4] == "True" && row[5] == "TRIGGER=pass" || api == "50.0" && row[4] == "False" && row[5] == unavailable) {
				t.Fatalf("unexpected row: %q", row)
			}
		case "trigger_test":
			if route != "istest" || row[3] != "true" ||
				!(row[4] == "Passed" && row[5] == "run=Pass" || api == "50.0" && row[4] == "Failed" && row[5] == "run=Fail "+unavailable) {
				t.Fatalf("unexpected row: %q", row)
			}
		default:
			t.Fatalf("unexpected case: %q", row)
		}
		t.Run(key, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			src := filepath.Join(fixture, "force-app")
			err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() {
					return nil
				}
				rel, err := filepath.Rel(src, path)
				if err != nil {
					return err
				}
				b, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				writeFile(t, filepath.Join(root, "force-app", rel), strings.ReplaceAll(string(b), "__API__", api))
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			index := loadTestIndex(t, root)
			if route == "istest" {
				run := Run(index, Options{SelectedClasses: []string{"MetadataTriggerTest"}, NoDiskCache: true, Parallelism: 1})
				if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 && row[4] == "Passed" {
					t.Fatalf("result: %+v; %s", summary, firstRunProblem(run))
				}
				if row[4] == "Failed" {
					problem := run.Suites[0].Cases[0].Problem
					if problem == nil || problem.Type+": "+problem.Message != strings.TrimPrefix(row[5], "run=Fail ") {
						t.Fatalf("Glade problem %+v, native %q", problem, row[5])
					}
				}
				return
			}
			body, err := os.ReadFile(filepath.Join(fixture, "trigger.apex"))
			if err != nil {
				t.Fatal(err)
			}
			program, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			_, err = runner.newMachine().Execute(program)
			if row[4] == "False" {
				var runtimeErr *vm.RuntimeError
				if !errors.As(err, &runtimeErr) || runtimeErr.TestExceptionType()+": "+runtimeErr.ExceptionMessage() != row[5] {
					t.Fatalf("Glade error %v, native %q", err, row[5])
				}
			} else if err != nil {
				t.Fatal(err)
			}
		})
	}
	for api := 50; api <= 68; api++ {
		for _, route := range []string{"anonymous", "istest"} {
			key := fmt.Sprintf("%d.0/%s", api, route)
			if !seen[key] {
				t.Fatalf("missing native row %s", key)
			}
		}
	}
	if len(seen) != 38 {
		t.Fatalf("unexpected native rows: %v", seen)
	}
}
