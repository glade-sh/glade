package sema

import "testing"

// NATIVE symbol_reference_65_66/org.tsv:2-3 rejects the saved-class type at
// 65.0 and 66.0. Other versions preserve the origin/api62-68/v040 range.
func TestDatabaseDeleteFilterAvailability(t *testing.T) {
	for _, tc := range []struct {
		version     string
		unavailable bool
	}{
		{"19.0", true}, {"50.0", true}, {"62.0", false}, {"63.0", false}, {"64.0", false},
		{"65.0", true}, {"66.0", true}, {"67.0", true}, {"68.0", true},
	} {
		t.Run(tc.version, func(t *testing.T) {
			if got := semaPlatformTypeUnavailable(tc.version, "Database.DeleteFilter"); got != tc.unavailable {
				t.Fatalf("unavailable = %v, want %v", got, tc.unavailable)
			}
			if semaPlatformTypeUnavailable(tc.version, "Database.UnknownNeighbor") {
				t.Fatal("unrelated unknown type availability changed")
			}
		})
	}
}

func TestDatabaseDeleteFilterDeclarationCapturedAndBase(t *testing.T) {
	for _, tc := range []struct {
		api        string
		wantErrors bool
	}{{"62.0", false}, {"64.0", false}, {"65.0", true}, {"66.0", true}} {
		t.Run(tc.api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": "public class Probe { Database.DeleteFilter value; }"}, tc.api)
			if got := result.HasErrors(); got != tc.wantErrors {
				t.Fatalf("errors = %v, want %v: %v", got, tc.wantErrors, result.Diagnostics)
			}
		})
	}
}
