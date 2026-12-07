package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestG4ExternalCaseDMLAccessNativeConformance(t *testing.T) {
	const base = "testdata/conformance/community_case_dml/neighbor-g4-16"
	for _, row := range readNativeTSV(t, filepath.Join(base, "org.tsv")) {
		t.Run(row["api"], func(t *testing.T) {
			root := stageG4SharingProject(t, base, row["api"])
			index := loadTestIndex(t, root)
			class := "G4PortalRoutes" + strings.TrimSuffix(row["api"], ".0")
			run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 6 {
				t.Fatalf("expected six asserted observations: %+v", run.Summary())
			}
			observed := map[string]string{}
			for _, c := range run.Suites[0].Cases {
				if c.Problem == nil {
					t.Fatalf("expected asserted observation in %s", c.MethodName)
				}
				_, value, _ := strings.Cut(c.Problem.Message, "G4:")
				observed[c.MethodName] = value
			}
			for _, expected := range strings.Split(row["outcome"], "; ") {
				method, want, _ := strings.Cut(expected, "=")
				if got := observed[method]; got != want {
					t.Errorf("%s: Glade=%q native=%q", method, got, want)
				}
			}
		})
	}
}
