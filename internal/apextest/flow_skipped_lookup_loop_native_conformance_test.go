package apextest

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSkippedLookupLoopNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/flow_skipped_lookup_loop"
	cases, err := readTSV(filepath.Join(fixture, "cases.tsv"))
	if err != nil || len(cases) != 25 {
		t.Fatalf("case matrix: %d rows, error %v", len(cases), err)
	}
	rows, err := readTSV(filepath.Join(fixture, "org.tsv"))
	if err != nil || len(rows) == 0 {
		t.Fatalf("native matrix: %d rows, error %v", len(rows), err)
	}
	type cell struct{ id, api, route string }
	want := map[cell]string{}
	apis := []string{"62.0", "67.0", "68.0"}
	knownAPI := map[string]bool{"62.0": true, "67.0": true, "68.0": true}
	originalCases := cases[1:]
	for _, row := range rows[1:] {
		if len(row) != 7 {
			t.Fatalf("incomplete native observation: %v", row)
		}
		key := cell{row[0], row[1], row[2]}
		if _, exists := want[key]; exists {
			t.Fatalf("duplicate native case: %+v", key)
		}
		want[key] = strings.Join(row[3:], "|")
		if !knownAPI[key.api] {
			knownAPI[key.api] = true
			apis = append(apis, key.api)
			for _, template := range originalCases {
				if len(template) != 4 {
					t.Fatalf("invalid original case: %v", template)
				}
				if template[1] == "62.0" {
					cases = append(cases, []string{template[0], key.api, template[2], template[3]})
				}
			}
		}
	}
	if len(rows) != len(cases) {
		t.Fatalf("native matrix: %d rows, want %d", len(rows), len(cases))
	}
	slices.Sort(apis)
	for _, api := range apis {
		root := copyAssignmentSaveProject(t, fixture, api)
		index := loadTestIndex(t, root)
		for _, row := range cases[1:] {
			if len(row) != 4 {
				t.Fatalf("invalid case: %v", row)
			}
			if row[1] != api {
				continue
			}
			key := cell{row[0], api, row[2]}
			expected, ok := want[key]
			if !ok {
				t.Fatalf("missing or duplicate case: %+v", key)
			}
			delete(want, key)
			t.Run(api+"/"+key.route+"/"+key.id, func(t *testing.T) {
				marker := "OBS|" + expected
				switch key.route {
				case "anonymous":
					org := orgFromIndex(index)
					org.APIVersion = api
					runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
					result, err := runAnonymousObservation(t, runner, index, "System.debug('OBS|' + "+row[3]+");", api)
					if err != nil || !slices.Equal(result.Debug, []string{marker}) {
						t.Fatalf("want %q, got %v, error %v", marker, result.Debug, err)
					}
				case "istest":
					run := Run(index, Options{SelectedClasses: []string{"ContactLoopProbeTest"}, SelectedMethod: key.id, Parallelism: 1, NoDiskCache: true})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
						t.Fatalf("expected one named test: %+v", run.Summary())
					}
					c := run.Suites[0].Cases[0]
					if c.MethodName != key.id || c.Problem == nil || !strings.HasSuffix(c.Problem.Type, "AssertException") || !strings.HasSuffix(c.Problem.Message, marker) {
						t.Fatalf("want %s to report %q, got %+v", key.id, marker, c.Problem)
					}
				default:
					t.Fatalf("unknown route %q", key.route)
				}
			})
		}
	}
	if len(want) != 0 {
		t.Fatalf("unreplayed native rows: %v", want)
	}
}
