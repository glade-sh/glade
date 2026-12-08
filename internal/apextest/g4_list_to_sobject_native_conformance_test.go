package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestG4ListToSObjectNativeConformance(t *testing.T) {
	const fixtureRoot = "testdata/conformance"
	glob := filepath.Join(fixtureRoot, "primitive_list_version_boundaries/project/force-app/main/default/classes/*.cls")
	paths, err := filepath.Glob(glob)
	if err != nil || len(paths) != 6 {
		t.Fatalf("expected six retained Apex sources, got %d: %v", len(paths), err)
	}
	classes := make(map[string]string, len(paths))
	for _, path := range paths {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		classes[strings.TrimSuffix(filepath.Base(path), ".cls")] = string(body)
	}

	raw, err := os.ReadFile(filepath.Join(fixtureRoot, "g4-list-to-sobject", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(rows) != 7 || rows[0] != "probe\tapi\tentry\tobservation" {
		t.Fatal("expected six native grid observations")
	}
	for _, row := range rows[1:] {
		columns := strings.SplitN(row, "\t", 4)
		if len(columns) != 4 {
			t.Fatalf("invalid native row %q", row)
		}
		probe, api, entry, observation := columns[0], columns[1], columns[2], columns[3]
		t.Run(api+"/"+entry+"/"+probe, func(t *testing.T) {
			class, method, _ := strings.Cut(entry, ".")
			index := nativeBoundaryIndex(t, api, classes, nil)
			if index.HasErrors() {
				t.Fatalf("index: %v", index.Diagnostics)
			}
			result := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, Parallelism: 1, NoDiskCache: true})
			if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
				t.Fatalf("missing test outcome: %#v", result)
			}
			problem := result.Suites[0].Cases[0].Problem
			if problem == nil || problem.Type != "System.AssertException" {
				t.Fatalf("expected assertion observation, got %#v", problem)
			}
			_, payload, found := strings.Cut(problem.Message, "OBSERVED|"+method+"|")
			var got, want map[string]any
			if !found || json.Unmarshal([]byte(payload), &got) != nil || json.Unmarshal([]byte(observation), &want) != nil {
				t.Fatalf("invalid observation: %s", problem.Message)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("native=%s; Glade=%s", observation, payload)
			}
		})
	}
}
