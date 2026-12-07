package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// Replay the four original probe classes at the source API of each capture.
// The version on the with-sharing companion determines the delete behavior.
func TestSharingDeleteVersionNativeConformance(t *testing.T) {
	family := filepath.Join("testdata", "conformance", "sharing_access_modes")
	byAPI := map[string]map[string]string{}
	rows := readNativeTSV(t, filepath.Join(family, "delete_sharing", "org.tsv"))
	// Four denial probes and a without-sharing control at every API.
	if len(rows) != 19*5 {
		t.Fatalf("incomplete native delete observations: %d", len(rows))
	}
	for _, row := range rows {
		api := row["api"]
		if byAPI[api] == nil {
			byAPI[api] = map[string]string{}
		}
		byAPI[api][row["method"]] = row["message"]
	}
	project := filepath.Join(family, "project")
	formatter := filepath.Join("force-app", "main", "default", "classes", "SamFmt.cls-meta.xml")
	originalFormatter, err := os.ReadFile(filepath.Join(project, formatter))
	if err != nil {
		t.Fatal(err)
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			want := byAPI[api]
			for _, method := range []string{"d2_del_W_def", "d2_del_W_sys", "d6_07_none_del_W_def", "d6_07_none_del_W_sys"} {
				if want[method] == "" {
					t.Fatalf("missing native delete observation for %s", method)
				}
			}
			if want["d2_del_Wo_sys"] == "" {
				t.Fatal("missing native without-sharing delete control")
			}
			root := copyNativeBehaviorProject(t, project, api)
			checkSharingDeleteOutcomes(t, root, want)

			// The direct captures used the saved API 67 formatter at every source API.
			if version != 67 {
				t.Run("original_formatter", func(t *testing.T) {
					writeFile(t, filepath.Join(root, formatter), string(originalFormatter))
					checkSharingDeleteOutcomes(t, root, want)
				})
			}
		})
	}
}

func checkSharingDeleteOutcomes(t *testing.T, root string, want map[string]string) {
	t.Helper()
	classes := []string{"SamProbe62", "SamProbe66", "SamProbe67", "SamProbe68"}
	index := loadTestIndex(t, root)
	opts := Options{SelectedClasses: classes, NoDiskCache: true, Parallelism: 1}
	var cases []TestCase
	for _, tc := range Discover(index, opts) {
		if _, ok := want[tc.MethodName]; ok {
			cases = append(cases, tc)
		}
	}
	run := RunCasesContext(t.Context(), index, opts, cases)
	observed := map[string]bool{}
	for _, suite := range run.Suites {
		for _, result := range suite.Cases {
			name := result.ClassName + "." + result.MethodName
			observed[name] = true
			if result.Status != testreport.StatusFail || result.Problem == nil || result.Problem.Type != "System.AssertException" || result.Problem.Message != want[result.MethodName] {
				t.Errorf("%s: got %s %+v, native %q", name, result.Status, result.Problem, want[result.MethodName])
			}
		}
	}
	for _, class := range classes {
		for method := range want {
			if !observed[class+"."+method] {
				t.Errorf("missing observation for %s.%s", class, method)
			}
		}
	}
}
