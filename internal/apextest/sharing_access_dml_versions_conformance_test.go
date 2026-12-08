package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// Replay the captured methods with the DML statement (or Database call) and its
// sharing helper saved at the same source API as the native capture.
func TestSharingAccessDMLVersionsNativeConformance(t *testing.T) {
	const fixtures = "testdata/conformance"
	rows := readReleaseGateTSV(t, fixtures+"/sharing_access_dml_versions/org.tsv", "api,method,observation")
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			copyTreePlain(t, fixtures+"/sharing_access_modes/project", root)
			const classes = "force-app/main/default/classes"
			dest := filepath.Join(root, classes)
			copyTreePlain(t, filepath.Join(fixtures, "sharing_access_follow/project", classes, "SamFollow62.cls"), filepath.Join(dest, "SamFollow62.cls"))
			copyTreePlain(t, "testdata/sharing_access_neighbors/classes/SamNeighbor54.cls", filepath.Join(dest, "SamNeighbor54.cls"))
			for _, class := range []string{"SamProbe62", "SamShW62", "SamShWo62", "SamFollow62", "SamNeighbor54"} {
				writeFile(t, filepath.Join(dest, class+".cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}

			want := map[string]string{}
			for _, row := range rows {
				if row[0] == api {
					want[row[1]] = "Assertion Failed: RESULT => " + row[2]
				}
			}
			count := 22
			switch major {
			case 54, 58, 61, 67:
				count += 2 // Direct statement controls from SamNeighbor54.
			}
			if len(want) != count {
				t.Fatalf("got %d native methods, want %d", len(want), count)
			}
			index := loadTestIndex(t, root)
			opts := Options{SelectedClasses: []string{"SamProbe62", "SamFollow62", "SamNeighbor54"}, NoDiskCache: true, Parallelism: 1}
			var cases []TestCase
			for _, c := range Discover(index, opts) {
				if _, captured := want[c.MethodName]; captured {
					cases = append(cases, c)
				}
			}
			run := RunCasesContext(t.Context(), index, opts, cases)
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					message, ok := want[c.MethodName]
					if !ok || c.Status != testreport.StatusFail || c.Problem == nil || c.Problem.Type != "System.AssertException" || c.Problem.Message != message {
						t.Errorf("%s.%s: want %q, got %s %+v", c.ClassName, c.MethodName, message, c.Status, c.Problem)
					}
					delete(want, c.MethodName)
				}
			}
			if len(want) != 0 {
				t.Fatalf("missing results for %v", want)
			}
		})
	}
}
