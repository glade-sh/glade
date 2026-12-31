package dml

import (
	"maps"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// validateRESTLookupID refuses a value of a custom lookup that a REST insert
// gave and no record holds: an Id of the parent's type is not to be had, an Id
// of another object is of the wrong type, and anything else is no Id.
//
// NATIVE server/testdata/conformance/rest_lookup_bad_ids/org.tsv rest01-rest12
// and prefix.tsv own01-own08, at API 50.0, 62.0, 67.0 and 68.0.
func (e *Engine) validateRESTLookupID(definition storage.ObjectDefinition, name string, field storage.Field, id storage.ID) error {
	if !e.Options.ValidateLookupInsertIDs || !hasSuffixFold(definition.APIName, "__c") || storage.IsCustomSettingDefinition(definition) || len(field.ReferenceTo) != 1 {
		return nil
	}
	target, ok := storage.ResolveObjectName(*e.Org, field.ReferenceTo[0])
	if !ok || !hasSuffixFold(target, "__c") {
		return nil
	}
	parent := e.Org.Objects[target].Definition
	if parent.KeyPrefix == "" || storage.IsCustomSettingDefinition(parent) {
		return nil
	}
	text := string(id)
	// The sixth character of a Salesforce Id is reserved and zero.
	issued := storage.ValidateID(id) == nil && text[5] == '0' && (len(text) == 15 || storage.ID18(text[:15]) == text)
	if issued && strings.HasPrefix(text, parent.KeyPrefix) {
		if !field.MasterDetail {
			return inaccessibleLookupIDError(id)
		}
		if !e.Options.ValidateRequestReferences {
			return nil // No row shows a missing master on the other routes.
		}
		return bareCrossReferenceError()
	}
	label := field.Label
	if label == "" {
		label = name
	}
	if issued {
		if !e.Org.HasDMLKeyPrefix(text[:3]) {
			return nil
		}
		return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{name}, "%s: id value of incorrect type: %s", label, storage.ID18(text))
	}
	// The message spells the value as HTML. It completes 15 characters to 18
	// only where they are not those of an Id.
	spelled := strings.ReplaceAll(text, "&", "&amp;")
	if len(spelled) == 15 && storage.ValidateID(storage.ID(spelled)) != nil {
		spelled = storage.ID18(spelled)
	}
	return dmlErrorf("MALFORMED_ID", []string{name}, "%s: id value of incorrect type: %s", label, spelled)
}

// validateRequestUpdateParents refuses a lookup or a master that an update or
// the update of an upsert changes to an Id which no record holds. It answers as
// the insert of the same value does.
//
// NATIVE server/testdata/conformance/collection_parent_and_flow_text/org.tsv
// update.*, upsertOld.*, single.tsv and bulk2.tsv, at API 50.0, 62.0, 67.0 and 68.0.
func (e *Engine) validateRequestUpdateParents(definition storage.ObjectDefinition, record, existing storage.Record) error {
	for _, name := range slices.Sorted(maps.Keys(record.Fields)) {
		field, ok := definition.Fields[name]
		if !ok || field.Type != storage.FieldReference || len(field.ReferenceTo) != 1 {
			continue
		}
		id := idFromStorageValue(record.Fields[name])
		if len(id) != 15 && len(id) != 18 || storage.ValidateID(id) != nil || id[5] != '0' {
			continue
		}
		if stored, ok := existing.GetField(name); ok && storage.IDsEqual(idFromStorageValue(stored), id) {
			continue // A record that already has such a parent can still be saved.
		}
		target, ok := storage.ResolveObjectName(*e.Org, field.ReferenceTo[0])
		if !ok || !strings.HasPrefix(string(id), e.Org.Objects[target].Definition.KeyPrefix) {
			continue
		}
		if _, _, held := storage.LookupRecordByID(e.Org.Objects[target].Records, id); held {
			continue
		}
		if err := e.validateRESTLookupID(definition, name, field, id); err != nil {
			return err
		}
		if err := e.validateUnmatchedLookupInsertTarget(definition, name, field, id); err != nil {
			return err
		}
	}
	return nil
}
