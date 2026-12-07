package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSOSLFilterFieldAccessNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/soql_quoted_numeric"
	const probe = "SearchFieldV68"
	const classes = "force-app/main/default/classes"
	capture := filepath.Join(fixture, "sosl_field_access")
	source := readFixtureFile(t, filepath.Join(capture, probe+".cls"))
	meta := readFixtureFile(t, filepath.Join(fixture, "project", classes, "QuotedNumericProbe.cls-meta.xml"))
	rows := readNativeTSV(t, filepath.Join(capture, "org.tsv"))
	if len(rows) != 152 {
		t.Fatalf("native rows = %d, want 152", len(rows))
	}
	for _, grant := range []string{"unassigned", "assigned"} {
		t.Run(grant, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
				t.Fatal(err)
			}
			if grant == "assigned" {
				writeCapturedAssignments(t, root, "QuotedNumericAccess")
			}
			var names []string
			for version := 50; version <= 68; version++ {
				name := fmt.Sprintf("SearchFieldV%d", version)
				path := filepath.Join(root, classes, name+".cls")
				writeFile(t, path, strings.Replace(source, probe, name, 1))
				writeFile(t, path+"-meta.xml", strings.Replace(meta, "62.0", fmt.Sprintf("%d.0", version), 1))
				names = append(names, name)
			}
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: names, Parallelism: 1})
			got := make(map[string]string)
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					if c.Problem == nil || c.Problem.Type != "System.AssertException" {
						t.Fatalf("%s: expected observation, got %+v", c.Name, c.Problem)
					}
					got[c.ClassName+"."+c.MethodName] = c.Problem.Message
				}
			}
			for _, row := range rows {
				if row["permission_set"] == grant {
					key := "SearchFieldV" + strings.TrimSuffix(row["api"], ".0") + "." + row["method"]
					want := "Assertion Failed: OBS|" + row["observation"]
					if got[key] != want {
						t.Errorf("%s: got %q, want %q", key, got[key], want)
					}
					delete(got, key)
				}
			}
			if len(got) != 0 {
				t.Fatalf("unexpected observations: %v", got)
			}
		})
	}
}
