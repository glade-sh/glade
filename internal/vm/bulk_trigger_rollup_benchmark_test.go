package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A before trigger sets the value rolled up to the parent. The exact matching
// rule runs on both writes and rejects a second insert with the same key.
func BenchmarkBulkTriggerDuplicateRollup(b *testing.B) {
	program, err := CompileAnonymous(`
Account parent = new Account(Name = 'Parent');
insert parent;
List<Line__c> rows = new List<Line__c>();
for (Integer i = 0; i < 100; i++) {
	rows.add(new Line__c(Account__c = parent.Id, Key__c = 'Name' + i));
}
insert rows;
Account inserted = [SELECT Total__c FROM Account WHERE Id = :parent.Id];
System.assertEquals(200, inserted.Total__c);
Database.SaveResult duplicate = Database.insert(new Line__c(Account__c = parent.Id, Key__c = 'Name0'), false);
System.assertEquals(false, duplicate.isSuccess());
System.assertEquals('DUPLICATES_DETECTED', String.valueOf(duplicate.getErrors()[0].getStatusCode()));
for (Line__c row : rows) { row.Key__c = 'Updated' + row.Key__c; }
update rows;
Account updated = [SELECT Total__c FROM Account WHERE Id = :parent.Id];
System.assertEquals(300, updated.Total__c);
`)
	if err != nil {
		b.Fatal(err)
	}
	trigger, err := CompileAnonymous(`
for (Line__c row : Trigger.new) {
	row.Amount__c = Trigger.isInsert ? 2 : 3;
}
`)
	if err != nil {
		b.Fatal(err)
	}

	base := testDataOrg()
	base.APIVersion = "67.0"
	account := base.Objects["Account"]
	account.Definition.Fields["Total__c"] = storage.Field{
		APIName: "Total__c", Type: storage.FieldSummary, DisplayType: "DECIMAL",
		SummarizedField: "Line__c.Amount__c", SummaryForeignKey: "Line__c.Account__c", SummaryOperation: "sum",
	}
	base.Objects["Account"] = account
	base.Objects["Line__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName: "Line__c", KeyPrefix: "a01",
			Fields: map[string]storage.Field{
				"Amount__c":  {APIName: "Amount__c", Type: storage.FieldDecimal},
				"Key__c":     {APIName: "Key__c", Type: storage.FieldString},
				"Account__c": {APIName: "Account__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Account__r", MasterDetail: true},
			},
			DuplicateRules: []storage.DuplicateRule{{
				Object: "Line__c", Name: "DuplicateKey", Active: true, ActionOnInsert: "Block", ActionOnUpdate: "Block",
				MatchRules: []storage.MatchingRule{{
					Object: "Line__c", Name: "ExactKey", Status: "Active",
					Items: []storage.MatchingRuleItem{{Field: "Key__c", Method: "Exact", BlankBehavior: "NullNotAllowed"}},
				}},
			}},
		},
		Records: make(map[storage.ID]storage.Record),
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		org := storage.SnapshotRuntimeOrg(&base)
		machine := New(nil)
		machine.SetOrg(&org)
		for _, operation := range []string{"insert", "update"} {
			if err := machine.RegisterTrigger(Trigger{
				Name: "LineBefore" + operation, Object: "Line__c",
				Timing: triggerTimingBefore, Operation: operation, Program: trigger,
			}); err != nil {
				b.Fatal(err)
			}
		}
		b.StartTimer()
		if _, err := machine.Execute(program); err != nil {
			b.Fatal(err)
		}
	}
}
