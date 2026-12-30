package dml

import (
	"cmp"
	"maps"
	"math/big"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/storage"
)

var summaryCandidateBuilds atomic.Uint64

// BeginSummaryHold freezes the roll-up values of the parents these child
// records belong to, before the statement changes any child. Reads of those
// roll-ups return the frozen values until ReleaseSummaryHold. Records may lack
// the foreign key (a delete names only an Id), so the stored copies count too.
func (e *Engine) BeginSummaryHold(op string, records []storage.Record) {
	if e == nil || e.Org == nil || e.summaryHold != nil || len(records) == 0 {
		return
	}
	// Most statements touch an object with no roll-up over it. Decide that per
	// object name, once, before collecting any records.
	var relationsByObject map[string][]summaryRelation
	last, lastRelations := "", []summaryRelation(nil)
	for i, record := range records {
		if i == 0 || record.Object != last {
			canonical, ok := storage.ResolveObjectName(*e.Org, record.Object)
			if !ok {
				canonical = record.Object
			}
			last, lastRelations = record.Object, e.summaryRelationsForChild(canonical)
			if len(lastRelations) > 0 {
				if relationsByObject == nil {
					relationsByObject = make(map[string][]summaryRelation)
				}
				relationsByObject[canonical] = lastRelations
			}
		}
	}
	if len(relationsByObject) == 0 {
		return
	}
	var hold *storage.SummaryHold
	var held []heldSummaryRelation
	for child, relations := range relationsByObject {
		var childRecords []storage.Record
		for _, record := range records {
			canonical, ok := storage.ResolveObjectName(*e.Org, record.Object)
			if !ok {
				canonical = record.Object
			}
			if canonical != child {
				continue
			}
			childRecords = append(childRecords, record)
			if record.ID != "" {
				if _, stored, ok := storage.LookupRecordByID(e.Org.Objects[child].Records, record.ID); ok {
					childRecords = append(childRecords, stored)
				}
			}
		}
		for _, relation := range relations {
			parentObject, ok := e.Org.Objects[relation.parentObject]
			if !ok {
				continue
			}
			parentIDs := canonicalSummaryParentIDs(parentObject.Records, summaryParentIDs(childRecords, relation.fkFieldName))
			values, ok := e.evaluateSummaryFieldBatch(relation, parentIDs)
			if !ok {
				continue
			}
			if hold == nil {
				hold = &storage.SummaryHold{Values: make(map[string]storage.Value), Live: make(map[string]storage.Value)}
			}
			own := heldSummaryRelation{relation: relation, parentIDs: parentIDs}
			if op != "insert" && op != "delete" {
				own.recount = e.recountedSummaryParents(relation, child, records)
			}
			held = append(held, own)
			e.holdSummaryValues(hold, relation, values)
		}
	}
	// A roll-up over held roll-ups lands after them, so it is held too.
	for i := 0; i < len(held); i++ {
		below := held[i].relation
		parents := e.Org.Objects[below.parentObject]
		for _, relation := range e.summaryRelationsForChild(below.parentObject) {
			if !slices.Contains(relation.inputs, below.parentField) {
				continue
			}
			if slices.ContainsFunc(held, func(h heldSummaryRelation) bool {
				return h.relation.parentObject == relation.parentObject && h.relation.parentField == relation.parentField
			}) {
				continue
			}
			var rows []storage.Record
			for id := range held[i].parentIDs {
				if _, stored, ok := storage.LookupRecordByID(parents.Records, id); ok {
					rows = append(rows, stored)
				}
			}
			parentIDs := canonicalSummaryParentIDs(e.Org.Objects[relation.parentObject].Records, summaryParentIDs(rows, relation.fkFieldName))
			values, ok := e.evaluateSummaryFieldBatch(relation, parentIDs)
			if !ok {
				continue
			}
			held = append(held, heldSummaryRelation{relation: relation, parentIDs: parentIDs, above: true, below: i})
			e.holdSummaryValues(hold, relation, values)
		}
	}
	if hold != nil {
		e.summaryHold = hold
		e.summaryHoldRelations = held
		e.Org.SummaryHolds = append(e.Org.SummaryHolds, hold)
	}
}

// holdSummaryValues freezes one roll-up of the parents in values.
func (e *Engine) holdSummaryValues(hold *storage.SummaryHold, relation summaryRelation, values map[storage.ID]storage.Value) {
	if relation.field.Type == storage.FieldSummary {
		hold.AddField(relation.parentObject, relation.parentField)
	}
	for id, value := range values {
		key := summaryHoldKey(relation.parentObject, id, relation.parentField)
		hold.Live[key] = value
		// An enclosing statement's contribution has not landed yet:
		// this statement starts from the enclosing statement's value.
		hold.Values[key] = e.outerHeldValue(key, value)
	}
}

// recountedSummaryParents names the parents whose COUNT and SUM a statement
// counts anew from the stored rows when it undeletes or moves a child. Other
// statements add their own change to the value.
//
// NATIVE nested_rollup/org.tsv undelete and move cases, @IsTest at 50.0, 62.0, 67.0 and 68.0
func (e *Engine) recountedSummaryParents(relation summaryRelation, child string, records []storage.Record) map[storage.ID]bool {
	var rows []storage.Record
	for _, record := range records {
		_, stored, ok := storage.LookupRecordByID(e.Org.Objects[child].Records, record.ID)
		if !ok {
			continue
		}
		parent, given := record.Fields[relation.fkFieldName]
		if stored.System.IsDeleted || given && !storage.IDsEqual(idFromStorageValue(parent), idFromStorageValue(stored.Fields[relation.fkFieldName])) {
			rows = append(rows, record, stored)
		}
	}
	if rows == nil {
		return nil
	}
	return canonicalSummaryParentIDs(e.Org.Objects[relation.parentObject].Records, summaryParentIDs(rows, relation.fkFieldName))
}

// SuspendSummaryHold takes the hold out of effect without ending it, and
// ResumeSummaryHold puts it back.
func (e *Engine) SuspendSummaryHold() {
	if e == nil || e.summaryHold == nil || e.summaryHoldSuspended || e.Org == nil {
		return
	}
	for i, hold := range e.Org.SummaryHolds {
		if hold == e.summaryHold {
			e.Org.SummaryHolds = append(e.Org.SummaryHolds[:i:i], e.Org.SummaryHolds[i+1:]...)
			e.summaryHoldSuspended = true
			return
		}
	}
}

func (e *Engine) ResumeSummaryHold() {
	if e == nil || e.summaryHold == nil || !e.summaryHoldSuspended || e.Org == nil {
		return
	}
	e.Org.SummaryHolds = append(e.Org.SummaryHolds, e.summaryHold)
	e.summaryHoldSuspended = false
}

// SummaryLanding holds the roll-ups of the parents that a statement changed as
// they were, until the before triggers of each parent object have run.
type SummaryLanding struct {
	engine *Engine
	hold   *storage.SummaryHold
	later  map[string]storage.Value
	names  map[string][]string
	// fields names the roll-ups that the statement can change, nil if it had no
	// hold.
	fields map[string][]string
	extra  []summaryLandingExtra
	// below holds the roll-ups of the rows whose triggers have run, as they were
	// before, by their keys.
	below map[string]landedSummary
	// changed names the roll-ups that the statement did change.
	changed map[string][]string
}

type landedSummary struct {
	storage.SummaryChange
	beforeRow storage.Record
}

// A row can enter or leave the filter when the lower total changes.
func (e *Engine) summaryIncludesChange(relation summaryRelation, object string, before, after storage.Record) bool {
	filters := newSummaryFilters(e.Org, e.Org.Objects[object].Definition, relation.field.SummaryFilterItems)
	return filters.match(before) || filters.match(after)
}

// BeginSummaryLanding starts the parent updates of a statement. Queries, and
// Trigger.old of each parent, still read the roll-ups without the statement's
// change; Trigger.new and the after triggers read them with it. The change of an
// enclosing statement shows in neither.
//
// NATIVE nested_rollup/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0
func (e *Engine) BeginSummaryLanding(updates []SummaryUpdate) *SummaryLanding {
	landing := &SummaryLanding{engine: e, hold: &storage.SummaryHold{Values: make(map[string]storage.Value), Landing: true}, names: make(map[string][]string), fields: e.summaryLandedFields, changed: e.summaryChanged}
	for _, update := range updates {
		row := summaryHoldKey(update.Object, update.After.ID, "")
		definition := e.Org.Objects[update.Object].Definition
		for name, value := range update.After.Fields {
			if definition.Fields[name].Type != storage.FieldSummary || landing.foreign(update.Object, name) {
				continue
			}
			key := row + strings.ToLower(name)
			before, landed := e.summaryLanded[key]
			if !landed {
				if before = update.Before.Fields[name]; summaryValuesEqual(before, value) {
					continue
				}
				before = e.outerHeldValue(key, e.storedSummaryValue(update.Before, name, definition.Fields[name]))
			}
			landing.names[row] = append(landing.names[row], name)
			landing.hold.Values[key] = before
			landing.hold.AddField(update.Object, name)
		}
	}
	e.summaryLanded, e.summaryLandedFields, e.summaryLandedAbove, e.summaryChanged = nil, nil, nil, nil
	e.Org.SummaryHolds = append(e.Org.SummaryHolds, landing.hold)
	return landing
}

// foreign reports whether a roll-up is not one that the statement changes. A
// nested statement can have changed it since.
func (l *SummaryLanding) foreign(object, field string) bool {
	object = strings.ToLower(object)
	return (l.fields != nil || l.changed != nil) && !slices.Contains(l.fields[object], field) && !slices.Contains(l.changed[object], field)
}

// OwnSummaryUpdates leaves out a parent over a parent when no roll-up below it
// changed, or only in rows that run their update triggers for an enclosing
// statement: their change lands when those triggers are through. A parent whose
// changes add up to nothing stays.
//
// NATIVE two_parent_rollup/org.tsv inAA methods, @IsTest at 50.0, 62.0, 67.0 and
// 68.0, and rollup_random/org.tsv c217 and c220 at 62.0 and 68.0
func (e *Engine) OwnSummaryUpdates(updates []SummaryUpdate) []SummaryUpdate {
	was := func(update SummaryUpdate, name string) storage.Value {
		if before, landed := e.summaryLanded[summaryHoldKey(update.Object, update.After.ID, name)]; landed {
			return before
		}
		return e.storedSummaryValue(update.Before, name, e.Org.Objects[update.Object].Definition.Fields[name])
	}
	changed := func(update SummaryUpdate, name string) bool {
		key := summaryHoldKey(update.Object, update.After.ID, name)
		return !sameSummaryValue(was(update, name), e.outerHeldValue(key, e.storedSummaryValue(update.After, name, e.Org.Objects[update.Object].Definition.Fields[name])))
	}
	// A parent over a row that lands more than this statement changed.
	all := slices.Clone(updates)
	for _, below := range updates {
		for _, relation := range e.summaryRelationsForChild(below.Object) {
			_, name := splitSummaryQualifiedField(relation.field.SummarizedField)
			resolved, ok := storage.ResolveFieldName(e.Org.Objects[below.Object].Definition, e.Org.Namespace, name)
			if !ok || relation.field.Type != storage.FieldSummary || e.Org.Objects[below.Object].Definition.Fields[resolved].Type != storage.FieldSummary || !changed(below, resolved) {
				continue
			}
			if !e.summaryIncludesChange(relation, below.Object, below.Before, below.After) {
				continue
			}
			_, stored, ok := storage.LookupRecordByID(e.Org.Objects[relation.parentObject].Records, idFromStorageValue(below.After.Fields[relation.fkFieldName]))
			if ok && stored.System.IsDeleted {
				continue
			}
			if op := strings.ToLower(relation.field.SummaryOperation); ok && (op == "min" || op == "max") && !sameSummaryValue(was(below, resolved), e.storedSummaryValue(stored, relation.parentField, relation.field)) {
				// Only a row that held the MIN or MAX updates the parent over it.
				continue
			}
			if ok && !slices.ContainsFunc(all, func(update SummaryUpdate) bool {
				return update.Object == relation.parentObject && update.After.ID == stored.ID
			}) {
				all = append(all, SummaryUpdate{Object: relation.parentObject, Before: stored.Clone(), After: stored.Clone(), from: below.from})
			}
		}
	}
	if len(all) != len(updates) {
		sortSummaryParents(all, e.summaryObjects)
	}
	return slices.DeleteFunc(all, func(update SummaryUpdate) bool {
		if !e.summaryLandedAbove[summaryHoldKey(update.Object, update.After.ID, "")] {
			return false
		}
		for name, field := range e.Org.Objects[update.Object].Definition.Fields {
			if _, landed := e.summaryLanded[summaryHoldKey(update.Object, update.After.ID, name)]; landed && field.Type == storage.FieldSummary && changed(update, name) {
				return false
			}
		}
		for _, below := range updates {
			for _, relation := range e.summaryRelationsForChild(below.Object) {
				if relation.parentObject != update.Object || !storage.IDsEqual(idFromStorageValue(below.After.Fields[relation.fkFieldName]), update.After.ID) || e.summaryBusy(summaryHoldKey(below.Object, below.After.ID, ""), len(e.Org.SummaryHolds)-1) {
					continue
				}
				if slices.ContainsFunc(relation.inputs, func(name string) bool { return changed(below, name) }) &&
					e.summaryIncludesChange(relation, below.Object, below.Before, below.After) {
					return false
				}
			}
		}
		return true
	})
}

// A pending field belongs to an existing update, even when its value
// until the next phase is null. NATIVE rollup_unchanged/org.tsv N_rows.
func (l *SummaryLanding) pending(key string) bool {
	_, here := l.hold.Values[key]
	_, later := l.later[key]
	return here || later
}

// Start marks the rows of a group as busy: their after triggers run. What a
// nested statement changes in them reaches the parents over them only at Finish.
func (l *SummaryLanding) Start(group []SummaryUpdate) {
	if len(group) == 0 {
		return
	}
	e := l.engine
	rows := make([]storage.Record, 0, len(group))
	l.hold.Busy = make(map[string]bool, len(group))
	for _, update := range group {
		rows = append(rows, update.After)
		l.hold.Busy[summaryHoldKey(update.Object, update.After.ID, "")] = true
	}
	definition := e.Org.Objects[group[0].Object].Definition
	if l.below == nil {
		l.below = make(map[string]landedSummary)
	}
	for _, update := range group {
		for name, field := range definition.Fields {
			if field.Type == storage.FieldSummary {
				l.below[summaryHoldKey(update.Object, update.After.ID, name)] = landedSummary{
					SummaryChange: storage.SummaryChange{Object: update.Object, ID: update.After.ID, Field: name, Before: e.storedSummaryValue(update.Before, name, field)},
					beforeRow:     update.Before,
				}
			}
		}
	}
	for _, relation := range e.summaryRelationsForChild(group[0].Object) {
		if !relation.readsSummary(definition) {
			continue
		}
		parents := e.Org.Objects[relation.parentObject].Records
		for id := range canonicalSummaryParentIDs(parents, summaryParentIDs(rows, relation.fkFieldName)) {
			row := summaryHoldKey(relation.parentObject, id, "")
			key := row + strings.ToLower(relation.parentField)
			_, stored, ok := storage.LookupRecordByID(parents, id)
			if !ok || l.pending(key) {
				continue
			}
			l.hold.Values[key] = e.outerHeldValue(key, e.storedSummaryValue(stored, relation.parentField, relation.field))
			l.hold.AddField(relation.parentObject, relation.parentField)
			l.extra = append(l.extra, summaryLandingExtra{object: relation.parentObject, id: id, row: row, name: relation.parentField})
		}
	}
}

func (r summaryRelation) readsSummary(definition storage.ObjectDefinition) bool {
	return r.field.Type == storage.FieldSummary && slices.ContainsFunc(r.inputs, func(name string) bool {
		return definition.Fields[name].Type == storage.FieldSummary
	})
}

// BusySummaryRows starts a landing for rows that an ordinary update is about to
// give to its after triggers, if a roll-up over them sums one of theirs. What a
// nested statement changes in them reaches the parents over them afterwards.
//
// NATIVE rollup_random/org.tsv, a nested update of the parent around a nested
// statement on its children, @IsTest at 62.0 and 68.0
func (e *Engine) BusySummaryRows(objectName string, records []storage.Record) *SummaryLanding {
	definition := e.Org.Objects[objectName].Definition
	if !slices.ContainsFunc(e.summaryRelationsForChild(objectName), func(relation summaryRelation) bool {
		return relation.readsSummary(definition)
	}) {
		return nil
	}
	landing := &SummaryLanding{engine: e, hold: &storage.SummaryHold{Values: make(map[string]storage.Value), Landing: true}, names: make(map[string][]string)}
	e.Org.SummaryHolds = append(e.Org.SummaryHolds, landing.hold)
	group := make([]SummaryUpdate, 0, len(records))
	for _, record := range records {
		group = append(group, SummaryUpdate{Object: objectName, Before: record, After: record})
	}
	landing.Start(group)
	return landing
}

// Idle reports whether a parent over the rows whose triggers have run has
// nothing to land: neither its roll-ups nor the ones below it changed.
//
// NATIVE rollup_random/org.tsv, a nested statement that takes the change of the
// enclosing one back, @IsTest at 62.0 and 68.0
func (l *SummaryLanding) Idle(update SummaryUpdate) bool {
	e, over := l.engine, false
	for name, field := range e.Org.Objects[update.Object].Definition.Fields {
		if field.Type == storage.FieldSummary && !sameSummaryValue(e.storedSummaryValue(update.Before, name, field), e.storedSummaryValue(update.After, name, field)) {
			return false
		}
	}
	for key, change := range l.below {
		definition := e.Org.Objects[change.Object].Definition
		_, stored, ok := storage.LookupRecordByID(e.Org.Objects[change.Object].Records, change.ID)
		for _, relation := range e.summaryRelationsForChild(change.Object) {
			if !ok || relation.parentObject != update.Object || !storage.IDsEqual(idFromStorageValue(stored.Fields[relation.fkFieldName]), update.After.ID) {
				continue
			}
			if !slices.Contains(relation.inputs, change.Field) {
				continue
			}
			over = true
			if !e.summaryIncludesChange(relation, change.Object, change.beforeRow, stored) {
				continue
			}
			if !sameSummaryValue(change.Before, e.outerHeldValue(key, e.storedSummaryValue(stored, change.Field, definition.Fields[change.Field]))) {
				return false
			}
		}
	}
	return over
}

// ParentEdits carries before-save edits to the next parent. Its old totals
// remain visible until its own turn, even if it was already in the queue.
func (l *SummaryLanding) ParentEdits(group []SummaryUpdate) {
	if len(group) == 0 {
		return
	}
	e, object := l.engine, group[0].Object
	if len(e.summaryRelationsForChild(object)) == 0 {
		return
	}
	var rows []storage.Record
	state := e.Org.Objects[object]
	for _, update := range group {
		_, stored, ok := storage.LookupRecordByID(state.Records, update.After.ID)
		if !ok || stored.System.IsDeleted {
			continue
		}
		for name, field := range state.Definition.Fields {
			if field.Type == storage.FieldSummary || field.Type == storage.FieldCalculated || field.Formula != "" {
				continue
			}
			if !storage.ValuesEqual(update.After.Fields[name], stored.Fields[name]) {
				rows = append(rows, update.After, stored)
				break
			}
		}
	}
	if len(rows) == 0 {
		return
	}
	// Use a separate queue. A grouped upsert may still have other rows pending.
	edits := Engine{Org: e.Org, SummaryByChild: e.SummaryByChild, IsolationJournal: e.IsolationJournal}
	edits.recalculateSummaryFieldsForChildren(object, rows...)
	for _, update := range edits.TakeSummaryUpdates() {
		row := summaryHoldKey(update.Object, update.After.ID, "")
		for _, name := range update.changed {
			key := row + strings.ToLower(name)
			if l.pending(key) {
				continue
			}
			field := e.Org.Objects[update.Object].Definition.Fields[name]
			l.hold.Values[key] = e.outerHeldValue(key, e.storedSummaryValue(update.Before, name, field))
			l.hold.AddField(update.Object, name)
			l.extra = append(l.extra, summaryLandingExtra{object: update.Object, id: update.After.ID, row: row, name: name})
		}
	}
}

// Finish ends Start. It returns the parents over the rows that nested
// statements changed and that this statement did not have to update itself.
func (l *SummaryLanding) Finish() []SummaryUpdate {
	e, extra := l.engine, l.extra
	l.hold.Busy, l.extra = nil, nil
	var updates []SummaryUpdate
	for _, x := range extra {
		key := x.row + strings.ToLower(x.name)
		before := l.hold.Values[key]
		_, stored, ok := storage.LookupRecordByID(e.Org.Objects[x.object].Records, x.id)
		delete(l.hold.Values, key)
		if !ok || summaryValuesEqual(before, e.outerHeldValue(key, e.storedSummaryValue(stored, x.name, e.Org.Objects[x.object].Definition.Fields[x.name]))) {
			continue
		}
		l.hold.Values[key] = before
		l.names[x.row] = append(l.names[x.row], x.name)
		if !slices.ContainsFunc(updates, func(update SummaryUpdate) bool { return update.Object == x.object && update.After.ID == stored.ID }) {
			updates = append(updates, SummaryUpdate{Object: x.object, Before: stored.Clone(), After: stored.Clone()})
		}
	}
	sortSummaryParents(updates, e.summaryObjects)
	return updates
}

type summaryLandingExtra struct {
	object    string
	id        storage.ID
	row, name string
}

// Show gives an update the roll-ups that its triggers read, as they are when
// the parent's turn comes.
func (l *SummaryLanding) Show(update *SummaryUpdate) {
	e := l.engine
	if update.Before.Fields == nil || update.After.Fields == nil {
		return
	}
	_, stored, ok := storage.LookupRecordByID(e.Org.Objects[update.Object].Records, update.After.ID)
	row := summaryHoldKey(update.Object, update.After.ID, "")
	for name, field := range e.Org.Objects[update.Object].Definition.Fields {
		if value, in := stored.Fields[name]; ok && in && field.Type == storage.FieldSummary && l.foreign(update.Object, name) && !slices.Contains(l.names[row], name) {
			update.Before.Fields[name], update.After.Fields[name] = value, value
		}
	}
	ShowHeldSummaries(e.Org, update.Object, &update.Before)
	for _, name := range l.names[row] {
		if value, in := stored.Fields[name]; ok && in {
			update.After.Fields[name] = value
		}
	}
	l.Remove()
	ShowHeldSummaries(e.Org, update.Object, &update.After)
	e.Org.SummaryHolds = append(e.Org.SummaryHolds, l.hold)
	if e.summaryHold != nil {
		e.renderSummaryUpdate(update)
	}
}

// Land ends the old values of a parent update: its before triggers have run.
func (l *SummaryLanding) Land(update SummaryUpdate) {
	row := summaryHoldKey(update.Object, update.After.ID, "")
	for _, name := range l.names[row] {
		delete(l.hold.Values, row+strings.ToLower(name))
	}
}

// Changed reports whether a stored parent still has another roll-up than before
// the statement. A parent over a refused one can have lost its change, or have
// one only since then, which it shows from now on.
func (l *SummaryLanding) Changed(before storage.Record) bool {
	e, changed := l.engine, false
	_, stored, ok := storage.LookupRecordByID(e.Org.Objects[before.Object].Records, before.ID)
	if !ok {
		return false
	}
	row := summaryHoldKey(before.Object, before.ID, "")
	for name, field := range e.Org.Objects[before.Object].Definition.Fields {
		if field.Type != storage.FieldSummary || l.foreign(before.Object, name) {
			continue
		}
		old := e.storedSummaryValue(before, name, field)
		if sameSummaryValue(old, e.storedSummaryValue(stored, name, field)) {
			continue
		}
		changed = true
		if !slices.Contains(l.names[row], name) {
			key := row + strings.ToLower(name)
			l.names[row] = append(slices.Clone(l.names[row]), name)
			l.hold.Values[key] = e.outerHeldValue(key, old)
			l.hold.AddField(before.Object, name)
		}
	}
	return changed
}

// Mark returns a function that takes the landing back to where it is now, for
// another run of its parents.
func (l *SummaryLanding) Mark() func() {
	values, names, below := maps.Clone(l.hold.Values), maps.Clone(l.names), maps.Clone(l.below)
	return func() {
		l.hold.Values, l.names, l.below = maps.Clone(values), maps.Clone(names), maps.Clone(below)
		l.hold.Busy, l.extra = nil, nil
	}
}

// Remove ends the landing. It is safe to call again, and after a rollback
// replaced the org.
func (l *SummaryLanding) Remove() {
	org := l.engine.Org
	if i := slices.Index(org.SummaryHolds, l.hold); i >= 0 {
		org.SummaryHolds = append(org.SummaryHolds[:i:i], org.SummaryHolds[i+1:]...)
	}
}

// ShowHeldSummaries gives a parent record the roll-ups that queries read now.
func ShowHeldSummaries(org *storage.OrgState, object string, record *storage.Record) {
	if org == nil || record.ID == "" {
		return
	}
	var row string
	var seen map[string]bool
	cloned := false
	for i := len(org.SummaryHolds) - 1; i >= 0; i-- {
		hold := org.SummaryHolds[i]
		for _, name := range hold.Fields[strings.ToLower(object)] {
			if row == "" {
				row, seen = summaryHoldKey(object, record.ID, ""), make(map[string]bool)
			}
			key := row + strings.ToLower(name)
			value, in := hold.Values[key]
			if seen[key] || !in && !hold.Dropped[key] {
				continue
			}
			if !cloned && in {
				cloned = true
				// The caller's record can share its fields with the stored row.
				if record.Fields = maps.Clone(record.Fields); record.Fields == nil {
					record.Fields = make(map[string]storage.Value)
				}
			}
			seen[key] = true
			if in {
				record.Fields[name] = value
			}
		}
	}
}

// LandSummaryHold adds the stored children's own contribution to the held COUNT
// and SUM values, for a group of an upsert whose change has landed before the
// next group's triggers run. A MIN or MAX hold drops to the live value.
func (e *Engine) LandSummaryHold(records []storage.Record) {
	if e == nil || e.Org == nil || e.summaryHold == nil {
		return
	}
	e.keepLandedSummaries(maps.Clone(e.summaryHold.Values))
	defer e.landSummariesAbove()
	for _, record := range records {
		child, ok := storage.ResolveObjectName(*e.Org, record.Object)
		if !ok {
			child = record.Object
		}
		state := e.Org.Objects[child]
		_, stored, found := storage.LookupRecordByID(state.Records, record.ID)
		if !found || stored.System.IsDeleted {
			continue
		}
		for _, relation := range e.summaryRelationsForChild(child) {
			parentIDs := canonicalSummaryParentIDs(e.Org.Objects[relation.parentObject].Records, summaryParentIDs([]storage.Record{stored}, relation.fkFieldName))
			if !summaryFiltersMatch(e.Org, state.Definition, stored, relation.field.SummaryFilterItems) {
				continue
			}
			op := strings.ToLower(strings.TrimSpace(relation.field.SummaryOperation))
			var contribution storage.Value
			switch op {
			case "count":
				contribution = storage.IntegerValue(1)
			case "sum":
				_, fieldName := splitSummaryQualifiedField(relation.field.SummarizedField)
				resolved, ok := storage.ResolveFieldName(state.Definition, e.Org.Namespace, fieldName)
				if !ok {
					continue
				}
				value, ok := newSummaryAmount(e.Org, state.Definition, resolved).of(stored)
				if !ok {
					continue
				}
				contribution = value
			case "max", "min":
				// A landed insert can only raise a MAX or lower a MIN
				// (review_round6 m_none: the held MAX stays 10 when the
				// inserted 7 lands).
				_, fieldName := splitSummaryQualifiedField(relation.field.SummarizedField)
				resolved, ok := storage.ResolveFieldName(state.Definition, e.Org.Namespace, fieldName)
				value, vok := newSummaryAmount(e.Org, state.Definition, resolved).of(stored)
				for id := range parentIDs {
					key := summaryHoldKey(relation.parentObject, id, relation.parentField)
					current, in := e.summaryHold.Values[key]
					if !in {
						continue
					}
					c, ok1 := summaryNumericRat(current)
					v, ok2 := summaryNumericRat(value)
					if !ok || !vok || !ok1 || !ok2 || current.Kind == storage.ValueNull {
						e.summaryHold.Drop(key)
						continue
					}
					if (op == "max" && v.Cmp(c) > 0) || (op == "min" && v.Cmp(c) < 0) {
						e.summaryHold.Values[key] = value
					}
				}
				continue
			default:
				for id := range parentIDs {
					e.summaryHold.Drop(summaryHoldKey(relation.parentObject, id, relation.parentField))
				}
				continue
			}
			for id := range parentIDs {
				key := summaryHoldKey(relation.parentObject, id, relation.parentField)
				current, in := e.summaryHold.Values[key]
				if !in {
					continue
				}
				if next, good := addSummaryDelta(current, storage.IntegerValue(0), contribution); good {
					e.summaryHold.Values[key] = next
				} else {
					e.summaryHold.Drop(key)
				}
			}
		}
	}
}

// keepLandedSummaries remembers the held values for the parents' update triggers.
func (e *Engine) keepLandedSummaries(values map[string]storage.Value) {
	e.summaryLanded, e.summaryLandedFields = values, e.summaryHold.Fields
	if e.summaryLandedFields == nil {
		e.summaryLandedFields = map[string][]string{}
	}
	e.summaryLandedAbove = make(map[string]bool)
	for _, held := range e.summaryHoldRelations {
		for id := range held.parentIDs {
			row := summaryHoldKey(held.relation.parentObject, id, "")
			above, seen := e.summaryLandedAbove[row]
			e.summaryLandedAbove[row] = held.above && (above || !seen)
		}
	}
}

// landSummariesAbove adds what LandSummaryHold changed in a held roll-up to the
// SUM roll-ups over it. Other roll-ups over it drop to the live value.
func (e *Engine) landSummariesAbove() {
	for _, held := range e.summaryHoldRelations {
		if !held.above {
			continue
		}
		relation := held.relation
		for id := range held.parentIDs {
			key := summaryHoldKey(relation.parentObject, id, relation.parentField)
			value, good := e.summaryHold.Values[key]
			good = good && len(relation.field.SummaryFilterItems) == 0 && strings.EqualFold(strings.TrimSpace(relation.field.SummaryOperation), "sum")
			for _, belowKey := range e.summaryKeysBelow(held, id) {
				if e.summaryHold.Dropped[belowKey] {
					good = false
				}
				if good {
					value, good = addSummaryDelta(value, e.summaryLanded[belowKey], e.summaryHold.Values[belowKey])
				}
			}
			if good {
				e.summaryHold.Values[key] = value
			} else {
				e.summaryHold.Drop(key)
			}
		}
	}
}

// summaryKeysBelow names the held roll-ups that a roll-up of the parent id sums.
func (e *Engine) summaryKeysBelow(held heldSummaryRelation, id storage.ID) []string {
	below := e.summaryHoldRelations[held.below]
	var keys []string
	for row := range below.parentIDs {
		_, stored, _ := storage.LookupRecordByID(e.Org.Objects[below.relation.parentObject].Records, row)
		if storage.IDsEqual(idFromStorageValue(stored.Fields[held.relation.fkFieldName]), id) {
			keys = append(keys, summaryHoldKey(below.relation.parentObject, row, below.relation.parentField))
		}
	}
	for key, change := range e.summaryHold.Others {
		if change.Object != below.relation.parentObject || change.Field != below.relation.parentField || slices.Contains(keys, key) {
			continue
		}
		_, stored, _ := storage.LookupRecordByID(e.Org.Objects[change.Object].Records, change.ID)
		if storage.IDsEqual(idFromStorageValue(stored.Fields[held.relation.fkFieldName]), id) {
			keys = append(keys, key)
		}
	}
	return keys
}

// ReleaseSummaryHold ends the hold BeginSummaryHold started and lands the
// statement in the holds of the enclosing ones.
func (e *Engine) ReleaseSummaryHold() {
	if e == nil || e.summaryHold == nil {
		return
	}
	if e.Org != nil {
		e.keepLandedSummaries(e.summaryHold.Values)
		e.carrySummaryDeltaOut()
	}
	e.DropSummaryHold()
}

// DropSummaryHold ends the hold of a statement that does not land. It is safe to
// call again, and after a rollback replaced the org.
func (e *Engine) DropSummaryHold() {
	if e == nil || e.summaryHold == nil {
		return
	}
	if e.Org != nil {
		for i, hold := range e.Org.SummaryHolds {
			if hold == e.summaryHold {
				e.Org.SummaryHolds = append(e.Org.SummaryHolds[:i:i], e.Org.SummaryHolds[i+1:]...)
				break
			}
		}
	}
	e.summaryRendered = nil
	e.summaryRenderedOrder = nil
	e.summaryHold = nil
	e.summaryHoldRelations = nil
	e.summaryHoldSuspended = false
}

type heldSummaryRelation struct {
	relation  summaryRelation
	parentIDs map[storage.ID]bool
	// recount names the parents that recountedSummaryParents found.
	recount map[storage.ID]bool
	// above marks a roll-up over another held roll-up, the one at index below.
	above bool
	below int
}

type summaryContribution struct {
	row, total string
}

// outerHeldValue is the value an enclosing statement's hold keeps for the key,
// else the live value.
func (e *Engine) outerHeldValue(key string, live storage.Value) storage.Value {
	for i := len(e.Org.SummaryHolds) - 1; i >= 0; i-- {
		if e.Org.SummaryHolds[i].Dropped[key] {
			return live
		}
		if value, ok := e.Org.SummaryHolds[i].Values[key]; ok {
			return value
		}
	}
	return live
}

// carrySummaryDeltaOut adds what this statement changed in a roll-up to the
// enclosing statements' held values (native rollup nested rows: the inner
// statement's change lands, the enclosing statement's has not yet). MIN and MAX,
// and a parent that is counted anew, take the live value.
//
// NATIVE nested_rollup/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0
func (e *Engine) carrySummaryDeltaOut() {
	own := slices.Index(e.Org.SummaryHolds, e.summaryHold)
	if own <= 0 {
		return
	}
	busy := slices.ContainsFunc(e.Org.SummaryHolds, func(hold *storage.SummaryHold) bool { return len(hold.Busy) > 0 })
	landed := make(map[string]storage.Value)
	nows, evaluated := make(map[string]map[storage.ID]storage.Value), make(map[string]bool)
	for _, held := range e.summaryHoldRelations {
		now, ok := e.evaluateSummaryFieldBatch(held.relation, held.parentIDs)
		name := held.relation.parentObject + "\x00" + held.relation.parentField
		nows[name], evaluated[name] = now, ok
		for id, value := range now {
			landed[summaryHoldKey(held.relation.parentObject, id, held.relation.parentField)] = value
		}
	}
	// A parent that keeps all its values does not land.
	lands := make(map[string]bool)
	for key, value := range landed {
		if before, had := e.summaryHold.Live[key]; !had || !sameSummaryValue(before, value) {
			lands[key[:strings.LastIndexByte(key, 0)]] = true
		}
	}
	// changes holds what landed in the nearest enclosing hold: before and after.
	changes := make(map[string]storage.SummaryChange)
	for key, change := range e.summaryHold.Others {
		changes[key] = change
	}
	for _, held := range e.summaryHoldRelations {
		now, ok := nows[held.relation.parentObject+"\x00"+held.relation.parentField], evaluated[held.relation.parentObject+"\x00"+held.relation.parentField]
		op := strings.ToLower(strings.TrimSpace(held.relation.field.SummaryOperation))
		for id := range held.parentIDs {
			key := summaryHoldKey(held.relation.parentObject, id, held.relation.parentField)
			before, had := e.summaryHold.Live[key]
			if ok && had && !held.above && !lands[key[:strings.LastIndexByte(key, 0)]] {
				continue
			}
			// Only the nearest enclosing hold that keeps this roll-up takes the
			// change; that statement's own release carries it further out. A
			// landing has none, so its enclosing hold takes the change as well.
			for i := own - 1; i >= 0; i-- {
				outer := e.Org.SummaryHolds[i]
				current, in := outer.Values[key]
				if !in || outer.Dropped[key] || outer == e.joinedTotals() {
					continue
				}
				extreme := op != "count" && op != "sum"
				next, good := addSummaryDelta(current, before, now[id])
				waits := false
				if held.above && ok && had {
					// It adds what landed in the rows below. The change of a busy
					// row lands when its triggers are through.
					next, good = current, true
					// A filter changes membership, not the amount being summed.
					filtered := len(held.relation.field.SummaryFilterItems) > 0
					for _, belowKey := range e.summaryKeysBelow(held, id) {
						change, known := changes[belowKey]
						if !known {
							change = storage.SummaryChange{Before: e.summaryHold.Live[belowKey], After: landed[belowKey]}
						}
						if sameSummaryValue(change.Before, change.After) {
							continue
						}
						if busy && e.summaryBusy(belowKey, i) {
							waits = true
							continue
						}
						if filtered {
							next, good = addSummaryDelta(current, before, now[id])
						} else if good {
							next, good = addSummaryDelta(next, change.Before, change.After)
							if good && !extreme {
								if e.summaryCarried == nil {
									e.summaryCarried = make(map[summaryContribution]storage.SummaryChange)
								}
								row := belowKey[:strings.LastIndexByte(belowKey, 0)+1]
								e.summaryCarried[summaryContribution{row, key}] = change
							}
						}
					}
				}
				switch {
				case !ok || !had:
					outer.Drop(key)
				case extreme && waits:
				case extreme && outer.Upsert && summaryValuesEqual(before, now[id]):
					// This statement left the extreme alone: the enclosing
					// statement's held value stands (review_round6 m_nested).
				case !extreme && good && !held.recount[id] && !e.summaryHold.Recounted[key]:
					outer.Values[key] = next
				default:
					outer.Values[key] = now[id]
					if !extreme {
						if outer.Recounted == nil {
							outer.Recounted = make(map[string]bool)
						}
						outer.Recounted[key] = true
					}
				}
				if _, known := changes[key]; !known && !outer.Dropped[key] {
					changes[key] = storage.SummaryChange{Object: held.relation.parentObject, ID: id, Field: held.relation.parentField, Before: current, After: outer.Values[key]}
				}
				if !outer.Landing {
					break
				}
			}
		}
	}
	e.keepOtherSummaries(own, changes, landed)
}

// keepOtherSummaries tells the nearest enclosing statement about the roll-ups
// that this one changed and that it does not hold itself.
func (e *Engine) keepOtherSummaries(own int, changes map[string]storage.SummaryChange, landed map[string]storage.Value) {
	for i := own - 1; i >= 0; i-- {
		outer := e.Org.SummaryHolds[i]
		if outer.Landing {
			continue
		}
		for _, held := range e.summaryHoldRelations {
			for id := range held.parentIDs {
				key := summaryHoldKey(held.relation.parentObject, id, held.relation.parentField)
				if _, known := changes[key]; !known {
					changes[key] = storage.SummaryChange{Object: held.relation.parentObject, ID: id, Field: held.relation.parentField, Before: e.summaryHold.Live[key], After: landed[key]}
				}
			}
		}
		for key, change := range changes {
			if _, holds := outer.Values[key]; holds || outer.Dropped[key] || sameSummaryValue(change.Before, change.After) {
				continue
			}
			if before, known := outer.Others[key]; known {
				if next, good := addSummaryDelta(before.After, change.Before, change.After); good {
					before.After = next
				} else {
					before.After = change.After
				}
				change = before
			}
			if outer.Others == nil {
				outer.Others = make(map[string]storage.SummaryChange)
			}
			outer.Others[key] = change
		}
		return
	}
}

// sameSummaryValue compares two values of a roll-up of any type.
func sameSummaryValue(a, b storage.Value) bool {
	if a.Kind == storage.ValueNull && b.Kind == storage.ValueNull {
		return true
	}
	return summaryValuesEqual(a, b) || a.Kind != storage.ValueNull && b.Kind != storage.ValueNull && reflect.DeepEqual(a, b)
}

// summaryBusy reports whether the row of a roll-up key is busy in the landing at
// a position of the holds or in one that encloses it.
func (e *Engine) summaryBusy(key string, position int) bool {
	row := key[:strings.LastIndexByte(key, 0)+1]
	return slices.ContainsFunc(e.Org.SummaryHolds[:position+1], func(hold *storage.SummaryHold) bool { return hold.Busy[row] })
}

func addSummaryDelta(current, before, now storage.Value) (storage.Value, bool) {
	c, ok1 := summaryNumericRat(current)
	b, ok2 := summaryNumericRat(before)
	n, ok3 := summaryNumericRat(now)
	if !ok1 || !ok2 || !ok3 || current.Kind == storage.ValueNull {
		return storage.Value{}, false
	}
	sum := new(big.Rat).Add(c, new(big.Rat).Sub(n, b))
	if current.Kind == storage.ValueInteger && sum.IsInt() {
		return storage.IntegerValue(sum.Num().Int64()), true
	}
	return summaryValueAtScale(storage.DecimalValue(summaryDecimalString(sum)), max(decimalPlaces(current), decimalPlaces(now))), true
}

func summaryHoldKey(object string, id storage.ID, field string) string {
	return strings.ToLower(object) + "\x00" + strings.ToLower(string(id)) + "\x00" + strings.ToLower(field)
}

// heldSummary returns the frozen value of a parent's roll-up, innermost
// statement first.
func (e *Engine) heldSummary(parent storage.Record, field storage.Field) (storage.Value, bool) {
	object, ok := storage.ResolveObjectName(*e.Org, parent.Object)
	if !ok {
		object = parent.Object
	}
	id := parent.ID
	if storedID, _, ok := storage.LookupRecordByID(e.Org.Objects[object].Records, id); ok {
		id = storedID
	}
	key := summaryHoldKey(object, id, field.APIName)
	for i := len(e.Org.SummaryHolds) - 1; i >= 0; i-- {
		if e.Org.SummaryHolds[i].Dropped[key] {
			return storage.Value{}, false
		}
		if value, ok := e.Org.SummaryHolds[i].Values[key]; ok {
			return value, true
		}
	}
	return storage.Value{}, false
}

// summaryRowChange is a child row that a statement saves, deletes or takes back
// out of the recycle bin. Without a before record the row is new, without an
// after record it goes.
type summaryRowChange struct {
	before, after *storage.Record
	undeleted     bool
	writes        int // Parent fields written for this one before/after pair.
}

// summaryCause is a row that asks for the update of its parent.
type summaryCause struct {
	object string
	summaryRowChange
}

func (c *summaryRowChange) id() storage.ID {
	if c.after != nil {
		return c.after.ID
	}
	return c.before.ID
}

// touches reports whether a changed row updates its parent, whatever that does
// to the roll-up. A SUM asks for an amount that comes, goes or changes, where a
// blank amount counts as 0 and only a move or a filter that matches now brings a
// blank one in. A COUNT asks for a row that comes or goes. A MIN or MAX asks for
// a row that held the old value and does not any more. A row out of the recycle
// bin updates its parent always.
//
// NATIVE rollup_unchanged/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0
func (c *summaryRowChange) touches(e *Engine, childObject string, relation summaryRelation, parentID storage.ID, total storage.Value) bool {
	if c == nil || relation.field.Type != storage.FieldSummary {
		return false
	}
	belongs := func(row *storage.Record) bool {
		return row != nil && storage.IDsEqual(idFromStorageValue(row.Fields[relation.fkFieldName]), parentID)
	}
	if c.undeleted {
		return belongs(c.after)
	}
	definition := e.Org.Objects[childObject].Definition
	_, summarized := splitSummaryQualifiedField(relation.field.SummarizedField)
	summarized, _ = storage.ResolveFieldName(definition, e.Org.Namespace, summarized)
	amount := newSummaryAmount(e.Org, definition, summarized)
	read := func(row *storage.Record) (bool, storage.Value) {
		if !belongs(row) || !summaryFiltersMatch(e.Org, definition, *row, relation.field.SummaryFilterItems) {
			return false, storage.NullValue()
		}
		if summarized == "" {
			return true, storage.NullValue()
		}
		value, ok := amount.of(*row)
		if !ok {
			value = storage.NullValue()
		}
		return true, value
	}
	was, old := read(c.before)
	is, now := read(c.after)
	switch strings.ToLower(strings.TrimSpace(relation.field.SummaryOperation)) {
	case "count":
		return was != is
	case "min", "max":
		return was && old.Kind != storage.ValueNull && sameSummaryValue(old, total) && !(is && sameSummaryValue(old, now))
	default:
		if was && is {
			zero := func(value storage.Value) storage.Value {
				if value.Kind == storage.ValueNull {
					return storage.IntegerValue(0)
				}
				return value
			}
			return !sameSummaryValue(zero(old), zero(now))
		}
		return was && old.Kind != storage.ValueNull || is && (c.before != nil || now.Kind != storage.ValueNull)
	}
}

// rollUp recalculates the roll-ups over a row that a statement changed. A row that
// is new has no before record, a row that goes no after record. A row of an object
// without a roll-up over it costs no allocation.
// The save and cascade paths already have the canonical table name.
func (e *Engine) rollUp(canonicalChild string, before, after storage.Record, undeleted bool) {
	if e == nil || e.Org == nil {
		return
	}
	if b := e.summaryBatch; b != nil && canonicalChild != b.child {
		e.flushSummaryBatch()
		e.summaryBatch = nil
	}
	if len(e.summaryRelationsForChild(canonicalChild)) == 0 {
		return
	}
	// A total of a total belongs to the same phase as its source.
	if e.summarySource == "" && (undeleted || after.ID == "" && before.ID != "") {
		e.summarySource = canonicalChild
		defer func() { e.summarySource = "" }()
	}
	given := func(row storage.Record) bool { return row.ID != "" || len(row.Fields) > 0 }
	was, is := before, after // Only these copies move to the heap.
	change := summaryRowChange{undeleted: undeleted, writes: 1}
	rows := make([]storage.Record, 0, 2)
	if given(was) {
		change.before, rows = &was, append(rows, was)
	}
	if given(is) {
		change.after, rows = &is, append(rows, is)
	}
	e.recalculateSummaries(canonicalChild, []summaryRowChange{change}, rows)
}

func (e *Engine) recalculateSummaryFieldsForChildren(childObjectName string, childRecords ...storage.Record) {
	e.recalculateSummaries(childObjectName, nil, childRecords)
}

func (e *Engine) recalculateSummaries(childObjectName string, changes []summaryRowChange, childRecords []storage.Record) {
	if e == nil || e.Org == nil || len(childRecords) == 0 {
		return
	}
	canonicalChild, ok := storage.ResolveObjectName(*e.Org, childObjectName)
	if !ok {
		canonicalChild = childObjectName
	}
	relations := e.summaryRelationsForChild(canonicalChild)
	if len(relations) == 0 {
		return
	}
	e.orderSummaryObjects(canonicalChild)
	var updatedParents []summaryRowChange
	var positions map[storage.ID]int
	for i, relation := range relations {
		parentObjectName := relation.parentObject
		if i > 0 && relations[i-1].parentObject != parentObjectName {
			// The parents of one object land before the next object's.
			e.recalculateSummariesAbove(canonicalChild, relations[i-1].parentObject, updatedParents)
			updatedParents, positions = nil, nil
		}
		parentObject, ok := e.Org.Objects[parentObjectName]
		if !ok {
			continue
		}
		changed := false
		// Only a batch of changed roll-ups or of rows that automation changed
		// has several causes, and several rows can share one parent.
		var grouped map[storage.ID][]summaryRowChange
		if len(changes) > 1 && relation.field.Type == storage.FieldSummary {
			grouped = make(map[storage.ID][]summaryRowChange)
			for _, change := range changes {
				id := storage.IDIdentityKey(idFromStorageValue(change.after.Fields[relation.fkFieldName]))
				grouped[id] = append(grouped[id], change)
				if from := storage.IDIdentityKey(idFromStorageValue(change.before.Fields[relation.fkFieldName])); from != id {
					grouped[from] = append(grouped[from], change)
				}
			}
		}
		parentIDs := summaryParentIDs(childRecords, relation.fkFieldName)
		parentIDs = canonicalSummaryParentIDs(parentObject.Records, parentIDs)
		summaryValues, ok := e.changedSummaryValues(relation, parentIDs, changes)
		if !ok {
			continue
		}
		for parentID := range parentIDs {
			storedParentID, parentRecord, ok := storage.LookupRecordByID(parentObject.Records, parentID)
			if !ok || parentRecord.System.IsDeleted {
				continue
			}
			b := e.summaryBatch
			key := summaryRowKey{parentObjectName, storedParentID}
			staging := b != nil && b.pending != nil
			if staging {
				parentRecord = b.overlay(key, parentRecord)
			}
			value := summaryValues[parentID]
			oldValue, ok := parentRecord.Fields[relation.parentField]
			if !ok {
				oldValue = storage.NullValue()
			}
			var cause *summaryRowChange
			if len(changes) == 1 && relation.field.Type == storage.FieldSummary {
				cause = &changes[0]
			}
			equal := storage.FieldValuesEqual(relation.field, oldValue, value)
			touched := (equal || oldValue.Kind == storage.ValueNull) && cause.touches(e, canonicalChild, relation, parentID, oldValue)
			if grouped != nil {
				for _, row := range grouped[storage.IDIdentityKey(parentID)] {
					if row.touches(e, canonicalChild, relation, parentID, oldValue) {
						e.recordSummaryUpdate(parentObjectName, parentRecord, parentRecord, canonicalChild, &row, "")
					}
				}
			}
			if equal {
				if touched {
					e.recordSummaryUpdate(parentObjectName, parentRecord, parentRecord, canonicalChild, cause, "")
				}
				continue
			}
			if !staging {
				if _, cloned := storage.EnsureMutableObjectRecords(e.Org, parentObjectName); cloned {
					parentObject = e.Org.Objects[parentObjectName]
					storedParentID, parentRecord, _ = storage.LookupRecordByID(parentObject.Records, parentID)
				}
			}
			beforeParent := parentRecord.Clone()
			// A first child without an amount leaves an empty SUM at 0. The parent
			// does not change.
			first := oldValue.Kind == storage.ValueNull && value.Kind != storage.ValueNull && sameSummaryValue(e.storedSummaryValue(beforeParent, relation.parentField, relation.field), value)
			if parentRecord.Fields == nil {
				parentRecord.Fields = make(map[string]storage.Value)
			}
			parentRecord.Fields[relation.parentField] = value
			if staging {
				b.stage(key, relation.parentField, value)
			} else {
				e.storeSummaryParent(&parentObject, storedParentID, &parentRecord)
			}
			if first {
				if e.IsolationJournal != nil {
					e.IsolationJournal.RecordUpdate(parentObjectName, storedParentID, beforeParent)
				}
				changed = true
				if touched {
					e.recordSummaryUpdate(parentObjectName, parentRecord, parentRecord, canonicalChild, cause, "")
				}
				continue
			}
			e.recordSummaryUpdate(parentObjectName, beforeParent, parentRecord, canonicalChild, cause, relation.parentField)
			if e.summaryChanged == nil {
				e.summaryChanged = make(map[string][]string)
			}
			if name := strings.ToLower(parentObjectName); !slices.Contains(e.summaryChanged[name], relation.parentField) {
				e.summaryChanged[name] = append(e.summaryChanged[name], relation.parentField)
			}
			changed = true
			if len(e.summaryRelationsForChild(parentObjectName)) == 0 {
				continue
			}
			if positions == nil {
				positions = make(map[storage.ID]int, len(parentIDs))
			}
			if known, ok := positions[parentRecord.ID]; ok {
				updatedParents[known].after = &parentRecord
				updatedParents[known].writes++
			} else {
				positions[parentRecord.ID] = len(updatedParents)
				updatedParents = append(updatedParents, summaryRowChange{before: &beforeParent, after: &parentRecord, writes: 1})
			}
		}
		if changed && (e.summaryBatch == nil || e.summaryBatch.pending == nil) {
			e.Org.Objects[parentObjectName] = parentObject
		}
	}
	e.recalculateSummariesAbove(canonicalChild, relations[len(relations)-1].parentObject, updatedParents)
}

// A roll-up refreshes derived amounts without running a parent DML update.
func (e *Engine) storeSummaryParent(table *storage.ObjectState, id storage.ID, row *storage.Record) {
	e.applyQuoteDerivedFields(row)
	table.PutRecord(id, *row)
}

func (e *Engine) recalculateSummariesAbove(childObject, parentObject string, parents []summaryRowChange) {
	if len(parents) == 0 || strings.EqualFold(parentObject, childObject) || len(e.summaryRelationsForChild(parentObject)) == 0 {
		return
	}
	records := make([]storage.Record, 0, len(parents))
	for _, parent := range parents {
		records = append(records, *parent.after)
	}
	e.recalculateSummaries(parentObject, parents, records)
}

// orderSummaryObjects notes the order in which the parent objects over a child
// object run their triggers, whichever row changes which of them first: each
// object is followed by the ones over it.
//
// NATIVE two_parent_rollup/org.tsv plainSave and plainRev, @IsTest at 50.0, 62.0, 67.0 and 68.0
func (e *Engine) orderSummaryObjects(childObject string) {
	if _, seen := e.summaryObjects[childObject]; seen {
		return
	}
	if e.summaryObjects == nil {
		e.summaryObjects = make(map[string]int)
	}
	e.summaryObjects[childObject] = len(e.summaryObjects)
	for _, relation := range e.summaryRelationsForChild(childObject) {
		e.orderSummaryObjects(relation.parentObject)
	}
}

// orderSummaryObjectsLast moves the parents over an undeleted record behind the
// parents over the children that came back with it.
//
// NATIVE rollup_random/org.tsv undA cases, @IsTest at 62.0 and 68.0
func (e *Engine) orderSummaryObjectsLast(object string) {
	moved := make(map[string]bool)
	var move func(string)
	move = func(object string) {
		for _, relation := range e.summaryRelationsForChild(object) {
			if _, known := e.summaryObjects[relation.parentObject]; !known || moved[relation.parentObject] {
				continue
			}
			moved[relation.parentObject] = true
			e.summaryObjects[relation.parentObject] = slices.Max(slices.Collect(maps.Values(e.summaryObjects))) + 1
			move(relation.parentObject)
		}
	}
	move(object)
}

// emptySummaries takes the roll-ups of an undeleted record back to no children,
// before the ones that were deleted with it come back.
//
// NATIVE summary_first_child/org.tsv undeleteA, @IsTest at 50.0, 62.0, 67.0 and 68.0
func (e *Engine) emptySummaries(objectName string, id storage.ID) {
	object := e.Org.Objects[objectName]
	stored, ok := object.Records[id]
	if !ok {
		return
	}
	changed := false
	for name, field := range object.Definition.Fields {
		if field.Type != storage.FieldSummary {
			continue
		}
		if value, ok := stored.Fields[name]; ok && value.Kind != storage.ValueNull {
			if !changed {
				stored, changed = stored.Clone(), true
			}
			delete(stored.Fields, name)
			stored.Fields[name] = e.storedSummaryValue(stored, name, field)
		}
	}
	if changed {
		object.PutRecord(id, stored)
		e.Org.Objects[objectName] = object
	}
}

// ShowRestoredMaster gives the after undelete trigger its row before the
// restored children update it. The stored totals are already current.
// NATIVE summary_first_child/org.tsv undeleteA.
func (e *Engine) ShowRestoredMaster(row *storage.Record) {
	if len(e.summaryUpdates) == 0 {
		return
	}
	key := strings.ToLower(row.Object) + "\x00" + strings.ToLower(string(row.ID))
	update, ok := e.summaryUpdates[key]
	if !ok {
		return
	}
	for _, name := range update.changed {
		field := e.Org.Objects[update.Object].Definition.Fields[name]
		if field.Type == storage.FieldSummary {
			row.Fields[name] = e.storedSummaryValue(update.Before, name, field)
		}
	}
}

// relationshipOrder is 0 for the first master-detail field of an object, 1 for
// the second, and 2 for any other field.
func relationshipOrder(definition storage.ObjectDefinition, field string) int {
	if order := definition.Fields[field].RelationshipOrder; order != nil {
		return *order
	}
	return 2
}

// A template cache is already shared only within its frozen schema generation.
// Index summary fields once for that generation, rather than scanning every
// scalar field again for each distinct child object. Unstamped host orgs remain
// mutable and retain the full scan on each uncached child lookup.
func (c *SummaryRelationCache) summaryCandidates(org *storage.OrgState) map[string][]summaryRelation {
	collect := func() map[string][]summaryRelation {
		summaryCandidateBuilds.Add(1)
		fields := make(map[string][]summaryRelation)
		add := func(parent, name string, field storage.Field) {
			child, key := splitSummaryQualifiedField(field.SummaryForeignKey)
			if child == "" || key == "" {
				return
			}
			if canonical, ok := storage.ResolveObjectName(*org, child); ok {
				child = canonical
			}
			index := strings.ToLower(child)
			fields[index] = append(fields[index], summaryRelation{parentObject: parent, parentField: name, field: field, fkFieldName: key})
		}
		for parentName, parent := range org.Objects {
			for fieldName, field := range parent.Definition.Fields {
				if field.Type == storage.FieldSummary {
					add(parentName, fieldName, field)
				}
			}
		}
		// System totals participate without changing public field descriptions.
		for _, total := range []struct{ parent, name, key, amount string }{
			{"DuplicateRecordSet", "RecordCount", "DuplicateRecordItem.DuplicateRecordSetId", ""},
			{"WorkOrder", "LineItemCount", "WorkOrderLineItem.WorkOrderId", ""},
			{"Order", "TotalAmount", "OrderItem.OrderId", "OrderItem.TotalPrice"},
			{"Opportunity", "Amount", "OpportunityLineItem.OpportunityId", "OpportunityLineItem.TotalPrice"},
			{"Quote", "Subtotal", "QuoteLineItem.QuoteId", "QuoteLineItem.Subtotal"},
			{"Quote", "TotalPrice", "QuoteLineItem.QuoteId", "QuoteLineItem.TotalPrice"},
			{"Quote", "LineItemCount", "QuoteLineItem.QuoteId", ""},
		} {
			field, ok := org.Objects[total.parent].Definition.Fields[total.name]
			if !ok || field.Type == storage.FieldSummary {
				continue
			}
			field.SummaryOperation = "count"
			if total.amount != "" {
				field.SummaryOperation = "sum"
			}
			field.SummaryForeignKey, field.SummarizedField = total.key, total.amount
			add(total.parent, total.name, field)
		}
		return fields
	}
	if org.RuntimeSchemaStamp == "" {
		return collect()
	}
	c.candidatesOnce.Do(func() { c.candidates = collect() })
	return c.candidates
}

// SummaryChildren returns the checkpoint keys of the same relations used
// for calculation. An incomplete schema still warrants a checkpoint.
func (e *Engine) SummaryChildren() map[string]bool {
	if e.SummaryByChild == nil {
		e.SummaryByChild = NewSummaryRelationCache()
	}
	index := make(map[string]bool)
	for child := range e.SummaryByChild.summaryCandidates(e.Org) {
		index[child] = true
	}
	return index
}

func (e *Engine) summaryRelationsForChild(childObjectName string) []summaryRelation {
	if e == nil || e.Org == nil || strings.TrimSpace(childObjectName) == "" {
		return nil
	}
	if e.SummaryByChild == nil {
		e.SummaryByChild = NewSummaryRelationCache()
	}
	if relations, ok := e.SummaryByChild.load(childObjectName); ok {
		return relations
	}
	child := e.Org.Objects[childObjectName].Definition
	var relations, builtins []summaryRelation
	for _, relation := range e.SummaryByChild.summaryCandidates(e.Org)[strings.ToLower(childObjectName)] {
		field := relation.field
		summaryChild, amount := splitSummaryQualifiedField(field.SummarizedField)
		if field.Type == storage.FieldSummary {
			fkChild, _ := splitSummaryQualifiedField(field.SummaryForeignKey)
			if summaryChild == "" && strings.EqualFold(strings.TrimSpace(field.SummaryOperation), "count") {
				summaryChild = fkChild
			}
			key, ok := storage.ResolveFieldName(child, e.Org.Namespace, relation.fkFieldName)
			if !ok || !strings.EqualFold(summaryChild, fkChild) {
				continue
			}
			relation.fkFieldName = key
		}
		addInput := func(name string) {
			if resolved, ok := storage.ResolveFieldName(child, e.Org.Namespace, name); ok && !slices.Contains(relation.inputs, resolved) {
				relation.inputs = append(relation.inputs, resolved)
			}
		}
		addInput(amount)
		for _, filter := range field.SummaryFilterItems {
			_, name := splitSummaryQualifiedField(filter.Field)
			addInput(name)
		}
		if field.Type == storage.FieldSummary {
			relations = append(relations, relation)
		} else {
			builtins = append(builtins, relation)
		}
	}
	// NATIVE two_parent_rollup/org.tsv plainSave and plainRev. The first
	// master's object lands before the second's.
	slices.SortFunc(relations, func(a, b summaryRelation) int {
		return cmp.Or(cmp.Compare(relationshipOrder(child, a.fkFieldName), relationshipOrder(child, b.fkFieldName)), cmp.Compare(a.parentObject, b.parentObject), cmp.Compare(a.parentField, b.parentField))
	})
	relations = append(relations, builtins...)
	e.SummaryByChild.store(childObjectName, relations)
	return relations
}

func (e *Engine) evaluateSummaryFieldBatch(relation summaryRelation, parentIDs map[storage.ID]bool) (map[storage.ID]storage.Value, bool) {
	if e == nil || e.Org == nil || len(parentIDs) == 0 {
		return nil, false
	}
	calc, ok := e.summaryCalculation(relation)
	if !ok {
		return nil, false
	}
	return calc.evaluate(e, parentIDs, nil)
}

func summaryUpdateKey(object string, id storage.ID) string {
	return strings.ToLower(object) + "\x00" + strings.ToLower(string(id))
}

func (e *Engine) recordSummaryUpdate(objectName string, before, after storage.Record, child string, cause *summaryRowChange, changed string) {
	if e == nil || before.ID == "" || after.ID == "" {
		return
	}
	if e.IsolationJournal != nil {
		e.IsolationJournal.RecordUpdate(objectName, after.ID, before)
	}
	if e.pendingTotals != nil && changed != "" {
		// A flow can write the saved row through this engine.
		// NATIVE workflow_total/org.tsv Dchange.
		late := SummaryUpdate{Object: objectName, Before: before, After: after}
		e.holdPendingTotal(late, changed)
		e.carryLateChange(late, changed, e.Org.Objects[objectName].Definition.Fields[changed])
	}
	key := summaryUpdateKey(objectName, after.ID)
	if e.summaryUpdates == nil {
		e.summaryUpdates = make(map[string]SummaryUpdate)
	}
	update, exists := e.summaryUpdates[key]
	if !exists {
		e.summaryOrder = append(e.summaryOrder, key)
		update = SummaryUpdate{Object: objectName, Before: before.Clone()}
	}
	update.After = after.Clone()
	if e.summarySource != "" && !slices.Contains(update.from, e.summarySource) {
		update.from = append(slices.Clip(update.from), e.summarySource)
	}
	if changed != "" && !slices.Contains(update.changed, changed) {
		update.changed = append(slices.Clip(update.changed), changed)
	}
	if cause != nil {
		if update.causes == nil {
			update.causes = make(map[storage.ID]summaryCause)
		}
		now := summaryCause{object: child, summaryRowChange: *cause}
		if first, again := update.causes[cause.id()]; again {
			// A parent below changes with each of its rows.
			now.before, now.undeleted = first.before, first.undeleted || now.undeleted
		}
		update.causes[cause.id()] = now
	}
	e.summaryUpdates[key] = update
}

// sortSummaryParents puts the parents of each object in the order of their Ids,
// whatever the order of their children was. The objects follow objects, any
// other keeps its first position.
//
// NATIVE upsert_order/org.tsv parentOrder and parentOrderBoth, @IsTest at 50.0, 62.0, 67.0 and 68.0
func sortSummaryParents(updates []SummaryUpdate, objects map[string]int) {
	if len(updates) < 2 {
		return
	}
	position := make(map[string]int)
	for _, update := range updates {
		if _, seen := position[update.Object]; seen {
			continue
		}
		if place, known := objects[update.Object]; known {
			position[update.Object] = place
		} else {
			position[update.Object] = len(objects) + len(position)
		}
	}
	slices.SortStableFunc(updates, func(a, b SummaryUpdate) int {
		return cmp.Or(cmp.Compare(position[a.Object], position[b.Object]), cmp.Compare(a.After.ID, b.After.ID))
	})
}

func summaryParentIDs(records []storage.Record, fkFieldName string) map[storage.ID]bool {
	ids := make(map[storage.ID]bool)
	for _, record := range records {
		if record.Fields == nil {
			continue
		}
		id := idFromStorageValue(record.Fields[fkFieldName])
		if id != "" {
			ids[id] = true
		}
	}
	return ids
}

func canonicalSummaryParentIDs(records map[storage.ID]storage.Record, ids map[storage.ID]bool) map[storage.ID]bool {
	if len(ids) == 0 || len(records) == 0 {
		return ids
	}
	canonical := make(map[storage.ID]bool, len(ids))
	for id := range ids {
		if storedID, _, ok := storage.LookupRecordByID(records, id); ok {
			canonical[storedID] = true
			continue
		}
		canonical[id] = true
	}
	return canonical
}

func (e *Engine) evaluateSummaryField(parent storage.Record, field storage.Field) (storage.Value, bool) {
	if e == nil || e.Org == nil || parent.ID == "" {
		return storage.Value{}, false
	}
	if len(e.Org.SummaryHolds) > 0 {
		if value, ok := e.heldSummary(parent, field); ok {
			return value, true
		}
	}
	// The recycle bin keeps the parent's last total. The children may
	// already be deleted when an ALL ROWS query reads it.
	// NATIVE parents_and_totals_rows/org.tsv childParentFivePartialRefusing.
	if parent.System.IsDeleted && field.Type == storage.FieldSummary {
		return e.storedSummaryValue(parent, field.APIName, field), true
	}
	calc, ok := e.summaryCalculation(summaryRelation{field: field})
	if !ok {
		return storage.Value{}, false
	}
	child := e.Org.Objects[calc.child]
	var acc summaryAccumulator
	if index := child.LiveChildren(calc.fk); index != nil {
		acc = calc.recount(e, child, index, parent.ID)
	} else {
		for _, row := range child.Records {
			if !row.System.IsDeleted && storage.IDsEqual(idFromStorageValue(row.Fields[calc.fk]), parent.ID) {
				calc.add(&acc, row)
			}
		}
	}
	return calc.result(&acc)
}

// summaryScale is the scale a sum, minimum or maximum roll-up carries: the
// roll-up field's own declared scale, else the scale of the summarized Number
// field. Native rollup-summary rolltest and rollanon (62.0 and 67.0): a
// roll-up with no declared scale over a Number(10,2) rolls up as 60.00, 100.00
// and 0.00 for an empty sum. Only Number is captured; Currency, Percent, counts
// and other shapes keep their value (scale 0 here).
func summaryScale(operation string, rollup storage.Field, definition storage.ObjectDefinition, fieldName string) int {
	switch operation {
	case "", "sum", "min", "max":
	default:
		return 0
	}
	if rollup.ScaleSpecified && rollup.Scale > 0 {
		return rollup.Scale
	}
	field, ok := definition.Fields[fieldName]
	if !ok || field.Type != storage.FieldDecimal || field.Scale <= 0 || !field.ScaleSpecified || !strings.EqualFold(strings.TrimSpace(field.DisplayType), "DOUBLE") {
		return 0
	}
	return field.Scale
}

// SummarizedAmount is the Number, Currency or Percent field that a sum, minimum or
// maximum is over.
func SummarizedAmount(org *storage.OrgState, rollup storage.Field) (storage.Field, bool) {
	if org == nil || rollup.Type != storage.FieldSummary {
		return storage.Field{}, false
	}
	switch strings.ToLower(strings.TrimSpace(rollup.SummaryOperation)) {
	case "", "sum", "min", "max":
	default:
		return storage.Field{}, false
	}
	child, name := splitSummaryQualifiedField(rollup.SummarizedField)
	object, ok := storage.ResolveObjectName(*org, child)
	if !ok {
		return storage.Field{}, false
	}
	definition := org.Objects[object].Definition
	name, ok = storage.ResolveFieldName(definition, org.Namespace, name)
	field := definition.Fields[name]
	return field, ok && field.Type == storage.FieldDecimal
}

// hasNoPlaces reports whether a sum, minimum or maximum is over a Number,
// Currency or Percent field without decimal places, or over such a total.
func hasNoPlaces(org *storage.OrgState, rollup storage.Field) bool {
	switch strings.ToLower(strings.TrimSpace(rollup.SummaryOperation)) {
	case "", "sum", "min", "max":
	default:
		return false
	}
	child, name := splitSummaryQualifiedField(rollup.SummarizedField)
	object, ok := storage.ResolveObjectName(*org, child)
	if !ok || rollup.Scale > 0 {
		return false
	}
	definition := org.Objects[object].Definition
	name, ok = storage.ResolveFieldName(definition, org.Namespace, name)
	if !ok {
		return false
	}
	switch field := definition.Fields[name]; field.Type {
	case storage.FieldDecimal:
		return field.ScaleSpecified && field.Scale == 0
	case storage.FieldSummary:
		return hasNoPlaces(org, field)
	}
	return false
}

// decimalPlaces counts the decimal places that a number is written with.
func decimalPlaces(value storage.Value) int {
	if value.Kind != storage.ValueDecimal {
		return 0
	}
	text := value.Decimal
	if strings.ContainsAny(text, "eE") {
		number, ok := summaryNumericRat(value)
		if !ok {
			return 0
		}
		text = summaryDecimalString(number)
	}
	if point := strings.IndexByte(text, '.'); point >= 0 {
		return len(text) - point - 1
	}
	return 0
}

// withoutPlaces writes 10.0 as 10. Digits after the point that count stay.
func withoutPlaces(value storage.Value) storage.Value {
	if number, ok := summaryNumericRat(value); ok && value.Kind == storage.ValueDecimal {
		return storage.DecimalValue(summaryDecimalString(number))
	}
	return value
}

func summaryValueAtScale(value storage.Value, scale int) storage.Value {
	if scale <= 0 {
		return value
	}
	number, ok := summaryNumericRat(value)
	if !ok {
		return value
	}
	text := summaryDecimalString(number)
	if point := strings.IndexByte(text, '.'); point >= 0 && len(text)-point-1 >= scale {
		return value
	}
	return storage.DecimalValue(number.FloatString(scale))
}

// queriedPlaces writes the totals of a record that Get Records found as a query
// does: 107, where a trigger and $Record's parent have 107.0. The record is the
// caller's own copy.
//
// NATIVE delete_flow_order/org.tsv sib_none_partial, own_none_partial, 50.0-68.0
func (e *Engine) queriedPlaces(definition storage.ObjectDefinition, record storage.Record) {
	for name, value := range record.Fields {
		if value.Kind != storage.ValueDecimal || !strings.Contains(value.Decimal, ".") {
			continue
		}
		if field := definition.Fields[name]; field.Type == storage.FieldSummary && hasNoPlaces(e.Org, field) {
			record.Fields[name] = withoutPlaces(value)
		}
	}
}

func EvaluateRecordSummaryValueInOrg(field storage.Field, org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record) (storage.Value, bool) {
	if org == nil {
		return storage.Value{}, false
	}
	if record.Object == "" {
		record.Object = definition.APIName
	}
	engine := NewEngine(org)
	value, ok := engine.evaluateSummaryField(record, field)
	if ok && value.Kind == storage.ValueDecimal && strings.Contains(value.Decimal, ".") && hasNoPlaces(org, field) {
		// Triggers see the places of the longest amount, a query none.
		// NATIVE total_places/org.tsv
		value = withoutPlaces(value)
	}
	return value, ok
}

func splitSummaryQualifiedField(name string) (string, string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", ""
	}
	parts := strings.Split(name, ".")
	if len(parts) < 2 {
		return "", name
	}
	return strings.Join(parts[:len(parts)-1], "."), parts[len(parts)-1]
}

func summaryFiltersMatch(org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record, filters []storage.SummaryFilterItem) bool {
	return len(filters) == 0 || newSummaryFilters(org, definition, filters).match(record)
}

// summaryFilters are the filters of a roll-up with the fields that they read.
type summaryFilters []struct {
	item   storage.SummaryFilterItem
	amount *summaryAmount
}

func newSummaryFilters(org *storage.OrgState, definition storage.ObjectDefinition, items []storage.SummaryFilterItem) summaryFilters {
	if len(items) == 0 {
		return nil
	}
	filters := make(summaryFilters, len(items))
	for i, item := range items {
		filters[i].item = item
		_, fieldName := splitSummaryQualifiedField(item.Field)
		if fieldName == "" {
			fieldName = item.Field
		}
		if canonical, ok := storage.ResolveFieldName(definition, org.Namespace, fieldName); ok {
			filters[i].amount = newSummaryAmount(org, definition, canonical)
			// A blank number formula matches no number, not even 0.
			// NATIVE parents_and_totals_rows/org.tsv TprRollT
			filters[i].amount.blank = filters[i].amount.blank && summaryNumberField(definition.Fields[canonical])
		}
	}
	return filters
}

func (f summaryFilters) match(record storage.Record) bool {
	for _, filter := range f {
		if filter.amount == nil {
			return false
		}
		value, ok := filter.amount.of(record)
		if !ok {
			value = storage.NullValue()
		}
		if !summaryFilterMatches(value, filter.item) {
			return false
		}
	}
	return true
}

func summaryNumberField(field storage.Field) bool {
	switch strings.ToUpper(strings.TrimSpace(field.DisplayType)) {
	case "DOUBLE", "DECIMAL", "CURRENCY", "PERCENT":
		return true
	}
	return false
}

// summaryAmount reads the field that a roll-up summarizes. What does not depend on
// the row is worked out once.
type summaryAmount struct {
	org        *storage.OrgState
	definition storage.ObjectDefinition
	name       string
	field      storage.Field
	blank      bool
	empty      storage.Value
}

func newSummaryAmount(org *storage.OrgState, definition storage.ObjectDefinition, name string) *summaryAmount {
	field := definition.Fields[name]
	amount := &summaryAmount{org: org, definition: definition, name: name, field: field}
	if strings.TrimSpace(field.Formula) != "" {
		amount.blank = strings.EqualFold(strings.TrimSpace(field.FormulaTreatBlanksAs), "BlankAsBlank")
	} else if field.Type == storage.FieldSummary {
		amount.empty = storedSummaryValue(org, storage.Record{}, name, field)
	}
	return amount
}

func (a *summaryAmount) of(record storage.Record) (storage.Value, bool) {
	if a.blank {
		// A formula over a blank amount is blank, not 0.
		value, _, ok := EvaluateRecordFormulaValueInOrgWithOptions(a.field.Formula, a.field, a.org, a.definition, record, FormulaEvaluationOptions{PreserveNumericNull: true, QueryBlankNumber: true})
		return value, ok && value.Kind != storage.ValueNull
	}
	if a.empty.Kind != "" {
		// An empty SUM or COUNT of the child row counts as 0, from its insert on.
		//
		// NATIVE rollup_unchanged/org.tsv SN and SX methods, @IsTest at 50.0, 62.0, 67.0 and 68.0
		value, ok := record.Fields[a.name]
		if !ok || value.Kind == storage.ValueNull {
			value = a.empty
		}
		return value, value.Kind != storage.ValueNull
	}
	return summaryRecordFieldValue(a.org, a.definition, record, a.name)
}

func summaryRecordFieldValue(org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record, fieldName string) (storage.Value, bool) {
	field, ok := definition.Fields[fieldName]
	if ok && strings.TrimSpace(field.Formula) != "" {
		value, _, ok := EvaluateRecordFormulaValueInOrg(field.Formula, field, org, definition, record)
		return value, ok
	}
	if ok && field.Type == storage.FieldSummary && org != nil {
		value := storedSummaryValue(org, record, fieldName, field)
		return value, value.Kind != storage.ValueNull
	}
	if value, ok := record.Fields[fieldName]; ok {
		return value, true
	}
	return storage.Value{}, false
}

func summaryFilterMatches(value storage.Value, filter storage.SummaryFilterItem) bool {
	switch strings.ToLower(strings.TrimSpace(filter.Operation)) {
	case "", "equals":
		return summaryValueMatchesText(value, filter.Value)
	case "notequal":
		return !summaryValueMatchesText(value, filter.Value)
	case "greaterthan", "lessthan", "greaterorequal", "lessorequal":
		// review_round3 Fc__c: a Number filter compares as numbers.
		left, ok := summaryNumericRat(value)
		right, ok2 := new(big.Rat).SetString(strings.TrimSpace(filter.Value))
		if !ok || !ok2 {
			return false
		}
		c := left.Cmp(right)
		switch strings.ToLower(strings.TrimSpace(filter.Operation)) {
		case "greaterthan":
			return c > 0
		case "lessthan":
			return c < 0
		case "greaterorequal":
			return c >= 0
		default:
			return c <= 0
		}
	default:
		return false
	}
}

func summaryValueMatchesText(value storage.Value, text string) bool {
	for _, candidate := range strings.Split(text, ",") {
		if summaryValueMatchesSingleText(value, candidate) {
			return true
		}
	}
	return false
}

func summaryValueMatchesSingleText(value storage.Value, text string) bool {
	text = strings.TrimSpace(text)
	switch value.Kind {
	case storage.ValueBoolean:
		return strings.EqualFold(strconv.FormatBool(value.Boolean), text)
	case storage.ValueString:
		return strings.EqualFold(value.String, text)
	case storage.ValueID:
		return strings.EqualFold(string(value.ID), text)
	case storage.ValueInteger:
		parsed, err := strconv.ParseInt(text, 10, 64)
		return err == nil && value.Integer == parsed
	case storage.ValueDecimal:
		return strings.TrimRight(strings.TrimRight(value.Decimal, "0"), ".") == strings.TrimRight(strings.TrimRight(text, "0"), ".")
	case storage.ValueNull:
		return strings.EqualFold(text, "null") || text == ""
	default:
		return false
	}
}

type summaryAccumulator struct {
	count   int64
	units   int64
	divisor int64 // Common denominator for fixed-point SUM inputs; zero before the first.
	sum     *big.Rat
	winners int64
	winner  storage.Value
	mixed   bool    // The winners are written with different places, as 10 and 10.0.
	places  []int32 // For each number of decimal places but 0, the amounts written with it.
}

// notePlaces counts an amount that comes or goes by its decimal places.
func (a *summaryAccumulator) notePlaces(value storage.Value, by int32) {
	places := decimalPlaces(value)
	if places == 0 {
		return
	}
	for len(a.places) < places {
		a.places = append(a.places, 0)
	}
	a.places[places-1] += by
}

func (a *summaryAccumulator) longest() int {
	for i := len(a.places); i > 0; i-- {
		if a.places[i-1] > 0 {
			return i
		}
	}
	return 0
}

func (a *summaryAccumulator) add(operation string, value storage.Value) bool {
	switch operation {
	case "count":
		a.count++
		return true
	case "", "sum":
		if a.sum == nil && a.addFixed(value, false) {
			a.count++
			return true
		}
		number, ok := summaryNumericRat(value)
		if !ok {
			return false
		}
		a.count++
		if a.sum == nil {
			a.sum = big.NewRat(a.units, max(a.divisor, 1))
		}
		a.sum.Add(a.sum, number)
		return true
	case "max", "min":
		if _, ok := summaryComparableValue(value); !ok {
			return false
		}
		a.count++
		if a.winners == 0 {
			a.winner, a.winners = value, 1
		} else if storage.FieldValuesEqual(storage.Field{CaseSensitive: true}, a.winner, value) {
			a.winners++
			if places := decimalPlaces(value); places != decimalPlaces(a.winner) {
				a.mixed = true
				if places > decimalPlaces(a.winner) {
					a.winner = value
				}
			}
		} else if cmp, ok := compareSummaryValues(value, a.winner); ok && (operation == "min" && cmp < 0 || operation == "max" && cmp > 0) {
			a.winner, a.winners, a.mixed = value, 1, false
		}
		return true
	default:
		return false
	}
}

// Plain decimal fields usually have the same scale across a roll-up. Keep
// their exact subtotal in machine integers while both scale and range allow.
func (a *summaryAccumulator) addFixed(value storage.Value, subtract bool) bool {
	units, divisor := value.Integer, int64(1)
	switch value.Kind {
	case storage.ValueInteger:
	case storage.ValueDecimal:
		whole, fraction, point := strings.Cut(value.Decimal, ".")
		// Leave other numeric spellings and wider inputs to big.Rat.SetString.
		if whole == "" || len(value.Decimal) > 21 || len(fraction) > 18 {
			return false
		}
		digits := whole
		if point {
			digits = whole + fraction
			for range len(fraction) {
				divisor *= 10
			}
		}
		var err error
		units, err = strconv.ParseInt(digits, 10, 64)
		if err != nil {
			return false
		}
	default:
		return false
	}
	if a.divisor != 0 && a.divisor != divisor {
		return false
	}
	if subtract {
		if units == -1<<63 {
			return false
		}
		units = -units
	}
	total := a.units + units
	if (units > 0 && total < a.units) || (units < 0 && total > a.units) {
		return false
	}
	a.units, a.divisor = total, divisor
	return true
}

func (a summaryAccumulator) value(operation string) (storage.Value, bool) {
	switch operation {
	case "count":
		return storage.IntegerValue(a.count), true
	case "", "sum":
		if a.sum == nil {
			if a.divisor <= 1 {
				return storage.DecimalValue(strconv.FormatInt(a.units, 10)), true
			}
			return storage.DecimalValue(summaryDecimalString(big.NewRat(a.units, a.divisor))), true
		}
		return storage.DecimalValue(summaryDecimalString(a.sum)), true
	case "min", "max":
		if a.winners == 0 {
			return storage.NullValue(), true
		}
		return a.winner, true
	default:
		return storage.Value{}, false
	}
}

type summaryComparable struct {
	number  float64
	text    string
	numeric bool
}

func compareSummaryValues(left, right storage.Value) (int, bool) {
	leftValue, ok := summaryComparableValue(left)
	if !ok {
		return 0, false
	}
	rightValue, ok := summaryComparableValue(right)
	if !ok || leftValue.numeric != rightValue.numeric {
		return 0, false
	}
	if leftValue.numeric {
		switch {
		case leftValue.number < rightValue.number:
			return -1, true
		case leftValue.number > rightValue.number:
			return 1, true
		default:
			return 0, true
		}
	}
	return strings.Compare(leftValue.text, rightValue.text), true
}

func summaryComparableValue(value storage.Value) (summaryComparable, bool) {
	if number, ok := summaryNumericValue(value); ok {
		return summaryComparable{number: number, numeric: true}, true
	}
	switch value.Kind {
	case storage.ValueDate, storage.ValueDateTime:
		text := strings.TrimSpace(value.String)
		if text == "" {
			return summaryComparable{}, false
		}
		return summaryComparable{text: text}, true
	default:
		return summaryComparable{}, false
	}
}

func summaryNumericRat(value storage.Value) (*big.Rat, bool) {
	switch value.Kind {
	case storage.ValueInteger:
		return new(big.Rat).SetInt64(value.Integer), true
	case storage.ValueDecimal:
		parsed, ok := new(big.Rat).SetString(value.Decimal)
		return parsed, ok
	case storage.ValueString:
		parsed, ok := new(big.Rat).SetString(value.String)
		return parsed, ok
	default:
		return nil, false
	}
}

func summaryDecimalString(value *big.Rat) string {
	if value.IsInt() {
		return value.Num().String()
	}
	numerator := new(big.Int).Set(value.Num())
	denominator := new(big.Int).Set(value.Denom())
	sign := ""
	if numerator.Sign() < 0 {
		sign = "-"
		numerator.Abs(numerator)
	}
	twos := 0
	fives := 0
	two := big.NewInt(2)
	five := big.NewInt(5)
	zero := new(big.Int)
	for {
		quotient, rem := new(big.Int).QuoRem(denominator, two, new(big.Int))
		if rem.Cmp(zero) != 0 {
			break
		}
		denominator = quotient
		twos++
	}
	for {
		quotient, rem := new(big.Int).QuoRem(denominator, five, new(big.Int))
		if rem.Cmp(zero) != 0 {
			break
		}
		denominator = quotient
		fives++
	}
	if denominator.Sign() == 1 && denominator.Cmp(big.NewInt(1)) == 0 {
		scale := twos
		if fives > scale {
			scale = fives
		}
		multiplier := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
		scaled := new(big.Int).Mul(numerator, multiplier)
		scaled.Quo(scaled, value.Denom())
		text := scaled.String()
		if scale == 0 {
			return sign + text
		}
		if len(text) <= scale {
			text = strings.Repeat("0", scale-len(text)+1) + text
		}
		point := len(text) - scale
		return strings.TrimRight(strings.TrimRight(sign+text[:point]+"."+text[point:], "0"), ".")
	}
	return strings.TrimRight(strings.TrimRight(value.FloatString(18), "0"), ".")
}

func summaryNumericValue(value storage.Value) (float64, bool) {
	switch value.Kind {
	case storage.ValueInteger:
		return float64(value.Integer), true
	case storage.ValueDecimal:
		parsed, err := strconv.ParseFloat(value.Decimal, 64)
		return parsed, err == nil
	case storage.ValueString:
		parsed, err := strconv.ParseFloat(value.String, 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}

// ValidateSummaryUpdate evaluates the validation rules of a parent whose roll-up
// changed, after its before trigger. It reports every rule that refuses it: the
// ones with an error field first, all with the field of the first.
//
// NATIVE parent_refusal/org.tsv twoInsert, duoA, duoB and chgInsert, @IsTest at 50.0, 62.0, 67.0 and 68.0
func (e *Engine) ValidateSummaryUpdate(update SummaryUpdate, record storage.Record) Result {
	definition := e.Org.Objects[update.Object].Definition
	var failures []Result
	for _, rule := range e.activeValidationRules(update.Object, definition) {
		if err := e.validationRuleError(rule, definition, record, &update.Before, false, true); err != nil {
			failures = append(failures, resultFromError("", err))
		}
	}
	if len(failures) == 0 {
		return Result{Success: true}
	}
	slices.SortStableFunc(failures, func(a, b Result) int {
		return cmp.Compare(min(len(b.Fields), 1), min(len(a.Fields), 1))
	})
	refusal := failures[0]
	for _, failure := range failures[1:] {
		for _, rule := range failure.Errors {
			rule.Fields = slices.Clone(refusal.Fields)
			refusal.Errors = append(refusal.Errors, rule)
		}
	}
	return refusal
}

// MayRefuseSummaryUpdate reports whether an object has an active validation rule.
func (e *Engine) MayRefuseSummaryUpdate(object string) bool {
	return slices.ContainsFunc(e.Org.Objects[object].Definition.ValidationRules, func(rule storage.ValidationRule) bool { return rule.Active })
}

// SummaryParents returns the objects whose roll-ups a row of childObject changes.
func (e *Engine) SummaryParents(childObject string) []string {
	var parents []string
	for _, relation := range e.summaryRelationsForChild(childObject) {
		if !slices.Contains(parents, relation.parentObject) {
			parents = append(parents, relation.parentObject)
		}
	}
	return parents
}

// FromChildDelete reports whether a submitted child asked for this update
// while its parent was still live. A cascade or a change to a lower total
// is not a direct delete.
func (u SummaryUpdate) FromChildDelete() bool {
	for _, cause := range u.causes {
		if cause.after == nil && cause.before != nil && cause.before.System.CascadeDeletedByID == "" {
			return true
		}
	}
	return false
}

// CausedOnlyBy reports whether no other row requested this update.
func (u SummaryUpdate) CausedOnlyBy(rows map[storage.ID]bool) bool {
	for id := range u.causes {
		if !rows[id] {
			return false
		}
	}
	return true
}

// UndoSummaryUpdate takes back a refused parent and what it added to the
// roll-ups over it.
func (l *SummaryLanding) UndoSummaryUpdate(update SummaryUpdate) {
	e := l.engine
	storage.EnsureMutableObjectRecords(e.Org, update.Object)
	object := e.Org.Objects[update.Object]
	id, stored, ok := storage.LookupRecordByID(object.Records, update.Before.ID)
	if !ok {
		return
	}
	object.PutRecord(id, update.Before.Clone())
	e.Org.Objects[update.Object] = object
	// ReleaseSummaryHold already added the refused contribution to outer
	// totals. Apply the inverse change to those same holds.
	// NATIVE parent_self_update/org.tsv rollup1 and other1.
	undo := Engine{Org: e.Org, SummaryByChild: e.SummaryByChild, IsolationJournal: e.IsolationJournal}
	undo.recalculateSummaryFieldsForChildren(update.Object, stored, update.Before)
	for _, above := range undo.TakeSummaryUpdates() {
		for _, name := range above.changed {
			field := e.Org.Objects[above.Object].Definition.Fields[name]
			if !strings.EqualFold(field.SummaryOperation, "sum") && !strings.EqualFold(field.SummaryOperation, "count") {
				continue
			}
			key := summaryHoldKey(above.Object, above.After.ID, name)
			before, now := e.storedSummaryValue(above.Before, name, field), e.storedSummaryValue(above.After, name, field)
			// A move recounts the live children. Undo just what reached
			// the outer total, leaving its own pending rows out.
			row := summaryHoldKey(update.Object, update.After.ID, "")
			if change, ok := e.summaryCarried[summaryContribution{row, key}]; ok {
				before, now = change.After, change.Before
			}
			for i := slices.Index(e.Org.SummaryHolds, l.hold) - 1; i >= 0; i-- {
				outer := e.Org.SummaryHolds[i]
				current, ok := outer.Values[key]
				if !ok || outer.Dropped[key] {
					continue
				}
				if value, ok := addSummaryDelta(current, before, now); ok {
					outer.Values[key] = value
				}
				if !outer.Landing {
					break
				}
			}
		}
	}
}

// SummaryForeignKeys returns the fields through which a child's rows roll up to
// parentObject.
func (e *Engine) SummaryForeignKeys(childObject, parentObject string) []string {
	if canonical, ok := storage.ResolveObjectName(*e.Org, childObject); ok {
		childObject = canonical
	}
	var fields []string
	for _, relation := range e.summaryRelationsForChild(childObject) {
		if strings.EqualFold(relation.parentObject, parentObject) && !slices.Contains(fields, relation.fkFieldName) {
			fields = append(fields, relation.fkFieldName)
		}
	}
	return fields
}

// RowsTakenBack sets the roll-ups of the parents that rows belong to, or did
// before the caller took the rows out of the store or put the old ones back.
func (e *Engine) RowsTakenBack(childObject string, childRecords []storage.Record) {
	e.recalculateSummaryFieldsForChildren(childObject, childRecords...)
	e.settleSummaryUpdates(true)
}

// settleSummaryUpdates is the one place that asks the queued parents again after a
// row, or all that a statement did, was taken back: by a refusal, an exception or
// a rollback to a savepoint. It compares the queue with the store, so it does not
// have to know what happened. A parent whose roll-ups are as they were stays only
// for a row that is still saved and asks for that by itself.
//
// Without all it looks at the parents whose roll-ups never changed. This is how
// every statement takes its queue.
func (e *Engine) settleSummaryUpdates(all bool) {
	if e.Org == nil || len(e.summaryOrder) == 0 {
		return
	}
	e.summaryOrder = slices.DeleteFunc(e.summaryOrder, func(key string) bool {
		update, ok := e.summaryUpdates[key]
		if !ok || !all && (update.Changed() || len(update.causes) == 0) {
			return false
		}
		_, stored, ok := storage.LookupRecordByID(e.Org.Objects[update.Object].Records, update.After.ID)
		if ok && e.summariesDiffer(update, stored) {
			update.After = stored.Clone()
			e.summaryUpdates[key] = update
			return false
		}
		for id, cause := range update.causes {
			if ok && e.stillTouches(id, cause, update) {
				return false
			}
		}
		delete(e.summaryUpdates, key)
		return true
	})
}

// summariesDiffer compares the roll-ups that the statement changed, or all if it
// is not known which.
func (e *Engine) summariesDiffer(update SummaryUpdate, stored storage.Record) bool {
	fields := e.Org.Objects[update.Object].Definition.Fields
	differs := func(name string, field storage.Field) bool {
		return !sameSummaryValue(e.storedSummaryValue(update.Before, name, field), e.storedSummaryValue(stored, name, field))
	}
	if update.Changed() || len(update.causes) > 0 {
		return slices.ContainsFunc(update.changed, func(name string) bool { return differs(name, fields[name]) })
	}
	for name, field := range fields {
		if field.Type == storage.FieldSummary && differs(name, field) {
			return true
		}
	}
	return false
}

// stillTouches reports whether a row, as it is stored now, asks for the update of a
// parent whose roll-ups are what they were before the statement.
func (e *Engine) stillTouches(id storage.ID, cause summaryCause, update SummaryUpdate) bool {
	_, stored, ok := storage.LookupRecordByID(e.Org.Objects[cause.object].Records, id)
	switch {
	case !ok:
		if cause.before == nil {
			return false // Its insert was taken back.
		}
	case !stored.System.IsDeleted:
		cause.after = &stored
	case cause.undeleted:
		return false
	}
	return slices.ContainsFunc(e.summaryRelationsForChild(cause.object), func(relation summaryRelation) bool {
		total, ok := update.Before.Fields[relation.parentField]
		if !ok {
			total = storage.NullValue()
		}
		return relation.parentObject == update.Object && cause.touches(e, cause.object, relation, update.Before.ID, total)
	})
}

func summaryValuesEqual(a, b storage.Value) bool {
	x, ok1 := summaryNumericRat(a)
	y, ok2 := summaryNumericRat(b)
	return ok1 && ok2 && x.Cmp(y) == 0
}

// PeekSummaryUpdates returns the pending parent roll-up updates without
// taking them.
func (e *Engine) PeekSummaryUpdates() []SummaryUpdate {
	if e == nil || len(e.summaryOrder) == 0 {
		return nil
	}
	updates := make([]SummaryUpdate, 0, len(e.summaryOrder))
	for _, key := range e.summaryOrder {
		if update, ok := e.summaryUpdates[key]; ok {
			updates = append(updates, update)
		}
	}
	return updates
}

// RequeueSummaryUpdates puts parent updates back so the parent's triggers run
// again for a later group of the same statement.
func (e *Engine) RequeueSummaryUpdates(updates []SummaryUpdate) {
	if e == nil {
		return
	}
	for _, update := range updates {
		key := strings.ToLower(update.Object) + "\x00" + strings.ToLower(string(update.After.ID))
		if e.summaryUpdates == nil {
			e.summaryUpdates = make(map[string]SummaryUpdate)
		}
		if _, exists := e.summaryUpdates[key]; !exists {
			e.summaryOrder = append(e.summaryOrder, key)
		}
		e.summaryUpdates[key] = update
	}
}

// HeldSummaryDiffersFromLive reports whether the hold's values for any held
// roll-up differ from the stored value, that is, whether the statement still
// has a change to land.
func (e *Engine) HeldSummaryDiffersFromLive() bool {
	if e == nil || e.Org == nil || e.summaryHold == nil {
		return false
	}
	for _, held := range e.summaryHoldRelations {
		now, ok := e.evaluateSummaryFieldBatch(held.relation, held.parentIDs)
		if !ok {
			continue
		}
		for id := range held.parentIDs {
			key := summaryHoldKey(held.relation.parentObject, id, held.relation.parentField)
			value, in := e.summaryHold.Values[key]
			if !in || e.summaryHold.Dropped[key] {
				continue
			}
			if !summaryValuesEqual(value, now[id]) {
				return true
			}
		}
	}
	return false
}

// MarkSummaryHoldUpsert marks the hold as spanning an upsert's groups.
func (e *Engine) MarkSummaryHoldUpsert() {
	if e != nil && e.summaryHold != nil {
		e.summaryHold.Upsert = true
	}
}

// summaryParentKeys names the pending-update keys of the parents these child
// records belong to.
func (e *Engine) summaryParentKeys(records []storage.Record) map[string]bool {
	keys := make(map[string]bool)
	if e == nil || e.Org == nil {
		return keys
	}
	for _, record := range records {
		child, ok := storage.ResolveObjectName(*e.Org, record.Object)
		if !ok {
			child = record.Object
		}
		candidates := []storage.Record{record}
		if _, stored, found := storage.LookupRecordByID(e.Org.Objects[child].Records, record.ID); found {
			candidates = append(candidates, stored)
		}
		for _, relation := range e.summaryRelationsForChild(child) {
			parentIDs := canonicalSummaryParentIDs(e.Org.Objects[relation.parentObject].Records, summaryParentIDs(candidates, relation.fkFieldName))
			for id := range parentIDs {
				keys[strings.ToLower(relation.parentObject)+"\x00"+strings.ToLower(string(id))] = true
			}
		}
	}
	// The parents of these parents, where they roll up a held value.
	for _, held := range e.summaryHoldRelations {
		if !held.above {
			continue
		}
		// A COUNT can depend on the lower roll-up through its filter alone.
		child := e.summaryHoldRelations[held.below].relation.parentObject
		for _, row := range e.Org.Objects[child].Records {
			if !keys[strings.ToLower(child)+"\x00"+strings.ToLower(string(row.ID))] {
				continue
			}
			for id := range canonicalSummaryParentIDs(e.Org.Objects[held.relation.parentObject].Records, summaryParentIDs([]storage.Record{row}, held.relation.fkFieldName)) {
				keys[strings.ToLower(held.relation.parentObject)+"\x00"+strings.ToLower(string(id))] = true
			}
		}
	}
	return keys
}

// SetSummaryTakeScope limits TakeSummaryUpdates to the parents of these child
// records; the others stay pending.
func (e *Engine) SetSummaryTakeScope(records []storage.Record) {
	if e == nil {
		return
	}
	e.summaryTakeScope = e.summaryParentKeys(records)
}

// ClearSummaryTakeScope makes TakeSummaryUpdates take every parent again.
func (e *Engine) ClearSummaryTakeScope() {
	if e != nil {
		e.summaryTakeScope = nil
	}
}

// renderSummaryUpdate remembers a parent update of an upsert whose hold is still
// in effect: a later group starts from it (review_round7 b_single, b_two).
func (e *Engine) renderSummaryUpdate(update *SummaryUpdate) {
	if !slices.ContainsFunc(e.summaryHoldRelations, func(held heldSummaryRelation) bool {
		return strings.EqualFold(held.relation.parentObject, update.Object) && held.parentIDs[update.After.ID]
	}) {
		return
	}
	if e.summaryRendered == nil {
		e.summaryRendered = make(map[string]storage.Record)
	}
	key := strings.ToLower(update.Object) + "\x00" + strings.ToLower(string(update.After.ID))
	if _, seen := e.summaryRendered[key]; !seen {
		e.summaryRenderedOrder = append(e.summaryRenderedOrder, key)
	}
	e.summaryRendered[key] = update.After.Clone()
}

// RequeueRenderedSummaryUpdates fires a parent again for a later group when
// that group's children belong to it and its held roll-up still differs from
// the stored one.
func (e *Engine) RequeueRenderedSummaryUpdates(records []storage.Record) {
	if e == nil || e.Org == nil || e.summaryHold == nil || len(e.summaryRendered) == 0 {
		return
	}
	scope := e.summaryParentKeys(records)
	// Refire in the order the insert pass fired, not in map order.
	for _, key := range e.summaryRenderedOrder {
		rendered := e.summaryRendered[key]
		if !scope[key] || !e.heldSummaryDiffersForParent(rendered.Object, rendered.ID) {
			continue
		}
		objectName := rendered.Object
		_, stored, ok := storage.LookupRecordByID(e.Org.Objects[objectName].Records, rendered.ID)
		if !ok {
			continue
		}
		e.RequeueSummaryUpdates([]SummaryUpdate{{Object: objectName, Before: rendered.Clone(), After: stored.Clone()}})
	}
}

func (e *Engine) heldSummaryDiffersForParent(object string, id storage.ID) bool {
	for _, held := range e.summaryHoldRelations {
		if !strings.EqualFold(held.relation.parentObject, object) || !held.parentIDs[id] {
			continue
		}
		now, ok := e.evaluateSummaryFieldBatch(held.relation, map[storage.ID]bool{id: true})
		if !ok {
			continue
		}
		key := summaryHoldKey(held.relation.parentObject, id, held.relation.parentField)
		value, in := e.summaryHold.Values[key]
		if !in || e.summaryHold.Dropped[key] {
			continue
		}
		if !summaryValuesEqual(value, now[id]) {
			return true
		}
	}
	return false
}

// storedSummaryValue is a parent's stored roll-up. A SUM or COUNT that was never
// calculated, because the parent never had a child, is 0.
//
// NATIVE summary_first_child/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0
func (e *Engine) storedSummaryValue(parent storage.Record, name string, field storage.Field) storage.Value {
	return storedSummaryValue(e.Org, parent, name, field)
}

func storedSummaryValue(org *storage.OrgState, parent storage.Record, name string, field storage.Field) storage.Value {
	if value, ok := parent.Fields[name]; ok && value.Kind != storage.ValueNull {
		return value
	}
	operation := strings.ToLower(strings.TrimSpace(field.SummaryOperation))
	value, ok := summaryAccumulator{}.value(operation)
	if !ok || value.Kind == storage.ValueNull {
		return storage.NullValue()
	}
	child, summarized := splitSummaryQualifiedField(field.SummarizedField)
	if resolved, ok := storage.ResolveObjectName(*org, child); ok {
		child = resolved
	}
	definition := org.Objects[child].Definition
	if resolved, ok := storage.ResolveFieldName(definition, org.Namespace, summarized); ok {
		summarized = resolved
	}
	return summaryValueAtScale(value, summaryScale(operation, field, definition, summarized))
}
