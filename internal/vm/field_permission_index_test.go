package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Every package test that reads a field permission also checks that the index
// answers like a scan of all rows.
func init() { verifyFieldPermissionIndex = true }

func fieldPermissionOrg(t testing.TB, namespace string) storage.OrgState {
	t.Helper()
	org := storage.NewOrgState()
	org.Namespace = namespace
	for _, name := range []string{"Account", "Contact", "FieldPermissions"} {
		storage.EnsureStandardObject(&org, name)
	}
	org.Objects["Thing__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Thing__c", Fields: map[string]storage.Field{
		"Size__c":              {APIName: "Size__c", Type: storage.FieldDecimal},
		"Place__c":             {APIName: "Place__c", Type: storage.FieldLocation},
		"Place__Latitude__s":   {APIName: "Place__Latitude__s", Type: storage.FieldDecimal, CompoundFieldName: "Place__c"},
		"pkg__Weight__c":       {APIName: "pkg__Weight__c", Type: storage.FieldDecimal},
		"Weight__c":            {APIName: "Weight__c", Type: storage.FieldDecimal},
		"Untouched__c":         {APIName: "Untouched__c", Type: storage.FieldString},
		"pkg__OnlyPackaged__c": {APIName: "pkg__OnlyPackaged__c", Type: storage.FieldString},
	}}}
	return org
}

func putFieldPermission(org *storage.OrgState, id, parent, object, field string, read, edit storage.Value) {
	storage.EnsureMutableObjectRecords(org, "FieldPermissions")
	state := org.Objects["FieldPermissions"]
	state.PutRecord(storage.ID(id), storage.Record{ID: storage.ID(id), Object: "FieldPermissions", Fields: map[string]storage.Value{
		"ParentId": storage.IDValue(storage.ID(parent)), "SObjectType": storage.StringValue(object), "Field": storage.StringValue(field),
		"PermissionsRead": read, "PermissionsEdit": edit,
	}})
	org.Objects["FieldPermissions"] = state
}

func TestFieldPermissionIndexAnswersLikeTheRows(t *testing.T) {
	yes, no := storage.BooleanValue(true), storage.BooleanValue(false)
	for _, namespace := range []string{"", "pkg"} {
		t.Run("namespace "+namespace, func(t *testing.T) {
			org := fieldPermissionOrg(t, namespace)
			for i, row := range []struct {
				parent, object, field string
				read, edit            storage.Value
			}{
				{"0PS1", "Account", "Account.Phone", yes, no},
				{"0PS1", "account", "ACCOUNT.Fax", yes, yes},
				{"0PS1", "Contact", "Contact.MailingAddress", yes, no},
				{"0PS1", "Thing__c", "Thing__c.Size__c", yes, no},
				{"0PS1", "Thing__c", "Thing__c.Place__c", yes, yes},
				{"0PS1", "pkg__Thing__c", "pkg__Thing__c.pkg__Weight__c", yes, no},
				{"0PS1", "Thing__c", "pkg__OnlyPackaged__c", yes, yes},
				{"0PS2", "Account", "Account.Phone", no, no},
				{"0PS2", "Account", "Account.Website", storage.StringValue("true"), yes},
				{"0PS2", "Thing__c", "Contact.Size__c", yes, yes},
			} {
				putFieldPermission(&org, fmt.Sprintf("01k%012d", i), row.parent, row.object, row.field, row.read, row.edit)
			}
			machine := New(nil)
			machine.SetOrg(&org)
			listed := 0
			for _, parent := range []string{"0PS1", "0PS2", "0PS3", ""} {
				for _, object := range []string{"Account", "ACCOUNT", "Contact", "Thing__c", "pkg__Thing__c", "other__Thing__c", "Missing__c"} {
					for _, field := range []string{"Phone", "phone", "Fax", "Website", "MailingStreet", "MailingAddress", "MailingCity", "LastName",
						"Size__c", "SIZE__C", "Place__c", "Place__Latitude__s", "Weight__c", "pkg__Weight__c", "pkg__Size__c", "OnlyPackaged__c", "Untouched__c"} {
						for _, method := range []string{"isAccessible", "isCreateable", "isUpdateable"} {
							if _, ok := machine.explicitFieldPermission(parent, object, field, method); ok {
								listed++
							}
						}
					}
				}
			}
			if listed < 40 {
				t.Errorf("only %d questions found a row", listed)
			}
			if machine.fieldPermissions == nil {
				t.Fatal("the rows were not indexed")
			}
			if !machine.parentHasFieldPermissionsForObject("0PS1", "contact") || machine.parentHasFieldPermissionsForObject("0PS2", "Contact") {
				t.Error("parentHasFieldPermissionsForObject differs from the rows")
			}
		})
	}
}

func TestFieldPermissionIndexFollowsWrites(t *testing.T) {
	yes, no := storage.BooleanValue(true), storage.BooleanValue(false)
	org := fieldPermissionOrg(t, "")
	putFieldPermission(&org, "01k000000000001", "0PS1", "Account", "Account.Phone", yes, no)
	org.RuntimeSchemaStamp = "field-permission-index"
	base := New(nil)
	base.PrimeMetadataSchema(&org)
	clone := func() *VM {
		machine, own := base.CloneRuntime(nil), org.CloneRuntimeForApexTest()
		machine.SetRuntimeTemplateOrg(&own)
		return machine
	}
	ask := func(machine *VM, field string) string {
		allowed, listed := machine.explicitFieldPermission("0PS1", "Account", field, "isUpdateable")
		return fmt.Sprint(allowed, listed)
	}
	first, second := clone(), clone()
	if got := ask(first, "Phone") + " " + ask(second, "Phone"); got != "false true false true" {
		t.Fatalf("before the write: %s", got)
	}
	if first.fieldPermissions != second.fieldPermissions {
		t.Error("two clones without a write built an index each")
	}
	putFieldPermission(first.Org, "01k000000000001", "0PS1", "Account", "Account.Phone", yes, yes)
	putFieldPermission(first.Org, "01k000000000002", "0PS1", "Account", "Account.Fax", yes, yes)
	if got := ask(first, "Phone") + " " + ask(first, "Fax"); got != "true true true true" {
		t.Errorf("after the write: %s", got)
	}
	state := first.Org.Objects["FieldPermissions"]
	state.DeleteRecord("01k000000000002")
	first.Org.Objects["FieldPermissions"] = state
	if got := ask(first, "Fax"); got != "false false" {
		t.Errorf("after the delete: %s", got)
	}
	if got := ask(second, "Phone") + " " + ask(second, "Fax"); got != "false true false false" {
		t.Errorf("the other clone: %s", got)
	}
	if third := clone(); ask(third, "Phone") != "false true" || third.fieldPermissions != second.fieldPermissions {
		t.Error("a later clone does not use the shared index")
	}
}

func BenchmarkFieldPermissionDescribe(b *testing.B) {
	verifyFieldPermissionIndex = false
	defer func() { verifyFieldPermissionIndex = true }()
	org := fieldPermissionOrg(b, "")
	for i := range 5000 {
		putFieldPermission(&org, fmt.Sprintf("01k%012d", i), fmt.Sprintf("0PS%d", i%10), "Account", fmt.Sprintf("Account.Field%d__c", i), storage.BooleanValue(true), storage.BooleanValue(false))
	}
	machine := New(nil)
	machine.SetOrg(&org)
	for b.Loop() {
		machine.explicitFieldPermission("0PS1", "Account", "Field4001__c", "isAccessible")
	}
}

// The grant of a person account field names its Contact field. That rule comes
// after the search of the rows, so the index has to leave the question open.
func TestFieldPermissionIndexLeavesPersonFieldsToContact(t *testing.T) {
	yes, no := storage.BooleanValue(true), storage.BooleanValue(false)
	org := fieldPermissionOrg(t, "")
	putFieldPermission(&org, "01k000000000001", "0PS1", "Contact", "Contact.Note__c", yes, no)
	putFieldPermission(&org, "01k000000000002", "0PS1", "Contact", "Contact.Own__c", yes, yes)
	putFieldPermission(&org, "01k000000000003", "0PS1", "Account", "Account.Own__pc", no, no)
	machine := New(nil)
	machine.SetOrg(&org)
	for _, c := range []struct {
		field, method   string
		allowed, listed bool
	}{
		{"Note__pc", "isAccessible", true, true},
		{"Note__pc", "isUpdateable", false, true},
		{"Own__pc", "isAccessible", false, true}, // Its own row comes first.
		{"Other__pc", "isAccessible", false, false},
	} {
		if allowed, listed := machine.explicitFieldPermission("0PS1", "Account", c.field, c.method); allowed != c.allowed || listed != c.listed {
			t.Errorf("%s %s = %v, %v, want %v, %v", c.field, c.method, allowed, listed, c.allowed, c.listed)
		}
	}
	if machine.fieldPermissions == nil {
		t.Error("the rows were not indexed")
	}
}
