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
	total   int
	views   map[uint64]heapStaticView
	strings map[heapStringKey]struct{}
}

type heapStaticView struct {
	root  heapRootSig
	typ   string
	class bool
}

func (s *heapStaticWalk) view(v Value, capture bool) (shared, compatible bool) {
	// These values can claim other identities or depend on backing
	// storage beyond their own header. Preserve the original visit order.
	if v.mapKeySetSource != nil || v.Type == "JSONParser" || v.Type == jsonParserPackedType {
		return false, false
	}
	old, found := s.views[v.Ref]
	if !found && !capture {
		return false, true
	}
	if v.Ref == 0 {
		return false, false
	}
	view := heapStaticView{heapRootSigOf(v), v.Type, v.classInstance}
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
	inherited := c.statics
	c.staticCall = call
	for _, arg := range args {
		if !heapScalarKind(arg.Kind) {
			c.statics = nil
			break
		}
	}
	return func() {
		c.staticCall = nil
		if !call.returned || c.statics != inherited {
			c.statics = nil
		}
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
