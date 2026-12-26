package vm

import (
	"errors"
	"testing"
)

// A bound place asks classReady instead of ensureClassInitialized. As long as
// Apex has not got the error of a class's static code, every use throws it.
func TestClassReadyWaitsForTheStaticFailure(t *testing.T) {
	machine := New(nil)
	for _, name := range []string{"Shaky", "Firm"} {
		if err := machine.RegisterClass(Class{Name: name}); err != nil {
			t.Fatal(err)
		}
		if machine.classReady(name) {
			t.Errorf("%s is ready before its static code has run", name)
		}
		if err := machine.ensureClassInitialized(name); err != nil {
			t.Fatal(err)
		}
		if !machine.classReady(name) {
			t.Errorf("%s is not ready after its static code has run", name)
		}
	}
	failure := &apexThrowError{value: Value{Kind: ValueObject, Type: "MathException", Ref: newValueRef()}}
	machine.recordStaticFailure("Shaky", failure)
	if machine.classReady("Shaky") || !errors.As(machine.ensureClassInitialized("Shaky"), new(*apexThrowError)) {
		t.Error("the error of Shaky waits to be thrown, and a bound place would not throw it")
	}
	if !machine.classReady("Firm") {
		t.Error("Firm waits for the error of Shaky")
	}
	machine.seeStaticFailures(failure)
	if !machine.classReady("Shaky") || machine.ensureClassInitialized("Shaky") != nil {
		t.Error("Shaky is not ready after its error has been thrown")
	}
}
