package vm

import (
	"context"
	"errors"
	"slices"
)

// staticFailure is the error of a class whose static code threw. The code does
// not run again, and once Apex has seen the error the class works with what it
// has. The first use of a class can be a lookup that is tried again in another
// way, as in the bind of a query, so every use gets the error until then.
//
// NATIVE bindInQuery bindLimit memberCall finallyUse nestedClass inTrigger internal/apextest/testdata/conformance/static-initializer-failure/org.tsv istest 50.0, 62.0, 67.0, 68.0
type staticFailure struct {
	err  error
	seen bool
}

func (vm *VM) recordStaticFailure(canonical string, err error) {
	if vm.staticFailures == nil {
		vm.staticFailures = make(map[string]*staticFailure)
	}
	vm.staticFailures[canonical] = &staticFailure{err: copyThrown(err)}
}

// unseenStaticFailure returns the error of a class that no Apex code got yet.
func (vm *VM) unseenStaticFailure(canonical string) error {
	failure := vm.staticFailures[canonical]
	if failure == nil || failure.seen {
		return nil
	}
	return copyThrown(failure.err)
}

// seeStaticFailures notes that a statement ended with err. A catch block, a
// finally block or the caller of a trigger or job comes next.
func (vm *VM) seeStaticFailures(err error) {
	for _, failure := range vm.staticFailures {
		if !failure.seen && sameThrown(err, failure.err) {
			failure.seen = true
		}
	}
}

// staticFailed tells whether err comes from static code. A caller that would
// evaluate the same expression in another way must return such an error: Apex
// code on the way may have seen it already.
func (vm *VM) staticFailed(err error) bool {
	if err == nil {
		return false
	}
	for _, failure := range vm.staticFailures {
		if sameThrown(err, failure.err) {
			return true
		}
	}
	return false
}

// failedInApex tells whether err ends the evaluation of a name or an operand for
// good: Apex code that ran for it failed, or a getter ran for it and what
// followed threw, as the null that the getter returned. Another way to read the
// same name would run that code again, so the caller must return err. Any other
// error only says that this way does not know the name. accessorRuns is the
// count of the machine before the evaluation.
//
// Apex Developer Guide, Exceptions in Apex, What Happens When an Exception Occurs.
func (vm *VM) failedInApex(err error, accessorRuns uint64) bool {
	if err == nil {
		return false
	}
	var thrown *apexThrowError
	if errors.As(err, &thrown) {
		// An exception has its frames once it left a method.
		return len(thrown.stack) != 0 || vm.accessorRuns != accessorRuns || vm.staticFailed(err)
	}
	var fault *RuntimeError
	if errors.As(err, &fault) {
		return len(fault.Stack) != 0 || vm.staticFailed(err)
	}
	var page *StandardControllerPageError
	var unwind *triggerDepthUnwind
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) ||
		errors.As(err, &page) || errors.As(err, &unwind) || vm.staticFailed(err)
}

// copyThrown gives an exception its own list of frames, which grows on its way.
func copyThrown(err error) error {
	thrown, ok := err.(*apexThrowError)
	if !ok {
		return err
	}
	return &apexThrowError{value: thrown.value, stack: slices.Clone(thrown.stack)}
}

// sameThrown compares two errors by the exception they carry.
func sameThrown(err, other error) bool {
	var left, right *apexThrowError
	if errors.As(err, &left) && errors.As(other, &right) && right.value.Ref != 0 {
		return left.value.Ref == right.value.Ref
	}
	return errors.Is(err, other)
}
