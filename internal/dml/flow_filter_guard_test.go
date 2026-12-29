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

// Every line of the list names the rows that prove it, no calculated field is on it, and
// no line stands twice.
func TestFlowFilterProvenListNamesItsRows(t *testing.T) {
	if len(flowFilterProven) == 0 {
		t.Fatal("the list is empty")
	}
	seen := map[flowFilterProof]bool{}
	for _, proof := range flowFilterProven {
		if strings.TrimSpace(proof.capture) == "" {
			t.Errorf("%+v names no captured row", proof)
		}
		if strings.Contains(proof.field, "Formula") || strings.Contains(proof.field, "RollUp") {
			t.Errorf("%+v: a calculated field is never on the list", proof)
		}
		switch proof.value {
		case "literal", "filled", "empty":
		default:
			t.Errorf("%+v: no such kind of value", proof)
		}
		switch proof.element {
		case "Get", "Update", "Delete", "$Record":
		default:
			t.Errorf("%+v: no such element", proof)
		}
		proof.capture, proof.versions = "", ""
		if seen[proof] {
			t.Errorf("%+v stands twice", proof)
		}
		seen[proof] = true
	}
}

// What is never on the list, whatever its line says: a calculated field, a field that
// tells upper from lower case, a field that the flow names through a relationship, a
// value of another kind than the field, a collection and a value that Glade cannot read.
func TestFlowFilterGuardKeepsTheUnprovenWith054(t *testing.T) {
	engine, definition, _ := flowGuardFixture()
	text := flowRead{state: flowKnown, value: storage.StringValue("abc")}
	for _, c := range []struct {
		name    string
		element string
		item    storage.WorkflowCriteriaItem
		literal bool
		read    flowRead
		route   uint8
	}{
		{"a text against a read text", "Get", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "notEqual", Certain: true, SourceField: "v"}, false, text, flowRouteProven},
		{"the same through a relationship", "Get", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "notEqual", Certain: true, SourceField: "v", Related: true}, false, text, flowRoute054 | flowRouteValue},
		{"a field with case", "Get", storage.WorkflowCriteriaItem{Field: "Sensitive", Operation: "notEqual", Certain: true, SourceField: "v"}, false, text, flowRoute054 | flowRouteValue},
		{"a number in a comparison of text", "Get", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "StartsWith", Certain: true, SourceField: "v"}, false, flowRead{state: flowKnown, value: storage.DecimalValue("9.5")}, flowRoute054 | flowRouteValue},
		{"a date in a comparison of text", "Get", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "notEqual", Certain: true, SourceField: "v"}, false, flowRead{state: flowKnown, value: storage.DateValue("2026-06-15")}, flowRoute054 | flowRouteValue},
		{"a collection", "Get", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "notEqual", Certain: true, SourceField: "v"}, false, flowRead{state: flowKnown, value: storage.Value{Kind: storage.ValueList}}, flowRoute054 | flowRouteValue},
		{"a value that Glade cannot read", "Get", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "notEqual", UnreadReference: "$Label.Here"}, false, flowUnreadOf("$Label.Here"), flowRoute054 | flowRouteValue},
		{"a formula field", "Get", storage.WorkflowCriteriaItem{Field: "Bad__c", Operation: "notEqual", Value: "x"}, true, flowRead{}, flowRoute054 | flowRouteCalculated},
		{"a roll-up summary field", "Delete", storage.WorkflowCriteriaItem{Field: "Count__c", Operation: "equals", Value: "0"}, true, flowRead{}, flowRoute054 | flowRouteCalculated},
		{"a calculated field without a formula", "Delete", storage.WorkflowCriteriaItem{Field: "Subtotal", Operation: "equals", Certain: true, SourceField: "v"}, false, flowRead{state: flowNull}, flowRoute054 | flowRouteCalculated},
		{"an operator without a row", "Get", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "notIn", Certain: true, SourceField: "v"}, false, text, flowRoute054 | flowRouteValue},
		{"a number with a number", "Get", storage.WorkflowCriteriaItem{Field: "Amount__c", Operation: "equals", Value: "5.0"}, true, flowRead{}, flowRouteProven},
		{"a number with an empty text", "Get", storage.WorkflowCriteriaItem{Field: "Amount__c", Operation: "equals", Value: ""}, true, flowRead{}, flowRoute054},
		{"Is Null with an empty text", "Get", storage.WorkflowCriteriaItem{Field: "Checked__c", Operation: "isNull", Value: ""}, true, flowRead{}, flowRoute054},
		{"a date with a date", "Get", storage.WorkflowCriteriaItem{Field: "Day__c", Operation: "GreaterThan", Value: "2026-06-15"}, true, flowRead{}, flowRouteProven},
		{"a date with a time", "Get", storage.WorkflowCriteriaItem{Field: "Day__c", Operation: "GreaterThan", Value: "2026-06-15T03:00:00.000Z"}, true, flowRead{}, flowRoute054},
		{"a time with a date", "Get", storage.WorkflowCriteriaItem{Field: "At__c", Operation: "GreaterThanOrEqualTo", Value: "2026-06-15"}, true, flowRead{}, flowRoute054},
		{"an Id with an Id", "Get", storage.WorkflowCriteriaItem{Field: "Parent__c", Operation: "equals", Certain: true, SourceField: "v"}, false, flowRead{state: flowKnown, value: storage.IDValue("a01000000000001AAA")}, flowRouteProven},
		{"an Id with a text that is no Id", "Get", storage.WorkflowCriteriaItem{Field: "Parent__c", Operation: "equals", Certain: true, SourceField: "v"}, false, flowRead{state: flowKnown, value: storage.StringValue("a0100")}, flowRoute054 | flowRouteValue},
		{"a text with an empty text", "Get", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "equals", Value: ""}, true, flowRead{}, flowRoute054},
		{"a text with a number", "Get", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "equals", Value: "9.0"}, true, flowRead{}, flowRoute054},
		{"a value whose origin is not certain, or a filter stored without the mark", "Get", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "notEqual", SourceField: "v"}, false, text, flowRoute054 | flowRouteValue},
		{"a fixed value in a filter without the mark", "Get", storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "notEqual", Value: "abc"}, true, flowRead{}, flowRouteProven},
		{"a field that the object does not have", "Get", storage.WorkflowCriteriaItem{Field: "Nope__c", Operation: "notEqual", Value: "x"}, true, flowRead{}, flowRoute054},
	} {
		if got := flowFilterChosen(engine.flowFilterGuard(c.element, "F", definition, c.item, c.literal, c.read, definition, nil), true).Route; got != c.route {
			t.Errorf("%s: route %d, want %d", c.name, got, c.route)
		}
	}
}

// An update of $Record with "and" wrote without a condition up to 0.5.4, and a flow
// with another logic did not run. A condition with a row decides. One without a row
// holds with "and". With another logic it keeps the element from writing: the element
// never writes where 0.5.4 did not, unless every condition has a row.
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
	}{
		{"a condition with a row that misses", []storage.WorkflowCriteriaItem{misses}, "", false},
		{"a condition with a row that holds", []storage.WorkflowCriteriaItem{holds}, "", true},
		{"a formula that Glade cannot calculate alone", []storage.WorkflowCriteriaItem{unread}, "", true},
		{"a value that Glade cannot read alone", []storage.WorkflowCriteriaItem{global}, "", true},
		{"and, with one that misses", []storage.WorkflowCriteriaItem{misses, unread}, "", false},
		{"and, the other way round", []storage.WorkflowCriteriaItem{unread, misses}, "", false},
		{"and, with one that holds", []storage.WorkflowCriteriaItem{holds, unread, global}, "", true},
		{"or, with one that misses", []storage.WorkflowCriteriaItem{misses, unread}, "1 OR 2", false},
		{"or, with one that holds", []storage.WorkflowCriteriaItem{holds, unread}, "1 OR 2", false},
		{"or, both with a row", []storage.WorkflowCriteriaItem{holds, misses}, "1 OR 2", true},
		{"or, without a row", []storage.WorkflowCriteriaItem{unread, global}, "1 OR 2", false},
		{"numbered, the one that holds beside an or", []storage.WorkflowCriteriaItem{holds, unread, global}, "1 AND (2 OR 3)", false},
		{"numbered, the one that holds in the or", []storage.WorkflowCriteriaItem{holds, misses, global}, "1 AND (2 OR 3)", false},
		{"numbered, two that hold", []storage.WorkflowCriteriaItem{holds, unread, holds}, "1 AND (2 OR 3)", false},
		{"numbered, all with a row", []storage.WorkflowCriteriaItem{holds, misses, holds}, "1 AND (2 OR 3)", true},
	} {
		step := storage.FlowStep{Kind: "fieldUpdate", RecordUpdate: storage.FlowRecordUpdate{Name: "Do", Criteria: c.criteria, CriteriaLogic: c.logic}}
		applies, err := engine.flowRecordUpdateApplies("F", step, record, definition, frame)
		if err != nil || applies != c.applies {
			t.Errorf("%s: applies %t, %v; want %t", c.name, applies, err, c.applies)
		}
	}
}

// A calculated field of which a record stores no value: 0.5.4 took it for empty. A
// filter that finds the record only through that fails the element, and one that does
// not find it goes on.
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
		{"a roll-up never calculated, Equal To 0", storage.WorkflowCriteriaItem{Field: "Count__c", Operation: "equals", Value: "0"}, bare, false, false},
		{"a roll-up never calculated, Not Equal To 0", storage.WorkflowCriteriaItem{Field: "Count__c", Operation: "notEqual", Value: "0"}, bare, false, true},
		{"a stored roll-up, Not Equal To 0", storage.WorkflowCriteriaItem{Field: "Count__c", Operation: "notEqual", Value: "0"}, stored, true, false},
		// A calculated field without a formula, as the subtotal of a quote, against an
		// empty field of the record that starts the flow.
		{"a calculated field without a formula, Equal To an empty field", storage.WorkflowCriteriaItem{Field: "Subtotal", Operation: "equals", Certain: true, SourceField: "Amount__c"}, bare, false, false},
		{"the same, Not Equal To a text", storage.WorkflowCriteriaItem{Field: "Subtotal", Operation: "notEqual", Value: "x"}, bare, false, true},
	} {
		del := storage.FlowRecordDelete{Name: "Do", ObjectName: "Node__c", Criteria: []storage.WorkflowCriteriaItem{c.item}}
		bound, err := engine.flowBindFilters(flowUse{flow: "F", kind: "Delete Records", name: "Do", object: "Node__c"}, "", del.Criteria, source, definition, frame)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		del.Criteria = bound
		matches, known := engine.evaluateFlowRecordDeleteCriteria(del, c.record, definition, definition, source, frame)
		if matches != c.matches || known == c.refused {
			t.Errorf("%s: matches=%t known=%t, want matches=%t refused=%t", c.name, matches, known, c.matches, c.refused)
		}
		if c.refused {
			err := engine.flowFilterFailure("Delete Records", "Do", definition, nil)
			if err == nil || !strings.Contains(err.Error(), "the Delete Records element Do of flow F filters by the calculated field Node__c."+c.item.Field+", which Glade cannot read") {
				t.Errorf("%s: %v", c.name, err)
			}
		}
	}
}

// The value of a filter that has no row whatever it holds: a calculated field of a
// record that Get Records found, which Get Records calculates in its own way, and a
// name that is both a variable of the flow and a field of the record that starts it.
// 0.5.4 answers. In Delete Records it took a number for an empty text and found no
// record by it, and so it is here. A stored field of the record that Get Records found
// is compared as the rows say.
//
// NATIVE flow-filter-operators/org.tsv Num_EqualTo_delete_N for the stored field.
func TestFlowFilterValueWithoutARow(t *testing.T) {
	engine, definition, frame := flowGuardFixture()
	source := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Amount__c": storage.DecimalValue("5")}}
	frame.lookupOutputs[flowFrameKey("Look")] = flowLookupOutput{definition: definition, record: storage.Record{Object: "Node__c", ID: "a01000000000001AAA", Fields: map[string]storage.Value{"Amount__c": storage.DecimalValue("1"), "Calc__c": storage.DecimalValue("1")}}}
	frame.variables[flowFrameKey("Amount__c")] = storage.FlowVariable{Name: "Amount__c", DataType: "Number"}
	frame.scalars[flowFrameKey("Amount__c")] = storage.DecimalValue("7.5")
	one := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Amount__c": storage.DecimalValue("1")}}
	other := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Amount__c": storage.DecimalValue("7.5")}}
	for _, c := range []struct {
		name, reference string
		route           uint8
		record          storage.Record
		matches         bool
	}{
		{"a stored field of the record that Get Records found", "Look.Amount__c", flowRouteProven, one, true},
		{"a calculated field of it", "Look.Calc__c", flowRoute054 | flowRouteValue, one, false},
		{"a calculated field of a parent of it", "Look.Parent__r.Calc__c", flowRoute054, one, false},
		{"a variable with the name of a field", "Amount__c", flowRoute054 | flowRouteValue, other, false},
	} {
		del := storage.FlowRecordDelete{Name: "Do", ObjectName: "Node__c", Criteria: []storage.WorkflowCriteriaItem{{Field: "Amount__c", Operation: "equals", Certain: true, SourceField: c.reference}}}
		bound, err := engine.flowBindFilters(flowUse{flow: "F", kind: "Delete Records", name: "Do", object: "Node__c"}, "", del.Criteria, source, definition, frame)
		if err != nil || bound[0].Guard().Route != c.route {
			t.Fatalf("%s: bound %+v, %v", c.name, bound, err)
		}
		del.Criteria = bound
		if matches, _ := engine.evaluateFlowRecordDeleteCriteria(del, c.record, definition, definition, source, frame); matches != c.matches {
			t.Errorf("%s: matches=%t, want %t", c.name, matches, c.matches)
		}
	}
}

// An update of a parent of $Record knows its object only when it runs, and a filter with
// numbered logic or with a formula beside another logic than "and" has no row as a
// whole: every filter of such an element goes to the comparison of 0.5.4.
func TestFlowFiltersOfAnElementWithoutARowAsAWhole(t *testing.T) {
	engine, definition, frame := flowGuardFixture()
	frame.variables[flowFrameKey("want")] = storage.FlowVariable{Name: "want", DataType: "String"}
	frame.scalars[flowFrameKey("want")] = storage.StringValue("abc")
	source := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{}}
	listed := storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "notEqual", Certain: true, SourceField: "want"}
	unlisted := storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "Contains", Certain: true, SourceField: "want"}
	formula := storage.WorkflowCriteriaItem{Field: "Tag__c", Operation: "equals", Formula: "\"x\""}
	for _, c := range []struct {
		name     string
		use      flowUse
		logic    string
		criteria []storage.WorkflowCriteriaItem
		proven   bool
	}{
		{"and", flowUse{flow: "F", kind: "Get Records", name: "Do", object: "Node__c"}, "and", []storage.WorkflowCriteriaItem{listed, unlisted}, true},
		{"or, all listed", flowUse{flow: "F", kind: "Get Records", name: "Do", object: "Node__c"}, "or", []storage.WorkflowCriteriaItem{listed, listed}, true},
		{"or, one not listed", flowUse{flow: "F", kind: "Get Records", name: "Do", object: "Node__c"}, "or", []storage.WorkflowCriteriaItem{listed, unlisted}, false},
		{"numbered and, one not listed", flowUse{flow: "F", kind: "Get Records", name: "Do", object: "Node__c"}, "numbered", []storage.WorkflowCriteriaItem{listed, unlisted}, false},
		{"or, with a formula", flowUse{flow: "F", kind: "Get Records", name: "Do", object: "Node__c"}, "or", []storage.WorkflowCriteriaItem{listed, formula}, false},
		{"and, with a formula", flowUse{flow: "F", kind: "Get Records", name: "Do", object: "Node__c"}, "", []storage.WorkflowCriteriaItem{listed, formula}, true},
		{"an update of a parent", flowUse{flow: "F", kind: "Update Records", name: "Do", object: "Node__c", unlisted: true}, "", []storage.WorkflowCriteriaItem{{Field: "Tag__c", Operation: "notEqual", Value: "abc"}}, false},
	} {
		bound, err := engine.flowBindFilters(c.use, c.logic, c.criteria, source, definition, frame)
		if err != nil || (bound[0].Guard().Route == flowRouteProven) != c.proven {
			t.Errorf("%s: bound %+v, %v; want the first one listed: %t", c.name, bound, err, c.proven)
		}
	}
}

// A filter without a row has the answer of the comparison of 0.5.4, record for record.
func TestFlowFilterWithoutARowAnswersAs054(t *testing.T) {
	engine, definition, frame := flowGuardFixture()
	frame.variables[flowFrameKey("want")] = storage.FlowVariable{Name: "want", DataType: "String"}
	frame.scalars[flowFrameKey("want")] = storage.StringValue("ABC")
	source := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{}}
	records := []storage.Record{
		{Object: "Node__c", Fields: map[string]storage.Value{"Name": storage.StringValue("abc"), "Sensitive": storage.StringValue("abc"), "Tag__c": storage.StringValue("abc")}},
		{Object: "Node__c", Fields: map[string]storage.Value{"Name": storage.StringValue("ABC"), "Sensitive": storage.StringValue("ABC"), "Tag__c": storage.StringValue("ABC")}},
		{Object: "Node__c", Fields: map[string]storage.Value{}},
	}
	for _, item := range []storage.WorkflowCriteriaItem{
		{Field: "Name", Operation: "Contains", SourceField: "want"}, {Field: "Sensitive", Operation: "notEqual", Value: "ABC"},
		{Field: "Sensitive", Operation: "equals", SourceField: "want"}, {Field: "Tag__c", Operation: "notEqual", SourceField: "want", Related: true},
	} {
		for _, kind := range []string{"Get Records", "Update Records", "Delete Records"} {
			bound, err := engine.flowBindFilters(flowUse{flow: "F", kind: kind, name: "Do", object: "Node__c"}, "", []storage.WorkflowCriteriaItem{item}, source, definition, frame)
			if err != nil || bound[0].Guard().Route&flowRouteProven != 0 {
				t.Fatalf("%s %+v: bound %+v, %v", kind, item, bound, err)
			}
			for i, record := range records {
				var matches, known, old, oldKnown bool
				switch kind {
				case "Get Records":
					matches, known = engine.evaluateFlowLookupCriteria(bound[0], record, definition, source, definition, frame)
					old, oldKnown, _ = engine.flowFilter054Get(&item, record, definition, source, definition, frame, nil)
				case "Update Records":
					matches, known = engine.evaluateFlowRecordUpdateCriteria(storage.FlowRecordUpdate{Name: "Do", Criteria: bound}, record, definition, source, definition, frame)
					old, oldKnown, _ = engine.flowFilter054Update(item, record, definition, source, definition, frame)
				default:
					del := storage.FlowRecordDelete{Name: "Do", ObjectName: "Node__c", Criteria: bound}
					matches, known = engine.evaluateFlowRecordDeleteCriteria(del, record, definition, definition, source, frame)
					old, oldKnown, _ = engine.flowFilter054Delete(del, item, record, definition, definition, source, frame, "")
				}
				if matches != old || known != oldKnown {
					t.Errorf("%s %+v, record %d: matches=%t known=%t, 0.5.4 matches=%t known=%t", kind, item, i, matches, known, old, oldKnown)
				}
			}
		}
	}
}

// A listed comparison reads the filtered field as release 0.5.4 read it: also under the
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
			bound, err := engine.flowBindFilters(flowUse{flow: "F", kind: "Delete Records", name: "Do", object: "Node__c"}, "", del.Criteria, storage.Record{}, definition, frame)
			if err != nil || bound[0].Guard().Route != flowRouteProven {
				t.Fatalf("%+v: bound %+v, %v", item, bound, err)
			}
			del.Criteria = bound
			if matches, known := engine.evaluateFlowRecordDeleteCriteria(del, record, definition, definition, storage.Record{}, frame); matches || !known {
				t.Errorf("stored as %s, %s %s %s: matches=%t known=%t, want no match", stored[0], item.Field, item.Operation, item.Value, matches, known)
			}
		}
	}
}

// A listed comparison does not take the value of another field that the object declares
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
		bound, err := engine.flowBindFilters(flowUse{flow: "F", kind: "Delete Records", name: "Do", object: "Node__c"}, "", del.Criteria, source, definition, frame)
		if err != nil || bound[0].Guard().Route != flowRouteProven {
			t.Fatalf("%s: bound %+v, %v", filtered, bound, err)
		}
		del.Criteria = bound
		if matches, known := engine.evaluateFlowRecordDeleteCriteria(del, record, definition, definition, source, frame); matches || !known {
			t.Errorf("%s equals $Record.Id with only %s filled: matches=%t known=%t, want no match", filtered, stored, matches, known)
		}
	}
}

// A line answers for the API versions of the flows of its rows.
func TestFlowFilterProvenForTheVersionOfTheFlow(t *testing.T) {
	var old, later flowFilterProof
	for _, proof := range flowFilterProven {
		key := proof
		key.capture, key.versions = "", ""
		if strings.Contains(proof.versions, "50.0") && old.element == "" && proof.field != "Time" {
			old = key
		}
		if !strings.Contains(proof.versions, "50.0") && later.element == "" && proof.field != "Time" {
			later = key
		}
	}
	for _, c := range []struct {
		proof   flowFilterProof
		version string
		want    bool
	}{
		{old, "50.0", true}, {old, "62.0", true}, {old, "68.0", true}, {old, "", true},
		{later, "50.0", false}, {later, "61.0", false}, {later, "62.0", true}, {later, "68.0", true}, {later, "", true},
		{flowFilterProof{element: "Get", field: "Time", operator: "EqualTo", value: "filled"}, "68.0", false},
		{flowFilterProof{element: "Get", field: "Time", operator: "EqualTo", value: "filled"}, "67.0", true},
	} {
		if c.proof.element == "" {
			continue // The list has no such line any more.
		}
		frame := newFlowFrame()
		frame.apiVersion = c.version
		if got := flowFilterProvenFor(c.proof, frame); got != c.want {
			t.Errorf("%+v for a flow of %q: %t, want %t", c.proof, c.version, got, c.want)
		}
	}
}

// A number formula of $Record that treats blanks as blanks is not on the list as a
// value. 0.5.4 answers, and its route keeps the mark that fails the element for a
// record found only through the empty value: Not Equal To must not take every record.
func TestFlowFilterGuardOfABlankAsBlankFormulaValue(t *testing.T) {
	engine, definition, frame := flowGuardFixture()
	source := definition
	source.Fields = map[string]storage.Field{}
	for name, field := range definition.Fields {
		source.Fields[name] = field
	}
	source.Fields["Next__c"] = storage.Field{APIName: "Next__c", Type: storage.FieldDecimal, Formula: "Amount__c + 1", FormulaTreatBlanksAs: "BlankAsBlank"}
	source.Fields["Zero__c"] = storage.Field{APIName: "Zero__c", Type: storage.FieldDecimal, Formula: "Amount__c + 1", FormulaTreatBlanksAs: "BlankAsZero"}
	one := flowRead{state: flowKnown, value: storage.DecimalValue("1")}
	for _, c := range []struct {
		operation, value string
		route            uint8
	}{
		{"equals", "Next__c", flowRoute054 | flowRouteValue},
		{"notEqual", "Next__c", flowRoute054 | flowRouteValue},
		{"equals", "Zero__c", flowRoute054 | flowRouteValue | flowRouteProven},
	} {
		item := storage.WorkflowCriteriaItem{Field: "Amount__c", Operation: c.operation, Certain: true, SourceField: c.value}
		if got := engine.flowFilterGuard("Delete", "F", definition, item, false, one, source, frame).Route; got != c.route {
			t.Errorf("%s %s: route %d, want %d", c.operation, c.value, got, c.route)
		}
	}
	// The record that 0.5.4 finds through the empty value fails the element.
	item := storage.WorkflowCriteriaItem{Field: "Amount__c", Operation: "notEqual", Certain: true, SourceField: "Next__c"}
	item.SetGuard(storage.FilterGuard{Route: flowRoute054 | flowRouteValue, Flow: "F"})
	record := storage.Record{Object: "Node__c", Fields: map[string]storage.Value{"Amount__c": storage.DecimalValue("7")}}
	if !engine.flowFilterTainted(&item, true, record, definition) {
		t.Error("a record found through the empty value does not fail the element")
	}
	if engine.flowFilterTainted(&item, false, record, definition) {
		t.Error("a record that the value itself finds fails the element")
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
