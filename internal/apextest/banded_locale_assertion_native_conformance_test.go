package apextest

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestBandedLocaleAssertionNativeConformance(t *testing.T) {
	fixture := "testdata/conformance/standard_restricted_picklists/locale-boundary"
	table, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	var native map[string]any
	for _, line := range strings.Split(string(table), "\n") {
		if payload, ok := strings.CutPrefix(line, "62.0\tisTest\t"); ok {
			if err := json.Unmarshal([]byte(payload), &native); err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	if native == nil {
		t.Fatal("missing API 62 native assertion observation")
	}

	// Bucket 70517c686f used this assertion probe at API 50. A recapture
	// confirmed its only difference from the API 62 row was the describe
	// count, with the same result at API 61. Separate describe probes
	// recorded the list sizes for every intervening source API.
	counts := []int{208, 209, 222, 232, 233, 235, 235, 235, 234, 234, 235, 235, 246}
	for i, count := range counts {
		major := 50 + i
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			copyTreePlain(t, filepath.Join(fixture, "project"), root)
			for _, name := range []string{
				"sfdx-project.json",
				"force-app/main/default/classes/LocaleRestrictionProbe.cls-meta.xml",
				"force-app/main/default/classes/LocaleRestrictionProbeTest.cls-meta.xml",
			} {
				path := filepath.Join(root, name)
				body, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, path, strings.ReplaceAll(string(body), "62.0", api))
			}

			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{"LocaleRestrictionProbeTest"},
				SelectedMethod:  "observe",
				NoDiskCache:     true,
				Parallelism:     1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one assertion observation, got %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || problem.Type != "System.AssertException" {
				t.Fatalf("expected an AssertException, got %+v", problem)
			}
			payload, ok := strings.CutPrefix(problem.Message, "Assertion Failed: OBS|")
			var got map[string]any
			if !ok || json.Unmarshal([]byte(payload), &got) != nil {
				t.Fatalf("invalid assertion observation: %q", problem.Message)
			}
			if got["totalEntryCount"] != float64(count) {
				t.Fatalf("locale describe count = %v, native %d", got["totalEntryCount"], count)
			}
			switch major {
			case 50, 61, 62:
				want := maps.Clone(native)
				want["totalEntryCount"] = float64(count)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("Glade assertion observation = %v, native %v", got, want)
				}
			}
		})
	}
}
