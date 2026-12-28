package vm

import (
	"fmt"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// Exercise anonymous statements as well as the saved Apex probes.
func TestMixedSaveTriggerEditsAndValidation(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%t", bound), func(t *testing.T) {
			t.Cleanup(SetBoundTier(bound))
			for _, tc := range []struct{ name, trigger, source string }{
				{"unique", `for (Account a : Trigger.new) a.Code__c = a.Name;`, `
					Account a = new Account(Name='one', Code__c='A');
					Account b = new Account(Name='two', Code__c='B');
					insert new List<Account>{a,b};
					Contact c = new Contact(LastName='other'); insert c;
					a.Name = 'same'; b.Name = 'same';
					try {
						update new List<SObject>{a,b,c};
						System.assert(false, 'duplicate keys committed');
					} catch (DmlException e) {
						System.assertEquals('DUPLICATE_VALUE', String.valueOf(e.getDmlStatusCode(0)));
					}
					System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Code__c = 'same']);
				`},
				{"validation", `System.debug('before account');`, `
					Contact c = new Contact(LastName='first'); insert c;
					Account a = new Account(Name='before'); insert a;
					c.LastName = 'refuse'; a.Name = 'changed';
					try {
						update new List<SObject>{c,a};
						System.assert(false, 'validation did not fail');
					} catch (DmlException e) {
						System.assertEquals('FIELD_CUSTOM_VALIDATION_EXCEPTION', String.valueOf(e.getDmlStatusCode(0)));
					}
					System.assertEquals('before', [SELECT Name FROM Account WHERE Id = :a.Id].Name);
				`},
			} {
				t.Run(tc.name, func(t *testing.T) {
					org := testDataOrg()
					account := org.Objects["Account"]
					account.Definition.Fields["Code__c"] = storage.Field{APIName: "Code__c", Type: storage.FieldString, Unique: true}
					org.Objects["Account"] = account
					org.Objects["Contact"] = storage.NewObjectState(storage.ObjectDefinition{
						APIName: "Contact", KeyPrefix: "003",
						Fields: map[string]storage.Field{"LastName": {APIName: "LastName", Type: storage.FieldString}},
						ValidationRules: []storage.ValidationRule{{
							Name: "CheckName", Active: true, ErrorConditionFormula: `LastName = "refuse"`, ErrorMessage: "Invalid name",
						}},
					})
					machine := New(nil)
					machine.SetOrg(&org)
					trigger, err := CompileAnonymous(tc.trigger)
					if err != nil {
						t.Fatal(err)
					}
					if err := machine.RegisterTrigger(Trigger{Name: "Edit", Object: "Account", Timing: triggerTimingBefore, Operation: "update", Program: trigger}); err != nil {
						t.Fatal(err)
					}
					program, err := CompileAnonymous(tc.source)
					if err != nil {
						t.Fatal(err)
					}
					result, err := machine.Execute(program)
					if err != nil {
						t.Fatal(err)
					}
					if tc.name == "validation" && !slices.Equal(result.Debug, []string{"before account"}) {
						t.Fatalf("later trigger log = %q, want one before account", result.Debug)
					}
				})
			}
		})
	}
}

// Populating an unrelated lookup should cost one index build, independent
// of the number of trigger batches. Compare the same deletes with empty data.
func TestGenericDeleteRelationshipScans(t *testing.T) {
	child := storage.NewObjectState(storage.ObjectDefinition{
		APIName: "Child__c", KeyPrefix: "a01",
		Fields:    map[string]storage.Field{"Owner__c": {APIName: "Owner__c", Type: storage.FieldReference, ReferenceTo: []string{"Owner__c"}}},
		Relations: []storage.Relationship{{Field: "Owner__c", ParentObjects: []string{"Owner__c"}, RestrictedDelete: true}},
	})
	full := storage.NewObjectState(child.Definition)
	for i := range 4096 {
		id := storage.ID(fmt.Sprintf("a01%012d", i))
		parent := storage.ID(fmt.Sprintf("a02%012d", i))
		full.PutRecord(id, storage.Record{Object: "Child__c", ID: id, Fields: map[string]storage.Value{"Owner__c": storage.IDValue(parent)}})
	}
	measure := func(n int, children storage.ObjectState) float64 {
		return testing.AllocsPerRun(3, func() {
			org := testDataOrg()
			org.Objects["Child__c"] = children
			org.Objects["Owner__c"] = storage.NewObjectState(storage.ObjectDefinition{APIName: "Owner__c", KeyPrefix: "a02"})
			accounts := org.Objects["Account"]
			rows := make([]Value, n)
			for i := range rows {
				id := storage.ID(fmt.Sprintf("001%012d", i+1))
				accounts.PutRecord(id, storage.Record{Object: "Account", ID: id, Fields: map[string]storage.Value{"Name": storage.StringValue("delete")}})
				rows[i] = Object("Account")
				rows[i].Fields["Id"] = String(string(id))
			}
			org.Objects["Account"] = accounts
			machine := New(nil)
			machine.SetOrg(&org)
			input := typedList("List<SObject>")
			input.listOrigin = allocatedSObjectList
			input.SetList(rows)
			saved, err := machine.applyDML("delete", input, true, "", dml.Options{}, &Result{})
			if err != nil || len(saved) != n || hasDMLFailures(saved) {
				t.Fatalf("delete %d: %v, %d results, failed=%t", n, err, len(saved), hasDMLFailures(saved))
			}
		})
	}
	one := measure(200, full) - measure(200, child)
	three := measure(401, full) - measure(401, child)
	t.Logf("unrelated lookup allocations for 200 rows %.0f, 401 rows %.0f", one, three)
	if three > one+1024 {
		t.Errorf("two extra chunks cost %.0f more unrelated allocations", three-one)
	}
}
