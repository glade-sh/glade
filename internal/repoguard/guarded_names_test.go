package repoguard

import (
	"regexp"
	"testing"
)

// The guarded-name matchers are checked with dummy names, hashed the same
// way as the real tables, so this test names nothing private.

func TestGuardedNameTablesAreWellFormed(t *testing.T) {
	for _, set := range [][]guardedName{guardedCorpusTerms, guardedOrgAliases} {
		seen := map[string]bool{}
		for _, name := range set {
			if seen[name.label] || name.length <= 0 {
				t.Errorf("guarded name %s repeats or has length %d", name.label, name.length)
			}
			seen[name.label] = true
		}
	}
	if len(guardedCorpusTerms) != 14 || len(guardedOrgAliases) != 4 {
		t.Fatalf("guarded name counts = %d, %d; want 14, 4", len(guardedCorpusTerms), len(guardedOrgAliases))
	}
}

func TestGuardedCorpusTermsCatchPlantedDummy(t *testing.T) {
	terms := []guardedName{
		guardedNameFor("dummy-word", "glorpquux"),
		guardedNameFor("dummy-kebab", "glorp-quux"),
		guardedNameFor("dummy-dotted", "glorp.quux"),
	}
	cases := []struct {
		where, text string
		want        [3]bool
	}{
		{"contents", "package x\n\nvar glorpquux = 1\n", [3]bool{true, false, false}},
		{"contents upper", "const GLORPQUUX = 1", [3]bool{true, false, false}},
		{"camel join", "func newGlorpQuuxService() {}", [3]bool{true, false, false}},
		{"snake join", "my_glorpquux_value", [3]bool{true, false, false}},
		{"adjacent tokens", "theglorpquuxthing", [3]bool{true, false, false}},
		{"path", "internal/glorpquux/main.go", [3]bool{true, false, false}},
		{"commit message", "repo: drop the GlorpQuux fixture\n\nSee notes.", [3]bool{true, false, false}},
		{"kebab", "see glorp-quux-tools for more", [3]bool{false, true, false}},
		{"kebab cased", "Glorp-Quux", [3]bool{false, true, false}},
		{"kebab path", "docs/Glorp-Quux/readme.md", [3]bool{false, true, false}},
		{"dotted", "load glorp.quux first", [3]bool{false, false, true}},
		{"dotted cased path", "testdata/GLORP.QUUX", [3]bool{false, false, true}},
		{"kelvin and long s fold through strings.ToLower", "GLORPQUUX K", [3]bool{true, false, false}},
		{"negative split", "glorp quux", [3]bool{}},
		{"negative snake for kebab term", "glorp_quux", [3]bool{}},
		{"negative misspelt", "glorpqux glorp-qux glorp.qux glorp_quux", [3]bool{}},
		{"negative empty", "", [3]bool{}},
	}
	for _, tc := range cases {
		for _, prefilter := range []bool{true, false} {
			got := matchGuardedCorpusTerms(terms, tc.text, prefilter)
			if [3]bool{got[0], got[1], got[2]} != tc.want {
				t.Errorf("%s (prefilter %v): got %v, want %v", tc.where, prefilter, got, tc.want)
			}
		}
	}
}

func TestGuardedOrgAliasesCatchPlantedDummy(t *testing.T) {
	aliases := []guardedName{
		guardedNameFor("dummy-alias", "glorpquux"),
		guardedNameFor("dummy-alias-kebab", "glorp-quux"),
	}
	cases := []struct {
		where, text string
		index       int
		start, end  int
	}{
		{"word", "deploy to glorpquux now", 0, 10, 19},
		{"upper", "GLORPQUUX", 0, 0, 9},
		{"title", "(GlorpQuux)", 0, 1, 10},
		{"path segment", "orgs/glorpquux/run.txt", 0, 5, 14},
		{"commit message", "docs: retarget glorpquux examples", 0, 15, 24},
		{"hyphen neighbour", "x-glorpquux-y", 0, 2, 11},
		{"kebab", "use glorp-quux.", 1, 4, 14},
		{"kebab cased", "Glorp-Quux", 1, 0, 10},
		{"leftmost wins", "glorp-quux then glorpquux", 1, 0, 10},
		{"long s folds", "glorpquſ", -1, 0, 0},
		{"kelvin folds", "K", -1, 0, 0},
		{"negative joined", "myglorpquux", -1, 0, 0},
		{"negative snake", "glorpquux_x", -1, 0, 0},
		{"negative plural", "glorpquuxes", -1, 0, 0},
		{"negative split", "glorp quux", -1, 0, 0},
		{"negative kebab longer", "glorp-quuxa", -1, 0, 0},
	}
	for _, tc := range cases {
		for _, prefilter := range []bool{true, false} {
			got := findGuardedOrgAlias(aliases, tc.text, prefilter)
			want := guardedAliasMatch{index: tc.index, start: tc.start, end: tc.end}
			if tc.index < 0 {
				want = guardedAliasMatch{index: -1}
			}
			if got != want {
				t.Errorf("%s (prefilter %v): got %+v, want %+v", tc.where, prefilter, got, want)
			}
		}
	}
	// (?i) folds U+017F with s and U+212A with k, and \b treats both as
	// non-word runes; the regexp the matcher stands in for is the oracle.
	folded := []guardedName{guardedNameFor("dummy-fold", "skorp")}
	oracle := regexp.MustCompile(`(?i)\bskorp\b`)
	for _, text := range []string{"a\u017f\u212aORP b", "a \u017f\u212aORP b", "\u017fkorp", "x\u017fkorp\u212a", "SKORP_"} {
		got := findGuardedOrgAlias(folded, text, true)
		want := guardedAliasMatch{index: -1}
		if loc := oracle.FindStringIndex(text); loc != nil {
			want = guardedAliasMatch{index: 0, start: loc[0], end: loc[1]}
		}
		if got != want {
			t.Errorf("folded runes in %q: got %+v, want %+v", text, got, want)
		}
	}
	if got := findGuardedOrgAlias(folded, "a\u017f\u212aORP b", true); got.index != 0 {
		t.Errorf("folded runes: got %+v, want a match", got)
	}
}

func TestGuardedCorpusDirIsExactFirstSegment(t *testing.T) {
	if inGuardedCorpusDir("internal/a.go") || inGuardedCorpusDir("") || inGuardedCorpusDir("a") {
		t.Fatal("ordinary paths must not count as the guarded corpus directory")
	}
}
