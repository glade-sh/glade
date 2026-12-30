package vm

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/trace"
)

const (
	signalNone     controlSignal = ""
	signalReturn   controlSignal = "return"
	signalBreak    controlSignal = "break"
	signalContinue controlSignal = "continue"
	signalThrow    controlSignal = "throw"
)

const maxTraceEvents = 10000

type execOutcome struct {
	value       Value
	signal      controlSignal
	thrown      Value
	thrownStack []callFrame
}

type apexThrowError struct {
	value Value
	stack []callFrame
}

type activeException struct {
	value Value
	stack []callFrame
}

func (e *apexThrowError) Error() string {
	return e.value.String()
}

func apexConditionBool(value Value, context string) (bool, error) {
	if value.Kind == ValueBool {
		return value.Bool, nil
	}
	if value.Kind == ValueNull {
		return false, newNullDereferenceError(context)
	}
	return false, fmt.Errorf("%s requires Boolean, got %s", context, value.Kind)
}

func (vm *VM) executeProgram(program ir.Program, result *Result) (outcome execOutcome, err error) {
	// Native calls can re-enter Apex. Their interpreted frame has its own
	// accounting window, which ends before control returns to host code.
	if !vm.heapWindow {
		vm.heapWindow = true
		defer func() {
			vm.heapWindow = false
			vm.heapUntrack()
		}()
	}
	defer func() {
		if err != nil && len(vm.staticFailures) != 0 {
			vm.seeStaticFailures(err)
		}
	}()
	// Recover at the block boundary so executeTry can catch raw JSON failures
	// from expressions, coercion and overload scoring in its protected body.
	defer recoverJSONConversionError(&err)
	// Bytecode called from an opaque operation may measure its own statics.
	// Native code can mutate a backing both before and after that callback.
	if vm.limitMode == LimitModeStrict {
		if exit := vm.enterHeapCallback(); exit != nil {
			defer exit()
		}
	}
	if program.APIVersion != "" || program.Trigger {
		callerMethod := vm.currentMethod
		callerTrigger := vm.currentTrigger
		context := vm.typeContextNow
		if program.APIVersion != "" && vm.currentMethod.APIVersion != program.APIVersion {
			vm.currentMethod.APIVersion = program.APIVersion
			vm.typeContextNow = nil
		}
		if program.APIVersion != "" && vm.AnonymousSavedAPIVersion != "" && vm.inTopLevelAnonymousSource() {
			vm.currentMethod.SavedAPIVersion = vm.AnonymousSavedAPIVersion
		}
		if program.Trigger {
			vm.currentMethod.isTrigger = true
			vm.currentTrigger = true
			vm.typeContextNow = nil
		}
		defer func() {
			vm.currentMethod = callerMethod
			vm.currentTrigger = callerTrigger
			vm.typeContextNow = context
		}()
	}
	// Settle the figure while this program's API version is still in force.
	if vm.limitMode == LimitModeStrict && heapBoundMaySkip() {
		vm.heapBoundEnter()
		defer func() { vm.heapBoundExit(outcome.signal, err != nil) }()
	}
	for seq, inst := range program.Instructions {
		vm.work.instructions++
		if boundStatsOn {
			vm.countInterpreted()
		}
		if err := vm.incrementCPUBudget(1); err != nil {
			return execOutcome{}, err
		}
		vm.contextPollCount++
		if vm.contextPollCount == 64 {
			vm.contextPollCount = 0
			if err := vm.ctx.Err(); err != nil {
				return execOutcome{}, err
			}
		}
		// SOAP DebugOnly prints code units and user debug lines. Recording
		// each statement can drop the end of a long-running code unit.
		if vm.traceEnabled && vm.logToolingOrg == nil && result != nil && result.traceEnabled {
			if len(result.Trace) >= result.traceBound() {
				// A capped trace only counts drops; its event payload is discarded.
				appendResultTrace(result, trace.Event{})
			} else {
				appendResultTrace(result, statementTraceEvent(seq, inst, program.Source))
			}
		}
		vm.setCurrentStatement(inst, program.Source)
		if err := vm.maybePauseForDebug(inst); err != nil {
			return execOutcome{}, err
		}
		vm.heapChanged = false
		heapPlan := vm.planHeapStatement(inst)
		switch inst.Op {
		case ir.OpDeclare:
			value := Null
			if inst.Expr.Kind != "" {
				evaluated, err := vm.evalForType(inst.Expr, inst.Type, inst.Op, result)
				if err != nil {
					return execOutcome{}, err
				}
				value = plainNull(evaluated)
			}
			coerced, err := vm.coerceLiteralDeclaration(inst.Type, value, inst.Expr.Kind == ir.ExprLiteral)
			if err != nil && inst.Expr.Kind == ir.ExprVariable &&
				(strings.EqualFold(inst.Type, "commercepayments.GatewayResponse") ||
					strings.EqualFold(inst.Type, "commercepayments.PaymentGatewayRequest") && !strings.Contains(inst.Expr.Name, ".")) &&
				strings.EqualFold(vm.paymentFlowCapturedInterface(value.Type), inst.Type) {
				if class, found := vm.lookupClassRaw(inst.Type); !found || class.PlatformType {
					coerced, err = value, nil
				}
			}
			if err != nil {
				return execOutcome{}, fmt.Errorf("%s %s: %w", inst.Type, inst.Name, err)
			}
			value = coerced
			if vm.heapMaySample {
				value = vm.sampleScalarCopy(inst.Expr, inst.Type, value)
			}
			value.Static = inst.Type
			vm.hideRespelledVariable(inst.Name)
			vm.storeHeapLocal(inst.Name, value)
			if entry := vm.testExecutionEntry; vm.limits.heapSampleCount != 0 && entry != nil && value.Kind == ValueInt && vm.directHeapReading(&inst.Expr) &&
				canonicalApexScalarType(inst.Type) == "Integer" && vm.inHeapSampleEntry() {
				entry.heapSampleLocal = inst.Name
			}
			if vm.heapMaySample {
				vm.noteHeapDeclaration(inst.Pos, inst.Name)
			}
			vm.VarTypes[inst.Name] = inst.Type
			if vm.currentMethod.isTrigger && inst.Expr.Kind == "" && vm.activeTrigger != nil {
				if _, _, err := vm.triggerAccessor(inst.Name, "set", []Value{value}); err != nil {
					return execOutcome{}, err
				}
			}
			if vm.bindFrame.declWatch != nil {
				vm.bindFrame.noteDeclared(inst.Name)
			}
			if inst.Final {
				if vm.finalLocals == nil {
					vm.finalLocals = make(map[string]bool)
				}
				vm.finalLocals[inst.Name] = inst.Expr.Kind != ""
			} else {
				delete(vm.finalLocals, inst.Name)
			}
		case ir.OpAssign:
			if err := vm.localConstantIncrementFault(inst); err != nil {
				return execOutcome{}, err
			}
			previousReads := vm.limits.heapSampleCount
			value, err := vm.evalForAssignment(inst.Name, inst.Expr, result)
			if err != nil {
				return execOutcome{}, err
			}
			if previousReads == vm.limits.heapOverwriteCount && vm.limits.heapSampleCount == previousReads+1 &&
				value.numericOrigin == heapSampleOrigin+numericValueOrigin(previousReads) && inst.Expr.Kind == ir.ExprCall && len(inst.Expr.Args) == 0 {
				if local, ok := vm.lookupGlobalName(inst.Name); ok && vm.Globals[local].Kind == ValueInt && canonicalApexScalarType(vm.VarTypes[local]) == "Integer" {
					vm.limits.heapOverwriteCount++
				}
			}
			if vm.heapMaySample && inst.Expr.Kind == ir.ExprVariable {
				value = vm.sampleScalarCopy(inst.Expr, vm.VarTypes[inst.Name], value)
			}
			if heapPlan.kind == heapPlanLoopRow {
				err = vm.assignHeapRow(inst.Name, value)
			} else {
				err = vm.assign(inst.Name, value)
			}
			if err != nil {
				return execOutcome{}, err
			}
		case ir.OpExpr:
			if _, err := vm.evalExpression(inst.Expr, evalOptions{incrementResult: incrementResultDiscarded}, result); err != nil {
				return execOutcome{}, err
			}
		case ir.OpReturn:
			value := Null
			if inst.Expr.Kind != "" {
				returnType := ""
				if vm.currentMethod.ReturnType != "" && !strings.EqualFold(vm.currentMethod.ReturnType, "void") {
					returnType = vm.currentMethod.ReturnType
				}
				evaluated, err := vm.evalForType(inst.Expr, returnType, inst.Op, result)
				if err != nil {
					return execOutcome{}, err
				}
				value = evaluated
			}
			if err := vm.updateHeapLimit(); err != nil {
				return execOutcome{}, err
			}
			return execOutcome{value: value, signal: signalReturn}, nil
		case ir.OpBlock:
			out, err := vm.executeBlockScope(program, inst, result)
			if err != nil || out.signal != signalNone {
				return out, err
			}
		case ir.OpDeclGroup:
			out, err := vm.executeProgram(childProgram(program, inst.Then), result)
			if err != nil || out.signal != signalNone {
				return out, err
			}
		case ir.OpIf:
			condition, err := vm.evalHeapNeutral(inst.Expr, result)
			if err != nil {
				return execOutcome{}, err
			}
			conditionValue, err := apexConditionBool(condition, "if condition")
			if err != nil {
				return execOutcome{}, err
			}
			branch := inst.Else
			if conditionValue {
				branch = inst.Then
			}
			if len(branch) > 0 {
				out, err := vm.executeBlockScope(program, ir.Instruction{Op: ir.OpIf, Then: branch}, result)
				if err != nil || out.signal != signalNone {
					return out, err
				}
			}
		case ir.OpWhile:
			out, err := vm.executeWhile(program.Source, inst, result)
			if err != nil || out.signal != signalNone {
				return out, err
			}
		case ir.OpDoWhile:
			out, err := vm.executeDoWhile(program.Source, inst, result)
			if err != nil || out.signal != signalNone {
				return out, err
			}
		case ir.OpFor:
			out, err := vm.executeFor(program.Source, inst, result)
			if err != nil || out.signal != signalNone {
				return out, err
			}
		case ir.OpForEach:
			out, err := vm.executeForEach(program.Source, inst, result)
			if err != nil || out.signal != signalNone {
				return out, err
			}
		case ir.OpBreak:
			return execOutcome{signal: signalBreak}, nil
		case ir.OpContinue:
			return execOutcome{signal: signalContinue}, nil
		case ir.OpThrow:
			thrown := Null
			stack := vm.rawStackFrames()
			if inst.Expr.Kind != "" {
				value, err := vm.eval(inst.Expr, result)
				if err != nil {
					return execOutcome{}, err
				}
				// R070/X012: throwing a null exception raises a catchable
				// NullPointerException; the catch variable is never null.
				if value.Kind == ValueNull {
					return execOutcome{}, newNullDereferenceError("")
				}
				if len(stack) == 2 && len(vm.callStack) == 1 && stack[0].anonymousDirectCandidate {
					stack[0].anonymousDirectThrow = vm.callStack[0].anonymousDirectThrow
				}
				vm.heapUntrack()
				thrown = annotateException(value, vm.exceptionFrames(stack))
				vm.heapBoundOwn(thrown)
			} else {
				if len(vm.activeExceptions) == 0 {
					return execOutcome{}, fmt.Errorf("rethrow outside catch block")
				}
				active := vm.activeExceptions[len(vm.activeExceptions)-1]
				thrown = active.value
				stack = active.stack
			}
			return execOutcome{signal: signalThrow, thrown: thrown, thrownStack: stack}, nil
		case ir.OpTry:
			out, err := vm.executeTry(program.Source, inst, result)
			if err != nil || out.signal != signalNone {
				return out, err
			}
		case ir.OpSwitch:
			out, err := vm.executeSwitch(program.Source, inst, result)
			if err != nil || out.signal != signalNone {
				return out, err
			}
		case ir.OpRunAs:
			out, err := vm.executeRunAs(program.Source, inst, result)
			if err != nil || out.signal != signalNone {
				return out, err
			}
		case ir.OpDML:
			if err := vm.executeDML(inst.Name, inst.Expr, inst.Field, inst.DMLMode, result); err != nil {
				return execOutcome{}, err
			}
		default:
			return execOutcome{}, fmt.Errorf("unsupported instruction %q", inst.Op)
		}
		if err := vm.updateHeapLimitAfter(heapPlan); err != nil {
			return execOutcome{}, err
		}
	}
	return execOutcome{}, nil
}

func (vm *VM) updateHeapLimit() error {
	return vm.updateHeapLimitAfter(heapStatementPlan{})
}

// updateHeapLimitAfter is the strict per-statement heap check. A statement
// planned by planHeapStatement is priced from the previous exact check when
// the plan still holds. Other observed writes update the retained graph.
// At an opaque boundary the visitor re-establishes the exact total: it
// visits the locals and prices the statics from their last unchanged graph
// or walks them with the locals.
func (vm *VM) updateHeapLimitAfter(plan heapStatementPlan) error {
	if vm.limitMode != LimitModeStrict {
		return nil
	}
	bound := vm.heapBoundSetting()
	if bound == heapBoundVerify && heapBoundMaySkip() {
		// The first checks of a machine are compared, then one in 64. The
		// others run as they do outside of tests.
		vm.hb.checks++
		vm.hb.compare = vm.hb.checks <= heapVerifyFullBudget || vm.hb.checks%heapVerifyThinEvery == 0
		if !vm.hb.compare {
			bound = heapBoundFast
		}
	}
	// Plans include internal record markers and omit the frames that wait in a
	// handler. An adjusted trigger uses the same native sample for its
	// statements and its explicit reads.
	if h := vm.heapLoops.trigger; h != nil {
		if bound == heapBoundFast && vm.triggerHeapSkips(h) {
			return nil
		}
		vm.hb.pending = false
		vm.limits.HeapSize = vm.triggerHeapForLimit(h)
		if bound == heapBoundVerify {
			vm.hb.compare = false
			vm.verifyTriggerHeap(h, vm.limits.HeapSize)
		}
		return vm.checkLimit("heapSize", vm.limits.HeapSize, vm.limitCaps.HeapSize)
	}
	if bound == heapBoundFast && vm.heapBoundFastCheck() {
		return nil
	}
	total, ok := vm.heapSizeFromPlan(plan)
	if ok {
		if heapVerifyAgainstFullWalk {
			vm.verifyHeapSize(total)
		}
		vm.armHeapCheck()
	} else if vm.heapAccount != nil || vm.heapChanged {
		if a, fresh := vm.accountedHeap(); a != nil {
			total = a.checked + vm.heapOverhead()
			vm.invalidateHeapCheckLocals()
			if fresh {
				vm.heapCheck.walked++
			} else {
				vm.heapCheck.priced++
			}
			if heapVerifyAgainstFullWalk {
				vm.verifyHeapSize(total)
			}
		} else {
			total = vm.heapSizeAndArm()
		}
	} else {
		total = vm.heapSizeAndArm()
	}
	vm.limits.HeapSize = total
	if bound == heapBoundVerify {
		vm.hb.compare = false
		vm.heapBoundVerifyCheck(total)
	}
	return vm.checkLimit("heapSize", vm.limits.HeapSize, vm.limitCaps.HeapSize)
}

// Large scaling tests can opt in to sampling after the first 512 checks.
var heapVerifySampled bool

const (
	heapVerifyFullBudget = 512
	heapVerifyThinEvery  = 64
)

// skipsHeapVerification counts a figure to compare and reports one that sampled
// verification leaves out.
func (vm *VM) skipsHeapVerification() bool {
	vm.heapVerified++
	return heapVerifySampled && !vm.hb.compare && vm.heapVerified > heapVerifyFullBudget && vm.heapVerified%heapVerifyThinEvery != 0
}

func (vm *VM) verifyHeapSize(total int) {
	if vm.skipsHeapVerification() {
		return
	}
	if want := vm.currentHeapSizeFullWalk(); want != total {
		panic(fmt.Sprintf("incremental heap size %d != full walk %d", total, want))
	}
}

func (vm *VM) currentHeapSize() int {
	seen := vm.heapSeenScratch()
	total := 0
	for _, value := range vm.Globals {
		total += approxValueSizeSeen(value, seen)
	}
	statics, ok := vm.staticHeapSize(seen)
	vm.releaseHeapSeen(seen)
	if !ok {
		return vm.heapSizeOver(vm.heapStaticRootMaps())
	}
	total += statics + vm.heapOverhead()
	if heapVerifyAgainstFullWalk {
		vm.verifyHeapSize(total)
	}
	return total
}

// heapVerifyAgainstFullWalk makes every currentHeapSize compare itself with the
// uncached walk. Tests turn it on.
var heapVerifyAgainstFullWalk bool

// heapSeenScratch returns the visited set the heap walk reuses, so the
// per-statement strict check does not allocate one. A set that grew large is
// dropped rather than cleared, since clearing costs its capacity.
func (vm *VM) heapSeenScratch() *heapVisitSet {
	if vm.heapSeen == nil {
		vm.heapSeen = newHeapVisitSet()
	}
	seen := vm.heapSeen
	vm.heapQueueableRoots.visit(seen)
	vm.heapSeen = nil
	seen.entryRecords = vm.inHeapSampleEntry()
	return seen
}

func (vm *VM) releaseHeapSeen(seen *heapVisitSet) {
	const maxVisited = 2048
	if seen.sampleStrings && len(seen.strings) <= 8192 {
		// Short strings can dominate a sample. Reuse their table independently
		// of the smaller budget used for container visits.
		if seen.size()-len(seen.strings) > maxVisited {
			return
		}
	} else if seen.size() > maxVisited {
		return
	}
	seen.clear()
	vm.heapSeen = seen
}

// heapContainerKind reports the value kinds whose size can change without the
// field being rewritten: their backing storage is shared and mutated in place.
func heapContainerKind(kind ValueKind) bool {
	switch kind {
	case ValueList, ValueSet, ValueMap, ValueObject:
		return true
	}
	return false
}

// staticHeapSize is the static-field part of the heap. A field holding a
// scalar changes size only when its map entry is rewritten, and every class
// static write ends in a class store that clears heapStaticFlatOK. The scalar
// total is therefore cached; container-valued statics are still walked, in the
// same shared visited set as the frame. It returns false when the cached field
// list no longer matches the live maps, and the caller recomputes in full.
func (vm *VM) staticHeapSize(seen *heapVisitSet) (int, bool) {
	if !vm.heapStaticFlatOK || !vm.heapStaticRootsOK || vm.heapStaticRootsLen != len(vm.Classes) {
		vm.buildStaticHeapFlat()
	}
	total := vm.heapStaticScalarTotal
	for _, text := range vm.heapStaticLongs {
		// The scalar total holds each long string by value; one another
		// root already counted is counted once.
		if seen.visitString(text) {
			total -= len(text)
		}
	}
	containers, ok := vm.staticHeapContainerSize(seen)
	return total + containers, ok
}

func (vm *VM) staticHeapContainerSize(seen *heapVisitSet) (int, bool) {
	total := 0
	for _, ref := range vm.heapStaticContainers {
		field, ok := ref.fields[ref.name]
		if !ok || !field.Static || !heapContainerKind(field.Value.Kind) {
			vm.staleStaticHeap()
			return 0, false
		}
		total += approxValueSizeSeen(field.Value, seen)
	}
	return total, true
}

func (vm *VM) buildStaticHeapFlat() {
	if vm.heapAccount != nil {
		vm.heapAccount.staticsDirty = true
	}
	vm.heapCheck.statics = nil
	vm.heapStaticSampleOK = false
	if vm.heapStaticListKept && vm.heapStaticRootsOK && vm.heapStaticRootsLen == len(vm.Classes) {
		// Every write since then was entered in the list as it happened.
		vm.heapStaticFlatOK, vm.heapStaticListKept = true, false
		return
	}
	heapBoundStats.note("statics-listed")
	roots := vm.heapStaticRootMaps()
	vm.heapStaticScalarTotal = 0
	vm.heapStaticLongs = vm.heapStaticLongs[:0]
	vm.heapStaticLongSig = heapLongSig{}
	vm.heapStaticContainers = vm.heapStaticContainers[:0]
	for _, statics := range roots {
		for fieldName, field := range statics {
			if !field.Static {
				continue
			}
			if heapContainerKind(field.Value.Kind) {
				vm.heapStaticContainers = append(vm.heapStaticContainers, heapStaticContainerRef{fields: statics, name: fieldName})
				continue
			}
			if heapLongString(field.Value) {
				vm.heapStaticLongs = append(vm.heapStaticLongs, field.Value.Text)
				vm.heapStaticLongSig.add(field.Value.Text)
			}
			vm.heapStaticScalarTotal += approxValueSizeSeen(field.Value, nil)
		}
	}
	vm.heapStaticFlatOK, vm.heapStaticListKept = true, false
	vm.heapStaticFlatGen++
}

// currentHeapSizeFullWalk is the uncached reference for currentHeapSize. It
// visits every runtime class and is kept for tests that pin the cache.
func (vm *VM) currentHeapSizeFullWalk() int {
	return vm.heapSizeOver(vm.buildHeapStaticRootMaps())
}

func (vm *VM) heapSizeOver(roots []map[string]Field) int {
	seenValues := vm.heapSeenScratch()
	defer vm.releaseHeapSeen(seenValues)
	return vm.heapOverhead() + vm.heapRootSize(roots, nil, seenValues)
}

func heapLocalSize(locals map[string]Value, seen *heapVisitSet) int {
	total := 0
	for _, value := range locals {
		total += approxValueSizeSeen(value, seen)
	}
	return total
}

func (vm *VM) heapRootSize(roots []map[string]Field, caller map[string]Value, seenValues *heapVisitSet) int {
	total := vm.heapFrameSize(vm.Globals, vm.heapLoops.order, seenValues)
	first := len(seenValues.queue)
	for _, statics := range roots {
		for name, field := range statics {
			if field.Static {
				total += approxValueSizeSeen(field.Value, seenValues)
				seenValues.nameQueued(name)
			}
		}
	}
	seenValues.sortQueued(first)
	// A suspended frame may hold an older snapshot of a collection whose
	// mutation already reached the active frame and the statics.
	return total + vm.suspendedHeapSize(caller, seenValues)
}

func (vm *VM) heapStaticRootMaps() []map[string]Field {
	if vm.heapStaticRootsOK && vm.heapStaticRootsLen == len(vm.Classes) {
		return vm.heapStaticRoots
	}
	vm.heapFoldedIntegers = nil
	if frozen := vm.frozenClassLookup; frozen != nil && !vm.classMapWritten && sameMap(frozen.heapStaticClasses, vm.Classes) {
		frozen.heapStaticRootsOnce.Do(func() {
			frozen.heapStaticRoots, frozen.heapStaticRootsOK = vm.collectHeapStaticRootMaps(make(map[string]map[string]Field))
		})
		if frozen.heapStaticRootsOK {
			vm.heapStaticRoots = frozen.heapStaticRoots
		} else {
			vm.heapStaticRoots = vm.buildHeapStaticRootMaps()
		}
	} else {
		vm.heapStaticRoots = vm.buildHeapStaticRootMaps()
	}
	vm.heapStaticRootsLen = len(vm.Classes)
	vm.heapStaticRootsOK, vm.heapStaticRootsOwned = true, false
	vm.staleStaticHeap()
	return vm.heapStaticRoots
}

var heapStaticRootOwnersPool = sync.Pool{
	New: func() any { return make(map[string]struct{}) },
}

// buildHeapStaticRootMaps lists the StaticFields map of each non-platform
// runtime class owner, the first entry seen for an owner winning as before.
func (vm *VM) buildHeapStaticRootMaps() []map[string]Field {
	roots, _ := vm.collectHeapStaticRootMaps(nil)
	return roots
}

// When publishing roots to a frozen generation, require all aliases of an
// owner to agree. Keep the original first-entry behavior for divergent aliases.
//
// The roots stand in the order of their classes. A reading meets statics of one
// name in this order, and a record's text is free when something else counted it
// before, so the order of the class map showed in the figure.
func (vm *VM) collectHeapStaticRootMaps(aliases map[string]map[string]Field) ([]map[string]Field, bool) {
	type classRoot struct {
		owner  string
		fields map[string]Field
	}
	var found []classRoot
	var seenClasses map[string]struct{}
	if aliases == nil {
		seenClasses = heapStaticRootOwnersPool.Get().(map[string]struct{})
	}
	// The walk is read-only. Use the ranged base value on an overlay miss.
	// A platform entry can only contribute if an overlay made it non-platform.
	// Check that exception once up front, including aliases, without retaining
	// any information across walks.
	recheckPlatform := false
	for name, next := range vm.classValueOverlay {
		if !next.PlatformType && vm.Classes[name].PlatformType {
			recheckPlatform = true
			break
		}
	}
	for name, class := range vm.Classes {
		if class.PlatformType && !recheckPlatform {
			continue
		}
		if next, exists := vm.classValueOverlay[name]; exists {
			class = next
		}
		if class.lazy != nil || class.PlatformType {
			continue
		}
		owner := class.runtimeName()
		if owner == "" {
			owner = name
		}
		if aliases == nil {
			if _, seen := seenClasses[owner]; seen {
				continue
			}
			seenClasses[owner] = struct{}{}
		} else if previous, exists := aliases[owner]; exists {
			if !sameMap(previous, class.StaticFields) {
				return nil, false
			}
			continue
		} else {
			aliases[owner] = class.StaticFields
		}
		if class.StaticFields != nil {
			found = append(found, classRoot{owner, class.StaticFields})
		}
	}
	slices.SortFunc(found, func(a, b classRoot) int { return strings.Compare(a.owner, b.owner) })
	roots := make([]map[string]Field, len(found))
	for i := range found {
		roots[i] = found[i].fields
	}
	// Keep ordinary project sizes reusable without retaining arbitrarily large maps.
	if aliases == nil && len(seenClasses) <= 4096 {
		clear(seenClasses)
		heapStaticRootOwnersPool.Put(seenClasses)
	}
	return roots, true
}

// noteClassStaticRootsWrite keeps the cached heap roots in step with a class
// write that changes which StaticFields map an owner contributes. The first
// static write of a class gives this VM a map of its own. A test does that for
// each class it initializes, so the new map takes the place of the old one and
// the list is not collected again from every class of the project.
func (vm *VM) noteClassStaticRootsWrite(previous Class, existed bool, next Class) {
	if !vm.heapStaticRootsOK {
		return
	}
	if existed && previous.PlatformType == next.PlatformType && previous.Name == next.Name && previous.Namespace == next.Namespace {
		if sameMap(previous.StaticFields, next.StaticFields) {
			return
		}
		if previous.lazy == nil && next.lazy == nil && vm.replaceHeapStaticRoot(previous.StaticFields, next.StaticFields) {
			return
		}
	}
	vm.heapStaticRootsOK = false
	vm.heapStaticRoots, vm.heapStaticRootsOwned = nil, false
}

// replaceHeapStaticRoot exchanges one StaticFields map in the cached roots. It
// returns false when the list holds neither map.
func (vm *VM) replaceHeapStaticRoot(previous, next map[string]Field) bool {
	if previous == nil || next == nil {
		return false
	}
	at, from, to := -1, heapFieldsAddr(previous), heapFieldsAddr(next)
	for i, fields := range vm.heapStaticRoots {
		switch heapFieldsAddr(fields) {
		case to:
			return true // Another alias of the class was stored first.
		case from:
			at = i
		}
	}
	if at < 0 {
		return false
	}
	if !vm.heapStaticRootsOwned {
		// The list can belong to the frozen generation or to another clone.
		vm.heapStaticRoots, vm.heapStaticRootsOwned = slices.Clone(vm.heapStaticRoots), true
	}
	vm.heapStaticRoots[at] = next
	vm.staleStaticHeap()
	return true
}

// staleStaticHeap says that a static field changed since the last check. The
// writers that know what changed enter it in the list and set
// heapStaticListKept; after any other write the list is built again.
func (vm *VM) staleStaticHeap() { vm.heapStaticFlatOK, vm.heapStaticListKept = false, false }

// staticHeapListed reports that the list of static fields is up to date, though
// a check may still have to look at the statics again.
func (vm *VM) staticHeapListed() bool { return vm.heapStaticFlatOK || vm.heapStaticListKept }

// staticHeapFieldsListed reports that fields is the StaticFields map of exactly
// one class in the roots.
func (vm *VM) staticHeapFieldsListed(fields map[string]Field) bool {
	if !vm.heapStaticRootsOK || vm.heapStaticRootsLen != len(vm.Classes) {
		return false
	}
	listed, addr := 0, heapFieldsAddr(fields)
	for _, root := range vm.heapStaticRoots {
		if heapFieldsAddr(root) == addr {
			listed++
		}
	}
	return listed == 1
}

// moveStaticHeapFields enters a class's first static write in this VM, which
// gave it a copy of its StaticFields map. Copied collections and records have
// new identities, so the bound prices them. It returns false when the copy
// differs from what the list holds.
func (vm *VM) moveStaticHeapFields(from, to map[string]Field) bool {
	if len(from) != len(to) || !vm.staticHeapFieldsListed(to) {
		return false
	}
	for name, field := range to {
		original := from[name]
		if field.Static != original.Static || field.Value.Kind != original.Value.Kind {
			return false
		}
		if !field.Static || heapContainerKind(field.Value.Kind) {
			continue
		}
		if approxValueSizeSeen(field.Value, nil) != approxValueSizeSeen(original.Value, nil) ||
			heapLongString(field.Value) && heapStringKeyOf(field.Value.Text) != heapStringKeyOf(original.Value.Text) {
			return false
		}
	}
	addr := heapFieldsAddr(from)
	for i := range vm.heapStaticContainers {
		if ref := &vm.heapStaticContainers[i]; heapFieldsAddr(ref.fields) == addr {
			ref.fields = to
			vm.heapBoundStatic(to[ref.name].Value)
		}
	}
	return true
}

// relistStaticHeapField enters a write to one static field. It returns false
// when the list does not hold what the field had.
func (vm *VM) relistStaticHeapField(fields map[string]Field, name string, previous, next Value) bool {
	if !vm.staticHeapFieldsListed(fields) {
		return false
	}
	if heapLongString(previous) {
		at := slices.IndexFunc(vm.heapStaticLongs, func(text string) bool { return heapStringKeyOf(text) == heapStringKeyOf(previous.Text) })
		if at < 0 {
			return false
		}
		vm.heapStaticLongs = slices.Delete(vm.heapStaticLongs, at, at+1)
		vm.heapStaticLongSig.remove(previous.Text)
	}
	if heapLongString(next) {
		vm.heapStaticLongs = append(vm.heapStaticLongs, next.Text)
		vm.heapStaticLongSig.add(next.Text)
	}
	was, is := heapContainerKind(previous.Kind), heapContainerKind(next.Kind)
	switch {
	case !was && is:
		vm.heapStaticContainers = append(vm.heapStaticContainers, heapStaticContainerRef{fields: fields, name: name})
	case was && !is:
		addr := heapFieldsAddr(fields)
		at := slices.IndexFunc(vm.heapStaticContainers, func(ref heapStaticContainerRef) bool {
			return ref.name == name && heapFieldsAddr(ref.fields) == addr
		})
		if at < 0 {
			return false
		}
		vm.heapStaticContainers = slices.Delete(vm.heapStaticContainers, at, at+1)
	}
	if !was {
		vm.heapStaticScalarTotal -= approxValueSizeSeen(previous, nil)
	}
	if is {
		vm.heapBoundStatic(next)
	} else {
		vm.heapStaticScalarTotal += approxValueSizeSeen(next, nil)
	}
	return true
}

type statementTraceOp struct {
	name string
	arg  any
}

// Cache the trace name and boxed string for the fixed set of IR operations.
// Each event still owns its argument map.
var statementTraceOps = func() map[ir.Op]statementTraceOp {
	ops := [...]ir.Op{
		ir.OpDeclare, ir.OpAssign, ir.OpExpr, ir.OpReturn, ir.OpBlock,
		ir.OpDeclGroup, ir.OpIf, ir.OpWhile, ir.OpDoWhile, ir.OpFor,
		ir.OpForEach, ir.OpBreak, ir.OpContinue, ir.OpThrow, ir.OpTry,
		ir.OpSwitch, ir.OpRunAs, ir.OpDML,
	}
	metadata := make(map[ir.Op]statementTraceOp, len(ops))
	for _, op := range ops {
		metadata[op] = statementTraceOp{name: "apex.statement." + string(op), arg: string(op)}
	}
	return metadata
}()

func statementTraceEvent(seq int, inst ir.Instruction, source string) trace.Event {
	op, ok := statementTraceOps[inst.Op]
	if !ok {
		op = statementTraceOp{name: "apex.statement." + string(inst.Op), arg: string(inst.Op)}
	}
	args := map[string]any{
		"op":           op.arg,
		"sourceOffset": inst.Pos,
	}
	if source != "" {
		line, column := sourceLineColumn(source, inst.Pos)
		args["line"] = line
		args["column"] = column
	}
	if inst.Name != "" {
		args["name"] = inst.Name
	}
	if inst.Type != "" {
		args["type"] = inst.Type
	}
	return trace.Instant(op.name, "apex.statement", int64(seq), args)
}

func appendTrace(result *Result, name, category string, args map[string]any) {
	if result == nil || !result.traceEnabled {
		return
	}
	appendResultTrace(result, trace.Instant(name, category, int64(len(result.Trace)), args))
}

func traceIsEnabled(result *Result) bool {
	return result != nil && result.traceEnabled
}

func appendTraceLazy(result *Result, name, category string, args func() map[string]any) {
	if !traceIsEnabled(result) {
		return
	}
	appendTrace(result, name, category, args())
}

func appendDurationTrace(result *Result, name, category string, startSeq int64, durationUS int64, args map[string]any) {
	if result == nil || !result.traceEnabled || durationUS <= 0 {
		return
	}
	appendResultTrace(result, trace.Duration(name, category, startSeq, durationUS, args))
}

func appendDurationTraceLazy(result *Result, name, category string, startSeq int64, durationUS int64, args func() map[string]any) {
	if !traceIsEnabled(result) || durationUS <= 0 {
		return
	}
	appendDurationTrace(result, name, category, startSeq, durationUS, args())
}

func traceSeqLen(result *Result) int {
	if result == nil {
		return 0
	}
	return len(result.Trace)
}

func appendResultTrace(result *Result, event trace.Event) {
	if result == nil || !result.traceEnabled {
		return
	}
	if result.traceOutputLimit > 0 {
		data, err := json.Marshal(event)
		if err != nil || len(data)+1 > result.traceOutputLimit-result.traceOutputBytes {
			result.Trace = append(result.Trace, trace.Instant("apex.trace.truncated", "apex.trace", int64(len(result.Trace)), map[string]any{"reason": "output limit"}))
			result.traceEnabled = false
			return
		}
		result.traceOutputBytes += len(data) + 1
	}
	bound := result.traceBound()
	if len(result.Trace) < bound {
		result.Trace = append(result.Trace, event)
		return
	}
	if len(result.Trace) == bound {
		result.Trace = append(result.Trace, trace.Instant("apex.trace.truncated", "apex.trace", int64(bound), map[string]any{
			"dropped": 0,
			"limit":   bound,
			"notice":  "Glade stopped recording trace events here. glade exec --trace-limit <events> raises the limit.",
		}))
	}
	// The end of a run stays: its limits, and the code units of a Debugonly
	// log, each with the limit block of its scope.
	if event.Category == "apex.log" || event.Category == "apex.limits" {
		result.Trace = append(result.Trace, event)
		return
	}
	last := &result.Trace[bound]
	if last.Args == nil {
		last.Args = make(map[string]any)
	}
	dropped, _ := last.Args["dropped"].(int)
	last.Args["dropped"] = dropped + 1
}

func (result *Result) traceBound() int {
	if result.traceEventLimit > 0 {
		return result.traceEventLimit
	}
	return maxTraceEvents
}

func traceSpanStart(result *Result) (int64, time.Time) {
	return int64(traceSeqLen(result)), time.Now()
}

func traceDurationSince(start time.Time) int64 {
	elapsed := time.Since(start).Microseconds()
	if elapsed <= 0 {
		return 1
	}
	return elapsed
}

func (vm *VM) appendTrace(result *Result, name, category string, args map[string]any) {
	appendTrace(result, name, category, args)
}

func (vm *VM) traceSOQLArgs(queryText, objectName string, rows int) map[string]any {
	args := vm.traceOperationArgs("soql", queryText)
	args[trace.ArgQuery] = queryText
	args[trace.ArgQueryHash] = trace.StableQueryHash(queryText)
	if objectName = strings.TrimSpace(objectName); objectName != "" {
		args[trace.ArgObject] = objectName
	}
	if rows >= 0 {
		args[trace.ArgRows] = rows
	}
	return args
}

func (vm *VM) traceDMLArgs(operation string, records []storage.Record, rows int) map[string]any {
	objects := dmlTraceObjectNames(records)
	detail := strings.TrimSpace(operation + " " + strings.Join(objects, ","))
	args := vm.traceOperationArgs("dml", detail)
	args[trace.ArgOperation] = operation
	if rows < 0 {
		rows = len(records)
	}
	if rows >= 0 {
		args[trace.ArgRows] = rows
	}
	if len(objects) > 0 {
		args[trace.ArgObjects] = objects
	}
	if len(objects) == 1 {
		args[trace.ArgObject] = objects[0]
	}
	return args
}

func (vm *VM) traceMethodArgs(method Method) map[string]any {
	args := map[string]any{
		trace.ArgMethod: triggerDisplayName(method.Name),
		trace.ArgClass:  triggerDisplayName(method.ClassName),
	}
	trace.AddSourceArgs(args, method.File, method.Line, method.Column)
	if namespace := strings.TrimSpace(vm.methodTraceNamespace(method)); namespace != "" {
		args[trace.ArgNamespace] = namespace
	}
	args[trace.ArgOperationID] = trace.StableOperationID(method.File, method.Line, "method", triggerDisplayName(method.Name))
	return args
}

func (vm *VM) traceTriggerArgs(trigger Trigger, rows int) map[string]any {
	args := map[string]any{
		trace.ArgEntryPoint: trigger.Name,
		"trigger":           trigger.Name,
		trace.ArgObject:     trigger.Object,
		"timing":            trigger.Timing,
		trace.ArgOperation:  trigger.Operation,
		trace.ArgRows:       rows,
	}
	trace.AddSourceArgs(args, trigger.File, trigger.Line, trigger.Column)
	if namespace := strings.TrimSpace(trigger.Namespace); namespace != "" {
		args[trace.ArgNamespace] = namespace
	}
	detail := strings.Join([]string{trigger.Object, trigger.Timing, trigger.Operation}, " ")
	args[trace.ArgOperationID] = trace.StableOperationID(trigger.File, trigger.Line, "trigger", detail)
	return args
}

func (vm *VM) traceDescribeArgs(operation string, extras map[string]any) map[string]any {
	args := vm.traceOperationArgs("describe", operation)
	args[trace.ArgOperation] = operation
	for key, value := range extras {
		args[key] = value
	}
	return args
}

func (vm *VM) traceOperationArgs(kind, detail string) map[string]any {
	args := map[string]any{}
	frame := vm.traceSourceFrame()
	trace.AddSourceArgs(args, frame.File, frame.Line, frame.Column)
	if className := strings.TrimSpace(vm.currentClass); className != "" {
		args[trace.ArgClass] = triggerDisplayName(className)
	} else if className := strings.TrimSpace(vm.currentMethod.ClassName); className != "" {
		args[trace.ArgClass] = triggerDisplayName(className)
	}
	if methodName := strings.TrimSpace(vm.currentMethod.Name); methodName != "" {
		args[trace.ArgMethod] = triggerDisplayName(methodName)
	}
	if namespace := strings.TrimSpace(vm.currentExecutionNamespace()); namespace != "" {
		args[trace.ArgNamespace] = namespace
	}
	args[trace.ArgOperationID] = trace.StableOperationID(frame.File, frame.Line, kind, detail)
	return args
}

func (vm *VM) traceSourceFrame() callFrame {
	if vm.hasStatement && (vm.currentStatement.File != "" || vm.currentStatement.Line > 0 || vm.currentStatement.Column > 0) {
		frame := vm.currentStatement
		if frame.File == "" {
			frame.File = vm.currentMethod.File
		}
		if frame.File == "" && frame.Line > 0 {
			frame.File = "anonymous.apex"
		}
		return frame
	}
	if vm.currentMethod.Name != "" {
		return callFrame{File: vm.currentMethod.File, Line: vm.currentMethod.Line, Column: vm.currentMethod.Column}
	}
	return callFrame{}
}

func (vm *VM) methodTraceNamespace(method Method) string {
	if class, ok := vm.lookupClass(method.ClassName); ok && strings.TrimSpace(class.Namespace) != "" {
		return class.Namespace
	}
	return vm.currentExecutionNamespace()
}

func limitTraceArgs(limits Limits) map[string]any {
	return map[string]any{
		"queries":            limits.Queries,
		"queryRows":          limits.QueryRows,
		"dmlStatements":      limits.DMLStatements,
		"dmlRows":            limits.DMLRows,
		"heapSize":           limits.HeapSize,
		"cpuTimeMs":          limits.CPUTimeMS,
		"callouts":           limits.Callouts,
		"asyncJobs":          limits.AsyncJobs,
		"futureCalls":        limits.FutureCalls,
		"queueableJobs":      limits.QueueableJobs,
		"batchJobs":          limits.BatchJobs,
		"scheduledJobs":      limits.ScheduledJobs,
		"emailInvocations":   limits.EmailInvokes,
		"queryLocatorRows":   limits.QueryLocatorRows,
		"runAs":              limits.RunAs,
		"savepointRollbacks": limits.SavepointRollbacks,
	}
}

func childProgram(parent ir.Program, instructions []ir.Instruction) ir.Program {
	return ir.Program{Instructions: instructions, Source: parent.Source}
}

// executeBlockScope runs a bare { } block statement. The locals it declares
// end with it, so a later Contact.Email names the field token again instead
// of a block-local contact (native H2S1/H2S2 at API 62.0 and 67.0, both
// routes). A name that was bound before the block gets that binding back.
// source syntax and version rules F03/F04 also capture if-block shadowing and restoration at API62/68.
// Try bodies use the same lexical cleanup for their final-local bindings.
func (vm *VM) executeBlockScope(program ir.Program, inst ir.Instruction, result *Result) (execOutcome, error) {
	return vm.executeBlockScopeKeeping(program, inst, result, nil)
}

// executeBlockScopeKeeping is executeBlockScope for a loop body. When kept is
// non-nil, body bindings that did not exist outside the block stay in the
// binding maps after the block and are recorded in kept; the loop removes them
// once it exits. Re-inserting a deleted Globals key allocates a new Value
// (the map stores 312-byte elements indirectly), so this avoids that per
// iteration.
func (vm *VM) executeBlockScopeKeeping(program ir.Program, inst ir.Instruction, result *Result, kept *[]string) (execOutcome, error) {
	declares := false
	for i := range inst.Then {
		if op := inst.Then[i].Op; op == ir.OpDeclare || op == ir.OpDeclGroup {
			declares = true
			break
		}
	}
	if !declares {
		// No local of its own to snapshot or restore.
		if len(vm.bindFrame.slots) != 0 {
			vm.enterBindBlock(inst.Then, func(func(string, bool)) {})
		}
		return vm.executeProgram(childProgram(program, inst.Then), result)
	}
	type outerBinding struct {
		value            Value
		name, typ        string
		existed, hadType bool
		final, hadFinal  bool
		// site is the declaration's Pos. declStart counts earlier runs of a
		// declaration of a name that was already live (anonymous shadowing).
		site, declStart int
	}
	// Most blocks declare only a handful of names. Keep their snapshots in a
	// bounded local buffer, growing only for larger scopes.
	var small [2]outerBinding
	outer := small[:0]
	var large map[string]outerBinding
	var collect func([]ir.Instruction)
	collect = func(instructions []ir.Instruction) {
		for _, child := range instructions {
			switch child.Op {
			case ir.OpDeclare:
				name := child.Name
				if name == "" {
					continue
				}
				seen, useMap := false, large != nil
				if !useMap {
					for i := range outer {
						if outer[i].name == name {
							seen = true
							break
						}
						if strings.EqualFold(outer[i].name, name) {
							useMap = true
						}
					}
					useMap = useMap || (!seen && len(outer) == len(small))
					if useMap {
						large = make(map[string]outerBinding)
						for _, binding := range outer {
							large[binding.name] = binding
						}
					}
				}
				if useMap {
					_, seen = large[name]
				}
				if !seen {
					value, existed := vm.Globals[name]
					typ, hadType := vm.VarTypes[name]
					final, hadFinal := vm.finalLocals[name]
					if kept != nil && slices.Contains(*kept, name) {
						value, existed, typ, hadType, final, hadFinal = Value{}, false, "", false, false, false
					}
					binding := outerBinding{name: name, value: value, typ: typ, existed: existed, hadType: hadType, final: final, hadFinal: hadFinal, site: child.Pos}
					if existed {
						vm.hideTriggerVariable(name, value)
						binding.declStart = vm.bindFrame.watchDecl(name)
					}
					if useMap {
						large[name] = binding
					} else {
						outer = append(outer, binding)
					}
				}
			case ir.OpDeclGroup:
				collect(child.Then)
			}
		}
	}
	collect(inst.Then)
	if len(vm.bindFrame.slots) != 0 {
		vm.enterBindBlock(inst.Then, func(visit func(string, bool)) {
			if large != nil {
				for name, binding := range large {
					visit(name, binding.existed)
				}
				return
			}
			for _, binding := range outer {
				visit(binding.name, binding.existed)
			}
		})
	}
	completed := false
	keepsDeparted := vm.keepsDepartedLocals(vm.currentSource)
	relay := vm.limits.heapSampleCount != 0 && !keepsDeparted && inst.Op == ir.OpIf && vm.keepsRelayText()
	defer func() {
		restore := func(name string, binding outerBinding) {
			// A String local of a block that ended stays visible to dynamic
			// SOQL (see soql_bind_scope.go) without staying in lexical lookup.
			// A name that was already live counts only if this block's own
			// declaration ran.
			if value, ok := vm.Globals[name]; ok {
				isString := isStringBindType(vm.VarTypes[name])
				if isString && (!binding.existed || vm.bindFrame.declaredSince(name, binding.declStart)) {
					vm.rememberDepartedString(name, binding.site, value)
				}
				// The other dynamic routes keep the earlier rule: completed
				// if-blocks and for bodies only.
				closedStringLoop := inst.Op == ir.OpFor && isString
				if completed && (inst.Op == ir.OpIf || closedStringLoop) && !binding.existed {
					vm.rememberClosedSOQLLocal(name, vm.VarTypes[name], value)
				}
			}
			if (keepsDeparted || relay && completed) && (!binding.existed || vm.bindFrame.declaredSince(name, binding.declStart)) {
				if value, ok := vm.Globals[name]; ok && (keepsDeparted || value.Kind == ValueString && !heapIDHandle(value)) {
					vm.keepDeparted(binding.site, name, value, 0)
				}
			}
			if completed && !binding.existed {
				if value, ok := vm.Globals[name]; ok && value.Kind == ValueInt && strings.EqualFold(canonicalRuntimePlatformType(vm.VarTypes[name]), "Integer") {
					vm.rememberClosedSOQLInteger(name, value)
				}
			}
			if kept != nil && !binding.existed && !binding.hadType && !binding.hadFinal {
				if !slices.Contains(*kept, name) {
					*kept = append(*kept, name)
				}
				return
			}
			if binding.existed {
				vm.Globals[name] = vm.shownTriggerVariable(name, binding.value)
			} else {
				delete(vm.Globals, name)
			}
			if binding.hadType {
				vm.VarTypes[name] = binding.typ
			} else {
				delete(vm.VarTypes, name)
			}
			if binding.hadFinal {
				vm.finalLocals[name] = binding.final
			} else {
				delete(vm.finalLocals, name)
			}
			vm.showRespelledVariable(name)
		}
		if large != nil {
			for name, binding := range large {
				restore(name, binding)
			}
		} else {
			for _, binding := range outer {
				restore(binding.name, binding)
			}
		}
	}()
	out, err := vm.executeProgram(childProgram(program, inst.Then), result)
	completed = err == nil && out.signal == signalNone
	return out, err
}

// sourceLineTable holds the newline offsets of one program source so that
// line and column lookups are a binary search instead of a scan from the
// start of the source, which setCurrentStatement otherwise repeats for every
// executed instruction.
type sourceLineTable struct {
	source   string
	newlines []int
}

func newSourceLineTable(source string) *sourceLineTable {
	table := &sourceLineTable{source: source}
	if count := strings.Count(source, "\n"); count != 0 {
		table.newlines = make([]int, 0, count)
	}
	for i := 0; i < len(source); i++ {
		if source[i] == '\n' {
			table.newlines = append(table.newlines, i)
		}
	}
	return table
}

// lineColumn matches sourceLineColumn: the line is one more than the number of
// newlines before offset, and the column counts bytes since the last of them.
func (t *sourceLineTable) lineColumn(offset int) (int, int) {
	if offset < 0 {
		offset = 0
	}
	if offset > len(t.source) {
		offset = len(t.source)
	}
	before := sort.SearchInts(t.newlines, offset)
	if before == 0 {
		return 1, offset + 1
	}
	return before + 1, offset - t.newlines[before-1]
}

// sourceLineColumnCached is sourceLineColumn through a per-VM table of the
// sources this VM has executed. Entries are keyed by source length and
// compared by content; a repeated source compares by pointer first.
func (vm *VM) sourceLineColumnCached(source string, offset int) (int, int) {
	if strings.IndexByte(source, '\n') < 0 {
		// A single-line source needs no table: every offset is on line one.
		if offset < 0 {
			offset = 0
		}
		if offset > len(source) {
			offset = len(source)
		}
		return 1, offset + 1
	}
	for _, table := range vm.sourceLineTables[len(source)] {
		if table.source == source {
			return table.lineColumn(offset)
		}
	}
	table := newSourceLineTable(source)
	if vm.sourceLineTables == nil {
		vm.sourceLineTables = make(map[int][]*sourceLineTable)
	}
	vm.sourceLineTables[len(source)] = append(vm.sourceLineTables[len(source)], table)
	return table.lineColumn(offset)
}

func sourceLineColumn(source string, offset int) (int, int) {
	if offset < 0 {
		offset = 0
	}
	if offset > len(source) {
		offset = len(source)
	}
	line, column := 1, 1
	for i := 0; i < offset; i++ {
		if source[i] == '\n' {
			line++
			column = 1
			continue
		}
		column++
	}
	return line, column
}

func (vm *VM) setCurrentStatement(inst ir.Instruction, source string) {
	if source == "" {
		vm.hasStatement = false
		return
	}
	line, column := vm.currentMethod.sourcePosition(vm.sourceLineColumnCached(source, inst.Pos))
	symbol := string(inst.Op)
	file := ""
	triggerMethod := vm.currentMethod.isTriggerLocal()
	if vm.currentMethod.Name != "" {
		symbol = vm.cachedApexMethodFrameSymbol(vm.currentMethod)
		file = vm.currentMethod.File
	}
	vm.currentStatement = callFrame{Symbol: symbol, File: file, Line: line, Column: column, trimmedLines: vm.currentMethod.Program.TrimmedLines, statement: true, triggerMethod: triggerMethod, triggerType: vm.inTriggerType()}
	vm.currentSource = source
	vm.hasStatement = true
	if vm.coverage != nil {
		vm.coverStatement(line, column)
	}
}

// cachedApexMethodFrameSymbol memoizes apexMethodFrameSymbol per method and
// execution namespace. The uncached form folds and concatenates class names
// on every executed instruction. The class registry it reads through
// lookupClass follows classLookupGeneration, which a freeze advances without
// the access-cache reset, so the generation is part of the key.
func (vm *VM) cachedApexMethodFrameSymbol(method Method) string {
	if method.isTriggerLocal() {
		return triggerDisplayName(method.ClassName) // A class may have the name of the trigger.
	}
	key := frameSymbolKey{MethodName: method.Name, MethodClassName: method.ClassName, ExecutionNamespace: vm.currentExecutionNamespace(), Generation: vm.classLookupGeneration}
	if vm.Org != nil {
		key.OrgNamespace = vm.Org.Namespace
	}
	if vm.frameSymbolFirstValid && vm.frameSymbolFirstKey == key {
		return vm.frameSymbolFirstValue
	}
	if cached, ok := vm.frameSymbolCache[key]; ok {
		return cached
	}
	symbol := triggerDisplayName(vm.apexMethodFrameSymbol(method))
	if !vm.frameSymbolFirstValid {
		vm.frameSymbolFirstKey = key
		vm.frameSymbolFirstValue = symbol
		vm.frameSymbolFirstValid = true
		return symbol
	}
	if vm.frameSymbolCache == nil {
		vm.frameSymbolCache = make(map[frameSymbolKey]string)
	}
	vm.frameSymbolCache[key] = symbol
	return symbol
}

func (vm *VM) apexMethodFrameSymbol(method Method) string {
	if method.isTriggerLocal() {
		// Native names the trigger, not the method.
		// NATIVE caughtDeep, uncaught internal/apextest/testdata/conformance/trigger-methods/org.tsv istest 50.0, 62.0, 67.0, 68.0
		return triggerDisplayName(method.ClassName)
	}
	symbol := strings.TrimSpace(method.Name)
	className := strings.TrimSpace(method.ClassName)
	if className == "" {
		className = classNameFromMethod(symbol)
	}
	if !strings.Contains(className, ".") {
		if namespace := strings.TrimSpace(vm.currentExecutionNamespace()); namespace != "" {
			if class, ok := vm.lookupClassInNamespace(namespace, className); ok {
				className = class.runtimeName()
			} else if class, ok := vm.lookupClass(namespace + "." + className); ok {
				className = class.runtimeName()
			}
		} else if vm.Org != nil && strings.TrimSpace(vm.Org.Namespace) != "" {
			namespace := strings.TrimSpace(vm.Org.Namespace)
			if class, ok := vm.lookupClassInNamespace(namespace, className); ok {
				className = class.runtimeName()
			} else if class, ok := vm.lookupClass(namespace + "." + className); ok {
				className = class.runtimeName()
			}
		}
	}
	if symbol == "" || className == "" {
		return symbol
	}
	class, ok := vm.lookupClass(className)
	if !ok {
		return symbol
	}
	token := vm.classTypeToken(class)
	if token == "" || strings.EqualFold(token, className) {
		return symbol
	}
	lowerSymbol := strings.ToLower(symbol)
	lowerToken := strings.ToLower(token)
	if lowerSymbol == lowerToken || strings.HasPrefix(lowerSymbol, lowerToken+".") {
		return symbol
	}
	lowerClass := strings.ToLower(className)
	if lowerSymbol == lowerClass {
		return token
	}
	if strings.HasPrefix(lowerSymbol, lowerClass+".") {
		return token + symbol[len(className):]
	}
	shortClass := shortTypeName(className)
	lowerShortClass := strings.ToLower(shortClass)
	if shortClass != "" && !strings.EqualFold(shortClass, className) {
		if lowerSymbol == lowerShortClass {
			return token
		}
		if strings.HasPrefix(lowerSymbol, lowerShortClass+".") {
			return token + symbol[len(shortClass):]
		}
	}
	return symbol
}

func (vm *VM) executeWhile(source string, inst ir.Instruction, result *Result) (execOutcome, error) {
	vm.enterHeapLoop()
	defer vm.leaveHeapLoop()
	for {
		if err := vm.ctx.Err(); err != nil {
			return execOutcome{}, err
		}
		vm.work.loopIterations++
		if err := vm.incrementCPUBudget(1); err != nil {
			return execOutcome{}, err
		}
		condition, err := vm.evalHeapNeutral(inst.Expr, result)
		if err != nil {
			return execOutcome{}, err
		}
		conditionValue, err := apexConditionBool(condition, "while condition")
		if err != nil {
			return execOutcome{}, err
		}
		if !conditionValue {
			return execOutcome{}, nil
		}
		// The body is its own scope: its locals end with each pass.
		out, err := vm.executeBlockScope(ir.Program{Source: source}, inst, result)
		if err != nil {
			return execOutcome{}, err
		}
		switch out.signal {
		case signalNone:
		case signalContinue:
			continue
		case signalBreak:
			return execOutcome{}, nil
		default:
			return out, nil
		}
	}
}

func (vm *VM) executeDoWhile(source string, inst ir.Instruction, result *Result) (execOutcome, error) {
	for iteration := 0; ; iteration++ {
		if err := vm.chargeLoopIteration("do/while", iteration); err != nil {
			return execOutcome{}, err
		}
		out, err := vm.executeBlockScope(ir.Program{Source: source}, inst, result)
		if err != nil {
			return execOutcome{}, err
		}
		switch out.signal {
		case signalNone, signalContinue:
		case signalBreak:
			return execOutcome{}, nil
		default:
			return out, nil
		}
		condition, err := vm.evalHeapNeutral(inst.Expr, result)
		if err != nil {
			return execOutcome{}, err
		}
		conditionValue, err := apexConditionBool(condition, "do/while condition")
		if err != nil {
			return execOutcome{}, err
		}
		if !conditionValue {
			return execOutcome{}, nil
		}
	}
}

func (vm *VM) executeFor(source string, inst ir.Instruction, result *Result) (execOutcome, error) {
	vm.enterHeapLoop()
	defer vm.leaveHeapLoop()
	inits := inst.Inits
	legacyInit := len(inits) == 0 && inst.Init != nil
	if legacyInit {
		inits = []ir.Instruction{*inst.Init}
	}
	// Only declarations introduce loop-local bindings. Assignment initializers
	// must keep changes to their existing outer variables after the loop exits.
	for i := range inits {
		initializer := &inits[i]
		if legacyInit {
			initializer = inst.Init
		}
		if initializer.Op != ir.OpDeclare {
			continue
		}
		name, site := initializer.Name, initializer.Pos
		previous, existed := vm.Globals[name]
		previousType, hadType := vm.VarTypes[name]
		declStart := 0
		if existed {
			vm.hideTriggerVariable(name, previous)
			declStart = vm.bindFrame.watchDecl(name)
		}
		retainInteger := strings.EqualFold(canonicalRuntimePlatformType(initializer.Type), "Integer") &&
			vm.samplesDepartedForIntegers()
		if retainInteger {
			// The declaration is live again. A sample inside the loop will
			// charge its current value through the regular locals walk.
			delete(vm.heapLoops.integers, initializer)
		}
		defer func() {
			value, declared := vm.Globals[name]
			declared = declared && (!existed || vm.bindFrame.declaredSince(name, declStart))
			if retainInteger && declared && value.Kind == ValueInt {
				if vm.heapLoops.integers == nil {
					vm.heapLoops.integers = make(map[*ir.Instruction]struct{})
				}
				vm.heapLoops.integers[initializer] = struct{}{}
			} else if declared && vm.keepsDepartedLocals(vm.currentSource) {
				vm.keepDeparted(site, name, value, 0)
			}
			// The loop variable of a finished for statement still binds in
			// dynamic SOQL (see soql_bind_scope.go).
			if declared && isStringBindType(vm.VarTypes[name]) {
				vm.rememberDepartedString(name, site, value)
			}
			if existed {
				vm.Globals[name] = vm.shownTriggerVariable(name, previous)
			} else {
				delete(vm.Globals, name)
			}
			if hadType {
				vm.VarTypes[name] = previousType
			} else {
				delete(vm.VarTypes, name)
			}
			vm.showRespelledVariable(name)
		}()
	}
	if len(inits) > 0 {
		out, err := vm.executeProgram(ir.Program{Instructions: inits, Source: source}, result)
		if err != nil || out.signal != signalNone {
			return out, err
		}
	}
	// Anonymous code has no fields or trigger globals a stale body binding
	// could shadow in the loop condition or update, so body locals can stay
	// bound between iterations and be removed once when the loop exits.
	var kept *[]string
	if vm.currentClass == "" && !vm.currentTrigger && vm.forBodyBindingsReusable(inst) && !vm.keepsDepartedLocals(vm.currentSource) {
		kept = new([]string)
		defer func() {
			for _, name := range *kept {
				delete(vm.Globals, name)
				delete(vm.VarTypes, name)
				delete(vm.finalLocals, name)
			}
		}()
	}
	for iteration := 0; ; iteration++ {
		if err := vm.chargeLoopIteration("for", iteration); err != nil {
			return execOutcome{}, err
		}
		condition, err := vm.evalHeapNeutral(inst.Expr, result)
		if err != nil {
			return execOutcome{}, err
		}
		conditionValue, err := apexConditionBool(condition, "for condition")
		if err != nil {
			return execOutcome{}, err
		}
		if !conditionValue {
			return execOutcome{}, nil
		}
		out, err := vm.executeBlockScopeKeeping(ir.Program{Source: source}, inst, result, kept)
		if err != nil {
			return execOutcome{}, err
		}
		switch out.signal {
		case signalNone, signalContinue:
		case signalBreak:
			return execOutcome{}, nil
		default:
			return out, nil
		}
		updates := inst.Updates
		if len(updates) == 0 && inst.Update != nil {
			updates = []ir.Instruction{*inst.Update}
		}
		if len(updates) > 0 {
			out, err := vm.executeProgram(ir.Program{Instructions: updates, Source: source}, result)
			if err != nil || out.signal == signalReturn || out.signal == signalThrow {
				return out, err
			}
		}
	}
}

type collectionTraversalKey struct {
	kind ValueKind
	ref  uint64
}

func (vm *VM) beginCollectionTraversal(collection Value, enhanced ...bool) func() {
	if collection.Ref == 0 || (collection.Kind != ValueList && collection.Kind != ValueSet) {
		return func() {}
	}
	key := collectionTraversalKey{kind: collection.Kind, ref: collection.Ref}
	if vm.activeCollectionTraversals == nil {
		vm.activeCollectionTraversals = make(map[collectionTraversalKey]int)
	}
	vm.activeCollectionTraversals[key]++
	forEach := len(enhanced) > 0 && enhanced[0]
	if forEach {
		if vm.enhancedCollectionTraversals == nil {
			vm.enhancedCollectionTraversals = make(map[collectionTraversalKey]int)
		}
		vm.enhancedCollectionTraversals[key]++
	}
	return func() {
		if forEach {
			vm.enhancedCollectionTraversals[key]--
			if vm.enhancedCollectionTraversals[key] == 0 {
				delete(vm.enhancedCollectionTraversals, key)
			}
		}
		if vm.activeCollectionTraversals[key] <= 1 {
			delete(vm.activeCollectionTraversals, key)
			delete(vm.collectionTraversalMutationEpochs, key.ref)
		} else {
			vm.activeCollectionTraversals[key]--
		}
	}
}

// Only observed scalar add/remove and List.clear paths defer failure until
// enhanced traversal continues. Uncaptured iterator mutation paths keep their
// existing locks.
func (vm *VM) allowsEnhancedCollectionMutation(collection Value) bool {
	key := collectionTraversalKey{kind: collection.Kind, ref: collection.Ref}
	return collection.Ref != 0 && vm.enhancedCollectionTraversals[key] > 0 &&
		vm.enhancedCollectionTraversals[key] == vm.activeCollectionTraversals[key]
}

func (vm *VM) noteCollectionTraversalMutation(collection Value) {
	key := collectionTraversalKey{kind: collection.Kind, ref: collection.Ref}
	if collection.Ref == 0 || vm.activeCollectionTraversals[key] == 0 {
		return
	}
	if vm.collectionTraversalMutationEpochs == nil {
		vm.collectionTraversalMutationEpochs = make(map[uint64]uint64)
	}
	vm.collectionTraversalMutationEpochs[collection.Ref]++
}

func (vm *VM) collectionTraversalMutationError(collection Value, epoch uint64) error {
	if (collection.Kind == ValueList || collection.Kind == ValueSet) && vm.collectionTraversalMutationEpochs[collection.Ref] != epoch {
		// The native traversal failure bypasses Apex catch clauses.
		return &RuntimeError{Type: "System.FinalException", Message: "Cannot modify a collection while it is being iterated."}
	}
	return nil
}

func (vm *VM) rejectActiveCollectionAdd(collection Value) error {
	key := collectionTraversalKey{kind: collection.Kind, ref: collection.Ref}
	if collection.Ref != 0 && vm.activeCollectionTraversals[key] > 0 {
		// A test result shows this message as it is, an uncaught anonymous
		// error too (R231; one_collection_many_holders HolIteratorLiveT).
		return &RuntimeError{Message: "System.FinalException: Cannot modify a collection while it is being iterated.", testResultMessageOnly: true}
	}
	return nil
}

// The legacy traversal accepts a scalar add to a singleton String set or
// removal of the current member of a two-element set. Observe the mutation at
// dispatch so other statements in the loop have no bearing on that decision.
type legacySetTraversal struct {
	parent  *legacySetTraversal
	ref     uint64
	epoch   uint64
	add     bool
	current *Value
}

func (vm *VM) beginLegacySetTraversal(inst ir.Instruction, iterable Value, epoch uint64) *legacySetTraversal {
	if iterable.Kind != ValueSet {
		return nil
	}
	if vm.currentMethod.ClassName == "" && !vm.currentMethod.isTrigger &&
		(vm.testContext == nil || !unnamedTestSetMutation(inst)) {
		return nil
	}
	api, ok := apexversion.Major(vm.currentMethod.APIVersion)
	if !ok || api < 49 || api >= 62 {
		return nil
	}
	element, typed := collectionElementType(iterable.Type)
	if !typed || !strings.EqualFold(inst.Type, element) {
		return nil
	}
	savedTest := vm.testContext != nil && vm.currentMethod.ClassName != "" && !vm.currentMethod.isTrigger &&
		!vm.testContext.Draining && vm.currentAsyncKind == ""
	stringSet := strings.EqualFold(element, "String")
	add := len(iterable.Coll.GetSet()) == 1
	switch len(iterable.Coll.GetSet()) {
	case 1:
		if api < 50 || !stringSet || iterable.Coll.GetSet()[0].Kind != ValueString || iterable.mapKeySetSource != nil {
			return nil
		}
	case 2:
		stringRemoval := api >= 50 && stringSet
		savedRemoval := savedTest && iterable.mapKeySetSource == nil && (stringSet || isSObjectFieldTokenType(element))
		integerRemoval := savedTest && api >= 50 && strings.EqualFold(element, "Integer")
		if !stringRemoval && !savedRemoval && !integerRemoval {
			return nil
		}
	default:
		return nil
	}
	traversal := &legacySetTraversal{parent: vm.legacySetTraversal, ref: iterable.Ref, epoch: epoch, add: add}
	vm.legacySetTraversal = traversal
	return traversal
}

// An anonymous program can also execute with a test context but without a
// defining method. Keep its existing direct-call behavior.
func unnamedTestSetMutation(loop ir.Instruction) bool {
	if loop.Expr.Kind != ir.ExprVariable || strings.Contains(loop.Expr.Name, ".") ||
		len(loop.Then) != 1 || loop.Then[0].Op != ir.OpExpr {
		return false
	}
	call := loop.Then[0].Expr
	receiver, method, ok := heapCallReceiver(call)
	if !ok || !strings.EqualFold(receiver, loop.Expr.Name) || len(call.Args) != 1 {
		return false
	}
	arg := call.Args[0]
	switch strings.ToLower(method) {
	case "add":
		return arg.Kind == ir.ExprLiteral && strings.HasPrefix(arg.Value, "'")
	case "remove":
		return arg.Kind == ir.ExprVariable && strings.EqualFold(arg.Name, loop.Name)
	}
	return false
}

func (vm *VM) noteSetTraversalMutation(collection Value, method string, member *Value) {
	vm.noteCollectionTraversalMutation(collection)
	for traversal := vm.legacySetTraversal; traversal != nil; traversal = traversal.parent {
		if traversal.ref != collection.Ref || traversal.add != (method == "add") {
			continue
		}
		if traversal.add && member.Kind != ValueString {
			continue
		}
		if !traversal.add && (traversal.current == nil || !traversal.current.Equal(*member)) {
			continue
		}
		// Never acknowledge an earlier mutation this traversal did not allow.
		if vm.collectionTraversalMutationEpochs[collection.Ref] == traversal.epoch+1 {
			traversal.epoch++
		}
	}
}

func (vm *VM) executeForEach(source string, inst ir.Instruction, result *Result) (execOutcome, error) {
	vm.enterHeapLoop()
	defer vm.leaveHeapLoop()
	// The SOQL for-loop iterable has its own grouping exception route.
	ordered := vm.OrderedGroupFields
	vm.OrderedGroupFields = false
	unbound := vm.api68ChildLookupUnbound
	vm.api68ChildLookupUnbound = inlineSOQLWithoutBinds(inst.Expr)
	iterable, err := vm.evalHeapNeutralCollection(inst.Expr, inst.Type, result)
	vm.api68ChildLookupUnbound = unbound
	vm.OrderedGroupFields = ordered
	if err != nil {
		if inlineErr := vm.inlineSOQLForLoopChildLookupError(inst.Expr, err); inlineErr != nil {
			return execOutcome{}, inlineErr
		}
		return execOutcome{}, vm.staticSOQLForLoopBindDenial(inst.Expr, dynamicSOQLForLoopError(inst.Expr, err))
	}
	// The query of the loop is the last one its expression runs.
	// NATIVE soql_child_depth_routes/org.tsv aForDyn, aForStat*, tAll anonymous and istest 61.0-68.0
	if vm.lastQueryChildDepth > 1 && (inst.Expr.Kind == ir.ExprSOQL || databaseQueryCall(inst.Expr)) {
		return execOutcome{}, childQueryDepthError()
	}
	if iterable.Kind == ValueObject {
		return vm.executeObjectForEach(source, inst, result, iterable)
	}
	iterable = iterable.currentMapKeySet()
	values := iterable.Coll.GetList()
	if iterable.Kind == ValueSet {
		values = iterable.Coll.GetSet()
	}
	if iterable.Kind == ValueNull {
		if children, ok := vm.emptyChildRelationshipForEach(inst.Expr); ok {
			iterable = children
			values = iterable.Coll.GetList()
		} else {
			return execOutcome{}, newNullDereferenceError("enhanced for over null collection" + forEachExprContext(inst.Expr))
		}
	}
	if iterable.Kind != ValueList && iterable.Kind != ValueSet {
		return execOutcome{}, fmt.Errorf("enhanced for requires List or Set, got %s", iterable.Kind)
	}
	releaseTraversal := vm.beginCollectionTraversal(iterable, true)
	defer releaseTraversal()
	removalEpoch := vm.collectionTraversalMutationEpochs[iterable.Ref]
	expectedEpoch := &removalEpoch
	legacy := vm.beginLegacySetTraversal(inst, iterable, removalEpoch)
	if legacy != nil {
		expectedEpoch = &legacy.epoch
		defer func() { vm.legacySetTraversal = legacy.parent }()
	}
	chunked := vm.shouldChunkEnhancedForList(inst.Type, iterable)
	var pageRows []Value
	if vm.heapMaySample && (inst.Expr.Kind == ir.ExprSOQL || databaseQueryCall(inst.Expr)) {
		if finish := vm.sampleQueryLoop(inst, values, chunked, &pageRows); finish != nil {
			defer finish()
		}
	}
	if chunked {
		if len(values) == 0 && inst.Expr.Kind == ir.ExprSOQL {
			// SF191: a SOQL list-loop enters once with an empty batch.
			values = []Value{typedList(inst.Type)}
		} else {
			values = chunkValuesForEnhancedFor(inst.Type, values, 200)
		}
	}
	vm.hideRespelledVariable(inst.Name)
	defer vm.showRespelledVariable(inst.Name)
	_, existed := vm.Globals[inst.Name]
	previous := vm.Globals[inst.Name]
	previousType, hadType := vm.VarTypes[inst.Name]
	if existed {
		vm.hideTriggerVariable(inst.Name, previous)
	}
	iterated := false
	defer func() {
		delete(vm.heapCheck.loopVars, inst.Name)
		// After the loop a String loop variable binds in dynamic SOQL as
		// null (see soql_bind_scope.go).
		if iterated && isStringBindType(inst.Type) {
			vm.rememberDepartedString(inst.Name, inst.Pos, Null)
		} else if !iterated && !existed {
			// A loop that never ran still leaves its variable bindable, as
			// null and of any type (dynamic_bind_scope_paths D23, E10-E12).
			vm.rememberEndedBindValue(inst.Name, inst.Pos, Null)
		}
		if existed {
			vm.Globals[inst.Name] = vm.shownTriggerVariable(inst.Name, previous)
		} else {
			delete(vm.Globals, inst.Name)
		}
		if hadType {
			vm.VarTypes[inst.Name] = previousType
		} else {
			delete(vm.VarTypes, inst.Name)
		}
	}()
	recordLoop := vm.startHeapRecordLoop(inst, iterable)
	vm.heapCheck.recordLoop = recordLoop
	defer func() { vm.heapCheck.recordLoop = nil }()
	member := collectionMemberType(iterable.Kind, collectionViewType(iterable))
	for iteration, value := range values {
		if pageRows != nil && iteration%200 == 0 {
			vm.keepDeparted(inst.Pos, "query", List(pageRows[iteration:min(iteration+200, len(pageRows))]...), heapPrices["SOQL.row"].held)
		}
		value = readMember(member, value, bindingRead)
		if legacy != nil {
			legacy.current = &values[iteration]
		}
		if recordLoop != nil {
			recordLoop.index = iteration
		}
		if err := vm.collectionTraversalMutationError(iterable, *expectedEpoch); err != nil {
			return execOutcome{}, err
		}
		if err := vm.chargeLoopIteration("enhanced for", iteration); err != nil {
			return execOutcome{}, err
		}
		coerced, err := vm.coerceAssignable(inst.Type, value)
		if err != nil {
			return execOutcome{}, fmt.Errorf("%s %s: %w", inst.Type, inst.Name, err)
		}
		vm.Globals[inst.Name] = coerced
		vm.VarTypes[inst.Name] = inst.Type
		iterated = true
		if vm.coverage != nil && inst.Expr.Kind == ir.ExprSOQL {
			vm.coverIteration(source, inst.Pos)
		}
		if !chunked && !existed && coerced.Ref == value.Ref {
			vm.noteHeapLoopBinding(inst.Name, inst.Expr, iterable, coerced, iteration)
		}
		out, err := vm.executeBlockScope(ir.Program{Source: source}, inst, result)
		if err != nil {
			return execOutcome{}, err
		}
		switch out.signal {
		case signalNone, signalContinue:
		case signalBreak:
			return execOutcome{}, nil
		default:
			return out, nil
		}
		if err := vm.collectionTraversalMutationError(iterable, *expectedEpoch); err != nil {
			return execOutcome{}, err
		}
	}
	return execOutcome{}, nil
}

func (vm *VM) chargeLoopIteration(kind string, iteration int) error {
	if err := vm.ctx.Err(); err != nil {
		return err
	}
	// A finite strict CPU cap must exhaust as a LimitException, even when
	// its work budget allows more iterations than the local safety guard.
	if iteration >= maxLoopIterations && (vm.limitMode != LimitModeStrict || vm.limitCaps.CPUTimeMS < 0) {
		return fmt.Errorf("%s loop exceeded %d iterations", kind, maxLoopIterations)
	}
	vm.work.loopIterations++
	return vm.incrementCPUBudget(1)
}

func (vm *VM) shouldChunkEnhancedForList(loopType string, iterable Value) bool {
	if collectionBase(loopType) != "List" || iterable.Kind != ValueList {
		return false
	}
	loopElement, ok := collectionElementType(loopType)
	if !ok || loopElement == "" {
		return false
	}
	iterElement, ok := collectionElementType(iterable.Type)
	if !ok || iterElement == "" {
		return false
	}
	if strings.EqualFold(loopElement, iterElement) {
		return true
	}
	// Query rows carry canonical SObject names, while a loop declaration may
	// use the local name in its class namespace. Compare resolved identities.
	loopObject, loopOK := vm.resolveObjectName(loopElement)
	iterObject, iterOK := vm.resolveObjectName(iterElement)
	return loopOK && iterOK && strings.EqualFold(loopObject, iterObject)
}

func chunkValuesForEnhancedFor(loopType string, values []Value, size int) []Value {
	if size <= 0 || len(values) == 0 {
		return nil
	}
	chunks := make([]Value, 0, (len(values)+size-1)/size)
	for start := 0; start < len(values); start += size {
		end := start + size
		if end > len(values) {
			end = len(values)
		}
		chunk := typedList(loopType)
		chunk.SetList(append(chunk.Coll.GetList(), values[start:end]...))
		chunks = append(chunks, chunk)
	}
	return chunks
}

// endedCatch is the catch clause that ran in a try statement, if any.
type endedCatch struct {
	clause ir.CatchClause
	value  Value
	ran    bool
}

func (vm *VM) executeTry(source string, inst ir.Instruction, result *Result) (execOutcome, error) {
	var ended endedCatch
	out, err := vm.executeTryScoped(source, inst, result, &ended)
	// Catch variables stay bindable in dynamic SOQL after the statement:
	// the thrown value where the clause ran, null for the others
	// (dynamic_bind_scope_paths D37, E14-E17).
	for _, clause := range vmCatchClauses(inst) {
		if clause.Name == "" {
			continue
		}
		if _, live := vm.Globals[clause.Name]; live {
			continue
		}
		if ended.ran && clause.Pos == ended.clause.Pos && clause.Name == ended.clause.Name {
			vm.rememberEndedBindValue(clause.Name, clause.Pos, ended.value)
		} else {
			vm.rememberEndedBindValue(clause.Name, clause.Pos, Null)
		}
	}
	return out, err
}

func (vm *VM) executeTryScoped(source string, inst ir.Instruction, result *Result, ended *endedCatch) (execOutcome, error) {
	out, err := vm.executeBlockScope(ir.Program{Source: source}, inst, result)
	if err != nil {
		var thrown *apexThrowError
		if !errors.As(err, &thrown) {
			return execOutcome{}, err
		}
		if len(thrown.stack) == 0 {
			thrown.stack = vm.rawStackFrames()
		}
		thrown.value = annotateException(thrown.value, vm.exceptionFrames(thrown.stack))
		out = execOutcome{signal: signalThrow, thrown: thrown.value, thrownStack: thrown.stack}
	}
	var escaped error // the exception that left the catch body by an error
	if out.signal == signalThrow {
		for _, catchClause := range vmCatchClauses(inst) {
			if !vm.exceptionMatchesAny(catchClause.Types, out.thrown) {
				continue
			}
			if len(out.thrownStack) > 0 {
				out.thrownStack[0].anonymousDirectThrow = false
			}
			if vm.coverage != nil {
				vm.coverSourcePos(source, catchClause.Pos)
			}
			vm.hideRespelledVariable(catchClause.Name)
			previous, existed := vm.Globals[catchClause.Name]
			previousType, typeExisted := vm.VarTypes[catchClause.Name]
			if existed {
				vm.hideTriggerVariable(catchClause.Name, previous)
			}
			caught := out.thrown
			vm.noteCaught(caught)
			// NATIVE heap_object_lifetime divideXXXXXXX, throw50XXXXXX: the frame that
			// caught it reads the heap. No row shows a frame that only relays a call.
			if vm.keepsDepartedLocals(vm.currentSource) {
				vm.keepCaughtHeap(catchClause.Pos, caught)
			}
			catchType := vm.catchVariableType(catchClause)
			if catchType != "" {
				caught.Static = catchType
				vm.VarTypes[catchClause.Name] = catchType
			}
			vm.Globals[catchClause.Name] = caught
			if len(vm.bindFrame.slots) != 0 {
				vm.dropEndedBindSite(catchClause.Name, catchClause.Pos)
			}
			vm.activeExceptions = append(vm.activeExceptions, activeException{value: out.thrown, stack: out.thrownStack})
			// The body is a block: a local that it declares ends with it.
			out, err = vm.executeBlockScope(ir.Program{Source: source}, ir.Instruction{Op: ir.OpBlock, Then: catchClause.Body}, result)
			vm.activeExceptions = vm.activeExceptions[:len(vm.activeExceptions)-1]
			if existed {
				vm.Globals[catchClause.Name] = vm.shownTriggerVariable(catchClause.Name, previous)
			} else {
				delete(vm.Globals, catchClause.Name)
			}
			if typeExisted {
				vm.VarTypes[catchClause.Name] = previousType
			} else {
				delete(vm.VarTypes, catchClause.Name)
			}
			vm.showRespelledVariable(catchClause.Name)
			ended.clause, ended.value, ended.ran = catchClause, caught, true
			if err != nil {
				if len(inst.Finally) == 0 || !vm.holdForFinally(err) {
					return execOutcome{}, err
				}
				escaped = err
			}
			break
		}
	}
	// A try without a catch necessarily has a finally, even when the
	// empty clause compiled to no instructions. NATIVE heap_sample_values/
	// org.tsv:46-47,374-375. Repeated execution uses the same site.
	if vm.heapMaySample && len(inst.Finally) == 0 && len(inst.Catches) == 0 && inst.Name == "" &&
		vm.samplesSavedTestOperandSizes() && vm.keepsDepartedLocals(vm.currentSource) {
		vm.keepDeparted(inst.Pos, "finally", Null, heapFinallySlotSize)
	}
	if len(inst.Finally) > 0 {
		if vm.keepsDepartedLocals(vm.currentSource) {
			vm.keepDeparted(inst.Pos, "finally", Null, heapFinallySlotSize)
		}
		returned := out.signal == signalReturn && mutableCollectionKind(out.value.Kind)
		if returned {
			vm.markRootCollectionRefsEscaped(out.value)
		}
		changes := vm.collectionMutationSeq
		finallyOut, err := vm.executeBlockScope(ir.Program{Source: source}, ir.Instruction{Op: ir.OpBlock, Then: inst.Finally}, result)
		if err != nil {
			return execOutcome{}, err
		}
		if finallyOut.signal != signalNone {
			return finallyOut, nil
		}
		if returned {
			// The value of a return is fixed, but a collection is a reference
			// and shows what the finally block did to it.
			//
			// NATIVE FinT.returns internal/apextest/testdata/conformance/finally_after_failed_catch/org.tsv istest 50.0, 62.0, 67.0, 68.0
			waiting := map[string]Value{"": out.value}
			vm.refreshCallerEscapedCollectionAliases(waiting, changes)
			static := out.value.Static
			out.value = waiting[""]
			out.value.Static = static
		}
	}
	if escaped != nil {
		return execOutcome{}, escaped
	}
	return out, nil
}

// holdForFinally tells whether err is an exception that Apex can catch, so that
// the finally block runs before it goes on, as after a throw statement. The
// frames are taken now: the statements of the finally block move the place.
// Everything else ends the run where it is, without the finally block.
//
// NATIVE FinT FinLimitT internal/apextest/testdata/conformance/finally_after_failed_catch/org.tsv istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) holdForFinally(err error) bool {
	var thrown *apexThrowError
	if !errors.As(err, &thrown) || !vm.exceptionMatches("Exception", thrown.value) {
		return false
	}
	if len(thrown.stack) == 0 {
		thrown.stack = vm.rawStackFrames()
	}
	return true
}

func (vm *VM) catchVariableType(catchClause ir.CatchClause) string {
	if len(catchClause.Types) != 1 {
		return ""
	}
	return vm.resolveTypeNameInClass(vm.currentClass, catchClause.Types[0])
}

func (vm *VM) executeSwitch(source string, inst ir.Instruction, result *Result) (execOutcome, error) {
	value, err := vm.eval(inst.Expr, result)
	if err != nil {
		return execOutcome{}, err
	}
	if vm.keepsDepartedLocals(vm.currentSource) {
		vm.keepDeparted(inst.Pos, "switch", value, 0)
	}
	var elseCase *ir.SwitchCase
	for i := range inst.Cases {
		c := &inst.Cases[i]
		if c.Else {
			elseCase = c
			continue
		}
		if vm.coverage != nil {
			vm.coverSourcePos(source, c.Pos)
		}
		for _, expr := range c.Exprs {
			if caseType, binding, ok := switchTypeCase(expr); ok {
				if !vm.switchTypeCaseMatches(value, caseType) {
					continue
				}
				out, err := vm.executeSwitchBodyWithBinding(source, c.Body, binding, caseType, value, result)
				if err != nil {
					return execOutcome{}, err
				}
				if out.signal == signalBreak {
					return execOutcome{}, nil
				}
				return out, nil
			}
			if switchCaseEnumLiteralMatch(value, expr) {
				out, err := vm.executeBlockScope(ir.Program{Source: source}, ir.Instruction{Op: ir.OpBlock, Then: c.Body}, result)
				if err != nil {
					return execOutcome{}, err
				}
				if out.signal == signalBreak {
					return execOutcome{}, nil
				}
				return out, nil
			}
			if value.Kind == ValueNull {
				continue
			}
			caseValue, err := vm.eval(expr, result)
			if err != nil {
				matches, handled := switchCaseEnumNameMatch(value, expr, err)
				if !handled {
					return execOutcome{}, err
				}
				if !matches {
					continue
				}
				out, err := vm.executeBlockScope(ir.Program{Source: source}, ir.Instruction{Op: ir.OpBlock, Then: c.Body}, result)
				if err != nil {
					return execOutcome{}, err
				}
				if out.signal == signalBreak {
					return execOutcome{}, nil
				}
				return out, nil
			}
			if value.Equal(caseValue) {
				out, err := vm.executeBlockScope(ir.Program{Source: source}, ir.Instruction{Op: ir.OpBlock, Then: c.Body}, result)
				if err != nil {
					return execOutcome{}, err
				}
				if out.signal == signalBreak {
					return execOutcome{}, nil
				}
				return out, nil
			}
		}
	}
	if elseCase != nil {
		out, err := vm.executeBlockScope(ir.Program{Source: source}, ir.Instruction{Op: ir.OpBlock, Then: elseCase.Body}, result)
		if err != nil {
			return execOutcome{}, err
		}
		if out.signal == signalBreak {
			return execOutcome{}, nil
		}
		return out, nil
	}
	return execOutcome{}, nil
}

func switchCaseEnumLiteralMatch(value Value, expr ir.Expr) bool {
	if value.Kind == ValueNull {
		return (expr.Kind == ir.ExprVariable && strings.EqualFold(expr.Name, "null")) ||
			(expr.Kind == ir.ExprLiteral && strings.EqualFold(expr.Value, "null"))
	}
	if value.Kind != ValueObject || value.Text == "" {
		return false
	}
	switch expr.Kind {
	case ir.ExprVariable:
		return strings.EqualFold(expr.Name, value.Text)
	default:
		return false
	}
}

func switchTypeCase(expr ir.Expr) (string, string, bool) {
	if expr.Kind != ir.ExprVariable || !strings.HasPrefix(expr.Name, "__typecase:") {
		return "", "", false
	}
	rest := strings.TrimPrefix(expr.Name, "__typecase:")
	typeName, binding, ok := strings.Cut(rest, ":")
	return typeName, binding, ok && typeName != "" && binding != ""
}

func (vm *VM) switchTypeCaseMatches(value Value, typeName string) bool {
	if value.Kind == ValueNull || value.Type == "" {
		return false
	}
	return strings.EqualFold(value.Type, typeName) || vm.typeAssignableTo(value.Type, typeName) || vm.typeAssignableTo(typeName, value.Type)
}

func (vm *VM) executeSwitchBodyWithBinding(source string, body []ir.Instruction, binding, typeName string, value Value, result *Result) (execOutcome, error) {
	vm.hideRespelledVariable(binding)
	defer vm.showRespelledVariable(binding)
	previousValue, hadValue := vm.Globals[binding]
	previousType, hadType := vm.VarTypes[binding]
	bound := value
	if coerced, err := vm.coerceAssignable(typeName, value); err == nil {
		bound = coerced
	}
	bound.Static = typeName
	if hadValue {
		vm.hideTriggerVariable(binding, previousValue)
	}
	vm.Globals[binding] = bound
	vm.VarTypes[binding] = typeName
	defer func() {
		if hadValue {
			vm.Globals[binding] = vm.shownTriggerVariable(binding, previousValue)
		} else {
			delete(vm.Globals, binding)
		}
		if hadType {
			vm.VarTypes[binding] = previousType
		} else {
			delete(vm.VarTypes, binding)
		}
	}()
	return vm.executeBlockScope(ir.Program{Source: source}, ir.Instruction{Op: ir.OpBlock, Then: body}, result)
}

func switchCaseEnumNameMatch(value Value, expr ir.Expr, err error) (bool, bool) {
	if err == nil || expr.Kind != ir.ExprVariable {
		return false, false
	}
	if !strings.Contains(err.Error(), "unknown variable") {
		return false, false
	}
	if value.Kind == ValueNull {
		return strings.EqualFold(expr.Name, "null"), true
	}
	if value.Kind == ValueString {
		return strings.EqualFold(expr.Name, value.Text), true
	}
	if value.Kind != ValueObject || value.Text == "" {
		return false, false
	}
	return strings.EqualFold(expr.Name, value.Text), true
}

func (vm *VM) executeRunAs(source string, inst ir.Instruction, result *Result) (execOutcome, error) {
	if vm.testContext == nil {
		return execOutcome{}, newExceptionError("TypeException", "System.runAs can only be used within a test method: ")
	}
	userExpr := inst.Expr
	var packageExpr *ir.Expr
	if inst.Expr.Kind == ir.ExprCall && inst.Expr.Callee == "System.runAs" {
		if len(inst.Expr.Args) != 2 {
			return execOutcome{}, fmt.Errorf("System.runAs expects User, Version")
		}
		userExpr = inst.Expr.Args[0]
		packageExpr = &inst.Expr.Args[1]
	}
	user, err := vm.eval(userExpr, result)
	if err != nil {
		return execOutcome{}, err
	}
	if user.Kind == ValueNull {
		return execOutcome{}, newExceptionError("NullPointerException", "Attempt to de-reference a null object")
	}
	var packageVersion Value
	changesUser := true
	if packageExpr != nil {
		packageVersion, err = vm.eval(*packageExpr, result)
		if err != nil {
			return execOutcome{}, err
		}
		if !isPackageVersionValue(packageVersion) {
			return execOutcome{}, fmt.Errorf("System.runAs package context expects Package.Version")
		}
	} else if isPackageVersionValue(user) {
		packageVersion = user
		changesUser = false
	}
	if packageVersion.Kind != "" && !isPackageVersionValue(packageVersion) {
		return execOutcome{}, fmt.Errorf("System.runAs package context expects Package.Version")
	}
	if packageVersion.Kind == ValueNull {
		return execOutcome{}, fmt.Errorf("System.runAs package context expects Package.Version")
	}
	if changesUser && (user.Kind != ValueObject || !strings.EqualFold(user.Type, "User")) {
		if user.Kind == ValueNull {
			return execOutcome{}, newExceptionError("System.NullPointerException", "Attempt to de-reference a null object")
		}
		return execOutcome{}, fmt.Errorf("System.runAs expects User or Package.Version, got %s", runtimeValueTypeName(user))
	}
	if changesUser {
		if sObjectIDFromFields(user.Fields) == "" {
			for name, value := range user.Fields {
				if strings.EqualFold(name, "IsActive") && value.Kind == ValueBool && !value.Bool {
					return execOutcome{}, newExceptionError("System.TypeException", "System.runAs can only be used with an active user")
				}
			}
		}
		// The implicit insert writes the Id into the caller's record, which a
		// static can hold.
		end := vm.enterHeapOpaque(true, user)
		err := vm.ensureRunAsUserRecord(&user)
		end()
		if err != nil {
			return execOutcome{}, err
		}
	}
	// runAs with a User charges a DML statement; Limits.getRunAs is that
	// counter (limits_counter_edges runas101, runas151). The Package.Version
	// form has no row and charges nothing. Native sharing_access_modes d4 rows
	// (APIs 62.0-68.0) agree: one DML statement per runAs(User) on entry,
	// nested blocks included, the 151st raises the DML LimitException,
	// runAs(Version) counts none (u2_04), and the count does not mark
	// callout-pending work.
	if changesUser {
		if err := vm.incrementSavepointStatement(); err != nil {
			return execOutcome{}, err
		}
	}
	if err := vm.incrementLimit("runAs", 1); err != nil {
		return execOutcome{}, err
	}
	if changesUser && vm.keepsDepartedLocals(vm.currentSource) {
		vm.keepDeparted(inst.Pos, "runAs", Null, heapRunAsSlotSize)
	}
	previous := vm.testContext.CurrentUser
	runnerBefore := vm.currentUserID()
	previousPackageVersion := vm.testContext.CurrentPackageVersion
	var priorDescribes map[describeCacheKey]Value
	var runAsUserID string
	var isRunAsDescribe func(describeCacheKey) bool
	var previousLocaleCase localeCaseCache
	var endDescribeFrame func()
	if changesUser {
		// The block and its jobs run as the user it was opened with, whatever the
		// test assigns to the variable afterwards.
		// NATIVE apextest/testdata/conformance/release_review_rows/org.tsv RvwD2 isTest 50.0, 62.0, 67.0, 68.0
		user.Fields = maps.Clone(user.Fields)
		vm.testContext.CurrentUser = user
		defer vm.beginRunAsPermissionFrame(runnerBefore)()
		endDescribeFrame = vm.beginRunAsDescribeFrame()
		if vm.Org != nil {
			runAsUserID = strings.TrimSpace(stringField(user, "Id"))
			isRunAsDescribe = func(key describeCacheKey) bool { return vm.runAsDescribeKey(key, runAsUserID) }
			priorDescribes = make(map[describeCacheKey]Value)
			for key := range vm.describeCache {
				if isRunAsDescribe(key) {
					priorDescribes[key] = vm.describeCache[key]
					delete(vm.describeCache, key)
				}
			}
		}
		previousLocaleCase = vm.localeCase
		vm.snapshotLocaleCase()
	}
	// The administrator capture has no runAs boundary. Stop using its
	// transaction-local assignment marker after entering one.
	vm.mixedDML.newAdminPermissionSetID = ""
	previousEventParentPublishes := vm.testContext.eventParentPublishedIDs
	vm.testContext.eventParentPublishedIDs = nil
	vm.testContext.RunAsDepth++
	if changesUser {
		vm.runAsFrameDepths = append(vm.runAsFrameDepths, len(vm.callStack))
	}
	if packageVersion.Kind != "" {
		vm.testContext.CurrentPackageVersion = packageVersion
		vm.testContext.PackageRunAsDepth++
	}
	// A direct UserRecordAccess row warmed inside a runAs block does not
	// survive the block, and an outer warm row does not reach into it
	// (ura_direct_carry e10).
	previousWarmDirectAccess := vm.case174WarmDirectAccess
	vm.case174WarmDirectAccess = nil
	defer func() {
		vm.case174WarmDirectAccess = previousWarmDirectAccess
		if packageVersion.Kind != "" {
			vm.testContext.PackageRunAsDepth--
			vm.testContext.CurrentPackageVersion = previousPackageVersion
		}
		vm.testContext.RunAsDepth--
		vm.testContext.eventParentPublishedIDs = previousEventParentPublishes
		if changesUser {
			vm.runAsFrameDepths = vm.runAsFrameDepths[:len(vm.runAsFrameDepths)-1]
			if isRunAsDescribe != nil {
				for key := range vm.describeCache {
					if isRunAsDescribe(key) {
						delete(vm.describeCache, key)
					}
				}
				for key, value := range priorDescribes {
					vm.describeCache[key] = value
				}
			}
			endDescribeFrame()
			vm.testContext.CurrentUser = previous
			vm.localeCase = previousLocaleCase
		}
	}()
	return vm.executeProgram(ir.Program{Instructions: inst.Then, Source: source}, result)
}

// runAsDescribeKey reports whether key is the describe of a custom object by the
// user of a runAs block. The block keeps such a describe until it ends.
func (vm *VM) runAsDescribeKey(key describeCacheKey, userID string) bool {
	if !strings.EqualFold(key.UserID, userID) || key.FieldName != "" || !hasSuffixFold(key.ObjectName, "__c") {
		return false
	}
	resolved, ok := storage.ResolveObjectName(*vm.Org, key.ObjectName)
	return ok && !storage.IsCustomSettingDefinition(vm.Org.Objects[resolved].Definition)
}

func isPackageVersionValue(value Value) bool {
	return strings.EqualFold(value.Type, "Version") ||
		strings.EqualFold(value.Type, "Package.Version") ||
		strings.EqualFold(value.Static, "Package.Version") ||
		(value.Kind == ValueString && packageVersionString(value.Text))
}

func packageVersionString(text string) bool {
	parts := strings.Split(strings.TrimSpace(text), ".")
	if len(parts) != 2 && len(parts) != 3 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		for _, r := range part {
			if r < '0' || r > '9' {
				return false
			}
		}
	}
	return true
}

func (vm *VM) ensureRunAsUserRecord(user *Value) error {
	if vm == nil || vm.Org == nil || user == nil || user.Kind != ValueObject || !strings.EqualFold(user.Type, "User") {
		return nil
	}
	objectName, ok := vm.resolveObjectName("User")
	if !ok {
		objectName = "User"
	}
	storage.EnsureMutableObjectRecords(vm.Org, objectName)
	object := vm.Org.Objects[objectName]
	if strings.TrimSpace(object.Definition.APIName) == "" {
		if definition, ok := storage.StandardObjectDefinition("User"); ok {
			object.Definition = definition
		} else {
			object.Definition = storage.ObjectDefinition{APIName: "User"}
		}
	}
	if object.Records == nil {
		object.SetRecords(make(map[storage.ID]storage.Record))
	}
	id := sObjectIDFromFields(user.Fields)
	if id == "" {
		// C002: the empty unsaved User fails native insertion. Validate this
		// empty shape before allocating an ID or mutating the test org.
		required := []string{"Username", "LastName", "Email", "Alias", "TimeZoneSidKey", "LocaleSidKey", "EmailEncodingKey", "ProfileId", "LanguageLocaleKey"}
		empty := true
		for _, field := range required {
			_, value, found := objectFieldValue(*user, field)
			if found && value.Kind != ValueNull && value.String() != "" {
				empty = false
				break
			}
		}
		if empty {
			fields := strings.Join(required, ", ")
			return newExceptionError("DmlException", "Insert failed. First exception on row 0; first error: REQUIRED_FIELD_MISSING, Required fields are missing: ["+fields+"]: ["+fields+"]")
		}
		// Native row 054 supplies the other required fields but omits the
		// zone. Reject before allocating an ID or switching the caller. Other
		// partially specified users retain their existing, uncaptured behavior.
		completeExceptZone := true
		for _, field := range required {
			if field == "TimeZoneSidKey" {
				continue
			}
			_, value, found := objectFieldValue(*user, field)
			if !found || value.Kind == ValueNull || value.String() == "" {
				completeExceptZone = false
				break
			}
		}
		_, zone, hasZone := objectFieldValue(*user, "TimeZoneSidKey")
		if completeExceptZone && (!hasZone || zone.Kind == ValueNull || zone.String() == "") {
			return statementDMLException("insert", []dml.Result{{
				Error: "Required fields are missing: [TimeZoneSidKey]", StatusCode: "REQUIRED_FIELD_MISSING", Fields: []string{"TimeZoneSidKey"},
			}}, []string{"User"})
		}
		// The implicit insert validates a supplied profile reference before
		// assigning an Id. The native seeded identity tests capture this error.
		if _, profile, found := objectFieldValue(*user, "ProfileId"); found && vm.testExecutionEntry != nil {
			if profileID, ok := sObjectIDFromValue(profile); ok && storage.ValidateID(profileID) == nil {
				if _, exists := vm.findOrgRecord("Profile", profileID); !exists {
					return statementDMLException("insert", []dml.Result{{
						Error: "invalid cross reference id", StatusCode: "INVALID_CROSS_REFERENCE_KEY",
					}}, []string{"User"})
				}
			}
		}
		prefix := object.Definition.KeyPrefix
		if prefix == "" {
			prefix = "005"
		}
		generator := storage.NewRuntimeIDGenerator(map[string]string{objectName: prefix})
		generator.Sequences = copyOrgIDSequences(vm.Org.IDSequences)
		nextID, err := generator.NextUnoccupied(objectName, object.Records)
		if err != nil {
			return err
		}
		if user.Fields == nil {
			user.Fields = make(map[string]Value)
		}
		vm.recordIsolationJournalSequence(objectName)
		id = nextID
		user.Fields["Id"] = platformScalar("Id", string(id))
		vm.Org.IDSequences = copyOrgIDSequences(generator.Sequences)
	}
	record, err := vm.recordFromValue(user)
	if err != nil {
		return err
	}
	record.ID = id
	record.Object = objectName
	if _, stored, ok := storage.LookupRecordByID(object.Records, id); ok {
		if active := stored.Fields["IsActive"]; active.Kind == storage.ValueBoolean && !active.Boolean {
			return newExceptionError("System.TypeException", "System.runAs can only be used with an active user")
		}
		// Existing users are selected, not updated from unsaved caller fields.
		record = stored
		// The principal needs its persisted security fields even when the
		// caller supplied only an Id projection. Keep the caller's value intact.
		*user = vm.vmValueFromRecord(stored)
	} else {
		// In a named test, an Id-only User selects a persisted principal.
		// Native reports an opaque session error if the User does not exist.
		if vm.testExecutionEntry != nil && len(record.Fields) == 0 && storage.ValidateID(id) == nil {
			return NewUncatchablePlatformFault("There is a problem with your session")
		}
		// runAs persists a new user without the ordinary insert pipeline.
		// Store the default so SOQL predicates see the same value as getters.
		if _, exists := record.Fields["IsActive"]; !exists {
			record.Fields["IsActive"] = storage.BooleanValue(true)
		}
		// Native runAs inserts the unsaved User with the composed Name
		// (runas_unsaved_user rows, APIs 62.0 and 67.0): SOQL and
		// UserInfo.getName() both see FirstName plus LastName.
		if _, hasName := record.Fields["Name"]; !hasName {
			first := strings.TrimSpace(recordFieldString(record, "FirstName"))
			last := strings.TrimSpace(recordFieldString(record, "LastName"))
			switch {
			case first != "" && last != "":
				record.Fields["Name"] = storage.StringValue(first + " " + last)
			case last != "":
				record.Fields["Name"] = storage.StringValue(last)
			}
		}
		vm.recordIsolationJournalMutation(objectName, id, storage.Record{}, false)
		object.PutRecord(id, record)
	}
	vm.Org.Objects[objectName] = object
	vm.ensureUserProfilePermissionSetAssignment(record)
	vm.ensureUserRoleGroup(record)
	return nil
}

// inlineSOQLForLoopChildLookupError: an inline SOQL for loop whose query
// raises the API 68 denied child lookup diagnostic
// (api68ChildRelationshipLookupDenied) and binds an Apex value fails with
// "Variable does not exist: tmpVar1" and no field entry.
//
//	NATIVE for-loop-bind child_lookup_api68_routes/org.tsv:3 istest 68.0 (forLoop)
//
// The same query assigned to a list or a scalar, and Database.query used as
// the iterable, raise the diagnostic (org.tsv:2-3,
// child_lookup_denied_variants/org.tsv:13). An inline for loop with no bind
// has no row; it keeps the merge-base result (rows) through
// api68ChildLookupUnbound. Every other error is unchanged.
func (vm *VM) inlineSOQLForLoopChildLookupError(expr ir.Expr, err error) error {
	denial := vm.api68ChildLookupDenial
	if denial == nil || expr.Kind != ir.ExprSOQL || !errors.Is(err, denial) {
		return nil
	}
	vm.api68ChildLookupDenial = nil
	return newExceptionError("QueryException", "Variable does not exist: tmpVar1")
}

// inlineSOQLWithoutBinds reports an inline SOQL expression that binds no Apex
// value. Running it evaluates no Apex code, so no other query runs meanwhile.
func inlineSOQLWithoutBinds(expr ir.Expr) bool {
	if expr.Kind != ir.ExprSOQL {
		return false
	}
	binds, err := soql.BindExpressions(expr.Value)
	return err == nil && len(binds) == 0
}

// dynamicSOQLForLoopError: a dynamic query used as a for-loop iterable runs as a
// SOQL for loop. Native raises its ungrouped-field rejection there as a catchable
// QueryException; the same query evaluated as a value raises the uncatchable
// UnexpectedException (aggregate_grouping_routes rows, API 62.0 and 67.0, both
// routes, every field order, field type and alias form).
func dynamicSOQLForLoopError(expr ir.Expr, err error) error {
	var runtimeErr *RuntimeError
	if !errors.As(err, &runtimeErr) || runtimeErr.Type != "System.UnexpectedException" ||
		!strings.HasPrefix(runtimeErr.Message, "Field must be grouped or aggregated: ") || !databaseQueryCall(expr) {
		return err
	}
	return newExceptionError("QueryException", runtimeErr.Message)
}

// databaseQueryCall reports a direct Database.query call.
func databaseQueryCall(expr ir.Expr) bool {
	if expr.Kind != ir.ExprCall {
		return false
	}
	callee := expr.Callee
	if expr.Left != nil {
		if expr.Left.Kind != ir.ExprVariable {
			return false
		}
		callee = expr.Left.Name + "." + callee
	}
	return strings.EqualFold(callee, "Database.query") || strings.EqualFold(callee, "System.Database.query")
}

type heapStaticContainerRef struct {
	fields map[string]Field
	name   string
}

// forBodyBindingsReusable reports whether the body locals of a for loop can
// stay bound between iterations. A stale local would be visible to name
// resolution that is case-insensitive (a type or class named like the local),
// so every spelling of each body-declared name in the loop must be the
// declaration's own spelling. The answer depends only on the loop's IR.
func (vm *VM) forBodyBindingsReusable(inst ir.Instruction) bool {
	if len(inst.Then) == 0 {
		return false
	}
	key := &inst.Then[0]
	if cached, ok := vm.forBodyReusable[key]; ok {
		return cached
	}
	declared := make(map[string]string)
	var collect func([]ir.Instruction)
	collect = func(list []ir.Instruction) {
		for _, child := range list {
			switch child.Op {
			case ir.OpDeclare:
				if child.Name != "" {
					declared[child.Name] = child.Name
				}
			case ir.OpDeclGroup:
				collect(child.Then)
			}
		}
	}
	collect(inst.Then)
	spellings := make(map[string]map[string]bool)
	scan := func(text string) {
		for i := 0; i < len(text); {
			c := text[i]
			if !(c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
				i++
				continue
			}
			start := i
			for i < len(text) && (text[i] == '_' || text[i] >= '0' && text[i] <= '9' || text[i] >= 'a' && text[i] <= 'z' || text[i] >= 'A' && text[i] <= 'Z') {
				i++
			}
			word := text[start:i]
			lower := strings.ToLower(word)
			if spellings[lower] == nil {
				spellings[lower] = make(map[string]bool)
			}
			spellings[lower][word] = true
		}
	}
	// Dynamic SOQL, SOSL and cursor APIs resolve bind names from a query
	// string built at run time, which can name a body local before this
	// iteration declares it. Loops that reach them keep per-iteration scopes.
	runtimeBinds := false
	var scanExpr func(ir.Expr)
	scanExpr = func(e ir.Expr) {
		if callee := strings.ToLower(e.Callee + " " + e.Name); strings.Contains(callee, "query") || strings.Contains(callee, "search") || strings.Contains(callee, "cursor") || strings.Contains(callee, "locator") {
			runtimeBinds = true
		}
		scan(e.Value)
		scan(e.Name)
		scan(e.Callee)
		for _, arg := range e.Args {
			scanExpr(arg)
		}
		for _, named := range e.NamedArgs {
			scan(named.Name)
			scanExpr(named.Expr)
		}
		if e.Left != nil {
			scanExpr(*e.Left)
		}
		if e.Right != nil {
			scanExpr(*e.Right)
		}
	}
	var scanList func([]ir.Instruction)
	var scanInst func(ir.Instruction)
	scanList = func(list []ir.Instruction) {
		for _, child := range list {
			scanInst(child)
		}
	}
	scanInst = func(in ir.Instruction) {
		scan(in.Type)
		scan(in.Name)
		scan(in.Field)
		for _, t := range in.CatchTypes {
			scan(t)
		}
		scanExpr(in.Expr)
		if in.Init != nil {
			scanInst(*in.Init)
		}
		scanList(in.Inits)
		if in.Update != nil {
			scanInst(*in.Update)
		}
		scanList(in.Updates)
		scanList(in.Then)
		scanList(in.Else)
		scanList(in.Catch)
		for _, c := range in.Catches {
			for _, t := range c.Types {
				scan(t)
			}
			scan(c.Name)
			scanList(c.Body)
		}
		scanList(in.Finally)
		for _, c := range in.Cases {
			for _, e := range c.Exprs {
				scanExpr(e)
			}
			scanList(c.Body)
		}
	}
	scanInst(inst)
	reusable := !runtimeBinds
	for name := range declared {
		forms := spellings[strings.ToLower(name)]
		if len(forms) != 1 || !forms[name] {
			reusable = false
			break
		}
	}
	if vm.forBodyReusable == nil {
		vm.forBodyReusable = make(map[*ir.Instruction]bool)
	}
	vm.forBodyReusable[key] = reusable
	return reusable
}
