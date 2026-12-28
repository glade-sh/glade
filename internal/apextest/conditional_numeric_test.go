package apextest

import (
	"slices"
	"testing"
)

// NATIVE member_receiver_ternary/org.tsv, assignedLong.
func TestConditionalIntegerWidening(t *testing.T) {
	a, b := bothTiers(t, map[string]string{
		"SelectedNumber": `@IsTest private class SelectedNumber {
			static Long wide() { return 9L; }
			@IsTest static void inspect() {
				Integer n = 4; Long other = 9;
				Boolean useFirst = true;
				Object t = useFirst ? n : other, c = n ?? other;
				Object call = useFirst ? n : wide(), narrow = useFirst ? n : 2;
				System.debug((t instanceof Integer) + ',' + (c instanceof Integer) + ',' + (call instanceof Integer) + ',' + (narrow instanceof Integer));
				System.debug((t instanceof Long) + ',' + (c instanceof Long) + ',' + t + ',' + c);
			}
		}`,
	})
	for tier, got := range map[string][]string{"interpreter": a["inspect"], "bound": b["inspect"]} {
		if !slices.Equal(got, []string{"false,false,false,true", "true,true,4,4"}) {
			t.Errorf("%s: %q", tier, got)
		}
	}
}
