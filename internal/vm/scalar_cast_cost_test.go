package vm

import (
	"fmt"
	"testing"
)

func TestScalarCastCostIndependentOfClassDepth(t *testing.T) {
	machine := New(nil)
	machine.currentMethod.APIVersion = "67.0"
	check := func() float64 {
		return testing.AllocsPerRun(100, func() {
			got, err := machine.coerceCastForOperand("Integer", Int(7), false)
			if err != nil || got.Int != 7 {
				t.Fatalf("scalar cast = %v, %v", got, err)
			}
		})
	}
	var parent string
	for i := 0; i < 32; i++ {
		name := fmt.Sprintf("CastClass%d", i)
		if err := machine.RegisterClass(Class{Name: name, SuperClass: parent}); err != nil {
			t.Fatal(err)
		}
		parent = name
	}
	machine.currentClass = "CastClass0"
	shallow := check()
	machine.currentClass = parent
	if deep := check(); deep > shallow {
		t.Fatalf("scalar cast allocations per call = %.0f at depth 32, %.0f at depth 1", deep, shallow)
	}
}
