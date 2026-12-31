package dml

import (
	"slices"
	"sort"

	"github.com/glade-sh/glade/internal/storage"
)

// Salesforce runs an element for all interviews of a save before the next one,
// up to 200 rows a statement (NATIVE flow_batch_visits/org.tsv:2-5 and
// flow_fault_chunks/org.tsv runflow200t4 istest 50.0 62.0 67.0 68.0). A Create
// Records row whose Id nothing reads waits in flowWriteBatch.creates while its
// interview goes on. For the others the interview stops at the element, and the
// round saves the rows of all interviews with one insert. No row covers a save by
// Apex saved before API 50: there each interview still sees what the interviews
// before it created, as in v0.5.4, at a statement for each.

// flowCreateRound has the rows of one Create Records element in a round.
type flowCreateRound struct {
	path    string
	element flowQueryKey // Of a flow before a delete.
	rows    []storage.Record
	results []Result
	err     error
}

// waits reports that the running interview can stop until the round ends.
func (b *flowWriteBatch) waits() bool {
	return b != nil && (b.rounds || b.deleteRounds) && b.frame != nil && b.frame.pause != nil
}

// await stops the running interview until the round has saved and called what it
// waits for. A round that only saves staged creates, because their interviews go
// on to an element that can observe them, comes in between: those interviews then
// reach the element that the others wait at. The batch is nil outside a save.
func (b *flowWriteBatch) await(pause func() bool) bool {
	for {
		if !pause() {
			return false
		}
		if b == nil || !b.settled {
			return true
		}
	}
}

// shown reports a staged row that the running interview of source has to see:
// its own, or one of an earlier flow or round. The other rows of this round
// belong to elements that Salesforce runs together with the next one.
func (b *flowWriteBatch) shown(row *FlowCreateRow, source storage.ID) bool {
	return row.flow != b.flow || row.round != b.round || row.Source == source
}

// showFlowCreates saves the staged rows that the next element can observe. If
// the interview staged one in this round, it waits for those of the others, and
// so does an interview that comes to such an element after it.
func (e *Engine) showFlowCreates() error {
	b := e.flowBatch
	if b == nil || len(b.creates) == 0 {
		return nil
	}
	if e.flowDepth != 1 || len(e.flowSourceRecords) == 0 || e.EarlierRefusalsOnly {
		return e.saveStagedFlowCreates()
	}
	source := e.flowSourceRecords[len(e.flowSourceRecords)-1]
	if b.waits() && (b.settle || slices.ContainsFunc(b.creates, func(row FlowCreateRow) bool {
		return row.Source == source && row.flow == b.flow && row.round == b.round
	})) {
		b.settle = true
		if !b.frame.pause() {
			return errFlowStopped
		}
		return nil
	}
	var shown, later []FlowCreateRow
	for i := range b.creates {
		if b.shown(&b.creates[i], source) {
			shown = append(shown, b.creates[i])
		} else {
			later = append(later, b.creates[i])
		}
	}
	if len(shown) == 0 {
		return nil
	}
	b.creates = later
	return e.saveFlowCreateRows(shown)
}

// beforeFlowCreate saves the staged rows that the triggers of a create can
// query. In a round they save first when the round ends.
func (e *Engine) beforeFlowCreate() error {
	b := e.flowBatch
	if !b.waits() || len(e.flowSourceRecords) == 0 {
		return e.saveStagedFlowCreates()
	}
	source := e.flowSourceRecords[len(e.flowSourceRecords)-1]
	for i := range b.creates {
		if b.shown(&b.creates[i], source) {
			b.settle = true
			break
		}
	}
	return nil
}

// insertFlowCreate saves the rows of a Create Records element and gives them
// their Ids. In a round the rows of all interviews at the element save together.
// It returns the position of a refused row.
func (e *Engine) insertFlowCreate(create storage.FlowRecordCreate, records []storage.Record) (int, error) {
	b := e.flowBatch
	if len(records) == 0 || !b.waits() || e.FlowDML == nil || e.InvocableFlowRecordCreator != nil {
		return e.insertInvocableFlowRecords(records)
	}
	path := b.frame.savePath + create.Name
	at := slices.IndexFunc(b.waiting, func(g *flowCreateRound) bool { return g.path == path })
	if at < 0 {
		at = len(b.waiting)
		b.waiting = append(b.waiting, &flowCreateRound{path: path, element: e.flowElement})
	}
	group := b.waiting[at]
	start := len(group.rows)
	group.rows = append(group.rows, records...)
	if !b.await(b.frame.pause) {
		return 0, errFlowStopped
	}
	return group.take(start, records)
}

// take gives one interview the result of its own rows.
func (g *flowCreateRound) take(start int, records []storage.Record) (int, error) {
	if g.err != nil {
		return 0, g.err
	}
	results := g.results[min(start, len(g.results)):min(start+len(records), len(g.results))]
	for i, result := range results {
		if !result.Success && result.Error != "" {
			return i, flowInsertFailure(result)
		}
	}
	for i, result := range results {
		if !result.Success {
			// An empty slot in the failure list of a trigger: another row's
			// refusal kept this one back.
			at := slices.IndexFunc(g.results, func(r Result) bool { return !r.Success && r.Error != "" })
			if at >= 0 {
				return i, flowInsertFailure(g.results[at])
			}
			continue
		}
		records[i].ID = result.ID
	}
	return 0, nil
}

// saveFlowCreateRounds saves the elements that interviews stopped at.
func (e *Engine) saveFlowCreateRounds() {
	groups := e.flowBatch.waiting
	e.flowBatch.waiting = nil
	element := e.flowElement
	defer func() { e.flowElement = element }()
	for _, group := range groups {
		e.flowElement = group.element
		group.results, group.err = e.insertFlowBatch(group.rows)
	}
}

// insertFlowBatch inserts rows of one or more interviews. A refused row leaves
// the others saved, as in the insert that ends the save.
func (e *Engine) insertFlowBatch(rows []storage.Record) ([]Result, error) {
	previous := e.flowDepth
	e.flowDepth = max(previous, 1)
	defer func() { e.flowDepth = previous }()
	options := Options{
		RecordTriggeredFlowCreate: true,
		EnforceDuplicateRules:     true,
		AllowDuplicateSave:        e.Options.AllowDuplicateSave,
	}
	if e.flowBatch != nil && (e.flowBatch.deferred || e.flowBatch.deleteRounds) {
		// A deferred path saves like the flow of another transaction, and a flow
		// before a delete as where nothing makes its interviews wait.
		options = Options{independentFlowRows: true}
	}
	results, _, err := e.runFlowDML("insert", rows, options)
	return results, err
}

// flowCreateBatches groups staged rows into inserts. One insert has the rows of
// one element, for all interviews that reach it. An interview's rows keep the
// order of its elements, as the triggers of a later one can query the earlier.
func flowCreateBatches(rows []FlowCreateRow) [][]int {
	return batchFlowCreates(rows, func(row *FlowCreateRow) string { return row.element }, false)
}

// batchFlowCreates groups rows with one key, and keeps the order of each
// source's visits. With together, following visits of a source with one key share
// a group. A key that another source reaches later waits for it if it can.
func batchFlowCreates(rows []FlowCreateRow, key func(*FlowCreateRow) string, together bool) [][]int {
	type unit struct {
		key   string
		visit int
		rows  []int
	}
	units := make(map[storage.ID][]unit)
	var sources []storage.ID
	for i := range rows {
		row := &rows[i]
		own, k := units[row.Source], key(row)
		if len(own) == 0 {
			sources = append(sources, row.Source)
		}
		if n := len(own); n > 0 && (own[n-1].visit == row.visit || together && own[n-1].key == k) {
			own[n-1].rows, own[n-1].visit = append(own[n-1].rows, i), row.visit
			continue
		}
		units[row.Source] = append(own, unit{k, row.visit, []int{i}})
	}
	waits := func(k string) bool {
		return slices.ContainsFunc(sources, func(source storage.ID) bool {
			own := units[source]
			return own[0].key != k && slices.ContainsFunc(own, func(u unit) bool { return u.key == k })
		})
	}
	var batches [][]int
	for len(sources) > 0 {
		next := units[sources[0]][0].key
		tried := make(map[string]bool)
		for _, source := range sources {
			if k := units[source][0].key; !tried[k] {
				if !waits(k) {
					next = k
					break
				}
				tried[k] = true
			}
		}
		var batch []int
		left := sources[:0]
		for _, source := range sources {
			if units[source][0].key == next {
				batch = append(batch, units[source][0].rows...)
				units[source] = units[source][1:]
			}
			if len(units[source]) > 0 {
				left = append(left, source)
			}
		}
		sources = left
		slices.Sort(batch)
		batches = append(batches, batch)
	}
	return batches
}

// flowCreateVisits has an insert for each visit to an element, as in v0.5.4.
func flowCreateVisits(rows []FlowCreateRow) [][]int {
	var batches [][]int
	for i := range rows {
		if i == 0 || rows[i].visit != rows[i-1].visit {
			batches = append(batches, nil)
		}
		batches[len(batches)-1] = append(batches[len(batches)-1], i)
	}
	return batches
}

// saveFlowCreateRows saves staged rows before the save ends. The first refused
// row in staging order gives the error, as when each interview saved its rows in
// turn, together with the other rows that its insert refused.
func (e *Engine) saveFlowCreateRows(rows []FlowCreateRow) error {
	var fault error
	cut := len(rows)
	batches := flowCreateBatches(rows)
	if e.EarlierRefusalsOnly {
		batches = flowCreateVisits(rows)
	}
	for _, batch := range batches {
		batch = batch[:sort.SearchInts(batch, cut)]
		if len(batch) == 0 {
			continue
		}
		records := make([]storage.Record, len(batch))
		for k, i := range batch {
			records[k] = rows[i].Record
		}
		results, err := e.insertFlowBatch(records)
		if err != nil {
			return rows[batch[0]].flushFault(err)
		}
		var recoveries []FlowCreateRow
		var faults []error
		for k, i := range batch {
			if k >= len(results) || results[k].Success || results[k].Error == "" {
				continue
			}
			cause := flowInsertFailure(results[k])
			var refusal error
			if rows[i].recovery == nil {
				refusal = rows[i].flushFault(cause)
			} else {
				next, err := rows[i].recovery(cause)
				if err == nil {
					next.visit, next.Source = i, rows[i].Source
					recoveries = append(recoveries, next)
					continue
				}
				refusal = err
			}
			if len(faults) == 0 {
				cut = i
			}
			faults = append(faults, refusal)
		}
		if len(faults) > 0 {
			fault = JoinFlowRefusals(faults)
			continue
		}
		if len(recoveries) > 0 {
			if err := e.saveFlowCreateRows(recoveries); err != nil {
				return err
			}
		}
	}
	return fault
}

// flowRowRefusals are the interviews that one insert refused. It reads as the
// first of them, and FlowRowFailure names all.
type flowRowRefusals struct {
	first error
	rows  *ProcessFailure
}

func (f *flowRowRefusals) Error() string { return f.first.Error() }
func (f *flowRowRefusals) Unwrap() error { return f.first }

// JoinFlowRefusals gives the refusals of one insert back together, so that a
// partial save retries once without all of them. An error that ends the whole
// save stays alone.
func JoinFlowRefusals(faults []error) error {
	if len(faults) == 1 {
		return faults[0]
	}
	all := &ProcessFailure{Failed: make(map[storage.ID]bool), RowResults: make(map[storage.ID]Result)}
	for _, fault := range faults {
		rows, ok := FlowRowFailure(fault)
		if !ok {
			return faults[0]
		}
		if len(all.Failed) == 0 {
			all.Result = rows.Result
		}
		for id := range rows.Failed {
			if all.Failed[id] {
				continue
			}
			all.Failed[id] = true
			row, own := rows.RowResults[id]
			if !own {
				row = rows.Result
			}
			all.RowResults[id] = row
		}
	}
	return &flowRowRefusals{first: faults[0], rows: all}
}

// flowCreatesNeedRounds reports a flow whose interviews have to stop at a Create
// Records element, or after one: it is not a create that can stay staged
// (flowRuleBatchableCreates), or a later element can observe the row.
func (e *Engine) flowCreatesNeedRounds(rule storage.FlowRule) bool {
	if e.FlowDML == nil || e.EarlierRefusalsOnly || terminalCreateRecovery(rule) {
		return false
	}
	type visit struct {
		first   *storage.FlowStep
		created bool
	}
	var names map[string]bool
	analyzed := false
	visited := make(map[visit]bool) // Whether a create ran by the end of the steps.
	// walk visits each list of steps once for each of the two states.
	var walk func([]storage.FlowStep, bool) (after, rounds bool)
	walk = func(steps []storage.FlowStep, created bool) (bool, bool) {
		if len(steps) == 0 {
			return created, false
		}
		key := visit{&steps[0], created}
		if after, done := visited[key]; done {
			return after, false
		}
		visited[key] = created
		part := func(steps []storage.FlowStep, before bool) bool {
			after, rounds := walk(steps, before)
			created = created || after
			return rounds
		}
		for i := range steps {
			step := &steps[i]
			if step.Kind == "reference" {
				if part(rule.StepTargets[flowFrameKey(step.Target)], created) {
					return true, true
				}
				continue
			}
			if created && flowStepObservesCreates(step.Kind) {
				return true, true
			}
			before := created
			if step.Kind == "recordCreate" {
				if !analyzed {
					names, analyzed = e.batchableCreates(rule), true
				}
				if !names[flowFrameKey(step.RecordCreate.Name)] {
					return true, true
				}
				created = true
			}
			if part(step.FaultBranch, before) || part(step.Loop.Steps, before) {
				return true, true
			}
			// A loop body follows itself.
			if created && !before && part(step.Loop.Steps, true) {
				return true, true
			}
			for _, branch := range step.Branches {
				if part(branch.Steps, before) {
					return true, true
				}
			}
		}
		visited[key] = created
		return created, false
	}
	if _, rounds := walk(rule.Steps, false); rounds {
		return true
	}
	for _, branch := range rule.Branches {
		if _, rounds := walk(branch.Steps, false); rounds {
			return true
		}
	}
	return false
}
