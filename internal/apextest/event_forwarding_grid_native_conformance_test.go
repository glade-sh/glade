package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestEventForwardingGridNativeConformance(t *testing.T) {
	const conformance = "testdata/conformance"
	const assertionClass = "EventForwardingProbeTest"
	const debugClass = "VersionProbe39060591b55e"
	dir := filepath.Join(conformance, "event_forwarding_grid")
	debugSource, err := os.ReadFile(filepath.Join(dir, debugClass+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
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
	if len(rows) != 20 || !slices.Equal(rows[0], []string{"source_api", "observation"}) {
		t.Fatal("incomplete native matrix")
	}
	for i, row := range rows[1:] {
		api, native := row[0], row[1]
		if api != fmt.Sprintf("%d.0", 50+i) {
			t.Fatalf("unexpected native API %s", api)
		}
		t.Run(api, func(t *testing.T) {
			// Both capture routes share the Apex helper from the original
			// event_publish_forwarding project.
			root := copyNativeBehaviorProject(t, filepath.Join(conformance, "event_publish_forwarding", "project"), api)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"orgName":"Version Oracle","edition":"Developer"}`)
			path := filepath.Join(root, "force-app/main/default/classes", debugClass+".cls")
			writeFile(t, path, string(debugSource))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			var debug []string
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{assertionClass, debugClass}, NoDiskCache: true, Parallelism: 1,
				debugSink: func(class, _ string, lines []string) {
					if class == debugClass {
						debug = append(debug, lines...)
					}
				},
			})
			if len(run.Suites) != 2 {
				t.Fatalf("expected both saved Apex routes: %+v", run.Suites)
			}
			for _, suite := range run.Suites {
				if len(suite.Cases) != 1 {
					t.Fatalf("expected one observation: %+v", suite)
				}
				result := suite.Cases[0]
				t.Run(result.ClassName, func(t *testing.T) {
					var message string
					switch result.ClassName {
					case assertionClass:
						if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
							t.Fatalf("expected capture assertion, got %+v", result.Problem)
						}
						message = result.Problem.Message
					case debugClass:
						if result.Status != testreport.StatusPass || len(debug) != 1 {
							t.Fatalf("expected one debug observation from a passing test: %+v, %q", result, debug)
						}
						message = debug[0]
					default:
						t.Fatalf("unexpected observation class %s", result.ClassName)
					}
					_, payload, ok := strings.Cut(message, "OBS|")
					var got, want any
					if !ok || json.Unmarshal([]byte(payload), &got) != nil || json.Unmarshal([]byte(native), &want) != nil {
						t.Fatalf("invalid observation: native=%q; Glade=%q", native, message)
					}
					compareObservedMap(t, got, want)
				})
			}
		})
	}
}
