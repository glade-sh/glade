package apextest

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// Compare each complete observation, including system-mode writes, standard-object
// controls and which asynchronous jobs actually ran.
func TestEventDMLVersionsNativeConformance(t *testing.T) {
	const fixtures = "testdata/conformance"
	table := readNativeTSV(t, filepath.Join(fixtures, "g3fix_ledger/event_native_010/org.tsv"))
	for _, family := range []struct {
		name, class string
		methods     int
	}{
		{"batch_event_async", "BeProbeTest", 15},
		{"event_subscriber_object_access", "EvtSubProbeTest", 1},
		{"automated_process_user_mode", "APProbeTest", 1},
		{"cdc_async_chain", "CdcProbeTest", 1},
	} {
		for version := 50; version <= 68; version++ {
			api := fmt.Sprintf("%d.0", version)
			t.Run(family.name+"/"+api, func(t *testing.T) {
				want := map[string]string{}
				for _, row := range table {
					if row["family"] == family.name && row["api"] == api {
						method := row["method"]
						if _, exists := want[method]; exists {
							t.Fatalf("duplicate native observation for %s", method)
						}
						want[method] = row["observation"]
					}
				}
				if len(want) != family.methods {
					t.Fatalf("got %d native methods, want %d", len(want), family.methods)
				}
				root := t.TempDir()
				copyEventPrincipalProject(t, filepath.Join(fixtures, family.name, "project"), root, api)
				index := loadTestIndex(t, root)
				opts := Options{SelectedClasses: []string{family.class}, NoDiskCache: true, Parallelism: 1}
				var selected []TestCase
				for _, candidate := range Discover(index, opts) {
					if _, ok := want[candidate.MethodName]; ok {
						selected = append(selected, candidate)
					}
				}
				run := RunCasesContext(context.Background(), index, opts, selected)
				if len(selected) != len(want) || len(run.Suites) != 1 || len(run.Suites[0].Cases) != len(want) {
					t.Fatalf("expected %d observations, got %+v", len(want), run.Summary())
				}
				for _, result := range run.Suites[0].Cases {
					t.Run(result.MethodName, func(t *testing.T) {
						if result.Status != testreport.StatusFail || result.Problem == nil || result.Problem.Type != "System.AssertException" {
							t.Fatalf("expected assertion transport, got %+v", result.Problem)
						}
						expected := "Assertion Failed: OBS|" + want[result.MethodName]
						if result.Problem.Message != expected {
							t.Fatalf("Glade %q; native %q", result.Problem.Message, expected)
						}
					})
				}
			})
		}
	}
}
