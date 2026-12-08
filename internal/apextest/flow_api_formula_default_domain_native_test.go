package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// All four fixture projects were captured without a configured org domain.
// The class API varies from 50 through 68. The flow keeps its original API.
func TestFlowAPIFormulaDefaultDomain(t *testing.T) {
	base := filepath.Join("testdata", "conformance")
	rows := readNativeTSV(t, filepath.Join(base, "flow_api_formula", "default-domain-native.tsv"))
	if len(rows) != 76 {
		t.Fatalf("native rows = %d, want 76", len(rows))
	}

	for _, family := range []string{"flow_api_formula", "flow_api_formula_path"} {
		for _, project := range []string{"api62", "api67"} {
			t.Run(family+"/"+project, func(t *testing.T) {
				root := t.TempDir()
				fixture := filepath.Join(base, family, project)
				metadata := filepath.Join("force-app", "main", "default")
				copyTreePlain(t, filepath.Join(fixture, "sfdx-project.json"), filepath.Join(root, "sfdx-project.json"))
				copyTreePlain(t, filepath.Join(fixture, metadata, "flows"), filepath.Join(root, metadata, "flows"))
				const original = "ApiFormulaProbeTest"
				sourcePath := filepath.Join(fixture, metadata, "classes", original+".cls")
				source := readTestFile(t, sourcePath)
				meta := readTestFile(t, sourcePath+"-meta.xml")
				want := map[string]string{}
				versions := map[string]bool{}
				for _, row := range rows {
					if row["fixture"] != family || row["project"] != project {
						continue
					}
					name, api := row["class"], row["class_api"]
					path := filepath.Join(root, metadata, "classes", name+".cls")
					writeFile(t, path, strings.ReplaceAll(source, original, name))
					writeFile(t, path+"-meta.xml", strings.ReplaceAll(meta, strings.TrimPrefix(project, "api")+".0", api))
					want[name+"."+row["method"]] = row["message"]
					versions[api] = true
				}
				for api := 50; api <= 68; api++ {
					if !versions[fmt.Sprintf("%d.0", api)] {
						t.Fatalf("missing native capture at API %d", api)
					}
				}
				run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
				for _, suite := range run.Suites {
					for _, c := range suite.Cases {
						name := c.ClassName + "." + c.MethodName
						expected, ok := want[name]
						if !ok || c.Problem == nil {
							t.Fatalf("unexpected test result for %s", name)
						}
						if got := flowRefsExceptionType(c.Problem.Type) + ": " + c.Problem.Message; got != expected {
							t.Errorf("%s: got %q, want %q", name, got, expected)
						}
						delete(want, name)
					}
				}
				if len(want) != 0 {
					t.Fatalf("%d native rows did not run", len(want))
				}
			})
		}
	}
}
