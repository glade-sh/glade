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

func TestPrivacyPolicyInsertNativeConformance(t *testing.T) {
	family := filepath.Join("testdata", "conformance", "nulls_order_privacy_parent_boundary")
	file, err := os.Open(filepath.Join(family, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 3 {
		t.Fatalf("invalid native observations: %v", err)
	}
	for _, row := range rows[1:] {
		api := row[0]
		t.Run(api, func(t *testing.T) {
			var want map[string]any
			if err := json.Unmarshal([]byte(row[1]), &want); err != nil {
				t.Fatal(err)
			}
			root := copyPermsetMutingProject(t, filepath.Join(family, "project"), api)
			class := "PrivacyProbe" + strings.TrimSuffix(api, ".0")
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one Privacy probe result: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
				t.Fatal("missing Privacy probe assertion")
			}
			got, err := parseCaptureObservation(problem.Message, "Privacy")
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got["rows"], want) {
				t.Errorf("native=%v Glade=%v", want, got["rows"])
			}
		})
	}
}
