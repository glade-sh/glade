package apextest

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestFlowEmailActivityValidationNativeConformance(t *testing.T) {
	family := filepath.Join("testdata", "conformance", "email_activity_routes")
	capture := filepath.Join(family, "validation")
	rows := readNativeTSV(t, filepath.Join(capture, "org.tsv"))
	type key struct{ api, route, method string }
	wants := map[key]string{}
	for _, row := range rows {
		k := key{row["source_api"], row["route"], row["method"]}
		if _, dup := wants[k]; dup {
			t.Fatalf("duplicate native observation %+v", k)
		}
		wants[k] = row["observation"]
	}
	if len(wants) != 19*2*4 {
		t.Fatalf("incomplete native matrix: %d observations", len(wants))
	}
	for v := 50; v <= 68; v++ {
		api := fmt.Sprintf("%d.0", v)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			version := strconv.Itoa(v)
			atVersion := func(text string) string { return strings.ReplaceAll(text, "62", version) }
			project := filepath.Join(family, "project")
			defaults := filepath.Join("force-app", "main", "default")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), atVersion(readTestFile(t, filepath.Join(project, "sfdx-project.json"))))
			direct := readTestFile(t, filepath.Join(project, defaults, "flows", "ActivityEmailTrue.flow-meta.xml"))
			writeFile(t, filepath.Join(root, defaults, "flows", "G3VEmail"+version+".flow-meta.xml"), atVersion(strings.ReplaceAll(direct, "ActivityEmailTrue", "G3VEmail62")))
			trigger := "G3VTrigger62.flow-meta.xml"
			writeFile(t, filepath.Join(root, defaults, "flows", atVersion(trigger)), atVersion(readTestFile(t, filepath.Join(capture, trigger))))
			meta := readTestFile(t, filepath.Join(project, defaults, "classes", "EmailActivityRoutesProbe.cls-meta.xml"))
			for _, cls := range []string{"EmailValidation62", "EmailValidationTest62"} {
				path := filepath.Join(root, defaults, "classes", atVersion(cls)+".cls")
				writeFile(t, path, atVersion(readTestFile(t, filepath.Join(capture, cls+".cls"))))
				writeFile(t, path+"-meta.xml", atVersion(meta))
			}

			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			source := atVersion(readTestFile(t, filepath.Join(capture, "anon62.apex")))
			anonymous, err := runAnonymousObservation(t, runner, index, source, api)
			if err != nil {
				t.Fatal(err)
			}
			runs := Run(index, Options{SelectedClasses: []string{"EmailValidationTest" + version}, Parallelism: 1, NoDiskCache: true})
			var named []string
			for _, suite := range runs.Suites {
				for _, c := range suite.Cases {
					if c.Problem == nil || c.Problem.Type != "System.AssertException" {
						t.Fatalf("%s: expected native assertion, got %+v", c.MethodName, c.Problem)
					}
					named = append(named, strings.TrimPrefix(c.Problem.Message, "Assertion Failed: "))
				}
			}
			for route, messages := range map[string][]string{"anonymous": anonymous.Debug, "isTest": named} {
				seen := map[string]bool{}
				for _, msg := range messages {
					payload, ok := strings.CutPrefix(msg, "G3ROW|")
					if !ok {
						continue
					}
					method, got, ok := strings.Cut(payload, "|")
					want, exists := wants[key{api, route, method}]
					if !ok || !exists || seen[method] || got != want {
						t.Errorf("%s/%s: Glade %q, native %q", route, method, got, want)
					}
					seen[method] = true
				}
				if len(seen) != 4 {
					t.Fatalf("%s: saw %d of 4 observations", route, len(seen))
				}
			}
		})
	}
}
