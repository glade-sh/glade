package apextest

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// TestFlowToLabelResidualsNativeConformance replays the captured observations:
//   - after-save CreateAndUpdate Flows at Flow API 62.0 and 67.0 save a text variable
//     back to Html and Text fields on insert and update;
//   - an autolaunched Flow's Create Records writes $User.Id to a User lookup;
//   - aggregate queries project toLabel with grouped and ungrouped picklists.
//
// Each probe ends with assertEquals('SENTINEL', observed) so that the failure
// message carries the actual behavior.
func TestFlowToLabelResidualsNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/flow_tolabel_residuals"
	rows, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	native := map[string]map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 4 {
			t.Fatalf("malformed row %q", line)
		}
		if native[fields[0]] == nil {
			native[fields[0]] = map[string]string{}
		}
		key := fields[1] + "/" + fields[2]
		if _, exists := native[fields[0]][key]; exists {
			t.Fatalf("duplicate native row for API %s %s", fields[0], key)
		}
		native[fields[0]][key] = fields[3]
	}

	for _, api := range []string{"62.0", "67.0"} {
		if native[api] == nil {
			t.Fatalf("missing the archived API %s rows", api)
		}
	}
	apis := make([]string, 0, len(native))
	for api := range native {
		apis = append(apis, api)
	}
	sort.Strings(apis)
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
				t.Fatal(err)
			}
			probe := "CedarProbe" + strings.TrimSuffix(api, ".0")
			if api != "62.0" && api != "67.0" {
				dir := filepath.Join(root, "force-app", "main", "default", "classes")
				for _, suffix := range []string{".cls", ".cls-meta.xml", "Test.cls", "Test.cls-meta.xml"} {
					source := readFixtureFile(t, filepath.Join(dir, "CedarProbe67"+suffix))
					source = strings.NewReplacer("CedarProbe67", probe, "67.0", api).Replace(source)
					writeFile(t, filepath.Join(dir, probe+suffix), source)
				}
			}
			index := loadTestIndex(t, root)
			want := native[api]
			const marker = "Expected: SENTINEL, Actual: "
			check := func(t *testing.T, key, message string) {
				t.Helper()
				expected, ok := want[key]
				if !ok {
					t.Fatalf("no native row for %s", key)
				}
				_, observed, ok := strings.Cut(message, marker)
				if !ok {
					t.Fatalf("%s: want the sentinel assertion, got %s", key, message)
				}
				// The test API result trims trailing whitespace from the message.
				if got := strings.TrimRight(observed, " \n"); got != expected {
					t.Errorf("%s:\n got  %s\n want %s", key, got, expected)
				}
			}
			t.Run("istest", func(t *testing.T) {
				run := Run(index, Options{SelectedClasses: []string{probe + "Test"}, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 2 {
					t.Fatalf("expected two probe cases: %+v", run.Summary())
				}
				for _, observed := range run.Suites[0].Cases {
					t.Run(observed.MethodName, func(t *testing.T) {
						if observed.Problem == nil {
							t.Fatal("missing observation assertion")
						}
						check(t, "istest/"+observed.MethodName, observed.Problem.Message)
					})
				}
			})
			t.Run("anonymous", func(t *testing.T) {
				org := orgFromIndex(index)
				org.APIVersion = api
				assignCapturedPermissionSets(t, &org, configuredTestPermissionSets(t, root)...)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				for _, name := range []string{"anonymous1", "anonymous2"} {
					t.Run(name, func(t *testing.T) {
						source := readFixtureFile(t, filepath.Join(fixture, name+".apex"))
						program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
						if err != nil {
							t.Fatal(err)
						}
						_, err = runner.newMachine().Execute(program)
						var runtimeErr *vm.RuntimeError
						if !errors.As(err, &runtimeErr) || flowRefsExceptionType(runtimeErr.Type) != "System.AssertException" {
							t.Fatalf("missing observation assertion: %v", err)
						}
						check(t, "anonymous/"+name, runtimeErr.ExceptionMessage())
					})
				}
			})
		})
	}
}

// The source grid at 5c5dde830e4d1d12ff5f9bb42af1484f826b1e01 deployed
// the permission set without assigning it. Each capture line is from
// grid-retriage-int6/chunks/chunk-NN.jsonl in that revision.
func TestGroupedToLabelUnassignedNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/flow_tolabel_residuals"
	native := map[string]map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(fixture, "grouped_unassigned.tsv")) {
		native[row["api"]+"/"+row["class"]] = row
	}
	classes := []string{"CedarProbe62Test", "CedarProbe67Test"}
	for _, api := range nativeAPIs50Through68() {
		t.Run(api, func(t *testing.T) {
			root := copyNativeBehaviorProject(t, filepath.Join(fixture, "project"), api)
			if err := os.Remove(filepath.Join(root, "glade.yml")); err != nil {
				t.Fatal(err)
			}
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: classes, SelectedMethod: "grouped", NoDiskCache: true, Parallelism: 1,
			})
			seen := map[string]bool{}
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					row := native[api+"/"+c.ClassName]
					if row == nil || seen[c.ClassName] || c.MethodName != row["method"] ||
						string(c.Status) != row["status"] || c.Problem == nil ||
						c.Problem.Type != row["exception_type"] || c.Problem.ResultMessage() != row["message"] {
						t.Fatalf("%s.%s: got %s %+v, want %v", c.ClassName, c.MethodName, c.Status, c.Problem, row)
					}
					seen[c.ClassName] = true
				}
			}
			for _, class := range classes {
				if !seen[class] {
					t.Errorf("missing native comparison for %s", class)
				}
			}
		})
	}
}
