package vm

import (
	"errors"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/ir"
)

// A direct call enters a bound method without the general entry's work: the
// arguments go straight into slots, and a calling bound frame stays unwritten
// until something needs to see its locals.

// bplain is what a direct call needs to know about its method. ok means that
// callMethodWithReceiverEntry would do nothing for the method that callPlain
// does not do.
type bplain struct {
	ok         bool
	params     []bparam
	resolution string // class that resolves the parameter types
	returnType string // "" for void
	returnKind bkind
	// returnsPlain says that a value of the return type goes back as it is.
	returnsPlain bool
	frameHeap    int
}

type bparam struct {
	typ  string
	kind bkind
	slow bool // the declared type narrows what it is given
}

func (vm *VM) plainMethod(method *Method, unit *bunit) bplain {
	p := bplain{resolution: vm.methodTypeResolutionClass(method), frameHeap: methodHeapFrameCost(method)}
	lower := strings.ToLower(method.ClassName + " " + method.Name)
	if method.ClassName == "" || method.Unsupported != "" || method.hasTestStatementTable || method.Dependency ||
		method.SourceOrigin != nil || method.isInstanceInitializer || !method.IsConstructor && strings.Contains(method.Name, ".<") ||
		// A chain of this(...) looks for the constructors that are running.
		method.IsConstructor && explicitConstructorChain(*method) == "this" ||
		method.Program.APIVersion != "" && method.Program.APIVersion != method.APIVersion ||
		methodHasModifier(method.Modifiers, "future") || methodHasModifier(method.Modifiers, "abstract") || methodHasModifier(method.Modifiers, "passive-generated") ||
		strings.Contains(lower, "cartextension") || strings.Contains(lower, "commercepayments") || strings.Contains(lower, "tosobject") {
		return p
	}
	class, ok := vm.lookupClass(method.ClassName)
	if !ok || class.PlatformType || class.Dependency || runtimeClassName(class) != method.ClassName {
		return p
	}
	for super := class; ; {
		// A class below a platform type keeps the interpreter's special cases.
		name := vm.resolvedSuperClassName(super)
		if name == "" {
			break
		}
		if super, ok = vm.lookupClass(name); !ok || super.PlatformType {
			return p
		}
	}
	c := &binder{vm: vm, class: method.ClassName}
	for i, param := range method.Params {
		typ := unit.slots[i].typ
		q := bparam{typ: typ, kind: c.kindOf(typ)}
		q.slow = strings.Contains(strings.ToLower(typ), "sobject") || strings.EqualFold(typ, "PageReference")
		if param.Final {
			return p
		}
		p.params = append(p.params, q)
	}
	if method.ReturnType != "" && !strings.EqualFold(method.ReturnType, "void") {
		p.returnType = vm.resolveTypeNameInClass(method.ClassName, method.ReturnType)
		p.returnKind = c.kindOf(p.returnType)
		p.returnsPlain = !strings.Contains(strings.ToLower(p.returnType), "sobject")
	}
	p.ok = true
	return p
}

// bcallee is what a VM keeps about a method it enters directly: the bound body
// for the context the method runs in, and what the entry needs of it. It depends
// on the classes, the namespace of the code that calls and of the trigger that
// runs, and the triggers of the org: the rest of the fields, compared at every
// use. It depends on the org as well, on its schema and on the objects it has:
// the context ends with the metadata caches. An object can come to the org in
// the middle of a test, and only the general entry would notice. Everything else
// a call depends on is asked in plainCallee.
type bcallee struct {
	unit   *bunit // nil when the method needs the general entry
	ctx    *typeContext
	symbol string

	registry  uint64
	namespace string
	trigger   string // namespace of the trigger that runs
	triggers  int
}

// bcalleeKey names a method: a class can inherit the program of another.
type bcalleeKey struct {
	first *ir.Instruction
	class string
}

func (vm *VM) runningTriggerNamespace() string {
	if n := len(vm.activeTriggerNamespaces); n != 0 {
		return vm.activeTriggerNamespaces[n-1]
	}
	return ""
}

func (vm *VM) anyTriggerNamespace() bool {
	for _, triggers := range vm.Triggers {
		for i := range triggers {
			if strings.TrimSpace(triggers[i].Namespace) != "" {
				return true
			}
		}
	}
	return false
}

// callee returns the bound body of a method that is about to be called, or nil
// when the method stays with the general entry.
func (vm *VM) callee(method *Method) *bcallee {
	if len(method.Program.Instructions) == 0 || vm.Org == nil || vm.tierBlocked() != "" {
		return nil
	}
	key := bcalleeKey{&method.Program.Instructions[0], method.ClassName}
	if c := vm.callees[key]; c != nil && c.ctx.epoch == vm.typeContextEpoch && vm.metadataCachesCurrent() &&
		c.registry == vm.classLookupGeneration && c.namespace == vm.currentNamespace && c.trigger == vm.runningTriggerNamespace() && c.triggers == len(vm.Triggers) {
		if vm.boundVerifyNow() {
			vm.verifyCallee(c, method)
		}
		if c.unit == nil {
			return nil
		}
		return c
	}
	c := vm.newCallee(method)
	if c == nil {
		return nil
	}
	// A namespace of a trigger further down the stack can decide the context.
	if !vm.anyTriggerNamespace() {
		if vm.callees == nil {
			vm.callees = make(map[bcalleeKey]*bcallee)
		}
		vm.callees[key] = c
	}
	if c.unit == nil {
		return nil
	}
	return c
}

// newCallee finds out about a method. The answer has no unit for one that never
// is entered directly, and is nil when the next call can have another.
func (vm *VM) newCallee(method *Method) *bcallee {
	if vm.testClassReadsHeap() {
		return nil
	}
	class, running, trigger, context := vm.currentClass, vm.currentMethod, vm.currentTrigger, vm.typeContextNow
	defer func() {
		vm.currentClass, vm.currentMethod, vm.currentTrigger, vm.typeContextNow = class, running, trigger, context
	}()
	vm.currentClass, vm.currentMethod, vm.currentTrigger, vm.typeContextNow = method.ClassName, *method, false, nil
	epoch := vm.typeContextEpoch
	unit := vm.boundUnit(method)
	if vm.typeContextNow == nil || unit == nil && vm.typeContextEpoch != epoch {
		return nil // Binding has loaded a class. The next call finds the body.
	}
	if unit != nil && !unit.plain.ok {
		unit = nil
	}
	return &bcallee{unit: unit, ctx: vm.typeContextNow, symbol: vm.cachedApexMethodFrameSymbol(*method),
		registry: vm.classLookupGeneration, namespace: vm.currentNamespace, trigger: vm.runningTriggerNamespace(), triggers: len(vm.Triggers)}
}

// callPlain is callMethodWithReceiver for a method of a source class whose
// body is bound. done is false when the call needs the general path; nothing
// a test could see has happened then.
func (vm *VM) callPlain(method *Method, receiver Value, args []Value, result *Result, entered *bool, sharing []string) (value Value, done bool, err error) {
	c := vm.plainCallee(method, &receiver, args, result)
	if c == nil {
		return Null, false, nil
	}
	mode := ""
	if len(sharing) > 0 {
		mode = sharing[0]
	}
	if mode == "" {
		mode = vm.currentSharingMode()
	}
	return vm.enterBound(c, method, receiver, args, result, entered, mode, vm.currentCallLine(), true)
}

// plainCallee decides whether a call can be made directly.
func (vm *VM) plainCallee(method *Method, receiver *Value, args []Value, result *Result) *bcallee {
	depth := len(vm.callStack)
	if boundOff || depth == 0 || depth >= maxApexCallDepth-4 || len(args) != len(method.Params) || method.IsConstructor && receiver.Kind != ValueObject ||
		vm.work.tracking || traceIsEnabled(result) || vm.scopeAliasTraversalObserver != nil || vm.perfRecorder != nil ||
		vm.coverage != nil || len(method.triggerLocalMethods) != 0 {
		return nil
	}
	if receiver.Kind == ValueObject {
		if !receiver.classInstance || isStubProxy(*receiver) || strings.HasPrefix(receiver.Type, "CartExtension.") {
			return nil
		}
	} else if receiver.Kind != ValueNull {
		return nil
	}
	if entry := vm.testExecutionEntry; entry != nil && entry.asyncHeap != nil {
		return nil
	}
	if !vm.classReady(method.ClassName) || vm.checkSourceUnit(method.File) != nil {
		return nil
	}
	return vm.callee(method)
}

// call runs the method a call site has learned. line is the line of the call,
// 0 when only the VM knows it. It reports done=false when an argument does not
// convert, and nothing has happened then: how the interpreter chose the method
// decides whether that is an error, another view of a list or another method.
func (f *bframe) call(t *btarget, receiver Value, args []Value, line int) (value Value, done bool, err error) {
	vm := f.vm
	if c := vm.plainCallee(t.method, &receiver, args, f.result); c != nil {
		if line == 0 {
			line = vm.currentCallLine()
		}
		if value, done, err := vm.enterBound(c, t.method, receiver, args, f.result, nil, f.sharingMode(), max(line, vm.currentStatement.Line), t.declared); done {
			return value, true, err
		}
	}
	if !vm.takesArguments(t.method, args, t.declared) {
		return Null, false, nil
	}
	value, err = vm.callMethodGeneral(*t.method, receiver, args, f.result, nil)
	return value, true, err
}

// takesArguments reports that every argument converts to its parameter. The
// method is entered next, and converts again what a conversion has written into a
// collection.
func (vm *VM) takesArguments(method *Method, args []Value, chosen bool) bool {
	resolution := ""
	for i := range args {
		if i == len(method.Params) {
			return true
		}
		if i == 0 {
			resolution = vm.methodTypeResolutionClass(method)
		}
		typ := vm.resolveTypeNameInClass(resolution, method.Params[i].Type)
		if !chosen && !vm.dispatchTakes(typ, &args[i]) {
			return false
		}
		if _, err := vm.coerceMethodArgument(typ, vm.valueWithTypesResolvedInClass(resolution, args[i])); err != nil {
			return false
		}
	}
	return true
}

// dispatchTakes reports that a collection fits a parameter by its type. Where
// values choose the method, the interpreter asks the members of any other one.
func (vm *VM) dispatchTakes(typ string, v *Value) bool {
	switch v.Kind {
	case ValueList, ValueSet, ValueMap:
		return vm.typeAssignableTo(v.Type, typ) || vm.sObjectCollectionDowncastAssignable(v.Type, typ)
	}
	return true
}

// convertsUnseen reports that the conversion of v to typ writes into nothing that
// Apex can see: to a scalar, or to another view of a collection of records.
func convertsUnseen(typ string, v *Value) bool {
	switch v.Kind {
	case ValueList:
		element, ok := collectionElementType(typ)
		return ok && collectionBase(typ) == "List" && strings.EqualFold(element, "SObject")
	case ValueSet:
		return false
	case ValueMap:
		_, item, ok := mapTypeArgs(typ)
		return ok && strings.EqualFold(item, "SObject") && mapConcreteSObjectValueType(v.Type) != ""
	}
	return true
}

// sharingMode is currentSharingMode, which only a block of System.runAs can
// change while a frame runs.
func (f *bframe) sharingMode() string {
	if f.vm.inUserRunAsFrame() {
		return f.vm.currentSharingMode()
	}
	if f.sharing == "" {
		f.sharing = f.vm.currentSharingMode()
	}
	return f.sharing
}

// bcaller is the state of the calling frame.
type bcaller struct {
	scope      map[string]Value
	types      map[string]string
	finals     map[string]bool
	class      string
	method     Method
	trigger    bool
	context    *typeContext
	statement  callFrame
	hasStmt    bool
	source     string
	callPos    int
	call       callSite
	closed     map[string]Value
	bindRoute  string
	bindFrame  bindFrameState
	heapLoops  heapLoopFrame
	heapWindow bool
}

// enterBound runs the bound body of method. chosen says that this method takes
// the arguments whatever they hold. It reports done=false when an argument needs
// the general path; nothing has happened then.
func (vm *VM) enterBound(c *bcallee, method *Method, receiver Value, args []Value, result *Result, entered *bool, sharing string, callLine int, chosen bool) (value Value, done bool, err error) {
	p := &c.unit.plain
	f := vm.boundFrame(c.unit, method, result)
	for i := range p.params {
		q := &p.params[i]
		v := &f.s[i]
		*v = args[i]
		if v.numericOrigin != 0 || isImplicitCurrentPageNull(*v) {
			vm.releaseBoundFrame(f)
			return Null, false, nil
		}
		if q.slow || v.Runtime != "" && v.Runtime != v.Type || !vm.boundUnchanged(q.kind, q.typ, v) {
			if !chosen && !vm.dispatchTakes(q.typ, v) {
				vm.releaseBoundFrame(f)
				return Null, false, nil
			}
			coerced, err := vm.coerceMethodArgument(q.typ, vm.valueWithTypesResolvedInClass(p.resolution, *v))
			if err != nil {
				vm.releaseBoundFrame(f)
				return Null, false, nil
			}
			*v = coerced
		}
		v.Static = q.typ
	}
	f.given = append(f.given[:0], f.s[:len(p.params)]...)
	f.this, f.hasThis, f.bareThis = receiver, receiver.Kind != ValueNull, receiver.Kind != ValueNull
	f.globals, f.types, f.finals = make(map[string]Value), make(map[string]string), nil

	caller := bcaller{scope: vm.Globals, types: vm.VarTypes, finals: vm.finalLocals, class: vm.currentClass, method: vm.currentMethod, trigger: vm.currentTrigger,
		context: vm.typeContextNow, statement: vm.currentStatement, hasStmt: vm.hasStatement, source: vm.currentSource, callPos: vm.callPos, call: vm.callSite,
		closed: vm.closedSOQLLocals, bindRoute: vm.dynamicSOQLBindRoute, bindFrame: vm.bindFrame, heapLoops: vm.heapLoops, heapWindow: vm.heapWindow}
	vm.heapUntrack()
	vm.heapWindow = false
	vm.callPos = 0
	if caller.hasStmt && caller.statement.Line > 0 {
		frame := &vm.callStack[len(vm.callStack)-1]
		frame.Line = callLine
		frame.trimmedLines = caller.statement.trimmedLines
		if caller.statement.Column > 0 {
			frame.Column = caller.statement.Column
		}
		if caller.statement.File != "" {
			frame.File = caller.statement.File
		}
	}
	seq := vm.collectionMutationSeq
	vm.scopeStack = append(vm.scopeStack, caller.scope)
	vm.Globals, vm.VarTypes, vm.finalLocals = f.globals, f.types, nil
	vm.closedSOQLLocals, vm.dynamicSOQLBindRoute, vm.bindFrame = nil, "", bindFrameState{}
	vm.heapLoops = heapLoopFrame{trigger: caller.heapLoops.trigger, writes: caller.heapLoops.writes, caller: caller.heapLoops.departedChain(), callerOrder: caller.heapLoops.order}
	ungranted, granted := vm.scratchCallers(caller.method.APIVersion)
	vm.scratchUngrantedCallers += ungranted
	vm.scratchGrantedCallers += granted
	vm.currentClass, vm.currentMethod, vm.currentTrigger, vm.typeContextNow = method.ClassName, *method, false, c.ctx
	vm.callStack = append(vm.callStack, callFrame{Symbol: c.symbol, File: method.File, Line: method.Line, Column: method.Column,
		APIVersion: method.APIVersion, SharingMode: sharing, triggerType: vm.inTriggerType()})
	vm.heapFrameTotal += p.frameHeap
	instanceFrames, constructorFrames := heapInstanceFrameOf(method, receiver)
	vm.heapConstructorFrames += constructorFrames
	vm.heapInstanceFrames += instanceFrames
	if entry := vm.testExecutionEntry; entry != nil && instanceFrames != 0 {
		entry.heapInstanceCalled = true
	}
	defer func() {
		last := len(vm.callStack) - 1
		vm.callStack[last] = callFrame{}
		vm.callStack = vm.callStack[:last]
		vm.heapFrameTotal -= p.frameHeap
		vm.heapInstanceFrames -= instanceFrames
		vm.heapConstructorFrames -= constructorFrames
		vm.Globals, vm.VarTypes, vm.finalLocals = caller.scope, caller.types, caller.finals
		vm.closedSOQLLocals, vm.dynamicSOQLBindRoute, vm.bindFrame = caller.closed, caller.bindRoute, caller.bindFrame
		vm.restoreHeapLoops(caller.heapLoops)
		vm.currentClass, vm.currentMethod, vm.currentTrigger, vm.typeContextNow = caller.class, caller.method, caller.trigger, caller.context
		vm.currentStatement, vm.currentSource, vm.hasStatement = caller.statement, caller.source, caller.hasStmt
		vm.callPos, vm.callSite = caller.callPos, caller.call
		scope := len(vm.scopeStack) - 1
		vm.scopeStack[scope] = nil
		vm.scopeStack = vm.scopeStack[:scope]
		vm.hb.returned(scope)
		vm.scratchUngrantedCallers -= ungranted
		vm.scratchGrantedCallers -= granted
		vm.heapWindow = caller.heapWindow
		vm.heapUntrack()
		vm.returnBound(f, method, args, receiver, seq, err)
		vm.releaseBoundFrame(f)
	}()
	if entered != nil {
		*entered = true
	}
	vm.heapCheck.staticCall = nil
	f.statement = callFrame{Symbol: c.symbol, File: method.File, trimmedLines: method.Program.TrimmedLines, statement: true, triggerType: vm.inTriggerType()}
	out, runErr := f.run()
	if runErr == nil && (out.signal == signalReturn || out.signal == "" && p.returnType == "" && !method.IsConstructor) {
		switch {
		case p.returnType == "":
			if !method.IsConstructor {
				if out.signal == "" {
					return Null, true, nil
				}
				return out.value, true, nil
			}
		case p.returnsPlain && out.value.Runtime == "" && vm.boundUnchanged(p.returnKind, p.returnType, &out.value):
			out.value.Static = p.returnType
			return out.value, true, nil
		}
	}
	value, err = vm.finishMethodBody(method, args, out, runErr, callLine, false)
	if method.IsConstructor && err == nil && f.this.Kind == ValueObject {
		value = f.this
	}
	return value, true, err
}

// returnBound shows the caller what the call changed in the collections and
// objects it was given. It runs in the caller's context.
func (vm *VM) returnBound(f *bframe, method *Method, args []Value, receiver Value, seq uint64, err error) {
	if err != nil {
		// A caller can catch an Apex exception and see earlier mutations.
		var thrown *apexThrowError
		if !errors.As(err, &thrown) {
			return
		}
	}
	params := f.given
	changed := vm.collectionMutationSeq != seq || receiver.Kind != ValueNull && !sameAliasRuntimeBacking(receiver, f.this)
	for i := 0; !changed && i < len(params); i++ {
		if ref := params[i].Ref; ref != 0 && ref == f.s[i].Ref && !sameAliasRuntimeBacking(params[i], f.s[i]) {
			changed = true
		}
	}
	verify := !changed && vm.boundVerifyNow() && vm.boundVerified%2 == 0
	if !changed && !verify {
		return
	}
	f.flushCallee()
	repair := func() {
		vm.syncCaller()
		// The interpreter does this while the method is still the running one,
		// and asks for its API version.
		scope, types, class, running, context := vm.Globals, vm.VarTypes, vm.currentClass, vm.currentMethod, vm.typeContextNow
		vm.scopeStack = append(vm.scopeStack, scope)
		vm.Globals, vm.VarTypes, vm.currentClass, vm.currentMethod, vm.typeContextNow = f.globals, f.types, method.ClassName, *method, nil
		defer func() {
			vm.Globals, vm.VarTypes, vm.currentClass, vm.currentMethod, vm.typeContextNow = scope, types, class, running, context
			last := len(vm.scopeStack) - 1
			vm.scopeStack[last] = nil
			vm.scopeStack = vm.scopeStack[:last]
		}()
		snapshots := make([]aliasSnapshot, len(params))
		originals := make([]Value, len(params))
		for i := range params {
			if snapshots[i] = snapshotAlias(params[i]); snapshots[i].valid() {
				originals[i] = args[i]
			}
		}
		vm.returnMethodAliases(method, scope, f.globals, args, receiver.Kind != ValueNull, receiver, snapshotAlias(receiver),
			snapshots, originals, nil, false, seq)
	}
	if verify {
		vm.verifyUnchangedReturn(method, repair)
		return
	}
	repair()
	vm.reloadCaller()
}

// flushCallee writes the parameters and this of a frame that has ended.
func (f *bframe) flushCallee() {
	for i := 0; i < f.unit.params; i++ {
		f.globals[f.unit.slots[i].name] = f.s[i]
	}
	if f.hasThis {
		f.globals["this"] = f.this
	}
}

// scratchCallers is scratchCallerCounts with the last answer kept.
func (vm *VM) scratchCallers(api string) (ungranted, granted int) {
	if m := &vm.scratchCallerMemo; !m.known || m.api != api {
		m.ungranted, m.granted = scratchCallerCounts(api)
		m.api, m.known = api, true
	}
	return vm.scratchCallerMemo.ungranted, vm.scratchCallerMemo.granted
}

type scratchCallerMemo struct {
	api                string
	ungranted, granted int
	known              bool
}

func scratchCallerCounts(api string) (ungranted, granted int) {
	if scratchUngrantedRecordTypeAPIs.Allows(api) {
		return 1, 0
	}
	if _, ok := apexversion.Major(api); ok {
		return 0, 1
	}
	return 0, 0
}

// syncCaller writes out a bound frame that waits for a call, before code that
// reads or writes its locals by name runs.
func (vm *VM) syncCaller() {
	if f := vm.boundTop; f != nil && f.site != nil && f.current() {
		f.flushExact(f.site.scope)
		f.stale = true
	}
}

// reloadCaller marks the waiting frame's slots as older than its map.
func (vm *VM) reloadCaller() {
	if f := vm.boundTop; f != nil && f.current() {
		f.stale = true
	}
}

// suspendedScopes returns scopeStack with every bound frame written out.
func (vm *VM) suspendedScopes() []map[string]Value {
	for f := vm.boundTop; f != nil; f = f.parent {
		if f.site != nil && !f.current() {
			f.flushExact(f.site.scope)
			f.stale = true
		}
	}
	return vm.scopeStack
}

// current reports that f's locals are vm.Globals.
func (f *bframe) current() bool { return sameScope(f.globals, f.vm.Globals) }
