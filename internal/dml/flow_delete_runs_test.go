package dml

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// deleteRunOrg has records that point at each other, a record that restricts the
// delete of another, and a source object, all without an Apex host.
func deleteRunOrg(t *testing.T) (*storage.OrgState, *Engine) {
	t.Helper()
	org := storage.NewOrgState()
	text := storage.Field{APIName: "Name", Type: storage.FieldString}
	lookup := func(name, to string) storage.Field {
		return storage.Field{APIName: name, Type: storage.FieldReference, DisplayType: "REFERENCE", ReferenceTo: []string{to}, RelationshipName: strings.TrimSuffix(name, "__c") + "__r"}
	}
	for name, fields := range map[string][]storage.Field{
		"Node__c": {text, lookup("Next__c", "Node__c")}, "Block__c": {text, lookup("Node__c", "Node__c")}, "Src__c": {text}, "Log__c": {text},
	} {
		definition := storage.ObjectDefinition{APIName: name, KeyPrefix: map[string]string{"Node__c": "a01", "Block__c": "a02", "Src__c": "a03", "Log__c": "a04"}[name], Fields: map[string]storage.Field{}}
		for _, field := range fields {
			definition.Fields[field.APIName] = field
		}
		if name == "Block__c" {
			definition.Relations = []storage.Relationship{{Field: "Node__c", ParentObjects: []string{"Node__c"}, RestrictedDelete: true}}
		}
		org.Objects[name] = storage.ObjectState{Definition: definition, Records: map[storage.ID]storage.Record{}}
	}
	engine := NewEngine(&org)
	return &org, &engine
}

func addFlow(org *storage.OrgState, object string, rule storage.FlowRule) {
	state := org.Objects[object]
	rule.Active, rule.APIVersion = true, "62.0"
	state.Definition.FlowRules = append(state.Definition.FlowRules, rule)
	org.Objects[object] = state
}

func insertRows(t *testing.T, e *Engine, rows ...storage.Record) []storage.ID {
	t.Helper()
	var ids []storage.ID
	for _, result := range e.Insert(rows) {
		if !result.Success {
			t.Fatalf("insert: %+v", result)
		}
		ids = append(ids, result.ID)
	}
	return ids
}

func namedRow(object, name string) storage.Record {
	return storage.Record{Object: object, Fields: map[string]storage.Value{"Name": storage.StringValue(name)}}
}

func liveRows(org *storage.OrgState, object string) int {
	n := 0
	for _, row := range org.Objects[object].Records {
		if !row.System.IsDeleted {
			n++
		}
	}
	return n
}

// deletesNext makes the delete of a node delete the node that it points at.
func deletesNext(org *storage.OrgState, fault ...storage.FlowStep) {
	step := storage.FlowStep{Kind: "subflow", Subflow: storage.FlowSubflow{Name: "Sub", FlowName: "DropNext"}, FaultBranch: fault}
	addFlow(org, "Node__c", storage.FlowRule{Name: "BeforeNode", TriggerType: "RecordBeforeDelete", RecordTriggerType: "Delete", Steps: []storage.FlowStep{step}})
	org.Metadata.Flows = []storage.FlowRule{{Name: "DropNext", Active: true, APIVersion: "62.0", ProcessType: "AutoLaunchedFlow", Steps: []storage.FlowStep{
		{Kind: "recordDelete", RecordDelete: storage.FlowRecordDelete{Name: "Drop", ObjectName: "Node__c", Criteria: []storage.WorkflowCriteriaItem{{Field: "Id", Operation: "equals", SourceField: "$Record.Next__c"}}}},
	}}}
}

func TestFlowDeleteRecursionEnds(t *testing.T) {
	for name, fault := range map[string][]storage.FlowStep{"plain": nil, "fault path": {{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Handled", Target: "Handled", LiteralValue: "yes"}}}} {
		t.Run(name, func(t *testing.T) {
			org, engine := deleteRunOrg(t)
			ids := insertRows(t, engine, namedRow("Node__c", "a"), namedRow("Node__c", "b"))
			for i, id := range ids {
				row := org.Objects["Node__c"].Records[id]
				row.Fields["Next__c"] = storage.IDValue(ids[1-i])
				org.Objects["Node__c"].Records[id] = row
			}
			deletesNext(org, fault...)
			result := engine.Delete([]storage.Record{{Object: "Node__c", ID: ids[0]}})[0]
			if result.Success || !strings.Contains(result.Error, flowDeleteRecursionText) {
				t.Fatalf("delete = %+v", result)
			}
			if live := liveRows(org, "Node__c"); live != 2 {
				t.Errorf("%d nodes left, want 2", live)
			}
		})
	}
}

// A long chain without a circle is no recursion without end.
func TestFlowDeleteChainGoesOn(t *testing.T) {
	org, engine := deleteRunOrg(t)
	var next storage.ID
	for range 40 {
		row := namedRow("Node__c", "n")
		if next != "" {
			row.Fields["Next__c"] = storage.IDValue(next)
		}
		next = insertRows(t, engine, row)[0]
	}
	deletesNext(org)
	// The last node points at none, and a filter without a match is no error.
	if result := engine.Delete([]storage.Record{{Object: "Node__c", ID: next}})[0]; !result.Success {
		t.Fatalf("delete = %+v", result)
	}
	if live := liveRows(org, "Node__c"); live != 0 {
		t.Errorf("%d nodes left", live)
	}
}

func afterSourceSave(org *storage.OrgState, steps []storage.FlowStep, variables ...storage.FlowVariable) {
	addFlow(org, "Src__c", storage.FlowRule{Name: "AfterSource", TriggerType: "RecordAfterSave", RecordTriggerType: "Create", Steps: steps, Variables: variables})
}

func findNode(first bool) storage.FlowStep {
	return storage.FlowStep{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{Name: "Find", ObjectName: "Node__c", GetFirstRecordOnly: first, StoreOutputAutomatically: true,
		Criteria: []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: "gone"}}}}
}

func dropStep(name, input string, fault ...storage.FlowStep) storage.FlowStep {
	return storage.FlowStep{Kind: "recordDelete", RecordDelete: storage.FlowRecordDelete{Name: name, ObjectName: "Node__c", InputReference: input}, FaultBranch: fault}
}

func logStep() storage.FlowStep {
	return storage.FlowStep{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Log", ObjectName: "Log__c", InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", LiteralValue: "fault"}}}}
}

// The second delete of the record that Get Records found fails, as in v0.5.4.
func TestFlowDeletesAFoundRecordOnce(t *testing.T) {
	for name, fault := range map[string][]storage.FlowStep{"plain": nil, "fault path": {logStep()}} {
		t.Run(name, func(t *testing.T) {
			org, engine := deleteRunOrg(t)
			insertRows(t, engine, namedRow("Node__c", "gone"))
			afterSourceSave(org, []storage.FlowStep{findNode(true), dropStep("Drop", "Find"), dropStep("Again", "Find", fault...)})
			result := engine.Insert([]storage.Record{namedRow("Src__c", "s")})[0]
			handled := len(fault) > 0
			if result.Success != handled || !handled && !strings.Contains(result.Error, "deleted") {
				t.Fatalf("insert = %+v", result)
			}
			nodes, logs := 1, 0
			if handled {
				nodes, logs = 0, 1
			}
			if liveRows(org, "Node__c") != nodes || liveRows(org, "Log__c") != logs {
				t.Errorf("nodes %d logs %d, want %d and %d", liveRows(org, "Node__c"), liveRows(org, "Log__c"), nodes, logs)
			}
		})
	}
}

// A collection that holds a record twice fails the element (NATIVE
// flow_same_record_twice/org.tsv). For Apex saved before API 50 it deletes the
// record once, as in v0.5.4.
func TestFlowDeletesACollectionWithTheSameRecordTwice(t *testing.T) {
	for _, earlier := range []bool{false, true} {
		testSameRecordTwice(t, earlier)
	}
}

func testSameRecordTwice(t *testing.T, earlier bool) {
	org, engine := deleteRunOrg(t)
	engine.EarlierRefusalsOnly = earlier
	insertRows(t, engine, namedRow("Node__c", "gone"), namedRow("Node__c", "stays"))
	add := storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Name: "Add", Target: "all", Operator: "Add", SourceField: "Each"}}
	each := storage.FlowStep{Kind: "loop", Loop: storage.FlowLoop{Name: "Each", CollectionReference: "Find", IterationOrder: "Asc", Steps: []storage.FlowStep{add, add}}}
	afterSourceSave(org, []storage.FlowStep{findNode(false), each, dropStep("Drop", "all")}, storage.FlowVariable{Name: "all", DataType: "SObject", ObjectType: "Node__c", IsCollection: true})
	want := 2
	if earlier {
		want = 1
	}
	if result := engine.Insert([]storage.Record{namedRow("Src__c", "s")})[0]; result.Success != earlier || !earlier && result.StatusCode != "CANNOT_EXECUTE_FLOW_TRIGGER" {
		t.Fatalf("earlier %t: insert = %+v", earlier, result)
	}
	if live := liveRows(org, "Node__c"); live != want {
		t.Errorf("earlier %t: %d nodes left, want %d", earlier, live, want)
	}
}

// A filter that finds nothing fails the element of an after-save flow. NATIVE
// flow_id_in_text/no_match.tsv istest 62.0.
func TestFlowDeleteWithoutAMatchFails(t *testing.T) {
	for name, fault := range map[string][]storage.FlowStep{"plain": nil, "fault path": {logStep()}} {
		for _, earlier := range []bool{false, true} {
			org, engine := deleteRunOrg(t)
			engine.EarlierRefusalsOnly = earlier
			insertRows(t, engine, namedRow("Node__c", "stays"))
			drop := storage.FlowStep{Kind: "recordDelete", FaultBranch: fault, RecordDelete: storage.FlowRecordDelete{Name: "Drop", ObjectName: "Node__c", Criteria: []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: "gone"}}}}
			afterSourceSave(org, []storage.FlowStep{drop})
			result := engine.Insert([]storage.Record{namedRow("Src__c", "s")})[0]
			if result.Success != (earlier || fault != nil) || !result.Success && !strings.HasSuffix(result.Error, "details. No records in Salesforce match your delete criteria.") {
				t.Errorf("%s, earlier %t: insert = %+v", name, earlier, result)
			}
			if logs := liveRows(org, "Log__c"); (logs == 1) != (fault != nil && !earlier) {
				t.Errorf("%s, earlier %t: %d logs", name, earlier, logs)
			}
		}
	}
}

// An element that cannot delete all its records deletes none of them, also if a
// fault path goes on.
func TestFlowDeleteElementIsTakenBackAsAWhole(t *testing.T) {
	org, engine := deleteRunOrg(t)
	ids := insertRows(t, engine, namedRow("Node__c", "gone"), namedRow("Node__c", "gone"))
	block := namedRow("Block__c", "b")
	block.Fields["Node__c"] = storage.IDValue(ids[1])
	insertRows(t, engine, block)
	afterSourceSave(org, []storage.FlowStep{findNode(false), dropStep("Drop", "Find", logStep())})
	if result := engine.Insert([]storage.Record{namedRow("Src__c", "s")})[0]; !result.Success {
		t.Fatalf("insert = %+v", result)
	}
	if liveRows(org, "Node__c") != 2 || liveRows(org, "Log__c") != 1 {
		t.Errorf("nodes %d logs %d, want 2 and 1", liveRows(org, "Node__c"), liveRows(org, "Log__c"))
	}
}

// The interviews of a deferred path share an insert for each Create Records. A
// refused row sends its own interview down the fault path.
func TestDeferredPathCreatesSaveOnce(t *testing.T) {
	for _, earlier := range []bool{false, true} {
		org, engine := deleteRunOrg(t)
		ids := insertRows(t, engine, namedRow("Src__c", "a"), namedRow("Src__c", "bad"), namedRow("Src__c", "c"))
		engine.EarlierRefusalsOnly = earlier
		var saves []int
		engine.FlowDML = func(op string, rows []storage.Record, options Options) ([]Result, error) {
			saves = append(saves, len(rows))
			results := make([]Result, len(rows))
			for i, row := range rows {
				if row.Fields["Name"].String == "bad" {
					results[i] = failedResult("", "refused", "FIELD_CUSTOM_VALIDATION_EXCEPTION", nil)
					continue
				}
				id, err := engine.IDs.Next("Log__c")
				if err != nil {
					t.Fatal(err)
				}
				results[i] = Result{ID: id, Success: true}
			}
			return results, nil
		}
		create := storage.FlowStep{Kind: "recordCreate", RecordCreate: storage.FlowRecordCreate{Name: "Make", ObjectName: "Log__c", InputAssignments: []storage.WorkflowFieldUpdate{{Field: "Name", SourceField: "$Record.Name"}}},
			FaultBranch: []storage.FlowStep{logStep()}}
		path := storage.FlowPath{Name: "Later", Kind: "async", Steps: []storage.FlowStep{create}}
		rule := storage.FlowRule{Name: "Deferred", Active: true, APIVersion: "62.0", TriggerType: "RecordAfterSave", RecordTriggerType: "Create", Paths: []storage.FlowPath{path}}
		if err := engine.RunFlowPathBatch("Src__c", rule, path, ids); err != nil {
			t.Fatal(err)
		}
		want := []int{3, 1}
		if earlier {
			want = []int{1, 1, 1, 1}
		}
		if len(saves) != len(want) || saves[0] != want[0] {
			t.Errorf("earlier %t: saves %v, want %v", earlier, saves, want)
		}
		_ = org
	}
}
