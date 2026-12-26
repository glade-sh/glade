package vm

import (
	"fmt"
	"hash/fnv"
	"maps"
	"reflect"
	"slices"
	"unsafe"
)

// A bound body keeps what the interpreter once found out: which slot a name
// reads, which accessor runs, which method a call reaches. In verify mode the
// interpreter is asked again, and its own answer for the object at hand is
// compared with the kept one: the value of a read, the value a write leaves, the
// accessor or method that runs, the constructors and the fields they start with.
// A wrong rule about what an answer depends on shows there, not only an answer
// that has become stale. The package tests run that way.

// boundVerifyNow reports that this use of a kept answer is to be checked: the
// first 4,096 of a VM and every 64th after them, so that long tests stay linear.
func (vm *VM) boundVerifyNow() bool {
	if !typeContextVerify {
		return false
	}
	vm.boundVerified++
	return vm.boundVerified <= 4096 || vm.boundVerified%64 == 0
}

// boundFaultsNoted says whether a fault is noted, and the kept answer used as
// without the check, or stops the process. A package that runs thousands of
// tests notes it: a stop hides every fault behind the first one.
var boundFaultsNoted bool

// SetBoundFaultsNoted has the checks of bound bodies note what they find.
// TakeSharedCollectionFaults hands it out, and the package has to fail for it.
func SetBoundFaultsNoted(on bool) (restore func()) {
	previous := boundFaultsNoted
	boundFaultsNoted = on
	return func() { boundFaultsNoted = previous }
}

func boundFault(what string, kept, now any) {
	what = "bound tier: " + what
	said := fmt.Sprintf(" was %+v, is %+v", kept, now)
	if !boundFaultsNoted {
		panic(verificationFault(what + said))
	}
	noteFaultOnce(what, said)
}

// verifySlot compares a learned field read with the interpreter's.
func (l *blink) verifySlot(f *bframe, object *Value, part string, slot *Value) {
	vm := f.vm
	find := vm.lookupPath
	if l.own {
		find = vm.lookupThisPath
	}
	again, err := find(*object, []string{part})
	verifySame("field "+object.Type+"."+part, slot, &again, err)
}

// verifyName compares a bound read of a name with the interpreter's.
func (f *bframe) verifyName(site *bsite, name string, value *Value, static bool) {
	kept := *value
	f.flushExact(site.scope)
	again, err := f.vm.lookup(name)
	if static && again.classInstance {
		again.Static = kept.Static // See bstatic.
	}
	verifySame("name "+name+" in "+f.unit.name, &kept, &again, err)
}

func verifySame(what string, kept, again *Value, err error) {
	if err != nil {
		boundFault(what, boundHeader(*kept), err)
		return
	}
	if boundHeaderShape("", kept) != boundHeaderShape("", again) || kept.numericOrigin != again.numericOrigin ||
		kept.Kind == ValueObject && !sameMapBacking(kept.Fields, again.Fields) || kept.Kind == ValueMap && !sameMapBacking(kept.Coll.GetMap(), again.Coll.GetMap()) {
		boundFault(what, describeBound(kept), describeBound(again))
	}
}

// verifyWritten is verifySame for a write of v, which can have to be converted.
// A conversion that copies a list makes another copy each time, and so does one
// that copies a Date. One that makes a view of a map, as a typed variable gets of
// the global describe, gives it another number each time.
func verifyWritten(what string, v, want, now *Value, err error) {
	again := *now
	if sameCopies(v.Coll.GetList(), want.Coll.GetList(), now.Coll.GetList()) || sameCopies(v.Coll.GetSet(), want.Coll.GetSet(), now.Coll.GetSet()) {
		again.Coll = want.Coll
	}
	if v.Kind == ValueObject && platformScalarObject(v.Type) && want.Ref != v.Ref && now.Ref != v.Ref && maps.EqualFunc(want.Fields, now.Fields, func(a, b Value) bool {
		return boundHeaderShape("", &a) == boundHeaderShape("", &b)
	}) {
		again.Ref, again.Fields = want.Ref, want.Fields
	}
	if v.Kind == ValueMap && want.Kind == ValueMap && now.Kind == ValueMap && want.Ref != v.Ref && now.Ref != v.Ref && sameContents(v.Coll, want.Coll, now.Coll) {
		again.Ref, again.Coll = want.Ref, want.Coll
	}
	verifySame(what, want, &again, err)
}

// sameContents reports two views of the source map, or two copies of it with the
// same entries in the same order. A later write reaches a view and not a copy.
func sameContents(source, a, b *Coll) bool {
	return sameMapBacking(a.GetMap(), source.GetMap()) == sameMapBacking(b.GetMap(), source.GetMap()) && slices.Equal(a.GetMapOrder(), b.GetMapOrder()) &&
		(sameMapBacking(a.GetMap(), b.GetMap()) || maps.EqualFunc(a.GetMap(), b.GetMap(), func(a, b Value) bool { return boundHeaderShape("", &a) == boundHeaderShape("", &b) }))
}

// sameCopies reports two copies of source with the same elements.
func sameCopies(source, a, b []Value) bool {
	if at := sliceAddress(source); sliceAddress(a) == at || sliceAddress(b) == at || len(a) != len(b) {
		return false
	}
	for i := range a {
		if boundHeaderShape("", &a[i]) != boundHeaderShape("", &b[i]) {
			return false
		}
	}
	return true
}

func describeBound(v *Value) string {
	return fmt.Sprintf("%s, text %q, number %d, ref %d, origin %d, %d in the list at %x, %d in the set at %x, %d keys", boundHeader(*v), v.Text, v.Int, v.Ref, v.numericOrigin,
		len(v.Coll.GetList()), sliceAddress(v.Coll.GetList()), len(v.Coll.GetSet()), sliceAddress(v.Coll.GetSet()), len(v.Coll.GetMapOrder()))
}

// bwatch sees which accessor the interpreter runs for a read.
type bwatch struct {
	owner, getter string
	ref           uint64
	seen          bool
}

func (w *bwatch) note(owner string, field *Field, receiver Value) {
	if !w.seen {
		w.seen, w.owner, w.getter, w.ref = true, owner, field.Getter.Name, receiver.Ref
	}
}

// verifyAccessor reads the interpreter's way and compares the accessor it ran.
func (f *bframe) verifyAccessor(g *bgetter, receiver Value, find func(*bframe) (Value, error)) (Value, error) {
	vm := f.vm
	outer := vm.boundWatch
	w := bwatch{}
	vm.boundWatch = &w
	value, err := find(f)
	vm.boundWatch = outer
	if !w.seen || w.owner != g.owner || w.getter != g.field.Getter.Name || w.ref != receiver.Ref {
		boundFault("accessor "+g.owner+"."+g.field.Name, g.field.Getter.Name, w)
	}
	return value, err
}

// bmade sees how the interpreter constructs an object: the constructors it runs
// itself, and the fields the object has before the first of them.
type bmade struct {
	depth  int
	ref    uint64
	fields map[string]Value
	ran    []string
}

func (w *bmade) note(vm *VM, ctor *Method, object Value) {
	if len(vm.callStack) != w.depth || w.ref != 0 && w.ref != object.Ref {
		return
	}
	if w.ref == 0 {
		w.ref, w.fields = object.Ref, maps.Clone(object.Fields)
	}
	w.ran = append(w.ran, ctor.ClassName+" "+methodSignature(*ctor))
}

// like reports that the interpreter constructed made the way n does.
func (w *bmade) like(n *bnew, made Value) bool {
	kept := make([]string, 0, len(n.supers)+1)
	for i := range n.supers {
		kept = append(kept, n.supers[i].ClassName+" "+methodSignature(*n.supers[i]))
	}
	if n.target.method.IsConstructor {
		kept = append(kept, n.target.method.ClassName+" "+methodSignature(*n.target.method))
	}
	fields := w.fields
	if w.ref == 0 {
		fields = made.Fields
	}
	made.Fields, made.Ref = nil, 0
	return slices.Equal(w.ran, kept) && reflect.DeepEqual(made, n.object()) && (n.bodies && !n.later || len(fields) == len(n.fields) && (len(fields) == 0 || reflect.DeepEqual(fields, n.fields)))
}

func (vm *VM) verifyCallee(c *bcallee, method *Method) {
	again := vm.newCallee(method)
	if again == nil {
		return // This caller does not take the direct way.
	}
	if again.unit != c.unit || again.ctx != c.ctx || again.symbol != c.symbol {
		boundFault("entry of "+method.Name, c, again)
	}
}

// verifyUnchangedReturn makes the general entry's repair after a call that a
// direct call leaves out, and stops when the repair changes what a local holds.
// It does change type names: it can write a collection that an object holds, with
// the names it has there, over the local that holds the same one.
func (vm *VM) verifyUnchangedReturn(method *Method, repair func()) {
	f := vm.boundTop
	stale := f != nil && f.stale
	vm.syncCaller()
	before := vm.boundScopeShape(vm.Globals)
	repair()
	for name, shape := range vm.boundScopeShape(vm.Globals) {
		if before[name] != shape {
			boundFault("local "+name+" after "+method.Name, "one value", "another")
		}
	}
	if f != nil {
		f.stale = stale
	}
}

// boundScopeShape sums up what the locals hold: every value to a depth, and which
// slices and maps they stand on.
func (vm *VM) boundScopeShape(scope map[string]Value) map[string]uint64 {
	shapes := make(map[string]uint64, len(scope))
	budget := 4096
	for name, value := range scope {
		shapes[name] = boundShape(&value, make(map[uint64]bool), &budget)
	}
	return shapes
}

func boundShape(v *Value, seen map[uint64]bool, budget *int) uint64 {
	sum := boundContentShape("", v)
	*budget--
	if *budget < 0 || v.Ref != 0 && seen[v.Ref] {
		return sum
	}
	seen[v.Ref] = true
	for i := range v.Coll.GetList() {
		sum = sum*31 + boundShape(&v.Coll.GetList()[i], seen, budget)
	}
	for i := range v.Coll.GetSet() {
		sum = sum*31 + boundShape(&v.Coll.GetSet()[i], seen, budget)
	}
	// The order of a Go map changes, so that its values are not followed.
	for _, entries := range []map[string]Value{v.Fields, v.Coll.GetMap()} {
		if len(entries) <= 256 {
			for key, entry := range entries {
				sum += boundContentShape(key, &entry)
			}
		}
	}
	return sum
}

// boundHeaderShape sums up one value with its type names, boundContentShape
// without those of a collection or an object.
func boundHeaderShape(key string, v *Value) uint64 {
	return boundContentShape(v.Type+"|"+v.Static+"|"+v.Runtime+"|"+key, v)
}

func boundContentShape(key string, v *Value) uint64 {
	h := fnv.New64a()
	if !isRefKind(v) {
		key += "|" + v.Type
	}
	fmt.Fprint(h, key, "|", v.Kind, "|", v.Text, "|", v.Int, "|", v.Decimal, "|", v.Bool, "|", v.Ref, "|",
		len(v.Coll.GetList()), "|", len(v.Coll.GetSet()), "|", len(v.Coll.GetMap()), "|", len(v.Fields), "|", len(v.Coll.GetMapOrder()), "|", sliceAddress(v.Coll.GetList()), "|", sliceAddress(v.Coll.GetSet()))
	return h.Sum64()
}

// sliceAddress tells which array a slice stands on, 0 for one without room. A
// pointer to a Value would print as the value.
func sliceAddress(values []Value) uintptr {
	if cap(values) == 0 {
		return 0
	}
	return uintptr(unsafe.Pointer(unsafe.SliceData(values)))
}

func sameBoundHeader(a, b Value) bool { return boundHeader(a) == boundHeader(b) && a.Ref == b.Ref }

func boundHeader(v Value) string {
	return string(v.Kind) + " " + v.Type + " " + v.Static + " " + v.Runtime
}
