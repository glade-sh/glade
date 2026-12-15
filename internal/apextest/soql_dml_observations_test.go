package apextest

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func readObservationTable(t *testing.T, path string) [][]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("invalid capture table %s: %v", path, err)
	}
	return rows[1:]
}

// privacy_policy_insert_limits/RUN-FACTS.txt records the independent API 50.0–68.0
// captures. Each subtest cites the row for its case and caller version.
// The child semi-join, Id key and queried-field cases are guards.
// The privacy and UnitOfMeasure families also guard routes alongside the
// captured insert-counter and feature-specific field describe failures.
func TestSOQLDMLNativeObservations(t *testing.T) {
	runners := map[string]*conformanceRunner{}
	for _, family := range []string{"unit_measure_insert_fields", "child_contact_semijoin", "record_id_key_forms", "queried_fields_name_update", "privacy_policy_insert_limits"} {
		dir := filepath.Join("testdata", "conformance", family)
		cases := map[string]string{}
		for _, row := range readObservationTable(t, filepath.Join(dir, "cases.tsv")) {
			if len(row) != 4 || row[1] != "anonymous" {
				t.Fatalf("invalid case %v", row)
			}
			key := row[0] + "/" + row[3]
			if _, duplicate := cases[key]; duplicate {
				t.Fatalf("duplicate case %s/%s", family, key)
			}
			cases[key] = row[2]
		}
		if family == "privacy_policy_insert_limits" {
			checkPrivacyPolicyCaptureCoverage(t, cases)
		}
		shapes := []string{"dev"}
		additionalDevCases := map[string]string{}
		if family == "unit_measure_insert_fields" {
			shapes = []string{"dev", "hconly", "psa"}
			for key, file := range cases {
				id, api, _ := strings.Cut(key, "/")
				if api != "62.0" {
					continue
				}
				for _, extraAPI := range conformanceAPIs50Through68() {
					extraKey := id + "/" + extraAPI
					if _, base := cases[extraKey]; !base {
						additionalDevCases[extraKey] = file
					}
				}
			}
		}
		seen := map[string]bool{}
		for i, row := range readObservationTable(t, filepath.Join(dir, "org.tsv")) {
			if len(row) != 8 {
				t.Fatalf("invalid observation %v", row)
			}
			id, api, route, shape := row[0], row[1], row[2], row[3]
			name := shape + "/" + id + "/" + api
			file, exists := cases[id+"/"+api]
			if !exists && shape == "dev" {
				file, exists = additionalDevCases[id+"/"+api]
			}
			if !exists || seen[name] || route != "anonymous" || row[4] != "true" || row[5] != "false" {
				t.Fatalf("invalid capture %s/%s", family, name)
			}
			seen[name] = true
			t.Run(family+"/"+name, func(t *testing.T) {
				t.Logf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", family, dir, i+2, route, api)
				key := shape + "/" + api
				runner := runners[key]
				if runner == nil {
					root := t.TempDir()
					writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
					definition, err := os.ReadFile(filepath.Join("testdata", "conformance", "unit_measure_insert_fields", "project", shape+"-scratch-def.json"))
					if err != nil {
						t.Fatal(err)
					}
					writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), string(definition))
					index := loadTestIndex(t, root)
					org := orgFromIndex(index)
					org.APIVersion = api
					runner = newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
					runners[key] = runner
				}
				source, err := os.ReadFile(filepath.Join(dir, file))
				if err != nil {
					t.Fatal(err)
				}
				program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				_, err = runner.newMachine().Execute(program)
				var e *vm.RuntimeError
				if !errors.As(err, &e) {
					t.Fatalf("expected native exception, got %v", err)
				}
				if got := flowRefsExceptionType(e.Type); got != row[6] || e.ExceptionMessage() != row[7] {
					t.Fatalf("native %s: %s\nGlade %s: %s", row[6], row[7], got, e.ExceptionMessage())
				}
			})
		}
		for key := range additionalDevCases {
			if !seen["dev/"+key] {
				t.Errorf("missing native row %s/dev/%s", family, key)
			}
		}
		for k := range cases {
			for _, shape := range shapes {
				if !seen[shape+"/"+k] {
					t.Errorf("missing native row %s/%s/%s", family, shape, k)
				}
			}
		}
	}
}

func checkPrivacyPolicyCaptureCoverage(t *testing.T, cases map[string]string) {
	t.Helper()
	ids := map[string]bool{}
	for key := range cases {
		id, _, _ := strings.Cut(key, "/")
		ids[id] = true
	}
	if len(ids) != 20 {
		t.Fatalf("got %d privacy policy cases, want 19 DML probes and one schema lookup", len(ids))
	}
	for id := range ids {
		for major := 50; major <= 68; major++ {
			key := fmt.Sprintf("%s/%d.0", id, major)
			if _, ok := cases[key]; !ok {
				t.Errorf("missing privacy policy case %s", key)
			}
		}
	}
}
