package sema

import "testing"

// A comparison of two collection literals is a Boolean, also in an assignment.
// NATIVE internal/apextest/testdata/conformance/typed_equals_versions/org.tsv istest 49.0, 50.0, 62.0, 68.0
func TestConstructionIsOneExpression(t *testing.T) {
	for text, want := range map[string]string{
		"new List<A>{ a }":                       "List<A>",
		"new List<A>{ new A('}'), b } ":          "List<A>",
		"new Map<A, B>{ a => new B() }":          "Map<A, B>",
		"new A[]{ a /* } */ }":                   "A[]",
		"new A()":                                "A",
		"new List<A>{ a } == new List<A>{ b }":   "",
		"new Set<A>{ a } != new Set<A>{ }":       "",
		"new List<A>{ a }.size() + new A[]{ b }": "",
	} {
		got := ""
		if match := semaConstruction(text); len(match) == 2 {
			got = match[1]
		}
		if got != want {
			t.Errorf("%s: %q, want %q", text, got, want)
		}
	}
}
