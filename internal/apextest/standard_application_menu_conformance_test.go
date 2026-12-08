package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStandardApplicationMenuNativeInventory(t *testing.T) {
	const dir = "testdata/conformance/g2p_standard_application_menu"
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	if len(rows) != 20 {
		t.Fatalf("expected 19 inventory rows and one field projection, got %d", len(rows))
	}
	for i, row := range rows {
		api := row["api"]
		templateFile, name, exception, want := "Inventory.cls", "G2AppInventory"+strings.TrimSuffix(api, ".0"), "InventoryException", "STOCK{"+row["outcome"]+"}"
		if i == 19 {
			if row["case"] != "stock_fields" || api != "62.0" {
				t.Fatalf("unexpected field projection at row %d", i+2)
			}
			templateFile, name, exception, want = "Fields.cls", "G2MenuCatalogFields", "ProbeException", row["outcome"]
		} else if row["case"] != "stock_catalog" || api != fmt.Sprintf("%d.0", 50+i) {
			t.Fatalf("unexpected inventory row %d", i+2)
		}
		if row["route"] != "saved-test" {
			t.Fatalf("unexpected route at row %d", i+2)
		}
		template, err := os.ReadFile(filepath.Join(dir, templateFile))
		if err != nil {
			t.Fatal(err)
		}
		t.Run(row["case"]+"/"+api, func(t *testing.T) {
			root := t.TempDir()
			copyTreePlain(t, "testdata/conformance/g2p_application_menu/project", root)
			number := strings.TrimSuffix(api, ".0")
			path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
			writeFile(t, path, strings.ReplaceAll(string(template), "APINUM", number))
			writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			result := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{name}, SelectedMethod: "inventory", Parallelism: 1, NoDiskCache: true})
			cite := fmt.Sprintf("NATIVE %s internal/apextest/%s/org.tsv:%d saved-test %s", row["case"], dir, i+2, api)
			if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
				t.Fatalf("%s: test discovery: %+v", cite, result.ExcludedClasses)
			}
			observed := result.Suites[0].Cases[0]
			if observed.Problem == nil || observed.Problem.Type != name+"."+exception || observed.Problem.Message != want {
				t.Errorf("%s: got %+v, want %s", cite, observed.Problem, want)
			}
		})
	}
}
