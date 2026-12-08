package storage

import "sync"

type standardDefinitionKey struct {
	name, features string
	stamp          standardDefinitionGeneration
}

type standardDefinitionGeneration struct {
	binarySchemaVersion int
	catalog             *standardDescribeCatalogV2Cache
	raw                 *standardDescribeCatalogV2RawCache
}

type standardDefinitionEntry struct {
	once       sync.Once
	definition ObjectDefinition
}

var standardDefinitions sync.Map

// standardCatalogDefinition memoizes only immutable catalog data. Installed
// describe caches are part of the key so a catalog replacement cannot reuse
// definitions built from the previous catalog.
func standardCatalogDefinition(name string, features []string) ObjectDefinition {
	key := standardDefinitionKey{
		name: name, features: canonicalFeatureSignature(features),
		stamp: currentStandardDefinitionGeneration(0),
	}
	return cachedStandardDefinition(key, features)
}

// Compiled standard definitions and overlay rules share the lifetime of this
// process. The stamp also includes the current catalog instances and the
// caller's binary schema version so either can invalidate a reusable seed.
func currentStandardDefinitionGeneration(binarySchemaVersion int) standardDefinitionGeneration {
	return standardDefinitionGeneration{
		binarySchemaVersion: binarySchemaVersion,
		catalog:             standardDescribeCatalogV2ProductionCache,
		raw:                 standardDescribeCatalogV2RawProductionCache,
	}
}

// SeedStartupStandardObjects installs the plain catalog seeds before project
// metadata is applied. Only absent objects can reuse a completed definition.
// Existing definitions may have in-place edits and always use ordinary ensure.
func SeedStartupStandardObjects(org *OrgState, names []string, binarySchemaVersion int) {
	if org == nil || len(names) == 0 {
		return
	}
	stamp := currentStandardDefinitionGeneration(binarySchemaVersion)
	// A command that starts only one org uses each seed once. Admit templates
	// when another startup can reuse them, so that first command does not pay
	// to retain and clone a second copy of every definition.
	if _, seen := standardDefinitions.LoadOrStore(stamp, struct{}{}); !seen {
		for _, name := range names {
			EnsureStandardObject(org, name)
		}
		return
	}
	for _, name := range names {
		if name == "" {
			continue
		}
		org.ensureFeatureProfile()
		canonical, known := ResolveKnownStandardObjectName(name)
		_, exists := org.Objects[canonical]
		if !known || exists || org.Objects == nil || org.StandardSpread != "" || len(org.Features) != 0 || binarySchemaVersion <= 0 {
			ensureStandardObjectWithProfile(org, name, org.Features)
			continue
		}
		state := ObjectState{Definition: cachedStandardDefinition(standardDefinitionKey{name: canonical, stamp: stamp}, nil)}
		PrepareRelationshipTargets(&state.Definition)
		storeEnsuredStandardObject(org, canonical, state, false)
	}
}

func cachedStandardDefinition(key standardDefinitionKey, features []string) ObjectDefinition {
	value, ok := standardDefinitions.Load(key)
	if !ok {
		value, _ = standardDefinitions.LoadOrStore(key, &standardDefinitionEntry{})
	}
	entry := value.(*standardDefinitionEntry)
	entry.once.Do(func() {
		entry.definition = ObjectDefinition{APIName: key.name}
		if key.stamp.binarySchemaVersion > 0 {
			completeStandardObjectDefinition(&entry.definition, key.name, features)
		} else {
			ensureStandardObjectFieldsForFeatures(&entry.definition, features)
		}
	})
	return cloneStandardCatalogDefinition(entry.definition)
}

// These definitions start with only an API name, so the overlay can populate
// fields, relationships, record types, metadata, and scalar describe labels.
// Project-owned definitions continue through the normal merge path.
func isBareStandardDefinition(d ObjectDefinition) bool {
	return d.Label == "" && d.PluralLabel == "" && d.KeyPrefix == "" &&
		d.OwnerSharingRules == nil && d.CriteriaSharingRules == nil && d.SharingModel == "" && d.ExternalSharingModel == "" && !d.EnableSearch &&
		d.Fields == nil && d.Relations == nil && d.RecordTypes == nil &&
		d.ValidationRules == nil && d.AutoResponseRules == nil && d.AssignmentRules == nil && d.WorkflowRules == nil && d.FlowRules == nil &&
		d.Indexes == nil && d.Metadata == nil
}

// Catalog-only results contain no project rules or indexes. Clone every nested
// mutable field facet; ObjectDefinition.Clone intentionally shares some facets
// and is not a sufficient ownership boundary for a process-wide catalog.
func cloneStandardCatalogDefinition(d ObjectDefinition) ObjectDefinition {
	out := d
	out.Fields = make(map[string]Field, len(d.Fields))
	for name, field := range d.Fields {
		out.Fields[name] = cloneField(field)
	}
	out.Relations = make([]Relationship, len(d.Relations))
	for i, relation := range d.Relations {
		out.Relations[i] = cloneRelationship(relation)
	}
	if d.Relations == nil {
		out.Relations = nil
	}
	out.RecordTypes = make([]RecordTypeInfo, len(d.RecordTypes))
	for i, recordType := range d.RecordTypes {
		out.RecordTypes[i] = cloneRecordTypeInfo(recordType)
	}
	if d.RecordTypes == nil {
		out.RecordTypes = nil
	}
	out.Metadata = cloneStringMap(d.Metadata)
	return out
}
