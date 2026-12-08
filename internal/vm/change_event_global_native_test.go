package vm

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestGlobalDescribeInstalledChangeEventNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/change_event_grid/installed_event/"
	rows, err := os.ReadFile(fixture + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(fixture + "probe.apex")
	if err != nil {
		t.Fatal(err)
	}
	probe := strings.Replace(string(source), "System.debug('OBS|'", "System.assert(false, 'OBSERVED|'", 1)
	// The full non-event inventory varies with the org and caller. In this
	// fixture, compare the event inventory and check the three map views agree.
	for _, row := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		cells := strings.Split(row, "\t")
		if len(cells) != 9 {
			t.Fatalf("invalid native observation %q", row)
		}
		api, route := cells[0], cells[1]
		t.Run(api+"/"+route, func(t *testing.T) {
			org := storage.NewOrgState()
			org.Features = []string{project.PlainDeveloperObjectShape}
			storage.EnsureStandardObject(&org, "Account")
			storage.EnsureStandardObject(&org, "WorkPlanChangeEvent")
			machine := New(nil)
			machine.SetOrg(&org)
			if route == "isTest" {
				machine.EnableTestContext()
			}
			body := fmt.Sprintf(`
Map<String, Schema.SObjectType> inventory = Schema.getGlobalDescribe();
System.assertEquals(inventory.size(), inventory.keySet().size());
System.assertEquals(inventory.size(), inventory.values().size());
System.assertEquals(%s, inventory.keySet().contains('workplanchangeevent'));
`, cells[5]) + probe
			got := strings.Split(changeEventObservation(t, machine, api, body), "|")
			if len(got) != 7 {
				t.Fatalf("invalid local observation %q", got)
			}
			got = append(got[:2], got[3:]...)
			want := append(append([]string{}, cells[2:4]...), cells[5:]...)
			if strings.Join(got, "|") != strings.Join(want, "|") {
				t.Fatalf("event keys, values and lookups: got %v, native %v", got, want)
			}
		})
	}
}
