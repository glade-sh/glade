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

func TestGridInt6ClearedRecordHashNativeConformance(t *testing.T) {
	// Grid int6 chunk 01, anonfixture-3234c7f996445528c0724b1e, has the
	// same complete observation as the retained saved 62.0 row at APIs 50–61.
	const fixture = "testdata/conformance/cleared_record_hash"
	const class = "ClearedHash62Test"
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]any
	for _, row := range rows {
		if row[0] == "62.0" && row[1] == "isTest" {
			if err := json.Unmarshal([]byte(row[2]), &want); err != nil {
				t.Fatal(err)
			}
		}
	}
	if len(want) != 5 {
		t.Fatal("missing captured hash matrix")
	}
	for major := 50; major <= 61; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"edition":"Developer"}`)
			writeFile(t, filepath.Join(root, "force-app/main/default/classes", class+".cls-meta.xml"),
				"<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one saved Apex test: %+v", run.Summary())
			}
			result := run.Suites[0].Cases[0]
			if result.Problem == nil || result.Problem.Type != "System.AssertException" {
				t.Fatal("missing native hash observation marker")
			}
			_, payload, ok := strings.Cut(result.Problem.Message, "OBS|")
			var got map[string]any
			if !ok || json.Unmarshal([]byte(payload), &got) != nil {
				t.Fatal("invalid hash observation")
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("native=%v; Glade=%v", want, got)
			}
		})
	}
}
