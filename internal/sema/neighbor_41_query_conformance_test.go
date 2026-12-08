package sema

import (
	"fmt"
	"strings"
	"testing"
)

func TestInlineSOQLFieldTriviaNativeConformance(t *testing.T) {
	index := neighborFieldIndex()
	queries := map[string]string{

		"alias":      "SELECT a." + neighborNamespacedField + " FROM Account a",
		"comment":    "SELECT /* G5 synthetic */ " + neighborNamespacedField + " FROM Account",
		"line-break": "SELECT\n    Account." + neighborNamespacedField + "\nFROM Contact",
	}
	for _, row := range readNeighborFieldRows(t, "41") {
		variant := strings.Split(row[0], "_")[1]
		t.Run(variant+"/"+row[1], func(t *testing.T) {
			result := AnalyzeAnonymous(index, "System.debug(["+queries[variant]+"]);", row[1])
			want, location, ok := strings.Cut(strings.TrimPrefix(row[5], "compile "), " at SOQL ")
			if !ok {
				t.Fatalf("no native query position in %q", row[5])
			}
			column := strings.TrimPrefix(location, "1:")
			for _, diagnostic := range result.Diagnostics {
				message := diagnostic.Message + " " + diagnostic.NativeMessage
				if strings.Contains(message, want) && strings.Contains(message, "Row:1:Column:"+column+" ") {

					return
				}
			}
			t.Fatalf("native %s; Glade diagnostics %#v", row[5], result.Diagnostics)
		})
	}
}

func TestInlineSOQLRelationshipDiagnosticSkipsIgnoredText(t *testing.T) {
	index := neighborFieldIndex()
	depth := strings.Repeat("Parent.", 6)
	const missing = "Parent.NoSuchField__c"
	const predicatePrefix = "SELECT Id FROM Account WHERE Name = '" + missing + "' AND "
	for _, tc := range []struct {
		name, prefix, path, suffix, code string
		column                           int
	}{
		{"ordinary depth", "SELECT /* " + depth + "Name */ ", depth + "Name", " FROM Account", "GLADESEMA_QUERY_RELATIONSHIP", 9},
		{"namespaced depth after comma", "SELECT Id, /* , " + depth + neighborNamespacedField + " */ ", depth + neighborNamespacedField, " FROM Account", "GLADESEMA_QUERY_RELATIONSHIP", 13},
		{"missing parent field", predicatePrefix, missing, " = null", "GLADESEMA_QUERY_FIELD", len(predicatePrefix) + 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const start = "System.debug(["
			source := start + tc.prefix + tc.path + tc.suffix + "]);"
			result := AnalyzeAnonymous(index, source, "67.0")
			if len(result.Diagnostics) != 1 {
				t.Fatalf("expected one diagnostic, got %v", result.Diagnostics)
			}
			got := result.Diagnostics[0]
			wantOffset := len(start) + len(tc.prefix)
			if got.Code != tc.code || got.Range == nil || got.Range.Start.Offset != wantOffset || got.Range.End.Offset != wantOffset+len(tc.path) {
				t.Errorf("expected %s at [%d,%d), got %s at %+v", tc.code, wantOffset, wantOffset+len(tc.path), got.Code, got.Range)
			}
			if !strings.Contains(got.Message, fmt.Sprintf("Row:1:Column:%d ", tc.column)) {
				t.Errorf("expected column %d, got %q", tc.column, got.Message)
			}
		})
	}
}
