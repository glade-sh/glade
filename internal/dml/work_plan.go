package dml

import "github.com/glade-sh/glade/internal/storage"

// A WorkPlan inserted under a WorkOrder uses that same order in both lookups.
// Imported fixtures can hold several keys that share the parent's 15-character
// prefix; inherit only from the exact key or a single unambiguous candidate.
func (e *Engine) applyWorkPlanWorkOrder(definition storage.ObjectDefinition, record *storage.Record) {
	const field = "WorkOrderId"
	if _, exists := definition.Fields[field]; !exists || commerceReference(*record, field) != "" {
		return
	}
	orders := e.Org.Objects["WorkOrder"].Records
	parentID := idFromStorageValue(record.Fields["ParentRecordId"])
	order, found := orders[parentID]
	orderID := parentID
	if !found {
		for id, candidate := range orders {
			if !storage.IDsEqual(id, parentID) {
				continue
			}
			if found {
				return
			}
			orderID, order, found = id, candidate, true
		}
	}
	if !found || order.System.IsDeleted {
		return
	}
	record.Fields[field] = storage.IDValue(orderID)
	deleteExplicitNull(record.ExplicitNulls, field)
}
