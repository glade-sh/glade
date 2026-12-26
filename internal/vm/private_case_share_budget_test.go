package vm

import (
	"fmt"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func TestBulkPrivateCaseShareBudget(t *testing.T) {
	const rows = 10000
	const owner, actor, other = "005000000000001", "005000000000002", "005000000000003"
	machine := newPrivateCaseShareProbeVM("67.0", false)
	machine.SetCurrentUser(machine.Org.Objects["User"].Records[actor])
	cases, shares := machine.Org.Objects["Case"], machine.Org.Objects["CaseShare"]
	updates := make([]Value, rows)
	for i := range updates {
		caseID := storage.ID(fmt.Sprintf("500%012dAAA", i+1))
		cases.PutRecord(caseID, storage.Record{
			ID: caseID, Object: "Case", System: storage.SystemFields{OwnerID: owner},
		})
		recipient := other
		if i == rows-1 {
			recipient = actor
		}
		shareID := storage.ID(fmt.Sprintf("01n%012d", i+1))
		shares.PutRecord(shareID, storage.Record{ID: shareID, Object: "CaseShare", Fields: map[string]storage.Value{
			"CaseId": storage.IDValue(caseID[:15]), "UserOrGroupId": storage.IDValue(storage.ID(recipient)),
			"CaseAccessLevel": storage.StringValue("Read"), "RowCause": storage.StringValue("Manual"),
		}})
		updates[i] = Object("Case")
		updates[i].Fields["Id"] = String(string(caseID))
		updates[i].Fields["Subject"] = String("Update")
	}
	machine.Org.Objects["Case"], machine.Org.Objects["CaseShare"] = cases, shares

	t.Run("query", func(t *testing.T) {
		start := time.Now()
		result, err := machine.executeSOQLQuery("SELECT Id FROM Case WITH USER_MODE", &Result{})
		if err != nil || len(result.Coll.GetList()) != 1 {
			t.Fatalf("visible Cases = %d, error = %v, want only the shared Case", len(result.Coll.GetList()), err)
		}
		if elapsed := time.Since(start); elapsed > time.Second {
			t.Fatalf("filtered %d Cases over %d shares in %s, budget 1s", rows, rows, elapsed)
		}
	})

	t.Run("update", func(t *testing.T) {
		start := time.Now()
		results, err := machine.applyDMLWithAccessPolicy("update", List(updates...), true, "", dml.Options{}, &Result{}, true, true, "USER_MODE", 0)
		if err != nil || len(results) != rows {
			t.Fatalf("update results = %d, error = %v, want %d row denials", len(results), err, rows)
		}
		for _, result := range results {
			if result.StatusCode != "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY" {
				t.Fatalf("unexpected update result: %+v", result)
			}
		}
		if elapsed := time.Since(start); elapsed > time.Second {
			t.Fatalf("authorized %d updates over %d shares in %s, budget 1s", rows, rows, elapsed)
		}
	})
}
