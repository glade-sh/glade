package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Check the actual Ids behind the capture's placeholders and row alignment
// when a failed reference sits between successful saves.
func TestPartialSaveWithAmbiguousParent(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%v", bound), func(t *testing.T) {
			defer SetBoundTier(bound)()
			org := testDataOrg()
			org.Objects["Account"].Definition.Fields["Route__c"] = storage.Field{APIName: "Route__c", Label: "Route", Type: storage.FieldString, ExternalID: true}
			machine := New(nil)
			machine.SetOrg(&org)
			program, err := CompileAnonymousWithOptions(`
 Account a=new Account(Name='A', Route__c='shared');
 Account b=new Account(Name='B', Route__c='shared');
 Account c=new Account(Name='C', Route__c='only');
 insert new List<Account>{a,b,c};
 Account leftRow=new Account(Name='Left', Parent=new Account(Route__c='only'));
 Account middleRow=new Account(Name='Middle');
 middleRow.putSObject('Parent',new Account(Route__c='shared'));
 Account rightRow=new Account(Name='Right');
 Database.SaveResult[] rows=Database.insert(new List<Account>{leftRow,middleRow,rightRow},false);
 System.assertEquals(3,rows.size());
 System.assert(rows[0].isSuccess());
 System.assertEquals(c.Id,[SELECT ParentId FROM Account WHERE Id=:leftRow.Id].ParentId);
 System.assertEquals(false,rows[1].isSuccess());
 System.assertEquals(null,rows[1].getId());
 System.assertEquals(null,middleRow.Id);
 Database.Error problem=rows[1].getErrors()[0];
 System.assertEquals('DUPLICATE_EXTERNAL_ID',String.valueOf(problem.getStatusCode()));
 System.assertEquals('Route__c',problem.getFields()[0]);
 System.assertEquals('Route: more than one record found for external id field: ['+a.Id+', '+b.Id+']',problem.getMessage());
 System.assert(rows[2].isSuccess());
 System.assertEquals(rightRow.Id,rows[2].getId());
 System.assertEquals(0,[SELECT count() FROM Account WHERE Name='Middle']);
 `, CompileOptions{APIVersion: "62.0"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestParentKeyTableScans(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%v", bound), func(t *testing.T) {
			defer SetBoundTier(bound)()
			org := testDataOrg()
			storage.EnsureStandardObject(&org, "Contact")
			accounts := org.Objects["Account"]
			accounts.Definition.Fields["Route__c"] = storage.Field{APIName: "Route__c", Type: storage.FieldString, ExternalID: true}
			for i := range 10000 {
				id := storage.ID(fmt.Sprintf("001%012d", i+1))
				key := fmt.Sprintf("parent%d", i)
				if i == 9999 {
					key = "parent0"
				}
				accounts.Records[id] = storage.Record{Object: "Account", ID: id, Fields: map[string]storage.Value{"Name": storage.StringValue(key), "Route__c": storage.StringValue(key)}}
			}
			machine := New(nil)
			machine.SetOrg(&org)
			recorder := NewPerfRecorder()
			machine.SetPerfRecorder(recorder)
			program, err := CompileAnonymousWithOptions(`
List<Contact> children=new List<Contact>();
for(Integer i=0; i<200; i++) {
    children.add(new Contact(LastName='child'+i,Account=new Account(Route__c='PARENT'+i)));
}
Database.SaveResult[] results=Database.insert(children,false);
System.assertEquals(200,results.size());
System.assertEquals('DUPLICATE_EXTERNAL_ID',String.valueOf(results[0].getErrors()[0].getStatusCode()));
System.assertEquals(199,[SELECT count() FROM Contact WHERE AccountId!=null]);
`, CompileOptions{APIVersion: "62.0"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
			if got := recorder.dml.parentTableScans.Load(); got != 1 {
				t.Errorf("200 children of 10000 parents: %d scans, want 1", got)
			}
		})
	}
}

func TestUserModeParentKeyVisits(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%v", bound), func(t *testing.T) {
			defer SetBoundTier(bound)()
			org := testDataOrg()
			storage.EnsureStandardObject(&org, "Contact")
			contacts := org.Objects["Contact"]
			for i := range 10000 {
				id := storage.ID(fmt.Sprintf("003%012d", i+1))
				contacts.Records[id] = storage.Record{ID: id, Object: "Contact", Fields: map[string]storage.Value{
					"LastName": storage.StringValue("Parent"),
					"Email":    storage.StringValue(fmt.Sprintf("parent%d@example.invalid", i)),
				}}
			}
			machine := New(nil)
			machine.SetOrg(&org)
			recorder := NewPerfRecorder()
			machine.SetPerfRecorder(recorder)
			program, err := CompileAnonymousWithOptions(`
List<Contact> children = new List<Contact>();
for (Integer i=0; i<200; i++) children.add(new Contact(LastName='Child'));
insert children;
for (Integer i=0; i<200; i++) {
    children[i].ReportsTo = new Contact(Email='parent'+i+'@example.invalid');
}
update as user children;
System.assertEquals(200,[SELECT count() FROM Contact WHERE ReportsToId!=null]);
`, CompileOptions{APIVersion: "62.0"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
			if scans, visits := recorder.dml.parentTableScans.Load(), recorder.dml.parentRecordVisits.Load(); scans != 1 || visits != 10200 {
				t.Errorf("200 children and 10000 parents: %d scans and %d record visits, want 1 and 10200", scans, visits)
			}
		})
	}
}

func TestParentKeyIndexTracksStoredRows(t *testing.T) {
	field := storage.Field{APIName: "Route__c", Type: storage.FieldString, ExternalID: true}
	state := storage.NewObjectState(storage.ObjectDefinition{APIName: "Account", Fields: map[string]storage.Field{field.APIName: field}})
	lookup := parentLookup{VM: New(nil)}
	const id storage.ID = "001000000000001"
	put := func(key string, deleted bool) {
		row := storage.Record{Object: "Account", ID: id, Fields: map[string]storage.Value{field.APIName: storage.StringValue(key)}}
		row.System.IsDeleted = deleted
		state.PutRecord(id, row)
	}
	check := func(key string, want int) {
		t.Helper()
		ids := lookup.storedMatches(state, field.APIName, field, storage.StringValue(key))
		if len(ids) != want || want == 1 && ids[0] != id {
			t.Errorf("key %q: got %d matches, want %d", key, len(ids), want)
		}
	}
	check("start", 0)
	put("start", false)
	check("start", 1)
	put("next", false)
	check("start", 0)
	check("next", 1)
	put("next", true)
	check("next", 0)
	state.SetRecords(map[storage.ID]storage.Record{})
	put("start", false)
	check("start", 1)
	check("next", 0)
}
