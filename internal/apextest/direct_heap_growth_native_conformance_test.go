package apextest

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func TestDirectHeapGrowthNativeConformance(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "source_boundary", "heap", "direct_growth")
	read := func(name string) string { return readFixtureFile(t, filepath.Join(root, name)) }
	var prefixes map[string]string
	if err := json.Unmarshal([]byte(read("prefixes.json")), &prefixes); err != nil {
		t.Fatal(err)
	}
	var growth string
	wrappers := map[string]sourceBoundaryRow{}
	for _, row := range sourceBoundaryRows(t, "heap") {
		if row.ID == "growth" {
			switch row.Route {
			case "anonymous":
				if growth != "" && growth != row.Source {
					t.Fatal("expected the same anonymous growth source at each API")
				}
				growth = row.Source
			case "queueable":
				// These two captures provide the wrappers used by the direct growth grid.
				switch row.API {
				case "62.0", "67.0":
					wrappers[row.API] = row
				}
			}
		}
	}
	sample, worker, saved := read("sample.apex"), read("HeapSample.cls"), read("saved.cls.in")
	rows := readNativeTSV(t, filepath.Join(root, "org.tsv"))
	if len(rows) != 27 || growth == "" || len(wrappers) != 2 {
		t.Fatal("missing direct growth captures or sources")
	}
	for _, row := range rows {
		api, route, name := row["api"], row["route"], row["case"]
		t.Run(strings.Join([]string{api, route, name, row["prefix"]}, "/"), func(t *testing.T) {
			prefix, ok := prefixes[row["prefix"]]
			if !ok {
				t.Fatalf("missing prefix %q", row["prefix"])
			}
			body := prefix + growth
			var got string
			if route == "anonymous" {
				if name == "sample" {
					body = sample
				}
				got = strictAnonymousHeapObservation(t, api, body)
			} else {
				testClass := name
				classes := map[string]string{}
				switch route {
				case "queueable":
					wrapper := wrappers[api]
					if name == "sample" {
						// The capture deploys the same wrapper at all three APIs.
						wrapper = wrappers["62.0"]
						classes["HeapSample"] = worker
					} else {
						classes["HeapSample"] = wrapper.Classes["HeapSample"]
					}
					testClass = wrapper.ClassName
					classes[testClass] = wrapper.Source
				case "saved":
					classes[testClass] = strings.NewReplacer("@CLASS@", testClass, "@BODY@", body).Replace(saved)
				default:
					t.Fatalf("unknown heap capture route %q", route)
				}
				got = strictSavedHeapObservation(t, api, testClass, classes)
			}
			if got != row["message"] {
				t.Errorf("heap result = %q, native %q", got, row["message"])
			}
		})
	}
}

func strictAnonymousHeapObservation(t *testing.T, api, body string) string {
	t.Helper()
	machine := vm.New(nil)
	machine.SetLimitMode(vm.LimitModeStrict)
	_, err := runAnonymousObservationOnMachine(t, machine, flowRefsIndex(t, api, nil, nil), body, api)
	var failure *vm.RuntimeError
	if !errors.As(err, &failure) {
		t.Fatalf("expected a native exception, got %v", err)
	}
	return failure.Type + ": " + failure.ExceptionMessage()
}

func strictSavedHeapObservation(t *testing.T, api, testClass string, classes map[string]string) string {
	t.Helper()
	report := Run(flowRefsIndex(t, api, classes, nil), Options{SelectedClasses: []string{testClass}, NoDiskCache: true, LimitMode: vm.LimitModeStrict, Parallelism: 1})
	if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
		t.Fatalf("expected one saved test, got %+v", report.Summary())
	}
	c := report.Suites[0].Cases[0]
	if c.Status != testreport.StatusFail || c.Problem == nil {
		t.Fatalf("expected a native exception, got %+v", c)
	}
	return c.Problem.Type + ": " + c.Problem.Message
}
