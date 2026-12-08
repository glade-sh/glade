package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestContactSelectionValidationNativeConformance(t *testing.T) {
	const family = "contact_selection_validation"
	apis := []string{"62.0", "67.0", "68.0"}
	runNativeObservationProject(t, family, "ContactSelectionTest", apis, 2)

	fixture := filepath.Join("testdata", "conformance", family)
	source, err := os.ReadFile(filepath.Join(fixture, "padded.apex"))
	if err != nil {
		t.Fatal(err)
	}
	rows := readNativeTSV(t, filepath.Join(fixture, "anonymous.tsv"))
	if len(rows) != len(apis) {
		t.Fatalf("got %d anonymous observations, want %d", len(rows), len(apis))
	}
	for i, api := range apis {
		t.Run("anonymous/"+api, func(t *testing.T) {
			row := rows[i]
			if row["source_api"] != api || row["method"] != "anonymousPaddedLabel" {
				t.Fatalf("invalid anonymous observation for API %s: %v", api, row)
			}
			root := copyAssignmentSaveProject(t, fixture, api)
			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			machine := runner.newMachine()
			machine.SetToolingExecuteAnonymous(true)
			triggers, failures := compileProjectTriggers(index)
			if len(failures) != 0 || len(triggers) != 1 {
				t.Fatalf("expected one compiled trigger, got %d: %v", len(triggers), failures)
			}
			if err := machine.RegisterTrigger(triggers[0]); err != nil {
				t.Fatal(err)
			}
			program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil || len(result.Debug) != 1 {
				t.Fatalf("anonymous result: %v, %v", result.Debug, err)
			}
			payload, ok := strings.CutPrefix(result.Debug[0], "OBSERVED|anonymousPaddedLabel|")
			var got, want map[string]any
			if !ok || json.Unmarshal([]byte(payload), &got) != nil || json.Unmarshal([]byte(row["observation"]), &want) != nil {
				t.Fatalf("invalid anonymous observation: %q", result.Debug)
			}
			if !reflect.DeepEqual(want, got) {
				t.Fatalf("native=%s; Glade=%s", row["observation"], payload)
			}
		})
	}
}
