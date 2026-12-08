package vm

import "testing"

func TestCallMethodStackUsesCallerCallSite(t *testing.T) {
	calleeProgram, err := CompileAnonymous(`
DmlException failure = new DmlException('failed');
throw failure;
`)
	if err != nil {
		t.Fatal(err)
	}
	callerProgram, err := CompileAnonymous(`
try {
  Callee.fail();
} catch (DmlException failure) {
  System.assert(String.valueOf(failure.getStackTraceString()).contains('Class.Caller.run: line 3'), failure.getStackTraceString());
}
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterClass(Class{Name: "Caller"}); err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{Name: "Callee"}); err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterMethod(Method{
		Name:      "Callee.fail",
		ClassName: "Callee",
		IsStatic:  true,
		Program:   calleeProgram,
	}); err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterMethod(Method{
		Name:      "Caller.run",
		ClassName: "Caller",
		IsStatic:  true,
		Program:   callerProgram,
	}); err != nil {
		t.Fatal(err)
	}
	entry, err := CompileAnonymous("Caller.run();")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(entry); err != nil {
		t.Fatal(err)
	}
}

func TestInstanceofOperandPreservesGetterCallerLine(t *testing.T) {
	getter, err := CompileAnonymous("throw new DmlException('failed');")
	if err != nil {
		t.Fatal(err)
	}
	caller, err := CompileAnonymous(`try {
  Boolean matches =
    Caller.value instanceof String;
  System.assert(false, 'getter should throw');
} catch (DmlException failure) {
  String trace = failure.getStackTraceString();
  System.assert(trace.contains('Class.Caller.run: line 2'), trace);
}
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterClass(Class{
		Name: "Caller",
		StaticFields: map[string]Field{
			"value": {
				Name: "value", Type: "Object", Static: true, Property: true,
				Getter: &Method{Name: "Caller.value.get", ClassName: "Caller", ReturnType: "Object", IsStatic: true, Program: getter},
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterMethod(Method{
		Name: "Caller.run", ClassName: "Caller", IsStatic: true, Program: caller,
	}); err != nil {
		t.Fatal(err)
	}
	entry, err := CompileAnonymous("Caller.run();")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(entry); err != nil {
		t.Fatal(err)
	}
}
