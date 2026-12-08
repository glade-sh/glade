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

func TestProductDeleteBoundaryNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "nulls_order_product_delete_boundary")
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 3 {
		t.Fatalf("invalid ProductDelete observations: %v", err)
	}
	for _, row := range rows[1:] {
		t.Run(row[0], func(t *testing.T) {
			var want map[string]any
			if err := json.Unmarshal([]byte(row[1]), &want); err != nil {
				t.Fatal(err)
			}
			name := "ProductDeleteProbe" + strings.TrimSuffix(row[0], ".0")
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"","sourceApiVersion":"`+row[0]+`"}`)
			for _, suffix := range []string{".cls", ".cls-meta.xml"} {
				body, err := os.ReadFile(filepath.Join(dir, "classes", name+suffix))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(root, "force-app", "main", "default", "classes", name+suffix), string(body))
			}
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{name}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one ProductDelete capture: %+v", run.Summary())
			}
			result := run.Suites[0].Cases[0]
			if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
				t.Fatal("missing ProductDelete capture assertion")
			}
			got, err := parseCaptureObservation(result.Problem.Message, "ProductDelete")
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got["rows"], want) {
				t.Errorf("ProductDelete\n got %v\nwant %v", got["rows"], want)
			}
		})
	}
}
