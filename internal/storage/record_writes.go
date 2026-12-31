package storage

import (
	"iter"
	"maps"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"
)

// recordsClock is the write counter of one ObjectState.Records map. Every copy
// of an ObjectState that shares the map also shares the clock, so a writer
// that holds a stale struct copy still advances the version every reader
// sees. A new map always gets a new clock, so a clock identity plus a version
// names one exact content of one map.
// The zero-size tag hides the counter from reflect.DeepEqual.
type recordsClock struct {
	tag     recordsClockTag
	version atomic.Uint64
}

type recordsClockTag struct{}

func newRecordsClock() *recordsClockTag {
	clock := new(recordsClock)
	return &clock.tag
}

func tableOf(tag *recordsClockTag) *recordsClock {
	return (*recordsClock)(unsafe.Pointer(tag))
}

// Only the low bits count writes. Plain tables need just the counter.
const hasChildIndexes uint64 = 1 << 63

func (c *recordsClock) revision() uint64 { return c.version.Load() &^ hasChildIndexes }

type recordsMetadata struct {
	indexes atomic.Pointer[ChildIndex]
	seen    seenRecords
}

var metadataByClock sync.Map // *recordsClock -> *recordsMetadata

// metadata returns the indexes of this table's map. A table without a map or
// without a clock gets an empty set that is stored nowhere: there is no map to
// end its life with, and nil clocks would all be one key.
func (o *ObjectState) metadata() *recordsMetadata {
	clock := tableOf(o.recordsClock)
	if clock == nil || o.Records == nil {
		return new(recordsMetadata)
	}
	if m, ok := metadataByClock.Load(clock); ok {
		return m.(*recordsMetadata)
	}
	m, loaded := metadataByClock.LoadOrStore(clock, new(recordsMetadata))
	if !loaded {
		// A token may outlive the map. Attach cleanup to the map itself,
		// never to its tiny clock. Neither the key nor the indexes hold rows.
		owner := (*byte)(reflect.ValueOf(o.Records).UnsafePointer())
		runtime.AddCleanup(owner, dropRecordsMetadata, clock)
	}
	return m.(*recordsMetadata)
}

func dropRecordsMetadata(clock *recordsClock) {
	metadataByClock.Delete(clock)
}

// RecordsToken names the content of an ObjectState.Records map at one moment.
//
// Contract limit: the token covers the map's keys and the Record values stored
// in it through the funnel. Records are copied shallow, so a Record's Fields,
// ExplicitNulls and other maps or slices are shared with every other copy of
// that record, including copies held by another object after SetRecords or by
// a caller that passed the record to PutRecord. Editing those in place changes
// every holder's rows, and only the holder that then calls PutRecord or
// TouchRecords sees its token move. A consumer that needs row content, not row
// membership, must clone the record before editing it and must not reuse a
// token across objects that may share rows.
// Two equal tokens mean no write went through the funnel between them. It is
// comparable and keeps its clock alive, so it is safe as a cache key.
type RecordsToken struct {
	clock   *recordsClockTag
	version uint64
}

// FollowsOne reports whether t is the token of the same map exactly one write
// after prev.
func (t RecordsToken) FollowsOne(prev RecordsToken) bool {
	return t.FollowsWrites(prev, 1)
}

// FollowsWrites checks that the given writes account for the entire change.
func (t RecordsToken) FollowsWrites(prev RecordsToken, writes int) bool {
	return t.clock != nil && t.clock == prev.clock && writes > 0 && t.version == prev.version+uint64(writes)
}

// Valid reports whether the token came from a versioned object.
func (t RecordsToken) Valid() bool { return t.clock != nil }

// RecordsToken returns the current token of the record map. It reports false
// when the object has no clock, as a struct literal or a decoded snapshot does
// until TrackRecords gives it one. An unversioned object must not be cached.
func (o ObjectState) RecordsToken() (RecordsToken, bool) {
	clock := tableOf(o.recordsClock)
	if clock == nil {
		return RecordsToken{}, false
	}
	if verifyRecordsTokens {
		o.verifyRecords(clock)
	}
	return RecordsToken{clock: o.recordsClock, version: clock.revision()}, true
}

// RecordsVersion returns the write version of the record map, or 0 when the
// object is unversioned.
func (o ObjectState) RecordsVersion() uint64 {
	if clock := tableOf(o.recordsClock); clock != nil {
		return clock.revision()
	}
	return 0
}

// NewObjectState returns a table without rows for a definition. Its writes are
// counted from the first one on. Code outside the tests builds every table with
// rows through it; a repoguard test rejects a literal with a record map.
func NewObjectState(definition ObjectDefinition) ObjectState {
	state := ObjectState{Definition: definition}
	state.adoptRecords(make(map[ID]Record))
	return state
}

// TrackRecords starts to count the writes of a table that has rows and no
// counter, such as one read from a snapshot. The caller holds the only copy of
// the object state: a write through another copy would not be counted.
func (o *ObjectState) TrackRecords() {
	if o.Records != nil && o.recordsClock == nil {
		o.recordsClock = newRecordsClock()
	}
}

// TrackOrgRecords does so for every table of an org.
func TrackOrgRecords(org *OrgState) {
	for name, state := range org.Objects {
		if state.Records != nil && state.recordsClock == nil {
			state.TrackRecords()
			org.Objects[name] = state
		}
	}
}

// The methods below are the only code that may write ObjectState.Records.
// A repoguard test rejects a direct write anywhere else. Each one advances the
// version of the map it writes.

// SetRecords replaces the record map with a copy of records. The copy keeps a
// map from ever sharing a clock with, or escaping the clock of, another map:
// the caller's map stays the caller's, and writes through it are not tracked.
// A versioned object gets a new clock for the new map, so tokens taken before
// the call never match tokens taken after it. An object that had no map gets a
// clock too. An object whose existing map was never versioned, such as a
// struct literal in a test, stays unversioned, so clones and rebuilds of it
// still compare equal to it. Passing the object's own current map is a no-op.
func (o *ObjectState) SetRecords(records map[ID]Record) {
	if records != nil && o.Records != nil && reflect.ValueOf(records).UnsafePointer() == reflect.ValueOf(o.Records).UnsafePointer() {
		return
	}
	o.adoptRecords(maps.Clone(records))
}

// adoptRecords takes ownership of a map the caller has just built and holds no
// other reference to. Storage code uses it where a copy would double the cost
// of a clone.
func (o *ObjectState) adoptRecords(records map[ID]Record) {
	versioned := o.Records == nil || o.recordsClock != nil
	o.Records = records
	if records == nil || !versioned {
		o.recordsClock = nil
		return
	}
	o.recordsClock = newRecordsClock()
}

// SetPurgedID replaces the identity set so earlier snapshots keep their own
// view of the recycle-bin operation.
func (o *ObjectState) SetPurgedID(id ID, purged bool) {
	id = IDIdentityKey(id)
	if o.PurgedIDs[id] == purged {
		return
	}
	if !purged && len(o.PurgedIDs) == 1 {
		o.PurgedIDs = nil
		return
	}
	o.PurgedIDs = maps.Clone(o.PurgedIDs)
	if purged {
		if o.PurgedIDs == nil {
			o.PurgedIDs = make(map[ID]bool)
		}
		o.PurgedIDs[id] = true
	} else {
		delete(o.PurgedIDs, id)
	}
}

// PutRecord stores a record under id, creating the map when it is nil. The
// record is stored shallow; see the RecordsToken contract.
func (o *ObjectState) PutRecord(id ID, record Record) {
	if o.Records == nil {
		o.adoptRecords(make(map[ID]Record))
	}
	if len(o.PurgedIDs) != 0 {
		o.SetPurgedID(id, false)
	}
	o.Records[id] = record
	o.noteRecordWrite(id, &record)
}

// DeleteRecord removes the record under id. It does nothing when the id is
// absent, which leaves the version unchanged.
func (o *ObjectState) DeleteRecord(id ID) {
	if _, ok := o.Records[id]; !ok {
		return
	}
	delete(o.Records, id)
	o.noteRecordWrite(id, nil)
}

// ClearRecords removes every record and keeps the map.
func (o *ObjectState) ClearRecords() {
	if len(o.Records) == 0 {
		return
	}
	clear(o.Records)
	o.TouchRecords()
}

// TouchRecords advances the version. A writer that mutates a record map
// through an alias, or mutates a stored record in place, calls it after the
// write.
func (o *ObjectState) TouchRecords() {
	if clock := tableOf(o.recordsClock); clock != nil && clock.version.Add(1)&hasChildIndexes != 0 {
		o.metadata().indexes.Store(nil)
	}
}

// sharesRecordsWith reports whether both objects hold the same record map
// instance. It only reads.
func (o ObjectState) sharesRecordsWith(other ObjectState) bool {
	return sameRecordMap(o.Records, other.Records)
}

// RecordIDs yields the stored keys in no fixed order.
func (o ObjectState) RecordIDs() iter.Seq[ID] { return maps.Keys(o.Records) }

// CloneRecords returns a shallow copy of the record map, or nil if there is
// none. The rows share their field maps with the stored ones. A changed copy
// goes into a table through SetRecords.
func (o ObjectState) CloneRecords() map[ID]Record { return maps.Clone(o.Records) }

// RecordsDeepEqual compares the record maps with reflect.DeepEqual, which
// tells a missing map from an empty one. It only reads.
func (o ObjectState) RecordsDeepEqual(other ObjectState) bool {
	return reflect.DeepEqual(o.Records, other.Records)
}

// sqliteRecordsEqual reports whether both objects hold equal rows under the
// SQLite persisted-form comparison. It only reads.
func (o ObjectState) sqliteRecordsEqual(other ObjectState) bool {
	return maps.EqualFunc(o.Records, other.Records, sqliteRecordEqual)
}

// mergeSQLiteRecords applies each changed row through the versioned record API.
func (o *ObjectState) mergeSQLiteRecords(scope string, before, after ObjectState) error {
	return mergeSQLiteMap(scope, o.Records, before.Records, after.Records, before.Definition.sameStoredRecord, o.PutRecord, o.DeleteRecord)
}
