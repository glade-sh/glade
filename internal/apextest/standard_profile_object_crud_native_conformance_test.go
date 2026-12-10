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

const standardProfileObjectCRUDFamily = "standard_profile_object_crud"

// Replay the recorded object and field describe flags of the built-in profiles.
func TestStandardProfileObjectCRUDNativeConformance(t *testing.T) {
	versions := make([]string, 0, 19)
	for version := 50; version <= 68; version++ {
		versions = append(versions, fmt.Sprintf("%d.0", version))
	}
	runInnerTypeNativeConformance(t, standardProfileObjectCRUDFamily, "ProfileCrudProbeTest", versions...)
}

// The tier-2 composite records the default administrator's field and object
// permissions at four source versions. The existing project's helper classes
// are byte-identical to the dependencies of this probe.
func TestAdminOptOutFieldAccessNativeConformance(t *testing.T) {
	const className = "VersionProbed1f57aae0bde"
	family := filepath.Join("testdata", "conformance", standardProfileObjectCRUDFamily)
	read := func(path string) []byte {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(family, path))
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
	reader := csv.NewReader(strings.NewReader(string(read(filepath.Join("tier2-admin", "org.tsv")))))
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 5 || strings.Join(rows[0], ",") != "id,api,route,channel,entry,observation_json" {
		t.Fatalf("invalid native matrix: %v, %d rows", err, len(rows))
	}
	decode := func(t *testing.T, lines []string) map[string]string {
		t.Helper()
		if len(lines) != 1 {
			t.Fatalf("expected one recorded observation, got %q", lines)
		}
		payload, ok := strings.CutPrefix(strings.ReplaceAll(lines[0], "&#124;", "|"), "OBS|")
		var result struct {
			Admin map[string]string
		}
		if !ok {
			t.Fatalf("missing OBS transport in %q", lines[0])
		}
		if err := json.Unmarshal([]byte(payload), &result); err != nil || len(result.Admin) == 0 {
			t.Fatalf("invalid administrator observation %q: %v", payload, err)
		}
		return result.Admin
	}
	for _, row := range rows[1:] {
		api := row[1]
		t.Run(api, func(t *testing.T) {
			if row[2] != "istest" || row[3] != "debug" || row[4] != className+".probe" {
				t.Fatalf("unexpected native route: %v", row[:5])
			}
			var observation []struct {
				Debug  []string
				Status string
			}
			if err := json.Unmarshal([]byte(row[5]), &observation); err != nil || len(observation) != 1 || observation[0].Status != "pass" {
				t.Fatalf("invalid native result %s: %v", row[5], err)
			}
			want := decode(t, observation[0].Debug)

			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf("{\"packageDirectories\":[{\"path\":\"force-app\",\"default\":true}],\"sourceApiVersion\":%q}", api))
			writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), "{\"orgName\":\"Version Oracle\",\"edition\":\"Developer\"}")
			classDir := filepath.Join("force-app", "main", "default", "classes")
			for _, name := range []string{"ProfileCrudProbe", "ProfileCrudProbeTest", className} {
				source := filepath.Join("project", classDir, name+".cls")
				if name == className {
					source = filepath.Join("tier2-admin", name+".cls")
				}
				writeFile(t, filepath.Join(root, classDir, name+".cls"), string(read(source)))
				meta := read(filepath.Join("project", classDir, "ProfileCrudProbe.cls-meta.xml"))
				writeFile(t, filepath.Join(root, classDir, name+".cls-meta.xml"), strings.ReplaceAll(string(meta), "62.0", api))
			}
			var lines []string
			result := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{className}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1,
				debugSink: func(_, _ string, output []string) { lines = append(lines, output...) },
			})
			if summary := result.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("unexpected test result: %+v; suites: %+v", summary, result.Suites)
			}
			got := decode(t, lines)
			// AuthProvider is an independent object CRUD observation.
			if got["AuthProvider"] != want["AuthProvider"] {
				t.Errorf("AuthProvider object permissions: native=%q; Glade=%q", want["AuthProvider"], got["AuthProvider"])
			}
			delete(got, "AuthProvider")
			delete(want, "AuthProvider")
			if !maps.Equal(got, want) {
				t.Errorf("administrator permissions: native=%v; Glade=%v", want, got)
			}
		})
	}
}
