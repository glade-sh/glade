package apextest

import (
	"slices"
	"testing"
)

// NATIVE equals_own_type_only/org.tsv:42-49, saved and anonymous Apex.
func TestTypedEqualsDoesNotOverrideObjectEquals(t *testing.T) {
	interpreted, bound := bothTiers(t, map[string]string{
		"Card": `public class Card {
	public Boolean equals(Card other) { return true; }
	public Integer hashCode() { return 1; }
}`,
		"CardTest": `@IsTest private class CardTest {
	@IsTest static void compare() {
		Card a = new Card(), b = new Card();
		Object x = a, y = b;
		System.debug(a.equals(b) + ',' + (a == b) + ',' + x.equals(y) + ',' + (x == a));
		System.debug(new List<Card>{a}.contains(b) + ',' + new Set<Card>{a,b}.size() + ',' + new Map<Card,Integer>{a=>1}.get(b));
	}
}`,
	})
	for tier, got := range map[string][]string{"interpreted": interpreted["compare"], "bound": bound["compare"]} {
		if !slices.Equal(got, []string{"true,false,false,true", "false,2,null"}) {
			t.Errorf("%s: %q", tier, got)
		}
	}
}
