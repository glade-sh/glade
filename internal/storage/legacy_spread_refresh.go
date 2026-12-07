package storage

import (
	"reflect"
	"strconv"
)

// This phase shares the field budget with source-backed spreads. Source
// presence proofs and decoded-catalog release accounting track only source
// cells. Legacy entries hold no records, prefix plan or record-type side effects.
var legacySpreadCatalogGeneration = currentStandardDefinitionGeneration(0)

type freshCatalogFields struct {
	fields map[string]Field // also keeps the original map identity alive
	shaped bool
}

func legacySpreadGroupFor(org *OrgState) spreadTemplateKey {
	seen := org.legacySpreadCompleted
	org.legacySpreadCompleted = nil
	if seen == nil || !seen.Swap(true) || org.Objects == nil || org.Features == nil || org.HasFeatureReadOnly("MultiCurrency") ||
		currentStandardDefinitionGeneration(0) != legacySpreadCatalogGeneration {
		return spreadTemplateKey{}
	}
	return legacySpreadShapeKey(org)
}

func legacySpreadShapeKey(org *OrgState) spreadTemplateKey {
	// Preserve feature order, spelling and boundaries, including commas
	// and empty values supplied by fixtures.
	var signature []byte
	for _, feature := range org.Features {
		signature = strconv.AppendQuote(signature, feature)
	}
	_, hasRecordType := org.Objects["RecordType"]
	return spreadTemplateKey{legacy: true, signature: string(signature), recordType: hasRecordType}
}

func legacySpreadDefinition(key spreadTemplateKey, object string) (ObjectDefinition, bool) {
	key.object = object
	value, ok := spreadTemplates.Load(key)
	if !ok {
		return ObjectDefinition{}, false
	}
	cell := value.(*spreadTemplateCell)
	cell.touch()
	return cell.state.Definition, true
}

func rememberLegacySpreadDefinition(key spreadTemplateKey, definition ObjectDefinition) {
	if len(definition.RecordTypes) != 0 || hasAttachedObjectRules(definition) || len(definition.Indexes) != 0 {
		return
	}
	key.object = definition.APIName
	frozen := cloneLegacyCatalogDefinition(definition)
	// The catalog clone detaches all mutable facets. Shape transformations
	// that distinguish empty and nil slices keep their original path.
	if !reflect.DeepEqual(frozen, definition) {
		return
	}
	cell := &spreadTemplateCell{
		state: ObjectState{Definition: frozen},
		ok:    true,
		group: spreadGroupFor(key.group()),
	}
	cell.done.Store(true)
	if _, loaded := spreadTemplates.LoadOrStore(key, cell); loaded {
		return
	}
	cell.touch()
	spreadTemplateLiveFields.Add(int64(len(frozen.Fields)))
	enforceSpreadTemplateBudget(key.group())
}

func cloneLegacyCatalogDefinition(definition ObjectDefinition) ObjectDefinition {
	clone := cloneStandardCatalogDefinition(definition)
	PrepareRelationshipTargets(&clone)
	return clone
}
