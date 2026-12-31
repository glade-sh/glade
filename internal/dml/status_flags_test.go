package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func statusFlagEngine(t *testing.T) (*Engine, *storage.OrgState) {
	t.Helper()
	org := storage.NewOrgState()
	for _, name := range []string{"User", "Case", "Task", "Opportunity"} {
		storage.EnsureStandardObject(&org, name)
	}
	engine := NewEngine(&org)
	return &engine, &org
}

// statusFlagAnswers asks each comparison whether it finds the record.
func statusFlagAnswers(engine *Engine, org *storage.OrgState, item storage.WorkflowCriteriaItem, record storage.Record) map[string]func() (bool, bool) {
	definition := org.Objects[record.Object].Definition
	items := []storage.WorkflowCriteriaItem{item}
	none, noDefinition := storage.Record{}, storage.ObjectDefinition{}
	answers := map[string]func() (bool, bool){
		"Get": func() (bool, bool) {
			return engine.evaluateFlowLookupCriteria(item, record, definition, none, noDefinition, nil)
		},
		"Update": func() (bool, bool) {
			return engine.evaluateFlowRecordUpdateCriterion(item, record, definition, none, noDefinition, nil)
		},
		"Delete": func() (bool, bool) {
			return engine.evaluateFlowRecordDeleteCriteria(storage.FlowRecordDelete{Criteria: items}, record, definition, noDefinition, none, nil)
		},
		"workflow rule": func() (bool, bool) {
			return evaluateWorkflowRule(storage.WorkflowRule{Criteria: items}, record, definition, org)
		},
		"decision": func() (bool, bool) {
			return engine.evaluateFlowBranchWithProfileAfterCreate(storage.FlowBranch{Criteria: items}, record, definition, false, false, false, "62.0")
		},
		"start condition": func() (bool, bool) {
			rule := storage.FlowRule{TriggerType: "RecordAfterSave", RecordTriggerType: "Create", Criteria: items}
			return engine.evaluateFlowRule(rule, record, definition)
		},
		"duplicate rule": func() (bool, bool) {
			rule := storage.DuplicateRule{Filter: storage.DuplicateRuleFilter{Items: []storage.DuplicateRuleFilterItem{{Field: item.Field, Operation: item.Operation, Value: item.Value}}}}
			return DuplicateRuleApplies(org, rule, record)
		},
		"assignment rule": func() (bool, bool) {
			return engine.assignmentEntryMatches(assignmentRule, storage.AssignmentRuleEntry{Criteria: items}, record, definition)
		},
	}
	return answers
}

func checkStatusFlag(t *testing.T, engine *Engine, org *storage.OrgState, label, field string, record storage.Record, flag bool) {
	t.Helper()
	for _, c := range []struct {
		operation, value string
		want             bool
	}{
		{"equals", "False", !flag}, {"notEqual", "True", !flag}, {"equals", "True", flag},
	} {
		item := storage.WorkflowCriteriaItem{Field: field, Operation: c.operation, Value: c.value}
		for place, answer := range statusFlagAnswers(engine, org, item, record) {
			if got, known := answer(); !known || got != c.want {
				t.Errorf("%s: %s, %s %s %s: found %t (known %t), want %t", label, place, field, c.operation, c.value, got, known, c.want)
			}
		}
	}
	// A value that is read from a variable.
	definition := org.Objects[record.Object].Definition
	unchecked := storage.BooleanValue(false)
	item := storage.WorkflowCriteriaItem{Field: field, Operation: "equals"}
	item.Bind(&unchecked)
	item.SetGuard(storage.FilterGuard{Route: flowFilterRead})
	got, known := engine.evaluateFlowLookupCriteria(item, record, definition, storage.Record{}, storage.ObjectDefinition{}, nil)
	if !known || got == flag {
		t.Errorf("%s: %s equals a false variable: found %t (known %t), want %t", label, field, got, known, !flag)
	}
}

func insertStatusRecord(t *testing.T, engine *Engine, org *storage.OrgState, object string, fields map[string]storage.Value) storage.Record {
	t.Helper()
	result := engine.Insert([]storage.Record{{Object: object, Fields: fields}})[0]
	if !result.Success {
		t.Fatalf("insert %s: %s", object, result.Error)
	}
	_, record, ok := storage.LookupRecordByID(org.Objects[object].Records, result.ID)
	if !ok {
		t.Fatalf("insert %s: not stored", object)
	}
	return record
}

// NATIVE flow-is-closed, after_createClosed and after_openToClosed, 62.0.
// Each condition takes them from the status, also after a later change of it, as a
// flow makes one, and for an older record without the field.
func TestCheckboxStatusFlagsFollowTheStatusAfterEngineSaves(t *testing.T) {
	for _, c := range []struct {
		object, field, statusField, open, closed string
		extra                                    map[string]storage.Value
	}{
		{"Case", "IsClosed", "Status", "New", "Closed", nil},
		{"Task", "IsClosed", "Status", "Not Started", "Completed", map[string]storage.Value{"Subject": storage.StringValue("call")}},
		{"Opportunity", "IsClosed", "StageName", "Prospecting", "Closed Lost", map[string]storage.Value{"Name": storage.StringValue("deal"), "CloseDate": storage.DateValue("2026-01-01")}},
		{"Opportunity", "IsWon", "StageName", "Prospecting", "Closed Won", map[string]storage.Value{"Name": storage.StringValue("deal"), "CloseDate": storage.DateValue("2026-01-01")}},
	} {
		t.Run(c.object+"."+c.field, func(t *testing.T) {
			engine, org := statusFlagEngine(t)
			fields := func(status string) map[string]storage.Value {
				out := map[string]storage.Value{c.statusField: storage.StringValue(status)}
				for name, value := range c.extra {
					out[name] = value
				}
				return out
			}
			record := insertStatusRecord(t, engine, org, c.object, fields(c.closed))
			if flag := record.Fields[c.field]; flag.Kind != storage.ValueBoolean || flag.Boolean != true {
				t.Errorf("closed by insert: stored %s = %v", c.field, flag)
			}
			checkStatusFlag(t, engine, org, "closed by insert", c.field, record, true)
			opened := insertStatusRecord(t, engine, org, c.object, fields(c.open))
			if flag := opened.Fields[c.field]; flag.Kind != storage.ValueBoolean || flag.Boolean != false {
				t.Errorf("open: stored %s = %v", c.field, flag)
			}
			checkStatusFlag(t, engine, org, "open", c.field, opened, false)
			update := engine.Update([]storage.Record{{Object: c.object, ID: opened.ID, Fields: map[string]storage.Value{c.statusField: storage.StringValue(c.closed)}}})[0]
			if !update.Success {
				t.Fatalf("update: %s", update.Error)
			}
			_, changed, _ := storage.LookupRecordByID(org.Objects[c.object].Records, opened.ID)
			if flag := changed.Fields[c.field]; flag.Kind != storage.ValueBoolean || flag.Boolean != true {
				t.Errorf("closed by update: stored %s = %v", c.field, flag)
			}
			checkStatusFlag(t, engine, org, "closed by update", c.field, changed, true)
			old := storage.Record{Object: c.object, ID: record.ID, Fields: fields(c.closed)}
			checkStatusFlag(t, engine, org, "without the field", c.field, old, true)
		})
	}
}

// A closed status of the project's CaseStatus value set counts. Until it is known, the
// stored value compares as in 0.5.4, which finds no case here with Equal To False.
func TestCheckboxStatusFlagsOfACustomStatus(t *testing.T) {
	engine, org := statusFlagEngine(t)
	record := insertStatusRecord(t, engine, org, "Case", map[string]storage.Value{"Status": storage.StringValue("Resolved")})
	item := storage.WorkflowCriteriaItem{Field: "IsClosed", Operation: "equals", Value: "False"}
	old := storage.Record{Object: "Case", Fields: map[string]storage.Value{"Status": storage.StringValue("Resolved")}}
	for label, unknown := range map[string]storage.Record{"stored": record, "without the field": old} {
		for place, answer := range statusFlagAnswers(engine, org, item, unknown) {
			// The start condition of a flow compared the stored value rightly in
			// 0.5.4, and still does.
			if got, _ := answer(); got && !(place == "start condition" && label == "stored") {
				t.Errorf("%s, unknown status: %s finds the case with IsClosed equals False", label, place)
			}
		}
	}
	definition := org.Objects["Case"].Definition
	unchecked := storage.BooleanValue(false)
	item.Value = ""
	item.Bind(&unchecked)
	item.SetGuard(storage.FilterGuard{Route: flowFilterRead})
	if got, _ := engine.evaluateFlowLookupCriteria(item, record, definition, storage.Record{}, storage.ObjectDefinition{}, nil); got {
		t.Error("unknown status: Equal To a false variable finds the case")
	}
	org.Metadata.CaseClosedStatuses = []string{"Closed", "Resolved"}
	checkStatusFlag(t, engine, org, "custom closed", "IsClosed", record, true)
}
