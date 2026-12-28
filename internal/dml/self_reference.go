package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// validateSelfReference refuses an update that makes an account its own parent
// or ancestor, or a custom lookup name its own record. A ring of two records
// through a custom lookup is allowed.
//
// NATIVE save_of_a_record_ring/org.tsv RingT.updateIds, updateItselfById,
// updateThreeIds, RingItemT.itemItselfById and itemsById.
// NATIVE cascade_delete_lookups/org.tsv CasRows.sameObject.
func (e *Engine) validateSelfReference(definition storage.ObjectDefinition, record, existing storage.Record) error {
	if e.EarlierRefusalsOnly {
		return nil
	}
	if definition.APIName == "Account" {
		const field = "ParentId"
		parent := fieldServiceReference(record, field)
		if parent == "" || storage.IDsEqual(parent, fieldServiceReference(existing, field)) {
			return nil
		}
		seen := map[storage.ID]bool{}
		for parent != "" && !seen[parent] {
			if storage.IDsEqual(parent, existing.ID) {
				return circularReference(field, "A parent account can't be the child of an account it's already a parent of.")
			}
			seen[parent] = true
			line, found := e.liveReference(record, field, "Account")
			if !found {
				return nil
			}
			record, parent = line, fieldServiceReference(line, field)
		}
		return nil
	}
	if !strings.HasSuffix(definition.APIName, "__c") {
		return nil
	}
	for name, value := range record.Fields {
		id := idFromStorageValue(value)
		if id == "" || !storage.IDsEqual(id, existing.ID) || storage.IDsEqual(id, fieldServiceReference(existing, name)) {
			continue
		}
		field, ok := definition.Fields[name]
		if ok && !field.MasterDetail && strings.HasSuffix(name, "__c") && len(field.ReferenceTo) == 1 && strings.EqualFold(field.ReferenceTo[0], definition.APIName) {
			return circularReference(name, "Hierarchy Constraint Violation")
		}
	}
	return nil
}

// The before trigger has run when the save refuses the row, as it has for a
// validation rule. A partial save takes its writes back.
func circularReference(field, message string) error {
	return dmlError{code: "CIRCULAR_DEPENDENCY", fields: []string{field}, message: message, retryPartialTriggers: true}
}
