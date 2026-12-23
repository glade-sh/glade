package apextest

import (
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// Each probe inserts one default-loaded record from a saved test without
// sharing in a plain Developer org. The DML error is pinned for clone,
// factory, stripped, setup and DML-option routes. A scan summary cleared
// after an explicit write ends the test with an uncatchable platform fault.
//
// NATIVE metric_bulk_clone internal/apextest/testdata/conformance/saved_metric_insert_routes/org.tsv:2 istest 62.0
// NATIVE metric_bulk_clone internal/apextest/testdata/conformance/saved_metric_insert_routes/org.tsv:3 istest 67.0
// NATIVE metric_bulk_clone internal/apextest/testdata/conformance/saved_metric_insert_routes/org.tsv:4 istest 68.0
// NATIVE scan_cleared internal/apextest/testdata/conformance/saved_metric_insert_routes/org.tsv:5 istest 62.0
// NATIVE scan_cleared internal/apextest/testdata/conformance/saved_metric_insert_routes/org.tsv:6 istest 67.0
// NATIVE scan_cleared internal/apextest/testdata/conformance/saved_metric_insert_routes/org.tsv:7 istest 68.0
// NATIVE metric_factory_api internal/apextest/testdata/conformance/saved_metric_insert_routes/org.tsv:8 istest 68.0
// NATIVE metric_strip internal/apextest/testdata/conformance/saved_metric_insert_routes/org.tsv:9 istest 62.0
// NATIVE metric_strip internal/apextest/testdata/conformance/saved_metric_insert_routes/org.tsv:10 istest 67.0
// NATIVE metric_strip internal/apextest/testdata/conformance/saved_metric_insert_routes/org.tsv:11 istest 68.0
// NATIVE metric_test_setup internal/apextest/testdata/conformance/saved_metric_insert_routes/org.tsv:12 istest 62.0
// NATIVE metric_test_setup internal/apextest/testdata/conformance/saved_metric_insert_routes/org.tsv:13 istest 67.0
// NATIVE metric_test_setup internal/apextest/testdata/conformance/saved_metric_insert_routes/org.tsv:14 istest 68.0
// NATIVE metric_options internal/apextest/testdata/conformance/saved_metric_insert_routes/org.tsv:15 istest 62.0
// NATIVE metric_options internal/apextest/testdata/conformance/saved_metric_insert_routes/org.tsv:16 istest 67.0
// NATIVE metric_options internal/apextest/testdata/conformance/saved_metric_insert_routes/org.tsv:17 istest 68.0
func TestSavedMetricsInsertNativeRoutes(t *testing.T) {
	runSavedMetricInsertCapture(t, "testdata/conformance/saved_metric_insert_routes", 16, 6)
}

// Each probe writes OrgMetricId on a newSObject(null, true) scan summary,
// clears it and inserts it from a helper of a saved test without sharing.
// The written value, a second cleared row, a typed assignment and a catch
// (Exception) handler all keep the uncatchable platform fault. A
// List.deepClone() copy of the cleared row instead ends the test with an
// UnexpectedException that the DmlException handler does not catch.
//
// NATIVE scan_cleared_value internal/apextest/testdata/conformance/saved_metric_insert_cleared/org.tsv:2 istest 62.0
// NATIVE scan_cleared_value internal/apextest/testdata/conformance/saved_metric_insert_cleared/org.tsv:3 istest 67.0
// NATIVE scan_cleared_value internal/apextest/testdata/conformance/saved_metric_insert_cleared/org.tsv:4 istest 68.0
// NATIVE scan_cleared_pair internal/apextest/testdata/conformance/saved_metric_insert_cleared/org.tsv:5 istest 62.0
// NATIVE scan_cleared_pair internal/apextest/testdata/conformance/saved_metric_insert_cleared/org.tsv:6 istest 67.0
// NATIVE scan_cleared_pair internal/apextest/testdata/conformance/saved_metric_insert_cleared/org.tsv:7 istest 68.0
// NATIVE scan_cleared_deep_clone internal/apextest/testdata/conformance/saved_metric_insert_cleared/org.tsv:8 istest 62.0
// NATIVE scan_cleared_deep_clone internal/apextest/testdata/conformance/saved_metric_insert_cleared/org.tsv:9 istest 67.0
// NATIVE scan_cleared_deep_clone internal/apextest/testdata/conformance/saved_metric_insert_cleared/org.tsv:10 istest 68.0
// NATIVE scan_cleared_catch_all internal/apextest/testdata/conformance/saved_metric_insert_cleared/org.tsv:11 istest 62.0
// NATIVE scan_cleared_catch_all internal/apextest/testdata/conformance/saved_metric_insert_cleared/org.tsv:12 istest 67.0
// NATIVE scan_cleared_catch_all internal/apextest/testdata/conformance/saved_metric_insert_cleared/org.tsv:13 istest 68.0
// NATIVE scan_cleared_typed internal/apextest/testdata/conformance/saved_metric_insert_cleared/org.tsv:14 istest 62.0
// NATIVE scan_cleared_typed internal/apextest/testdata/conformance/saved_metric_insert_cleared/org.tsv:15 istest 67.0
// NATIVE scan_cleared_typed internal/apextest/testdata/conformance/saved_metric_insert_cleared/org.tsv:16 istest 68.0
func TestSavedMetricsInsertClearedNative(t *testing.T) {
	runSavedMetricInsertCapture(t, "testdata/conformance/saved_metric_insert_cleared", 15, 5)
}

// The captured deep-copy shape keeps its UnexpectedException when the
// handler catches Exception, and when the helper runs between
// Test.startTest() and Test.stopTest(). The handler does not run.
//
// NATIVE scan_copy_catch_all internal/apextest/testdata/conformance/saved_metric_insert_cleared_copy/org.tsv:2 istest 62.0
// NATIVE scan_copy_catch_all internal/apextest/testdata/conformance/saved_metric_insert_cleared_copy/org.tsv:3 istest 67.0
// NATIVE scan_copy_catch_all internal/apextest/testdata/conformance/saved_metric_insert_cleared_copy/org.tsv:4 istest 68.0
// NATIVE scan_copy_start_test internal/apextest/testdata/conformance/saved_metric_insert_cleared_copy/org.tsv:5 istest 62.0
// NATIVE scan_copy_start_test internal/apextest/testdata/conformance/saved_metric_insert_cleared_copy/org.tsv:6 istest 67.0
// NATIVE scan_copy_start_test internal/apextest/testdata/conformance/saved_metric_insert_cleared_copy/org.tsv:7 istest 68.0
func TestSavedMetricsInsertClearedCopyNative(t *testing.T) {
	runSavedMetricInsertCapture(t, "testdata/conformance/saved_metric_insert_cleared_copy", 6, 2)
}

func runSavedMetricInsertCapture(t *testing.T, dir string, wantRows, wantCases int) {
	t.Helper()
	rows := readReleaseGateTSV(t, dir+"/org.tsv", "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	cases := readReleaseGateTSV(t, dir+"/cases.tsv", "id,route,source,apis")
	if len(rows) != wantRows || len(cases) != wantCases {
		t.Fatalf("got %d native rows for %d inputs", len(rows), len(cases))
	}
	incident := regexp.MustCompile(`^Internal Salesforce Error: [0-9]+-[0-9]+ \(1709832719\) \(1709832719\)$`)
	byAPI := map[string][][]string{}
	var line int
	for _, c := range cases {
		for _, api := range strings.Fields(c[3]) {
			if line >= len(rows) {
				t.Fatalf("missing row for %s at API %s", c[0], api)
			}
			row := rows[line]
			if row[0] != c[0] || row[1] != api || row[2] != c[1] || row[3] != "true" || row[6] != api || c[2] != c[0]+".cls" {
				t.Fatalf("unexpected capture on line %d: %v", line+2, row)
			}
			byAPI[api] = append(byAPI[api], row)
			line++
		}
	}
	if line != len(rows) {
		t.Fatalf("unmatched capture on line %d", line+2)
	}

	classes := tier2ProbeClasses(t, dir)
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			var selected []string
			for _, row := range byAPI[api] {
				selected = append(selected, row[0])
			}
			index := nativeBoundaryIndexWithClassAPIs(t, api, classes, nil, map[string]string{"EvergreenFactory": "66.0"},
				nativeBoundaryMetadata{scratchDefinition: plainLookupOrg})
			report := Run(index, Options{SelectedClasses: selected, NoDiskCache: true, Parallelism: 1})
			results := map[string]testreport.Case{}
			for _, suite := range report.Suites {
				for _, result := range suite.Cases {
					results[result.ClassName+"."+result.MethodName] = result
				}
			}
			for _, row := range byAPI[api] {
				t.Run(row[0], func(t *testing.T) {
					method, verdict, _ := strings.Cut(row[5], "=")
					result, ok := results[row[0]+"."+method]
					if !ok {
						t.Fatalf("no result for %s.%s: %+v", row[0], method, report.Summary())
					}
					switch {
					case row[4] == "Passed" && verdict == "Pass":
						if result.Status != testreport.StatusPass || result.Problem != nil {
							t.Fatalf("native passed; Glade %s: %+v", result.Status, result.Problem)
						}
					case row[4] == "Failed" && incident.MatchString(strings.TrimPrefix(verdict, "Fail ")):
						if result.Status != testreport.StatusFail || result.Problem == nil ||
							result.Problem.Type != "" || !incident.MatchString(result.Problem.Message) {
							t.Fatalf("native platform fault; Glade %s: %+v", result.Status, result.Problem)
						}
					case row[4] == "Failed" && strings.HasPrefix(verdict, "Fail System.UnexpectedException: "):
						message := strings.TrimPrefix(verdict, "Fail System.UnexpectedException: ")
						if result.Status != testreport.StatusFail || result.Problem == nil ||
							result.Problem.Type != "System.UnexpectedException" || result.Problem.Message != message {
							t.Fatalf("native UnexpectedException; Glade %s: %+v", result.Status, result.Problem)
						}
					default:
						t.Fatalf("unmodeled native outcome %q", row[5])
					}
				})
			}
		})
	}
}

// Cleared records outside the captured platform fault get the error of every
// other insert of these objects.
//
// NATIVE L2Bnd internal/apextest/testdata/conformance/insert_related_records/org.tsv part 6
func TestSavedMetricsInsertClearedBoundaries(t *testing.T) {
	const writer = `@IsTest public without sharing class Writer {
		static Schema.SObjectType token(String name) { return Schema.getGlobalDescribe().get(name); }
		static String observe(List<SObject> rows) {
			try { insert rows; }
			catch (DmlException problem) { return String.valueOf(problem.getDmlType(0)); }
			return 'success';
		}
		public static String clearedUntouched() {
			SObject item = token('OrgMetricScanSummary').newSObject(null, true);
			item.clear();
			return observe(new List<SObject>{item});
		}
		public static String clearedMetric() {
			SObject item = token('OrgMetric').newSObject(null, true);
			item.put('FeatureType', null);
			item.clear();
			return observe(new List<SObject>{item});
		}
		public static String rewrittenAfterClear() {
			SObject item = token('OrgMetricScanSummary').newSObject(null, true);
			item.put('OrgMetricId', null);
			item.clear();
			item.put('OrgMetricId', null);
			return observe(new List<SObject>{item});
		}
		public static String clearedWithUntouched() {
			SObject item = token('OrgMetricScanSummary').newSObject(null, true);
			item.put('OrgMetricId', null);
			item.clear();
			return observe(new List<SObject>{item, token('OrgMetricScanSummary').newSObject(null, true)});
		}
		static SObject clearedAfterWrite() {
			SObject item = token('OrgMetricScanSummary').newSObject(null, true);
			item.put('OrgMetricId', null);
			item.clear();
			return item;
		}
		public static String mapDeepClone() {
			List<SObject> rows = new List<SObject>();
			rows.addAll(new Map<Integer, SObject>{0 => clearedAfterWrite()}.deepClone().values());
			return observe(rows);
		}
		public static String deepCloneWithOriginal() {
			SObject item = clearedAfterWrite();
			List<SObject> rows = new List<SObject>{item}.deepClone();
			rows.add(item);
			return observe(rows);
		}
		// Deep copies other than the captured one keep the ordinary error.
		public static String copyValueWritten() {
			SObject item = token('OrgMetricScanSummary').newSObject(null, true);
			item.put('OrgMetricId', UserInfo.getUserId());
			item.clear();
			return observe(new List<SObject>{item}.deepClone());
		}
		public static String copyPair() {
			return observe(new List<SObject>{clearedAfterWrite(), clearedAfterWrite()}.deepClone());
		}
		public static String copyTypedWrite() {
			OrgMetricScanSummary item = (OrgMetricScanSummary) token('OrgMetricScanSummary').newSObject(null, true);
			item.OrgMetricId = null;
			item.clear();
			return observe(new List<SObject>{item}.deepClone());
		}
		public static String copyWithOptions() {
			return observe(new List<SObject>{clearedAfterWrite()}.deepClone(true, true, true));
		}
		public static String copyOfCopy() {
			return observe(new List<SObject>{clearedAfterWrite()}.deepClone().deepClone());
		}
		public static String shallowOfCopy() {
			return observe(new List<SObject>{clearedAfterWrite()}.deepClone().clone());
		}
		public static String clearedBlank() {
			SObject item = token('OrgMetricScanSummary').newSObject(null, false);
			item.put('OrgMetricId', null);
			item.clear();
			return observe(new List<SObject>{item});
		}
	}`
	const checks = `
		System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', Writer.clearedUntouched());
		System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', Writer.clearedMetric());
		System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', Writer.rewrittenAfterClear());
		System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', Writer.clearedWithUntouched());
		System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', Writer.clearedBlank());
		System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', Writer.mapDeepClone());
		System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', Writer.deepCloneWithOriginal());
		System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', Writer.copyValueWritten());
		System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', Writer.copyPair());
		System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', Writer.copyTypedWrite());
		System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', Writer.copyWithOptions());
		System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', Writer.copyOfCopy());
		System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', Writer.shallowOfCopy());`
	const captured = `
		SObject item = Schema.getGlobalDescribe().get('OrgMetricScanSummary').newSObject(null, true);
		item.put('OrgMetricId', null);
		item.clear();
		List<SObject> rows = new List<SObject>{item};
		String observed = 'success';
		try { insert rows; }
		catch (DmlException problem) { observed = String.valueOf(problem.getDmlType(0)); }
		System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', observed);`
	for _, tc := range []struct{ name, api, sharing, body string }{
		{"otherShapes", "68.0", "without sharing", checks},
		{"unobservedVersion", "66.0", "without sharing", captured},
		{"withSharing", "68.0", "with sharing", captured},
	} {
		t.Run(tc.name, func(t *testing.T) {
			classes := map[string]string{
				"Writer": writer,
				"Probe":  "@IsTest private " + tc.sharing + " class Probe { @IsTest static void check() {" + tc.body + "} }",
			}
			if _, problem := runTier2SavedProbeWithShape(t, tc.api, classes, "Probe", "check", plainLookupOrg); problem != nil {
				t.Fatalf("%+v", problem)
			}
		})
	}
	t.Run("anonymous", func(t *testing.T) {
		index := nativeBoundaryIndexWithClassAPIs(t, "68.0", nil, nil, nil, nativeBoundaryMetadata{scratchDefinition: plainLookupOrg})
		org := orgFromIndex(index)
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
		if _, err := runAnonymousObservation(t, runner, index, captured, "68.0"); err != nil {
			t.Fatal(err)
		}
	})
}
