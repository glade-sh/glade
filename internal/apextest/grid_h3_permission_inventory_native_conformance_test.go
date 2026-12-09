package apextest

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestGridH3SavedPermissionInventoryNativeConformance(t *testing.T) {
	testGridH3SavedPermissionInventory(t, false)
}

func TestGridH3SavedPermissionInventoryNativeConformanceFromAPI60(t *testing.T) {
	testGridH3SavedPermissionInventory(t, true)
}

func testGridH3SavedPermissionInventory(t *testing.T, fromAPI60 bool) {
	const dir = "testdata/conformance"
	classes := tier2ProbeClasses(t, filepath.Join(dir, "profile_permissions_system_administrator", "grid_api67"))
	rows := tier2NativeRows(t, filepath.Join(dir, "grid_h3_open", "permission-r5.tsv"))
	if len(rows) != 14 {
		t.Fatalf("expected 14 original saved-test captures, got %d", len(rows))
	}
	for _, row := range rows {
		api, err := strconv.ParseFloat(row[0], 64)
		if err != nil {
			t.Fatal(err)
		}
		if (api >= 60) != fromAPI60 {
			continue
		}
		runConformanceSubtestParallel(t, row[0], func(t *testing.T) {
			got, problem := runTier2SavedProbe(t, row[0], classes, "VersionProbe4f6d57e5c44d", "probe")
			if problem != nil {
				t.Fatalf("native probe passed, Glade returned %s", problem.Type)
			}
			if !slices.Equal(got, row[1:]) {
				t.Fatalf("native R5 inventory differs from Glade at API %s", row[0])
			}
		})
	}
}

func TestGridH3PermissionControlsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/grid_h3_open"
	rowsByAPI := make(map[string][][]string)
	var apis []string
	for _, row := range tier2NativeRows(t, filepath.Join(dir, "org.tsv")) {
		if row[2] != "anonymous" {
			continue
		}
		api := row[1]
		if len(rowsByAPI[api]) == 0 {
			apis = append(apis, api)
		}
		rowsByAPI[api] = append(rowsByAPI[api], row)
	}
	if len(apis) != 14 {
		t.Fatalf("expected permission controls at 14 APIs, got %d", len(apis))
	}
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			root := gridH3ProjectAtAPI(t, dir, api)
			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			org.APIVersion = api
			runtime := CompileProjectRuntimeForRequest(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
			if len(rowsByAPI[api]) != 3 {
				t.Fatalf("expected three permission control routes, got %d", len(rowsByAPI[api]))
			}
			for _, row := range rowsByAPI[api] {
				t.Run(row[0], func(t *testing.T) {
					classAPI := "n/a"
					if row[0] == "permission-saved" {
						classAPI = api
					}
					if row[3] != "True" || row[4] != "True" || row[6] != classAPI || row[7] != api {
						t.Fatal("invalid native permission capture or source API")
					}
					body, err := os.ReadFile(filepath.Join(root, "anonymous", row[0]+".apex"))
					if err != nil {
						t.Fatal(err)
					}
					program, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal("native control compiled, Glade failed compilation")
					}
					result, err := runner.execute(program, func(machine *vm.VM) {
						machine.SetToolingExecuteAnonymous(true)
					})
					if err != nil {
						t.Fatal("native control passed, Glade returned a runtime error")
					}
					assertGridH3PermissionMarkers(t, result.Debug, gridH3PermissionMarkers(row[5]))
				})
			}
		})
	}
}

func gridH3PermissionMarkers(outcome string) []string {
	return strings.Split(strings.ReplaceAll(outcome, "&#124;", "|"), ";")
}

func assertGridH3PermissionMarkers(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("Glade emitted %d markers, native emitted %d", len(got), len(want))
	}
	for i, marker := range want {
		if got[i] != marker {
			t.Fatalf("marker %d: Glade %q, native %q", i+1, got[i], marker)
		}
	}
}
