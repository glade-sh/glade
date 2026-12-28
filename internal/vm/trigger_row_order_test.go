package vm

import (
	"fmt"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func TestSingleTypeSaveRunAllocations(t *testing.T) {
	rows := make([]storage.Record, 201)
	for i := range rows {
		rows[i].Object = "Account"
	}
	if got := testing.AllocsPerRun(100, func() {
		permissions, mixed := dmlInputTypes(rows)
		if permissions || mixed || typeRunEnds(rows) != nil {
			t.Fatal("unexpected split")
		}
	}); got != 0 {
		t.Fatalf("one object allocated %v times", got)
	}
}

func TestUnobservedTriggerOrderAllocations(t *testing.T) {
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	for _, op := range []string{"update", "delete"} {
		if err := machine.RegisterTrigger(Trigger{Name: "Other", Object: "Contact", Timing: triggerTimingBefore, Operation: op}); err != nil {
			t.Fatal(err)
		}
	}
	rows := make([]storage.Record, 201)
	for i := range rows {
		rows[i] = storage.Record{Object: "Account", ID: storage.ID(fmt.Sprintf("%015d", len(rows)-i))}
	}
	for _, op := range []string{"update", "delete"} {
		direct := testing.AllocsPerRun(100, func() {
			if _, err := machine.runTriggers(triggerTimingBefore, op, rows, rows, nil); err != nil {
				t.Fatal(err)
			}
		})
		group := testing.AllocsPerRun(100, func() {
			failures, got, err := machine.runTriggersByObject(triggerTimingBefore, op, rows, rows, 0, true, "", nil)
			if err != nil || failures != nil || &got[0] != &rows[0] {
				t.Fatalf("unexpected %s dispatch", op)
			}
		})
		t.Logf("%s direct %.0f, grouped %.0f", op, direct, group)
		if group > direct {
			t.Errorf("%s added %.0f allocations without a matching trigger", op, group-direct)
		}
	}
}

func TestMixedSaveWithoutMatchingTriggers(t *testing.T) {
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	rows := make([]storage.Record, 201)
	for i := range rows {
		rows[i].Object = "Account"
	}
	rows[100].Object = "Contact"
	for _, trigger := range []Trigger{
		{Name: "DifferentEvent", Object: "Account", Timing: triggerTimingBefore, Operation: "insert"},
		{Name: "DifferentObject", Object: "Lead", Timing: triggerTimingAfter, Operation: "update"},
	} {
		if err := machine.RegisterTrigger(trigger); err != nil {
			t.Fatal(err)
		}
	}
	for _, timing := range []string{triggerTimingBefore, triggerTimingAfter} {
		for _, op := range []string{"update", "delete"} {
			lookup := testing.AllocsPerRun(100, func() {
				if machine.hasTriggerForDML(timing, op, rows) {
					t.Fatal("unexpected trigger")
				}
			})
			var copied bool
			dispatch := testing.AllocsPerRun(100, func() {
				failures, got, err := machine.runTriggersByObject(timing, op, rows, rows, 0, true, "", nil)
				if err != nil || failures != nil || len(got) != len(rows) {
					t.Fatalf("unexpected %s %s dispatch", timing, op)
				}
				copied = &got[0] != &rows[0]
			})
			t.Logf("%s %s lookup %.0f, dispatch %.0f", timing, op, lookup, dispatch)
			if copied || dispatch > lookup {
				t.Errorf("%s %s copied=%v, extra allocations %.0f", timing, op, copied, dispatch-lookup)
			}
		}
	}
}

// The journal must retain the caller order even with a subscriber and ordinary triggers.
func TestTriggerRowOrderWithChangeEvents(t *testing.T) {
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	machine.EnableTestContext()
	for _, trigger := range []Trigger{
		{Name: "Events", Object: "AccountChangeEvent", Timing: triggerTimingAfter, Operation: "insert"},
		{Name: "Edit", Object: "Account", Timing: triggerTimingBefore, Operation: "update"},
		{Name: "Check", Object: "Account", Timing: triggerTimingBefore, Operation: "delete"},
	} {
		var err error
		switch trigger.Operation {
		case "update":
			trigger.Program, err = CompileAnonymous(`Trigger.new[0].Description = 'first';`)
		case "delete":
			trigger.Program, err = CompileAnonymous(`System.assertEquals('first', Trigger.old[0].Description);`)
		}
		if err != nil {
			t.Fatal(err)
		}
		if err := machine.RegisterTrigger(trigger); err != nil {
			t.Fatal(err)
		}
	}
	var rows []Value
	for i := range 5 {
		row := Object("Account")
		row.Fields["Name"] = String(fmt.Sprintf("row %d", i))
		rows = append(rows, row)
	}
	inserted, err := machine.applyDML("insert", List(rows...), true, "", dml.Options{}, &Result{})
	if err != nil || len(inserted) != len(rows) || hasDMLFailures(inserted) {
		t.Fatalf("insert %v, %v", inserted, err)
	}
	slices.Reverse(rows)
	for i, row := range rows {
		row.Fields["Name"] = String(fmt.Sprintf("changed %d", i))
	}
	for _, op := range []string{"update", "delete"} {
		machine.testContext.changeJournal = nil
		saved, err := machine.applyDML(op, List(rows...), true, "", dml.Options{}, &Result{})
		journal := machine.testContext.changeJournal
		if err != nil || len(saved) != len(rows) || hasDMLFailures(saved) || len(journal) != len(rows) {
			t.Fatalf("%s %v, %v, %d events", op, saved, err, len(journal))
		}
		for i, entry := range journal {
			want := inserted[len(rows)-1-i].ID
			if entry.before.ID != want || saved[i].ID != want {
				t.Errorf("%s journal or result out of order at %d", op, i)
			}
			if op == "update" && (entry.after.Fields["Description"].String == "first") != (i == len(rows)-1) {
				t.Errorf("wrong trigger edit at %d", i)
			}
		}
	}
}

// A later Id releases a key before an earlier Id takes it, including on retry.
func TestTriggerRowOrderUniqueValueRelease(t *testing.T) {
	machine := New(nil)
	org := testDataOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["Code__c"] = storage.Field{APIName: "Code__c", Type: storage.FieldString, Unique: true}
	org.Objects["Account"] = account
	machine.SetOrg(&org)
	guard, err := CompileAnonymous(`for (Account a : Trigger.new) if (a.Name == 'bad') a.addError('no');`)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterTrigger(Trigger{Name: "Guard", Object: "Account", Timing: triggerTimingBefore, Operation: "update", Program: guard}); err != nil {
		t.Fatal(err)
	}
	program, err := CompileAnonymous(`
		Account lo = new Account(Name='low');
		Account bad = new Account(Name='bad');
		Account hi = new Account(Name='high', Code__c='X');
		insert new List<Account>{lo, bad, hi};
		hi.Code__c = 'Y';
		lo.Code__c = 'X';
		Database.SaveResult[] r = Database.update(new List<Account>{hi,bad,lo}, false);
		System.assert(r[0].isSuccess());
		System.assertEquals('no', r[1].getErrors()[0].getMessage());
		System.assert(r[2].isSuccess());
		System.assertEquals(lo.Id, [SELECT Id FROM Account WHERE Code__c = 'X'].Id);
		System.assertEquals(hi.Id, [SELECT Id FROM Account WHERE Code__c = 'Y'].Id);
	`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// Include dispatch, chunk selection and automation in the before/after measurement.
func TestUnobservedSaveAllocations(t *testing.T) {
	for _, op := range []string{"update", "delete"} {
		run := func() {
			machine := New(nil)
			org := testDataOrg()
			machine.SetOrg(&org)
			if err := machine.RegisterTrigger(Trigger{Name: "Other", Object: "Contact", Timing: triggerTimingAfter, Operation: op}); err != nil {
				t.Fatal(err)
			}
			rows := make([]Value, 201)
			for i := range rows {
				rows[i] = Object("Account")
				rows[i].Fields["Name"] = String(fmt.Sprintf("row %d", i))
			}
			if saved, err := machine.applyDML("insert", List(rows...), true, "", dml.Options{}, &Result{}); err != nil || len(saved) != len(rows) || hasDMLFailures(saved) {
				t.Fatalf("insert %v, %v", saved, err)
			}
			slices.Reverse(rows)
			input := typedList("List<SObject>")
			input.listOrigin = allocatedSObjectList
			input.SetList(rows)
			if saved, err := machine.applyDML(op, input, false, "", dml.Options{}, &Result{}); err != nil || len(saved) != len(rows) || hasDMLFailures(saved) {
				t.Fatalf("%s %v, %v", op, saved, err)
			}
		}
		t.Logf("insert and reversed %s, 201 rows, %.0f allocations", op, testing.AllocsPerRun(5, run))
	}
}

// With no source trigger, the Flow still creates its rows in caller order.
func TestTriggerRowOrderFlowCreates(t *testing.T) {
	machine := nestedFlowTriggerExceptionVM(t)
	program, err := CompileAnonymous(`
		Account a = new Account(Name='a'), b = new Account(Name='b');
		Account c = new Account(Name='c'), d = new Account(Name='d');
		insert new List<Account>{a,b,c,d};
		Child__c other = [SELECT Id FROM Child__c ORDER BY Id LIMIT 1];
		a.Name='new a'; b.Name='new b'; c.Name='new c'; d.Name='new d';
		update new List<SObject>{d,b,other,c,a};
		List<Child__c> created = [SELECT Name FROM Child__c WHERE Name LIKE 'new%' ORDER BY Id];
		System.assertEquals(4, created.size());
		System.assertEquals('new d', created[0].Name);
		System.assertEquals('new b', created[1].Name);
		System.assertEquals('new c', created[2].Name);
		System.assertEquals('new a', created[3].Name);
	`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// An unmatched Flow must not delay a workflow refire until the next write.
func TestTriggerRowOrderWorkflowRefire(t *testing.T) {
	machine := New(nil)
	org := testDataOrg()
	account := org.Objects["Account"]
	account.Definition.WorkflowRules = []storage.WorkflowRule{{
		Name: "Mark", Active: true,
		Criteria:     []storage.WorkflowCriteriaItem{{Field: "Description", Operation: "equals", Value: "start"}},
		FieldUpdates: []storage.WorkflowFieldUpdate{{Name: "Mark", Field: "Description", LiteralValue: "marked"}},
	}}
	account.Definition.FlowRules = []storage.FlowRule{{
		Name: "Other", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Update",
		Criteria: []storage.WorkflowCriteriaItem{{Field: "Name", Operation: "equals", Value: "other"}},
	}}
	org.Objects["Account"] = account
	machine.SetOrg(&org)
	check, err := CompileAnonymous(`
		if (Trigger.size == 1 && Trigger.new[0].Description == 'marked') {
			Integer marked = [SELECT count() FROM Account WHERE Description = 'marked'];
			System.assertEquals(Trigger.new[0].Name == 'high' ? 1 : 2, marked);
		}
	`)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterTrigger(Trigger{Name: "CheckMark", Object: "Account", Timing: triggerTimingAfter, Operation: "update", Program: check}); err != nil {
		t.Fatal(err)
	}
	program, err := CompileAnonymous(`
		Account lo = new Account(Name='low'), hi = new Account(Name='high');
		insert new List<Account>{lo,hi};
		lo.Description = 'start';
		hi.Description = 'start';
		update new List<Account>{hi,lo};
		System.assertEquals(2, [SELECT count() FROM Account WHERE Description='marked']);
	`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
