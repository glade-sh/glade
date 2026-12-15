package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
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
	if err != nil || len(rows) != 20 {
		t.Fatalf("invalid ProductDelete observations: %v", err)
	}
	for i, row := range rows[1:] {
		if api := fmt.Sprintf("%d.0", i+50); row[0] != api {
			t.Fatalf("native ProductDelete API %q, want %q", row[0], api)
		}
		t.Run(row[0], func(t *testing.T) {
			var want map[string]any
			if err := json.Unmarshal([]byte(row[1]), &want); err != nil {
				t.Fatal(err)
			}
			name := "ProductDeleteProbe" + strings.TrimSuffix(row[0], ".0")
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"","sourceApiVersion":"`+row[0]+`"}`)
			sourceName, sourceAPI := name, row[0]
			if row[0] != "62.0" && row[0] != "67.0" {
				sourceName, sourceAPI = "ProductDeleteProbe67", "67.0"
			}
			class, err := os.ReadFile(filepath.Join(dir, "classes", sourceName+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			meta, err := os.ReadFile(filepath.Join(dir, "classes", sourceName+".cls-meta.xml"))
			if err != nil {
				t.Fatal(err)
			}
			classPath := filepath.Join(root, "force-app", "main", "default", "classes", name+".cls")
			writeFile(t, classPath, strings.ReplaceAll(string(class), sourceName, name))
			writeFile(t, classPath+"-meta.xml", strings.ReplaceAll(string(meta), sourceAPI, row[0]))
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
