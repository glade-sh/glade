package storage

import (
	"fmt"
	"reflect"
	"slices"
)

type IsolationJournal struct {
	org       *OrgState
	parent    *IsolationJournal
	inserted  []journalRecordKey
	updated   []journalRecordBefore
	sequences []journalSequenceBefore
	// Independent subscribers keep their changes across a publisher rollback.
	// Only their affected object names are needed at the next phase boundary.
	independentWrites map[string]uint64
	projections       map[journalRecordKey]Record
	recordingMark     IsolationMark
	insertedKeys      map[journalRecordKey]struct{}
	updatedKeys       map[journalRecordKey]struct{}
}

// Small spans are cheaper to scan than to allocate and populate an index.
const journalIndexThreshold = 32

type IsolationMark struct {
	inserted  int
	updated   int
	sequences int
}

type journalRecordKey struct {
	object string
	id     ID
}

type journalRecordBefore struct {
	object string
	id     ID
	record Record
	exists bool
}

type journalSequenceBefore struct {
	object   string
	value    uint64
	exists   bool
	occupied uint64
}

func NewIsolationJournal(org *OrgState) *IsolationJournal {
	return &IsolationJournal{org: org}
}

func (j *IsolationJournal) Org() *OrgState {
	if j == nil {
		return nil
	}
	return j.org
}

// BeginIndependent starts a separate journal on the same org. Finishing it
// reports retained writes to the parent without transferring rollback entries.
func (j *IsolationJournal) BeginIndependent() (*IsolationJournal, func()) {
	child := NewIsolationJournal(j.org)
	child.parent = j
	return child, func() {
		if len(child.inserted)+len(child.updated)+len(child.independentWrites) == 0 {
			return
		}
		if j.independentWrites == nil {
			j.independentWrites = make(map[string]uint64)
		}
		for _, entry := range child.inserted {
			j.independentWrites[entry.object]++
		}
		first := make(map[journalRecordKey]Record)
		for _, entry := range child.updated {
			j.independentWrites[entry.object]++
			key := journalRecordKey{entry.object, entry.id}
			if _, seen := first[key]; !seen {
				first[key] = entry.record
			}
		}
		// Carry only subscriber changes into each enclosing before-image.
		for publisher := j; publisher != nil && len(first) > 0; publisher = publisher.parent {
			for i := range publisher.updated {
				entry := &publisher.updated[i]
				before, ok := first[journalRecordKey{entry.object, entry.id}]
				if !ok {
					continue
				}
				after, exists := j.org.Objects[entry.object].Records[entry.id]
				entry.exists = exists
				if exists {
					entry.record = retainSubscriberFields(entry.record, before, after)
				}
			}
		}
		for object, writes := range child.independentWrites {
			j.independentWrites[object] += writes
		}
	}
}

// A subscriber sees the publisher's uncommitted fields. An unchanged field
// must still roll back to the value at the publisher's mark.
func retainSubscriberFields(base, before, after Record) Record {
	out := after.Clone()
	// A value and its null marker belong to the same write.
	unchanged := func(name string) bool {
		return sameEntry(before.Fields, after.Fields, name) && sameEntry(before.ExplicitNulls, after.ExplicitNulls, name)
	}
	out.Fields = restoreUnchanged(base.Fields, before.Fields, out.Fields, unchanged)
	out.ExplicitNulls = restoreUnchanged(base.ExplicitNulls, before.ExplicitNulls, out.ExplicitNulls, unchanged)
	out.InsertDefaults = retainChanges(base.InsertDefaults, before.InsertDefaults, out.InsertDefaults)
	out.ClearedReferences = retainChanges(base.ClearedReferences, before.ClearedReferences, out.ClearedReferences)
	out.Children = retainChanges(base.Children, before.Children, out.Children)
	if reflect.DeepEqual(before.FeedItemBodySegments, after.FeedItemBodySegments) {
		out.FeedItemBodySegments = base.FeedItemBodySegments
	}
	// System fields include owner, deletion, locking and audit fields.
	dst, old, original := reflect.ValueOf(&out.System).Elem(), reflect.ValueOf(before.System), reflect.ValueOf(base.System)
	for i := 0; i < dst.NumField(); i++ {
		if dst.Field(i).Equal(old.Field(i)) {
			dst.Field(i).Set(original.Field(i))
		}
	}
	return out
}

func sameEntry[T any](before, after map[string]T, name string) bool {
	old, was := before[name]
	current, is := after[name]
	return was == is && (!was || reflect.DeepEqual(old, current))
}

func retainChanges[T any](base, before, after map[string]T) map[string]T {
	return restoreUnchanged(base, before, after, func(name string) bool {
		return sameEntry(before, after, name)
	})
}

func restoreUnchanged[T any](base, before, after map[string]T, unchanged func(string) bool) map[string]T {
	for key, original := range base {
		if unchanged(key) {
			if after == nil {
				after = make(map[string]T)
			}
			after[key] = original
		}
	}
	for key := range before {
		if _, exists := base[key]; !exists && unchanged(key) {
			delete(after, key)
		}
	}
	return after
}

// IndependentRecordWrites returns a revision for writes outside this journal's
// rollback scope to the specified objects.
func (j *IsolationJournal) IndependentRecordWrites(objects ...string) uint64 {
	var writes uint64
	if j != nil {
		for _, object := range objects {
			writes += j.independentWrites[object]
		}
	}
	return writes
}

func (j *IsolationJournal) Mark() IsolationMark {
	if j == nil {
		return IsolationMark{}
	}
	// A new rollback point needs its own before-images, including for records
	// inserted or updated before this point. Deduplicate only within this span.
	j.recordingMark = IsolationMark{
		inserted:  len(j.inserted),
		updated:   len(j.updated),
		sequences: len(j.sequences),
	}
	j.insertedKeys = nil
	j.updatedKeys = nil
	return j.recordingMark
}

func (j *IsolationJournal) RecordSequence(object string) {
	if j == nil || j.org == nil || object == "" {
		return
	}
	if j.sequenceRecordedSinceMark(object) {
		return
	}
	value, exists := j.org.IDSequences[object]
	j.sequences = append(j.sequences, journalSequenceBefore{
		object: object, value: value, exists: exists,
		occupied: j.org.Objects[object].OccupiedIDSequence,
	})
}

func (j *IsolationJournal) RecordInsert(object string, id ID) {
	if j == nil || object == "" || id == "" {
		return
	}
	j.inserted = append(j.inserted, journalRecordKey{object: object, id: id})
	if j.insertedKeys != nil {
		j.insertedKeys[journalRecordKey{object: object, id: id}] = struct{}{}
	}
}

func (j *IsolationJournal) RecordUpdate(object string, id ID, before Record) {
	if j == nil || object == "" || id == "" {
		return
	}
	if j.recordInsertRecorded(object, id) {
		return
	}
	if j.recordBeforeRecorded(object, id) {
		return
	}
	j.updated = append(j.updated, journalRecordBefore{
		object: object,
		id:     id,
		record: before.Clone(),
		exists: true,
	})
	if j.updatedKeys != nil {
		j.updatedKeys[journalRecordKey{object: object, id: id}] = struct{}{}
	}
}

// HasRecordChangesSince reports whether retained writes since mark affected any
// of the named objects, or any object when none are named. Rolled-back
// journal entries do not count.
func (j *IsolationJournal) HasRecordChangesSince(mark IsolationMark, objects ...string) bool {
	if j == nil {
		return false
	}
	if mark.inserted > len(j.inserted) || mark.updated > len(j.updated) {
		// The journal rolled back past mark, invalidating the comparison.
		return true
	}
	if len(objects) == 0 {
		return mark.inserted != len(j.inserted) || mark.updated != len(j.updated)
	}
	for _, key := range j.inserted[mark.inserted:] {
		if slices.Contains(objects, key.object) {
			return true
		}
	}
	for _, before := range j.updated[mark.updated:] {
		if slices.Contains(objects, before.object) {
			return true
		}
	}
	return false
}

// clamp limits a mark to the entries left. A rollback to an older mark has
// already undone every write after it, so a newer mark has nothing to undo.
func (j *IsolationJournal) clamp(mark IsolationMark) IsolationMark {
	return IsolationMark{
		inserted:  min(mark.inserted, len(j.inserted)),
		updated:   min(mark.updated, len(j.updated)),
		sequences: min(mark.sequences, len(j.sequences)),
	}
}

func (j *IsolationJournal) Rollback(mark IsolationMark) error {
	if j == nil || j.org == nil {
		return nil
	}
	mark = j.clamp(mark)
	touchedObjects := make(map[string]bool)
	for i := len(j.updated) - 1; i >= mark.updated; i-- {
		before := j.updated[i]
		touchedObjects[before.object] = true
		object, ok := j.org.Objects[before.object]
		if !ok {
			return fmt.Errorf("isolation journal rollback missing object %s", before.object)
		}
		if object.Records == nil {
			object.SetRecords(make(map[ID]Record))
		}
		if before.exists {
			object.PutRecord(before.id, before.record.Clone())
		} else {
			object.DeleteRecord(before.id)
		}
		j.org.Objects[before.object] = object
	}
	// Remove inserts after restoring updates so outer rollback cannot resurrect them.
	for i := len(j.inserted) - 1; i >= mark.inserted; i-- {
		key := j.inserted[i]
		touchedObjects[key.object] = true
		object := j.org.Objects[key.object]
		if object.Records != nil {
			object.DeleteRecord(key.id)
			j.org.Objects[key.object] = object
		}
	}
	for i := len(j.sequences) - 1; i >= mark.sequences; i-- {
		before := j.sequences[i]
		if object, ok := j.org.Objects[before.object]; ok && object.OccupiedIDSequence != before.occupied {
			object.OccupiedIDSequence = before.occupied
			j.org.Objects[before.object] = object
		}
		if j.org.IDSequences == nil {
			j.org.IDSequences = make(map[string]uint64)
		}
		if before.exists {
			j.org.IDSequences[before.object] = before.value
		} else {
			delete(j.org.IDSequences, before.object)
		}
	}
	j.DiscardSince(mark)
	for objectName := range touchedObjects {
		RebuildObjectIndexes(j.org, objectName)
	}
	return nil
}

// DiscardSince releases a journal span after a complete snapshot has already
// restored its changes. Earlier marks retain their original before-images.
func (j *IsolationJournal) DiscardSince(mark IsolationMark) {
	mark = j.clamp(mark)
	// Journals can outlive a method through the worker pool. Release truncated
	// before-images and keys while preserving any outer rollback point.
	clear(j.inserted[mark.inserted:])
	clear(j.updated[mark.updated:])
	clear(j.sequences[mark.sequences:])
	j.inserted = j.inserted[:mark.inserted]
	j.updated = j.updated[:mark.updated]
	j.sequences = j.sequences[:mark.sequences]
	j.recordingMark = mark
	j.insertedKeys = nil
	j.updatedKeys = nil
}

func (j *IsolationJournal) recordBeforeRecorded(object string, id ID) bool {
	if j.updatedKeys == nil && len(j.updated)-j.recordingMark.updated >= journalIndexThreshold {
		j.updatedKeys = make(map[journalRecordKey]struct{}, len(j.updated)-j.recordingMark.updated)
		for _, before := range j.updated[j.recordingMark.updated:] {
			j.updatedKeys[journalRecordKey{object: before.object, id: before.id}] = struct{}{}
		}
	}
	if j.updatedKeys != nil {
		_, ok := j.updatedKeys[journalRecordKey{object: object, id: id}]
		return ok
	}
	for i := len(j.updated) - 1; i >= j.recordingMark.updated; i-- {
		before := j.updated[i]
		if before.object == object && before.id == id {
			return true
		}
	}
	return false
}

func (j *IsolationJournal) recordInsertRecorded(object string, id ID) bool {
	if j.insertedKeys == nil && len(j.inserted)-j.recordingMark.inserted >= journalIndexThreshold {
		j.insertedKeys = make(map[journalRecordKey]struct{}, len(j.inserted)-j.recordingMark.inserted)
		for _, inserted := range j.inserted[j.recordingMark.inserted:] {
			j.insertedKeys[inserted] = struct{}{}
		}
	}
	if j.insertedKeys != nil {
		_, ok := j.insertedKeys[journalRecordKey{object: object, id: id}]
		return ok
	}
	for i := len(j.inserted) - 1; i >= j.recordingMark.inserted; i-- {
		inserted := j.inserted[i]
		if inserted.object == object && inserted.id == id {
			return true
		}
	}
	return false
}

func (j *IsolationJournal) sequenceRecordedSinceMark(object string) bool {
	for i := len(j.sequences) - 1; i >= j.recordingMark.sequences; i-- {
		if j.sequences[i].object == object {
			return true
		}
	}
	return false
}

// HasIndependentWrites reports writes retained across publisher rollback.
func (j *IsolationJournal) HasIndependentWrites() bool {
	return j != nil && len(j.independentWrites) != 0
}

// RequireProjection supplies a generated lookup target without copying
// the publisher's changes to the live row.
func (j *IsolationJournal) RequireProjection(row Record) {
	if j.parent == nil {
		return
	}
	if j.projections == nil {
		j.projections = make(map[journalRecordKey]Record)
	}
	j.projections[journalRecordKey{row.Object, row.ID}] = row
}

// ApplyIndependent copies a subscriber's writes to a staged copy of the
// last commit. The publisher may have changed other fields on the same row.
// If a lookup needs an uncommitted parent, discard this staged copy and
// save the whole subscriber with its publisher.
func (j *IsolationJournal) ApplyIndependent(base *OrgState) bool {
	touched := make(map[string]bool)
	apply := func(key journalRecordKey, before *Record) {
		name, id := key.object, key.id
		source := j.org.Objects[name]
		after, present := source.Records[id]
		if !touched[name] {
			if _, ok := base.Objects[name]; !ok {
				base.Objects[name] = ObjectState{Definition: source.Definition}
			}
			EnsureMutableObjectRecords(base, name)
			touched[name] = true
		}
		object := base.Objects[name]
		if before != nil {
			original, exists := object.Records[id]
			if !exists {
				// A row created by the publisher cannot commit independently.
				return
			}
			if present {
				after = retainSubscriberFields(original, *before, after)
			}
		} else if present {
			after = after.Clone()
		}
		if present {
			object.PutRecord(id, after)
		} else {
			object.DeleteRecord(id)
		}
		object.SetPurgedID(id, source.PurgedIDs[IDIdentityKey(id)])
		base.Objects[name] = object
		if name == "AsyncApexJob" {
			base.SetLocalJob(id, j.org.LocalJob(id))
		}
	}
	seen := make(map[journalRecordKey]bool)
	for _, key := range j.inserted {
		apply(key, nil)
		seen[key] = true
	}
	for _, entry := range j.updated {
		key := journalRecordKey{entry.object, entry.id}
		if !seen[key] {
			apply(key, &entry.record)
			seen[key] = true
		}
	}
	// Check after all writes so a subscriber can create both endpoints.
	for key := range seen {
		record, ok := base.Objects[key.object].Records[key.id]
		if !ok || record.System.IsDeleted {
			continue
		}
		for name, field := range j.org.Objects[key.object].Definition.Fields {
			if field.Type != FieldReference || len(field.ReferenceTo) == 0 {
				continue
			}
			value, _ := record.GetField(name)
			id := referenceID(value)
			if id == "" {
				continue
			}
			target, found := liveTarget(*j.org, field.ReferenceTo, id)
			if !found {
				continue
			}
			if _, saved := liveTarget(*base, field.ReferenceTo, id); saved {
				continue
			}
			row, generated := j.projections[target]
			if !generated {
				return false
			}
			if _, ok := base.Objects[row.Object]; !ok {
				base.Objects[row.Object] = ObjectState{Definition: j.org.Objects[row.Object].Definition}
			}
			table, _ := EnsureMutableObjectRecords(base, row.Object)
			table.PutRecord(row.ID, row)
			base.Objects[row.Object] = *table
			touched[row.Object] = true
		}
	}
	for _, entry := range j.sequences {
		name := entry.object
		if n := j.org.IDSequences[name]; n > base.IDSequences[name] {
			if base.IDSequences == nil {
				base.IDSequences = make(map[string]uint64)
			}
			base.IDSequences[name] = n
		}
	}
	for name := range touched {
		RebuildObjectIndexes(base, name)
	}
	return true
}

func liveTarget(org OrgState, targets []string, id ID) (journalRecordKey, bool) {
	for _, name := range targets {
		if object, ok := resolveObjectName(org, name); ok {
			if key, row, found := LookupRecordByID(org.Objects[object].Records, id); found && !row.System.IsDeleted {
				return journalRecordKey{object, key}, true
			}
		}
	}
	return journalRecordKey{}, false
}

// JoinParent gives the publisher the subscriber's rollback entries.
// Independent writes by nested subscribers still survive.
func (j *IsolationJournal) JoinParent() {
	p := j.parent
	p.inserted = append(p.inserted, j.inserted...)
	p.updated = append(p.updated, j.updated...)
	p.sequences = append(p.sequences, j.sequences...)
	p.insertedKeys, p.updatedKeys = nil, nil
	j.inserted, j.updated, j.sequences = nil, nil, nil
}
