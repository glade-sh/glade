package apextest

import (
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Three heap samples bracket a statement in a six-line anonymous or saved body.
func TestLoopHeapReadingsNativeConformance(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "heap_throw_point", "loop_readings")
	read := func(path string) string { return readFixtureFile(t, filepath.Join(root, path)) }
	body, helper := read("body.apex.in"), read("helper.cls.in")
	saved := read("../anonymous_entry/saved.cls.in")
	var ops map[string]string
	if err := json.Unmarshal([]byte(read("operations.json")), &ops); err != nil {
		t.Fatal(err)
	}
	rows := readNativeTSV(t, filepath.Join(root, "org.tsv"))
	if len(ops) != 14 || len(rows) != 19*len(ops) {
		t.Fatalf("expected 14 operations at APIs 50–68, got %d operations and %d pairs", len(ops), len(rows))
	}
	for version := 50; version <= 68; version++ {
		major := strconv.Itoa(version)
		api := major + ".0"
		t.Run(api, func(t *testing.T) {
			helperName := "HeapRangeHelper" + major
			classes := map[string]string{helperName: strings.ReplaceAll(helper, "HELPER", helperName)}
			bodies := map[string]string{}
			var selected []string
			var pairs []map[string]string
			for _, row := range rows {
				if row["api"] != api {
					continue
				}
				name, op := row["saved_class"], row["case"]
				if name == "" || classes[name] != "" || bodies[op] != "" || ops[op] == "" {
					t.Fatalf("invalid pair %v", row)
				}
				bodies[op] = strings.ReplaceAll(strings.ReplaceAll(body, "@OP@", ops[op]), "HELPER", helperName)
				classes[name] = strings.NewReplacer("@CLASS@", name, "@BODY@", bodies[op]).Replace(saved)
				selected = append(selected, name)
				pairs = append(pairs, row)
			}
			if len(pairs) != len(ops) {
				t.Fatalf("got %d pairs, want %d", len(pairs), len(ops))
			}
			index := flowRefsIndex(t, api, classes, nil)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true})
			savedMessages := savedHeapAssertions(t, index, selected)
			if len(savedMessages) != len(pairs) {
				t.Fatalf("got %d test outcomes, want %d", len(savedMessages), len(pairs))
			}
			for _, route := range []string{"anonymous", "saved"} {
				for _, row := range pairs {
					op := row["case"]
					msg := savedMessages[row["saved_class"]+".sample"]
					if route == "anonymous" {
						_, err := runAnonymousObservationOnMachine(t, runner.newMachine(), index, bodies[op], api)
						msg = anonymousAssertionMessage(t, err)
					}
					tail, ok := strings.CutPrefix(msg, "Assertion Failed: H|")
					if !ok {
						t.Fatalf("%s %s: unexpected assertion %q", route, op, msg)
					}
					observed := heapSampleTriple(t, tail)
					expected := heapSampleTriple(t, row[route])
					if observed != expected {
						t.Errorf("%s %s: readings %v, native %v", route, op, observed, expected)
					}
				}
			}
		})
	}
}

func heapSampleTriple(t *testing.T, s string) [3]int {
	t.Helper()
	var result [3]int
	values := strings.Split(s, "|")
	if len(values) != len(result) {
		t.Fatalf("expected three heap readings: %q", s)
	}
	for i, value := range values {
		n, err := strconv.Atoi(value)
		if err != nil {
			t.Fatalf("invalid heap reading %q", value)
		}
		result[i] = n
	}
	return result
}

func TestSavedLoopHeapWithExplicitCap(t *testing.T) {
	const source = `@IsTest private class LoopHeapTest {
		@IsTest static void observe() {
			Integer before = Limits.getHeapSize();
			Integer middle = Limits.getHeapSize();
			for (Integer i = 0; i < 0; i++) {}
			Integer after = Limits.getHeapSize();
			System.assertEquals(8, middle - before);
			System.assertEquals(20, after - middle);
		}
	}`
	caps, _ := vm.LimitCapsForProfile("strict-sync")
	for _, api := range []string{"62.0", "67.0"} {
		index := flowRefsIndex(t, api, map[string]string{"LoopHeapTest": source}, nil)
		run := Run(index, Options{LimitMode: vm.LimitModeStrict, LimitCaps: caps, LimitCapsSet: true, NoDiskCache: true, Parallelism: 1})
		if run.Summary().Passed != 1 {
			t.Errorf("API %s: %+v", api, run.Suites)
		}
	}
}
