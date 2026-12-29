package dml

import (
	"slices"

	"github.com/glade-sh/glade/internal/storage"
)

// FlowSourceUpdate is a stored Update Records write of an after-save Flow to
// its own triggering record. Prior and Current bracket that element's write.
type FlowSourceUpdate struct {
	Object  string
	ID      storage.ID
	Prior   storage.Record
	Current storage.Record
	// Input is the element's own write, so a field it assigns to the value
	// the record already held still counts as written.
	Input storage.Record
	// Origin is the triggering record of the outermost interview of the
	// collecting save. A nested Flow (an interview of a record the outer
	// interview wrote) writes its own record, but a failure of that write
	// belongs to the outer source row, the record the caller saved.
	Origin storage.ID
	// skipped holds the place of an element whose filter did not hold.
	skipped bool
}

// SourceID names the saved row a failure of this write belongs to.
func (u FlowSourceUpdate) SourceID() storage.ID {
	if u.Origin != "" {
		return u.Origin
	}
	return u.ID
}

// CollectFlowSourceUpdates makes after-save Flows store a write to their own
// triggering record without its Apex triggers and automation, which the host
// then runs once per batch. The returned function ends the collection and
// returns the batches in the order of their first write.
//
// NATIVE flow_after_save_self_update_triggers/org.tsv: three interviews of
// one save write through one update (A3=3,B3=3), not three updates of one.
// Interviews run one after another here, so the n-th write of each record of
// an object stands for the n-th such element of the interviews.
func (e *Engine) CollectFlowSourceUpdates() func() [][]FlowSourceUpdate {
	outer, outerBase := e.flowSourceUpdates, e.flowSourceBase
	collected := []FlowSourceUpdate{}
	e.flowSourceUpdates = &collected
	e.flowSourceBase = len(e.flowSourceRecords)
	return func() [][]FlowSourceUpdate {
		e.flowSourceUpdates, e.flowSourceBase = outer, outerBase
		type key struct {
			object string
			round  int
		}
		var batches [][]FlowSourceUpdate
		index := make(map[key]int)
		rounds := make(map[string]int)
		for _, update := range collected {
			record := update.Object + "\x00" + string(storage.IDIdentityKey(update.ID))
			k := key{update.Object, rounds[record]}
			rounds[record]++
			at, found := index[k]
			if !found {
				at = len(batches)
				index[k] = at
				batches = append(batches, nil)
			}
			if !update.skipped {
				batches[at] = append(batches[at], update)
			}
		}
		return slices.DeleteFunc(batches, func(batch []FlowSourceUpdate) bool { return len(batch) == 0 })
	}
}

// BeginFlowSourceUpdateAutomation prepares the automation of one collected
// batch: record-triggered Flows do not run again for its records, and the
// other automation compares against the records as the Flow found them.
func (e *Engine) BeginFlowSourceUpdateAutomation(batch []FlowSourceUpdate) func() {
	guard, priors := len(e.flowReentryGuard), e.PriorRecords
	e.PriorRecords = make(map[storage.ID]storage.Record, len(batch))
	for _, update := range batch {
		e.flowReentryGuard = append(e.flowReentryGuard, update.ID)
		e.PriorRecords[update.ID] = update.Prior.Clone()
	}
	return func() {
		e.flowReentryGuard = e.flowReentryGuard[:guard]
		e.PriorRecords = priors
	}
}

// Snapshot each successful write before the next Flow element can replace it.
// NATIVE flow_after_save_self_update_triggers/org.tsv:2-9 runs the update
// triggers once per batch. Deferred batches need their own Trigger.new.
func (e *Engine) collectFlowSourceUpdate(record storage.Record) func(error) {
	object, name, err := e.object(record.Object)
	if err != nil {
		return func(error) {}
	}
	_, prior, found := storage.LookupRecordByID(object.Records, record.ID)
	if !found || prior.System.IsDeleted {
		return func(error) {}
	}
	prior = prior.Clone()
	prior.Object = name
	input := record.Clone()
	origin := prior.ID
	if e.flowSourceBase < len(e.flowSourceRecords) {
		origin = e.flowSourceRecords[e.flowSourceBase]
	}
	return func(err error) {
		if err == nil && e.flowSourceUpdates != nil {
			_, current, found := storage.LookupRecordByID(e.Org.Objects[name].Records, prior.ID)
			if !found {
				return
			}
			current.Object = name
			*e.flowSourceUpdates = append(*e.flowSourceUpdates, FlowSourceUpdate{Object: name, ID: prior.ID, Prior: prior, Current: current.Clone(), Input: input, Origin: origin})
		}
	}
}

// skipFlowSourceUpdate keeps the writes of the later elements of this interview in the
// batches of the same elements of the others.
func (e *Engine) skipFlowSourceUpdate(record storage.Record) {
	*e.flowSourceUpdates = append(*e.flowSourceUpdates, FlowSourceUpdate{Object: record.Object, ID: record.ID, skipped: true})
}

func (e *Engine) flowSourceUpdateMark() int {
	if e.flowSourceUpdates == nil {
		return 0
	}
	return len(*e.flowSourceUpdates)
}

// dropFlowSourceUpdates forgets writes that a failed element rolled back.
func (e *Engine) dropFlowSourceUpdates(mark int) {
	if e.flowSourceUpdates != nil && len(*e.flowSourceUpdates) > mark {
		*e.flowSourceUpdates = (*e.flowSourceUpdates)[:mark]
	}
}

// Preserve each explicit Update Records, including equal-value writes.
// NATIVE flow_fault_side_effects/org.tsv selfgood, selfmanybad.
func (e *Engine) storeFlowSourceElement(name string, def storage.ObjectDefinition, record storage.Record, fields []storage.WorkflowFieldUpdate) error {
	var rule storage.FlowRule
	for i := range def.FlowRules {
		if def.FlowRules[i].Name == name {
			rule = def.FlowRules[i]
			break
		}
	}
	input := storage.Record{ID: record.ID, Object: record.Object, Fields: map[string]storage.Value{}, ExplicitNulls: map[string]bool{}}
	for _, update := range fields {
		key, ok := storage.ResolveFieldName(def, e.Org.Namespace, update.Field)
		if !ok {
			continue
		}
		if value, found := record.Fields[key]; found {
			input.Fields[key] = value
		} else {
			input.ExplicitNulls[key] = true
		}
	}
	finish := e.collectFlowSourceUpdate(input)
	prior := e.Org.Objects[record.Object].Records[record.ID]
	err := e.storeFlowFieldUpdates(rule, record.Object, prior, record.Clone())
	finish(err)
	return err
}
