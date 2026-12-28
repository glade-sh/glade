package apextest

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE stale selection p8/dml/partner-stale-isPartner/org.tsv:2-20 anonymous 50.0-68.0
func TestQueriedPartnerFlagAfterSeparateActivation(t *testing.T) {
	const source = `
        Account row = new Account(Name='Before');
        insert row;
        Account stale = [SELECT Id,IsPartner FROM Account WHERE Id=:row.Id];
        System.assertEquals(false,stale.IsPartner);
        update new Account(Id=row.Id,IsPartner=true);
        System.assertEquals(true,[SELECT IsPartner FROM Account WHERE Id=:row.Id].IsPartner);
        stale.Name='After';
        update stale;
        Account current = [SELECT Name,IsPartner FROM Account WHERE Id=:row.Id];
        System.assertEquals('After',current.Name);
        System.assertEquals(true,current.IsPartner);
    `
	rows := readNativeTSV(t, filepath.Join("testdata", "conformance", "p8", "dml", "partner-stale-isPartner", "org.tsv"))
	if len(rows) != 19 {
		t.Fatalf("got %d native rows, want 19", len(rows))
	}
	org := orgFromIndexLazy(partnerAccountActivationIndex(t, "67.0"))
	for _, row := range rows {
		t.Run(row["api"]+"/"+row["repetition"], func(t *testing.T) {
			var obs struct {
				StaleInitialIsPartner bool
				FreshAfterActivation  bool
				FinalIsPartner        bool
				NameUpdate            string
			}
			if err := json.Unmarshal([]byte(row["observation"]), &obs); err != nil || obs.StaleInitialIsPartner || !obs.FreshAfterActivation || !obs.FinalIsPartner || obs.NameUpdate != "saved" {
				t.Fatal("unexpected native partner update")
			}
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: row["api"]})
			if err != nil {
				t.Fatal(err)
			}
			for _, tier := range []string{"interpreter", "bound"} {
				t.Run(tier, func(t *testing.T) {
					defer vm.SetBoundTier(tier == "bound")()
					machine := vm.New(nil)
					seed := org.CloneRuntimeFrozenDefinition()
					machine.SetOrg(&seed)
					if _, err := machine.Execute(program); err != nil {
						t.Fatal(err)
					}
				})
			}
		})
	}
}

// Use the activation fixture's schema as a second control for a write
// through a stale query. Do not let a missing feature mask a data change.
func TestPartnerEditAfterSeparateActivation(t *testing.T) {
	base := filepath.Join("testdata", "conformance", "partner_edits")
	body, err := os.ReadFile(filepath.Join(base, "partner.apex"))
	if err != nil {
		t.Fatal(err)
	}
	org := orgFromIndexLazy(partnerAccountActivationIndex(t, "67.0"))
	if !org.HasFeature("Communities") {
		t.Fatal("partner fixture has no Communities feature")
	}
	for _, row := range readNativeTSV(t, filepath.Join(base, "org.tsv")) {
		if row["method"] != "anonymous" {
			continue
		}
		program, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: row["api"]})
		if err != nil {
			t.Fatal(err)
		}
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(row["api"]+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				machine := vm.New(nil)
				seed := org.CloneRuntimeFrozenDefinition()
				machine.SetOrg(&seed)
				_, err := machine.Execute(program)
				var observation *vm.RuntimeError
				if !errors.As(err, &observation) || flowRefsExceptionType(observation.Type) != "System.AssertException" {
					t.Fatalf("partner probe failed: %v", err)
				}
				if got := "System.AssertException: " + observation.ExceptionMessage(); got != row["outcome"] {
					t.Errorf("got %q want %q", got, row["outcome"])
				}
			})
		}
	}
}

// Local control for partner_clears. Keep the update reachable even if
// semantic checks reject the IsPartner constructor argument.
func TestSavedPartnerAssignmentsAfterActivation(t *testing.T) {
	const name = "PartnerFlagAssignments"
	const source = `@IsTest private class PartnerFlagAssignments {
    @IsTest static void updateFlags() {
        List<Account> rows = new List<Account>();
        for (Integer i = 0; i < 5; i++) rows.add(new Account(Name='Row'+i));
        insert rows;
        Account stale = [SELECT Id, IsPartner FROM Account WHERE Name='Row0' LIMIT 1];
        for (Integer i = 0; i < 4; i++) rows[i].IsPartner = true;
        update rows;
        Account fresh = [SELECT Id, IsPartner FROM Account WHERE Name='Row1' LIMIT 1];
        System.assertEquals(true, fresh.IsPartner);
        stale.put('IsPartner',false);
        fresh.IsPartner = false;
        Account detached = new Account(Id=rows[2].Id);
        detached.IsPartner = false;
        rows[3].IsPartner = false;
        rows[4].IsPartner = false;
        update new List<Account>{stale,fresh,detached,rows[3],rows[4]};
        List<Account> saved = [SELECT Name, IsPartner FROM Account WHERE Id IN :rows ORDER BY Name];
        System.assertEquals(5, saved.size());
        for (Integer i=0; i<5; i++) System.assertEquals(i<4, saved[i].IsPartner);
    }
}`
	definition, err := os.ReadFile(filepath.Join(partnerAccountActivationFamily, "project-scratch-def.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				index := partnerWriteIndex(t, api, string(definition), map[string]string{name: source})
				run := Run(index, Options{SelectedClasses: []string{name}, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("missing control result: %+v", run.Summary())
				}
				if problem := run.Suites[0].Cases[0].Problem; problem != nil {
					t.Fatal(problem.Type, problem.Message)
				}
			})
		}
	}
}
