package sema

import (
	"strings"
	"testing"
)

// Expectations were checked against origin/main at 865c756dcca7fb60e6ba448e9a350f648b65174a.
func TestQueryWithBindsUncapturedDifferential(t *testing.T) {
	const queryLiteral = `'SELECT Id FROM Account WHERE Name = :name', new Map<String, Object>{'name' => 'glade-qwb'}`
	cases := []struct{ name, api, source, want string }{
		{"versionless", "", `@IsTest private class Probe { @IsTest static void probe() { List<Account> rows = Database.queryWithBinds(` + queryLiteral + `); } }`, `method "probe" has invalid collection call "queryWithBinds" with 2 argument(s)`},
		{"version-69", "69.0", `@IsTest private class Probe { @IsTest static void probe() { List<Account> rows = Database.queryWithBinds(` + queryLiteral + `); } }`, `method "probe" has invalid collection call "queryWithBinds" with 2 argument(s)`},
		{"test-class-helper", "60.0", `@IsTest private class Probe { static void probe() { List<Account> rows = Database.queryWithBinds(` + queryLiteral + `); } }`, `method "probe" has invalid collection call "queryWithBinds" with 2 argument(s)`},
		{"legacy-testmethod", "60.0", `@IsTest private class Probe { static testMethod void probe() { List<Account> rows = Database.queryWithBinds(` + queryLiteral + `); } }`, `method "probe" has invalid collection call "queryWithBinds" with 2 argument(s)`},
		{"named-class", "60.0", `public class Probe { public static void probe() { List<Account> rows = Database.queryWithBinds(` + queryLiteral + `); } }`, `method "probe" has invalid collection call "queryWithBinds" with 2 argument(s)`},
		{"variable-arguments", "60.0", `@IsTest private class Probe { @IsTest static void probe() { String q = 'SELECT Id FROM Account'; Map<String,Object> b = new Map<String,Object>(); List<Account> rows = Database.queryWithBinds(q,b); } }`, `method "probe" has invalid collection call "queryWithBinds" with 2 argument(s)`},
		{"multiple-entries-unmeasured-version", "61.0", `@IsTest private class Probe { @IsTest static void probe() { List<Account> rows = Database.queryWithBinds('SELECT Id FROM Account', new Map<String,Object>{'a' => 'A', 'b' => 'B'}); } }`, `method "probe" has invalid collection call "queryWithBinds" with 2 argument(s)`},
		{"empty-map", "60.0", `@IsTest private class Probe { @IsTest static void probe() { List<Account> rows = Database.queryWithBinds('SELECT Id FROM Account', new Map<String,Object>{}); } }`, `method "probe" has invalid collection call "queryWithBinds" with 2 argument(s)`},
		{"multiple-with-variable", "60.0", `@IsTest private class Probe { @IsTest static void probe() { String value = 'A'; List<Account> rows = Database.queryWithBinds('SELECT Id FROM Account', new Map<String,Object>{'a' => value, 'b' => 'B'}); } }`, `method "probe" has invalid collection call "queryWithBinds" with 2 argument(s)`},
		{"three-arguments", "60.0", `@IsTest private class Probe { @IsTest static void probe() { List<Account> rows = Database.queryWithBinds(` + queryLiteral + `, AccessLevel.SYSTEM_MODE); } }`, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": c.source}, c.api)
			var got []string
			for _, d := range result.Diagnostics {
				if d.Code == "GLADESEMA023" {
					got = append(got, d.Message)
					if c.name == "versionless" {
						start := strings.Index(c.source, "List<Account> rows")
						wantRange := semaRange(c.source, start, start+len("queryWithBinds"))
						if d.NativeMessage != "" || d.Range == nil || *d.Range != *wantRange {
							t.Fatalf("versionless diagnostic native=%q range=%+v, want empty native text and range %+v", d.NativeMessage, d.Range, wantRange)
						}
					}
				}
			}
			if strings.Join(got, "\n") != c.want {
				t.Fatalf("diagnostics=%q want %q", got, c.want)
			}
		})
	}
}

func TestQueryWithBindsDiagnosticIgnoresOtherCallInDeclaration(t *testing.T) {
	const source = `@IsTest private class Probe {
  @IsTest static void probe() {
    List<Account> validRows = Database.queryWithBinds('SELECT Id FROM Account', new Map<String,Object>{'a' => 'A'}, AccessLevel.SYSTEM_MODE),
            badRows = Database.queryWithBinds('SELECT Id FROM Account', new Map<String,Object>{'a' => 'A'});
  }
}`
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "60.0")
	start := strings.Index(source, "List<Account>")
	wantRange := semaRange(source, start, start+len("queryWithBinds"))
	const wantMessage = `method "probe" has invalid collection call "queryWithBinds" with 2 argument(s)`
	found := false
	for _, got := range result.Diagnostics {
		if got.Code != "GLADESEMA023" || got.Message != wantMessage || got.NativeMessage != "" {
			t.Fatalf("unexpected diagnostic: %+v", got)
		}
		if got.Range != nil && *got.Range == *wantRange {
			found = true
		}
	}
	if !found {
		t.Fatalf("diagnostics=%+v, want generic overload diagnostic at %+v", result.Diagnostics, wantRange)
	}
}

func TestQueryWithBindsRelocatedDiagnosticKeepsSeparateOverloadError(t *testing.T) {
	const source = `@IsTest private class Probe {
  @IsTest static void probe() {
    List<Account> rows =
        Database.queryWithBinds('SELECT Id FROM Account WHERE Name = :name', new Map<String, Object>{'name' => 'glade-qwb'}); Database.queryWithBinds();
  }
}`
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "60.0")
	callStart := strings.Index(source, "queryWithBinds")
	wantRange := semaRange(source, callStart, callStart+len("queryWithBinds"))
	const wantZeroArgument = `method "probe" has invalid collection call "queryWithBinds" with 0 argument(s)`
	var captured, zeroArgument int
	for _, d := range result.Diagnostics {
		switch {
		case d.Code == "GLADESEMA023" && d.Message == QueryWithBindsOverloadNativeMessage &&
			d.NativeMessage == QueryWithBindsOverloadNativeMessage && d.Range != nil && *d.Range == *wantRange:
			captured++
		case d.Code == "GLADESEMA023" && d.Message == wantZeroArgument &&
			d.Range != nil && d.Range.Start.Line == wantRange.Start.Line:
			zeroArgument++
		default:
			t.Errorf("unexpected diagnostic: %+v", d)
		}
	}
	if captured != 1 || zeroArgument != 1 {
		t.Fatalf("captured errors=%d, zero-argument errors=%d, want one of each: %+v", captured, zeroArgument, result.Diagnostics)
	}
}
