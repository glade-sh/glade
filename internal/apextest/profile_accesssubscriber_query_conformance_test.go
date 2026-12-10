package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

const profileAccessSubscriberFixture = "testdata/conformance/profile_permissions_system_administrator/subscriber-query"

func TestProfileAccessSubscriberQueryNativeConformance(t *testing.T) {
	for _, row := range profileAccessSubscriberRows(t, "boundary.tsv") {
		t.Run("boundary/"+row[1], func(t *testing.T) {
			var native []struct {
				Message string `json:"message"`
				Method  string `json:"method"`
			}
			if err := json.Unmarshal([]byte(row[3]), &native); err != nil || len(native) != 1 {
				t.Fatalf("invalid native boundary row: %v", err)
			}
			entry := "OracleProfilePermissionIsolation." + native[0].Method
			got, _ := runProfileAccessSubscriberProbe(t, row[1], entry)
			if got.Problem == nil || got.Problem.ResultMessage() != native[0].Message {
				t.Fatalf("native %q, Glade %q", native[0].Message, got.Problem.ResultMessage())
			}
		})
	}
	payload, err := os.ReadFile(filepath.Join(profileAccessSubscriberFixture, "inventory.json"))
	if err != nil {
		t.Fatal(err)
	}
	var nativeFields map[string]map[string]string
	if err := json.Unmarshal(payload, &nativeFields); err != nil || len(nativeFields) != 2 {
		t.Fatalf("invalid native inventory values: %v", err)
	}
	for _, row := range profileAccessSubscriberRows(t, "org.tsv") {
		t.Run("inventory/"+row[1]+"/"+row[2], func(t *testing.T) {
			var native struct {
				Status      string                       `json:"status"`
				FieldValues map[string]map[string]string `json:"field_values"`
				Debug       []struct {
					Kind        string   `json:"kind"`
					Counters    []string `json:"counters"`
					ListedCount int      `json:"listed_count"`
				} `json:"debug_projection"`
			}
			if err := json.Unmarshal([]byte(row[5]), &native); err != nil || len(native.Debug) != 2 {
				t.Fatalf("invalid native inventory row: %v", err)
			}
			expectedFields := nativeFields
			if row[1] != "68.0" {
				if len(native.FieldValues) != 2 || len(native.FieldValues["profile"]) == 0 || len(native.FieldValues["permset"]) == 0 {
					t.Fatal("missing version-specific native inventory")
				}
				expectedFields = native.FieldValues
			}
			var debug []string
			switch row[2] {
			case "istest":
				got, lines := runProfileAccessSubscriberProbe(t, row[1], row[4])
				if string(got.Status) != native.Status {
					t.Fatalf("native status %s, Glade %s: %v", native.Status, got.Status, got.Problem)
				}
				debug = lines
			case "anonymous":
				source, err := os.ReadFile(filepath.Join(profileAccessSubscriberFixture, row[4]))
				if err != nil {
					t.Fatal(err)
				}
				root := prepareProfileAccessSubscriberProbe(t, row[1])
				index := loadTestIndex(t, root)
				org, err := orgFromIndexWithError(index)
				if err != nil {
					t.Fatal(err)
				}
				org.APIVersion = row[1]
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				result, err := runAnonymousObservation(t, runner, index, string(source), row[1])
				if err != nil || native.Status != "pass" {
					t.Fatalf("native status %s, Glade %v", native.Status, err)
				}
				debug = result.Debug
			default:
				t.Fatalf("unexpected native route %q", row[2])
			}
			for _, observation := range native.Debug {
				expected := expectedFields[observation.Kind]
				prefix := "INV|" + observation.Kind + "|"
				values := map[string]string{}
				for _, line := range debug {
					if value, ok := strings.CutPrefix(line, prefix); ok {
						field, result, found := strings.Cut(value, "|")
						if !found {
							t.Fatalf("invalid inventory entry %q", line)
						}
						if _, exists := values[field]; exists {
							t.Fatalf("duplicate %s inventory field %s", observation.Kind, field)
						}
						values[field] = result
					}
				}
				trueCount, nullCount := 0, 0
				for field, value := range values {
					switch value {
					case "true":
						trueCount++
					case "null":
						nullCount++
					}
					if want := expected[field]; value != want {
						t.Errorf("%s %s: native %q, Glade %q", observation.Kind, field, want, value)
					}
				}
				for field, want := range expected {
					if _, ok := values[field]; !ok {
						t.Errorf("%s %s: native %q, missing in Glade", observation.Kind, field, want)
					}
				}
				count := fmt.Sprintf("count=%d", len(values))
				nulls := fmt.Sprintf("nullCount=%d", nullCount)
				if len(observation.Counters) != 2 || count != observation.Counters[0] ||
					nulls != observation.Counters[1] || trueCount != observation.ListedCount {
					t.Errorf("%s: native %v and %d true, Glade [%s %s] and %d true",
						observation.Kind, observation.Counters, observation.ListedCount, count, nulls, trueCount)
				}
			}
		})
	}
}

func profileAccessSubscriberRows(t *testing.T, name string) [][]string {
	t.Helper()
	file, err := os.Open(filepath.Join(profileAccessSubscriberFixture, name))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("invalid native rows in %s: %v", name, err)
	}
	return rows[1:]
}

func runProfileAccessSubscriberProbe(t *testing.T, api, entry string) (testreport.Case, []string) {
	t.Helper()
	class, method, found := strings.Cut(entry, ".")
	if !found {
		t.Fatalf("invalid native entry %q", entry)
	}
	source, err := os.ReadFile(filepath.Join(profileAccessSubscriberFixture, class+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	root := prepareProfileAccessSubscriberProbe(t, api)
	path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
	writeFile(t, path, string(source))
	writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")

	var debug []string
	run := Run(loadTestIndex(t, root), Options{
		SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1,
		debugSink: func(_, _ string, lines []string) { debug = append(debug, lines...) },
	})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("expected one test result for %s: %+v", entry, run.Summary())
	}
	return run.Suites[0].Cases[0], debug
}

func prepareProfileAccessSubscriberProbe(t *testing.T, api string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "force-app/main/default/classes"), 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	return root
}

func TestDeveloperPermissionFieldFlagsNativeConformance(t *testing.T) {
	// P0/api67/default/apex-fields.tsv records false for both permission inventories.
	const probe = `List<String> permissionable = new List<String>();
for (String objectName : new List<String>{'Profile', 'PermissionSet'}) {
    Map<String, Schema.SObjectField> fields = Schema.getGlobalDescribe().get(objectName).getDescribe().fields.getMap();
    for (String key : fields.keySet()) {
        if (key.startsWith('permissions') && fields.get(key).getDescribe().isPermissionable()) {
            permissionable.add(objectName + '.' + key);
        }
    }
}
System.debug('OBS|' + JSON.serialize(permissionable));`
	compareTier2DebugJSON(t, runEditionDescribeProbe(t, "67.0", "anonymous", "Developer", probe), "OBS|[]")
}
