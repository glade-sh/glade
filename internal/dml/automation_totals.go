package dml

import (
	"slices"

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
		return !storage.ValuesEqual(old, now)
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
