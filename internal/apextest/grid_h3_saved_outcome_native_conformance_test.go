package apextest

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/testreport"
)

// The original native collector recorded method outcomes from whole-class runs.
// A separate capture records the complete Administrator permission inventory.
func TestGridH3SavedOutcomeNativeConformanceAPIThrough54(t *testing.T) {
	runGridH3SavedOutcome(t, apexversion.Range{Until: 55})
}

func TestGridH3SavedOutcomeNativeConformanceAPI55To59(t *testing.T) {
	runGridH3SavedOutcome(t, apexversion.Range{Since: 55, Until: 60})
}

func TestGridH3SavedOutcomeNativeConformanceAPI60To64(t *testing.T) {
	runGridH3SavedOutcome(t, apexversion.Range{Since: 60, Until: 65})
}

func TestGridH3SavedOutcomeNativeConformanceAPI65AndLater(t *testing.T) {
	runGridH3SavedOutcome(t, apexversion.Range{Since: 65})
}

func runGridH3SavedOutcome(t *testing.T, versions apexversion.Range) {
	t.Helper()
	const dir = "testdata/conformance/grid_h3_open"
	const permissionProbe = "fixture-418450f2cfca9a7d1a7d"
	type selection struct{ class, method string }
	cases := map[string]selection{
		"remaining-dd7a0ff8aa8a375ec05a9c94": {"H3ProfileWindows62Test", "probe"},
		"remaining-f825734f2459b4ac0cd4bd13": {"H3ProfileWindows67Test", "probe"},
		permissionProbe:                      {"H3PermissionInventoryTest", "probe"},
		"permission-standard-user":           {"H3PermissionInventoryTest", "standardUser"},
	}
	rowsByAPI := make(map[string][][]string)
	var apis []string
	savedRows := 0
	anonymousInventories := make(map[string][]string)
	var savedInventories [][]string
	for _, row := range tier2NativeRows(t, filepath.Join(dir, "org.tsv")) {
		switch row[2] {
		case "anonymous":
			if row[0] == "permission-inline" {
				anonymousInventories[row[1]] = gridH3PermissionMarkers(row[5])
			}
			continue
		case "istest-inventory":
			savedInventories = append(savedInventories, row)
			continue
		case "istest":
		default:
			continue
		}
		api := row[1]
		if len(rowsByAPI[api]) == 0 {
			apis = append(apis, api)
		}
		rowsByAPI[api] = append(rowsByAPI[api], row)
		savedRows++
	}
	if savedRows != 65 || len(apis) != 19 {
		t.Fatalf("expected 65 saved-test captures across 19 APIs, got %d across %d", savedRows, len(apis))
	}
	if len(savedInventories) != 14 {
		t.Fatalf("expected 14 saved-test inventories, got %d", len(savedInventories))
	}
	wantByAPI := make(map[string][]string, len(savedInventories))
	for _, row := range savedInventories {
		api := row[1]
		hasOutcome := slices.ContainsFunc(rowsByAPI[api], func(outcome []string) bool {
			return outcome[0] == permissionProbe+"-v"+api
		})
		if row[0] != "permission-saved-test" || row[3] != "true" || row[4] != "Passed" ||
			row[5] != "permission-inline" || row[6] != api || len(anonymousInventories[api]) == 0 ||
			len(wantByAPI[api]) != 0 || !hasOutcome {
			t.Fatalf("invalid native saved inventory at API %s", api)
		}
		wantByAPI[api] = anonymousInventories[api]
	}
	for _, api := range apis {
		if _, ok := apexversion.Major(api); !ok {
			t.Fatalf("invalid captured source API %q", api)
		}
		if !versions.Allows(api) {
			continue
		}
		t.Run(api, func(t *testing.T) {
			root := gridH3ProjectAtAPI(t, dir, api)
			index := loadTestIndex(t, root)
			for _, row := range rowsByAPI[api] {
				t.Run(row[0], func(t *testing.T) {
					probe := strings.TrimSuffix(row[0], "-v"+api)
					selected, ok := cases[probe]
					if !ok || row[3] != "true" || row[4] != "Passed" || row[6] != api || row[7] != api {
						t.Fatal("invalid native saved-test capture or source API")
					}
					native := strings.Split(row[5], "; ")
					want := selected.method + "=Pass"
					found := false
					for _, outcome := range native {
						found = found || outcome == want
					}
					if !found {
						t.Fatalf("missing native %s outcome", want)
					}
					options := Options{
						SelectedClasses: []string{selected.class}, SelectedMethod: selected.method,
						NoDiskCache: true, Parallelism: 1,
					}
					var debug []string
					wantInventory := wantByAPI[api]
					checkInventory := probe == permissionProbe && len(wantInventory) > 0
					if checkInventory {
						options.debugSink = func(_, _ string, lines []string) { debug = append(debug, lines...) }
					}
					run := Run(index, options)
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
						t.Fatalf("expected one selected Apex method, got %+v", run.Summary())
					}
					got := run.Suites[0].Cases[0]
					if got.ClassName != selected.class || got.MethodName != selected.method ||
						got.Status != testreport.StatusPass || got.Problem != nil {
						t.Fatalf("Glade %s.%s status %s, native %s.%s status Pass",
							got.ClassName, got.MethodName, got.Status, selected.class, selected.method)
					}
					if checkInventory {
						assertGridH3PermissionMarkers(t, debug, wantInventory)
					}
				})
			}
		})
	}
}

func gridH3ProjectAtAPI(t *testing.T, dir, api string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(dir, "project"))); err != nil {
		t.Fatal(err)
	}
	components := filepath.Join(root, "force-app", "main", "default", "*", "*-meta.xml")
	metadata, err := filepath.Glob(components)
	if err != nil || len(metadata) != 6 {
		t.Fatalf("expected six captured components, got %d: %v", len(metadata), err)
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"),
		`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	version := regexp.MustCompile(`<apiVersion>[^<]+</apiVersion>`)
	for _, path := range metadata {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, path, version.ReplaceAllString(string(body), "<apiVersion>"+api+"</apiVersion>"))
	}
	return root
}
