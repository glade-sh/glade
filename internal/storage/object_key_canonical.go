package storage

import (
	"slices"
	"sort"
)

// Object API names are case-insensitive and have one canonical spelling.
// canonicalObjectKey reports that spelling for an object whose installed
// schema is stored under one key regardless of how its source spelled it.
func canonicalObjectKey(name, key string) (string, bool) {
	if stringsEqualFold(name, key) {
		return key, name != key
	}
	return name, false
}

// CanonicalObjectKey returns the storage key for an object name.
func CanonicalObjectKey(name string) string {
	key, _ := canonicalObjectKey(name, businessLicenseApplicationObject)
	return key
}

// CanonicalizeObjectKeys moves every definition, row and ID cursor stored
// under a case variant onto the canonical key and reports whether it changed
// the org. It runs wherever state enters storage: a database or snapshot
// load, a project build, a fixture import and a shape refresh. Code past
// those entry points reads and writes the canonical key only.
func CanonicalizeObjectKeys(org *OrgState) bool {
	return canonicalizeObjectKey(org, businessLicenseApplicationObject)
}

func canonicalizeObjectKey(org *OrgState, key string) bool {
	if org == nil {
		return false
	}
	changed := canonicalizeSequenceKeys(org.IDSequences, key)
	var variants []string
	for name := range org.Objects {
		if _, variant := canonicalObjectKey(name, key); variant {
			variants = append(variants, name)
		}
	}
	if len(variants) == 0 {
		return changed
	}
	sort.Strings(variants)
	for _, name := range variants {
		merged := org.Objects[name]
		if canonical, exists := org.Objects[key]; exists {
			merged = org.mergeCaseVariantObject(key, canonical, merged)
		}
		merged.Definition.APIName = key
		if rules := slices.Clone(merged.Definition.DuplicateRules); len(rules) != 0 {
			for i := range rules {
				if stringsEqualFold(rules[i].Object, key) {
					rules[i].Object = key
				}
			}
			merged.Definition.DuplicateRules = rules
		}
		records := make(map[ID]Record, len(merged.Records))
		for id, record := range merged.Records {
			record = record.Clone()
			record.Object = key
			records[id] = record
		}
		merged.adoptRecords(records)
		merged.RecordsShared = false
		merged.Indexes = nil
		merged.IndexesShared = false
		DeleteObject(org, name)
		org.Objects[key] = merged
		rebuildObjectIndexes(org, key, merged)
	}
	// A rename keeps the object count, so drop every name lookup cache.
	org.ClearRuntimeSchemaStamp()
	return true
}

// mergeCaseVariantObject joins the two halves an older release could save
// for one object: a definition under the source spelling and catalog state
// under the canonical key. The installed project schema describes the
// object. Rows, occupied ID slots and rules of both halves are kept.
func (o *OrgState) mergeCaseVariantObject(key string, canonical, variant ObjectState) ObjectState {
	winner, other := variant, canonical
	if key == businessLicenseApplicationObject && o.isInstalledBusinessLicenseApplicationDefinition(canonical.Definition) &&
		!o.isInstalledBusinessLicenseApplicationDefinition(variant.Definition) {
		winner, other = canonical, variant
	}
	if len(winner.Records) == 0 && len(other.Records) != 0 && other.Definition.KeyPrefix != "" {
		// Saved IDs carry the prefix of the definition they were created under.
		winner.Definition.KeyPrefix = other.Definition.KeyPrefix
	}
	adoptAttachedObjectRules(&winner.Definition, other.Definition)
	records := make(map[ID]Record, len(winner.Records)+len(other.Records))
	for id, record := range other.Records {
		records[id] = record
	}
	for id, record := range winner.Records {
		records[id] = record
	}
	winner.adoptRecords(records)
	winner.OccupiedIDSequence = max(winner.OccupiedIDSequence, other.OccupiedIDSequence)
	return winner
}

// canonicalizeSequenceKeys moves ID cursors onto canonical keys. A cursor
// never moves backwards: the larger of two spellings continues.
func canonicalizeSequenceKeys(sequences map[string]uint64, key string) bool {
	changed := false
	for name, sequence := range sequences {
		if _, variant := canonicalObjectKey(name, key); !variant {
			continue
		}
		delete(sequences, name)
		sequences[key] = max(sequences[key], sequence)
		changed = true
	}
	return changed
}
