package apextest

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

var heapNumbers = regexp.MustCompile(`\d+`)

// Readings in Execute Anonymous source and in the classes it calls. A called
// class holds its operands, records, describes and finished blocks as a saved
// test's class does, and every frame below it stays on the heap.
//
// Each row lists its readings in order. Glade starts at 174 bytes, so readings
// from an org that starts higher are compared after taking off the difference;
// a value under 174 is a difference between two readings. gaps.tsv lists the
// answers Glade does not match, as in the other heap fixtures.
//
// NATIVE anonymous_class_heap testdata/conformance/heap_anonymous_classes/org.tsv:2-181 anonymous 50.0,62.0,66.0-68.0
func TestAnonymousClassHeapNativeConformance(t *testing.T) {
	const dir, start = "testdata/conformance/heap_anonymous_classes", 174
	bodies := map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "bodies.tsv")) {
		bodies[row["capture"]+"/"+row["case"]] = row["body"]
	}
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	if len(bodies) != 36 || len(rows) != 5*len(bodies) {
		t.Fatalf("%d bodies and %d rows, want 36 and 180", len(bodies), len(rows))
	}
	sources := readSourceBundle(t, filepath.Join(dir, "sources.txt"))
	gaps := readHeapGaps(t, dir)
	readings := func(t *testing.T, text string, above int) string {
		t.Helper()
		_, tail, ok := strings.Cut(text, "Assertion Failed: ")
		if !ok {
			t.Fatalf("no readings in %q", text)
		}
		numbers := heapNumbers.FindAllString(tail, -1)
		for i, number := range numbers {
			if n, _ := strconv.Atoi(number); n >= start {
				numbers[i] = strconv.Itoa(n - above)
			}
		}
		return strings.Join(numbers, "|")
	}
	indexes := map[string]typesys.Index{}
	for _, row := range rows {
		if api := row["api"]; indexes[api].Project.Root == "" {
			indexes[api] = flowRefsIndex(t, api, sources, nil)
		}
	}
	for i, row := range rows {
		name, api := row["capture"]+"/"+row["case"], row["api"]
		t.Run(name+"/"+api, func(t *testing.T) {
			startup, err := strconv.Atoi(row["startup"])
			if err != nil || bodies[name] == "" {
				t.Fatalf("org.tsv:%d: no body or startup size", i+2)
			}
			index, machine := indexes[api], vm.New(nil)
			if err := RegisterProjectRuntimeForRequest(machine, index); err != nil {
				t.Fatal(err)
			}
			_, err = runAnonymousObservationOnMachine(t, machine, index, bodies[name], api)
			gap := gaps[row["capture"]+"/anonymous."+row["case"]]
			checkHeapReading(t, fmt.Sprintf("org.tsv:%d %s", i+2, name), strings.TrimSuffix(api, ".0"),
				readings(t, fmt.Sprint(err), 0), readings(t, row["outcome"], startup-start), gap)
		})
	}
}
