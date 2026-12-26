package vm

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"unicode"
	"unicode/utf8"
	"unsafe"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"

	"github.com/glade-sh/glade/internal/ir"
)

type incrementResultMode uint8

const (
	incrementResultConsumed incrementResultMode = iota
	incrementResultDiscarded
)

type evalOptions struct {
	// Only the expression supplying the iterable sees the loop element type.
	// Its arguments, receivers and called Apex methods evaluate values.
	iterationType    string
	paymentContextOp ir.Op
	mapEntryOwner    *heapMapLiteral
	heapOperandBytes int
	incrementResult  incrementResultMode
}

func (vm *VM) eval(expr ir.Expr, result *Result) (Value, error) {
	return vm.evalExpression(expr, evalOptions{}, result)
}

func (vm *VM) evalExpression(expr ir.Expr, opts evalOptions, result *Result) (Value, error) {
	if opts.heapOperandBytes != 0 {
		vm.heapSampleOperandBytes += opts.heapOperandBytes
		defer func() { vm.heapSampleOperandBytes -= opts.heapOperandBytes }()
	}
	vm.heapEvalSeq++
	if (vm.heapAccount != nil || vm.limits.heapSampleCount != 0 && vm.heapWindow) && (expr.Kind == ir.ExprSOQL || expr.Kind == ir.ExprCall &&
		strings.HasPrefix(expr.Callee, "__") && !vm.heapIncrementExpr(expr) && !heapTransparentIntrinsic(expr)) {
		defer vm.suspendHeapAccount()()
	}
	if expr.Pos > 0 && expr.Kind == ir.ExprCall &&
		!strings.HasPrefix(expr.Callee, "__field:") && !strings.HasPrefix(expr.Callee, "__safe_field:") {
		// Name the call token for the frame the callee pushes. Arguments and
		// receivers evaluate first and restore this value as they return.
		previous := vm.callPos
		vm.callPos = expr.Pos
		value, err := vm.evalExpr(expr, opts, result)
		if err != nil && vm.toolingExecuteAnonymous {
			var fault *systemMethodFault
			if errors.As(err, &fault) && fault.callLine == 0 {
				fault.callLine = vm.currentCallLine()
			}
		}
		vm.callPos = previous
		if mutableCollectionKind(value.Kind) {
			vm.adoptCollection(&value)
		}
		if value.Kind == ValueObject && value.datetimeWeekTerm == 0 && value.Type == "Datetime" {
			value = vm.stampDatetimeWeekTerm(value)
		}
		return value, err
	}
	value, err := vm.evalExpr(expr, opts, result)
	if mutableCollectionKind(value.Kind) {
		vm.adoptCollection(&value)
	}
	if value.Kind == ValueObject && value.datetimeWeekTerm == 0 && value.Type == "Datetime" {
		value = vm.stampDatetimeWeekTerm(value)
	}
	return value, err
}

// stampDatetimeWeekTerm records the construction-time locale term in a Datetime
// the first time an expression yields it.
func (vm *VM) stampDatetimeWeekTerm(value Value) Value {
	if value.Type != "Datetime" || value.projectClass || value.classInstance {
		return value
	}
	value.datetimeWeekTerm = uint8(calendarWeekTerm(vm.currentUserInfoField("LocaleSidKey", "en_US")))
	return value
}

func (vm *VM) evalExpr(expr ir.Expr, opts evalOptions, result *Result) (Value, error) {
	switch expr.Kind {
	case ir.ExprLiteral:
		return parseLiteral(expr.Value)
	case ir.ExprVariable:
		return vm.lookup(expr.Name)
	case ir.ExprUnary:
		if expr.Left == nil {
			return Null, fmt.Errorf("unary expression %q missing operand", expr.Operator)
		}
		value, err := vm.eval(*expr.Left, result)
		if err != nil {
			return Null, err
		}
		if handled, err := numericSlotUnary(expr.Operator, value); handled {
			return Null, err
		}
		return evalUnary(expr.Operator, value)
	case ir.ExprBinary:
		if expr.Left == nil || expr.Right == nil {
			return Null, fmt.Errorf("binary expression %q missing operand", expr.Operator)
		}
		left, err := vm.eval(*expr.Left, result)
		if err != nil {
			return Null, err
		}
		if expr.Operator == "instanceof" {
			if brokenDecimal(left) {
				return Null, incrementPlatformFault(-1542390046)
			}
			return vm.evalInstanceOfChecked(left, expr.Right.Name)
		}
		// Native Boolean operators dereference the left operand before
		// deciding whether to evaluate the right operand.
		if (expr.Operator == "&&" || expr.Operator == "||") && left.Kind == ValueNull {
			return Null, newNullDereferenceError("Boolean operand")
		}
		if expr.Operator == "&&" && left.Kind == ValueBool && !left.Bool {
			return Bool(false), nil
		}
		if expr.Operator == "||" && left.Kind == ValueBool && left.Bool {
			return Bool(true), nil
		}
		if vm.coverage != nil && expr.Right.StartPos > 0 {
			vm.coverOperand(expr.Right.StartPos)
		}
		// Short-circuit operators consume their left operand before the right
		// side executes. Eager operators still hold it when the right side samples.
		var pending int
		if expr.Operator != "&&" && expr.Operator != "||" && expr.Right.Kind != ir.ExprLiteral {
			pending = vm.savedHelperOperandBytes(left)
		}
		held := len(vm.heapPending)
		if expr.Operator == "+" && left.Kind == ValueString && expr.Right.Kind != ir.ExprLiteral {
			vm.holdHeapOperand(left, 0)
		}
		right, err := vm.evalExpression(*expr.Right, evalOptions{heapOperandBytes: pending}, result)
		vm.heapPending = vm.heapPending[:held]
		if err != nil {
			return Null, err
		}
		return vm.evalBinary(expr.Operator, left, right, result)
	case ir.ExprCall:
		if expr.Left != nil && expr.Left.Kind == ir.ExprCall && strings.HasSuffix(expr.Left.Callee, ".getDescribe") {
			if value, handled, err := vm.evalFieldDescribeScalarChain(&expr, result); handled {
				return value, err
			}
			if value, handled, err := vm.evalSObjectDescribeScalarChain(&expr, result); handled {
				return value, err
			}
		}
		if value, handled, err := vm.evalLocalListCall(expr, result); handled {
			return value, err
		}
		if value, handled, err := vm.evalCompoundOnce(&expr, result); handled {
			return value, err
		}
		if strings.HasPrefix(expr.Callee, "__assign:") {
			if len(expr.Args) != 1 {
				return Null, fmt.Errorf("assignment expression requires 1 operand")
			}
			target := strings.TrimPrefix(expr.Callee, "__assign:")
			value, err := vm.evalForAssignment(target, expr.Args[0], result)
			if err != nil {
				return Null, err
			}
			if err := vm.assign(target, value); err != nil {
				return Null, err
			}
			return value, nil
		}
		if strings.HasPrefix(expr.Callee, "__assignField:") {
			if expr.Left == nil || len(expr.Args) != 1 {
				return Null, fmt.Errorf("field assignment expression requires receiver and value")
			}
			receiver, err := vm.eval(*expr.Left, result)
			if err != nil {
				return Null, err
			}
			field := strings.TrimPrefix(expr.Callee, "__assignField:")
			value, err := vm.eval(expr.Args[0], result)
			if err != nil {
				return Null, err
			}
			if err := vm.assignPath(receiver, []string{field}, value); err != nil {
				return Null, err
			}
			return value, nil
		}
		if strings.HasPrefix(expr.Callee, "__prefix:") || strings.HasPrefix(expr.Callee, "__postfix:") {
			return vm.evalIncrementExpression(expr, opts.incrementResult, result)
		}
		if strings.HasPrefix(expr.Callee, "__cast:") {
			if len(expr.Args) != 1 {
				return Null, fmt.Errorf("cast expression requires 1 operand")
			}
			value, err := vm.eval(expr.Args[0], result)
			if err != nil {
				return Null, err
			}
			typeName := strings.TrimPrefix(expr.Callee, "__cast:")
			return vm.coerceCastOf(&expr.Args[0], typeName, value, expr.CastQueryOperand)
		}
		if expr.Callee == "__ternary" {
			if len(expr.Args) != 3 {
				return Null, fmt.Errorf("ternary expression requires 3 operands")
			}
			condition, err := vm.eval(expr.Args[0], result)
			if err != nil {
				return Null, err
			}
			conditionValue, err := apexConditionBool(condition, "ternary condition")
			if err != nil {
				return Null, err
			}
			selected, other := expr.Args[2], expr.Args[1]
			if conditionValue {
				selected, other = other, selected
			}
			if vm.coverage != nil {
				vm.coverOperand(selected.StartPos)
			}
			value, err := vm.eval(selected, result)
			if err != nil {
				return Null, err
			}
			return vm.typedNullTernaryResult(expr, selected, other, value), nil
		}
		if expr.Callee == "__coalesce" {
			if len(expr.Args) != 2 {
				return Null, fmt.Errorf("null coalescing expression requires 2 operands")
			}
			left, err := vm.eval(expr.Args[0], result)
			if err != nil {
				return Null, err
			}
			emptyInlineQuery := expr.Args[0].Kind == ir.ExprSOQL && left.Kind == ValueList && len(left.Coll.GetList()) == 0
			if left.Kind != ValueNull && !emptyInlineQuery {
				return left, nil
			}
			if vm.coverage != nil {
				vm.coverOperand(expr.Args[1].StartPos)
			}
			return vm.eval(expr.Args[1], result)
		}
		if expr.Callee == "__mapEntry" {
			if len(expr.Args) != 2 {
				return Null, fmt.Errorf("map entry requires key and value")
			}
			key, err := vm.eval(expr.Args[0], result)
			if err != nil {
				return Null, err
			}
			// Only the constructor evaluating this entry can own its pending key.
			if opts.mapEntryOwner != nil {
				opts.mapEntryOwner.key = key
			}
			value, err := vm.eval(expr.Args[1], result)
			if opts.mapEntryOwner != nil {
				opts.mapEntryOwner.key = Null
			}
			if err != nil {
				return Null, err
			}
			entry := Object("__mapEntry")
			entry.Fields["__key"] = key
			entry.Fields["__value"] = value
			return entry, nil
		}
		if strings.HasPrefix(expr.Callee, "__newArray:") {
			if len(expr.Args) != 1 {
				return Null, fmt.Errorf("array allocation requires size")
			}
			size, err := vm.eval(expr.Args[0], result)
			if err != nil {
				return Null, err
			}
			typeName := strings.TrimPrefix(expr.Callee, "__newArray:")
			return vm.constructArrayValue(typeName, size)
		}
		if strings.HasPrefix(expr.Callee, "__field:") || strings.HasPrefix(expr.Callee, "__safe_field:") {
			if expr.Left == nil {
				return Null, fmt.Errorf("field access requires receiver")
			}
			receiver, err := vm.eval(*expr.Left, result)
			if err != nil {
				return Null, err
			}
			fieldName := strings.TrimPrefix(strings.TrimPrefix(expr.Callee, "__safe_field:"), "__field:")
			// Apex's safe navigation operator treats an empty immediate inline
			// SOQL receiver as null, while ordinary singleton reads still throw.
			if strings.HasPrefix(expr.Callee, "__safe_field:") && expr.Left.Kind == ir.ExprSOQL && receiver.Kind == ValueList && len(receiver.Coll.GetList()) == 0 {
				elementType, _ := collectionElementType(receiver.Type)
				receiver = typedNull(elementType)
			}
			receiverType := receiver.Static
			if receiverType == "" {
				receiverType = receiver.Type
			}
			// Native provenance R009-R013/R020-R021 and R024-R027 retain
			// the final declared field type for ordinary and safe reads, including null.
			fieldType := vm.fieldPathTargetType(receiverType, splitFieldPath(fieldName))
			if isSafeNavigationNull(receiver) {
				if fieldType != "" {
					return safeNavigationNullOfType(fieldType), nil
				}
				return receiver, nil
			}
			if strings.HasPrefix(expr.Callee, "__safe_field:") {
				// Apex Developer Guide, Safe Navigation Operator (p46): an
				// empty immediate SOQL query followed by ?.field yields null.
				// Stored lists and ordinary singleton reads keep their rules.
				emptyInlineQuery := expr.Left.Kind == ir.ExprSOQL && receiver.Kind == ValueList && len(receiver.Coll.GetList()) == 0
				if emptyInlineQuery {
					if elementType, ok := collectionElementType(receiverType); ok {
						fieldType = vm.fieldPathTargetType(elementType, splitFieldPath(fieldName))
					}
				}
				if receiver.Kind == ValueNull || emptyInlineQuery {
					if fieldType != "" {
						return safeNavigationNullOfType(fieldType), nil
					}
					return safeNavigationNull(), nil
				}
			}
			// Native shapemisc_capture c17: a field read through an earlier
			// field access counts as a chained read, like "holder.member.field".
			hops := 0
			if expr.Left.Kind == ir.ExprCall && (strings.HasPrefix(expr.Left.Callee, "__field:") || strings.HasPrefix(expr.Left.Callee, "__safe_field:")) {
				hops = 1
			}
			value, err := vm.lookupPathFromHop(receiver, splitFieldPath(fieldName), hops)
			if err == nil && fieldType != "" {
				value.Static = fieldType
				if value.Kind == ValueNull {
					value.Type = fieldType
				}
			}
			return value, err
		}
		var receiver Value
		hasReceiver := expr.Left != nil
		receiverResolved := false
		fieldAddError := ""
		fieldAddErrorReceiver := ""
		callee := expr.Callee
		queryLocatorCallee := ""
		if !hasReceiver {
			callee = vm.boundCallee(callee)
		} else {
			if receiverName := exprReceiverName(*expr.Left); receiverName != "" {
				member := strings.TrimPrefix(expr.Callee, "__safe_call:")
				staticCallee := receiverName + "." + member
				if canonical, ok := canonicalBuiltinStaticCall(staticCallee); ok {
					hasReceiver = false
					callee = canonical
					if strings.EqualFold(canonical, "Database.getQueryLocator") {
						queryLocatorCallee = staticCallee
					}
				} else if vm.staticReceiverName(receiverName, member) && !vm.hasRuntimeReceiver(receiverName) {
					hasReceiver = false
					callee = receiverName + "." + member
				} else if typeName, fieldName, ok := splitDottedTypeMember(receiverName); ok {
					if value, ok := builtinStaticField(typeName, fieldName); ok {
						receiver = value
						receiverResolved = true
					}
				}
			}
		}
		if hasReceiver && !receiverResolved && strings.EqualFold(callee, "addError") && expr.Left.Kind == ir.ExprCall && expr.Left.Left != nil && strings.HasPrefix(expr.Left.Callee, "__field:") {
			var err error
			receiver, err = vm.eval(*expr.Left.Left, result)
			if err != nil {
				return Null, err
			}
			receiverResolved = true
			fieldAddError = strings.TrimPrefix(expr.Left.Callee, "__field:")
			fieldAddErrorReceiver = exprReceiverName(*expr.Left.Left)
		}
		if hasReceiver && !receiverResolved {
			var err error
			if expr.Left.Kind == ir.ExprSOQL {
				receiver, err = vm.executeSOQLWithOptions(expr.Left.Value, result, soqlExecutionOptions{queryRoute: soqlInlineQuery, denialDetails: true})
				if err != nil {
					receiver, err = vm.namedApexReferenceStaticQuery(expr.Left.Value, err)
				}
			} else {
				receiver, err = vm.eval(*expr.Left, result)
			}
			if err != nil {
				return Null, err
			}
			if receiver.classInstance || receiver.Kind == ValueObject && expr.Left.Kind == ir.ExprCall && (expr.Left.Callee == "__ternary" || expr.Left.Callee == "__coalesce") {
				// member_receiver_ternary: the whole expression has one type,
				// whichever branch gave the object.
				if typ := vm.receiverType(expr.Left); typ != "" && typ != "null" {
					receiver.Static = typ
				}
			}
		}
		if hasReceiver && expr.Operator == "[]" && receiver.Kind == ValueMap {
			receiverType := receiver.Static
			if receiverType == "" {
				receiverType = receiver.Type
			}
			return Null, fmt.Errorf("Expression must be a list type: %s", receiverType)
		}
		if hasReceiver {
			if strings.HasPrefix(callee, "__safe_call:") {
				if receiver.Kind == ValueNull {
					return vm.safeNavigationNullForExpression(expr), nil
				}
				if receiver.Kind == ValueObject && platformScalarObject(receiver.Type) {
					if raw, ok := receiver.Fields["value"]; ok && raw.Kind == ValueNull {
						return safeNavigationNullOfType(receiver.Type), nil
					}
				}
				callee = strings.TrimPrefix(callee, "__safe_call:")
			} else if isSafeNavigationNull(receiver) {
				return receiver, nil
			}
		}
		if queryLocatorCallee == "" && !hasReceiver {
			if canonical, ok := canonicalBuiltinStaticCall(callee); ok && strings.EqualFold(canonical, "Database.getQueryLocator") {
				queryLocatorCallee = callee
				callee = canonical
			}
		}
		inlineQueryLocator := queryLocatorCallee != "" && vm.shouldUseBuiltinStaticPrecedence(queryLocatorCallee, callee) && len(expr.Args) > 0 && expr.Args[0].Kind == ir.ExprSOQL
		boundSeeds := vm.hb.seeds
		args := make([]Value, 0, len(expr.Args))
		var literal *heapMapLiteral
		if len(expr.Args) != 0 && expr.Args[0].Callee == "__mapEntry" && strings.HasPrefix(callee, "newlit:") &&
			isMapType(strings.TrimPrefix(callee, "newlit:")) && vm.hasNativeSavedHostedHeapSizes() {
			literal = &heapMapLiteral{outer: vm.heapMapLiteral}
			vm.heapMapLiteral = literal
			defer func() { vm.heapMapLiteral = literal.outer }()
		}
		var pending int
		held := len(vm.heapPending)
		collection := strings.HasPrefix(callee, "newlit:") && literal == nil && len(expr.Args) != 0
		if collection {
			vm.holdHeapOperand(Null, heapHandleSize)
		}
		for i, arg := range expr.Args {
			value := String(arg.Value)
			var err error
			if arg.Callee == "__postfix:++" && strings.HasPrefix(callee, "newlit:") && collectionBase(callee[len("newlit:"):]) == "List" {
				element, _ := collectionElementType(strings.TrimPrefix(callee, "newlit:"))
				value, err = vm.evalForType(arg, element, "", result)
			} else if !inlineQueryLocator || i != 0 {
				value, err = vm.evalExpression(arg, evalOptions{mapEntryOwner: literal, heapOperandBytes: pending}, result)
			}
			if err != nil {
				vm.heapPending = vm.heapPending[:held]
				return Null, err
			}
			args = append(args, plainNull(value))
			if i+1 < len(expr.Args) && opts.mapEntryOwner == nil && literal == nil {
				if collection {
					vm.holdHeapOperand(value, heapSlotSize)
				} else {
					vm.holdHeapOperand(value, 0)
				}
			}
			// Collection literal elements are accounted for by the literal itself.
			if i+1 < len(expr.Args) && opts.mapEntryOwner == nil && !strings.HasPrefix(callee, "newlit:") {
				pending += vm.savedHelperOperandBytes(value)
			}
			if literal != nil {
				literal.entries = args
			}
		}
		vm.heapPending = vm.heapPending[:held]
		if len(args) != 0 {
			vm.callSite = callSite{args: expr.Args, first: &args[0]}
		}
		var namedArgs map[string]Value
		if len(expr.NamedArgs) != 0 {
			namedArgs = make(map[string]Value, len(expr.NamedArgs))
		}
		namedArgOrder := make([]string, 0, len(expr.NamedArgs))
		for _, arg := range expr.NamedArgs {
			value, err := vm.eval(arg.Expr, result)
			if err != nil {
				return Null, err
			}
			namedArgs[arg.Name] = plainNull(value)
			namedArgOrder = append(namedArgOrder, arg.Name)
		}
		// Evaluate arguments (including heap samples) in the caller's window.
		// Opaque host dispatch can mutate backing storage without slot writes.
		if (vm.heapAccount != nil || vm.limits.heapSampleCount != 0 && vm.heapWindow) && !vm.heapObservedCall(callee, receiver, args) {
			if !strings.HasPrefix(callee, "new:") && !strings.HasPrefix(callee, "newlit:") && vm.heapApexCallee(callee, receiver, hasReceiver) {
				defer vm.suspendHeapAccountForApexCall()()
			} else {
				defer vm.suspendHeapAccount()()
			}
		}
		section := vm.heapOpaqueCall(callee, receiver, hasReceiver, args)
		if section != nil {
			defer vm.closeHeapSection(section)
		}
		if hasReceiver {
			receiverName := exprReceiverName(*expr.Left)
			if fieldAddError != "" {
				value, handled, err := vm.callSObjectFieldValueAddError(&receiver, fieldAddError, args)
				if handled || err != nil {
					if err == nil && fieldAddErrorReceiver != "" {
						if err := vm.storeReceiver(fieldAddErrorReceiver, receiver); err != nil {
							return Null, err
						}
					}
					return value, err
				}
				value, err = vm.lookupPath(receiver, splitFieldPath(fieldAddError))
				if err != nil {
					return Null, err
				}
				receiver = value
			}
			if strings.EqualFold(callee, "values") || strings.EqualFold(callee, "valueOf") {
				if value, handled, err := vm.callEnumStaticMember(receiverName, callee, args); handled || err != nil {
					return value, err
				}
			}
			if expr.Operator == "[]=" {
				if err := vm.numericSlotIndexStore(receiver, args); err != nil {
					return Null, err
				}
			}
			value, handled, err := vm.callValueMember(receiverName, receiver, callee, args, result)
			vm.heapBoundResult(section, value)
			if vm.hb.seeds != boundSeeds && mutableCollectionKind(receiver.Kind) {
				vm.heapBoundStored(receiver, boundSeeds)
			}
			if handled || err != nil {
				// Bracket assignment is an expression. The shared List.set path
				// performs its mutation, but its explicit-method Void result is
				// not the value of the assignment. Operands were evaluated once.
				if handled && err == nil && expr.Operator == "[]=" && receiver.Kind == ValueList && len(args) == 2 {
					return receiver.Coll.GetList()[int(args[0].Int)], nil
				}
				return value, err
			}
			return Null, unsupportedCallError(expr.Callee)
		}
		if queryLocatorCallee != "" {
			callee = queryLocatorCallee
		}
		if strings.HasPrefix(callee, "new:") || strings.HasPrefix(callee, "newlit:") {
			if err := vm.paymentConstructorOutsideTestError(expr, args); err != nil {
				return Null, err
			}
			if opts.paymentContextOp != "" {
				vm.convertPaymentFlowContextRequest(opts.paymentContextOp, expr, args)
			}
			value, err := vm.callConstructorWithNamedArgOrder(callee, args, namedArgs, namedArgOrder, result)
			vm.heapBoundConstructed(value)
			return value, err
		}
		if err := vm.validateSOQLCallAccess(callee, args); err != nil {
			return Null, err
		}
		if len(namedArgs) == 0 && len(vm.currentMethod.triggerLocalMethods) == 0 {
			if value, handled, err := vm.callDirectPrimitiveMember(callee, args, result); handled || err != nil {
				return value, err
			}
		}
		if inlineQueryLocator {
			// Salesforce compiles an inline query, so the dynamic-string bind
			// scope rules do not apply. databaseQueryHandle consumes the mark.
			vm.inlineQueryLocatorCall = true
			value, err := vm.call(callee, args, namedArgs, result)
			vm.inlineQueryLocatorCall = false
			return value, err
		}
		value, err := vm.callWithIterationType(callee, args, namedArgs, opts.iterationType, result)
		vm.heapBoundResult(section, value)
		if err == nil && len(args) == 0 {
			vm.rememberHeapDescribeRead(callee, value)
		}
		return value, err
	case ir.ExprSOQL:
		return vm.executeInlineSOQL(expr.Value, result)
	default:
		return Null, fmt.Errorf("unsupported expression %q", expr.Kind)
	}
}

// Local list reads/writes with literal or exact local operands cannot execute
// getters or replace their receiver while evaluating arguments. The List
// dispatcher retains argument values, never the slice, so this bounded buffer
// stays on the stack. Other call shapes keep the general evaluator and dispatch.
func (vm *VM) evalLocalListCall(expr ir.Expr, result *Result) (Value, bool, error) {
	if len(expr.Args) == 0 || len(expr.Args) > 2 || len(expr.NamedArgs) != 0 || len(vm.currentMethod.triggerLocalMethods) != 0 {
		return Null, false, nil
	}
	receiverName, method := "", expr.Callee
	if expr.Left != nil {
		if expr.Left.Kind != ir.ExprVariable {
			return Null, false, nil
		}
		receiverName = expr.Left.Name
	} else {
		var qualified bool
		receiverName, method, qualified = strings.Cut(expr.Callee, ".")
		if !qualified {
			return Null, false, nil
		}
	}
	if strings.EqualFold(method, "get") && len(expr.Args) == 1 {
		method = "get"
	} else if strings.EqualFold(method, "set") && len(expr.Args) == 2 {
		method = "set"
	} else {
		return Null, false, nil
	}
	if strings.Contains(receiverName, ".") || strings.EqualFold(receiverName, "this") || strings.EqualFold(receiverName, "super") {
		return Null, false, nil
	}
	receiver, local := vm.Globals[receiverName]
	declared := vm.VarTypes[receiverName]
	if !local || receiver.Kind != ValueList || collectionBase(declared) != "List" {
		return Null, false, nil
	}
	if expr.Left == nil {
		if _, builtin := canonicalBuiltinStaticCall(expr.Callee); builtin || normalizeStaticCallCasing(expr.Callee) != expr.Callee {
			return Null, false, nil
		}
	}
	for _, arg := range expr.Args {
		switch arg.Kind {
		case ir.ExprLiteral:
		case ir.ExprVariable:
			if _, local := vm.Globals[arg.Name]; !local || strings.Contains(arg.Name, ".") {
				return Null, false, nil
			}
		default:
			return Null, false, nil
		}
	}
	if expr.Left != nil {
		// Bracket/local-expression receivers use lookup's declared view,
		// even when alias publication left another view in the stored Value.
		var err error
		receiver, err = vm.lookup(receiverName)
		if err != nil {
			return Null, true, err
		}
	}
	var buffer [2]Value
	args := buffer[:len(expr.Args)]
	for i, arg := range expr.Args {
		value, err := vm.eval(arg, result)
		if err != nil {
			return Null, true, err
		}
		args[i] = plainNull(value)
	}
	if expr.Left == nil {
		vm.markRootCollectionRefsEscaped(args...)
	}
	if receiver.Static == "" {
		receiver.Static = declared
	}
	if expr.Operator == "[]=" {
		if err := vm.numericSlotIndexStore(receiver, args); err != nil {
			return Null, true, err
		}
	}
	if err := vm.numericSlotCollectionCall(receiver, method, args); err != nil {
		return Null, true, err
	}
	value, _, err := vm.callListValueMember(receiverName, receiver, method, args, result)
	if err == nil && expr.Operator == "[]=" {
		return receiver.Coll.GetList()[int(args[0].Int)], true, nil
	}
	return value, true, err
}

// Direct String and List bindings share the member dispatcher without
// allocating a slice to split the qualified call name.
func (vm *VM) callDirectPrimitiveMember(callee string, args []Value, result *Result) (Value, bool, error) {
	receiverName, member, qualified := strings.Cut(callee, ".")
	if !qualified || strings.Contains(member, ".") || strings.EqualFold(receiverName, "this") || strings.EqualFold(receiverName, "super") {
		return Null, false, nil
	}
	receiver, local := vm.Globals[receiverName]
	if !local || (receiver.Kind != ValueString && receiver.Kind != ValueList) {
		return Null, false, nil
	}
	if _, builtin := canonicalBuiltinStaticCall(callee); builtin || normalizeStaticCallCasing(callee) != callee {
		return Null, false, nil
	}
	vm.markRootCollectionRefsEscaped(args...)
	return vm.callValueMember(receiverName, receiver, member, args, result)
}

func (vm *VM) staticReceiverName(receiverName, member string) bool {
	if receiverName == "" || member == "" {
		return false
	}
	if !apexIdentifierStartsUpper(receiverName) {
		return false
	}
	if _, ok := vm.lookupClass(receiverName); ok {
		return true
	}
	for _, candidate := range vm.registeredMethodCandidates(receiverName + "." + member) {
		if candidate.IsStatic {
			return true
		}
	}
	return false
}

func (vm *VM) hasRuntimeReceiver(name string) bool {
	if name == "" {
		return false
	}
	if _, ok := vm.Globals[name]; ok {
		return true
	}
	if actual, found := vm.lookupGlobalName(name); found {
		if _, ok := vm.Globals[actual]; ok {
			return true
		}
	}
	if _, ok := vm.VarTypes[name]; ok {
		return true
	}
	if _, _, _, ok := vm.outerLocal(name); ok {
		return true
	}
	if !strings.Contains(name, ".") {
		if this, ok := vm.Globals["this"]; ok && this.Kind == ValueObject {
			if _, _, ok := objectFieldValue(this, name); ok {
				return true
			}
			if _, _, ok := vm.lookupReceiverField(this.Type, name); ok {
				return true
			}
		}
		if vm.currentClass != "" {
			if _, _, ok := vm.lookupStaticField(vm.currentClass, name); ok {
				return true
			}
		}
	}
	return false
}

func (vm *VM) evalForType(expr ir.Expr, typeName string, op ir.Op, result *Result) (Value, error) {
	if expr.Kind == ir.ExprSOQL && typeName != "" {
		defer vm.suspendHeapAccount()()
		return vm.executeSOQLForType(expr.Value, typeName, result)
	}
	if (op == ir.OpDeclare || op == ir.OpAssign) && paymentFlowContextInitializer(typeName, expr) {
		return vm.evalExpression(expr, evalOptions{paymentContextOp: op}, result)
	}
	return vm.eval(expr, result)
}

func (vm *VM) evalForAssignment(name string, expr ir.Expr, result *Result) (Value, error) {
	if expr.Kind == ir.ExprSOQL || strings.EqualFold(expr.Callee, "new:commercepayments.PaymentGatewayContext") {
		typeName := vm.assignmentTargetType(name)
		return vm.evalForType(expr, typeName, ir.OpAssign, result)
	}
	return vm.eval(expr, result)
}

func (vm *VM) evalBinary(op string, left, right Value, result *Result) (Value, error) {
	if value, handled, err := numericSlotBinary(op, left, right); handled {
		return value, err
	}
	switch op {
	case "+":
		if value, ok, err := platformDateArithmetic("+", left, right); ok || err != nil {
			return value, err
		}
		if isStringConcatOperand(left) || isStringConcatOperand(right) {
			leftText, err := vm.stubNamespaceExpressionText(left, result)
			if err != nil {
				return Null, err
			}
			leftText = concatStringText(left, leftText)
			if left.Kind == ValueString && right.Kind == ValueList {
				right = vm.queriedCustomDatetimeListForConcat(right)
			}
			rightText, err := vm.stubNamespaceExpressionText(right, result)
			if err != nil {
				return Null, err
			}
			rightText = concatStringText(right, rightText)
			value, err := concatApexStrings(leftText, rightText)
			if err == nil && leftText != "" && rightText != "" {
				err = vm.checkHeapStringAllocation(len(value.Text))
			}
			return value, err
		}
		return evalBinary(op, left, right)
	case "-":
		if value, ok, err := platformDateArithmetic("-", left, right); ok || err != nil {
			return value, err
		}
		return evalBinary(op, left, right)
	case "==", "!=":
		if (isImplicitCurrentPageNull(left) && right.Kind == ValueNull) || (left.Kind == ValueNull && isImplicitCurrentPageNull(right)) {
			return Bool(op == "=="), nil
		}
		// String operators preserve length,
		// while Object operands use the generic equality path below.
		if left.Kind == ValueString && right.Kind == ValueString &&
			canonicalApexScalarType(left.Static) != "Object" && canonicalApexScalarType(right.Static) != "Object" {
			equal := vm.apexStringEqualFold(left.Text, right.Text)
			if strings.EqualFold(left.Type, "Id") || strings.EqualFold(right.Type, "Id") {
				equal = apexIDTextEqual(left.Text, right.Text)
			}
			if op == "!=" {
				equal = !equal
			}
			return Bool(equal), nil
		}
		if equal, handled := signedDoubleZeroEqual(left, right); handled {
			return Bool(equal == (op == "==")), nil
		}
		if equal, handled := signedDoubleIntegerZeroEqual(left, right); handled {
			return Bool(equal == (op == "==")), nil
		}
		equal, err := vm.apexEquals(left, right, result)
		if err != nil {
			return Null, err
		}
		if op == "!=" {
			equal = !equal
		}
		return Bool(equal), nil
	case "===", "!==":
		equal := valueIdentityEqual(left, right)
		if op == "!==" {
			equal = !equal
		}
		return Bool(equal), nil
	default:
		return evalBinary(op, left, right)
	}
}

func (vm *VM) apexEquals(left, right Value, result *Result) (bool, error) {
	var err error
	left, err = vm.refreshMapKeySet(left)
	if err != nil {
		return false, err
	}
	right, err = vm.refreshMapKeySet(right)
	if err != nil {
		return false, err
	}
	if left.Kind == ValueNull || right.Kind == ValueNull {
		return left.Kind == ValueNull && right.Kind == ValueNull, nil
	}
	// Type tokens compare their private identity before scalar text fallback.
	if left.Kind == ValueObject && right.Kind == ValueObject &&
		strings.EqualFold(left.Type, "Type") && strings.EqualFold(right.Type, "Type") {
		return left.Equal(right), nil
	}
	if equal, ok := dateObjectStringEqual(left, right); ok {
		return equal, nil
	}
	if equal, ok := dateObjectStringEqual(right, left); ok {
		return equal, nil
	}
	if left.Kind == ValueString && right.Kind == ValueObject && strings.EqualFold(right.Type, "String") {
		text, err := platformScalarText(right, "String")
		if err == nil {
			return strings.EqualFold(left.Text, text), nil
		}
	}
	if right.Kind == ValueString && left.Kind == ValueObject && strings.EqualFold(left.Type, "String") {
		text, err := platformScalarText(left, "String")
		if err == nil {
			return strings.EqualFold(text, right.Text), nil
		}
	}
	if equal, handled := vm.resolvedEnumValuesEqual(left, right); handled {
		return equal, nil
	}
	if left.Kind == ValueString && right.Kind == ValueString {
		if shouldCompareTextAsID(left.Text, right.Text) {
			return apexIDTextEqual(left.Text, right.Text), nil
		}
		return vm.apexStringEqualFold(left.Text, right.Text), nil
	}
	if left.Kind == ValueList && right.Kind == ValueList {
		// An equals() of the program can change the lists. The comparison goes on
		// with the elements it began with.
		lefts, rights := left.Coll.GetList(), right.Coll.GetList()
		if len(lefts) != len(rights) {
			return false, nil
		}
		if valueScaleDiffers(left, right) {
			return false, nil
		}
		for i := range lefts {
			if listElementValuesEqual(lefts[i], rights[i], make(map[[2]uint64]bool)) {
				continue
			}
			if isNumeric(lefts[i]) && isNumeric(rights[i]) {
				return false, nil
			}
			equal, err := vm.membersEqual(left, right, lefts[i], rights[i], func() (bool, error) {
				return vm.apexCollectionElementEquals(lefts[i], rights[i], result)
			})
			if err != nil || !equal {
				return equal, err
			}
		}
		return true, nil
	}
	if left.Kind == ValueSet && right.Kind == ValueSet {
		return vm.apexSetsEqual(left, right, result)
	}
	if left.Kind == ValueMap && right.Kind == ValueMap {
		return vm.apexMapsEqual(left, right, result, true)
	}

	if left.Kind != ValueObject || platformScalarObject(left.Type) || left.Type == "Type" {
		return left.Equal(right), nil
	}
	if equal, ok, err := vm.apexPlatformValueEquals(left, right, result); ok || err != nil {
		return equal, err
	}
	method, ok, ambiguous := vm.resolveInstanceMethodForArgs(left.Type, "equals", []Value{right})
	if ambiguous {
		return false, vm.ambiguousOverloadError(left.Type+".equals", []Value{right})
	}
	if !ok || strings.EqualFold(method.ClassName, "Object") {
		return left.Equal(right), nil
	}
	// What the method compares is a comparison of its own.
	comparing := vm.comparing
	vm.comparing = nil
	value, err := vm.callMethodWithReceiver(method, left, []Value{right}, result)
	vm.comparing = comparing
	if err != nil {
		return false, err
	}
	if value.Kind != ValueBool {
		return false, fmt.Errorf("%s.equals returned %s, expected Boolean", left.Type, value.Kind)
	}
	return value.Bool, nil
}

func dateObjectStringEqual(dateValue, textValue Value) (bool, bool) {
	if dateValue.Kind != ValueObject || !strings.EqualFold(dateValue.Type, "Date") || textValue.Kind != ValueString {
		return false, false
	}
	leftDate, leftErr := parsePlatformDate(dateValue)
	rightDate, rightErr := parseDateText(textValue.Text)
	if leftErr != nil || rightErr != nil {
		return false, false
	}
	return leftDate.Year() == rightDate.Year() && leftDate.Month() == rightDate.Month() && leftDate.Day() == rightDate.Day(), true
}

func (vm *VM) apexPlatformValueEquals(left, right Value, result *Result) (bool, bool, error) {
	if left.Kind != ValueObject || right.Kind != ValueObject || !strings.EqualFold(left.Type, right.Type) {
		return false, false, nil
	}
	switch left.Type {
	case "Schema.SObjectField", "Schema.SObjectType":
		return left.Equal(right), true, nil
	case "SelectOption":
		for _, field := range []string{"value", "label", "disabled", "escapeItem"} {
			leftValue, leftOK := left.Fields[field]
			rightValue, rightOK := right.Fields[field]
			if leftOK != rightOK {
				return false, true, nil
			}
			if !leftOK {
				continue
			}
			equal, err := vm.apexEquals(leftValue, rightValue, result)
			if err != nil || !equal {
				return equal, true, err
			}
		}
		return true, true, nil
	default:
		return false, false, nil
	}
}

func (vm *VM) evalIncrementExpression(expr ir.Expr, mode incrementResultMode, result *Result) (Value, error) {
	if expr.Left != nil && expr.Left.Kind == ir.ExprCall {
		return vm.evalIndexedIncrementExpression(expr, mode, result)
	}
	if expr.Left == nil || expr.Left.Kind != ir.ExprVariable {
		return Null, fmt.Errorf("%s requires assignable variable target", expr.Callee)
	}
	target := expr.Left.Name
	current, err := vm.eval(*expr.Left, result)
	if err != nil {
		return Null, err
	}
	operator := "+"
	if strings.HasSuffix(expr.Callee, "--") {
		operator = "-"
	}
	next, err := vm.evalBinary(operator, current, Int(1), result)
	if err != nil {
		return Null, err
	}
	if err := vm.assign(target, next); err != nil {
		return Null, err
	}
	if strings.HasPrefix(expr.Callee, "__postfix:") {
		return current, nil
	}
	return next, nil
}

// consumedListElementIncrementFault is the native answer when anything reads
// the value of ++ or -- on a list element: the class compiles and the
// interpreter then crashes before writing the element, for every numeric type,
// operator and list root. The standalone statement updates the list.
// NATIVE consumed list element faults internal/apextest/testdata/conformance/increment-consumed-values/org.tsv
func consumedListElementIncrementFault() error {
	return incrementPlatformFault(1451946182)
}

func incrementPlatformFault(cause int32) error {
	category := "Internal Salesforce Error"
	message := fmt.Sprintf("%s: %d-%d (%d) (%d)", category, rand.Int32(), 1+rand.Int32N(9_999_999), cause, cause)
	return &RuntimeError{Type: "RuntimeError", Message: message, exceptionMessage: &category, PlatformFault: true}
}

// incrementFieldPath splits l[0].a.b into its root l[0] and the path a, b.
func incrementFieldPath(target *ir.Expr) (*ir.Expr, []string) {
	var path []string
	for target.Kind == ir.ExprCall && target.Left != nil && strings.HasPrefix(target.Callee, "__field:") {
		path = append(splitFieldPath(strings.TrimPrefix(target.Callee, "__field:")), path...)
		target = target.Left
	}
	return target, path
}

func (vm *VM) evalIndexedIncrementExpression(expr ir.Expr, mode incrementResultMode, result *Result) (Value, error) {
	target := expr.Left
	if target != nil && strings.HasPrefix(target.Callee, "__field:") && target.Left != nil {
		root, path := incrementFieldPath(target)
		first, err := vm.eval(*root, result)
		if err != nil {
			return Null, err
		}
		receiver, field := first, path[len(path)-1]
		if len(path) > 1 {
			if receiver, err = vm.lookupPath(first, path[:len(path)-1]); err != nil {
				return Null, err
			}
		}
		current, err := vm.lookupPathFromHop(receiver, []string{field}, len(path)-1)
		if err != nil {
			return Null, err
		}
		if declared := vm.fieldPathTargetType(receiver.Type, []string{field}); declared != "" {
			current.Static = declared
		}
		operator := "+"
		if strings.HasSuffix(expr.Callee, "--") {
			operator = "-"
		}
		next, err := vm.evalBinary(operator, current, Int(1), result)
		if err != nil {
			return Null, err
		}
		if mode != incrementResultDiscarded && receiver.Kind == ValueObject {
			if len(path) > 1 {
				return Null, vm.consumedFieldPathIncrementFault(expr.Callee, path, first, receiver)
			}
			return vm.consumedReceiverFieldIncrement(expr.Callee, field, receiver)
		}
		if err := vm.assignPath(receiver, []string{field}, next); err != nil {
			return Null, err
		}
		if strings.HasPrefix(expr.Callee, "__postfix:") {
			return current, nil
		}
		return next, nil
	}
	if target != nil && target.Left != nil && target.Left.Kind == ir.ExprCall && target.Operator == "[]" && len(target.Args) == 1 {
		// A list reached through a call (Map.get) is a shared reference: the
		// element updates in place.
		// NATIVE index -1 reaches ListException g2p_final_collection_increment/org.tsv:402 anonymous 62.0
		receiver, err := vm.eval(*target.Left, result)
		if err != nil {
			return Null, err
		}
		index, err := vm.eval(target.Args[0], result)
		if err != nil {
			return Null, err
		}
		if receiver.Kind != ValueList || index.Kind != ValueInt {
			return Null, fmt.Errorf("%s requires List integer index target", expr.Callee)
		}
		i := int(index.Int)
		if i < 0 || i >= len(receiver.Coll.GetList()) {
			return Null, listIndexException(i)
		}
		current := receiver.Coll.GetList()[i]
		operator := "+"
		if strings.HasSuffix(expr.Callee, "--") {
			operator = "-"
		}
		next, err := vm.evalBinary(operator, current, Int(1), result)
		if err != nil {
			return Null, err
		}
		if mode != incrementResultDiscarded {
			return Null, consumedListElementIncrementFault()
		}
		vm.setListElement(receiver, i, next)
		if strings.HasPrefix(expr.Callee, "__postfix:") {
			return current, nil
		}
		return next, nil
	}
	if target == nil || target.Left == nil || target.Left.Kind != ir.ExprVariable || len(target.Args) != 1 {
		return Null, fmt.Errorf("%s requires assignable variable target", expr.Callee)
	}
	receiverName := target.Left.Name
	receiver, err := vm.lookup(receiverName)
	if err != nil {
		return Null, err
	}
	index, err := vm.eval(target.Args[0], result)
	if err != nil {
		return Null, err
	}
	if receiver.Kind != ValueList || index.Kind != ValueInt {
		return Null, fmt.Errorf("%s requires List integer index target", expr.Callee)
	}
	i := int(index.Int)
	if i < 0 || i >= len(receiver.Coll.GetList()) {
		return Null, listIndexException(i)
	}
	current := receiver.Coll.GetList()[i]
	operator := "+"
	if strings.HasSuffix(expr.Callee, "--") {
		operator = "-"
	}
	next, err := vm.evalBinary(operator, current, Int(1), result)
	if err != nil {
		return Null, err
	}
	if mode != incrementResultDiscarded {
		return Null, consumedListElementIncrementFault()
	}
	vm.setListElement(receiver, i, next)
	if err := vm.storeReceiver(receiverName, receiver); err != nil {
		return Null, err
	}
	if strings.HasPrefix(expr.Callee, "__postfix:") {
		return current, nil
	}
	return next, nil
}

// Map numeric values retain Integer/Decimal type identity and Decimal scale.
// Scalar numeric equality and other boxed numeric kinds keep their own rules.
func mapNumericValueIdentityDiffers(left, right Value) bool {
	leftDecimal := left.Kind == ValueDecimal && !isFloatBackedDecimal(left)
	rightDecimal := right.Kind == ValueDecimal && !isFloatBackedDecimal(right)
	if leftDecimal && rightDecimal {
		return decimalScale(left) != decimalScale(right)
	}
	leftInteger := left.Kind == ValueInt && canonicalApexScalarType(valueTypeName(left)) == "Integer"
	rightInteger := right.Kind == ValueInt && canonicalApexScalarType(valueTypeName(right)) == "Integer"
	return leftDecimal && rightInteger || rightDecimal && leftInteger
}

// Whole-Set comparisons of directly declared custom keys use the same
// equality/hash policy as membership. Preserve raw comparison for primitive,
// mixed-type, changed-hash and other unobserved declaration shapes.
func (vm *VM) apexSetsEqual(left, right Value, result *Result) (bool, error) {
	if valueScaleDiffers(left, right) {
		return false, nil
	}
	if left.Equal(right) {
		return true, nil
	}
	if len(left.Coll.GetSet()) != len(right.Coll.GetSet()) || len(left.Coll.GetSet()) == 0 {
		return false, nil
	}
	typeName := runtimeObjectType(left.Coll.GetSet()[0])
	for _, set := range []Value{left, right} {
		for index, element := range set.Coll.GetSet() {
			method, admitted := vm.equalsUserCollectionDeclaration(element, element)
			if !admitted || !strings.EqualFold(method.ReturnType, "Boolean") ||
				!strings.EqualFold(runtimeObjectType(element), typeName) {
				return false, nil
			}
			stored := set.setInsertionHashAt(index)
			if !stored.tracked {
				return false, nil
			}
		}
	}
	for _, set := range []Value{left, right} {
		for index, element := range set.Coll.GetSet() {
			stored := set.setInsertionHashAt(index)
			current, err := vm.captureSetInsertionHash(element)
			if err != nil {
				return false, err
			}
			if !current.tracked || current.key != stored.key {
				return false, nil
			}
		}
	}
	for _, element := range left.Coll.GetSet() {
		found, err := vm.setContainsValue(right, element, result)
		if err != nil || !found {
			return false, err
		}
	}
	return true, nil
}

// Map storage slots disambiguate hash collisions; equality compares the actual
// stored keys. String values keep exact collection equality; the operator
// retains its existing fallback for other value kinds.
func (vm *VM) apexMapsEqual(left, right Value, result *Result, operator bool) (bool, error) {
	if right.Kind != ValueMap || len(left.Coll.GetMap()) != len(right.Coll.GetMap()) {
		return false, nil
	}
	for raw, leftValue := range left.Coll.GetMap() {
		key, err := vm.resolvedMapLookupKey(right, mapStoredKey(left, raw))
		if err != nil {
			return false, err
		}
		rightValue, ok := right.Coll.GetMap()[key]
		if !ok {
			return false, nil
		}
		if mapNumericValueIdentityDiffers(leftValue, rightValue) {
			return false, nil
		}
		if leftValue.equal(rightValue, make(map[[2]uint64]bool)) {
			continue
		}
		bothStrings := leftValue.Kind == ValueString && rightValue.Kind == ValueString &&
			strings.EqualFold(valueTypeName(leftValue), "String") && strings.EqualFold(valueTypeName(rightValue), "String")
		if !operator || bothStrings {
			return false, nil
		}
		equal, err := vm.membersEqual(left, right, leftValue, rightValue, func() (bool, error) {
			return vm.apexEquals(leftValue, rightValue, result)
		})
		if err != nil || !equal {
			return equal, err
		}
	}
	return true, nil
}

// evalFieldDescribeScalarChain admits only a direct local token and two built-in
// calls without arguments. No expression is evaluated before eligibility is
// decided, so every fallback retains the normal evaluation and dispatch order.
func (vm *VM) evalFieldDescribeScalarChain(expr *ir.Expr, result *Result) (Value, bool, error) {
	if expr.Left == nil || expr.Operator != "" || len(expr.Args) != 0 || len(expr.NamedArgs) != 0 {
		return Null, false, nil
	}
	switch expr.Callee {
	case "getName", "getLabel", "getInlineHelpText", "getLocalName", "getCompoundFieldName",
		"isNillable", "isExternalId", "isUnique", "isEncrypted", "isCalculated", "getCalculatedFormula",
		"isAutoNumber", "isCaseSensitive", "isNameField", "isCustom", "getLength", "getByteLength",
		"getPrecision", "getScale", "getDigits", "isHtmlFormatted", "isSortable", "isDefaultedOnCreate",
		"getRelationshipName", "getRelationshipOrder", "isAccessible", "isCreateable", "isUpdateable",
		// Enum getters return the stored (or a freshly built) enum value; an
		// eager describe shares that same stored value with its template.
		"getType", "getSoapType":
	default:
		return Null, false, nil
	}
	inner := expr.Left
	if inner.Kind != ir.ExprCall || inner.Left != nil || inner.Operator != "" ||
		len(inner.Args) != 0 || len(inner.NamedArgs) != 0 || len(vm.currentMethod.triggerLocalMethods) != 0 {
		return Null, false, nil
	}
	name, method, ok := strings.Cut(inner.Callee, ".")
	if !ok || method != "getDescribe" || strings.EqualFold(name, "this") || strings.EqualFold(name, "super") {
		return Null, false, nil
	}
	token, local := vm.Globals[name]
	if !local || !isSObjectFieldTokenType(vm.VarTypes[name]) || token.Kind != ValueObject || token.Type != "Schema.SObjectField" ||
		token.Runtime != "" || (token.Static != "" && token.Static != token.Type) || token.classInstance || token.projectClass || isStubProxy(token) {
		return Null, false, nil
	}
	if _, builtin := canonicalBuiltinStaticCall(inner.Callee); builtin || normalizeStaticCallCasing(inner.Callee) != inner.Callee {
		return Null, false, nil
	}
	// Registered methods precede the passive platform implementation and can
	// invoke Apex callbacks. Their initialization/access/dispatch stays eager.
	// A declaration with no member, supertype or initializer (a source class
	// that only shadows the short name) offers dispatch nothing to select.
	for _, name := range []string{"Schema.SObjectField", "SObjectField", "Schema.DescribeFieldResult", "DescribeFieldResult"} {
		if class, registered := vm.lookupClass(name); registered && !memberlessShadowClass(class) {
			return Null, false, nil
		}
	}
	describe, _, _, _, err := vm.callSObjectFieldDescribe(token, nil, result, true)
	if err != nil {
		return Null, true, err
	}
	value, _, _, _, err := vm.callPlatformObjectMember(describe, expr.Callee, nil, result)
	return value, true, err
}

// evalSObjectDescribeScalarChain borrows a describe only when it cannot escape.
func (vm *VM) evalSObjectDescribeScalarChain(expr *ir.Expr, result *Result) (Value, bool, error) {
	if expr.Left == nil || expr.Operator != "" || len(expr.Args) != 0 || len(expr.NamedArgs) != 0 {
		return Null, false, nil
	}
	switch expr.Callee {
	case "getName", "getLabel", "getLabelPlural", "getKeyPrefix", "isCustom", "isCustomSetting", "isAccessible", "isCreateable", "isUpdateable", "isDeletable", "isQueryable", "isSearchable":
	default:
		return Null, false, nil
	}
	inner := expr.Left
	if inner.Kind != ir.ExprCall || inner.Left != nil || inner.Operator != "" || len(inner.Args) != 0 || len(inner.NamedArgs) != 0 || len(vm.currentMethod.triggerLocalMethods) != 0 {
		return Null, false, nil
	}
	name, method, ok := strings.Cut(inner.Callee, ".")
	if !ok || method != "getDescribe" || strings.EqualFold(name, "this") || strings.EqualFold(name, "super") {
		return Null, false, nil
	}
	token, local := vm.Globals[name]
	if !local || (vm.VarTypes[name] != "Schema.SObjectType" && vm.VarTypes[name] != "SObjectType") || token.Kind != ValueObject || token.Type != "Schema.SObjectType" ||
		token.Runtime != "" || (token.Static != "" && token.Static != token.Type) || token.classInstance || token.projectClass || isStubProxy(token) {
		return Null, false, nil
	}
	if _, builtin := canonicalBuiltinStaticCall(inner.Callee); builtin || normalizeStaticCallCasing(inner.Callee) != inner.Callee {
		return Null, false, nil
	}
	for _, name := range []string{"Schema.SObjectType", "SObjectType", "Schema.DescribeSObjectResult", "DescribeSObjectResult"} {
		if class, registered := vm.lookupClass(name); registered && !memberlessShadowClass(class) {
			return Null, false, nil
		}
	}
	describe, _, _, _, err := vm.callSObjectTypeDescribe(token, nil, result, true)
	if err != nil {
		return Null, true, err
	}
	value, _, _, _, err := vm.callPlatformObjectMember(describe, expr.Callee, nil, result)
	return value, true, err
}

func memberlessShadowClass(class Class) bool {
	return len(class.Methods) == 0 && len(class.Constructors) == 0 &&
		len(class.Fields) == 0 && len(class.StaticFields) == 0 &&
		len(class.StaticInitializers) == 0 && len(class.InstanceInitializers) == 0 &&
		len(class.EnumValues) == 0 && class.SuperClass == "" && len(class.Interfaces) == 0 &&
		!class.IsInterface && !class.PlatformType
}

// apexStringEqualFold is String ==. Native compares the upper-cased texts in the
// running user's locale: Turkish and Azeri map i to dotted I, so "I" == "i" is
// false there, while dotless i (U+0131) equals "I" in every locale.
func (vm *VM) apexStringEqualFold(left, right string) bool {
	if left == right {
		return true
	}
	// One pass over the ASCII prefix settles almost every pair without the locale:
	// a mismatch between two ASCII characters cannot be repaired by later text,
	// and only an i/I case pair (Turkish dotting) depends on the user's locale.
	dottedPair := false
	n := min(len(left), len(right))
	i := 0
	for ; i < n; i++ {
		a, b := left[i], right[i]
		if a == b {
			continue
		}
		if a|b >= utf8.RuneSelf {
			return vm.apexStringEqualFoldLocale(left, right)
		}
		if 'A' <= a && a <= 'Z' {
			a += 'a' - 'A'
		}
		if 'A' <= b && b <= 'Z' {
			b += 'a' - 'A'
		}
		if a != b {
			return false
		}
		if a == 'i' {
			dottedPair = true
		}
	}
	if len(left) != len(right) {
		longer := left
		if len(right) > len(left) {
			longer = right
		}
		if isASCIIString(longer[n:]) {
			return false
		}
		return vm.apexStringEqualFoldLocale(left, right)
	}
	// Both texts are ASCII and equal ignoring case; an i/I pair is unequal only
	// under Turkish dotting ('i' upper-cases to dotted I there).
	return !dottedPair || !vm.turkishStringEquality()
}

// apexStringEqualFoldLocale settles the pairs the ASCII pass could not: text
// with a non-ASCII byte, or an i/I case pair. Native upper-cases and then
// lower-cases both texts in the running user's locale with the full Unicode
// mappings, so 'Straße' == 'STRASSE', 'ﬁ' == 'FI' and U+212A == 'k' hold
// everywhere while 'ß' != 'ẞ', and under Turkish dotting 'I' == 'i' and
// 'ﬁ' == 'fi' are false (stdlib_string_equality_c6267).
func (vm *VM) apexStringEqualFoldLocale(left, right string) bool {
	if vm.turkishStringEquality() {
		casers := vm.caseCasers()
		return casers.turkishKey(left) == casers.turkishKey(right)
	}
	equal, needFull := simpleCaseEqual(left, right)
	if !needFull {
		return equal
	}
	casers := vm.caseCasers()
	return casers.key(left) == casers.key(right)
}

// simpleCaseEqual compares the texts rune by rune under the simple uppercase
// then lowercase mappings in one pass. needFull reports that a rune whose full
// mapping is several code points (ß, İ, ŉ, ǰ, Greek with dialytika or iota
// subscript, the Latin and Armenian ligatures) was reached before the texts
// were settled; only then can the full mapping differ from this answer.
func simpleCaseEqual(left, right string) (equal, needFull bool) {
	for len(left) > 0 && len(right) > 0 {
		a, b := rune(left[0]), rune(right[0])
		if a < utf8.RuneSelf && b < utf8.RuneSelf {
			left, right = left[1:], right[1:]
			if a == b {
				continue
			}
			if 'A' <= a && a <= 'Z' {
				a += 'a' - 'A'
			}
			if 'A' <= b && b <= 'Z' {
				b += 'a' - 'A'
			}
			if a != b {
				return false, false
			}
			continue
		}
		var na, nb int
		a, na = decodeApexRune(left)
		b, nb = decodeApexRune(right)
		left, right = left[na:], right[nb:]
		if hasFullCaseExpansion(a) || hasFullCaseExpansion(b) {
			return false, true
		}
		if a == b || unicode.SimpleFold(a) == b {
			// Most case pairs are one fold apart; a longer orbit (K/k, ſ/s) or a
			// one-way mapping (ı/I) falls through to the upper-then-lower keys.
			continue
		}
		ua, ub := unicode.ToUpper(a), unicode.ToUpper(b)
		if ua != ub && unicode.ToLower(ua) != unicode.ToLower(ub) {
			return false, false
		}
	}
	// A leftover on one side maps to non-empty text, so the texts differ.
	return len(left) == 0 && len(right) == 0, false
}

// hasFullCaseExpansion reports whether r is a code point whose SpecialCasing.txt
// unconditional uppercase mapping, or the lowercase mapping of that uppercase,
// is more than one code point. The ranges are conservative supersets; every
// such rune is inside them (checked against x/text cases over the whole code
// space: lower(upper(r)) equals the simple mapping for every other rune).
func hasFullCaseExpansion(r rune) bool {
	switch {
	case r < 0xDF:
		return false
	case r == 0xDF, r == 0x130, r == 0x149, r == 0x1F0, r == 0x390, r == 0x3B0, r == 0x587:
		return true
	case 0x1E96 <= r && r <= 0x1E9A, 0x1F50 <= r && r <= 0x1FFC, 0xFB00 <= r && r <= 0xFB17:
		return true
	}
	return false
}

// turkishStringEquality reports whether the running user's locale upper-cases
// with Turkish dotting. Native fixes that locale when the user context starts
// (string_equality_locale_change_c14, API 62.0 and 67.0): a DML update of the
// running user's own LocaleSidKey changes UserInfo.getLocale() at once but not
// String == until the next transaction, Test.startTest does not refresh it,
// and each System.runAs block reads the stored record on entry. The answer is
// cached per test context and current-user object (its field map identity);
// execute resets it per transaction and runAs snapshots it on entry. A user
// without fields is not cached.
func (vm *VM) turkishStringEquality() bool {
	key := localeCaseKey{ctx: vm.testContext}
	user := &vm.executionUser
	if vm.testContext != nil {
		user = &vm.testContext.CurrentUser
	}
	cacheable := user.Kind == ValueObject && user.Fields != nil
	if cacheable {
		key.fields = reflect.ValueOf(user.Fields).UnsafePointer()
	} else if vm.testContext == nil && (user.Kind == "" || user.Kind == ValueNull) {
		// The org's default user answers; SetOrg and SetCurrentUser reset.
		cacheable = true
	}
	if cacheable && vm.localeCase.valid && vm.localeCase.key == key {
		return vm.localeCase.turkish
	}
	lang, _, _ := strings.Cut(vm.currentUserLocale(), "_")
	turkish := lang == "tr" || lang == "az"
	if cacheable {
		vm.localeCase = localeCaseCache{valid: true, key: key, turkish: turkish}
	}
	return turkish
}

// snapshotLocaleCase fixes the String == locale for a user context that starts
// now (a runAs block): the stored user record decides, whatever an earlier
// comparison under the same object cached.
func (vm *VM) snapshotLocaleCase() {
	vm.localeCase = localeCaseCache{}
	vm.turkishStringEquality()
}

// currentUserLocale is the running user's LocaleSidKey as UserInfo.getLocale()
// reports it: the stored User record first, so a DML update made during the
// transaction (or before a runAs block that holds a stale User object) shows at
// once; then the in-memory user object; then en_US.
func (vm *VM) currentUserLocale() string {
	user := vm.executionUser
	if vm.testContext != nil {
		user = vm.testContext.CurrentUser
	}
	if user.Kind == ValueObject {
		if value, ok := vm.currentUserStoredField(user, "LocaleSidKey"); ok && strings.TrimSpace(value) != "" {
			return value
		}
	}
	return vm.currentUserInfoField("LocaleSidKey", "en_US")
}

type localeCaseKey struct {
	ctx    *TestContext
	fields unsafe.Pointer
}

type localeCaseCache struct {
	valid   bool
	key     localeCaseKey
	turkish bool
}

// caseCasers holds the full case transformers for String ==, created once per
// machine. Caser.String resets the transformer per call and the machine is
// single-threaded.
type caseCasers struct {
	upper, lower               cases.Caser
	turkishUpper, turkishLower cases.Caser
}

// key and turkishKey map the valid runs of text; a lone surrogate (its own
// code unit, stdlib_surrogate_c14) passes through instead of becoming U+FFFD.
func (c *caseCasers) key(text string) string {
	return mapApexStringSegments(text, func(segment string) string { return c.lower.String(c.upper.String(segment)) })
}

func (c *caseCasers) turkishKey(text string) string {
	return mapApexStringSegments(text, func(segment string) string { return c.turkishLower.String(c.turkishUpper.String(segment)) })
}

func (vm *VM) caseCasers() *caseCasers {
	if vm.casers == nil {
		vm.casers = &caseCasers{
			upper: cases.Upper(language.Und), lower: cases.Lower(language.Und),
			turkishUpper: cases.Upper(language.Turkish), turkishLower: cases.Lower(language.Turkish),
		}
	}
	return vm.casers
}
