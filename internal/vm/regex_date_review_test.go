package vm

import (
	"encoding/csv"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Keep the existing find, region, and Date behaviors for uncaptured shapes.
func TestReviewRegexDateUncaptured(t *testing.T) {
	p, err := patternCompile([]Value{String("z?")})
	if err != nil {
		t.Fatal(err)
	}
	m, _, _, _, err := callPatternMember(p, "matcher", []Value{String("😀")})
	if err != nil {
		t.Fatal(err)
	}
	var starts []int64
	for {
		found, _, _, _, e := callMatcherMember(m, "find", nil)
		if e != nil {
			t.Fatal(e)
		}
		if !found.Bool {
			break
		}
		start, _, _, _, e := callMatcherMember(m, "start", nil)
		if e != nil {
			t.Fatal(e)
		}
		starts = append(starts, start.Int)
	}
	if !reflect.DeepEqual(starts, []int64{0, 2}) {
		t.Errorf("optional starts: %v", starts)
	}
	got, err := stringRegexReplace("String.replaceAll", "😀", []Value{String("z?"), String("-")}, true)
	// The direct optional-literal restart has no native row. Keep origin/main.
	if err != nil || got != "-😀-" {
		t.Errorf("optional replacement: %q, %v", got, err)
	}
	dot, err := patternCompile([]Value{String(".")})
	if err != nil {
		t.Fatal(err)
	}
	m, _, _, _, err = callPatternMember(dot, "matcher", []Value{String("a😀")})
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, _, err = callMatcherMember(m, "region", []Value{Int(2), Int(3)})
	if err == nil || err.Error() != "string index splits a surrogate pair" {
		t.Errorf("region error: %v", err)
	}
}

// NATIVE testdata/conformance/hybrid_locale_tokens_extended/neighbors/org.tsv
// Replay the captured patterns on both anonymous and direct test entry routes.
func TestHybridLocaleLegacyNeighborNativeConformance(t *testing.T) {
	file, err := os.Open("testdata/conformance/hybrid_locale_tokens_extended/neighbors/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 1+19*6 {
		t.Fatalf("hybrid locale native rows: %d, %v", len(rows), err)
	}
	languages := map[string]string{"de_DE": "de", "es_ES": "es", "fr_FR": "fr"}
	seen := make(map[string]bool)
	for _, row := range rows[1:] {
		api, route, locale, pattern, want := row[0], row[1], row[2], row[3], row[4]
		language, ok := languages[locale]
		key := api + "/" + route + "/" + locale
		if !ok || (route != "anonymous" && route != "istest") || seen[key] {
			t.Fatalf("invalid native locale row %q", row)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			program, e := CompileAnonymousWithOptions(fmt.Sprintf("String observation = Datetime.newInstanceGmt(1500,2,28,12,0,0).format('%s','GMT');", pattern), CompileOptions{APIVersion: api})
			if e != nil {
				t.Fatal(e)
			}
			machine := New(nil)
			machine.SetCurrentUser(storage.Record{Object: "User", Fields: map[string]storage.Value{
				"LocaleSidKey":      storage.StringValue(locale),
				"LanguageLocaleKey": storage.StringValue(language),
				"TimeZoneSidKey":    storage.StringValue("GMT")}})
			if route == "istest" {
				machine.EnableTestContext()
				_, e = machine.ExecuteTestInClass(program, "HybridLocaleProbeTest")
			} else {
				_, e = machine.Execute(program)
			}
			if e != nil {
				t.Fatal(e)
			}
			if got := machine.Globals["observation"].Text; got != want {
				t.Errorf("got %q, native %q", got, want)
			}
		})
	}
}

func TestReviewRegexDateCacheEvictionAlias(t *testing.T) {
	var cache preparedMatcherCache
	p, err := patternCompile([]Value{String("")})
	if err != nil {
		t.Fatal(err)
	}
	m, _, _, _, err := callPatternMember(p, "matcher", []Value{String("😀")})
	if err != nil {
		t.Fatal(err)
	}
	alias, _, _, _, err := callMatcherMemberWithCache(m, "usePattern", []Value{p}, &cache)
	if err != nil || alias.Ref == m.Ref {
		t.Fatalf("alias identity: %v %v", alias, err)
	}
	found, _, _, _, err := callMatcherMemberWithCache(m, "find", nil, &cache)
	if err != nil || !found.Bool {
		t.Fatalf("first find %v %v", found, err)
	}
	matcherMidPairSubjectFor(&cache, m.Ref, "😀")
	for i := uint64(1000); i < 1100; i++ {
		matcherMidPairSubjectFor(&cache, i, "😀")
	}
	if len(cache.positions) > 8 {
		t.Errorf("cache retains %d identities", len(cache.positions))
	}
	found, _, _, _, err = callMatcherMemberWithCache(alias, "find", nil, &cache)
	if err != nil || !found.Bool {
		t.Fatalf("alias find %v %v", found, err)
	}
	start, _, _, _, err := callMatcherMemberWithCache(m, "start", nil, &cache)
	if err != nil || start.Int != 1 {
		t.Errorf("alias start %v %v", start, err)
	}
}

// The replacement sweep includes API 66. The other routes still use their
// existing source-policy gates.
func TestReviewRegexDateUncapturedAPI(t *testing.T) {
	source := `String positions = ''; Matcher m = Pattern.compile('').matcher('😀'); while (m.find()) { positions += m.start() + ','; }
 Integer splitSize = '😀'.split('').size();
 Integer replacedLength = '😀'.replaceAll('','-').length();
 Integer patternSplitSize = Pattern.compile('').split('😀').size();
 Integer matcherReplaceLength = Pattern.compile('').matcher('😀').replaceAll('-').length();`
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "66.0"})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err = machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"positions": "0,2,"} {
		if got := machine.Globals[name].Text; got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	for name, want := range map[string]int64{"splitSize": 1, "replacedLength": 5, "patternSplitSize": 1, "matcherReplaceLength": 5} {
		if got := machine.Globals[name].Int; got != want {
			t.Errorf("%s = %d, want %d", name, got, want)
		}
	}
	region, err := CompileAnonymousWithOptions("Pattern.compile('.').matcher('😀').region(1,2);", CompileOptions{APIVersion: "66.0"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = New(nil).Execute(region)
	if err == nil || !strings.Contains(err.Error(), "string index splits a surrogate pair") {
		t.Errorf("region error: %v", err)
	}

}

func TestReviewRegexDateStarFindNeighbor(t *testing.T) {
	p, err := patternCompile([]Value{String("x*")})
	if err != nil {
		t.Fatal(err)
	}
	m, _, _, _, err := callPatternMember(p, "matcher", []Value{String("😀")})
	if err != nil {
		t.Fatal(err)
	}
	var starts []int64
	for {
		found, _, _, _, e := callMatcherMember(m, "find", nil)
		if e != nil {
			t.Fatal(e)
		}
		if !found.Bool {
			break
		}
		start, _, _, _, e := callMatcherMember(m, "start", nil)
		if e != nil {
			t.Fatal(e)
		}
		starts = append(starts, start.Int)
	}
	if !reflect.DeepEqual(starts, []int64{0, 2}) {
		t.Errorf("star find = %v", starts)
	}
}

func TestReviewRegexDateSubjectNeighbors(t *testing.T) {
	for _, tc := range []struct {
		input       string
		starts      []int64
		replacement string
		split       []string
	}{
		{"😀a", []int64{0, 2, 3}, "-\xed\xa0\xbd-\xed\xb8\x80-a-", []string{"😀", "a"}},
		{"😀😀", []int64{0, 2, 4}, "-\xed\xa0\xbd-\xed\xb8\x80-\xed\xa0\xbd-\xed\xb8\x80-", []string{"😀", "😀"}},
		{"aa😀b", []int64{0, 1, 2, 4, 5}, "-a-a-\xed\xa0\xbd-\xed\xb8\x80-b-", []string{"a", "a", "😀", "b"}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			p, err := patternCompile([]Value{String("")})
			if err != nil {
				t.Fatal(err)
			}
			m, _, _, _, err := callPatternMember(p, "matcher", []Value{String(tc.input)})
			if err != nil {
				t.Fatal(err)
			}
			var starts []int64
			for {
				found, _, _, _, e := callMatcherMember(m, "find", nil)
				if e != nil {
					t.Fatal(e)
				}
				if !found.Bool {
					break
				}
				start, _, _, _, e := callMatcherMember(m, "start", nil)
				if e != nil {
					t.Fatal(e)
				}
				starts = append(starts, start.Int)
			}
			if !reflect.DeepEqual(starts, tc.starts) {
				t.Errorf("find = %v, want %v", starts, tc.starts)
			}
			got, err := stringRegexReplace("String.replaceAll", tc.input, []Value{String(""), String("-")}, true)
			if err != nil || got != tc.replacement {
				t.Errorf("replace = %q, %v; want %q", got, err, tc.replacement)
			}
			parts := splitStringCharacters(tc.input, 0)
			if !reflect.DeepEqual(parts, tc.split) {
				t.Errorf("split = %q, want %q", parts, tc.split)
			}
		})
	}
}

func TestReviewRegexDateUncapturedRoutes(t *testing.T) {
	got, err := stringRegexReplace("String.replaceAll", "a😀b", []Value{String("x*"), String("-")}, true)
	if err != nil || got != "-a-\xed\xa0\xbd-\xed\xb8\x80-b-" {
		t.Errorf("star replacement = %q, %v", got, err)
	}
	program, err := CompileAnonymousWithOptions("Integer count = Pattern.compile('').split('😀').size();", CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err = machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	if got := machine.Globals["count"].Int; got != 1 {
		t.Errorf("pattern split = %d, want 1", got)
	}
}

// Empty-pattern replacement visits the interior boundary of a single pair.
func TestReviewRegexDateEmptyReplacementSinglePair(t *testing.T) {
	source := `String stringResult = '😀'.replaceAll('','-'); String matcherResult = Pattern.compile('').matcher('😀').replaceAll('-');`
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err = machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"stringResult", "matcherResult"} {
		if got := apexStringUTF16Units(machine.Globals[name].Text); !reflect.DeepEqual(got, []uint16{45, 55357, 45, 56832, 45}) {
			t.Errorf("%s units = %v", name, got)
		}
	}
}

func TestReviewRegexDatePatternSwitchNeighbor(t *testing.T) {
	optional, err := patternCompile([]Value{String("z?")})
	if err != nil {
		t.Fatal(err)
	}
	empty, err := patternCompile([]Value{String("")})
	if err != nil {
		t.Fatal(err)
	}
	matcher, _, _, _, err := callPatternMember(optional, "matcher", []Value{String("😀")})
	if err != nil {
		t.Fatal(err)
	}
	found, _, _, _, err := callMatcherMember(matcher, "find", nil)
	if err != nil || !found.Bool {
		t.Fatalf("first find %v, %v", found, err)
	}
	if _, _, _, _, err = callMatcherMember(matcher, "usePattern", []Value{empty}); err != nil {
		t.Fatal(err)
	}
	found, _, _, _, err = callMatcherMember(matcher, "find", nil)
	if err != nil || !found.Bool {
		t.Fatalf("second find %v, %v", found, err)
	}
	start, _, _, _, err := callMatcherMember(matcher, "start", nil)
	if err != nil || start.Int != 2 {
		t.Fatalf("start %v, %v; want 2", start, err)
	}
}

func TestReviewRegexDateVersionSwitchNeighbor(t *testing.T) {
	pattern, err := patternCompile([]Value{String("")})
	if err != nil {
		t.Fatal(err)
	}
	matcher, _, _, _, err := callPatternMember(pattern, "matcher", []Value{String("😀")})
	if err != nil {
		t.Fatal(err)
	}
	var cache preparedMatcherCache
	found, _, _, _, err := callMatcherMemberWithPolicy(matcher, "find", nil, &cache, true)
	if err != nil || !found.Bool {
		t.Fatalf("first find %v, %v", found, err)
	}
	found, _, _, _, err = callMatcherMemberWithPolicy(matcher, "find", nil, &cache, false)
	if err != nil || !found.Bool {
		t.Fatalf("second find %v, %v", found, err)
	}
	start, _, _, _, err := callMatcherMemberWithPolicy(matcher, "start", nil, &cache, false)
	if err != nil || start.Int != 2 {
		t.Fatalf("start %v, %v; want 2", start, err)
	}
}

func TestReviewRegexDateFindStartNeighbor(t *testing.T) {
	pattern, err := patternCompile([]Value{String("")})
	if err != nil {
		t.Fatal(err)
	}
	matcher, _, _, _, err := callPatternMember(pattern, "matcher", []Value{String("😀")})
	if err != nil {
		t.Fatal(err)
	}
	found, _, _, _, err := callMatcherMember(matcher, "find", []Value{Int(0)})
	if err != nil || !found.Bool {
		t.Fatalf("find(0): %v, %v", found, err)
	}
	found, _, _, _, err = callMatcherMember(matcher, "find", nil)
	if err != nil || !found.Bool {
		t.Fatalf("find: %v, %v", found, err)
	}
	start, _, _, _, err := callMatcherMember(matcher, "start", nil)
	if err != nil || start.Int != 2 {
		t.Fatalf("start %v, %v; want 2", start, err)
	}
}

func TestReviewRegexDateMutatorNeighbors(t *testing.T) {
	for _, method := range []string{"usePattern", "useAnchoringBounds", "useTransparentBounds"} {
		for _, before := range []bool{false, true} {
			if method == "usePattern" && before {
				continue
			}
			t.Run(fmt.Sprintf("%s/before=%v", method, before), func(t *testing.T) {
				pattern, err := patternCompile([]Value{String("")})
				if err != nil {
					t.Fatal(err)
				}
				matcher, _, _, _, err := callPatternMember(pattern, "matcher", []Value{String("😀")})
				if err != nil {
					t.Fatal(err)
				}
				mutate := func() {
					t.Helper()
					args := []Value{pattern}
					if method == "useAnchoringBounds" {
						args = []Value{Bool(false)}
					}
					if method == "useTransparentBounds" {
						args = []Value{Bool(true)}
					}
					if _, _, _, _, err = callMatcherMember(matcher, method, args); err != nil {
						t.Fatal(err)
					}
				}
				if before {
					mutate()
				}
				found, _, _, _, err := callMatcherMember(matcher, "find", nil)
				if err != nil || !found.Bool {
					t.Fatalf("first find %v, %v", found, err)
				}
				if !before {
					mutate()
				}
				found, _, _, _, err = callMatcherMember(matcher, "find", nil)
				if err != nil || !found.Bool {
					t.Fatalf("second find %v, %v", found, err)
				}
				start, _, _, _, err := callMatcherMember(matcher, "start", nil)
				if err != nil || start.Int != 2 {
					t.Fatalf("start %v, %v; want 2", start, err)
				}
			})
		}
	}
}

func TestReviewRegexDateFailedMatchesNeighbor(t *testing.T) {
	pattern, err := patternCompile([]Value{String("")})
	if err != nil {
		t.Fatal(err)
	}
	matcher, _, _, _, err := callPatternMember(pattern, "matcher", []Value{String("😀")})
	if err != nil {
		t.Fatal(err)
	}
	found, _, _, _, err := callMatcherMember(matcher, "find", nil)
	if err != nil || !found.Bool {
		t.Fatalf("first find %v, %v", found, err)
	}
	matched, _, _, _, err := callMatcherMember(matcher, "matches", nil)
	if err != nil || matched.Bool {
		t.Fatalf("matches %v, %v", matched, err)
	}
	found, _, _, _, err = callMatcherMember(matcher, "find", nil)
	if err != nil || !found.Bool {
		t.Fatalf("second find %v, %v", found, err)
	}
	start, _, _, _, err := callMatcherMember(matcher, "start", nil)
	if err != nil || start.Int != 2 {
		t.Fatalf("start %v, %v; want 2", start, err)
	}
}

func TestReviewRegexDateReplacementAPISwitchNeighbor(t *testing.T) {
	pattern, err := patternCompile([]Value{String("")})
	if err != nil {
		t.Fatal(err)
	}
	matcher, _, _, _, err := callPatternMember(pattern, "matcher", []Value{String("😀")})
	if err != nil {
		t.Fatal(err)
	}
	var cache preparedMatcherCache
	_, _, _, _, err = callMatcherMemberWithPolicy(matcher, "replaceFirst", []Value{String("-")}, &cache, false)
	if err != nil {
		t.Fatal(err)
	}
	found, _, _, _, err := callMatcherMemberWithPolicy(matcher, "find", nil, &cache, true)
	if err != nil || !found.Bool {
		t.Fatalf("find %v, %v", found, err)
	}
	start, _, _, _, err := callMatcherMemberWithPolicy(matcher, "start", nil, &cache, true)
	if err != nil || start.Int != 2 {
		t.Fatalf("start %v, %v; want 2", start, err)
	}
}
