package vm

import (
	"fmt"
	"testing"
)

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

// Direct String.replaceAll output is captured in
// internal/apextest/testdata/regex_java_divergence/org.tsv:758-759 and 2505-2506.
// The shared Matcher path also preserves both halves at every API from 50 to 68
// (internal/apextest/testdata/conformance/matcher-replace-all-utf16/org.tsv:2-39).
func TestRegexSurrogateStringReplaceAllEmptyLength(t *testing.T) {
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			runSurrogateR6(t, api, `
String single = '😀'.replaceAll('', '-');
String mixed = 'a😀b'.replaceAll('', '-');
System.assertEquals(5, single.length());
System.assertEquals(9, mixed.length());
System.assertEquals(new List<Integer>{45, 55357, 45, 56832, 45}, single.getChars());
System.assertEquals(new List<Integer>{45, 97, 45, 55357, 45, 56832, 45, 98, 45}, mixed.getChars());`)
		})
	}
}
