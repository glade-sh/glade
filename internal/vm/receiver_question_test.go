package vm

import (
	"io"
	"testing"
)

// Whether a local or a field hides the class a call names does not depend on
// the methods of that class, so the question must not look for one.
func TestRuntimeReceiverQuestionDoesNotResolveTheMethod(t *testing.T) {
	machine := New(io.Discard)
	machine.Classes["Helper"] = Class{Name: "Helper", Methods: map[string]Method{"Helper.run": {Name: "Helper.run", ClassName: "Helper", IsStatic: true}}}
	machine.Methods["Helper.run"] = Method{Name: "Helper.run", ClassName: "Helper", IsStatic: true}
	if machine.calleeStartsWithRuntimeReceiver("Helper.run", nil) {
		t.Fatal("no variable is named Helper")
	}
	if len(machine.methodResolveCache) != 0 {
		t.Error("the question resolved the method Helper.run")
	}
	machine.Globals["Helper"] = String("a local")
	if !machine.calleeStartsWithRuntimeReceiver("Helper.run", nil) {
		t.Error("a local named Helper hides the class")
	}
}
