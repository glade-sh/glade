package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/ir"
)

// Owned native twins in apextest/testdata/conformance/static_factory_receiver.json
// cover source API62/67, named/anonymous, including explicit this-field controls.
func TestStaticFactoryIgnoresPrivateDerivedField(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		for _, childName := range []string{"LexicalFactoryChild", "LexicalFactoryBase.Child"} {
			for _, typeExpr := range []string{"String.class", "List<String>.class", "Map<String,List<Integer>>.class"} {
				t.Run(api+"/"+childName+"/"+typeExpr, func(t *testing.T) {
					machine := New(nil)
					for _, class := range []Class{
						{Name: "TokenFactory"},
						{Name: "LexicalFactoryBase"},
						{Name: childName, SuperClass: "LexicalFactoryBase", Fields: map[string]Field{"tokenFactory": {Name: "tokenFactory", Type: "String", Access: "private", InitialValue: String("child state")}}, FieldOrder: []string{"tokenFactory"}},
					} {
						if err := machine.RegisterClass(class); err != nil {
							t.Fatal(err)
						}
					}
					methods := []struct {
						owner, name, body, returns string
						static                     bool
						params                     []Param
					}{
						{"TokenFactory", "create", "return token.getName();", "String", true, []Param{{Name: "token", Type: "Type"}}},
						{"LexicalFactoryBase", "forward", "return TokenFactory.create(token);", "String", false, []Param{{Name: "token", Type: "Type"}}},
						{childName, "ownField", "return tokenFactory.toUpperCase();", "String", false, nil},
						{childName, "explicitField", "return this.tokenFactory.toUpperCase();", "String", false, nil},
					}
					for _, method := range methods {
						program, err := CompileAnonymousWithOptions(method.body, CompileOptions{APIVersion: api})
						if err != nil {
							t.Fatal(err)
						}
						if err := machine.RegisterMethod(Method{Name: method.owner + "." + method.name, ClassName: method.owner, APIVersion: api, Access: "public", IsStatic: method.static, ReturnType: method.returns, Params: method.params, Program: program}); err != nil {
							t.Fatal(err)
						}
					}
					program, err := CompileAnonymousWithOptions(`Type token = `+typeExpr+`; String expected = TokenFactory.create(token); System.assertEquals('CHILD STATE',new `+childName+`().ownField()); System.assertEquals('CHILD STATE',new `+childName+`().explicitField()); System.assertEquals(expected,new LexicalFactoryBase().forward(token)); System.assertEquals(expected,new `+childName+`().forward(token));`, CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					if _, err := machine.Execute(program); err != nil {
						t.Fatal(err)
					}
				})
			}
		}
	}
}

// A method binds class names at its declaration, across class versions.
func TestInheritedStaticReferencesAcrossVersions(t *testing.T) {
	for _, api := range []string{"51.0", "62.0", "66.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			m := New(nil)
			for _, class := range []Class{
				{Name: "Scale", APIVersion: "58.0", StaticFields: map[string]Field{
					"step": {Name: "step", Type: "Integer", Access: "public", Value: Int(3), InitialValue: Int(3)},
				}},
				{Name: "Drawing", APIVersion: api},
				{Name: "Sketch", APIVersion: "64.0", SuperClass: "Drawing", Fields: map[string]Field{
					"scale": {Name: "scale", Type: "Integer", Access: "public", InitialValue: Int(5)},
				}, FieldOrder: []string{"scale"}},
			} {
				if err := m.RegisterClass(class); err != nil {
					t.Fatal(err)
				}
			}
			compile := func(source, version string) ir.Program {
				program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: version})
				if err != nil {
					t.Fatal(err)
				}
				return program
			}
			for _, method := range []Method{
				{Name: "Scale.factor", ClassName: "Scale", APIVersion: "58.0", IsStatic: true, Program: compile("return 2;", "58.0")},
				{Name: "Drawing.size", ClassName: "Drawing", APIVersion: api, Program: compile("return Scale.factor() * Scale.step;", api)},
				{Name: "Sketch.local", ClassName: "Sketch", APIVersion: "64.0", Program: compile("return this.scale;", "64.0")},
			} {
				method.Access, method.ReturnType = "public", "Integer"
				if err := m.RegisterMethod(method); err != nil {
					t.Fatal(err)
				}
			}
			_, err := m.Execute(compile("Sketch s = new Sketch(); System.assertEquals(5, s.local()); System.assertEquals(6, s.size());", "68.0"))
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
