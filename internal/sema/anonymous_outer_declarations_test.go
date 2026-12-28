package sema

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

// NATIVE groupVoid, groupBad trigger_qualified_operands/org.tsv anonymous 50.0, 62.0, 67.0, 68.0
func TestAnonymousGroupedVariableDiagnostics(t *testing.T) {
	const source = "void f() {}\nObject a, result = f();"
	result := AnalyzeAnonymous(typesys.Index{}, source, "68.0")
	if len(result.Diagnostics) != 1 {
		t.Fatalf("diagnostics: %+v", result.Diagnostics)
	}
	d := result.Diagnostics[0]
	if d.NativeMessage != "Illegal assignment from void to Object" || d.Range == nil || d.Range.Start.Offset != strings.Index(source, "result") {
		t.Fatalf("diagnostic: %+v at %+v", d, d.Range)
	}
}

func TestAnonymousGroupedPrefixScope(t *testing.T) {
	const shadowed = "List<Integer> a, xs; void change(List<String> xs) { ++xs[0]; }"
	result := AnalyzeAnonymous(typesys.Index{}, shadowed, "68.0")
	if len(result.Diagnostics) != 1 || result.Diagnostics[0].Code != "GLADESEMA019" || result.Diagnostics[0].Message != "Unary prefix increment can only be applied to numeric expressions: String" {
		t.Errorf("shadowed variable: %+v", result.Diagnostics)
	}
	for _, tc := range []struct {
		source   string
		approved bool
	}{
		{"List<Integer> xs, ys; void change() { ++xs[0]; --ys[0]; }", true},
		{"void change() { ++xs[0]; } List<Integer> a, xs;", true},
		{"List<String> a, xs; void change(List<Integer> xs) { ++xs[0]; }", true},
		{"{ List<Integer> a, xs; } void change() { ++xs[0]; }", false},
	} {
		offsets := ApprovedAnonymousPrefixStatements(typesys.Index{}, tc.source, "66.0")
		for _, op := range []string{"++", "--"} {
			if i := strings.Index(tc.source, op); i >= 0 && offsets[i] != tc.approved {
				t.Errorf("%s: %s at %d, approvals %v", tc.source, op, i, offsets)
			}
		}
	}
}

// NATIVE parameter, parameterPrefix, parameterBad shadowed_names/org.tsv anonymous 50.0, 62.0, 67.0, 68.0
func TestAnonymousGroupedParameterCase(t *testing.T) {
	const source = "String spare, N; Integer echo(Integer n) { return n; } System.assertEquals(1, echo(1));"
	const good = "List<String> first, ITEMS; void bump(List<Integer> items) { ++items[0]; }"
	const bad = "List<Integer> first, ITEMS; void bump(List<String> items) { ++items[0]; }"
	// The winner used to depend on map iteration order.
	for range 64 {
		if result := AnalyzeAnonymous(typesys.Index{}, source, "68.0"); result.HasErrors() {
			t.Fatalf("parameter return: %+v", result.Diagnostics)
		}
		if !ApprovedAnonymousPrefixStatements(typesys.Index{}, good, "68.0")[strings.Index(good, "++")] {
			t.Fatal("numeric parameter lost its prefix approval")
		}
		result := AnalyzeAnonymous(typesys.Index{}, bad, "68.0")
		if len(result.Diagnostics) != 1 || result.Diagnostics[0].Message != "Unary prefix increment can only be applied to numeric expressions: String" {
			t.Fatalf("string parameter: %+v", result.Diagnostics)
		}
	}
}
