package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/ir"
)

// Code that reads the fields of an object by name gets the own field named
// message of an exception class, not the text that setMessage stores.
func TestExceptionOwnMessageFieldReaders(t *testing.T) {
	compile := func(source string) ir.Program {
		t.Helper()
		program, err := CompileAnonymous(source)
		if err != nil {
			t.Fatal(err)
		}
		return program
	}
	for _, text := range []string{"e.setMessage('text');", ""} {
		machine := New(nil)
		if err := machine.RegisterClass(Class{
			Name:       "AppException",
			SuperClass: "Exception",
			Fields: map[string]Field{
				"message": {Name: "message", Type: "String", Modifiers: []string{"public", "AuraEnabled"}},
			},
		}); err != nil {
			t.Fatal(err)
		}
		if err := machine.RegisterMethod(Method{
			Name: "AppException.upper", ClassName: "AppException", ReturnType: "String",
			Program: compile("return message.toUpperCase();"),
		}); err != nil {
			t.Fatal(err)
		}
		create := "AppException e = new AppException(); " + text + " e.message = 'own'; "
		for name, body := range map[string]string{"get": "return e;", "upper": "return e.upper();"} {
			returns := "AppException"
			if name == "upper" {
				returns = "String"
			}
			if err := machine.RegisterMethod(Method{
				Name: "AppController." + name, ClassName: "AppController", ReturnType: returns, IsStatic: true,
				Modifiers: []string{"AuraEnabled"}, Program: compile(create + body),
			}); err != nil {
				t.Fatal(err)
			}
		}
		result, err := machine.InvokeLWCMethod("AppController", "get", nil)
		if err != nil || !result.Success {
			t.Fatalf("get: %v %#v", err, result.Error)
		}
		if fields, _ := result.ReturnValue.(map[string]any); fields["message"] != "own" {
			t.Errorf("%q: Aura value = %#v", text, result.ReturnValue)
		}
		result, err = machine.InvokeLWCMethod("AppController", "upper", nil)
		if err != nil || !result.Success || result.ReturnValue != "OWN" {
			t.Errorf("%q: message.toUpperCase() = %#v %v %#v", text, result.ReturnValue, err, result.Error)
		}
		object, err := machine.ConstructController("AppException")
		if err != nil {
			t.Fatal(err)
		}
		object.Fields["message"] = String("text")
		object.Fields[ownFieldSlot("AppException", "message")] = String("own")
		if value, found, err := machine.ReadInstanceProperty(object, "message"); err != nil || !found || value.Text != "own" {
			t.Errorf("Visualforce value = %#v %v %v", value, found, err)
		}
	}
}
