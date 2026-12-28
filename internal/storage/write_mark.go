package storage

import (
	"fmt"
	"maps"
	"reflect"
)

// OrgWriteMark remembers which records an org held, without copying them.
type OrgWriteMark struct {
	records    map[string]recordsMark
	sequences  map[string]uint64
	parameters []FeatureParameterMetadata
}

type recordsMark struct {
	token     RecordsToken
	tracked   bool
	purged    int
	occupied  uint64
	recordLen int
}

func (o ObjectState) recordsMark() recordsMark {
	token, tracked := o.RecordsToken()
	return recordsMark{token: token, tracked: tracked, purged: len(o.PurgedIDs), occupied: o.OccupiedIDSequence, recordLen: len(o.Records)}
}

// WriteMark returns a mark of the current records, counters and feature
// parameters of the org.
func (o OrgState) WriteMark() OrgWriteMark {
	mark := OrgWriteMark{records: make(map[string]recordsMark, len(o.Objects)), sequences: maps.Clone(o.IDSequences)}
	for name, object := range o.Objects {
		mark.records[name] = object.recordsMark()
	}
	mark.parameters = append(mark.parameters, o.Metadata.FeatureParameters...)
	return mark
}

// Unchanged reports whether the org is known to hold what it held then. It
// answers no when the records of an object are not tracked. The limits of
// RecordsToken apply.
func (mark OrgWriteMark) Unchanged(o OrgState) bool {
	if !maps.Equal(mark.sequences, o.IDSequences) || len(mark.parameters) != len(o.Metadata.FeatureParameters) ||
		len(mark.parameters) != 0 && !reflect.DeepEqual(mark.parameters, o.Metadata.FeatureParameters) {
		return false
	}
	for name, object := range o.Objects {
		before, existed := mark.records[name]
		now := object.recordsMark()
		if !existed {
			// A standard object is added on first use, without records.
			if now.recordLen != 0 || now.purged != 0 {
				return false
			}
			continue
		}
		if now != before || !now.tracked && object.Records != nil {
			return false
		}
	}
	for name := range mark.records {
		if _, exists := o.Objects[name]; !exists {
			return false
		}
	}
	return true
}

// UnsavedRecords holds live page edits until the next full save.
type UnsavedRecords map[string]map[ID]bool

// NoteChanges compares only tables detached from the page's snapshot.
func (dirty *UnsavedRecords) NoteChanges(before, after OrgState) {
	for name, next := range after.Objects {
		old := before.Objects[name]
		if old.sharesRecordsWith(next) {
			continue
		}
		for id, row := range next.Records {
			if prior, ok := old.Records[id]; ok && sqliteRecordEqual(prior, row) {
				continue
			}
			if *dirty == nil {
				*dirty = make(UnsavedRecords)
			}
			if (*dirty)[name] == nil {
				(*dirty)[name] = make(map[ID]bool)
			}
			(*dirty)[name][IDIdentityKey(id)] = true
		}
	}
}

func unsavedRecordError(name string) error {
	return fmt.Errorf("cannot save changes that use an unsaved %s record from a page or Lightning component. Save the page changes first or restart the server to discard them", name)
}
