package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestStandardSetRecordCopiesPreserveReadOnlySource(t *testing.T) {
	// Native list/locator clone-clear controls permit copy mutation while
	// retaining the original records. The original mutation row is read-only.
	for _, method := range []string{"clone", "deepClone"} {
		t.Run(method, func(t *testing.T) {
			machine := New(nil)
			source := List(Object("Account"), Object("Account"))
			source.Type = "List<Account>"
			source.Fields = map[string]Value{"__collection_readonly": Bool(true), "metadata": String("retained")}
			machine.Globals["source"] = source
			copied, handled, err := machine.callListValueMember("source", source, method, nil, &Result{})
			if err != nil || !handled {
				t.Fatalf("%s: handled=%v error=%v", method, handled, err)
			}
			if copied.Fields["metadata"].Text != "retained" {
				t.Fatal("copy discarded unrelated collection metadata")
			}
			machine.Globals["copied"] = copied
			if _, handled, err := machine.callListValueMember("copied", copied, "clear", nil, &Result{}); err != nil || !handled {
				t.Fatalf("clear copy: handled=%v error=%v", handled, err)
			}
			if got := len(machine.Globals["copied"].Coll.GetList()); got != 0 {
				t.Fatalf("copy size=%d, want 0", got)
			}
			original := machine.Globals["source"]
			if got := len(original.Coll.GetList()); got != 2 {
				t.Fatalf("source size=%d, want 2", got)
			}
			// NATIVE internal/apextest/testdata/conformance/platform_collection_getters/org.tsv PlfSetControllerClearT.run istest 50.0, 62.0, 67.0, 68.0
			if _, handled, err := machine.callListValueMember("source", original, "clear", nil, &Result{}); !handled || err == nil || err.Error() != "System.FinalException: Collection is read-only" {
				t.Fatalf("clear source: handled=%v error=%v", handled, err)
			}
		})
	}
}

func TestExecStandardSetFilterResolvesLegacyListViewKey(t *testing.T) {
	const legacyID storage.ID = "00B000000000001"
	org := testDataOrg()
	storage.EnsureStandardObject(&org, "ListView")
	storage.EnsureStandardObject(&org, "Contact")
	views := org.Objects["ListView"]
	views.PutRecord(legacyID, storage.Record{ID: legacyID, Object: "ListView", Fields: map[string]storage.Value{
		"DeveloperName": storage.StringValue("LegacyView"),
		"SobjectType":   storage.StringValue("Account"),
	}})
	org.Objects["ListView"] = views
	err := LoadListViewMetadata(&org, []string{"objects/Account/listViews/LegacyView.listView-meta.xml"}, func(string) ([]byte, error) {
		return []byte(`<ListView>
<fullName>LegacyView</fullName>
<label>Legacy View</label>
<filterScope>Everything</filterScope>
<filters><field>ACCOUNT.NAME</field><operation>startsWith</operation><value>Legacy Match</value></filters>
</ListView>`), nil
	})
	if err != nil {
		t.Fatal(err)
	}

	program, err := CompileAnonymous(`
insert new List<Account>{new Account(Name='Legacy Match'), new Account(Name='Legacy Excluded')};
ApexPages.StandardSetController sc = new ApexPages.StandardSetController(Database.getQueryLocator([SELECT Id, Name FROM Account WHERE Name LIKE 'Legacy%']));
System.assertEquals(2, sc.getResultSize());
String filter = '00B000000000001EAA';
sc.setFilterId(filter);
System.assertEquals(1, sc.getResultSize());
System.assertEquals('Legacy Match', sc.getRecords()[0].get('Name'));
String selectedFilter = sc.getFilterId();
String optionValue = sc.getListViewOptions()[0].getValue();
((Account) sc.getRecords()[0]).Name = 'Changed';
sc.setFilterId(Id.valueOf('00B000000000001'));
String reappliedFilter = sc.getFilterId();
ApexPages.StandardSetController active = new ApexPages.StandardSetController(Database.getQueryLocator([SELECT Id, Name FROM Account WHERE Name LIKE 'Legacy%']));
active.setFilterId('00B000000000001');
((Account) active.getRecords()[0]).Name = 'Changed';
active.setFilterId(Id.valueOf('00B000000000001'));
String activeFilter = active.getFilterId();
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	if got := machine.Globals["selectedFilter"]; got.Kind != ValueString || got.Text != string(legacyID) {
		t.Errorf("selected filter = %v, want stored ListView key", got)
	}
	if got := machine.Globals["optionValue"]; got.Text != string(legacyID) {
		t.Errorf("option value = %v, want selected filter", got)
	}
	for _, name := range []string{"reappliedFilter", "activeFilter"} {
		if got := machine.Globals[name]; got.Text != string(legacyID) {
			t.Errorf("%s = %v, want stored ListView key", name, got)
		}
	}
	if records := org.Objects["ListView"].Records; len(records) != 1 || records[legacyID].ID != legacyID {
		t.Fatal("legacy ListView key was replaced")
	}

	for name, source := range map[string]string{
		"malformed String": `
ApexPages.StandardSetController sc = new ApexPages.StandardSetController(Database.getQueryLocator([SELECT Id FROM Account]));
sc.setFilterId('00B000000000001XYZ');
`,
		"other object view": `
insert new Contact(LastName='Legacy Contact');
ApexPages.StandardSetController sc = new ApexPages.StandardSetController(Database.getQueryLocator([SELECT Id, LastName FROM Contact]));
sc.setFilterId('00B000000000001EAA');
`,
	} {
		invalid, err := CompileAnonymous(source)
		if err != nil {
			t.Fatal(err)
		}
		_, err = machine.Execute(invalid)
		if err == nil || err.Error() != "StandardSetController list-view metadata unavailable" {
			t.Fatalf("%s filter should fail metadata lookup, got %v", name, err)
		}
	}
}
