package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSavedMessagingEndUserInsertDeniesLowercaseLoadedOptInField(t *testing.T) {
	const api = "67.0"
	const object = "MessagingEndUser"
	org := storage.NewOrgState()
	org.APIVersion = api
	storage.EnsureStandardObject(&org, object)
	state := org.Objects[object]
	state.Definition = state.Definition.Clone()
	field := state.Definition.Fields["IsFullyOptedIn"]
	delete(state.Definition.Fields, "IsFullyOptedIn")
	field.APIName = "isfullyoptedin"
	state.Definition.Fields[field.APIName] = field
	org.Objects[object] = state

	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	program, err := CompileAnonymousWithOptions(`
SObject row = MessagingEndUser.SObjectType.newSObject(null, true);
row.put('Name', 'Synthetic');
row.put('MessageType', 'Text');
row.put('MessagingPlatformKey', 'Synthetic');
List<SObject> rows = new List<SObject>{row};
Boolean caught = false;
try { insert rows; } catch (DmlException ex) {
	caught = true;
	System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY', String.valueOf(ex.getDmlType(0)));
	System.assertEquals('IsFullyOptedIn', String.join(ex.getDmlFieldNames(0), ', '));
}
System.assert(caught, 'insert should fail');
`, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	const class = "MessagingInsertProbe"
	if err := machine.RegisterMethod(Method{ClassName: class, Name: class + ".runProbe", APIVersion: api, IsStatic: true, Access: "public", ReturnType: "void", Program: program}); err != nil {
		t.Fatal(err)
	}
	call, err := CompileAnonymous(class + ".runProbe();")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.ExecuteInClass(call, class); err != nil {
		t.Fatal(err)
	}
}
