package sema

import (
	"maps"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/typesys"
)

func inferenceTestView() *semaTypeMemberView {
	index := typesys.Index{Types: []typesys.TypeSymbol{{
		Kind: apexast.DeclarationClass, Name: "Link", LocalName: "Link", File: "Link.cls",
		Members: []typesys.MemberSymbol{
			{Kind: apexast.DeclarationMethod, Name: "next", Type: "Link", Modifiers: []string{"public"}},
			{Kind: apexast.DeclarationMethod, Name: "name", Type: "String", Modifiers: []string{"public"}},
			{Kind: apexast.DeclarationField, Name: "size", Type: "Integer", Modifiers: []string{"public"}},
		},
	}}}
	return newSemaTypeMemberState(buildTypeMembers(index)).view()
}

// Kept types are those a new inference gives, in any order of the questions,
// also where the nesting reaches its limit.
func TestKeptInferencesMatchNewOnes(t *testing.T) {
	bindings := map[string]string{"link": "Link", "n": "Integer", "s": "String", "links": "List<Link>", semaCurrentTypeScopeKey: "Link"}
	expressions := []string{
		"", " link ", "link.next()", "link.next().next()", "link.next().next().name()", "links[0].next().size", "(link).size",
		"n + link.size", "s + link.next().name()", "n > 1 ? link.name() : s", "link?.next()?.name()", "missing.next()", "link.next().missing()",
		"next()", "next().next().name()", "size", "!link.next()", "return link.name()", "link.next(); link",
	}
	want := make(map[string]string)
	for _, expression := range expressions {
		want[expression] = inferSemaArgTypeWithModel(expression, maps.Clone(bindings), inferenceTestView())
	}
	// Sums nest once for each operand, and the limit cuts the longer ones.
	// Without a view an inference still counts its depth in the bindings.
	for _, operands := range []int{2, 63, 64, 65, 66, 67, 80, 130} {
		for _, expression := range []string{"n" + strings.Repeat(" + n", operands-1), strings.Repeat("(", operands) + "s" + strings.Repeat(")", operands), "s" + strings.Repeat(" + n", operands-1)} {
			expressions = append(expressions, expression)
			want[expression] = inferSemaArgTypeBeforeFlatMemo(expression, maps.Clone(bindings), nil)
		}
	}
	if want["link.next().next().name()"] != "String" || want["n"+strings.Repeat(" + n", 1)] != "Integer" {
		t.Fatalf("the project of the test is not understood: %v", want)
	}
	for shift := range expressions {
		view := inferenceTestView()
		frozen := view.frozen(bindings)
		for i := range expressions {
			expression := expressions[(i+shift)%len(expressions)]
			for range 2 {
				if got := inferSemaArgTypeWithModel(expression, frozen, view); got != want[expression] {
					t.Fatalf("shift %d: %.60q is %q, want %q", shift, expression, got, want[expression])
				}
			}
		}
	}
	if len(bindings) != 5 {
		t.Fatalf("an inference wrote to the bindings: %v", bindings)
	}
}

func TestInferenceUnderFrozenBindingsIsKept(t *testing.T) {
	semaRepeatInferences = false
	defer func() { semaRepeatInferences = true }()
	view := inferenceTestView()
	bindings := view.frozen(map[string]string{"link": "Link", semaCurrentTypeScopeKey: "Link"})
	// The first inference makes types visible, and the second is kept.
	for range 2 {
		if got := inferSemaArgTypeWithModel("link.next().name()", bindings, view); got != "String" {
			t.Fatalf("got %q, want String", got)
		}
	}
	known := view.inference.scope(bindings).known
	if len(known) < 2 {
		t.Fatalf("kept %v, want the call and its receiver", known)
	}
	known["link.next().name()"] = semaInferredType{typeName: "Kept"}
	if got := inferSemaArgTypeWithModel(" link.next().name() ", bindings, view); got != "Kept" {
		t.Fatalf("the kept type was not used: %q", got)
	}
	// Another view may see other types, and other bindings other variables.
	copied := *view
	if got := inferSemaArgTypeWithModel("link.next().name()", bindings, &copied); got != "String" {
		t.Fatalf("another view got %q", got)
	}
	if got := inferSemaArgTypeWithModel("link.next().name()", maps.Clone(bindings), view); got != "String" {
		t.Fatalf("other bindings got %q", got)
	}
}

func TestWrongKeptInferenceIsNoticed(t *testing.T) {
	view := inferenceTestView()
	bindings := view.frozen(map[string]string{"n": "Integer"})
	inferSemaArgTypeWithModel("n", bindings, view)
	view.inference.scope(bindings).known["n"] = semaInferredType{typeName: "Long"}
	defer func() {
		if recover() == nil {
			t.Fatal("a wrong kept type was not noticed")
		}
	}()
	inferSemaArgTypeWithModel("n", bindings, view)
}

// A type that became visible can change an answer, so the answers go.
func TestKeptInferencesEndWithTheVisibleTypes(t *testing.T) {
	semaRepeatInferences = false
	defer func() { semaRepeatInferences = true }()
	view := inferenceTestView()
	bindings := view.frozen(map[string]string{"n": "Integer"})
	inferSemaArgTypeWithModel("n", bindings, view)
	view.inference.scope(bindings).known["n"] = semaInferredType{typeName: "Kept"}
	if got := inferSemaArgTypeWithModel("n", bindings, view); got != "Kept" {
		t.Fatalf("the kept type was not used: %q", got)
	}
	view.changedHydration()
	if got := inferSemaArgTypeWithModel("n", bindings, view); got != "Integer" {
		t.Fatalf("got %q after another type became visible, want Integer", got)
	}
}

func TestChangedBindingsAreNoticed(t *testing.T) {
	view := inferenceTestView()
	bindings := view.frozen(map[string]string{"n": "Integer"})
	bindings["other"] = "String"
	defer func() {
		if recover() == nil {
			t.Fatal("a change of frozen bindings was not noticed")
		}
	}()
	inferSemaArgTypeWithModel("n", bindings, view)
}

// An answer is kept for the text it was asked for, in the bindings, the view
// and at the depth it was asked in: each of them by itself makes another case.
func TestInferencesAreKeptForTheirCaseOnly(t *testing.T) {
	semaRepeatInferences = false
	defer func() { semaRepeatInferences = true }()
	view := inferenceTestView()
	integers, texts := view.frozen(map[string]string{"n": "Integer"}), view.frozen(map[string]string{"n": "String"})
	for range 2 {
		if a, b := inferSemaArgTypeWithModel("n", integers, view), inferSemaArgTypeWithModel("n", texts, view); a != "Integer" || b != "String" {
			t.Fatalf("one text under two bindings is %q and %q", a, b)
		}
	}
	inner := *view
	inner.current = map[string]typeMembers{normalizeName("Link"): {name: "Link", fields: map[string]typesys.MemberSymbol{"size": {Name: "size", Type: "Decimal"}}}}
	links := view.frozen(map[string]string{"link": "Link"})
	if a, b, c := inferSemaArgTypeWithModel("link.size", links, view), inferSemaArgTypeWithModel("link.size", inner.frozen(links), &inner), inferSemaArgTypeWithModel("link.size", links, view); a != "Integer" || b != "Decimal" || c != "Integer" {
		t.Fatalf("a field of a type with two meanings is %q, %q, %q", a, b, c)
	}
}

// An answer is not kept if a type became visible while it was worked out, also
// if another inference ran after that.
func TestInferenceThatMakesATypeVisibleIsNotKept(t *testing.T) {
	semaRepeatInferences = false
	defer func() { semaRepeatInferences = true }()
	const sum = "acc.Name + n"
	view := inferenceTestView()
	bindings := view.frozen(map[string]string{"acc": "Account", "n": "Integer"})
	before := *view.fieldHydrationEpoch()
	if got := inferSemaArgTypeWithModel(sum, bindings, view); got != "String" {
		t.Fatalf("got %q, want String", got)
	}
	if *view.fieldHydrationEpoch() == before {
		t.Fatal("the test needs an expression that makes a type visible")
	}
	if known, kept := view.inference.scope(bindings).known[sum]; kept {
		t.Fatalf("kept %v although Account became visible", known)
	}
	inferSemaArgTypeWithModel(sum, bindings, view)
	if _, kept := view.inference.scope(bindings).known[sum]; !kept {
		t.Fatal("nothing became visible, and the answer was not kept")
	}
}
