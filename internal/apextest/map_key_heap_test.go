package apextest

import (
	"fmt"
	"maps"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The starting heap varies by org. Compare every change, including the
// releases when the list and then the set stop holding the keys.
// NATIVE map_key_heap testdata/conformance/map_key_heap/org.tsv:2-121 anonymous istest 50.0 62.0 67.0 68.0
// NATIVE paired enums testdata/conformance/map_key_heap/paired/org.tsv:2-17 anonymous istest 50.0 62.0 67.0 68.0
func TestMapKeyHeapNative(t *testing.T) {
	const dir = "testdata/conformance/map_key_heap"
	for _, family := range []struct {
		folder, class string
		methods, rows int
	}{{dir, "KeyReadings", 7, 120}, {dir + "/paired", "PairedKeys", 1, 16}} {
		t.Run(family.class, func(t *testing.T) {
			read := func(name string) string { return readFixtureFile(t, filepath.Join(family.folder, name)) }
			test := family.class + "Test"
			classes := map[string]string{}
			for _, name := range []string{family.class, test} {
				classes[name] = read("force-app/main/default/classes/" + name + ".cls")
			}
			rows := readNativeTSV(t, filepath.Join(family.folder, "org.tsv"))
			if len(rows) != family.rows {
				t.Fatalf("incomplete capture: %d rows", len(rows))
			}
			for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
				t.Run(api, func(t *testing.T) {
					want, repeat := map[string]map[string]bool{}, map[string]map[string]bool{}
					for _, row := range rows {
						if row["api"] != api {
							continue
						}
						key := row["route"] + "/" + row["method"]
						delta := mapKeyChanges(t, strings.TrimPrefix(row["outcome"], "System.AssertException: "))
						run := want
						switch row["run"] {
						case "1":
						case "2":
							run = repeat
						default:
							t.Fatal(row)
						}
						if run[key] == nil {
							run[key] = map[string]bool{}
						}
						if run[key][delta] {
							t.Fatal("duplicate reading", row)
						}
						run[key][delta] = true
					}
					if len(want) != 2*family.methods || len(repeat) != len(want) {
						t.Fatalf("incomplete runs: %d and %d cases", len(want), len(repeat))
					}
					for key, answers := range want {
						if maps.Equal(answers, repeat[key]) {
							continue
						}
						// The paired saved calls differ on the first two enum sizes.
						// Keep both complete series. Both orgs agree on 200 keys.
						if key != "istest/paired" || api != "50.0" || len(repeat[key]) != 1 {
							t.Fatalf("%s: different growth between orgs", key)
						}
						maps.Copy(answers, repeat[key])
						for series := range answers {
							if !strings.HasSuffix(series, "|200,3200,800,-800,-800") {
								t.Fatalf("unexpected paired enum reading: %s", series)
							}
						}
					}
					index := flowRefsIndex(t, api, classes, nil)
					inBothTiers(t, func(t *testing.T) {
						runner := requestRunner(t, index, api)
						saved := savedHeapAssertions(t, index, []string{test})
						if len(saved) != family.methods {
							t.Fatalf("got %d tests", len(saved))
						}
						for key, expected := range want {
							t.Run(key, func(t *testing.T) {
								route, method, _ := strings.Cut(key, "/")
								msg := saved[test+"."+method]
								if route == "anonymous" {
									_, err := runAnonymousObservationOnMachine(t, runner.newMachine(), index, read(method+".apex"), api)
									msg = anonymousAssertionMessage(t, err)
								}
								if got := mapKeyChanges(t, msg); !expected[got] {
									t.Errorf("got %s, native %v", got, expected)
								}
							})
						}
					})
				})
			}
		})
	}
}

func mapKeyChanges(t *testing.T, msg string) string {
	t.Helper()
	groups := strings.Split(msg, "|")
	if len(groups) != 4 || !strings.HasPrefix(groups[0], "Assertion Failed: ") {
		t.Fatalf("missing heap samples: %q", msg)
	}
	var result strings.Builder
	result.WriteString(strings.TrimPrefix(groups[0], "Assertion Failed: "))
	for _, group := range groups[1:] {
		size, raw, _ := strings.Cut(group, ":")
		samples := strings.Split(raw, ",")
		if len(samples) != 5 {
			t.Fatalf("incomplete readings: %q", group)
		}
		fmt.Fprintf(&result, "|%s", size)
		previous := 0
		for i, s := range samples {
			n, err := strconv.Atoi(s)
			if err != nil {
				t.Fatal(err)
			}
			if i > 0 {
				fmt.Fprintf(&result, ",%d", n-previous)
			}
			previous = n
		}
	}
	return result.String()
}
