package apextest

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// Replays the captured source/transport matrix through anonymous execution,
// the named-test runner, and the local UI adapters that share the VM query path.
// The adapter checks are local route consistency, not native browser captures.
func TestRestrictedPicklistSourceVersionNativeConformance(t *testing.T) {
	const fixture = "../soql/testdata/restricted_picklist_null_order/source_policy"
	raw, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	observations := map[string][]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		cells := strings.Split(line, "\t")
		if len(cells) != 5 {
			t.Fatal(line)
		}
		key := strings.Join(cells[:3], "/")
		observations[key] = append(observations[key], cells[3]+":"+cells[4])
	}
	observation := func(key string) (string, bool) {
		t.Helper()
		rows := observations[key]
		if len(rows) == 1 {
			message, found := strings.CutPrefix(rows[0], "-:RUNTIME_ERROR: ")
			if found && message != "" {
				return message, true
			}
		}
		if len(rows) != 6 {
			t.Fatalf("org.tsv %s: expected six clauses or one exception, got %v", key, rows)
		}
		return strings.Join(rows, "|"), false
	}
	for version := 50; version <= 68; version++ {
		major := fmt.Sprint(version)
		source := major + ".0"
		t.Run(source, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
			err := filepath.WalkDir(filepath.Join(fixture, "force-app"), func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() {
					return nil
				}
				rel, err := filepath.Rel(fixture, path)
				if err != nil {
					return err
				}
				raw, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				// The original project has literal sources at 63 through 66.
				// For the other sources the native capture retargets the 63 pair.
				if (version < 63 || version > 66) && strings.Contains(filepath.Base(rel), "63.cls") {
					rel = strings.ReplaceAll(rel, "63.cls", major+".cls")
					raw = []byte(strings.ReplaceAll(string(raw), "63", major))
				}
				writeFile(t, filepath.Join(root, rel), string(raw))
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			index := loadTestIndex(t, root)
			class := "OrderingSource" + major
			transports := []string{source}
			if source != "67.0" {
				transports = append(transports, "67.0")
			}
			for _, transport := range transports {
				want, rejected := observation(source + "/" + transport + "/anonymous")
				t.Run("anonymous/"+transport, func(t *testing.T) {
					org := capturedFixtureOrg(t, index, transport)
					runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
					program, err := vm.CompileAnonymousWithOptions("System.debug("+class+".run());", vm.CompileOptions{APIVersion: transport})
					if err != nil {
						t.Fatal(err)
					}
					result, err := runner.execute(program)
					if rejected {
						if err == nil {
							t.Fatalf("org.tsv: expected %s, got %v", want, result.Debug)
						}
						p := problemFromError(err, TestCase{})
						if got := p.Type + ": " + p.ResultMessage(); got != want {
							t.Fatalf("org.tsv: native %q, local %q", want, got)
						}
						return
					}
					if err != nil {
						t.Fatal(err)
					}
					if got := strings.Join(result.Debug, "\n"); !strings.Contains(got, want) {
						t.Fatalf("got %s, want %s", got, want)
					}
				})
			}
			want, rejected := observation(source + "/" + source + "/istest")
			// Keep the mixed-version runner check and replay the native transport
			// when the project runner supports it as a REST context.
			runnerTransports := []string{"67.0"}
			if source != "67.0" && storage.IsSupportedRESTAPIVersion(source) {
				runnerTransports = append(runnerTransports, source)
			}
			for _, transport := range runnerTransports {
				t.Run("runner/"+transport, func(t *testing.T) {
					run := Run(index, Options{SelectedClasses: []string{"OrderingTest" + major}, RuntimeRESTAPIVersion: transport, NoDiskCache: true, Parallelism: 1})
					if summary := run.Summary(); summary.Total != 1 || summary.Failed != 1 {
						t.Fatalf("expected one failed probe, got %+v", summary)
					}
					if rejected {
						p := run.Suites[0].Cases[0].Problem
						if p == nil || p.Type+": "+p.ResultMessage() != want {
							t.Fatalf("org.tsv: native %q, local %+v", want, p)
						}
						return
					}
					if problem := firstRunProblem(run); !strings.Contains(problem, want) {
						t.Fatalf("native %s, local %s", want, problem)
					}
				})
			}
			for _, route := range []string{"lwc", "vf"} {
				t.Run(route, func(t *testing.T) {
					org := capturedFixtureOrg(t, index, "67.0")
					runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
					machine := runner.newMachine()
					program, err := vm.CompileAnonymousWithOptions("return "+class+".run();", vm.CompileOptions{APIVersion: "67.0"})
					if err != nil {
						t.Fatal(err)
					}
					host := vm.Class{Name: "OrderingHost", Methods: map[string]vm.Method{
						"lwc": {Name: "OrderingHost.lwc", ClassName: "OrderingHost", APIVersion: "67.0", ReturnType: "String", IsStatic: true, Modifiers: []string{"public", "AuraEnabled"}, Program: program},
						"vf":  {Name: "OrderingHost.vf", ClassName: "OrderingHost", APIVersion: "67.0", ReturnType: "String", Modifiers: []string{"public"}, Program: program},
					}}
					if err := machine.RegisterClass(host); err != nil {
						t.Fatal(err)
					}
					var result vm.UIInvocationResult
					if route == "lwc" {
						result, err = machine.InvokeLWCMethod("OrderingHost", "lwc", nil)
					} else {
						result, err = machine.InvokeVisualforceAction("OrderingHost", "vf", "/apex/OrderingHost", nil)
					}
					if rejected {
						if err != nil || result.Success || result.Error == nil {
							t.Fatalf("native %q, local %+v, error %v", want, result, err)
						}
						got := result.Error.ExceptionTypeName() + ": " + strings.TrimRight(result.Error.Message, " ")
						if got != want {
							t.Fatalf("native %q, local %q", want, got)
						}
						return
					}
					if err != nil || !result.Success || fmt.Sprint(result.ReturnValue) != want {
						t.Fatalf("native %s, local %+v, error %v", want, result, err)
					}
				})
			}
		})
	}
}
