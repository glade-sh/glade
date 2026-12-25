package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A call site keeps the method that its arguments' declared types choose. The
// type of a record's field comes from the schema, so a changed schema asks anew.
func TestCallSiteChoosesAgainForAChangedSchema(t *testing.T) {
	thing := func(code storage.FieldType) storage.ObjectState {
		return storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Thing__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
			"Id":      {APIName: "Id", Type: storage.FieldID},
			"Code__c": {APIName: "Code__c", Type: code},
		}}, Records: map[storage.ID]storage.Record{}}
	}
	machine := New(nil)
	org := storage.NewOrgState()
	org.Objects["Thing__c"] = thing(storage.FieldString)
	machine.SetOrg(&org)
	for _, class := range []Class{{Name: "Kinds"}, {Name: "Asker"}} {
		if err := machine.RegisterClass(class); err != nil {
			t.Fatal(err)
		}
	}
	add := func(name, class, param, body string) {
		method := Method{Name: name, ClassName: class, IsStatic: true, ReturnType: "String", APIVersion: "67.0", Program: collisionProgram(t, body)}
		if param != "" {
			method.Params = []Param{{Name: "value", Type: param}}
		}
		if err := machine.RegisterMethod(method); err != nil {
			t.Fatal(err)
		}
	}
	add("Kinds.of", "Kinds", "String", "return 'text';")
	add("Kinds.of", "Kinds", "Decimal", "return 'number';")
	add("Asker.ask", "Asker", "", "Thing__c row = new Thing__c(); return Kinds.of(row.Code__c);")
	ask := collisionProgram(t, "System.debug(Asker.ask());")
	for i, step := range []struct {
		code storage.FieldType
		want string
	}{{storage.FieldString, "text"}, {storage.FieldDecimal, "number"}, {storage.FieldString, "text"}} {
		if i > 0 {
			machine.Org.Objects["Thing__c"] = thing(step.code)
			machine.Org.InvalidateRuntimeGeneration()
		}
		result, err := machine.Execute(ask)
		if err != nil {
			t.Fatal(err)
		}
		if n := len(result.Debug); n == 0 || result.Debug[n-1] != step.want {
			t.Errorf("schema %d with a %s: %q, want %q", i, step.code, result.Debug, step.want)
		}
	}
}
