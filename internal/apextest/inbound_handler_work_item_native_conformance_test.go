package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestInboundHandlerWorkItemNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/inbound_handler_work_item"
	rows, err := readTSV(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 13 {
		t.Fatalf("expected a header and 12 native rows, got %d lines", len(rows))
	}
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			want := make(map[string]string)
			for _, row := range rows[1:] {
				if row[0] == api {
					want[row[1]] = "Assertion Failed: INBOUND_ROW|" + strings.Join(row[2:], "|") + "|END"
				}
			}
			if len(want) != 4 {
				t.Fatalf("found %d native methods, want 4", len(want))
			}
			index := loadTestIndex(t, copyAssignmentSaveProject(t, fixture, api))
			run := Run(index, Options{SelectedClasses: []string{"ProbeInboundRows"}, Parallelism: 1, NoDiskCache: true})
			if run.Summary().Total != 4 {
				t.Fatalf("expected four probe methods, got %+v", run.Summary())
			}
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					expected, ok := want[c.MethodName]
					if !ok || c.Problem == nil || c.Problem.Type != "System.AssertException" || c.Problem.Message != expected {
						t.Errorf("%s: got %+v, want %s", c.MethodName, c.Problem, expected)
					}
					delete(want, c.MethodName)
				}
			}
			if len(want) != 0 {
				t.Errorf("missing probe methods: %v", want)
			}
		})
	}
}
