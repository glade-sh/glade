package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// duplicateCandidateIndex belongs to a single operation. It stores only
// candidate keys, not scorer verdicts or access decisions. Before each use it
// rereads the indexed field on every live record: record tokens alone do not
// cover in-place changes to shared Fields maps.
type duplicateCandidateIndex struct {
	fields   map[duplicateIndexFieldKey]*duplicateIndexedField
	selected []storage.ID
}

type duplicateIndexFieldKey struct {
	object  string
	field   string
	nameKey bool
}

type duplicateIndexedField struct {
	lastNames map[string]duplicateLastNameKey
	entries   map[storage.ID]duplicateIndexedValue
	groups    map[string]map[storage.ID]struct{}
	unknown   map[storage.ID]struct{}
	disabled  bool
}

type duplicateLastNameKey struct {
	key    string
	usable bool
}

type duplicateIndexedValue struct {
	raw     string
	key     string
	indexed bool
}

// DuplicateMatchScan reuses candidate keys during one host operation. Its
// callbacks must not mutate the records being scanned. Access decisions and
// scores are evaluated afresh for every call. A scan is not concurrent-safe.
type DuplicateMatchScan struct {
	index duplicateCandidateIndex
	calls int
	busy  bool
}

// Find evaluates the same rule as FindDuplicateMatchesAmong. The first call
// scans directly so a single-record operation does not build an index.
func (scan *DuplicateMatchScan) Find(org *storage.OrgState, rule storage.DuplicateRule, record storage.Record, exclude func(storage.ID) bool, access func(storage.Record) (bool, bool), among map[storage.ID]storage.Record) (DuplicateResult, bool) {
	if scan.busy {
		return findDuplicateMatchesAmong(org, rule, record, exclude, access, among, nil)
	}
	scan.busy = true
	defer func() { scan.busy = false }()
	var index *duplicateCandidateIndex
	if among == nil {
		scan.calls++
		if scan.calls > 1 {
			index = &scan.index
		}
	}
	return findDuplicateMatchesAmong(org, rule, record, exclude, access, among, index)
}

// readIndexedDuplicateCandidates uses the necessary key in fuzzyLastName or
// asks the existing scorer about each distinct value of another required term.
// Values that are not directly readable as nonblank strings always reach the
// normal scorer. Candidate membership is checked against current rows.
func (index *duplicateCandidateIndex) readIndexedDuplicateCandidates(object string, prepared *preparedCustomMatch, term int, nameKey bool, records map[storage.ID]storage.Record) []storage.ID {
	if index.fields == nil {
		index.fields = make(map[duplicateIndexFieldKey]*duplicateIndexedField)
	}
	item := prepared.items[term]
	field := item.field
	fieldKey := duplicateIndexFieldKey{object: object, field: field, nameKey: nameKey}
	indexed := index.fields[fieldKey]
	if indexed == nil {
		// A value index over more distinct values than the scan is worth would
		// be built only to be dropped; count them first, without building it.
		if !nameKey && !duplicateValueIndexFits(records, field) {
			index.fields[fieldKey] = &duplicateIndexedField{disabled: true}
			return nil
		}
		indexed = &duplicateIndexedField{}
		if nameKey {
			indexed.lastNames = make(map[string]duplicateLastNameKey)
		} else {
			indexed.entries = make(map[storage.ID]duplicateIndexedValue)
			indexed.groups = make(map[string]map[storage.ID]struct{})
			indexed.unknown = make(map[storage.ID]struct{})
		}
		index.fields[fieldKey] = indexed
	}
	if indexed.disabled {
		return nil
	}
	if nameKey {
		return index.readLastNameCandidates(indexed, item, records)
	}
	for id, record := range records {
		// The normal scan sorts by Record.ID. A malformed map can contain
		// repeated or missing Record IDs under different keys, for which that
		// sort does not define an order. Leave those maps on the scan path.
		if record.ID != id {
			indexed.disabled = true
			indexed.entries = nil
			indexed.groups = nil
			indexed.unknown = nil
			return nil
		}
		value, ok := record.Fields[field]
		usable := ok && value.Kind == storage.ValueString && strings.TrimSpace(value.String) != ""
		previous, exists := indexed.entries[id]
		if exists && previous.indexed == usable && (!usable || previous.raw == value.String) {
			continue
		}
		if exists {
			if previous.indexed {
				group := indexed.groups[previous.key]
				delete(group, id)
				if len(group) == 0 {
					delete(indexed.groups, previous.key)
				}
			} else {
				delete(indexed.unknown, id)
			}
		}
		current := duplicateIndexedValue{indexed: usable}
		if usable {
			current.raw = value.String
			current.key = value.String
			group := indexed.groups[current.key]
			if group == nil {
				// Highly distinct values make a per-value index more expensive
				// than the existing scan; keep that scan for this operation.
				if len(indexed.groups) >= maxDuplicateTermMemoValues {
					indexed.disabled = true
					indexed.entries = nil
					indexed.groups = nil
					indexed.unknown = nil
					return nil
				}
				group = make(map[storage.ID]struct{})
				indexed.groups[current.key] = group
			}
			group[id] = struct{}{}
		} else {
			indexed.unknown[id] = struct{}{}
		}
		indexed.entries[id] = current
	}
	if index.selected == nil {
		index.selected = make([]storage.ID, 0)
	}
	selected := index.selected[:0]
	appendLive := func(ids map[storage.ID]struct{}) {
		for id := range ids {
			if _, ok := records[id]; ok {
				selected = append(selected, id)
			} else {
				delete(ids, id)
				delete(indexed.entries, id)
			}
		}
	}
	for value, ids := range indexed.groups {
		sample := storage.Record{Fields: map[string]storage.Value{field: storage.StringValue(value)}}
		if matches, _ := prepared.verdict(term, sample); matches {
			appendLive(ids)
		}
	}
	appendLive(indexed.unknown)
	index.selected = selected
	return selected
}

// readLastNameCandidates indexes the normalized key by raw field text. A
// repeated value shares its normalization, even across record map replacements.
// Read current rows to catch mutations to shared Fields maps and fill the same
// candidate buffer on each lookup.
func (index *duplicateCandidateIndex) readLastNameCandidates(indexed *duplicateIndexedField, item preparedCustomItem, records map[storage.ID]storage.Record) []storage.ID {
	wanted := indexed.lastNameKey(item.text, len(records)).key
	selected := index.selected[:0]
	if selected == nil {
		selected = make([]storage.ID, 0)
	}
	for id, record := range records {
		if id != record.ID {
			indexed.disabled = true
			indexed.lastNames = nil
			return nil
		}
		value, ok := record.Fields[item.field]
		if ok && value.Kind == storage.ValueString {
			key := indexed.lastNameKey(value.String, len(records))
			if key.usable && key.key != wanted {
				continue
			}
		}
		selected = append(selected, id)
	}
	index.selected = selected
	return selected
}

func (indexed *duplicateIndexedField) lastNameKey(raw string, limit int) duplicateLastNameKey {
	if key, ok := indexed.lastNames[raw]; ok {
		return key
	}
	text := strings.TrimSpace(raw)
	key := duplicateLastNameKey{usable: text != ""}
	if key.usable {
		key.key = lastNameWordKey(foldText(capFuzzyInput(text)))
	}
	// Keep the memo bounded even when a scan outlives the record map.
	if len(indexed.lastNames) < limit {
		indexed.lastNames[raw] = key
	}
	return key
}

// duplicateValueIndexFits reports whether a value index over the field would
// stay enabled: every map key equals its Record.ID and the usable values take
// at most maxDuplicateTermMemoValues groups. Those are the two conditions under
// which readIndexedDuplicateCandidates disables a value index while building it.
func duplicateValueIndexFits(records map[storage.ID]storage.Record, field string) bool {
	var distinct map[string]struct{}
	for id, record := range records {
		if record.ID != id {
			return false
		}
		value, ok := record.Fields[field]
		if !ok || value.Kind != storage.ValueString || strings.TrimSpace(value.String) == "" {
			continue
		}
		if distinct == nil {
			distinct = make(map[string]struct{}, maxDuplicateTermMemoValues+1)
		}
		distinct[value.String] = struct{}{}
		if len(distinct) > maxDuplicateTermMemoValues {
			return false
		}
	}
	return true
}
