package vm

import "testing"

func TestRegexReviewRegressions(t *testing.T) {
	for _, tc := range []struct {
		name, source string
	}{
		{"GraphemePatternMatches", `System.assert(Pattern.matches('\\X+', hi));`},
		{"GraphemeFind", `System.assert(Pattern.compile('\\X').matcher(hi).find());`},
		{"GraphemeFindSpan", `Matcher m = Pattern.compile('\\X').matcher(hi);
System.assert(m.find());
System.assertEquals(0, m.start());
System.assertEquals(1, m.end());
System.assertEquals(hi, m.group());`},
		{"TransparentLookingAtRegionEnd", `Matcher m = Pattern.compile('\\p{Cs}X').matcher(hi + 'X').region(0, 1).useTransparentBounds(true);
System.assert(!m.lookingAt());`},
		{"TransparentLookingAtBacktracks", `Matcher m = Pattern.compile('\\p{Cs}X|\\p{Cs}').matcher(hi + 'X').region(0, 1).useTransparentBounds(true);
System.assert(m.lookingAt());
System.assertEquals(0, m.start());
System.assertEquals(1, m.end());`},
		{"TransparentLookingAtLookahead", `Matcher m = Pattern.compile('\\p{Cs}(?=X)').matcher(hi + 'X').region(0, 1).useTransparentBounds(true);
System.assert(m.lookingAt());
System.assertEquals(0, m.start());
System.assertEquals(1, m.end());`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "String hi = '\\uD83D';\n" + tc.source
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "67.0"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := New(nil).Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Replay these observations on the integration base and origin/main as well
// as the candidate. None requires a new Salesforce behavior.
func TestRegexSurrogateBaseDifferential(t *testing.T) {
	for _, tc := range []struct {
		name, source string
	}{
		{"NestedRepeatReplacement", `String input = '😀' + 'a'.repeat(34);
String regex = '^|\\uDE00(a+)+b';
System.assertEquals(('-' + input).getChars(), input.replaceAll(regex, '-').getChars());
Matcher m = Pattern.compile(regex).matcher(input);
System.assertEquals(('-' + input).getChars(), m.replaceAll('-').getChars());
System.assertEquals(true, m.hitEnd());
System.assertEquals(false, m.requireEnd());`},
		{"NestedRepeatOrdinaryMatch", `String input = '😀aab';
String regex = '^|(a+)+b';
System.assertEquals('-😀-', input.replaceAll(regex, '-'));
System.assertEquals('-😀-', Pattern.compile(regex).matcher(input).replaceAll('-'));`},
		{"FailedFindEndFlags", `String hi = '\uD83D';
Matcher m = Pattern.compile(hi + '$(?=b)').matcher(hi);
System.assertEquals(false, m.find());
System.assertEquals(true, m.hitEnd());
System.assertEquals(true, m.requireEnd());`},
		{"ScalarFailedFindEndFlags", `Matcher m = Pattern.compile('�$(?=b)').matcher('�');
System.assertEquals(false, m.find());
System.assertEquals(true, m.hitEnd());
System.assertEquals(true, m.requireEnd());`},
		{"GraphemeOnLoneSurrogate", `String hi = '\uD83D';
System.assert(Pattern.matches('\\X+', hi));
Matcher m = Pattern.compile('\\X').matcher(hi);
System.assert(m.find());`},
		{"TransparentLookingAt", `String hi = '\uD83D';
Matcher crossing = Pattern.compile('\\p{Cs}X').matcher(hi + 'X').region(0, 1).useTransparentBounds(true);
System.assert(!crossing.lookingAt());
Matcher looking = Pattern.compile('X(?=Y)').matcher(hi + 'XY').region(1, 2).useTransparentBounds(true);
System.assert(looking.lookingAt());
System.assertEquals(1, looking.start());
System.assertEquals(2, looking.end());`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(tc.source, CompileOptions{APIVersion: "67.0"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := New(nil).Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
