package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// The capture deployed each project's fields and permission set without assigning
// the set. Wrapper rows execute the fixture's anonymous input in a saved test.
func TestStandardInsertFieldGrantsNative(t *testing.T) {
	const fixtures = "testdata/conformance"
	table := filepath.Join(fixtures, "standard_insert_field_grants")
	rows := readScopeRunnerTSV(t, filepath.Join(table, "org.tsv"), []string{"source_api", "fixture", "entry", "exception_type", "message", "native_source"})
	if len(rows) != 16 {
		t.Fatalf("expected 16 native rows, got %d", len(rows))
	}

	// Both sides of the API 67 boundary use the same unassigned permissions.
	// Require a native observation for each probe at every saved Apex version.
	coverage := map[string]map[string]bool{}
	run := func(api, fixturePath, classAndMethod, exceptionType, message string) {
		t.Helper()
		if coverage[classAndMethod] == nil {
			coverage[classAndMethod] = map[string]bool{}
		}
		if coverage[classAndMethod][api] {
			t.Fatalf("duplicate native observation for %s at API %s", classAndMethod, api)
		}
		coverage[classAndMethod][api] = true
		t.Run(api+"/"+classAndMethod, func(t *testing.T) {
			class, method, ok := strings.Cut(classAndMethod, ".")
			if !ok {
				t.Fatal(classAndMethod)
			}
			root := t.TempDir()
			project := filepath.Join(fixtures, fixturePath)
			copyTreePlain(t, filepath.Join(project, "force-app"), filepath.Join(root, "force-app"))
			if fixturePath == "person_contact_alias" {
				copyTreePlain(t, filepath.Join(project, "config"), filepath.Join(root, "config"))
			}
			// The native capture deploys the fixture metadata before varying the saved Apex API.
			copyTreePlain(t, filepath.Join(project, "sfdx-project.json"), filepath.Join(root, "sfdx-project.json"))
			classes := filepath.Join(root, "force-app/main/default/classes")
			if method == "probe" {
				fixture, _, _ := strings.Cut(fixturePath, "/")
				body, err := os.ReadFile(filepath.Join(fixtures, fixture, "anonymous.apex"))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(classes, class+".cls"), "@IsTest private class "+class+" { @IsTest static void probe() {\n"+string(body)+"\n} }")
			}
			sources, err := filepath.Glob(filepath.Join(classes, "*.cls"))
			if err != nil {
				t.Fatal(err)
			}
			for _, source := range sources {
				writeFile(t, source+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			}
			result := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
			if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
				t.Fatalf("unexpected selection: %+v", result.Summary())
			}
			c := result.Suites[0].Cases[0]
			if c.Status != testreport.StatusFail || c.MethodName != method || c.Problem == nil || c.Problem.Type != exceptionType || c.Problem.ResultMessage() != message {
				t.Fatalf("native %s: %s; Glade %+v", exceptionType, message, c.Problem)
			}
		})
	}
	for _, row := range rows {
		run(row[0], row[1], row[2], row[3], row[4])
	}
	controls := readScopeRunnerTSV(t, filepath.Join(table, "early_version_controls.tsv"), []string{"source_apis", "fixture", "entry", "exception_type", "message_json"})
	for _, row := range controls {
		var message string
		if err := json.Unmarshal([]byte(row[4]), &message); err != nil {
			t.Fatalf("invalid native message for %s: %v", row[2], err)
		}
		for _, api := range strings.Split(row[0], ",") {
			run(api, row[1], row[2], row[3], message)
		}
	}
	if len(coverage) != 8 {
		t.Fatalf("expected 8 native probes, got %d", len(coverage))
	}
	for entry, versions := range coverage {
		for major := 50; major <= 68; major++ {
			if !versions[fmt.Sprintf("%d.0", major)] {
				t.Errorf("missing native observation for %s at API %d.0", entry, major)
			}
		}
	}
}
