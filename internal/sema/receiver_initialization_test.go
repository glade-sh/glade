package sema

import "testing"

// A closer static overload cannot displace an applicable instance method.
// NATIVE PickValue, PickTyped testdata/member_expressions/org.tsv saved 50,62,67,68
func TestApplicableInstanceOverload(t *testing.T) {
	for _, api := range []string{"50.0", "55.0", "62.0", "66.0", "67.0", "68.0"} {
		result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
			"Options.cls": `public class Options {
            public String pick(Object x){return 'instance';}
            public static String pick(String x){return 'static';}
            }`,
			"Caller.cls": `public with sharing class Caller {
            public static String relay(Options other) {return other.pick('x');}
            public static String invoke(Options other) {return relay(other) + Options.pick('x');}
            }`,
		}, api)
		if result.HasErrors() {
			t.Errorf("%s: %+v", api, result.Diagnostics)
		}
	}
}

// NATIVE InitAssign, InitRead testdata/member_expressions/org.tsv saved 50,62,67,68
func TestSafeNavigationFieldInitializer(t *testing.T) {
	for _, api := range []string{"50.0", "55.0", "62.0", "66.0", "67.0", "68.0"} {
		result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
			"Initial.cls": `public class Initial {
            Account a;
            Boolean same = a?.Name == 'x';
            String value = (a?.Name = 'x');
            }`,
		}, api)
		if !result.HasErrors() || len(result.Diagnostics) != 1 || result.Diagnostics[0].Code != "GLADESEMA019" || result.Diagnostics[0].Range == nil || result.Diagnostics[0].Range.Start.Line != 4 {
			t.Errorf("%s: %+v", api, result.Diagnostics)
		}
	}
}
