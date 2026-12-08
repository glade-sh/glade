package vm

import "testing"

func TestRegexLoneSurrogateRegressions(t *testing.T) {
	for _, tc := range []struct {
		name, source string
	}{
		{"RegionFind", `Matcher m = Pattern.compile('X').matcher(hi + 'XY').region(0, 2);
System.assert(m.find());
System.assertEquals('X', m.group());
System.assertEquals(1, m.start());
System.assertEquals(2, m.end());`},
		{"WholeLookingAt", `Matcher m = Pattern.compile('.*X').matcher(hi + 'X');
System.assert(m.lookingAt());
System.assertEquals(0, m.start());
System.assertEquals(2, m.end());`},
		{"TransparentLookingAt", `Matcher m = Pattern.compile('X').matcher(hi + 'XY').region(1, 2).useTransparentBounds(true);
System.assert(m.lookingAt());
System.assertEquals(1, m.start());
System.assertEquals(2, m.end());`},
		{"StringSplit", `System.assertEquals(new List<String>{'a', 'b'}, ('a' + hi + 'b').split(hi));`},
		{"PatternSplit", `System.assertEquals(new List<String>{'a', 'b'}, Pattern.compile(hi).split('a' + hi + 'b'));`},
		{"CommentsReplace", `System.assertEquals('H', hi.replaceAll('(?x) ' + hi, 'H'));`},
		{"LinearNoMatch", `String input = hi + 'a'.repeat(28);
System.assertEquals(input, input.replaceAll('(a+)+b', '-'));`},
		{"LinearMatch", `String input = hi + 'a'.repeat(28) + 'b';
System.assertEquals('-', input.replaceAll('^.(a+)+b', '-'));`},
		{"GraphemeBoundaryFind", `Matcher m = Pattern.compile('X\\b{g}').matcher(hi + 'X');
System.assert(m.find());
System.assertEquals('X', m.group());
System.assertEquals(1, m.start());
System.assertEquals(2, m.end());`},
		{"GraphemeBoundaryLoneSurrogate", `String literal = hi + '\\b{g}';
System.assert(Pattern.matches(literal, hi));
Pattern literalPattern = Pattern.compile(literal);
System.assert(literalPattern.matcher(hi).find());
System.assert(literalPattern.matcher(hi).lookingAt());
System.assert(literalPattern.matcher(hi).matches());
String regex = '(' + hi + ')\\b{g}';
Pattern p = Pattern.compile(regex);
System.assert(Pattern.matches(regex, hi));
Matcher found = p.matcher(hi);
System.assert(found.find());
System.assertEquals(hi, found.group(1));
System.assertEquals(0, found.start(1));
System.assertEquals(1, found.end(1));
Matcher looking = p.matcher(hi);
System.assert(looking.lookingAt());
System.assertEquals(hi, looking.group(1));
System.assertEquals(1, looking.end(1));
Matcher whole = p.matcher(hi);
System.assert(whole.matches());
System.assertEquals(hi, whole.group(1));
System.assertEquals(1, whole.end(1));`},
		{"FailedFindRequireEnd", `Matcher m = Pattern.compile('a\\B').matcher(hi + 'a');
System.assert(!m.find());
System.assertEquals(true, m.requireEnd());`},
		{"LongSubjectLiteralReplace", `String prefix = 'q'.repeat(1300);
System.assert((prefix + hi + 'xxx').replaceAll(hi + '(x|Y)*', '-') == prefix + '-');`},
		{"LookingAtStackOverflow", `Matcher m = Pattern.compile('(a|b)*').matcher('a'.repeat(1300) + hi);
String message = null;
try {
    m.lookingAt();
} catch (StringException e) {
    message = e.getMessage();
}
System.assertEquals('Stack Overflow', message);`},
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
