package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExistingLookupSystemModeNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/nulls_order_existing_lookup"
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+19*269 {
		t.Fatalf("native rows = %d, want 269 at each API from 50 through 68", len(rows)-1)
	}

	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			got := runExistingLookupProbes(t, fixture, api)
			for line, row := range rows[1:] {
				if row[0] != api {
					continue
				}
				key := row[1] + "." + row[2]
				var want map[string]string
				if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
					t.Fatal(err)
				}
				if obs, ok := got[key]; !ok || !maps.Equal(obs, want) {
					t.Errorf("org.tsv:%d %s: Glade %v, native %v", line+2, key, obs, want)
				}
				delete(got, key)
			}
			if len(got) != 0 {
				t.Errorf("%d local observations without native rows", len(got))
			}
		})
	}
}

func runExistingLookupProbes(t *testing.T, fixture, api string) map[string]map[string]string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	const classes = "force-app/main/default/classes"
	sources := filepath.Join(fixture, "project", classes)
	files, err := filepath.Glob(filepath.Join(sources, "*62*.cls"))
	if err != nil {
		t.Fatal(err)
	}
	var tests []string
	for _, path := range files {
		name := filepath.Base(path)
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(root, classes, name), string(body))
		writeFile(t, filepath.Join(root, classes, name+"-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
		if strings.HasPrefix(name, "NullProbe") {
			tests = append(tests, strings.TrimSuffix(name, ".cls"))
		}
	}
	if len(tests) != 8 {
		t.Fatalf("found %d probe classes, want 8", len(tests))
	}
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: tests, NoDiskCache: true, Parallelism: 1})
	got := make(map[string]map[string]string)
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			if c.Problem == nil || c.Problem.Type != "System.AssertException" {
				t.Fatalf("%s: expected capture assertion, got %+v", c.Name, c.Problem)
			}
			payload, ok := strings.CutPrefix(c.Problem.Message, "Assertion Failed: CAPTURE|")
			object, fields, split := strings.Cut(payload, "|")
			if !ok || !split {
				t.Fatalf("%s: invalid capture %q", c.Name, c.Problem.Message)
			}
			var observations map[string]map[string]string
			if err := json.Unmarshal([]byte(fields), &observations); err != nil {
				t.Fatal(err)
			}
			for field, observation := range observations {
				key := object + "." + field
				if _, exists := got[key]; exists {
					t.Fatalf("duplicate capture %s", key)
				}
				got[key] = observation
			}
		}
	}
	if len(got) != 269 {
		t.Fatalf("observed %d lookup fields, want 269", len(got))
	}
	return got
}
