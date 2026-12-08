package apextest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/vm"
)

func TestMultiHopCustomLookupNativeReplay(t *testing.T) {
	const fixture = "../../testdata/conformance/multi_hop_custom_lookup"
	probe := readFixtureFile(t, filepath.Join(fixture, "probe.apex"))
	typo := readFixtureFile(t, filepath.Join(fixture, "misspelled.apex"))
	missingFirstHop := readFixtureFile(t, filepath.Join(fixture, "missing-first-hop.apex"))
	rows, err := readTypeNamePinRowsForApextest(filepath.Join(fixture, "org.tsv"))
	const versionCount = 68 - 50 + 1
	if err != nil || len(rows) != 1+2*versionCount {
		t.Fatalf("native rows: %d, %v", len(rows), err)
	}
	const generatedQuery = `generated SOQL "SELECT Account.ProbeRelaton__r.Name FROM Case WHERE Id=null"`
	const generatedFirstHopQuery = `generated SOQL "SELECT RecordType.Typo__r.Name FROM Plain__c"`
	var versions []string
	for major := 50; major <= 68; major++ {
		versions = append(versions, fmt.Sprintf("%d.0", major))
	}
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		if len(row) != 7 {
			t.Fatal("incomplete native row", row)
		}
		api, entry := row[0], row[1]
		key := api + "/" + entry
		if seen[key] || !slices.Contains(versions, api) || !slices.Contains([]string{"anonymous", "@IsTest"}, entry) {
			t.Fatal("unexpected native row", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			name := "RelationshipProbe" + strings.TrimSuffix(api, ".0")
			class := filepath.Join(root, "force-app/main/default/classes", name+".cls")
			writeFile(t, class, fmt.Sprintf(`@IsTest private class %s {
	@IsTest static void probe() {
%s	}
	@IsTest static void typo() {
%s	}
	@IsTest static void missingFirstHop() {
%s	}
}`, name, probe, typo, missingFirstHop))
			writeFile(t, class+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			index := loadTestIndex(t, root)
			if entry == "anonymous" {
				org := orgFromIndex(index)
				config, err := project.Load(root)
				if err != nil {
					t.Fatal(err)
				}
				if err := ApplyConfiguredTestPermissions(&org, config); err != nil {
					t.Fatal(err)
				}
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
				t.Run("valid_lookup_guard", func(t *testing.T) {
					result, err := runAnonymousObservation(t, runner, index, probe, api)
					if err != nil || !slices.Equal(result.Debug, row[2:5]) {
						t.Fatalf("debug=%q, error=%v, native=%q", result.Debug, err, row[2:5])
					}
				})
				t.Run("misspelled_relationship", func(t *testing.T) {
					_, err := runAnonymousObservation(t, runner, index, typo, api)
					var fault *vm.RuntimeError
					if !errors.As(err, &fault) || fault.Type+": "+fault.ExceptionMessage() != row[5] {
						t.Fatalf("exception=%v, native=%q", err, row[5])
					}
					if api == "62.0" && !strings.Contains(fault.Message, generatedQuery) {
						t.Fatalf("runtime diagnostic lacks generated SOQL: %q", fault.Message)
					}
				})
				t.Run("missing_first_hop", func(t *testing.T) {
					_, err := runAnonymousObservation(t, runner, index, missingFirstHop, api)
					var fault *vm.RuntimeError
					if !errors.As(err, &fault) || fault.Type+": "+fault.ExceptionMessage() != row[6] {
						t.Fatalf("exception=%v, native=%q", err, row[6])
					}
				})
				return
			}
			var debug []string
			report := Run(index, Options{SelectedClasses: []string{name}, NoDiskCache: true, Parallelism: 1, debugSink: func(_, method string, lines []string) {
				if method == "probe" {
					debug = append(debug, lines...)
				}
			}})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 3 {
				t.Fatalf("test selection: %+v", report.Summary())
			}
			for _, c := range report.Suites[0].Cases {
				switch c.MethodName {
				case "probe":
					t.Run("valid_lookup_guard", func(t *testing.T) {
						if c.Status != "pass" || !slices.Equal(debug, row[2:5]) {
							t.Fatalf("status=%s, problem=%v, debug=%q, native=%q", c.Status, c.Problem, debug, row[2:5])
						}
					})
				case "typo":
					t.Run("misspelled_relationship", func(t *testing.T) {
						if c.Status != "fail" || c.Problem == nil || c.Problem.Type+": "+c.Problem.Message != row[5] {
							t.Fatalf("status=%s, problem=%+v, native=%q", c.Status, c.Problem, row[5])
						}
						if api == "62.0" && !strings.Contains(c.Problem.Detail, generatedQuery) {
							t.Fatalf("test detail lacks generated SOQL: %q", c.Problem.Detail)
						}
					})
				case "missingFirstHop":
					t.Run("missing_first_hop", func(t *testing.T) {
						if c.Status != "fail" || c.Problem == nil || c.Problem.Type+": "+c.Problem.Message != row[6] {
							t.Fatalf("status=%s, problem=%+v, native=%q", c.Status, c.Problem, row[6])
						}
						if api == "62.0" && !strings.Contains(c.Problem.Detail, generatedFirstHopQuery) {
							t.Fatalf("test detail lacks generated SOQL: %q", c.Problem.Detail)
						}
					})
				default:
					t.Fatal("unexpected method", c.MethodName)
				}
			}
		})
	}
}
