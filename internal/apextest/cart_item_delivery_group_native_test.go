package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// Replay the named @IsTest methods against the captured class-version rows.
func TestCartItemDeliveryGroupNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/cart_item_delivery_group"
	const class = "CartGroupProbe"
	source := readSavedApexFixture(t, filepath.Join(fixture, class+".cls"))
	config := readSavedApexFixture(t, filepath.Join(fixture, "project-scratch-def.json"))
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, api, map[string]string{class + ".cls": source}, nil, nil,
				nativeBoundaryMetadata{scratchDefinition: config})
			run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 4 {
				t.Fatalf("expected four named methods: %+v", run.Summary())
			}
			expected := map[string]string{}
			for _, row := range rows {
				if row["api"] == api && row["route"] == "istest" {
					expected[row["method"]] = row["outcome"]
				}
			}
			if len(expected) != 4 {
				t.Fatalf("expected four native outcomes: %v", expected)
			}
			for _, c := range run.Suites[0].Cases {
				want, found := expected[c.MethodName]
				if !found {
					t.Fatalf("missing native row for %s", c.MethodName)
				}
				got := string(c.Status)
				if c.Status == testreport.StatusFail && c.Problem != nil {
					got = c.Problem.Type + ": " + c.Problem.Message
				}
				if got != want {
					t.Errorf("%s\nSalesforce: %s\nGlade: %s", c.MethodName, want, got)
				}
				delete(expected, c.MethodName)
			}
		})
	}
}
