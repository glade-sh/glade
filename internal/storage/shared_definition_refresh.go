package storage

import (
	"reflect"
	"slices"
	"strconv"
)

// A source-backed org takes its standard objects from process-wide templates
// and shares their definitions. A project shape then refreshes each of them
// for the project's features. The input is the same template in every org, so
// the result is the same too. It is kept beside the templates, under their
// field budget, and shared like one: whoever changes a definition copies it
// first (see CloneRuntimeFrozenDefinition).
//
// A definition is recognized by its instance, never by its name. One that
// anything replaced or edited is refreshed on its own.
const standardSpreadRefreshed = "refreshed"

// sharedDefinitionRefresh looks up refreshed templates for one feature list.
type sharedDefinitionRefresh struct {
	key       spreadTemplateKey
	signature string
	features  []string
	used      bool
}

// sharedDefinitionRefreshFor returns the lookup for a feature list and its
// canonical signature.
func sharedDefinitionRefreshFor(features []string, signature string) sharedDefinitionRefresh {
	if currentStandardDefinitionGeneration(0) != legacySpreadCatalogGeneration {
		return sharedDefinitionRefresh{}
	}
	// Feature order, spelling and boundaries stay part of the key.
	exact := make([]byte, 0, 64)
	for _, feature := range features {
		exact = strconv.AppendQuote(exact, feature)
	}
	return sharedDefinitionRefresh{
		key:       spreadTemplateKey{phase: standardSpreadRefreshed, signature: string(exact)},
		signature: signature,
		features:  features,
	}
}

// refreshed returns what the refresh makes of a definition and whether that is
// another one. It does not know a definition that is neither a plain template
// nor a result it returned before. A definition one refresh does not settle is
// not known either: the next refresh would write to it, so each org needs a
// copy of its own.
func (r *sharedDefinitionRefresh) refreshed(name string, definition ObjectDefinition) (result ObjectDefinition, changed, known bool) {
	if r.key.phase == "" {
		return ObjectDefinition{}, false, false
	}
	key := r.key
	key.object = name
	value, _ := spreadTemplates.Load(key)
	cell, _ := value.(*spreadTemplateCell)
	if cell != nil {
		if !r.used {
			r.used = true
			cell.touch()
		}
		if sameTemplateDefinition(definition, cell.source) {
			return cell.state.Definition, cell.changed, cell.settled
		}
		if cell.settled && sameTemplateDefinition(definition, cell.state.Definition) {
			return definition, false, true
		}
	}
	plainKey := spreadTemplateKey{phase: standardSpreadPlain, recordType: true, object: name}
	if plain, ok := spreadTemplates.Load(plainKey); !ok || !plain.(*spreadTemplateCell).suppliedFields(definition) {
		return ObjectDefinition{}, false, false
	}
	built := &spreadTemplateCell{source: definition, ok: true, group: spreadGroupFor(key.group())}
	built.state.Definition = definition
	if standardObjectFieldsNeedWrite(definition, r.signature) {
		result = definition.Clone()
		EnsureStandardObjectFieldsForFeatures(&result, r.features)
		clipDefinition(&result)
		built.state.Definition = result
		built.changed = true
	}
	built.settled = !standardObjectFieldsNeedWrite(built.state.Definition, r.signature)
	built.done.Store(true)
	// The first result stays. A rebuilt template replaces the entry made from
	// the one it stands for.
	stored := false
	if cell == nil {
		_, loaded := spreadTemplates.LoadOrStore(key, built)
		stored = !loaded
	} else {
		stored = spreadTemplates.CompareAndSwap(key, cell, built)
	}
	if stored {
		built.touch()
		fields := int64(len(built.state.Definition.Fields))
		if cell != nil {
			fields -= int64(len(cell.state.Definition.Fields))
		}
		spreadTemplateLiveFields.Add(fields)
		enforceSpreadTemplateBudget(key.group())
	}
	return built.state.Definition, built.changed, built.settled
}

// SharedStandardDefinition reports whether the definition an org holds for a
// standard object is one it shares with every org of the same features. Such a
// definition never changes, so a caller may keep what it derives from it.
func SharedStandardDefinition(org *OrgState, objectName string) bool {
	object, ok := org.Objects[objectName]
	if !ok {
		return false
	}
	lookup := sharedDefinitionRefreshFor(org.Features, "")
	if lookup.key.phase == "" {
		return false
	}
	lookup.key.object = objectName
	value, ok := spreadTemplates.Load(lookup.key)
	if !ok {
		return false
	}
	cell := value.(*spreadTemplateCell)
	return cell.done.Load() && cell.settled && sameTemplateDefinition(object.Definition, cell.state.Definition)
}

// suppliedFields reports whether a definition still has this template's own
// field map. The other parts then belong to the source of the refreshed cell.
func (c *spreadTemplateCell) suppliedFields(definition ObjectDefinition) bool {
	return !c.evicted && c.done.Load() && c.ok && definition.Fields != nil && sameMapInstance(definition.Fields, c.state.Definition.Fields)
}

// sameTemplateDefinition reports whether two definitions hold the same scalar
// values and the same map and slice instances. Record types are compared by
// value, because each org takes a list of its own to give them ids.
func sameTemplateDefinition(a, b ObjectDefinition) bool {
	return a.Fields != nil && sameMapInstance(a.Fields, b.Fields) && sameMapInstance(a.Metadata, b.Metadata) &&
		a.APIName == b.APIName && a.Label == b.Label && a.PluralLabel == b.PluralLabel && a.KeyPrefix == b.KeyPrefix &&
		a.SharingModel == b.SharingModel && a.ExternalSharingModel == b.ExternalSharingModel && a.EnableSearch == b.EnableSearch &&
		a.DeploymentOrdinal == b.DeploymentOrdinal && a.CompleteFieldSnapshot == b.CompleteFieldSnapshot &&
		sameSliceInstance(a.Relations, b.Relations) &&
		sameSliceInstance(a.OwnerSharingRules, b.OwnerSharingRules) && sameSliceInstance(a.CriteriaSharingRules, b.CriteriaSharingRules) &&
		sameSliceInstance(a.ValidationRules, b.ValidationRules) && sameSliceInstance(a.AutoResponseRules, b.AutoResponseRules) &&
		sameSliceInstance(a.AssignmentRules, b.AssignmentRules) && sameSliceInstance(a.DuplicateRules, b.DuplicateRules) &&
		sameSliceInstance(a.WorkflowRules, b.WorkflowRules) && sameSliceInstance(a.FlowRules, b.FlowRules) &&
		sameSliceInstance(a.Indexes, b.Indexes) &&
		(sameSliceInstance(a.RecordTypes, b.RecordTypes) || reflect.DeepEqual(a.RecordTypes, b.RecordTypes))
}

// clipDefinition leaves no spare capacity in the lists of a shared definition,
// so an append to one org's list cannot write into another's.
func clipDefinition(definition *ObjectDefinition) {
	definition.Relations = slices.Clip(definition.Relations)
	definition.RecordTypes = slices.Clip(definition.RecordTypes)
	definition.OwnerSharingRules = slices.Clip(definition.OwnerSharingRules)
	definition.CriteriaSharingRules = slices.Clip(definition.CriteriaSharingRules)
	definition.ValidationRules = slices.Clip(definition.ValidationRules)
	definition.AutoResponseRules = slices.Clip(definition.AutoResponseRules)
	definition.AssignmentRules = slices.Clip(definition.AssignmentRules)
	definition.DuplicateRules = slices.Clip(definition.DuplicateRules)
	definition.WorkflowRules = slices.Clip(definition.WorkflowRules)
	definition.FlowRules = slices.Clip(definition.FlowRules)
	definition.Indexes = slices.Clip(definition.Indexes)
}

// EnsureStandardObjectForReading is EnsureStandardObject for an org that its
// owner only reads. An absent object is installed from the shared plain
// template, so its definition must not be changed in place.
func EnsureStandardObjectForReading(org *OrgState, objectName string) {
	if org == nil || objectName == "" {
		return
	}
	org.ensureFeatureProfile()
	canonical, known := ResolveKnownStandardObjectName(objectName)
	_, exists := org.Objects[canonical]
	if known && !exists && org.Objects != nil && org.StandardSpread == "" && len(org.Features) == 0 &&
		standardSpreadIncludes(canonical) && canonical != "RecordType" {
		key := spreadTemplateKey{phase: standardSpreadPlain, recordType: true, object: canonical}
		cell := liveSpreadTemplateCell(key)
		buildSpreadTemplateOnce(cell, key, org.OrgID, nil, true)
		cell.touch()
		if cell.ok {
			storeEnsuredStandardObject(org, canonical, cell.state.CloneRuntimeFrozenDefinition(), false)
			return
		}
	}
	EnsureStandardObject(org, objectName)
}

// StaleSharedDefinition names a shared definition that no longer matches its
// source, or returns "". A process-wide definition changes only when code
// writes to it instead of to a copy, so test packages ask once they are done.
func StaleSharedDefinition() string {
	stale := ""
	spreadTemplates.Range(func(k, v any) bool {
		key, cell := k.(spreadTemplateKey), v.(*spreadTemplateCell)
		if key.legacy || cell.evicted || !cell.done.Load() || !cell.ok || cell.group == nil {
			return true
		}
		want := spreadTemplateCell{}
		if key.phase == standardSpreadRefreshed {
			features := unquoteFeatures(key.signature)
			want.state.Definition = cell.source.Clone()
			if standardObjectFieldsNeedWrite(cell.source, canonicalFeatureSignature(features)) {
				EnsureStandardObjectFieldsForFeatures(&want.state.Definition, features)
			}
		} else if key.phase == standardSpreadPlain && key.signature == "" && !key.multiCurr {
			buildSpreadTemplateCell(&want, key, cell.orgID, nil, key.recordType)
		} else {
			return true
		}
		if !reflect.DeepEqual(want.state.Definition, cell.state.Definition) {
			stale = key.phase + " " + key.object + " " + key.signature
			return false
		}
		return true
	})
	return stale
}

func unquoteFeatures(signature string) []string {
	features := []string{}
	for signature != "" {
		quoted, err := strconv.QuotedPrefix(signature)
		if err != nil {
			return features
		}
		feature, _ := strconv.Unquote(quoted)
		features = append(features, feature)
		signature = signature[len(quoted):]
	}
	return features
}
