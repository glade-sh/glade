package apextest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestBatchCDCDeliveryVersionNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "batch_event_async", "cdc-batch-delivery")
	observations := map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		key := row["class"] + "." + row["method"]
		if _, ok := observations[key]; ok {
			t.Fatalf("duplicate native observation %s", key)
		}
		observations[key] = row["message"]
	}
	if len(observations) != 19*3 {
		t.Fatalf("want three observations at each API 50–68, got %d", len(observations))
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			copyEventPrincipalProject(t, filepath.Join(dir, "project"), root, api)
			// Native deployed each version under its own class and CDC entity
			// names. Each isolated local project uses the API 62 source names.
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"G3CdcV62Test"}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 3 {
				t.Fatalf("missing CDC observations: %+v", run.Summary())
			}
			for _, c := range run.Suites[0].Cases {
				if c.Problem == nil {
					t.Fatalf("%s did not emit its assertion", c.MethodName)
				}
				key := fmt.Sprintf("G3CdcV%dTest.%s", version, c.MethodName)
				got := c.Problem.Type + ": " + c.Problem.Message
				if want := observations[key]; got != want {
					t.Errorf("%s: Glade %q, Salesforce %q", key, got, want)
				}
			}
		})
	}
}
