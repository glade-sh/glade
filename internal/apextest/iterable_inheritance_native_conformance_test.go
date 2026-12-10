package apextest

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestIterableInheritanceNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "iterable_inheritance", "TraversalShapesTest")
}

// Replay the retained source against each independently captured API and route.
func runInnerTypeNativeConformance(t *testing.T, family, class string, apiVersions ...string) {
	runInnerTypeNativeConformanceWithComparison(t, family, class, func(t *testing.T, got, want any) {
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("native=%v; Glade=%v", want, got)
		}
	}, apiVersions...)
}

func runInnerTypeNativeConformanceWithComparison(t *testing.T, family, class string, compare func(*testing.T, any, any), apiVersions ...string) {
	runInnerTypeNativeRoutes(t, family, class, []string{"anonymous", "isTest"}, compare, apiVersions...)
}

// Native runtime replays set the saved Apex version independently of the
// deployment manifest. Use the fixture baseline to admit metadata properties
// that the API 50 manifest cannot express.
func nativeRuntimeReplayManifestAPI(api string) string {
	if api == "50.0" {
		return "62.0"
	}
	return api
}

func runInnerTypeNativeRoutes(t *testing.T, family, class string, routes []string, compare func(*testing.T, any, any), apiVersions ...string) {
	t.Helper()
	runInnerTypeNativeRoutesParts(t, family, class, false, routes, compare, apiVersions...)
}

// runInnerTypeNativeRoutesParts is runInnerTypeNativeRoutes for a family whose
// named-class observation exceeds the 4000 character assertion message limit.
// With multiPart every test method of class transports one JSON object and the
// objects merge into the single observation the org.tsv row records.
func runInnerTypeNativeRoutesParts(t *testing.T, family, class string, multiPart bool, routes []string, compare func(*testing.T, any, any), apiVersions ...string) {
	t.Helper()
	runInnerTypeNativeMatrix(t, (*testing.T).Run, family, class, multiPart, routes, compare, apiVersions, nil)
}

// Validate every captured API and route before selecting the replay set.
func runInnerTypeNativeMatrix(t *testing.T, runRow func(*testing.T, string, func(*testing.T)) bool, family, class string, multiPart bool, routes []string, compare func(*testing.T, any, any), apiVersions, replayAPIs []string) {
	t.Helper()
	runInnerTypeNativeMatrixReplay(t, runRow, family, family, class, multiPart, routes, compare, nil, apiVersions, replayAPIs)
}

func runInnerTypeNativeMatrixWithProject(t *testing.T, runRow func(*testing.T, string, func(*testing.T)) bool, family, class string, multiPart bool, routes []string, compare func(*testing.T, any, any), configureProject func(*testing.T, string, string), apiVersions ...string) {
	t.Helper()
	runInnerTypeNativeMatrixReplay(t, runRow, family, family, class, multiPart, routes, compare, configureProject, apiVersions, nil)
}

// A nil replayAPIs replays every validated API.
func runInnerTypeNativeMatrixReplay(t *testing.T, runRow func(*testing.T, string, func(*testing.T)) bool, family, captureFamily, class string, multiPart bool, routes []string, compare func(*testing.T, any, any), configureProject func(*testing.T, string, string), apiVersions, replayAPIs []string) {
	t.Helper()
	if compare == nil {
		compare = func(t *testing.T, got, want any) {
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("native=%v; Glade=%v", want, got)
			}
		}
	}
	if len(apiVersions) == 0 {
		apiVersions = []string{"62.0", "67.0", "68.0"}
	}
	dir := filepath.Join("testdata", "conformance", family)
	oracle := filepath.Join("testdata", "conformance", captureFamily, "org.tsv")
	f, err := os.Open(oracle)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 || strings.Join(rows[0], ",") != "source_api,route,observation" {
		t.Fatal("incomplete native matrix")
	}
	seen := map[string]bool{}
	for i, row := range rows[1:] {
		api, route := row[0], row[1]
		key := api + "/" + route
		if seen[key] || !slices.Contains(apiVersions, api) || (route != "anonymous" && route != "isTest") {
			t.Fatalf("invalid native cell %s", key)
		}
		seen[key] = true
		if !slices.Contains(routes, route) || (replayAPIs != nil && !slices.Contains(replayAPIs, api)) {
			continue
		}
		runRow(t, key, func(t *testing.T) {
			t.Logf("NATIVE %s internal/apextest/%s:%d %s %s", family, oracle, i+2, route, api)
			root := t.TempDir()
			project := filepath.Join(dir, "project")
			err := filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				name, err := filepath.Rel(project, path)
				if err != nil {
					return err
				}
				version := api
				if name == "sfdx-project.json" {
					version = nativeRuntimeReplayManifestAPI(api)
				}
				writeFile(t, filepath.Join(root, name), strings.ReplaceAll(string(body), "62.0", version))
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if configureProject != nil {
				configureProject(t, root, api)
			}
			// Families whose ORG-RUN.txt records `sf org assign permset` ran as an
			// administrator holding those sets (case196 API 67 admin FLS).
			replayRecordedPermissionSetAssignments(t, dir, root, "force-app/main/default/permissionsets")
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native source compiled; Glade diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			var want any
			if err := json.Unmarshal([]byte(row[2]), &want); err != nil {
				t.Fatalf("invalid native observation: %v", err)
			}
			wantFault, _ := want.(map[string]any)
			faultType, _ := wantFault["exceptionType"].(string)
			observed := ""
			if route == "anonymous" {
				source, err := os.ReadFile(filepath.Join(dir, "anonymous.apex"))
				if err != nil {
					t.Fatal(err)
				}
				analysis := sema.AnalyzeAnonymous(index, string(source), api)
				program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
				if analysis.HasErrors() || err != nil {
					t.Fatalf("native anonymous compiled; diagnostics=%v compile=%v", analysis.Diagnostics, err)
				}
				org := orgFromIndex(index)
				org.APIVersion = api
				applyConformanceScratchCountry(t, &org, root)
				if names := configuredTestPermissionSets(t, root); len(names) > 0 {
					assignCapturedPermissionSets(t, &org, names...)
				}
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				triggers, failures := compileProjectTriggers(index)
				if len(failures) != 0 {
					t.Fatal(failures)
				}
				for _, trigger := range triggers {
					if err := runner.base.RegisterTrigger(trigger); err != nil {
						t.Fatal(err)
					}
				}
				result, err := runner.execute(program, func(machine *vm.VM) {
					for _, page := range index.VisualforcePageNames {
						machine.RegisterPageReference(page)
					}
				})
				if faultType != "" {
					var fault *vm.RuntimeError
					if !errors.As(err, &fault) {
						t.Fatalf("native=%v; Glade error=%v", want, err)
					}
					compare(t, map[string]any{"exceptionType": userModeInaccessibleExceptionType(fault.Type), "message": fault.ExceptionMessage()}, want)
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				for _, line := range result.Debug {
					if at := strings.Index(line, "OBS|"); at >= 0 {
						if observed != "" {
							t.Fatal("duplicate observation")
						}
						observed = line[at+len("OBS|"):]
					}
				}
			} else {
				method := "observe"
				if multiPart {
					method = ""
				}
				run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) < 1 || (!multiPart && len(run.Suites[0].Cases) != 1) {
					t.Fatalf("expected one observation: %+v", run.Summary())
				}
				if faultType != "" {
					result := run.Suites[0].Cases[0]
					if result.Problem == nil {
						t.Fatalf("native=%v; Glade has no exception", want)
					}
					compare(t, map[string]any{"exceptionType": userModeInaccessibleExceptionType(result.Problem.Type), "message": result.Problem.Message}, want)
					return
				}
				merged := map[string]any{}
				for _, result := range run.Suites[0].Cases {
					if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
						t.Fatalf("missing assertion transport: %+v; problem: %+v", result, result.Problem)
					}
					_, part, _ := strings.Cut(result.Problem.Message, "OBS|")
					if !multiPart {
						observed = part
						continue
					}
					var decoded map[string]any
					if err := json.Unmarshal([]byte(part), &decoded); err != nil {
						t.Fatalf("invalid observation part: %q", part)
					}
					for key, value := range decoded {
						merged[key] = value
					}
				}
				if multiPart {
					encoded, err := json.Marshal(merged)
					if err != nil {
						t.Fatal(err)
					}
					observed = string(encoded)
				}
			}
			var got any
			if json.Unmarshal([]byte(observed), &got) != nil {
				t.Fatalf("invalid observation: %q", observed)
			}
			compare(t, got, want)
		})
	}
	for _, api := range apiVersions {
		for _, route := range routes {
			if key := api + "/" + route; !seen[key] {
				t.Fatalf("missing native cell %s", key)
			}
		}
	}
}
