package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStaticGetterReentryNative(t *testing.T) {
	const fixture = "testdata/conformance/static_getter_reentry"
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	apis := conformanceAPIs50Through68()
	cases := []struct {
		id, classPrefix, method, outcome string
		fail                             bool
	}{
		{"finite-reentry", "CaptureGetter", "finiteReentry", "Pass; visits=2", false},
		{"genuine-recursion", "CaptureRecursion", "genuineRecursion", "System.LimitException: Maximum stack depth reached: 1001", true},
	}
	if len(rows) != len(apis)*len(cases) {
		t.Fatalf("expected %d native rows, got %d", len(apis)*len(cases), len(rows))
	}
	observed := make(map[string]string, len(rows))
	for _, row := range rows {
		key := row["api"] + "/" + row["case"]
		if _, exists := observed[key]; exists || row["route"] != "IsTest" {
			t.Fatalf("unexpected native row: %v", row)
		}
		observed[key] = row["outcome"]
	}
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf("{\"sourceApiVersion\":%q,\"packageDirectories\":[{\"path\":\"force-app\",\"default\":true}]}", api))
			templateVersion := "67"
			if api == "62.0" {
				templateVersion = "62"
			}
			for _, tc := range cases {
				name := tc.classPrefix + templateVersion
				for _, suffix := range []string{".cls", ".cls-meta.xml"} {
					b, err := os.ReadFile(filepath.Join(fixture, "project/classes", name+suffix))
					if err != nil {
						t.Fatal(err)
					}
					writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+suffix), strings.ReplaceAll(string(b), templateVersion+".0", api))
				}
			}
			index := loadTestIndex(t, root)
			for _, tc := range cases {
				t.Run(tc.id, func(t *testing.T) {
					outcome := observed[api+"/"+tc.id]
					if outcome != tc.outcome {
						t.Fatalf("unexpected native outcome %q, want %q", outcome, tc.outcome)
					}
					class := tc.classPrefix + templateVersion
					run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: tc.method, NoDiskCache: true, Parallelism: 1})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
						t.Fatalf("missing test result: %+v", run.Summary())
					}
					result := run.Suites[0].Cases[0]
					if !tc.fail && result.Problem != nil {
						t.Fatalf("native passed, local failed: %+v", result.Problem)
					}
					if tc.fail && (result.Problem == nil || result.Problem.Type != "System.LimitException" || !strings.Contains(result.Problem.Message, "Maximum stack depth reached: 1001")) {
						t.Fatalf("native recursion reached stack limit, local result: %+v", result)
					}
				})
			}
		})
	}
}
