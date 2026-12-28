package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE describe_reference_fields/org.tsv. A generic reference can have
// no named target. Test the field type and targets independently of counts.
func TestDescribeReferenceFieldsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/describe_reference_fields"
	body, err := os.ReadFile(filepath.Join(dir, "targets.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range readObservationTable(t, filepath.Join(dir, "org.tsv")) {
		api, route, want := row[0], row[1], row[2]
		t.Run(api+"/"+route, func(t *testing.T) {
			message := describeObservation(t, api, route, string(body))
			_, got, ok := strings.Cut(message, "TARGETS|")
			if !ok {
				t.Fatal(message)
			}
			actual, expected := strings.Split(got, "|"), strings.Split(want, "|")
			if len(actual) != len(expected) {
				t.Fatalf("got %d observations, want %d", len(actual), len(expected))
			}
			for i, v := range expected {
				if actual[i] != v {
					t.Errorf("got %s, want %s", actual[i], v)
				}
			}
		})
	}
}

func describeObservation(t *testing.T, api, route, body string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	path := filepath.Join(root, "force-app/main/default/classes/ReferenceFields.cls")
	writeFile(t, path, "@IsTest private class ReferenceFields { @IsTest static void targets() {\n"+body+"} }")
	writeFile(t, path+"-meta.xml", fmt.Sprintf(nullOrderMeta, api))
	index := loadTestIndex(t, root)
	var message string
	switch route {
	case "istest":
		c := runReportedExceptionMethod(t, index, "ReferenceFields.targets")
		if c.Problem == nil {
			t.Fatal("missing observation")
		}
		message = c.Problem.Message
	case "anonymous":
		org := capturedFixtureOrg(t, index, api)
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
		program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		_, err = runner.execute(program)
		if err == nil {
			t.Fatal("missing observation")
		}
		message = api68RuntimeErrorText(err)
	default:
		t.Fatal(route)
	}
	return message
}
