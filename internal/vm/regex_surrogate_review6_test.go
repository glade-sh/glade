package vm

import "testing"

func runSurrogateR6(t *testing.T, api, source string) *VM {
	t.Helper()
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err = machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	return machine
}

// An empty transparent region ends before the low surrogate. The string view
// used by the base cannot consume it, so \p{Cs}X must not match [1,1) of
// 'q\uDE00X'. Base returns false; the captured width 1 and 2 rows are unchanged.
func TestRegexSurrogateEmptyRegionLookingAt(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			m := runSurrogateR6(t, api, `Matcher m = Pattern.compile('\\p{Cs}X').matcher('q' + String.fromCharArray(new List<Integer>{56832}) + 'X').region(1, 1);
 m.useTransparentBounds(true);
 Boolean found = m.lookingAt();
 Boolean foundOpaque = Pattern.compile('\\p{Cs}X').matcher('q' + String.fromCharArray(new List<Integer>{56832}) + 'X').region(1, 1).lookingAt();`)
			for _, name := range []string{"found", "foundOpaque"} {
				if m.Globals[name].Bool {
					t.Errorf("%s = true, want false", name)
				}
			}
		})
	}
}

// Pattern z? is not one of the captured replaceAll shapes, so Matcher.replaceAll
// keeps the base code-point view and does not insert between the pair halves.
func TestRegexSurrogateMatcherReplaceAllUncapturedOptional(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			m := runSurrogateR6(t, api, `String result = Pattern.compile('z?').matcher('😀a').replaceAll('!');`)
			if got, want := m.Globals["result"].Text, "!😀!a!"; got != want {
				t.Errorf("result = %q, want %q", got, want)
			}
		})
	}
}

// Native length of '😀'.replaceAll(”, '-') is 5 ('-', high, '-', low, '-'):
// regex_java_divergence/org.tsv d10_replace_empty (62.0, 67.0: 9 for 'a😀b')
// and matcher-replace-all-utf16/org.tsv (50.0-68.0) agree, so uncaptured 66.0
// follows them rather than the base's 4.
func TestRegexSurrogateStringReplaceAllEmptyLength(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			m := runSurrogateR6(t, api, `Integer single = '😀'.replaceAll('', '-').length(); Integer mixed = 'a😀b'.replaceAll('', '-').length();`)
			if got := m.Globals["single"].Int; got != 5 {
				t.Errorf("single = %d, want 5", got)
			}
			if got := m.Globals["mixed"].Int; got != 9 {
				t.Errorf("mixed = %d, want 9", got)
			}
		})
	}
}
