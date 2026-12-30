package soql

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// LIKE on a picklist compares the label of the stored value, also of an inactive
// entry. A value without an entry stands for itself. = and IN use the value.
//
// NATIVE picklist-like picklist_like/org.tsv istest 50.0,62.0,67.0,68.0

// likeOperand is what LIKE compares for the value that a record holds. The
// labels of a condition are looked up once for a scan.
func likeOperand(org storage.OrgState, definition storage.ObjectDefinition, condition *Condition, value storage.Value, scratch *predicateScratch) storage.Value {
	if value.Kind != storage.ValueString || strings.IndexByte(condition.Field, '(') >= 0 {
		return value
	}
	var labels map[string]string
	known := false
	if scratch != nil {
		labels, known = scratch.likeLabels[condition]
	}
	if !known {
		labels = picklistLabels(org, definition, condition.Field)
		if scratch != nil {
			if scratch.likeLabels == nil {
				scratch.likeLabels = make(map[*Condition]map[string]string)
			}
			scratch.likeLabels[condition] = labels
		}
	}
	if label, ok := labels[value.String]; ok {
		return storage.StringValue(label)
	}
	return value
}

// picklistLabels holds the entries of a picklist whose label is not the value.
func picklistLabels(org storage.OrgState, definition storage.ObjectDefinition, field string) map[string]string {
	if unqualified, ok := stripQualifiedCurrentObjectField(org, definition, field); ok {
		field = unqualified
	}
	fields, ok := fieldDefinitionsForReference(org, definition, field)
	if !ok || len(fields) != 1 || fields[0].Type != storage.FieldPicklist {
		return nil
	}
	var labels map[string]string
	for _, entry := range fields[0].PicklistValues {
		if entry.Label != "" && entry.Label != entry.Value {
			if labels == nil {
				labels = make(map[string]string)
			}
			labels[entry.Value] = entry.Label
		}
	}
	return labels
}
