package dml

import (
	"maps"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// flowFilterElements are the three elements that find records with a filter.
func flowFilterElements(engine *Engine, item storage.WorkflowCriteriaItem, record storage.Record, definition storage.ObjectDefinition) map[string]func() (bool, bool) {
	return map[string]func() (bool, bool){
		"Delete": func() (bool, bool) {
			return engine.evaluateFlowRecordDeleteCriteria(storage.FlowRecordDelete{Criteria: []storage.WorkflowCriteriaItem{item}}, record, definition, storage.ObjectDefinition{}, storage.Record{}, nil)
		},
		"Update": func() (bool, bool) {
			return engine.evaluateFlowRecordUpdateCriterion(item, record, definition, storage.Record{}, storage.ObjectDefinition{}, nil)
		},
		"Get": func() (bool, bool) {
			return engine.evaluateFlowLookupCriteria(item, record, definition, storage.Record{}, storage.ObjectDefinition{}, nil)
		},
	}
}

// Glade does not calculate a formula field, or a roll-up summary that was never stored, for
// a filter of Get, Update and Delete Records. A filter that finds the record only if the
// field is empty fails the element, and the error names the field. Every other filter finds
// nothing, as in 0.5.4. No filter finds a record by such a field.
func TestFlowFilterOnAnUncalculatedField(t *testing.T) {
	org := storage.NewOrgState()
	definition := storage.ObjectDefinition{APIName: "Node__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
		"Text__c":  {APIName: "Text__c", Type: storage.FieldString},
		"TextF__c": {APIName: "TextF__c", Type: storage.FieldCalculated, DisplayType: "STRING", Formula: "Text__c"},
		"NumF__c":  {APIName: "NumF__c", Type: storage.FieldCalculated, DisplayType: "DOUBLE", Formula: "5"},
		"BoxF__c":  {APIName: "BoxF__c", Type: storage.FieldCalculated, DisplayType: "BOOLEAN", Formula: `Text__c = "x"`},
		"Count__c": {APIName: "Count__c", Type: storage.FieldSummary, SummaryOperation: "count", SummarizedField: "Kid__c.Node__c"},
	}}
	storage.EnsureStandardObject(&org, "User")
	org.Objects["Node__c"] = storage.ObjectState{Definition: definition, Records: map[storage.ID]storage.Record{}}
	engine := NewEngine(&org)
	records := map[string]storage.Record{
		"two":   {ID: "a01000000000001", Object: "Node__c", Fields: map[string]storage.Value{"Text__c": storage.StringValue("x"), "Count__c": storage.IntegerValue(2)}},
		"three": {ID: "a01000000000002", Object: "Node__c", Fields: map[string]storage.Value{"Text__c": storage.StringValue("y"), "Count__c": storage.IntegerValue(3)}},
		"bare":  {ID: "a01000000000003", Object: "Node__c", Fields: map[string]storage.Value{}},
	}
	null, text, ten, yes := storage.NullValue(), storage.StringValue("x"), storage.DecimalValue("10"), storage.BooleanValue(true)
	const all = "!two !three !bare"
	for _, c := range []struct {
		field, operation string
		value            *storage.Value // Nil for a value that the flow has itself.
		fixed            string
		want, deletes    string // The records that are found, and with "!" those that fail.
	}{
		{"TextF__c", "equals", &null, "", all, ""}, {"TextF__c", "equals", &text, "", "", ""}, {"TextF__c", "equals", nil, "x", "", ""}, {"TextF__c", "equals", nil, "", "", ""},
		{"TextF__c", "notEqual", &null, "", "", ""}, {"TextF__c", "notEqual", &text, "", all, all}, {"TextF__c", "notEqual", nil, "x", all, all}, {"TextF__c", "notEqual", nil, "", "", ""},
		{"TextF__c", "Contains", &null, "", all, ""}, {"TextF__c", "Contains", &text, "", "", ""}, {"TextF__c", "Contains", nil, "x", "", ""},
		{"TextF__c", "StartsWith", &null, "", all, all}, {"TextF__c", "EndsWith", nil, "x", all, all},
		{"TextF__c", "isNull", &yes, "", all, all}, {"TextF__c", "isNull", &null, "", all, all}, {"TextF__c", "isNull", nil, "true", all, all}, {"TextF__c", "isNull", nil, "false", "", ""},
		{"NumF__c", "equals", &null, "", all, ""}, {"NumF__c", "notEqual", &ten, "", all, all}, {"NumF__c", "GreaterThan", &null, "", "", ""}, {"NumF__c", "LessThan", &ten, "", "", ""}, {"NumF__c", "LessThan", nil, "10", "", ""},
		{"BoxF__c", "equals", &null, "", all, ""}, {"BoxF__c", "equals", &yes, "", "", ""}, {"BoxF__c", "notEqual", &yes, "", all, all}, {"BoxF__c", "notEqual", nil, "true", all, all}, {"BoxF__c", "isNull", nil, "true", all, all},
		{"Count__c", "equals", &null, "", "!bare", ""}, {"Count__c", "equals", nil, "0", "", ""}, {"Count__c", "notEqual", nil, "2", "three !bare", "three !bare"}, {"Count__c", "GreaterThan", nil, "2", "three", "three"},
	} {
		item := storage.WorkflowCriteriaItem{Field: c.field, Operation: c.operation, Value: c.fixed}
		if c.value != nil {
			item.SourceField = "value"
			item.Bind(c.value)
		}
		for name, record := range records {
			for element, compare := range flowFilterElements(&engine, item, record, definition) {
				want := " " + c.want + " "
				if element == "Delete" {
					want = " " + c.deletes + " "
				}
				got, known := compare()
				if fails := strings.Contains(want, " !"+name+" "); known == fails || got != strings.Contains(want, " "+name+" ") {
					t.Errorf("%s, %s %s %v %q, %s: found %t (known %t), want%s", element, c.field, c.operation, c.value, c.fixed, name, got, known, want)
				}
			}
		}
	}
	err := engine.flowFilterFailure("delete", "Do", []storage.WorkflowCriteriaItem{{Field: "Text__c"}, {Field: "TextF__c"}}, records["two"], definition)
	if !strings.Contains(err.Error(), "flow record delete Do filters by Node__c.TextF__c, which Glade does not calculate for a filter") {
		t.Error(err)
	}
}

// Equal To and Not Equal To take no notice of upper and lower case in text and picklists,
// for a value that the flow has itself and for one that is read. A field that is unique
// with regard to case keeps it.
//
// NATIVE captures flow-filter-operators Txt_EqualTo, Txt_NotEqualTo, Pck_EqualTo and
// Pck_NotEqualTo, rec, litabc, litABC and litalpha, istest 50.0 62.0 67.0 68.0.
func TestFlowFilterTakesNoNoticeOfCase(t *testing.T) {
	org := storage.NewOrgState()
	definition := storage.ObjectDefinition{APIName: "Node__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
		"Text__c": {APIName: "Text__c", Type: storage.FieldString}, "Pick__c": {APIName: "Pick__c", Type: storage.FieldPicklist}, "Exact__c": {APIName: "Exact__c", Type: storage.FieldString, CaseSensitive: true},
	}}
	org.Objects["Node__c"] = storage.ObjectState{Definition: definition, Records: map[storage.ID]storage.Record{}}
	engine := NewEngine(&org)
	for field := range definition.Fields {
		for _, held := range []string{"abc", "ABC", "abcd", ""} {
			record := storage.Record{ID: "a01000000000001", Object: "Node__c", Fields: map[string]storage.Value{}}
			if held != "" {
				record.Fields[field] = storage.StringValue(held)
			}
			for _, value := range []string{"abc", "ABC"} {
				same := held == value || field != "Exact__c" && strings.EqualFold(held, value)
				for _, operation := range []string{"equals", "notEqual"} {
					for _, read := range []bool{false, true} {
						item := storage.WorkflowCriteriaItem{Field: field, Operation: operation, Value: value}
						if read {
							bound := storage.StringValue(value)
							item.SourceField = "value"
							item.Bind(&bound)
						}
						for element, compare := range flowFilterElements(&engine, item, record, definition) {
							if got, known := compare(); !known || got != (same == (operation == "equals")) {
								t.Errorf("%s, %s %q %s %q, read %t: found %t (known %t)", element, field, held, operation, value, read, got, known)
							}
						}
					}
				}
			}
		}
	}
}

// Is Null with a Boolean variable that nothing has set finds the filled fields, also in Get
// Records. For a checkbox only a checked one is filled, also with a fixed value.
//
// NATIVE captures flow-filter-operators xTxt_* isNull* istest 50.0 62.0 67.0 68.0, and
// empty-matrix B istest 62.0.
func TestFlowFilterIsNull(t *testing.T) {
	org := storage.NewOrgState()
	definition := storage.ObjectDefinition{APIName: "Node__c", KeyPrefix: "a01", Fields: map[string]storage.Field{"Text__c": {APIName: "Text__c", Type: storage.FieldString}, "Box__c": {APIName: "Box__c", Type: storage.FieldBoolean}}}
	org.Objects["Node__c"] = storage.ObjectState{Definition: definition, Records: map[storage.ID]storage.Record{}}
	engine := NewEngine(&org)
	null, yes, no := storage.NullValue(), storage.BooleanValue(true), storage.BooleanValue(false)
	for _, held := range []bool{true, false} {
		record := storage.Record{ID: "a01000000000001", Object: "Node__c", Fields: map[string]storage.Value{"Box__c": storage.BooleanValue(held)}}
		if held {
			record.Fields["Text__c"] = storage.StringValue("x")
		}
		for _, c := range []struct {
			fixed string
			value *storage.Value
			empty bool
		}{{"", &null, false}, {"", &no, false}, {"", &yes, true}, {"false", nil, false}, {"true", nil, true}} {
			for field, want := range map[string]bool{"Text__c": held != c.empty, "Box__c": held && !c.empty} {
				item := storage.WorkflowCriteriaItem{Field: field, Operation: "isNull", Value: c.fixed}
				if c.value != nil {
					item.SourceField = "value"
					item.Bind(c.value)
				}
				for element, compare := range flowFilterElements(&engine, item, record, definition) {
					if got, known := compare(); !known || got != want {
						t.Errorf("%s, %s filled %t, Is Null %q %v: found %t (known %t), want %t", element, field, held, c.fixed, c.value, got, known, want)
					}
				}
			}
		}
	}
}

// Get Records compares by greater and less, and by the start and the end, with a value
// that is read, as Update and Delete Records do.
//
// NATIVE captures flow-filter-operators Num_*_get and Txt_StartsWith_get istest 50.0 62.0
// 67.0 68.0.
func TestFlowGetRecordsComparesWithAValueThatIsRead(t *testing.T) {
	org := storage.NewOrgState()
	definition := storage.ObjectDefinition{APIName: "Node__c", KeyPrefix: "a01", Fields: map[string]storage.Field{"Text__c": {APIName: "Text__c", Type: storage.FieldString}, "Num__c": {APIName: "Num__c", Type: storage.FieldDecimal}}}
	org.Objects["Node__c"] = storage.ObjectState{Definition: definition, Records: map[storage.ID]storage.Record{}}
	engine := NewEngine(&org)
	record := storage.Record{ID: "a01000000000001", Object: "Node__c", Fields: map[string]storage.Value{"Text__c": storage.StringValue("abc"), "Num__c": storage.DecimalValue("5")}}
	for _, c := range []struct {
		field, operation string
		value            storage.Value
		want             bool
	}{
		{"Num__c", "GreaterThan", storage.DecimalValue("4"), true}, {"Num__c", "GreaterThan", storage.DecimalValue("5"), false}, {"Num__c", "GreaterThanOrEqualTo", storage.DecimalValue("5"), true},
		{"Num__c", "LessThan", storage.DecimalValue("5"), false}, {"Num__c", "LessThanOrEqualTo", storage.DecimalValue("5"), true}, {"Num__c", "GreaterThan", storage.NullValue(), true}, {"Num__c", "LessThan", storage.NullValue(), true},
		{"Text__c", "StartsWith", storage.StringValue("AB"), true}, {"Text__c", "EndsWith", storage.StringValue("b"), false}, {"Text__c", "StartsWith", storage.NullValue(), true},
	} {
		item := storage.WorkflowCriteriaItem{Field: c.field, Operation: c.operation, SourceField: "value"}
		item.Bind(&c.value)
		if got, known := engine.evaluateFlowLookupCriteria(item, record, definition, storage.Record{}, storage.ObjectDefinition{}, nil); !known || got != c.want {
			t.Errorf("%s %s %v: found %t (known %t), want %t", c.field, c.operation, c.value, got, known, c.want)
		}
	}
}

// Operators that a type has not in Salesforce fail a filter with a value that is read, and
// do not find every record. A multi-select picklist has Contains, and an empty value finds
// none there.
//
// NATIVE captures flow-filter-operators deploy.tsv and more-types Look_*, Id_* and Mul_*,
// istest 62.0.
func TestFlowFilterOperatorOfAnotherType(t *testing.T) {
	order := []string{"GreaterThan", "GreaterThanOrEqualTo", "LessThan", "LessThanOrEqualTo"}
	start := []string{"StartsWith", "EndsWith"}
	for kind, held := range map[storage.FieldType]storage.Value{
		storage.FieldString: storage.StringValue("x"), storage.FieldPicklist: storage.StringValue("x"), storage.FieldMultiPicklist: storage.StringValue("x;y"), storage.FieldReference: storage.IDValue("001000000000001"),
		storage.FieldID: storage.IDValue("001000000000001"), storage.FieldDecimal: storage.DecimalValue("5"), storage.FieldDate: storage.DateValue("2026-06-15"), storage.FieldBoolean: storage.BooleanValue(true),
	} {
		text := kind == storage.FieldString || kind == storage.FieldPicklist
		ordered := kind == storage.FieldDecimal || kind == storage.FieldDate
		for _, operation := range append(append([]string{}, order...), start...) {
			fits := text
			if operation != "StartsWith" && operation != "EndsWith" {
				fits = ordered
			}
			if matches, compared := flowFilterMatchesMore(operation, storage.Field{Type: kind}, held, storage.NullValue()); matches != fits || compared != fits {
				t.Errorf("%s %s an empty value: found %t, compared %t", kind, operation, matches, compared)
			}
		}
		matches, compared := flowFilterContains(storage.Field{Type: kind}, held, storage.NullValue())
		if matches != text || compared != (text || kind == storage.FieldMultiPicklist) {
			t.Errorf("%s contains an empty value: found %t, compared %t", kind, matches, compared)
		}
	}
}

// The same on the other side: a field of $Record that Glade cannot calculate is no empty
// value: a formula that it does not know, one that refers to such a field, and one of type
// Percent, for which it has 0.05 in place of 5.
func TestFlowReadsNoEmptyValueForAFormulaItCannotCalculate(t *testing.T) {
	f := newFlowValueFixture()
	f.definition.Fields = maps.Clone(f.definition.Fields)
	f.definition.Fields["Bad__c"] = storage.Field{APIName: "Bad__c", Type: storage.FieldCalculated, DisplayType: "STRING", Formula: "NOSUCHFUNCTION(Name)"}
	f.definition.Fields["Outer__c"] = storage.Field{APIName: "Outer__c", Type: storage.FieldCalculated, DisplayType: "STRING", Formula: "Bad__c"}
	f.definition.Fields["Share__c"] = storage.Field{APIName: "Share__c", Type: storage.FieldCalculated, DisplayType: "PERCENT", Formula: "0.05"}
	f.definition.Fields["Good__c"] = storage.Field{APIName: "Good__c", Type: storage.FieldCalculated, DisplayType: "STRING", Formula: "Name"}
	for _, source := range []string{"Bad__c", "$Record.Bad__c", "Outer__c", "$Record.Outer__c", "Share__c"} {
		name := strings.TrimPrefix(source, "$Record.")
		if read := f.read("", source); read.state != flowUnread || !strings.Contains(read.what(), "$Record."+name) {
			t.Errorf("%s reads as %d %q", source, read.state, read.what())
		}
		_, err := f.engine.flowBindFilters(flowUse{"F", "Delete Records", "Do", "Account"}, []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", SourceField: source}}, f.record, f.definition, f.frame)
		if err == nil || !strings.Contains(err.Error(), "filters by $Record."+name+", which Glade cannot read") {
			t.Errorf("%s: %v", source, err)
		}
	}
	if read := f.read("", "Good__c"); read.state != flowKnown || read.value.String != "Acme" {
		t.Errorf("Good__c reads as %d %#v", read.state, read.value)
	}
}

// The filter of an update of $Record compares in memory: with an empty value the text
// operators and less hold for no field, and a lookup is compared as text.
//
// NATIVE captures flow-filter-operators/letters-ijk I istest 62.0, flow-record-filters 6,
// and flow-variables 4 for less.
func TestFlowRecordFilterComparesInMemory(t *testing.T) {
	f := newFlowValueFixture()
	f.definition.Fields = maps.Clone(f.definition.Fields)
	f.definition.Fields["Look__c"] = storage.Field{APIName: "Look__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}}
	f.definition.Fields["Many__c"] = storage.Field{APIName: "Many__c", Type: storage.FieldMultiPicklist}
	f.definition.Fields["Num__c"] = storage.Field{APIName: "Num__c", Type: storage.FieldDecimal}
	f.record.Fields["Look__c"], f.record.Fields["Many__c"], f.record.Fields["Num__c"] = storage.IDValue("001000000000001AAA"), storage.StringValue("a;b"), storage.DecimalValue("5")
	for _, c := range []struct {
		field, operation, value string
		holds                   bool
	}{
		{"Look__c", "Contains", "", false}, {"Look__c", "StartsWith", "", false}, {"Look__c", "Contains", "001000000000001", true}, {"Look__c", "StartsWith", "00100", true}, {"Look__c", "Contains", "nope", false},
		{"Many__c", "Contains", "", false}, {"Many__c", "Contains", "B", true}, {"Many__c", "Contains", "a;b", true}, {"Many__c", "Contains", "c", false}, {"Many__c", "StartsWith", "a", false},
		{"Name", "Contains", "", false}, {"Name", "StartsWith", "", false}, {"Name", "EndsWith", "", false}, {"Name", "StartsWith", "ac", true}, {"Name", "equals", "", false}, {"Name", "notEqual", "", true},
		{"Num__c", "GreaterThan", "", true}, {"Num__c", "LessThan", "", false}, {"Num__c", "LessThanOrEqualTo", "", false}, {"Num__c", "GreaterThan", "4", true},
	} {
		for _, read := range []bool{false, true} {
			item := storage.WorkflowCriteriaItem{Field: c.field, Operation: c.operation, Value: c.value}
			if read {
				value := storage.StringValue(c.value)
				if c.value == "" {
					value = storage.NullValue()
				}
				item.SourceField = "value"
				item.Bind(&value)
			}
			if holds, known := f.engine.flowRecordFilterHolds(item, f.record, f.definition, f.frame); !known || holds != c.holds {
				t.Errorf("%s %s %q, read %t: holds %t (known %t), want %t", c.field, c.operation, c.value, read, holds, known, c.holds)
			}
		}
	}
}
