package sema

import "testing"

// NATIVE internal/apextest/testdata/conformance/collection_conversions/org.tsv:510-717 anonymous 50,62,67,68
func TestDeclaredCollectionCastChecksKeys(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		refused  bool
	}{
		{"Map<Id,String>", "Map<String,String>", true},
		{"Set<Integer>", "Set<Long>", true},
		{"List<Set<Id>>", "List<Set<String>>", true},
		// Keep the base declarations for collections used as keys.
		{"Map<Set<Id>,String>", "Map<Set<Object>,String>", false},
		{"Map<Map<String,Integer>,String>", "Map<Map<String,Object>,String>", false},
		{"Map<List<Integer>,String>", "Map<List<Long>,String>", false},
		{"Set<List<Integer>>", "Set<List<Object>>", false},
		{"List<Integer>", "List<Long>", false},
		{"List<Id>", "List<String>", false},
		{"Map<String,List<Object>>", "Map<String,List<String>>", false},
		{"Map<String,Object>", "Map<String,Integer>", false},
		{"Map<String,Integer>", "Map<String,Object>", false},
		{"Map<String,Integer>", "Map<String,Long>", false},
		{"Object", "Set<Long>", false},
	} {
		source := "public class CastHolder { public static " + tc.to + " asView(" + tc.from + " value) { return (" + tc.to + ")value; } }"
		result := analyzeDeclarationProject(t, map[string]string{"CastHolder.cls": source})
		if !tc.refused {
			if result.HasErrors() {
				t.Errorf("%s to %s: %v", tc.from, tc.to, result.Diagnostics)
			}
			continue
		}
		want := "Incompatible types since an instance of " + tc.from + " is never an instance of " + tc.to
		if !result.HasErrors() || len(result.Diagnostics) != 1 || result.Diagnostics[0].Code != "GLADESEMA019" || result.Diagnostics[0].NativeMessage != want {
			t.Errorf("%s to %s: want %q, got %v", tc.from, tc.to, want, result.Diagnostics)
		}
	}
}
