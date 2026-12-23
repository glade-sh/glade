package storage

import (
	"strings"
	"sync"
	"sync/atomic"
)

// standardOverlayCheckPlan memoizes the catalog side of the standard overlay
// write check for one object API name. Every input it holds comes from the
// embedded standard catalogs and compatibility fields. The plan stays valid
// while those caches stay installed. The definition side is read on every
// call: field maps are written in place across the runtime, so a verdict memo
// could not see those writes.
type standardOverlayCheckPlan struct {
	objectName           string
	catalogOK            bool
	isAccount            bool
	isGroup              bool
	generatedNumberField string
	compatibilityFields  []string
	// hasStubFields marks objects with a generated stub overlay. Their
	// catalog time fields, which a stale stub overlay may still model as
	// references to Time, decode lazily on the first definition that holds
	// a Time reference, as the unmemoized check did.
	hasStubFields       bool
	stubTimeOnce        sync.Once
	stubTimeFields      []string
	stubReferenceFields []Field
	stubCurrencyFields  []Field
	// These captured messaging facets were absent from older persisted stubs.
	stubRequiredDescribeFields []Field
	// stubRestrictedPicklists are stub String fields P0 describes as
	// restricted picklists.
	stubRestrictedPicklists []string
	// shallowFields are catalog fields with a concrete type. A definition
	// field that lacks a type, or lacks display metadata the catalog has,
	// needs a refresh.
	shallowFields []standardOverlayShallowField
	// picklistFields retain the catalog list and restriction facets.
	picklistFields        []standardOverlayPicklistField
	featurePicklistFields map[string][]standardOverlayPicklistField
	readOnlyFields        []string
	readOnlyFieldsOK      bool
}

type standardOverlayShallowField struct {
	name       string
	hasDisplay bool
}

type standardOverlayCheckPlanSet struct {
	catalog *standardDescribeCatalogV2Cache
	raw     *standardDescribeCatalogV2RawCache
	plans   sync.Map
	builds  atomic.Uint64
	labels  sync.Map
}

type standardCatalogLabelPair struct {
	label       string
	pluralLabel string
	ok          bool
}

// standardObjectCatalogLabels returns the catalog label and plural label for
// an object. Only these two strings are kept, so the check can run again after
// the decoded catalog entries are released without decoding every object.
func standardObjectCatalogLabels(objectName string) (label, pluralLabel string, ok bool) {
	set := currentStandardOverlayCheckPlans()
	if loaded, hit := set.labels.Load(objectName); hit {
		pair := loaded.(standardCatalogLabelPair)
		return pair.label, pair.pluralLabel, pair.ok
	}
	entry, found := standardObjectCatalogEntryForName(objectName)
	pair := standardCatalogLabelPair{label: entry.Definition.Label, pluralLabel: entry.Definition.PluralLabel, ok: found}
	set.labels.Store(objectName, pair)
	return pair.label, pair.pluralLabel, pair.ok
}

var standardOverlayCheckPlans atomic.Pointer[standardOverlayCheckPlanSet]

// currentStandardOverlayCheckPlans returns the plan set for the installed
// catalog caches. Installing a different describe cache starts a new set.
func currentStandardOverlayCheckPlans() *standardOverlayCheckPlanSet {
	catalog, raw := standardDescribeCatalogV2ProductionCache, standardDescribeCatalogV2RawProductionCache
	for {
		current := standardOverlayCheckPlans.Load()
		if current != nil && current.catalog == catalog && current.raw == raw {
			return current
		}
		next := &standardOverlayCheckPlanSet{catalog: catalog, raw: raw}
		if standardOverlayCheckPlans.CompareAndSwap(current, next) {
			return next
		}
	}
}

func standardOverlayCheckPlanFor(objectName string) *standardOverlayCheckPlan {
	set := currentStandardOverlayCheckPlans()
	if plan, ok := set.plans.Load(objectName); ok {
		return plan.(*standardOverlayCheckPlan)
	}
	plan, _ := set.plans.LoadOrStore(objectName, buildStandardOverlayCheckPlan(objectName))
	set.builds.Add(1)
	return plan.(*standardOverlayCheckPlan)
}

func buildStandardOverlayCheckPlan(objectName string) *standardOverlayCheckPlan {
	plan := &standardOverlayCheckPlan{
		objectName:           objectName,
		isAccount:            stringsEqualFold(objectName, "Account"),
		isGroup:              stringsEqualFold(objectName, "Group"),
		generatedNumberField: standardGeneratedNumberField(objectName),
	}
	plan.hasStubFields = standardSObjectStubHasFields(objectName)
	plan.readOnlyFields, plan.readOnlyFieldsOK = standardSObjectStubReadOnlyFieldsFor(objectName)
	if plan.hasStubFields {
		if facets, ok := catalogOverlayFacets(objectName); ok {
			for _, ref := range facets.References {
				if standardStubReferenceTargetsAvailable(ref.ReferenceTo) {
					plan.stubReferenceFields = append(plan.stubReferenceFields, ref)
				}
			}
			plan.stubCurrencyFields = standardStubCurrencyFields(objectName, facets.Currency)
		} else {
			plan.stubReferenceFields = standardStubReferenceFieldsFromV2Describe(objectName)
			plan.stubCurrencyFields = standardStubCurrencyCatalogFields(objectName)
		}
		for name := range standardStubRestrictedPicklistFields(objectName) {
			plan.stubRestrictedPicklists = append(plan.stubRestrictedPicklists, name)
		}
	}
	if usesMessagingRequiredStubDescribeFields(objectName) {
		plan.stubRequiredDescribeFields = requiredStandardStubFieldsFromV2Describe(objectName)
	}
	entry, ok := standardObjectCatalogEntryForName(objectName)
	if !ok {
		return plan
	}
	plan.catalogOK = true
	addShallow := func(fields map[string]Field) {
		for name, standard := range fields {
			if standard.Type == "" || standard.Type == FieldAny || strings.EqualFold(strings.TrimSpace(standard.DisplayType), "ANY") {
				continue
			}
			plan.shallowFields = append(plan.shallowFields, standardOverlayShallowField{
				name:       name,
				hasDisplay: strings.TrimSpace(standard.DisplayType) != "",
			})
		}
	}
	picklists := func(fields map[string]Field) []standardOverlayPicklistField {
		var out []standardOverlayPicklistField
		for name, standard := range fields {
			if len(standard.PicklistValues) != 0 || standard.RestrictedPicklist {
				out = append(out, standardOverlayPicklistField{name: name, label: standard.Label, restricted: standard.RestrictedPicklist, hasValues: len(standard.PicklistValues) != 0})
			}
		}
		return out
	}
	supplements := standardObjectCompatibilitySupplementFields(objectName)
	for _, field := range supplements {
		plan.compatibilityFields = append(plan.compatibilityFields, field.APIName)
	}
	extra := standardFieldsByName(append(standardFieldsForObject(objectName), supplements...))
	addShallow(entry.Definition.Fields)
	addShallow(extra)
	plan.picklistFields = append(picklists(entry.Definition.Fields), picklists(extra)...)
	for feature, fields := range entry.FeatureFields {
		if names := picklists(fields); len(names) > 0 {
			if plan.featurePicklistFields == nil {
				plan.featurePicklistFields = make(map[string][]standardOverlayPicklistField)
			}
			plan.featurePicklistFields[feature] = names
		}
	}
	return plan
}

// standardFieldsByName keys a field slice by API name; a later duplicate
// replaces an earlier one.
func standardFieldsByName(fields []Field) map[string]Field {
	if len(fields) == 0 {
		return nil
	}
	byName := make(map[string]Field, len(fields))
	for _, field := range fields {
		if field.APIName != "" {
			byName[field.APIName] = field
		}
	}
	return byName
}

// standardStubTimeCatalogFields lists the describe catalog's time fields for
// an object that carries a generated stub overlay.
func standardStubTimeCatalogFields(objectName string) []string {
	describe, ok, err := lookupStandardDescribeNarrowV2(objectName)
	if err != nil || !ok {
		return nil
	}
	var out []string
	for _, captured := range describe.fields {
		if strings.EqualFold(captured.Type, "time") {
			out = append(out, captured.Name)
		}
	}
	return out
}

func standardStubCurrencyCatalogFields(objectName string) []Field {
	narrow, ok, err := lookupStandardDescribeNarrowV2(objectName)
	if err != nil || !ok || len(narrow.currency) == 0 {
		return nil
	}
	return standardStubCurrencyFields(objectName, narrow.currency)
}

func standardStubCurrencyFields(objectName string, currency []string) []Field {
	if len(currency) == 0 {
		return nil
	}
	stubs, _ := standardSObjectStubFieldsFor(objectName)
	var fields []Field
	for _, name := range currency {
		stub, exists := stubs[name]
		if exists && stub.Type == FieldDecimal && strings.EqualFold(stub.DisplayType, "DOUBLE") {
			fields = append(fields, stub)
		}
	}
	return fields
}

func (plan *standardOverlayCheckPlan) needsRefresh(definition ObjectDefinition, featureSignature string) bool {
	// Source-inferred or persisted fields still need compatibility overlays.
	// Event describe has no Name field, even when an overlay marker is current.
	if stringsEqualFold(plan.objectName, "Event") {
		if _, exists := ResolveFieldName(definition, "", "Name"); exists {
			return true
		}
	}
	if stringsEqualFold(plan.objectName, "Task") && standardTaskSubtypeDefaultNeedsRepair(definition.Fields["TaskSubtype"]) {
		return true
	}
	if plan.isGroup && groupTypePicklistNeedsRepair(definition) {
		return true
	}
	if stringsEqualFold(plan.objectName, "Lead") {
		if standardLeadStatusNeedsRepair(definition.Fields["Status"]) || standardLeadUnreadDefaultNeedsRepair(definition.Fields["IsUnreadByOwner"]) {
			return true
		}
	}
	if name := plan.generatedNumberField; name != "" {
		if field, exists := definition.Fields[name]; exists && !field.AutoNumber {
			return true
		}
	}
	// Most names a definition lacks are of fields its features do not enable.
	var lookup standardFieldLookup
	for _, name := range plan.compatibilityFields {
		if _, exists := lookup.resolve(&definition, name); !exists {
			return true
		}
	}
	if plan.isAccount {
		if _, exists := ResolveFieldName(definition, "", "DunsNumber"); !exists {
			return true
		}
	}
	if plan.stubTimeFieldsNeedRepair(definition) {
		return true
	}
	if plan.stubReferenceFieldsNeedRepair(definition, featureSignature) {
		return true
	}
	if standardStubRestrictedPicklistsNeedRepair(definition, plan.stubRestrictedPicklists) {
		return true
	}
	for _, stub := range plan.stubCurrencyFields {
		name, exists := lookup.resolve(&definition, stub.APIName)
		if exists {
			field := definition.Fields[name]
			if field.Type == stub.Type && field.DisplayType == stub.DisplayType && field.Formula == "" {
				return true
			}
		}
	}
	for _, captured := range plan.stubRequiredDescribeFields {
		name, exists := lookup.resolve(&definition, captured.APIName)
		if exists && definition.Fields[name].Nillable == nil {
			return true
		}
	}
	if !plan.catalogOK {
		return false
	}
	for _, standard := range plan.shallowFields {
		existingName, exists := lookup.resolve(&definition, standard.name)
		if !exists {
			continue
		}
		existing := definition.Fields[existingName]
		// Missing display metadata only needs a refresh when the overlay
		// has metadata to supply; otherwise enrichment is already complete.
		if existing.Type == "" || existing.Type == FieldAny ||
			(standard.hasDisplay && strings.TrimSpace(existing.DisplayType) == "") {
			return true
		}
	}
	if standardOverlayPicklistsMissing(&definition, plan.picklistFields, &lookup) {
		return true
	}
	if len(plan.featurePicklistFields) == 0 {
		return false
	}
	for featureSignature != "" {
		feature, rest, _ := strings.Cut(featureSignature, ",")
		featureSignature = rest
		if feature != "" && standardOverlayPicklistsMissing(&definition, plan.featurePicklistFields[feature], &lookup) {
			return true
		}
	}
	return false
}

func (plan *standardOverlayCheckPlan) stubReferenceFieldsNeedRepair(definition ObjectDefinition, featureSignature string) bool {
	for _, described := range plan.stubReferenceFields {
		if !standardStubReferenceFieldEnabledForSignature(definition.APIName, described.APIName, featureSignature) {
			continue
		}
		name, exists := ResolveFieldName(definition, "", described.APIName)
		if !exists {
			return true
		}
		field := definition.Fields[name]
		if field.Type == FieldLocation || field.Type == "" || field.Type == FieldAny {
			return true
		}
		if field.Type != FieldReference {
			continue
		}
		// capturedReferencesNeedRepair checks the lists that depend on the org.
		if !capturedReferenceHasTargets(definition.APIName, described.APIName) {
			for _, target := range described.ReferenceTo {
				if !standardReferenceTargetContains(field.ReferenceTo, target) {
					return true
				}
			}
		}
		if described.RelationshipName != "" && field.RelationshipName == "" {
			return true
		}
	}
	return false
}

func standardReferenceTargetContains(targets []string, wanted string) bool {
	for _, target := range targets {
		if strings.EqualFold(target, wanted) {
			return true
		}
	}
	return false
}

func (plan *standardOverlayCheckPlan) stubTimeFieldsNeedRepair(definition ObjectDefinition) bool {
	if !plan.hasStubFields {
		return false
	}
	possible := false
	for _, field := range definition.Fields {
		if standardStubTimeReference(field) {
			possible = true
			break
		}
	}
	if !possible {
		return false
	}
	plan.stubTimeOnce.Do(func() {
		plan.stubTimeFields = standardStubTimeCatalogFields(plan.objectName)
	})
	for _, name := range plan.stubTimeFields {
		existing, exists := ResolveFieldName(definition, "", name)
		if exists && standardStubTimeReference(definition.Fields[existing]) {
			return true
		}
	}
	return false
}

type standardOverlayPicklistField struct {
	name       string
	label      string
	restricted bool
	hasValues  bool
}

func standardOverlayPicklistsMissing(definition *ObjectDefinition, fields []standardOverlayPicklistField, lookup *standardFieldLookup) bool {
	for _, field := range fields {
		existingName, exists := lookup.resolve(definition, field.name)
		if !exists {
			continue
		}
		existing := definition.Fields[existingName]
		if (field.restricted && (!existing.RestrictedPicklist || (existing.Label == field.name && field.label != field.name && !standardConfiguredOptionalField(*definition, existingName)))) || (field.hasValues && !existing.PicklistValuesConfigured && len(existing.PicklistValues) == 0) {
			return true
		}
	}
	return false
}

func (plan *standardOverlayCheckPlan) readOnlyFlagsNeedRepair(definition *ObjectDefinition) bool {
	if definition == nil || len(definition.Fields) == 0 || !plan.readOnlyFieldsOK {
		return false
	}
	for _, name := range plan.readOnlyFields {
		field, ok := definition.Fields[name]
		if ok && (field.Createable == nil || field.Updateable == nil) {
			return true
		}
	}
	return false
}
