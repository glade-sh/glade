package vm

import (
	"errors"
	"testing"
)

// Each use of a class whose static code failed gets the error until Apex has
// seen it. Knowing that the class is done must not hide the error.
func TestFailedStaticCodeIsNotSettled(t *testing.T) {
	machine := typeScopeVM(t)
	inClass(machine, "FirstOwner", func() {
		for range 2 {
			if err := machine.ensureClassInitialized("SecondOwner"); err != nil {
				t.Fatal(err)
			}
		}
		failed := errors.New("static code failed")
		machine.recordStaticFailure("SecondOwner", failed)
		for range 2 {
			if err := machine.ensureClassInitialized("SecondOwner"); !errors.Is(err, failed) {
				t.Fatalf("the class says %v before Apex saw its error", err)
			}
		}
		machine.seeStaticFailures(failed)
		if err := machine.ensureClassInitialized("SecondOwner"); err != nil {
			t.Fatalf("the class says %v after Apex saw its error", err)
		}
	})
}
