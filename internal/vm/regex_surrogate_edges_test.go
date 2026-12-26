package vm

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// NATIVE testdata/conformance/regex_surrogate_edges/org.tsv anonymous API 50.0 through 68.0.
func TestRegexSurrogateEdgesNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/regex_surrogate_edges"
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	header, dataRows, _ := strings.Cut(string(data), "\n")
	if header != "case\tapi\troute\tobservation" {
		t.Fatalf("unexpected header %q", header)
	}
	rows := strings.Split(strings.TrimSuffix(dataRows, "\n"), "\n")
	line := 0
	for _, probe := range []struct {
		name  string
		count int
	}{{"looking_at", 192}, {"replace_all", 45}} {
		body, err := os.ReadFile(filepath.Join(dir, probe.name+".apex"))
		if err != nil {
			t.Fatal(err)
		}
		for major := 50; major <= 68; major++ {
			api := fmt.Sprintf("%d.0", major)
			first := line
			line += probe.count
			if line > len(rows) {
				t.Fatal("incomplete capture")
			}
			t.Run(probe.name+"/"+api, func(t *testing.T) {
				program, err := CompileAnonymousWithOptions(string(body), CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				machine := New(nil)
				machine.SetToolingExecuteAnonymous(true)
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
				values := machine.Globals["observations"].Coll.GetList()
				if len(values) != probe.count {
					t.Fatalf("got %d observations, want %d", len(values), probe.count)
				}
				prefix := probe.name + "\t" + api + "\tanonymous\t"
				for i, v := range values {
					if got, want := prefix+v.Text, rows[first+i]; got != want {
						t.Errorf("org.tsv:%d got %q, want %q", first+i+2, got, want)
					}
				}
			})
		}
	}
	if len(rows) != line {
		t.Fatalf("unexpected trailing rows (%d)", len(rows)-line)
	}
}

// The same assertions run on origin/main. The regional boundary is a scalar,
// or the expression has a capturing group. The two-character lookahead
// and optional literal also have no native mid-pair restart row.
func TestRegexSurrogateEdgeBaseNeighbors(t *testing.T) {
	const body = `
Matcher m = Pattern.compile('a++').matcher('aaa\\uDE00').region(0, 1).useTransparentBounds(true);
System.assert(m.lookingAt());
System.assertEquals('aaa', m.group());
System.assertEquals(3, m.end());
String input = '\uDE00X';
Matcher grouped = Pattern.compile('(.*X)').matcher(input).region(0, 1).useTransparentBounds(true);
System.assert(grouped.lookingAt());
System.assertEquals(input.getChars(), grouped.group(1).getChars());
System.assertEquals(2, grouped.end(1));
Matcher wider = Pattern.compile('.*X').matcher('q' + input).region(0, 2).useTransparentBounds(true);
System.assert(wider.lookingAt());
System.assertEquals(3, wider.end());
System.assertEquals('!😀!aa', '😀aa'.replaceAll('(?=..)', '!'));
System.assertEquals('!😀!a!', '😀a'.replaceAll('z?', '!'));
System.assertEquals('!😀a', '😀a'.replaceFirst('(?=.)', '!'));
`
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := New(nil).Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// On API versions without these edge rows, the same probes retain the
// origin/main match decision, flags and replacement bytes.
func TestRegexSurrogateEdgeUncapturedAPI(t *testing.T) {
	const body = `
Matcher low = Pattern.compile('\\p{Cs}X').matcher('\uDE00X').region(0, 1).useTransparentBounds(true);
System.assertEquals(false, low.lookingAt());
System.assertEquals(false, low.hitEnd());
System.assertEquals(false, low.requireEnd());
Matcher high = Pattern.compile('.*X').matcher('\uD83DX').region(0, 1).useTransparentBounds(true);
System.assert(high.lookingAt());
System.assertEquals(2, high.end());
System.assertEquals('!😀!a', '😀a'.replaceAll('(?=.)', '!'));
`
	for _, api := range []string{"51.0", "61.0", "63.0", "66.0"} {
		t.Run(api, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := New(nil).Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// These uncaptured expressions use the same raw UTF-8 view for the pattern,
// grapheme boundaries, search and reported offsets as origin/main.
func TestRegexSurrogateEdgeRawBaseNeighbors(t *testing.T) {
	const boundsError = "byte index is not a rune boundary"
	for _, tc := range []struct{ expression, observation, err string }{
		{`'(' + edge + ')'`, "true,false,false,1,2,[56832]", ""},
		{`'\uD83D'`, "true,false,false,1,2,[56832]", ""},
		{`'�'`, "true,false,false", boundsError},
		{`'(.)'`, "true,false,false", boundsError},
		{`'\\X'`, "true,false,false", boundsError},
		{`'(\\X)'`, "true,false,false", boundsError},
	} {
		for _, transparent := range []bool{false, true} {
			body := fmt.Sprintf(`
String edge = '\uDE00';
Matcher m = Pattern.compile(%s).matcher('q' + edge + 'X').region(1, 2).useTransparentBounds(%t);
Boolean found = m.lookingAt();
String observation = found + ',' + m.hitEnd() + ',' + m.requireEnd();
if (found) observation += ',' + m.start() + ',' + m.end() + ',' + JSON.serialize(m.group().getChars());`, tc.expression, transparent)
			for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
				t.Run(fmt.Sprintf("%s/%t/%s", tc.expression, transparent, api), func(t *testing.T) {
					program, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					machine := New(nil)
					_, err = machine.Execute(program)
					if tc.err == "" && err != nil || tc.err != "" && (err == nil || err.Error() != tc.err) {
						t.Fatalf("execution error = %v, base error = %q", err, tc.err)
					}
					if got := machine.Globals["observation"].Text; got != tc.observation {
						t.Fatalf("observation = %q, base = %q", got, tc.observation)
					}
				})
			}
		}
	}
}

func BenchmarkRegexSurrogateEdges(b *testing.B) {
	for _, tc := range []struct{ name, input, expression string }{
		{"LowProperty", "\xed\xb8\x80X", `\p{Cs}X`},
		{"HighGreedy", "\xed\xa0\xbdX", ".*X"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			pattern, err := patternCompile([]Value{String(tc.expression)})
			if err != nil {
				b.Fatal(err)
			}
			matcher, _, _, _, err := callPatternMember(pattern, "matcher", []Value{String(tc.input)})
			if err != nil {
				b.Fatal(err)
			}
			matcher.Fields["regionEnd"] = Int(1)
			matcher.Fields["transparentBounds"] = Bool(true)
			b.ReportAllocs()
			for b.Loop() {
				if _, _, _, _, err := callMatcherMember(matcher, "lookingAt", nil); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	b.Run("DirectLookahead", func(b *testing.B) {
		args := []Value{String("(?=.)"), String("!")}
		b.ReportAllocs()
		for b.Loop() {
			if _, err := stringRegexReplace("String.replaceAll", "😀a", args, true); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func TestRegexSurrogateStackOverflowBothRoutes(t *testing.T) {
	program, err := CompileAnonymousWithOptions(`
String hi = String.fromCharArray(new List<Integer>{55357});
String expr = '(a|b)*' + hi;
for (Integer n : new List<Integer>{1200,1300}) {
    String subject = 'a'.repeat(n) + hi;
    for (String method : new List<String>{'Pattern.matches','Matcher.matches','Matcher.lookingAt'}) {
        String outcome;
        try {
            Boolean matched;
            if (method == 'Pattern.matches') {
                matched = Pattern.matches(expr,subject);
            } else {
                Matcher m = Pattern.compile(expr).matcher(subject);
                matched = method == 'Matcher.matches' ? m.matches() : m.lookingAt();
            }
            outcome = String.valueOf(matched);
        } catch (StringException e) {
            outcome = e.getMessage();
        }
        System.assertEquals(n == 1200 ? 'true' : 'Stack Overflow',outcome,method);
    }
}
`, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(nil).Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestMatcherDecodedSearchErrorFallsBack(t *testing.T) {
	const input = "\xed\xa0\xbd"
	for _, method := range []string{"matches", "lookingAt"} {
		t.Run(method, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(
				`Boolean matched = Pattern.compile('\\p{Cs}').matcher('\uD83D').`+method+`();`,
				CompileOptions{APIVersion: "67.0"})
			if err != nil {
				t.Fatal(err)
			}
			var faulted, retried bool
			regexp2SearchFault = func(subject string) error {
				if !faulted && subject == "" {
					faulted = true
					return fmt.Errorf("decoded search failed")
				}
				if faulted && subject == input {
					retried = true
				}
				return nil
			}
			t.Cleanup(func() { regexp2SearchFault = nil })
			machine := New(nil)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
			if got := machine.Globals["matched"]; !faulted || !retried || got.Kind != ValueBool || got.Bool {
				t.Fatalf("decoded fault=%t ordinary retry=%t matched=%v", faulted, retried, got)
			}
		})
	}
}
