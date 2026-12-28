package sema

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func replaySavedCompileRows(t *testing.T, dir string, count int) {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + dir + "/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases map[string]string
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	table, err := os.ReadFile("testdata/" + dir + "/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(table)), "\n")[1:]
	if len(rows) != count {
		t.Fatalf("%d rows, expected %d", len(rows), count)
	}
	for _, line := range rows {
		row := strings.Split(line, "\t")
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			source := cases[row[0]]
			if source == "" {
				t.Fatal("missing source")
			}
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{row[0] + ".cls": source}, row[1])
			if row[2] == "true" {
				if result.HasErrors() {
					t.Errorf("expected success, got %+v", result.Diagnostics)
				}
				return
			}
			if !result.HasErrors() || len(result.Diagnostics) != 1 || row[0]+": "+result.Diagnostics[0].Message != row[3] {
				t.Errorf("want %s, got %+v", row[3], result.Diagnostics)
			}
		})
	}
}

// NATIVE testdata/exception_base/org.tsv:2-21 saved
func TestExceptionBaseCallsNativeConformance(t *testing.T) {
	replaySavedCompileRows(t, "exception_base", 20)
}

// NATIVE testdata/list_subscript/org.tsv:2-25 saved
func TestListSubscriptNativeConformance(t *testing.T) {
	replaySavedCompileRows(t, "list_subscript", 24)
}

// NATIVE testdata/query_expressions/org.tsv:2-41 saved
func TestStaticQueryExpressionsNativeConformance(t *testing.T) {
	replaySavedCompileRows(t, "query_expressions", 40)
}

// NATIVE testdata/safe_write_reads/org.tsv:2-17 saved
func TestSafeWriteReadsNativeConformance(t *testing.T) {
	replaySavedCompileRows(t, "safe_write_reads", 16)
}

// NATIVE testdata/loop_record_scope/org.tsv:2-13 saved
func TestRecordLoopTypeNativeConformance(t *testing.T) {
	replaySavedCompileRows(t, "loop_record_scope", 12)
}

// NATIVE testdata/field_add_error/org.tsv:2-57 saved
func TestFieldAddErrorNativeConformance(t *testing.T) {
	replaySavedCompileRows(t, "field_add_error", 56)
}

// NATIVE testdata/list_copy/org.tsv:2-73 saved
func TestListCopyTypeNativeConformance(t *testing.T) {
	replaySavedCompileRows(t, "list_copy", 72)
}

// NATIVE testdata/collection_comparison/org.tsv:2-73 saved
func TestCollectionKeyComparisonNativeConformance(t *testing.T) {
	replaySavedCompileRows(t, "collection_comparison", 72)
}

// NATIVE testdata/exception_parent/org.tsv:2-13 saved
func TestExceptionParentNativeConformance(t *testing.T) {
	replaySavedCompileRows(t, "exception_parent", 12)
}

// NATIVE testdata/loop_collections/org.tsv:2-13 saved
func TestLoopCollectionsNativeConformance(t *testing.T) {
	replaySavedCompileRows(t, "loop_collections", 12)
}

// NATIVE testdata/iterable_assignment/org.tsv:2-121 saved
func TestIterableAssignmentBoundaryNativeConformance(t *testing.T) {
	replaySavedCompileRows(t, "iterable_assignment", 120)
}

// NATIVE testdata/batch_iterable/org.tsv:2-61 saved
func TestBatchIterableBoundaryNativeConformance(t *testing.T) {
	replaySavedCompileRows(t, "batch_iterable", 60)
}

// NATIVE internal/apextest/testdata/conformance/setup_catalog/org.tsv:6,11,16,21,26,31,186,191
func TestLoopOverRecordChildren(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		files := map[string]string{"ReadChildren.cls": `public class ReadChildren {
			public static void scan(EntityDefinition row) {
				for (FieldDefinition field : row.getSObjects('Fields')) {
					String name = field.DeveloperName;
				}
			}
		}`}
		if result := analyzeDeclarationProjectWithAPIVersion(t, files, api); result.HasErrors() {
			t.Errorf("%s: %v", api, result.Diagnostics)
		}
	}
}

// NATIVE testdata/loop_sources/org.tsv:2-49 saved
func TestRecordLoopSourcesNativeConformance(t *testing.T) {
	replaySavedCompileRows(t, "loop_sources", 48)
}
