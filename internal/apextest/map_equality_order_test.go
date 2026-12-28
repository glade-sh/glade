package apextest

import (
	"slices"
	"testing"
)

func TestMapEqualityVisitsValuesInEntryOrder(t *testing.T) {
	interpreted, bound := bothTiers(t, map[string]string{
		"Visit": `public class Visit {
	public static String trail = '';
	String label;
	public Visit(String s) { label = s; }
	public Boolean equals(Object other) {
		trail += label;
		return label != 'stop';
	}
}`,
		"VisitTest": `@IsTest private class VisitTest {
	@IsTest static void compare() {
		Map<String,Visit> left = new Map<String,Visit>();
		Map<String,Visit> right = new Map<String,Visit>();
		for (String k : new List<String>{'z','b','stop','a'}) left.put(k, new Visit(k));
		for (String k : new List<String>{'a','stop','b','z'}) right.put(k, new Visit('other'));
		for (Integer i = 0; i < 40; i++) {
			Visit.trail = '';
			System.assert(left != right);
			System.assertEquals('zbstop', Visit.trail);
			Visit.trail = '';
			System.assert(right == left);
			System.assertEquals('otherotherotherother', Visit.trail);
		}
		System.debug('done');
	}
}`,
	})
	for tier, got := range map[string][]string{"interpreted": interpreted["compare"], "bound": bound["compare"]} {
		if !slices.Equal(got, []string{"done"}) {
			t.Errorf("%s: %q", tier, got)
		}
	}
}
