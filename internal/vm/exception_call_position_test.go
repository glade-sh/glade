package vm

import (
	"errors"
	"strings"
	"testing"
)

// NATIVE ../apextest/testdata/exception_implicit_call_frames/org.tsv:2-3.
// The direct VM route also retains the call-token line in RuntimeError.Stack.
func TestExceptionCallPositionAfterImplicitGetter(t *testing.T) {
	for _, route := range []string{"anonymous", "lwc", "visualforce"} {
		for _, argument := range []string{"1", "arg.Value"} {
			t.Run(route+"/"+argument, func(t *testing.T) {
				machine := New(nil)
				getter, err := CompileAnonymous("return 1;")
				if err != nil {
					t.Fatal(err)
				}
				fail, err := CompileAnonymous("throw new IllegalArgumentException('target');")
				if err != nil {
					t.Fatal(err)
				}
				caller, err := CompileAnonymous("Arg arg = new Arg();\nTarget target = new Target();\ntarget\n.fail(" + argument + ");")
				if err != nil {
					t.Fatal(err)
				}
				for _, class := range []Class{
					{Name: "Arg", Fields: map[string]Field{"Value": {Name: "Value", Type: "Integer", Property: true, Getter: &Method{Name: "Arg.Value.get", ClassName: "Arg", ReturnType: "Integer", Program: getter}}}},
					{Name: "Target", Methods: map[string]Method{"fail": {Name: "Target.fail", ClassName: "Target", Params: []Param{{Name: "value", Type: "Integer"}}, Program: fail}}},
					{Name: "Caller", Methods: map[string]Method{"run": {Name: "Caller.run", ClassName: "Caller", IsStatic: route != "visualforce", Access: "public", Modifiers: []string{"AuraEnabled"}, Program: caller}}},
				} {
					if err := machine.RegisterClass(class); err != nil {
						t.Fatal(err)
					}
				}
				switch route {
				case "anonymous":
					program, compileErr := CompileAnonymous("Caller.run();")
					if compileErr != nil {
						t.Fatal(compileErr)
					}
					_, err = machine.Execute(program)
				case "lwc", "visualforce":
					var out UIInvocationResult
					if route == "lwc" {
						out, err = machine.InvokeLWCMethod("Caller", "run", nil)
					} else {
						out, err = machine.InvokeVisualforceAction("Caller", "run", "/apex/CallPosition", nil)
					}
					if err != nil || out.Success || out.Error == nil {
						t.Fatalf("UI result: %#v, error: %v", out, err)
					}
					err = out.Error.cause
				}
				var fault *RuntimeError
				if !errors.As(err, &fault) {
					t.Fatalf("expected runtime exception: %v", err)
				}
				if len(fault.Stack) < 2 || fault.Stack[1].Symbol != "Caller.run" || fault.Stack[1].Line != 4 {
					t.Fatalf("caller must retain call-token line 4: %#v", fault.Stack)
				}
			})
		}
	}
}

func TestFieldGetterPreservesCallerStatementLine(t *testing.T) {
	for _, receiver := range []string{"(holder).", "holder?."} {
		t.Run(receiver, func(t *testing.T) {
			machine := New(nil)
			getter := getterHelperProgram(t, "throw new IllegalArgumentException('getter');")
			caller := getterHelperProgram(t, "Holder holder = new Holder();\nInteger v = "+receiver+"\nvalue;")
			if got, want := caller.Instructions[1].Expr.Pos, strings.Index(caller.Source, "value;"); got != want {
				t.Errorf("compiled field position = %d, want %d", got, want)
			}
			if err := machine.RegisterClass(Class{
				Name: "Holder",
				Fields: map[string]Field{"value": {
					Name: "value", Type: "Integer", Property: true,
					Getter: &Method{Name: "Holder.value.get", ClassName: "Holder", ReturnType: "Integer", Program: getter},
				}},
				Methods: map[string]Method{"run": {Name: "Holder.run", ClassName: "Holder", IsStatic: true, Program: caller}},
			}); err != nil {
				t.Fatal(err)
			}
			_, err := machine.Execute(getterHelperProgram(t, "Holder.run();"))
			var fault *RuntimeError
			if !errors.As(err, &fault) || len(fault.Stack) < 2 || fault.Stack[1].Symbol != "Holder.run" || fault.Stack[1].Line != 2 {
				t.Fatalf("expected getter exception with caller at line 2, got %#v", fault)
			}
		})
	}
}

// A trigger entered from either DML form reports its own getter call site.
func TestTriggerExceptionCallPositionAfterImplicitGetter(t *testing.T) {
	for _, entry := range []string{"insert new Account(Name='a');", "Database.insert(new Account(Name='a'));"} {
		t.Run(entry, func(t *testing.T) {
			machine := New(nil)
			org := testDataOrg()
			machine.SetOrg(&org)
			getter, err := CompileAnonymous("Thrower.fail(); return 1;")
			if err != nil {
				t.Fatal(err)
			}
			fail, err := CompileAnonymous("throw new IllegalArgumentException('failure');")
			if err != nil {
				t.Fatal(err)
			}
			for _, class := range []Class{
				{Name: "Holder", Fields: map[string]Field{"Inst": {Name: "Inst", Type: "Integer", Property: true, Getter: &Method{Name: "Holder.Inst.get", ClassName: "Holder", ReturnType: "Integer", Program: getter}}}},
				{Name: "Thrower", Methods: map[string]Method{"fail": {Name: "Thrower.fail", ClassName: "Thrower", IsStatic: true, Program: fail}}},
			} {
				if err := machine.RegisterClass(class); err != nil {
					t.Fatal(err)
				}
			}
			trigger, err := CompileAnonymous("Holder h = new Holder();\ntry {\n\nInteger v = h.Inst;\n} catch (Exception e) {\nString stack = e.getStackTraceString();\nSystem.assert(stack.contains('AccountTrigger: line 4, column 1'), stack);\n}\n\n\n")
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.RegisterTrigger(Trigger{Name: "AccountTrigger", Object: "Account", Timing: "before", Operation: "insert", APIVersion: "67.0", Program: trigger}); err != nil {
				t.Fatal(err)
			}
			program, err := CompileAnonymous("// padding padding padding padding padding padding padding padding padding padding padding padding\n" + entry)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
