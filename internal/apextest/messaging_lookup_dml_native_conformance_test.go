package apextest

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestMessagingLookupDMLNativeConformance(t *testing.T) {
	rows := followupLookupRows(t)

	cases := map[string]string{"MessagingEndUser": "AccountId", "MessagingSession": "TargetUserId"}
	observed := make(map[string]string)
	versions := make(map[string]bool)
	for version := 50; version <= 68; version++ {
		versions[strconv.Itoa(version)+".0"] = true
	}
	for _, row := range rows[1:] {
		versions[row[0]] = true
		if cases[row[1]] != row[2] {
			continue
		}
		var observation struct{ Skip string }
		if err := json.Unmarshal([]byte(row[3]), &observation); err != nil {
			t.Fatal(err)
		}
		key := row[0] + "/" + row[1]
		if prior, exists := observed[key]; exists && prior != observation.Skip {
			t.Fatalf("%s: conflicting native observations %q and %q", key, prior, observation.Skip)
		}
		observed[key] = observation.Skip
	}

	const classes = "force-app/main/default/classes"
	coreSource, err := os.ReadFile(filepath.Join(followupLookupFixture, "project", classes, "NullCore62.cls"))
	if err != nil {
		t.Fatal(err)
	}
	for _, api := range slices.Sorted(maps.Keys(versions)) {
		version := strings.TrimSuffix(api, ".0")
		t.Run(version, func(t *testing.T) {
			core := "NullCore" + version
			const probe = "MessagingLookupProbe"
			var source strings.Builder
			source.WriteString("@IsTest private class " + probe + " {\n")
			for _, object := range []string{"MessagingEndUser", "MessagingSession"} {
				source.WriteString("@IsTest static void " + object + "() { System.assert(false, 'CAPTURE|'+" + core + ".probeObject('" + object + "', new List<String>{'" + cases[object] + "'})); }\n")
			}
			source.WriteString("}\n")
			index := nativeBoundaryIndex(t, api, map[string]string{
				core:  strings.ReplaceAll(string(coreSource), "NullCore62", core),
				probe: source.String(),
			}, nil)
			run := Run(index, Options{SelectedClasses: []string{probe}, NoDiskCache: true, Parallelism: 1})
			checked := 0
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					if result.Problem == nil {
						t.Errorf("%s: expected capture marker", result.MethodName)
						continue
					}
					_, payload, ok := strings.Cut(result.Problem.Message, "CAPTURE|")
					var report map[string]struct{ Skip string }
					if !ok || json.Unmarshal([]byte(payload), &report) != nil {
						t.Errorf("%s: could not read observation: %s", result.MethodName, result.Problem.Message)
						continue
					}
					got := report[cases[result.MethodName]].Skip
					want := observed[api+"/"+result.MethodName]
					if want == "" || got != want {
						t.Errorf("%s: got %q, want %q", result.MethodName, got, want)
					}
					checked++
				}
			}
			if checked != len(cases) {
				t.Fatalf("checked %d cases, want %d", checked, len(cases))
			}
		})
	}
}
