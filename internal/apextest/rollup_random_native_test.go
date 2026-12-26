package apextest

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// TestRollupRandomMatchesNative runs random cases over the axes of a roll-up:
// insert, update, delete, undelete, upsert and moves of the first, a middle and
// the last child, child objects with and without a trigger and with one or two
// parents, SUM, COUNT, MIN, MAX and filtered roll-ups, a parent over the parent,
// formulas over roll-ups, nested statements, refusals, savepoints. Every trigger
// run logs the old, the new and the queried roll-ups. The cases in gaps.tsv
// still differ.
//
// NATIVE rollup_random/org.tsv, @IsTest at 62.0 and 68.0, some also at 50.0 and 67.0.
func TestRollupRandomMatchesNative(t *testing.T) {
	const dir = "testdata/conformance/rollup_random"
	var gaps []string
	for _, line := range capturedRows(t, dir, "gaps.tsv") {
		gaps = append(gaps, strings.Fields(strings.Split(line+"\t", "\t")[4])...)
	}
	replayCapturedMethods(t, dir, gaps)
}

func capturedRows(t *testing.T, dir, name string) []string {
	t.Helper()
	data, err := os.ReadFile(dir + "/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")[1:]
}

// capturedTextLimit is the length from which an org cuts a long message.
const capturedTextLimit = 3700

// replayCapturedMethods runs a captured project at each of its API versions and
// compares the text that each test method fails with. A method in gaps must
// still differ.
func replayCapturedMethods(t *testing.T, dir string, gaps []string) {
	t.Helper()
	native := map[string]map[string]string{}
	for _, line := range capturedRows(t, dir, "org.tsv") {
		row := strings.SplitN(line, "\t", 4)
		for _, api := range strings.Fields(row[0]) {
			if native[api] == nil {
				native[api] = map[string]string{}
			}
			native[api][row[2]] = strings.ReplaceAll(row[3], `\n`, "\n")
		}
	}
	cache := newConformanceProjectCache(t)
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			seen := 0
			for _, suite := range Run(cache.index(t, api, capturedProjectFiles(t, dir, api)), Options{NoDiskCache: true, Parallelism: 4}).Suites {
				for _, result := range suite.Cases {
					want, ok := native[api][result.MethodName]
					if !ok {
						continue
					}
					seen++
					if result.Problem == nil {
						t.Errorf("%s passed", result.MethodName)
						continue
					}
					got := strings.TrimSpace(strings.TrimPrefix(result.Problem.Message, "Assertion Failed: "))
					if len(want) > capturedTextLimit && strings.HasPrefix(got, want) {
						got = want
					}
					gap := slices.Contains(gaps, result.MethodName)
					if gap && got == want {
						t.Errorf("%s matches now, take it out of the gaps", result.MethodName)
					}
					if !gap && got != want {
						t.Errorf("%s\ngot\n%s\nwant\n%s", result.MethodName, got, want)
					}
				}
			}
			if seen != len(native[api]) {
				t.Errorf("compared %d methods, native has %d", seen, len(native[api]))
			}
		})
	}
}
