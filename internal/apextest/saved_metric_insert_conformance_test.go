package apextest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// Only the saved parent traces observed a DML result. Each istest submission
// failed to compile. The runnable controls expect the error that a plain
// Developer org gives every insert of these objects at API 50-68.
//
// NATIVE L2Bnd internal/apextest/testdata/conformance/insert_related_records/org.tsv part 6
//
// NATIVE metrics-parent internal/apextest/testdata/conformance/historical_lookup_debug/metrics-parent/org.tsv:2 saved 62.0
// NATIVE metrics-parent internal/apextest/testdata/conformance/historical_lookup_debug/metrics-parent/org.tsv:3 saved 67.0
// NATIVE metrics-parent internal/apextest/testdata/conformance/historical_lookup_debug/metrics-parent/org.tsv:4 saved 68.0
// NATIVE metric_wrong_target internal/apextest/testdata/conformance/saved_metric_insert/org.tsv:2 istest 62.0
// NATIVE metric_wrong_target internal/apextest/testdata/conformance/saved_metric_insert/org.tsv:3 istest 67.0
// NATIVE metric_wrong_target internal/apextest/testdata/conformance/saved_metric_insert/org.tsv:4 istest 68.0
// NATIVE metric_mixed_list internal/apextest/testdata/conformance/saved_metric_insert/org.tsv:5 istest 62.0
// NATIVE metric_mixed_list internal/apextest/testdata/conformance/saved_metric_insert/org.tsv:6 istest 67.0
// NATIVE metric_mixed_list internal/apextest/testdata/conformance/saved_metric_insert/org.tsv:7 istest 68.0
// NATIVE metric_api_relay internal/apextest/testdata/conformance/saved_metric_insert/org.tsv:8 istest 68.0
// NATIVE scan_null_parent internal/apextest/testdata/conformance/saved_metric_insert/org.tsv:9 istest 62.0
// NATIVE scan_null_parent internal/apextest/testdata/conformance/saved_metric_insert/org.tsv:10 istest 67.0
// NATIVE scan_null_parent internal/apextest/testdata/conformance/saved_metric_insert/org.tsv:11 istest 68.0
// NATIVE metric_with_sharing internal/apextest/testdata/conformance/saved_metric_insert/org.tsv:12 istest 68.0
// NATIVE metric_blank_typed internal/apextest/testdata/conformance/saved_metric_insert/org.tsv:13 istest 62.0
// NATIVE metric_blank_typed internal/apextest/testdata/conformance/saved_metric_insert/org.tsv:14 istest 67.0
// NATIVE metric_blank_typed internal/apextest/testdata/conformance/saved_metric_insert/org.tsv:15 istest 68.0
func TestSavedMetricsInsertBoundaries(t *testing.T) {
	const dir = "testdata/conformance/saved_metric_insert"
	rows := readReleaseGateTSV(t, dir+"/org.tsv", "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	cases := readReleaseGateTSV(t, dir+"/cases.tsv", "id,apis,unexpected_token,control,baseline")
	if len(rows) != 14 || len(cases) != 6 {
		t.Fatalf("got %d native rows for %d inputs", len(rows), len(cases))
	}
	var line int
	controls := map[string][]string{}
	for _, c := range cases {
		for _, api := range strings.Fields(c[1]) {
			id := c[0]
			want := []string{id, api, "istest", "false", "false", id + ": Unexpected token '" + c[2] + "'.", api, "n/a", "n/a"}
			if line >= len(rows) || !slices.Equal(rows[line], want) {
				t.Fatalf("missing compile rejection for %s at API %s on line %d", id, api, line+2)
			}
			line++
			controls[api] = append(controls[api], fmt.Sprintf(
				"@IsTest static void %s() { System.assertEquals('%s', %s()); }", id, c[4], c[3]))
		}
	}
	if line != len(rows) {
		t.Fatalf("unmatched capture on line %d", line+2)
	}

	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			classes := tier2ProbeClasses(t, dir)
			classes["MetricObserver"] = `@IsTest private class MetricObserver {
				@IsTest static void loaded() {
					System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', MetricWriter.observeInsert());
				}
			` + strings.Join(controls[api], "\n") + "}"
			index := nativeBoundaryIndexWithClassAPIs(t, api, classes, nil, map[string]string{"MetricRelay": "67.0"},
				nativeBoundaryMetadata{scratchDefinition: plainLookupOrg})
			report := Run(index, Options{SelectedClasses: []string{"MetricObserver"}, NoDiskCache: true, Parallelism: 1})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1+len(controls[api]) {
				t.Fatalf("incomplete saved test run: %+v", report.Summary())
			}
			for _, result := range report.Suites[0].Cases {
				t.Run(result.MethodName, func(t *testing.T) {
					if result.Status != testreport.StatusPass || result.Problem != nil {
						t.Fatalf("%s: %+v", result.Status, result.Problem)
					}
				})
			}
		})
	}
}

// Salesforce rejects every insert of the object in an org without Optimizer,
// whatever the route, version or input.
//
// NATIVE L2Bnd, L2Bnb internal/apextest/testdata/conformance/insert_related_records/org.tsv part 6
func TestSavedMetricsInsertOtherRoutes(t *testing.T) {
	const loaded = `String observed = 'success';
		try { insert new List<SObject>{OrgMetric.SObjectType.newSObject(null, true)}; }
		catch (DmlException e) { observed = e.getDmlMessage(0); }
		System.assertEquals('Error inserting OrgMetric object. OptimizerAppEnabled set to false.', observed);`
	t.Run("anonymous", func(t *testing.T) {
		index := nativeBoundaryIndexWithClassAPIs(t, "68.0", nil, nil, nil, nativeBoundaryMetadata{scratchDefinition: plainLookupOrg})
		org := orgFromIndex(index)
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
		if _, err := runAnonymousObservation(t, runner, index, loaded, "68.0"); err != nil {
			t.Fatal(err)
		}
	})
	const other = `
		Schema.SObjectType token = Schema.getGlobalDescribe().get('OrgMetric');
		SObject original = token.newSObject(null, true);
		SObject explicitNull = token.newSObject(null, true);
		explicitNull.put('FeatureType', null);
		for (List<SObject> rows : new List<List<SObject>>{
			new List<SObject>{new OrgMetric(), token.newSObject(null, false)},
			new List<SObject>{token.newSObject(null, true), new OrgMetric()},
			new List<OrgMetric>{(OrgMetric)token.newSObject(null, true)},
			new List<SObject>{original.clone()},
			new List<SObject>{original, explicitNull}
		}) {
			for (Database.SaveResult result : Database.insert(rows, false)) {
				System.assertEquals(StatusCode.INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY, result.getErrors()[0].getStatusCode());
			}
		}
		for (Database.SaveResult result : Database.insert(new List<SObject>{token.newSObject(null, true)}, false, AccessLevel.SYSTEM_MODE)) {
			System.assert(!result.isSuccess());
		}
	`
	for _, tc := range []struct{ name, api, org, body string }{
		{"unobservedVersion", "66.0", plainLookupOrg, loaded},
		{"otherEdition", "68.0", `{"edition":"Enterprise"}`, loaded},
		{"otherInputs", "68.0", plainLookupOrg, other},
	} {
		t.Run(tc.name, func(t *testing.T) {
			classes := map[string]string{
				"Probe":  "@IsTest private class Probe { @IsTest static void checkInsert() { Writer.write(); } }",
				"Writer": "@IsTest public without sharing class Writer { public static void write() {" + tc.body + "} }",
			}
			if _, problem := runTier2SavedProbeWithShape(t, tc.api, classes, "Probe", "checkInsert", tc.org); problem != nil {
				t.Fatalf("%+v", problem)
			}
		})
	}

	// Unrelated project contents leave the captured route intact. Automation
	// on the inserted object has no native result; it runs before the error.
	for _, tc := range []struct{ name, file, metadata, want string }{
		{"unrelated", "classes/OrgMetric.cls", "public class OrgMetric {}",
			"INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY"},
		{"trigger", "triggers/CheckMetric.trigger",
			"trigger CheckMetric on OrgMetric (before insert) { System.assertEquals(1, Trigger.size); }",
			"INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY"},
		{"flow", "flows/FindAccount.flow-meta.xml", `<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
			<apiVersion>68.0</apiVersion><processType>AutoLaunchedFlow</processType><status>Active</status>
			<start><object>OrgMetric</object><triggerType>RecordBeforeSave</triggerType><recordTriggerType>Create</recordTriggerType>
			<connector><targetReference>Find</targetReference></connector></start>
			<recordLookups><name>Find</name><object>Account</object><getFirstRecordOnly>true</getFirstRecordOnly>
			<storeOutputAutomatically>true</storeOutputAutomatically></recordLookups></Flow>`,
			"INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"app","default":true},{"path":"extra"}]}`)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), plainLookupOrg)
			writeFile(t, filepath.Join(root, "config/extra/README.md"), "Additional configuration")
			writeFile(t, filepath.Join(root, "extra/main/default", tc.file), tc.metadata)
			class := filepath.Join(root, "app/main/default/classes/SetupTest.cls")
			writeFile(t, class+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")
			writeFile(t, class, fmt.Sprintf(`
				@IsTest private without sharing class SetupTest {
					@IsTest static void check() {
						System.assertEquals('%s', write());
					}
					static String write() {
						SObject row = Schema.getGlobalDescribe().get('OrgMetric').newSObject(null, true);
						List<SObject> batch = new List<SObject>{row};
						try { /* default mode */ insert batch; }
						catch (DmlException failure) { return String.valueOf(failure.getDmlType(0)); }
						return 'success';
					}
				}`, tc.want))
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("%+v: %s", summary, firstRunProblem(run))
			}
		})
	}
}
