package apextest

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/automation"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testutil"
	"github.com/glade-sh/glade/internal/vm"
)

// The source Flow and Apex metadata for all four native projects is pinned to 62.0.
// Integer errors replaces four Flows in the parent project before deployment.
func flowVersionProject(t *testing.T, family, api string) string {
	t.Helper()
	root := t.TempDir()
	overlay := func(fixture string) {
		src := filepath.Join(fixture, "project")
		err := filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			rel, err := filepath.Rel(src, path)
			if err != nil {
				return err
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			body := string(raw)
			switch {
			case entry.Name() == "sfdx-project.json":
				body = strings.Replace(body, "\"62.0\"", fmt.Sprintf("%q", api), 1)
			case strings.HasSuffix(path, ".flow-meta.xml"), strings.HasSuffix(path, ".cls-meta.xml"):
				if strings.Count(body, "<apiVersion>62.0</apiVersion>") != 1 {
					t.Fatalf("unexpected fixture API in %s", path)
				}
				body = strings.Replace(body, "<apiVersion>62.0</apiVersion>", "<apiVersion>"+api+"</apiVersion>", 1)
			}
			writeFile(t, filepath.Join(root, rel), body)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if filepath.Base(family) == "integer_errors" {
		overlay(filepath.Dir(family))
	}
	overlay(family)
	return root
}

type flowVersionRow struct {
	outcome string
	value   any
}

func flowVersionAnonymousSource(t *testing.T, fixture, class string) map[string]string {
	t.Helper()
	source := map[string]string{}
	file, err := os.ReadFile(filepath.Join(fixture, "anonymous.apex"))
	if os.IsNotExist(err) && class == "FlowTextEmailProbeTest" {
		for _, row := range readNativeTSV(t, filepath.Join(fixture, "cases.tsv")) {
			id := row["id"]
			source[id] = "System.debug('OBS|" + id + "|'+JSON.serialize(FlowTextEmailProbe." + id + "()));"
		}
		return source
	}
	if err != nil {
		t.Fatal(err)
	}
	var prefix string
	for _, line := range strings.Split(strings.TrimSpace(string(file)), "\n") {
		if strings.HasPrefix(line, "Savepoint before=") {
			prefix = line + "\n"
			continue
		}
		_, payload, ok := strings.Cut(line, "'OBS|")
		id, _, found := strings.Cut(payload, "|'")
		if !ok || !found || source[id] != "" {
			t.Fatalf("invalid anonymous fixture line: %s", line)
		}
		source[id] = prefix + line
	}
	return source
}

func checkFlowDeploymentRejection(t *testing.T, raw []byte, api string, diagnostics []diagnostic.Diagnostic) {
	t.Helper()
	var result struct {
		API, Outcome string
		Failures     []struct{ ComponentType, FullName, Problem, ProblemType string }
	}
	if err := json.Unmarshal(raw, &result); err != nil || result.API != api || result.Outcome != "deploy-rejected" || len(result.Failures) == 0 {
		t.Fatal("invalid native deployment rejection")
	}
	type rejection struct{ file, message string }
	native := map[rejection]bool{}
	for _, failure := range result.Failures {
		if failure.Problem == "" || failure.FullName == "" || failure.ProblemType != "Error" {
			t.Fatalf("incomplete native rejection: %+v", failure)
		}
		extension := map[string]string{"Flow": ".flow-meta.xml", "ApexClass": ".cls", "PermissionSet": ".permissionset-meta.xml", "CustomObject": ".object-meta.xml"}[failure.ComponentType]
		if extension == "" {
			t.Fatalf("unrecognized rejected component: %s", failure.ComponentType)
		}
		native[rejection{failure.FullName + extension, failure.Problem}] = true
	}
	local := map[rejection]bool{}
	for _, item := range diagnostics {
		if item.Severity == diagnostic.Error {
			local[rejection{filepath.Base(item.File), nativeDiagnosticText(item)}] = true
		}
	}
	if !reflect.DeepEqual(native, local) {
		t.Fatalf("deployment errors at API %s: native=%v Glade=%v", api, native, local)
	}
}

func runVersionedFlowCaptures(t *testing.T, family, class string, count int) {
	t.Helper()
	fixture := filepath.Join("../dml/testdata/conformance", family)
	sources := flowVersionAnonymousSource(t, fixture, class)
	if len(sources) != count {
		t.Fatalf("anonymous case count=%d; want %d", len(sources), count)
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run("versioned/"+api, func(t *testing.T) {
			dir := filepath.Join(fixture, fmt.Sprintf("api%d", major))
			root := flowVersionProject(t, fixture, api)
			index := loadTestIndex(t, root)
			diagnostics := append([]diagnostic.Diagnostic{}, index.Diagnostics...)
			diagnostics = append(diagnostics, sema.Analyze(index).Diagnostics...)
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			versionDiagnostics := automation.FlowDeploymentDiagnostics(p, api)
			metadata, err := automation.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			diagnostics = append(diagnostics, metadata.Diagnostics...)
			observations := filepath.Join(dir, "observations.tsv")
			rejected, err := os.ReadFile(filepath.Join(dir, "deployment-rejection.json"))
			if err == nil {
				if _, err := os.Stat(observations); !os.IsNotExist(err) {
					t.Fatal("rejected deployment has runtime observations")
				}
				checkFlowDeploymentRejection(t, rejected, api, diagnostics)
				checkFlowDeploymentRejection(t, rejected, api, append(diagnostics, versionDiagnostics...))
				return
			}
			if !os.IsNotExist(err) {
				t.Fatal(err)
			}
			for _, d := range append(diagnostics, versionDiagnostics...) {
				if d.Severity == diagnostic.Error {
					t.Fatalf("native accepted project: %v", d)
				}
			}

			raw, err := testutil.ReadFlowCaptureObservations(fixture, api)
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
			if len(lines) != 1+2*count || lines[0] != "api\tcontext\tid\toutcome\tobservation" {
				t.Fatal("incomplete versioned Flow capture")
			}
			rows := map[string]flowVersionRow{}
			for _, line := range lines[1:] {
				f := strings.Split(line, "\t")
				if len(f) != 5 || f[0] != api || (f[1] != "anonymous" && f[1] != "istest") || sources[f[2]] == "" {
					t.Fatal("invalid version, context or case in Flow observation")
				}
				key := f[1] + "/" + f[2]
				if _, duplicate := rows[key]; duplicate {
					t.Fatalf("duplicate Flow observation: %s", key)
				}
				var value any
				if err := json.Unmarshal([]byte(f[4]), &value); err != nil {
					t.Fatal(err)
				}
				rows[key] = flowVersionRow{f[3], value}
			}

			cases := Discover(index, Options{SelectedClasses: []string{class}})
			if len(cases) != count {
				t.Fatalf("discovered %d tests; want %d", len(cases), count)
			}
			methods, methodErrors := compileTestMethodsForIndex(&index, cases)
			programs, programErrors := compileTestInvokePrograms(cases)
			org := capturedFixtureOrg(t, index, api)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			for _, tc := range cases {
				for _, context := range []string{"anonymous", "istest"} {
					key := context + "/" + tc.MethodName
					t.Run(key, func(t *testing.T) {
						want, ok := rows[key]
						if !ok {
							t.Fatalf("missing native case %s", key)
						}
						machine := runner.newMachine()
						var result vm.Result
						var runErr error
						if context == "anonymous" {
							source := sources[tc.MethodName]
							analysis := sema.AnalyzeAnonymous(index, source, api)
							program, compileErr := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
							if want.outcome == "compile-rejected" {
								problems := subscriberErrors(analysis.Diagnostics)
								if len(problems) == 0 && compileErr != nil {
									var syntax *vm.ApexSyntaxError
									if errors.As(compileErr, &syntax) && syntax.NativeMessage != "" {
										problems = append(problems, syntax.NativeMessage)
									} else {
										problems = append(problems, compileErr.Error())
									}
								}
								if len(problems) == 0 || problems[0] != want.value {
									t.Fatalf("native compile rejection=%v Glade=%v", want.value, problems)
								}
								return
							}
							if analysis.HasErrors() || compileErr != nil {
								t.Fatalf("native compiled; Glade=%v %v", analysis.Diagnostics, compileErr)
							}
							result, runErr = machine.Execute(program)
						} else {
							key := testCaseKey(tc)
							if methodErrors[key] != nil || programErrors[key] != nil {
								t.Fatalf("test compilation failed: %v %v", methodErrors[key], programErrors[key])
							}
							machine.EnableTestContext()
							if err := machine.RegisterMethod(methods[key]); err != nil {
								t.Fatal(err)
							}
							result, runErr = machine.ExecuteTestInClass(programs[key], tc.ClassName)
						}
						var runtimeErr *vm.RuntimeError
						switch want.outcome {
						case "runtime-exception":
							if !errors.As(runErr, &runtimeErr) || runtimeErr.Type+": "+runtimeErr.ExceptionMessage() != want.value {
								t.Fatalf("native exception=%v Glade=%v", want.value, runErr)
							}
						case "runtime":
							if context == "istest" {
								if !errors.As(runErr, &runtimeErr) || runtimeErr.Type != "System.AssertException" {
									t.Fatalf("named observation missing: %v", runErr)
								}
								flowValueBoundaryCompare(t, runtimeErr.ExceptionMessage(), want.value)
							} else {
								if runErr != nil {
									t.Fatal(runErr)
								}
								marker := "OBS|" + tc.MethodName + "|"
								var matches []string
								for _, line := range result.Debug {
									if value, found := strings.CutPrefix(line, marker); found {
										matches = append(matches, value)
									}
								}
								if len(matches) != 1 {
									t.Fatalf("expected exactly one anonymous observation, found %d", len(matches))
								}
								flowValueBoundaryCompare(t, "OBS|"+matches[0], want.value)
							}
						default:
							t.Fatalf("unexpected native outcome %q on %s", want.outcome, context)
						}
					})
				}
			}
		})
	}
}
