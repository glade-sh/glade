package vm

import (
	"reflect"
	"strings"
	"testing"
)

func TestRegexReplacementUTF16(t *testing.T) {
	source := `
String pair = '😀';
String all = Pattern.compile('').matcher(pair).replaceAll('-');
System.assertEquals(new List<Integer>{45, 55357, 45, 56832, 45}, all.getChars());
System.assertEquals(55357, all.charAt(1));
System.assertEquals(56832, all.substring(3, 4).charAt(0));
System.assertEquals('-H-L-', all.replace(pair.substring(0, 1), 'H').replace(pair.substring(1), 'L'));
System.assertEquals(all, String.fromCharArray(all.getChars()));
System.assertEquals(all, (String)JSON.deserialize(JSON.serialize(all), String.class));
System.assertEquals(pair, all.replaceAll('-', ''));
System.assertEquals(pair, all.replace('-', ''));
System.assertEquals('-😀', Pattern.compile('').matcher(pair).replaceFirst('-'));
System.assertEquals('x', Pattern.compile('.').matcher(pair).replaceFirst('x'));
System.assertEquals(pair, Pattern.compile('').matcher(pair).replaceAll(''));
System.assertEquals(all, pair.replaceAll('x*', '-'));
System.assertEquals('x', pair.replaceAll('.', 'x'));
System.assertEquals(all, all.replaceAll('(.)', '$1'));
String lone = pair.substring(0, 1);
System.assertEquals('H', lone.replaceAll(lone, 'H'));
System.assertEquals('H', lone.replaceAll('\\Q' + lone + '\\E', 'H'));
System.assertEquals('H', Pattern.compile(lone).matcher(lone).replaceFirst('H'));
String literal = lone + '$1';
System.assertEquals(literal, Pattern.compile('x').matcher('x').replaceAll(Matcher.quoteReplacement(literal)));
Matcher loneMatcher = Pattern.compile('(.)').matcher(lone);
System.assertEquals(lone, loneMatcher.replaceFirst('$1'));
System.assertEquals(lone, loneMatcher.group(1));
String mixed = lone + 'X' + pair;
System.assertEquals(new List<Integer>{45, 55357, 45, 88, 45, 55357, 45, 56832, 45},
    mixed.replaceAll('', '-').getChars());
System.assertEquals(new List<Integer>{55357, 120}, 'x'.replaceAll('^', lone).getChars());
`
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(nil).Execute(program); err != nil {
		t.Fatal(err)
	}
}

// Expected results are also exercised on the integration base. Cover each
// shared route, including captures, zero-width assertions, and BMP U+FFFD.
func TestRegexReplacementBMPBaseDifferential(t *testing.T) {
	tests := []struct {
		pattern, input, replacement, all, first string
	}{
		{"", "aΩ�", "-", "-a-Ω-�-", "-aΩ�"},
		{"x*", "xxéx日", "$0_", "xx__éx__日_", "xx_éx日"},
		{"(?=é)|$", "aé日", "+", "a+é日+", "a+é日"},
		{"(é)(日)?", "é日Ωé", "$2$1", "日éΩé", "日éΩé"},
		{"a", "Ω日", "$9", "Ω日", "Ω日"},
		{"(Ω)", "ΩéΩ", `\$$1`, "$Ωé$Ω", "$ΩéΩ"},
	}
	for _, tc := range tests {
		t.Run(tc.pattern, func(t *testing.T) {
			pattern, err := patternCompile([]Value{String(tc.pattern)})
			if err != nil {
				t.Fatal(err)
			}
			for _, method := range []string{"replaceAll", "replaceFirst"} {
				want := tc.all
				if method == "replaceFirst" {
					want = tc.first
				}
				matcher, _, _, _, err := callPatternMember(pattern, "matcher", []Value{String(tc.input)})
				if err != nil {
					t.Fatal(err)
				}
				got, _, _, _, err := callMatcherMember(matcher, method, []Value{String(tc.replacement)})
				if err != nil || got.Text != want {
					t.Errorf("Matcher.%s = %q, %v, want %q", method, got.Text, err, want)
				}
				got, _, err = callStringMember(String(tc.input), method, []Value{String(tc.pattern), String(tc.replacement)})
				if err != nil || got.Text != want {
					t.Errorf("String.%s = %q, %v, want %q", method, got.Text, err, want)
				}
			}
		})
	}
}

// Allocation budgets were measured on the v040-int3 integration base with
// Go 1.27.4. They catch a UTF-16 side buffer leaking onto ordinary inputs.
var ordinaryRegexReplacementInputs = []struct {
	name, fragment string
	maxAllocs      float64
}{
	{"ASCII", "apple ", 397},
	{"BMP", "éΩ日 ", 205},
}

func TestRegexReplacementOrdinaryAllocationBudget(t *testing.T) {
	for _, input := range ordinaryRegexReplacementInputs {
		t.Run(input.name, func(t *testing.T) {
			text := strings.Repeat(input.fragment, 32)
			args := []Value{String("[aeé]"), String("_")}
			got := testing.AllocsPerRun(20, func() {
				if _, err := stringRegexReplace("String.replaceAll", text, args, true); err != nil {
					t.Fatal(err)
				}
			})
			if got > input.maxAllocs {
				t.Errorf("got %.0f allocations per call, integration base budget %.0f", got, input.maxAllocs)
			}
		})
	}
}

func BenchmarkRegexReplacementOrdinary(b *testing.B) {
	for _, input := range ordinaryRegexReplacementInputs {
		b.Run(input.name, func(b *testing.B) {
			text := strings.Repeat(input.fragment, 32)
			args := []Value{String("[aeé]"), String("_")}
			b.ReportAllocs()
			for b.Loop() {
				if _, err := stringRegexReplace("String.replaceAll", text, args, true); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestRegexReplacementMidPairConsuming(t *testing.T) {
	// A zero-width match at the start moves the cursor onto the low
	// surrogate, which '.' can then consume. The high surrogate remains.
	got, err := stringRegexReplace("String.replaceAll", "😀b", []Value{String("^|."), String("-")}, true)
	want := []uint16{45, 55357, 45, 45}
	if units := apexStringUTF16Units(got); err != nil || !reflect.DeepEqual(units, want) {
		t.Fatalf("units = %v, %v, want %v", units, err, want)
	}
}

func BenchmarkMatcherReplaceAllMidPairConsuming(b *testing.B) {
	// A line-start assertion restarts at the low surrogate on every line.
	pattern, err := patternCompile([]Value{String("(?m)^|.")})
	if err != nil {
		b.Fatal(err)
	}
	input := String(strings.Repeat("😀\n", 16383) + "😀")
	const replacedPair = "-\xed\xa0\xbd-"
	want := strings.Repeat(replacedPair+"\n", 16383) + replacedPair
	for b.Loop() {
		matcher, _, _, _, err := callPatternMember(pattern, "matcher", []Value{input})
		if err != nil {
			b.Fatal(err)
		}
		got, _, _, _, err := callMatcherMember(matcher, "replaceAll", []Value{String("-")})
		if err != nil || got.Text != want {
			b.Fatalf("replaceAll returned %d bytes, err %v; want %d matching bytes", len(got.Text), err, len(want))
		}
	}
}
