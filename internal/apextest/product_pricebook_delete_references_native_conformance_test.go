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

// ProductDeleteProbe62 is the c9308c19df grid source
// loose-8f16f20e0cfc03d866c021cf. The native observations come from the
// verified ledger/native-s12-13-14-15of20.jsonl on campaign/advisor/oracle-fast-ledger-C0
// at a13a222a28fd. They bind both source classes to the default Developer
// shape at every captured source API. The Apex probe reports the first 120
// characters of each error and the surviving line-item reference counts.
func TestProductPricebookDeleteReferencesNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/nulls_order_product_delete_boundary"
	const entry = "ProductDeleteProbe62"

	file, err := os.Open(filepath.Join(fixture, "r3-org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 20 || strings.Join(rows[0], "\t") != "source_api\tobservation" {
		t.Fatalf("invalid native rows: %v", err)
	}
	for i, row := range rows[1:] {
		api := row[0]
		if api != fmt.Sprintf("%d.0", i+50) {
			t.Fatalf("unexpected native API version %q", api)
		}
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), "{\"packageDirectories\":[{\"path\":\"force-app\",\"default\":true}],\"sourceApiVersion\":\""+api+"\"}")
			for _, class := range []string{entry, "ProductDeleteProbe67"} {
				source, err := os.ReadFile(filepath.Join(fixture, "classes", class+".cls"))
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(root, "force-app", "main", "default", "classes", class+".cls")
				writeFile(t, path, string(source))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{entry}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one result: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
				t.Fatalf("expected the assertion payload: %+v", problem)
			}
			_, payload, ok := strings.Cut(problem.Message, "CAPTURE|ProductDelete|")
			var got, want map[string]any
			if !ok || json.Unmarshal([]byte(payload), &got) != nil {
				t.Fatalf("invalid Glade payload: %s", problem.Message)
			}
			if err := json.Unmarshal([]byte(row[1]), &want); err != nil {
				t.Fatalf("invalid native payload: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("native=%s; Glade=%s", row[1], payload)
			}
		})
	}
}
