package automation

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// flowUnreadReference is the resource of a value for which the loader has none of the
// given sources, such as $Label.Name or $User.Email. The value is unknown then, not
// empty, and the step that uses it fails (flow_value.go in dml). Each filter, each written
// value and each input of a subflow goes through here.
func flowUnreadReference(value flowValueXML, constants map[string]flowValueXML, sources ...string) string {
	reference := strings.TrimSpace(value.ElementReference)
	if _, constant := constants[strings.ToLower(reference)]; constant || strings.HasPrefix(strings.ToLower(reference), "$globalconstant.") {
		return ""
	}
	for _, source := range sources {
		if source != "" {
			return ""
		}
	}
	return reference
}

// flowMarkUnread keeps the reference of a value that a flow writes or passes on.
func flowMarkUnread(update storage.WorkflowFieldUpdate, value flowValueXML) storage.WorkflowFieldUpdate {
	update.UnreadReference = flowUnreadReference(value, nil, update.LiteralValue, update.Formula, update.SourceField)
	return update
}

// flowRecordFilter is a filter of Get, Update or Delete Records.
func flowRecordFilter(filter flowFilterXML, variables map[string]flowVariableXML, constants map[string]flowValueXML, lookups []flowRecordLookupXML) storage.WorkflowCriteriaItem {
	item := storage.WorkflowCriteriaItem{
		Field:       trimObjectPrefix(strings.TrimSpace(filter.Field)),
		Operation:   flowOperator(strings.TrimSpace(filter.Operator)),
		Value:       flowLiteralOrVariableOrConstantValue(filter.Value, variables, constants),
		SourceField: flowLookupCriteriaSourceFieldValue(filter.Value, variables, constants, lookups),
	}
	item.UnreadReference = flowUnreadReference(filter.Value, constants, item.Value, item.SourceField)
	item.Related = strings.Contains(strings.TrimSpace(filter.Field), ".")
	return item
}

// flowFiltersTheRecord reports a flow in which an Update Records element on $Record has a
// filter.
func flowFiltersTheRecord(raw flowXML) bool {
	for _, update := range raw.RecordUpdates {
		if strings.TrimSpace(update.Object) == "" && flowUpdatesTriggeringRecord(update.InputReference) && len(update.Filters) != 0 {
			return true
		}
	}
	return false
}
