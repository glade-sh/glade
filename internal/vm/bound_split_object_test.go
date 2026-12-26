package vm

import "testing"

// Two values with one number and a field map each are one object to Apex. The
// interpreter's write reaches both, so a bound place leaves it that write.
func TestBoundPlaceLeavesSplitObjectsToTheInterpreter(t *testing.T) {
	machine := New(nil)
	if err := machine.RegisterClass(Class{Name: "Pair", Fields: map[string]Field{"text": {Name: "text", Type: "String", Access: "public"}}}); err != nil {
		t.Fatal(err)
	}
	object := Value{Kind: ValueObject, Type: "Pair", Fields: map[string]Value{}, classInstance: true, Ref: newValueRef()}
	place, frame, text := &blink{}, &bframe{vm: machine}, String("x")
	if _, _, ok := place.stored(frame, &object, &text, "text"); !ok {
		t.Fatal("the place does not write to a plain object")
	}
	machine.cloneValuePreserveRefs(object)
	if _, _, ok := place.stored(frame, &object, &text, "text"); ok {
		t.Error("the place writes to one of two field maps")
	}
}
