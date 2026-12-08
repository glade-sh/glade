package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestOrderAccountClearNativeConformance(t *testing.T) {
	runTier2DMLNativeConformance(t, "nulls_order_clear_update_boundary", "order-account-clear-required",
		"classes", 4, "clear", "inserts", "updateable")
}

func TestSparseOrderUpdateWithStoredNullAccount(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			storage.EnsureStandardObject(&org, "Order")
			orders := org.Objects["Order"]
			id := storage.ID("801000000000001")
			stored := storage.Record{
				Object: "Order",
				ID:     id,
				Fields: map[string]storage.Value{
					"EffectiveDate": storage.DateValue("2026-01-01"),
					"Status":        storage.StringValue("Draft"),
				},
				ExplicitNulls: map[string]bool{"AccountId": true},
			}
			orders.PutRecord(id, stored)
			stored = stored.Clone()
			stored.ID = storage.ID("801000000000002")
			stored.ExplicitNulls = nil
			stored.Fields["AccountId"] = storage.NullValue()
			orders.PutRecord(stored.ID, stored)
			org.Objects["Order"] = orders

			program, err := vm.CompileAnonymousWithOptions(`
				Set<Id> ids = new Set<Id>{'801000000000001', '801000000000002'};
				for (Id orderId : ids) {
					update new Order(Id = orderId, Description = 'changed');
				}
				List<Order> saved = [SELECT AccountId, Description FROM Order WHERE Id IN :ids];
				System.assertEquals(2, saved.size());
				for (Order row : saved) {
					System.assertEquals('changed', row.Description);
					System.assertEquals(null, row.AccountId);
				}
			`, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			runner := newConformanceRunner(t, typesys.Index{}, conformanceRunnerOptions{Org: &org})
			if _, err := runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) }); err != nil {
				t.Fatal(err)
			}
		})
	}
}
