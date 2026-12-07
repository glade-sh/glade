package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestAdminPartialInsertAfterAssignmentNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/standard_custom_field_admin"
	rows := accountCaptureNativeRows(t, filepath.Join(fixture, "partial_insert"))
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			copyTree(t, filepath.Join(fixture, "project"), root, api)
			// copyTree versions the project and the API 67 class. Version
			// the API 62 companion too, as in the native grid.
			writeFile(t, filepath.Join(root, "force-app/main/default/classes/FlsTest62.cls-meta.xml"), gapClassMeta(api))
			index := loadTestIndex(t, root)
			want := make(map[string]string)
			for _, row := range rows[api]["apex-test"] {
				want[row[0]] = row[1]
			}
			if len(want) != 6 {
				t.Fatalf("expected four assignment and two control assertions, got %d", len(want))
			}
			run := Run(index, Options{Filter: ".pA_dbif,.pB_dbif,FlsTest62.aA_dbif,FlsTest62.aB_dbif", Parallelism: 1, NoDiskCache: true})
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					id := result.ClassName + "." + result.MethodName
					message, ok := want[id]
					if !ok {
						t.Fatalf("unexpected or repeated test result for %s", id)
					}
					delete(want, id)
					t.Run(id, func(t *testing.T) {
						if result.Status != testreport.StatusFail || result.Problem == nil || result.Problem.Type != "System.AssertException" || result.Problem.Message != message {
							t.Fatalf("native assertion %q, Glade %s %+v", message, result.Status, result.Problem)
						}
					})
				}
			}
			if len(want) != 0 {
				t.Fatalf("missing test results for %v", want)
			}
		})
	}
}
