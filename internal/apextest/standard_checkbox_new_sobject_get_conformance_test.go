package apextest

import (
	"fmt"
	"path/filepath"
	"testing"
)

// a standard Boolean read through SObject.get on an unpopulated
// record is null natively (new, Schema newSObject, inserted caller, clone),
// while dotted reads stay false.
func TestStandardCheckboxNewSObjectGetAnonymousIsTestNamedVMNativeConformance(t *testing.T) {
	runRuntimeShapeFixture(t, "testdata/conformance/standard_checkbox_new_sobject_get", "StdCheckboxProbe", "StdCheckboxProbeTest", 14, 0, nil, nativeAPIs50Through68()...)
}

// Native capture, methodfixture-a5a66d6d100fb9cbb4b8c96d (StdCheckboxProbeTest.dot).
func TestHistoricalProductCheckboxNativeConformance(t *testing.T) {
	for _, api := range []string{"50.0", "61.0", "63.0", "66.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			base := filepath.Join(root, "force-app/main/default/classes")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			writeFile(t, filepath.Join(base, "ProductCheckboxProbe.cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			writeFile(t, filepath.Join(base, "ProductCheckboxProbe.cls"), `
@IsTest private class ProductCheckboxProbe {
    @IsTest static void freshRecord() {
        Product2 ordinary = new Product2();
        System.assertEquals(false, ordinary.IsActive);
        SObject row = Schema.getGlobalDescribe().get('Product2').newSObject();
        System.assertEquals(null, row.get('IsActive'));
        System.assertEquals(false, row.isSet('IsActive'));
        System.assertEquals(0, row.getPopulatedFieldsAsMap().size());
    }
}`)
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("expected the native checkbox observation: %s", firstRunProblem(run))
			}
		})
	}
}

// Replay the complete saved-test payloads at every source API. native-run.md
// maps the historical reads to their matching fixture rows.
func TestStandardCheckboxSavedTestVersionMatrix(t *testing.T) {
	const fixture = "testdata/conformance/standard_checkbox_new_sobject_get"
	const class = "StdCheckboxProbeTest"
	want := map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(fixture, "org.tsv")) {
		if row["source_api"] == "67.0" && row["route"] == "isTest" {
			method := row["method"]
			want[method] = "Assertion Failed: OBSERVED|" + method + "|" + row["observation"]
		}
	}
	if len(want) != 7 {
		t.Fatalf("expected seven saved-test observations, got %d", len(want))
	}
	rows := readReleaseGateTSV(t, filepath.Join(fixture, "saved", "org.tsv"), "source_api,method,observation")
	methods := []string{"clone", "ctor", "inserted", "schemaNew", "schemaNewToken"}
	const firstAPI, lastAPI = 50, 68
	if len(rows) != (lastAPI-firstAPI+1)*len(methods) {
		t.Fatal("incomplete native saved-test matrix")
	}
	for major := firstAPI; major <= lastAPI; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			// Check that the shared expectation is the exact captured message at this API.
			for i, method := range methods {
				row := rows[(major-firstAPI)*len(methods)+i]
				if row[0] != api || row[1] != method || want[method] != "Assertion Failed: OBSERVED|"+method+"|"+row[2] {
					t.Fatalf("native saved-test observations disagree for %s at %s", method, api)
				}
			}
			project := copyNativeBehaviorProject(t, filepath.Join(fixture, "project"), api)
			run := Run(loadTestIndex(t, project), Options{SelectedClasses: []string{class}, Parallelism: 1, NoDiskCache: true})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != len(want) {
				t.Fatalf("unexpected test selection: %+v", run.Summary())
			}
			seen := map[string]bool{}
			for _, result := range run.Suites[0].Cases {
				method := result.MethodName
				if _, ok := want[method]; !ok || seen[method] {
					t.Fatalf("unexpected or duplicate method %q", method)
				}
				seen[method] = true
				t.Run(method, func(t *testing.T) {
					if result.Status != "fail" || result.Problem == nil || result.Problem.Type != "System.AssertException" {
						t.Fatalf("expected native assertion, got %+v", result)
					}
					if got := result.Problem.Message; got != want[method] {
						t.Fatalf("native=%s\nGlade=%s", want[method], got)
					}
				})
			}
		})
	}
}

// StdCheckboxProbeTest.schemaNew observes twelve fields on each saved class API.
func TestHistoricalSchemaNewStandardCheckboxes(t *testing.T) {
	const fixture = "testdata/conformance/standard_checkbox_new_sobject_get"
	rows := readNativeTSV(t, filepath.Join(fixture, "schema_new_grid.tsv"))
	byAPI := make(map[string]map[string]string, len(rows))
	for _, row := range rows {
		byAPI[row["api"]] = row
	}
	apis := nativeAPIs50Through68()
	if len(rows) != len(apis) {
		t.Fatalf("expected %d native observations, got %d", len(apis), len(rows))
	}
	for _, api := range apis {
		row := byAPI[api]
		if row == nil {
			t.Fatalf("missing schemaNew observation at API %s", api)
		}
		t.Run(api, func(t *testing.T) {
			root := copyAssignmentSaveProject(t, fixture, row["api"])
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"StdCheckboxProbeTest"}, SelectedMethod: "schemaNew", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one observation, got %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || problem.Type != row["exception_type"] || problem.Message != row["message"] {
				t.Fatalf("native %s: %s; Glade %+v", row["exception_type"], row["message"], problem)
			}
		})
	}
}

// Historical clone rows come from the saved StdCheckboxProbeTest.clone capture
// in 5c5dde83, grid-retriage-int6/chunks/chunk-09.jsonl, lines 2909–2924.
func TestStandardCheckboxUnsavedCloneNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/standard_checkbox_new_sobject_get"
	classes := readVersionOracleClasses(t, dir+"/project/force-app/main/default/classes", "StdCheckboxProbe", "StdCheckboxProbeTest")
	rows := readVersionOracleRows(t, dir+"/clone/org.tsv", 4)
	if len(rows) != len(releaseGateAPIs()) {
		t.Fatalf("expected one native clone observation per API, got %d", len(rows))
	}
	seen := make(map[string]bool)
	for _, row := range rows {
		api := row[1]
		if seen[api] || row[0] != "clone" {
			t.Fatalf("unexpected native observation %q", row)
		}
		seen[api] = true
		t.Run(api, func(t *testing.T) {
			requireVersionOracleSavedObservation(t, api, "StdCheckboxProbeTest.clone", row[3], classes)
		})
	}
	for _, api := range releaseGateAPIs() {
		if !seen[api] {
			t.Fatalf("missing native clone observation for API %s", api)
		}
	}
}
