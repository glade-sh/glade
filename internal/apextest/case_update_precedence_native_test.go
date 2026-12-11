package apextest

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Each source version compares object permission, field permission, the owner's update
// and the two hidden-record updates with the observations of that exact native route.
func TestCaseUpdatePrecedenceNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/g2p_casedml"
	const oracle = fixture + "/org.tsv"
	rows := readNativeTSV(t, oracle)
	caseID := regexp.MustCompile(`\b500[A-Za-z0-9]{12}(?:[A-Za-z0-9]{3})?\b`)
	if len(rows) != 19*3 {
		t.Fatalf("native observations = %d, want 57", len(rows))
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		for _, edition := range []string{"Enterprise", "Developer"} {
			t.Run(api+"/"+edition, func(t *testing.T) {
				root := t.TempDir()
				copyTree(t, filepath.Join(fixture, "project"), root, api)
				shape := filepath.Join(fixture, strings.ToLower(edition))
				copyTree(t, filepath.Join(shape, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"), api)
				copyTree(t, filepath.Join(shape, "Case.object-meta.xml"), filepath.Join(root, "force-app/main/default/objects/Case/Case.object-meta.xml"), api)
				index := loadTestIndex(t, root)
				expectedMethods := map[string]bool{"standard": true, "restricted": true}
				if edition == "Developer" {
					expectedMethods = map[string]bool{"communityPlus": true}
				}
				for i, row := range rows {
					if row["api"] != api || row["edition"] != edition {
						continue
					}
					method := row["case"]
					if row["route"] != "istest" || !expectedMethods[method] {
						t.Fatalf("unexpected native row %d: %v", i+2, row)
					}
					delete(expectedMethods, method)
					t.Run(method, func(t *testing.T) {
						t.Logf("NATIVE %s Case update %s:%d istest %s", method, oracle, i+2, api)
						run := Run(index, Options{SelectedClasses: []string{"G2DmlProbe"}, SelectedMethod: method, Parallelism: 1, NoDiskCache: true})
						if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
							t.Fatalf("missing tagged native comparison: %+v", run.Summary())
						}
						p := run.Suites[0].Cases[0].Problem
						got, valid := strings.CutPrefix(p.Message, "Assertion Failed: G2DML|")
						got = caseID.ReplaceAllString(got, "<CaseId>")
						if !valid || got != row["outcome"] {
							t.Errorf("Glade %s %q, native %q", p.Type, got, row["outcome"])
						}
					})
				}
				if len(expectedMethods) > 0 {
					t.Fatalf("missing native methods %v", expectedMethods)
				}
			})
		}
	}
}
