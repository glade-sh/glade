package soql_test

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// BenchmarkApexQueryMix executes four inline queries in one Apex transaction.
func BenchmarkApexQueryMix(b *testing.B) {
	org := storage.NewOrgState()
	accounts := storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName: "Account", KeyPrefix: "001",
			Fields: map[string]storage.Field{
				"Name":     {APIName: "Name", Type: storage.FieldString},
				"Phone":    {APIName: "Phone", Type: storage.FieldString},
				"ParentId": {APIName: "ParentId", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Parent"},
			},
			Relations: []storage.Relationship{{Field: "ParentId", ParentObjects: []string{"Account"}, ParentRelationship: "Parent", ChildRelationship: "ChildAccounts"}},
		},
	}
	records := make(map[storage.ID]storage.Record, 10000)
	for i := 0; i < 10000; i++ {
		id := storage.ID(fmt.Sprintf("001%012d", i+1))
		fields := map[string]storage.Value{
			"Name":  storage.StringValue(fmt.Sprintf("Account %05d", 9999-i)),
			"Phone": storage.StringValue(fmt.Sprintf("group-%d", i%4)),
		}
		if i > 0 {
			fields["ParentId"] = storage.IDValue("001000000000001")
		}
		records[id] = storage.Record{Object: "Account", ID: id, Fields: fields}
	}
	accounts.SetRecords(records)
	org.Objects["Account"] = accounts
	program, err := vm.CompileAnonymous(`
		List<Account> point = [SELECT Id, Name FROM Account WHERE Id = '001000000000001'];
		System.assertEquals('Account 09999', point[0].Name);
		List<Account> ordered = [SELECT Name FROM Account WHERE Phone = 'group-2' ORDER BY Name LIMIT 50];
		System.assertEquals(50, ordered.size());
		System.assertEquals('Account 00001', ordered[0].Name);
		List<Account> children = [SELECT Name, Parent.Name FROM Account WHERE Phone = 'group-1' ORDER BY Name LIMIT 50];
		System.assertEquals('Account 09999', children[0].Parent.Name);
		List<AggregateResult> grouped = [SELECT Phone, COUNT(Id) total FROM Account GROUP BY Phone ORDER BY Phone];
		System.assertEquals(4, grouped.size());
		System.assertEquals(2500, grouped[0].get('total'));
	`)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		machine := vm.New(nil)
		machine.SetOrg(&org)
		if _, err := machine.Execute(program); err != nil {
			b.Fatal(err)
		}
	}
}
