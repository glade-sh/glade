package dml

import (
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func deleteMatches(t *testing.T, engine *Engine, item storage.WorkflowCriteriaItem, record, source storage.Record, definition storage.ObjectDefinition, frame *flowFrame) (matches, known bool) {
	t.Helper()
	del := storage.FlowRecordDelete{Name: "Do", ObjectName: definition.APIName, Criteria: []storage.WorkflowCriteriaItem{item}}
	bound, err := engine.flowBindFilters(flowUse{flow: "F", kind: "Delete Records", name: "Do", object: definition.APIName}, del.Criteria, source, definition, frame)
	if err != nil {
		t.Fatal(err)
	}
	del.Criteria = bound
	return engine.evaluateFlowRecordDeleteCriteria(del, record, definition, definition, source, frame)
}

// A bare name in a formula of a flow is a resource, also when $Record has a field of that
// name. NATIVE flow_formula_frame/org.tsv CREATE (VARIABLE beside FFCREATE_ONE).
func TestFlowFilterFormulaTakesTheVariableBeforeTheField(t *testing.T) {
	for _, c := range []struct {
		name, tag string
		set       bool
		matches   bool
	}{
		{"the variable", "VARIABLE", true, true},
		{"the field of $Record", "FFCREATE_ONE", true, false},
		{"the field beside a variable without a value", "FFCREATE_ONE", false, false},
	} {
		engine, definition, frame := flowGuardFixture()
		source := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Name": storage.StringValue("FFCREATE_ONE")}}
		frame.records[flowFrameKey("$Record")] = source
		frame.variables[flowFrameKey("Name")] = storage.FlowVariable{Name: "Name", DataType: "String"}
		if c.set {
			frame.scalars[flowFrameKey("Name")] = storage.StringValue("VARIABLE")
		} else {
			frame.scalars[flowFrameKey("Name")] = storage.NullValue() // As the loader gives it.
		}
		record := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Tag__c": storage.StringValue(c.tag)}}
		item := storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "equals", Formula: "Name"}
		if matches, known := deleteMatches(t, engine, item, record, source, definition, frame); matches != c.matches || c.set && !known {
			t.Errorf("%s: matches=%t, want %t", c.name, matches, c.matches)
		}
	}
}

// A calculated field over IsClosed follows the status, as IsClosed itself does. NATIVE
// captures/flow-is-closed (the flag) and flow-filter-operators K (calculated fields).
func TestFlowFilterFormulaOverIsClosedFollowsTheStatus(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "User")
	storage.EnsureStandardObject(&org, "Case")
	state := org.Objects["Case"]
	state.Definition.Fields["Shut__c"] = storage.Field{APIName: "Shut__c", Type: storage.FieldCalculated, DisplayType: "DOUBLE", Formula: "IF(IsClosed,1,0)", Precision: 18, ScaleSpecified: true}
	state.Definition.Fields["Twice__c"] = storage.Field{APIName: "Twice__c", Type: storage.FieldCalculated, DisplayType: "DOUBLE", Formula: "Shut__c * 2", Precision: 18, ScaleSpecified: true}
	org.Objects["Case"] = state
	engine := NewEngine(&org)
	record := storage.Record{Object: "Case", Fields: map[string]storage.Value{"Status": storage.StringValue("Closed"), "IsClosed": storage.BooleanValue(false)}}
	for _, c := range []struct {
		field, value string
		matches      bool
	}{
		{"IsClosed", "false", false}, {"IsClosed", "true", true},
		{"Shut__c", "0", false}, {"Shut__c", "1", true},
		{"Twice__c", "0", false}, {"Twice__c", "2", true},
	} {
		item := storage.WorkflowCriteriaItem{Field: c.field, Operation: "equals", Value: c.value}
		if matches, known := deleteMatches(t, &engine, item, record, storage.Record{Object: "Case"}, state.Definition, newFlowFrame()); matches != c.matches || !known {
			t.Errorf("%s = %s: matches=%t known=%t, want %t", c.field, c.value, matches, known, c.matches)
		}
	}
}

// A membership that is settled does not compare the rest of the collection.
func TestFlowMembershipStopsComparingAfterAMatch(t *testing.T) {
	engine, _, frame := flowGuardFixture()
	frame.variables[flowFrameKey("want")] = storage.FlowVariable{Name: "want", DataType: "Number", IsCollection: true}
	field, stored := storage.Field{APIName: "Amount__c", Type: storage.FieldDecimal}, storage.DecimalValue("0")
	cost := func(entries int) float64 {
		list := storage.Value{Kind: storage.ValueList}
		for i := range entries {
			list.List = append(list.List, storage.DecimalValue(strconv.Itoa(i)))
		}
		item := storage.WorkflowCriteriaItem{Field: "Amount__c", Operation: "in", SourceField: "want"}
		item.Bind(&list)
		return testing.AllocsPerRun(20, func() {
			if engine.flowFilterMembership(&item, true, "Amount__c", field, stored, frame) != flowYes {
				t.Fatal("the first entry is the value")
			}
		})
	}
	if one, many := cost(1), cost(200); many > 2*one {
		t.Errorf("%v allocations for 200 entries, %v for one", many, one)
	}
}
