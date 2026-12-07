package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// A linked definition supplies the persisted type, even when the caller
// explicitly supplied a different valid type. The input is validated first.
func (e *Engine) applyAssessmentTaskDefinitionType(definition storage.ObjectDefinition, record *storage.Record) error {
	id := idFromStorageValue(record.Fields["AssessmentTaskDefinitionId"])
	parent, found := e.liveRecord("AssessmentTaskDefinition", id)
	if !found {
		return nil
	}
	taskType, found := parent.GetField("TaskType")
	if !found || taskType.Kind != storage.ValueString || taskType.String == "" {
		return nil
	}

	input := record.Fields["TaskType"]
	field := definition.Fields["TaskType"]
	if input.Kind == storage.ValueString && !field.PicklistValuesConfigured && e.Org.HasFeature("EinsteinVisits") {
		if value := strings.TrimSpace(input.String); value != "" && !retailAssessmentTaskType(value) {
			return labeledRestrictedPicklistValueError("TaskType", field, input.String)
		}
	}

	deleteExplicitNull(record.ExplicitNulls, "TaskType")
	record.Fields["TaskType"] = taskType
	return nil
}

// Each active value was inserted on the named Apex route in the retail
// fixture. Other org shapes can expose a different set of values.
func retailAssessmentTaskType(value string) bool {
	for _, active := range []string{
		"InventoryCheck", "PlanogramCheck", "PromotionCheck", "ConductInStoreSurveys",
		"PlaceOrder", "RecordAction", "Other", "Task", "SignatureTask", "DeliveryTask", "ComponentTask",
	} {
		if strings.EqualFold(value, active) {
			return true
		}
	}
	return false
}
