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
	if vm.heapPureExpr(e) || vm.heapLeafRead(e) || vm.heapIncrementExpr(e) || vm.heapStaticValueExpr(e) {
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
			if !vm.heapScalarValue(arg) {
				return false
			}
		}
		return true
	}
	if name, method, ok := heapCallReceiver(e); ok && strings.EqualFold(method, "get") && len(e.Args) == 1 {
		// A hit on an ordinary primitive key takes no Apex hashCode or equals callback.
		m, ok := vm.heapStoredRead(name)
		if !ok || m.Kind != ValueMap || m.classInstance || readsPlatformSource(m) || m.mapKeySetSource != nil {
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
		item, found := m.Coll.GetMap()[mapKey(key)]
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
	if out, ran, err := vm.runBoundBody(&method, result); ran {
		return out, err
	}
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

// heapStringReadMethods are String methods that return a scalar from a String
// receiver and scalar arguments without running Apex code or writing a value.
var heapStringReadMethods = map[string]bool{
	"charat": true, "substring": true, "indexof": true, "contains": true,
	"startswith": true, "endswith": true, "left": true, "right": true,
	"trim": true, "tolowercase": true, "touppercase": true, "equals": true,
	"length": true, "isempty": true, "isblank": true, "isnotblank": true,
}

// heapStringRead matches a call of one of those methods on a String local or
// an initialized plain String static of the current class.
func (vm *VM) heapStringRead(e ir.Expr) bool {
	if e.Kind != ir.ExprCall || len(e.NamedArgs) != 0 || len(e.Args) > 2 || len(vm.currentMethod.triggerLocalMethods) != 0 {
		return false
	}
	if e.Left != nil && e.Left.Kind == ir.ExprCall {
		// An element of a stored list: glyphs[row].substring(a, b).
		receiver, ok := vm.heapListRead(*e.Left)
		return ok && receiver.Kind == ValueString && vm.heapStringReadArgs(e)
	}
	name, method, ok := heapCallReceiver(e)
	if !ok || !heapStringReadMethods[strings.ToLower(method)] {
		return false
	}
	receiver, local := vm.Globals[name]
	if local {
		if !heapLocalName(name) {
			return false
		}
	} else {
		field, plain := vm.heapPlainStatic(name)
		if !plain {
			return false
		}
		receiver = field.Value
	}
	return receiver.Kind == ValueString && !receiver.classInstance && vm.heapStringReadArgs(e)
}

func (vm *VM) heapStringReadArgs(e ir.Expr) bool {
	if !heapStringReadMethods[strings.ToLower(e.Callee)] && e.Left != nil {
		return false
	}
	for _, arg := range e.Args {
		if !vm.heapScalarValue(arg) {
			return false
		}
	}
	return true
}

// heapStaticStringCalls are builtin String static calls with a scalar result
// that run no Apex code on scalar arguments.
var heapStaticStringCalls = map[string]bool{
	"string.isblank": true, "string.isnotblank": true, "string.isempty": true, "string.isnotempty": true,
}

// heapStringStaticCall matches String.isBlank(x) and its siblings.
func (vm *VM) heapStringStaticCall(e ir.Expr) bool {
	if e.Kind != ir.ExprCall || len(e.NamedArgs) != 0 || len(e.Args) != 1 || len(vm.currentMethod.triggerLocalMethods) != 0 {
		return false
	}
	receiverName, method, ok := heapCallReceiver(e)
	if !ok {
		return false
	}
	canonical, builtin := canonicalBuiltinStaticCall(receiverName + "." + method)
	if !builtin || !heapStaticStringCalls[strings.ToLower(canonical)] {
		return false
	}
	if _, local := vm.Globals[receiverName]; local || vm.hasRuntimeReceiver(receiverName) {
		return false
	}
	return vm.shouldUseBuiltinStaticPrecedence(receiverName+"."+method, canonical) && vm.heapScalarValue(e.Args[0])
}

// heapScalarValue is heapPureExpr that also accepts those String reads. Its
// operands are all scalars, so an operator on them runs no Apex code.
func (vm *VM) heapScalarValue(e ir.Expr) bool {
	if vm.heapPureExpr(e) {
		return true
	}
	switch e.Kind {
	case ir.ExprCall:
		return vm.heapStringRead(e) || vm.heapStringStaticCall(e)
	case ir.ExprUnary:
		return (e.Operator == "-" || e.Operator == "!" || e.Operator == "~") && e.Left != nil && vm.heapScalarValue(*e.Left)
	case ir.ExprBinary:
		return heapPureBinaryOperators[e.Operator] && e.Left != nil && e.Right != nil &&
			vm.heapScalarValue(*e.Left) && vm.heapScalarValue(*e.Right)
	}
	return false
}

// heapStaticValueExpr reports whether evaluating e only reads scalars, stored
// list elements and String methods, and calls Apex static methods of the
// class. Operators on those run no code of their own: a toString or equals
// body they reach is Apex, whose statements guard the snapshot individually
// (executeProgram), and a static call keeps it through the same checks as a
// statement that is only the call (enterHeapStaticCall). The locals are
// always walked against the snapshot, whatever the statement did to them. A
// bare element read or call is not accepted here: binding a container to a
// local is decided by heapReadBinding.
func (vm *VM) heapStaticValueExpr(e ir.Expr) bool {
	if vm.heapScalarValue(e) {
		return true
	}
	return e.Kind == ir.ExprBinary && vm.heapStaticOperand(e)
}

func (vm *VM) heapStaticOperand(e ir.Expr) bool {
	if vm.heapScalarValue(e) {
		return true
	}
	switch e.Kind {
	case ir.ExprCall:
		if _, ok := vm.heapListRead(e); ok {
			return true
		}
		return vm.heapStaticCallValue(e)
	case ir.ExprBinary:
		return heapPureBinaryOperators[e.Operator] && e.Left != nil && e.Right != nil &&
			vm.heapStaticOperand(*e.Left) && vm.heapStaticOperand(*e.Right)
	}
	return false
}

func (vm *VM) heapStaticCallValue(e ir.Expr) bool {
	if e.Kind != ir.ExprCall || e.Left != nil || len(e.NamedArgs) != 0 || len(vm.currentMethod.triggerLocalMethods) != 0 ||
		!vm.heapStaticCallCandidate(e.Callee) {
		return false
	}
	for _, arg := range e.Args {
		if !vm.heapStaticOperand(arg) {
			return false
		}
	}
	return true
}
