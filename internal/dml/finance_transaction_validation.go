package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// R5G2-12 validates the reference type before the other required inputs.
func (e *Engine) validateFinanceTransactionInsert(definition storage.ObjectDefinition, record storage.Record) error {
	const fieldName = "ReferenceEntityType"
	referenceType, _ := record.GetField(fieldName)
	if referenceType.String == "" {
		return dmlErrorf("REQUIRED_FIELD_MISSING", nil, "These required fields must be completed: Reference Entity Type")
	}

	field, _ := fieldByName(definition, fieldName)
	if !restrictedPicklistValueAllowed(definition.APIName, fieldName, field, referenceType.String) {
		value := referenceType.String
		if strings.EqualFold(value, "Order") {
			value = "Order"
		}
		if e.FlowFaultInTest == nil || !e.FlowFaultInTest() {
			value += ": Reference Entity Type"
		}
		return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{fieldName}, "Inactive picklist value: %s", value)
	}

	var missing []string
	for _, name := range []string{"TotalAmountWithTax", "TransactionDate", "EffectiveDate"} {
		if value, present := record.GetField(name); !present || value.Kind == storage.ValueNull {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return dmlErrorf("REQUIRED_FIELD_MISSING", missing, "%s", requiredFieldsMessage(definition, missing))
	}
	return nil
}
