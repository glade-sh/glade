package dml

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A null that stands for something is a null to every other reader, keeps its mark in a
// copy and loses it only by a new value.
func TestFlowStandInIsANullThatCarriesItsMark(t *testing.T) {
	stand := flowStandIn("$Label.Here", "the default of key")
	kept := flowKept(storage.DateTimeValue("2026-10-19T08:00:00.000Z"))
	for _, value := range []storage.Value{stand, kept} {
		if value.Kind != storage.ValueNull || workflowValueString(value) != "" || !storage.ValuesEqual(value, storage.NullValue()) || formulaStorageValue(value).kind != formulaNull {
			t.Fatalf("not a null to the other readers: %#v", value)
		}
		if plain := flowPlain(value.Clone()); plain.String != "" || plain.Kind != storage.ValueNull {
			t.Fatalf("a record would store the mark: %#v", plain)
		}
	}
	resource, note, held, ok := flowStoodFor(stand.Clone())
	if !ok || held != nil || resource != "$Label.Here" || note != "the default of key" {
		t.Fatalf("stand-in read as %q %q %v %t", resource, note, held, ok)
	}
	if _, _, held, ok = flowStoodFor(kept.Clone()); !ok || held == nil || held.Kind != storage.ValueDateTime || held.String != "2026-10-19T08:00:00.000Z" {
		t.Fatalf("kept value read as %#v %t", held, ok)
	}
	for _, plain := range []storage.Value{storage.NullValue(), storage.StringValue(""), storage.StringValue(flowStandInMark + "x"), {}} {
		if _, _, _, ok := flowStoodFor(plain); ok {
			t.Fatalf("%#v taken for a mark", plain)
		}
	}
}

type flowValueFixture struct {
	engine     *Engine
	record     storage.Record
	definition storage.ObjectDefinition
	frame      *flowFrame
}

func newFlowValueFixture() flowValueFixture {
	org := testOrg()
	engine := NewEngine(&org)
	record := storage.Record{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Acme")}}
	frame := newFlowFrame()
	seedFlowFrame(&engine, &record, frame)
	variables := []storage.FlowVariable{
		{Name: "key", DataType: "String", DefaultValue: &storage.Value{Kind: storage.ValueNull}, UnreadReference: "$Label.Here"},
		{Name: "unset", DataType: "String", UnreadReference: "$Label.Here"},
		{Name: "copy", DataType: "String", DefaultValue: &storage.Value{Kind: storage.ValueNull}},
		{Name: "count", DataType: "Number"},
		{Name: "odd", DataType: "Number", DefaultUnknown: true},
		{Name: "text", DataType: "String", DefaultValue: &storage.Value{Kind: storage.ValueString, String: "x"}},
	}
	flowCoreSeedScalarDefaults(variables, frame)
	return flowValueFixture{engine: &engine, record: record, definition: org.Objects["Account"].Definition, frame: frame}
}

func (f flowValueFixture) read(marked, source string) flowRead {
	return f.engine.flowReadReference(marked, source, f.record, f.definition, f.frame, false)
}

// The one reader tells a value, nothing, a value that Glade cannot read, and a reference
// that it leaves to the element.
func TestFlowReadReferenceTellsTheFourApart(t *testing.T) {
	f := newFlowValueFixture()
	for _, row := range []struct {
		name, marked, source string
		state                flowReadState
		what                 string
	}{
		{"a global variable has no reader", "$Label.Here", "", flowUnread, "$Label.Here"},
		{"another one", "$Organization.Id", "", flowUnread, "$Organization.Id"},
		{"no fault is no message", "$Flow.FaultMessage", "", flowNull, ""},
		{"a field of the record", "", "Name", flowKnown, ""},
		{"a default that Glade cannot read, held as a null", "", "key", flowUnread, "$Label.Here (the default of key)"},
		{"the same, not held at all", "", "unset", flowUnread, "$Label.Here (the default of unset)"},
		{"a text variable without a default", "", "copy", flowNull, ""},
		{"a number that nothing has set", "", "count", flowNull, ""},
		{"a default that Glade does not model", "", "odd", flowUnsaid, ""},
		{"a default that it reads", "", "text", flowKnown, ""},
		{"nothing of that name", "", "nowhere.Field__c", flowUnsaid, ""},
	} {
		got := f.read(row.marked, row.source)
		if got.state != row.state || got.state == flowUnread && got.what() != row.what {
			t.Errorf("%s: state %d %q, want %d %q", row.name, got.state, got.what(), row.state, row.what)
		}
	}
}

// A default stands until the first value, also a null, whoever writes it. A copy of the
// variable stands for the same.
func TestFlowDefaultEndsWithAnyValueAndTravelsInACopy(t *testing.T) {
	f := newFlowValueFixture()
	copied := storage.FlowAssignment{Name: "Copy", Target: "copy", Operator: "Assign", SourceField: "key"}
	if err := f.engine.applyFlowAssignmentStep(copied, f.frame); err != nil {
		t.Fatal(err)
	}
	f.engine.flowCarry(copied, f.record, f.definition, f.frame)
	if got := f.read("", "copy"); got.state != flowUnread || got.what() != "$Label.Here (the default of key)" {
		t.Fatalf("the copy reads as %d %q", got.state, got.what())
	}
	// Each of these is a way in which the engine gives a variable a value.
	writes := map[string]func(frame *flowFrame, name string){
		"a null written to the frame": func(frame *flowFrame, name string) { frame.scalars[flowFrameKey(name)] = storage.NullValue() },
		"setScalar":                   func(frame *flowFrame, name string) { frame.setScalar(name, storage.NullValue()) },
		"an empty text":               func(frame *flowFrame, name string) { frame.scalars[flowFrameKey(name)] = storage.StringValue("") },
	}
	for name, write := range writes {
		f = newFlowValueFixture()
		for _, variable := range []string{"key", "unset"} {
			write(f.frame, variable)
			if got := f.read("", variable); got.state == flowUnread {
				t.Errorf("%s: the default of %s still stands", name, variable)
			}
		}
	}
	f = newFlowValueFixture()
	if err := f.engine.applyFlowAssignmentStep(storage.FlowAssignment{Name: "Clear", Target: "key", Operator: "Assign", SourceField: "copy"}, f.frame); err != nil {
		t.Fatal(err)
	}
	if got := f.read("", "key"); got.state != flowNull {
		t.Errorf("an assigned null reads as %d %q", got.state, got.what())
	}
}

// A filter never compares with an empty text in place of a value that Glade cannot
// read: bound or not, it fails.
func TestFlowFilterNeverTakesAnUnreadValueForEmpty(t *testing.T) {
	f := newFlowValueFixture()
	for _, item := range []storage.WorkflowCriteriaItem{
		{Field: "Name", Operation: "notEqual", UnreadReference: "$Label.Here"},
		{Field: "Name", Operation: "contains", SourceField: "key"},
		{Field: "Name", Operation: "contains", SourceField: "unset"},
	} {
		if value, ok := f.engine.flowFilterValue(item, f.record, f.definition, f.frame); ok {
			t.Errorf("%+v compares with %#v", item, value)
		}
		for _, use := range []flowUse{{"F", "Get Records", "Do", "Account"}, {"F", "Update Records", "Do", "Account"}, {"F", "Delete Records", "Do", "Account"}, {flow: "F", kind: "Update Records", name: "Do"}} {
			_, err := f.engine.flowBindFilters(use, []storage.WorkflowCriteriaItem{item}, f.record, f.definition, f.frame)
			if err == nil || !strings.Contains(err.Error(), "the "+use.kind+" element Do of flow F filters by $Label.Here") || !strings.Contains(err.Error(), "which Glade cannot read") {
				t.Errorf("%s %+v: %v", use.kind, item, err)
			}
		}
		for place, match := range map[string]func() (bool, bool){
			"Update Records": func() (bool, bool) {
				return f.engine.evaluateFlowRecordUpdateCriterion(item, f.record, f.definition, f.record, f.definition, f.frame)
			},
			"Get Records": func() (bool, bool) {
				return f.engine.evaluateFlowLookupCriteria(item, f.record, f.definition, f.record, f.definition, f.frame)
			},
			"Delete Records": func() (bool, bool) {
				return f.engine.evaluateFlowRecordDeleteCriteria(storage.FlowRecordDelete{Name: "Do", ObjectName: "Account", Criteria: []storage.WorkflowCriteriaItem{item}}, f.record, f.definition, f.definition, f.record, f.frame)
			},
			"Update Records on $Record": func() (bool, bool) { return f.engine.flowRecordFilterHolds(item, f.record, f.definition, f.frame) },
		} {
			if matches, supported := match(); matches || supported {
				t.Errorf("%s, not bound, compares %+v: matches=%t supported=%t", place, item, matches, supported)
			}
		}
	}
	bound, err := f.engine.flowBindFilters(flowUse{"F", "Get Records", "Do", "Account"}, []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", SourceField: "Name"}, {Field: "Name", Operation: "equals", SourceField: "copy"}, {Field: "Name", Operation: "equals", Value: "x"}}, f.record, f.definition, f.frame)
	if err != nil || bound[0].Bound() == nil || bound[0].Bound().String != "Acme" || bound[1].Bound() == nil || bound[1].Bound().Kind != storage.ValueNull || bound[1].Bound().String != "" || bound[2].Bound() != nil {
		t.Fatalf("bound %+v %v", bound, err)
	}
}

// The functions that compare a filter get its value from flowFilterValue alone. A
// reader of the engine that is called there directly would take a value that Glade
// cannot read for an empty one.
func TestFlowFiltersReadOnlyThroughTheOneReader(t *testing.T) {
	compare := map[string]bool{"evaluateFlowRecordUpdateCriterion": true, "evaluateFlowRecordUpdateCriteria": true, "evaluateFlowRecordDeleteCriteria": true, "evaluateFlowLookupCriteriaCached": true, "evaluateFlowLookupCriteria": true, "flowRecordFilterHolds": true, "flowRecordUpdateApplies": true, "flowFilterMatchesID": true, "flowFilterMatchesTime": true, "flowFilterMatchesNumber": true, "flowRecordUpdateTargetIDs": true}
	readers := map[string]bool{"flowRecordUpdateSourceValue": true, "flowRecordUpdateAuditSourceValue": true, "flowRecordSourceValue": true, "flowFrameReferenceValue": true, "flowFrameReferenceValueWithTemplates": true, "flowFrameReferenceValueAudit": true, "flowLookupParentReferenceValue": true, "flowRefsRelationshipValue": true, "sourceRecordResolvedFieldValue": true, "flowLookupSourceValue": true, "flowReadReference": true, "flowReadResource": true, "flowReadSource": true}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !compare[fn.Name.Name] {
				continue
			}
			seen[fn.Name.Name] = true
			ast.Inspect(fn.Body, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				called := ""
				switch target := call.Fun.(type) {
				case *ast.SelectorExpr:
					called = target.Sel.Name
				case *ast.Ident:
					called = target.Name
				}
				if readers[called] {
					t.Errorf("%s calls %s: a filter reads its value through flowFilterValue", fn.Name.Name, called)
				}
				return true
			})
		}
	}
	for name := range compare {
		if !seen[name] {
			t.Errorf("%s is gone: name the function that compares in its place", name)
		}
	}
}
