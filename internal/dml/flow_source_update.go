package dml

import "github.com/glade-sh/glade/internal/storage"

// FlowSourceUpdate is a stored Update Records write of an after-save Flow to
// its own triggering record. Prior is the record as that element found it.
type FlowSourceUpdate struct {
	Object string
	ID     storage.ID
	Prior  storage.Record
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
	outer := e.flowSourceUpdates
	collected := []FlowSourceUpdate{}
	e.flowSourceUpdates = &collected
	return func() [][]FlowSourceUpdate {
		e.flowSourceUpdates = outer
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
			batches[at] = append(batches[at], update)
		}
		return batches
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

// collectFlowSourceUpdate notes the record before the write. The returned
// function keeps the note only when the write succeeded.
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
	return func(err error) {
		if err == nil && e.flowSourceUpdates != nil {
			*e.flowSourceUpdates = append(*e.flowSourceUpdates, FlowSourceUpdate{Object: name, ID: prior.ID, Prior: prior})
		}
	}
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
