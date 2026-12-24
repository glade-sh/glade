package vm

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// summaryValidationScopeOrg has an unfiltered COUNT roll-up from Line__c to
// Account. The Account rule rejects any positive count.
func summaryValidationScopeOrg(grandparent bool) storage.OrgState {
	org := testDataOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["LineCount__c"] = storage.Field{
		APIName: "LineCount__c", Type: storage.FieldSummary, DisplayType: "INTEGER",
		SummaryForeignKey: "Line__c.Account__c", SummaryOperation: "count",
	}
	account.Definition.ValidationRules = []storage.ValidationRule{{
		Name: "RejectLines", Active: true, ErrorConditionFormula: "LineCount__c > 0", ErrorMessage: "no lines",
	}}
	org.Objects["Account"] = account
	org.Objects["Line__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName: "Line__c", KeyPrefix: "a05",
			Fields: map[string]storage.Field{
				"Account__c": {APIName: "Account__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Account__r"},
			},
		},
		Records: make(map[storage.ID]storage.Record),
	}
	return org
}

func runSummaryValidationScope(t *testing.T, org storage.OrgState, afterTrigger, script string) {
	t.Helper()
	machine := New(nil)
	machine.SetOrg(&org)
	if afterTrigger != "" {
		program, err := CompileAnonymous(afterTrigger)
		if err != nil {
			t.Fatal(err)
		}
		if err := machine.RegisterTrigger(Trigger{Name: "AccountAfterUpdate", Object: "Account", Timing: triggerTimingAfter, Operation: "update", Program: program}); err != nil {
			t.Fatal(err)
		}
	}
	program, err := CompileAnonymous(script)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// The captured shape rejects a child whose parent validation fails.
func TestSummaryValidationRejectsDirectChildInserts(t *testing.T) {
	runSummaryValidationScope(t, summaryValidationScopeOrg(false), "", `
Account parent = new Account(Name = 'A');
insert parent;
Database.SaveResult r = Database.insert(new Line__c(Account__c = parent.Id), false);
System.assertEquals(false, r.isSuccess());
System.assertEquals(0, [SELECT COUNT() FROM Line__c]);
`)
}

// Every 200 rows of an insert update the parent on their own, also without a
// trigger on the child.
//
// NATIVE parent_refusal/org.tsv sumBoth, @IsTest at 50.0, 62.0, 67.0 and 68.0
func TestSummaryValidationRejectsOver200Inputs(t *testing.T) {
	runSummaryValidationScope(t, summaryValidationScopeOrg(false), "", `
Account parent = new Account(Name = 'A');
insert parent;
List<Line__c> lines = new List<Line__c>();
for (Integer i = 0; i < 201; i++) { lines.add(new Line__c(Account__c = parent.Id)); }
List<Database.SaveResult> rs = Database.insert(lines, false);
for (Database.SaveResult r : rs) { System.assertEquals(false, r.isSuccess()); }
System.assertEquals(0, [SELECT COUNT() FROM Line__c]);
`)
}

// A row error of the parent's after-update trigger refuses the child.
//
// NATIVE parent_refusal/org.tsv singleAfter, @IsTest at 50.0, 62.0, 67.0 and 68.0
func TestSummaryParentAfterTriggerRowErrorRejectsChild(t *testing.T) {
	org := summaryValidationScopeOrg(false)
	account := org.Objects["Account"]
	account.Definition.ValidationRules[0].ErrorConditionFormula = "Name = 'never'"
	org.Objects["Account"] = account
	runSummaryValidationScope(t, org, `
for (Account a : Trigger.new) { a.addError('after'); }
`, `
Account parent = new Account(Name = 'A');
insert parent;
Database.SaveResult r = Database.insert(new Line__c(Account__c = parent.Id), false);
System.assertEquals(false, r.isSuccess());
System.assertEquals('after', r.getErrors()[0].getMessage());
System.assertEquals(0, [SELECT COUNT() FROM Line__c]);
`)
}

// A parent that is itself rolled up refuses its children too.
//
// NATIVE parent_refusal/org.tsv cntInsert, @IsTest at 50.0, 62.0, 67.0 and 68.0
func TestSummaryValidationRejectsUnderGrandparent(t *testing.T) {
	org := summaryValidationScopeOrg(true)
	org.Objects["Region__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName: "Region__c", KeyPrefix: "a06",
			Fields: map[string]storage.Field{
				"AccountCount__c": {APIName: "AccountCount__c", Type: storage.FieldSummary, DisplayType: "INTEGER", SummaryForeignKey: "Account.Region__c", SummaryOperation: "count"},
			},
		},
		Records: make(map[storage.ID]storage.Record),
	}
	account := org.Objects["Account"]
	account.Definition.Fields["Region__c"] = storage.Field{APIName: "Region__c", Type: storage.FieldReference, ReferenceTo: []string{"Region__c"}, RelationshipName: "Region__r"}
	org.Objects["Account"] = account
	runSummaryValidationScope(t, org, "", `
Region__c region = new Region__c();
insert region;
Account parent = new Account(Name = 'A', Region__c = region.Id);
insert parent;
Database.SaveResult r = Database.insert(new Line__c(Account__c = parent.Id), false);
System.assertEquals(false, r.isSuccess());
System.assertEquals(0, [SELECT COUNT() FROM Line__c]);
`)
}

// Trigger chunks reach the parent-validation path like one list of 200 rows.
//
// NATIVE parent_refusal/org.tsv sumBoth, @IsTest at 50.0, 62.0, 67.0 and 68.0
func TestSummaryValidationTriggeredBulkScope(t *testing.T) {
	for _, tc := range []struct {
		size    int
		success bool
	}{{200, false}, {201, false}} {
		t.Run(fmt.Sprint(tc.size), func(t *testing.T) {
			org := summaryValidationScopeOrg(false)
			machine := New(nil)
			machine.SetOrg(&org)
			trigger, err := CompileAnonymous(`Integer n = Trigger.new.size();`)
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.RegisterTrigger(Trigger{Name: "LineBeforeInsert", Object: "Line__c", Timing: triggerTimingBefore, Operation: "insert", Program: trigger}); err != nil {
				t.Fatal(err)
			}
			source := fmt.Sprintf(`
Account parent = new Account(Name = 'A'); insert parent;
List<Line__c> lines = new List<Line__c>();
for (Integer i = 0; i < %d; i++) { lines.add(new Line__c(Account__c = parent.Id)); }
List<Database.SaveResult> rs = Database.insert(lines, false);
for (Database.SaveResult r : rs) { System.assertEquals(%t, r.isSuccess()); }
`, tc.size, tc.success)
			program, err := CompileAnonymous(source)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Refused setup rows count toward governors, while the rollup pipeline applies
// the same validation boundary as an ordinary insert of the surviving rows.
func TestSetupInsertRowRefusalKeepsRollupValidationAt200Rows(t *testing.T) {
	org := summaryValidationScopeOrg(false)
	storage.EnsureStandardObject(&org, "ChatterExtension")
	runSummaryValidationScope(t, org, "", `
Account ordinaryParent = new Account(Name = 'Ordinary');
Account mixedParent = new Account(Name = 'Mixed');
insert new List<Account>{ordinaryParent, mixedParent};
List<Line__c> ordinary = new List<Line__c>();
List<SObject> mixed = new List<SObject>();
for (Integer i = 0; i < 200; i++) {
	ordinary.add(new Line__c(Account__c = ordinaryParent.Id));
	mixed.add(new Line__c(Account__c = mixedParent.Id));
}
List<Database.SaveResult> ordinaryResults = Database.insert(ordinary, false);
System.assertEquals(false, ordinaryResults[199].isSuccess(), 'ordinary row');
mixed.add(Schema.getGlobalDescribe().get('ChatterExtension').newSObject());
Integer statements = Limits.getDmlStatements();
Integer submitted = Limits.getDmlRows();
List<Database.SaveResult> results = Database.insert(mixed, false);
System.assertEquals(201, results.size());
System.assertEquals(false, results[199].isSuccess(), 'mixed row');
System.assertEquals(ordinaryResults[199].getErrors()[0].getMessage(), results[199].getErrors()[0].getMessage());
System.assertEquals('DML not allowed on ChatterExtension', results[200].getErrors()[0].getMessage());
System.assertEquals(1, Limits.getDmlStatements() - statements);
System.assertEquals(201, Limits.getDmlRows() - submitted);
System.assertEquals(0, [SELECT COUNT() FROM Line__c]);
`)
}

// A grandparent over both masters of a row refuses the row, whichever master
// leads to it, and no total keeps the refused change.
func TestSharedGrandparentRefusesRowsOfBothMasters(t *testing.T) {
	object := func(name, prefix, summed string, parents ...string) storage.ObjectState {
		definition := storage.ObjectDefinition{APIName: name, KeyPrefix: prefix, Fields: map[string]storage.Field{}}
		for i, parent := range parents {
			order := i
			definition.Fields[parent] = storage.Field{APIName: parent, Type: storage.FieldReference, MasterDetail: true, RelationshipOrder: &order, ReferenceTo: []string{parent}, RelationshipName: strings.TrimSuffix(parent, "__c") + "__r"}
		}
		for i, child := range strings.Fields(summed) {
			field := fmt.Sprintf("Count%d__c", i)
			definition.Fields[field] = storage.Field{APIName: field, Type: storage.FieldSummary, DisplayType: "INTEGER", SummaryForeignKey: child, SummaryOperation: "count"}
		}
		return storage.ObjectState{Definition: definition, Records: make(map[storage.ID]storage.Record)}
	}
	sum := func(state storage.ObjectState, children ...string) storage.ObjectState {
		for i, child := range children {
			field := fmt.Sprintf("Sum%d__c", i)
			state.Definition.Fields[field] = storage.Field{APIName: field, Type: storage.FieldSummary, DisplayType: "INTEGER", SummaryForeignKey: child + ".Top__c", SummaryOperation: "sum", SummarizedField: child + ".Count0__c"}
		}
		return state
	}
	for _, rule := range []string{"Sum0__c > 1", "Sum1__c > 1"} {
		org := testDataOrg()
		top := sum(object("Top__c", "a07", ""), "Left__c", "Right__c")
		top.Definition.ValidationRules = []storage.ValidationRule{{Name: "Full", Active: true, ErrorConditionFormula: rule, ErrorMessage: "full"}}
		org.Objects["Top__c"] = top
		org.Objects["Left__c"] = object("Left__c", "a08", "Both__c.Left__c", "Top__c")
		org.Objects["Right__c"] = object("Right__c", "a09", "Both__c.Right__c", "Top__c")
		org.Objects["Both__c"] = object("Both__c", "a0a", "", "Left__c", "Right__c")
		runSummaryValidationScope(t, org, "", `
Top__c one = new Top__c(); Top__c two = new Top__c(); insert new List<Top__c>{one, two};
Left__c l1 = new Left__c(Top__c = one.Id); Left__c l2 = new Left__c(Top__c = two.Id); insert new List<Left__c>{l1, l2};
Right__c r1 = new Right__c(Top__c = one.Id); Right__c r2 = new Right__c(Top__c = two.Id); insert new List<Right__c>{r1, r2};
insert new List<Both__c>{new Both__c(Left__c = l1.Id, Right__c = r1.Id), new Both__c(Left__c = l2.Id, Right__c = r2.Id)};
List<Database.SaveResult> rs = Database.insert(new List<Both__c>{new Both__c(Left__c = l1.Id, Right__c = r1.Id)}, false);
System.assertEquals('full', rs[0].getErrors()[0].getMessage());
System.assertEquals(2, [SELECT COUNT() FROM Both__c]);
for (Top__c t : [SELECT Sum0__c, Sum1__c FROM Top__c]) { System.assertEquals(1, t.Sum0__c); System.assertEquals(1, t.Sum1__c); }
System.assertEquals(1, [SELECT Count0__c FROM Left__c WHERE Id = :l1.Id].Count0__c);
System.assertEquals(1, [SELECT Count0__c FROM Right__c WHERE Id = :r1.Id].Count0__c);
`)
	}
}
