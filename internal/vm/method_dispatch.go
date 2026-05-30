package vm

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func (vm *VM) collectionMutationType(receiver Value) string {
	if collectionBase(receiver.Runtime) != "List" {
		return receiver.Type
	}
	if receiver.Type == "" || strings.EqualFold(receiver.Runtime, receiver.Type) {
		return receiver.Runtime
	}
	runtimeElement, runtimeOK := collectionElementType(receiver.Runtime)
	declaredElement, declaredOK := collectionElementType(receiver.Type)
	if !runtimeOK || !declaredOK {
		return receiver.Type
	}
	if vm.typeAssignableTo(runtimeElement, declaredElement) {
		return receiver.Runtime
	}
	return receiver.Type
}

func collectionStoreException(collectionType string, value Value) error {
	return newExceptionError("System.TypeException", fmt.Sprintf("Collection store exception adding %s to %s", runtimeValueTypeName(value), typeExceptionAnyName(collectionType)))
}

func (vm *VM) callMethodWithReceiver(method Method, receiver Value, args []Value, result *Result) (Value, error) {
	if len(vm.callStack) >= maxApexCallDepth {
		return Null, &RuntimeError{Type: "RuntimeError", Message: "maximum Apex call stack depth exceeded", Stack: vm.stackFrames()}
	}
	if len(args) != len(method.Params) {
		return Null, fmt.Errorf("%s expects %d arguments", method.Name, len(method.Params))
	}
	if value, handled := vm.callFrameworkIDGeneratorGenerate(method, args); handled {
		return value, nil
	}
	if isStubProxy(receiver) && stubProxyCanInterceptMethod(method) {
		if value, handled, err := vm.callStubProxyMember(receiver, apexMethodMemberName(method.Name), args, result); handled || err != nil {
			return value, err
		}
	}
	if cartExtensionMockBackedRuntimeType(method.ClassName) || cartExtensionMockBackedRuntimeType(receiver.Type) {
		var value Value
		var handled bool
		var err error
		switch {
		case strings.EqualFold(method.ClassName, "CartExtension.SplitShipmentService"), strings.EqualFold(receiver.Type, "CartExtension.SplitShipmentService"):
			value, _, _, handled, err = vm.callCartExtensionMockBackedSplitShipment(receiver, apexMethodMemberName(method.Name), args)
		default:
			value, _, _, handled, err = vm.callCartExtensionMockBackedCalculator(receiver, apexMethodMemberName(method.Name), args)
		}
		if handled || err != nil {
			return value, err
		}
	}
	if method.Unsupported != "" {
		return Null, fmt.Errorf("%s is not supported by the local VM: %s", method.Name, method.Unsupported)
	}
	if methodHasModifier(method.Modifiers, "abstract") {
		if receiver.Kind == ValueObject {
			baseType := method.ClassName
			if baseType == "" {
				baseType, _, _ = strings.Cut(method.Name, ".")
			}
			methodName := apexMethodMemberName(method.Name)
			if override, found := vm.uniqueConcreteOverride(receiver, baseType, methodName, args); found {
				method = override
			} else if override, found := vm.concreteOverrideByReceiverFields(receiver, baseType, methodName, args); found {
				method = override
			} else {
				return Null, fmt.Errorf("cannot execute abstract method %s", method.Name)
			}
		} else {
			return Null, fmt.Errorf("cannot execute abstract method %s", method.Name)
		}
	}
	if method.Unsupported != "" {
		return Null, fmt.Errorf("%s is not supported by the local VM: %s", method.Name, method.Unsupported)
	}
	if methodHasModifier(method.Modifiers, "abstract") {
		return Null, fmt.Errorf("cannot execute abstract method %s", method.Name)
	}
	if method.ClassName != "" && !strings.Contains(method.Name, ".<static_") {
		if err := vm.ensureClassInitialized(method.ClassName); err != nil {
			return Null, err
		}
	}
	collectionMutationSeqBefore := vm.collectionMutationSeq
	if receiver.Kind == ValueObject && apexMethodMemberName(method.Name) == "toSObject" {
		receiver = vm.synchronizeFabricatedSObjectRelationships(receiver)
	}
	constructorKey := ""
	if method.IsConstructor {
		constructorKey = constructorCallKey(method)
		if vm.activeConstructors == nil {
			vm.activeConstructors = make(map[string]int)
		}
		vm.activeConstructors[constructorKey]++
		defer func() {
			vm.activeConstructors[constructorKey]--
			if vm.activeConstructors[constructorKey] <= 0 {
				delete(vm.activeConstructors, constructorKey)
			}
		}()
	}
	frame := make(map[string]Value, len(method.Params))
	frameTypes := make(map[string]string, len(method.Params))
	paramSnapshots := make(map[string]aliasSnapshot, len(method.Params))
	paramOriginals := make(map[string]Value, len(method.Params))
	resolutionClass := vm.methodTypeResolutionClass(method)
	for i, param := range method.Params {
		paramType := vm.resolveTypeNameInClass(resolutionClass, param.Type)
		paramOriginals[param.Name] = args[i]
		coerced, err := vm.coerceAssignable(paramType, vm.valueWithTypesResolvedInClass(resolutionClass, args[i]))
		if err != nil {
			if alternate, ok, ambiguous := vm.resolveInstanceMethodForArgs(method.ClassName, apexMethodMemberName(method.Name), args); ok && !ambiguous && methodSignature(alternate) != methodSignature(method) {
				return vm.callAccessibleAlternateMethodWithReceiver(alternate, receiver, args, result)
			}
			for superClass := vm.superClassName(method.ClassName); superClass != ""; superClass = vm.superClassName(superClass) {
				if alternate, ok, ambiguous := vm.resolveInstanceMethodForArgs(superClass, apexMethodMemberName(method.Name), args); ok && !ambiguous {
					return vm.callAccessibleAlternateMethodWithReceiver(alternate, receiver, args, result)
				}
			}
			if alternate, ok := vm.alternateMethodWithCoercibleArgs(method, args); ok {
				return vm.callAccessibleAlternateMethodWithReceiver(alternate, receiver, args, result)
			}
			return Null, fmt.Errorf("%s parameter %s: %w", method.Name, param.Name, err)
		}
		coerced.Static = paramType
		frame[param.Name] = coerced
		frameTypes[param.Name] = paramType
		paramSnapshots[param.Name] = snapshotAlias(coerced)
	}
	receiverOriginal := receiver
	if receiver.Kind != ValueNull {
		frame["this"] = receiver
	}
	receiverSnapshot := aliasSnapshot{}
	if receiver.Kind != ValueNull {
		receiverSnapshot = snapshotAlias(receiver)
	}
	commerceClassName := method.ClassName
	if commerceClassName == "" && receiver.Kind == ValueObject {
		commerceClassName = receiver.Type
	}
	if strings.EqualFold(commerceClassName, "commercepayments.ClientSidePaymentAdapter") &&
		strings.EqualFold(apexMethodMemberName(method.Name), "processClientRequest") {
		return Null, newExceptionError("UnsupportedOperationException", method.Name+" local stub surface")
	}
	if strings.EqualFold(commerceClassName, "CartExtension.CheckoutPlaceOrder") &&
		commerceLocalHarnessRuntimeMethod(commerceClassName, apexMethodMemberName(method.Name)) {
		if method.ClassName == "" {
			method.ClassName = commerceClassName
		}
		return vm.generatedPlatformMethodDefaultReturn(method, receiver, args), nil
	}
	if value, handled := vm.generatedUnsupportedFamilyExplicitMethodDefault(method, receiver, args); handled {
		return value, nil
	}
	if err, handled := vm.generatedUnsupportedFamilyExplicitMethodError(method, receiver, args); handled {
		return Null, err
	}
	if methodHasModifier(method.Modifiers, "passive-generated") {
		className := method.ClassName
		if className == "" {
			className = receiver.Type
		}
		if connectAPIPrimaryUsageClass(className) && !connectAPIPrimaryUsageAllowedMethod(className, apexMethodMemberName(method.Name)) {
			return Null, newExceptionError("ConnectApi.ConnectApiException", method.Name+" is not supported in local tests")
		}
		if vm.generatedOptionalWrapperType(className) {
			if value, handled := vm.generatedOptionalWrapperStaticDefault(className, apexMethodMemberName(method.Name), args); handled {
				return value, nil
			}
		}
		if generatedFamilyUnsupportedTypePrefix(className) && !vm.generatedPassiveDTOAccessorMethod(className, method) {
			if value, handled := vm.generatedUnsupportedFamilyExplicitMethodDefault(method, receiver, args); handled {
				return value, nil
			}
			if err, handled := vm.generatedUnsupportedFamilyExplicitMethodError(method, receiver, args); handled {
				return Null, err
			}
			return Null, newExceptionError("UnsupportedOperationException", method.Name+" local stub surface")
		}
	}
	if passiveGeneratedMethod(method) {
		value := vm.passiveGeneratedMethodReturn(method, frame, receiver)
		for _, param := range method.Params {
			updated, ok := frame[param.Name]
			if !ok {
				continue
			}
			previous := paramSnapshots[param.Name]
			if valueAliasSnapshotMatch(previous, updated) {
				if vm.propagateAliasSnapshotMutationToScope(vm.Globals, previous, paramOriginals[param.Name], updated, vm.collectionMutationSeq != collectionMutationSeqBefore) {
					vm.propagateAliasSnapshotToStatics(previous, updated)
					vm.propagateUpdatedValueAliases(vm.Globals, updated)
				}
				continue
			}
			for _, arg := range args {
				if !valueAliasMatch(arg, updated) {
					continue
				}
				vm.propagateValueMutationToScope(vm.Globals, arg, updated)
				vm.propagateValueMutationToStatics(arg, updated)
				vm.propagateUpdatedValueAliases(vm.Globals, updated)
				break
			}
		}
		if receiver.Kind != ValueNull {
			if updated, ok := frame["this"]; ok && valueAliasSnapshotMatch(receiverSnapshot, updated) {
				if vm.propagateAliasSnapshotMutationToScope(vm.Globals, receiverSnapshot, receiverOriginal, updated, vm.collectionMutationSeq != collectionMutationSeqBefore) {
					vm.propagateAliasSnapshotToStatics(receiverSnapshot, updated)
				}
			}
		}
		return value, nil
	}
	caller := vm.Globals
	callerTypes := vm.VarTypes
	callerClass := vm.currentClass
	callerMethod := vm.currentMethod
	callerStatement := vm.currentStatement
	callerHasStatement := vm.hasStatement
	vm.scopeStack = append(vm.scopeStack, caller)
	vm.Globals = frame
	vm.VarTypes = frameTypes
	vm.currentClass = method.ClassName
	vm.currentMethod = method
	if vm.currentClass == "" {
		vm.currentClass = classNameFromMethod(method.Name)
	}
	vm.callStack = append(vm.callStack, callFrame{
		Symbol: vm.apexMethodFrameSymbol(method),
		File:   method.File,
		Line:   method.Line,
		Column: method.Column,
	})
	appendTrace(result, "apex.method."+method.Name, "apex.method", map[string]any{
		"method": method.Name,
		"class":  method.ClassName,
		"file":   method.File,
		"line":   method.Line,
		"column": method.Column,
	})
	defer func() {
		vm.callStack = vm.callStack[:len(vm.callStack)-1]
		vm.Globals = caller
		vm.VarTypes = callerTypes
		vm.currentClass = callerClass
		vm.currentMethod = callerMethod
		vm.currentStatement = callerStatement
		vm.hasStatement = callerHasStatement
		vm.scopeStack = vm.scopeStack[:len(vm.scopeStack)-1]
	}()

	out, err := vm.executeProgram(method.Program, result)
	if err != nil {
		var thrown *apexThrowError
		if errors.As(err, &thrown) {
			if len(thrown.stack) == 0 {
				thrown.stack = vm.rawStackFrames()
			}
			return Null, thrown
		}
		var runtimeErr *RuntimeError
		if errors.As(err, &runtimeErr) {
			if len(runtimeErr.Stack) == 0 {
				runtimeErr.Stack = vm.stackFrames()
			}
			return Null, runtimeErr
		}
		return Null, &RuntimeError{Type: "RuntimeError", Message: err.Error(), Stack: vm.stackFrames()}
	}
	if out.signal == signalThrow {
		stack := out.thrownStack
		if len(stack) == 0 {
			stack = vm.rawStackFrames()
		}
		return Null, &apexThrowError{value: out.thrown, stack: stack}
	}
	if out.signal == signalBreak || out.signal == signalContinue {
		return Null, fmt.Errorf("%s outside loop", out.signal)
	}
	value := out.value
	if out.signal != signalReturn {
		if method.ReturnType != "" && !strings.EqualFold(method.ReturnType, "void") {
			return Null, fmt.Errorf("%s must return %s", method.Name, method.ReturnType)
		}
		value = Null
	}
	if method.ReturnType != "" && !strings.EqualFold(method.ReturnType, "void") {
		returnType := vm.resolveTypeNameInClass(method.ClassName, method.ReturnType)
		coerced, err := vm.coerceAssignable(returnType, value)
		if err != nil {
			return Null, fmt.Errorf("%s return: %w", method.Name, err)
		}
		coerced.Static = returnType
		if inferred := vm.inferEmptySObjectListRuntimeType(returnType, coerced, args); inferred != "" {
			coerced.Runtime = inferred
		}
		value = coerced
	}
	for _, param := range method.Params {
		updated, ok := frame[param.Name]
		if !ok {
			continue
		}
		previous := paramSnapshots[param.Name]
		if valueAliasSnapshotMatch(previous, updated) {
			if vm.propagateAliasSnapshotMutationToScope(caller, previous, paramOriginals[param.Name], updated, vm.collectionMutationSeq != collectionMutationSeqBefore) {
				vm.propagateAliasSnapshotToStatics(previous, updated)
				vm.propagateUpdatedValueAliases(caller, updated)
			}
			continue
		}
		for _, arg := range args {
			if !valueAliasMatch(arg, updated) {
				continue
			}
			vm.propagateValueMutationToScope(caller, arg, updated)
			vm.propagateValueMutationToStatics(arg, updated)
			vm.propagateUpdatedValueAliases(caller, updated)
			break
		}
	}
	if receiver.Kind != ValueNull {
		if updated, ok := frame["this"]; ok && valueAliasSnapshotMatch(receiverSnapshot, updated) {
			if vm.propagateAliasSnapshotMutationToScope(caller, receiverSnapshot, receiverOriginal, updated, vm.collectionMutationSeq != collectionMutationSeqBefore) {
				vm.propagateAliasSnapshotToStatics(receiverSnapshot, updated)
			}
		}
	}
	if method.IsConstructor {
		if updated, ok := frame["this"]; ok && updated.Kind == ValueObject {
			return updated, nil
		}
	}
	return value, nil
}

func (vm *VM) callAccessibleAlternateMethodWithReceiver(method Method, receiver Value, args []Value, result *Result) (Value, error) {
	if err := vm.checkMemberAccess(method.ClassName, method.Access, method.Name, method.Modifiers); err != nil {
		return Null, err
	}
	return vm.callMethodWithReceiver(method, receiver, args, result)
}

func (vm *VM) alternateMethodWithCoercibleArgs(method Method, args []Value) (Method, bool) {
	candidates := vm.registeredMethodCandidates(method.Name)
	if len(candidates) == 0 {
		return Method{}, false
	}
	coercible := make([]Method, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate.IsStatic != method.IsStatic || methodSignature(candidate) == methodSignature(method) || len(candidate.Params) != len(args) {
			continue
		}
		fits := true
		for i, param := range candidate.Params {
			paramType := vm.resolveTypeNameInClass(candidate.ClassName, param.Type)
			if _, err := vm.coerceAssignable(paramType, args[i]); err != nil {
				fits = false
				break
			}
		}
		if fits {
			coercible = append(coercible, candidate)
		}
	}
	target, ok, ambiguous := vm.matchMethodByArgs(coercible, args)
	if !ok || ambiguous {
		return Method{}, false
	}
	return target, true
}

func (vm *VM) callMember(callee string, args []Value, result *Result) (Value, bool, error) {
	parts := strings.Split(callee, ".")
	if len(parts) < 2 {
		return Null, false, nil
	}
	receiverName, method := parts[0], parts[1]
	if strings.EqualFold(receiverName, "super") {
		if len(parts) != 2 {
			return Null, false, nil
		}
		receiver, ok := vm.Globals["this"]
		if !ok || receiver.Kind != ValueObject {
			return Null, true, fmt.Errorf("super call requires instance receiver")
		}
		dispatchClass := vm.currentClass
		if dispatchClass == "" {
			dispatchClass = receiver.Type
		}
		class, _ := vm.lookupClass(dispatchClass)
		target, ok, ambiguous := vm.resolveInstanceMethodForArgs(vm.resolvedSuperClassName(class), method, args)
		if ambiguous {
			return Null, true, vm.ambiguousOverloadError(callee, args)
		}
		if !ok {
			if value, updated, mutated, handled, err := vm.callPlatformObjectMember(receiver, method, args, result); handled || err != nil {
				if mutated {
					vm.Globals["this"] = updated
				}
				return value, true, err
			}
			return Null, true, unsupportedCallError(callee)
		}
		if err := vm.checkMemberAccess(target.ClassName, target.Access, target.Name, target.Modifiers); err != nil {
			return Null, true, err
		}
		value, err := vm.callMethodWithReceiver(target, receiver, args, result)
		return value, true, err
	}
	if len(parts) > 2 {
		receiverName = strings.Join(parts[:len(parts)-1], ".")
		method = parts[len(parts)-1]
		if method == "addError" {
			value, handled, err := vm.callSObjectFieldAddError(parts[:len(parts)-1], args)
			if handled || err != nil {
				return value, true, err
			}
		}
		receiver, err := vm.lookup(receiverName)
		if err != nil {
			if _, ok := vm.Globals[parts[0]]; ok {
				return Null, true, err
			}
			return Null, false, nil
		}
		return vm.callValueMember(receiverName, receiver, method, args, result)
	}
	receiver, ok := vm.Globals[receiverName]
	if !ok {
		if actual, found := vm.lookupGlobalName(receiverName); found {
			receiverName = actual
			receiver = vm.Globals[actual]
			ok = true
		}
	}
	if !ok {
		if thisValue, hasThis := vm.Globals["this"]; hasThis && thisValue.Kind == ValueObject {
			if _, _, hasField := objectFieldValue(thisValue, receiverName); hasField {
				receiver, err := vm.lookup(receiverName)
				if err != nil {
					if !strings.Contains(err.Error(), "unknown variable") {
						return Null, true, err
					}
					return Null, false, nil
				}
				return vm.callValueMember(receiverName, receiver, method, args, result)
			}
		}
		staticContext := vm.currentClass
		if staticContext == "" {
			staticContext = vm.currentMethod.ClassName
		}
		if staticContext != "" {
			if field, owner, ok := vm.lookupStaticField(staticContext, receiverName); ok {
				if mapLikeMemberName(method) && field.Value.Kind != ValueMap {
					if strictField, strictOwner, strictOK := vm.lookupStaticFieldStrict(staticContext, receiverName); strictOK {
						field = strictField
						owner = strictOwner
					}
				}
				if err := vm.checkMemberAccess(owner, field.Access, owner+"."+receiverName, field.Modifiers); err != nil {
					return Null, true, err
				}
				if err := vm.ensureClassInitialized(owner); err != nil {
					return Null, true, err
				}
				field, _, _ = vm.lookupStaticField(owner, receiverName)
				receiver := field.Value
				if field.Getter != nil {
					var err error
					receiver, err = vm.callGetter(owner, field, Null)
					if err != nil {
						return Null, true, err
					}
				}
				return vm.callValueMember(receiverName, receiver, method, args, result)
			}
		}
		if receiverName == "" {
			return Null, false, nil
		}
		if !unicode.IsLower([]rune(receiverName)[0]) {
			return Null, false, nil
		}
		if vm.currentNamespace != "" {
			if field, owner, ok := vm.lookupNamespaceStaticField(vm.currentNamespace, receiverName); ok {
				if err := vm.checkMemberAccess(owner, field.Access, owner+"."+receiverName, field.Modifiers); err != nil {
					return Null, true, err
				}
				if err := vm.ensureClassInitialized(owner); err != nil {
					return Null, true, err
				}
				field, _, _ = vm.lookupStaticField(owner, receiverName)
				receiver = field.Value
				if field.Getter != nil {
					var err error
					receiver, err = vm.callGetter(owner, field, Null)
					if err != nil {
						return Null, true, err
					}
				}
				return vm.callValueMember(receiverName, receiver, method, args, result)
			}
		}
		var err error
		receiver, err = vm.lookup(receiverName)
		if err != nil {
			return Null, false, nil
		}
		return vm.callValueMember(receiverName, receiver, method, args, result)
	}
	return vm.callValueMember(receiverName, receiver, method, args, result)
}

func (vm *VM) lookupNamespaceStaticField(namespace, fieldName string) (Field, string, bool) {
	var best Field
	var owner string
	bestScore := -1
	for _, class := range vm.Classes {
		if !strings.EqualFold(class.Namespace, namespace) {
			continue
		}
		field, ok := vm.lookupFieldInMap(class.StaticFields, fieldName)
		if !ok {
			continue
		}
		score := vm.fieldProvenanceScore(field)
		if !class.Dependency {
			score += 16
		}
		if !strings.Contains(class.Name, ".") {
			score += 4
		}
		if score > bestScore {
			bestScore = score
			best = field
			owner = class.Name
		}
	}
	if bestScore < 0 {
		return Field{}, "", false
	}
	return best, owner, true
}

func (vm *VM) lookupStaticFieldStrict(typeName, fieldName string) (Field, string, bool) {
	for search := typeName; search != ""; {
		for current := search; current != ""; {
			class, ok := vm.lookupClass(current)
			if !ok {
				break
			}
			if field, ok := class.StaticFields[fieldName]; ok {
				if field.Name == "" {
					field.Name = fieldName
				}
				field.StorageName = fieldName
				return field, class.Name, true
			}
			for candidate, field := range class.StaticFields {
				if !strings.EqualFold(candidate, fieldName) {
					continue
				}
				if field.Name == "" {
					field.Name = candidate
				}
				field.StorageName = candidate
				return field, class.Name, true
			}
			current = class.SuperClass
		}
		dot := strings.LastIndex(search, ".")
		if dot < 0 {
			break
		}
		search = search[:dot]
	}
	return Field{}, "", false
}

func (vm *VM) declaredReceiverType(receiverName string) string {
	if typ := vm.VarTypes[receiverName]; typ != "" {
		return typ
	}
	if hasPrefixFold(receiverName, "this.") && vm.currentClass != "" {
		parts := strings.Split(receiverName, ".")
		if len(parts) > 1 {
			if typ := vm.fieldPathTargetType(vm.currentClass, parts[1:]); typ != "" {
				return typ
			}
		}
	}
	className, memberName, ok := vm.splitClassMember(receiverName)
	if !ok {
		return ""
	}
	preferDependency := vm.classMemberReferenceUsesExplicitNamespace(receiverName, className)
	if field, _, ok := vm.lookupStaticFieldForReceiver(className, memberName, preferDependency); ok {
		return field.Type
	}
	return ""
}

func (vm *VM) callStaticPropertyReceiverMember(callee string, args []Value, result *Result) (Value, bool, error) {
	parts := strings.Split(callee, ".")
	if len(parts) < 3 {
		return Null, false, nil
	}
	method := parts[len(parts)-1]
	for split := len(parts) - 2; split >= 1; split-- {
		className := strings.Join(parts[:split], ".")
		fieldName := parts[split]
		preferDependency := vm.classMemberReferenceUsesExplicitNamespace(strings.Join(parts[:split+1], "."), className)
		field, owner, ok := vm.lookupStaticFieldForReceiver(className, fieldName, preferDependency)
		if !ok {
			continue
		}
		if err := vm.checkMemberAccess(owner, field.Access, owner+"."+fieldName, field.Modifiers); err != nil {
			return Null, true, err
		}
		if err := vm.ensureClassInitialized(owner); err != nil {
			return Null, true, err
		}
		field, _, _ = vm.lookupStaticFieldForReceiver(owner, fieldName, preferDependency)
		receiver := field.Value
		if field.Getter != nil {
			var err error
			receiver, err = vm.callGetter(owner, field, Null)
			if err != nil {
				return Null, true, err
			}
		}
		if len(parts[split+1:len(parts)-1]) > 0 {
			var err error
			receiver, err = vm.lookupPath(receiver, parts[split+1:len(parts)-1])
			if err != nil {
				return Null, true, err
			}
		}
		receiverName := strings.Join(parts[:len(parts)-1], ".")
		return vm.callValueMember(receiverName, receiver, method, args, result)
	}
	return Null, false, nil
}

func (vm *VM) callClassLiteralReceiverMember(callee string, args []Value, result *Result) (Value, bool, error) {
	lower := strings.ToLower(callee)
	index := strings.LastIndex(lower, ".class.")
	if index < 0 {
		return Null, false, nil
	}
	method := callee[index+len(".class."):]
	if method == "" || strings.Contains(method, ".") {
		return Null, false, nil
	}
	receiverName := callee[:index+len(".class")]
	receiver, err := vm.lookup(receiverName)
	if err != nil {
		return Null, false, nil
	}
	if strings.EqualFold(receiver.Type, "Type") {
		if value, handled, err := vm.callTypeObjectMember(receiver, method, args, result); handled || err != nil {
			return value, true, err
		}
	}
	return vm.callValueMember(receiverName, receiver, method, args, result)
}

func (vm *VM) callSObjectFieldAddError(path []string, args []Value) (Value, bool, error) {
	if len(path) != 2 {
		return Null, false, nil
	}
	root, ok := vm.Globals[path[0]]
	if !ok {
		lookedUp, err := vm.lookup(path[0])
		if err == nil {
			root = lookedUp
			ok = true
		}
	}
	if !ok || root.Kind != ValueObject || !vm.isSObjectType(root.Type) {
		return Null, false, nil
	}
	field := vm.resolveSObjectFieldName(root.Type, path[1])
	if !vm.sObjectFieldExists(root.Type, field) {
		return Null, false, nil
	}
	message, err := sObjectAddErrorMessage(args, "SObject field addError")
	if err != nil {
		return Null, true, err
	}
	addSObjectError(&root, message, []string{field})
	if err := vm.storeReceiver(path[0], root); err != nil {
		return Null, true, err
	}
	return Null, true, nil
}

func (vm *VM) callValueMember(receiverName string, receiver Value, method string, args []Value, result *Result) (Value, bool, error) {
	if dataWeaveStaticScriptReceiver(receiverName) && strings.EqualFold(method, "createScript") {
		if len(args) == 1 && args[0].Kind == ValueString {
			return newDataWeaveScript(args[0].Text), true, nil
		}
		if len(args) == 2 && args[1].Kind == ValueString {
			return newDataWeaveScript(args[1].Text), true, nil
		}
		return Null, true, fmt.Errorf("DataWeave.Script.createScript expects script name String")
	}
	if strings.EqualFold(method, "addError") && strings.Contains(receiverName, ".") {
		value, handled, err := vm.callSObjectFieldAddError(strings.Split(receiverName, "."), args)
		if handled || err != nil {
			return value, true, err
		}
	}
	if receiver.Kind == ValueNull {
		if isImplicitCurrentPageNull(receiver) {
			if vm.currentPage.Kind == "" {
				vm.currentPage = newPageReference("/apex/current")
			}
			receiver = vm.currentPage
		} else if materialized, ok := materializeTypedNullCollection(receiver); ok {
			receiver = materialized
			if receiverName != "" {
				if err := vm.storeReceiver(receiverName, receiver); err != nil {
					return Null, true, err
				}
			}
		} else {
			return Null, true, newNullDereferenceError(nullMemberContext(receiverName, method))
		}
	}
	if receiver.Kind != ValueMap && mapLikeMemberName(method) {
		if declared := vm.declaredReceiverType(receiverName); isMapType(declared) {
			coerced := typedMap(declared)
			if receiver.Kind == ValueObject && receiver.Fields != nil {
				if mapField, ok := receiver.Fields["map"]; ok && mapField.Kind == ValueMap {
					coerced = mapField
				}
			}
			receiver = coerced
			if receiverName != "" {
				if err := vm.storeReceiver(receiverName, receiver); err != nil {
					return Null, true, err
				}
			}
		}
	}
	if receiver.Kind == ValueObject && strings.EqualFold(receiver.Type, "Type") {
		if value, handled, err := vm.callTypeObjectMember(receiver, method, args, result); handled || err != nil {
			return value, true, err
		}
	}
	if value, handled, err := vm.callGeneratedOptionalWrapperMember(receiver, method, args); handled || err != nil {
		return value, true, err
	}
	if _, declared := vm.VarTypes[receiverName]; !declared {
		if value, handled, err := vm.callSObjectTypeStaticMember(receiverName, method, args); handled || err != nil {
			return value, true, err
		}
	}
	if receiverType := vm.VarTypes[receiverName]; strings.EqualFold(receiverType, "Id") || idMemberReceiver(receiver, method) {
		if value, handled, err := vm.callIdMember(receiver, method, args); handled || err != nil {
			return value, true, err
		}
	}
	if receiver.Static == "" && (receiver.Kind == ValueList || receiver.Kind == ValueSet || receiver.Kind == ValueMap) {
		if declaredType := vm.VarTypes[receiverName]; declaredType != "" {
			receiver.Static = declaredType
		}
	}
	if value, updated, mutated, ok, err := callStdlibMember(receiver, method, args); ok || err != nil {
		if mutated {
			if err := vm.storeReceiver(receiverName, updated); err != nil {
				return Null, true, err
			}
		}
		return value, true, err
	}
	if receiver.Kind != ValueObject && !(strings.EqualFold(method, "clone") && (receiver.Kind == ValueList || receiver.Kind == ValueSet || receiver.Kind == ValueMap)) {
		if receiver.Kind == ValueString && strings.EqualFold(method, "name") && len(args) == 0 && (receiverName == "" || vm.declaredReceiverIsEnum(receiverName)) {
			return String(receiver.Text), true, nil
		}
		if value, handled, err := callObjectMember(receiver, method, args); handled || err != nil {
			return value, true, err
		}
	}
	if receiver.Kind == ValueObject {
		if isStubProxy(receiver) {
			value, handled, err := vm.callStubProxyMember(receiver, method, args, result)
			if handled || err != nil {
				return value, true, err
			}
		}
		if value, handled, err := vm.callFrameworkSObjectDescribeMember(receiver, method, args, result); handled || err != nil {
			return value, true, err
		}
		if value, handled, err := vm.callFrameworkSObjectUnitOfWorkMember(receiver, method, args, result); handled || err != nil {
			return value, true, err
		}
		if value, handled, err := vm.callFrameworkQueryFactoryMember(receiver, method, args); handled || err != nil {
			return value, true, err
		}
		if value, handled, err := vm.callFrameworkSimpleDMLMember(receiver, method, args, result); handled || err != nil {
			return value, true, err
		}
		if value, handled, err := vm.callFrameworkMockRecorderMember(receiver, method, args); handled || err != nil {
			return value, true, err
		}
		if value, handled, err := vm.callFrameworkMatcherMember(receiver, method, args); handled || err != nil {
			return value, true, err
		}
		if strings.EqualFold(method, "values") || strings.EqualFold(method, "valueOf") {
			if value, handled, err := vm.callEnumStaticMember(runtimeObjectType(receiver), method, args); handled || err != nil {
				return value, true, err
			}
		}
		if value, handled, err := vm.callEnumMember(receiver, method, args); handled || err != nil {
			return value, true, err
		}
		if value, updated, mutated, handled, err := vm.callManagedPassiveMember(receiver, method, args); handled || err != nil {
			if mutated {
				if err := vm.storeReceiver(receiverName, updated); err != nil {
					return Null, true, err
				}
			}
			return value, true, err
		}
		if value, updated, mutated, handled, err := vm.callPlatformObjectMember(receiver, method, args, result); handled || err != nil {
			if mutated {
				if err := vm.storeReceiver(receiverName, updated); err != nil {
					return Null, true, err
				}
			}
			return value, true, err
		}
		if _, classExists := vm.lookupClass(receiver.Type); classExists {
			dispatchType := runtimeObjectType(receiver)
			target, ok, ambiguous := vm.resolveInstanceMethodForArgs(dispatchType, method, args)
			if ambiguous {
				return Null, true, vm.ambiguousOverloadError(memberCallName(receiverName, dispatchType, method), args)
			}
			if ok {
				if methodHasModifier(target.Modifiers, "abstract") {
					if override, found := vm.uniqueConcreteOverride(receiver, dispatchType, method, args); found {
						target = override
					} else if override, found := vm.concreteOverrideByReceiverFields(receiver, dispatchType, method, args); found {
						target = override
					}
				}
				accessMethod := target
				if receiverType := vm.VarTypes[receiverName]; receiverType != "" {
					accessMethod = vm.dispatchAccessMethod(receiverType, target, method, args)
				} else if receiver.Static != "" {
					accessMethod = vm.dispatchAccessMethod(receiver.Static, target, method, args)
				}
				if err := vm.checkMemberAccess(accessMethod.ClassName, accessMethod.Access, accessMethod.Name, accessMethod.Modifiers); err != nil {
					return Null, true, err
				}
				value, err := vm.callMethodWithReceiver(target, receiver, args, result)
				if err == nil && passiveGeneratedSelfReturn(target, receiver, value) {
					if err := vm.storeReceiver(receiverName, value); err != nil {
						return Null, true, err
					}
				}
				return value, true, err
			}
		}
		if vm.isSObjectLikeType(receiver.Type) {
			if value, handled, err := vm.callSObjectMember(receiver, method, args); handled || err != nil {
				if method == "put" || method == "addError" || method == "clear" || method == "recalculateFormulas" {
					if err := vm.storeReceiver(receiverName, receiver); err != nil {
						return Null, true, err
					}
				}
				return value, true, err
			}
		}
		dispatchType := runtimeObjectType(receiver)
		if value, handled := vm.commerceLocalHarnessInstanceDefault(receiverName, receiver, dispatchType, method, args); handled {
			return value, true, nil
		}
		target, ok, ambiguous := vm.resolveInstanceMethodForArgs(dispatchType, method, args)
		if ambiguous {
			return Null, true, vm.ambiguousOverloadError(memberCallName(receiverName, dispatchType, method), args)
		}
		if !ok {
			if declaredType := vm.declaredReceiverType(receiverName); declaredType != "" && !strings.EqualFold(declaredType, dispatchType) {
				target, ok, ambiguous = vm.resolveInstanceMethodForArgs(declaredType, method, args)
				if ambiguous {
					return Null, true, vm.ambiguousOverloadError(memberCallName(receiverName, declaredType, method), args)
				}
				if ok {
					if err := vm.checkMemberAccess(target.ClassName, target.Access, target.Name, target.Modifiers); err != nil {
						return Null, true, err
					}
					value, err := vm.callMethodWithReceiver(target, receiver, args, result)
					return value, true, err
				}
			}
			if value, updated, mutated, handled, err := vm.callManagedPassiveMember(receiver, method, args); handled || err != nil {
				if mutated {
					if err := vm.storeReceiver(receiverName, updated); err != nil {
						return Null, true, err
					}
				}
				return value, true, err
			}
			if value, handled, err := callObjectMember(receiver, method, args); handled || err != nil {
				return value, true, err
			}
			if value, handled := vm.generatedPlatformInstanceDefault(receiverName, receiver, method, args); handled {
				return value, true, nil
			}
			if value, handled, err := vm.callManagedPassiveMissingMember(receiver, method, args); handled || err != nil {
				return value, true, err
			}
			if receiver.Fields != nil {
				if mapField, ok := receiver.Fields["map"]; ok && mapField.Kind == ValueMap {
					proxyName := receiverName
					if proxyName != "" {
						proxyName += ".map"
					}
					return vm.callValueMember(proxyName, mapField, method, args, result)
				}
			}
			if value, handled, err := vm.retrySimpleNameStaticFieldMember(receiverName, receiver, method, args, result); handled || err != nil {
				return value, true, err
			}
			return Null, true, unsupportedCallError(memberCallName(receiverName, dispatchType, method))
		}
		if methodHasModifier(target.Modifiers, "abstract") {
			if override, found := vm.uniqueConcreteOverride(receiver, dispatchType, method, args); found {
				target = override
			} else if override, found := vm.concreteOverrideByReceiverFields(receiver, dispatchType, method, args); found {
				target = override
			}
		}
		accessMethod := target
		if receiverType := vm.VarTypes[receiverName]; receiverType != "" {
			accessMethod = vm.dispatchAccessMethod(receiverType, target, method, args)
		} else if receiver.Static != "" {
			accessMethod = vm.dispatchAccessMethod(receiver.Static, target, method, args)
		}
		if err := vm.checkMemberAccess(accessMethod.ClassName, accessMethod.Access, accessMethod.Name, accessMethod.Modifiers); err != nil {
			return Null, true, err
		}
		value, err := vm.callMethodWithReceiver(target, receiver, args, result)
		if err == nil && passiveGeneratedSelfReturn(target, receiver, value) {
			if err := vm.storeReceiver(receiverName, value); err != nil {
				return Null, true, err
			}
		}
		return value, true, err
	}

	switch receiver.Kind {
	case ValueList:
		method = canonicalCollectionMemberName("List", method)
		switch method {
		case "getSObjectType":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("List.getSObjectType expects 0 arguments")
			}
			if declaredType := vm.VarTypes[receiverName]; declaredType != "" {
				if elementType, ok := collectionElementType(declaredType); ok && !strings.EqualFold(elementType, "sObject") {
					if token, ok := vm.sObjectTypeTokenForName(elementType); ok {
						return token, true, nil
					}
				}
			}
			if elementType, ok := collectionElementType(receiver.Static); ok && !strings.EqualFold(elementType, "sObject") {
				if token, ok := vm.sObjectTypeTokenForName(elementType); ok {
					return token, true, nil
				}
			}
			if elementType, ok := collectionElementType(receiver.Runtime); ok && !strings.EqualFold(elementType, "sObject") {
				if token, ok := vm.sObjectTypeTokenForName(elementType); ok {
					return token, true, nil
				}
			}
			if elementType, ok := collectionElementType(receiver.Type); ok && !strings.EqualFold(elementType, "sObject") {
				if token, ok := vm.sObjectTypeTokenForName(elementType); ok {
					return token, true, nil
				}
			}
			for _, item := range receiver.List {
				if item.Kind == ValueObject && vm.isSObjectLikeType(item.Type) {
					if token, ok := vm.sObjectTypeTokenForName(item.Type); ok {
						return token, true, nil
					}
				}
			}
			if elementType, ok := collectionElementType(receiver.Type); ok && strings.EqualFold(elementType, "sObject") {
				return Null, true, nil
			}
			if len(receiver.List) == 0 {
				return Null, true, nil
			}
			if token, ok := vm.sObjectTypeTokenForName("SObject"); ok {
				return token, true, nil
			}
			return Null, true, fmt.Errorf("List.getSObjectType requires SObject list")
		case "add":
			if len(args) != 1 && len(args) != 2 {
				return Null, true, fmt.Errorf("List.add expects 1 or 2 arguments")
			}
			previous := receiver
			valueArg := args[0]
			insertAt := -1
			if len(args) == 2 {
				if args[0].Kind != ValueInt {
					return Null, true, fmt.Errorf("List.add index expects Integer")
				}
				insertAt = int(args[0].Int)
				if insertAt < 0 || insertAt > len(receiver.List) {
					return Null, true, listIndexException(insertAt)
				}
				valueArg = args[1]
			}
			mutationType := vm.collectionMutationType(receiver)
			item, err := vm.coerceCollectionElement(mutationType, valueArg)
			if err != nil {
				return Null, true, collectionStoreException(mutationType, valueArg)
			}
			if insertAt >= 0 {
				receiver.List = append(receiver.List, Null)
				copy(receiver.List[insertAt+1:], receiver.List[insertAt:])
				receiver.List[insertAt] = item
			} else {
				receiver.List = append(receiver.List, item)
			}
			if err := vm.storeReceiver(receiverName, receiver); err != nil {
				return Null, true, err
			}
			vm.propagateCollectionMutation(previous, receiver)
			if insertAt >= 0 {
				return Null, true, nil
			}
			return Bool(true), true, nil
		case "addAll":
			if len(args) != 1 {
				return Null, true, fmt.Errorf("List.addAll expects List, Set, or Iterable")
			}
			values, err := vm.iterableCollectionMembers(args[0], result, "List.addAll")
			if err != nil {
				return Null, true, err
			}
			previous := receiver
			mutationType := vm.collectionMutationType(receiver)
			for _, value := range values {
				item, err := vm.coerceCollectionElement(mutationType, value)
				if err != nil {
					return Null, true, collectionStoreException(mutationType, value)
				}
				receiver.List = append(receiver.List, item)
			}
			if err := vm.storeReceiver(receiverName, receiver); err != nil {
				return Null, true, err
			}
			vm.propagateCollectionMutation(previous, receiver)
			return Null, true, nil
		case "addToRelationship":
			updated, err := listAppendSObjects(receiver, "__glade_added_to_relationship", args, "List.addToRelationship")
			if err != nil {
				return Null, true, err
			}
			if err := vm.storeReceiver(receiverName, updated); err != nil {
				return Null, true, err
			}
			return Null, true, nil
		case "markForDelete":
			updated, err := listAppendSObjects(receiver, "__glade_marked_for_delete", args, "List.markForDelete")
			if err != nil {
				return Null, true, err
			}
			if err := vm.storeReceiver(receiverName, updated); err != nil {
				return Null, true, err
			}
			return Null, true, nil
		case "getAddedToRelationship":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("List.getAddedToRelationship expects 0 arguments")
			}
			return listRelationshipValues(receiver, "__glade_added_to_relationship"), true, nil
		case "getMarkedForDeletion":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("List.getMarkedForDeletion expects 0 arguments")
			}
			return listRelationshipValues(receiver, "__glade_marked_for_delete"), true, nil
		case "size":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("List.size expects 0 arguments")
			}
			return Int(int64(len(receiver.List))), true, nil
		case "isEmpty":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("List.isEmpty expects 0 arguments")
			}
			return Bool(len(receiver.List) == 0), true, nil
		case "get":
			if len(args) != 1 || args[0].Kind != ValueInt {
				return Null, true, fmt.Errorf("List.get expects integer index")
			}
			i := int(args[0].Int)
			if i < 0 || i >= len(receiver.List) {
				return Null, true, listIndexException(i)
			}
			return receiver.List[i], true, nil
		case "contains":
			if len(args) != 1 {
				return Null, true, fmt.Errorf("List.contains expects 1 argument")
			}
			contains, err := vm.collectionContainsValue(receiver.List, args[0], result)
			if err != nil {
				return Null, true, err
			}
			return Bool(contains), true, nil
		case "indexOf":
			if len(args) != 1 {
				return Null, true, fmt.Errorf("List.indexOf expects 1 argument")
			}
			i, err := vm.collectionIndexOfValue(receiver.List, args[0], result)
			if err != nil {
				return Null, true, err
			}
			return Int(int64(i)), true, nil
		case "clone":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("List.clone expects 0 arguments")
			}
			cloned := receiver
			cloned.Ref = newValueRef()
			cloned.List = append([]Value(nil), receiver.List...)
			return cloned, true, nil
		case "deepClone":
			if len(args) > 3 {
				return Null, true, fmt.Errorf("List.deepClone expects at most 3 Boolean arguments")
			}
			for _, arg := range args {
				if arg.Kind != ValueBool {
					return Null, true, fmt.Errorf("List.deepClone preserve options expect Boolean arguments")
				}
			}
			return cloneValue(receiver), true, nil
		case "iterator":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("List.iterator expects 0 arguments")
			}
			return collectionIterator(receiver), true, nil
		case "sort":
			if len(args) > 1 {
				return Null, true, fmt.Errorf("List.sort expects 0 or 1 arguments")
			}
			previous := receiver
			sorted := append([]Value(nil), receiver.List...)
			if len(args) == 0 {
				if err := vm.sortComparableValues(sorted, result); err != nil {
					return Null, true, err
				}
			} else {
				if err := vm.sortValuesWithComparator(sorted, args[0], result); err != nil {
					return Null, true, err
				}
			}
			receiver.List = sorted
			if err := vm.storeReceiver(receiverName, receiver); err != nil {
				return Null, true, err
			}
			vm.propagateCollectionMutation(previous, receiver)
			return Null, true, nil
		case "remove":
			if len(args) != 1 || args[0].Kind != ValueInt {
				return Null, true, fmt.Errorf("List.remove expects integer index")
			}
			previous := receiver
			i := int(args[0].Int)
			if i < 0 || i >= len(receiver.List) {
				return Null, true, listIndexException(i)
			}
			removed := receiver.List[i]
			receiver.List = append(receiver.List[:i], receiver.List[i+1:]...)
			if err := vm.storeReceiver(receiverName, receiver); err != nil {
				return Null, true, err
			}
			vm.propagateCollectionMutation(previous, receiver)
			return removed, true, nil
		case "clear":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("List.clear expects 0 arguments")
			}
			previous := receiver
			receiver.List = nil
			if err := vm.storeReceiver(receiverName, receiver); err != nil {
				return Null, true, err
			}
			vm.propagateCollectionMutation(previous, receiver)
			return Null, true, nil
		case "set":
			if len(args) != 2 || args[0].Kind != ValueInt {
				return Null, true, fmt.Errorf("List.set expects integer index and value")
			}
			previous := receiver
			i := int(args[0].Int)
			if i < 0 || i >= len(receiver.List) {
				return Null, true, listIndexException(i)
			}
			item, err := vm.coerceCollectionElement(receiver.Type, args[1])
			if err != nil {
				return Null, true, fmt.Errorf("List.set: %w", err)
			}
			receiver.List[i] = item
			if err := vm.storeReceiver(receiverName, receiver); err != nil {
				return Null, true, err
			}
			vm.propagateCollectionMutation(previous, receiver)
			return Null, true, nil
		}
	case ValueSet:
		method = canonicalCollectionMemberName("Set", method)
		switch method {
		case "get":
			if receiverName == "disabledTriggers" {
				if len(args) != 1 {
					return Null, true, fmt.Errorf("Set-backed disabledTriggers.get expects 1 argument")
				}
				contains, err := vm.collectionContainsValue(receiver.Set, args[0], result)
				if err != nil {
					return Null, true, err
				}
				if contains {
					return Int(1), true, nil
				}
				return Int(0), true, nil
			}
		case "add":
			if len(args) != 1 {
				return Null, true, fmt.Errorf("Set.add expects 1 argument")
			}
			previous := receiver
			item, err := vm.coerceCollectionElement(receiver.Type, args[0])
			if err != nil {
				return Null, true, fmt.Errorf("Set.add: %w", err)
			}
			contains, err := vm.collectionContainsValue(receiver.Set, item, result)
			if err != nil {
				return Null, true, err
			}
			if !contains {
				receiver.Set = append(receiver.Set, item)
				if err := vm.storeReceiver(receiverName, receiver); err != nil {
					return Null, true, err
				}
				vm.propagateCollectionMutation(previous, receiver)
				return Bool(true), true, nil
			}
			return Bool(false), true, nil
		case "addAll":
			if len(args) != 1 {
				return Null, true, fmt.Errorf("Set.addAll expects List, Set, or Iterable")
			}
			values, err := vm.iterableCollectionMembers(args[0], result, "Set.addAll")
			if err != nil {
				return Null, true, err
			}
			previous := receiver
			changed := false
			for _, value := range values {
				item, err := vm.coerceCollectionElement(receiver.Type, value)
				if err != nil {
					return Null, true, fmt.Errorf("Set.addAll: %w", err)
				}
				contains, err := vm.collectionContainsValue(receiver.Set, item, result)
				if err != nil {
					return Null, true, err
				}
				if !contains {
					receiver.Set = append(receiver.Set, item)
					changed = true
				}
			}
			if changed {
				if err := vm.storeReceiver(receiverName, receiver); err != nil {
					return Null, true, err
				}
				vm.propagateCollectionMutation(previous, receiver)
			}
			return Bool(changed), true, nil
		case "size":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Set.size expects 0 arguments")
			}
			return Int(int64(len(receiver.Set))), true, nil
		case "isEmpty":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Set.isEmpty expects 0 arguments")
			}
			return Bool(len(receiver.Set) == 0), true, nil
		case "contains":
			if len(args) != 1 {
				return Null, true, fmt.Errorf("Set.contains expects 1 argument")
			}
			if contains, ok := vm.populatedFieldsKeySetContains(receiver, args[0]); ok {
				return Bool(contains), true, nil
			}
			contains, err := vm.collectionContainsValue(receiver.Set, args[0], result)
			if err != nil {
				return Null, true, err
			}
			return Bool(contains), true, nil
		case "containsAll":
			if len(args) != 1 || (args[0].Kind != ValueList && args[0].Kind != ValueSet) {
				return Null, true, fmt.Errorf("Set.containsAll expects List or Set")
			}
			for _, value := range collectionMembers(args[0]) {
				contains, err := vm.collectionContainsValue(receiver.Set, value, result)
				if err != nil {
					return Null, true, err
				}
				if !contains {
					return Bool(false), true, nil
				}
			}
			return Bool(true), true, nil
		case "remove":
			if len(args) != 1 {
				return Null, true, fmt.Errorf("Set.remove expects 1 argument")
			}
			i, err := vm.collectionIndexOfValue(receiver.Set, args[0], result)
			if err != nil {
				return Null, true, err
			}
			if i >= 0 {
				receiver.Set = append(receiver.Set[:i], receiver.Set[i+1:]...)
				if err := vm.storeReceiver(receiverName, receiver); err != nil {
					return Null, true, err
				}
				return Bool(true), true, nil
			}
			return Bool(false), true, nil
		case "clear":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Set.clear expects 0 arguments")
			}
			receiver.Set = nil
			if err := vm.storeReceiver(receiverName, receiver); err != nil {
				return Null, true, err
			}
			return Null, true, nil
		case "removeAll":
			if len(args) != 1 || (args[0].Kind != ValueList && args[0].Kind != ValueSet) {
				return Null, true, fmt.Errorf("Set.removeAll expects List or Set")
			}
			changed := false
			out := receiver.Set[:0]
			remove := collectionMembers(args[0])
			for _, value := range receiver.Set {
				contains, err := vm.collectionContainsValue(remove, value, result)
				if err != nil {
					return Null, true, err
				}
				if contains {
					changed = true
					continue
				}
				out = append(out, value)
			}
			receiver.Set = out
			if changed {
				if err := vm.storeReceiver(receiverName, receiver); err != nil {
					return Null, true, err
				}
			}
			return Bool(changed), true, nil
		case "retainAll":
			if len(args) != 1 || (args[0].Kind != ValueList && args[0].Kind != ValueSet) {
				return Null, true, fmt.Errorf("Set.retainAll expects List or Set")
			}
			changed := false
			keep := collectionMembers(args[0])
			out := receiver.Set[:0]
			for _, value := range receiver.Set {
				contains, err := vm.collectionContainsValue(keep, value, result)
				if err != nil {
					return Null, true, err
				}
				if contains {
					out = append(out, value)
					continue
				}
				changed = true
			}
			receiver.Set = out
			if changed {
				if err := vm.storeReceiver(receiverName, receiver); err != nil {
					return Null, true, err
				}
			}
			return Bool(changed), true, nil
		case "clone":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Set.clone expects 0 arguments")
			}
			cloned := receiver
			cloned.Ref = newValueRef()
			cloned.Set = append([]Value(nil), receiver.Set...)
			return cloned, true, nil
		case "deepClone":
			if len(args) != 0 {
				return Null, true, unsupportedCallError("Set.deepClone with preserve options")
			}
			return cloneValue(receiver), true, nil
		case "iterator":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Set.iterator expects 0 arguments")
			}
			return collectionIterator(receiver), true, nil
		case "put":
			if receiverName == "disabledTriggers" {
				if len(args) != 2 {
					return Null, true, fmt.Errorf("Set-backed disabledTriggers.put expects 2 arguments")
				}
				if args[1].Kind != ValueInt {
					return Null, true, fmt.Errorf("Set-backed disabledTriggers.put expects Integer counter")
				}
				contains, err := vm.collectionContainsValue(receiver.Set, args[0], result)
				if err != nil {
					return Null, true, err
				}
				old := Int(0)
				if contains {
					old = Int(1)
				}
				if args[1].Int > 0 {
					if !contains {
						receiver.Set = append(receiver.Set, args[0])
						if err := vm.storeReceiver(receiverName, receiver); err != nil {
							return Null, true, err
						}
					}
				} else if contains {
					i, err := vm.collectionIndexOfValue(receiver.Set, args[0], result)
					if err != nil {
						return Null, true, err
					}
					if i >= 0 {
						receiver.Set = append(receiver.Set[:i], receiver.Set[i+1:]...)
						if err := vm.storeReceiver(receiverName, receiver); err != nil {
							return Null, true, err
						}
					}
				}
				return old, true, nil
			}
		}
	case ValueMap:
		method = canonicalCollectionMemberName("Map", method)
		switch method {
		case "put":
			if len(args) != 2 {
				return Null, true, fmt.Errorf("Map.put expects 2 arguments")
			}
			key, item, err := vm.coerceMapEntry(receiver.Type, args[0], args[1])
			if err != nil {
				return Null, true, fmt.Errorf("Map.put: %w", err)
			}
			previous := Null
			encodedKey := vm.mapKey(key)
			if existing, ok := receiver.Map[encodedKey]; ok {
				previous = existing
			} else {
				receiver.MapOrder = append(receiver.MapOrder, encodedKey)
			}
			receiver.Map[encodedKey] = item
			if receiver.MapKeys == nil {
				receiver.MapKeys = make(map[string]Value)
			}
			receiver.MapKeys[encodedKey] = key
			if err := vm.storeReceiver(receiverName, receiver); err != nil {
				return Null, true, err
			}
			return previous, true, nil
		case "putAll":
			if len(args) != 1 || (args[0].Kind != ValueMap && args[0].Kind != ValueList) {
				return Null, true, fmt.Errorf("Map.putAll expects Map or List")
			}
			if args[0].Kind == ValueList {
				updated, err := vm.putAllSObjectList(receiver, args[0])
				if err != nil {
					return Null, true, err
				}
				if err := vm.storeReceiver(receiverName, updated); err != nil {
					return Null, true, err
				}
				return Null, true, nil
			}
			for rawKey, value := range args[0].Map {
				keyValue := mapStoredKey(args[0], rawKey)
				key, item, err := vm.coerceMapEntry(receiver.Type, keyValue, value)
				if err != nil {
					return Null, true, fmt.Errorf("Map.putAll: %w", err)
				}
				encodedKey := vm.mapKey(key)
				receiver.Map[encodedKey] = item
				if receiver.MapKeys == nil {
					receiver.MapKeys = make(map[string]Value)
				}
				receiver.MapKeys[encodedKey] = key
			}
			if err := vm.storeReceiver(receiverName, receiver); err != nil {
				return Null, true, err
			}
			return Null, true, nil
		case "get":
			if len(args) != 1 {
				return Null, true, fmt.Errorf("Map.get expects 1 argument")
			}
			key := vm.mapLookupKey(receiver, args[0])
			if objectName, ok := sObjectFieldMapObjectName(receiver); ok && args[0].Kind == ValueString && vm.sObjectFieldMapKeyIsChildRelationship(objectName, args[0].Text) && !vm.sObjectFieldMapDirectValueMatchesKey(receiver, key, args[0].Text) {
				return missingMapValue(receiver), true, nil
			}
			value, ok := receiver.Map[key]
			if !ok {
				value, ok = vm.namespaceStringMapLookup(receiver, args[0])
			}
			if !ok {
				value, ok = vm.populatedFieldsMapAliasLookup(receiver, args[0])
			}
			if !ok {
				value, ok = vm.specialMapLookup(receiver, args[0])
			}
			if !ok {
				var err error
				value, ok, err = vm.objectKeyMapLookup(receiver, args[0])
				if err != nil {
					return Null, true, err
				}
			}
			if !ok {
				return missingMapValue(receiver), true, nil
			}
			if value.Kind == ValueNull && value.Type == "" {
				value = missingMapValue(receiver)
			}
			return value, true, nil
		case "contains", "containsKey":
			if len(args) != 1 {
				if method == "contains" {
					return Null, true, fmt.Errorf("Map.contains expects 1 argument")
				}
				return Null, true, fmt.Errorf("Map.containsKey expects 1 argument")
			}
			key := vm.mapLookupKey(receiver, args[0])
			if objectName, ok := sObjectFieldMapObjectName(receiver); ok && args[0].Kind == ValueString && vm.sObjectFieldMapKeyIsChildRelationship(objectName, args[0].Text) && !vm.sObjectFieldMapDirectValueMatchesKey(receiver, key, args[0].Text) {
				return Bool(false), true, nil
			}
			_, ok := receiver.Map[key]
			if !ok {
				_, ok = vm.namespaceStringMapLookup(receiver, args[0])
			}
			if !ok {
				ok = vm.specialMapContainsKey(receiver, args[0])
			}
			if !ok {
				var err error
				_, ok, err = vm.objectKeyMapLookup(receiver, args[0])
				if err != nil {
					return Null, true, err
				}
			}
			return Bool(ok), true, nil
		case "containsValue":
			if len(args) != 1 {
				return Null, true, fmt.Errorf("Map.containsValue expects 1 argument")
			}
			for _, value := range receiver.Map {
				if value.Equal(args[0]) {
					return Bool(true), true, nil
				}
			}
			return Bool(false), true, nil
		case "remove":
			if len(args) != 1 {
				return Null, true, fmt.Errorf("Map.remove expects 1 argument")
			}
			key := vm.mapLookupKey(receiver, args[0])
			removed := Null
			if value, ok := receiver.Map[key]; ok {
				removed = value
				delete(receiver.Map, key)
				delete(receiver.MapKeys, key)
				if len(receiver.MapOrder) > 0 {
					filtered := receiver.MapOrder[:0]
					for _, orderedKey := range receiver.MapOrder {
						if orderedKey != key {
							filtered = append(filtered, orderedKey)
						}
					}
					receiver.MapOrder = filtered
				}
				if err := vm.storeReceiver(receiverName, receiver); err != nil {
					return Null, true, err
				}
			}
			return removed, true, nil
		case "keySet":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Map.keySet expects 0 arguments")
			}
			if out, ok := vm.sObjectFieldMapCanonicalKeySet(receiver); ok {
				return out, true, nil
			}
			out := Set()
			for _, rawKey := range orderedValueMapKeys(receiver) {
				out.Set = append(out.Set, mapStoredKey(receiver, rawKey))
			}
			if strings.HasPrefix(receiver.Runtime, "sobject-populated-fields:") {
				out.Runtime = receiver.Runtime + ":keyset"
			}
			if keyType, _, ok := mapTypeArgs(receiver.Type); ok {
				out.Type = "Set<" + keyType + ">"
			}
			return out, true, nil
		case "values":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Map.values expects 0 arguments")
			}
			if out, ok := sObjectFieldMapCanonicalValues(receiver); ok {
				return out, true, nil
			}
			out := List()
			for _, key := range orderedValueMapKeys(receiver) {
				out.List = append(out.List, receiver.Map[key])
			}
			if _, valueType, ok := mapTypeArgs(receiver.Type); ok {
				out.Type = "List<" + valueType + ">"
			}
			return out, true, nil
		case "size":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Map.size expects 0 arguments")
			}
			if size, ok := sObjectFieldMapCanonicalSize(receiver); ok {
				return Int(int64(size)), true, nil
			}
			return Int(int64(len(receiver.Map))), true, nil
		case "isEmpty":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Map.isEmpty expects 0 arguments")
			}
			if size, ok := sObjectFieldMapCanonicalSize(receiver); ok {
				return Bool(size == 0), true, nil
			}
			return Bool(len(receiver.Map) == 0), true, nil
		case "clear":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Map.clear expects 0 arguments")
			}
			receiver.Map = map[string]Value{}
			receiver.MapKeys = map[string]Value{}
			receiver.MapOrder = nil
			if err := vm.storeReceiver(receiverName, receiver); err != nil {
				return Null, true, err
			}
			return Null, true, nil
		case "clone":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Map.clone expects 0 arguments")
			}
			cloned := receiver
			cloned.Ref = newValueRef()
			cloned.Map = make(map[string]Value, len(receiver.Map))
			for key, value := range receiver.Map {
				cloned.Map[key] = value
			}
			if receiver.MapKeys != nil {
				cloned.MapKeys = make(map[string]Value, len(receiver.MapKeys))
				for key, value := range receiver.MapKeys {
					cloned.MapKeys[key] = value
				}
			}
			if receiver.MapOrder != nil {
				cloned.MapOrder = append([]string(nil), receiver.MapOrder...)
			}
			return cloned, true, nil
		case "deepClone":
			if len(args) != 0 {
				return Null, true, unsupportedCallError("Map.deepClone with preserve options")
			}
			return cloneValue(receiver), true, nil
		}
	}
	if value, handled := vm.generatedPlatformInstanceDefault(receiverName, receiver, method, args); handled {
		return value, true, nil
	}
	if receiver.Kind == ValueObject && receiver.Fields != nil {
		if mapField, ok := receiver.Fields["map"]; ok && mapField.Kind == ValueMap {
			proxyName := receiverName
			if proxyName != "" {
				proxyName += ".map"
			}
			return vm.callValueMember(proxyName, mapField, method, args, result)
		}
	}
	if value, handled, err := vm.retrySimpleNameStaticFieldMember(receiverName, receiver, method, args, result); handled || err != nil {
		return value, true, err
	}
	return Null, true, unsupportedCallError(memberCallName(receiverName, receiver.Type, method))
}

func (vm *VM) retrySimpleNameStaticFieldMember(receiverName string, current Value, method string, args []Value, result *Result) (Value, bool, error) {
	if receiverName == "" || strings.Contains(receiverName, ".") || vm.currentClass == "" {
		return Null, false, nil
	}
	if _, declared := vm.VarTypes[receiverName]; declared {
		return Null, false, nil
	}
	field, owner, ok := vm.lookupStaticField(vm.currentClass, receiverName)
	if !ok {
		return Null, false, nil
	}
	if err := vm.checkMemberAccess(owner, field.Access, owner+"."+receiverName, field.Modifiers); err != nil {
		return Null, true, err
	}
	if err := vm.ensureClassInitialized(owner); err != nil {
		return Null, true, err
	}
	field, _, _ = vm.lookupStaticField(owner, receiverName)
	retry := field.Value
	if field.Getter != nil {
		var err error
		retry, err = vm.callGetter(owner, field, Null)
		if err != nil {
			return Null, true, err
		}
	}
	if current.Kind == retry.Kind && current.Type == retry.Type && current.Ref == retry.Ref {
		return Null, false, nil
	}
	switch retry.Kind {
	case ValueMap, ValueList, ValueSet, ValueObject:
		return vm.callValueMember(receiverName, retry, method, args, result)
	case ValueNull:
		if strings.TrimSpace(retry.Type) == "" {
			if strings.TrimSpace(field.Type) != "" {
				retry.Type = field.Type
			}
		}
		if materialized, ok := materializeTypedNullCollection(retry); ok {
			if err := vm.storeReceiver(receiverName, materialized); err != nil {
				return Null, true, err
			}
			return vm.callValueMember(receiverName, materialized, method, args, result)
		}
		return vm.callValueMember(receiverName, retry, method, args, result)
	}
	return Null, false, nil
}

func materializeTypedNullCollection(value Value) (Value, bool) {
	if value.Kind != ValueNull || strings.TrimSpace(value.Type) == "" {
		return Value{}, false
	}
	switch collectionBase(value.Type) {
	case "List":
		return typedList(value.Type), true
	case "Set":
		return typedSet(value.Type), true
	}
	if isMapType(value.Type) {
		return typedMap(value.Type), true
	}
	return Value{}, false
}

func mapLikeMemberName(method string) bool {
	switch canonicalCollectionMemberName("Map", method) {
	case "put", "putAll", "get", "containsKey", "containsValue", "keySet", "values", "remove", "clear", "size", "isEmpty", "clone", "deepClone":
		return true
	default:
		return false
	}
}

func (vm *VM) commerceLocalHarnessInstanceDefault(receiverName string, receiver Value, dispatchType, method string, args []Value) (Value, bool) {
	candidates := []string{dispatchType, receiver.Type, receiver.Static, receiver.Runtime}
	if declaredType := vm.declaredReceiverType(receiverName); declaredType != "" {
		candidates = append(candidates, declaredType)
	}
	for _, candidate := range candidates {
		if !commerceLocalHarnessRuntimeMethod(candidate, method) {
			continue
		}
		generated, ok := vm.generatedPlatformMethodForArgs(candidate, method, args, false)
		if !ok {
			continue
		}
		return vm.generatedPlatformMethodDefaultReturn(generated, receiver, args), true
	}
	return Null, false
}

func memberCallName(receiverName, receiverType, method string) string {
	if receiverName != "" {
		return receiverName + "." + method
	}
	if receiverType != "" {
		return receiverType + "." + method
	}
	return "." + method
}

func runtimeObjectType(value Value) string {
	if value.Runtime != "" {
		return value.Runtime
	}
	return value.Type
}

func canonicalCollectionMemberName(collection, method string) string {
	var known []string
	switch collection {
	case "List":
		known = []string{"add", "addAll", "addToRelationship", "getAddedToRelationship", "getMarkedForDeletion", "markForDelete", "size", "isEmpty", "get", "contains", "indexOf", "clone", "deepClone", "iterator", "sort", "remove", "clear", "set", "getSObjectType"}
	case "Set":
		known = []string{"add", "addAll", "size", "isEmpty", "contains", "containsAll", "remove", "clear", "removeAll", "retainAll", "clone", "deepClone", "iterator"}
	case "Map":
		known = []string{"put", "putAll", "get", "containsKey", "containsValue", "keySet", "values", "remove", "clear", "size", "isEmpty", "clone", "deepClone"}
	}
	for _, candidate := range known {
		if strings.EqualFold(method, candidate) {
			return candidate
		}
	}
	return method
}

func listAppendSObjects(receiver Value, field string, args []Value, context string) (Value, error) {
	if len(args) != 1 || (args[0].Kind != ValueObject && args[0].Kind != ValueList) {
		return Null, fmt.Errorf("%s expects SObject or List<SObject>", context)
	}
	values := []Value{args[0]}
	if args[0].Kind == ValueList {
		values = args[0].List
	}
	if receiver.Fields == nil {
		receiver.Fields = make(map[string]Value)
	}
	list := receiver.Fields[field]
	if list.Kind != ValueList {
		list = List()
		list.Type = "List<SObject>"
	}
	for _, value := range values {
		if value.Kind != ValueObject || !listRelationshipSObjectValue(value) {
			return Null, fmt.Errorf("%s expects SObject or List<SObject>", context)
		}
		list.List = append(list.List, value)
	}
	receiver.Fields[field] = list
	return receiver, nil
}

func listRelationshipValues(receiver Value, field string) Value {
	if receiver.Fields != nil {
		if list, ok := receiver.Fields[field]; ok && list.Kind == ValueList {
			return list
		}
	}
	out := List()
	out.Type = "List<SObject>"
	return out
}

func listRelationshipSObjectValue(value Value) bool {
	return strings.EqualFold(value.Type, "SObject") ||
		isCommonSObjectTypeName(value.Type) ||
		strings.HasSuffix(value.Type, "__c") ||
		strings.HasSuffix(value.Type, "__e") ||
		strings.HasSuffix(value.Type, "__mdt")
}

func canonicalPlatformObjectMemberName(typeName, method string) string {
	if strings.EqualFold(typeName, "TimeZone") && strings.EqualFold(method, "getID") {
		return "getID"
	}
	known := []string{
		"get", "iterator",
		"getQuery",
		"getJobId", "getTriggerId",
		"getAsyncApexJobId", "getRequestId", "getResult", "getException",
		"getDuplicateSignature", "setDuplicateSignature",
		"getMaximumQueueableStackDepth", "setMaximumQueueableStackDepth",
		"getMinimumQueueableDelayInMinutes", "setMinimumQueueableDelayInMinutes",
		"newSObject", "getDescribe", "getRecordTypeInfosByName", "getRecordTypeInfosById",
		"getRecordTypeId",
		"getMap",
		"getName", "getLabel", "getType", "getSoapType",
		"isNillable", "isExternalId", "isUnique", "isEncrypted", "isNameField",
		"getLength", "getPrecision", "getScale", "isHtmlFormatted",
		"getReferenceTo", "getRelationshipName", "getPicklistValues", "getSObjectField",
		"getFields", "getFieldPath", "getRequired", "getDbRequired",
		"getController", "getControllerValues", "isAccessible", "isCreateable", "isUpdateable",
		"getTabs", "isSelected", "getSObjectName", "isCustom", "getIconUrl", "getIcons",
		"getContentType", "getHeight", "getTheme", "getWidth",
		"to15", "to18", "getSObjectType",
		"toStartOfMonth", "toEndOfMonth", "format", "formatGmt", "toString",
		"date", "dateGmt", "time", "timeGmt", "year", "month", "day", "getTime",
		"addDays", "addMonths", "addYears", "addHours", "addMinutes", "addSeconds", "addMilliseconds",
		"daysBetween", "monthsBetween", "isSameDay", "dayOfYear", "daysInMonth", "isLeapYear",
		"equals", "hashCode", "newInstance", "isAssignableFrom", "getNamespace", "getPackageName",
		"send", "toExternalForm", "getProtocol", "getHost", "getAuthority",
		"getPath", "getQuery", "getRef", "getFile", "getPort", "getDefaultPort",
		"addHeader", "getHeader", "getHeaderKeys", "addParameter", "addParam",
		"getParameter", "getParam", "getParameterKeys", "getParamKeys",
		"setStaticResource", "setStatusCode", "setHeader",
		"getId", "getRecord", "save", "quickSave", "delete", "view", "edit",
		"cancel", "reset", "addFields",
		"getRecords", "getSelected", "setSelected", "getPageSize", "setPageSize",
		"getPageNumber", "first", "last", "next", "previous", "getHasNext",
		"getHasPrevious", "getCompleteResult", "getListViewOptions", "setPageNumber", "setFilterId", "getFilterId",
		"setToAddresses", "setCcAddresses", "setBccAddresses", "setFileAttachments",
		"setEntityAttachments", "setDocumentAttachments", "setTargetObjectIds",
		"setBody", "setContentType", "setFileName", "setInline",
		"getBody", "getContentType", "getFileName", "getId", "getInline",
		"setSubject", "setPlainTextBody", "setHtmlBody", "setReplyTo",
		"setSenderDisplayName", "setSaveAsActivity", "setTreatBodiesAsTemplate",
		"setTreatTargetObjectAsRecipient", "setUseSignature", "setBccSender",
		"setOneClickPost", "setUnsubscribeComment", "setUnsubscribeUrls",
		"getToAddresses", "getCcAddresses", "getBccAddresses", "getFileAttachments",
		"getEntityAttachments", "getDocumentAttachments", "getTargetObjectIds",
		"setWhatIds", "setTemplateId", "setDescription", "setOptOutPolicy",
		"setEmailPriority", "setOrgWideEmailAddressId", "setWhatId",
		"getWhatIds", "getTemplateId", "getDescription", "getOptOutPolicy",
		"getSaveAsActivity", "getEmailPriority", "getOrgWideEmailAddressId",
		"getTemplateName", "getUnsubscribeComment", "getUnsubscribeUrls",
		"getOneClickPost", "isTreatBodiesAsTemplate", "isTreatTargetObjectAsRecipient",
		"isUserMail",
		"getActionEnumOrId", "getActionName", "getActionType", "getContextId", "getDefaultValue",
		"getDefaultValueFormulas", "getDefaultValues", "getErrors", "getField", "getFromAddressList",
		"getInReplyToId", "getLayout", "getParameters", "getQuickActionName", "getRecord", "getSuccessMessage",
		"getTargetParentField", "getTargetRecordTypeId", "getTargetSObject", "getTargetSobjectType",
		"getContextSobjectType", "getIds", "isCreated", "isEditableForNew", "isEditableForUpdate",
		"isPlaceholder", "isRequired", "isSuccess", "setContextId", "setIgnoreTemplateSubject",
		"setInsertTemplateBody", "setQuickActionName", "setRecord", "setTemplateId",
	}
	if isExceptionType(typeName) {
		known = append(known,
			"getMessage",
			"setMessage",
			"getNumDml",
			"getDmlType",
			"getDmlMessage",
			"getDmlStatusCode",
			"getDmlFields",
			"getDmlId",
			"getDmlIndex",
			"getInaccessibleFields",
			"getCause",
			"initCause",
			"getDescription",
			"getIndex",
			"getPattern",
			"getTypeName",
			"getLineNumber",
			"getStackTraceString",
			"toString",
		)
	}
	return canonicalStdlibMemberName(method, known...)
}

func sObjectAddErrorMessage(args []Value, name string) (string, error) {
	message, _, err := sObjectAddErrorArgs(args, name)
	return message, err
}

func sObjectAddErrorArgs(args []Value, name string) (string, []string, error) {
	if len(args) < 1 || len(args) > 3 {
		return "", nil, fmt.Errorf("%s expects message, optional field, and optional escapeHtml", name)
	}
	messageArg := args[0]
	fields := []string(nil)
	escapeIndex := 1
	if len(args) >= 2 && args[1].Kind != ValueBool {
		fieldName, ok := sObjectAddErrorFieldName(args[0])
		if !ok {
			return "", nil, fmt.Errorf("%s field expects String or Schema.SObjectField", name)
		}
		fields = []string{fieldName}
		messageArg = args[1]
		escapeIndex = 2
	}
	if len(args) > escapeIndex && args[escapeIndex].Kind != ValueBool {
		return "", nil, fmt.Errorf("%s escapeHtml expects Boolean", name)
	}
	message := messageArg.String()
	if messageArg.Kind == ValueObject {
		if value, ok := messageArg.Fields["message"]; ok {
			message = value.String()
		}
	}
	return message, fields, nil
}

func sObjectAddErrorFieldName(value Value) (string, bool) {
	switch value.Kind {
	case ValueString:
		return value.Text, true
	case ValueObject:
		if strings.EqualFold(value.Type, "Schema.SObjectField") {
			if field, ok := value.Fields["field"]; ok && field.Kind == ValueString {
				return field.Text, true
			}
			if name, ok := value.Fields["Name"]; ok && name.Kind == ValueString {
				return name.Text, true
			}
			if name, ok := value.Fields["name"]; ok && name.Kind == ValueString {
				return name.Text, true
			}
		}
	}
	return "", false
}

func (vm *VM) sObjectFieldExists(typeName, field string) bool {
	if vm.Org == nil {
		return true
	}
	objectName, ok := vm.resolveObjectName(typeName)
	if !ok {
		return true
	}
	if field == "Id" {
		return true
	}
	if _, ok = storage.ResolveFieldName(vm.Org.Objects[objectName].Definition, vm.Org.Namespace, field); ok {
		return true
	}
	return isCustomObjectLikeName(objectName) && isCustomFieldOrRelationshipType(field)
}

func (vm *VM) storeReceiver(receiverName string, value Value) error {
	if receiverName == "" {
		return nil
	}
	if strings.Contains(receiverName, ".") {
		return vm.assign(receiverName, value)
	}
	if _, declared := vm.VarTypes[receiverName]; !declared {
		if this, ok := vm.Globals["this"]; ok && this.Kind == ValueObject {
			if _, _, _, ok := vm.lookupThisFieldRoot(this, receiverName); ok {
				return vm.assign(receiverName, value)
			}
		}
	}
	if _, ok := vm.lookupGlobalName(receiverName); ok {
		return vm.assign(receiverName, value)
	}
	if vm.currentClass != "" {
		if _, _, ok := vm.lookupStaticField(vm.currentClass, receiverName); ok {
			return vm.assign(receiverName, value)
		}
	}
	vm.Globals[receiverName] = value
	return nil
}

func (vm *VM) mapKey(value Value) string {
	if key, ok := vm.apexObjectHashMapKey(value); ok {
		return key
	}
	return mapKey(value)
}

func (vm *VM) apexObjectHashMapKey(value Value) (string, bool) {
	if isStubProxy(value) {
		return "", false
	}
	if value.Kind != ValueObject || value.Type == "" ||
		(sObjectValueType(value.Type) && !vm.userClassShadowsSObjectType(value.Type)) ||
		strings.HasPrefix(value.Type, "Schema.") || platformScalarObject(value.Type) ||
		strings.EqualFold(value.Type, "Type") {
		return "", false
	}
	if key, ok := vm.frameworkQualifiedMethodMapKey(value); ok {
		return key, true
	}
	target, ok, ambiguous := vm.resolveInstanceMethodForArgs(value.Type, "hashCode", nil)
	if !ok || ambiguous || target.Name == "" || strings.EqualFold(target.ClassName, "Object") {
		if value.Ref != 0 {
			return string(ValueObject) + ":" + value.Type + ":ref:" + strconv.FormatUint(value.Ref, 10), true
		}
		return "", false
	}
	result, err := vm.callMethodWithReceiver(target, value, nil, &Result{})
	if err != nil || result.Kind != ValueInt {
		if value.Ref != 0 {
			return string(ValueObject) + ":" + value.Type + ":ref:" + strconv.FormatUint(value.Ref, 10), true
		}
		return "", false
	}
	return string(ValueObject) + ":" + value.Type + ":hash:" + strconv.FormatInt(result.Int, 10), true
}

func (vm *VM) userClassShadowsSObjectType(typeName string) bool {
	class, ok := vm.lookupClass(typeName)
	if !ok || class.SuperClass == "" {
		return false
	}
	return !strings.EqualFold(class.SuperClass, "SObject")
}

func objectStringField(value Value, field string) string {
	_, raw, ok := objectFieldValue(value, field)
	if !ok {
		return ""
	}
	switch raw.Kind {
	case ValueString:
		return raw.Text
	case ValueObject:
		if raw.Type == "String" {
			if text, ok := raw.Fields["value"]; ok && text.Kind == ValueString {
				return text.Text
			}
		}
	}
	return ""
}

func (vm *VM) specialMapLookup(receiver, key Value) (Value, bool) {
	if receiver.Kind != ValueMap || key.Kind != ValueString {
		return Null, false
	}
	if objectName, ok := sObjectFieldMapObjectName(receiver); ok || receiver.Type == "Schema.SObjectFieldMap" {
		if objectName != "" && vm.sObjectFieldMapKeyIsChildRelationship(objectName, key.Text) {
			return Null, true
		}
		for _, alias := range vm.sObjectFieldMapLookupAliases(key.Text) {
			if value, ok := receiver.Map[mapKey(String(alias))]; ok {
				return value, true
			}
		}
		if objectName != "" {
			if vm.canSynthesizeSObjectFieldMapField(objectName) {
				for _, alias := range vm.sObjectFieldMapLookupAliases(key.Text) {
					if lookupField, ok := customRelationshipLookupFieldName(alias); ok {
						if vm.canSynthesizeCustomSObjectFieldMapField(objectName, alias) {
							return vm.sObjectFieldToken(objectName, lookupField), true
						}
						continue
					}
					if isLikelyReferenceIDField(alias) || vm.canSynthesizeCustomSObjectFieldMapField(objectName, alias) {
						return vm.sObjectFieldToken(objectName, alias), true
					}
				}
			}
		}
		return Null, false
	}
	if receiver.Type == "Schema.GlobalDescribeMap" {
		if vm != nil {
			if resolved, ok := vm.resolveGlobalDescribeObjectName(key.Text); ok {
				return sObjectTypeToken(resolved), true
			}
		}
		for _, alias := range vm.schemaDescribeMapAliases(key.Text) {
			if value, ok := receiver.Map[mapKey(String(alias))]; ok {
				return value, true
			}
		}
		return Null, false
	}
	namespace := ""
	if vm != nil && vm.Org != nil {
		namespace = vm.Org.Namespace
	}
	if mapContainsOnlySObjectFieldTokens(receiver) {
		for rawKey, value := range receiver.Map {
			candidate := valueFromMapKey(rawKey)
			if candidate.Kind == ValueString && schemaDescribeMapKeyMatches(namespace, candidate.Text, key.Text) {
				return value, true
			}
		}
	}
	for _, value := range receiver.Map {
		if value.Kind != ValueObject || value.Type != "Schema.RecordTypeInfo" {
			continue
		}
		developerName, ok := value.Fields["developerName"]
		if ok && developerName.Kind == ValueString && strings.EqualFold(developerName.Text, key.Text) {
			return value, true
		}
	}
	return Null, false
}

func (vm *VM) sObjectFieldMapKeyIsChildRelationship(objectName, fieldName string) bool {
	if vm == nil || vm.Org == nil || strings.TrimSpace(objectName) == "" || strings.TrimSpace(fieldName) == "" {
		return false
	}
	aliases := vm.sObjectFieldMapLookupAliases(fieldName)
	for _, relationship := range vm.describeChildRelationships(objectName) {
		if relationship.Kind != ValueObject {
			continue
		}
		name, ok := relationship.Fields["relationshipName"]
		if !ok || name.Kind != ValueString || strings.TrimSpace(name.Text) == "" {
			continue
		}
		for _, alias := range aliases {
			if vmRelationshipNameMatches(vm.Org.Namespace, name.Text, alias) {
				return true
			}
		}
	}
	return false
}

func (vm *VM) sObjectFieldMapDirectValueMatchesKey(receiver Value, encodedKey, fieldName string) bool {
	value, ok := receiver.Map[encodedKey]
	if !ok {
		return false
	}
	canonical, ok := sObjectFieldMapCanonicalFieldName(value)
	if !ok {
		return false
	}
	namespace := ""
	if vm != nil && vm.Org != nil {
		namespace = vm.Org.Namespace
	}
	for _, alias := range vm.sObjectFieldMapLookupAliases(fieldName) {
		if schemaSObjectFieldMapKeyMatches(namespace, canonical, alias) {
			return true
		}
	}
	return false
}

func (vm *VM) specialMapContainsKey(receiver, key Value) bool {
	if receiver.Kind != ValueMap || key.Kind != ValueString {
		return false
	}
	if objectName, ok := sObjectFieldMapObjectName(receiver); ok || receiver.Type == "Schema.SObjectFieldMap" {
		_ = objectName
		for _, alias := range vm.sObjectFieldMapLookupAliases(key.Text) {
			if _, ok := receiver.Map[mapKey(String(alias))]; ok {
				return true
			}
		}
		return false
	}
	if receiver.Type == "Schema.GlobalDescribeMap" {
		if vm != nil {
			if _, ok := vm.resolveGlobalDescribeObjectName(key.Text); ok {
				return true
			}
		}
		for _, alias := range vm.schemaDescribeMapAliases(key.Text) {
			if _, ok := receiver.Map[mapKey(String(alias))]; ok {
				return true
			}
		}
		return false
	}
	namespace := ""
	if vm != nil && vm.Org != nil {
		namespace = vm.Org.Namespace
	}
	if mapContainsOnlySObjectFieldTokens(receiver) {
		for rawKey := range receiver.Map {
			candidate := valueFromMapKey(rawKey)
			if candidate.Kind == ValueString && schemaDescribeMapKeyMatches(namespace, candidate.Text, key.Text) {
				return true
			}
		}
	}
	for _, value := range receiver.Map {
		if value.Kind != ValueObject || value.Type != "Schema.RecordTypeInfo" {
			continue
		}
		developerName, ok := value.Fields["developerName"]
		if ok && developerName.Kind == ValueString && strings.EqualFold(developerName.Text, key.Text) {
			return true
		}
	}
	return false
}

func (vm *VM) namespaceStringMapLookup(receiver Value, key Value) (Value, bool) {
	if receiver.Kind != ValueMap || key.Kind != ValueString {
		return Null, false
	}
	if _, valueType, ok := mapTypeArgs(receiver.Type); ok && strings.EqualFold(valueType, "String") {
		return Null, false
	}
	if !isCustomObjectLikeName(key.Text) && !hasSuffixFold(key.Text, "__mdt") && !hasManagedStringNamespaceToken(key.Text) && strings.TrimSpace(vm.currentCallerNamespace()) == "" {
		return Null, false
	}
	aliases := []string{key.Text, localSchemaName(key.Text)}
	if base, ok := managedStringNamespaceBase(key.Text); ok {
		aliases = append(aliases, base)
		if namespace := strings.TrimSpace(vm.currentCallerNamespace()); namespace != "" {
			aliases = append(aliases, namespace+"__"+base)
		}
	} else if namespace := strings.TrimSpace(vm.currentCallerNamespace()); namespace != "" && !strings.Contains(key.Text, "__") {
		aliases = append(aliases, namespace+"__"+key.Text)
	}
	if vm.Org != nil && vm.Org.Namespace != "" {
		aliases = append(aliases,
			storage.NamespaceTokenName(vm.Org.Namespace, key.Text),
			storage.StripNamespaceToken(vm.Org.Namespace, key.Text),
		)
	}
	seen := make(map[string]struct{}, len(aliases))
	for _, alias := range aliases {
		alias = strings.TrimSpace(alias)
		if alias == "" {
			continue
		}
		normalized := strings.ToLower(alias)
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		if value, ok := receiver.Map[mapKey(String(alias))]; ok {
			return value, true
		}
	}
	return Null, false
}

func hasManagedStringNamespaceToken(value string) bool {
	_, ok := managedStringNamespaceBase(value)
	return ok
}

func managedStringNamespaceBase(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if value == "" || strings.Count(value, "__") != 1 {
		return "", false
	}
	namespace, base, ok := strings.Cut(value, "__")
	if !ok || namespace == "" || base == "" {
		return "", false
	}
	switch strings.ToLower(base) {
	case "c", "e", "r", "mdt":
		return "", false
	}
	return base, true
}

func (vm *VM) canSynthesizeSObjectFieldMapField(objectName string) bool {
	if vm == nil || vm.Org == nil {
		return true
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok {
		canonical = objectName
	}
	state, ok := vm.Org.Objects[canonical]
	if !ok {
		return true
	}
	return len(state.Definition.Fields) == 0 || isCustomObjectLikeName(state.Definition.APIName)
}

func (vm *VM) canSynthesizeCustomSObjectFieldMapField(objectName, fieldName string) bool {
	if lookupField, ok := customRelationshipLookupFieldName(fieldName); ok {
		if vm != nil && vm.Org != nil {
			return vm.inferredCustomFieldReferenceTarget(objectName, lookupField) != ""
		}
		return false
	}
	if !isCustomFieldOrRelationshipType(fieldName) {
		return false
	}
	if vm != nil && vm.Org != nil {
		if target := vm.inferredCustomFieldReferenceTarget(objectName, fieldName); target != "" {
			return true
		}
	}
	return isLikelyNumericCustomField(fieldName)
}

func (vm *VM) inferredCustomFieldReferenceTarget(objectName, fieldName string) string {
	if vm == nil || vm.Org == nil || !hasSuffixFold(fieldName, "__c") {
		return ""
	}
	candidates := []string{fieldName, stripAnyNamespaceToken(fieldName)}
	if strippedNumbered := stripTrailingDigitsFromCustomField(stripAnyNamespaceToken(fieldName)); strippedNumbered != "" {
		candidates = append(candidates, strippedNumbered)
		if namespace := namespaceFromSchemaToken(fieldName); namespace != "" {
			candidates = append(candidates, storage.NamespaceTokenName(namespace, strippedNumbered))
		}
		if namespace := namespaceFromSchemaToken(objectName); namespace != "" {
			candidates = append(candidates, storage.NamespaceTokenName(namespace, strippedNumbered))
		}
	}
	if namespace := namespaceFromSchemaToken(objectName); namespace != "" {
		candidates = append(candidates, storage.NamespaceTokenName(namespace, fieldName))
	}
	if vm.Org.Namespace != "" {
		candidates = append(candidates, storage.NamespaceTokenName(vm.Org.Namespace, fieldName))
	}
	for _, candidate := range candidates {
		if resolved, ok := vm.resolveObjectName(candidate); ok {
			return resolved
		}
	}
	return ""
}

func customRelationshipLookupFieldName(name string) (string, bool) {
	name = strings.TrimSpace(name)
	if dot := strings.LastIndex(name, "."); dot >= 0 && dot+1 < len(name) {
		name = name[dot+1:]
	}
	if !hasSuffixFold(name, "__r") {
		return "", false
	}
	return name[:len(name)-3] + "__c", true
}

func stripTrailingDigitsFromCustomField(fieldName string) string {
	if !hasSuffixFold(fieldName, "__c") {
		return ""
	}
	base := fieldName[:len(fieldName)-3]
	for len(base) > 0 {
		last := base[len(base)-1]
		if last < '0' || last > '9' {
			break
		}
		base = base[:len(base)-1]
	}
	if base == "" || base == fieldName[:len(fieldName)-3] {
		return ""
	}
	return base + "__c"
}

func isLikelyNumericCustomField(fieldName string) bool {
	if !hasSuffixFold(fieldName, "__c") {
		return false
	}
	base := strings.TrimSuffix(stripAnyNamespaceToken(fieldName), "__c")
	base = strings.ToLower(base)
	if base == "" {
		return false
	}
	numericTerms := []string{
		"amount", "balance", "cost", "count", "fee", "mrr", "payment", "price",
		"quantity", "shipping", "subtotal", "tax", "total",
	}
	for _, term := range numericTerms {
		if strings.Contains(base, term) {
			return true
		}
	}
	return false
}

func namespaceFromSchemaToken(name string) string {
	first := strings.Index(name, "__")
	last := strings.LastIndex(name, "__")
	if first <= 0 || first >= last {
		return ""
	}
	return name[:first]
}

func (vm *VM) populatedFieldsMapAliasLookup(receiver, key Value) (Value, bool) {
	if receiver.Kind != ValueMap || key.Kind != ValueString || !strings.HasPrefix(receiver.Runtime, "sobject-populated-fields:") {
		return Null, false
	}
	namespace := ""
	if vm != nil && vm.Org != nil {
		namespace = vm.Org.Namespace
	}
	if namespace == "" {
		return Null, false
	}
	for rawKey, value := range receiver.Map {
		candidate := valueFromMapKey(rawKey)
		if candidate.Kind == ValueString && schemaDescribeMapKeyMatches(namespace, candidate.Text, key.Text) {
			return value, true
		}
	}
	return Null, false
}

func populatedFieldsMapAllowsAliasContains(receiver Value) bool {
	if receiver.Kind != ValueMap || receiver.Fields == nil {
		return false
	}
	marker, ok := receiver.Fields[sobjectPopulatedFieldsAliasContainsField]
	return ok && marker.Kind == ValueBool && marker.Bool
}

func (vm *VM) populatedFieldsKeySetContains(receiver, key Value) (bool, bool) {
	if receiver.Kind != ValueSet || key.Kind != ValueString || !strings.HasPrefix(receiver.Runtime, "sobject-populated-fields:") {
		return false, false
	}
	namespace := ""
	if vm != nil && vm.Org != nil {
		namespace = vm.Org.Namespace
	}
	if namespace == "" {
		return false, false
	}
	for _, candidate := range receiver.Set {
		if candidate.Kind == ValueString && schemaDescribeMapKeyMatches(namespace, candidate.Text, key.Text) {
			return true, true
		}
	}
	return false, true
}

func sObjectFieldMapObjectName(value Value) (string, bool) {
	const prefix = "sobjectfieldmap:"
	if !strings.HasPrefix(value.Runtime, prefix) {
		return "", false
	}
	objectName := strings.TrimSpace(strings.TrimPrefix(value.Runtime, prefix))
	return objectName, objectName != ""
}

func isSObjectFieldMapValue(value Value) bool {
	if value.Kind != ValueMap {
		return false
	}
	if _, ok := sObjectFieldMapObjectName(value); ok {
		return true
	}
	return value.Type == "Schema.SObjectFieldMap"
}

func (vm *VM) sObjectFieldMapCanonicalKeySet(value Value) (Value, bool) {
	if !isSObjectFieldMapValue(value) {
		return Null, false
	}
	out := Set()
	out.Type = "Set<String>"
	seen := map[string]bool{}
	for _, rawKey := range orderedValueMapKeys(value) {
		fieldName, ok := sObjectFieldMapCanonicalFieldName(value.Map[rawKey])
		if !ok {
			continue
		}
		key := strings.ToLower(fieldName)
		if seen[key] {
			continue
		}
		seen[key] = true
		if vm != nil {
			fieldName = vm.describeFieldName(fieldName)
		}
		out.Set = append(out.Set, String(strings.ToLower(fieldName)))
	}
	return out, true
}

func sObjectFieldMapCanonicalValues(value Value) (Value, bool) {
	if !isSObjectFieldMapValue(value) {
		return Null, false
	}
	out := List()
	out.Type = "List<Schema.SObjectField>"
	seen := map[string]bool{}
	for _, rawKey := range orderedValueMapKeys(value) {
		item := value.Map[rawKey]
		fieldName, ok := sObjectFieldMapCanonicalFieldName(item)
		if !ok {
			continue
		}
		key := strings.ToLower(fieldName)
		if seen[key] {
			continue
		}
		seen[key] = true
		out.List = append(out.List, item)
	}
	return out, true
}

func sObjectFieldMapCanonicalSize(value Value) (int, bool) {
	if !isSObjectFieldMapValue(value) {
		return 0, false
	}
	seen := map[string]bool{}
	for _, item := range value.Map {
		fieldName, ok := sObjectFieldMapCanonicalFieldName(item)
		if !ok {
			continue
		}
		seen[strings.ToLower(fieldName)] = true
	}
	return len(seen), true
}

func sObjectFieldMapCanonicalFieldName(value Value) (string, bool) {
	if value.Kind != ValueObject || !strings.EqualFold(value.Type, "Schema.SObjectField") {
		return "", false
	}
	field, ok := value.Fields["field"]
	if !ok || field.Kind != ValueString || strings.TrimSpace(field.Text) == "" {
		return "", false
	}
	return field.Text, true
}

func (vm *VM) sObjectFieldMapLookupAliases(fieldName string) []string {
	seen := map[string]bool{}
	var aliases []string
	add := func(alias string) {
		alias = strings.TrimSpace(alias)
		if alias == "" || seen[alias] {
			return
		}
		seen[alias] = true
		aliases = append(aliases, alias)
		if lowered := strings.ToLower(alias); lowered != alias && !seen[lowered] {
			seen[lowered] = true
			aliases = append(aliases, lowered)
		}
	}
	add(fieldName)
	if dot := strings.LastIndex(fieldName, "."); dot >= 0 && dot+1 < len(fieldName) {
		add(fieldName[dot+1:])
	}
	if vm.Org != nil && vm.Org.Namespace != "" {
		for _, alias := range append([]string(nil), aliases...) {
			add(storage.NamespaceTokenName(vm.Org.Namespace, alias))
			add(storage.StripNamespaceToken(vm.Org.Namespace, alias))
		}
	}
	for _, alias := range append([]string(nil), aliases...) {
		add(stripAnyNamespaceToken(alias))
	}
	return aliases
}

func isLikelyReferenceIDField(fieldName string) bool {
	fieldName = strings.TrimSpace(fieldName)
	return !strings.Contains(fieldName, ".") && len(fieldName) > len("Id") && strings.HasSuffix(fieldName, "Id")
}

func schemaSObjectFieldMapKeyMatches(namespace, canonical, candidate string) bool {
	if schemaDescribeMapKeyMatches(namespace, canonical, candidate) {
		return true
	}
	if dot := strings.LastIndex(candidate, "."); dot >= 0 && dot+1 < len(candidate) {
		return schemaDescribeMapKeyMatches(namespace, canonical, candidate[dot+1:])
	}
	return false
}

func schemaDescribeMapKeyMatches(namespace, canonical, candidate string) bool {
	if strings.EqualFold(canonical, candidate) {
		return true
	}
	if namespace != "" {
		if strings.EqualFold(canonical, storage.StripNamespaceToken(namespace, candidate)) ||
			strings.EqualFold(storage.StripNamespaceToken(namespace, canonical), candidate) {
			return true
		}
	}
	return strings.EqualFold(stripAnyNamespaceToken(canonical), stripAnyNamespaceToken(candidate))
}

func stripAnyNamespaceToken(name string) string {
	first := strings.Index(name, "__")
	if first <= 0 || first+2 >= len(name) {
		return name
	}
	rest := name[first+2:]
	if strings.Contains(rest, "__") {
		return rest
	}
	return name
}

func (vm *VM) resolveGlobalDescribeObjectName(name string) (string, bool) {
	if vm == nil {
		return "", false
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return "", false
	}
	orgNamespace := ""
	if vm.Org != nil {
		orgNamespace = strings.TrimSpace(vm.Org.Namespace)
	}
	namespaces := []string{
		strings.TrimSpace(vm.currentCallerNamespace()),
		orgNamespace,
	}
	if vm.Org != nil && isCustomObjectLikeName(name) && storage.StripAnyNamespaceToken(name) == name {
		for _, namespace := range namespaces {
			if namespace == "" {
				continue
			}
			prefixed := storage.NamespaceTokenName(namespace, name)
			if prefixed == name {
				continue
			}
			if _, ok := vm.Org.Objects[prefixed]; ok {
				return prefixed, true
			}
			for candidate := range vm.Org.Objects {
				if strings.EqualFold(candidate, prefixed) {
					return candidate, true
				}
			}
		}
	}
	if vm.Org != nil {
		if resolved, ok := vm.resolveObjectName(name); ok {
			return resolved, true
		}
	}
	return storage.ResolveKnownStandardObjectName(name)
}

func (vm *VM) objectKeyMapLookup(receiver Value, key Value) (Value, bool, error) {
	if receiver.Kind != ValueMap || len(receiver.Map) == 0 || len(receiver.MapKeys) == 0 {
		return Null, false, nil
	}
	for rawKey, storedKey := range receiver.MapKeys {
		equal, err := vm.mapKeysEqual(storedKey, key)
		if err != nil {
			return Null, false, err
		}
		if equal {
			value, ok := receiver.Map[rawKey]
			return value, ok, nil
		}
	}
	return Null, false, nil
}

func (vm *VM) declaredReceiverIsEnum(receiverName string) bool {
	declaredType := vm.declaredReceiverType(receiverName)
	if declaredType == "" {
		return false
	}
	_, ok := vm.resolveEnumClass(declaredType)
	return ok
}

func (vm *VM) mapKeysEqual(storedKey, lookupKey Value) (bool, error) {
	if equal, ok := vm.frameworkQualifiedMethodKeysEqual(storedKey, lookupKey); ok {
		return equal, nil
	}
	if equal, handled := vm.resolvedEnumValuesEqual(storedKey, lookupKey); handled {
		return equal, nil
	}
	if storedKey.Kind == ValueObject {
		if target, ok, ambiguous := vm.resolveInstanceMethodForArgs(storedKey.Type, "equals", []Value{lookupKey}); ok && !ambiguous {
			value, err := vm.callMethodWithReceiver(target, storedKey, []Value{lookupKey}, &Result{})
			if err != nil {
				return false, err
			}
			if value.Kind == ValueBool {
				return value.Bool, nil
			}
		}
	}
	return storedKey.Equal(lookupKey), nil
}

func mapContainsOnlySObjectFieldTokens(receiver Value) bool {
	if receiver.Kind != ValueMap || len(receiver.Map) == 0 {
		return false
	}
	for _, value := range receiver.Map {
		if value.Kind != ValueObject || value.Type != "Schema.SObjectField" {
			return false
		}
	}
	return true
}

func (vm *VM) propagateCollectionMutation(previous, updated Value) {
	if !sameCollectionType(previous, updated) {
		return
	}
	vm.collectionMutationSeq++
	vm.propagateValueMutationToScope(vm.Globals, previous, updated)
	vm.propagateValueMutationToStatics(previous, updated)
}

func (vm *VM) propagateCollectionMutationToScope(scope map[string]Value, previous, updated Value) {
	vm.propagateValueMutationToScope(scope, previous, updated)
}

func (vm *VM) propagateValueMutationToScope(scope map[string]Value, previous, updated Value) {
	if sameAliasValue(previous, updated) {
		return
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	for name, value := range scope {
		clearRefSeen(seen)
		replaced, changed := replaceValueAlias(value, previous, updated, seen)
		if changed {
			scope[name] = replaced
		}
	}
}

var (
	aliasRefSliceMapPool = sync.Pool{New: func() any { m := make(map[uint64][]string, 8); return &m }}
	aliasRefSetPool      = sync.Pool{New: func() any { m := make(map[uint64]bool, 16); return &m }}
)

func (vm *VM) propagateUpdatedValueAliases(scope map[string]Value, updated Value) {
	if len(scope) == 0 {
		return
	}
	topLevelAliasesPtr := aliasRefSliceMapPool.Get().(*map[uint64][]string)
	topLevelAliases := *topLevelAliasesPtr
	clear(topLevelAliases)
	defer func() {
		// Drop large slices so the pool entry stays compact.
		for k, v := range topLevelAliases {
			if cap(v) > 16 {
				delete(topLevelAliases, k)
			}
		}
		aliasRefSliceMapPool.Put(topLevelAliasesPtr)
	}()
	for name, value := range scope {
		if value.Ref != 0 && value.Ref != updated.Ref {
			topLevelAliases[value.Ref] = append(topLevelAliases[value.Ref], name)
		}
	}
	if len(topLevelAliases) == 0 {
		return
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	var walk func(Value, bool)
	walk = func(value Value, root bool) {
		if value.Ref != 0 {
			if seen[value.Ref] {
				return
			}
			seen[value.Ref] = true
			if !root {
				for _, name := range topLevelAliases[value.Ref] {
					if merged, ok := mergeRicherApexMocksAlias(scope[name], value); ok {
						scope[name] = merged
						continue
					}
					scope[name] = value
				}
			}
		}
		switch value.Kind {
		case ValueObject:
			for _, child := range value.Fields {
				walk(child, false)
			}
		case ValueMap:
			for _, child := range value.Map {
				walk(child, false)
			}
			for _, child := range value.MapKeys {
				walk(child, false)
			}
		case ValueList:
			for _, child := range value.List {
				walk(child, false)
			}
		case ValueSet:
			for _, child := range value.Set {
				walk(child, false)
			}
		}
	}
	walk(updated, true)
}

func mergeRicherApexMocksAlias(existing, replacement Value) (Value, bool) {
	if existing.Kind != ValueObject || replacement.Kind != ValueObject || existing.Ref == 0 || existing.Ref != replacement.Ref {
		return Null, false
	}
	if !strings.EqualFold(frameworkMockSupportType(existing.Type), "ApexMocks") ||
		!strings.EqualFold(frameworkMockSupportType(replacement.Type), "ApexMocks") {
		return Null, false
	}
	if len(existing.Fields) <= len(replacement.Fields) {
		return Null, false
	}
	merged := existing
	if replacement.Type != "" {
		merged.Type = replacement.Type
	}
	if replacement.Static != "" {
		merged.Static = replacement.Static
	}
	if replacement.Runtime != "" {
		merged.Runtime = replacement.Runtime
	}
	if merged.Fields == nil {
		merged.Fields = make(map[string]Value, len(replacement.Fields))
	}
	for key, value := range replacement.Fields {
		merged.Fields[key] = value
	}
	return merged, true
}

func cloneValuePreserveRefs(value Value) Value {
	return cloneValuePreserveRefsSeen(value, make(map[uint64]bool))
}

type aliasSnapshot struct {
	ref  uint64
	kind ValueKind
}

func snapshotAlias(value Value) aliasSnapshot {
	return aliasSnapshot{ref: value.Ref, kind: value.Kind}
}

func (s aliasSnapshot) valid() bool {
	return s.ref != 0
}

func cloneValuePreserveRefsSeen(value Value, seen map[uint64]bool) Value {
	out := value
	if value.Ref != 0 {
		if seen[value.Ref] {
			return out
		}
		seen[value.Ref] = true
		defer delete(seen, value.Ref)
	}
	if value.Fields != nil {
		out.Fields = make(map[string]Value, len(value.Fields))
		for key, child := range value.Fields {
			out.Fields[key] = cloneValuePreserveRefsSeen(child, seen)
		}
	}
	if value.Map != nil {
		out.Map = make(map[string]Value, len(value.Map))
		for key, child := range value.Map {
			out.Map[key] = cloneValuePreserveRefsSeen(child, seen)
		}
	}
	if value.MapKeys != nil {
		out.MapKeys = make(map[string]Value, len(value.MapKeys))
		for key, child := range value.MapKeys {
			out.MapKeys[key] = cloneValuePreserveRefsSeen(child, seen)
		}
	}
	if value.MapOrder != nil {
		out.MapOrder = append([]string(nil), value.MapOrder...)
	}
	if value.List != nil {
		out.List = make([]Value, len(value.List))
		for i, child := range value.List {
			out.List[i] = cloneValuePreserveRefsSeen(child, seen)
		}
	}
	if value.Set != nil {
		out.Set = make([]Value, len(value.Set))
		for i, child := range value.Set {
			out.Set[i] = cloneValuePreserveRefsSeen(child, seen)
		}
	}
	return out
}

func dataWeaveStaticScriptReceiver(receiverName string) bool {
	return strings.EqualFold(strings.TrimSpace(receiverName), "DataWeave.Script") ||
		strings.EqualFold(strings.TrimSpace(receiverName), "dataweave.Script")
}

func (vm *VM) propagateCollectionMutationToStatics(previous, updated Value) {
	vm.propagateValueMutationToStatics(previous, updated)
}

func (vm *VM) propagateValueMutationToStatics(previous, updated Value) {
	if previous.Ref == 0 {
		return
	}
	if sameAliasValue(previous, updated) {
		return
	}
	if vm.staticValueRefs == nil || vm.staticValueRefFields == nil {
		vm.staticValueRefs, vm.staticValueRefFields = vm.collectStaticValueRefs()
	}
	if !vm.staticValueRefs[previous.Ref] {
		return
	}
	locations := vm.staticValueRefFields[previous.Ref]
	if len(locations) == 0 {
		return
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	for _, location := range locations {
		class, ok := vm.Classes[location.ClassName]
		if !ok || class.StaticFields == nil {
			continue
		}
		field, ok := class.StaticFields[location.FieldName]
		if !ok {
			continue
		}
		clearRefSeen(seen)
		replaced, changed := replaceValueAlias(field.Value, previous, updated, seen)
		if !changed {
			continue
		}
		field.Value = replaced
		class.StaticFields[location.FieldName] = field
		vm.Classes[location.ClassName] = class
		vm.rememberStaticValueRefsInField(updated, location)
	}
}

func (vm *VM) propagateAliasSnapshotToScope(scope map[string]Value, previous aliasSnapshot, updated Value) {
	if !previous.valid() {
		return
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	for name, value := range scope {
		clearRefSeen(seen)
		replaced, changed := replaceAliasSnapshot(value, previous, updated, seen)
		if changed {
			scope[name] = replaced
		}
	}
}

func (vm *VM) propagateAliasSnapshotToStatics(previous aliasSnapshot, updated Value) {
	if !previous.valid() {
		return
	}
	if vm.staticValueRefs == nil || vm.staticValueRefFields == nil {
		vm.staticValueRefs, vm.staticValueRefFields = vm.collectStaticValueRefs()
	}
	if !vm.staticValueRefs[previous.ref] {
		return
	}
	locations := vm.staticValueRefFields[previous.ref]
	if len(locations) == 0 {
		return
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	for _, location := range locations {
		class, ok := vm.Classes[location.ClassName]
		if !ok || class.StaticFields == nil {
			continue
		}
		field, ok := class.StaticFields[location.FieldName]
		if !ok {
			continue
		}
		clearRefSeen(seen)
		replaced, changed := replaceAliasSnapshot(field.Value, previous, updated, seen)
		if !changed {
			continue
		}
		field.Value = replaced
		class.StaticFields[location.FieldName] = field
		vm.Classes[location.ClassName] = class
		vm.rememberStaticValueRefsInField(updated, location)
	}
}

func (vm *VM) propagateAliasSnapshotMutationToScope(scope map[string]Value, previous aliasSnapshot, original, updated Value, refreshNestedCollections bool) bool {
	if !scopeHasAnyRef(scope) {
		return false
	}
	if sameAliasListCollectionViewOnly(original, updated) {
		return false
	}
	if refreshNestedCollections && sameBackingAliasRefreshKind(updated.Kind) && vm.propagateTopLevelCollectionAliases(scope, updated) {
		return true
	}
	if refreshNestedCollections && sameBackingAliasRefreshKind(updated.Kind) && vm.propagateCollectionValueAliasToScope(scope, original, updated) {
		return true
	}
	if sameAliasRuntimeBacking(original, updated) {
		if refreshNestedCollections && scopeHasNestedCollectionAliasNeedingRefresh(scope, updated) {
			vm.propagateUpdatedValueAliases(scope, updated)
		}
		return false
	}
	if sameAliasRuntimeData(original, updated) || sameAliasRuntimeDataWithCallerCollectionView(original, updated) {
		if valueHasNestedAliasRef(original, previous.ref, make(map[uint64]bool)) {
			vm.propagateUpdatedValueAliases(scope, updated)
		}
		return false
	}
	vm.propagateAliasSnapshotToScope(scope, previous, updated)
	return true
}

func (vm *VM) propagateTopLevelCollectionAliases(scope map[string]Value, updated Value) bool {
	if updated.Ref == 0 {
		return false
	}
	changed := false
	for name, value := range scope {
		if value.Ref == 0 || value.Ref != updated.Ref || value.Kind != updated.Kind {
			continue
		}
		replacement := updated
		replacement.Type = value.Type
		replacement.Static = value.Static
		replacement.Runtime = value.Runtime
		scope[name] = replacement
		changed = true
	}
	return changed
}

func (vm *VM) propagateCollectionValueAliasToScope(scope map[string]Value, original, updated Value) bool {
	if original.Ref == 0 || original.Ref != updated.Ref || original.Kind != updated.Kind {
		return false
	}
	if sameAliasValue(original, updated) {
		return false
	}
	seenPtr := aliasRefSetPool.Get().(*map[uint64]bool)
	seen := *seenPtr
	clear(seen)
	defer aliasRefSetPool.Put(seenPtr)
	changed := false
	for name, value := range scope {
		clearRefSeen(seen)
		replaced, replacedValue := replaceValueAlias(value, original, updated, seen)
		if replacedValue {
			scope[name] = replaced
			changed = true
		}
	}
	return changed
}

func sameAliasRuntimeBacking(original, updated Value) bool {
	if original.Ref == 0 || original.Ref != updated.Ref || original.Kind != updated.Kind ||
		original.Type != updated.Type || original.Text != updated.Text ||
		original.Static != updated.Static || original.Runtime != updated.Runtime {
		return false
	}
	switch original.Kind {
	case ValueObject:
		return sameMapBacking(original.Fields, updated.Fields)
	case ValueMap:
		return sameMapBacking(original.Map, updated.Map) &&
			sameMapBacking(original.MapKeys, updated.MapKeys) &&
			sameSliceBacking(original.MapOrder, updated.MapOrder)
	case ValueList:
		return sameSliceBacking(original.List, updated.List)
	case ValueSet:
		return sameSliceBacking(original.Set, updated.Set)
	default:
		return false
	}
}

func sameMapBacking[K comparable, V any](left, right map[K]V) bool {
	if len(left) != len(right) {
		return false
	}
	if len(left) == 0 {
		return (left == nil) == (right == nil)
	}
	return reflect.ValueOf(left).Pointer() == reflect.ValueOf(right).Pointer()
}

func sameSliceBacking[T any](left, right []T) bool {
	if len(left) != len(right) {
		return false
	}
	if len(left) == 0 {
		return (left == nil) == (right == nil)
	}
	return reflect.ValueOf(left).Pointer() == reflect.ValueOf(right).Pointer()
}

func scopeHasNestedCollectionAliasNeedingRefresh(scope map[string]Value, updated Value) bool {
	if updated.Ref == 0 || len(scope) == 0 {
		return false
	}
	refs := make(map[uint64]bool)
	for _, value := range scope {
		if value.Ref == 0 || value.Ref == updated.Ref || !sameBackingAliasRefreshKind(value.Kind) {
			continue
		}
		refs[value.Ref] = true
	}
	if len(refs) == 0 {
		return false
	}
	return valueContainsNestedRefInSet(updated, updated.Ref, refs, make(map[uint64]bool))
}

func sameBackingAliasRefreshKind(kind ValueKind) bool {
	switch kind {
	case ValueList, ValueSet, ValueMap:
		return true
	default:
		return false
	}
}

func valueContainsNestedRefInSet(value Value, rootRef uint64, refs map[uint64]bool, seen map[uint64]bool) bool {
	if value.Ref != 0 {
		if seen[value.Ref] {
			return false
		}
		seen[value.Ref] = true
		if value.Ref != rootRef && refs[value.Ref] {
			return true
		}
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			if valueContainsNestedRefInSet(child, rootRef, refs, seen) {
				return true
			}
		}
	case ValueList:
		for _, child := range value.List {
			if valueContainsNestedRefInSet(child, rootRef, refs, seen) {
				return true
			}
		}
	case ValueSet:
		for _, child := range value.Set {
			if valueContainsNestedRefInSet(child, rootRef, refs, seen) {
				return true
			}
		}
	case ValueMap:
		for _, child := range value.Map {
			if valueContainsNestedRefInSet(child, rootRef, refs, seen) {
				return true
			}
		}
		for _, child := range value.MapKeys {
			if valueContainsNestedRefInSet(child, rootRef, refs, seen) {
				return true
			}
		}
	}
	return false
}

// scopeHasAnyRef returns true if any binding in scope carries a non-zero
// reference id. Most scopes during expression evaluation contain only
// primitives or null; this lets us bail before invoking the deep
// sameAliasRuntimeData comparison.
func scopeHasAnyRef(scope map[string]Value) bool {
	for _, value := range scope {
		if value.Ref != 0 {
			return true
		}
	}
	return false
}

func sameAliasListCollectionViewOnly(original, updated Value) bool {
	if original.Ref == 0 || original.Ref != updated.Ref || original.Kind != ValueList || updated.Kind != ValueList {
		return false
	}
	if strings.EqualFold(original.Type, updated.Type) || collectionBase(original.Type) != "List" || collectionBase(updated.Type) != "List" {
		return false
	}
	if len(original.List) != len(updated.List) {
		return false
	}
	return true
}

func sameAliasRuntimeDataWithCallerCollectionView(original, updated Value) bool {
	if original.Ref == 0 || original.Ref != updated.Ref || original.Kind != updated.Kind {
		return false
	}
	switch original.Kind {
	case ValueList, ValueSet, ValueMap:
	default:
		return false
	}
	callerView := updated
	callerView.Type = original.Type
	return sameAliasRuntimeData(original, callerView)
}

func (vm *VM) rememberStaticValueRefs(value Value) {
	if vm.staticValueRefs == nil {
		return
	}
	collectValueRefs(value, vm.staticValueRefs, make(map[uint64]bool))
}

func (vm *VM) rememberStaticValueRefsInField(value Value, location staticFieldRef) {
	if vm.staticValueRefs == nil || vm.staticValueRefFields == nil {
		return
	}
	collectStaticFieldValueRefs(value, vm.staticValueRefs, vm.staticValueRefFields, location, make(map[uint64]bool))
}

func (vm *VM) invalidateStaticValueRefs() {
	vm.staticValueRefs = nil
	vm.staticValueRefFields = nil
}

func (vm *VM) invalidateStaticValueRefsForChange(previous, updated Value) {
	if vm.staticValueRefs == nil {
		return
	}
	vm.invalidateStaticValueRefs()
}

func valueHasRef(value Value, seen map[uint64]bool) bool {
	if value.Ref != 0 {
		if seen[value.Ref] {
			return false
		}
		return true
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			if valueHasRef(child, seen) {
				return true
			}
		}
	case ValueMap:
		for _, child := range value.Map {
			if valueHasRef(child, seen) {
				return true
			}
		}
		for _, child := range value.MapKeys {
			if valueHasRef(child, seen) {
				return true
			}
		}
	case ValueList:
		for _, child := range value.List {
			if valueHasRef(child, seen) {
				return true
			}
		}
	case ValueSet:
		for _, child := range value.Set {
			if valueHasRef(child, seen) {
				return true
			}
		}
	}
	return false
}

func (vm *VM) collectStaticValueRefs() (map[uint64]bool, map[uint64][]staticFieldRef) {
	refs := make(map[uint64]bool)
	fields := make(map[uint64][]staticFieldRef)
	seen := make(map[uint64]bool)
	for className, class := range vm.Classes {
		for fieldName, field := range class.StaticFields {
			clearRefSeen(seen)
			collectStaticFieldValueRefs(field.Value, refs, fields, staticFieldRef{ClassName: className, FieldName: fieldName}, seen)
		}
	}
	return refs, fields
}

func collectValueRefs(value Value, refs, seen map[uint64]bool) {
	if value.Ref != 0 {
		if seen[value.Ref] {
			return
		}
		seen[value.Ref] = true
		refs[value.Ref] = true
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			collectValueRefs(child, refs, seen)
		}
	case ValueMap:
		for _, child := range value.Map {
			collectValueRefs(child, refs, seen)
		}
		for _, child := range value.MapKeys {
			collectValueRefs(child, refs, seen)
		}
	case ValueList:
		for _, child := range value.List {
			collectValueRefs(child, refs, seen)
		}
	case ValueSet:
		for _, child := range value.Set {
			collectValueRefs(child, refs, seen)
		}
	}
}

func collectStaticFieldValueRefs(value Value, refs map[uint64]bool, fields map[uint64][]staticFieldRef, location staticFieldRef, seen map[uint64]bool) {
	if value.Ref != 0 {
		if seen[value.Ref] {
			return
		}
		seen[value.Ref] = true
		refs[value.Ref] = true
		fields[value.Ref] = appendStaticFieldRef(fields[value.Ref], location)
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			collectStaticFieldValueRefs(child, refs, fields, location, seen)
		}
	case ValueMap:
		for _, child := range value.Map {
			collectStaticFieldValueRefs(child, refs, fields, location, seen)
		}
		for _, child := range value.MapKeys {
			collectStaticFieldValueRefs(child, refs, fields, location, seen)
		}
	case ValueList:
		for _, child := range value.List {
			collectStaticFieldValueRefs(child, refs, fields, location, seen)
		}
	case ValueSet:
		for _, child := range value.Set {
			collectStaticFieldValueRefs(child, refs, fields, location, seen)
		}
	}
}

func appendStaticFieldRef(locations []staticFieldRef, location staticFieldRef) []staticFieldRef {
	for _, existing := range locations {
		if existing == location {
			return locations
		}
	}
	return append(locations, location)
}

func replaceCollectionAlias(value, previous, updated Value, seen map[uint64]bool) (Value, bool) {
	return replaceValueAlias(value, previous, updated, seen)
}

func replaceValueAlias(value, previous, updated Value, seen map[uint64]bool) (Value, bool) {
	if previous.Ref == 0 {
		return value, false
	}
	return replaceValueAliasRef(value, previous.Ref, previous.Kind, updated, seen)
}

func replaceAliasSnapshot(value Value, previous aliasSnapshot, updated Value, seen map[uint64]bool) (Value, bool) {
	if !previous.valid() {
		return value, false
	}
	return replaceValueAliasRef(value, previous.ref, previous.kind, updated, seen)
}

func replaceValueAliasRef(value Value, previousRef uint64, previousKind ValueKind, updated Value, seen map[uint64]bool) (Value, bool) {
	if value.Ref != 0 {
		if value.Ref == previousRef && value.Kind == previousKind {
			return updated, true
		}
		if seen[value.Ref] {
			return value, false
		}
		seen[value.Ref] = true
	}
	changed := false
	switch value.Kind {
	case ValueObject:
		if objectFieldsCannotContainAliasRef(value.Fields, previousRef, previousKind) {
			return value, false
		}
		for name, child := range value.Fields {
			replaced, childChanged := replaceValueAliasRef(child, previousRef, previousKind, updated, seen)
			if childChanged {
				value.Fields[name] = replaced
				changed = true
			}
		}
	case ValueMap:
		if mapCannotContainAliasRef(value, previousRef, previousKind) {
			return value, false
		}
		for key, child := range value.Map {
			replaced, childChanged := replaceValueAliasRef(child, previousRef, previousKind, updated, seen)
			if childChanged {
				value.Map[key] = replaced
				changed = true
			}
		}
		for key, child := range value.MapKeys {
			replaced, childChanged := replaceValueAliasRef(child, previousRef, previousKind, updated, seen)
			if childChanged {
				value.MapKeys[key] = replaced
				changed = true
			}
		}
	case ValueList:
		if listCannotContainAliasRef(value.List, previousRef, previousKind) {
			return value, false
		}
		for i, child := range value.List {
			replaced, childChanged := replaceValueAliasRef(child, previousRef, previousKind, updated, seen)
			if childChanged {
				value.List[i] = replaced
				changed = true
			}
		}
	case ValueSet:
		if listCannotContainAliasRef(value.Set, previousRef, previousKind) {
			return value, false
		}
		for i, child := range value.Set {
			replaced, childChanged := replaceValueAliasRef(child, previousRef, previousKind, updated, seen)
			if childChanged {
				value.Set[i] = replaced
				changed = true
			}
		}
	}
	return value, changed
}

func valueContainsAliasRef(value Value, previousRef uint64, previousKind ValueKind, seen map[uint64]bool) bool {
	if previousRef == 0 {
		return false
	}
	if value.Ref != 0 {
		if value.Ref == previousRef && value.Kind == previousKind {
			return true
		}
		if seen[value.Ref] {
			return false
		}
		seen[value.Ref] = true
	}
	switch value.Kind {
	case ValueObject:
		if objectFieldsCannotContainAliasRef(value.Fields, previousRef, previousKind) {
			return false
		}
		for _, child := range value.Fields {
			if valueContainsAliasRef(child, previousRef, previousKind, seen) {
				return true
			}
		}
	case ValueMap:
		if mapCannotContainAliasRef(value, previousRef, previousKind) {
			return false
		}
		for _, child := range value.Map {
			if valueContainsAliasRef(child, previousRef, previousKind, seen) {
				return true
			}
		}
		for _, child := range value.MapKeys {
			if valueContainsAliasRef(child, previousRef, previousKind, seen) {
				return true
			}
		}
	case ValueList:
		if listCannotContainAliasRef(value.List, previousRef, previousKind) {
			return false
		}
		for _, child := range value.List {
			if valueContainsAliasRef(child, previousRef, previousKind, seen) {
				return true
			}
		}
	case ValueSet:
		if listCannotContainAliasRef(value.Set, previousRef, previousKind) {
			return false
		}
		for _, child := range value.Set {
			if valueContainsAliasRef(child, previousRef, previousKind, seen) {
				return true
			}
		}
	}
	return false
}

func listCannotContainObjectRef(values []Value, previousRef uint64) bool {
	return listCannotContainAliasRef(values, previousRef, ValueObject)
}

func listCannotContainAliasRef(values []Value, previousRef uint64, previousKind ValueKind) bool {
	if previousRef == 0 || len(values) == 0 {
		return false
	}
	for _, value := range values {
		if valueCannotContainAliasRef(value, previousRef, previousKind) {
			continue
		}
		if value.Kind != previousKind || value.Ref == 0 {
			return false
		}
		if value.Ref == previousRef {
			return false
		}
	}
	return true
}

func objectFieldsCannotContainObjectRef(fields map[string]Value, previousRef uint64) bool {
	return objectFieldsCannotContainAliasRef(fields, previousRef, ValueObject)
}

func objectFieldsCannotContainAliasRef(fields map[string]Value, previousRef uint64, previousKind ValueKind) bool {
	if previousRef == 0 || len(fields) == 0 {
		return false
	}
	for _, value := range fields {
		if !valueCannotContainAliasRef(value, previousRef, previousKind) {
			return false
		}
	}
	return true
}

func mapCannotContainObjectRef(value Value, previousRef uint64) bool {
	return mapCannotContainAliasRef(value, previousRef, ValueObject)
}

func mapCannotContainAliasRef(value Value, previousRef uint64, previousKind ValueKind) bool {
	if previousRef == 0 || len(value.Map)+len(value.MapKeys) == 0 {
		return false
	}
	for _, child := range value.Map {
		if !valueCannotContainAliasRef(child, previousRef, previousKind) {
			return false
		}
	}
	for _, child := range value.MapKeys {
		if !valueCannotContainAliasRef(child, previousRef, previousKind) {
			return false
		}
	}
	return true
}

func valueCannotContainObjectRef(value Value, previousRef uint64) bool {
	return valueCannotContainAliasRef(value, previousRef, ValueObject)
}

func valueCannotContainAliasRef(value Value, previousRef uint64, previousKind ValueKind) bool {
	if value.Ref == previousRef && value.Kind == previousKind {
		return false
	}
	switch value.Kind {
	case ValueNull, ValueInt, ValueDecimal, ValueBool, ValueString:
		return true
	case ValueObject:
		return value.Ref != previousRef && len(value.Fields) == 0
	case ValueList:
		return value.Ref != previousRef && len(value.List) == 0
	case ValueSet:
		return value.Ref != previousRef && len(value.Set) == 0
	case ValueMap:
		return value.Ref != previousRef && len(value.Map)+len(value.MapKeys) == 0
	default:
		return false
	}
}

func collectionAliasMatch(left, right Value) bool {
	return valueAliasMatch(left, right)
}

func sameAliasValue(left, right Value) bool {
	if left.Ref == 0 || left.Ref != right.Ref || left.Kind != right.Kind {
		return false
	}
	return sameAliasContent(left, right, make(map[[2]uint64]bool))
}

func sameAliasContent(left, right Value, seen map[[2]uint64]bool) bool {
	if left.Kind != right.Kind || left.Type != right.Type || left.Text != right.Text || left.Static != right.Static || left.Runtime != right.Runtime {
		return false
	}
	if left.Ref != 0 && right.Ref != 0 {
		key := [2]uint64{left.Ref, right.Ref}
		if seen[key] {
			return true
		}
		seen[key] = true
	}
	switch left.Kind {
	case ValueObject:
		if len(left.Fields) != len(right.Fields) {
			return false
		}
		for name, leftValue := range left.Fields {
			rightValue, ok := right.Fields[name]
			if !ok || !sameAliasContent(leftValue, rightValue, seen) {
				return false
			}
		}
		return true
	case ValueList:
		if len(left.List) != len(right.List) {
			return false
		}
		for i := range left.List {
			if !sameAliasContent(left.List[i], right.List[i], seen) {
				return false
			}
		}
		return true
	case ValueSet:
		if len(left.Set) != len(right.Set) {
			return false
		}
		rightValues := append([]Value(nil), right.Set...)
		for _, leftValue := range left.Set {
			match := -1
			for i, rightValue := range rightValues {
				if sameAliasContent(leftValue, rightValue, seen) {
					match = i
					break
				}
			}
			if match < 0 {
				return false
			}
			rightValues = append(rightValues[:match], rightValues[match+1:]...)
		}
		return true
	case ValueMap:
		if len(left.Map) != len(right.Map) || len(left.MapKeys) != len(right.MapKeys) {
			return false
		}
		for key, leftValue := range left.Map {
			rightValue, ok := right.Map[key]
			if !ok || !sameAliasContent(leftValue, rightValue, seen) {
				return false
			}
		}
		for key, leftValue := range left.MapKeys {
			rightValue, ok := right.MapKeys[key]
			if !ok || !sameAliasContent(leftValue, rightValue, seen) {
				return false
			}
		}
		return true
	default:
		return left.Equal(right)
	}
}

func sameAliasRuntimeData(left, right Value) bool {
	return sameAliasRuntimeContent(left, right, make(map[[2]uint64]bool))
}

func sameAliasRuntimeContent(left, right Value, seen map[[2]uint64]bool) bool {
	if left.Kind != right.Kind || left.Type != right.Type || left.Text != right.Text ||
		left.Int != right.Int || left.Decimal != right.Decimal || left.Bool != right.Bool {
		return false
	}
	if left.Ref != 0 && right.Ref != 0 && left.Ref != right.Ref {
		return false
	}
	if left.Ref != 0 && right.Ref != 0 {
		key := [2]uint64{left.Ref, right.Ref}
		if seen[key] {
			return true
		}
		seen[key] = true
	}
	switch left.Kind {
	case ValueObject:
		if len(left.Fields) != len(right.Fields) {
			return false
		}
		for name, leftValue := range left.Fields {
			rightValue, ok := right.Fields[name]
			if !ok || !sameAliasRuntimeContent(leftValue, rightValue, seen) {
				return false
			}
		}
		return true
	case ValueList:
		if len(left.List) != len(right.List) {
			return false
		}
		for i := range left.List {
			if !sameAliasRuntimeContent(left.List[i], right.List[i], seen) {
				return false
			}
		}
		return true
	case ValueSet:
		if len(left.Set) != len(right.Set) {
			return false
		}
		rightValues := append([]Value(nil), right.Set...)
		for _, leftValue := range left.Set {
			match := -1
			for i, rightValue := range rightValues {
				if sameAliasRuntimeContent(leftValue, rightValue, seen) {
					match = i
					break
				}
			}
			if match < 0 {
				return false
			}
			rightValues = append(rightValues[:match], rightValues[match+1:]...)
		}
		return true
	case ValueMap:
		if len(left.Map) != len(right.Map) || len(left.MapKeys) != len(right.MapKeys) {
			return false
		}
		for key, leftValue := range left.Map {
			rightValue, ok := right.Map[key]
			if !ok || !sameAliasRuntimeContent(leftValue, rightValue, seen) {
				return false
			}
		}
		for key, leftValue := range left.MapKeys {
			rightValue, ok := right.MapKeys[key]
			if !ok || !sameAliasRuntimeContent(leftValue, rightValue, seen) {
				return false
			}
		}
		return true
	default:
		return left.Equal(right)
	}
}

func valueHasNestedAliasRef(value Value, rootRef uint64, seen map[uint64]bool) bool {
	if value.Ref != 0 {
		if seen[value.Ref] {
			return false
		}
		seen[value.Ref] = true
		if value.Ref != rootRef {
			return true
		}
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			if valueHasNestedAliasRef(child, rootRef, seen) {
				return true
			}
		}
	case ValueList:
		for _, child := range value.List {
			if valueHasNestedAliasRef(child, rootRef, seen) {
				return true
			}
		}
	case ValueSet:
		for _, child := range value.Set {
			if valueHasNestedAliasRef(child, rootRef, seen) {
				return true
			}
		}
	case ValueMap:
		for _, child := range value.Map {
			if valueHasNestedAliasRef(child, rootRef, seen) {
				return true
			}
		}
		for _, child := range value.MapKeys {
			if valueHasNestedAliasRef(child, rootRef, seen) {
				return true
			}
		}
	}
	return false
}

func clearRefSeen(seen map[uint64]bool) {
	for ref := range seen {
		delete(seen, ref)
	}
}

func valueAliasMatch(left, right Value) bool {
	if left.Kind != right.Kind {
		return false
	}
	switch left.Kind {
	case ValueObject, ValueList, ValueSet, ValueMap:
		return left.Ref != 0 && left.Ref == right.Ref
	default:
		return false
	}
}

func valueAliasSnapshotMatch(left aliasSnapshot, right Value) bool {
	return left.valid() && left.kind == right.Kind && left.ref == right.Ref
}

func sameCollectionType(left, right Value) bool {
	if left.Kind != right.Kind || !strings.EqualFold(left.Type, right.Type) {
		return false
	}
	switch left.Kind {
	case ValueList, ValueSet, ValueMap:
		return true
	default:
		return false
	}
}

func (vm *VM) isSObjectType(typeName string) bool {
	if vm.Org == nil {
		return false
	}
	_, ok := vm.resolveObjectName(typeName)
	return ok
}

func (vm *VM) isSObjectLikeType(typeName string) bool {
	if strings.EqualFold(typeName, "sObject") {
		return true
	}
	if strings.EqualFold(typeName, "AggregateResult") {
		return true
	}
	if isCommonSObjectTypeName(typeName) || isCustomObjectLikeName(typeName) {
		return true
	}
	return vm.isSObjectType(typeName)
}

func isStubProxy(receiver Value) bool {
	if receiver.Kind != ValueObject {
		return false
	}
	provider, ok := receiver.Fields["__gladeStubProvider"]
	return ok && provider.Kind == ValueObject
}

func (vm *VM) currentStubProvider(receiver Value) Value {
	provider := receiver.Fields["__gladeStubProvider"]
	if provider.Kind != ValueObject || provider.Ref == 0 {
		return provider
	}
	if current, ok := vm.findValueByRef(provider.Ref); ok && current.Kind == ValueObject {
		if frameworkApexMocksProviderActive(current) {
			return current
		}
		if frameworkApexMocksProviderHasRecorder(current) {
			return current
		}
		if frameworkApexMocksProviderHasRecorder(provider) {
			return provider
		}
		if !stubProviderStateFlagSet(current) {
			if live, liveOK := vm.findLiveStubProvider(provider); liveOK {
				return live
			}
		}
		return current
	}
	if live, ok := vm.findLiveStubProvider(provider); ok && frameworkApexMocksProviderActive(live) {
		return live
	}
	if frameworkApexMocksProviderHasRecorder(provider) {
		if current, ok := vm.findLiveStubProvider(provider); ok {
			return current
		}
		return provider
	}
	if current, ok := vm.findLiveStubProvider(provider); ok {
		return current
	}
	return provider
}

func (vm *VM) findLiveStubProvider(provider Value) (Value, bool) {
	var candidate Value
	found := false
	for _, scope := range vm.liveScopes() {
		for _, value := range scope {
			if value.Kind != ValueObject || !strings.EqualFold(value.Type, provider.Type) {
				continue
			}
			if stubProviderStateFlagSet(value) {
				return value, true
			}
			if !found {
				candidate = value
				found = true
			} else {
				candidate = Null
			}
		}
	}
	return candidate, found && candidate.Kind == ValueObject
}

func stubProviderStateFlagSet(provider Value) bool {
	for _, name := range []string{"Stubbing", "Verifying", "verifying", "Recording"} {
		if _, value, ok := objectFieldValue(provider, name); ok && value.Kind == ValueBool && value.Bool {
			return true
		}
	}
	return false
}

func (vm *VM) findValueByRef(ref uint64) (Value, bool) {
	if ref == 0 {
		return Null, false
	}
	for _, scope := range vm.liveScopes() {
		if value, ok := directValueByRefInScope(scope, ref); ok {
			return value, true
		}
	}
	if value, ok := vm.staticFieldValueByRef(ref); ok {
		return value, true
	}
	for _, scope := range vm.liveScopes() {
		if value, ok := findValueByRefInScope(scope, ref, make(map[uint64]bool)); ok {
			return value, true
		}
	}
	if value, ok := vm.scanStaticFieldValueByRef(ref); ok {
		return value, true
	}
	return Null, false
}

// staticFieldValueByRef consults the per-VM reverse index built by
// collectStaticValueRefs. It avoids scanning every class for every lookup;
// corpusthree profiles showed findValueByRef at 184 s cum / 15 % CPU when this
// walked all classes × all static fields per ref.
func (vm *VM) staticFieldValueByRef(ref uint64) (Value, bool) {
	if ref == 0 {
		return Null, false
	}
	if vm.staticValueRefs == nil || vm.staticValueRefFields == nil {
		vm.staticValueRefs, vm.staticValueRefFields = vm.collectStaticValueRefs()
	}
	if !vm.staticValueRefs[ref] {
		return Null, false
	}
	for _, location := range vm.staticValueRefFields[ref] {
		class, ok := vm.Classes[location.ClassName]
		if !ok {
			continue
		}
		field, ok := class.StaticFields[location.FieldName]
		if !ok {
			continue
		}
		if field.Value.Ref == ref {
			return field.Value, true
		}
		if value, ok := findValueByRef(field.Value, ref, make(map[uint64]bool)); ok {
			return value, true
		}
	}
	return Null, false
}

func (vm *VM) scanStaticFieldValueByRef(ref uint64) (Value, bool) {
	for _, class := range vm.Classes {
		for _, field := range class.StaticFields {
			if field.Value.Ref == ref {
				return field.Value, true
			}
			if value, ok := findValueByRef(field.Value, ref, make(map[uint64]bool)); ok {
				return value, true
			}
		}
	}
	return Null, false
}

func (vm *VM) liveScopes() []map[string]Value {
	scopes := make([]map[string]Value, 0, len(vm.scopeStack)+1)
	scopes = append(scopes, vm.Globals)
	for i := len(vm.scopeStack) - 1; i >= 0; i-- {
		scopes = append(scopes, vm.scopeStack[i])
	}
	return scopes
}

func directValueByRefInScope(scope map[string]Value, ref uint64) (Value, bool) {
	for _, value := range scope {
		if value.Ref == ref {
			return value, true
		}
	}
	return Null, false
}

func findValueByRefInScope(scope map[string]Value, ref uint64, seen map[uint64]bool) (Value, bool) {
	for _, value := range scope {
		if found, ok := findValueByRef(value, ref, seen); ok {
			return found, true
		}
	}
	return Null, false
}

func findValueByRef(value Value, ref uint64, seen map[uint64]bool) (Value, bool) {
	if value.Ref != 0 {
		if value.Ref == ref {
			return value, true
		}
		if seen[value.Ref] {
			return Null, false
		}
		seen[value.Ref] = true
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			if found, ok := findValueByRef(child, ref, seen); ok {
				return found, true
			}
		}
	case ValueMap:
		for _, child := range value.Map {
			if found, ok := findValueByRef(child, ref, seen); ok {
				return found, true
			}
		}
		for _, child := range value.MapKeys {
			if found, ok := findValueByRef(child, ref, seen); ok {
				return found, true
			}
		}
	case ValueList:
		for _, child := range value.List {
			if found, ok := findValueByRef(child, ref, seen); ok {
				return found, true
			}
		}
	case ValueSet:
		for _, child := range value.Set {
			if found, ok := findValueByRef(child, ref, seen); ok {
				return found, true
			}
		}
	}
	return Null, false
}

func (vm *VM) callStubProxyMember(receiver Value, method string, args []Value, result *Result) (Value, bool, error) {
	target, ok, ambiguous := vm.resolveInstanceMethodForArgs(receiver.Type, method, args)
	if ambiguous {
		target, ok = vm.firstRegisteredMethodByArity(receiver.Type, method, args)
		if !ok {
			return Null, true, vm.ambiguousOverloadError(receiver.Type+"."+method, args)
		}
	}
	if !ok {
		target, ok, ambiguous = vm.resolveInstanceMethodByArity(receiver.Type, method, len(args))
		if ambiguous {
			ok = target.Name != ""
			if !ok {
				return Null, true, vm.ambiguousOverloadError(receiver.Type+"."+method, args)
			}
		}
	}
	if !ok {
		if vm.isSObjectLikeType(receiver.Type) && sObjectMemberCallShapeSupported(method, args) {
			if value, handled, err := vm.callSObjectMember(receiver, method, args); handled || err != nil {
				return value, true, err
			}
		}
		if value, handled, err := callObjectMember(receiver, method, args); handled || err != nil {
			return value, true, err
		}
		return vm.callStubProxyDynamicMember(receiver, method, args, result)
	}
	if !stubProxyCanInterceptMethod(target) {
		return Null, false, nil
	}
	provider := vm.currentStubProvider(receiver)
	paramTypes := make([]Value, 0, len(target.Params))
	paramNames := make([]Value, 0, len(target.Params))
	for _, param := range target.Params {
		paramTypes = append(paramTypes, platformScalar("Type", vm.resolveTypeNameInClass(target.ClassName, param.Type)))
		paramNames = append(paramNames, String(param.Name))
	}
	returnType := vm.resolveTypeNameInClass(target.ClassName, target.ReturnType)
	if returnType == "" {
		returnType = "Object"
	}
	metadataArgs := []Value{
		receiver,
		String(apexMethodMemberName(target.Name)),
		platformScalar("Type", returnType),
		{Kind: ValueList, Type: "List<Type>", List: paramTypes},
		{Kind: ValueList, Type: "List<String>", List: paramNames},
		{Kind: ValueList, Type: "List<Object>", List: append([]Value(nil), args...)},
	}
	recordedBefore := vm.frameworkStubInvocationCount(receiver, target)
	handler, ok, ambiguous := vm.resolveInstanceMethodForArgs(provider.Type, "handleMethodCall", metadataArgs)
	if ambiguous {
		return Null, true, vm.ambiguousOverloadError(provider.Type+".handleMethodCall", metadataArgs)
	}
	if !ok {
		return Null, true, fmt.Errorf("StubProvider %s must implement handleMethodCall", provider.Type)
	}
	recordingBefore := vm.stubProviderRecordingMode(provider)
	value, err := vm.callMethodWithReceiver(handler, provider, metadataArgs, result)
	if err != nil {
		return Null, true, err
	}
	provider = vm.currentStubProvider(receiver)
	if !recordingBefore && !vm.stubProviderRecordingMode(provider) && vm.frameworkStubInvocationCount(receiver, target) <= recordedBefore {
		if err := vm.frameworkRecordStubInvocation(receiver, target, args); err != nil {
			return Null, true, err
		}
	}
	if value.Kind == ValueNull && !vm.stubProviderRecordingMode(provider) {
		if fallback, ok, err := vm.unstubbedFrameworkMockReturnFallback(receiver, method, target, args, result); ok || err != nil {
			return fallback, true, err
		}
	}
	if value.Kind == ValueNull && stubReturnCanUseReceiver(target.ReturnType, receiver) && !vm.stubProviderRecordingMode(provider) {
		return receiver, true, nil
	}
	if target.ReturnType == "" || strings.EqualFold(target.ReturnType, "void") {
		return Null, true, nil
	}
	coerced, err := vm.coerceAssignable(target.ReturnType, value)
	if err != nil {
		if fallback, ok := frameworkMismatchedStubReturnFallback(target.ReturnType, value, provider); ok {
			return fallback, true, nil
		}
		return Null, true, fmt.Errorf("stubbed %s.%s return: %w", receiver.Type, method, err)
	}
	coerced = normalizeFrameworkStubReturnValue(target.ReturnType, coerced, provider)
	return coerced, true, nil
}

func sObjectMemberCallShapeSupported(method string, args []Value) bool {
	method = canonicalStdlibMemberName(method,
		"addError", "hasErrors", "getErrors", "get", "put", "putSObject", "isSet", "clear",
		"getPopulatedFieldsAsMap", "getSObjectType", "getSObjects", "getQuickActionName",
		"getAll", "getInstance", "getOrgDefaults", "getValues", "recalculateFormulas",
	)
	switch method {
	case "addError":
		return len(args) >= 1 && len(args) <= 3
	case "hasErrors", "getErrors", "clear", "getPopulatedFieldsAsMap", "getSObjectType", "getAll", "getOrgDefaults", "getValues", "recalculateFormulas":
		return len(args) == 0
	case "get", "isSet", "getSObjects", "getQuickActionName", "getInstance":
		return len(args) == 1
	case "put", "putSObject":
		return len(args) == 2
	default:
		return false
	}
}

func (vm *VM) callStubProxyDynamicMember(receiver Value, method string, args []Value, result *Result) (Value, bool, error) {
	provider := vm.currentStubProvider(receiver)
	paramTypes := make([]Value, 0, len(args))
	paramNames := make([]Value, 0, len(args))
	for i, arg := range args {
		paramTypes = append(paramTypes, platformScalar("Type", valueTypeName(arg)))
		paramNames = append(paramNames, String(fmt.Sprintf("arg%d", i)))
	}
	metadataArgs := []Value{
		receiver,
		String(apexMethodMemberName(method)),
		platformScalar("Type", "Object"),
		{Kind: ValueList, Type: "List<Type>", List: paramTypes},
		{Kind: ValueList, Type: "List<String>", List: paramNames},
		{Kind: ValueList, Type: "List<Object>", List: append([]Value(nil), args...)},
	}
	handler, ok, ambiguous := vm.resolveInstanceMethodForArgs(provider.Type, "handleMethodCall", metadataArgs)
	if ambiguous {
		return Null, true, vm.ambiguousOverloadError(provider.Type+".handleMethodCall", metadataArgs)
	}
	if !ok {
		return Null, true, fmt.Errorf("StubProvider %s must implement handleMethodCall", provider.Type)
	}
	value, err := vm.callMethodWithReceiver(handler, provider, metadataArgs, result)
	if err != nil {
		return Null, true, err
	}
	return value, true, nil
}

func (vm *VM) unstubbedDatasetServiceListFallback(receiverType, method string, target Method) (Value, bool) {
	if !hasSuffixFold(shortTypeName(receiverType), "DatasetService") {
		return Null, false
	}
	if !strings.EqualFold(method, "getDataSetMetadataByTag") && !strings.EqualFold(method, "getDataSetMetadataByTags") {
		return Null, false
	}
	returnType := vm.resolveTypeNameInClass(target.ClassName, target.ReturnType)
	if collectionBase(returnType) != "List" {
		return Null, false
	}
	return typedList(returnType), true
}

func (vm *VM) unstubbedSchemaServiceFallback(receiverType, method string, args []Value) (Value, bool) {
	if !hasSuffixFold(shortTypeName(receiverType), "SchemaService") {
		return Null, false
	}
	switch {
	case strings.EqualFold(method, "getDescribeResult") && len(args) == 1:
		objectName := ""
		switch {
		case args[0].Kind == ValueObject && isSObjectTypeToken(args[0]):
			if name, ok := sObjectTypeTokenObjectName(args[0]); ok {
				objectName = name
			}
		case args[0].Kind == ValueString:
			objectName = args[0].Text
		}
		if objectName == "" {
			return Null, false
		}
		canonical, definition, ok := vm.describeObjectDefinition(objectName)
		if !ok {
			return Null, false
		}
		return vm.describeSObjectValue(canonical, definition), true
	case strings.EqualFold(method, "getSObjectTypeByName") && len(args) == 1 && args[0].Kind == ValueString:
		if token, ok := vm.sObjectTypeTokenForName(args[0].Text); ok {
			return token, true
		}
	case strings.EqualFold(method, "getSObjectField") && len(args) == 2 && args[0].Kind == ValueString && args[1].Kind == ValueString:
		return sObjectFieldToken(args[0].Text, args[1].Text), true
	}
	return Null, false
}

func (vm *VM) unstubbedUnitOfWorkFallbackType(receiverType, method string, target Method) (string, bool) {
	if !strings.EqualFold(method, "getInstance") {
		return "", false
	}
	if !hasSuffixFold(shortTypeName(receiverType), "unitofworkservice") {
		return "", false
	}
	returnType := vm.resolveTypeNameInClass(target.ClassName, target.ReturnType)
	returnShort := shortTypeName(returnType)
	if len(returnShort) < 2 || returnShort[0] != 'I' || !hasSuffixFold(returnShort, "unitofwork") {
		return "", false
	}
	concreteShort := returnShort[1:]
	qualifier := typeQualifier(returnType)
	if qualifier == "" {
		qualifier = typeQualifier(receiverType)
	}
	concreteType := qualifier + concreteShort
	if _, ok := vm.resolveClassName(concreteType); ok {
		return concreteType, true
	}
	if qualifier != "" {
		if _, ok := vm.resolveClassName(concreteShort); ok {
			return concreteShort, true
		}
	}
	return "", false
}

func typeQualifier(typeName string) string {
	if i := strings.LastIndex(typeName, "."); i >= 0 {
		return typeName[:i+1]
	}
	return ""
}

func (vm *VM) callManagedAPIChain(callee string, args []Value) (Value, bool, error) {
	parts := strings.Split(callee, ".")
	if len(parts) < 4 {
		return Null, false, nil
	}
	method := parts[len(parts)-1]
	version := parts[len(parts)-2]
	apiClass := parts[len(parts)-3]
	namespace := strings.Join(parts[:len(parts)-3], ".")
	if namespace == "" || !managedAPIVersionToken(version) || !strings.HasSuffix(apiClass, "Api") {
		return Null, false, nil
	}
	if _, ok := vm.resolveClassName(namespace + "." + apiClass); ok {
		return Null, false, nil
	}
	if generatedPlatformTypeName(namespace + "." + apiClass) {
		return Null, false, nil
	}
	if !looksManagedQualifiedType(namespace + "." + apiClass) {
		return Null, false, nil
	}
	name := strings.ToLower(apexMethodMemberName(method))
	switch {
	case strings.HasPrefix(name, "setmock"):
		return Null, true, nil
	case strings.HasPrefix(name, "is") || strings.HasPrefix(name, "has") || strings.HasPrefix(name, "can") || strings.HasPrefix(name, "should"):
		return Bool(false), true, nil
	}
	if len(args) != 0 {
		return Null, false, nil
	}
	return Object(namespace + "." + apiClass + managedAPIVersionName(version) + exportedMemberName(method)), true, nil
}

func (vm *VM) callManagedSingletonChain(callee string, args []Value) (Value, bool, error) {
	parts := strings.Split(callee, ".")
	if len(parts) < 4 {
		return Null, false, nil
	}
	method := parts[len(parts)-1]
	property := parts[len(parts)-2]
	className := strings.Join(parts[:len(parts)-2], ".")
	if !strings.EqualFold(property, "Instance") || !looksManagedQualifiedType(className) {
		return Null, false, nil
	}
	if _, ok := vm.resolveClassName(className); ok {
		return Null, false, nil
	}
	if generatedPlatformTypeName(className) {
		return Null, false, nil
	}
	return managedPassiveReturnForMethod(className, method, args)
}

func (vm *VM) callManagedStaticFactory(typeName, method string, args []Value, result *Result) (Value, bool, error) {
	if !looksManagedQualifiedType(typeName) {
		return Null, false, nil
	}
	if _, ok := vm.resolveClassName(typeName); ok {
		return Null, false, nil
	}
	if generatedPlatformTypeName(typeName) {
		return Null, false, nil
	}
	name := strings.ToLower(apexMethodMemberName(method))
	switch {
	case strings.EqualFold(name, "newinstance"), strings.HasPrefix(name, "create"), strings.HasPrefix(name, "from"):
		return Object(typeName), true, nil
	default:
		return managedPassiveReturnForMethod(typeName, method, args)
	}
}

func managedQualifiedTypeParts(typeName string) (string, string, bool) {
	namespace, className, ok := strings.Cut(typeName, ".")
	namespace = strings.TrimSpace(namespace)
	className = strings.TrimSpace(className)
	return namespace, className, ok && namespace != "" && className != ""
}

func (vm *VM) callManagedPassiveMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	if receiver.Kind != ValueObject || !looksManagedQualifiedType(receiver.Type) {
		return Null, receiver, false, false, nil
	}
	if generatedPlatformTypeName(receiver.Type) {
		return Null, receiver, false, false, nil
	}
	if _, ok := vm.resolveClassName(receiver.Type); ok {
		return Null, receiver, false, false, nil
	}
	value, handled, err := managedPassiveReturnForMethod(receiver.Type, method, args)
	if handled || err != nil {
		if value.Kind == ValueObject && strings.EqualFold(value.Type, receiver.Type) {
			value = receiver
		}
		return value, receiver, false, true, err
	}
	return Null, receiver, false, false, nil
}

func (vm *VM) callManagedPassiveMissingMember(receiver Value, method string, args []Value) (Value, bool, error) {
	if receiver.Kind != ValueObject || !looksManagedQualifiedType(receiver.Type) || generatedPlatformTypeName(receiver.Type) {
		return Null, false, nil
	}
	return managedPassiveReturnForMethod(receiver.Type, method, args)
}

func generatedPlatformTypeName(typeName string) bool {
	_, ok := generatedPlatformTypeIndex[strings.ToLower(typeName)]
	return ok
}

func managedPassiveReturnForMethod(typeName, method string, args []Value) (Value, bool, error) {
	name := strings.ToLower(apexMethodMemberName(method))
	switch {
	case strings.EqualFold(name, "enter"):
		return Null, true, nil
	case strings.HasPrefix(name, "with"):
		return Object(typeName), true, nil
	case strings.HasPrefix(name, "setmock"):
		return Null, true, nil
	case (strings.EqualFold(name, "getbyid") || strings.EqualFold(name, "getbyids")) && len(args) != 0:
		return List(), true, nil
	case strings.EqualFold(name, "getisocode"):
		return String(""), true, nil
	case strings.HasPrefix(name, "get") && strings.HasSuffix(name, "id"):
		return platformScalar("Id", "001000000000001AAA"), true, nil
	case strings.HasPrefix(name, "get") && strings.HasSuffix(name, "quantity"):
		return Int(0), true, nil
	case strings.HasPrefix(name, "is") || strings.HasPrefix(name, "has") || strings.HasPrefix(name, "can") || strings.HasPrefix(name, "should"):
		return Bool(false), true, nil
	default:
		return Null, false, nil
	}
}

func managedPassiveFieldDefault(field string) Value {
	switch strings.ToLower(strings.TrimSpace(field)) {
	case "requests", "responses", "items", "records", "results", "errors":
		return List()
	default:
		return Null
	}
}

func managedAPIVersionToken(version string) bool {
	if len(version) < 2 || version[0] != 'v' && version[0] != 'V' {
		return false
	}
	for _, r := range version[1:] {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func managedAPIVersionName(version string) string {
	if version == "" {
		return ""
	}
	return "V" + version[1:]
}

func managedAPIVersionedTypeAssignable(source, target string) bool {
	sourceNamespace, sourceLocal, ok := strings.Cut(source, ".")
	if !ok {
		return false
	}
	targetNamespace, targetLocal, ok := strings.Cut(target, ".")
	if !ok || !strings.EqualFold(sourceNamespace, targetNamespace) {
		return false
	}
	return strings.EqualFold(stripManagedAPIVersionToken(sourceLocal), stripManagedAPIVersionToken(targetLocal))
}

func stripManagedAPIVersionToken(name string) string {
	for i := 0; i < len(name); i++ {
		if name[i] != 'V' && name[i] != 'v' {
			continue
		}
		j := i + 1
		for j < len(name) && name[j] >= '0' && name[j] <= '9' {
			j++
		}
		if j > i+1 {
			return name[:i] + name[j:]
		}
	}
	return name
}

func exportedMemberName(name string) string {
	name = apexMethodMemberName(name)
	if name == "" {
		return ""
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

func looksManagedQualifiedType(typeName string) bool {
	namespace, local, ok := strings.Cut(typeName, ".")
	if !ok || strings.TrimSpace(namespace) == "" || strings.TrimSpace(local) == "" {
		return false
	}
	switch strings.ToLower(namespace) {
	case "apex", "apexpages", "auth", "cache", "canvas", "component", "connectapi",
		"database", "dom", "eventbus", "metadata", "messaging", "process", "quickaction",
		"schema", "search", "site", "support", "system", "test", "userprovisioning",
		"visualeditor", "wave":
		return false
	default:
		return true
	}
}

func objectBoolField(object Value, name string) bool {
	_, value, ok := objectFieldValue(object, name)
	return ok && value.Kind == ValueBool && value.Bool
}

func valuesFromMap(value Value) []Value {
	if value.Kind != ValueMap {
		return nil
	}
	out := make([]Value, 0, len(value.Map))
	for _, key := range orderedValueMapKeys(value) {
		out = append(out, value.Map[key])
	}
	return out
}

func withConcreteSObjectListRuntime(records Value) Value {
	if records.Kind != ValueList {
		return records
	}
	objectName := ""
	if elementType, ok := collectionElementType(records.Type); ok && !strings.EqualFold(elementType, "SObject") {
		objectName = elementType
	}
	if objectName == "" {
		for _, item := range records.List {
			if item.Kind == ValueObject && item.Type != "" && !strings.EqualFold(item.Type, "Object") && !strings.EqualFold(item.Type, "SObject") {
				objectName = item.Type
				break
			}
		}
	}
	if objectName == "" {
		return records
	}
	records.Runtime = "List<" + objectName + ">"
	if records.Static == "" {
		records.Static = records.Type
	}
	return records
}

func triggerBool(values map[string]Value, name string) bool {
	if values == nil {
		return false
	}
	if value, ok := values[name]; ok && value.Kind == ValueBool {
		return value.Bool
	}
	for candidate, value := range values {
		if strings.EqualFold(candidate, name) && value.Kind == ValueBool {
			return value.Bool
		}
	}
	return false
}

func isArgumentCaptorAnyObjectType(typeName string) bool {
	name := strings.ToLower(strings.TrimSpace(typeName))
	return strings.HasSuffix(name, "argumentcaptor.anyobject")
}

func (vm *VM) isSObjectUnitOfWorkRuntimeType(typeName string) bool {
	if vm.isSObjectUnitOfWorkBaseType(typeName) {
		return true
	}
	for current := typeName; current != ""; {
		class, ok := vm.Classes[current]
		if !ok {
			return false
		}
		if vm.isSObjectUnitOfWorkBaseType(class.SuperClass) {
			return true
		}
		current = class.SuperClass
	}
	return false
}

func (vm *VM) isSObjectUnitOfWorkBaseType(typeName string) bool {
	if strings.EqualFold(typeName, "framework_SObjectUnitOfWork") {
		return true
	}
	return strings.EqualFold(typeName, "SObjectUnitOfWork") || hasSuffixFold(typeName, "_sobjectunitofwork")
}

func (vm *VM) resolveObjectBucketKey(bucket Value, objectName string) string {
	key := mapKey(String(objectName))
	if _, ok := bucket.Map[key]; ok {
		return key
	}
	normalizedWanted := strings.ToLower(stripAnyNamespaceToken(objectName))
	for existingKey, existingValue := range bucket.MapKeys {
		if existingValue.Kind != ValueString {
			continue
		}
		if strings.EqualFold(existingValue.Text, objectName) {
			return existingKey
		}
		if strings.EqualFold(stripAnyNamespaceToken(existingValue.Text), normalizedWanted) {
			return existingKey
		}
	}
	return key
}

func (vm *VM) canonicalSObjectValueType(record Value) string {
	objectName := record.Type
	if vm.Org != nil {
		if canonical, ok := vm.resolveObjectName(objectName); ok {
			return canonical
		}
	}
	return objectName
}

func sObjectIDValue(record Value) Value {
	if value, ok := record.Fields["Id"]; ok && value.Kind != ValueNull {
		return value
	}
	for field, value := range record.Fields {
		if strings.EqualFold(field, "Id") && value.Kind != ValueNull {
			return value
		}
	}
	return Null
}

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

type frameworkSObjectUnitOfWorkRecordBucket struct {
	objectName string
	records    Value
}

func mergeSparseSObjectUpdate(existing, update Value) Value {
	for field, value := range update.Fields {
		if strings.EqualFold(field, "Id") || isInternalSObjectField(field) {
			continue
		}
		setExplicitSObjectField(&existing, field, value)
	}
	return existing
}

func sObjectTypeTokenObjectName(value Value) (string, bool) {
	_, objectName, ok := objectFieldValue(value, "object")
	return objectName.Text, ok && objectName.Kind == ValueString
}

func (vm *VM) callStackHasFieldInitializerForType(typeName string) bool {
	typeName = strings.ToLower(typeName)
	for _, frame := range vm.callStack {
		symbol := strings.ToLower(frame.Symbol)
		if strings.HasPrefix(symbol, typeName+".<field_init>.") {
			return true
		}
	}
	return false
}

func (vm *VM) callStackHasFieldInitializer() bool {
	for _, frame := range vm.callStack {
		if strings.Contains(strings.ToLower(frame.Symbol), ".<field_init>.") {
			return true
		}
	}
	return false
}

func isSelectorMockType(typeName string) bool {
	typeName = strings.ToLower(typeName)
	if strings.Contains(typeName, "selector") {
		return true
	}
	return strings.Contains(typeName, "__sfdc_apexstub") && strings.Contains(typeName, "selector")
}

func stubReturnCanUseReceiver(returnType string, receiver Value) bool {
	if receiver.Kind != ValueObject || strings.TrimSpace(returnType) == "" || strings.EqualFold(returnType, "void") {
		return false
	}
	return strings.EqualFold(returnType, receiver.Type)
}

func stubCollectionDefaultValue(returnType string) (Value, bool) {
	base := collectionBase(returnType)
	switch base {
	case "List":
		value := List()
		value.Type = returnType
		return value, true
	case "Set":
		value := Set()
		value.Type = returnType
		return value, true
	case "Map":
		value := typedMap(returnType)
		return value, true
	default:
		return Null, false
	}
}

func (vm *VM) callSObjectMember(receiver Value, method string, args []Value) (Value, bool, error) {
	method = canonicalStdlibMemberName(method,
		"addError", "hasErrors", "getErrors", "get", "put", "putSObject", "isSet", "clear",
		"getPopulatedFieldsAsMap", "getSObjectType", "getSObjects", "getQuickActionName",
		"getAll", "getInstance", "getOrgDefaults", "getValues", "recalculateFormulas",
	)
	switch method {
	case "addError":
		if reason, ok := sobjectReadOnlyReason(receiver); ok {
			return Null, true, fmt.Errorf("cannot modify read-only %s", reason)
		}
		message, fields, err := sObjectAddErrorArgs(args, "SObject.addError")
		if err != nil {
			return Null, true, err
		}
		addSObjectError(&receiver, message, fields)
		return Null, true, nil
	case "hasErrors":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("SObject.hasErrors expects 0 arguments")
		}
		return Bool(len(sobjectErrors(receiver)) > 0), true, nil
	case "getErrors":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("SObject.getErrors expects 0 arguments")
		}
		return List(sobjectErrors(receiver)...), true, nil
	case "get":
		if len(args) != 1 {
			return Null, true, fmt.Errorf("SObject.get expects field name String or Schema.SObjectField")
		}
		fieldArg, err := vm.sObjectFieldArg(receiver.Type, args[0])
		if err != nil {
			if errors.Is(err, errSObjectFieldTokenWrongObject) {
				return Null, true, newExceptionError("SObjectException", err.Error())
			}
			if errors.Is(err, errSObjectFieldTokenNull) {
				return Null, true, newExceptionError("SObjectException", err.Error())
			}
			return Null, true, fmt.Errorf("SObject.get expects field name String or Schema.SObjectField")
		}
		field := vm.resolveSObjectFieldName(receiver.Type, fieldArg)
		if err := vm.unqueriedSObjectFieldError(receiver, field, true); err != nil {
			return Null, true, err
		}
		_, value, ok := objectFieldValue(receiver, field)
		if !ok && vm.Org != nil {
			if stripped := storage.StripNamespaceToken(vm.Org.Namespace, field); !strings.EqualFold(stripped, field) {
				_, value, ok = objectFieldValue(receiver, stripped)
			}
		}
		if !ok {
			if value, ok := vm.missingSObjectFieldValue(receiver, field); ok {
				return value, true, nil
			}
			return Null, true, nil
		}
		if value.Kind == ValueNull {
			if addressValue, hasAddress := vm.sObjectCompoundAddressValue(receiver, field); hasAddress {
				return addressValue, true, nil
			}
		}
		if definition, fieldDef, exists := vm.sObjectFieldDefinition(receiver.Type, field); exists {
			if strings.TrimSpace(fieldDef.Formula) != "" && calculatedDateFormulaBlankValue(fieldDef, value) {
				return Null, true, nil
			}
			if fieldDef.Type == storage.FieldCalculated &&
				!isExplicitSObjectField(receiver, field) &&
				!vm.queriedSObjectFieldsIncludes(receiver, field) &&
				shouldEvaluateSObjectFormulaField(receiver, fieldDef) {
				if record, ok := vm.formulaRecordFromSObject(receiver); ok {
					if evaluated, _, ok := dml.EvaluateRecordFormulaValueInOrg(fieldDef.Formula, fieldDef, vm.Org, definition, record); ok {
						formulaValue := vmValueFromStorage(evaluated)
						if calculatedDateFormulaBlankValue(fieldDef, formulaValue) {
							return Null, true, nil
						}
						return formulaValue, true, nil
					}
				}
			}
		}
		if value.Kind == ValueNull {
			if isExplicitSObjectField(receiver, field) {
				return value, true, nil
			}
			if definition, fieldDef, exists := vm.sObjectFieldDefinition(receiver.Type, field); exists && fieldDef.Type == storage.FieldReference {
				if value, ok := vm.lookupIDFromLoadedParentRelationship(receiver, definition, field); ok {
					return value, true, nil
				}
			}
		}
		return value, true, nil
	case "put":
		if len(args) != 2 {
			return Null, true, fmt.Errorf("SObject.put expects field name String or Schema.SObjectField and value")
		}
		fieldArg, err := vm.sObjectFieldArg(receiver.Type, args[0])
		if err != nil {
			if errors.Is(err, errSObjectFieldTokenWrongObject) {
				return Null, true, newExceptionError("SObjectException", err.Error())
			}
			if errors.Is(err, errSObjectFieldTokenNull) {
				return Null, true, newExceptionError("System.NullPointerException", "Argument cannot be null.")
			}
			return Null, true, fmt.Errorf("SObject.put expects field name String or Schema.SObjectField and value")
		}
		if reason, ok := sobjectReadOnlyReason(receiver); ok {
			return Null, true, fmt.Errorf("cannot modify read-only %s", reason)
		}
		previousReceiver := snapshotAlias(receiver)
		field := vm.resolveSObjectFieldName(receiver.Type, fieldArg)
		actualField, previous, ok := objectFieldValue(receiver, field)
		if !ok {
			actualField = field
			previous = Null
		}
		value := args[1]
		setExplicitSObjectField(&receiver, actualField, value)
		markSetSObjectField(&receiver, actualField)
		markUserSetSObjectField(&receiver, actualField)
		markQueriedSObjectField(&receiver, actualField)
		vm.propagateAliasSnapshotToScope(vm.Globals, previousReceiver, receiver)
		vm.propagateAliasSnapshotToStatics(previousReceiver, receiver)
		return previous, true, nil
	case "putSObject":
		if len(args) != 2 {
			return Null, true, fmt.Errorf("SObject.putSObject expects relationship name String or Schema.SObjectField and SObject value")
		}
		fieldTokenArg := args[0].Kind == ValueObject && isSObjectFieldTokenType(args[0].Type)
		fieldArg, err := vm.sObjectFieldArg(receiver.Type, args[0])
		if err != nil {
			return Null, true, fmt.Errorf("SObject.putSObject expects relationship name String or Schema.SObjectField and SObject value")
		}
		if args[1].Kind != ValueNull && (args[1].Kind != ValueObject || !vm.isSObjectLikeType(args[1].Type)) {
			return Null, true, fmt.Errorf("SObject.putSObject expects SObject value")
		}
		if reason, ok := sobjectReadOnlyReason(receiver); ok {
			return Null, true, fmt.Errorf("cannot modify read-only %s", reason)
		}
		previousReceiver := snapshotAlias(receiver)
		relationshipName := fieldArg
		if fieldTokenArg {
			field := vm.resolveSObjectFieldName(receiver.Type, fieldArg)
			if definition, fieldDef, exists := vm.sObjectFieldDefinition(receiver.Type, field); exists && fieldDef.Type == storage.FieldReference {
				relationshipName = vm.parentRelationshipNameForReferenceField(definition, fieldDef)
			} else if derived := lookupFieldRelationshipName(field); derived != "" {
				relationshipName = derived
			}
		}
		if relationshipName == "" {
			return Null, true, fmt.Errorf("SObject.putSObject relationship name is blank")
		}
		setExplicitSObjectField(&receiver, relationshipName, args[1])
		markQueriedSObjectField(&receiver, relationshipName)
		vm.propagateAliasSnapshotToScope(vm.Globals, previousReceiver, receiver)
		vm.propagateAliasSnapshotToStatics(previousReceiver, receiver)
		return Null, true, nil
	case "isSet":
		if len(args) != 1 {
			return Null, true, fmt.Errorf("SObject.isSet expects field name String or Schema.SObjectField")
		}
		fieldArg, err := vm.sObjectFieldArg(receiver.Type, args[0])
		if err != nil {
			return Null, true, fmt.Errorf("SObject.isSet expects field name String or Schema.SObjectField")
		}
		field := vm.resolveSObjectFieldName(receiver.Type, fieldArg)
		if _, _, ok := objectFieldValue(receiver, field); ok {
			return Bool(true), true, nil
		}
		return Bool(isSetSObjectField(receiver, field)), true, nil
	case "clear":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("SObject.clear expects 0 arguments")
		}
		if reason, ok := sobjectReadOnlyReason(receiver); ok {
			return Null, true, fmt.Errorf("cannot modify read-only %s", reason)
		}
		for field := range receiver.Fields {
			delete(receiver.Fields, field)
		}
		delete(receiver.Fields, sobjectExplicitFieldsField)
		return Null, true, nil
	case "getPopulatedFieldsAsMap":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("SObject.getPopulatedFieldsAsMap expects 0 arguments")
		}
		out := Map()
		out.Type = "Map<String,Object>"
		out.Runtime = "sobject-populated-fields:" + receiver.Type
		added := make(map[string]struct{}, len(receiver.Fields))
		addField := func(field string, value Value, includeSystem bool) {
			if isInternalSObjectField(field) || (!includeSystem && isSObjectSystemField(field)) {
				return
			}
			encoded := mapKey(String(field))
			if _, exists := out.Map[encoded]; exists {
				return
			}
			out.Map[encoded] = value
			out.MapKeys[encoded] = String(field)
			out.MapOrder = append(out.MapOrder, encoded)
			added[strings.ToLower(field)] = struct{}{}
		}
		for _, explicit := range explicitSObjectFieldNames(receiver) {
			actual, value, ok := objectFieldValue(receiver, explicit)
			if !ok {
				continue
			}
			addField(actual, value, true)
		}
		for field, value := range receiver.Fields {
			if _, ok := added[strings.ToLower(field)]; ok {
				continue
			}
			addField(field, value, false)
		}
		if selected, ok := receiver.Fields[sobjectQueriedFieldsField]; ok && selected.Kind == ValueMap {
			out.Fields = map[string]Value{sobjectPopulatedFieldsAliasContainsField: Bool(true)}
			objectName := receiver.Type
			if rawObject, ok := selected.Map[mapKey(String("object"))]; ok && rawObject.Kind == ValueString {
				objectName = rawObject.Text
			}
			for _, key := range selected.MapKeys {
				if key.Kind != ValueString {
					continue
				}
				field := key.Text
				if strings.Contains(field, ".") {
					vm.addQueriedRelationshipFieldToPopulatedMap(&out, receiver, field)
					continue
				}
				if strings.EqualFold(field, "object") || isInternalSObjectField(field) {
					continue
				}
				if vm.Org != nil {
					if object, ok := vm.Org.Objects[objectName]; ok {
						if canonical, ok := storage.ResolveFieldName(object.Definition, vm.Org.Namespace, field); ok {
							field = canonical
						}
					}
				}
				value := Null
				if actual, existing, ok := objectFieldValue(receiver, field); ok {
					field = actual
					value = existing
				}
				encoded := mapKey(String(field))
				if _, exists := out.Map[encoded]; !exists {
					out.Map[encoded] = value
					out.MapKeys[encoded] = String(field)
					out.MapOrder = append(out.MapOrder, encoded)
				}
			}
		}
		return out, true, nil
	case "getSObjectType":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("SObject.getSObjectType expects 0 arguments")
		}
		typeName := runtimeObjectType(receiver)
		token, ok := vm.sObjectTypeTokenForName(typeName)
		if !ok {
			return Null, false, nil
		}
		return token, true, nil
	case "getQuickActionName":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("SObject.getQuickActionName expects 0 arguments")
		}
		for _, field := range []string{"QuickActionName", "quickActionName"} {
			if _, value, ok := objectFieldValue(receiver, field); ok {
				if value.Kind == ValueNull || value.Kind == ValueString {
					return value, true, nil
				}
				return Null, true, fmt.Errorf("SObject.getQuickActionName field %s is not a String", field)
			}
		}
		return Null, true, nil
	case "getAll", "getInstance", "getOrgDefaults", "getValues":
		return vm.callCustomDataStaticMember(receiver.Type, method, args)
	case "recalculateFormulas":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("SObject.recalculateFormulas expects 0 arguments")
		}
		result := vm.recalculateFormulaSObject(receiver)
		if value, ok := result.Fields["sobject"]; ok && value.Kind == ValueObject {
			for field, fieldValue := range value.Fields {
				receiver.Fields[field] = fieldValue
			}
		}
		return result, true, nil
	case "clone":
		if len(args) > 4 {
			return Null, true, fmt.Errorf("SObject.clone expects 0 to 4 arguments")
		}
		for _, arg := range args {
			if arg.Kind != ValueBool {
				return Null, true, fmt.Errorf("SObject.clone preserve flags must be Boolean")
			}
		}
		cloned := cloneValue(receiver)
		if cloned.Fields == nil {
			cloned.Fields = make(map[string]Value)
		}
		vm.hydrateCloneRecordTypeID(receiver, &cloned)
		preserveID := len(args) > 0 && args[0].Bool
		if !preserveID {
			deleteObjectField(cloned.Fields, "Id")
		}
		deleteObjectField(cloned.Fields, sobjectErrorsField)
		deleteObjectField(cloned.Fields, sobjectReadOnlyField)
		return cloned, true, nil
	case "getSObject":
		if len(args) != 1 {
			return Null, true, fmt.Errorf("SObject.getSObject expects relationship name String or Schema.SObjectField")
		}
		fieldTokenArg := args[0].Kind == ValueObject && isSObjectFieldTokenType(args[0].Type)
		fieldArg, err := vm.sObjectFieldArg(receiver.Type, args[0])
		if err != nil {
			return Null, true, fmt.Errorf("SObject.getSObject expects relationship name String or Schema.SObjectField")
		}
		field := vm.resolveSObjectFieldName(receiver.Type, fieldArg)
		_, value, ok := objectFieldValue(receiver, field)
		if !ok || value.Kind == ValueNull {
			if fieldTokenArg {
				if relationshipName := lookupFieldRelationshipName(field); relationshipName != "" {
					if _, relationship, hasRelationship := objectFieldValue(receiver, relationshipName); hasRelationship && relationship.Kind == ValueObject {
						return relationship, true, nil
					}
				}
			}
			if relationship, hasRelationship := vm.parentRelationshipValue(receiver, field); hasRelationship {
				if relationship.Kind != ValueNull {
					return relationship, true, nil
				}
				return relationship, true, nil
			}
			return Null, true, nil
		}
		if fieldTokenArg {
			if definition, fieldDef, exists := vm.sObjectFieldDefinition(receiver.Type, field); exists && fieldDef.Type == storage.FieldReference {
				relationshipName := vm.parentRelationshipNameForReferenceField(definition, fieldDef)
				if relationshipName != "" {
					if relationship, ok := vm.parentRelationshipValue(receiver, relationshipName); ok {
						return relationship, true, nil
					}
				}
			}
		}
		if value.Kind != ValueObject || !vm.isSObjectLikeType(value.Type) {
			if fieldTokenArg {
				return Null, true, nil
			}
			return Null, true, fmt.Errorf("SObject.getSObject field %s is not an SObject", field)
		}
		return value, true, nil
	case "getSObjects":
		if len(args) != 1 {
			return Null, true, fmt.Errorf("SObject.getSObjects expects relationship name String or Schema.SObjectField")
		}
		fieldArg, err := vm.sObjectFieldArg(receiver.Type, args[0])
		if err != nil {
			return Null, true, fmt.Errorf("SObject.getSObjects expects relationship name String or Schema.SObjectField")
		}
		field := vm.resolveSObjectFieldName(receiver.Type, fieldArg)
		if err := vm.unqueriedSObjectFieldError(receiver, field, true); err != nil {
			return Null, true, err
		}
		if _, value, ok := vm.loadedChildRelationshipValue(receiver, field); ok {
			if value.Kind == ValueNull {
				return List(), true, nil
			}
			if value.Kind != ValueList {
				return Null, true, fmt.Errorf("SObject.getSObjects field %s is not a List", field)
			}
			return value, true, nil
		}
		if value, ok := vm.lazyChildRelationshipValue(receiver, field); ok {
			return value, true, nil
		}
		_, value, ok := objectFieldValue(receiver, field)
		if !ok || value.Kind == ValueNull {
			return List(), true, nil
		}
		if value.Kind != ValueList {
			return Null, true, fmt.Errorf("SObject.getSObjects field %s is not a List", field)
		}
		return value, true, nil
	default:
		return Null, false, nil
	}
}

func namespaceTokenInSchemaName(name string) string {
	first := strings.Index(name, "__")
	last := strings.LastIndex(name, "__")
	if first <= 0 || first >= last {
		return ""
	}
	return name[:first]
}
