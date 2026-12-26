package vm

import (
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func (vm *VM) managesDirectContactRelations(records []storage.Record) bool {
	return recordsIncludeObject(records, "Contact") && vm.Org.HasFeature("ContactsToMultipleAccounts")
}

// Save each phase in Contact input order. A rejected relationship rejects its
// Contact, and an atomic Contact save rolls back all relationship phases.
func (vm *VM) applyPendingContactRelations(engine *dml.Engine, op string, parents []dml.Result, allOrNone bool, result *Result) (bool, error) {
	pending := engine.PendingContactRelations
	engine.PendingContactRelations = nil
	if len(pending) == 0 || allOrNone && hasDMLFailures(parents) {
		return false, nil
	}
	phases := []struct {
		former    bool
		operation string
	}{
		{true, "update"},
		{true, "delete"},
		{false, "update"},
		{false, "insert"},
	}
	failed := false
	for _, phase := range phases {
		children := typedList("List<AccountContactRelation>")
		var indices []int
		for i, parent := range parents {
			if !parent.Success {
				continue
			}
			changes := pending[storage.IDIdentityKey(parent.ID)]
			change := changes.Primary
			if phase.former {
				change = changes.Former
			}
			if change.Operation == phase.operation {
				children.SetList(append(children.Coll.GetList(), vmValueFromRecord(change.Record)))
				indices = append(indices, i)
			}
		}
		if len(indices) == 0 {
			continue
		}
		rows, err := vm.applyDML(phase.operation, children, allOrNone, "", dml.Options{GeneratedContactRelation: true}, result)
		if err != nil {
			return false, err
		}
		// The nested save used a different engine. Contact after-save
		// automation continues with the parent engine.
		engine.IDs.Sequences = maxOrgIDSequences(engine.IDs.Sequences, vm.Org.IDSequences)
		for i, row := range rows {
			if row.Success || row.Error == "" {
				continue
			}
			parent := &parents[indices[i]]
			// Build errors from the Contact's identity and input position.
			row.ID = ""
			if op == "update" || op == "upsert" && !parent.Created {
				row.ID = parent.ID
			}
			*parent = row
			failed = true
		}
		if failed && allOrNone {
			break
		}
	}
	return failed, nil
}
