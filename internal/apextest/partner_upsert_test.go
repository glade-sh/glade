package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE partner_upserts/org.tsv:2-9 istest and anonymous 50.0,62.0,67.0,68.0
func TestPartnerUpsertsNative(t *testing.T) {
	checkCapturedAnswers(t, "partner_upserts", 8)
}

// NATIVE partner_upsert_triggers/org.tsv:2-5 istest 50.0,62.0,67.0,68.0
func TestPartnerUpsertTriggersNative(t *testing.T) {
	checkCapturedAnswers(t, "partner_upsert_triggers", 4)
}

// NATIVE partner_trigger_input/org.tsv:2-5 istest 50.0,62.0,67.0,68.0
func TestPartnerTriggerInputNative(t *testing.T) {
	checkCapturedAnswers(t, "partner_trigger_input", 4)
}

// Replay the same anonymous source in the Communities activation project.
// A constructor diagnostic must not hide a change to the stored flag.
// NATIVE partner_upserts/org.tsv:6-9 anonymous 50.0,62.0,67.0,68.0
func TestPartnerUpsertAfterSeparateActivation(t *testing.T) {
	const dir = "testdata/conformance/partner_upserts"
	body, err := os.ReadFile(filepath.Join(dir, "anonymous", "flags.apex"))
	if err != nil {
		t.Fatal(err)
	}
	rows := readRouteRows(t, dir)
	inBothTiers(t, func(t *testing.T) {
		for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
			t.Run(api, func(t *testing.T) {
				row := routeRowFor(t, rows, "flags", api)
				program, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndexLazy(partnerAccountActivationIndex(t, api))
				if !org.HasFeature("Communities") {
					t.Fatal("missing Communities feature")
				}
				machine := vm.New(nil)
				machine.SetOrg(&org)
				_, err = machine.Execute(program)
				if err == nil {
					t.Fatal("missing assertion")
				}
				if got, want := api68RuntimeErrorText(err), row.fields["outcome"]; got != want {
					t.Errorf("org.tsv:%d got %q, want %q", row.line, got, want)
				}
			})
		}
	})
}

// Each API in the case table must have a row, even for known differences.
func checkCapturedAnswers(t *testing.T, family string, count int) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	rows := readRouteRows(t, dir)
	checked := 0
	for _, c := range readNativeTSV(t, filepath.Join(dir, "cases.tsv")) {
		for _, api := range strings.Fields(c["api"]) {
			row := routeRowFor(t, rows, c["id"], api)
			if row.fields["route"] != c["route"] || row.fields["outcome"] == "" {
				t.Fatal("incomplete observation", row.line)
			}
			checked++
		}
	}
	if checked != count || len(rows) != count {
		t.Fatalf("got %d cases and %d rows, want %d each", checked, len(rows), count)
	}
	inBothTiers(t, func(t *testing.T) {
		compareTierWithExactGaps(t, []string{family})
	})
}
