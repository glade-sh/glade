package sema

import (
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

// A comment inside the refused access mode once made the analysis of an
// anonymous body call itself without end.
func TestAnonymousSystemModeWithCommentReturns(t *testing.T) {
	result := AnalyzeAnonymous(typesys.Index{}, "List<Account> a = [SELECT Id FROM Account WITH /*x*/ SYSTEM_MODE];", "67.0")
	if len(result.Diagnostics) == 0 || result.Diagnostics[0].Message != anonymousSystemModeMessage {
		t.Fatalf("%+v", result.Diagnostics)
	}
}

// NATIVE member_receiver_ternary/positions.tsv WishCoalesce_integerText.
func TestCoalesceRefusalPointsToLeftOperand(t *testing.T) {
	result := AnalyzeAnonymous(typesys.Index{}, "String r;\nInteger a = 1; String b = 'x';\nr = 'first=' + String.valueOf(a ?? b);", "67.0")
	for _, d := range result.Diagnostics {
		if CoalesceTypeRefusal(d.NativeMessage) {
			if d.NativePosition == nil || d.NativePosition.Line != 3 || d.NativePosition.Column != 31 {
				t.Fatalf("%q at %+v", d.NativeMessage, d.NativePosition)
			}
			return
		}
	}
	t.Fatalf("%+v", result.Diagnostics)
}
