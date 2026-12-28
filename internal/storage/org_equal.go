package storage

import (
	"maps"
	"reflect"
	"slices"
)

// PersistedFieldsIdentical reports whether two org states are deeply equal in
// every field that JSON serialization includes. It is a conservative fast
// path: true guarantees the serialized forms are byte-identical, while false
// only means the states were not provably identical here, so callers that need
// an exact answer must fall back to comparing serialized forms. Runtime-only
// fields (clocks, caches, generation counters) are ignored.
func (o OrgState) PersistedFieldsIdentical(other OrgState) bool {
	return reflect.DeepEqual(o.persistedView(), other.persistedView())
}

// PersistedFieldsEqual compares a staged request with its original. Remove
// unchanged rows and indexes before the fallback to JSON.
func (o OrgState) PersistedFieldsEqual(other OrgState) bool {
	if !slices.Equal(o.sourceNamespaces, other.sourceNamespaces) || !o.SameLocalJobs(&other) || len(o.Objects) != len(other.Objects) {
		return false
	}
	left, right := o.persistedView(), other.persistedView()
	for name, a := range left.Objects {
		b, found := right.Objects[name]
		if !found || (a.Records == nil) != (b.Records == nil) {
			return false
		}
		if !a.sharesRecordsWith(b) && !a.sqliteRecordsEqual(b) {
			return false
		}
		a.SetRecords(nil)
		b.SetRecords(nil)
		if sameMapInstance(a.Indexes, b.Indexes) {
			a.Indexes, b.Indexes = nil, nil
		}
		left.Objects[name], right.Objects[name] = a, b
	}
	return sqliteValueEqual(left, right)
}

// persistedView copies the org with every runtime-only field cleared. A field
// added to OrgState later and missed here keeps its value, which can only make
// the comparison report false.
func (o OrgState) persistedView() OrgState {
	o.testToolingAPIVersion = ""
	o.TestProjectHasNoPackages = false
	o.ChangeDataCaptureTestSetup = nil
	o.orgQueryContext = orgQueryContext{}
	o.localJobClock = nil
	// A staging copy shares records and indexes until its first write.
	if o.Objects != nil {
		o.Objects = maps.Clone(o.Objects)
		for name, object := range o.Objects {
			object.RecordsShared, object.IndexesShared = false, false
			o.Objects[name] = object
		}
	}
	o.Now = nil
	o.Today = nil
	o.PlatformCache = nil
	o.PlatformCacheTestSetup = nil
	o.SystemTimestampBase = ""
	o.SystemTimestampSequence = 0
	o.RuntimeSchemaStamp = ""
	o.objectNameCache = nil
	// The registry may be populated through by-value org lookups. Snapshot it
	// under its lock before reflect compares persisted state.
	o.StandardSpreadSuppressed = cloneSpreadSuppressed(o.StandardSpreadSuppressed)
	o.keyPrefixesValidated = false
	o.lazyStandardSpread = false
	o.legacySpreadCompleted = nil
	o.eagerStandardSpread = false
	o.spreadInstalled = nil
	o.spreadExplicit = nil
	o.spreadPrefixSeed = nil
	o.keyPrefixesValidatedObjectCount = 0
	o.keyPrefixesValidatedPrefixes = nil
	o.keyPrefixesValidatedGeneration = 0
	o.schemaGeneration = 0
	o.runtimeGeneration = nil
	// Clone turns an empty slice into nil; omitempty serializes both alike.
	if len(o.Metadata.FeatureParameters) == 0 {
		o.Metadata.FeatureParameters = nil
	}
	return o
}
