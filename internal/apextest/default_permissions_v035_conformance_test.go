package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDefaultPermissionsV035NativeConformance(t *testing.T) {
	runNativeObservationProject(t, "default_permissions_v035", "PermissionProbeTest", []string{"62.0", "67.0"}, 3)
}

// The chunk 11 replay observes the same administrator runAs payload at
// APIs 50–54 and 56–61 as the original API 62 capture.
func TestDefaultPermissionsV035LegacyAdminRunAs(t *testing.T) {
	const family = "testdata/conformance/default_permissions_v035"
	capture, err := os.Open(filepath.Join(family, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer capture.Close()
	reader := csv.NewReader(capture)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var expected map[string]any
	for _, row := range rows {
		if row[0] == "62.0" && row[1] == "adminRunAs" {
			if err := json.Unmarshal([]byte(row[2]), &expected); err != nil {
				t.Fatal(err)
			}
		}
	}
	if expected == nil {
		t.Fatal("missing native administrator runAs observation")
	}
	for _, api := range []string{"50.0", "54.0", "55.0", "56.0", "61.0", "62.0"} {
		t.Run(api, func(t *testing.T) {
			root := copyPermsetMutingProject(t, filepath.Join(family, "project"), api)
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{"PermissionProbeTest"}, SelectedMethod: "adminRunAs", NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatal("expected one native observation")
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || problem.Type != "System.AssertException" {
				t.Fatal("missing native assertion transport")
			}
			_, payload, found := strings.Cut(problem.Message, "OBSERVED|adminRunAs|")
			var actual map[string]any
			if !found || json.Unmarshal([]byte(payload), &actual) != nil {
				t.Fatal("invalid administrator runAs observation")
			}
			if !reflect.DeepEqual(actual, expected) {
				t.Fatalf("native=%v; Glade=%v", expected, actual)
			}
		})
	}
}
