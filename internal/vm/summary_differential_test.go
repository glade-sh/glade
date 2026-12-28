package vm

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
)

func summaryReadOrg(self, tracked bool) storage.OrgState {
	org := summaryValidationScopeOrg(false)
	account := org.Objects["Account"]
	account.Definition.ValidationRules = nil
	fields := account.Definition.Fields
	fields["OtherCount__c"] = storage.Field{APIName: "OtherCount__c", Type: storage.FieldSummary, DisplayType: "INTEGER", SummaryOperation: "count", SummaryForeignKey: "Line__c.Other__c"}
	org.Objects["Line__c"].Definition.Fields["Other__c"] = storage.Field{APIName: "Other__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Other__r"}
	fields["Pick__c"] = storage.Field{APIName: "Pick__c", Type: storage.FieldReference, ReferenceTo: []string{"Line__c"}, RelationshipName: "Pick__r"}
	account.Definition.Relations = append(account.Definition.Relations, storage.Relationship{Field: "Pick__c", ParentObjects: []string{"Line__c"}, SetNullOnDelete: true})
	org.Objects["Account"] = account
	top := "Group__c"
	if self {
		top = "Account"
	} else {
		org.Objects[top] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: top, KeyPrefix: "a06", Fields: map[string]storage.Field{"Name": {APIName: "Name", Type: storage.FieldString}}}, Records: map[storage.ID]storage.Record{}}
	}
	fields["Top__c"] = storage.Field{APIName: "Top__c", Type: storage.FieldReference, ReferenceTo: []string{top}, RelationshipName: "Top__r"}
	fields["Echo__c"] = storage.Field{APIName: "Echo__c", Type: storage.FieldCalculated, DisplayType: "DOUBLE", Formula: "Top__r.Total__c"}
	upper := org.Objects[top].Definition.Fields
	upper["Total__c"] = storage.Field{APIName: "Total__c", Type: storage.FieldSummary, DisplayType: "DOUBLE", SummaryOperation: "sum", SummaryForeignKey: "Account.Top__c", SummarizedField: "Account.LineCount__c"}
	amount := "Echo__c"
	if self {
		amount = "Total__c"
	}
	upper["Indirect__c"] = storage.Field{APIName: "Indirect__c", Type: storage.FieldSummary, DisplayType: "DOUBLE", SummaryOperation: "sum", SummaryForeignKey: "Account.Top__c", SummarizedField: "Account." + amount}
	if tracked {
		storage.TrackOrgRecords(&org)
	}
	return org
}

const readSummaryParents = `
	for (Account p : [SELECT Name, LineCount__c, OtherCount__c, Echo__c, Pick__c FROM Account ORDER BY Name]) {
		System.debug('query|' + p.Name + '|' + p.LineCount__c + '|' + p.get('OtherCount__c') + '|' + p.Echo__c + '|' + (p.Pick__c != null));
	}
`

func observeSummarySaves(t *testing.T, self, tracked, journal, bound bool) ([]string, *VM) {
	t.Helper()
	defer SetBoundTier(bound)()
	org := summaryReadOrg(self, tracked)
	machine := New(nil)
	machine.SetOrg(&org)
	if journal {
		machine.SetIsolationJournal(storage.NewIsolationJournal(&org))
	}
	top := "Group__c"
	if self {
		top = "Account"
	}
	query := readSummaryParents + `
	for (` + top + ` g : [SELECT Name, Total__c, Indirect__c FROM ` + top + ` ORDER BY Name]) {
		System.debug('upper|' + g.Name + '|' + g.Total__c + '|' + g.Indirect__c);
	}
	`
	triggers := []string{"Account"}
	if !self {
		triggers = append(triggers, top)
	}
	for _, object := range triggers {
		for _, timing := range []string{triggerTimingBefore, triggerTimingAfter} {
			values := "row.LineCount__c + '|' + row.OtherCount__c + '|' + row.Echo__c + '|' + (row.Pick__c != null)"
			if object == top {
				values = "row.Total__c + '|' + row.Indirect__c"
			}
			program, err := CompileAnonymous("for (" + object + " row : Trigger.new) {System.debug('" + timing + "|' + row.Name + '|' + " + values + ");}" + query)
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.RegisterTrigger(Trigger{Name: object + timing, Object: object, Timing: timing, Operation: "update", Program: program}); err != nil {
				t.Fatal(err)
			}
		}
	}
	second := "root.Id"
	if self {
		second = "middle.Id"
	}
	steps := []string{
		top + " root = new " + top + "(Name='root'); insert root;",
		"Account middle = new Account(Name='middle', Top__c=root.Id); insert middle;",
		"Account leaf = new Account(Name='leaf', Top__c=" + second + "); insert leaf;",
		`Line__c a=new Line__c(Account__c=middle.Id,Other__c=leaf.Id);
		Line__c b=new Line__c(Account__c=leaf.Id);
		Line__c c=new Line__c(Account__c=middle.Id,Other__c=leaf.Id);
		insert new List<Line__c>{a,new Line__c(),b,new Line__c(),c};`,
		"middle.Pick__c=a.Id; update middle;",
		"Savepoint sp=Database.setSavepoint();",
		"a.Account__c=leaf.Id; b.Other__c=middle.Id; update new List<Line__c>{a,b};",
		"delete new List<Line__c>{a,b};",
		"undelete new List<Line__c>{a,b};",
		"Database.rollback(sp);",
	}
	var source strings.Builder
	for i, step := range steps {
		fmt.Fprintf(&source, "System.debug('step|%d');\n%s\n%s\n", i, step, query)
	}
	body, err := CompileAnonymous(source.String())
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterMethod(Method{Name: "SummaryProbe.run", ClassName: "SummaryProbe", ReturnType: "void", IsStatic: true, Access: "public", Program: body}); err != nil {
		t.Fatal(err)
	}
	call, err := CompileAnonymous("SummaryProbe.run();")
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(call)
	if err != nil {
		t.Fatal(err)
	}
	trace := strings.Join(result.Debug, "\n")
	for _, mark := range []string{"before|", "after|", "query|", "upper|", "step|9"} {
		if !strings.Contains(trace, mark) {
			t.Fatalf("no %s observations", mark)
		}
	}
	for _, object := range []string{"Line__c", "Account", top} {
		if _, ok := org.Objects[object].RecordsToken(); ok != tracked {
			t.Fatalf("%s tracked=%t, want %t", object, ok, tracked)
		}
	}
	return result.Debug, machine
}

func compareSummaryTrace(got, want []string) error {
	for i := range min(len(got), len(want)) {
		if got[i] != want[i] {
			return fmt.Errorf("observation %d: %q, want %q", i, got[i], want[i])
		}
	}
	if len(got) != len(want) {
		return fmt.Errorf("%d observations, want %d", len(got), len(want))
	}
	return nil
}

func TestSummarySaveObservations(t *testing.T) {
	for _, self := range []bool{false, true} {
		for _, journal := range []bool{false, true} {
			t.Run(fmt.Sprintf("self=%t/journal=%t", self, journal), func(t *testing.T) {
				want, _ := observeSummarySaves(t, self, false, journal, false)
				for _, bound := range []bool{false, true} {
					got, _ := observeSummarySaves(t, self, true, journal, bound)
					if err := compareSummaryTrace(got, want); err != nil {
						t.Fatalf("bound=%t: %v", bound, err)
					}
				}
				t.Logf("%d matching observations per tier", len(want))
			})
		}
	}
}

func TestSummaryQueryCatchesFaultsAfterRollback(t *testing.T) {
	program, err := CompileAnonymous(readSummaryParents)
	if err != nil {
		t.Fatal(err)
	}
	read := func(machine *VM) []string {
		result, err := machine.Execute(program)
		if err != nil {
			t.Fatal(err)
		}
		return result.Debug
	}
	_, full := observeSummarySaves(t, false, false, true, false)
	want := read(full)
	for _, fault := range []string{"stale index", "stale formula input", "lost lookup"} {
		t.Run(fault, func(t *testing.T) {
			_, fast := observeSummarySaves(t, false, true, true, true)
			if err := compareSummaryTrace(read(fast), want); err != nil {
				t.Fatal(err)
			}
			account := fast.Org.Objects["Account"]
			var parent storage.Record
			for _, row := range account.Records {
				if row.Fields["Name"].String == "middle" {
					parent = row.Clone()
				}
			}
			id := parent.Fields["Pick__c"].ID
			if id == "" {
				t.Fatal("rollback lost lookup before fault")
			}
			var restoreLookup func()
			switch fault {
			case "stale index":
				lines := fast.Org.Objects["Line__c"]
				if lines.LiveChildren("Account__c") == nil {
					t.Fatal("missing membership")
				}
				// First observe the missing lookup. Then restore just the field,
				// leaving the index stale as a broken undo would.
				row := lines.Records[id].Clone()
				key := row.Fields["Account__c"]
				delete(row.Fields, "Account__c")
				lines.PutRecord(id, row)
				restoreLookup = func() {
					stale := lines.LiveChildren("Account__c")
					row.Fields["Account__c"] = key
					if slices.Contains(slices.Collect(stale.IDs(key.ID)), id) {
						t.Fatal("fault did not leave stale membership")
					}
				}
			case "stale formula input":
				parent.Fields["LineCount__c"] = storage.IntegerValue(0)
				account.PutRecord(parent.ID, parent)
			case "lost lookup":
				delete(parent.Fields, "Pick__c")
				account.PutRecord(parent.ID, parent)
			}
			got := read(fast)
			if err := compareSummaryTrace(got, want); err == nil {
				t.Fatal("missed " + fault)
			} else {
				t.Log(err)
			}
			if slices.Equal(got, want) {
				t.Fatal("fault did not reach SOQL")
			}
			if restoreLookup != nil {
				restoreLookup()
				if err := compareSummaryTrace(read(fast), want); err != nil {
					t.Fatalf("stale membership after restoring lookup: %v", err)
				}
			}
		})
	}
}

func TestSummaryQuoteTriggerTax(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%t", bound), func(t *testing.T) {
			defer SetBoundTier(bound)()
			org := summaryValidationScopeOrg(false)
			org.Objects["Line__c"].Definition.Fields["Quote__c"] = storage.Field{APIName: "Quote__c", Type: storage.FieldReference, ReferenceTo: []string{"Quote"}}
			storage.ApplyProjectOrgShape(&org, []string{"Quotes"})
			quote := org.Objects["Quote"]
			quote.Definition.Fields["N__c"] = storage.Field{APIName: "N__c", Type: storage.FieldSummary, DisplayType: "INTEGER", SummaryOperation: "count", SummaryForeignKey: "Line__c.Quote__c"}
			const id storage.ID = "0Q0000000000001"
			quote.PutRecord(id, storage.Record{Object: "Quote", ID: id, Fields: map[string]storage.Value{"GrandTotal": storage.DecimalValue("0")}})
			org.Objects["Quote"] = quote
			storage.TrackOrgRecords(&org)
			machine := New(nil)
			machine.SetOrg(&org)
			compile := func(source string) ir.Program {
				p, err := CompileAnonymous(source)
				if err != nil {
					t.Fatal(err)
				}
				return p
			}
			trigger := compile("for(Quote q: Trigger.new) { q.Tax = 5; }")
			if err := machine.RegisterTrigger(Trigger{Name: "SetTax", Object: "Quote", Timing: triggerTimingBefore, Operation: "update", Program: trigger}); err != nil {
				t.Fatal(err)
			}
			body := compile(`
				Quote q = [SELECT Id FROM Quote LIMIT 1];
				insert new Line__c(Quote__c=q.Id);
				System.assertEquals(5,[SELECT Tax FROM Quote LIMIT 1].Tax);
				insert new List<Line__c>{new Line__c(Quote__c=q.Id),new Line__c(Quote__c=q.Id)};
				System.assertEquals(5,[SELECT GrandTotal FROM Quote LIMIT 1].GrandTotal);
			`)
			if err := machine.RegisterMethod(Method{Name: "QuoteProbe.run", ClassName: "QuoteProbe", ReturnType: "void", IsStatic: true, Access: "public", Program: body}); err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(compile("QuoteProbe.run();")); err != nil {
				t.Fatal(err)
			}
		})
	}
}
