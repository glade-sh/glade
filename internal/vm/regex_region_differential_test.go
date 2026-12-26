package vm

import (
	"crypto/sha256"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestRegexRegionalLookingAtBaseCases(t *testing.T) {
	const source = `
Matcher possessive = Pattern.compile('a++').matcher('aaa').region(0, 1).useTransparentBounds(true);
System.assert(possessive.lookingAt());
System.assertEquals('aaa', possessive.group());
Matcher unanchored = Pattern.compile('ab').matcher('ab').region(0, 1).useAnchoringBounds(false);
System.assert(unanchored.lookingAt());
System.assertEquals('ab', unanchored.group());
Matcher astralSuffix = Pattern.compile('a++').matcher('aaa😀').region(0, 1).useTransparentBounds(true);
System.assert(astralSuffix.lookingAt());
System.assertEquals('aaa', astralSuffix.group());
Matcher loneSuffix = Pattern.compile('a++').matcher('aaa\uD83D').region(0, 1).useTransparentBounds(true);
System.assert(loneSuffix.lookingAt());
System.assertEquals('aaa', loneSuffix.group());`
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(nil).Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestRegexRegionBaseDifferential(t *testing.T) {
	// Digests of the decision, end flags, span and matched text from the
	// integration base (ba6e149269) and origin/main (7fb6a2b92b). The sweep
	// uses scalar boundaries. Split-pair validation has its own neighbor test.
	for _, tc := range []struct {
		input string
		want  [3]string // lookingAt, matches, find
	}{
		{"aaa", [3]string{
			"b6b28df1e427726ead17251f8bee6a2b1ad37b70bcd16081bdb413f489c2a1f4",
			"68f9477415eaaf8660ee1f5b17dfb792c3c4224602cd031bc5f196a10709a3ad",
			"a1584f2f7a0f1962f2a1e383e53d74bb6b50524eb3ccfa9cd5ee3b348481f476",
		}},
		{"ab", [3]string{
			"19b86766536d97ae82f4d6123701e1e82a81f9cc35c2dcda9218b4f0cbbf6c47",
			"72d6e074b7296e798d5f24adb295e963e00bfd3414e2a6516f827893ebf7af5c",
			"5c9df0b901f109fdfa8f750d2fa974cbf04df84a24ee4082014e3dbf96ce02a6",
		}},
		{"éa한", [3]string{
			"8e0fd5091096e8567a03bac3fd999ea7232aae2fa1f96bd5ad1daed21010d485",
			"ade6cdae40152c516c2e81f2fd01aa23d785f14a2ce3b6372d80b26a0bbe7214",
			"8cc67f2a5d691f6ffaafab65ce895f9600b5478f79a51f405da4a0a54616c354",
		}},
		{"😀", [3]string{
			"0ceacca1d169b115422fd3eade9024f8311fd43afb213cc2c750a8017c763baf",
			"14a695c2119496486bb97a1bae0f312f5210b93fcd8a2deccf77ea2a35eda215",
			"9531654b20005a606d334575b16af38e6d734e6c4021c12d22aa8a982264c3cd",
		}},
		{"a😀b", [3]string{
			"b0830bd8a86aed90fd1f58aaf6b5f6c185e0db8205a93add27473c03bc14be0e",
			"cd33837d0957115a830e8f3d64bb9e692b751bb3096aabbb677ff545c50931b5",
			"56304dd31f36740922069444399c95ccab0dc49612d45684d4fd114eb3d5ee1f",
		}},
		{"aaa😀", [3]string{
			"f3a30b09591f77da294a0141393ae43d79d42f7d1be3c72bd17b2efe01e7cb0d",
			"9301c1d08b1494dc73a0ac134a2db43d19f64edb8fb621fef2e560051e6c07b2",
			"1890630be2da0870e0aee09ae7828c6f2b7f51d418f0342300f951c9cd2edb48",
		}},
	} {
		var boundaries []string
		units := 0
		for _, r := range tc.input {
			boundaries = append(boundaries, strconv.Itoa(units))
			units += utf16.RuneLen(r)
		}
		boundaries = append(boundaries, strconv.Itoa(units))
		for _, api := range []string{"62.0", "67.0", "68.0"} {
			for i, op := range []string{"lookingAt", "matches", "find"} {
				t.Run(tc.input+"/"+api+"/"+op, func(t *testing.T) {
					source := fmt.Sprintf(`
String input = '%s';
List<Integer> boundaries = new List<Integer>{%s};
List<String> results = new List<String>();
for (String regex : new List<String>{'', 'a++', 'ab', '.*+', 'ab|a', 'a(?=b)', '(?<=a)b', '(a|.)', '^.$', 'a$', '\\b', '\\X', '😀+'}) {
    Pattern p = Pattern.compile(regex);
    for (Integer fromIndex : boundaries) {
        for (Integer toIndex : boundaries) {
            if (toIndex < fromIndex) continue;
            for (Boolean transparent : new List<Boolean>{false, true}) {
                for (Boolean anchoring : new List<Boolean>{false, true}) {
                    try {
                        Matcher m = p.matcher(input).useTransparentBounds(transparent).useAnchoringBounds(anchoring).region(fromIndex, toIndex);
                        Boolean matched = m.%s();
                        String observation = matched + ':' + m.hitEnd() + ':' + m.requireEnd();
                        if (matched) {
                            observation += ':' + m.start() + ':' + m.end() + ':' + m.group();
                        }
                        results.add(observation);
                    } catch (Exception e) {
                        results.add(e.getTypeName() + ':' + e.getMessage());
                    }
                }
            }
        }
    }
}
String observation = String.join(results, '|');`, tc.input, strings.Join(boundaries, ","), op)
					program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					machine := New(nil)
					if _, err := machine.Execute(program); err != nil {
						t.Fatal(err)
					}
					regions := len(boundaries) * (len(boundaries) + 1) / 2
					if got, want := len(machine.Globals["results"].Coll.GetList()), 13*4*regions; got != want {
						t.Fatalf("got %d observations, want %d", got, want)
					}
					got := fmt.Sprintf("%x", sha256.Sum256([]byte(machine.Globals["observation"].Text)))
					if got != tc.want[i] {
						t.Fatalf("observations digest = %s, base = %s", got, tc.want[i])
					}
				})
			}
		}
	}
}

func BenchmarkRegexRegionalLookingAt(b *testing.B) {
	for _, tc := range []struct {
		name, pattern, input   string
		transparent, anchoring bool
	}{
		{"TransparentPossessive", "a++", "aaa", true, true},
		{"OpaqueWithoutAnchoring", "ab", "ab", false, false},
		{"TransparentAstralSuffix", "a++", "aaa😀", true, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			pattern, err := patternCompile([]Value{String(tc.pattern)})
			if err != nil {
				b.Fatal(err)
			}
			matcher, _, _, _, err := callPatternMember(pattern, "matcher", []Value{String(tc.input)})
			if err != nil {
				b.Fatal(err)
			}
			matcher.Fields["regionStart"] = Int(0)
			matcher.Fields["regionEnd"] = Int(1)
			matcher.Fields["transparentBounds"] = Bool(tc.transparent)
			matcher.Fields["anchoringBounds"] = Bool(tc.anchoring)
			b.ReportAllocs()
			for b.Loop() {
				matched, _, _, _, err := callMatcherMember(matcher, "lookingAt", nil)
				if err != nil || !matched.Bool {
					b.Fatalf("lookingAt = %v, %v; want true", matched, err)
				}
			}
		})
	}
}
