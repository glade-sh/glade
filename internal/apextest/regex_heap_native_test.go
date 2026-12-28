package apextest

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func regexHeapGrowth(t *testing.T, text string, readings int) []int {
	t.Helper()
	var out []int
	prev := 0
	for i, v := range strings.Split(text, ",") {
		n, err := strconv.Atoi(v)
		if err != nil {
			t.Fatalf("invalid heap observation %q", text)
		}
		if i != 0 {
			out = append(out, n-prev)
		}
		prev = n
	}
	if len(out) != readings-1 {
		t.Fatal(text)
	}
	return out
}

// NATIVE regex_heap/org.tsv:2-17 istest 50.0, 62.0, 67.0, 68.0
func TestRegexHeapGrowth(t *testing.T) {
	const dir = "testdata/conformance/regex_heap/"
	src, err := os.ReadFile(dir + "RegexCostTest.cls")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]map[string][]int{}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		r := strings.Split(line, "\t")
		api, name := r[1], r[2]
		if want[api] == nil {
			want[api] = map[string][]int{}
		}
		diff := regexHeapGrowth(t, r[3], 11)
		if old := want[api][name]; old != nil && !slices.Equal(old, diff) {
			t.Fatal("different growth", line)
		}
		want[api][name] = diff
	}
	if len(want) != 4 {
		t.Fatal("incomplete versions")
	}
	for _, tier := range []string{"bound", "interpreter"} {
		t.Run(tier, func(t *testing.T) {
			defer vm.SetBoundTier(tier == "bound")()
			for api, expected := range want {
				index := flowRefsIndex(t, api, map[string]string{"RegexCostTest": string(src)}, nil)
				report := Run(index, Options{NoDiskCache: true, Parallelism: 1})
				seen := map[string]bool{}
				for _, suite := range report.Suites {
					for _, c := range suite.Cases {
						if c.Problem == nil {
							t.Fatal("expected heap readings")
						}
						_, text, ok := strings.Cut(c.Problem.Message, "OBS|")
						if !ok {
							t.Fatal(c.Problem.Message)
						}
						if got := regexHeapGrowth(t, text, 11); !slices.Equal(got, expected[c.MethodName]) {
							t.Errorf("%s %s growth %v, want %v", api, c.MethodName, got, expected[c.MethodName])
						}
						seen[c.MethodName] = true
					}
				}
				if len(seen) != 2 {
					t.Fatalf("%s: ran %v", api, seen)
				}
			}
		})
	}
}

// NATIVE regex_anonymous/org.tsv:2-5 anonymous 50.0, 62.0, 67.0, 68.0.
func TestAnonymousRegexHeapNative(t *testing.T) {
	const dir = "testdata/conformance/regex_anonymous/"
	source := readFixtureFile(t, dir+"repeated.apex")
	rows := readNativeTSV(t, dir+"org.tsv")
	if len(rows) != 4 {
		t.Fatalf("got %d native rows", len(rows))
	}
	// The two orgs started higher than the local anonymous entry. Pin
	// every absolute reading and compare every change with Salesforce.
	gaps := readNativeTSV(t, dir+"gaps.tsv")
	if len(gaps) != len(rows) {
		t.Fatalf("got %d anonymous startup gaps", len(gaps))
	}
	for i, row := range rows {
		api, want := row["api"], row["outcome"]
		gap := gaps[i]
		if gap["id"] != row["id"] || gap["api"] != api || gap["glade"] == want ||
			!slices.Equal(regexHeapGrowth(t, captureObservation(want), 8), regexHeapGrowth(t, captureObservation(gap["glade"]), 8)) {
			t.Fatalf("invalid startup gap %s: native %s, local %s", api, want, gap["glade"])
		}
		for _, tier := range []string{"bound", "interpreter"} {
			t.Run(tier+"/"+api, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				index := flowRefsIndex(t, api, nil, nil)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true})
				checkAnonymousHeapMeasurement(t, index, runner, api, source, gap["glade"])
			})
		}
	}
}

// Each sample in a saved helper sees the same growth per appended Integer.
// The caller still owns the expression used by the retained Pattern.
func TestRegexHeapInSavedHelper(t *testing.T) {
	const source = `@IsTest private class RegexReader {
		@IsTest static void sample() {
			String expression = 'a';
			measure(expression);
			System.assertEquals('a', expression);
		}
		static void measure(String expression) {
			Pattern p = Pattern.compile(expression);
			List<Integer> xs = new List<Integer>();
			Integer last = 0, current = 0, step = 0;
			for (Integer i = 0; i < 10000; i++) {
				xs.add(i);
				current = Limits.getHeapSize();
				if (i == 1) step = current - last;
				if (i > 1 && current - last != step) System.assertEquals(step, current - last);
				last = current;
			}
			System.assert(step > 0);
			System.assertEquals(10000, xs.size());
			System.assert(p.matcher(expression).matches());
		}
	}`
	for _, tier := range []string{"bound", "interpreter"} {
		t.Run(tier, func(t *testing.T) {
			defer vm.SetBoundTier(tier == "bound")()
			index := flowRefsIndex(t, "68.0", map[string]string{"RegexReader": source}, nil)
			report := Run(index, Options{NoDiskCache: true, Parallelism: 1})
			if got := report.Summary(); got.Total != 1 || got.Passed != 1 {
				t.Fatalf("helper run: %+v, suites: %+v", got, report.Suites)
			}
		})
	}
}

// Overriding the query limit must not change the price of a retained
// expression between the first walk and subsequent readings.
func TestRegexHeapWithExplicitCaps(t *testing.T) {
	const source = `@IsTest private class RegexCapTest {
		@IsTest static void patternReadings() {
			Pattern p = Pattern.compile('a');
			Integer a=0, b=0;
			a=Limits.getHeapSize();
			b=Limits.getHeapSize();
			System.assertEquals(a,b);
		}
		@IsTest static void matcherReadings() {
			Matcher m = Pattern.compile('a').matcher('abc');
			Integer a=0, b=0;
			a=Limits.getHeapSize();
			b=Limits.getHeapSize();
			System.assertEquals(a,b);
		}
	}`
	caps, _ := vm.LimitCapsForProfile("default")
	caps.Queries = 99
	for _, tier := range []string{"bound", "interpreter"} {
		t.Run(tier, func(t *testing.T) {
			defer vm.SetBoundTier(tier == "bound")()
			index := flowRefsIndex(t, "68.0", map[string]string{"RegexCapTest": source}, nil)
			report := Run(index, Options{LimitMode: vm.LimitModePermissive, LimitCaps: caps, LimitCapsSet: true, NoDiskCache: true, Parallelism: 1})
			for _, suite := range report.Suites {
				for _, c := range suite.Cases {
					if c.Problem != nil {
						t.Errorf("%s: %s", c.MethodName, c.Problem.Message)
					}
				}
			}
			if got := report.Summary(); got.Total != 2 || got.Passed != 2 {
				t.Fatalf("explicit caps: %+v", got)
			}
		})
	}
}
