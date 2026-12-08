package sema

import (
	"strings"
	"testing"
)

func TestUncapturedQueryWithBindsKeepsProductDiagnostic(t *testing.T) {
	const source = `@IsTest private class Probe {
    @IsTest static void verify() {
        Map<String,Object> bindings = new Map<String,Object>();
        List<Account> rows = Database.queryWithBinds('SELECT Id FROM Account', bindings);
    }
}`
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "61.0")
	if len(result.Diagnostics) != 1 {
		t.Fatalf("diagnostics = %v, want one invalid collection call", result.Diagnostics)
	}
	item := result.Diagnostics[0]
	const message = `method "verify" has invalid collection call "queryWithBinds" with 2 argument(s)`
	start := strings.Index(source, "List<Account> rows")
	if item.Code != "GLADESEMA023" || item.Message != message || item.NativeMessage != "" || item.Range == nil ||
		item.Range.Start.Offset != start || item.Range.End.Offset != start+len("queryWithBinds") {
		t.Fatalf("diagnostic = %+v, range = %+v, want the local collection diagnostic at offset %d", item, item.Range, start)
	}
}
