package dml

import "github.com/glade-sh/glade/internal/storage"

func (e *Engine) validateFieldServiceMaintenanceDate(record storage.Record) error {
	var label string
	switch record.Object {
	case "WorkOrder":
		label = "work order"
	case "WorkOrderLineItem":
		label = "work order line item"
	default:
		return nil
	}

	if fieldServiceReference(record, "MaintenancePlanId") == "" {
		return nil
	}
	definition := e.Org.Objects[record.Object].Definition
	if _, available := definition.Fields["SuggestedMaintenanceDate"]; !available {
		return nil
	}
	date, present := record.GetField("SuggestedMaintenanceDate")
	if !present || date.Kind == storage.ValueNull {
		return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"SuggestedMaintenanceDate"},
			"You must set both maintenance plan and the suggested maintenance date before saving a %s.", label)
	}
	return nil
}
