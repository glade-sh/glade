package vm

import (
	"errors"
	"fmt"
	"testing"
)

// Register the field directly. The source checker reserves the name System.
func TestSystemAssertionsWithInstanceField(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%v", bound), func(t *testing.T) {
			defer SetBoundTier(bound)()
			for _, assertion := range []string{"System.assert(false);", "system.assertEquals(1, 2);", "System.assertNotEquals(1, 1);"} {
				machine := New(nil)
				body, err := CompileAnonymous("this.System = this; " + assertion)
				if err != nil {
					t.Fatal(err)
				}
				pair := []Param{{Name: "a", Type: "Integer"}, {Name: "b", Type: "Integer"}}
				err = machine.RegisterClass(Class{Name: "Checker", Fields: map[string]Field{"System": {Name: "System", Type: "Checker"}}, Methods: map[string]Method{
					"assert":          {Name: "Checker.assert", ClassName: "Checker", ReturnType: "void", Params: []Param{{Name: "b", Type: "Boolean"}}},
					"assertEquals":    {Name: "Checker.assertEquals", ClassName: "Checker", ReturnType: "void", Params: pair},
					"assertNotEquals": {Name: "Checker.assertNotEquals", ClassName: "Checker", ReturnType: "void", Params: pair},
					"run":             {Name: "Checker.run", ClassName: "Checker", ReturnType: "void", Program: body, Access: "public"},
				}})
				if err != nil {
					t.Fatal(err)
				}
				call, err := CompileAnonymous("new Checker().run();")
				if err != nil {
					t.Fatal(err)
				}
				_, err = machine.Execute(call)
				var fault *RuntimeError
				if !errors.As(err, &fault) || fault.Type != "System.AssertException" {
					t.Errorf("%s got %v, want System.AssertException", assertion, err)
				}
			}
		})
	}
}
