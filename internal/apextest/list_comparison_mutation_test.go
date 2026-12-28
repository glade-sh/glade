package apextest

import (
	"slices"
	"testing"
)

// NATIVE release_review_rows/org.tsv:30-31.
func TestListComparisonReadsRemainingElements(t *testing.T) {
	a, b := bothTiers(t, map[string]string{
		"ClearingItem": `public class ClearingItem {
			public static List<ClearingItem> changing;
			public Boolean equals(Object other) { changing.clear(); return true; }
		}`,
		"ListTest": `@IsTest private class ListTest {
			static void compare(Boolean clearFirst) {
				List<ClearingItem> x = new List<ClearingItem>{new ClearingItem(), new ClearingItem()};
				List<ClearingItem> y = new List<ClearingItem>{new ClearingItem(), new ClearingItem()};
				ClearingItem.changing = clearFirst ? x : y;
				System.debug(x == y);
			}
			@IsTest static void left() { compare(true); }
			@IsTest static void right() { compare(false); }
		}`,
	})
	for tier, got := range map[string]map[string][]string{"interpreter": a, "bound": b} {
		if !slices.Equal(got["left"], []string{"true"}) || !slices.Equal(got["right"], []string{"Index 1 out of bounds for length 0"}) {
			t.Errorf("%s: %q", tier, got)
		}
	}
}
