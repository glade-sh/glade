package apextest

import (
	"slices"
	"testing"
)

// NATIVE variable-over-type/org.tsv and static_member_subclass_qualifier/org.tsv.
func TestInheritedStaticQualifiers(t *testing.T) {
	a, b := bothTiers(t, map[string]string{
		"Defaults": `public class Defaults {
			public static final String LABEL = 'label';
			public static String read() { return 'static'; }
		}`,
		"Previous": `public virtual class Previous { public static String defaults; }`,
		"Current": `public class Current extends Previous {
			public String label() { return Defaults.LABEL; }
			public static String read() { return Defaults.read(); }
		}`,
		"Near":        `public virtual class Near { public static String read() { return 'near'; } }`,
		"Far":         `public virtual class Far { public static String read() { return 'far'; } }`,
		"ParentScope": `public virtual class ParentScope { public class Choice extends Far {} }`,
		"OuterScope": `public class OuterScope {
			public class Choice extends Near {}
			public class Caller extends ParentScope {
				public String choose() { return Choice.read(); }
			}
		}`,
		"ScopeTest": `@IsTest private class ScopeTest {
			@IsTest static void constantValue() { System.debug(new Current().label()); }
			@IsTest static void methodValue() { System.debug(Current.read()); }
			@IsTest static void nestedValue() { System.debug(new OuterScope.Caller().choose()); }
		}`,
	})
	for tier, got := range map[string]map[string][]string{"interpreter": a, "bound": b} {
		for method, value := range map[string]string{"constantValue": "label", "methodValue": "static", "nestedValue": "near"} {
			if !slices.Equal(got[method], []string{value}) {
				t.Errorf("%s %s: %q", tier, method, got[method])
			}
		}
	}
}
