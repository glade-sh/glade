package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// Replay each submitted class unchanged. For a failed assertion the observed
// value is in the native exception, including the successful partial insert.
// NATIVE request_path_filter internal/apextest/testdata/conformance/saved_request_operations/org.tsv:2 istest 65.0
// NATIVE request_path_filter internal/apextest/testdata/conformance/saved_request_operations/org.tsv:3 istest 66.0
// NATIVE request_path_filter internal/apextest/testdata/conformance/saved_request_operations/org.tsv:4 istest 67.0
// NATIVE request_path_filter internal/apextest/testdata/conformance/saved_request_operations/org.tsv:5 istest 68.0
// NATIVE request_sharing_helper internal/apextest/testdata/conformance/saved_request_operations/org.tsv:6 istest 65.0
// NATIVE request_sharing_helper internal/apextest/testdata/conformance/saved_request_operations/org.tsv:7 istest 66.0
// NATIVE request_sharing_helper internal/apextest/testdata/conformance/saved_request_operations/org.tsv:8 istest 67.0
// NATIVE request_sharing_helper internal/apextest/testdata/conformance/saved_request_operations/org.tsv:9 istest 68.0
// NATIVE request_typed_read internal/apextest/testdata/conformance/saved_request_operations/org.tsv:10 istest 65.0
// NATIVE request_typed_read internal/apextest/testdata/conformance/saved_request_operations/org.tsv:11 istest 66.0
// NATIVE request_typed_read internal/apextest/testdata/conformance/saved_request_operations/org.tsv:12 istest 67.0
// NATIVE request_typed_read internal/apextest/testdata/conformance/saved_request_operations/org.tsv:13 istest 68.0
// NATIVE request_put_previous internal/apextest/testdata/conformance/saved_request_operations/org.tsv:14 istest 65.0
// NATIVE request_put_previous internal/apextest/testdata/conformance/saved_request_operations/org.tsv:15 istest 66.0
// NATIVE request_put_previous internal/apextest/testdata/conformance/saved_request_operations/org.tsv:16 istest 67.0
// NATIVE request_put_previous internal/apextest/testdata/conformance/saved_request_operations/org.tsv:17 istest 68.0
// NATIVE request_partial_insert internal/apextest/testdata/conformance/saved_request_operations/org.tsv:18 istest 65.0
// NATIVE request_partial_insert internal/apextest/testdata/conformance/saved_request_operations/org.tsv:19 istest 66.0
// NATIVE request_partial_insert internal/apextest/testdata/conformance/saved_request_operations/org.tsv:20 istest 67.0
// NATIVE request_partial_insert internal/apextest/testdata/conformance/saved_request_operations/org.tsv:21 istest 68.0
// NATIVE request_deleted_read internal/apextest/testdata/conformance/saved_request_operations/org.tsv:22 istest 65.0
// NATIVE request_deleted_read internal/apextest/testdata/conformance/saved_request_operations/org.tsv:23 istest 66.0
// NATIVE request_deleted_read internal/apextest/testdata/conformance/saved_request_operations/org.tsv:24 istest 67.0
// NATIVE request_deleted_read internal/apextest/testdata/conformance/saved_request_operations/org.tsv:25 istest 68.0
func TestSavedRequestLookupOperations(t *testing.T) {
	replaySavedRequestProbes(t, "testdata/conformance/saved_request_operations", 24)
}

// Each probe assigns the parent dynamically on a new record. Every insert
// overload saves it, and SObject.get returns the assigned Id.
// NATIVE request_scalar_statement internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:2 istest 65.0
// NATIVE request_scalar_statement internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:3 istest 66.0
// NATIVE request_scalar_statement internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:4 istest 67.0
// NATIVE request_scalar_statement internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:5 istest 68.0
// NATIVE request_partial_linked internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:6 istest 65.0
// NATIVE request_partial_linked internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:7 istest 66.0
// NATIVE request_partial_linked internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:8 istest 67.0
// NATIVE request_partial_linked internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:9 istest 68.0
// NATIVE request_default_scalar internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:10 istest 65.0
// NATIVE request_default_scalar internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:11 istest 66.0
// NATIVE request_default_scalar internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:12 istest 67.0
// NATIVE request_default_scalar internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:13 istest 68.0
// NATIVE request_partial_list internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:14 istest 65.0
// NATIVE request_partial_list internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:15 istest 66.0
// NATIVE request_partial_list internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:16 istest 67.0
// NATIVE request_partial_list internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:17 istest 68.0
// NATIVE request_blank_partial internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:18 istest 65.0
// NATIVE request_blank_partial internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:19 istest 66.0
// NATIVE request_blank_partial internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:20 istest 67.0
// NATIVE request_blank_partial internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:21 istest 68.0
// NATIVE request_dynamic_get internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:22 istest 65.0
// NATIVE request_dynamic_get internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:23 istest 66.0
// NATIVE request_dynamic_get internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:24 istest 67.0
// NATIVE request_dynamic_get internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:25 istest 68.0
func TestSavedRequestLookupInsertShapes(t *testing.T) {
	replaySavedRequestProbes(t, "testdata/conformance/saved_request_insert_shapes", 24)
}

// Database.insert(records) with a one-row list and no allOrNone argument
// saves the parent lookup like the scalar Database.insert(record).
// NATIVE request_default_list internal/apextest/testdata/conformance/saved_request_insert_list/org.tsv:2 istest 65.0
// NATIVE request_default_list internal/apextest/testdata/conformance/saved_request_insert_list/org.tsv:3 istest 66.0
// NATIVE request_default_list internal/apextest/testdata/conformance/saved_request_insert_list/org.tsv:4 istest 67.0
// NATIVE request_default_list internal/apextest/testdata/conformance/saved_request_insert_list/org.tsv:5 istest 68.0
func TestSavedRequestLookupInsertList(t *testing.T) {
	replaySavedRequestProbes(t, "testdata/conformance/saved_request_insert_list", 4)
}

func replaySavedRequestProbes(t *testing.T, dir string, want int) {
	t.Helper()
	probes := map[string]string{}
	for _, c := range readReleaseGateTSV(t, dir+"/cases.tsv", "id,route,source,apis") {
		source, err := os.ReadFile(filepath.Join(dir, c[2]))
		if err != nil {
			t.Fatal(err)
		}
		for _, api := range strings.Fields(c[3]) {
			probes[c[0]+"/"+api] = string(source)
		}
	}
	rows := readReleaseGateTSV(t, dir+"/org.tsv", "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	if len(rows) != want || len(rows) != len(probes) {
		t.Fatalf("got %d native outcomes for %d probes", len(rows), len(probes))
	}
	for i, row := range rows {
		id, api := row[0], row[1]
		key := id + "/" + api
		source, ok := probes[key]
		if !ok || row[2] != "istest" || row[3] != "true" || row[6] != api || row[7] != "n/a" || row[8] != "n/a" {
			t.Fatalf("unexpected org.tsv:%d: %q", i+2, row)
		}
		delete(probes, key)
		t.Run(key, func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, api, map[string]string{id: source}, nil, nil,
				nativeBoundaryMetadata{scratchDefinition: plainLookupOrg})
			if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("compilation: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: []string{id}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one result: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if row[4] == "Passed" && row[5] == "probe=Pass" && problem == nil && run.Summary().Passed == 1 {
				return
			}
			if row[4] != "Failed" || problem == nil || row[5] != "probe=Fail "+problem.Type+": "+problem.Message {
				t.Fatalf("native %s, Glade %+v", row[5], problem)
			}
		})
	}
}

// NATIVE lookup-order internal/apextest/testdata/conformance/nulls_order_standard_lookups/org.tsv:545 saved 67.0
func TestSavedRequestLookupOrdering(t *testing.T) {
	const classes = nullsOrderStandardLookupsFixture + "/project/force-app/main/default/classes"
	for _, row := range nullsOrderRows(t) {
		if row.api != "67.0" || row.object != "DevopsRequestInfo" || row.field != "ParentRequestInfoId" || row.source != "generic" {
			continue
		}
		message := runTier2LookupMethod(t, classes, row.api, "NullProbe67_03", "m02", "NullCore67",
			nativeBoundaryMetadata{scratchDefinition: plainLookupOrg})
		observation, ok := tier2DMLCapture(t, message)[row.field].(map[string]any)
		if !ok || observation["skip"] != nil || !nullsOrderEqual(nullsOrderOf(observation), nullsOrderOf(row.observation)) {
			t.Fatalf("native %v, Glade %s", nullsOrderOf(row.observation), message)
		}
		return
	}
	t.Fatal("missing native request ordering")
}
