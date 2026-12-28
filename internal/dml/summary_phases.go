package dml

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// SummaryPhase is the part of a delete or undelete in which the rows of one child
// object reach their parents.
type SummaryPhase struct {
	Source  string
	Updates []SummaryUpdate
	engine  *Engine
	hold    *storage.SummaryHold
	landed  map[string]storage.Value
	changed map[string][]string
}

// SummaryPhases groups parent updates by the child object that caused them.
// A delete lands submitted rows before cascades. A restore lands them last.
// A single source needs no phases.
//
// In which order the objects come depends on the org: two new orgs with the same
// metadata differ. Here it is the order of their names.
//
// NATIVE cascade_parent_runs/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0, and
// rollup_random/org.tsv delA and undA cases at 62.0 and 68.0
func (e *Engine) SummaryPhases(op string, records []storage.Record, updates []SummaryUpdate) []*SummaryPhase {
	if (op != "delete" && op != "undelete") || len(records) == 0 {
		return nil
	}
	// The trigger views visit each submitted type in order of first appearance.
	var own []string
	for i, row := range records {
		if i > 0 && records[i-1].Object == row.Object {
			continue
		}
		name := row.Object
		if canonical, ok := storage.ResolveObjectName(*e.Org, name); ok {
			name = canonical
		}
		if !slices.Contains(own, name) {
			own = append(own, name)
		}
	}
	updates = slices.Clone(updates)
	for i, update := range updates {
		if len(update.from) == 0 {
			updates[i].from = own[:1]
		} else if len(update.from) > 1 {
			// A restored master's own totals reach its parents with the
			// master, even when an unrelated object came first.
			for _, name := range own {
				if slices.Contains(update.from, name) && update.onlyFromMaster(name) {
					updates[i].from = []string{name}
					break
				}
			}
		}
	}
	var causes []string
	for _, update := range updates {
		for _, cause := range update.from {
			if !slices.Contains(causes, cause) {
				causes = append(causes, cause)
			}
		}
	}
	if len(causes) < 2 {
		return nil
	}
	slices.SortFunc(causes, func(a, b string) int {
		i, j := slices.Index(own, a), slices.Index(own, b)
		if i >= 0 && j >= 0 {
			// NATIVE cascade_meter_views/org.tsv:82-145. Restore
			// unwinds the submitted types in reverse order.
			if op == "undelete" {
				return j - i
			}
			return i - j
		}
		if i >= 0 || j >= 0 {
			if (i >= 0) == (op == "delete") {
				return -1
			}
			return 1
		}
		if op == "undelete" {
			return strings.Compare(b, a)
		}
		return strings.Compare(a, b)
	})
	if op == "undelete" {
		causes = e.lowerSourcesFirst(causes)
	}
	phases := make([]*SummaryPhase, len(causes))
	for i := range phases {
		phases[i] = &SummaryPhase{Source: causes[i], engine: e, landed: map[string]storage.Value{}, changed: map[string][]string{}}
	}
	for _, update := range updates {
		definition := e.Org.Objects[update.Object].Definition
		row := summaryHoldKey(update.Object, update.After.ID, "")
		// Start from the stored result, including platform totals such as
		// Opportunity.Amount. Show hides only the pending roll-up fields.
		for _, cause := range update.from {
			i := slices.Index(causes, cause)
			part := update
			part.Before, part.After = update.Before.Clone(), update.After.Clone()
			phases[i].Updates = append(phases[i].Updates, part)
		}
		for name, field := range definition.Fields {
			if field.Type != storage.FieldSummary {
				continue
			}
			phase := slices.Index(causes, e.summaryFieldCause(update, name))
			if phase < 0 {
				continue
			}
			key := row + strings.ToLower(name)
			if value, ok := e.summaryLanded[key]; ok {
				phases[phase].landed[key] = value
			}
			object := strings.ToLower(update.Object)
			if !slices.Contains(phases[phase].changed[object], name) {
				phases[phase].changed[object] = append(phases[phase].changed[object], name)
			}
			old := e.storedSummaryValue(update.Before, name, definition.Fields[name])
			if value, ok := e.summaryLanded[key]; ok {
				old = value
			} else {
				old = e.outerHeldValue(key, old)
			}
			// Until its phase the roll-up reads as before.
			for _, earlier := range phases[:phase] {
				if earlier.hold == nil {
					earlier.hold = &storage.SummaryHold{Values: map[string]storage.Value{}, Landing: true}
				}
				earlier.hold.Values[key] = old
				earlier.hold.AddField(update.Object, name)
			}
		}
	}
	for i, cause := range causes {
		sortSummaryParents(phases[i].Updates, e.summaryObjectOrder(cause))
	}
	return phases
}

// lowerSourcesFirst moves the rows under a master in front of the master's own
// turn: the middle object of three updates before the top one. The captured
// rows order only the objects under one master, so this is the order of v0.5.4.
func (e *Engine) lowerSourcesFirst(causes []string) []string {
	var over func(string, string, map[string]bool) bool
	over = func(object, top string, seen map[string]bool) bool {
		if seen[object] {
			return false
		}
		seen[object] = true
		return slices.ContainsFunc(e.summaryRelationsForChild(object), func(relation summaryRelation) bool {
			return relation.parentObject == top || over(relation.parentObject, top, seen)
		})
	}
	ordered, left := make([]string, 0, len(causes)), slices.Clone(causes)
	for len(left) > 0 {
		next := max(slices.IndexFunc(left, func(top string) bool {
			return !slices.ContainsFunc(left, func(object string) bool { return object != top && over(object, top, map[string]bool{}) })
		}), 0)
		ordered, left = append(ordered, left[next]), slices.Delete(left, next, next+1)
	}
	return ordered
}

// Keep independent child objects in separate phases.
func (u SummaryUpdate) onlyFromMaster(name string) bool {
	for _, cause := range u.causes {
		if cause.object != name {
			return false
		}
	}
	return len(u.causes) > 0
}

// summaryObjectOrder is the order in which the parents over the rows of one
// object run.
func (e *Engine) summaryObjectOrder(object string) map[string]int {
	known := e.summaryObjects
	defer func() { e.summaryObjects = known }()
	e.summaryObjects = nil
	e.orderSummaryObjects(object)
	return e.summaryObjects
}

// Follow the same edges as recalculation, including filter inputs of a
// COUNT with no summarized field.
func (e *Engine) summaryFieldCause(update SummaryUpdate, field string) string {
	for _, source := range update.from {
		if e.reachesSummary(source, "", update.Object, field, nil) {
			return source
		}
	}
	return ""
}

func (e *Engine) reachesSummary(child, input, object, field string, path []string) bool {
	if slices.Contains(path, child) {
		return false
	}
	for _, relation := range e.summaryRelationsForChild(child) {
		if input != "" && !slices.Contains(relation.inputs, input) {
			continue
		}
		if relation.parentObject == object && relation.parentField == field {
			return true
		}
		if e.reachesSummary(relation.parentObject, relation.parentField, object, field, append(path, child)) {
			return true
		}
	}
	return false
}

// Begin hides the roll-ups of the later phases and starts the landing of this one.
// The function returned ends both.
func (p *SummaryPhase) Begin() (*SummaryLanding, func()) {
	e := p.engine
	// An undo must restore the start of this phase, including edits by
	// earlier phases and the stored totals of later ones.
	for i, update := range p.Updates {
		_, stored, ok := storage.LookupRecordByID(e.Org.Objects[update.Object].Records, update.Before.ID)
		if !ok {
			continue
		}
		before := stored.Clone()
		for _, name := range p.changed[strings.ToLower(update.Object)] {
			if v, ok := update.Before.Fields[name]; ok {
				before.Fields[name] = v
			} else {
				delete(before.Fields, name)
			}
		}
		p.Updates[i].Before = before
	}
	if p.hold != nil {
		e.Org.SummaryHolds = append(e.Org.SummaryHolds, p.hold)
	}
	e.summaryLanded, e.summaryLandedFields, e.summaryChanged = p.landed, p.changed, p.changed
	landing := e.BeginSummaryLanding(p.Updates)
	if p.hold != nil {
		landing.later = p.hold.Values
	}
	return landing, func() {
		landing.Remove()
		if i := slices.Index(e.Org.SummaryHolds, p.hold); p.hold != nil && i >= 0 {
			e.Org.SummaryHolds = append(e.Org.SummaryHolds[:i:i], e.Org.SummaryHolds[i+1:]...)
		}
	}
}
