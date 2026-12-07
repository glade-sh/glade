package apextest

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Native rows: testdata/conformance/dml_envelope_insert/org.tsv and
// dml_envelope_other/org.tsv (APIs 62.0 and 67.0, anonymous and isTest).
func TestDMLEnvelopeInsertNativeConformance(t *testing.T) {
	runInnerTypeNativeConformanceWithComparison(t, "dml_envelope_insert", "DmlEnvelopeInsertProbeTest", compareObservedMap, "62.0", "67.0")
}

func TestDMLEnvelopeOtherNativeConformance(t *testing.T) {
	runInnerTypeNativeConformanceWithComparison(t, "dml_envelope_other", "DmlEnvelopeOtherProbeTest", compareObservedMap, "62.0", "67.0")
}

// Saved-test captures in chunk-03 rows 153–161 and chunk-04 rows 267–275
// cover the legacy exception type and the API 58 boundary.
func TestUserModeDMLRowExceptionVersionNativeConformance(t *testing.T) {
	const missingName = "REQUIRED_FIELD_MISSING, Required fields are missing: [Name]: [Name]"
	const insert = "Insert failed. First exception on row 0; first error: " + missingName
	for _, tc := range []struct {
		family, class string
		messages      map[string]string
	}{
		{"dml_envelope_insert", "DmlEnvelopeInsertProbeTest", map[string]string{
			"db1u_req_acc": insert,
			"dblu_req_acc": insert,
		}},
		{"dml_envelope_other", "DmlEnvelopeOtherProbeTest", map[string]string{
			"ups_user_req":      "Upsert failed. First exception on row 0; first error: REQUIRED_FIELD_MISSING, Required fields are missing: [Name, StageName, CloseDate]: [Name, StageName, CloseDate]",
			"upd_user_nullname": "Update failed. First exception on row 0 with id <live>; first error: " + missingName,
			"del_user_gone":     "Delete failed. First exception on row 0 with id <gone>; first error: ENTITY_IS_DELETED, entity is deleted: []",
		}},
	} {
		for _, api := range []string{"50.0", "57.0", "58.0"} {
			t.Run(tc.family+"/"+api, func(t *testing.T) {
				project := filepath.Join("testdata", "conformance", tc.family, "project")
				root := copyNativeBehaviorProject(t, project, api)
				result := runReportedExceptionMethod(t, loadTestIndex(t, root), tc.class+".observe")
				if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
					t.Fatalf("missing observation: %+v", result.Problem)
				}
				_, payload, found := strings.Cut(result.Problem.Message, "OBS|")
				var got map[string]string
				if !found || json.Unmarshal([]byte(payload), &got) != nil {
					t.Fatal("invalid DML observation")
				}
				exceptionType := "System.SecurityException"
				if api == "58.0" {
					exceptionType = "System.DmlException"
				}
				for key, message := range tc.messages {
					if want := exceptionType + "|" + message; got[key] != want {
						t.Errorf("%s: got %q, want %q", key, got[key], want)
					}
				}
			})
		}
	}
}

// compareObservedMap reports each differing case by name.
func compareObservedMap(t *testing.T, got, want any) {
	t.Helper()
	actual, actualOK := got.(map[string]any)
	expected, expectedOK := want.(map[string]any)
	if !actualOK || !expectedOK {
		t.Fatalf("invalid observation: native=%v; Glade=%v", want, got)
	}
	keys := make([]string, 0, len(expected))
	for key := range expected {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if fmt.Sprint(actual[key]) != fmt.Sprint(expected[key]) {
			t.Errorf("%s: native=%v; Glade=%v", key, expected[key], actual[key])
		}
	}
	if len(actual) != len(expected) {
		t.Errorf("case count: native=%d; Glade=%d", len(expected), len(actual))
	}
}

// Native rows: testdata/conformance/json_sobject_scalar_mismatch/org.tsv.
func TestJSONSObjectScalarMismatchNativeConformance(t *testing.T) {
	runInnerTypeNativeConformanceWithComparison(t, "json_sobject_scalar_mismatch", "JsonScalarMismatchProbeTest", compareObservedMap, "62.0", "67.0")
}
