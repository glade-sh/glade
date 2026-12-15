package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestG2FieldsNativeConformance(t *testing.T) {
	const family = "testdata/conformance/g2p_fields"
	rows := readReleaseGateTSV(t, filepath.Join(family, "org.tsv"), "ledger_row,api,route,class,method,phase,observation")
	if len(rows) != 19*21 {
		t.Fatalf("got %d native observations, want 399", len(rows))
	}
	for major := 50; major <= 68; major++ {
		suffix := fmt.Sprint(major)
		api := suffix + ".0"
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			for _, name := range []string{"G2Fields", "G2FieldsMode", "G2FieldsHelper", "G2FieldsTrigger", "G2FieldsCaller"} {
				kind, folder, ext := "ApexClass", "classes", ".cls"
				version := api
				switch name {
				case "G2FieldsTrigger":
					kind, folder, ext = "ApexTrigger", "triggers", ".trigger"
				case "G2FieldsCaller":
					version = "68.0"
				}
				source, err := os.ReadFile(filepath.Join(family, name+ext))
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(root, "force-app/main/default", folder, name+suffix+ext)
				writeFile(t, path, strings.ReplaceAll(string(source), "__API__", suffix))
				writeFile(t, path+"-meta.xml", "<"+kind+"><apiVersion>"+version+"</apiVersion><status>Active</status></"+kind+">")
			}
			index := loadTestIndex(t, root)
			report := Run(index, Options{SelectedClasses: []string{"G2Fields" + suffix, "G2FieldsMode" + suffix, "G2FieldsCaller" + suffix}, Parallelism: 1, NoDiskCache: true})
			got := make(map[string]string)
			for _, suite := range report.Suites {
				for _, result := range suite.Cases {
					key := result.ClassName + "." + result.MethodName
					if result.Status != "fail" || result.Problem == nil || result.Problem.Type != "System.AssertException" {
						t.Errorf("unexpected outcome %s %s %+v", key, result.Status, result.Problem)
						continue
					}
					if _, repeat := got[key]; repeat {
						t.Fatalf("duplicate result %s", key)
					}
					got[key] = result.Problem.ResultMessage()
				}
			}
			for i, row := range rows {
				if row[1] != api {
					continue
				}
				key := row[3] + "." + row[4]
				t.Logf("NATIVE %s %s/org.tsv:%d %s %s", key, family, i+2, row[2], api)
				if row[5] != "caught" {
					t.Fatalf("unexpected native phase %q", row[5])
				}
				var observed string
				if err := json.Unmarshal([]byte(row[6]), &observed); err != nil {
					t.Fatal(err)
				}
				want := "Assertion Failed: G2P21|" + observed
				if got[key] != want {
					t.Errorf("%s/org.tsv:%d %s: Glade %q, Salesforce %q", family, i+2, key, got[key], want)
				}
				delete(got, key)
			}
			if len(got) > 0 {
				t.Fatalf("unexpected local results: %v", got)
			}
		})
	}
}
