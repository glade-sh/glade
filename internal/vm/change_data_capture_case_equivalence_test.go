package vm

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestChangeDataCaptureCaseEquivalentParentNativeConformance(t *testing.T) {
	const fixture = "testdata/change_event_case_equivalence"
	read := func(name string) string {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	readRows := func(name string) [][]string {
		t.Helper()
		reader := csv.NewReader(strings.NewReader(read(name)))
		reader.Comma = '\t'
		rows, err := reader.ReadAll()
		if err != nil || len(rows) < 2 {
			t.Fatalf("invalid %s: %v", name, err)
		}
		return rows[1:]
	}
	cases := map[string][2]string{}
	for _, row := range readRows("cases.tsv") {
		cases[row[0]] = [2]string{row[1], row[2]}
	}
	for _, row := range readRows("org.tsv") {
		api, route, id, outcome := row[0], row[1], row[2], row[3]
		t.Run(api+"/"+route+"/"+id, func(t *testing.T) {
			name, source := cases[id][0], cases[id][1]
			if source == "" {
				t.Fatalf("missing source for %s", id)
			}
			org := storage.NewOrgState()
			org.APIVersion = api
			storage.EnsureStandardObject(&org, "Account")
			org.Objects["Probe__C"] = storage.ObjectState{
				Definition: storage.ObjectDefinition{APIName: "Probe__C", KeyPrefix: "a01", Fields: map[string]storage.Field{
					"Name":      {APIName: "Name", Type: storage.FieldString},
					"Marker__c": {APIName: "Marker__c", Type: storage.FieldString},
				}},
			}
			machine := New(nil)
			machine.SetOrg(&org)
			body, err := CompileAnonymousWithOptions(read("subscriber.apex"), CompileOptions{APIVersion: "62.0"})
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.RegisterTrigger(Trigger{Name: "ProbeCDC", Object: "Probe__ChangeEvent", Timing: "after", Operation: "insert", APIVersion: "62.0", Program: body}); err != nil {
				t.Fatal(err)
			}
			canonical, found := storage.ResolveObjectName(org, name)
			if outcome == "unresolved" {
				if found {
					t.Fatalf("unexpected storage registration %s", canonical)
				}
				return
			}
			if outcome != "pass" {
				t.Fatalf("unexpected native outcome %s", outcome)
			}
			if !found || canonical != name {
				t.Errorf("canonical event %s did not resolve: %q", name, canonical)
			}
			if route == "istest" {
				machine.EnableTestContext()
			}
			executeChangeDataCaptureSource(t, machine, strings.TrimSuffix(api, ".0"), source)
		})
	}
}
