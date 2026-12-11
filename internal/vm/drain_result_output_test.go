package vm

import (
	"slices"
	"testing"
)

func TestMixedCommittedDrainPreservesFutureOutput(t *testing.T) {
	org := testDataOrg()
	machine := New(nil)
	machine.SetOrg(&org)
	machine.SetTraceEnabled(true)
	machine.EnableDeferredFutures()
	registerQueueableWorkerForMethodTest(t, machine, "DrainQueueable", `System.debug('queueable ran');`)

	future, err := CompileAnonymous(`System.debug('future ran');`)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{
		Name: "DrainFuture",
		Methods: map[string]Method{"later": {
			Name: "DrainFuture.later", ClassName: "DrainFuture", ReturnType: "void", IsStatic: true,
			Modifiers: []string{"future"}, Program: future,
		}},
	}); err != nil {
		t.Fatal(err)
	}

	program, err := CompileAnonymous(`DrainFuture.later(); System.enqueueJob(new DrainQueueable());`)
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.DrainCommittedAsync(&result, func() error { return nil }); err != nil {
		t.Fatal(err)
	}

	var kinds []any
	for _, event := range result.Trace {
		if event.Name == "apex.async.run" {
			kinds = append(kinds, event.Args["kind"])
		}
	}
	if want := []any{"Queueable", "Future"}; !slices.Equal(kinds, want) {
		t.Errorf("async run trace kinds = %v, want %v", kinds, want)
	}
	wantDebug := []string{"queueable ran", "future ran"}
	if !slices.Equal(result.Debug, wantDebug) {
		t.Errorf("debug output = %v, want %v", result.Debug, wantDebug)
	}
	var messages []string
	for _, event := range result.DebugEvents {
		messages = append(messages, event.Message)
	}
	if !slices.Equal(messages, wantDebug) {
		t.Errorf("debug event messages = %v, want %v", messages, wantDebug)
	}
}
