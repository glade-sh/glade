package dml

import (
	"maps"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// automationTotal is a row whose automation changed what a roll-up reads.
type automationTotal struct {
	object        string
	before, after storage.Record
}

// noteAutomationTotals remembers a workflow or flow write to a source record
// for SettleAutomationTotals. Other writes cost the look at the input fields.
func (e *Engine) noteAutomationTotals(object string, before, after storage.Record) {
	changed := func(name string) bool {
		old, _ := before.GetField(name)
		now, _ := after.GetField(name)
		return !storage.SameContent(old, now)
	}
	for _, relation := range e.summaryRelationsForChild(object) {
		if changed(relation.fkFieldName) || slices.ContainsFunc(relation.inputs, func(name string) bool {
			return changed(name) || isFormulaBackedField(e.Org.Objects[object].Definition.Fields[name])
		}) {
			e.automationTotals = append(e.automationTotals, automationTotal{object, before, after})
			return
		}
	}
}

// NoteAutomationWrite remembers what the update triggers that automation started
// changed in a stored row, as noteAutomationTotals does for automation itself.
// Code saved before API 50 keeps the totals of v0.5.4.
func (e *Engine) NoteAutomationWrite(object string, before, after storage.Record) {
	if !e.EarlierRefusalsOnly {
		e.noteAutomationTotals(object, before, after)
	}
}

// BeginSourceAutomation says that the parents of this save have their turn after
// its automation. Until the function returned is called, LandAutomationTotals
// works. For the automation of a parent itself the landing of the parents over it
// does this (SummaryLanding.ParentEdits).
//
// Meanwhile the change of this save stays pending: queries and nested saves read
// the totals without it. A nested save gives the parent its own change, and the
// parent's turn for this save starts from what that one left.
//
// NATIVE nested_rollup/org.tsv afterInsert1, @IsTest at 50.0, 62.0, 67.0 and
// 68.0, has this for a save inside the triggers of the details.
func (e *Engine) BeginSourceAutomation() (end func()) {
	if e.EarlierRefusalsOnly || e.totalsLand {
		return func() {}
	}
	hold := &storage.SummaryHold{Values: make(map[string]storage.Value), Landing: true}
	e.totalsLand, e.pendingTotals = true, hold
	for _, key := range e.summaryOrder {
		update := e.summaryUpdates[key]
		for _, name := range update.changed {
			e.holdPendingTotal(update, name)
		}
	}
	e.Org.SummaryHolds = append(e.Org.SummaryHolds, hold)
	return func() {
		if i := slices.Index(e.Org.SummaryHolds, hold); i >= 0 {
			e.Org.SummaryHolds = append(e.Org.SummaryHolds[:i:i], e.Org.SummaryHolds[i+1:]...)
		}
		e.totalsLand, e.pendingTotals = false, nil
		if len(hold.Values) > 0 {
			landed := maps.Clone(e.summaryLanded)
			if landed == nil {
				landed = make(map[string]storage.Value, len(hold.Values))
			}
			maps.Copy(landed, hold.Values)
			e.summaryLanded = landed
		}
	}
}

// holdPendingTotal keeps a total as it was before this save.
func (e *Engine) holdPendingTotal(update SummaryUpdate, name string) {
	key := summaryHoldKey(update.Object, update.After.ID, name)
	if _, held := e.pendingTotals.Values[key]; held || e.pendingTotals.Dropped[key] {
		return
	}
	value, landed := e.summaryLanded[key]
	if !landed {
		value = e.outerHeldValue(key, e.storedSummaryValue(update.Before, name, e.Org.Objects[update.Object].Definition.Fields[name]))
	}
	e.pendingTotals.Values[key] = value
	e.pendingTotals.AddField(update.Object, name)
}

// LandAutomationTotals takes what automation has changed in the saved rows so far
// into the stored totals and into the queue of the parents. It comes before
// anything else can save: a nested save then does not take the change for its
// own. The parents' rules and update triggers read the final amount, and a
// parent whose total went back to the old one gets no turn. It costs one recount
// of these parents each time automation changed an input, and nothing otherwise.
//
// NATIVE ancestor_workflow_score/org.tsv allow1, refuse1 and move1 rows,
// @IsTest at 50.0, 62.0, 67.0 and 68.0: a workflow puts a summed field back and
// the parent over it sees only that value. Code saved before API 50 keeps the
// answer of v0.5.4.
func (e *Engine) LandAutomationTotals() {
	if len(e.automationTotals) == 0 || !e.totalsLand {
		return
	}
	e.touchSaveAttempt()
	changes := make(map[string][]summaryRowChange)
	rows := make(map[string][]storage.Record)
	seen := make(map[summaryRowKey]bool)
	var order []string
	for _, total := range e.automationTotals {
		key := summaryRowKey{total.object, total.after.ID}
		if seen[key] {
			continue
		}
		seen[key] = true
		// A trigger can have changed the row again, or a refusal took it back.
		_, stored, ok := storage.LookupRecordByID(e.Org.Objects[total.object].Records, total.after.ID)
		if !ok || stored.System.IsDeleted {
			continue
		}
		if changes[total.object] == nil {
			order = append(order, total.object)
		}
		before := total.before
		changes[total.object] = append(changes[total.object], summaryRowChange{before: &before, after: &stored, writes: 1})
		rows[total.object] = append(rows[total.object], before, stored)
	}
	e.automationTotals = nil
	for _, object := range order {
		// A queue of its own tells what the automation changed from what the
		// statement did.
		late := Engine{Org: e.Org, SummaryByChild: e.SummaryByChild, IsolationJournal: e.IsolationJournal}
		late.recalculateSummaries(object, changes[object], rows[object])
		e.orderSummaryObjects(object)
		for _, update := range late.TakeSummaryUpdates() {
			e.addSummaryUpdate(update)
		}
	}
	e.settleSummaryUpdates(true)
}

// JoinSave makes this save a part of the outer one: a process or a flow of that
// one writes the rows that it saves. The parents then have one turn, the outer
// one's. An outer save without BeginSourceAutomation is none to join.
//
// NATIVE workflow_total/org.tsv V and D methods, @IsTest at 50.0, 62.0, 67.0 and
// 68.0
func (e *Engine) JoinSave(outer *Engine) {
	if outer != nil && outer.pendingTotals != nil {
		e.partOf = outer
	}
}

// HandTotalsOver gives the parents that this save would ask to the outer one that
// it is a part of. What other saves inside it have landed counts as seen.
func (e *Engine) HandTotalsOver(object string) {
	outer := e.partOf
	if outer == nil || outer.pendingTotals == nil {
		return
	}
	outer.touchSaveAttempt()
	pending := outer.pendingTotals
	for key := range pending.Values {
		if value, ok := e.summaryLanded[key]; ok {
			pending.Values[key] = value
		}
	}
	outer.orderSummaryObjects(object)
	for _, update := range e.TakeSummaryUpdates() {
		for _, name := range update.changed {
			key := summaryHoldKey(update.Object, update.After.ID, name)
			if value, ok := e.summaryLanded[key]; ok && !pending.Dropped[key] {
				pending.Values[key] = value
				pending.AddField(update.Object, name)
			} else {
				outer.holdPendingTotal(update, name)
			}
		}
		outer.queueSummaryUpdate(update)
	}
	outer.settleSummaryUpdates(true)
}

// joinedTotals are the pending totals of the save that this one is a part of. It
// does not add its change to them: the parents have not seen it.
func (e *Engine) joinedTotals() *storage.SummaryHold {
	if e.partOf == nil {
		return nil
	}
	return e.partOf.pendingTotals
}

// addSummaryUpdate lands a later change of a parent in the holds of the enclosing
// statements and queues it.
func (e *Engine) addSummaryUpdate(update SummaryUpdate) {
	fields := e.Org.Objects[update.Object].Definition.Fields
	for _, changed := range update.changed {
		e.holdPendingTotal(update, changed)
		e.carryLateChange(update, changed, fields[changed])
	}
	e.queueSummaryUpdate(update)
}

// queueSummaryUpdate joins a change of a parent with the queued one, which keeps
// its first image.
func (e *Engine) queueSummaryUpdate(update SummaryUpdate) {
	name := strings.ToLower(update.Object)
	for _, changed := range update.changed {
		if e.summaryChanged == nil {
			e.summaryChanged = make(map[string][]string)
		}
		if !slices.Contains(e.summaryChanged[name], changed) {
			e.summaryChanged[name] = append(e.summaryChanged[name], changed)
		}
	}
	key := summaryUpdateKey(update.Object, update.After.ID)
	known, queued := e.summaryUpdates[key]
	if !queued {
		if e.summaryUpdates == nil {
			e.summaryUpdates = make(map[string]SummaryUpdate)
		}
		e.summaryOrder = append(e.summaryOrder, key)
		e.summaryUpdates[key] = update
		return
	}
	known.After = update.After
	for _, changed := range update.changed {
		if !slices.Contains(known.changed, changed) {
			known.changed = append(slices.Clip(known.changed), changed)
		}
	}
	for id, cause := range update.causes {
		if first, again := known.causes[id]; again {
			cause.before, cause.undeleted = first.before, first.undeleted
		}
		if known.causes == nil {
			known.causes = make(map[storage.ID]summaryCause)
		}
		known.causes[id] = cause
	}
	e.summaryUpdates[key] = known
}

// carryLateChange adds a change that came after ReleaseSummaryHold to the values
// that the enclosing statements hold, as carrySummaryDeltaOut does.
func (e *Engine) carryLateChange(update SummaryUpdate, name string, field storage.Field) {
	if len(e.Org.SummaryHolds) < 2 {
		return // The one is the hold of this save itself.
	}
	key := summaryHoldKey(update.Object, update.After.ID, name)
	before, now := e.storedSummaryValue(update.Before, name, field), e.storedSummaryValue(update.After, name, field)
	op := strings.ToLower(strings.TrimSpace(field.SummaryOperation))
	for i := len(e.Org.SummaryHolds) - 1; i >= 0; i-- {
		outer := e.Org.SummaryHolds[i]
		current, held := outer.Values[key]
		if outer == e.pendingTotals || outer == e.joinedTotals() || !held || outer.Dropped[key] {
			continue
		}
		for id, cause := range update.causes {
			if e.summaryBusy(summaryHoldKey(cause.object, id, ""), i) {
				// It lands when the triggers of the row below are through.
				return
			}
		}
		next, ok := addSummaryDelta(current, before, now)
		if !ok || op != "sum" && op != "count" {
			next = now
		}
		outer.Values[key] = next
		if !outer.Landing {
			return
		}
	}
}

// SettleAutomationTotals ends a save. Its automation writes past the roll-ups,
// so the stored totals on every level over those rows are counted again. No
// trigger runs for it. What the parents' triggers saw during the save stays.
//
// NATIVE ancestor_workflow_score/org.tsv: the ancestor stores the final value.
func (e *Engine) SettleAutomationTotals() {
	if len(e.automationTotals) == 0 {
		return
	}
	rows := make(map[string][]storage.Record)
	var order []string
	for _, total := range e.automationTotals {
		if rows[total.object] == nil {
			order = append(order, total.object)
		}
		rows[total.object] = append(rows[total.object], total.before, total.after)
	}
	e.automationTotals = nil
	// The queue of this engine asks for parent triggers. These writes do not.
	quiet := Engine{Org: e.Org, SummaryByChild: e.SummaryByChild, IsolationJournal: e.IsolationJournal}
	for _, object := range order {
		quiet.settleTotalsOver(object, rows[object], map[string]bool{object: true})
	}
}

// settleTotalsOver goes up even from a total that is already right, because the
// one over it can still hold the value from before.
func (e *Engine) settleTotalsOver(object string, rows []storage.Record, path map[string]bool) {
	e.recalculateSummaryFieldsForChildren(object, rows...)
	above := make(map[string]map[storage.ID]bool)
	var order []string
	for _, relation := range e.summaryRelationsForChild(object) {
		parent := relation.parentObject
		if path[parent] || len(e.summaryRelationsForChild(parent)) == 0 {
			continue
		}
		if above[parent] == nil {
			above[parent] = make(map[storage.ID]bool)
			order = append(order, parent)
		}
		for id := range summaryParentIDs(rows, relation.fkFieldName) {
			above[parent][id] = true
		}
	}
	for _, parent := range order {
		var parents []storage.Record
		for id := range above[parent] {
			if _, stored, ok := storage.LookupRecordByID(e.Org.Objects[parent].Records, id); ok && !stored.System.IsDeleted {
				parents = append(parents, stored)
			}
		}
		if len(parents) != 0 {
			path[parent] = true
			e.settleTotalsOver(parent, parents, path)
			delete(path, parent)
		}
	}
}
