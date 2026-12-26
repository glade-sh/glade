package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/ir"
)

// The parser writes target op= value as target = target op value, so what leads
// to the target stood there twice. A compound assignment to a list element, or
// to a field behind an expression, evaluates the list, the index and the record
// before the field once and keeps them. The names that end the target are read
// again for the write where a getter stands among them, as they are for ++ and --.
//
// NATIVE TurnCompoundT internal/apextest/testdata/conformance/receiver_then_argument/org.tsv istest 50.0, 62.0, 67.0, 68.0
// NATIVE IncT.ownOfStaticGetter IncT.recordFieldOfTheElementOfAGetter internal/apextest/testdata/conformance/increment_of_a_list_element/org.tsv istest 50.0, 62.0, 67.0, 68.0

// compoundMark is the Value of the binary expression of a compound assignment.
const compoundMark = "="

// compoundParts returns the parts of a compound assignment to an element or to
// a field behind an expression. field is empty for an element.
func compoundParts(e *ir.Expr) (field, operator string, right *ir.Expr) {
	field, isField := strings.CutPrefix(e.Callee, "__assignField:")
	if e.Left == nil || isField && len(e.Args) != 1 || !isField && (e.Operator != "[]=" || len(e.Args) != 2) {
		return "", "", nil
	}
	if !isField {
		field = ""
	}
	if value := &e.Args[len(e.Args)-1]; value.Kind == ir.ExprBinary && value.Value == compoundMark {
		return field, value.Operator, value.Right
	}
	return "", "", nil
}

// evalCompoundOnce carries out a compound assignment whose target is more than
// local variables. It reports false for every other expression.
func (vm *VM) evalCompoundOnce(expr *ir.Expr, result *Result) (Value, bool, error) {
	field, operator, right := compoundParts(expr)
	if right == nil || ofLocals(expr.Left, vm.isLocal) && (field != "" || ofLocals(&expr.Args[0], vm.isLocal)) {
		return Null, false, nil
	}
	value := func() (Value, error) { return vm.eval(*right, result) }
	if field != "" {
		root, path := incrementFieldPath(&ir.Expr{Kind: ir.ExprCall, Callee: "__field:" + field, Left: expr.Left})
		base, err := vm.eval(*root, result)
		if err != nil {
			return Null, true, err
		}
		assigned, err := vm.updateField(base, path, operator, value, result)
		return assigned, true, err
	}
	accessorRuns := vm.accessorRuns
	list, err := vm.eval(*expr.Left, result)
	if err != nil {
		return Null, true, err
	}
	name := exprReceiverName(*expr.Left)
	plain := name != "" && vm.accessorRuns == accessorRuns // The name can be read again without a trace.
	vm.markRootCollectionRefsEscaped(list)
	changes := vm.collectionMutationSeq
	index, err := vm.eval(expr.Args[0], result)
	if err != nil {
		return Null, true, err
	}
	list = vm.upToDate(list, changes)
	current, err := vm.callElement(name, list, "get", []Value{plainNull(index)}, result)
	if err != nil {
		return Null, true, err
	}
	changes = vm.collectionMutationSeq
	held := len(vm.heapPending)
	vm.holdHeapOperand(index, 0)
	assigned, err := vm.rightOfCompound(operator, current, vm.savedHelperOperandBytes(index), value)
	vm.heapPending = vm.heapPending[:held]
	if err != nil {
		return Null, true, err
	}
	if assigned, err = vm.evalBinary(operator, current, assigned, result); err != nil {
		return Null, true, err
	}
	list = vm.upToDate(list, changes)
	if plain && vm.replaced(name, list) {
		name = "" // The variable has another list by now. The kept one is changed.
	}
	args := []Value{plainNull(index), plainNull(assigned)}
	answer, err := vm.callElement(name, list, "set", args, result)
	if err == nil && list.Kind == ValueList {
		return list.Coll.GetList()[int(args[0].Int)], true, nil
	}
	return answer, true, err
}

// updateField carries out base.path op= value for a base that was evaluated
// before. The names before the field are read again for the write when one of
// them is a property with a getter. Otherwise the record read first gets it.
func (vm *VM) updateField(base Value, path []string, operator string, value func() (Value, error), result *Result) (Value, error) {
	holder := func() (Value, error) {
		if len(path) == 1 {
			return base, nil
		}
		return vm.lookupPath(base, path[:len(path)-1])
	}
	accessorRuns := vm.accessorRuns
	receiver, err := holder()
	if err != nil {
		return Null, err
	}
	again := vm.accessorRuns != accessorRuns
	field := path[len(path)-1:]
	current, err := vm.lookupPathFromHop(receiver, field, len(path)-1)
	if err != nil {
		return Null, err
	}
	receiverType := receiver.Static
	if receiverType == "" {
		receiverType = receiver.Type
	}
	if fieldType := vm.fieldPathTargetType(receiverType, field); fieldType != "" {
		current.Static = fieldType
		if current.Kind == ValueNull {
			current.Type = fieldType
		}
	}
	right, err := vm.rightOfCompound(operator, current, 0, value)
	if err != nil {
		return Null, err
	}
	next, err := vm.evalBinary(operator, current, right, result)
	if err != nil {
		return Null, err
	}
	if again {
		if receiver, err = holder(); err != nil {
			return Null, err
		}
	}
	return next, vm.assignPath(receiver, field, next)
}

// rightOfCompound evaluates the right side while the old value, and bytes of
// other operands, count in the heap, as a binary expression does.
func (vm *VM) rightOfCompound(operator string, current Value, bytes int, value func() (Value, error)) (Value, error) {
	bytes += vm.savedHelperOperandBytes(current)
	held := len(vm.heapPending)
	if operator == "+" && current.Kind == ValueString {
		vm.holdHeapOperand(current, 0)
	}
	vm.heapSampleOperandBytes += bytes
	defer func() {
		vm.heapSampleOperandBytes -= bytes
		vm.heapPending = vm.heapPending[:held]
	}()
	return value()
}

// callElement reads or writes an element with the member that brackets stand for.
func (vm *VM) callElement(name string, list Value, member string, args []Value, result *Result) (Value, error) {
	if list.Kind == ValueMap {
		return Null, mapIndexError(list)
	}
	if (vm.heapAccount != nil || vm.limits.heapSampleCount != 0 && vm.heapWindow) && !vm.heapObservedCall(member, list, args) {
		defer vm.suspendHeapAccount()()
	}
	section := vm.heapOpaqueCall(member, list, true, args)
	if section != nil {
		defer vm.closeHeapSection(section)
	}
	if member == "set" {
		if err := vm.numericSlotIndexStore(list, args); err != nil {
			return Null, err
		}
	}
	value, handled, err := vm.callValueMember(name, list, member, args, result)
	vm.heapBoundResult(section, value)
	if err == nil && !handled {
		err = unsupportedCallError(member)
	}
	return value, err
}

// upToDate returns a list with the changes made to it since a count of
// vm.collectionMutationSeq. Its own copy of the elements can be older.
func (vm *VM) upToDate(value Value, since uint64) Value {
	if vm.collectionMutationSeq == since || !mutableCollectionKind(value.Kind) {
		return value
	}
	waiting := map[string]Value{"": value}
	vm.refreshCallerEscapedCollectionAliases(waiting, since)
	now := waiting[""]
	now.Static = value.Static
	return now
}

// replaced tells whether a variable has another value than the one read before.
func (vm *VM) replaced(name string, before Value) bool {
	now, ok := vm.Globals[name]
	if !ok {
		var err error
		if now, err = vm.lookup(name); err != nil {
			return true
		}
	}
	return before.Kind != now.Kind || before.Ref != now.Ref
}

func (vm *VM) isLocal(name string) bool {
	_, ok := vm.Globals[name]
	return ok
}

// ofLocals tells that an expression reads local variables and literals only and
// calls nothing.
func ofLocals(expr *ir.Expr, local func(name string) bool) bool {
	return !walkExpression(expr, func(part *ir.Expr) bool {
		return part.Kind == ir.ExprCall || part.Kind == ir.ExprSOQL || part.Kind == ir.ExprVariable && !local(part.Name)
	})
}

// walkExpression visits an expression and its parts until found reports true.
func walkExpression(expr *ir.Expr, found func(*ir.Expr) bool) bool {
	if found(expr) || expr.Left != nil && walkExpression(expr.Left, found) || expr.Right != nil && walkExpression(expr.Right, found) {
		return true
	}
	for i := range expr.Args {
		if walkExpression(&expr.Args[i], found) {
			return true
		}
	}
	for i := range expr.NamedArgs {
		if walkExpression(&expr.NamedArgs[i].Expr, found) {
			return true
		}
	}
	return false
}

// runsTarget reports a compound assignment with a target or an index that is
// more than reads of variables, fields and elements and sums of them. A bound
// body evaluates these twice, which shows for anything else, so the interpreter
// carries it out.
func (c *binder) runsTarget(e *ir.Expr) bool {
	field, _, right := compoundParts(e)
	return right != nil && (!c.onlyReads(e.Left) || field == "" && !c.onlyReads(&e.Args[0]))
}

func (c *binder) onlyReads(expr *ir.Expr) bool {
	return !walkExpression(expr, func(part *ir.Expr) bool {
		switch part.Kind {
		case ir.ExprLiteral, ir.ExprUnary:
			return false
		case ir.ExprVariable:
			return !c.readsPath(part.Name)
		case ir.ExprBinary:
			return len(part.Operator) != 1 || !strings.Contains("+-*/&|^", part.Operator) // A comparison can call equals.
		case ir.ExprCall:
			if part.Operator == "[]" && part.Left != nil {
				return false
			}
			if name, ok := strings.CutPrefix(part.Callee, "__field:"); ok && part.Left != nil {
				return !c.readsFields(c.declared(part.Left), splitFieldPath(name))
			}
		}
		return true
	})
}

// readsPath tells that a name is a local, a field of this or a static of the
// running class, and no part of it is a property with a getter.
func (c *binder) readsPath(name string) bool {
	root, rest, dotted := strings.Cut(name, ".")
	switch {
	case strings.EqualFold(root, "this"):
		return !dotted || c.readsFields(c.class, strings.Split(rest, "."))
	case !c.peek(root):
		return c.readsFields(c.class, strings.Split(name, "."))
	case !dotted:
		return true
	}
	return c.readsFields(c.declared(&ir.Expr{Kind: ir.ExprVariable, Name: root}), strings.Split(rest, "."))
}

func (c *binder) readsFields(typ string, path []string) bool {
	for _, name := range path {
		if c.vm.isSObjectType(typ) {
			return true
		}
		field, _, ok := c.vm.lookupField(typ, name)
		if !ok {
			field, _, ok = c.vm.lookupStaticFieldForReceiver(typ, name, c.method.Dependency)
		}
		if !ok || field.Getter != nil {
			return false
		}
		typ = field.Type
	}
	return true
}
