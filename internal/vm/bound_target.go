package vm

import (
	"slices"
	"strings"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/overload"
)

// A bound call site learns which Apex method the interpreter's dispatch chose
// and calls it directly the next time. The interpreter resolves the first call.
//
// What the interpreter's choice depends on, and what becomes of it here:
//
//   - the classes, the schema, the class and method that call: they are the key
//     of the bound body, see bunitKey;
//   - what the name before the dot means: a local is known when the body is
//     bound; a field of this can hide a class, so the class of this is in the key;
//   - the class of the receiver, which decides about overrides: in the key. The
//     method has to follow from it, see follows;
//   - what the receiver is:
//     A stub, a value with another runtime name and anything but an object of a
//     source class are never looked up;
//   - which of several signatures fits: this follows from the declared types of
//     the receiver and the arguments, see declaredTarget. A call where one of
//     them is not known and matters goes to the interpreter each time;
//   - whether the only signature takes the arguments: their kinds are in the key;
//   - a number that is still held by its numeric slot: not looked up;
//   - static code of the class that has to run first: asked at every call, in
//     plainCallee and callMethodGeneral.
type btarget struct {
	method   *Method
	receiver string
	args     []ValueKind
	// declared says that the declared types of the arguments have chosen the
	// signature. Their values do not matter then.
	declared bool
}

// blearn watches one dispatch.
type blearn struct {
	member string
	args   []Value
	depth  int
	method *Method
	self   Value
	value  Value // what the method returned
	done   bool
	callee string // the call as written, for one without a receiver expression
	call   *ir.Expr
	from   *ir.Expr // the receiver, for a call that has one
}

// bcall is the learned state of one call site.
type bcall struct {
	target bfew[btarget]
	misses atomic.Int32
	turns  atomic.Uint32 // used in verify mode
	why    atomic.Value  // for GLADE_BOUND_STATS: why the last dispatch taught nothing
}

// missed says why a call goes through dispatch, without a source name.
func (s *bcall) missed(receiver string, args []Value) string {
	why, _ := s.why.Load().(string)
	known := s.target.all()
	switch {
	case len(known) == 0 && why == "":
		return "first call"
	case len(known) == 0:
		return why
	}
	t := known[0]
	for _, other := range known {
		if other.receiver == receiver {
			t = other
		}
	}
	if t.receiver != receiver {
		return "another receiver"
	}
	for i := range args {
		if args[i].numericOrigin != 0 {
			return "held number"
		}
		if args[i].Kind != t.args[i] {
			return "another kind of argument"
		}
	}
	return "known"
}

// kind says for the statistics how a call was made.
func (s *bcall) kind(t *btarget, receiver string, args []Value) string {
	if t != nil {
		return "kept"
	}
	return "through the interpreter: " + s.missed(receiver, args)
}

const boundCallMisses = 8

// learnCall runs from callMethodWithReceiver while a bound call site watches
// which method its own dispatch reaches. It reports that this is the call.
func (vm *VM) learnCall(l *blearn, method *Method, receiver Value, args []Value) bool {
	if len(vm.callStack) != l.depth || len(args) != len(l.args) || len(args) != 0 && &args[0] != &l.args[0] ||
		strings.Contains(method.Name, ".<") || propertyAccessorMethod(*method) || !namesMember(method, l.member) {
		return false // An initializer of the class or the accessor of the receiver runs first, for example.
	}
	chosen := *method
	l.method, l.self, l.done = &chosen, receiver, true
	return true
}

// namesMember reports that a method has the name the site calls.
func namesMember(method *Method, member string) bool {
	owner, found := strings.CutSuffix(strings.ToLower(method.Name), "."+strings.ToLower(member))
	class := strings.ToLower(method.ClassName)
	return found && (owner == class || strings.HasSuffix(class, "."+owner) || strings.HasSuffix(owner, "."+class))
}

// matches reports that the learned target is the one for these arguments.
func (t *btarget) matches(receiver string, args []Value) bool {
	if t.receiver != receiver || len(t.args) != len(args) {
		return false
	}
	for i := range args {
		if args[i].Kind != t.args[i] && !t.declared || args[i].numericOrigin != 0 {
			return false
		}
	}
	return true
}

// newTarget returns the target the dispatch has reached, or why there is none.
func (vm *VM) newTarget(pool *bpool, l *blearn, receiver string, self uint64) (*btarget, string) {
	m := l.method
	if m == nil || m.Dependency || m.Unsupported != "" || methodHasModifier(m.Modifiers, "abstract") ||
		methodHasModifier(m.Modifiers, "future") || methodHasModifier(m.Modifiers, "passive-generated") || m.IsConstructor || isStubProxy(l.self) ||
		l.self.Runtime != "" && l.self.Runtime != l.self.Type || !m.IsStatic && (self == 0 || l.self.Ref != self) {
		return nil, "a method or receiver of another kind"
	}
	declared := false
	if vm.competed(l) {
		if declared = vm.declaredTarget(l); !declared {
			return nil, "several signatures, not chosen by declared types"
		}
	} else if !vm.follows(l) {
		return nil, "not the method of the class"
	}
	t := &btarget{method: pool.method(m), receiver: receiver, declared: declared}
	if !t.takes(l.args) {
		return nil, heldNumber
	}
	return t, ""
}

const heldNumber = "held number"

// takes notes the kinds of the arguments. It reports false for a number that is
// still held by its slot, which can change.
func (t *btarget) takes(args []Value) bool {
	for i := range args {
		if args[i].numericOrigin != 0 {
			return false
		}
		t.args = append(t.args, args[i].Kind)
	}
	return true
}

// declaredTarget reports that the declared types of the call choose the method
// that the dispatch has reached. Then every object of the class and every value
// of the arguments gets it.
func (vm *VM) declaredTarget(l *blearn) bool {
	call := overloadCall{Kind: overload.Plain, Name: apexMethodMemberName(l.method.Name), Type: vm.currentMethod.ClassName, InStatic: l.self.Kind == ValueNull}
	if this, ok := vm.Globals["this"]; ok && l.callee != "" {
		call.InStatic = this.Kind != ValueObject
	}
	if call.Type == "" {
		call.Type = vm.currentClass
	}
	super := false
	if l.callee == "" {
		call.Kind, call.Type, call.InStatic = overload.Instance, vm.declaredType(l.from, runningLocals{vm}), false
	} else if dot := strings.LastIndexByte(l.callee, '.'); dot >= 0 {
		call.Kind, call.InStatic = overload.Instance, false
		switch prefix := l.callee[:dot]; {
		case strings.EqualFold(prefix, "this"):
		case strings.EqualFold(prefix, "super"):
			class, _ := vm.lookupClass(call.Type)
			call.Type, super = vm.resolvedSuperClassName(class), true
		default:
			call.Kind, call.Type = overload.Static, vm.resolveTypeNameInClass(vm.currentClass, prefix)
		}
	}
	if call.Type == "" || call.Type == overload.Null {
		return false
	}
	call.Args = vm.declaredArguments(l.call)
	choice := vm.chooseOverload(call)
	if choice.Outcome != overload.Chosen {
		return false
	}
	chosen := choice.Method
	if !super && !chosen.IsStatic {
		chosen = vm.overrideFor(chosen, l.self.Type)
	}
	return chosen.ClassName == l.method.ClassName && chosen.IsStatic == l.method.IsStatic && vm.sameResolvedMethodParams(*chosen, *l.method)
}

// declaredArguments are the declared types of the arguments of a call that the
// running frame makes. Its locals have to be in the map.
func (vm *VM) declaredArguments(call *ir.Expr) []string {
	types := make([]string, len(call.Args))
	for i := range call.Args {
		if typ := vm.declaredType(&call.Args[i], runningLocals{vm}); !strings.EqualFold(typ, "void") {
			types[i] = typ
		}
	}
	return types
}

// follows reports that the class of the receiver, or the classes the code can
// name without one, give the same method as the dispatch did. Then it is the
// method for every object of the class, and not one of the interpreter's special
// cases.
func (vm *VM) follows(l *blearn) bool {
	member := apexMethodMemberName(l.method.Name)
	same := func(m Method, ok, ambiguous bool) bool {
		return ok && !ambiguous && m.ClassName == l.method.ClassName && m.IsStatic == l.method.IsStatic && vm.sameResolvedMethodParams(m, *l.method)
	}
	if !l.method.IsStatic {
		return same(vm.resolveInstanceMethodForArgs(l.self.Type, member, l.args))
	}
	if dot := strings.LastIndexByte(l.callee, '.'); dot >= 0 {
		return same(vm.resolveStaticMethodForArgs(vm.resolveTypeNameInClass(vm.currentClass, l.callee[:dot]), member, l.args))
	}
	for _, name := range vm.lookupContextClasses() {
		for ; name != ""; name = outerName(name) {
			if m, ok, ambiguous := vm.resolveStaticMethodForArgs(name, member, l.args); ok || ambiguous {
				return same(m, ok, ambiguous)
			}
		}
	}
	return false
}

// outerName is Outer for Outer.Inner, and empty for a class of its own.
func outerName(name string) string {
	if dot := strings.LastIndexByte(name, '.'); dot >= 0 {
		return name[:dot]
	}
	return ""
}

// competed reports that a method with another signature could take the call. It
// can stand in the class of the receiver, in the one the call names, in those
// around the code that calls, and in all classes these extend. An override has
// the same signature and is no competitor.
func (vm *VM) competed(l *blearn) bool {
	m := l.method
	member := apexMethodMemberName(m.Name)
	switch strings.ToLower(member) {
	case "equals", "hashcode", "tostring", "clone":
		return len(m.Params) != 0 // Every object has one of these besides.
	}
	starts := []string{m.ClassName}
	if l.self.Kind == ValueObject && l.self.Type != "" {
		starts = append(starts, l.self.Type)
	}
	if l.callee != "" {
		if dot := strings.LastIndexByte(l.callee, '.'); dot >= 0 {
			if class, ok := vm.lookupClass(vm.resolveTypeNameInClass(vm.currentClass, l.callee[:dot])); ok {
				starts = append(starts, runtimeClassName(class))
			}
		} else {
			for _, name := range vm.lookupContextClasses() {
				for ; name != ""; name = outerName(name) {
					starts = append(starts, name)
				}
			}
		}
	}
	seen := map[string]bool{}
	for _, start := range starts {
		for current := start; current != "" && !seen[strings.ToLower(current)]; {
			seen[strings.ToLower(current)] = true
			class, ok := vm.lookupClass(current)
			if !ok || class.PlatformType {
				return true // Its methods are not all listed.
			}
			for _, other := range vm.registeredMethodCandidates(current + "." + member) {
				if len(other.Params) == len(m.Params) && !vm.sameResolvedMethodParams(other, *m) {
					return true
				}
			}
			current = vm.resolvedSuperClassName(class)
		}
	}
	return false
}

// learned returns the target of a call site for these arguments.
func (s *bcall) learned(receiver string, args []Value) *btarget {
	for _, t := range s.target.all() {
		if t.matches(receiver, args) {
			return t
		}
	}
	return nil
}

// checks reports that a verify mode compares this call. Every other call goes
// the learned way, so that the tests run both.
func (s *bcall) checks() bool { return typeContextVerify && s.turns.Add(1)%2 == 1 }

// verifyTarget makes a learned call through the interpreter's dispatch and
// compares the method, the receiver, the arguments and the value with those of
// the direct call.
func (f *bframe) verifyTarget(t *btarget, receiver Value, member string, args []Value, run func() (Value, error)) (Value, error) {
	vm := f.vm
	if vm.boundLearn != nil {
		return run()
	}
	l := blearn{member: member, args: args, depth: len(vm.callStack)}
	given := slices.Clone(args)
	vm.boundLearn = &l
	value, err := run()
	vm.boundLearn = nil
	site := f.unit.name + " to " + member
	if !l.done {
		if err == nil {
			boundFault("call from "+site, t.method.Name, "no method")
		}
		return value, err // Loading a class failed, for example.
	}
	if l.method.ClassName != t.method.ClassName || methodSignature(*l.method) != methodSignature(*t.method) {
		boundFault("method from "+site, methodSignature(*t.method), methodSignature(*l.method))
	}
	if (l.self.Kind != ValueNull || receiver.Kind != ValueNull) && !sameBoundHeader(l.self, receiver) {
		boundFault("receiver from "+site, boundHeader(receiver), boundHeader(l.self))
	}
	for i := range args {
		if !sameBoundHeader(given[i], args[i]) {
			boundFault("argument from "+site, boundHeader(given[i]), boundHeader(args[i]))
		}
	}
	if err == nil && !sameBoundHeader(l.value, value) {
		boundFault("value from "+site, boundHeader(l.value), boundHeader(value))
	}
	return value, err
}

// dispatch calls through the interpreter's own resolution and remembers the
// Apex method it reached. self is the object the site calls on, 0 for none; l
// says how the call is written.
func (f *bframe) dispatch(site *bcall, receiver string, self uint64, l blearn, run func() (Value, error)) (Value, error) {
	vm := f.vm
	if site.misses.Load() > boundCallMisses || vm.boundLearn != nil {
		if boundStatsOn && vm.boundLearn != nil {
			site.why.CompareAndSwap(nil, "below a watched call")
		}
		return run()
	}
	if strings.EqualFold(l.member, "next") && len(l.args) == 0 {
		return run() // The view of the iterator decides what a caller gets.
	}
	l.depth = len(vm.callStack)
	vm.boundLearn = &l
	value, err := run()
	vm.boundLearn = nil
	if !l.done || err != nil {
		site.misses.Add(1)
		if boundStatsOn {
			site.why.Store(map[bool]string{true: "ended with an error", false: "reached no Apex method"}[err != nil])
		}
		return value, err
	}
	t, why := vm.newTarget(f.unit.pool, &l, receiver, self)
	switch {
	case t != nil:
		site.target.add(t)
		site.misses.Add(1) // A site that keeps changing stops learning.
	case why == heldNumber:
		site.misses.Add(1)
	default:
		site.misses.Store(boundCallMisses + 1)
	}
	if boundStatsOn && t == nil {
		site.why.Store(why)
	}
	return value, err
}
