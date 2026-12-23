package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE anonymous SYSTEM_MODE is denied before or after the query is checked, by method
// internal/apextest/testdata/conformance/anonymous_system_mode/org.tsv anonymous 50.0 58.0 66.0 67.0 68.0
func TestAnonymousSystemModeNativeConformance(t *testing.T) {
	type step struct{ name, call, want string }
	steps := map[string]map[string][]step{}
	for _, row := range readNativeTSV(t, "testdata/conformance/anonymous_system_mode/org.tsv") {
		method, _, _ := strings.Cut(row["case"], "_")
		for _, api := range strings.Fields(row["api"]) {
			if steps[api] == nil {
				steps[api] = map[string][]step{}
			}
			steps[api][method] = append(steps[api][method], step{row["case"], row["call"], row["observed"] + "~" + row["queries"]})
		}
	}
	for api, methods := range steps {
		runConformanceSubtestParallel(t, api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			index := loadTestIndex(t, root)
			for method, steps := range methods {
				t.Run(method, func(t *testing.T) {
					// Each method starts a transaction of its own, as in the capture.
					org := orgFromIndex(index)
					runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
					var source strings.Builder
					source.WriteString("Integer before;\n")
					for i, step := range steps {
						fmt.Fprintf(&source, "before = Limits.getQueries(); String seen%d; try { Object o = %s; seen%d = 'OK'; } catch (Exception e) { seen%d = e.getTypeName() + '~' + e.getMessage().replace('\\n', '/').left(150); }\n", i, step.call, i, i)
						fmt.Fprintf(&source, "System.debug('OBS|' + seen%d + '~' + (Limits.getQueries() - before));\n", i)
					}
					program, err := vm.CompileAnonymousWithOptions(source.String(), vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					machine := runner.newMachine()
					machine.SetToolingExecuteAnonymous(true)
					result, err := machine.Execute(program)
					if err != nil {
						t.Fatal(err)
					}
					var seen []string
					for _, line := range result.Debug {
						if _, text, ok := strings.Cut(line, "OBS|"); ok {
							seen = append(seen, text)
						}
					}
					if len(seen) != len(steps) {
						t.Fatalf("observations = %d, want %d", len(seen), len(steps))
					}
					for i, step := range steps {
						want := step.want
						if step.want[len(step.want)-1] == '~' {
							// The search case did not record the query count.
							seen[i] = seen[i][:strings.LastIndexByte(seen[i], '~')+1]
						}
						if seen[i] != want {
							t.Errorf("%s@%s %s\nnative = %s\n glade = %s", step.name, api, step.call, want, seen[i])
						}
					}
				})
			}
		})
	}
}
