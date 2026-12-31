package dml

import (
	"fmt"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

type rowCountingHost struct{ rows int }

func (*rowCountingHost) ChargeFlowQuery() error { return nil }
func (*rowCountingHost) NewFlowPathEnqueuer() func(string, storage.FlowRule, storage.FlowPath, storage.ID) {
	return nil
}
func (h *rowCountingHost) ChargeFlowQueryRows(rows int) error { h.rows += rows; return nil }

// firstRecordEngine has accounts of which each has one of two names, and a source
// record with each name.
func firstRecordEngine(t *testing.T, accounts int) (*Engine, *rowCountingHost, storage.ObjectDefinition, [2]storage.Record) {
	t.Helper()
	org := testOrg()
	state := org.Objects["Account"]
	state.TrackRecords()
	state.Definition.Fields["Description"] = storage.Field{APIName: "Description", Type: storage.FieldString, DisplayType: "TEXTAREA"}
	for i := range accounts {
		id := storage.ID(fmt.Sprintf("001%012d", i+1))
		state.PutRecord(id, storage.Record{Object: "Account", ID: id, Fields: map[string]storage.Value{"Name": storage.StringValue([]string{"even", "odd"}[i%2]), "Description": storage.StringValue("all")}})
	}
	org.Objects["Account"] = state
	engine, host := NewEngine(&org), &rowCountingHost{}
	engine.FlowHost = host
	var sources [2]storage.Record
	for i, name := range []string{"even", "odd"} {
		sources[i] = storage.Record{Object: "Account", ID: storage.ID(fmt.Sprintf("0019%011d", i+1)), Fields: map[string]storage.Value{"Name": storage.StringValue(name)}}
	}
	return &engine, host, state.Definition, sources
}

func getFirst(t *testing.T, engine *Engine, lookup storage.FlowRecordLookup, source storage.Record, definition storage.ObjectDefinition, userMode bool) storage.ID {
	t.Helper()
	frame := newFlowFrame()
	frame.savePath, frame.userMode = "Flow", userMode
	if err := engine.applyFlowRecordLookupStep(lookup, source, definition, frame); err != nil {
		t.Fatal(err)
	}
	return frame.lookupOutputs[flowFrameKey(lookup.Name)].record.ID
}

// The rows of a query for the first record count once each if two interviews find
// different ones. A row that counts already is not read again behind the first match.
// NATIVE flow_query_rows/org.tsv has the counts.
func TestGetFirstRecordReadsKnownRowsNoMore(t *testing.T) {
	const accounts = 2000
	engine, host, definition, sources := firstRecordEngine(t, accounts)
	read := 0
	engine.UserModeRecordVisible = func(string, storage.Record) bool { read++; return true }
	lookup := storage.FlowRecordLookup{Name: "Get", ObjectName: "Account", GetFirstRecordOnly: true, StoreOutputAutomatically: true,
		Criteria: []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", SourceField: "Name"}}}
	for i, want := range []struct {
		id   storage.ID
		rows int
	}{{"001000000000001", 1}, {"001000000000002", accounts}, {"001000000000001", accounts}, {"001000000000002", accounts}} {
		read = 0
		if id := getFirst(t, engine, lookup, sources[i%2], definition, true); id != want.id || host.rows != want.rows {
			t.Errorf("interview %d: %s and %d rows, want %s and %d", i, id, host.rows, want.id, want.rows)
		}
		if i > 1 && read > accounts*3/4 {
			t.Errorf("interview %d read %d of %d records", i, read, accounts)
		}
	}
}

// Interviews that ask the same fixed question of unchanged records find the same rows.
func TestGetFirstRecordStopsForAFixedFilter(t *testing.T) {
	const accounts = 20000
	engine, host, definition, sources := firstRecordEngine(t, accounts)
	lookup := storage.FlowRecordLookup{Name: "Get", ObjectName: "Account", GetFirstRecordOnly: true, StoreOutputAutomatically: true,
		Criteria: []storage.WorkflowCriteriaItem{{Field: "Description", Operation: "equals", Value: "all"}}}
	// stops reports that the next interview need not look for all rows.
	stops := func() bool {
		frame := newFlowFrame()
		frame.savePath = "Flow"
		frame.queryVisits = map[flowQueryKey]int{{"Flow", "get", "Get"}: 1}
		query, content := engine.fixedFlowQuery(frame, lookup)
		return query != nil && query.asked && query.records == content
	}
	for i := range 3 {
		if stops() != (i > 0) {
			t.Errorf("interview %d: stops %t", i, i == 0)
		}
		start := time.Now()
		if id := getFirst(t, engine, lookup, sources[0], definition, false); id != "001000000000001" || host.rows != 1 {
			t.Fatalf("%s and %d rows", id, host.rows)
		}
		t.Logf("interview %d took %v", i, time.Since(start))
	}
	// A record that no longer matches makes the next interview's rows different.
	state := engine.Org.Objects["Account"]
	state.PutRecord("001000000000001", storage.Record{Object: "Account", ID: "001000000000001", Fields: map[string]storage.Value{"Name": storage.StringValue("even")}})
	engine.Org.Objects["Account"] = state
	if stops() {
		t.Error("the interview after a write stops")
	}
	if id := getFirst(t, engine, lookup, sources[0], definition, false); id != "001000000000002" || host.rows != accounts {
		t.Errorf("after a write: %s and %d rows, want all %d", id, host.rows, accounts)
	}
}
