package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestAppointmentParentRoutesNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/standard_insert_validation/appointment-parent-routes"
	file, err := os.Open(filepath.Join(dir, "anonymous.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 5 {
		t.Fatalf("anonymous rows: %d, %v", len(rows), err)
	}
	source, err := os.ReadFile(filepath.Join(dir, "probe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for _, offset := range []int{1, 3} {
		api := rows[offset][0]
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			machine := runner.newMachine()
			machine.SetToolingExecuteAnonymous(true)
			program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil || len(result.Debug) != 1 {
				t.Fatalf("anonymous result: %v, %v", result.Debug, err)
			}
			payload, ok := strings.CutPrefix(result.Debug[0], "CAPTURE|")
			var got map[string]string
			if !ok || json.Unmarshal([]byte(payload), &got) != nil {
				t.Fatalf("missing observations: %v", result.Debug)
			}
			for _, row := range rows[offset : offset+2] {
				var want map[string]string
				if err := json.Unmarshal([]byte(row[2]), &want); err != nil {
					t.Fatal(err)
				}
				prefix := "default_"
				if row[1] == "anonymous user mode" {
					prefix = "user_"
				}
				for key, expected := range want {
					if value := got[prefix+key]; value != expected {
						t.Errorf("%s %s: Glade %q, native %q", row[1], key, value, expected)
					}
				}
			}
		})
	}
}
