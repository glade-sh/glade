package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestOrderUpdateHydrationDistinguishesStoredNullFromAccountClear(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Order")
	machine := New(nil)
	machine.SetOrg(&org)

	for _, tc := range []struct {
		name     string
		previous storage.Record
	}{
		{"stored null marker", storage.Record{ExplicitNulls: map[string]bool{"AccountId": true}}},
		{"stored null value", storage.Record{Fields: map[string]storage.Value{"AccountId": storage.NullValue()}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			previous := tc.previous
			previous.Object = "Order"
			previous.ID = "801000000000001"
			update := storage.Record{
				Object: "Order",
				ID:     previous.ID,
				Fields: map[string]storage.Value{"Description": storage.StringValue("changed")},
			}
			hydrate := func() storage.Record {
				t.Helper()
				rows := machine.hydrateUpdateTriggerRecords([]storage.Record{update}, []storage.Record{previous})
				if len(rows) != 1 {
					t.Fatalf("got %d hydrated records, want 1", len(rows))
				}
				return rows[0]
			}

			sparse := hydrate()
			if _, present := sparse.GetField("AccountId"); present || sparse.HasExplicitNull("AccountId") {
				t.Error("sparse update inherited a write to AccountId")
			}

			update.ExplicitNulls = map[string]bool{"AccountId": true}
			cleared := hydrate()
			if _, present := cleared.GetField("AccountId"); present || !cleared.HasExplicitNull("AccountId") {
				t.Error("explicit AccountId clear did not survive hydration")
			}
		})
	}
}
