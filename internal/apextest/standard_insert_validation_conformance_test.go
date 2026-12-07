package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStandardInsertValidationNativeConformance(t *testing.T) {
	paths, err := filepath.Glob("testdata/conformance/standard_insert_validation/*/org.tsv")
	if err != nil || len(paths) == 0 {
		t.Fatalf("native insert observations: %v", err)
	}
	for _, path := range paths {
		dir := filepath.Dir(path)
		t.Run(filepath.Base(dir), func(t *testing.T) {
			native, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer native.Close()
			reader := csv.NewReader(native)
			reader.Comma = '\t'
			rows, err := reader.ReadAll()
			if err != nil || len(rows) < 2 {
				t.Fatalf("native observations: %v", err)
			}
			body, err := os.ReadFile(filepath.Join(dir, "probe.cls"))
			if err != nil {
				t.Fatal(err)
			}
			scratchDefinition, err := os.ReadFile(filepath.Join(dir, "project-scratch-def.json"))
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			for _, row := range rows[1:] {
				t.Run(row[0], func(t *testing.T) {
					var want map[string]string
					if err := json.Unmarshal([]byte(row[1]), &want); err != nil {
						t.Fatal(err)
					}
					root := t.TempDir()
					if scratchDefinition != nil {
						writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(scratchDefinition))
					}
					version := row[0]
					writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, version))
					class := filepath.Join(root, "force-app/main/default/classes/StandardInsertProbe.cls")
					writeFile(t, class, string(body))
					writeFile(t, class+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, version))
					run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"StandardInsertProbe"}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
						t.Fatalf("missing insert observation: %+v", run)
					}
					problem := run.Suites[0].Cases[0].Problem
					message := problem.Message
					_, observation, captured := strings.Cut(message, "CAPTURE|")
					var got map[string]string
					if !captured || json.Unmarshal([]byte(observation), &got) != nil {
						t.Fatalf("invalid insert observation: %s (%+v)", message, problem.Stack)
					}
					for key, expected := range want {
						if actual := got[key]; actual != expected {
							t.Errorf("%s: Glade %q, native %q", key, actual, expected)
						}
					}
					for key := range got {
						if _, ok := want[key]; !ok {
							t.Errorf("%s: unexpected observation", key)
						}
					}
				})
			}
		})
	}
}
