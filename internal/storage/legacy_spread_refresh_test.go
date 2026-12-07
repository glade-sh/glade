package storage

import (
	"reflect"
	"testing"
)

func materializeLegacySpreadReference(org *OrgState) bool {
	if org != nil && org.StandardSpread != "" {
		return materializeSpreadSource(org)
	}
	if org == nil || !org.lazyStandardSpread {
		return false
	}
	org.eagerStandardSpread = true
	org.lazyStandardSpread = false
	// Plain catalog definitions first, then the shape steps in the order an
	// eager org applied them to every object: whole-org feature appliers,
	// gated objects, the field overlay refresh and record type rows. Objects
	// the lean org already shaped are left alone.
	added := make([]string, 0, len(KnownStandardObjectNames()))
	for _, objectName := range KnownStandardObjectNames() {
		if !standardSpreadIncludes(objectName) {
			continue
		}
		if _, exists := org.Objects[objectName]; exists {
			continue
		}
		ensureStandardObjectWithProfile(org, objectName, nil)
		added = append(added, objectName)
	}
	if org.HasFeature("MultiCurrency") {
		for _, name := range added {
			applyMultiCurrencyField(org, name)
		}
	}
	refreshOrgFeatureObjects(org)
	signature := canonicalFeatureSignature(org.Features)
	for name, object := range org.Objects {
		if !standardObjectFieldsNeedWrite(object.Definition, signature) {
			continue
		}
		object.Definition = object.Definition.Clone()
		EnsureStandardObjectFieldsForFeatures(&object.Definition, org.Features)
		org.Objects[name] = object
	}
	org.ClearRuntimeSchemaStamp()
	org.StandardSpreadSuppressed = nil
	if _, ok := org.Objects["RecordType"]; ok {
		ensureRecordTypeRecords(org)
	}
	return true
}

func TestLegacyCatalogRefreshMatchesOriginal(t *testing.T) {
	for _, shape := range []string{"communities", "mixed", "plainDeveloper", "networks"} {
		t.Run(shape, func(t *testing.T) {
			base := lazySpreadOrg(lazySpreadShapes[shape])
			base.Namespace = "nsx"
			// Include an explicitly installed object with a local schema edit.
			name, ok := EnsureLazyStandardObject(&base, "AsyncApexJob")
			if !ok {
				if _, had := base.Objects["AsyncApexJob"]; !had {
					t.Fatal("missing editable neighbor")
				}
				name = "AsyncApexJob"
			}
			neighbor := base.Objects[name]
			neighbor.Definition.Label = "Local edit"
			base.Objects[name] = neighbor
			reference := base.Clone()
			if !materializeLegacySpreadReference(&reference) {
				t.Fatal("reference spread did not complete")
			}
			for run := 0; run < 3; run++ {
				got := base.Clone()
				if !MaterializeStandardObjectSpread(&got) || got.LazyStandardSpreadEnabled() || MaterializeStandardObjectSpread(&got) {
					t.Fatal("materialization transition differs")
				}
				if got.SchemaGeneration() != reference.SchemaGeneration() || got.RuntimeSchemaStamp != reference.RuntimeSchemaStamp ||
					got.StandardSpreadPruned != reference.StandardSpreadPruned || !reflect.DeepEqual(got.StandardSpreadHiddenDefinitions, reference.StandardSpreadHiddenDefinitions) ||
					!reflect.DeepEqual(got.StandardSpreadHiddenAccess, reference.StandardSpreadHiddenAccess) ||
					!reflect.DeepEqual(got.IDSequences, reference.IDSequences) || len(got.Objects) != len(reference.Objects) {
					t.Fatal("materialized org state differs")
				}
				for name, want := range reference.Objects {
					actual, present := got.Objects[name]
					if !present || !reflect.DeepEqual(actual.Definition, want.Definition) ||
						!reflect.DeepEqual(actual.Records, want.Records) || !reflect.DeepEqual(actual.Indexes, want.Indexes) ||
						actual.OccupiedIDSequence != want.OccupiedIDSequence {
						t.Fatalf("materialized object differs: %s", name)
					}
				}
				if run == 1 && shape != "networks" {
					mutated := false
					group := legacySpreadShapeKey(&base).group()
					spreadTemplates.Range(func(key, value any) bool {
						k := key.(spreadTemplateKey)
						if k.group() != group {
							return true
						}
						def := got.Objects[k.object].Definition
						for fieldName, field := range def.Fields {
							if field.Nillable != nil {
								*field.Nillable = !*field.Nillable
								delete(def.Fields, fieldName)
								mutated = true
								return false
							}
						}
						return true
					})
					if !mutated {
						t.Fatal("no cached definition exercised")
					}
				}
			}
		})
	}
}

// An evicted legacy entry leaves no source-presence tombstone. A later
// materialization can fill it again under the original name and feature key.
func TestLegacySpreadEvictionReleasesCatalogDefinitions(t *testing.T) {
	resetSpreadMemos(t)
	setSpreadBudget(t, 1)
	built := spreadTemplatesBuilt.Load()
	released := StandardCatalogReleaseCount()
	first := spreadTemplateKey{legacy: true, signature: "eviction-first"}
	next := spreadTemplateKey{legacy: true, signature: "eviction-next"}
	definition := ObjectDefinition{APIName: "BudgetProbe", Fields: map[string]Field{"Id": {APIName: "Id", Type: FieldID}, "Name": {APIName: "Name", Type: FieldString}}}
	rememberLegacySpreadDefinition(first, definition)
	if _, ok := legacySpreadDefinition(first, definition.APIName); !ok {
		t.Fatal("legacy definition did not enter shared budget")
	}
	rememberLegacySpreadDefinition(next, definition)
	first.object = definition.APIName
	if _, ok := spreadTemplates.Load(first); ok {
		t.Fatal("evicted legacy shape retained a catalog cell")
	}
	if _, ok := spreadTemplateGroups.Load(first.group()); ok {
		t.Fatal("evicted legacy shape retained a group")
	}
	rememberLegacySpreadDefinition(first, definition)
	got, ok := legacySpreadDefinition(first, definition.APIName)
	if !ok || !reflect.DeepEqual(got, definition) {
		t.Fatal("rebuilt legacy definition differs")
	}
	if spreadTemplatesBuilt.Load() != built || StandardCatalogReleaseCount() != released {
		t.Fatal("legacy template inserts changed source release accounting")
	}
}

func TestLegacySpreadShapeKeyPreservesFeatureBoundaries(t *testing.T) {
	seen := map[spreadTemplateKey]bool{}
	for _, features := range [][]string{{"a,b"}, {"a", "b"}, {"b", "a"}, {"", "a"}, {"a", ""}, {"a"}, {"a\x00b"}, {"ab"}} {
		key := legacySpreadShapeKey(&OrgState{Features: features})
		if seen[key] {
			t.Fatal("distinct feature inputs shared the same group")
		}
		seen[key] = true
	}
}

func TestLegacySpreadHintIsTransient(t *testing.T) {
	org := NewOrgState()
	org.EnableLazyStandardSpread()
	other := org
	other.EnableLazyStandardSpread()
	other.legacySpreadCompleted.Store(true)
	if !org.PersistedFieldsIdentical(other) {
		t.Fatal("legacy catalog reuse changed persisted equality")
	}
}

func TestLegacySpreadClonesWithNilObjects(t *testing.T) {
	seed := OrgState{Features: []string{"Communities"}}
	seed.EnableLazyStandardSpread()
	want := seed.Clone()
	materializeLegacySpreadReference(&want)
	// Prime the same key a caller with no object map would consult. An
	// empty, allocated map follows the ordinary catalog insertion path.
	for i := 0; i < 2; i++ {
		warm := seed.Clone()
		warm.Objects = make(map[string]ObjectState)
		MaterializeStandardObjectSpread(&warm)
	}
	got := seed.Clone()
	if got.Objects != nil || !MaterializeStandardObjectSpread(&got) {
		t.Fatal("expected a lazy org with an uninitialized object map")
	}
	compareCompleteOrgs(t, want, got)
}
