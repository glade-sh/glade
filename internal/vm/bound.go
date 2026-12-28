package vm

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/ir"
)

// The bound tier runs a method body that was bound once: every local has a
// numbered slot, every expression and statement is one closure, and what the
// source alone decides (names, literals, operators, the view of a declared
// type) is decided when the body is bound. It works beside the interpreter in
// control_flow.go and eval_runtime.go and shares all state with it.
//
// What the binder does not know becomes a bridge: the frame's locals go to
// vm.Globals, the interpreter evaluates the original tree, and the locals come
// back. A body the binder refuses runs in the interpreter as before. A test
// must not be able to tell which of the two ran it.
//
// An expression has up to five lanes. val is exact and always present. The
// others (i, b, s, ref) are speculative: they read only, change nothing, and
// report ok=false for everything outside their plain case (null, a held
// numeric slot, an index out of bounds). The caller then runs val from the
// start, which raises whatever the interpreter raises.

var boundOff = os.Getenv("GLADE_BOUND") == "off"

// SetBoundTier turns bound bodies on or off.
func SetBoundTier(on bool) (restore func()) {
	previous := boundOff
	boundOff = !on
	return func() { boundOff = previous }
}

type bsig uint8

const (
	bNone bsig = iota
	bReturn
	bBreak
	bContinue
	bThrow
	bErr
)

type (
	bstmt func(*bframe) bsig
	bval  func(*bframe, *Value) error
	bint  func(*bframe) (int64, bool)
	bbool func(*bframe) (v, ok bool)
	bstr  func(*bframe) (string, bool)
	bref  func(*bframe) *Value
)

type bexpr struct {
	val  bval
	i    bint
	long bool // the Integer lane yields a Long
	b    bbool
	s    bstr
	// ref hands out the value itself or the frame's copy of it, for reading. Its
	// header is the one val gives, but for the view of a stamped expression.
	ref bref
	typ string // see binder.declared
	// stamped says that val gives every value the view typ, as the interpreter
	// does with locals, elements and results. The fields of an object and
	// statics have the view that was stored with them.
	stamped bool
	record  bool // the value is on or below a record, which no slot answers for
}

// bslot is one local. ref slots can hold a value other holders share.
type bslot struct {
	name   string
	typ    string // as declared: VarTypes and the Static of a stored value
	static string // the declared view lookup gives a read
	kind   bkind
	ref    bool
	final  bool
}

type bkind uint8

const (
	bkOther bkind = iota
	bkInteger
	bkLong
	bkBoolean
	bkString
	bkDouble
	bkDecimal
	bkList
	bkSet
	bkMap
)

// bscope is the set of locals visible at one point of the body.
type bscope struct {
	slots []int32 // rising
	refs  []int32
	plain bsite // for all places that write no local through the interpreter
}

// bsite is a place where the interpreter takes over: the locals it can see
// and the ones it can assign.
type bsite struct {
	scope  *bscope
	writes []int32
	// left names the locals that a statement of the interpreter declares and
	// leaves in the frame. loose are those that no scope holds at all, see
	// binder.leaves. Nothing else in the body has one of these names.
	left  []string
	loose map[string]string
}

type bline struct {
	run       bstmt
	line, col int
	heap      bool    // the statement can grow the heap
	before    *bscope // at its start
	scope     *bscope // after it
}

// bunit is a bound body.
type bunit struct {
	name   string
	reason string // why the body stays in the interpreter
	slots  []bslot
	params int
	pool   *bpool
	body   []bline
	temps  int
	plain  bplain
	// The rest is for GLADE_BOUND_REPORT: the constructs the binder left to the
	// interpreter, the ones that went to it at run time, and the bound runs.
	sites map[string]bool
	met   sync.Map
	runs  atomic.Int64
}

// bunitKey names a binding: the body, and everything a name in it can depend
// on. The class registry and the calling context are what a type context is
// kept for; a deployment can change the schema under both, and then gives the
// org another generation, which no other org has.
type bunitKey struct {
	generation uint64
	schema     uint64
	first      *ir.Instruction
	context    typeContextKey
}

type bframe struct {
	vm     *VM
	unit   *bunit
	parent *bframe // the bound frame that was running before
	// site is the call the frame waits for without having written its locals
	// out. stale means that the map is newer than the slots.
	site  *bsite
	stale bool
	// globals, types and finals are the frame's locals by name.
	globals   map[string]Value
	types     map[string]string
	finals    map[string]bool
	result    *Result
	source    string
	statement callFrame // the running statement, without its position
	s         []Value
	t         []Value
	dirty     []bool
	mapped    []bool
	rooted    []uint64
	given     []Value // the parameters as they came in
	sharing   string  // what a call from this frame runs with, once known
	this      Value
	bareThis, // this is not in the map yet
	hasThis,
	anyDirty,
	everyLine, // measure the heap after every statement
	pend,
	wide bool // the next heap check has to look at every local
	est, grown, bytes int
	times             int // what a byte of growth counts, see triggerHeapBound
	steps             int64
	cpuNext           int
	seeds             int
	left              []string // names in the map that no slot has, see bsite
	scope             *bscope
	returns           *bscope // the locals of no block at the last return
	err               error
	out               Value
	stack             []callFrame // of a thrown value
}

// boundUnit returns the bound form of a method body, or nil when this run has
// to stay in the interpreter.
func (vm *VM) boundUnit(method *Method) *bunit {
	if why := vm.boundBlocked(method); why != "" {
		if boundStatsOn {
			boundRefused(method, why)
		}
		return nil
	}
	ctx := vm.typeContextHere()
	if ctx == nil {
		return nil
	}
	if vm.readsHeap(method.Program.Source) {
		if boundStatsOn {
			boundRefused(method, "run: the source reads the heap")
		}
		return nil
	}
	first := &method.Program.Instructions[0]
	unit, known := ctx.units[first]
	if !known {
		unit = vm.sharedUnit(method, ctx, first)
		if vm.typeContextNow != ctx {
			return nil // Binding changed the registry.
		}
		if ctx.units == nil {
			ctx.units = make(map[*ir.Instruction]*bunit)
		}
		ctx.units[first] = unit
	}
	if unit.reason != "" {
		if boundStatsOn {
			boundRefused(method, unit.reason)
		}
		return nil
	}
	if boundStatsOn {
		unit.runs.Add(1)
	}
	return unit
}

// sharedUnit binds a body once for all VMs of a frozen class registry. They
// are kept with it, so that they go when it goes.
func (vm *VM) sharedUnit(method *Method, ctx *typeContext, first *ir.Instruction) *bunit {
	key := bunitKey{generation: vm.classLookupGeneration, schema: vm.Org.RuntimeGenerationID(), first: first, context: ctx.key}
	frozen := vm.frozenClassLookup
	if frozen != nil {
		frozen = frozen.home()
	}
	if frozen == nil || vm.Org.RuntimeSchemaStamp == "" || !frozen.sharesSchema(key.schema) {
		unit := vm.boundOwn[key]
		if unit == nil {
			unit = vm.bindBody(method)
			unit.pool = &vm.boundPool
			if vm.boundOwn == nil {
				vm.boundOwn = make(map[bunitKey]*bunit)
			}
			vm.boundOwn[key] = unit
		}
		return unit
	}
	key.generation = frozen.generation
	if found, ok := frozen.units.Load(key); ok {
		return found.(*bunit)
	}
	unit := vm.bindBody(method)
	unit.pool = &frozen.pool
	if runsOnce(method) {
		return unit
	}
	actual, _ := frozen.units.LoadOrStore(key, unit)
	return actual.(*bunit)
}

// runsOnce reports a test or setup method. A run calls each once, and together
// they can be most of the source, so their bodies go with the VM of the test.
func runsOnce(method *Method) bool {
	return methodHasModifier(method.Modifiers, "IsTest") || methodHasModifier(method.Modifiers, "testMethod") || methodHasModifier(method.Modifiers, "TestSetup")
}

// sharesSchema reports that bodies bound for this state of the schema are kept
// with the classes. That is the state the tests start with. An org that has
// lost objects in a rollback has a state of its own, and what it left in the
// table nobody would find again.
func (l *frozenClassLookup) sharesSchema(id uint64) bool {
	for {
		for _, known := range l.schemas.all() {
			if *known == id {
				return true
			}
		}
		if l.schemas.full() {
			return false
		}
		l.schemas.add(&id)
	}
}

// boundBlocked names what keeps this run of a body in the interpreter.
func (vm *VM) boundBlocked(method *Method) string {
	switch {
	case len(method.Program.Instructions) == 0 || method.Program.Source == "":
		return "run: no source"
	case vm.currentTrigger || method.isTrigger || len(method.triggerLocalMethods) != 0 || method.Program.Trigger:
		return "run: trigger"
	case method.anonymousLocal:
		return "run: anonymous"
	}
	return vm.tierBlocked()
}

// tierBlocked names what keeps every body in the interpreter for now.
func (vm *VM) tierBlocked() string {
	switch {
	case boundOff:
		return "run: off"
	case vm.coverage != nil:
		return "run: coverage"
	case vm.traceEnabled || vm.hasDebugHooks:
		return "run: trace or debugger"
	case vm.anonymousLocal != nil || vm.toolingExecuteAnonymous:
		return "run: anonymous"
	}
	return ""
}

// classReady reports that a use of the class runs no static code and that no
// error of its static code waits to be thrown.
func (vm *VM) classReady(name string) bool {
	return vm.staticInitState[name] == staticInitDone && (len(vm.staticFailures) == 0 || vm.unseenStaticFailure(name) == nil)
}

// heapVerifies reports that statement checks are compared with exact figures.
func (vm *VM) heapVerifies() bool {
	return heapVerifyAgainstFullWalk || heapBoundMode != heapBoundFast || heapStatementPlansOff
}

// boundFrame takes the frame of the next depth. Frames nest like the calls, so
// a VM keeps one per depth and uses it again.
func (vm *VM) boundFrame(unit *bunit, method *Method, result *Result) *bframe {
	if vm.boundDepth == len(vm.boundFrames) {
		vm.boundFrames = append(vm.boundFrames, new(bframe))
	}
	f := vm.boundFrames[vm.boundDepth]
	vm.boundDepth++
	n := len(unit.slots)
	f.vm, f.unit, f.result, f.source = vm, unit, result, method.Program.Source
	f.s, f.t = bgrow(f.s, n), bgrow(f.t, unit.temps)
	f.dirty, f.mapped, f.rooted = bgrow(f.dirty, n), bgrow(f.mapped, n), bgrow(f.rooted, n)
	f.wide, f.steps, f.everyLine = true, 0, vm.heapVerifies()
	f.anyDirty, f.pend, f.hasThis, f.cpuNext, f.seeds, f.scope, f.returns = false, false, false, 0, -1, nil, nil
	f.site, f.stale, f.bareThis, f.sharing, f.left = nil, false, false, "", f.left[:0]
	return f
}

func bgrow[T any](s []T, n int) []T {
	if cap(s) < n {
		return make([]T, n)
	}
	return s[:n]
}

// releaseBoundFrame drops what the frame holds, for the collector.
func (vm *VM) releaseBoundFrame(f *bframe) {
	clear(f.s)
	clear(f.t)
	clear(f.dirty)
	clear(f.mapped)
	clear(f.rooted)
	clear(f.given)
	f.this, f.out, f.err, f.stack, f.result = Value{}, Value{}, nil, nil, nil
	f.globals, f.types, f.finals, f.unit, f.statement, f.parent, f.site = nil, nil, nil, nil, callFrame{}, nil, nil
	vm.boundDepth--
}

// runBoundBody executes the body of the method whose frame
// callMethodWithReceiver has just made current, if it can be bound. It stands
// in for executeProgram.
func (vm *VM) runBoundBody(method *Method, result *Result) (outcome execOutcome, ran bool, err error) {
	if boundOff {
		return execOutcome{}, false, nil
	}
	if api := method.Program.APIVersion; api != "" && api != vm.currentMethod.APIVersion {
		caller, context := vm.currentMethod.APIVersion, vm.typeContextNow
		vm.currentMethod.APIVersion, vm.typeContextNow = api, nil
		defer func() { vm.currentMethod.APIVersion, vm.typeContextNow = caller, context }()
	}
	unit := vm.boundUnit(method)
	if unit == nil {
		return execOutcome{}, false, nil
	}
	vm.heapCheck.staticCall = nil
	f := vm.boundFrame(unit, method, result)
	defer vm.releaseBoundFrame(f)
	f.globals, f.types, f.finals = vm.Globals, vm.VarTypes, vm.finalLocals
	for i := 0; i < unit.params; i++ {
		f.s[i], f.mapped[i] = f.globals[unit.slots[i].name], true
	}
	f.this, f.hasThis = f.globals["this"]
	symbol := vm.cachedApexMethodFrameSymbol(vm.currentMethod)
	f.statement = callFrame{Symbol: symbol, File: vm.currentMethod.File, trimmedLines: vm.currentMethod.Program.TrimmedLines, statement: true, triggerType: vm.inTriggerType()}
	outcome, err = f.run()
	return outcome, true, err
}

// run executes a prepared frame that is current.
func (f *bframe) run() (outcome execOutcome, err error) {
	vm := f.vm
	f.parent, vm.boundTop = vm.boundTop, f
	defer func() { vm.boundTop = f.parent }()
	strict := vm.limitMode == LimitModeStrict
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
	defer recoverJSONConversionError(&err)
	if strict {
		if exit := vm.enterHeapCallback(); exit != nil {
			defer exit()
		}
	}
	// Settle the figure while this program's API version is still in force.
	if strict && heapBoundMaySkip() {
		vm.heapBoundEnter()
		defer func() { f.leave(outcome.signal, err != nil) }()
	}
	// The test method's frame is measured again after it returns.
	if entry := vm.testExecutionEntry; entry != nil && entry.asyncHeap != nil {
		defer func() { f.flushExact(f.scope) }()
	}

	sig := f.block(f.unit.body)
	if boundStatsOn {
		boundStats.bound.Add(f.steps)
	}
	f.flushParams()
	switch sig {
	case bErr:
		return execOutcome{}, f.err
	case bReturn:
		return execOutcome{value: f.out, signal: signalReturn}, nil
	case bThrow:
		return execOutcome{signal: signalThrow, thrown: f.out, thrownStack: f.stack}, nil
	case bBreak:
		return execOutcome{signal: signalBreak}, nil
	case bContinue:
		return execOutcome{signal: signalContinue}, nil
	}
	return execOutcome{}, nil
}

// leave is heapBoundExit for a frame whose locals live in slots: a figure that
// was only bounded is settled from the map, which has to be exact then. Outside
// of a test the caller can still end with an error before its next check, and
// the run then shows the figure of this frame.
func (f *bframe) leave(signal controlSignal, failed bool) {
	vm := f.vm
	b := &vm.hb
	switch {
	case !b.pending:
	case b.depth == 1 || failed || signal == signalThrow || signal == signalReturn && len(vm.callStack) == b.entry:
		f.flushExact(f.scope)
	case vm.testExecutionEntry == nil:
		// The blocks around the return have ended by the time the caller fails.
		if signal == signalReturn && f.returns != nil {
			f.scope = f.returns
		}
		f.flushExact(f.scope)
	}
	vm.heapBoundExit(signal, failed)
}

func (f *bframe) fail(err error) bsig {
	f.err = err
	return bErr
}

// block runs statements in order. It does what executeProgram does around each
// instruction.
func (f *bframe) block(lines []bline) bsig {
	vm := f.vm
	for i := range lines {
		l := &lines[i]
		f.scope = l.before
		vm.work.instructions++
		f.steps++
		if err := f.charge(); err != nil {
			return f.fail(err)
		}
		vm.contextPollCount++
		if vm.contextPollCount == 64 {
			vm.contextPollCount = 0
			if err := vm.ctx.Err(); err != nil {
				return f.fail(err)
			}
		}
		vm.currentStatement = f.statement
		vm.currentStatement.Line, vm.currentStatement.Column = l.line, l.col
		vm.currentSource, vm.hasStatement = f.source, true
		vm.heapChanged, vm.heapCheck.rowWrite = false, false
		if sig := l.run(f); sig != bNone {
			return sig
		}
		if (l.heap || f.everyLine) && !f.cheap() {
			f.scope = l.scope
			if err := f.heapCheck(l.scope); err != nil {
				return f.fail(err)
			}
		}
	}
	if n := len(lines); n != 0 {
		// Blocks inside the last statement have ended with their locals.
		f.scope = lines[n-1].scope
	}
	return bNone
}

// charge is incrementCPUBudget(1). limits.CPUTimeMS and the check change only
// when the figure in milliseconds does. Whoever else can move the figure or
// the caps resets cpuNext; see load.
func (f *bframe) charge() error {
	vm := f.vm
	vm.cpuBudgetUsed++
	if vm.cpuBudgetUsed < f.cpuNext {
		return nil
	}
	f.cpuNext = 0
	if err := vm.checkLimit("cpuTime", vm.sampleCPUTimeMS(), vm.limitCaps.CPUTimeMS); err != nil {
		return err
	}
	if vm.limitCaps.CPUTimeMS < 0 || vm.limits.CPUTimeMS <= vm.limitCaps.CPUTimeMS {
		f.cpuNext = (vm.cpuBudgetUsed/cpuBudgetUnitsPerMillisecond + 1) * cpuBudgetUnitsPerMillisecond
		if vm.cpuBudgetUsed < cpuBudgetUnitsPerMillisecond {
			f.cpuNext = 2 * cpuBudgetUnitsPerMillisecond
		}
	}
	return nil
}

func (f *bframe) loopPass(kind string, iteration int) error {
	vm := f.vm
	if err := vm.ctx.Err(); err != nil {
		return err
	}
	if iteration >= maxLoopIterations && (vm.limitMode != LimitModeStrict || vm.limitCaps.CPUTimeMS < 0) {
		return fmt.Errorf("%s loop exceeded %d iterations", kind, maxLoopIterations)
	}
	vm.work.loopIterations++
	return f.charge()
}

// enterLoop is enterHeapLoop. A new loop slot grows the frame.
func (f *bframe) enterLoop() {
	f.vm.enterHeapLoop()
	f.wide = true
}

// cheap reports that the last bound still covers the frame: since then only
// scalars were stored and reported writes were added to bytes.
func (f *bframe) cheap() bool {
	b := &f.vm.hb
	if f.wide || f.everyLine || !f.pend || !b.pending || !b.valid || b.hold != 0 || b.seeds != f.seeds {
		return false
	}
	f.grown += heapDecimalSize
	est := f.est + f.times*(b.bytes-f.bytes+f.grown)
	if cap := f.vm.limitCaps.HeapSize; cap >= 0 && est > cap {
		return false
	}
	b.estimate = est
	return true
}

// estimate is heapBoundEstimate for a frame whose locals live in slots. It
// reports false when the bound has to be built first.
func (f *bframe) estimate(scope *bscope) (int, bool) {
	vm := f.vm
	b := &vm.hb
	if !b.valid || !b.staticsScanned || b.staticsGen != vm.heapStaticFlatGen ||
		!vm.heapStaticFlatOK || !vm.heapStaticRootsOK || vm.heapStaticRootsLen != len(vm.Classes) {
		return 0, false
	}
	est := vm.heapOverhead() + vm.heapStaticScalarTotal
	if f.seeds != b.seeds {
		clear(f.rooted)
		f.seeds = b.seeds
	}
	for _, i := range scope.slots {
		v := &f.s[i]
		if v.Kind == ValueInt {
			est += heapLongSize
			continue
		}
		if v.Ref != 0 && f.rooted[i] == v.Ref {
			continue
		}
		if heapContainerKind(v.Kind) {
			own := b.root(*v)
			if est += own; own == 0 {
				f.rooted[i] = v.Ref // Its size is in b.bytes now. An Id has its own in every slot.
			}
		} else {
			est += approxValueSizeSeen(*v, nil)
		}
	}
	for _, name := range f.left {
		if v, ok := f.globals[name]; ok && heapContainerKind(v.Kind) {
			est += b.root(v)
		} else if ok {
			est += approxValueSizeSeen(v, nil)
		}
	}
	if f.hasThis {
		est += b.root(f.this)
	}
	return est + b.bytes, true
}

// heapCheck is updateHeapLimit for a frame whose locals live in slots. It
// skips what the interpreter's bound would skip and otherwise writes the
// locals out and lets the interpreter measure.
func (f *bframe) heapCheck(scope *bscope) error {
	vm := f.vm
	if vm.limitMode != LimitModeStrict {
		return nil
	}
	b := &vm.hb
	if h := vm.heapLoops.trigger; h != nil {
		if !f.everyLine && h.hold == 0 && b.valid && !vm.hasDebugHooks && !heapStatementPlansOff {
			waiting := vm.heapBoundWaiting(h) + vm.heapBoundLiteral()
			if raw, ok := f.estimate(scope); ok {
				est := vm.triggerHeapBound(h, raw, waiting)
				if cap := vm.limitCaps.HeapSize; cap < 0 || est <= vm.heapBoundCeiling() {
					vm.skipTriggerHeap(h, est)
					f.wide, f.est, f.bytes, f.grown, f.times = false, est, b.bytes, 0, triggerBoundTimes
					f.pend = true
					return nil
				}
			}
		}
		f.flushExact(scope)
		f.pend = false
		err := vm.updateHeapLimitAfter(heapStatementPlan{})
		f.pend = b.pending
		return err
	}
	if !f.everyLine && b.hold == 0 {
		if est, ok := f.estimate(scope); ok {
			if cap := vm.limitCaps.HeapSize; cap < 0 || est <= cap || est <= vm.heapBoundCeiling() {
				b.skips++
				b.estimate = est
				f.wide, f.est, f.bytes, f.grown, f.times = false, est, b.bytes, 0, 1
				if b.skips == heapBoundHoldMin {
					b.backoff = 0
				}
				f.pend = true
				b.pending, b.scope, b.trigger = true, vm.Globals, nil
				b.overhead, b.entryRecords = vm.heapOverhead(), vm.inHeapSampleEntry()
				if vm.heapCheck.valid {
					vm.invalidateHeapCheckLocals()
				}
				vm.heapCheck.statics = nil
				if vm.heapAccount != nil {
					vm.heapUntrack()
				}
				return nil
			}
		}
	}
	f.flushExact(scope)
	f.pend = false
	vm.heapUntrack()
	vm.heapChanged = true
	err := vm.updateHeapLimitAfter(heapStatementPlan{})
	if b.pending {
		f.pend = true
	} else if err == nil && heapVerifyAgainstFullWalk {
		f.verifyEstimate(scope)
	}
	return err
}

// verifyEstimate compares the frame's bound with the exact figure the check
// before it measured. The package tests run this way.
func (f *bframe) verifyEstimate(scope *bscope) {
	vm := f.vm
	est, ok := f.estimate(scope)
	if ok && est < vm.limits.HeapSize && !(vm.limitCaps.HeapSize >= 0 && est > vm.heapBoundCeiling()) {
		panic(fmt.Sprintf("bound tier: heap bound %d < exact %d in %s", est, vm.limits.HeapSize, f.unit.name))
	}
}

// flushExact leaves exactly the live locals in the map, as the interpreter
// would have them. Whatever can see the map has to be preceded by it.
func (f *bframe) flushExact(scope *bscope) {
	if scope == nil {
		scope = &bscope{}
		for i := 0; i < f.unit.params; i++ {
			scope.slots = append(scope.slots, int32(i))
		}
	}
	f.wide = true
	if f.bareThis {
		f.bareThis = false
		f.globals["this"] = f.this
	}
	next := 0
	for i := range f.mapped {
		if next < len(scope.slots) && scope.slots[next] == int32(i) {
			next++
		} else if f.mapped[i] {
			f.mapped[i] = false
			f.dirty[i] = false
			name := f.unit.slots[i].name
			delete(f.globals, name)
			delete(f.types, name)
			delete(f.finals, name)
			for _, j := range scope.slots {
				// A live local can have taken over the name of an ended one.
				if f.unit.slots[j].name == name {
					f.mapped[j] = false
				}
			}
		}
	}
	for _, i := range scope.slots {
		if f.dirty[i] || !f.mapped[i] {
			f.dirty[i] = false
			f.store(i)
		}
	}
	f.anyDirty = false
}

func (f *bframe) store(i int32) {
	slot := &f.unit.slots[i]
	f.globals[slot.name] = f.s[i]
	if !f.mapped[i] {
		f.mapped[i] = true
		f.types[slot.name] = slot.typ
		if slot.final {
			if f.finals == nil {
				f.finals = make(map[string]bool)
				if f.current() {
					f.vm.finalLocals = f.finals
				}
			}
			f.finals[slot.name] = true
		} else {
			delete(f.finals, slot.name)
		}
	}
}

// flushParams stores what the caller reads back: parameters.
func (f *bframe) flushParams() {
	for i := 0; i < f.unit.params; i++ {
		if f.dirty[i] {
			f.dirty[i] = false
			f.globals[f.unit.slots[i].name] = f.s[i]
		}
	}
}

// load takes the locals back after the interpreter or native code ran.
func (f *bframe) load(site *bsite) {
	for _, i := range site.scope.refs {
		if v, ok := f.globals[f.unit.slots[i].name]; ok {
			// The repair after a call writes a collection with the type names it
			// has in another holder. A local keeps the ones it was given.
			if was := &f.s[i]; v.Ref != 0 && v.Ref == was.Ref && v.Kind == was.Kind && v.Kind != ValueObject &&
				(v.Type != was.Type || v.Static != was.Static || v.Runtime != was.Runtime) {
				v.Type, v.Static, v.Runtime = was.Type, was.Static, was.Runtime
				f.mark(i)
			}
			f.s[i] = v
		}
	}
	for _, i := range site.writes {
		if v, ok := f.globals[f.unit.slots[i].name]; ok {
			f.s[i] = v
		}
	}
	if f.hasThis {
		f.this = f.globals["this"]
	}
	f.finals = f.vm.finalLocals
	f.wide = true
	f.cpuNext = 0
	f.stale = false
}

// suspend and resume bracket a call the frame waits for without writing its
// locals out. Whatever needs them asks: see syncCaller and suspendedScopes.
func (f *bframe) suspend(site *bsite) { f.site = site }

func (f *bframe) resume(site *bsite) {
	f.site = nil
	f.vm.finalLocals = f.finals
	if f.stale {
		f.load(site)
		return
	}
	f.wide = true
	f.cpuNext = 0
}

func (f *bframe) mark(i int32) {
	f.dirty[i] = true
	f.anyDirty = true
}
