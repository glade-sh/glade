package vm

import (
	"errors"
	"testing"

	"github.com/glade-sh/glade/internal/ir"
)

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

func TestStopTestQueueableAssertionStack(t *testing.T) {
	const api = "67.0"
	compile := func(source string) ir.Program {
		t.Helper()
		body, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
	machine := New(nil)
	org := testDataOrg()
	org.APIVersion = api
	machine.SetOrg(&org)
	machine.EnableTestContext()
	job := Method{
		Name: "ProbeJob.execute", ClassName: "ProbeJob", ReturnType: "void", APIVersion: api,
		Params: []Param{{Name: "ctx", Type: "QueueableContext"}}, Program: compile("System.assert(false, 'from job');"),
	}
	if err := machine.RegisterClass(Class{Name: "ProbeJob", Interfaces: []string{"Queueable"}, Methods: map[string]Method{"execute": job}}); err != nil {
		t.Fatal(err)
	}
	caller := Method{
		Name: "ProbeStackTest.fromQueue", ClassName: "ProbeStackTest", ReturnType: "void", APIVersion: api,
		IsStatic: true, Modifiers: []string{"istest"},
		Program: compile("Test.startTest();\nSystem.enqueueJob(new ProbeJob());\nTest.stopTest();"),
	}
	if err := machine.RegisterClass(Class{Name: "ProbeStackTest", Modifiers: []string{"istest"}, Methods: map[string]Method{"fromQueue": caller}}); err != nil {
		t.Fatal(err)
	}
	_, err := machine.ExecuteTestInClass(compile("fromQueue();"), "ProbeStackTest")
	var fault *RuntimeError
	if !errors.As(err, &fault) || fault.Type != "System.AssertException" {
		t.Fatalf("expected job assertion: %v", err)
	}
	if got, want := fault.TestApexStackTraceString(), "Class.ProbeJob.execute: line 1, column 1"; got != want {
		t.Errorf("job assertion stack = %q, want %q", got, want)
	}
}
