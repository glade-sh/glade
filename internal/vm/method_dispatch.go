package vm

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
)

func (vm *VM) collectionStoreException(collectionType string, value Value) error {
	return newExceptionError("System.TypeException", fmt.Sprintf("Collection store exception adding %s to %s", runtimeValueTypeName(value), vm.typeDisplayName(typeExceptionAnyName(collectionType))))
}

func (vm *VM) callMethodWithReceiver(method Method, receiver Value, args []Value, result *Result, callerSharingOverride ...string) (Value, error) {
	if method.IsConstructor && vm.boundMade != nil {
		vm.boundMade.note(vm, &method, receiver)
	}
	if l := vm.boundLearn; l != nil {
		reached := vm.learnCall(l, &method, receiver, args)
		// The calls that this method makes are not the one that is watched. When
		// a save or a test boundary is, they can be most of a test.
		vm.boundLearn = nil
		value, err := vm.callMethodWithReceiverEntry(method, receiver, args, result, nil, callerSharingOverride...)
		if reached {
			l.value = value
		} else {
			vm.boundLearn = l
		}
		return value, err
	}
	return vm.callMethodWithReceiverEntry(method, receiver, args, result, nil, callerSharingOverride...)
}

func (vm *VM) callMethodWithReceiverEntry(method Method, receiver Value, args []Value, result *Result, entered *bool, callerSharingOverride ...string) (Value, error) {
	if value, done, err := vm.callPlain(&method, receiver, args, result, entered, callerSharingOverride); done {
		return value, err
	}
	return vm.callMethodGeneral(method, receiver, args, result, entered, callerSharingOverride...)
}

func (vm *VM) callMethodGeneral(method Method, receiver Value, args []Value, result *Result, entered *bool, callerSharingOverride ...string) (Value, error) {
	vm.syncCaller()
	defer vm.suspendHeapFrame()()
	if depth := len(vm.callStack); depth >= maxApexCallDepth-4 {
		// NATIVE call_stack_depth_routes/org.tsv (62.0 and 67.0): static,
		// instance, interface and inner-class recursion all stop with the same
		// LimitException. Anonymous Apex completes 998 nested calls and an
		// @IsTest method 999; one more call is the fault. A constructor chain
		// stops two levels earlier on both routes, except in an @IsTest run
		// of a 67.0 class, where it reaches the same 999 as a method chain.
		// The 63.0–66.0 captures match the 62.0 boundaries.
		anonymous := vm.testContext == nil && vm.callStack[0].anonymousStackEntry
		namedTest := vm.testExecutionEntry != nil &&
			(apexversion.Range{Since: 62, Until: 69}).Allows(method.APIVersion)
		if anonymous || namedTest {
			if method.IsConstructor && (anonymous || apexversion.Before(method.APIVersion, 67)) {
				depth += 2
			}
			if anonymous {
				depth += 2
			}
			if depth >= maxApexCallDepth {
				return Null, &RuntimeError{Type: "System.LimitException", Message: "Maximum stack depth reached: 1001", Stack: vm.stackFrames(), callStackLimit: true}
			}
		}
	}
	if len(vm.callStack) >= maxApexCallDepth-2 {
		directIntegerRecursion := method.IsStatic && len(method.Params) == 1 && len(args) == 1 &&
			strings.EqualFold(method.Params[0].Type, "Integer") && strings.EqualFold(method.ReturnType, "Integer") &&
			args[0].Kind == ValueInt && strings.EqualFold(method.Name, vm.currentMethod.Name) &&
			strings.EqualFold(method.ClassName, vm.currentMethod.ClassName)
		if directIntegerRecursion {
			// The anonymous caller location is recorded for matching source APIs 50–68.
			anonymous := vm.testContext == nil && vm.callStack[0].anonymousCallerLine > 0
			if anonymous || (vm.testExecutionEntry != nil && len(vm.callStack) >= maxApexCallDepth) {
				return Null, &RuntimeError{Type: "System.LimitException", Message: "Maximum stack depth reached: 1001", Stack: vm.stackFrames(), callStackLimit: true}
			}
		}
		if len(vm.callStack) >= maxApexCallDepth {
			return Null, &RuntimeError{Type: "RuntimeError", Message: "maximum Apex call stack depth exceeded", Stack: vm.stackFrames(), callStackLimit: true}
		}
	}
	if len(args) != len(method.Params) {
		return Null, fmt.Errorf("%s expects %d arguments", method.Name, len(method.Params))
	}
	if methodHasModifier(method.Modifiers, "future") {
		// async_stack_depth future_2/future_3 (API 62 and 67): a future called
		// from a future body throws a catchable AsyncException.
		// async_lifecycle_c14 Y1 (API 62/67): batch start and execute reject
		// a future submission the same way.
		if vm.futureBodyDepth > 0 || vm.inBatchStartOrExecute() {
			return Null, newExceptionError("System.AsyncException", "Future method cannot be called from a future or batch method: "+futureMethodSignature(method))
		}
		if vm.testContext != nil && vm.currentAsyncKind == "BatchApex" && vm.inBatchFinish {
			// Native async-ordering ao02 and ao04 (62.0 and 67.0): a test that runs
			// a batch finish calling an @future method fails at the call with a
			// limit exception the finish cannot catch.
			vm.limits.FutureCalls++
			return Null, &RuntimeError{Type: "System.LimitException", Message: fmt.Sprintf("Too many future calls: %d", vm.limits.FutureCalls), Stack: vm.stackFrames()}
		}
		vm.futureBodyDepth++
		defer func() { vm.futureBodyDepth-- }()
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
	if receiver.Kind == ValueObject && strings.HasPrefix(receiver.Type, "CartExtension.") && len(args) == len(method.Params) {
		if value, handled, err := vm.callCartObjectMember(receiver, apexMethodMemberName(method.Name), args); handled || err != nil {
			return value, err
		}
	}
	if vm.testContext != nil && strings.EqualFold(method.ClassName, "CartExtension.CartCalculateExecutorMock") &&
		resetCartExecutorBuyerActions(apexMethodMemberName(method.Name), args) {
		return Null, nil
	}
	if method.Unsupported != "" {
		message := fmt.Sprintf("%s is not supported by the local VM: %s", method.Name, method.Unsupported)
		if method.RuntimeLowering {
			return Null, UnsupportedFeature(message)
		}
		return Null, fmt.Errorf("%s", message)
	}
	if methodHasModifier(method.Modifiers, "abstract") {
		if receiver.Kind == ValueObject {
			baseType := method.ClassName
			if baseType == "" {
				baseType, _, _ = strings.Cut(method.Name, ".")
			}
			methodName := apexMethodMemberName(method.Name)
			if override, found := vm.runtimeClassConcreteOverride(receiver, baseType, methodName, args); found {
				// The receiver's own class decides first (native rows: classes
				// implementing one interface with List<SObject> or typed-list
				// parameters all run their own method).
				method = override
			} else if override, found := vm.uniqueConcreteOverride(receiver, baseType, methodName, args); found {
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
		message := fmt.Sprintf("%s is not supported by the local VM: %s", method.Name, method.Unsupported)
		if method.RuntimeLowering {
			return Null, UnsupportedFeature(message)
		}
		return Null, fmt.Errorf("%s", message)
	}
	if methodHasModifier(method.Modifiers, "abstract") {
		return Null, fmt.Errorf("cannot execute abstract method %s", method.Name)
	}
	if err := vm.checkSourceUnit(method.File); err != nil {
		return Null, err
	}
	// Generated platform exception constructors are passive methods, but their
	// String/cause arguments still have observable Salesforce semantics. Apply
	// those arguments before the passive return path so a constructed exception
	// retains an explicit message or cause instead of falling back to the
	// generic "Script-thrown exception" value.
	if method.IsConstructor && receiver.Kind == ValueObject &&
		methodHasModifier(method.Modifiers, "passive-generated") && isExceptionType(receiver.Type) {
		handled, err := applyExceptionConstructorArgs(&receiver, args)
		if err != nil {
			return Null, err
		}
		if handled {
			return receiver, nil
		}
	}
	if method.hasTestStatementTable {
		vm.beginNamedTestHeap(method)
	}
	if len(method.triggerLocalMethods) == 0 && method.ClassName != "" && !strings.Contains(method.Name, ".<static_") {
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
		constructorKey = constructorCallKey(method, receiver)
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
	var frame map[string]Value
	var frameTypes map[string]string
	var cached *reusableMethodFrame
	if len(method.Params) == 1 && methodFrameScalar(args[0].Kind, args[0].Ref) && vm.canReuseMethodFrame(&method, result) {
		cached = borrowMethodFrame(method.Params[0].Name, receiver.Kind != ValueNull)
		defer cached.release()
		frame, frameTypes = cached.values, cached.types
	} else {
		frame = make(map[string]Value, len(method.Params))
		frameTypes = make(map[string]string, len(method.Params))
	}
	// Indexed by parameter position; read through methodParamSlot.
	var paramSnapshotStorage [8]aliasSnapshot
	paramSnapshots := paramSnapshotStorage[:]
	if len(method.Params) > len(paramSnapshotStorage) {
		paramSnapshots = make([]aliasSnapshot, len(method.Params))
	}
	// Only a valid coerced alias snapshot can read its original on return.
	var paramOriginals []Value
	materializedCurrentPageParams := make(map[string]bool)
	resolutionClass := vm.methodTypeResolutionClass(&method)
	var finalParams map[string]bool
	for i, param := range method.Params {
		paramType := vm.resolveTypeNameInClass(resolutionClass, param.Type)
		original := args[i] // #nosec G602 -- argument count is checked against method.Params before this loop.
		if brokenDecimal(original) {
			return Null, incrementPlatformFault(1613627406)
		}
		arg := original
		if isImplicitCurrentPageNull(arg) && strings.EqualFold(paramType, "PageReference") {
			if vm.currentPage.Kind == "" {
				vm.currentPage = newPageReference("")
			}
			arg = vm.currentPage
			materializedCurrentPageParams[param.Name] = true
		}
		coerced, err := vm.coerceMethodArgument(paramType, vm.valueWithTypesResolvedInClass(resolutionClass, arg))
		if err != nil && vm.boundByDeclaredTypes(method, args) {
			seen, ok := vm.recordListSeenAs(paramType, arg)
			if !ok {
				return Null, err
			}
			coerced, err = seen, nil
		}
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
		if cached != nil && !methodFrameScalar(coerced.Kind, coerced.Ref) {
			frame = make(map[string]Value, 1)
			frameTypes = make(map[string]string, 1)
		}
		frame[param.Name] = coerced
		frameTypes[param.Name] = paramType
		if param.Final {
			if finalParams == nil {
				finalParams = make(map[string]bool, 1)
			}
			finalParams[param.Name] = true
		}
		paramSnapshots[i] = snapshotAlias(coerced)
		if paramSnapshots[i].valid() {
			if paramOriginals == nil {
				paramOriginals = make([]Value, len(method.Params))
			}
			paramOriginals[i] = original
		}
	}
	hasDuplicateParams := len(frameTypes) < len(method.Params)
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
	if !method.IsConstructor && receiver.Kind == ValueObject &&
		len(method.ClassName) == len("CartExtension.CartCalculateExecutorMock") && strings.EqualFold(method.ClassName, "CartExtension.CartCalculateExecutorMock") &&
		!strings.EqualFold(receiver.Type, "CartExtension.CartCalculateExecutorMock") &&
		methodHasModifier(method.Modifiers, "passive-generated") {
		// A project executor that does not override a callback runs nothing
		// (commerce_calculator_executor_defaults/org.tsv: direct, API 62.0 and 67.0).
		return Null, nil
	}
	if strings.EqualFold(commerceClassName, "commercepayments.ClientSidePaymentAdapter") &&
		strings.EqualFold(apexMethodMemberName(method.Name), "processClientRequest") {
		return Null, newExceptionError("UnsupportedOperationException", method.Name+" local stub surface")
	}
	if method.IsStatic && strings.EqualFold(commerceClassName, "CartExtension.CartTestUtil") {
		platformMethod := methodHasModifier(method.Modifiers, "passive-generated")
		if err := vm.validateCartTestUtilCall(apexMethodMemberName(method.Name), args, platformMethod); err != nil {
			return Null, err
		}
	}
	if vm.testContext != nil && receiver.Kind == ValueObject && strings.EqualFold(commerceClassName, "CartExtension.CheckoutPlaceOrder") &&
		!strings.EqualFold(receiver.Type, "CartExtension.CheckoutPlaceOrder") && strings.EqualFold(apexMethodMemberName(method.Name), "validate") {
		// An inherited platform validate on a project subclass fails like super.validate
		// (commerce_place_order_super_validate/org.tsv deep rows, API 62.0 and 67.0).
		return Null, newExceptionError("System.NullPointerException", "Attempt to de-reference a null object")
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
	if passiveGeneratedMethod(method) && receiver.Kind == ValueObject && vm.isUserProvisioningBatchableType(receiver.Type) {
		callArgs := make([]Value, 0, len(method.Params))
		for _, param := range method.Params {
			callArgs = append(callArgs, frame[param.Name])
		}
		value, _, _, handled, err := callUserProvisioningBatchableMember(vm, receiver, apexMethodMemberName(method.Name), callArgs)
		if handled || err != nil {
			return value, err
		}
	}
	if receiver.Kind == ValueObject && !method.IsStatic && len(method.Params) == 0 && methodHasModifier(method.Modifiers, "passive-generated") {
		if value, ok := vm.callConnectAPIObjectMember(receiver, apexMethodMemberName(method.Name), nil); ok {
			return value, nil
		}
	}
	if receiver.Kind == ValueObject && passiveGeneratedMethod(method) &&
		(sfsqlquerySynchronousMemberType(receiver.Type) || generatedPlatformObjectMemberReceiver(receiver.Type) ||
			generatedPlatformObjectMemberReceiver(generatedMethodClassName(method, receiver))) {
		callArgs := make([]Value, 0, len(method.Params))
		for _, param := range method.Params {
			callArgs = append(callArgs, frame[param.Name])
		}
		value, _, _, handled, err := vm.callPlatformObjectMember(receiver, apexMethodMemberName(method.Name), callArgs, result)
		if handled || err != nil {
			return value, err
		}
	}
	if methodHasModifier(method.Modifiers, "passive-generated") {
		// Registered platform methods can resolve before the static
		// fallback. Use the selected overload for fixture matching.
		if method.IsStatic {
			if value, handled, err := vm.callProjectConnectAPIFixture(method.Name, args, &method); handled {
				return value, err
			}
		}
		className := method.ClassName
		if className == "" {
			className = receiver.Type
		}
		if passiveGeneratedMethod(method) && method.IsStatic && (strings.EqualFold(className, "Search") || strings.EqualFold(className, "System.Search")) {
			callArgs := make([]Value, 0, len(method.Params))
			for _, param := range method.Params {
				callArgs = append(callArgs, frame[param.Name])
			}
			switch strings.ToLower(apexMethodMemberName(method.Name)) {
			case "query":
				return vm.searchQuery(callArgs)
			case "find":
				return vm.searchFind(callArgs)
			case "suggest":
				return vm.searchSuggest(callArgs)
			}
		}
		if passiveGeneratedMethod(method) && method.IsStatic && strings.EqualFold(className, "Flow.Interview") && strings.EqualFold(apexMethodMemberName(method.Name), "createInterview") {
			callArgs := make([]Value, 0, len(method.Params))
			for _, param := range method.Params {
				callArgs = append(callArgs, frame[param.Name])
			}
			return vm.flowInterviewCreate(callArgs)
		}
		if receiver.Kind == ValueObject && (strings.EqualFold(className, "Approval.ProcessRequest") || strings.EqualFold(className, "Approval.ProcessSubmitRequest") || strings.EqualFold(className, "Approval.ProcessWorkitemRequest")) {
			// The generated getter's generic collection
			// default must not replace the request's native null default.
			callArgs := make([]Value, 0, len(method.Params))
			for _, param := range method.Params {
				callArgs = append(callArgs, frame[param.Name])
			}
			value, _, _, handled, err := vm.callPlatformObjectMember(receiver, apexMethodMemberName(method.Name), callArgs, result)
			if handled || err != nil {
				return value, err
			}
		}
		if strings.EqualFold(className, "Invocable.Action") &&
			(strings.EqualFold(apexMethodMemberName(method.Name), "createCustomAction") || strings.EqualFold(apexMethodMemberName(method.Name), "createStandardAction")) {
			callArgs := make([]Value, 0, len(method.Params))
			for _, param := range method.Params {
				callArgs = append(callArgs, frame[param.Name])
			}
			if value, handled := newInvocableAction(apexMethodMemberName(method.Name), callArgs); handled {
				return value, nil
			}
		}
		if receiver.Kind == ValueObject && strings.EqualFold(className, "Invocable.Action") {
			if strings.EqualFold(apexMethodMemberName(method.Name), "invoke") {
				if err := validateInvocableInvocation(receiver); err != nil {
					return Null, err
				}
			}
			callArgs := make([]Value, 0, len(method.Params))
			for _, param := range method.Params {
				callArgs = append(callArgs, frame[param.Name])
			}
			if value, handled := vm.callInvocableActionMember(receiver, apexMethodMemberName(method.Name), callArgs, result); handled {
				return value, nil
			}
		}
		if connectAPIPrimaryUsageClass(className) && !connectAPIPrimaryUsageAllowedMethod(className, apexMethodMemberName(method.Name)) {
			return Null, newExceptionError("ConnectApi.ConnectApiException", method.Name+" is not supported in local tests")
		}
		if vm.generatedOptionalWrapperType(className) {
			if value, handled := vm.generatedOptionalWrapperStaticDefault(className, apexMethodMemberName(method.Name), args); handled {
				return value, nil
			}
		}
		if cacheScopeStaticDeclaration(method) {
			return vm.callCacheScopeStaticDefault(className+"."+apexMethodMemberName(method.Name), args)
		}
		if generatedFamilyUnsupportedTypePrefix(className) && !vm.generatedPassiveDTOAccessorMethod(className, method) {
			if cachePartitionPlatformObjectType(className) {
				if value, handled, err := vm.callCachePartitionStaticDefault(className+"."+apexMethodMemberName(method.Name), args); handled || err != nil {
					return value, err
				}
			}
			if value, handled := vm.generatedUnsupportedFamilyExplicitMethodDefault(method, receiver, args); handled {
				return value, nil
			}
			if err, handled := vm.generatedUnsupportedFamilyExplicitMethodError(method, receiver, args); handled {
				return Null, err
			}
			return Null, newExceptionError("UnsupportedOperationException", method.Name+" local stub surface")
		}
		dataWeaveRuntime := dataWeaveScriptObject(receiver) && strings.EqualFold(apexMethodMemberName(method.Name), "execute")
		if !dataWeaveRuntime && vm.generatedRuntimeDisposition(method, receiver) == generatedRuntimeUnsupported {
			return Null, unsupportedCallError(method.Name)
		}
	}
	if passiveGeneratedMethod(method) {
		if dataWeaveScriptObject(receiver) && strings.EqualFold(apexMethodMemberName(method.Name), "execute") {
			dataWeaveArgs := make([]Value, 0, len(method.Params))
			for _, param := range method.Params {
				if value, ok := frame[param.Name]; ok {
					dataWeaveArgs = append(dataWeaveArgs, value)
				}
			}
			value, _, _, handled, err := vm.callDataWeaveScriptMember(receiver, "execute", dataWeaveArgs)
			if handled || err != nil {
				return value, err
			}
		}
		value := vm.passiveGeneratedMethodReturn(method, frame, receiver)
		for i, param := range method.Params {
			updated, ok := frame[param.Name]
			if !ok {
				continue
			}
			slot := i
			if hasDuplicateParams {
				slot = methodParamSlot(method.Params, i)
			}
			if materializedCurrentPageParams[param.Name] {
				vm.currentPage = updated
			}
			previous := paramSnapshots[slot]
			if valueAliasSnapshotMatch(previous, updated) {
				if vm.propagateMethodReturnAliasSnapshotMutationToScope(vm.Globals, previous, paramOriginals[slot], updated, vm.collectionMutationSeq != collectionMutationSeqBefore, collectionMutationSeqBefore) {
					vm.propagateAliasSnapshotToStatics(previous, updated)
					vm.propagateUpdatedValueAliases(vm.Globals, updated, collectionMutationSeqBefore)
				}
				continue
			}
			for _, arg := range args {
				if !valueAliasMatch(arg, updated) {
					continue
				}
				vm.propagateValueMutationToScope(vm.Globals, arg, updated)
				vm.propagateValueMutationToStatics(arg, updated)
				vm.propagateUpdatedValueAliases(vm.Globals, updated, collectionMutationSeqBefore)
				break
			}
		}
		if receiver.Kind != ValueNull {
			if updated, ok := frame["this"]; ok && valueAliasSnapshotMatch(receiverSnapshot, updated) {
				vm.propagateMethodReturnAliasSnapshotMutationToScope(vm.Globals, receiverSnapshot, receiverOriginal, updated, vm.collectionMutationSeq != collectionMutationSeqBefore, collectionMutationSeqBefore)
				vm.propagateAliasSnapshotToStatics(receiverSnapshot, updated)
				vm.propagateUpdatedValueAliases(vm.Globals, updated, collectionMutationSeqBefore)
			}
		}
		return value, nil
	}
	caller := vm.Globals
	callerTypes, callerSite := vm.VarTypes, vm.callSite
	callerFinals := vm.finalLocals
	callerClosedLocals, callerBindRoute, callerBindFrame := vm.closedSOQLLocals, vm.dynamicSOQLBindRoute, vm.bindFrame
	callerHeapLoops := vm.heapLoops
	callerClass := vm.currentClass
	callerMethod := vm.currentMethod
	callerTrigger := vm.currentTrigger
	callerContext := vm.typeContextNow
	callerSharingMode := vm.currentSharingMode()
	if len(callerSharingOverride) > 0 && callerSharingOverride[0] != "" {
		callerSharingMode = callerSharingOverride[0]
	}
	callerStatement := vm.currentStatement
	callerHasStatement := vm.hasStatement
	callerSource := vm.currentSource
	// Implicit getters, setters and initializers can dispatch while an outer
	// expression still has a pending call token. Consume it only for this
	// invocation and restore it with the rest of the caller's source state.
	callerCallPos := vm.callPos
	callLine := vm.currentCallLine()
	vm.callPos = 0
	// Salesforce reports the caller's call-site location in stack traces. The
	// frame is created when the caller method starts, so refresh its source
	// location immediately before entering a callee while the caller's current
	// statement still identifies the invocation. This also keeps helper code
	// that parses getStackTraceString (for example logging libraries) aligned
	// with the platform.
	if callerHasStatement && callerStatement.Line > 0 && len(vm.callStack) > 0 {
		callerFrame := &vm.callStack[len(vm.callStack)-1]
		callerFrame.Line = callLine
		callerFrame.trimmedLines = callerStatement.trimmedLines
		if callerStatement.Column > 0 {
			callerFrame.Column = callerStatement.Column
		}
		if callerStatement.File != "" {
			callerFrame.File = callerStatement.File
		}
	}
	vm.scopeStack = append(vm.scopeStack, caller)
	vm.Globals = frame
	vm.VarTypes = frameTypes
	vm.finalLocals = finalParams
	vm.closedSOQLLocals, vm.dynamicSOQLBindRoute, vm.bindFrame = nil, "", bindFrameState{}
	vm.heapLoops = heapLoopFrame{trigger: callerHeapLoops.trigger, writes: callerHeapLoops.writes, caller: callerHeapLoops.departedChain(), callerOrder: callerHeapLoops.order}
	defer vm.enterScratchUngrantedCaller(callerMethod.endpointAPIVersion())()
	vm.currentClass = method.ClassName
	vm.currentMethod = method
	vm.currentTrigger = false
	vm.typeContextNow = nil
	if vm.coverage != nil {
		vm.coverMethodEntry(method)
	}
	if vm.currentClass == "" {
		vm.currentClass = classNameFromMethod(method.Name)
	}
	entryFrame := callFrame{
		Symbol:      vm.cachedApexMethodFrameSymbol(method),
		File:        method.File,
		Line:        method.Line,
		Column:      method.Column,
		APIVersion:  method.APIVersion,
		SharingMode: callerSharingMode,

		triggerMethod: method.isTriggerLocal(),
		triggerType:   vm.inTriggerType(),
	}
	sameVersionAnonymousCaller := callerClass == "" && callerMethod.Name == "" && !callerTrigger &&
		len(vm.callStack) == 0 && method.APIVersion == callerMethod.APIVersion &&
		method.Namespace == "" && vm.currentNamespace == "" && (vm.Org == nil || vm.Org.Namespace == "")
	entryFrame.anonymousOtherAPICaller = vm.anonymousEntry && callerClass == "" && callerMethod.Name == "" && !callerTrigger &&
		len(vm.callStack) == 0 && method.APIVersion != callerMethod.APIVersion
	entryFrame.anonymousStackEntry = sameVersionAnonymousCaller && vm.anonymousEntry && vm.currentAsyncKind == "" &&
		(apexversion.Range{Since: 62, Until: 69}).Allows(callerMethod.APIVersion)
	if sameVersionAnonymousCaller && callerHasStatement &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(callerMethod.APIVersion) {
		entryFrame.anonymousCallerLine = callLine
		if method.IsStatic && len(method.Params) == 0 && len(method.Program.Instructions) == 1 {
			inst := method.Program.Instructions[0]
			entryFrame.anonymousDirectCandidate = inst.Op == ir.OpThrow && inst.Expr.Kind == ir.ExprCall &&
				strings.HasPrefix(inst.Expr.Callee, "new:") && len(inst.Expr.Args) == 0 && len(inst.Expr.NamedArgs) == 0 && inst.Expr.Left == nil
		}
	}
	vm.callStack = append(vm.callStack, entryFrame)
	vm.typeContextNow = nil
	frameHeap := methodHeapFrameCost(&method)
	vm.heapFrameTotal += frameHeap
	instanceFrames, constructorFrames := heapInstanceFrameOf(&method, frame["this"])
	vm.heapInstanceFrames += instanceFrames
	vm.heapConstructorFrames += constructorFrames
	if entry := vm.testExecutionEntry; entry != nil && instanceFrames != 0 {
		entry.heapInstanceCalled = true
	}
	if entry := vm.testExecutionEntry; entry != nil && entry.asyncHeap != nil {
		h := entry.asyncHeap
		if len(vm.callStack) == h.depth {
			h.frame = frame
		} else if len(vm.callStack) > h.depth {
			previous := h.suspended
			h.suspended = h.nestedBytes(args)
			defer func() { h.suspended = previous }()
		}
	}
	if vm.work.tracking {
		methodWorkStart := vm.WorkCounts()
		defer func() { vm.work.recordMethod(method.Name, methodWorkStart, vm.WorkCounts()) }()
	}
	if traceIsEnabled(result) {
		traceStart, traceStartedAt := traceSpanStart(result)
		appendTrace(result, "apex.method."+triggerDisplayName(method.Name), "apex.method", vm.traceMethodArgs(method))
		defer func() {
			appendDurationTrace(
				result,
				"apex.method."+triggerDisplayName(method.Name),
				"apex.method",
				traceStart,
				traceDurationSince(traceStartedAt),
				vm.traceMethodArgs(method),
			)
		}()
	}
	defer func() {
		lastCall := len(vm.callStack) - 1
		vm.callStack[lastCall] = callFrame{}
		vm.callStack = vm.callStack[:lastCall]
		vm.heapFrameTotal -= frameHeap
		vm.heapInstanceFrames -= instanceFrames
		vm.heapConstructorFrames -= constructorFrames
		vm.Globals = caller
		vm.VarTypes, vm.callSite = callerTypes, callerSite
		vm.finalLocals = callerFinals
		vm.closedSOQLLocals, vm.dynamicSOQLBindRoute, vm.bindFrame = callerClosedLocals, callerBindRoute, callerBindFrame
		vm.restoreHeapLoops(callerHeapLoops)
		vm.currentClass = callerClass
		vm.currentMethod = callerMethod
		vm.currentTrigger = callerTrigger
		vm.typeContextNow = callerContext
		vm.currentStatement = callerStatement
		vm.currentSource = callerSource
		vm.callPos = callerCallPos
		vm.hasStatement = callerHasStatement
		lastScope := len(vm.scopeStack) - 1
		vm.scopeStack[lastScope] = nil
		vm.scopeStack = vm.scopeStack[:lastScope]
		vm.hb.returned(lastScope)
	}()

	if entered != nil {
		*entered = true
	}
	value, err := vm.executeMethodBody(method, callerClass, args, result, callLine, callerMethod.Name == "" && !callerTrigger)
	if err != nil {
		// A caller can catch an Apex exception and observe mutations made before the throw.
		var thrown *apexThrowError
		if !errors.As(err, &thrown) {
			return Null, err
		}
	}
	vm.returnMethodAliases(&method, caller, frame, args, receiver.Kind != ValueNull, receiverOriginal, receiverSnapshot,
		paramSnapshots, paramOriginals, materializedCurrentPageParams, hasDuplicateParams, collectionMutationSeqBefore)
	if err != nil {
		return Null, err
	}
	if method.IsConstructor {
		if updated, ok := frame["this"]; ok && updated.Kind == ValueObject {
			return updated, nil
		}
	}
	return value, nil
}

// returnMethodAliases shows the caller what a call changed in the collections
// and objects it was given.
func (vm *VM) returnMethodAliases(method *Method, caller, frame map[string]Value, args []Value, hasReceiver bool, receiverOriginal Value, receiverSnapshot aliasSnapshot,
	paramSnapshots []aliasSnapshot, paramOriginals []Value, materializedCurrentPageParams map[string]bool, hasDuplicateParams bool, collectionMutationSeqBefore uint64) {
	methodReturnAliasMutations := methodReturnAliasMutationCollector{}
	for i, param := range method.Params {
		updated, ok := frame[param.Name]
		if !ok {
			continue
		}
		slot := i
		if hasDuplicateParams {
			slot = methodParamSlot(method.Params, i)
		}
		if materializedCurrentPageParams[param.Name] {
			vm.currentPage = updated
		}
		previous := paramSnapshots[slot]
		if valueAliasSnapshotMatch(previous, updated) {
			if vm.callLeftUnchanged(caller, paramOriginals[slot], updated, collectionMutationSeqBefore) {
				continue
			}
			methodReturnAliasMutations.append(methodReturnAliasMutation{
				previous:                    previous,
				original:                    paramOriginals[slot],
				updated:                     updated,
				refreshNestedCollections:    vm.collectionMutationSeq != collectionMutationSeqBefore,
				collectionMutationSeqBefore: collectionMutationSeqBefore,
			}, len(method.Params)+1)
			continue
		}
		for _, arg := range args {
			if !valueAliasMatch(arg, updated) {
				continue
			}
			vm.propagateValueMutationToScope(caller, arg, updated)
			vm.propagateValueMutationToStatics(arg, updated)
			vm.propagateUpdatedValueAliases(caller, updated, collectionMutationSeqBefore)
			break
		}
	}
	if hasReceiver {
		if updated, ok := frame["this"]; ok && valueAliasSnapshotMatch(receiverSnapshot, updated) &&
			!vm.callLeftUnchanged(caller, receiverOriginal, updated, collectionMutationSeqBefore) {
			methodReturnAliasMutations.append(methodReturnAliasMutation{
				previous:                    receiverSnapshot,
				original:                    receiverOriginal,
				updated:                     updated,
				refreshNestedCollections:    vm.collectionMutationSeq != collectionMutationSeqBefore,
				collectionMutationSeqBefore: collectionMutationSeqBefore,
			}, len(method.Params)+1)
		}
	}
	if mutation, ok := methodReturnAliasMutations.single(); ok {
		if vm.propagateMethodReturnAliasSnapshotMutationToScope(
			caller,
			mutation.previous,
			mutation.original,
			mutation.updated,
			mutation.refreshNestedCollections,
			mutation.collectionMutationSeqBefore,
		) {
			vm.propagateAliasSnapshotToStatics(mutation.previous, mutation.updated)
			vm.propagateUpdatedValueAliases(caller, mutation.updated, mutation.collectionMutationSeqBefore)
		}
	} else if batch := methodReturnAliasMutations.batch(); vm.tryPropagateMethodReturnAliasSnapshotMutationsToScope(caller, batch) {
		for _, mutation := range batch {
			vm.propagateAliasSnapshotToStatics(mutation.previous, mutation.updated)
			vm.propagateUpdatedValueAliases(caller, mutation.updated, mutation.collectionMutationSeqBefore)
		}
	} else {
		for _, mutation := range batch {
			if !vm.propagateMethodReturnAliasSnapshotMutationToScope(
				caller,
				mutation.previous,
				mutation.original,
				mutation.updated,
				mutation.refreshNestedCollections,
				mutation.collectionMutationSeqBefore,
			) {
				continue
			}
			vm.propagateAliasSnapshotToStatics(mutation.previous, mutation.updated)
			vm.propagateUpdatedValueAliases(caller, mutation.updated, mutation.collectionMutationSeqBefore)
		}
	}
	vm.refreshCallerEscapedCollectionAliases(caller, collectionMutationSeqBefore)
}

func (vm *VM) executeMethodBody(method Method, callerClass string, args []Value, result *Result, callLine int, anonymousCaller bool) (Value, error) {
	out, err := vm.executeMethodHeapBody(method, callerClass, result)
	return vm.finishMethodBody(&method, args, out, err, callLine, anonymousCaller)
}

// finishMethodBody turns how a body ended into the call's value or error.
func (vm *VM) finishMethodBody(method *Method, args []Value, out execOutcome, err error, callLine int, anonymousCaller bool) (Value, error) {
	if err != nil {
		var thrown *apexThrowError
		if errors.As(err, &thrown) {
			if len(thrown.stack) == 0 {
				thrown.stack = vm.rawStackFrames()
			}
			return Null, thrown
		}
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return Null, err
		}
		var pageFailure *StandardControllerPageError
		if errors.As(err, &pageFailure) {
			return Null, pageFailure
		}
		var unwind *triggerDepthUnwind
		if errors.As(err, &unwind) {
			// The depth failure must keep its type through a handler class.
			return Null, unwind
		}
		runtimeErr := vm.methodRuntimeError(err)
		var fault *systemMethodFault
		if vm.toolingExecuteAnonymous && errors.As(err, &fault) {
			if fault.methodError == nil {
				fault.methodError = runtimeErr
				fault.frames = slices.Clone(runtimeErr.Stack)
				if fault.callLine > 0 && len(fault.frames) > 0 {
					fault.frames[0].Line = fault.callLine
				}
			}
			if len(vm.callStack) == 1 && anonymousCaller {
				fault.anonymousLine = callLine
			}
			return Null, fault
		}
		return Null, runtimeErr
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
		coerced, err := vm.coerceMethodReturn(returnType, value)
		if err != nil {
			return Null, fmt.Errorf("%s return: %w", method.Name, err)
		}
		coerced.Static = returnType
		if inferred := vm.inferEmptySObjectListRuntimeType(returnType, coerced, args); inferred != "" {
			coerced.Runtime = inferred
		}
		value = coerced
	}
	return value, nil
}

// currentCallLine locates the method-name token or the new token for a constructor.
func (vm *VM) currentCallLine() int {
	line := vm.currentStatement.Line
	if vm.callPos > 0 && vm.hasStatement && vm.currentSource != "" {
		callLine, _ := vm.currentMethod.sourcePosition(vm.sourceLineColumnCached(vm.currentSource, vm.callPos))
		line = max(line, callLine)
	}
	return line
}

func (vm *VM) methodRuntimeError(err error) *RuntimeError {
	var runtimeErr *RuntimeError
	if errors.As(err, &runtimeErr) {
		if len(runtimeErr.Stack) == 0 {
			runtimeErr.Stack = vm.stackFrames()
		}
		return runtimeErr
	}
	// The read-only collection fault is uncatchable but keeps its native
	// type in a test result (review_round10 g_test).
	if err.Error() == readOnlyCollectionFault {
		return &RuntimeError{Type: "System.FinalException", Message: "Collection is read-only", Stack: vm.stackFrames()}
	}
	return &RuntimeError{Type: "RuntimeError", Message: err.Error(), Stack: vm.stackFrames()}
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
			if _, err := vm.coerceMethodArgument(paramType, args[i]); err != nil {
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

// startsWithTypeName tells whether the first name of a path names a type.
func (vm *VM) startsWithTypeName(path string) bool {
	root, _, _ := strings.Cut(path, ".")
	if _, ok := vm.lookupClass(root); ok {
		return true
	}
	if _, ok := vm.resolveObjectName(root); ok {
		return true
	}
	lower := strings.ToLower(root)
	for _, name := range []string{lower, "system." + lower, "schema." + lower} {
		if _, ok := lookupGeneratedPlatformType(name); ok {
			return true
		}
	}
	return false
}

// callMember calls a method behind a variable. An exception of Apex code that
// ran for the receiver goes on. When a null variable is on the way of a path,
// the path can still name a type: the call stays unhandled and receiverFault
// keeps the exception for the caller, to be thrown when nothing else answers
// the call.
func (vm *VM) callMember(callee string, args []Value, result *Result, receiverFault *error) (Value, bool, error) {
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
		if strings.HasPrefix(class.SuperClass, "CartExtension.") {
			if value, handled, err := vm.callCartExtensionCalculatorSuper(class, receiver, method, args); handled || err != nil {
				return value, true, err
			}
		}
		target, ok, ambiguous := vm.resolveInstanceMethodForArgs(vm.resolvedSuperClassName(class), method, args)
		if ambiguous {
			return Null, true, vm.ambiguousOverloadError(callee, args)
		}
		if !ok {
			if class.Name != "" && class.SuperClass == "" &&
				((strings.EqualFold(method, "hashCode") && len(args) == 0) || (strings.EqualFold(method, "equals") && len(args) == 1)) {
				return vm.callObjectMember(receiver, method, args)
			}
			if value, updated, mutated, handled, err := vm.callPlatformObjectMember(receiver, method, args, result); handled || err != nil {
				if mutated {
					vm.Globals["this"] = updated
				}
				return value, true, err
			}
			return Null, true, unsupportedCallError(callee)
		}
		if strings.HasPrefix(target.ClassName, "CartExtension.") && !strings.HasPrefix(class.SuperClass, "CartExtension.") {
			// A deeper subclass reaches the platform class through a project parent.
			if value, handled, err := vm.callCartExtensionCalculatorSuperOf(target.ClassName, receiver, method, args); handled || err != nil {
				return value, true, err
			}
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
		accessorRuns := vm.accessorRuns
		receiver, err := vm.lookupName(receiverName, true)
		if err != nil {
			// A governor limit during lookup aborts the call. Falling back
			// would evaluate the failing static initializer again.
			var limit *RuntimeError
			if errors.As(err, &limit) && limit.Type == "System.LimitException" || vm.failedInApex(err, accessorRuns) {
				return Null, true, err
			}
			// RestContext is a built-in static receiver, so a null
			// field lookup is an instance failure rather than an unknown call.
			if _, restContext := canonicalRestContextPath(receiverName); restContext {
				return Null, true, err
			}
			if _, ok := vm.Globals[parts[0]]; ok {
				return Null, true, err
			}
			// Account.SObjectType means the object, whatever variable has its name.
			var thrown *apexThrowError
			if errors.As(err, &thrown) && !strings.EqualFold(parts[1], "SObjectType") {
				*receiverFault = err
			}
			return Null, false, nil
		}
		return vm.callValueMember(receiverName, receiver, method, args, result)
	}
	if strings.EqualFold(receiverName, "this") {
		receiver, err := vm.lookup(receiverName)
		if err != nil {
			return Null, true, err
		}
		return vm.callValueMember(receiverName, receiver, method, args, result)
	}
	if vm.activeTrigger != nil {
		if receiver, ok, err := vm.triggerAccessor(receiverName, "get", nil); ok {
			if err != nil {
				return Null, true, err
			}
			return vm.callValueMember(receiverName, receiver, method, args, result)
		}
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
		if vm.staticReceiverName(receiverName, method) && !vm.hasRuntimeReceiver(receiverName) {
			return Null, false, nil
		}
		if thisValue, hasThis := vm.Globals["this"]; hasThis && thisValue.Kind == ValueObject {
			if _, _, hasField := objectFieldValue(thisValue, receiverName); hasField {
				accessorRuns := vm.accessorRuns
				receiver, err := vm.lookup(receiverName)
				if err != nil {
					if vm.failedInApex(err, accessorRuns) || !strings.Contains(err.Error(), "unknown variable") {
						return Null, true, err
					}
					return Null, false, nil
				}
				return vm.callValueMember(receiverName, receiver, method, args, result)
			}
		}
		if declared := vm.declaredReceiverType(receiverName); isMapType(declared) || collectionBase(declared) != "" {
			accessorRuns := vm.accessorRuns
			receiver, err := vm.lookup(receiverName)
			if err == nil {
				return vm.callValueMember(receiverName, receiver, method, args, result)
			}
			if vm.failedInApex(err, accessorRuns) || !strings.Contains(err.Error(), "unknown variable") {
				return Null, true, err
			}
		}
		staticContext := vm.currentClass
		if staticContext == "" {
			staticContext = vm.currentMethod.ClassName
		}
		if staticContext != "" {
			if field, owner, ok := vm.lookupStaticField(staticContext, receiverName); ok {
				if vm.typeBeforeInheritedCall(receiverName, owner, field, callee) {
					return Null, false, nil
				}
				if mapLikeMemberName(method) && field.Value.Kind != ValueMap {
					if strictField, strictOwner, strictOK := vm.lookupStaticFieldStrict(staticContext, receiverName); strictOK {
						field = strictField
						owner = strictOwner
					}
				}
				if err := vm.checkFieldAccess(owner, field.Access, receiverName, field.Modifiers); err != nil {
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
				if err := vm.checkFieldAccess(owner, field.Access, receiverName, field.Modifiers); err != nil {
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
		accessorRuns := vm.accessorRuns
		var err error
		receiver, err = vm.lookup(receiverName)
		if vm.failedInApex(err, accessorRuns) {
			return Null, true, err
		}
		if err != nil {
			return Null, false, nil
		}
		return vm.callValueMember(receiverName, receiver, method, args, result)
	}
	return vm.callValueMember(receiverName, receiver, method, args, result)
}

func (vm *VM) lookupNamespaceStaticField(namespace, fieldName string) (Field, string, bool) {
	if vm.lacksNamespaceStaticField(namespace, fieldName) {
		if verifyStaticFieldNames {
			if _, owner, ok := vm.searchNamespaceStaticField(namespace, fieldName); ok {
				panic("static field names: " + owner + "." + fieldName + " is not listed")
			}
		}
		return Field{}, "", false
	}
	return vm.searchNamespaceStaticField(namespace, fieldName)
}

func (vm *VM) searchNamespaceStaticField(namespace, fieldName string) (Field, string, bool) {
	var best Field
	var owner string
	bestScore := -1
	for _, class := range vm.classEntriesNoLazy() {
		if !strings.EqualFold(class.Namespace, namespace) {
			continue
		}
		field, ok := vm.lookupClassStaticField(&class, fieldName, false)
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
				return field, class.runtimeName(), true
			}
			for candidate, field := range class.StaticFields {
				if !strings.EqualFold(candidate, fieldName) {
					continue
				}
				if field.Name == "" {
					field.Name = candidate
				}
				field.StorageName = candidate
				return field, class.runtimeName(), true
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
	if !strings.Contains(receiverName, ".") {
		for _, className := range vm.lookupContextClasses() {
			if typ := vm.fieldPathTargetType(className, []string{receiverName}); typ != "" {
				return typ
			}
		}
	}
	if hasPrefixFold(receiverName, "this.") && vm.currentClass != "" {
		parts := strings.Split(receiverName, ".")
		if len(parts) > 1 {
			if typ := vm.fieldPathTargetType(vm.currentClass, parts[1:]); typ != "" {
				return typ
			}
		}
	}
	if className, memberName, ok := vm.splitStaticFieldMember(receiverName); ok {
		preferDependency := vm.classMemberReferenceUsesExplicitNamespace(receiverName, className)
		if field, _, ok := vm.staticFieldDeclaration(className, memberName, preferDependency); ok {
			return field.Type
		}
	}
	if strings.Contains(receiverName, ".") {
		// A field of an object behind a local or a static. The object in it carries
		// the view of the variable that it was last written through.
		return vm.receiverPathType(receiverName)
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
		if err := vm.checkFieldAccess(owner, field.Access, fieldName, field.Modifiers); err != nil {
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
	index := lastIndexLower(callee, ".class.")
	if index < 0 {
		return Null, false, nil
	}
	method := callee[index+len(".class."):]
	if method == "" || strings.Contains(method, ".") {
		return Null, false, nil
	}
	receiverName := callee[:index+len(".class")]
	receiver, err := vm.lookup(receiverName)
	if vm.staticFailed(err) {
		return Null, true, err
	}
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

func (vm *VM) callValueMember(receiverName string, receiver Value, method string, args []Value, result *Result) (Value, bool, error) {
	v, handled, err := vm.dispatchValueMember(receiverName, receiver, method, args, result)
	if err == nil && handled && receiver.Kind == ValueObject && !receiver.classInstance && rawCollectionResult(v) {
		v = vm.platformCollectionResult(receiver.Type, method, args, false, v)
	}
	return v, handled, err
}

func (vm *VM) dispatchValueMember(receiverName string, receiver Value, method string, args []Value, result *Result) (Value, bool, error) {
	receiver.seal()
	if handled, err := numericSlotMember(receiver, method); handled {
		return Null, true, err
	}
	if err := vm.numericSlotCollectionCall(receiver, method, args); err != nil {
		return Null, true, err
	}
	receiver = receiver.currentMapKeySet()
	if vm.limitMode == LimitModeStrict && heapBoundMode != heapBoundOff {
		if end := vm.heapBoundMemberCall(receiver, method, args); end != nil {
			defer end()
		}
	}
	vm.noteHeapReceiver(receiver, method)
	normalizeFieldMapHolderArgs(args)
	if receiver.Kind == ValueMap && (receiver.mapBackingShared || receiver.mapEntriesShared || isGlobalDescribeMap(receiver)) && mapMutatingMemberName(method) {
		if globalDescribeMapReadOnly(receiver, method) {
			return Null, true, errors.New(readOnlyCollectionFault)
		}
		vm.prepareSharedMapMutation(&receiver)
	}
	if isIteratorValue(receiver) && (strings.EqualFold(method, "hasNext") || strings.EqualFold(method, "next")) {
		if _, locator := receiver.Fields["__queryLocator"]; locator {
			value, updated, mutated, handled, err := vm.callQueryLocatorIterator(receiver, method, args)
			if mutated && receiverName != "" {
				if storeErr := vm.storeReceiver(receiverName, updated); storeErr != nil {
					return Null, true, storeErr
				}
			}
			return value, handled, err
		}
		method = canonicalStdlibMemberName(method, "hasNext", "next")
		if collection, tracked := receiver.Fields["__collection"]; tracked {
			// A List.add invalidates the iterator. Both cursor operations detect
			// the mutation when they are called, after the add has completed.
			if len(args) == 0 && (collection.Kind == ValueList || method == "next") {
				if err := vm.collectionTraversalMutationError(collection, uint64(receiver.Fields["__mutationEpoch"].Int)); err != nil {
					return Null, true, vm.locateAnonymousCollectionMutation(err, true)
				}
			}
			value, updated, mutated, handled, err := vm.callIteratorMember(receiver, method, args)
			if mutated && updated.Fields["__index"].Int >= int64(len(updated.Fields["__values"].Coll.GetList())) {
				vm.releaseCollectionIterator(updated)
			}
			if mutated && receiverName != "" {
				if storeErr := vm.storeReceiver(receiverName, updated); storeErr != nil {
					return Null, true, storeErr
				}
			}
			return value, handled, err
		}
	}
	if (receiver.Kind == ValueList || receiver.Kind == ValueSet) && strings.EqualFold(method, "iterator") && len(args) == 0 {
		return vm.newCollectionIterator(receiver), true, nil
	}
	if dataWeaveStaticScriptReceiver(receiverName) && strings.EqualFold(method, "createScript") {
		value, err := vm.dataWeaveCreateScript(args)
		return value, true, err
	}
	if strings.EqualFold(method, "addError") && strings.Contains(receiverName, ".") {
		value, handled, err := vm.callSObjectFieldAddError(strings.Split(receiverName, "."), args)
		if handled || err != nil {
			return value, true, err
		}
	}
	if receiver.Kind == ValueNull {
		if strings.EqualFold(receiver.Type, "Boolean") && strings.EqualFold(method, "equals") {
			return Null, true, newExceptionError("NullPointerException", "Argument 1 cannot be null")
		}
		if (strings.EqualFold(receiver.Type, "Integer") || strings.EqualFold(receiver.Type, "Long")) && strings.EqualFold(method, "format") {
			return Null, true, newExceptionError("NullPointerException", "Argument cannot be null.")
		}
		if strings.EqualFold(receiver.Type, "Blob") && method == "toString" {
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Blob.toString expects 0 arguments")
			}
			return Null, true, newExceptionError("System.NullPointerException", "Argument cannot be null.")
		}
		if isImplicitCurrentPageNull(receiver) {
			if vm.currentPage.Kind == "" {
				vm.currentPage = newPageReference("")
			}
			receiver = vm.currentPage
		} else {
			if strings.EqualFold(canonicalApexScalarType(receiver.Type), "Double") {
				return Null, true, newExceptionError("NullPointerException", "Argument cannot be null.")
			}
			return Null, true, newNullDereferenceError(nullMemberContext(receiverName, method))
		}
	}
	if receiver.Kind != ValueMap && mapLikeMemberName(method) {
		if declared := vm.declaredReceiverType(receiverName); isMapType(declared) {
			coerced := typedMap(declared)
			if receiver.Kind == ValueObject && receiver.Fields != nil {
				if mapField, ok := vm.privateDescribeFieldMap(receiver); ok && mapField.Kind == ValueMap {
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
	if value, handled, err := vm.callLocaleNumberFormatMember(receiver, method, args); handled || err != nil {
		return value, true, err
	}
	if receiver.Kind == ValueString && strings.EqualFold(method, "template") && len(args) == 1 && args[0].Kind == ValueNull {
		return Null, true, newExceptionError("System.NullPointerException", "Argument cannot be null.")
	}
	if receiver.Kind == ValueString && strings.EqualFold(method, "template") && len(args) == 1 && args[0].Kind == ValueMap {
		text, err := stringTemplate(receiver.Text, args[0], func(value Value) (string, error) {
			if value.Kind != ValueObject {
				return value.String(), nil
			}
			target, ok, ambiguous := vm.resolveInstanceMethodForArgs(value.Type, "toString", nil)
			if ambiguous {
				return "", vm.ambiguousOverloadError("toString", nil)
			}
			if !ok || target.IsStatic || methodHasModifier(target.Modifiers, "passive-generated") {
				// Dates and Datetimes render as they do in a string concatenation.
				// NATIVE String.template Date and Datetime values apex_release_gates/org.tsv anonymous 62.0 67.0
				text, err := vm.stubNamespaceExpressionText(value, result)
				if err != nil {
					return "", err
				}
				return concatStringText(value, text), nil
			}
			out, err := vm.callMethodWithReceiver(target, value, nil, result)
			if err != nil {
				return "", err
			}
			if out.Kind != ValueString {
				return "", fmt.Errorf("%s returned %s, want String", target.Name, out.Kind)
			}
			return out.Text, nil
		})
		if err != nil {
			return Null, true, err
		}
		return String(text), true, nil
	}
	// Generic record-list reflection needs the VM's type context. The
	// stateless helper otherwise selects the first record. Keep other list
	// views, including non-record lists, on their existing stdlib path.
	if receiver.Kind == ValueList && strings.EqualFold(method, "getSObjectType") {
		if elementType, ok := collectionElementType(receiver.Type); ok && strings.EqualFold(elementType, "SObject") {
			return vm.callListValueMember(receiverName, receiver, "getSObjectType", args, result)
		}
	}
	if value, handled := vm.objectViewStringEquals(receiverName, receiver, method, args); handled {
		return value, true, nil
	}
	if receiver.Kind == ValueString {
		if value, handled, err := vm.callCachedStringMember(receiver, method, args); handled || err != nil {
			return value, handled, err
		}
	}
	capturedRegexAPI := false
	if receiver.Kind == ValueString {
		switch {
		case strings.EqualFold(method, "replaceAll"):
			capturedRegexAPI = vm.stringReplaceAllAssertionCaptured(args)
		case strings.EqualFold(method, "split"), strings.EqualFold(method, "replaceFirst"):
			capturedRegexAPI = vm.regexDateCapturedAPI()
		}
	}
	if value, updated, mutated, ok, err := vm.callStdlibMember(receiver, method, args, capturedRegexAPI); ok || err != nil {
		if runtimeErr, ok := err.(*RuntimeError); ok && len(runtimeErr.Stack) == 0 {
			runtimeErr.Stack = vm.stackFrames()
		}
		if mutated {
			if err := vm.storeReceiver(receiverName, updated); err != nil {
				return Null, true, err
			}
			vm.propagateCollectionMutationFromSnapshot(snapshotAlias(receiver), updated)
		}
		return value, true, err
	}
	if (receiver.Kind == ValueList || receiver.Kind == ValueSet) && strings.EqualFold(method, "equals") {
		if len(args) != 1 {
			if receiver.Kind == ValueSet {
				return Null, true, fmt.Errorf("Set.equals expects 1 argument")
			}
			return Null, true, fmt.Errorf("List.equals expects 1 argument")
		}
		equal, err := vm.apexEquals(receiver, args[0], result)
		return Bool(equal), true, err
	}

	if receiver.Kind == ValueMap && strings.EqualFold(method, "equals") {
		if len(args) != 1 {
			return Null, true, fmt.Errorf("Map.equals expects 1 argument")
		}
		equal, err := vm.apexMapsEqual(receiver, args[0], result, false)
		return Bool(equal), true, err
	}
	if receiver.Kind != ValueObject && !(strings.EqualFold(method, "clone") && (receiver.Kind == ValueList || receiver.Kind == ValueSet || receiver.Kind == ValueMap)) {
		if receiver.Kind == ValueString && strings.EqualFold(method, "name") && len(args) == 0 && (receiverName == "" || vm.declaredReceiverIsEnum(receiverName)) {
			return String(receiver.Text), true, nil
		}
		if value, handled, err := vm.callObjectMember(receiver, method, args); handled || err != nil {
			return value, true, err
		}
	}
	if receiver.Kind == ValueObject {
		return vm.callObjectValueMember(receiverName, receiver, method, args, result)
	}
	return vm.callNonObjectValueMember(receiverName, receiver, method, args, result)
}

// callObjectMember shares ordinary-class formatting with String.valueOf and
// retains the display-name rule for other source-defined nested objects.
// The runtime type remains fully qualified for dispatch.
func (vm *VM) callObjectMember(receiver Value, method string, args []Value) (Value, bool, error) {
	if len(args) == 0 && strings.EqualFold(method, "toString") {
		if name, ok := dataWeaveScriptHandleName(receiver); ok {
			return String(name), true, nil
		}
	}
	if len(args) == 0 && canonicalObjectMemberMethod(method) == "toString" &&
		(receiver.Kind == ValueList || receiver.Kind == ValueSet || receiver.Kind == ValueMap) {
		text, err := vm.displayString(receiver, nil)
		return String(text), true, err
	}
	if len(args) == 0 && strings.EqualFold(method, "hashCode") &&
		(receiver.Kind == ValueList || receiver.Kind == ValueSet || receiver.Kind == ValueMap) {
		hash, err := vm.collectionHashCode(receiver, &Result{})
		return Int(int64(hash)), true, err
	}
	if len(args) == 0 && strings.EqualFold(method, "hashCode") && receiver.Kind == ValueObject &&
		(sObjectValueType(receiver.Type) || strings.EqualFold(receiver.Type, "Datetime")) {
		return Int(int64(valueHashCodeEnv(vm.hashEnv(), receiver))), true, nil
	}
	if len(args) == 0 && canonicalObjectMemberMethod(method) == "toString" && receiver.Kind == ValueObject && !receiver.projectClass {
		receiver = vm.displayedSObject(receiver)
	}
	if text, captured := vm.stubNamespaceObjectText(receiver, method, args); captured {
		return String(text), true, nil
	}
	// Native toString and String.valueOf of a stub proxy agree; use the same
	// generic stub display as valueOf, debug and concatenation.
	if _, proxy := stubProxyTypeName(receiver); proxy && canonicalObjectMemberMethod(method) == "toString" && len(args) == 0 {
		return String(vm.stubProxyDisplayString(receiver, make(map[uint64]bool))), true, nil
	}
	if receiver.Kind == ValueObject && canonicalObjectMemberMethod(method) == "toString" {
		if len(args) == 0 {
			if text, ok := vm.saleResponseString(receiver); ok {
				return String(text), true, nil
			}
		}
		if class, ok := vm.lookupClass(runtimeObjectType(receiver)); ok &&
			strings.TrimSpace(class.Namespace) == "" {
			// Both ordinary display calls use brackets.
			if len(args) == 0 && (vm.displaysDeclaredFields(receiver) || vm.hasDeclaredOrdinaryClassFields(receiver)) {
				text, err := vm.defaultObjectDisplay(receiver, nil)
				return String(text), true, err
			}
			if strings.Contains(class.Name, ".") {
				display := receiver
				display.Type = shortTypeName(class.Name)
				return callObjectMember(display, method, args)
			}
		}
	}
	return callObjectMember(receiver, method, args)
}

// callObjectValueMember dispatches a member call whose receiver is a class
// instance or platform object: stub proxies, enums, managed passive members,
// platform objects, user-class methods, and
// SObject members. It is the ValueObject arm of callValueMember.
func (vm *VM) callObjectValueMember(receiverName string, receiver Value, method string, args []Value, result *Result) (Value, bool, error) {
	if vm.slackCatalog != nil && strings.HasPrefix(runtimeObjectType(receiver), "Slack.") {
		if value, updated, mutated, handled, err := vm.callSlackProjectMember(receiver, method, args, result); handled || err != nil {
			if mutated && err == nil {
				err = vm.storeReceiver(receiverName, updated)
			}
			return value, true, err
		}
	}
	special := objectTypeRouteOf(receiver.Type)
	if special.cart || memberRouteVerify {
		if value, handled, err := vm.callCartObjectMember(receiver, method, args); handled || err != nil {
			if !special.cart {
				panic(verificationFault("member route: a cart answers " + receiver.Type + "." + method))
			}
			return value, true, err
		}
	}
	if vm.equalsUserObjectView(receiverName, receiver, method, args) {
		return vm.callObjectMember(receiver, method, args)
	}
	queueablePlatformObject := special.queueableSignature
	if queueablePlatformObject && strings.EqualFold(receiver.Type, "Builder") {
		_, queueablePlatformObject = vm.lookupClass(receiver.Type)
		queueablePlatformObject = !queueablePlatformObject
	}
	// A project Builder's methods take precedence over the native
	// signature handler. Passive generated classes also have Dependency=false;
	// their empty bodies must retain native dispatch (T002). S004 retains
	// explicit System platform dispatch.
	if queueablePlatformObject && !strings.HasPrefix(strings.ToLower(receiver.Type), "system.") {
		if class, exists := vm.lookupClass(receiver.Type); exists && !class.Dependency &&
			(len(class.Methods) == 0 || !passiveRuntimeClass(class)) {
			queueablePlatformObject = false
		}
	}
	if queueablePlatformObject {
		if value, updated, mutated, handled, err := vm.callPlatformObjectMember(receiver, method, args, result); handled || err != nil {
			if mutated {
				if err := vm.storeReceiver(receiverName, updated); err != nil {
					return Null, true, err
				}
			}
			return value, true, err
		}
	}
	if isStubProxy(receiver) {
		value, handled, err := vm.callStubProxyMember(receiver, method, args, result)
		if handled || err != nil {
			return value, true, err
		}
	}
	// R055/R056/R137/R138: generated standard symbols can also expose a
	// passive get method. Dynamic SObject field access must take precedence.
	if vm.isSObjectLikeType(receiver.Type) && strings.EqualFold(method, "get") && len(args) == 1 {
		if value, handled, err := vm.callSObjectMember(receiver, method, args); handled || err != nil {
			return value, true, err
		}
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
	// These platform objects also have generated standard-symbol classes. The
	// platform implementation must win over the generated passive method body;
	// otherwise project test runs return the passive default (usually null)
	// while direct VM execution reaches the real local contract.
	if special.platformFirst {
		if value, updated, mutated, handled, err := vm.callPlatformObjectMember(receiver, method, args, result); handled || err != nil {
			if mutated {
				if err := vm.storeReceiver(receiverName, updated); err != nil {
					return Null, true, err
				}
			}
			return value, true, err
		}
	}
	exceptionPlatformMember := special.exception
	if exceptionPlatformMember && len(args) == 0 && (strings.EqualFold(method, "getMessage") || strings.EqualFold(method, "getStackTraceString")) {
		// Custom exception accessors participate in normal virtual dispatch.
		// Generated passive accessors retain the platform implementation below.
		if target, found, ambiguous := vm.resolveValueInstanceMethodForArgs(receiverName, receiver, method, args); found && !ambiguous &&
			methodHasModifier(target.Modifiers, "override") && !methodHasModifier(target.Modifiers, "passive-generated") {
			exceptionPlatformMember = false
		}
	}
	if exceptionPlatformMember {
		if value, updated, mutated, handled, err := vm.callPlatformObjectMember(receiver, method, args, result); handled || err != nil {
			if mutated {
				if err := vm.storeReceiver(receiverName, updated); err != nil {
					return Null, true, err
				}
			}
			return value, true, err
		}
	}
	if err := vm.genericInterfaceComparatorArgumentError(receiverName, receiver, method, args); err != nil {
		return Null, true, err
	}
	if _, classExists := vm.lookupClass(receiver.Type); classExists && !strings.EqualFold(receiver.Runtime, "System.Cookie") {
		dispatchType := runtimeObjectType(receiver)
		target, ok, ambiguous := vm.resolveValueInstanceMethodForArgs(receiverName, receiver, method, args)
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
			if receiverType := vm.declaredReceiverType(receiverName); receiverType != "" {
				accessMethod = vm.dispatchAccessMethod(receiverType, target, method, args)
			} else if receiver.Static != "" {
				accessMethod = vm.dispatchAccessMethod(receiver.Static, target, method, args)
			}
			if err := vm.checkReceiverMethodAccess(receiverName, accessMethod); err != nil {
				return Null, true, err
			}
			value, err := vm.callMethodWithReceiver(target, receiver, args, result)
			if err == nil && len(args) == 0 && strings.EqualFold(method, "next") {
				view := vm.declaredReceiverType(receiverName)
				if view == "" {
					view = receiver.Static
				}
				value, err = vm.iteratorViewNextResult(view, value)
			}
			if err == nil && passiveGeneratedSelfReturn(target, receiver, value) {
				if err := vm.storeReceiver(receiverName, value); err != nil {
					return Null, true, err
				}
			}
			return value, true, err
		}
	}
	if value, updated, mutated, handled, err := vm.callPlatformObjectMember(receiver, method, args, result); handled || err != nil {
		if mutated {
			if err := vm.storeReceiver(receiverName, updated); err != nil {
				return Null, true, err
			}
		}
		return value, true, err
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
	target, ok, ambiguous := vm.resolveValueInstanceMethodForArgs(receiverName, receiver, method, args)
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
		if value, handled, err := vm.callObjectMember(receiver, method, args); handled || err != nil {
			return value, true, err
		}
		if value, handled := vm.generatedPlatformInstanceDefault(receiverName, receiver, method, args, result); handled {
			return value, true, nil
		}
		if value, handled, err := vm.callManagedPassiveMissingMember(receiver, method, args); handled || err != nil {
			return value, true, err
		}
		if receiver.Fields != nil {
			if mapField, ok := vm.privateDescribeFieldMap(receiver); ok && mapField.Kind == ValueMap {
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
		if !vm.currentMethod.Dependency && strings.Contains(dispatchType, ".") {
			short := shortTypeName(dispatchType)
			if vm.typeNameIsLocalClass(short) {
				if target, ok, ambiguous := vm.resolveLocalInstanceMethodForArgs(short, method, args); ambiguous {
					return Null, true, vm.ambiguousOverloadError(memberCallName(receiverName, short, method), args)
				} else if ok {
					if err := vm.checkMemberAccess(target.ClassName, target.Access, target.Name, target.Modifiers); err != nil {
						return Null, true, err
					}
					value, err := vm.callMethodWithReceiver(target, receiver, args, result)
					return value, true, err
				}
			}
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
	if receiverType := vm.declaredReceiverType(receiverName); receiverType != "" {
		accessMethod = vm.dispatchAccessMethod(receiverType, target, method, args)
	} else if receiver.Static != "" {
		accessMethod = vm.dispatchAccessMethod(receiver.Static, target, method, args)
	}
	if err := vm.checkReceiverMethodAccess(receiverName, accessMethod); err != nil {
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

func generatedPlatformRuntimePrecedenceType(typeName string) bool {
	switch {
	case strings.EqualFold(typeName, "Auth.JWT"),
		strings.EqualFold(typeName, "Auth.JWS"),
		strings.EqualFold(typeName, "Auth.JWTBearerTokenExchange"),
		strings.EqualFold(typeName, "commercepayments.PaymentsHttp"),
		strings.EqualFold(typeName, "Canvas.RenderContext"),
		strings.EqualFold(typeName, "Canvas.ApplicationContext"),
		strings.EqualFold(typeName, "Canvas.EnvironmentContext"),
		strings.EqualFold(typeName, "Context.IndustriesContext"):
		return true
	default:
		return false
	}
}

// callNonObjectValueMember dispatches a member call whose receiver is a
// collection or other non-object value (List, Set, Map, and the shared
// fall-through handling). It is the non-ValueObject arm of callValueMember.
func (vm *VM) callNonObjectValueMember(receiverName string, receiver Value, method string, args []Value, result *Result) (Value, bool, error) {
	switch receiver.Kind {
	case ValueList:
		method = canonicalCollectionMemberName("List", method)
		if value, handled, err := vm.callListValueMember(receiverName, receiver, method, args, result); handled || err != nil {
			return value, handled, err
		}
	case ValueSet:
		method = canonicalCollectionMemberName("Set", method)
		if value, handled, err := vm.callSetValueMember(receiverName, receiver, method, args, result); handled || err != nil {
			return value, handled, err
		}
	case ValueMap:
		method = canonicalCollectionMemberName("Map", method)
		if value, handled, err := vm.callMapValueMember(receiverName, receiver, method, args, result); handled || err != nil {
			return value, handled, err
		}
	}
	if value, handled := vm.generatedPlatformInstanceDefault(receiverName, receiver, method, args, result); handled {
		return value, true, nil
	}
	if receiver.Kind == ValueObject && receiver.Fields != nil {
		if mapField, ok := vm.privateDescribeFieldMap(receiver); ok && mapField.Kind == ValueMap {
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
	if err := vm.checkFieldAccess(owner, field.Access, receiverName, field.Modifiers); err != nil {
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
	if current.Kind == retry.Kind && strings.EqualFold(current.Type, retry.Type) && current.Ref == retry.Ref {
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
	switch collection {
	case "List":
		return listMemberNames.canonical(method)
	case "Set":
		return setMemberNames.canonical(method)
	case "Map":
		return mapMemberNames.canonical(method)
	}
	return method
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

func canonicalPlatformObjectMemberName(typeName, method string) string {
	if name, ok := platformObjectMemberName(typeName, method); ok {
		return name
	}
	return method
}

// platformObjectMemberName is the spelling the handlers of platform objects
// use for a member, if they name it.
func platformObjectMemberName(typeName, method string) (string, bool) {
	if strings.EqualFold(typeName, "TimeZone") && strings.EqualFold(method, "getID") {
		return "getID", true
	}
	if isExceptionType(typeName) {
		return exceptionObjectMemberNames.find(method)
	}
	return platformObjectMemberNames.find(method)
}

func (vm *VM) storeReceiver(receiverName string, value Value) error {
	return vm.storeReceiverWithInsertion(receiverName, value, nil)
}

func (vm *VM) storeReceiverWithInsertion(receiverName string, value Value, insertion *scalarInsertionWriteback) error {
	if isGlobalDescribeMap(value) || strings.EqualFold(value.Type, globalDescribeMapType) {
		vm.storeGlobalDescribeCacheEntry(value)
	}
	vm.updateMapKeySetBacking(value)
	if err := vm.writeMapKeySetRemovals(value); err != nil {
		return err
	}
	// Unsupported writebacks can fail after their collection backing changed.
	vm.mapPutParentContainment = nil
	if vm.publishCollection(&value) {
		return nil // The holder that name reads from shares the object.
	}
	if receiverName == "" {
		return nil
	}
	if (value.Kind == ValueMap || value.Kind == ValueList || value.Kind == ValueSet) && vm.sourceCollectionPropertyReceiver(receiverName) {
		// A getter returns the collection reference. Mutations propagate through
		// that reference without assigning the property or invoking its setter.
		return nil
	}
	if vm.storeTriggerContextMap(receiverName, value) {
		return nil
	}
	defer vm.heapBoundStored(value, vm.hb.seeds)
	if strings.Contains(receiverName, ".") {
		return vm.assignValueAfterInsertion(receiverName, value, false, insertion)
	}
	if _, declared := vm.VarTypes[receiverName]; !declared && !vm.hidesInstanceField(vm.currentClass, receiverName) {
		if this, ok := vm.Globals["this"]; ok && this.Kind == ValueObject {
			if _, _, _, ok := vm.lookupThisFieldRoot(this, receiverName); ok {
				return vm.assignValueAfterInsertion(receiverName, value, false, insertion)
			}
		}
	}
	if _, ok := vm.lookupGlobalName(receiverName); ok {
		return vm.assignValue(receiverName, value, false)
	}
	if _, _, _, ok := vm.outerLocal(receiverName); ok {
		return vm.assignValue(receiverName, value, false)
	}
	if vm.currentClass != "" {
		if _, _, ok := vm.lookupStaticField(vm.currentClass, receiverName); ok {
			return vm.assignValueAfterInsertion(receiverName, value, false, insertion)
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
	key, handled, err := vm.apexObjectHashMapKeyChecked(value)
	if err != nil {
		if value.Ref != 0 {
			return string(ValueObject) + ":" + value.Type + ":ref:" + strconv.FormatUint(value.Ref, 10), true
		}
		return "", false
	}
	return key, handled
}

func (vm *VM) apexObjectHashMapKeyChecked(value Value) (string, bool, error) {
	if isStubProxy(value) {
		return "", false, nil
	}
	if value.Kind != ValueObject || value.Type == "" ||
		(sObjectValueType(value.Type) && !vm.userClassShadowsSObjectType(value.Type)) ||
		hasPrefixFold(value.Type, "Schema.") || platformScalarObject(value.Type) ||
		strings.EqualFold(value.Type, "Type") {
		return "", false, nil
	}
	target, ok, ambiguous := vm.resolveInstanceMethodForArgs(value.Type, "hashCode", nil)
	if !ok || ambiguous || target.Name == "" || strings.EqualFold(target.ClassName, "Object") {
		if value.Ref != 0 {
			return string(ValueObject) + ":" + value.Type + ":ref:" + strconv.FormatUint(value.Ref, 10), true, nil
		}
		return "", false, nil
	}
	result, err := vm.callMethodWithReceiver(target, value, nil, &Result{})
	if err != nil {
		return "", true, err
	}
	if result.Kind != ValueInt {
		if value.Ref != 0 {
			return string(ValueObject) + ":" + value.Type + ":ref:" + strconv.FormatUint(value.Ref, 10), true, nil
		}
		return "", false, nil
	}
	return string(ValueObject) + ":" + value.Type + ":hash:" + strconv.FormatInt(result.Int, 10), true, nil
}

// Describe field maps use direct field names. Namespace-qualified keys must
// identify a declared field or an existing namespace alias.
func (vm *VM) invalidSObjectFieldMapKey(receiver, key Value) bool {
	if !isSObjectFieldMapValue(receiver) || key.Kind != ValueString {
		return false
	}
	name := key.Text
	if strings.ContainsRune(name, '.') {
		return true
	}
	separator := strings.Index(name, "__")
	if separator < 0 {
		return false
	}
	prefix := name[:separator]
	suffix := strings.ToLower(name[separator:])
	if suffix == "__c" || suffix == "__r" || suffix == "__pc" || suffix == "__pr" || suffix == "__s" {
		return false
	}
	// Preserve the runtime's current-namespace aliases for standard fields.
	// A foreign or doubled prefix cannot use that compatibility path.
	base := name[separator+2:]
	// A package-qualified custom field has two separators (for example
	// PKG__Provider__r). A second namespace in the field body, as in
	// PKG__OTHER__Household__c, is a doubled prefix and must remain invalid.
	orgNamespace := vm.Org != nil && strings.EqualFold(prefix, vm.Org.Namespace)
	objectName, _ := sObjectFieldMapObjectName(receiver)
	if (orgNamespace || strings.EqualFold(prefix, vm.currentCallerNamespace())) && storage.StripAnyNamespaceToken(base) == base {
		if orgNamespace || !storage.IsKnownStandardObject(objectName) {
			return false
		}
		_, declared := receiver.Coll.GetMap()[mapKey(String(strings.ToLower(name)))]
		return !declared
	}
	for _, alias := range []string{name, strings.ToLower(name)} {
		token, ok := receiver.Coll.GetMap()[mapKey(String(alias))]
		if !ok {
			continue
		}
		field, ok := sObjectFieldMapCanonicalFieldName(token)
		if ok && strings.EqualFold(vm.describeFieldNameOn(objectName, field), name) {
			return false
		}
	}
	return true
}

const copiedSObjectFieldMapRuntime = "sobjectfieldmap-copy"

// NATIVE owner field-map lookups: namespaced_field_keyset/describe/org.tsv:2-13.
func (vm *VM) ownedFieldMapBareTextKey(receiver, key Value) bool {
	if vm.Org == nil || vm.Org.Namespace == "" || key.Kind != ValueString ||
		!strings.HasSuffix(key.Text, "__c") || strings.Contains(key.Text[:len(key.Text)-3], "__") {
		return false
	}
	switch vm.currentSourceExecutionPolicy().APIVersion {
	case "62.0", "67.0", "68.0":
	default:
		return false
	}
	object, ok := sObjectFieldMapObjectName(receiver)
	if !ok {
		return false
	}
	canonical, definition, ok := vm.describeObjectDefinition(object)
	if !ok || !vm.ownedNamespacedCustomGlobalDescribe(canonical) {
		return false
	}
	fieldName, ok := storage.ResolveFieldName(definition, vm.Org.Namespace, key.Text)
	if !ok {
		return false
	}
	if !strings.EqualFold(fieldName, key.Text) {
		for candidate, local := range definition.Fields {
			if strings.EqualFold(candidate, key.Text) && strings.EqualFold(local.APIName, key.Text) {
				return false
			}
		}
	}
	field := definition.Fields[fieldName]
	if field.Type != storage.FieldString || (field.DisplayType != "" && !strings.EqualFold(field.DisplayType, "STRING")) || field.LongTextArea || field.AutoNumber || field.Encrypted || field.Formula != "" {
		return false
	}
	described := vm.describeFieldName(field.APIName)
	prefix, qualified := namespaceTokenPrefix(described)
	return qualified && strings.EqualFold(prefix, vm.Org.Namespace) && storage.StripNamespaceToken(vm.Org.Namespace, described) == key.Text
}

func (vm *VM) specialMapLookup(receiver, key Value) (Value, bool) {
	if receiver.Kind != ValueMap || key.Kind != ValueString {
		return Null, false
	}
	if objectName, ok := sObjectFieldMapObjectName(receiver); ok || strings.EqualFold(receiver.Type, "Schema.SObjectFieldMap") {
		if objectName != "" && vm.sObjectFieldMapKeyIsChildRelationship(objectName, key.Text) {
			return Null, true
		}
		for _, alias := range vm.sObjectFieldMapLookupAliases(key.Text) {
			if value, ok := receiver.Coll.GetMap()[mapKey(String(alias))]; ok {
				return value, true
			}
		}
		if objectName != "" {
			if receiver.sobjectFieldMapPolicy&completeFieldInventory == 0 && vm.canSynthesizeSObjectFieldMapField(objectName) {
				for _, alias := range vm.sObjectFieldMapLookupAliases(key.Text) {
					if systemField, ok := syntheticSObjectSystemField(alias); ok {
						if receiver.sobjectFieldMapPolicy&omitMetadataSystemModstamp != 0 && systemField.APIName == "SystemModstamp" {
							continue
						}
						identity, _ := storage.StandardObjectDescribeIdentityFor(objectName)
						if associatedAuditFieldAbsent(identity.AssociateEntityType, systemField.APIName) {
							continue
						}
						return vm.sObjectFieldToken(objectName, systemField.APIName), true
					}
				}
			}
		}
		return Null, false
	}
	if strings.EqualFold(receiver.Type, globalDescribeMapType) && !isGlobalDescribeMap(receiver) {
		if vm != nil {
			if resolved, ok := vm.resolveGlobalDescribeObjectName(key.Text); ok {
				return sObjectTypeToken(resolved), true
			}
		}
		for _, alias := range vm.schemaDescribeMapAliases(key.Text) {
			if value, ok := receiver.Coll.GetMap()[mapKey(String(alias))]; ok {
				return value, true
			}
		}
		return Null, false
	}
	if isGlobalDescribeMap(receiver) {
		if receiver.Fields[measuredGlobalInventoryField].Bool {
			stored, present := receiver.Coll.GetMap()[mapKey(String(strings.ToLower(strings.TrimSpace(key.Text))))]
			return stored, present
		}
		if vm != nil && vm.globalDescribeViewLacksKey(receiver, key.Text) {
			return Null, false
		}
		if vm != nil && !isStandardChangeEventName(key.Text) {
			if resolved, ok := vm.resolveGlobalDescribeObjectName(key.Text); ok && vm.globalDescribeContainsKeyNamesObject(key.Text, resolved) {
				return sObjectTypeToken(resolved), true
			}
		}
		for _, alias := range vm.schemaDescribeLookupAliases(key.Text) {
			if value, ok := receiver.Coll.GetMap()[mapKey(String(alias))]; ok {
				return value, true
			}
		}
		return Null, false
	}
	// Ordinary maps retain exact String keys even when every value is a
	// field token. Describe maps opt into aliases through their runtime mark
	// above; value-based inference can select another object's token.
	for _, value := range receiver.Coll.GetMap() {
		if value.Kind != ValueObject || !strings.EqualFold(value.Type, "Schema.RecordTypeInfo") {
			continue
		}
		if recordTypeInfoKeyMatches(value, key.Text) {
			return value, true
		}
	}
	return Null, false
}

func (vm *VM) specialMapContainsKey(receiver, key Value) bool {
	if receiver.Kind != ValueMap || key.Kind != ValueString {
		return false
	}
	if objectName, ok := sObjectFieldMapObjectName(receiver); ok || strings.EqualFold(receiver.Type, "Schema.SObjectFieldMap") {
		_ = objectName
		for _, alias := range vm.sObjectFieldMapLookupAliases(key.Text) {
			if _, ok := receiver.Coll.GetMap()[mapKey(String(alias))]; ok {
				return true
			}
		}
		return false
	}
	if strings.EqualFold(receiver.Type, globalDescribeMapType) && !isGlobalDescribeMap(receiver) {
		if vm != nil {
			if _, ok := vm.resolveGlobalDescribeObjectName(key.Text); ok {
				return true
			}
		}
		for _, alias := range vm.schemaDescribeMapAliases(key.Text) {
			if _, ok := receiver.Coll.GetMap()[mapKey(String(alias))]; ok {
				return true
			}
		}
		return false
	}
	if isGlobalDescribeMap(receiver) {
		if receiver.Fields[measuredGlobalInventoryField].Bool {
			_, present := receiver.Coll.GetMap()[mapKey(String(strings.ToLower(strings.TrimSpace(key.Text))))]
			return present
		}
		if vm != nil && vm.globalDescribeViewLacksKey(receiver, key.Text) {
			return false
		}
		if vm != nil {
			if resolved, ok := vm.resolveGlobalDescribeObjectName(key.Text); ok && vm.ownedGlobalDescribeLocalKey(key.Text, resolved) {
				return false
			}
		}
		if vm != nil && !isStandardChangeEventName(key.Text) {
			if resolved, ok := vm.resolveGlobalDescribeObjectName(key.Text); ok && vm.globalDescribeContainsKeyNamesObject(key.Text, resolved) {
				return true
			}
		}
		for _, alias := range vm.schemaDescribeLookupAliases(key.Text) {
			if _, ok := receiver.Coll.GetMap()[mapKey(String(alias))]; ok {
				return true
			}
		}
		return false
	}
	for _, value := range receiver.Coll.GetMap() {
		if value.Kind != ValueObject || !strings.EqualFold(value.Type, "Schema.RecordTypeInfo") {
			continue
		}
		if recordTypeInfoKeyMatches(value, key.Text) {
			return true
		}
	}
	return false
}

func recordTypeInfoKeyMatches(value Value, key string) bool {
	for _, field := range []string{"name", "developerName"} {
		candidate, ok := value.Fields[field]
		if !ok || candidate.Kind != ValueString {
			continue
		}
		if candidate.Text == key {
			return true
		}
		if compactRecordTypeKey(candidate.Text) != "" && compactRecordTypeKey(candidate.Text) == compactRecordTypeKey(key) {
			return true
		}
	}
	if candidate, ok := value.Fields["recordTypeId"]; ok {
		if candidateID, ok := idValueText(candidate); ok && storage.IDsEqual(storage.ID(candidateID), storage.ID(key)) {
			return true
		}
	}
	return false
}

func compactRecordTypeKey(value string) string {
	var b strings.Builder
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func metadataContainerPlatformObjectType(typeName string) bool {
	return strings.EqualFold(typeName, "Metadata.DeployContainer")
}

func authConfigurationPlatformObjectType(typeName string) bool {
	return strings.EqualFold(typeName, "Auth.AuthConfiguration") || strings.EqualFold(typeName, "auth.AuthConfiguration")
}

func localRuntimeHarnessPlatformObjectType(typeName string) bool {
	switch {
	case strings.HasPrefix(strings.ToLower(strings.TrimSpace(typeName)), "flow.interview."):
		return true
	case strings.EqualFold(typeName, "eventbus.testbroker"),
		strings.EqualFold(typeName, "externalservicetest"),
		strings.EqualFold(typeName, "flow.interview"),
		strings.EqualFold(typeName, "invocable.action"),
		strings.EqualFold(typeName, "invocable.action.result"),
		strings.EqualFold(typeName, "testasynchttp"),
		strings.EqualFold(typeName, "functions.functioninvokemock"),
		strings.EqualFold(typeName, "apex.stack"),
		strings.EqualFold(typeName, "chatteranswers.accountcreator"),
		strings.EqualFold(typeName, "datacloud.findduplicatesresult"),
		strings.EqualFold(typeName, "commerce_inventory.commerceinventoryservice"),
		strings.EqualFold(typeName, "commerce_inventory.inventorylevelsresponse"),
		strings.EqualFold(typeName, "commerce_inventory.inventoryreservation"),
		strings.EqualFold(typeName, "commerce_inventory.inventorycheckavailability"),
		strings.EqualFold(typeName, "commerce_ordermanagement.productexpandservice"),
		strings.EqualFold(typeName, "commerce_ordermanagement.productexpandresponse"):
		return true
	default:
		return false
	}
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
	for _, candidate := range receiver.Coll.GetSet() {
		if candidate.Kind == ValueString && schemaDescribeMapKeyMatches(namespace, candidate.Text, key.Text) {
			return true, true
		}
	}
	return false, true
}

func schemaDescribeMapKeyMatches(namespace, canonical, candidate string) bool {
	return storage.MatchesAPIName(namespace, canonical, candidate)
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
	if name == "" || strings.EqualFold(name, "PrivacyRTBFRequest") && vm.omitHistoricalDeveloperPrivacyRequest() {
		return "", false
	}
	if vm.standardAPI68ObjectHidden(name) || vm.historicalFeatureDescribeObjectHidden(name) {
		return "", false
	}
	if vm.Org != nil && !vm.allowsStandardObject(name) {
		return "", false
	}
	if canonical, ok := vm.namedApexReferenceObjectName(name); ok {
		return canonical, true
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
	return "", false
}

func (vm *VM) objectKeyMapLookup(receiver Value, key Value) (Value, bool, error) {
	if receiver.Kind != ValueMap || len(receiver.Coll.GetMap()) == 0 || len(receiver.Coll.GetMapKeys()) == 0 {
		return Null, false, nil
	}
	if key.Kind == ValueObject && sObjectValueType(key.Type) && !vm.userClassShadowsSObjectType(key.Type) {
		// An SObject key is hashed from its field values when it is stored. A key
		// mutated afterwards no longer matches, and equality cannot rescue it (native a15Mutation).
		return Null, false, nil
	}
	encoded, handled, err := vm.apexObjectHashMapKeyChecked(key)
	if err != nil {
		return Null, false, err
	}
	customHash := handled && customObjectHashKey(key, encoded)
	lookupHash := strings.TrimPrefix(encoded, string(ValueObject)+":"+key.Type+":hash:")
	for rawKey, storedKey := range receiver.Coll.GetMapKeys() {
		if strings.HasPrefix(rawKey, unhashedMapEntryPrefix) {
			continue
		}
		// Raw entry keys retain the insertion hash even when the key object mutates.
		// Equality may resolve a hash collision, but cannot rescue a changed hash.
		if customHash {
			base, _, _ := strings.Cut(rawKey, "\x00collision:")
			if customObjectHashKey(storedKey, base) {
				storedHash := strings.TrimPrefix(base, string(ValueObject)+":"+storedKey.Type+":hash:")
				if storedHash != lookupHash {
					continue
				}
			}
		}
		equal, err := vm.mapKeysEqual(storedKey, key)
		if err != nil {
			return Null, false, err
		}
		// Equal sets can hash differently when one holds an Id and
		// the other holds its text. Do not rescue that miss.
		// NATIVE collection_id_members/org.tsv:66-69,74-77
		if equal && storedKey.Kind == ValueSet && key.Kind == ValueSet &&
			!slices.Equal(setKeyIDs(storedKey), setKeyIDs(key)) {
			continue
		}
		if equal {
			value, ok := receiver.Coll.GetMap()[rawKey]
			return value, ok, nil
		}
	}
	return Null, false, nil
}

func setKeyIDs(set Value) []string {
	var ids []string
	for _, item := range set.currentMapKeySet().Coll.GetSet() {
		if text, ok := typedIDValueText(item); ok {
			ids = append(ids, canonicalIDMapKey(text))
		}
	}
	slices.Sort(ids)
	return ids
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
	if storedKey.sobjectListNullMapKey || lookupKey.sobjectListNullMapKey {
		return storedKey.Kind == ValueNull && lookupKey.Kind == ValueNull &&
			storedKey.sobjectListNullMapKey == lookupKey.sobjectListNullMapKey, nil
	}
	// Map lookup preserves the boxed numeric key kind; scalar == coercion does not apply.
	if storedKey.Kind == ValueInt || storedKey.Kind == ValueDecimal || lookupKey.Kind == ValueInt || lookupKey.Kind == ValueDecimal {
		return mapKey(storedKey) == mapKey(lookupKey), nil
	}

	if equal, handled := vm.resolvedEnumValuesEqual(storedKey, lookupKey); handled {
		return equal, nil
	}
	if method, captured := vm.equalsUserCollectionDeclaration(lookupKey, storedKey); captured {
		if !strings.EqualFold(method.ReturnType, "Boolean") {
			return valueIdentityEqual(lookupKey, storedKey), nil
		}
		storedKey, lookupKey = lookupKey, storedKey
	}
	if storedKey.Kind == ValueObject {
		if target, ok, ambiguous := vm.equalityMethod(storedKey, lookupKey); ok && !ambiguous {
			value, err := vm.callMethodWithReceiver(target, storedKey, []Value{lookupKey}, &Result{})
			if err != nil {
				return false, err
			}
			if value.Kind == ValueBool {
				return value.Bool, nil
			}
		}
	}
	return collectionMemberEqual(storedKey, lookupKey, nil), nil
}

var (
	aliasRefSliceMapPool = sync.Pool{New: func() any { m := make(map[uint64][]string, 8); return &m }}
	aliasRefSetPool      = sync.Pool{New: func() any { m := make(map[uint64]bool, 16); return &m }}
	aliasPairSetPool     = sync.Pool{New: func() any { m := make(map[[2]uint64]bool, 16); return &m }}
)

// methodParamSlot returns the position whose argument a parameter name
// resolves to: the last parameter declared with exactly that name, which is
// the binding the call frame keeps.
func methodParamSlot(params []Param, index int) int {
	name := params[index].Name
	for later := len(params) - 1; later > index; later-- {
		if params[later].Name == name {
			return later
		}
	}
	return index
}

type aliasSnapshot struct {
	ref      uint64
	kind     ValueKind
	typeName string
}

func (s aliasSnapshot) valid() bool {
	return s.ref != 0
}

func dataWeaveStaticScriptReceiver(receiverName string) bool {
	return strings.EqualFold(strings.TrimSpace(receiverName), "DataWeave.Script") ||
		strings.EqualFold(strings.TrimSpace(receiverName), "dataweave.Script")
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
		return current
	}
	return provider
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
		for _, child := range value.Coll.GetMap() {
			if found, ok := findValueByRef(child, ref, seen); ok {
				return found, true
			}
		}
		for _, child := range value.Coll.GetMapKeys() {
			if found, ok := findValueByRef(child, ref, seen); ok {
				return found, true
			}
		}
	case ValueList:
		for _, child := range value.Coll.GetList() {
			if found, ok := findValueByRef(child, ref, seen); ok {
				return found, true
			}
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet() {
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
		if value, handled, err := vm.callObjectMember(receiver, method, args); handled || err != nil {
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
	callbackArgs := append([]Value(nil), args...)
	for i, param := range target.Params {
		paramType := vm.resolveTypeNameInClass(target.ClassName, param.Type)
		paramToken := vm.reflectionTypeToken(paramType)
		// The class-literal alias change made a mixed-case SObjectType
		// parameter disagree with its pre-existing stub signature. Limit the
		// compatibility repair to this scalar callback parameter; a resolved
		// source class with the same name keeps its own identity.
		if strings.EqualFold(paramType, "SObjectType") {
			if class, found := vm.lookupClass(paramType); !found || class.PlatformType {
				paramToken = vm.reflectionTypeToken("Schema.SObjectType")
			}
		}
		paramTypes = append(paramTypes, paramToken)
		paramNames = append(paramNames, String(vm.stubParameterName(target, i, param.Name)))
		// Stub callbacks receive converted numeric values while preserving the
		// runtime shape of other arguments, including specialized lists.
		if i < len(callbackArgs) && isNumeric(callbackArgs[i]) {
			coerced, err := vm.coerceMethodArgument(paramType, callbackArgs[i])
			if err != nil {
				return Null, true, err
			}
			callbackArgs[i] = coerced
		}
	}
	returnType := vm.resolveTypeNameInClass(target.ClassName, target.ReturnType)
	if returnType == "" {
		returnType = "Object"
	}
	metadataArgs := []Value{
		receiver,
		// J009/J010: case-insensitive lookup passes the declared spelling.
		String(apexMethodMemberName(target.Name)),
		vm.reflectionTypeToken(returnType),
		{Kind: ValueList, Type: "List<Type>", Coll: NewColl(Coll{List: paramTypes})},
		{Kind: ValueList, Type: "List<String>", Coll: NewColl(Coll{List: paramNames})},
		{Kind: ValueList, Type: "List<Object>", Coll: NewColl(Coll{List: callbackArgs})},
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
	if target.ReturnType == "" || strings.EqualFold(target.ReturnType, "void") {
		return Null, true, nil
	}
	coerced, err := vm.coerceAssignable(target.ReturnType, value)
	if err != nil {
		var thrown *apexThrowError
		if errors.As(err, &thrown) {
			return Null, true, err
		}
		return Null, true, newExceptionError("TypeException", fmt.Sprintf("Invalid conversion from runtime type %s to %s", runtimeValueTypeName(value), typeExceptionTargetName(target.ReturnType)))
	}
	// The caller sees the declared method return type, not the provider's Object.
	coerced.Static = returnType
	return coerced, true, nil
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
		{Kind: ValueList, Type: "List<Type>", Coll: NewColl(Coll{List: paramTypes})},
		{Kind: ValueList, Type: "List<String>", Coll: NewColl(Coll{List: paramNames})},
		{Kind: ValueList, Type: "List<Object>", Coll: NewColl(Coll{List: append([]Value(nil), args...)})},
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
	_, ok := lookupGeneratedPlatformTypeNamed(typeName)
	return ok
}

func managedPassiveReturnForMethod(typeName, method string, args []Value) (Value, bool, error) {
	name := strings.ToLower(apexMethodMemberName(method))
	if value, ok := passiveFormattingAccessorDefault(name, "", args); ok {
		return value, true, nil
	}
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

func passiveFormattingAccessorDefault(method, returnType string, args []Value) (Value, bool) {
	if len(args) != 0 {
		return Null, false
	}
	name := strings.ToLower(apexMethodMemberName(method))
	switch name {
	case "getdecimalplaces", "getgroupsizes":
		if returnType != "" && !strings.EqualFold(returnType, "Integer") {
			return Null, false
		}
		if name == "getgroupsizes" {
			return Int(3), true
		}
		return Int(2), true
	case "getdecimalseparator":
		if returnType != "" && !strings.EqualFold(returnType, "String") {
			return Null, false
		}
		return String("."), true
	case "getgroupseparator":
		if returnType != "" && !strings.EqualFold(returnType, "String") {
			return Null, false
		}
		return String(","), true
	case "getnegativepattern":
		if returnType != "" && !strings.EqualFold(returnType, "String") {
			return Null, false
		}
		return String("($n)"), true
	case "getpositivepattern":
		if returnType != "" && !strings.EqualFold(returnType, "String") {
			return Null, false
		}
		return String("$n"), true
	case "getsymbol":
		if returnType != "" && !strings.EqualFold(returnType, "String") {
			return Null, false
		}
		return String("$"), true
	case "shouldformatgroup":
		if returnType != "" && !strings.EqualFold(returnType, "Boolean") {
			return Null, false
		}
		return Bool(true), true
	default:
		return Null, false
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

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func namespaceTokenInSchemaName(name string) string {
	first := strings.Index(name, "__")
	last := strings.LastIndex(name, "__")
	if first <= 0 || first >= last {
		return ""
	}
	return name[:first]
}

// NATIVE error_field_lists/org.tsv. A field name can be replaced, but
// the list returned by the exception cannot grow or shrink.
func (vm *VM) checkListResize(receiver *Value) error {
	if receiver.Fields[fixedListField].Bool && vm.newRefusals() {
		return &RuntimeError{Type: "System.UnexpectedException", Message: "null"}
	}
	return nil
}

// callListValueMember dispatches a method call on a List receiver. It returns
// handled=false when the method is not a List member so callNonObjectValueMember
// continues with the shared fall-through handling.
func (vm *VM) callListValueMember(receiverName string, receiver Value, method string, args []Value, result *Result) (Value, bool, error) {
	receiver.seal()
	// Save the last row index across the eager invalidation below only for a
	// scalar store through an expression receiver. Coercion and bounds checks
	// still precede publication of the update.
	var rows *listRowAliases
	rowEpoch := vm.aliasContainmentMutationSeq
	if method == "set" && receiverName == "" && len(args) == 2 && staticRefWalkSkipsValue(&args[1]) {
		rows = vm.rowAliases
	}
	switch method {
	case "add", "addAll", "set", "remove", "clear", "sort", "addToRelationship", "markForDelete":
		if vm.describeLists.backing != nil {
			vm.detachDescribeList(&receiver)
		}
		vm.invalidateFlatObjectAliasIndexes(receiver.Ref)
		vm.noteHeapStaticWrite(receiver)
		if vm.heapAccount != nil {
			finish := vm.observeHeapSliceWrite(receiver)
			defer func() { finish(receiver.Coll.GetList()) }()
		}
		if vm.hb.valid {
			watch := vm.heapBoundWatch(receiver.Ref, len(receiver.Coll.GetList()))
			defer func() { vm.heapBoundWatched(watch, receiver.Coll.GetList(), method == "addAll") }()
		}
	}
	switch method {
	case "add", "addAll", "set", "remove", "clear", "sort", "addToRelationship", "markForDelete":
		vm.mapPutParentContainment = nil
	}
	// Captured StandardSetController add/set/clear controls expose a fatal
	// read-only message; the type was captured for clear. Other mutation routes
	// retain their existing behavior until native controls establish it.
	if flag := receiver.Fields["__collection_readonly"]; flag.Kind == ValueBool && flag.Bool {
		switch method {
		case "clear":
			// NATIVE internal/apextest/testdata/conformance/platform_collection_getters/org.tsv PlfSetControllerClearT.run istest 50.0, 62.0, 67.0, 68.0
			return Null, true, &RuntimeError{Type: "System.FinalException", Message: "Collection is read-only"}
		case "add", "set":
			return Null, true, fmt.Errorf("Collection is read-only")
		}
	}
	// Enum values() rejects every mutating list route,
	// including indexed assignment, which lowers to set().
	if flag := receiver.Fields["__enum_values_readonly"]; flag.Kind == ValueBool && flag.Bool {
		switch method {
		case "add", "addAll", "set", "remove", "clear", "sort":
			err := &RuntimeError{Type: "System.FinalException", Message: "Collection is read-only"}
			return Null, true, vm.locateAnonymousCollectionMutation(err, false)
		}
	}
	if vm.isTriggerContextList(receiver) {
		switch method {
		case "add", "addAll", "clear", "remove", "set", "sort":
			// Readonly trigger collections reject mutations.
			return Null, true, &RuntimeError{Type: "System.FinalException", Message: "Collection is read-only"}
		}
	}
	switch method {
	case "getSObjectType":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("List.getSObjectType expects 0 arguments")
		}
		if allocatedGenericSObjectList(receiver) || mixedGenericSObjectList(receiver) {
			return Null, true, nil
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
		// A heterogeneous generic record list has no single element type.
		// Keep declared/runtime concrete list views on their earlier path.
		// Exact mixed-list reflection outcomes still need native capture.
		var recordToken Value
		var recordType string
		for _, item := range receiver.Coll.GetList() {
			if item.Kind == ValueObject {
				for _, typeName := range []string{item.Type, item.Runtime, item.Static} {
					if strings.EqualFold(typeName, "SObject") || strings.EqualFold(typeName, "Object") {
						continue
					}
					if vm.isSObjectLikeType(typeName) {
						if token, ok := vm.sObjectTypeTokenForName(typeName); ok {
							if recordType != "" && !recordToken.Equal(token) {
								return Null, true, nil
							}
							recordType, recordToken = typeName, token
							break
						}
					}
				}
			}
		}
		if recordType != "" {
			return recordToken, true, nil
		}
		if elementType, ok := collectionElementType(receiver.Type); ok && strings.EqualFold(elementType, "sObject") {
			return Null, true, nil
		}
		if len(receiver.Coll.GetList()) == 0 {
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
		previous := snapshotAlias(receiver)
		valueArg := args[0]
		insertAt := -1
		if len(args) == 2 {
			if args[0].Kind != ValueInt {
				return Null, true, fmt.Errorf("List.add index expects Integer")
			}
			insertAt = int(args[0].Int)
			if insertAt < 0 || insertAt >= len(receiver.Coll.GetList()) {
				return Null, true, listIndexException(insertAt)
			}
			valueArg = args[1]
		}
		item, err := writeTo(receiver).prepare(vm, valueArg, singleWrite, nil)
		if err != nil {
			return Null, true, err
		}
		if err := vm.checkListResize(&receiver); err != nil {
			return Null, true, err
		}
		key := collectionTraversalKey{kind: ValueList, ref: receiver.Ref}
		if active := vm.activeCollectionTraversals[key]; active > 0 {
			deferred := vm.enhancedCollectionTraversals[key]
			// On direct anonymous calls an explicit iterator reports the add
			// at its next cursor operation. Saved methods keep their add lock.
			if vm.inTopLevelAnonymousSource() {
				deferred += vm.explicitListIterators[receiver.Ref]
			}
			if active > deferred {
				return Null, true, vm.rejectActiveCollectionAdd(receiver)
			}
		}
		vm.markCollectionRefsEscaped(item)
		var insertion *scalarInsertionWriteback
		if insertAt >= 0 {
			vm.setList(&receiver, append(receiver.Coll.GetList(), Null))
			copy(receiver.Coll.GetList()[insertAt+1:], receiver.Coll.GetList()[insertAt:])
			vm.writeListSlot(receiver, insertAt, item)
		} else {
			// Appending a native backing String or Id stores its ordinary value.
			// The source element and existing backing slots retain their identity.
			// Captured list-copy behavior distinguishes scalar and object Id slots.
			if item.Kind == ValueString || item.Kind == ValueObject && strings.EqualFold(item.Type, "Id") {
				item.nativeListElement = false
			}
			before := insertionBackingOf(receiver)
			vm.setList(&receiver, append(receiver.Coll.GetList(), item))
			if staticRefWalkSkipsValue(&item) {
				insertion = &scalarInsertionWriteback{before: before, after: insertionBackingOf(receiver)}
			}
		}
		vm.heapChange(receiver, heapSlotSize, Value{}, item)
		if err := vm.storeReceiverWithInsertion(receiverName, receiver, insertion); err != nil {
			return Null, true, err
		}
		vm.noteCollectionTraversalMutation(receiver)
		var delta *staticAliasIndexDelta
		if insertion == nil {
			index := insertAt
			if index < 0 {
				index = len(receiver.Coll.GetList()) - 1
			}
			delta = vm.insertionIndexDelta(receiver, staticAliasChildHint{Kind: staticAliasChildHintListIndex, Index: index}, item)
		}
		vm.propagateCollectionMutationFromSnapshotWithStaticIndexDelta(previous, receiver, delta, insertion)
		return Null, true, nil
	case "addAll":
		if len(args) != 1 {
			return Null, true, fmt.Errorf("List.addAll expects List, Set, or Iterable")
		}
		values, err := vm.iterableCollectionMembers(args[0], result, "List.addAll")
		if err != nil {
			return Null, true, err
		}
		previous := snapshotAlias(receiver)
		pending, err := writeTo(receiver).items(vm, values, bulkWrite, &args[0])
		if err != nil {
			return Null, true, err
		}
		if len(pending) > 0 {
			if err := vm.checkListResize(&receiver); err != nil {
				return Null, true, err
			}
			if err := vm.rejectActiveCollectionAdd(receiver); err != nil {
				return Null, true, err
			}
		}
		items := receiver.Coll.GetList()
		start := len(items)
		for _, item := range pending {
			vm.markCollectionRefsEscaped(item)
		}
		items = append(items, pending...)
		vm.setList(&receiver, items)
		vm.addHeapCollectionSlots(receiver, receiver.Coll.GetList()[start:])
		if err := vm.storeReceiver(receiverName, receiver); err != nil {
			return Null, true, err
		}
		delta := vm.insertedIndexDelta(receiver)
		if delta != nil {
			delta.children = receiver.Coll.GetList()[start:]
		}
		vm.propagateCollectionMutationFromSnapshotWithStaticIndexDelta(previous, receiver, delta, nil)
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
		return Int(int64(len(receiver.Coll.GetList()))), true, nil
	case "isEmpty":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("List.isEmpty expects 0 arguments")
		}
		return Bool(len(receiver.Coll.GetList()) == 0), true, nil
	case "get":
		if len(args) == 1 && args[0].Kind == ValueNull {
			return Null, true, newNullDereferenceError("")
		}
		if len(args) != 1 || args[0].Kind != ValueInt {
			return Null, true, fmt.Errorf("List.get expects integer index")
		}
		i := int(args[0].Int)
		if i < 0 || i >= len(receiver.Coll.GetList()) {
			return Null, true, listIndexException(i)
		}
		value, err := vm.readSequenceMember(vm.collectionReadType(receiver), receiver.Coll.GetList()[i])
		return value, true, err
	case "contains", "indexOf":
		if len(args) != 1 {
			return Null, true, fmt.Errorf("List.%s expects 1 argument", method)
		}
		index := -1
		var err error
		asIDs := hasIDListMembers(receiver)
		if receiver.nativeListMembership || asIDs {
			for i, item := range receiver.Coll.GetList() {
				if receiver.nativeListMembership && item.nativeListElement {
					continue
				}
				if asIDs {
					item = vm.membershipID(item)
				}
				equal, compareErr := vm.apexCollectionElementEquals(item, args[0], result)
				if compareErr != nil {
					return Null, true, compareErr
				}
				if equal {
					index = i
					break
				}
			}
		} else {
			index, err = vm.collectionIndexOfValue(receiver.Coll.GetList(), args[0], result)
		}
		if err != nil {
			return Null, true, err
		}
		if method == "contains" {
			return Bool(index >= 0), true, nil
		}
		return Int(int64(index)), true, nil
	case "clone":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("List.clone expects 0 arguments")
		}
		cloned := receiver
		cloned.Ref = newValueRef()
		cloned.keepList()
		cloned.SetList(append([]Value(nil), receiver.Coll.GetList()...))
		cloned.partFrom(receiver)
		if flag := receiver.Fields["__enum_values_readonly"]; flag.Kind == ValueBool && flag.Bool {
			cloned.Fields = nil
		}
		if cloned.Fields[fixedListField].Bool {
			cloned.Fields = maps.Clone(cloned.Fields)
			delete(cloned.Fields, fixedListField)
			delete(cloned.Fields, collectionViewField)
		}
		if flag := cloned.Fields["__collection_readonly"]; flag.Kind == ValueBool && flag.Bool {
			cloned.Fields = maps.Clone(cloned.Fields)
			delete(cloned.Fields, "__collection_readonly")
		}
		// Only the deep copy itself was captured, not a shallow copy of it.
		if _, copied := cloned.Fields[listLoadedDeepCloneField]; copied {
			cloned.Fields = maps.Clone(cloned.Fields)
			delete(cloned.Fields, listLoadedDeepCloneField)
		}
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
		if listSObjectTypeName(receiver) == "" {
			return Null, true, fmt.Errorf("Operation only applies to SObject list types: %s", receiver.Type)
		}
		preserveID := len(args) > 0 && args[0].Bool
		preserveReadonlyTimestamps := len(args) > 1 && args[1].Bool
		preserveAutonumber := len(args) > 2 && args[2].Bool
		if err := vm.savedLetterheadDeepCloneFault(receiver, args); err != nil {
			return Null, true, err
		}
		cloned := deepCloneRecords(receiver)
		cloned.keepList()
		delete(cloned.Fields, "__collection_readonly")
		for i := range cloned.Coll.GetList() {
			if cloned.Coll.GetList()[i].Kind != ValueObject {
				continue
			}
			deleteObjectField(cloned.Coll.GetList()[i].Fields, sobjectErrorsField)
			deleteObjectField(cloned.Coll.GetList()[i].Fields, sobjectReadOnlyField)
			if !preserveID {
				deleteObjectField(cloned.Coll.GetList()[i].Fields, "Id")
			}
			vm.applySObjectCloneFieldOptions(&cloned.Coll.GetList()[i], preserveReadonlyTimestamps, preserveAutonumber)
			if element := cloned.Coll.GetList()[i]; element.schemaLoadedConstructor && element.Fields != nil {
				_, cleared := element.Fields[sobjectClearedLoadedField]
				delete(element.Fields, sobjectClearedLoadedField)
				delete(element.Fields, sobjectClearedCopyField)
				element.Fields[sobjectLoadedDeepCopyChainField] = Bool(true)
				if cleared {
					element.Fields[sobjectClearedCopyField] = String(clearedListDeepClone)
				}
			}
			markLoadedClearedDeepClone(&cloned.Coll.GetList()[i], listDeepCloneRoute(len(args)))
		}
		markLoadedDeepCloneList(&cloned, len(args))
		return cloned, true, nil
	case "iterator":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("List.iterator expects 0 arguments")
		}
		return vm.newCollectionIterator(receiver), true, nil
	case "sort":
		if len(args) > 1 {
			return Null, true, fmt.Errorf("List.sort expects 0 or 1 arguments")
		}
		previous := snapshotAlias(receiver)
		sorted, err := writeTo(receiver).items(vm, receiver.Coll.GetList(), reorderWrite, nil)
		if err != nil {
			return Null, true, err
		}
		boundSeeds := vm.hb.seeds
		if len(args) == 0 {
			if err := vm.sortListValues(receiver.Coll, sorted, result); err != nil {
				return Null, true, err
			}
		} else {
			if err := vm.sortValuesWithComparator(receiver.Coll, collectionViewType(receiver), sorted, args[0], result); err != nil {
				return Null, true, err
			}
		}
		vm.setList(&receiver, sorted)
		if err := vm.storeReceiver(receiverName, receiver); err != nil {
			return Null, true, err
		}
		vm.propagateCollectionMutationFromSnapshot(previous, receiver)
		vm.heapBoundStored(receiver, boundSeeds)
		return Null, true, nil
	case "remove":
		if len(args) != 1 || args[0].Kind != ValueInt {
			return Null, true, fmt.Errorf("List.remove expects integer index")
		}
		previous := snapshotAlias(receiver)
		i := int(args[0].Int)
		if i < 0 || i >= len(receiver.Coll.GetList()) {
			return Null, true, listIndexException(i)
		}
		if err := vm.checkListResize(&receiver); err != nil {
			return Null, true, err
		}
		removed := receiver.Coll.GetList()[i]
		vm.setList(&receiver, append(receiver.Coll.GetList()[:i], receiver.Coll.GetList()[i+1:]...))
		vm.heapChange(receiver, -heapSlotSize, removed, Value{})
		if err := vm.storeReceiver(receiverName, receiver); err != nil {
			return Null, true, err
		}
		vm.noteCollectionTraversalMutation(receiver)
		vm.propagateCollectionMutationFromSnapshot(previous, receiver)
		if vm.allowsEnhancedCollectionMutation(receiver) {
			// A helper can mutate a static List also retained inside a caller's
			// observation map. Refresh those suspended collection aliases too.
			for _, scope := range vm.suspendedScopes() {
				vm.propagateAliasSnapshotToScope(scope, previous, receiver)
			}
		}
		value, err := vm.readSequenceMember(vm.collectionReadType(receiver), removed)
		return value, true, err
	case "clear":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("List.clear expects 0 arguments")
		}
		if len(receiver.Coll.GetList()) != 0 && receiver.Ref != 0 && vm.activeCollectionTraversals[collectionTraversalKey{kind: receiver.Kind, ref: receiver.Ref}] > 0 && !vm.allowsEnhancedCollectionMutation(receiver) {
			return Null, true, fmt.Errorf("cannot remove elements during active collection traversal")
		}
		hadValues := len(receiver.Coll.GetList()) != 0
		if hadValues {
			if err := vm.checkListResize(&receiver); err != nil {
				return Null, true, err
			}
		}
		previous := snapshotAlias(receiver)
		vm.heapClear(receiver)
		vm.setList(&receiver, nil)
		if err := vm.storeReceiver(receiverName, receiver); err != nil {
			return Null, true, err
		}
		if hadValues && vm.allowsEnhancedCollectionMutation(receiver) {
			vm.noteCollectionTraversalMutation(receiver)
		}
		vm.propagateCollectionMutationFromSnapshot(previous, receiver)
		return Null, true, nil
	case "set":
		if len(args) != 2 || args[0].Kind != ValueInt {
			return Null, true, fmt.Errorf("List.set expects integer index and value")
		}
		previous := snapshotAlias(receiver)
		i := int(args[0].Int)
		if i < 0 || i >= len(receiver.Coll.GetList()) {
			return Null, true, listIndexException(i)
		}
		// NATIVE internal/apextest/testdata/conformance/widened_collection_copies/org.tsv WccListTest.set istest 50.0, 62.0, 67.0, 68.0
		item, err := writeTo(receiver).prepare(vm, args[1], singleWrite, nil)
		if err != nil {
			return Null, true, err
		}
		vm.markCollectionRefsEscaped(item)
		var insertion *scalarInsertionWriteback
		if staticRefWalkSkipsValue(&item) && staticRefWalkSkipsValue(&receiver.Coll.GetList()[i]) {
			backing := insertionBackingOf(receiver)
			insertion = &scalarInsertionWriteback{before: backing, after: backing}
			if receiverName == "" && (vm.perfRecorder == nil || len(vm.scopeStack) != 0) {
				// An indexed expression has no binding or setter to call. This
				// in-place scalar overwrite preserves the row identities.
				insertion.indexedSet = true
				if rowEpoch == vm.aliasContainmentMutationSeq {
					insertion.rows = rows
				}
			}
		}
		vm.setListElement(receiver, i, item)
		if err := vm.storeReceiverWithInsertion(receiverName, receiver, insertion); err != nil {
			return Null, true, err
		}
		vm.propagateCollectionMutationFromSnapshotWithStaticIndexDelta(previous, receiver, nil, insertion)
		return Null, true, nil
	}
	return Null, false, nil
}

// callSetValueMember dispatches a method call on a Set receiver. It returns
// handled=false when the method is not a Set member so callNonObjectValueMember
// continues with the shared fall-through handling.
func (vm *VM) callSetValueMember(receiverName string, receiver Value, method string, args []Value, result *Result) (Value, bool, error) {
	receiver.seal()
	var err error
	receiver, err = vm.refreshMapKeySet(receiver)
	if err != nil {
		return Null, true, err
	}
	switch method {
	case "add", "addAll", "remove", "removeAll", "retainAll", "clear", "put":
		vm.noteHeapStaticWrite(receiver)
		if vm.heapAccount != nil {
			finish := vm.observeHeapSliceWrite(receiver)
			defer func() { finish(receiver.Coll.GetSet()) }()
		}
		if vm.hb.valid {
			watch := vm.heapBoundWatch(receiver.Ref, len(receiver.Coll.GetSet()))
			defer func() { vm.heapBoundWatched(watch, receiver.Coll.GetSet(), false) }()
		}
		vm.mapPutParentContainment = nil
		if receiver.describeKeySetReadOnly && describeKeySetReadOnlyMethod(method) && !emptyCollectionArgument(method, args) {
			// Uncatchable natively: ks_set_ops try/catch (Exception) does not catch it.
			return Null, true, fmt.Errorf("System.FinalException: Collection is read-only")
		}
	}
	switch method {
	case "get":
		if receiverName == "disabledTriggers" {
			if len(args) != 1 {
				return Null, true, fmt.Errorf("Set-backed disabledTriggers.get expects 1 argument")
			}
			contains, err := vm.setContainsValue(receiver, args[0], result)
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
		previous := snapshotAlias(receiver)
		item, err := writeTo(receiver).prepare(vm, args[0], singleWrite, nil)
		if err != nil {
			return Null, true, fmt.Errorf("Set.add: %w", err)
		}
		vm.markCollectionRefsEscaped(item)
		hash, err := vm.captureTypedSetInsertionHash(receiver.Type, item)
		if err != nil {
			return Null, true, err
		}
		members, begun := receiver.Coll.GetSet(), receiver.Coll.getHashes()
		index, err := vm.setIndexOfValueWithHash(receiver, item, hash, result)
		contains := index >= 0
		if err != nil {
			return Null, true, err
		}
		if !contains {
			vm.begunWith(&receiver, members, begun)
			before := insertionBackingOf(receiver)
			receiver = vm.appendSetEntry(receiver, item, hash)
			vm.heapChange(receiver, heapSlotSize, Value{}, item)
			var insertion *scalarInsertionWriteback
			if staticRefWalkSkipsValue(&item) {
				insertion = &scalarInsertionWriteback{before: before, after: insertionBackingOf(receiver)}
			}
			if err := vm.storeReceiverWithInsertion(receiverName, receiver, insertion); err != nil {
				return Null, true, err
			}
			vm.noteSetTraversalMutation(receiver, method, &item)
			var delta *staticAliasIndexDelta
			if insertion == nil {
				delta = vm.insertionIndexDelta(receiver, staticAliasChildHint{Kind: staticAliasChildHintSetIndex, Index: len(receiver.Coll.GetSet()) - 1}, item)
			}
			vm.propagateCollectionMutationFromSnapshotWithStaticIndexDelta(previous, receiver, delta, nil)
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
		pending, err := writeTo(receiver).items(vm, values, bulkWrite, &args[0])
		if err != nil {
			return Null, true, fmt.Errorf("Set.addAll: %w", err)
		}
		previous := snapshotAlias(receiver)
		members, begun := receiver.Coll.GetSet(), receiver.Coll.getHashes()
		start := len(members)
		changed := false
		for _, item := range pending {
			vm.markCollectionRefsEscaped(item)
			hash, err := vm.captureBulkSetInsertionHash(receiver.Type, item)
			if err != nil {
				return Null, true, err
			}
			index, err := vm.setIndexOfValueWithHash(receiver, item, hash, result)
			contains := index >= 0
			if err != nil {
				return Null, true, err
			}
			if !contains {
				if err := vm.rejectActiveCollectionAdd(receiver); err != nil {
					return Null, true, err
				}
				if !changed {
					// A later element can still fail, so the members go into a content
					// of this call's own until all of them are in.
					vm.begunWith(&receiver, members, begun)
					receiver.fork()
				}
				receiver = appendSetEntryTo(receiver.Coll, receiver, item, hash)
				changed = true
			}
		}
		// Names taken from a field map's key set bring its text order along
		// (review_round9 ks_u_addall).
		if changed && args[0].describeKeySetText && !receiver.describeKeySetText {
			receiver.describeKeySetText = true
			// The mark is not part of the content, so the search has to carry it.
			receiver.searchNextTime()
		}
		if changed {
			vm.addHeapCollectionSlots(receiver, receiver.Coll.GetSet()[start:])
			if err := vm.storeReceiver(receiverName, receiver); err != nil {
				return Null, true, err
			}
			vm.propagateCollectionMutationFromSnapshot(previous, receiver)
		}
		return Bool(changed), true, nil
	case "size":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Set.size expects 0 arguments")
		}
		return Int(int64(len(receiver.Coll.GetSet()))), true, nil
	case "isEmpty":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Set.isEmpty expects 0 arguments")
		}
		return Bool(len(receiver.Coll.GetSet()) == 0), true, nil
	case "contains":
		if len(args) != 1 {
			return Null, true, fmt.Errorf("Set.contains expects 1 argument")
		}
		if contains, ok := vm.populatedFieldsKeySetContains(receiver, args[0]); ok {
			return Bool(contains), true, nil
		}
		needle, err := vm.setLookupNeedle(receiver, args[0])
		if err != nil {
			return Null, true, err
		}
		contains, err := vm.setContainsValue(receiver, needle, result)
		if err != nil {
			return Null, true, err
		}
		return Bool(contains), true, nil
	case "containsAll":
		if len(args) != 1 || (args[0].Kind != ValueList && args[0].Kind != ValueSet) {
			return Null, true, fmt.Errorf("Set.containsAll expects List or Set")
		}
		asIDs := hasIDViewMembers(args[0])
		for _, value := range collectionMembers(args[0]) {
			if asIDs {
				value = vm.membershipID(value)
			}
			contains, err := vm.setContainsValue(receiver, value, result)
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
		needle, err := vm.setLookupNeedle(receiver, args[0])
		if err != nil && vm.newRefusals() {
			return Null, true, err
		} else if err != nil {
			// Before 50.0 text that is no Id is no member.
			needle = args[0]
		}
		members, begun := receiver.Coll.GetSet(), receiver.Coll.getHashes()
		i, err := vm.setIndexOfValue(receiver, needle, result)
		if err != nil {
			return Null, true, err
		}
		if i >= 0 {
			vm.begunWith(&receiver, members, begun)
			previous := snapshotAlias(receiver)
			vm.heapChange(receiver, -heapSlotSize, receiver.Coll.GetSet()[i], Value{})
			receiver = removeSetEntry(receiver, i)
			if err := vm.storeReceiver(receiverName, receiver); err != nil {
				return Null, true, err
			}
			vm.noteSetTraversalMutation(receiver, method, &needle)
			vm.propagateCollectionMutationFromSnapshot(previous, receiver)
			return Bool(true), true, nil
		}
		return Bool(false), true, nil
	case "clear":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Set.clear expects 0 arguments")
		}
		if len(receiver.Coll.GetSet()) != 0 && receiver.Ref != 0 && vm.activeCollectionTraversals[collectionTraversalKey{kind: receiver.Kind, ref: receiver.Ref}] > 0 {
			return Null, true, fmt.Errorf("cannot remove elements during active collection traversal")
		}
		previous := snapshotAlias(receiver)
		vm.heapClear(receiver)
		receiver.setSetParts(nil, nil, &primitiveSetState{})
		if err := vm.storeReceiver(receiverName, receiver); err != nil {
			return Null, true, err
		}
		vm.propagateCollectionMutationFromSnapshot(previous, receiver)
		return Null, true, nil
	case "removeAll":
		if len(args) != 1 || (args[0].Kind != ValueList && args[0].Kind != ValueSet) {
			return Null, true, fmt.Errorf("Set.removeAll expects List or Set")
		}
		previous := snapshotAlias(receiver)
		var removed []int
		members, begun := receiver.Coll.GetSet(), receiver.Coll.getHashes()
		out := make([]Value, 0, len(members))
		hashes := make([]setInsertionHash, 0, len(members))
		remove := vm.setMembershipValues(args[0])
		removeKeys := newScalarMembership(remove, members)
		for index, value := range members {
			contains, decided, err := removeKeys.contains(vm, value, result)
			if err != nil {
				return Null, true, err
			}
			if !decided {
				contains, err = vm.collectionContainsValue(remove, value, result)
				if err != nil {
					return Null, true, err
				}
			}
			if contains {
				removed = append(removed, index)
				continue
			}
			out = append(out, value)
			hashes = append(hashes, insertionHashAt(begun, index))
		}
		changed := len(removed) != 0
		if changed && receiver.Ref != 0 && vm.activeCollectionTraversals[collectionTraversalKey{kind: receiver.Kind, ref: receiver.Ref}] > 0 {
			return Null, true, fmt.Errorf("cannot remove elements during active collection traversal")
		}
		if changed {
			vm.begunWith(&receiver, members, begun)
			vm.removeHeapSetSlots(receiver, removed)
			receiver.setSetParts(out, hashes, &primitiveSetState{items: out, hashes: hashes})
			if err := vm.storeReceiver(receiverName, receiver); err != nil {
				return Null, true, err
			}
			vm.propagateCollectionMutationFromSnapshot(previous, receiver)
		}
		return Bool(changed), true, nil
	case "retainAll":
		if len(args) != 1 || (args[0].Kind != ValueList && args[0].Kind != ValueSet) {
			return Null, true, fmt.Errorf("Set.retainAll expects List or Set")
		}
		previous := snapshotAlias(receiver)
		var removed []int
		members, begun := receiver.Coll.GetSet(), receiver.Coll.getHashes()
		keep := vm.setMembershipValues(args[0])
		keepKeys := newScalarMembership(keep, members)
		out := make([]Value, 0, len(members))
		hashes := make([]setInsertionHash, 0, len(members))
		for index, value := range members {
			contains, decided, err := keepKeys.contains(vm, value, result)
			if err != nil {
				return Null, true, err
			}
			if !decided {
				contains, err = vm.collectionContainsValue(keep, value, result)
				if err != nil {
					return Null, true, err
				}
			}
			if contains {
				out = append(out, value)
				hashes = append(hashes, insertionHashAt(begun, index))
				continue
			}
			removed = append(removed, index)
		}
		changed := len(removed) != 0
		if changed && receiver.Ref != 0 && vm.activeCollectionTraversals[collectionTraversalKey{kind: receiver.Kind, ref: receiver.Ref}] > 0 {
			return Null, true, fmt.Errorf("cannot remove elements during active collection traversal")
		}
		if changed {
			vm.begunWith(&receiver, members, begun)
			vm.removeHeapSetSlots(receiver, removed)
			receiver.setSetParts(out, hashes, &primitiveSetState{items: out, hashes: hashes})
			if err := vm.storeReceiver(receiverName, receiver); err != nil {
				return Null, true, err
			}
			vm.propagateCollectionMutationFromSnapshot(previous, receiver)
		}
		return Bool(changed), true, nil
	case "clone":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Set.clone expects 0 arguments")
		}
		cloned := receiver
		cloned.setPrimitive(clonePrimitiveSetState(receiver.Coll.getPrimitive()))
		cloned.Ref = newValueRef()
		cloned.SetSet(append([]Value(nil), receiver.Coll.GetSet()...))
		cloned.setHashes(cloneSetInsertionHashes(receiver))
		cloned.mapKeySetSource = nil
		cloned.setKeyHashes(nil)
		// A clone is a copy: only the field map's own key set is read-only.
		cloned.describeKeySetReadOnly = false
		cloned.partFrom(receiver)
		bindPrimitiveSetCloneState(receiver, &cloned)
		return cloned, true, nil
	case "deepClone":
		if len(args) > 3 {
			return Null, true, fmt.Errorf("Set.deepClone expects at most 3 Boolean arguments")
		}
		for _, arg := range args {
			if arg.Kind != ValueBool {
				return Null, true, fmt.Errorf("Set.deepClone preserve options expect Boolean arguments")
			}
		}
		deep := cloneValue(receiver)
		deep.describeKeySetReadOnly = false
		return deep, true, nil
	case "iterator":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Set.iterator expects 0 arguments")
		}
		return vm.newCollectionIterator(receiver), true, nil
	case "put":
		if receiverName == "disabledTriggers" {
			if len(args) != 2 {
				return Null, true, fmt.Errorf("Set-backed disabledTriggers.put expects 2 arguments")
			}
			if args[1].Kind != ValueInt {
				return Null, true, fmt.Errorf("Set-backed disabledTriggers.put expects Integer counter")
			}
			contains, err := vm.setContainsValue(receiver, args[0], result)
			if err != nil {
				return Null, true, err
			}
			old := Int(0)
			if contains {
				old = Int(1)
			}
			if args[1].Int > 0 {
				if !contains {
					receiver = appendSetEntry(receiver, args[0], setInsertionHash{})
					vm.heapChange(receiver, heapSlotSize, Value{}, args[0])
					if err := vm.storeReceiver(receiverName, receiver); err != nil {
						return Null, true, err
					}
				}
			} else if contains {
				i, err := vm.setIndexOfValue(receiver, args[0], result)
				if err != nil {
					return Null, true, err
				}
				if i >= 0 {
					vm.heapChange(receiver, -heapSlotSize, receiver.Coll.GetSet()[i], Value{})
					receiver = removeSetEntry(receiver, i)
					if err := vm.storeReceiver(receiverName, receiver); err != nil {
						return Null, true, err
					}
				}
			}
			return old, true, nil
		}
	}
	return Null, false, nil
}

// callMapValueMember dispatches a method call on a Map receiver. It returns
// handled=false when the method is not a Map member so callNonObjectValueMember
// continues with the shared fall-through handling.
func (vm *VM) callMapValueMember(receiverName string, receiver Value, method string, args []Value, result *Result) (Value, bool, error) {
	receiver.seal()
	switch method {
	case "putAll", "remove", "clear":
		vm.mapPutParentContainment = nil
	}
	if method == "putAll" && len(args) == 1 && args[0].Kind == ValueNull {
		return Null, true, newExceptionError("System.NullPointerException", "Argument 1 cannot be null")
	}
	if flag := receiver.Fields["__collection_readonly"]; flag.Kind == ValueBool && flag.Bool {
		switch method {
		case "put", "putAll", "remove":
			fault := &RuntimeError{Type: "System.FinalException", Message: "Collection is read-only"}
			if strings.HasPrefix(receiver.Runtime, "sobject-populated-fields:") {
				fault.stackLead = stackLeadPopulatedFieldsMutation
			}
			return Null, true, fault
		}
	}
	switch method {
	case "put":
		if len(args) != 2 {
			return Null, true, fmt.Errorf("Map.put expects 2 arguments")
		}
		previousReceiver := snapshotAlias(receiver)
		w := writeTo(receiver)
		key, item, err := w.entry(vm, args[0], args[1], singleWrite, nil)
		if err != nil {
			return Null, true, fmt.Errorf("Map.put: %w", err)
		}
		if key.Kind != ValueString || args[0].Kind != ValueString {
			// A custom key callback can mutate a backing before throwing.
			vm.mapPutParentContainment = nil
		}
		vm.markCollectionRefsEscaped(key, item)
		previous := Null
		encodedKey, err := vm.mapEntryKey(receiver, key)
		if err != nil {
			var thrown *apexThrowError
			if !errors.As(err, &thrown) {
				return Null, true, err
			}
			// Apex retains the new entry before propagating a key callback error.
			// Without a completed hash the entry is enumerable but not searchable.
			if encodedKey == "" {
				encodedKey = unhashedMapEntryPrefix
			}
			encodedKey = vacantMapEntryKey(receiver, encodedKey)
			vm.setHeapMapPair(receiver, encodedKey, key, item)
			if receiver.Coll.GetMapKeys() == nil {
				receiver.SetMapKeys(make(map[string]Value))
			}
			receiver.Coll.GetMapKeys()[encodedKey] = key
			vm.addMapOrder(&receiver, encodedKey)
			if storeErr := vm.storeReceiver(receiverName, receiver); storeErr != nil {
				return Null, true, storeErr
			}
			vm.propagateCollectionMutationFromSnapshot(previousReceiver, receiver)
			return Null, true, err
		}
		before := insertionBackingOf(receiver)
		if stored := vm.enumMapMutationKey(receiver, key, encodedKey); stored != encodedKey {
			encodedKey, key = stored, receiver.Coll.GetMapKeys()[stored]
		}
		if existing, ok := vm.setHeapMapPair(receiver, encodedKey, key, item); ok {
			previous = existing
		} else {
			vm.addMapOrder(&receiver, encodedKey)
		}
		if receiver.Coll.GetMapKeys() == nil {
			receiver.SetMapKeys(make(map[string]Value))
		}
		receiver.Coll.GetMapKeys()[encodedKey] = key
		var delta *staticAliasIndexDelta
		if key.Kind == ValueString && args[0].Kind == ValueString {
			delta, err = vm.storeMapPutReceiverWithStaticIndexDelta(receiverName, receiver, key, item)
		} else if staticRefWalkSkipsValue(&key) && staticRefWalkSkipsValue(&item) {
			insertion := scalarInsertionWriteback{before: before, after: insertionBackingOf(receiver)}
			err = vm.storeReceiverWithInsertion(receiverName, receiver, &insertion)
		} else {
			err = vm.storeReceiver(receiverName, receiver)
		}
		if err != nil {
			return Null, true, err
		}
		vm.recordVisualforceHeaderWrite(receiver, key)
		if delta == nil {
			delta = vm.entryIndexDelta(receiver, encodedKey, key, item)
		}
		vm.propagateCollectionMutationFromSnapshotWithStaticIndexDelta(previousReceiver, receiver, delta, nil)
		return readMember(w.view, previous, expressionRead), true, nil
	case "putAll":
		if len(args) != 1 || (args[0].Kind != ValueMap && args[0].Kind != ValueList) {
			return Null, true, fmt.Errorf("Map.putAll expects Map or List")
		}
		previousReceiver := snapshotAlias(receiver)
		if args[0].Kind == ValueList {
			updated, err := vm.putAllSObjectList(receiver, args[0])
			if err != nil {
				return Null, true, err
			}
			if err := vm.storeReceiver(receiverName, updated); err != nil {
				return Null, true, err
			}
			vm.propagateCollectionMutationFromSnapshot(previousReceiver, updated)
			return Null, true, nil
		}
		w := writeTo(receiver)
		if err := w.checkSource(vm, args[0]); err != nil {
			return Null, true, err
		}
		rawKeys := orderedValueMapKeys(args[0])
		type entry struct{ key, item Value }
		pending := make([]entry, len(rawKeys))
		for i, rawKey := range rawKeys {
			key, item, err := w.entry(vm, mapStoredKey(args[0], rawKey), args[0].Coll.GetMap()[rawKey], bulkWrite, &args[0])
			if err != nil {
				return Null, true, fmt.Errorf("Map.putAll: %w", err)
			}
			pending[i] = entry{key, item}
		}
		order := receiver.Coll.GetMapOrder()
		for _, e := range pending {
			key, item := e.key, e.item
			if err := visualforceHeaderValueError(receiver, key, item); err != nil {
				return Null, true, err
			}
			vm.markCollectionRefsEscaped(key, item)
			encodedKey, err := vm.mapEntryKey(receiver, key)
			if err != nil {
				return Null, true, err
			}
			if _, exists := vm.setHeapMapPair(receiver, encodedKey, key, item); !exists {
				order = append(order, encodedKey)
			}
			if receiver.Coll.GetMapKeys() == nil {
				receiver.SetMapKeys(make(map[string]Value))
			}
			receiver.Coll.GetMapKeys()[encodedKey] = key
			if receiver.Runtime == "pagereference-headers" {
				// Commit each successful entry before visiting the next one, as
				// native putAll retains the prefix when a null value throws.
				receiver.SetMapOrder(order)
				if err := vm.storeReceiver(receiverName, receiver); err != nil {
					return Null, true, err
				}
				vm.recordVisualforceHeaderWrite(receiver, key)
				vm.propagateCollectionMutationFromSnapshot(previousReceiver, receiver)
				previousReceiver = snapshotAlias(receiver)
			}
		}
		receiver.SetMapOrder(order)
		if err := vm.storeReceiver(receiverName, receiver); err != nil {
			return Null, true, err
		}
		vm.propagateCollectionMutationFromSnapshot(previousReceiver, receiver)
		return Null, true, nil
	case "get":
		if len(args) != 1 {
			return Null, true, fmt.Errorf("Map.get expects 1 argument")
		}
		if vm.invalidSObjectFieldMapKey(receiver, args[0]) {
			return vm.collectionReadValue(receiver, missingMapValue(receiver)), true, nil
		}
		lookup := args[0]
		if receiver.Runtime == copiedSObjectFieldMapRuntime && lookup.Kind == ValueString {
			lookup = String(strings.ToLower(lookup.Text))
		}
		key, err := vm.mapMethodLookupKey(receiver, lookup)
		if err != nil {
			return Null, true, err
		}
		if objectName, ok := sObjectFieldMapObjectName(receiver); ok && args[0].Kind == ValueString && !vm.sObjectFieldMapDirectValueMatchesKey(receiver, key, args[0].Text) && vm.sObjectFieldMapKeyIsChildRelationship(objectName, args[0].Text) {
			return vm.collectionReadValue(receiver, missingMapValue(receiver)), true, nil
		}
		value, ok := receiver.Coll.GetMap()[key]
		if !ok && receiver.Runtime == copiedSObjectFieldMapRuntime && args[0].Kind == ValueString {
			return vm.collectionReadValue(receiver, missingMapValue(receiver)), true, nil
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
			return vm.collectionReadValue(receiver, missingMapValue(receiver)), true, nil
		}
		if value.Kind == ValueNull && value.Type == "" {
			value = missingMapValue(receiver)
		}
		mapType := receiver.Type
		if isMapType(receiver.Static) {
			mapType = receiver.Static
		}
		if target, mismatch := vm.mapRecordValueMismatch(mapType, value); mismatch {
			return Null, true, newExceptionError("System.TypeException", fmt.Sprintf("Invalid conversion from runtime type %s to %s", vm.typeExceptionSourceName(runtimeValueTypeName(value)), vm.typeExceptionDisplayName(target)))
		}
		return vm.collectionReadValue(receiver, value), true, nil
	case "contains", "containsKey":
		if len(args) != 1 {
			if method == "contains" {
				return Null, true, fmt.Errorf("Map.contains expects 1 argument")
			}
			return Null, true, fmt.Errorf("Map.containsKey expects 1 argument")
		}
		if vm.invalidSObjectFieldMapKey(receiver, args[0]) {
			return Bool(false), true, nil
		}
		if method == "containsKey" && vm.ownedFieldMapBareTextKey(receiver, args[0]) {
			return Bool(false), true, nil
		}
		lookup := args[0]
		if receiver.Runtime == copiedSObjectFieldMapRuntime && lookup.Kind == ValueString {
			lookup = String(strings.ToLower(lookup.Text))
		}
		key, err := vm.mapMethodLookupKey(receiver, lookup)
		if err != nil {
			return Null, true, err
		}
		if objectName, ok := sObjectFieldMapObjectName(receiver); ok && args[0].Kind == ValueString && !vm.sObjectFieldMapDirectValueMatchesKey(receiver, key, args[0].Text) && vm.sObjectFieldMapKeyIsChildRelationship(objectName, args[0].Text) {
			return Bool(false), true, nil
		}
		_, ok := receiver.Coll.GetMap()[key]
		if !ok && receiver.Runtime == copiedSObjectFieldMapRuntime && args[0].Kind == ValueString {
			return Bool(false), true, nil
		}
		if !ok {
			_, ok = vm.populatedFieldsMapAliasLookup(receiver, args[0])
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
		vm.observeInvocableFlowRecordOutput(receiver, args[0], ok)
		return Bool(ok), true, nil
	case "containsValue":
		if len(args) != 1 {
			return Null, true, fmt.Errorf("Map.containsValue expects 1 argument")
		}
		for _, rawKey := range orderedValueMapKeys(receiver) {
			if receiver.Coll.GetMap()[rawKey].Equal(args[0]) {
				return Bool(true), true, nil
			}
		}
		return Bool(false), true, nil
	case "remove":
		if len(args) != 1 {
			return Null, true, fmt.Errorf("Map.remove expects 1 argument")
		}
		previousReceiver := snapshotAlias(receiver)
		key, err := vm.mapMethodLookupKey(receiver, args[0])
		if err != nil {
			return Null, true, err
		}
		key = vm.enumMapMutationKey(receiver, args[0], key)
		// Preserve VM text aliases for collection keys after an exact miss.
		// Scalar display text must not alias an Id or a number.
		// NATIVE collection_id_members/org.tsv:102-113
		if _, found := receiver.Coll.GetMap()[key]; !found && args[0].Kind == ValueString {
			if alias, ok := caseInsensitiveStringMapStoredKey(receiver, args[0]); ok && mutableCollectionKind(mapStoredKey(receiver, alias).Kind) {
				key = alias
			}
		}
		removed := Null
		if value, ok := receiver.Coll.GetMap()[key]; ok {
			removed = value
			vm.heapMapKeyChange(receiver, key, Null)
			removedKey := removeMapEntry(&receiver, key)
			vm.heapChange(receiver, -heapMapEntrySize-heapMapKeySize(removedKey), value, Value{})
			if err := vm.storeReceiver(receiverName, receiver); err != nil {
				return Null, true, err
			}
			vm.propagateCollectionMutationFromSnapshot(previousReceiver, receiver)
		}
		return vm.collectionReadValue(receiver, removed), true, nil
	case "keySet":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Map.keySet expects 0 arguments")
		}
		// NS370A/B, NS387A: only getGlobalDescribe projects lower-case keys.
		// Retain base map entries for the uncaptured size()/values() behavior.
		if isGlobalDescribeMap(receiver) {
			out := Set()
			out.SetSet(globalDescribeKeySetMembers(receiver, vm.globalDescribeDeploymentOrdinals()))
			out.Type = "Set<String>"
			// add and addAll are refused (review_round10 g_gd_add). remove and
			// clear write through to this map and not to a fresh
			// getGlobalDescribe() (g_gd_remove, g_gd_clear).
			out.describeKeySetReadOnly = true
			vm.bindMapKeySet(receiver, &out)
			return out, true, nil
		}
		if out, ok := vm.sObjectFieldMapCanonicalKeySet(receiver); ok {
			return out, true, nil
		}
		if out, ok := fieldSetMapCanonicalKeySet(receiver); ok {
			return out, true, nil
		}
		out := Set()
		for _, rawKey := range orderedValueMapKeys(receiver) {
			key := mapStoredKey(receiver, rawKey)
			hash, err := vm.captureSetInsertionHash(key)
			if err != nil {
				return Null, true, err
			}
			// This fresh Set has no aliases yet; keep each key paired with its
			// captured hash without changing the Map's order or collision entries.
			out.SetSet(append(out.Coll.GetSet(), key))
			out.setHashes(append(out.Coll.getHashes(), hash))
		}
		if strings.HasPrefix(receiver.Runtime, "sobject-populated-fields:") {
			out.Runtime = receiver.Runtime + ":keyset"
		}
		if keyType, valueType, ok := mapTypeArgs(receiver.Type); ok {
			out.Type = "Set<" + keyType + ">"
			// The key set of a copied or cloned field map renders like the
			// original's (review_round9 ks_map_copy, ks_map_clone); a copy's
			// key set is not read-only for lack of a row.
			if strings.EqualFold(strings.TrimSpace(valueType), "Schema.SObjectField") || strings.EqualFold(strings.TrimSpace(valueType), "SObjectField") {
				out.describeKeySetText = true
			}
		}
		// A Map's key set refuses add and addAll (review_round9 ks_plain_map_add:
		// the uncatchable FinalException at 62.0 and 67.0).
		out.describeKeySetReadOnly = true
		vm.bindMapKeySet(receiver, &out)
		return out, true, nil
	case "values":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Map.values expects 0 arguments")
		}
		if out, ok := sObjectFieldMapCanonicalValues(receiver); ok {
			return out, true, nil
		}
		if out, ok := fieldSetMapCanonicalValues(receiver); ok {
			return out, true, nil
		}
		if isGlobalDescribeMap(receiver) {
			// Org capture global_describe_size: values() has one entry per
			// lower-case key, exactly like keySet().
			out := List()
			for _, key := range orderedValueMapKeys(receiver) {
				if !hasUpperCaseLetter(mapStoredKey(receiver, key).Text) {
					out.SetList(append(out.Coll.GetList(), receiver.Coll.GetMap()[key]))
				}
			}
			if _, valueType, ok := mapTypeArgs(receiver.Type); ok {
				out.Type = "List<" + valueType + ">"
			}
			return out, true, nil
		}
		return mapValuesList(receiver), true, nil
	case "size":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Map.size expects 0 arguments")
		}
		if size, ok := sObjectFieldMapCanonicalSize(receiver); ok {
			return Int(int64(size)), true, nil
		}
		if size, ok := fieldSetMapCanonicalSize(receiver); ok {
			return Int(int64(size)), true, nil
		}
		if isGlobalDescribeMap(receiver) {
			return Int(int64(globalDescribeCanonicalSize(receiver))), true, nil
		}
		return Int(int64(len(receiver.Coll.GetMap()))), true, nil
	case "isEmpty":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Map.isEmpty expects 0 arguments")
		}
		if size, ok := sObjectFieldMapCanonicalSize(receiver); ok {
			return Bool(size == 0), true, nil
		}
		if size, ok := fieldSetMapCanonicalSize(receiver); ok {
			return Bool(size == 0), true, nil
		}
		return Bool(len(receiver.Coll.GetMap()) == 0), true, nil
	case "clear":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Map.clear expects 0 arguments")
		}
		vm.heapClear(receiver)
		if flag := receiver.Fields["__sobject_field_getmap"]; flag.Kind == ValueBool && flag.Bool && isSObjectFieldMapValue(receiver) {
			// The holder is detached before dispatch. Clear that backing in place
			// so aliases retain the holder identity and observe the mutation.
			clear(receiver.Coll.GetMap())
			clear(receiver.Coll.GetMapKeys())
			if descriptor := fieldMapHolderDescriptor(receiver); descriptor != nil && descriptor.value.Ref == receiver.Ref {
				descriptor.value.SetMapOrder(nil)
			}
		} else {
			receiver.SetMap(map[string]Value{})
			receiver.SetMapKeys(map[string]Value{})
		}
		receiver.SetMapOrder(nil)
		if err := vm.storeReceiver(receiverName, receiver); err != nil {
			return Null, true, err
		}
		return Null, true, nil
	case "clone":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Map.clone expects 0 arguments")
		}
		if isSObjectFieldMapValue(receiver) {
			return vm.copySObjectFieldMapEntries(receiver), true, nil
		}
		cloned := receiver
		cloned.Ref = newValueRef()
		if flag := cloned.Fields["__collection_readonly"]; flag.Kind == ValueBool && flag.Bool {
			cloned.Fields = maps.Clone(cloned.Fields)
			delete(cloned.Fields, "__collection_readonly")
		}
		if isGlobalDescribeMap(cloned) {
			// A clone of the global describe is writable (review_round11
			// gw_clone_remove, review_round10 g_gd_clone_add).
			cloned.Fields = maps.Clone(cloned.Fields)
			if cloned.Fields == nil {
				cloned.Fields = map[string]Value{}
			}
			cloned.Fields[globalDescribeWritableField] = Bool(true)
		}
		if cloned.Runtime == "pagereference-headers" {
			// Captured clones are ordinary detached maps: null entries are
			// accepted and neither equal nor changed values write a response.
			cloned.Runtime = ""
		}
		cloned.SetMap(make(map[string]Value, len(receiver.Coll.GetMap())))
		for key, value := range receiver.Coll.GetMap() {
			cloned.Coll.GetMap()[key] = value
		}
		if receiver.Coll.GetMapKeys() != nil {
			cloned.SetMapKeys(make(map[string]Value, len(receiver.Coll.GetMapKeys())))
			for key, value := range receiver.Coll.GetMapKeys() {
				cloned.Coll.GetMapKeys()[key] = value
			}
		}
		if receiver.Coll.GetMapOrder() != nil {
			cloned.SetMapOrder(append([]string(nil), receiver.Coll.GetMapOrder()...))
		}
		cloned.partFrom(receiver)
		return cloned, true, nil
	case "deepClone":
		if len(args) != 0 {
			return Null, true, unsupportedCallError("Map.deepClone with preserve options")
		}
		if err := vm.mapDeepCloneValueTypeError(receiver); err != nil {
			return Null, true, err
		}
		cloned := deepCloneRecords(receiver)
		for _, value := range cloned.Coll.GetMap() {
			if value.Kind == ValueObject && vm.isSObjectLikeType(runtimeObjectType(value)) {
				deleteObjectField(value.Fields, sobjectErrorsField)
				deleteObjectField(value.Fields, sobjectReadOnlyField)
				markLoadedClearedDeepClone(&value, "Map")
			}
		}
		return cloned, true, nil
	}
	return Null, false, nil
}

func futureMethodSignature(method Method) string {
	types := make([]string, len(method.Params))
	for i, param := range method.Params {
		types[i] = param.Type
	}
	return method.ClassName + "." + apexMethodMemberName(method.Name) + "(" + strings.Join(types, ", ") + ")"
}

// globalDescribeCanonicalSize counts the lower-case keys of a global describe
// map. The backing map also stores case and namespace aliases for lookups; the
// native map reports one entry per key (org capture global_describe_size).
// Removing the lower-case key drops the entry even while a mixed-case alias stays.
func globalDescribeCanonicalSize(receiver Value) int {
	count := 0
	for key := range receiver.Coll.GetMap() {
		if !hasUpperCaseLetter(mapStoredKey(receiver, key).Text) {
			count++
		}
	}
	return count
}

// hasUpperCaseLetter reports whether text holds a Unicode upper-case letter.
func hasUpperCaseLetter(text string) bool {
	for _, r := range text {
		if unicode.IsUpper(r) {
			return true
		}
	}
	return false
}

// describeKeySetReadOnlyMethod lists the writes a field map's key set refuses:
// add and addAll raise the FinalException, while remove, clear, retainAll and
// removeAll succeed natively (review_round8 ks_add_*, ks_addall, ks_remove,
// ks_clear, ks_retain, ks_removeall, both APIs).
func describeKeySetReadOnlyMethod(method string) bool {
	return method == "add" || method == "addAll"
}

// emptyCollectionArgument reports addAll of an empty List or Set, which a
// read-only key set accepts as a no-op returning false (review_round12
// ke_addall_list, ke_addall_set, ke_addall_values and the DEFERRED describe
// rows, APIs 62.0 and 67.0). A non-empty argument still faults, even when it
// holds only existing keys (ke_addall_existing).
func emptyCollectionArgument(method string, args []Value) bool {
	if method != "addAll" || len(args) != 1 {
		return false
	}
	switch args[0].Kind {
	case ValueList:
		return len(args[0].Coll.GetList()) == 0
	case ValueSet:
		return len(args[0].Coll.GetSet()) == 0
	}
	return false
}

// readOnlyCollectionFault is the uncatchable FinalException that add and
// addAll raise on a Map's key set and that R076 raises on a field map.
const readOnlyCollectionFault = "System.FinalException: Collection is read-only"

// globalDescribeViewLacksKey reports that a private global describe view (not
// the shared cache) lacks a projected key or lost a key through its own write
// (review_round10 g_gd_remove, g_gd_clear).
func (vm *VM) globalDescribeViewLacksKey(receiver Value, key string) bool {
	canonical := strings.ToLower(strings.TrimSpace(key))
	if receiver.Fields[globalDescribeTestInventoryField].Bool || receiver.Fields[plainGlobalInventoryField].Bool || receiver.Fields[globalDescribeOmittedObjectPrefix+canonical].Bool {
		_, present := receiver.Coll.GetMap()[mapKey(String(canonical))]
		return !present
	}
	if receiver.globalDescribeEntriesCanonical || receiver.mapBackingShared || receiver.mapEntriesShared {
		return false
	}
	if _, cached := vm.globalDescribeCacheEntry(receiver.Ref); cached {
		return false
	}
	// Most keys are present under their lower-case spelling; skip building
	// the alias list for them.
	if _, ok := receiver.Coll.GetMap()[mapKey(String(canonical))]; ok {
		return false
	}
	for _, alias := range vm.schemaDescribeLookupAliases(key) {
		if _, ok := receiver.Coll.GetMap()[mapKey(String(alias))]; ok {
			return false
		}
	}
	return true
}

// globalDescribeWritableField marks a clone of the global describe map, which
// takes put, putAll and remove like any map.
const globalDescribeWritableField = "__global_describe_writable"

// globalDescribeMapReadOnly reports a put, putAll or remove on the global
// describe map, typed or chained, which natively raises the uncatchable
// FinalException whatever the key (review_round11 gw_put, gw_put_existing,
// gw_putall, gw_remove_missing, gw_chained_put, gw_chained_remove,
// gw_remove_catch, gk_direct; APIs 62.0 and 67.0). clear stays writable
// (gw_clear), and so does a clone (gw_clone_remove).
func globalDescribeMapReadOnly(receiver Value, method string) bool {
	if !isGlobalDescribeMap(receiver) {
		return false
	}
	switch canonicalCollectionMemberName("Map", method) {
	case "put", "putAll", "remove":
	default:
		return false
	}
	flag := receiver.Fields[globalDescribeWritableField]
	return flag.Kind != ValueBool || !flag.Bool
}

// mapDeepCloneValueTypeError is the refusal of Map.deepClone on a map whose
// values are not SObjects, raised when the call runs. Sema raises the same
// message at compile for statically known value types
// (semaMapDeepCloneValueTypeDiagnostic); this run-time check keeps receivers
// whose static value type is unknown, and List.deepClone keeps its own
// run-time-only check (review_round11 dc_typed_self, dc_chained_self, dc_int,
// dc_object, dc_list_value, dc_nested_map, dc_nested_sobject_list_map,
// dc_fieldmap; dc_sobject and dc_account compile; APIs 62.0 and 67.0).
func (vm *VM) mapDeepCloneValueTypeError(receiver Value) error {
	typeName := receiver.Type
	if isGlobalDescribeMap(receiver) || strings.EqualFold(typeName, globalDescribeMapType) {
		typeName = "Map<String,Schema.SObjectType>"
	}
	_, valueType, ok := mapTypeArgs(typeName)
	if !ok {
		return nil
	}
	valueType = strings.TrimSpace(valueType)
	if hasPrefixFold(valueType, "Schema.") {
		valueType = valueType[len("Schema."):]
	}
	if vm.isSObjectLikeType(valueType) {
		return nil
	}
	if vm.Org != nil {
		if _, ok := vm.Org.Objects[valueType]; ok {
			return nil
		}
		for name := range vm.Org.Objects {
			if strings.EqualFold(name, valueType) {
				return nil
			}
		}
	}
	return fmt.Errorf("Operation only applies to SObject value map types: %s", strings.ReplaceAll(typeName, " ", ""))
}
