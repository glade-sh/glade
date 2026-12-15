package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/ir"
)

// A statement walk visits locals before statics. An unchanged static graph
// can be priced first if every reference shared with a local has the same
// view in both orders. In particular, two slice headers can have the same
// Apex identity and different lengths.
type heapStaticWalk struct {
	// describe holds the immutable token views of the first shared
	// describe map. All subsequent records go into this walk's own views.
	describe *heapStaticWalk
	total    int
	views    map[uint64]heapStaticView
	strings  map[heapStringKey]struct{}
	// maps and spans are the backings of the static containers; a write
	// through another identity that shares one changes the static graph.
	maps        map[uintptr]struct{}
	spans       []heapStaticSpan
	spansSorted bool
	// backingViews are the views of static containers without an Apex
	// identity, keyed as the walk dedupes them: by kind and backing pointer.
	backingViews map[heapBackingKey]heapStaticView
	byFrame      bool // The total depends on fields omitted when pricing entry frames.
}

type heapBackingKey struct {
	ptr uintptr
	bit uint8
}

// backingView is view for a container without an identity. The walk dedupes
// such a value by its backing pointer, so a local with the same backing and
// view counts as the static one.
func (s *heapStaticWalk) backingView(v Value, bit uint8, ptr uintptr, capture bool) (shared, compatible bool) {
	key := heapBackingKey{ptr, bit}
	old, found := s.backingViews[key]
	if !found && !capture {
		return false, true
	}
	view := heapStaticViewOf(v)
	if found {
		return true, old == view
	}
	if s.backingViews == nil {
		s.backingViews = make(map[heapBackingKey]heapStaticView)
	}
	s.backingViews[key] = view
	return false, true
}

type heapStaticView struct {
	root  heapRootSig
	typ   string
	class bool
}

// heapStaticViewOf is what a walk's price of v depends on besides its
// contents. The declared type matters only for objects: a List, Set or Map
// costs the same under any type name, for example with and without the
// namespace prefix.
func heapStaticViewOf(v Value) heapStaticView {
	view := heapStaticView{heapRootSigOf(v), v.Type, v.classInstance}
	if v.Kind != ValueObject {
		view.typ = ""
	}
	return view
}

func (s *heapStaticWalk) view(v Value, capture bool) (shared, compatible bool) {
	// These values can claim other identities or depend on backing
	// storage beyond their own header. Preserve the original visit order.
	// A field-map holder is the exception: every header with its Ref shares
	// one descriptor, and only a write through such a header changes it.
	if v.mapKeySetSource != nil && fieldMapHolderDescriptor(v) == nil || v.Type == "JSONParser" || v.Type == jsonParserPackedType {
		return false, false
	}
	old, found := s.views[v.Ref]
	if !found && s.describe != nil {
		old, found = s.describe.views[v.Ref]
	}
	if !found && !capture {
		return false, true
	}
	if v.Ref == 0 {
		return false, false
	}
	view := heapStaticViewOf(v)
	if found {
		return true, old == view
	}
	s.views[v.Ref] = view
	return false, true
}

func (vm *VM) heapStoredRead(name string) (Value, bool) {
	if heapLocalName(name) {
		if v, ok := vm.Globals[name]; ok {
			return v, true
		}
	}
	f, ok := vm.heapPlainStatic(name)
	return f.Value, ok
}

// Coercing a container to a different collection type can change its
// backing. A same-type binding just stores another view of the value.
func heapReadBinding(value Value, target string) bool {
	return heapScalarKind(value.Kind) || target == "" || strings.EqualFold(target, value.Type) || strings.EqualFold(target, "Object")
}

func (vm *VM) heapStaticReadExpr(e ir.Expr, target string) bool {
	if vm.heapPureExpr(e) || vm.heapLeafRead(e) || vm.heapIncrementExpr(e) {
		return true
	}
	if e.Kind == ir.ExprVariable {
		value, ok := vm.heapStoredRead(e.Name)
		return ok && heapReadBinding(value, target)
	}
	if value, ok := vm.heapListRead(e); ok {
		return heapReadBinding(value, target)
	}
	if e.Kind != ir.ExprCall || len(e.NamedArgs) != 0 || len(vm.currentMethod.triggerLocalMethods) != 0 {
		return false
	}
	// The dispatcher must enter the requested Apex body. Only scalar reads
	// may run while evaluating the arguments before dispatch.
	if e.Left == nil && vm.heapStaticCallCandidate(e.Callee) {
		for _, arg := range e.Args {
			if !vm.heapPureExpr(arg) {
				return false
			}
		}
		return true
	}
	if name, method, ok := heapCallReceiver(e); ok && strings.EqualFold(method, "get") && len(e.Args) == 1 {
		// A hit on an ordinary primitive key takes no Apex hashCode or equals callback.
		m, ok := vm.heapStoredRead(name)
		if !ok || m.Kind != ValueMap || m.classInstance || m.Runtime != "" || m.mapKeySetSource != nil {
			return false
		}
		arg := e.Args[0]
		if arg.Kind != ir.ExprVariable || !heapLocalName(arg.Name) {
			return false
		}
		key := vm.Globals[arg.Name]
		if key.Type != "" || (key.Kind != ValueInt && key.Kind != ValueString) {
			return false
		}
		if keyType, _, typed := mapTypeArgs(m.Type); typed && !strings.EqualFold(keyType, valueTypeName(key)) {
			return false
		}
		item, found := m.Map[mapKey(key)]
		return found && heapReadBinding(item, target)
	}
	return false
}

func (vm *VM) heapStaticCallCandidate(name string) bool {
	if vm.Globals["this"].Kind != "" || vm.anonymousLocal != nil || len(vm.currentMethod.triggerLocalMethods) != 0 {
		return false
	}
	owner, member, qualified := strings.Cut(name, ".")
	if !qualified {
		owner, member = vm.currentClass, name
	}
	if owner == "" || vm.staticInitState[owner] != staticInitDone || member == "" || strings.ContainsAny(member, ".:") ||
		member == "this" || member == "super" || strings.HasPrefix(member, "__") {
		return false
	}
	if qualified {
		// A local List or String can dispatch directly, before VM.call.
		if _, local := vm.lookupGlobalName(owner); local {
			return false
		}
		class, ok := vm.classEntryRaw(owner)
		return ok && !class.PlatformType && class.lazy == nil
	}
	return true
}

func (vm *VM) heapStaticReadInstruction(inst ir.Instruction) bool {
	switch inst.Op {
	case ir.OpFor, ir.OpIf, ir.OpWhile, ir.OpDoWhile, ir.OpBlock, ir.OpDeclGroup, ir.OpBreak, ir.OpContinue:
		return true // Conditions are checked by evalHeapNeutral.
	case ir.OpAssign:
		if !vm.heapScalarLocal(inst.Name) {
			return false
		}
	case ir.OpDeclare, ir.OpExpr, ir.OpReturn:
	default:
		return false
	}
	target := inst.Type
	if inst.Op == ir.OpAssign {
		target = vm.VarTypes[inst.Name]
	} else if inst.Op == ir.OpReturn {
		target = vm.currentMethod.ReturnType
	}
	return vm.heapCheck.statics != nil && (inst.Expr.Kind == "" || vm.heapStaticReadExpr(inst.Expr, target))
}

// Keep the snapshot inaccessible to native dispatch. Only the actual scalar
// Apex frame, with no intervening evaluation, can take it into its body.
type heapStaticCall struct {
	owner, callee string
	evalSeq       uint64
	instructions  int
	qualified     bool // dispatched directly to a registered class method
	returned      bool
}

func (call *heapStaticCall) matches(method Method) bool {
	owner, member := call.owner, call.callee
	if call.qualified {
		owner, member, _ = strings.Cut(call.callee, ".")
	}
	return owner == method.ClassName && strings.EqualFold(member, apexMethodMemberName(method.Name))
}

func (vm *VM) enterHeapStaticCall(callee string, args []Value) func() {
	c := &vm.heapCheck
	call := &heapStaticCall{owner: vm.currentClass, callee: callee, evalSeq: vm.heapEvalSeq, instructions: vm.work.instructions}
	// The snapshot no longer depends on this call: Apex bodies report
	// their writes (heap_static_account.go).
	c.staticCall = call
	return func() {
		c.staticCall = nil
	}
}

func (vm *VM) executeMethodHeapBody(method Method, callerClass string, result *Result) (execOutcome, error) {
	c := &vm.heapCheck
	call := c.staticCall
	if call == nil || c.statics == nil || !method.IsStatic || call.owner != callerClass || !call.matches(method) ||
		call.evalSeq != vm.heapEvalSeq || call.instructions != vm.work.instructions || passiveGeneratedMethod(method) {
		return vm.executeProgram(method.Program, result)
	}
	for _, param := range method.Params {
		if !heapScalarKind(vm.Globals[param.Name].Kind) {
			return vm.executeProgram(method.Program, result)
		}
	}
	c.staticCall = nil
	defer func() { c.staticCall = call }()
	out, err := vm.executeProgram(method.Program, result)
	call.returned = err == nil && heapScalarKind(out.value.Kind)
	return out, err
}
