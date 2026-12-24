package storage

import (
	"fmt"
	"slices"
)

type IsolationJournal struct {
	org       *OrgState
	inserted  []journalRecordKey
	updated   []journalRecordBefore
	sequences []journalSequenceBefore
	// Independent subscribers keep their changes across a publisher rollback.
	// Only their affected object names are needed at the next phase boundary.
	independentWrites map[string]uint64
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
		for _, entry := range child.updated {
			j.independentWrites[entry.object]++
		}
		for object, writes := range child.independentWrites {
			j.independentWrites[object] += writes
		}
	}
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
