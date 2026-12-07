package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestNamedStandardFieldWriteGuardKeepsApexClassAssignment(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "AccountHistory")
	machine := New(nil)
	machine.SetOrg(&org)
	if err := machine.RegisterClass(Class{Name: "AccountHistory", Access: "public", Fields: map[string]Field{
		"Field": {Name: "Field", Type: "String", Access: "public"},
	}}); err != nil {
		t.Fatal(err)
	}
	options := CompileOptions{APIVersion: "67.0"}
	body, err := CompileAnonymousWithOptions(`
AccountHistory own = new AccountHistory();
own.Field = 'owned';
System.assertEquals('owned', own.Field);
SObject record = Schema.getGlobalDescribe().get('AccountHistory').newSObject();
String message;
try { record.Field = 'Name'; }
catch (SObjectException e) { message = e.getMessage(); }
System.assertEquals('Field is not writeable: AccountHistory.Field', message);
`, options)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{Name: "AssignmentProbe", Access: "public", Methods: map[string]Method{
		"run": {Name: "AssignmentProbe.run", ClassName: "AssignmentProbe", SourceContextBound: true,
			APIVersion: options.APIVersion, Access: "public", IsStatic: true, Program: body},
	}}); err != nil {
		t.Fatal(err)
	}
	aliasSObjectPruneExecute(t, machine, "AssignmentProbe.run();")
}
