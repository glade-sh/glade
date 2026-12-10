package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestG2PLegacyCalloutNativeControl(t *testing.T) {
	const family = "testdata/conformance/g2p_callout_control"
	const table = family + "/org.tsv"
	rows := readNativeTSV(t, table)
	if len(rows) != 7 {
		t.Fatalf("expected seven native saved results, got %d", len(rows))
	}
	// Both Salesforce test submission routes ran the same saved test. Compare
	// its persisted outcome using Glade's saved test runner in each trigger state.
	type shape struct{ active, cdc bool }
	shapes := map[string]shape{
		"unchanged_callout_regression": {active: true},
		"active_before":                {active: true},
		"inactive":                     {},
		"active_restored":              {active: true},
		"before inactive, CDC active":  {cdc: true},
		"before active, CDC removed":   {active: true},
		"saved-test async submission":  {active: true},
	}
	observations := make(map[shape]string)
	for i, row := range rows {
		cell, ok := shapes[row["case"]]
		if !ok || row["api"] != "50.0" {
			t.Fatalf("unrecognized native row %d", i+2)
		}
		delete(shapes, row["case"])
		got, ok := observations[cell]
		if !ok {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"50.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			metadata := filepath.Join(root, "force-app", "main", "default")
			class := func(name string) {
				file := filepath.Join(metadata, "classes", name+".cls")
				writeFile(t, file, readSavedApexFixture(t, filepath.Join(family, "sources", name+".cls")))
				writeFile(t, file+"-meta.xml", `<ApexClass><apiVersion>50.0</apiVersion><status>Active</status></ApexClass>`)
			}
			class("V060Prior")
			class("V060PriorTest")
			status := "Inactive"
			if cell.active {
				status = "Active"
			}
			accountTrigger := filepath.Join(metadata, "triggers", "V060Account.trigger")
			writeFile(t, accountTrigger, readSavedApexFixture(t, "testdata/conformance/g2p_saved_apex/project/force-app/main/default/triggers/V060Account.trigger"))
			writeFile(t, accountTrigger+"-meta.xml", "<ApexTrigger><apiVersion>68.0</apiVersion><status>"+status+"</status></ApexTrigger>")
			if cell.cdc {
				class("V060ChangeCounter")
				file := filepath.Join(metadata, "triggers", "V060AccountChange.trigger")
				writeFile(t, file, readSavedApexFixture(t, filepath.Join(family, "sources", "V060AccountChange.trigger")))
				writeFile(t, file+"-meta.xml", `<ApexTrigger><apiVersion>50.0</apiVersion><status>Active</status></ApexTrigger>`)
			}
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"V060PriorTest"}, SelectedMethod: "observe", Parallelism: 1, NoDiskCache: true})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("missing saved test outcome: %+v", run.Summary())
			}
			result := run.Suites[0].Cases[0]
			switch {
			case result.Status == testreport.StatusPass && result.Problem == nil:
				got = "Pass"
			case result.Problem != nil:
				got = result.Problem.NativeResultMessage()
				if result.Problem.Type != "" {
					got = result.Problem.Type + ": " + got
				}
			default:
				t.Fatalf("unexpected local status %v", result.Status)
			}
			observations[cell] = got
		}
		t.Run(row["case"], func(t *testing.T) {
			cite := fmt.Sprintf("NATIVE same-helper rollback internal/apextest/%s:%d %s %s", table, i+2, row["route"], row["api"])
			if got != row["outcome"] {
				t.Errorf("%s: Salesforce %q, Glade %q", cite, row["outcome"], got)
			}
		})
	}
}
