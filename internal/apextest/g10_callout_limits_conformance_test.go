package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestAsyncCalloutLimitsNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "g10")
	cases, err := readTSV(filepath.Join(dir, "cases.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := readTSV(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) < 2 || len(rows) < 2 {
		t.Fatal("missing G10 cases or native rows")
	}
	byID := make(map[string][]string, len(cases)-1)
	for _, c := range cases[1:] {
		if len(c) != 5 || byID[c[0]] != nil {
			t.Fatalf("invalid or duplicate case: %v", c)
		}
		byID[c[0]] = c
	}
	seen := make(map[string]bool, len(byID))
	seenRows := make(map[[2]string]bool, len(rows)-1)
	for _, row := range rows[1:] {
		if len(row) != 3 || byID[row[0]] == nil {
			t.Fatalf("invalid native row: %v", row)
		}
		id, api, observation := row[0], row[1], row[2]
		key := [2]string{id, api}
		if seenRows[key] {
			t.Fatalf("duplicate native row: %s %s", id, api)
		}
		seenRows[key] = true
		seen[id] = true
		c := byID[id]
		t.Run(api+"/"+c[2]+"."+c[3], func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			fixture := filepath.Join(dir, c[1])
			sources, err := filepath.Glob(filepath.Join(fixture, "*.cls"))
			if err != nil || len(sources) == 0 {
				t.Fatalf("read fixture %s: %v", fixture, err)
			}
			for _, source := range sources {
				body, err := os.ReadFile(source)
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(root, "force-app", "main", "default", "classes", filepath.Base(source))
				writeFile(t, path, string(body))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}

			report := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{c[2]}, SelectedMethod: c[3], NoDiskCache: true, Parallelism: 1})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
				t.Fatalf("expected one selected test: %+v", report.Summary())
			}
			problem := report.Suites[0].Cases[0].Problem
			if problem == nil || problem.Type != "System.AssertException" {
				t.Fatalf("missing capture assertion: %+v", problem)
			}
			got, err := parseCaptureObservation(problem.Message, c[4])
			if err != nil {
				t.Fatal(err)
			}
			// The capture includes the scratch org ID, which varies by run.
			delete(got, "org")
			var want map[string]any
			if err := json.Unmarshal([]byte(observation), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("Glade = %v\nnative = %v", got, want)
			}
		})
	}
	for id := range byID {
		if !seen[id] {
			t.Errorf("case %s has no native rows", id)
		}
	}
}
