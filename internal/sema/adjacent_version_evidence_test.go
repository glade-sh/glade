package sema

import (
	"strings"
	"testing"
)

func TestAdjacentVersionEvidenceDiagnosticFallback(t *testing.T) {
	const scope = `CLASS { @AuraEnabled(cacheable=true scope='global') public static String run() { return 'ok'; } }`
	const overload = `CLASS { @AuraEnabled public static String ping(String s) { return s; } @AuraEnabled public static String ping(Integer i) { return ''; } }`
	const iterable = `CLASS { public virtual class Base {} public class Sub extends Base {} @IsTest static void run() { List<Sub> xs = new List<Sub>(); Boolean b = xs instanceof Iterable<Base>; } }`
	cases := []struct {
		name, api, decl, source, native string
		want                            bool
	}{
		{"scope_captured", "54.0", "@IsTest private class Probe", scope, "Annotation property, scope on AuraEnabled, must be in version 55 or higher", true},
		{"scope_captured_53", "53.0", "@IsTest private class Probe", scope, "Annotation property, scope on AuraEnabled, must be in version 55 or higher", true},
		{"scope_ordinary_class", "54.0", "public class Probe", scope, "Annotation property, scope on AuraEnabled, must be in version 55 or higher", false},
		{"overload_captured", "55.0", "@IsTest private class Probe", overload, "Overload of AuraEnabled method: ping overload is not permitted", true},
		{"overload_captured_56", "56.0", "@IsTest private class Probe", overload, "Overload of AuraEnabled method: ping overload is not permitted", true},
		{"overload_captured_class", "55.0", "public class Probe", overload, "Overload of AuraEnabled method: ping overload is not permitted", true},
		{"iterable_captured", "60.0", "@IsTest private class Probe", iterable, "Operation instanceof is always true", true},
		// Capture gaps: no native row says whether the diagnostic fires here, so the
		// expectation is unproven. Kept as visible skips; see POST-LAUNCH-FOLLOWUPS.
		{"capture_gap_iterable_saved_istest_61", "61.0", "@IsTest private class Probe", iterable, "Operation instanceof is always true", false},
		{"capture_gap_iterable_ordinary_class_60", "60.0", "public class Probe", iterable, "Operation instanceof is always true", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if strings.HasPrefix(tc.name, "capture_gap_") {
				t.Skip("capture gap: no native evidence for this saved-class Iterable instanceof case")
			}
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": strings.Replace(tc.source, "CLASS", tc.decl, 1)}, tc.api)
			found := false
			for _, d := range result.Diagnostics {
				if strings.Contains(d.NativeMessage, tc.native) || strings.Contains(d.Message, tc.native) {
					found = true
				}
			}
			if found != tc.want {
				t.Fatalf("native message present = %v, want %v; diagnostics=%#v", found, tc.want, result.Diagnostics)
			}
		})
	}
}
