package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSOQLFieldsAndQueryOptionsNeighbors(t *testing.T) {
	const family = "testdata/conformance/g2p_soql"
	rows := readReleaseGateTSV(t, filepath.Join(family, "org.tsv"), "id,api,route,observation")
	if len(rows) != 19*14 {
		t.Fatal("incomplete SOQL native observations")
	}
	for _, api := range nativeAPIs50Through68() {
		t.Run(api, func(t *testing.T) {
			suffix := strings.TrimSuffix(api, ".0")
			versioned := strings.NewReplacer("G2PDirect", "G2PDirect"+suffix, "G2PHelper", "G2PHelper"+suffix,
				"G2PTrigger", "G2PTrigger"+suffix, "G2PCaller", "G2PCaller"+suffix)
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			for _, file := range []string{"G2PHelper.cls", "G2PCaller.cls", "G2PDirect.cls", "G2PTrigger.trigger"} {
				source, err := os.ReadFile(filepath.Join(family, file))
				if err != nil {
					t.Fatal(err)
				}
				dir, kind, version := "classes", "ApexClass", api
				if file == "G2PTrigger.trigger" {
					dir, kind = "triggers", "ApexTrigger"
				}
				if file == "G2PCaller.cls" {
					version = "68.0"
				}
				path := filepath.Join(root, "force-app/main/default", dir, versioned.Replace(file))
				writeFile(t, path, versioned.Replace(string(source)))
				writeFile(t, path+"-meta.xml", fmt.Sprintf(`<%[1]s xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></%[1]s>`, kind, version))
			}
			report := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, SelectedClasses: []string{"G2PDirect" + suffix, "G2PCaller" + suffix}})
			results := map[string]string{}
			for _, suite := range report.Suites {
				for _, result := range suite.Cases {
					observed := string(result.Status)
					if result.Problem != nil {
						observed += "|" + result.Problem.Type + "|" + result.Problem.ResultMessage()
					}
					if _, exists := results[result.MethodName]; exists {
						t.Fatalf("duplicate test method %s", result.MethodName)
					}
					results[result.MethodName] = observed
				}
			}
			if len(results) != 14 {
				t.Fatalf("expected 14 saved-test results, got %v", results)
			}
			for i, row := range rows {
				if row[1] != api {
					continue
				}
				method, route := row[0], "saved-test"
				switch {
				case strings.HasPrefix(method, "helper"):
					route = "helper-from-test"
				case strings.HasPrefix(method, "trigger"):
					route = "trigger-from-test"
				}
				citation := fmt.Sprintf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", method, family, i+2, route, api)
				t.Log(citation)
				if row[2] != route {
					t.Fatal(citation, "incorrect route", row[2])
				}
				got, found := results[method]
				want := "fail|System.AssertException|Assertion Failed: G2P|" + row[3]
				if !found || got != want {
					t.Errorf("%s: Salesforce %q, Glade %q", citation, want, got)
				}
				delete(results, method)
			}
			if len(results) != 0 {
				t.Fatalf("uncaptured saved tests %v", results)
			}
		})
	}
}
