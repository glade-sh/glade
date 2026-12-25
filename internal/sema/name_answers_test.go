package sema

import (
	"slices"
	"strings"
	"testing"
)

func init() {
	// Every remembered answer is worked out again in the tests of this package
	// and must be the same.
	semaRepeatNameAnswers = true
	semaRepeatInferences = true
}

func TestNameAnswerThatChangedIsNoticed(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a wrong answer was not noticed")
		}
	}()
	semaSameNameAnswer(semaNameQuestion{owner: "Outer", name: "Inner"}, "Outer.Inner", "Inner")
}

func TestNameAnswersStayBounded(t *testing.T) {
	var known map[semaNameQuestion]int
	for i := range semaNameAnswerLimit + 10 {
		key := semaNameQuestion{name: string(rune('a' + i%26)), owner: string(rune(i + 1000))}
		if known = semaRemember(known, key, i); known[key] != i || len(known) > semaNameAnswerLimit {
			t.Fatalf("answer %d: %d, %d remembered", i, known[key], len(known))
		}
	}
}

// The bodies of one file share the search for its inline queries.
func TestQueryLiteralsOfAFileAreKept(t *testing.T) {
	view := &semaTypeMemberView{answers: &semaNameAnswers{}}
	const one, other = "class A { void a() { for (Account a : [SELECT Id FROM Account WHERE Name = :b]) {} List<Lead> l = [SELECT Id FROM Lead WHERE Name = :c]; } }", "class B { }"
	for _, source := range []string{one, one, other, one} {
		want := semaSOQLLiterals(source, newSemaCodeSpans(source))
		if got := view.queryLiterals(source); !slices.Equal(got, want) {
			t.Fatalf("queries of %q: %v, want %v", source, got, want)
		}
	}
	if found := view.hiddenQueryLiteral(one, 0, "SELECT Id FROM Lead WHERE Name = :c"); found == nil || !strings.Contains(found.text, "Lead") {
		t.Fatalf("found %v", found)
	}
	if allocated := testing.AllocsPerRun(10, func() { view.queryLiterals(one) }); allocated != 0 {
		t.Errorf("asking again takes %v allocations", allocated)
	}
}
