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

// The plain Developer fast-grid native ledger pins both classes to each listed
// API. The test copies the original projects and runs their direct admin methods.
func TestLegacyAdminOptionalFieldNativeConformance(t *testing.T) {
	base := filepath.Join("testdata", "conformance")
	file, err := os.Open(filepath.Join(base, "default_permissions_v035", "legacy-admin-direct.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 9 {
		t.Fatalf("invalid legacy administrator observations: %v", err)
	}
	for _, row := range rows[1:] {
		api, family, class := row[0], row[1], row[2]
		t.Run(class+"/"+api, func(t *testing.T) {
			var want map[string]any
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
				t.Fatal(err)
			}
			root := copyPermsetMutingProject(t, filepath.Join(base, family, "project"), api)
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class}, SelectedMethod: "adminDirect", NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one administrator probe result: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
				t.Fatal("missing administrator probe assertion")
			}
			_, payload, found := strings.Cut(problem.Message, "OBSERVED|adminDirect|")
			var got map[string]any
			if !found || json.Unmarshal([]byte(payload), &got) != nil {
				t.Fatal("invalid administrator observation")
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("native=%v Glade=%v", want, got)
			}
		})
	}
}
