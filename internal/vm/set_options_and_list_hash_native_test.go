package vm_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestVMQueryOptionsBindMatchesNativeErrorAndAccounting(t *testing.T) {
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	dir := filepath.Join("..", "apextest", "testdata", "conformance", "api68_native", "queryoptions")
	native := readVMNativeCoverageFile(t, filepath.Join(dir, "org.tsv"))
	for _, api := range []string{"67", "68"} {
		for _, tc := range []struct {
			id, suffix string
			queries    int
		}{
			{"QO-NULL", "5", 0},
			{"QO-SETOPTIONS", "23", 1},
		} {
			id := tc.id + "-" + api
			t.Run(id, func(t *testing.T) {
				var want string
				for _, line := range strings.Split(native, "\n") {
					row := strings.Split(line, "\t")
					if row[0] == id {
						if len(row) < 6 || row[1] != api+".0" || row[2] != "anonymous" || row[3] != "true" || row[4] != "true" {
							t.Fatalf("invalid native observation for %s", id)
						}
						outcome, limits, found := strings.Cut(row[5], " [LIMITS ")
						if !found || !strings.HasPrefix(limits, fmt.Sprintf("soql=%d/100,", tc.queries)) {
							t.Fatalf("native SOQL accounting differs for %s", id)
						}
						want = outcome
					}
				}
				if want == "" {
					t.Fatalf("missing native row %s", id)
				}
				root := filepath.Join(dir, "src", "v"+api)
				class := filepath.Join(root, "force-app", "main", "default", "classes", "CapQ"+tc.suffix+api+".cls")
				index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api + ".0", ApexFiles: []string{class}}, schema.Schema{})
				org := storage.NewOrgState()
				org.APIVersion = api + ".0"
				storage.EnsureStandardObject(&org, "Account")
				account := org.Objects["Account"]
				const accountID storage.ID = "001000000000001"
				account.Records = map[storage.ID]storage.Record{
					accountID: {ID: accountID, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Options probe")}},
				}
				org.Objects["Account"] = account
				source := readVMNativeCoverageFile(t, filepath.Join(dir, "snippets", "q"+tc.suffix+api+".apex"))
				result := executeVMNativeCoverageSource(t, index, &org, source, api+".0")
				if got := strings.Join(result.Debug, ";"); got != want || result.Limits.Queries != tc.queries {
					t.Fatalf("native observation %q with %d queries, got %q with %d queries", want, tc.queries, got, result.Limits.Queries)
				}
			})
		}
	}
}

func TestVMCompositeListKeyUsesNativeHashDispatch(t *testing.T) {
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	dir := filepath.Join("..", "apextest", "testdata", "conformance", "system_hash", "r3g5-35")
	native := readVMNativeCoverageFile(t, filepath.Join(dir, "org.tsv"))
	source := readVMNativeCoverageFile(t, filepath.Join(dir, "dispatch.apex"))
	files := []string{filepath.Join(dir, "G5ReedHash.cls"), filepath.Join(dir, "G5ThornHash.cls")}
	for _, api := range []string{"50.0", "51.0"} {
		t.Run(api, func(t *testing.T) {
			var want string
			for _, line := range strings.Split(native, "\n") {
				row := strings.Split(line, "\t")
				if len(row) == 9 && row[0] == "r3g5_35_dispatch_anonymous" && row[1] == api && row[2] == "anonymous" && row[3] == "true" && row[4] == "true" {
					want = row[5]
				}
			}
			if want == "" {
				t.Fatal("missing native hash dispatch result")
			}
			index := typesys.Build(project.Project{Root: dir, SourceAPIVersion: api, ApexFiles: files}, schema.Schema{})
			org := storage.NewOrgState()
			org.APIVersion = api
			result := executeVMNativeCoverageSource(t, index, &org, source, api)
			if got := result.Vars["observed"]; got.Kind != vm.ValueString || got.Text != want {
				t.Fatalf("native hash dispatch %q, got %v", want, got)
			}
		})
	}
}

func executeVMNativeCoverageSource(t *testing.T, index typesys.Index, org *storage.OrgState, source, api string) vm.Result {
	t.Helper()
	if index.HasErrors() {
		t.Fatalf("native source compiled, local index rejected it: %v", index.Diagnostics)
	}
	machine := vm.New(nil)
	machine.SetOrg(org)
	machine.SetToolingExecuteAnonymous(true)
	machine.SetLimitMode(vm.LimitModeStrict)
	if err := apextest.RegisterProjectRuntime(machine, index); err != nil {
		t.Fatal(err)
	}
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func readVMNativeCoverageFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// query-options-exception-name/org.tsv captures the exception type and full
// message of this saved test on each side of the API 68 boundary.
func TestVMQueryOptionsExplicitNamespaceVersionBoundary(t *testing.T) {
	const class = "OracleQueryOptions"
	source := readVMNativeCoverageFile(t, filepath.Join("..", "apextest", "testdata", "conformance", "query-options-exception-name", class+".cls"))
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	for _, tc := range []struct {
		api, exception, message string
	}{
		{"67.0", "System.QueryException", "SET OPTIONS key EXPLICITNAMESPACE requires version [intV=264.0,extV=68.0,Winter '27]"},
		{"68.0", "System.AssertException", "Assertion Failed: QUERY_OPTIONS_ROWS|0"},
	} {
		t.Run(tc.api, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, class+".cls")
			if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
				t.Fatal(err)
			}
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: tc.api, ApexFiles: []string{path}}, schema.Schema{})
			run := apextest.Run(index, apextest.Options{
				NoDiskCache: true, Parallelism: 1, SelectedClasses: []string{class}, SelectedMethod: "probe",
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one native test result, got %+v", run)
			}
			result := run.Suites[0].Cases[0]
			if result.MethodName != "probe" || string(result.Status) != "fail" || result.Problem == nil {
				t.Fatalf("expected the captured probe failure, got %+v", result)
			}
			if result.Problem.Type != tc.exception || result.Problem.ResultMessage() != tc.message {
				t.Errorf("native exception %s: %s, got %s: %s", tc.exception, tc.message, result.Problem.Type, result.Problem.ResultMessage())
			}
		})
	}
}
