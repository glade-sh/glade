package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

type activityWhatIDObservation struct {
	WhatRefs          string `json:"whatRefs"`
	WhatRefCount      int    `json:"whatRefCount"`
	WhatRefInGlobal   int    `json:"whatRefInGlobal"`
	EventWhatRefCount int    `json:"eventWhatRefCount"`
	EventSameAsTask   bool   `json:"eventSameAsTask"`
}

func TestWhatIDTargetsRound3NativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/record_type_shape"
	// Saved probe fixture-66c17c782358a998df8a from the verified C0 ledger
	// a13a222a2, native-s12-13-14-15of20-chunk-0026.jsonl. The assertion
	// text is clipped; the fixture contains the five complete WhatId fields.
	raw := readTestFile(t, filepath.Join(fixture, "r3-whatid-org.tsv"))
	rows := strings.Split(strings.TrimSuffix(raw, "\n"), "\n")
	if len(rows) != 5 || rows[0] != "source_api\tobservation" {
		t.Fatal("incomplete native WhatId grid")
	}
	prior := make(map[string]activityWhatIDObservation)
	for i, row := range rows[1:] {
		api, text, ok := strings.Cut(row, "\t")
		if !ok || api != strconv.Itoa(65+i)+".0" {
			t.Fatalf("invalid native source API %q", api)
		}
		var want activityWhatIDObservation
		if err := json.Unmarshal([]byte(text), &want); err != nil || want.WhatRefCount == 0 || len(strings.Split(want.WhatRefs, ",")) != want.WhatRefCount {
			t.Fatalf("invalid native WhatId observation for %s: %v", api, err)
		}
		prior[api] = want
	}
	// The full native capture uses the same fixture. Each class API returned
	// JSON.serialize(LgShapeProbe.observe()) in 450-character substrings to
	// retain the entire assertion payload across the Metadata API transport.
	full := readTestFile(t, filepath.Join(fixture, "g3-full-shape-org.tsv"))
	fullRows := strings.Split(strings.TrimSuffix(full, "\n"), "\n")
	if len(fullRows) != 20 || fullRows[0] != "source_api\tobservation" {
		t.Fatal("incomplete native shape grid")
	}
	for i, row := range fullRows[1:] {
		api, whole, ok := strings.Cut(row, "\t")
		if !ok || api != strconv.Itoa(50+i)+".0" || !json.Valid([]byte(whole)) {
			t.Fatalf("invalid native shape row for API %d", 50+i)
		}
		t.Run(api+"/isTest", func(t *testing.T) {
			root := t.TempDir()
			source := filepath.Join(fixture, "project")
			err := filepath.WalkDir(source, func(path string, entry os.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				name, err := filepath.Rel(source, path)
				if err != nil {
					return err
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				content := string(body)
				if name == "sfdx-project.json" || strings.HasSuffix(name, ".cls-meta.xml") {
					content = strings.ReplaceAll(content, "62.0", api)
				}
				writeFile(t, filepath.Join(root, name), content)
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{"LgShapeProbeTest"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one native observation: %+v", run.Summary())
			}
			result := run.Suites[0].Cases[0]
			if result.Status != testreport.StatusFail || result.Problem == nil || result.Problem.Type != "System.AssertException" {
				t.Fatalf("missing native assertion transport: %+v", result)
			}
			_, observed, ok := strings.Cut(result.Problem.Message, "OBS|")
			var got activityWhatIDObservation
			if err := json.Unmarshal([]byte(observed), &got); !ok || err != nil {
				t.Fatalf("invalid Glade WhatId observation: %v", err)
			}
			// Only the API names of the two custom-object controls differed at
			// deployment. Their field and record-type observations stay intact.
			nativeNames := strings.NewReplacer(`"V35Rt__c":`, `"G3ShapeRt__c":`,
				`"V35NoRt__c":`, `"G3ShapeNoRt__c":`)
			if actual := nativeNames.Replace(observed); actual != whole {
				t.Errorf("full shape mismatch: native %s; Glade %s", whole, actual)
			}
			if want, saved := prior[api]; saved && got != want {
				t.Fatalf("native %+v; Glade %+v", want, got)
			}
		})
	}

	t.Run("68.0/anonymous", func(t *testing.T) {
		rows := whatIDTiebreakRows(t)
		got := whatIDTiebreakObservation(t, "68.0", "anonymous")
		for _, field := range []string{"task", "event"} {
			key := "68.0|anonymous|" + field
			a, b := rows["A"][key], rows["B"][key]
			var want []any
			if a != b || json.Unmarshal([]byte(a), &want) != nil || len(want) == 0 {
				t.Fatalf("inconsistent native %s target lists", field)
			}
			if !reflect.DeepEqual(got[field], want) {
				t.Errorf("%s: native %v; Glade %v", field, want, got[field])
			}
		}
	})
}
