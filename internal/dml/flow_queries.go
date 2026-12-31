package dml

import (
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// A Get Records element, and an Update or Delete Records element with a filter,
// asks one query for all interviews of a save that reach it, and one more for each
// pass of a loop. The limits count the rows that this query returns, each stored
// row once. A query for the first record only returns one row if all interviews ask
// the same, and else every row that one of them matches.
//
// NATIVE flow_query_rows/org.tsv istest 50.0 62.0 67.0 68.0. No row has interviews
// whose different filters find some of the same records: they count once here, as
// each stored row does.

// flowQuery is what an element has charged for its query.
type flowQuery struct {
	rows    map[storage.ID]bool
	charged int
	asked   bool // An interview has its rows.
	mixed   bool // Two interviews found different rows.
	// records names the content of the object at the last visit of a fixed filter.
	records storage.RecordsToken
}

// fixedFlowQuery gives the query of the interview's visit if its filter reads nothing
// but fixed values and stored fields, and names the content of the object now. An equal
// name at the last visit means that this one finds the same rows: it adds none, and a
// query for the first record can stop at its first match.
func (e *Engine) fixedFlowQuery(frame *flowFrame, lookup storage.FlowRecordLookup) (*flowQuery, storage.RecordsToken) {
	key := flowQueryKey{frame.savePath, "get", lookup.Name}
	query := e.flowQueries[visitedFlowQuery(key, frame.queryVisits[key])]
	target, _, err := e.object(lookup.ObjectName)
	if query == nil || err != nil || frame.userMode || frame.lookupSharing.enforced {
		return nil, storage.RecordsToken{}
	}
	for _, item := range lookup.Criteria {
		name, ok := storage.ResolveFieldName(target.Definition, e.Org.Namespace, strings.TrimSpace(item.Field))
		field := target.Definition.Fields[name]
		if !ok || item.Formula != "" || item.SourceField != "" || item.UnreadReference != "" || strings.Contains(item.Value, "{!") ||
			field.Formula != "" || isCalculatedOrSummaryField(field) || name == "IsClosed" || name == "IsWon" {
			return nil, storage.RecordsToken{}
		}
	}
	records, ok := target.RecordsToken()
	if !ok {
		return nil, records
	}
	return query, records
}

// knownFlowRows are the rows that count already and cannot change what the query
// costs: two interviews have found different ones, so each row counts once.
func (e *Engine) knownFlowRows(frame *flowFrame, name string) map[storage.ID]bool {
	key := flowQueryKey{frame.savePath, "get", name}
	if query := e.flowQueries[visitedFlowQuery(key, frame.queryVisits[key])]; query != nil && query.mixed {
		return query.rows
	}
	return nil
}

type flowQueryRowHost interface {
	ChargeFlowQueryRows(rows int) error
}

func (e *Engine) chargeFlowQuery(frame *flowFrame, kind, name string) error {
	// An interview that Apex starts counts no query, as in v0.5.4: a flow over
	// the limit fails there with a catchable FlowException, which Glade does
	// not raise (flow_lookup_null_assignment/shapes/org.tsv).
	if e.FlowHost == nil || frame != nil && frame.autolaunched {
		return nil
	}
	if frame != nil && frame.savePath != "" {
		key := e.nextFlowQuery(frame, kind, name)
		if e.flowQueries[key] != nil {
			return nil
		}
		if e.flowQueries == nil {
			e.flowQueries = make(map[flowQueryKey]*flowQuery)
		}
		e.flowQueries[key] = &flowQuery{}
	}
	e.ownCharges[flowChargeQueries]++
	if e.EarlierRefusalsOnly {
		return e.FlowHost.ChargeFlowQuery()
	}
	e.ownCharges[flowChargeAggregates]++
	if host, ok := e.FlowHost.(interface{ ChargeFlowAggregate() error }); ok {
		if err := host.ChargeFlowAggregate(); err != nil {
			return err
		}
	}
	return e.FlowHost.ChargeFlowQuery()
}

// nextFlowQuery is the key of the interview's next visit to the element. Apex saved
// before API 50 counts an element once, as in v0.5.4.
func (e *Engine) nextFlowQuery(frame *flowFrame, kind, name string) flowQueryKey {
	key := flowQueryKey{frame.savePath, kind, name}
	if e.EarlierRefusalsOnly {
		return key
	}
	if frame.queryVisits == nil {
		frame.queryVisits = make(map[flowQueryKey]int)
	}
	frame.queryVisits[key]++
	return visitedFlowQuery(key, frame.queryVisits[key])
}

func visitedFlowQuery(key flowQueryKey, visit int) flowQueryKey {
	if visit > 1 {
		key.name += "#" + strconv.Itoa(visit)
	}
	return key
}

// chargesFlowRows reports that the rows of the interview's queries count.
func (e *Engine) chargesFlowRows(frame *flowFrame) bool {
	if e.FlowHost == nil || e.EarlierRefusalsOnly || frame == nil || frame.autolaunched || frame.savePath == "" {
		return false
	}
	_, ok := e.FlowHost.(flowQueryRowHost)
	return ok
}

// chargeFlowQueryRows counts the rows that the interview's visit adds to the query.
func (e *Engine) chargeFlowQueryRows(frame *flowFrame, kind, name string, found []storage.ID, firstOnly bool) error {
	if !e.chargesFlowRows(frame) {
		return nil
	}
	key := flowQueryKey{frame.savePath, kind, name}
	query := e.flowQueries[visitedFlowQuery(key, frame.queryVisits[key])]
	if query == nil {
		return nil
	}
	if query.rows == nil {
		query.rows = make(map[storage.ID]bool, len(found))
	}
	known := 0
	for _, id := range found {
		if query.rows[id] {
			known++
		}
	}
	if query.asked && (known != len(found) || known != len(query.rows)) {
		query.mixed = true
	}
	query.asked = true
	for _, id := range found {
		query.rows[id] = true
	}
	total := len(query.rows)
	if firstOnly && !query.mixed {
		total = min(total, 1)
	}
	added := total - query.charged
	if added <= 0 {
		return nil
	}
	query.charged = total
	e.ownCharges[flowChargeQueryRows] += added
	return e.FlowHost.(flowQueryRowHost).ChargeFlowQueryRows(added)
}
