package apextest

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Replay the November 28 substring captures from
// internal/vm/testdata/hosted_heap_allocations/org.tsv:42-45 through a linked
// project, with the expected growth asserted after the second sample.
func TestHeapStringSpansNativeProjectRoutes(t *testing.T) {
	const probe = `PageReference page = new PageReference('/x');
Integer before = Limits.getHeapSize();
String whole = 'abcdefghij';
String part = whole.substring(%d, %d);
Integer after = Limits.getHeapSize();
System.debug(after - before);
System.assertEquals(11, whole.length() + part.length());
System.assertEquals(%s, after - before);`
	rows := readNativeTSV(t, "testdata/conformance/heap_string_spans/org.tsv")
	if len(rows) != 4 {
		t.Fatalf("got %d substring captures, want 4", len(rows))
	}
	for _, row := range rows {
		api, route := row["api_version"], row["route"]
		for _, span := range []struct {
			name  string
			start int
		}{
			{"prefix", 0},
			{"interior", 1},
		} {
			t.Run(api+"/"+route+"/"+span.name, func(t *testing.T) {
				source := fmt.Sprintf(probe, span.start, span.start+1, row["heap_bytes_delta"])
				runHeapSpanProjectRoute(t, api, route, source)
			})
		}
		t.Run(api+"/"+route+"/entry", func(t *testing.T) {
			// The heap_pricing rows measure zero growth between overwrites
			// and 1,024 bytes when the same entry retains the prefix.
			const entryProbe = `String whole = 'x'.repeat(4096);
Integer first = 0, second = 0, after = 0;
first = Limits.getHeapSize();
second = Limits.getHeapSize();
String part = whole.substring(0, 1024);
after = Limits.getHeapSize();
System.assertEquals(0, second - first, 'first overwrite growth');
System.assertEquals(1024, after - second, 'prefix growth');
System.assertEquals(5120, whole.length() + part.length());`
			runHeapSpanProjectRoute(t, api, route, entryProbe)
		})
	}
}

func runHeapSpanProjectRoute(t *testing.T, api, route, source string) {
	t.Helper()
	if route == "anonymous" {
		index := flowRefsIndex(t, api, nil, nil)
		program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true})
		if _, err := runner.execute(program); err != nil {
			t.Fatal(err)
		}
		return
	}
	if route != "isTest" {
		t.Fatalf("unknown capture route %q", route)
	}
	const class = "HeapStringTest"
	index := flowRefsIndex(t, api, map[string]string{class: "@isTest private class " + class +
		" { @isTest static void measure() {" + source + "} }"}, nil)
	run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "measure", Parallelism: 1, NoDiskCache: true})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("expected one saved substring probe, got %+v", run.Summary())
	}
	if run.Summary().Passed != 1 {
		t.Fatalf("saved substring probe: %+v", run.Suites[0].Cases[0].Problem)
	}
}
