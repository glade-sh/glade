package sema

import (
	"fmt"
	"strings"
	"testing"
)

func TestAdjacentVersionEvidenceDiagnosticFallback(t *testing.T) {
	const scope = `CLASS { @AuraEnabled(cacheable=true scope='global') public static String run() { return 'ok'; } }`
	const overload = `CLASS { @AuraEnabled public static String ping(String s) { return s; } @AuraEnabled public static String ping(Integer i) { return ''; } }`
	const iterable = `CLASS { public virtual class Base {} public class Sub extends Base {} METHOD { List<Sub> xs = new List<Sub>(); Boolean result = xs instanceof Iterable<Base>; END } }`
	type fallbackCase struct {
		name, api, decl, source, native string
		want                            bool
	}
	cases := []fallbackCase{
		{"scope_captured", "54.0", "@IsTest private class Probe", scope, "Annotation property, scope on AuraEnabled, must be in version 55 or higher", true},
		{"scope_captured_53", "53.0", "@IsTest private class Probe", scope, "Annotation property, scope on AuraEnabled, must be in version 55 or higher", true},
		{"scope_ordinary_class", "54.0", "public class Probe", scope, "Annotation property, scope on AuraEnabled, must be in version 55 or higher", false},
		{"overload_captured", "55.0", "@IsTest private class Probe", overload, "Overload of AuraEnabled method: ping overload is not permitted", true},
		{"overload_captured_56", "56.0", "@IsTest private class Probe", overload, "Overload of AuraEnabled method: ping overload is not permitted", true},
		{"overload_captured_class", "55.0", "public class Probe", overload, "Overload of AuraEnabled method: ping overload is not permitted", true},
		{"iterable_captured", "60.0", "@IsTest private class Probe", `CLASS { public virtual class Base {} public class Sub extends Base {} @IsTest static void run() { List<Sub> xs = new List<Sub>(); Boolean b = xs instanceof Iterable<Base>; } }`, "Operation instanceof is always true", true},
	}
	// The nested rows in testdata/conformance/iterable_instanceof/saved_classes/org.tsv
	// compile and run through API 59. Both saved routes reject them from API 60.
	const native = "Operation instanceof is always true since an instance of List<Probe.Sub> is always an instance of System.Iterable<Probe.Base>"
	test := strings.NewReplacer("METHOD", "@IsTest static void observe()", "END", "System.assert(false, 'OBS=' + result);").Replace(iterable)
	ordinary := strings.NewReplacer("METHOD", "public static Boolean evaluate()", "END", "return result;").Replace(iterable)
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		cases = append(cases,
			fallbackCase{"iterable_saved_istest_" + api, api, "@IsTest private class Probe", test, native, major >= 60},
			fallbackCase{"iterable_ordinary_class_" + api, api, "public class Probe", ordinary, native, major >= 60},
		)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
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
