package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// NATIVE with the Lead model deployed as Read, a Standard User's first observation still showed
// Lead edit access (sharing not yet recalculated), and a later one did not
// testdata/conformance/lead_read_model_recalculation/org.tsv:2-3 (first, not asserted) istest 62.0 67.0
// NATIVE after recalculation the Standard User has Lead read and no edit, and the update fails
// testdata/conformance/lead_read_model_recalculation/org.tsv:4-5 istest 62.0 67.0
//
// Only the recalculated Lead observation is asserted. The Case part is not: the declared
// Read Case model was not applied natively (external_user_case_lead_sharing models rows).
func TestLeadReadModelRecalculationNativeConformance(t *testing.T) {
	const base = "testdata/conformance/lead_read_model_recalculation"
	rows := readNativeTSV(t, filepath.Join(base, "org.tsv"))
	lead := regexp.MustCompile(`uraLead=\d+|updLead=ok|updLead=[A-Za-z.]+`)
	for _, api := range nativeAPIs50Through68() {
		api := api
		runConformanceAPIVersion(t, api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			copyTree(t, filepath.Join(base, "project"), filepath.Join(root, "force-app/main/default"), api)
			copyTree(t, filepath.Join(base, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"), api)
			index := loadTestIndex(t, root)
			want := ""
			for _, row := range rows {
				if row["id"] == "PclEditB" && row["api"] == api {
					_, want, _ = strings.Cut(row["outcome"], "Assertion Failed: ")
				}
			}
			if want == "" {
				t.Fatalf("no native row for %s", api)
			}
			run := Run(index, Options{SelectedClasses: []string{"PclEditTest"}, SelectedMethod: "run", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("expected one asserted observation: %+v", run.Summary())
			}
			_, got, _ := strings.Cut(run.Suites[0].Cases[0].Problem.Message, "Assertion Failed: ")
			g, w := strings.Join(lead.FindAllString(got, -1), "|"), strings.Join(lead.FindAllString(want, -1), "|")
			if g != w || w == "" {
				t.Errorf("api %s: Glade=%q native=%q", api, got, want)
			}
		})
	}
}

// F5 buckets 2c4fd35a02 and 30bc69dbaf: after both Read sharing
// recalculations, native rejected both updates with row-level exceptions.
func TestCaseLeadReadModelUpdateGridNativeConformance(t *testing.T) {
	const base = "testdata/conformance/lead_read_model_recalculation"
	const want = "uraCase=10|uraLead=10|updCase=System.DmlException|updLead=System.DmlException:Update failed. First exception on row 0 with id [ID]"
	id := regexp.MustCompile(`with id [a-zA-Z0-9]+$`)
	for _, api := range []string{"67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			copyTree(t, filepath.Join(base, "project"), filepath.Join(root, "force-app/main/default"), api)
			copyTree(t, filepath.Join(base, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"), api)
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"PclEditTest"}, SelectedMethod: "run", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("expected one asserted observation: %+v", run.Summary())
			}
			_, payload, ok := strings.Cut(run.Suites[0].Cases[0].Problem.Message, "Assertion Failed: ")
			if got := id.ReplaceAllString(payload, "with id [ID]"); !ok || got != want {
				t.Fatalf("native=%q, Glade=%q", want, got)
			}
		})
	}
}

// An explicit class sharing declaration is outside the captured test entry.
func TestLeadReadModelUpdateExplicitSharingScope(t *testing.T) {
	const base = "testdata/conformance/lead_read_model_recalculation"
	const api = "67.0"
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	copyTree(t, filepath.Join(base, "project"), filepath.Join(root, "force-app/main/default"), api)
	copyTree(t, filepath.Join(base, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"), api)
	classPath := filepath.Join(root, "force-app/main/default/classes/PclEditTest.cls")
	source, err := os.ReadFile(classPath)
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(string(source), "@isTest private class PclEditTest", "@isTest without sharing private class PclEditTest", 1)
	if changed == string(source) {
		t.Fatal("missing class declaration")
	}
	writeFile(t, classPath, changed)
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"PclEditTest"}, SelectedMethod: "run", NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
		t.Fatalf("expected observation: %+v", run.Summary())
	}
	got := run.Suites[0].Cases[0].Problem.Message
	if !strings.Contains(got, "updLead=System.SecurityException:") {
		t.Fatalf("uncaptured explicit-sharing result changed: %s", got)
	}
}

// Native rows for PclModelsTest.run with both internal models deployed as Read:
// grid-retriage-int6/chunks/chunk-10.jsonl:1461-1479 at 5c5dde830e4d1d12ff5f9bb42af1484f826b1e01.
func TestCaseLeadPublicReadModelsNativeConformance(t *testing.T) {
	const base = "testdata/conformance/lead_read_model_recalculation"
	rows := readNativeTSV(t, filepath.Join(base, "observed_models.tsv"))
	if len(rows) != 19 {
		t.Fatalf("got %d native rows, want one per API from 50.0 through 68.0", len(rows))
	}
	for i, row := range rows {
		api := fmt.Sprintf("%d.0", 50+i)
		if row["api"] != api {
			t.Fatalf("expected native API %s, got %s", api, row["api"])
		}
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			copyTree(t, filepath.Join(base, "project"), filepath.Join(root, "force-app/main/default"), api)
			copyTree(t, filepath.Join(base, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"), api)
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"PclModelsTest"}, SelectedMethod: "run", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one observation, got %+v", run.Summary())
			}
			got := run.Suites[0].Cases[0]
			if got.MethodName != row["method"] || string(got.Status) != row["status"] || got.Problem == nil ||
				got.Problem.Type != row["exception_type"] || got.Problem.ResultMessage() != row["message"] {
				t.Fatalf("observed %s %s %+v, want %v", got.MethodName, got.Status, got.Problem, row)
			}
		})
	}
}
