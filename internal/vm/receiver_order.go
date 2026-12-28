package vm

import (
	"errors"
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/ir"
)

// The order in which a call and an assignment evaluate their parts:
//
//	receiver.method(argument)   receiver, argument, null check of the receiver
//	target[index] = value       value, target, index
//	target.field = value        value, target
//	target[index] += value      target, index, element, value
//	call().a.b += value         call, a, b, value, a, then b is written
//
// A null on the way to the receiver, the target or the index throws where it is
// read, so before an argument. An Integer that is null in the target of a
// compound assignment throws before the value. The write of a compound
// assignment, ++ and -- reads the names again that the target ends with, joined
// by dots, so a getter among them runs twice. What stands before them, up to the
// last call, index, cast or parenthesis, is evaluated once and kept. The order
// shows only when a part runs code, throws or gives a variable a new value.
// Where no part can, the shorter ways of the evaluator stay.
//
// NATIVE TurnT TurnCompoundT internal/apextest/testdata/conformance/receiver_then_argument/org.tsv istest 50.0, 62.0, 67.0, 68.0
// NATIVE WayT internal/apextest/testdata/conformance/null_on_the_way/org.tsv istest 50.0, 62.0, 67.0, 68.0
// NATIVE TwoT internal/apextest/testdata/conformance/getter_before_a_changed_field/org.tsv istest 50.0, 62.0, 67.0, 68.0
// NATIVE EvalReceiver.cold EvalErrorLocal.receiver EvalErrorStatic.receiver EvalErrorFill.receiver EvalParent.moved internal/apextest/testdata/conformance/receiver_and_argument_order/org.tsv istest 50.0, 62.0, 67.0, 68.0

// receiverByName keeps a receiver across its arguments or a list index.
type receiverByName struct {
	name  string
	value Value
	// A getter ran during the read. Checking for replacement would rerun it.
	getter bool
}

// receiverBeforeArguments reads the receiver of a call by its name, as in
// Type.property.method(argument), where it makes a difference that the receiver
// comes first. It returns nil for every other call.
func (vm *VM) receiverBeforeArguments(callee string, args []ir.Expr) (*receiverByName, error) {
	if len(args) == 1 && !expressionActs(&args[0], vm.isLocal) {
		return nil, nil
	}
	name, member, dotted := cutLastDot(callee)
	if !dotted || name == "" {
		return nil, nil
	}
	root, _, path := strings.Cut(name, ".")
	actual, local := vm.lookupGlobalName(root)
	if local && !path {
		// Only an assignment inside the arguments replaces a local variable.
		if !expressionsAssign(args, name) {
			return nil, nil
		}
		value := vm.Globals[actual]
		if mutableCollectionKind(value.Kind) {
			vm.markRootCollectionRefsEscaped(value)
		}
		return &receiverByName{name: name, value: value}, nil
	}
	if strings.EqualFold(root, "super") {
		return nil, nil
	}
	if !local && vm.receiverIsType(callee, name, root) {
		return nil, nil
	}
	if len(args) > 1 && !expressionsAct(args, vm.isLocal) {
		return nil, nil
	}
	// A field error needs the record behind the field. A record variable,
	// including a static, is an ordinary receiver.
	if strings.EqualFold(member, "addError") {
		if owner, field, dotted := cutLastDot(name); dotted {
			_, _, static := vm.lookupStaticFieldForReceiver(owner, field, vm.currentMethod.Dependency)
			if !static || vm.isLocal(owner) {
				return nil, nil
			}
		}
	}
	// Even a plain static read in the arguments can start a class that
	// replaces this receiver. readReceiver leaves a cold receiver alone.
	return vm.readReceiver(callee, name, len(args), local)
}

// Once a local has been ruled out, a field can still share its class's name.
func (vm *VM) receiverIsType(callee, name, root string) bool {
	if _, builtin := canonicalBuiltinStaticCall(callee); builtin {
		return true
	}
	if _, class := vm.lookupClassRaw(name); !class {
		return false
	}
	if _, _, field := vm.lookupField(vm.codeClass(), root); field {
		return false
	}
	_, _, static := vm.lookupStaticFieldForReceiver(vm.codeClass(), root, vm.currentMethod.Dependency)
	return !static
}

// failureOnTheWay is the exception of a call whose argument threw err without
// running code. A null on the way to the receiver was read before the argument,
// so it goes first. The receiver was not read, as the order did not show.
func (vm *VM) failureOnTheWay(callee string, args int, err error) error {
	var thrown *apexThrowError
	dot := strings.LastIndexByte(callee, '.')
	if dot <= 0 || strings.IndexByte(callee, ':') >= 0 || !errors.As(err, &thrown) || len(thrown.stack) != 0 {
		return err
	}
	name := callee[:dot]
	if strings.IndexByte(name, '.') < 0 || vm.isLocal(name) || vm.readsGetter(name) {
		return err
	}
	root, _, _ := strings.Cut(name, ".")
	local := vm.isLocal(root)
	if !local && vm.receiverIsType(callee, name, root) {
		return err
	}
	if _, wayErr := vm.readReceiver(callee, name, args, local); wayErr != nil {
		return wayErr
	}
	return err
}

// readReceiver reads the receiver called name of a call, or returns nil when the
// name can mean a type.
func (vm *VM) readReceiver(callee, name string, args int, local bool) (*receiverByName, error) {
	// Only a derived field behind a type name asks about the overload.
	// A local root already establishes a runtime receiver.
	var unread []Value
	if this := vm.Globals["this"]; !local && this.Kind == ValueObject && !strings.EqualFold(this.Type, vm.codeClass()) {
		unread = make([]Value, args)
		for i := range unread {
			unread[i] = Null
		}
	}
	if !local && !vm.calleeStartsWithRuntimeReceiver(callee, unread) {
		// A static method of a type with this name comes before a variable.
		if _, isClass := vm.lookupClassRaw(name); isClass {
			return nil, nil
		}
		for _, candidate := range vm.registeredMethodCandidates(callee) {
			if candidate.IsStatic {
				return nil, nil
			}
		}
		if !vm.startedStaticField(name) {
			return nil, nil
		}
	}
	accessorRuns := vm.accessorRuns
	value, err := vm.lookupName(name, true)
	if vm.failedInApex(err, accessorRuns) {
		return nil, err
	}
	if err != nil {
		// A null on the way, or a record without the field, as its query did not
		// ask for it, ends the call before the arguments.
		//
		// NATIVE MisT.queriedNameParentEmpty MisT.queriedNameParentSet internal/apextest/testdata/conformance/write_through_missing_parent/org.tsv istest 50.0, 62.0, 67.0, 68.0
		if isApexException(err, "NullPointerException") || isApexException(err, "SObjectException") && (local || !vm.startsWithTypeName(callee)) {
			return nil, err
		}
		return nil, nil
	}
	if mutableCollectionKind(value.Kind) {
		vm.markRootCollectionRefsEscaped(value)
	}
	return &receiverByName{name: name, value: value, getter: vm.accessorRuns != accessorRuns}, nil
}

// startedStaticField tells whether a path starts at a static variable or
// property, and reading it does not start the static code of its class. When a
// getter stands on the path that code runs in either order.
func (vm *VM) startedStaticField(path string) bool {
	static, started := vm.staticStart(path)
	return static && started
}

// staticStart tells whether a path starts at a static variable or property, and
// whether it can be read without starting its class.
func (vm *VM) staticStart(path string) (static, started bool) {
	parts := strings.Split(path, ".")
	for split := len(parts) - 1; split >= 0; split-- {
		classes := vm.lookupContextClasses()
		if split > 0 {
			classes = []string{strings.Join(parts[:split], ".")}
		}
		for _, class := range classes {
			if field, owner, ok := vm.lookupStaticFieldForReceiver(class, parts[split], vm.currentMethod.Dependency); ok {
				_, started := vm.staticInitState[owner]
				return true, started || field.Getter != nil
			}
		}
	}
	return false, false
}

// replaced tells whether a variable that was read as the receiver has another
// value by now. The call goes to the old one then.
func (vm *VM) replaced(name string, before Value, call bool) bool {
	now, ok := vm.Globals[name]
	if !ok {
		var err error
		if now, err = vm.lookupName(name, call); err != nil {
			return true
		}
	}
	switch {
	case before.Kind != now.Kind || before.Ref != now.Ref:
		return true
	case before.Ref != 0 || before.Kind == ValueNull:
		return false
	case before.Kind == ValueString:
		return before.Text != now.Text
	}
	return !before.Equal(now)
}

// nameAfter checks a variable for replacement. Only the original read can
// tell us that checking it would run a getter a second time.
func (vm *VM) nameAfter(name string, receiver Value, getter bool) string {
	if name == "" || getter || !vm.replaced(name, receiver, false) {
		return name
	}
	return ""
}

// upToDate returns a list, set or map with the changes made to it since a count
// of vm.collectionMutationSeq. Its own copy of the elements can be older.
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

// expressionsAct tells whether evaluating one of the expressions can run code,
// throw or give a variable a new value. A literal and a local variable can not.
// local tells which names are plain local variables.
func expressionsAct(exprs []ir.Expr, local func(name string) bool) bool {
	for i := range exprs {
		if expressionActs(&exprs[i], local) {
			return true
		}
	}
	return false
}

func expressionActs(expr *ir.Expr, local func(name string) bool) bool {
	return expr.Kind != ir.ExprLiteral && (expr.Kind != ir.ExprVariable || !local(expr.Name))
}

// ofLocals tells that an expression reads local variables and literals only and
// calls nothing. It can be evaluated once more without a trace.
func ofLocals(expr *ir.Expr, local func(name string) bool) bool {
	return !walkExpression(expr, func(part *ir.Expr) bool {
		return part.Kind == ir.ExprCall || part.Kind == ir.ExprSOQL || part.Kind == ir.ExprVariable && !local(part.Name)
	})
}

func (vm *VM) isLocal(name string) bool {
	_, ok := vm.lookupGlobalName(name)
	return ok
}

// callsVariable tells that a call which could be one of a platform class goes to
// a variable of that name.
func (vm *VM) callsVariable(callee string, args int) bool {
	root, _, dotted := strings.Cut(callee, ".")
	return dotted && (vm.isLocal(root) || vm.boundCallee(callee, args) != callee)
}

func (vm *VM) expressionsRun(exprs []ir.Expr) bool {
	return expressionsRun(exprs, vm.readsGetter, vm.callsVariable)
}

// expressionsRun detects calls, assignments and property reads.
func expressionsRun(exprs []ir.Expr, namesGetter func(path string) bool, callsVariable func(callee string, args int) bool) bool {
	return walkExpressions(exprs, func(expr *ir.Expr) bool {
		switch expr.Kind {
		case ir.ExprVariable:
			return namesGetter(expr.Name)
		case ir.ExprSOQL:
			return true
		case ir.ExprCall:
			if expr.Operator == "[]" {
				return false // Reading an element runs nothing by itself.
			}
			name, field := strings.CutPrefix(expr.Callee, "__field:")
			if !field {
				name, field = strings.CutPrefix(expr.Callee, "__safe_field:")
			}
			if field {
				return namesGetter("this." + name) // A field of the value before it, never a local.
			}
			if strings.HasPrefix(expr.Callee, "__") && !strings.HasPrefix(expr.Callee, "__safe_call:") {
				return assignsVariable(expr) || strings.HasPrefix(expr.Callee, "__assignField:")
			}
			canonical, builtin := canonicalBuiltinStaticCall(expr.Callee)
			return !builtin || !inertPlatformCall(canonical) || callsVariable(expr.Callee, len(expr.Args))
		}
		return false
	})
}

// expressionsAssign tells whether one of the expressions contains an assignment
// to a local variable.
func expressionsAssign(exprs []ir.Expr, local string) bool {
	return walkExpressions(exprs, func(expr *ir.Expr) bool {
		if expr.Kind != ir.ExprCall || !assignsVariable(expr) {
			return false
		}
		target := strings.TrimPrefix(expr.Callee, "__assign:")
		if expr.Left != nil {
			target = expr.Left.Name
		}
		return strings.EqualFold(target, local)
	})
}

// inertPlatformCall tells that a platform static gives the same answer when it
// is called again, and runs nothing. A query counts, DML runs triggers.
func inertPlatformCall(canonical string) bool {
	root, _, _ := strings.Cut(canonical, ".")
	_, scalar := boundPlatformRoots[root]
	_, member := boundPlatformMembers[canonical]
	return (scalar || member || root == "Limits" || root == "UserInfo") && canonical != "Math.random" && root != "JSON"
}

func assignsVariable(expr *ir.Expr) bool {
	return strings.HasPrefix(expr.Callee, "__assign:") || strings.HasPrefix(expr.Callee, "__prefix:") || strings.HasPrefix(expr.Callee, "__postfix:")
}

// walkExpressions visits the expressions and their parts until found reports
// true.
func walkExpressions(exprs []ir.Expr, found func(*ir.Expr) bool) bool {
	for i := range exprs {
		if walkExpression(&exprs[i], found) {
			return true
		}
	}
	return false
}

func walkExpression(expr *ir.Expr, found func(*ir.Expr) bool) bool {
	if found(expr) || expr.Left != nil && walkExpression(expr.Left, found) || expr.Right != nil && walkExpression(expr.Right, found) ||
		walkExpressions(expr.Args, found) {
		return true
	}
	for i := range expr.NamedArgs {
		if walkExpression(&expr.NamedArgs[i].Expr, found) {
			return true
		}
	}
	return false
}

// readsGetter is a conservative prediction for an unread path. A local at
// its start is no getter. After a read use the change in accessorRuns.
func (vm *VM) readsGetter(path string) bool {
	root, rest, dotted := strings.Cut(path, ".")
	return dotted && vm.namesGetter(rest) || !vm.isLocal(root) && vm.hasGetterNamed(root)
}

// namesGetter tells whether a part of a path has the name of a property with a
// getter in any class.
func (vm *VM) namesGetter(path string) bool {
	for more := true; more; {
		var part string
		part, path, more = strings.Cut(path, ".")
		if vm.hasGetterNamed(part) {
			return true
		}
	}
	return false
}

// compoundMark is the Value of the operation that the compiler writes for
// target op= right behind an expression: target = target op right.
const compoundMark = "="

// consumedCompoundMark marks a compound list write whose result is read.
const consumedCompoundMark = "=read"

// compoundAssignment returns the operator and the right side of target op= right.
func compoundAssignment(value *ir.Expr) (operator string, right *ir.Expr) {
	if value.Kind != ir.ExprBinary || value.Value != compoundMark && value.Value != consumedCompoundMark {
		return "", nil
	}
	return value.Operator, value.Right
}

func (vm *VM) directHeapReading(expr *ir.Expr) bool {
	if expr.Kind != ir.ExprCall || expr.Left != nil || len(expr.Args) != 0 {
		return false
	}
	callee, _ := canonicalBuiltinStaticCall(expr.Callee)
	if callee != "Limits.getHeapSize" {
		return false
	}
	root, _, _ := strings.Cut(expr.Callee, ".")
	return !vm.isLocal(root) && !vm.calleeStartsWithRuntimeReceiver(expr.Callee, nil)
}

// After a saved test declares an Integer from a heap reading, that local
// counts in the next reading. A direct assignment samples before evaluating
// the index. A compound addition holds the old element and its slot.
//
// NATIVE EvalSlot.assign EvalSlot.compound internal/apextest/testdata/conformance/receiver_and_argument_order/org.tsv:178-193 istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) samplesListSlot(left, index, value *ir.Expr) bool {
	entry := vm.testExecutionEntry
	if entry == nil || entry.heapSampleLocal == "" || len(vm.callStack) != entry.depth ||
		vm.Globals[entry.heapSampleLocal].Kind != ValueInt || left.Kind != ir.ExprVariable ||
		index.Kind != ir.ExprLiteral || !vm.directHeapReading(value) {
		return false
	}
	local, ok := vm.lookupGlobalName(left.Name)
	list := vm.Globals[local]
	return ok && list.Kind == ValueList && isIntegerList(list)
}

// evalIndexedWrite keeps the list and index across the right operand of
// a compound assignment. A plain assignment evaluates the value first.
func (vm *VM) evalIndexedWrite(e *ir.Expr, result *Result) (Value, error) {
	left, args := e.Left, e.Args
	last := &args[1]
	compound, right := compoundAssignment(last)
	var value func() (Value, error)
	var assigned Value
	var err error
	if right != nil {
		value = func() (Value, error) { return vm.eval(*right, result) }
	} else {
		// Preserve the index charge outside the recorded entry-local sample.
		held, pending := 0, len(vm.heapPending)
		entry := vm.testExecutionEntry
		if (vm.inHeapOperandHelper() || entry != nil && len(vm.callStack) == entry.depth) &&
			vm.mayRunApex(last) && ofLocals(&args[0], vm.isLocal) && !vm.samplesListSlot(left, &args[0], last) {
			if index, err := vm.eval(args[0], result); err == nil {
				held = vm.savedHelperOperandBytes(index)
				vm.holdHeapOperand(index, 0)
			}
		}
		assigned, err = vm.evalExpression(*last, evalOptions{heapOperandBytes: held}, result)
		vm.heapPending = vm.heapPending[:pending]
		if err != nil {
			return Null, err
		}
	}
	accessorRuns := vm.accessorRuns
	target, err := vm.eval(*left, result)
	if err != nil {
		return Null, err
	}
	name := exprReceiverName(*left)
	getter := vm.accessorRuns != accessorRuns
	// The index runs after the list was read, and so does the value of a
	// compound assignment.
	changing := vm.expressionsRun(args[:1]) || right != nil && vm.expressionsRun([]ir.Expr{*right})
	if changing && mutableCollectionKind(target.Kind) {
		vm.markRootCollectionRefsEscaped(target)
	}
	changes := vm.collectionMutationSeq
	index, err := vm.eval(args[0], result)
	if err != nil {
		return Null, err
	}
	if changing {
		target = vm.upToDate(target, changes)
	}
	if right != nil {
		sample := compound == "+" && vm.samplesListSlot(left, &args[0], right)
		list := receiverByName{name: name, value: target, getter: getter}
		return vm.updateListElement(list, index, changing, sample, compound, last.Value == consumedCompoundMark, value, result)
	}
	if changing {
		name = vm.nameAfter(name, target, getter)
	}
	return vm.storeListElement(target, index, name, assigned, result)
}

// updateListElement carries out list[index] op= value for a list and an index
// that were evaluated before. value runs after the element was read, and not at
// all when there is no such element. The result goes into that list, also when
// value gave the variable another one. changing tells that value can
// do that or change the list. The caller marks the list with
// markRootCollectionRefsEscaped then.
func (vm *VM) updateListElement(target receiverByName, index Value, changing, sample bool, operator string, consumed bool, value func() (Value, error), result *Result) (Value, error) {
	list, name := target.value, target.name
	if index.Kind == ValueNull && list.Kind == ValueList {
		// NATIVE IncT.nullIndex internal/apextest/testdata/conformance/increment_of_a_list_element/org.tsv istest 50.0, 62.0, 67.0, 68.0
		return Null, newExceptionError("System.ListException", "Null list index")
	}
	current, err := vm.callElement(name, list, "get", []Value{plainNull(index)}, result)
	if err != nil {
		return Null, err
	}
	if current.Kind == ValueNull && (isNullInteger(current) || isIntegerList(list)) {
		return Null, newNullDereferenceError("compound assignment")
	}
	changes := vm.collectionMutationSeq
	held := len(vm.heapPending)
	if sample {
		vm.holdHeapOperand(current, heapSlotSize)
	} else {
		vm.holdHeapOperand(index, 0)
	}
	right, err := vm.rightOfCompound(operator, current, vm.savedHelperOperandBytes(index), value)
	vm.heapPending = vm.heapPending[:held]
	if err != nil {
		return Null, err
	}
	next, err := vm.compoundElementValue(operator, current, right, consumed, result)
	if err != nil {
		return Null, err
	}
	if changing {
		list = vm.upToDate(list, changes)
		name = vm.nameAfter(name, list, target.getter)
	}
	return vm.storeListElement(list, index, name, next, result)
}

// Reading a list write faults after the operands run and before the store.
// NATIVE readDate readDatetime readTime readNumber readString internal/apextest/testdata/conformance/expression_scopes/org.tsv:6-29 anonymous 50.0, 62.0, 67.0, 68.0
// NATIVE ResultIntegerCompound internal/apextest/testdata/conformance/collection_views_last/org.tsv:554-561 istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) compoundElementValue(operator string, current, right Value, consumed bool, result *Result) (Value, error) {
	if consumed && operator == "+" && current.Kind == ValueObject && right.Kind == ValueInt {
		switch current.Type {
		case "Date", "Datetime", "Time":
			return Null, consumedListElementIncrementFault()
		}
	}
	next, err := vm.evalBinary(operator, current, right, result)
	if err == nil && consumed && (isNumeric(next) || operator == "+" && next.Kind == ValueString) {
		return Null, consumedListElementIncrementFault()
	}
	return next, err
}

// storeListElement carries out list[index] = value and returns the element.
func (vm *VM) storeListElement(list, index Value, name string, value Value, result *Result) (Value, error) {
	args := []Value{plainNull(index), plainNull(value)}
	answer, err := vm.callElement(name, list, "set", args, result)
	if err == nil && list.Kind == ValueList {
		return indexedAssignmentResult(list, args), nil
	}
	return answer, err
}

// callElement reads or writes an element with the member that brackets stand for.
func (vm *VM) callElement(name string, list Value, member string, args []Value, result *Result) (Value, error) {
	if list.Kind == ValueMap {
		listType := list.Static
		if listType == "" {
			listType = list.Type
		}
		return Null, fmt.Errorf("Expression must be a list type: %s", listType)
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

// updateField carries out base.path op= value for a base that was evaluated
// before. value runs after the field was read. The names before the field are
// read again for the write.
func (vm *VM) updateField(base Value, path []string, operator string, value func() (Value, error), result *Result) (Value, error) {
	holder := func() (Value, error) {
		if len(path) == 1 {
			return base, nil
		}
		return vm.lookupPath(base, path[:len(path)-1])
	}
	receiver, err := holder()
	if err != nil {
		return Null, err
	}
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
	if isNullInteger(current) {
		return Null, newNullDereferenceError("compound assignment")
	}
	right, err := vm.rightOfCompound(operator, current, 0, value)
	if err != nil {
		return Null, err
	}
	next, err := vm.evalBinary(operator, current, right, result)
	if err != nil {
		return Null, err
	}
	if receiver, err = holder(); err != nil {
		return Null, err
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

func isNullInteger(value Value) bool {
	return value.Kind == ValueNull && (strings.EqualFold(value.Type, "Integer") || strings.EqualFold(value.Static, "Integer"))
}

func isIntegerList(list Value) bool {
	element, ok := collectionElementType(valueTypeName(list))
	return ok && strings.EqualFold(element, "Integer")
}
