package apextest

import (
	"slices"
	"testing"
)

// NATIVE PickValue, PickExpression, PickTyped ../sema/testdata/member_expressions/org.tsv saved 50,62,67,68
func TestInstanceOverloadInBothTiers(t *testing.T) {
	interpreted, bound := bothTiers(t, map[string]string{
		"Options": `public class Options {
    public String pick(Object x) { return 'instance'; }
    public static String pick(String x) { return 'static'; }
 }`,
		"ChoiceTest": `@IsTest private class ChoiceTest {
    private static String pickOne(Options other) { return other.pick('x'); }
    @IsTest static void choose() {
        List<Options> rows = new List<Options>{new Options()};
        System.debug(pickOne(rows[0]));
        System.debug(rows[0].pick('x'));
        System.debug(Options.pick('x'));
    }
 }`,
	})
	want := []string{"instance", "instance", "static"}
	if !slices.Equal(interpreted["choose"], want) || !slices.Equal(bound["choose"], want) {
		t.Fatalf("interpreter %q, bound %q, want %q", interpreted, bound, want)
	}
}
