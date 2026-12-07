package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestSubqueryParentProbeNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "subquery-parent-population", "relationship-probes")
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	seen := 0
	for _, row := range rows {
		id, api, route, want := row[0], row[1], row[2], row[5]
		if id != "R5G3-30" && id != "R5G3-32" {
			t.Fatalf("unexpected native probe %q", id)
		}
		seen++
		t.Run(id+"/"+api+"/"+route, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(dir, id+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			org := storage.NewOrgState()
			org.APIVersion = api
			for _, name := range []string{"Account", "Contact", "Opportunity"} {
				definition, ok := storage.StandardObjectDefinition(name)
				if !ok {
					t.Fatalf("missing standard definition for %s", name)
				}
				org.Objects[name] = storage.ObjectState{Definition: definition}
			}
			var message string
			switch route {
			case "anonymous":
				program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				machine := vm.New(nil)
				machine.SetOrg(&org)
				_, err = machine.Execute(program)
				if err == nil {
					t.Fatal("probe did not raise its observation assertion")
				}
				message = err.Error()
			case "istest":
				root := t.TempDir()
				classes := filepath.Join(root, "force-app", "main", "default", "classes")
				if err := os.MkdirAll(classes, 0755); err != nil {
					t.Fatal(err)
				}
				const class = "SubqueryParentProbeTest"
				for path, text := range map[string]string{
					filepath.Join(root, "sfdx-project.json"):      fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api),
					filepath.Join(classes, class+".cls"):          "@IsTest private class " + class + " { @IsTest static void probe() {\n" + string(source) + "} }",
					filepath.Join(classes, class+".cls-meta.xml"): "<ApexClass><apiVersion>" + api + "</apiVersion><status>Active</status></ApexClass>",
				} {
					if err := os.WriteFile(path, []byte(text), 0644); err != nil {
						t.Fatal(err)
					}
				}
				run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
					t.Fatalf("expected one observation assertion, got %+v", run.Suites)
				}
				message = run.Suites[0].Cases[0].Problem.Message
			default:
				t.Fatalf("unknown route %q", route)
			}
			_, observed, ok := strings.Cut(message, id+"|")
			if !ok {
				t.Fatal(message)
			}
			observed, _, _ = strings.Cut(observed, "\n")
			if observed != want {
				t.Errorf("Glade: %s\nnative: %s", observed, want)
			}
		})
	}
	const wantRows = 16 + 14*2*2 // Original samples plus both probes and routes at each added API.
	if seen != wantRows {
		t.Fatalf("expected %d native rows, got %d", wantRows, seen)
	}
}
