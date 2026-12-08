package sema

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

// The same cases run on origin/main and the integration branch. The diagnostic
// JSON retains every field except the checkout-specific source path.
func TestSavedPlatformNeighborDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name, api, source, code string
	}{
		{"ordinary pagination", "60.0", `public class Probe { public static Object run() { return Database.getPaginationCursor('SELECT Id FROM Account'); } }`, "GLADESEMA028"},
		{"saved pagination overload", "50.0", `@IsTest private class Probe { @IsTest static void run() { Object cursor = Database.getPaginationCursor('SELECT Id FROM Account', AccessLevel.USER_MODE); } }`, "GLADESEMA028"},
		{"Collator object list", "58.0", `@IsTest private class Probe { @IsTest static void run() { List<Object> values = new List<Object>{'b', 'a'}; values.sort(Collator.getInstance()); } }`, "GLADESEMA023"},
		{"invalid Aura field scope", "54.0", `public class Probe { @AuraEnabled(scope='invalid') public String value; }`, "GLADESEMA032"},
		{"invalid Aura property scope", "54.0", `public class Probe { @AuraEnabled(scope='invalid') public String value { get; set; } }`, "GLADESEMA032"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": tc.source}, tc.api)
			if !hasDiagnosticCode(result.Diagnostics, tc.code) {
				t.Fatalf("expected %s, got %v", tc.code, result.Diagnostics)
			}
			for _, d := range result.Diagnostics {
				d.File = filepath.Base(d.File)
				data, err := json.Marshal(d)
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("diagnostic %s", data)
			}
		})
	}
}
