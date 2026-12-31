package dml

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func flowGuardFixture() (*Engine, storage.ObjectDefinition, *flowFrame) {
	org := storage.NewOrgState()
	definition := storage.ObjectDefinition{APIName: "Node__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
		"Name":       {APIName: "Name", Type: storage.FieldString},
		"Tag__c":     {APIName: "Tag__c", Type: storage.FieldString},
		"Amount__c":  {APIName: "Amount__c", Type: storage.FieldDecimal},
		"Bad__c":     {APIName: "Bad__c", Type: storage.FieldString, Formula: "NOSUCHFUNCTION(Tag__c)"},
		"Count__c":   {APIName: "Count__c", Type: storage.FieldSummary, SummaryOperation: "count"},
		"Subtotal":   {APIName: "Subtotal", Type: storage.FieldCalculated},
		"Sensitive":  {APIName: "Sensitive", Type: storage.FieldString, CaseSensitive: true},
		"Parent__c":  {APIName: "Parent__c", Type: storage.FieldReference, ReferenceTo: []string{"Node__c"}},
		"Checked__c": {APIName: "Checked__c", Type: storage.FieldBoolean},
		"Calc__c":    {APIName: "Calc__c", Type: storage.FieldDecimal, Formula: "Amount__c + 1"},
		"Day__c":     {APIName: "Day__c", Type: storage.FieldDate},
		"At__c":      {APIName: "At__c", Type: storage.FieldDateTime},
	}}
	storage.EnsureStandardObject(&org, "User")
	org.Objects["Node__c"] = storage.ObjectState{Definition: definition, Records: map[storage.ID]storage.Record{}}
	engine := NewEngine(&org)
	return &engine, definition, newFlowFrame()
}

// A condition on $Record decides whether the element writes. One that Glade cannot compare
// fails the element, unless the other conditions decide without it: the element never
// writes where Salesforce may not.
//
// NATIVE flow-filter-operators/letter-l/run2 L_a_Txt_Eq_filled and L_b_Txt_Eq_filled.
func TestFlowRecordUpdateWithAConditionWithoutARow(t *testing.T) {
	engine, definition, frame := flowGuardFixture()
	frame.variables[flowFrameKey("want")] = storage.FlowVariable{Name: "want", DataType: "String"}
	frame.scalars[flowFrameKey("want")] = storage.StringValue("never")
	frame.variables[flowFrameKey("has")] = storage.FlowVariable{Name: "has", DataType: "String"}
	frame.scalars[flowFrameKey("has")] = storage.StringValue("ABC")
	record := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Tag__c": storage.StringValue("abc")}}
	misses := storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "equals", Certain: true, SourceField: "want"}
	holds := storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "equals", Certain: true, SourceField: "has"}
	unread := storage.WorkflowCriteriaItem{Field: "Bad__c", Operation: "equals", Value: "x"}
	global := storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "equals", UnreadReference: "$Label.Here"}
	for _, c := range []struct {
		name     string
		criteria []storage.WorkflowCriteriaItem
		logic    string
		applies  bool
		fails    bool
	}{
		{"a condition with a row that misses", []storage.WorkflowCriteriaItem{misses}, "", false, false},
		{"a condition with a row that holds", []storage.WorkflowCriteriaItem{holds}, "", true, false},
		{"a formula that Glade cannot calculate alone", []storage.WorkflowCriteriaItem{unread}, "", false, true},
		{"a value that Glade cannot read alone", []storage.WorkflowCriteriaItem{global}, "", false, true},
		{"and, with one that misses", []storage.WorkflowCriteriaItem{misses, unread}, "", false, false},
		{"and, the other way round", []storage.WorkflowCriteriaItem{unread, misses}, "", false, false},
		{"and, with one that holds", []storage.WorkflowCriteriaItem{holds, unread, global}, "", false, true},
		{"or, with one that misses", []storage.WorkflowCriteriaItem{misses, unread}, "1 OR 2", false, true},
		{"or, with one that holds", []storage.WorkflowCriteriaItem{holds, unread}, "1 OR 2", true, false},
		{"or, both with a row", []storage.WorkflowCriteriaItem{holds, misses}, "1 OR 2", true, false},
		{"or, without a row", []storage.WorkflowCriteriaItem{unread, global}, "1 OR 2", false, true},
		{"numbered, the one that holds beside an or", []storage.WorkflowCriteriaItem{holds, unread, global}, "1 AND (2 OR 3)", false, true},
		{"numbered, the one that holds in the or", []storage.WorkflowCriteriaItem{holds, misses, global}, "1 AND (2 OR 3)", false, true},
		{"numbered, two that hold", []storage.WorkflowCriteriaItem{holds, unread, holds}, "1 AND (2 OR 3)", true, false},
		{"numbered, all with a row", []storage.WorkflowCriteriaItem{holds, misses, holds}, "1 AND (2 OR 3)", true, false},
	} {
		step := storage.FlowStep{Kind: "fieldUpdate", RecordUpdate: storage.FlowRecordUpdate{Name: "Do", Criteria: c.criteria, CriteriaLogic: c.logic}}
		applies, err := engine.flowRecordUpdateApplies("F", step, record, definition, frame)
		if (err != nil) != c.fails || applies != c.applies {
			t.Errorf("%s: applies %t, %v; want %t, failure %t", c.name, applies, err, c.applies, c.fails)
		}
	}
}

// A calculated field for which Glade has no value fails the element: it is not empty, and
// a roll-up of a parent whose children cannot be counted is not zero.
func TestFlowFilterOnACalculatedFieldWithoutAValue(t *testing.T) {
	engine, definition, frame := flowGuardFixture()
	source := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{}}
	bare := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Name": storage.StringValue("bare")}}
	stored := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Count__c": storage.IntegerValue(2), "Subtotal": storage.DecimalValue("7")}}
	for _, c := range []struct {
		name             string
		item             storage.WorkflowCriteriaItem
		record           storage.Record
		matches, refused bool
	}{
		// A roll-up that was never calculated, of a parent with children: not zero.
		{"a roll-up never calculated, Equal To 0", storage.WorkflowCriteriaItem{Field: "Count__c", Operation: "equals", Value: "0"}, bare, false, true},
		{"a roll-up never calculated, Not Equal To 0", storage.WorkflowCriteriaItem{Field: "Count__c", Operation: "notEqual", Value: "0"}, bare, false, true},
		{"a stored roll-up, Not Equal To 0", storage.WorkflowCriteriaItem{Field: "Count__c", Operation: "notEqual", Value: "0"}, stored, true, false},
		// A calculated field without a formula, as the subtotal of a quote, against an
		// empty field of the record that starts the flow.
		{"a calculated field without a formula, Equal To an empty field", storage.WorkflowCriteriaItem{Field: "Subtotal", Operation: "equals", Certain: true, SourceField: "Amount__c"}, bare, false, true},
		{"the same, Not Equal To a text", storage.WorkflowCriteriaItem{Field: "Subtotal", Operation: "notEqual", Value: "8"}, bare, false, true},
	} {
		del := storage.FlowRecordDelete{Name: "Do", ObjectName: "Node__c", Criteria: []storage.WorkflowCriteriaItem{c.item}}
		bound, err := engine.flowBindFilters(flowUse{flow: "F", kind: "Delete Records", name: "Do", object: "Node__c"}, del.Criteria, source, definition, frame)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		del.Criteria = bound
		matches, known := engine.evaluateFlowRecordDeleteCriteria(del, c.record, definition, definition, source, frame)
		if matches != c.matches || known == c.refused {
			t.Errorf("%s: matches=%t known=%t, want matches=%t refused=%t", c.name, matches, known, c.matches, c.refused)
		}
		if c.refused {
			err := engine.flowFilterFailure("Delete Records", "Do", nil)
			if err == nil || !strings.Contains(err.Error(), "the Delete Records element Do of flow F filters by the calculated field Node__c."+c.item.Field+", which Glade cannot read") {
				t.Errorf("%s: %v", c.name, err)
			}
		}
	}
}

// The value of a filter: a stored or a calculated field of a record that Get Records
// found, also of a parent of it, and a variable with the name of a field of the record
// that starts the flow. The loader names that field $Record.Amount__c then.
//
// NATIVE flow-filter-operators/org.tsv Num_EqualTo_delete_N.
func TestFlowFilterValueByItsReference(t *testing.T) {
	engine, definition, frame := flowGuardFixture()
	source := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Amount__c": storage.DecimalValue("5")}}
	frame.lookupOutputs[flowFrameKey("Look")] = flowLookupOutput{definition: definition, record: storage.Record{Object: "Node__c", ID: "a01000000000001AAA", Fields: map[string]storage.Value{"Amount__c": storage.DecimalValue("1"), "Calc__c": storage.DecimalValue("1")}}}
	frame.variables[flowFrameKey("Amount__c")] = storage.FlowVariable{Name: "Amount__c", DataType: "Number"}
	frame.scalars[flowFrameKey("Amount__c")] = storage.DecimalValue("7.5")
	one := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Amount__c": storage.DecimalValue("1")}}
	two := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Amount__c": storage.DecimalValue("2")}}
	five := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Amount__c": storage.DecimalValue("5")}}
	other := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Amount__c": storage.DecimalValue("7.5")}}
	for _, c := range []struct {
		name, reference string
		record          storage.Record
		matches         bool
	}{
		{"a stored field of the record that Get Records found", "Look.Amount__c", one, true},
		{"a calculated field of it", "Look.Calc__c", two, true},
		{"a field of a parent that it does not have", "Look.Parent__r.Calc__c", one, false},
		{"a variable with the name of a field", "Amount__c", other, true},
		{"the field itself", "$Record.Amount__c", five, true},
	} {
		del := storage.FlowRecordDelete{Name: "Do", ObjectName: "Node__c", Criteria: []storage.WorkflowCriteriaItem{{Field: "Amount__c", Operation: "equals", Certain: true, SourceField: c.reference}}}
		bound, err := engine.flowBindFilters(flowUse{flow: "F", kind: "Delete Records", name: "Do", object: "Node__c"}, del.Criteria, source, definition, frame)
		if err != nil || bound[0].Bound() == nil {
			t.Fatalf("%s: bound %+v, %v", c.name, bound, err)
		}
		del.Criteria = bound
		if matches, _ := engine.evaluateFlowRecordDeleteCriteria(del, c.record, definition, definition, source, frame); matches != c.matches {
			t.Errorf("%s: matches=%t, want %t", c.name, matches, c.matches)
		}
	}
}

// An update of a parent of $Record: no row says whether its filter asks a query or
// compares in memory. Only an answer that both give counts.
func TestFlowFilterOfAnUpdateOfAParent(t *testing.T) {
	engine, definition, frame := flowGuardFixture()
	source := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{}}
	record := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Tag__c": storage.StringValue("abc")}}
	for _, c := range []struct {
		item           storage.WorkflowCriteriaItem
		matches, known bool
	}{
		{storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "equals", Value: "ABC"}, true, true},
		{storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "notEqual", Value: "abc"}, false, true},
		{storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "Contains", Value: ""}, false, false},
		{storage.WorkflowCriteriaItem{Field: "Amount__c", Operation: "LessThan", Value: "3"}, false, false},
	} {
		update := storage.FlowRecordUpdate{Name: "Do", ObjectName: "Node__c", InputReference: "$Record.Parent__r", Criteria: []storage.WorkflowCriteriaItem{c.item}}
		if matches, known := engine.evaluateFlowRecordUpdateCriteria(update, record, definition, source, definition, frame); matches != c.matches || known != c.known {
			t.Errorf("%+v: matches=%t known=%t, want %t %t", c.item, matches, known, c.matches, c.known)
		}
	}
}

// What has no captured row fails, and never finds a record: a field that tells upper from
// lower case with a value that differs in case only, a field named through a
// relationship, a part of a value of a multi-select picklist, the number 9 against a text
// in a flow between 50.0 and 62.0, a text that is no Id, and an operator that the type
// has not.
func TestFlowFilterWithoutARowFails(t *testing.T) {
	engine, definition, frame := flowGuardFixture()
	definition.Fields["Many__c"] = storage.Field{APIName: "Many__c", Type: storage.FieldMultiPicklist}
	record := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Sensitive": storage.StringValue("abc"), "Tag__c": storage.StringValue("9"), "Many__c": storage.StringValue("alpha;beta"), "Amount__c": storage.DecimalValue("5"), "Parent__c": storage.IDValue("a01000000000001AAA"), "Checked__c": storage.BooleanValue(true), "Day__c": storage.DateValue("2026-06-15"), "At__c": storage.DateTimeValue("2026-06-15T00:00:00Z")}}
	for _, c := range []struct {
		version        string
		item           storage.WorkflowCriteriaItem
		matches, known bool
	}{
		{"62.0", storage.WorkflowCriteriaItem{Field: "Sensitive", Operation: "notEqual", Value: "ABC"}, false, false},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Sensitive", Operation: "equals", Value: "abc"}, true, true},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "notEqual", Value: "x", Related: true}, false, false},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Many__c", Operation: "Contains", Value: "bet"}, false, false},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Many__c", Operation: "Contains", Value: "BETA"}, true, true},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Many__c", Operation: "equals", Value: "beta;Alpha"}, true, true},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Many__c", Operation: "StartsWith", Value: "alpha"}, false, false},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "equals", Value: "9.0", Fixed: "number"}, true, true},
		{"55.0", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "equals", Value: "9.0", Fixed: "number"}, false, false},
		{"50.0", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "equals", Value: "9", Fixed: "number"}, false, true},
		{"50.0", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "equals", Value: "9"}, true, true},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "GreaterThan", Value: "1"}, false, false},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "equals", Value: "{!Nine}"}, false, true},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "notEqual", Value: "{!Nine}"}, false, false},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Amount__c", Operation: "Contains", Value: "5"}, false, false},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Amount__c", Operation: "notEqual", Value: "x"}, false, false},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Parent__c", Operation: "notEqual", Value: "x"}, false, false},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Parent__c", Operation: "StartsWith", Value: "a01"}, false, false},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Parent__c", Operation: "equals", Value: "a01000000000001"}, true, true},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Checked__c", Operation: "notEqual", Value: "0"}, false, false},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Checked__c", Operation: "GreaterThan", Value: "false"}, false, false},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Day__c", Operation: "GreaterThanOrEqualTo", Value: "2026-06-15T03:00:00.000Z"}, true, true},
		{"50.0", storage.WorkflowCriteriaItem{Field: "Day__c", Operation: "GreaterThanOrEqualTo", Value: "2026-06-15T03:00:00.000Z"}, false, false},
		{"62.0", storage.WorkflowCriteriaItem{Field: "At__c", Operation: "equals", Value: "2026-06-15"}, true, true},
		{"62.0", storage.WorkflowCriteriaItem{Field: "Nope__c", Operation: "notEqual", Value: "x"}, false, false},
	} {
		frame.apiVersion = c.version
		for element, compare := range map[string]func() (bool, bool){
			"Get": func() (bool, bool) {
				return engine.evaluateFlowLookupCriteria(c.item, record, definition, storage.Record{}, definition, frame)
			},
			"Update": func() (bool, bool) {
				return engine.evaluateFlowRecordUpdateCriterion(c.item, record, definition, storage.Record{}, definition, frame)
			},
			"Delete": func() (bool, bool) {
				return engine.evaluateFlowRecordDeleteCriteria(storage.FlowRecordDelete{Criteria: []storage.WorkflowCriteriaItem{c.item}}, record, definition, definition, storage.Record{}, frame)
			},
		} {
			if matches, known := compare(); matches != c.matches || known != c.known {
				t.Errorf("%s, flow %s, %+v: matches=%t known=%t, want %t %t", element, c.version, c.item, matches, known, c.matches, c.known)
			}
		}
	}
}

// A null that the interview holds for a value which the flow does not name for certain
// finds no filled record by the operators that take every filled one for an empty value.
func TestFlowFilterDoesNotTrustAnUncertainNull(t *testing.T) {
	engine, definition, frame := flowGuardFixture()
	frame.scalars[flowFrameKey("Loop.Amount__c")] = storage.NullValue()
	record := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Amount__c": storage.DecimalValue("5")}}
	for _, certain := range []bool{true, false} {
		item := storage.WorkflowCriteriaItem{Field: "Amount__c", Operation: "GreaterThan", Certain: certain, SourceField: "Loop.Amount__c"}
		if matches, known := engine.evaluateFlowLookupCriteria(item, record, definition, storage.Record{}, definition, frame); matches != certain || known != certain {
			t.Errorf("certain %t: matches=%t known=%t", certain, matches, known)
		}
	}
}

// The comparison also reads a filtered field under the
// short name that an older version of a package stored it with, and in another letter
// case. Without that a record with a value would count as empty and be found.
//
// NATIVE flow-filter-operators/org.tsv Num_NotEqualTo_delete_N and xTxt_delete_N.
func TestFlowListedFilterReadsAFieldStoredUnderAnotherName(t *testing.T) {
	org := storage.NewOrgState()
	definition := storage.ObjectDefinition{APIName: "Node__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
		"pkg__Num__c": {APIName: "pkg__Num__c", Type: storage.FieldDecimal},
		"pkg__Ext__c": {APIName: "pkg__Ext__c", Type: storage.FieldString},
	}}
	storage.EnsureStandardObject(&org, "User")
	org.Objects["Node__c"] = storage.ObjectState{Definition: definition, Records: map[storage.ID]storage.Record{}}
	engine := NewEngine(&org)
	frame := newFlowFrame()
	for _, stored := range [][2]string{{"Num__c", "Ext__c"}, {"PKG__num__c", "PKG__ext__c"}, {"pkg__Num__c", "pkg__Ext__c"}} {
		record := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{stored[0]: storage.DecimalValue("5"), stored[1]: storage.StringValue("abc")}}
		for _, item := range []storage.WorkflowCriteriaItem{
			{Field: "pkg__Num__c", Operation: "notEqual", Value: "5"},
			{Field: "pkg__Ext__c", Operation: "isNull", Value: "true"},
			{Field: "pkg__Ext__c", Operation: "notEqual", Value: "ABC"},
		} {
			del := storage.FlowRecordDelete{Name: "Do", ObjectName: "Node__c", Criteria: []storage.WorkflowCriteriaItem{item}}
			bound, err := engine.flowBindFilters(flowUse{flow: "F", kind: "Delete Records", name: "Do", object: "Node__c"}, del.Criteria, storage.Record{}, definition, frame)
			if err != nil {
				t.Fatalf("%+v: bound %+v, %v", item, bound, err)
			}
			del.Criteria = bound
			if matches, known := engine.evaluateFlowRecordDeleteCriteria(del, record, definition, definition, storage.Record{}, frame); matches || !known {
				t.Errorf("stored as %s, %s %s %s: matches=%t known=%t, want no match", stored[0], item.Field, item.Operation, item.Value, matches, known)
			}
		}
	}
}

// The comparison does not take the value of another field that the object declares
// under the same short name: the field of a package beside the project's own.
func TestFlowListedFilterKeepsTwoDeclaredFieldsApart(t *testing.T) {
	org := storage.NewOrgState()
	definition := storage.ObjectDefinition{APIName: "Node__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
		"Account__c":      {APIName: "Account__c", Type: storage.FieldReference, ReferenceTo: []string{"Node__c"}},
		"pkg__Account__c": {APIName: "pkg__Account__c", Type: storage.FieldReference, ReferenceTo: []string{"Node__c"}},
	}}
	storage.EnsureStandardObject(&org, "User")
	org.Objects["Node__c"] = storage.ObjectState{Definition: definition, Records: map[storage.ID]storage.Record{}}
	engine := NewEngine(&org)
	frame := newFlowFrame()
	source := storage.Record{Object: "Node__c", ID: "a01000000000001AAA", Fields: map[string]storage.Value{}}
	for filtered, stored := range map[string]string{"Account__c": "pkg__Account__c", "pkg__Account__c": "Account__c"} {
		record := storage.Record{Object: "Node__c", ID: "a01000000000002AAA", Fields: map[string]storage.Value{stored: storage.IDValue("a01000000000001AAA")}}
		del := storage.FlowRecordDelete{Name: "Do", ObjectName: "Node__c", Criteria: []storage.WorkflowCriteriaItem{{Field: filtered, Operation: "equals", Certain: true, SourceField: "$Record.Id"}}}
		bound, err := engine.flowBindFilters(flowUse{flow: "F", kind: "Delete Records", name: "Do", object: "Node__c"}, del.Criteria, source, definition, frame)
		if err != nil {
			t.Fatalf("%s: bound %+v, %v", filtered, bound, err)
		}
		del.Criteria = bound
		if matches, known := engine.evaluateFlowRecordDeleteCriteria(del, record, definition, definition, source, frame); matches || !known {
			t.Errorf("%s equals $Record.Id with only %s filled: matches=%t known=%t, want no match", filtered, stored, matches, known)
		}
	}
}

// A number formula of $Record that treats blanks as blanks has no value where its field is
// empty: Glade does not take its own number for it.
func TestFlowFilterWithABlankAsBlankFormulaValue(t *testing.T) {
	engine, definition, frame := flowGuardFixture()
	definition.Fields["Next__c"] = storage.Field{APIName: "Next__c", Type: storage.FieldDecimal, Formula: "Amount__c + 1", FormulaTreatBlanksAs: "BlankAsBlank"}
	definition.Fields["Typed__c"] = storage.Field{APIName: "Typed__c", Type: storage.FieldCalculated, DisplayType: "DOUBLE", Formula: "Amount__c + 1", FormulaTreatBlanksAs: "BlankAsBlank"}
	definition.Fields["Share__c"] = storage.Field{APIName: "Share__c", Type: storage.FieldCalculated, DisplayType: "PERCENT", Formula: "Amount__c / 100", FormulaTreatBlanksAs: "BlankAsBlank"}
	seven := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Amount__c": storage.DecimalValue("7")}}
	empty := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{}}
	for _, c := range []struct {
		value          string
		source         storage.Record
		matches, known bool
	}{
		{"Next__c", seven, true, true}, {"Next__c", empty, false, false},
		{"Typed__c", seven, true, true}, {"Typed__c", empty, true, true},
		{"Share__c", seven, false, true}, {"Share__c", empty, true, true},
	} {
		item := storage.WorkflowCriteriaItem{Field: "Amount__c", Operation: "notEqual", Certain: true, SourceField: c.value}
		if matches, known := engine.evaluateFlowLookupCriteria(item, seven, definition, c.source, definition, frame); matches != c.matches || known != c.known {
			t.Errorf("%s of %v: matches=%t known=%t, want %t %t", c.value, c.source.Fields, matches, known, c.matches, c.known)
		}
	}
}

// The condition of an update of $Record before the save of a case sees IsClosed of the
// stored record; after the save it sees that of the new status.
//
// NATIVE captures/flow-is-closed run1 and run2, flow 62.0.
func TestFlowRecordConditionBeforeSaveSeesTheStoredFlag(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "User")
	storage.EnsureStandardObject(&org, "Case")
	engine := NewEngine(&org)
	definition := org.Objects["Case"].Definition
	id := storage.ID("500000000000001AAA")
	state := org.Objects["Case"]
	if state.Records == nil {
		state.Records = map[storage.ID]storage.Record{}
	}
	state.Records[id] = storage.Record{Object: "Case", ID: id, Fields: map[string]storage.Value{"Status": storage.StringValue("New")}}
	org.Objects["Case"] = state
	closing := storage.Record{Object: "Case", ID: id, Fields: map[string]storage.Value{"Status": storage.StringValue("Closed")}}
	created := storage.Record{Object: "Case", Fields: map[string]storage.Value{"Status": storage.StringValue("Closed")}}
	open := storage.WorkflowCriteriaItem{Field: "IsClosed", Operation: "equals", Value: "false"}
	for _, c := range []struct {
		name   string
		record storage.Record
		before bool
		holds  bool
	}{
		{"closing, before the save", closing, true, true},
		{"closing, after the save", closing, false, false},
		{"created closed, before the save", created, true, true},
		{"created closed, after the save", created, false, false},
	} {
		frame := newFlowFrame()
		frame.beforeSave = c.before
		if holds, known := engine.flowRecordFilterHolds(open, c.record, definition, frame); !known || holds != c.holds {
			t.Errorf("%s: IsClosed equals false holds=%t known=%t, want %t", c.name, holds, known, c.holds)
		}
	}
}

// An input that the calling flow gives by a formula without an answer is not empty in the
// subflow: Not Equal To does not find every filled record by it.
func TestFlowFilterWithASubflowInputWithoutAnAnswer(t *testing.T) {
	engine, definition, frame := flowGuardFixture()
	rule := storage.FlowRule{Name: "Child", APIVersion: "62.0", Variables: []storage.FlowVariable{{Name: "want", DataType: "String"}}}
	record := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Tag__c": storage.StringValue("abc")}}
	item := storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "notEqual", Certain: true, SourceField: "want"}
	for formula, known := range map[string]bool{`NOSUCHFUNCTION("x")`: false, `"abd"`: true} {
		child := engine.subflowInputFrame(rule, storage.FlowSubflow{Name: "Call", FlowName: "Child", InputAssignments: []storage.WorkflowFieldUpdate{{Field: "want", Formula: formula}}}, storage.Record{}, definition, frame)
		if matches, compared := engine.evaluateFlowLookupCriteria(item, record, definition, storage.Record{}, definition, child); matches != known || compared != known {
			t.Errorf("%s: matches=%t compared=%t", formula, matches, compared)
		}
	}
}

// A checkbox that Salesforce calculates and Glade does not: stored as checked it is found by
// a filter for checked records, and a filter for unchecked records fails for the others.
func TestFlowFilterOnACheckboxThatGladeNeverSets(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "User")
	storage.EnsureStandardObject(&org, "Opportunity")
	engine := NewEngine(&org)
	definition := org.Objects["Opportunity"].Definition
	for _, c := range []struct {
		operation, value string
		stored           bool
		matches, known   bool
	}{
		{"equals", "true", true, true, true}, {"equals", "true", false, false, true}, {"notEqual", "false", true, true, true},
		{"equals", "false", true, false, true}, {"equals", "false", false, false, false}, {"notEqual", "true", false, false, false},
	} {
		record := storage.Record{Object: "Opportunity", Fields: map[string]storage.Value{"HasOpportunityLineItem": storage.BooleanValue(c.stored)}}
		item := storage.WorkflowCriteriaItem{Field: "HasOpportunityLineItem", Operation: c.operation, Value: c.value}
		if matches, known := engine.evaluateFlowLookupCriteria(item, record, definition, storage.Record{}, definition, nil); matches != c.matches || known != c.known {
			t.Errorf("%s %s, stored %t: matches=%t known=%t", c.operation, c.value, c.stored, matches, known)
		}
	}
}
