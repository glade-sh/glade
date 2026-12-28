package vm

import (
	"slices"
	"strconv"
	"strings"
	"unsafe"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
)

// Strict mode checks the heap after every statement. The full check walks
// every local and static container, so a loop that builds a list walked the
// whole list on each statement and grew quadratically. heapCheckCache keeps
// the container part of the last check, so a statement of a few provably
// simple shapes is priced from that part instead of a new walk:
//
//   - writes to scalar locals (x = 1 + y, Integer k = i * 2, i++);
//   - list.add(v) on a local List, where v is a pure scalar expression, a new
//     record with pure named arguments, or a record local;
//   - reads of plain initialized statics and stored list elements, including
//     scalar and Id arguments to a successful builtin assertion;
//   - a fresh append to the sole static list when all locals are scalars;
//   - scalar field writes and DML on a record with a proven private subtree;
//   - binding a local to a new record with pure named arguments;
//   - record.Field = pure scalar expression on a record local created since
//     the last full walk.
//
// The cache is exact or unused. It is valid only from one check to the next
// statement of the same scope, with no statement and no expression evaluated
// in between (instructions and heapEvalSeq), unless a loop condition was a
// pure scalar expression (evalHeapNeutral) or an enhanced for read a local
// List or Set or a record local's loaded child list
// (evalHeapNeutralCollection). The statement must match its shape
// before it runs (planHeapStatement) and must not run a nested statement;
// for, while, do, if, block, break and continue statements are transparent:
// they keep the cache for their nested statements and price their own check
// when nothing but pure conditions and binding cleanup followed the last
// nested check.
// Since the last full walk only priced statements ran (the window), so a
// container whose identity is newer than the walk (windowMark) was made by
// one of them and is reachable only through the local it was bound to and
// the lists it was appended to (appended). Every other statement, and every
// plan whose conditions fail after the statement, remeasures the locals.
// heapSizeAndArm can reuse the static share while the static graph is unchanged.
type heapCheckCache struct {
	regex        *regexHeapSample
	staticActive bool // inside bytecode whose effects on static containers are guarded
	// statics prices the static graph until it can have changed; see
	// heap_static_account.go.
	statics    *heapStaticWalk
	staticCall *heapStaticCall
	// sections are the open native sections (enterHeapOpaque) since the
	// innermost Apex callback.
	sections []*heapOpaqueSection
	// closed holds sections to use again (openHeapSection).
	closed []*heapOpaqueSection
	// apexCallees caches heapClassDeclares for the current class set.
	apexCallees map[heapApexKey]bool
	apexClasses int
	// deferScope and deferCount count checks of one scope that skipped
	// building an account (deferHeapAccount).
	deferScope uintptr
	deferCount int
	// captureRetry counts checks left before captureHeapStatics retries.
	captureRetry int
	valid        bool
	recordLoop   *heapRecordLoop
	rowWrite     bool
	assertionRan bool
	// scope is the Globals map of the check. It is held, not just its
	// address, so a later frame map cannot reuse the address.
	scope   map[string]Value
	evalSeq uint64
	// instructions is vm.work.instructions at the check.
	instructions int
	// containerTotal is what the locals add beyond their scalars priced by
	// value: the container-valued locals, less any long string a scalar
	// shares with another root. staticTotal is the static part. Both come
	// from the exact check.
	containerTotal int
	entryRecords   bool
	// localLong and staticLong summarise the long strings scalar roots held
	// at the exact check; the cache prices only while both are unchanged.
	localLong, staticLong heapLongSig
	staticTotal           int
	classesLen            int
	// roots holds each container-valued local at the check.
	roots map[string]heapRoot
	// windowMark is the newest value identity at the last full walk.
	windowMark uint64
	// appended holds the identity of each record local appended to a list
	// since the last full walk.
	appended map[uint64]struct{}
	// long is set when a record sized since the last full walk held a long
	// string, which another root may share; the next check walks.
	long bool
	// itemSeen is the empty visited set for sizing one record.
	itemSeen *heapVisitSet
	// priced counts checks priced from the cache, for tests.
	priced int
	// loopVars maps an enhanced for variable to the identity of the element
	// it is bound to, when that element is reachable through a list or set
	// local whose root the cache holds unchanged (noteHeapLoopBinding).
	loopVars map[string]uint64
	// walked counts checks that walked the heap in full, for tests.
	walked int
	// framed counts the locals walked by full frame checks, for tests.
	framed int
	// measured counts checks that visited the whole frame, for tests.
	measured int
}

// heapStatementPlansOff makes every strict check walk the heap. Tests compare
// both paths with it.
var heapStatementPlansOff bool

type heapRoot struct {
	sig   heapRootSig
	value Value
}

type heapRootSig struct {
	kind ValueKind
	ref  uint64
	ptr  uintptr
	n    int
}

func heapRootSigOf(value Value) heapRootSig {
	sig := heapRootSig{kind: value.Kind, ref: value.Ref}
	switch value.Kind {
	case ValueList:
		sig.n = len(value.Coll.GetList())
		sig.ptr = uintptr(unsafe.Pointer(unsafe.SliceData(value.Coll.GetList())))
	case ValueSet:
		sig.n = len(value.Coll.GetSet())
		sig.ptr = uintptr(unsafe.Pointer(unsafe.SliceData(value.Coll.GetSet())))
	case ValueMap:
		if value.mapKeySetSource != nil {
			// A key-set view's size follows its backing map; never price it
			// from a cached walk.
			return heapRootSig{}
		}
		sig.n = len(value.Coll.GetMap())
		sig.ptr = heapMapAddr(value.Coll.GetMap())
	case ValueObject:
		sig.n = len(value.Fields)
		sig.ptr = heapMapAddr(value.Fields)
	}
	return sig
}

// heapMapAddr is the address of a map's storage, zero for a nil map.
func heapMapAddr(m map[string]Value) uintptr {
	return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&m)))
}

// heapFieldsAddr is heapMapAddr for a map of fields.
func heapFieldsAddr(m map[string]Field) uintptr {
	return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&m)))
}

func heapScalarKind(kind ValueKind) bool {
	switch kind {
	case ValueNull, ValueInt, ValueDecimal, ValueBool, ValueString:
		return true
	}
	return false
}

type heapPlanKind uint8

const (
	heapPlanNone heapPlanKind = iota
	// heapPlanScalar: the statement writes scalar locals only.
	heapPlanScalar
	heapPlanAssertion
	// heapPlanAppend: the statement appends one value to a local list.
	heapPlanAppend
	heapPlanStaticAppend
	heapPlanLoopRow
	// heapPlanPut: the statement puts one new key into a local Map.
	heapPlanPut
	// heapPlanBind: the statement binds a local to a new record.
	heapPlanBind
	// heapPlanField: the statement writes a scalar field of a record local.
	heapPlanField
	// heapPlanControl: a control statement whose nested statements check
	// on their own; it evaluates only conditions, which keep the cache only
	// when pure.
	heapPlanControl
)

// heapStatementPlan is taken before a statement runs and consumed by the
// check after it.
type heapStatementPlan struct {
	kind heapPlanKind
	// target is the list, bound local or written record local.
	target string
	ref    uint64
	oldLen int
	// oldOrder is the key order length of a Map before a put.
	oldOrder int
	// staticBase is the scalar and field-name charge before a planned static write.
	staticBase int
	// shared holds the identities of Id values the statement reads from
	// record locals; the heap already counts them.
	shared []uint64
	// item names the record local an append adds, if any.
	item string
	// before is the written record's size before a field write.
	before       int
	refMark      uint64
	instructions int
}

func (vm *VM) invalidateHeapCheckCache() {
	vm.heapBoundInvalidate("reset")
	vm.heapCheck.statics = nil
	vm.invalidateHeapCheckLocals()
}

// invalidateHeapCheckLocals drops the per-statement cache but keeps the
// static snapshot, which no local pricing can make stale.
func (vm *VM) invalidateHeapCheckLocals() {
	vm.heapCheck.valid = false
	vm.heapCheck.scope = nil
	vm.heapCheck.recordLoop = nil
}

func sameScope(a, b map[string]Value) bool {
	return a != nil && b != nil && heapMapAddr(a) == heapMapAddr(b)
}

// heapCheckCurrent reports whether the cache still describes the heap: no
// statement and no unproven expression ran since the check, in this scope.
func (vm *VM) heapCheckCurrent(instructions int) bool {
	c := &vm.heapCheck
	return c.valid && c.evalSeq == vm.heapEvalSeq && c.instructions == instructions &&
		sameScope(c.scope, vm.Globals) && c.entryRecords == vm.inHeapSampleEntry()
}

// planHeapStatement classifies inst before it runs. It must be called after
// the statement's instruction count was taken.
func (vm *VM) planHeapStatement(inst ir.Instruction) heapStatementPlan {
	vm.heapCheck.rowWrite = false
	if vm.limitMode != LimitModeStrict {
		return heapStatementPlan{}
	}
	if heapStatementPlansOff || vm.heapLoops.trigger != nil {
		vm.heapCheck.valid = false
		return heapStatementPlan{}
	}
	current := vm.heapCheckCurrent(vm.work.instructions - 1)
	if heapControlOp(inst.Op) {
		if current {
			// The statement itself writes nothing, so the cache stays
			// current for its first nested statement. break and continue
			// return before any check.
			vm.heapCheck.instructions = vm.work.instructions
		} else {
			vm.heapCheck.valid = false
		}
		return heapStatementPlan{kind: heapPlanControl}
	}
	// Nested statements check and re-arm on their own; this statement's
	// check decides from the plan, never from a stale arm.
	vm.heapCheck.valid = false
	if !current {
		vm.heapCheck.recordLoop = nil
		return heapStatementPlan{}
	}
	plan := heapStatementPlan{instructions: vm.work.instructions, refMark: nextValueRef.Load()}
	switch inst.Op {
	case ir.OpAssign:
		if vm.heapScalarLocal(inst.Name) && (vm.heapPureExpr(inst.Expr) || vm.heapLeafRead(inst.Expr)) {
			plan.kind = heapPlanScalar
		} else if heapLocalName(inst.Name) && vm.heapNewRecordExpr(inst.Expr) {
			plan.kind, plan.target = heapPlanBind, inst.Name
		} else if root, field, ok := strings.Cut(inst.Name, "."); ok && heapLocalName(root) && heapLocalName(field) && vm.heapPureExpr(inst.Expr) {
			if vm.planLoopRow(&plan, root) {
				break
			}
			if before, ok := vm.heapWindowRecordSize(root); ok {
				plan.kind, plan.target, plan.before = heapPlanField, root, before
				plan.ref = vm.Globals[root].Ref
			}
		}
	case ir.OpDML:
		if (inst.Name == "insert" || inst.Name == "update") && inst.Expr.Kind == ir.ExprVariable {
			target := inst.Expr.Name
			if !vm.planLoopRow(&plan, target) {
				// A freshly bound local can own its complete result subtree
				// even with large, unrelated statics live. Nested Apex and a
				// static write invalidate the ordinary field-delta plan.
				if before, ok := vm.heapWindowRecordSize(target); ok {
					plan.kind, plan.target, plan.before = heapPlanField, target, before
					plan.ref = vm.Globals[target].Ref
				}
			}
		}
	case ir.OpDeclare:
		if inst.Expr.Kind == "" || vm.heapPureExpr(inst.Expr) || vm.heapLeafRead(inst.Expr) {
			plan.kind = heapPlanScalar
		} else if heapLocalName(inst.Name) && vm.heapNewRecordExpr(inst.Expr) {
			plan.kind, plan.target = heapPlanBind, inst.Name
		}
	case ir.OpExpr:
		if vm.heapIncrementExpr(inst.Expr) {
			plan.kind = heapPlanScalar
		} else if vm.heapAssertion(inst.Expr) {
			vm.heapCheck.assertionRan = false
			plan.kind = heapPlanAssertion
		} else if list, ok := vm.heapStaticAppendList(inst.Expr); ok {
			plan.kind, plan.ref, plan.oldLen = heapPlanStaticAppend, list.Ref, len(list.Coll.GetList())
			plan.staticBase = vm.heapStaticRootCharge()
		} else if target, item, ok := vm.heapPutTarget(inst.Expr); ok {
			m := vm.Globals[target]
			plan.kind = heapPlanPut
			plan.target, plan.item = target, item
			plan.ref = m.Ref
			plan.oldLen = len(m.Coll.GetMap())
			plan.oldOrder = len(m.Coll.GetMapOrder())
		} else if target, item, ok := vm.heapAppendTarget(inst.Expr); ok {
			list := vm.Globals[target]
			plan.kind = heapPlanAppend
			plan.target, plan.item = target, item
			plan.ref = list.Ref
			plan.oldLen = len(list.Coll.GetList())
		}
	}
	if plan.kind != heapPlanScalar && plan.kind != heapPlanAssertion && plan.kind != heapPlanLoopRow {
		vm.heapCheck.recordLoop = nil
	}
	if plan.kind == heapPlanAppend || plan.kind == heapPlanPut || plan.kind == heapPlanBind {
		plan.shared = vm.heapSharedRefs(inst.Expr, nil)
	}
	return plan
}

// heapControlOp reports the statements that run only conditions and nested
// statements. Their bindings come and go without an evaluation (loop
// variables, block locals), which the root comparison of the next check
// prices or refuses.
func heapControlOp(op ir.Op) bool {
	switch op {
	case ir.OpFor, ir.OpForEach, ir.OpWhile, ir.OpDoWhile, ir.OpIf, ir.OpBlock, ir.OpDeclGroup, ir.OpBreak, ir.OpContinue:
		return true
	}
	return false
}

func heapLocalName(name string) bool {
	return name != "" && !strings.Contains(name, ".") && !strings.EqualFold(name, "this") && !strings.EqualFold(name, "super")
}

func (vm *VM) heapScalarLocal(name string) bool {
	if !heapLocalName(name) {
		return false
	}
	value, ok := vm.Globals[name]
	return ok && heapScalarKind(value.Kind)
}

// heapRecordLocal returns a local holding a record, not a class instance.
func (vm *VM) heapRecordLocal(name string) (Value, bool) {
	if !heapLocalName(name) {
		return Value{}, false
	}
	value, ok := vm.Globals[name]
	if !ok || value.Kind != ValueObject || value.Ref == 0 || value.classInstance || !vm.isSObjectLikeType(value.Type) {
		return Value{}, false
	}
	return value, true
}

var heapPureBinaryOperators = map[string]bool{
	"+": true, "-": true, "*": true, "/": true, "%": true,
	"<": true, ">": true, "<=": true, ">=": true, "==": true, "!=": true,
	"&&": true, "||": true, "&": true, "|": true, "^": true,
	"<<": true, ">>": true, ">>>": true,
}

// heapPureExpr reports whether expr only reads literals, scalar locals and
// scalar fields of record locals (heapRecordFieldKind) through operators. Such an expression cannot run Apex code (no call, and
// scalar operands never reach equals, compareTo or toString) and writes
// nothing.
func (vm *VM) heapPureExpr(expr ir.Expr) bool {
	switch expr.Kind {
	case ir.ExprLiteral:
		return true
	case ir.ExprVariable:
		if vm.heapScalarLocal(expr.Name) || vm.heapRecordFieldKind(expr.Name) != "" {
			return true
		}
		if !heapLocalName(expr.Name) {
			return false
		}
		field, ok := vm.heapPlainStatic(expr.Name)
		return ok && heapScalarKind(field.Value.Kind)
	case ir.ExprUnary:
		switch expr.Operator {
		case "-", "!", "~":
		default:
			return false
		}
		return expr.Left != nil && vm.heapPureExpr(*expr.Left)
	case ir.ExprBinary:
		if !heapPureBinaryOperators[expr.Operator] || expr.Left == nil || expr.Right == nil {
			return false
		}
		return vm.heapPureExpr(*expr.Left) && vm.heapPureExpr(*expr.Right)
	case ir.ExprCall:
		return vm.heapPureCall(expr)
	}
	return false
}

// heapPlainStatic recognizes an initialized ordinary field of the current
// class. A local, property, initializer or instance receiver must take its
// normal execution and the conservative heap check.
func (vm *VM) heapPlainStatic(name string) (Field, bool) {
	if vm.currentClass == "" || vm.Globals["this"].Kind != "" {
		return Field{}, false
	}
	if owner, member, qualified := strings.Cut(name, "."); qualified {
		if owner != vm.currentClass || !heapLocalName(member) {
			return Field{}, false
		}
		if _, shadow := vm.lookupGlobalName(owner); shadow {
			return Field{}, false
		}
		name = member
	}
	if !heapLocalName(name) {
		return Field{}, false
	}
	if _, ok := vm.lookupGlobalName(name); ok {
		return Field{}, false
	}
	if _, _, _, ok := vm.outerLocal(name); ok {
		return Field{}, false
	}
	if _, ok := vm.lookupTriggerGlobal(name); ok {
		return Field{}, false
	}
	class, ok := vm.classEntryRaw(vm.currentClass)
	if !ok || class.lazy != nil || vm.staticInitState[class.runtimeName()] != staticInitDone {
		return Field{}, false
	}
	// Inspect the stored field without running the lookup's copy-on-write
	// and coverage hooks (the operand may later be short-circuited).
	field, ok := vm.lookupClassStaticField(&class, name, vm.currentMethod.Dependency)
	return field, ok && field.Static && !field.Property && field.Getter == nil && field.Setter == nil
}

// heapCallReceiver separates a literal receiver name from the method in both call encodings.
func heapCallReceiver(expr ir.Expr) (string, string, bool) {
	if expr.Kind != ir.ExprCall || len(expr.NamedArgs) != 0 {
		return "", "", false
	}
	if expr.Left != nil {
		return expr.Left.Name, expr.Callee, expr.Left.Kind == ir.ExprVariable
	}
	dot := strings.LastIndexByte(expr.Callee, '.')
	if dot <= 0 || dot == len(expr.Callee)-1 {
		return "", "", false
	}
	return expr.Callee[:dot], expr.Callee[dot+1:], true
}

// A single static list, with no competing container roots, is necessarily
// the first visit to its identity. Appending a fresh tree adds exactly that
// tree even when the old list contains repeated or cyclic entries.
func (vm *VM) heapStaticAppendList(expr ir.Expr) (Value, bool) {
	if len(vm.heapStaticContainers) != 1 || len(vm.heapCheck.roots) != 0 || len(expr.Args) != 1 || len(vm.currentMethod.triggerLocalMethods) != 0 {
		return Value{}, false
	}
	name, method, ok := heapCallReceiver(expr)
	if !ok || !strings.EqualFold(method, "add") {
		return Value{}, false
	}
	field, ok := vm.heapPlainStatic(name)
	if !ok || field.Value.Kind != ValueList || field.Value.Ref == 0 || field.Value.nativeListMembership {
		return Value{}, false
	}
	ref := vm.heapStaticContainers[0]
	if heapRootSigOf(field.Value) != heapRootSigOf(ref.fields[ref.name].Value) || field.StorageName != ref.name {
		return Value{}, false
	}
	arg := expr.Args[0]
	return field.Value, vm.heapPureExpr(arg) || vm.heapNewRecordExpr(arg) && vm.isSObjectLikeType(strings.TrimPrefix(arg.Callee, "new:"))
}

// Assertion arguments may read stored record scalars and Ids, including
// through a List.get. A discarded Id introduces no new reachable identity.
func (vm *VM) heapAssertion(expr ir.Expr) bool {
	name, method, ok := heapCallReceiver(expr)
	if !ok || len(vm.currentMethod.triggerLocalMethods) != 0 {
		return false
	}
	switch strings.ToLower(method) {
	case "assert", "assertequals", "assertnotequals", "istrue", "isfalse", "areequal", "arenotequal", "isnull", "isnotnull":
	default:
		return false
	}
	callee := name + "." + method
	canonical, ok := canonicalBuiltinStaticCall(callee)
	if !ok || !(strings.HasPrefix(canonical, "System.assert") || strings.HasPrefix(canonical, "Assert.")) ||
		!(strings.EqualFold(name, "System") || strings.EqualFold(name, "Assert")) {
		return false
	}
	for _, arg := range expr.Args {
		if !vm.heapPureExpr(arg) && !vm.heapLeafRead(arg) {
			return false
		}
	}
	return true
}

// heapListRead inspects the exact slot the ordinary List.get will return.
// Dynamic indices and property receivers use the ordinary heap walk.
func (vm *VM) heapListRead(expr ir.Expr) (Value, bool) {
	name, method, ok := heapCallReceiver(expr)
	if !ok || !strings.EqualFold(method, "get") || len(expr.Args) != 1 || len(vm.currentMethod.triggerLocalMethods) != 0 {
		return Value{}, false
	}
	list, local := vm.Globals[name]
	if !local {
		field, ok := vm.heapPlainStatic(name)
		if !ok {
			return Value{}, false
		}
		list = field.Value
	}
	if list.Kind != ValueList || list.classInstance {
		return Value{}, false
	}
	arg := expr.Args[0]
	var index int
	switch arg.Kind {
	case ir.ExprVariable:
		value := vm.Globals[arg.Name]
		if value.Kind != ValueInt || !heapLocalName(arg.Name) {
			return Value{}, false
		}
		index = int(value.Int)
	case ir.ExprLiteral:
		n, err := strconv.Atoi(arg.Value)
		if err != nil {
			return Value{}, false
		}
		index = n
	default:
		return Value{}, false
	}
	if index < 0 || index >= len(list.Coll.GetList()) {
		return Value{}, false
	}
	return list.Coll.GetList()[index], true
}

func (vm *VM) heapLeafRead(expr ir.Expr) bool {
	var record Value
	var field string
	switch {
	case expr.Kind == ir.ExprVariable:
		root, member, ok := strings.Cut(expr.Name, ".")
		if !ok || !heapLocalName(root) {
			return false
		}
		record, field = vm.Globals[root], member
	case expr.Kind == ir.ExprCall && strings.HasPrefix(expr.Callee, "__field:") && expr.Left != nil:
		indexed, ok := vm.heapListRead(*expr.Left)
		if !ok {
			return false
		}
		record, field = indexed, strings.TrimPrefix(expr.Callee, "__field:")
	default:
		indexed, ok := vm.heapListRead(expr)
		return ok && heapScalarKind(indexed.Kind)
	}
	if !heapLocalName(field) || record.Kind != ValueObject || record.classInstance || record.projectClass || !vm.isSObjectLikeType(record.Type) || vm.resolveSObjectFieldName(record.Type, field) != field {
		return false
	}
	if value, present := record.Fields[field]; present {
		return heapScalarKind(value.Kind) || (value.Kind == ValueObject && value.Type == "Id" && !value.classInstance)
	}
	// An unset primary Id on a before-insert record reads as a typed null.
	_, def, ok := vm.sObjectFieldDefinition(record.Type, field)
	return ok && def.Type == storage.FieldID && !looksManagedQualifiedType(record.Type)
}

// heapRecordFieldKind recognizes a stored scalar on a record local. Such
// reads do not take the lazy field paths that fill in the record backing.
func (vm *VM) heapRecordFieldKind(name string) ValueKind {
	root, field, ok := strings.Cut(name, ".")
	if !ok || !heapLocalName(root) || !heapLocalName(field) {
		return ""
	}
	record, ok := vm.heapRecordLocal(root)
	if !ok {
		return ""
	}
	if value, present := record.Fields[field]; present && heapScalarKind(value.Kind) &&
		vm.packageTwinFieldName(record, field) == field && vm.resolveSObjectFieldName(record.Type, field) == field {
		return value.Kind
	}
	return ""
}

// heapSharedIDRead matches root.Field on a record local whose field holds an
// Id value, which the walk counts as a container with its own identity. Such
// a read returns the stored object, which stays reachable through the record,
// so a value that holds it adds nothing for it. It returns the identity.
func (vm *VM) heapSharedIDRead(expr ir.Expr) (uint64, bool) {
	if expr.Kind != ir.ExprVariable {
		return 0, false
	}
	root, field, ok := strings.Cut(expr.Name, ".")
	if !ok || !heapLocalName(root) || !heapLocalName(field) {
		return 0, false
	}
	record, ok := vm.heapRecordLocal(root)
	if !ok {
		return 0, false
	}
	value, present := record.Fields[field]
	if !present || value.Kind != ValueObject || value.Type != "Id" || value.Ref == 0 || value.classInstance ||
		value.fieldsShared || len(value.Fields) != 1 {
		return 0, false
	}
	if value.Ref > vm.heapCheck.windowMark {
		// An Id made since the last walk is reachable only through its
		// record, whose drop or rewrite is priced as taking it along.
		return 0, false
	}
	for _, text := range value.Fields {
		if text.Kind != ValueString {
			return 0, false
		}
	}
	if vm.resolveSObjectFieldName(record.Type, field) != field {
		return 0, false
	}
	return value.Ref, true
}

// heapArgExpr is a pure scalar expression or a shared Id read.
func (vm *VM) heapArgExpr(expr ir.Expr) bool {
	if vm.heapPureExpr(expr) {
		return true
	}
	_, ok := vm.heapSharedIDRead(expr)
	return ok
}

// heapSharedRefs collects the identities of the shared Id reads in the direct
// operands of a planned statement's expression.
func (vm *VM) heapSharedRefs(expr ir.Expr, out []uint64) []uint64 {
	if ref, ok := vm.heapSharedIDRead(expr); ok {
		return append(out, ref)
	}
	if expr.Kind == ir.ExprCall {
		for _, arg := range expr.Args {
			if ref, ok := vm.heapSharedIDRead(arg); ok {
				out = append(out, ref)
			}
		}
		for _, named := range expr.NamedArgs {
			if ref, ok := vm.heapSharedIDRead(named.Expr); ok {
				out = append(out, ref)
			}
		}
	}
	return out
}

// heapPureStaticCalls are builtin static calls with a scalar result that run
// no Apex code and leave reachable values unchanged. The first heap probe's
// own charge is read separately by heapOverhead after the statement.
var heapPureStaticCalls = map[string]bool{
	"limits.getheapsize": true, "limits.getlimitheapsize": true,
	"math.mod": true, "math.abs": true, "math.min": true, "math.max": true,
	"math.floor": true, "math.ceil": true, "math.round": true, "math.signum": true,
}

// heapPureStringMethods are String methods with a scalar result.
var heapPureStringMethods = map[string]bool{
	"length": true, "isempty": true, "isblank": true, "isnotblank": true,
}

// heapPureCall matches a call of a pure builtin on pure arguments: the static
// calls above, size() and isEmpty() on a local List, Set or Map, and the
// String methods above on a local String. None runs Apex code, and every
// result is a scalar. An error (null receiver, divide by zero) leaves the
// cache to lapse, as for any other unproven expression.
func (vm *VM) heapPureCall(expr ir.Expr) bool {
	if len(expr.NamedArgs) != 0 {
		return false
	}
	for _, arg := range expr.Args {
		if !vm.heapPureExpr(arg) {
			return false
		}
	}
	if len(vm.currentMethod.triggerLocalMethods) != 0 {
		return false
	}
	receiverName, method, ok := heapCallReceiver(expr)
	if !ok {
		return false
	}
	if canonical, builtin := canonicalBuiltinStaticCall(receiverName + "." + method); builtin {
		if _, local := vm.Globals[receiverName]; local || vm.hasRuntimeReceiver(receiverName) {
			return false
		}
		return heapPureStaticCalls[strings.ToLower(canonical)] && vm.shouldUseBuiltinStaticPrecedence(receiverName+"."+method, canonical)
	}
	if !heapLocalName(receiverName) {
		return false
	}
	receiver, ok := vm.Globals[receiverName]
	if !ok || receiver.classInstance {
		return false
	}
	method = strings.ToLower(method)
	switch receiver.Kind {
	case ValueList, ValueSet, ValueMap:
		return len(expr.Args) == 0 && (method == "size" || method == "isempty")
	case ValueString:
		return heapPureStringMethods[method]
	}
	return false
}

// heapNewRecordExpr matches new T(Field = pure, ...): a constructor call with
// pure named arguments only. Whether T built a record is checked on the
// result.
func (vm *VM) heapNewRecordExpr(expr ir.Expr) bool {
	if expr.Kind != ir.ExprCall || !strings.HasPrefix(expr.Callee, "new:") || len(expr.Args) != 0 || expr.Left != nil {
		return false
	}
	for _, named := range expr.NamedArgs {
		if !vm.heapArgExpr(named.Expr) {
			return false
		}
	}
	return true
}

// heapIncrementExpr matches x++, x--, ++x and --x on a scalar local.
func (vm *VM) heapIncrementExpr(expr ir.Expr) bool {
	if expr.Kind != ir.ExprCall || len(expr.Args) != 0 || len(expr.NamedArgs) != 0 {
		return false
	}
	if !strings.HasPrefix(expr.Callee, "__postfix:") && !strings.HasPrefix(expr.Callee, "__prefix:") {
		return false
	}
	return expr.Left != nil && expr.Left.Kind == ir.ExprVariable && vm.heapScalarLocal(expr.Left.Name)
}

// heapAppendTarget matches name.add(arg) on a local List with an identity,
// where arg is a pure scalar expression, a new record expression or a record
// local. It returns the list local and the record local, if any.
func (vm *VM) heapAppendTarget(expr ir.Expr) (string, string, bool) {
	if expr.Kind != ir.ExprCall || len(expr.Args) != 1 || len(expr.NamedArgs) != 0 || len(vm.currentMethod.triggerLocalMethods) != 0 {
		return "", "", false
	}
	receiverName, method, ok := heapCallReceiver(expr)
	if !ok {
		return "", "", false
	}
	if expr.Left == nil {
		if _, builtin := canonicalBuiltinStaticCall(expr.Callee); builtin {
			return "", "", false
		}
	}
	if !strings.EqualFold(method, "add") || !heapLocalName(receiverName) {
		return "", "", false
	}
	receiver, ok := vm.Globals[receiverName]
	if !ok || receiver.Kind != ValueList || receiver.Ref == 0 || receiver.nativeListMembership {
		return "", "", false
	}
	arg := expr.Args[0]
	if vm.heapArgExpr(arg) || vm.heapNewRecordExpr(arg) {
		return receiverName, "", true
	}
	if arg.Kind == ir.ExprVariable && arg.Name != receiverName {
		if _, ok := vm.heapRecordLocal(arg.Name); ok {
			return receiverName, arg.Name, true
		}
	}
	return "", "", false
}

// heapPutTarget matches name.put(key, value) on a local Map with an identity
// and its own key storage, where key is a pure scalar expression and value is
// a pure scalar expression, a new record expression or a record local. It
// returns the map local and the record local, if any.
func (vm *VM) heapPutTarget(expr ir.Expr) (string, string, bool) {
	if expr.Kind != ir.ExprCall || len(expr.Args) != 2 || len(expr.NamedArgs) != 0 || len(vm.currentMethod.triggerLocalMethods) != 0 {
		return "", "", false
	}
	receiverName, method, ok := heapCallReceiver(expr)
	if !ok {
		return "", "", false
	}
	if expr.Left == nil {
		if _, builtin := canonicalBuiltinStaticCall(expr.Callee); builtin {
			return "", "", false
		}
	}
	if !strings.EqualFold(method, "put") || !heapLocalName(receiverName) {
		return "", "", false
	}
	receiver, ok := vm.Globals[receiverName]
	if !ok || receiver.Kind != ValueMap || receiver.Ref == 0 || receiver.classInstance || receiver.Coll.GetMap() == nil ||
		receiver.mapKeySetSource != nil || receiver.mapEntriesShared || receiver.mapBackingShared ||
		len(receiver.Coll.GetMapOrder()) != len(receiver.Coll.GetMap()) || len(receiver.Fields) != 0 {
		return "", "", false
	}
	if !vm.heapArgExpr(expr.Args[0]) {
		return "", "", false
	}
	arg := expr.Args[1]
	if vm.heapArgExpr(arg) || vm.heapNewRecordExpr(arg) {
		return receiverName, "", true
	}
	if arg.Kind == ir.ExprVariable && arg.Name != receiverName {
		if _, ok := vm.heapRecordLocal(arg.Name); ok {
			return receiverName, arg.Name, true
		}
	}
	return "", "", false
}

// heapWindowRecordSize sizes a record local whose every container was made
// in the window, so the record is its subtree's only way in.
func (vm *VM) heapWindowRecordSize(name string) (int, bool) {
	record, ok := vm.heapRecordLocal(name)
	if !ok || !heapFreshTree(record, vm.heapCheck.windowMark, 0) {
		return 0, false
	}
	return vm.heapTreeSize(record), true
}

// heapTreeSize sizes a record subtree on its own, as the full walk counts it
// when nothing else reaches the subtree.
func (vm *VM) heapTreeSize(value Value) int {
	c := &vm.heapCheck
	if c.itemSeen == nil {
		c.itemSeen = newHeapVisitSet()
	}
	c.itemSeen.entryRecords = c.entryRecords
	vm.heapQueueableRoots.visit(c.itemSeen)
	size := approxValueSizeSeen(value, c.itemSeen)
	c.long = c.long || c.itemSeen.long
	if c.itemSeen.size() > 64 {
		c.itemSeen = nil
	} else {
		c.itemSeen.clear()
	}
	return size
}

// evalHeapNeutral evaluates a loop or if condition. A pure scalar condition
// keeps the strict heap cache current; any other expression leaves it to
// lapse.
func (vm *VM) evalHeapNeutral(expr ir.Expr, result *Result) (Value, error) {
	if vm.limitMode != LimitModeStrict || !vm.heapCheckCurrent(vm.work.instructions) || !vm.heapPureExpr(expr) {
		return vm.eval(expr, result)
	}
	instructions := vm.work.instructions
	value, err := vm.eval(expr, result)
	if err == nil && vm.work.instructions == instructions && vm.heapCheck.valid {
		vm.heapCheck.evalSeq = vm.heapEvalSeq
	}
	return value, err
}

// evalHeapNeutralCollection evaluates the iterable of an enhanced for. A
// local List or Set read writes nothing and runs no Apex code, so it keeps the
// strict heap cache current like a pure condition.
func (vm *VM) evalHeapNeutralCollection(expr ir.Expr, elementType string, result *Result) (Value, error) {
	if vm.limitMode != LimitModeStrict || expr.Kind != ir.ExprVariable || !vm.heapCheckCurrent(vm.work.instructions) {
		return vm.evalExpression(expr, evalOptions{iterationType: elementType}, result)
	}
	if !heapLocalName(expr.Name) {
		return vm.evalHeapNeutralChildRead(expr, result)
	}
	local, ok := vm.Globals[expr.Name]
	if !ok || (local.Kind != ValueList && local.Kind != ValueSet) || local.Ref == 0 || local.classInstance {
		return vm.eval(expr, result)
	}
	instructions := vm.work.instructions
	value, err := vm.eval(expr, result)
	if err == nil && vm.work.instructions == instructions && vm.heapCheck.valid {
		vm.heapCheck.evalSeq = vm.heapEvalSeq
	}
	return value, err
}

// heapChildListField matches root.Field where root is a record local whose
// field map already holds a loaded child relationship List under that exact,
// canonical name, like heapRecordFieldRead does for scalars. It returns the
// record and the stored list.
func (vm *VM) heapChildListField(name string) (Value, Value, bool) {
	root, field, ok := strings.Cut(name, ".")
	if !ok || !heapLocalName(root) || !heapLocalName(field) || len(vm.currentMethod.triggerLocalMethods) != 0 {
		return Value{}, Value{}, false
	}
	record, ok := vm.heapRecordLocal(root)
	if !ok || record.projectClass || record.fieldsShared {
		return Value{}, Value{}, false
	}
	stored, present := record.Fields[field]
	if !present || stored.Kind != ValueList || stored.Ref == 0 || stored.classInstance ||
		vm.resolveSObjectFieldName(record.Type, field) != field || !vm.sObjectChildRelationshipField(record.Type, field) {
		return Value{}, Value{}, false
	}
	return record, stored, true
}

// heapSameElements reports whether list holds, slot by slot, the values
// stored holds: the shallow copy a child relationship read returns.
func heapSameElements(list, stored Value) bool {
	if list.Kind != ValueList || len(list.Coll.GetList()) != len(stored.Coll.GetList()) {
		return false
	}
	for i, item := range list.Coll.GetList() {
		if item.Ref != stored.Coll.GetList()[i].Ref || item.Kind != stored.Coll.GetList()[i].Kind ||
			heapMapAddr(item.Fields) != heapMapAddr(stored.Coll.GetList()[i].Fields) {
			return false
		}
	}
	return true
}

// evalHeapNeutralChildRead evaluates record.Children as the iterable of an
// enhanced for (heapChildListField). The read returns a shallow copy of the
// stored list; nothing holds the copy, and its elements stay reachable
// through the record, so the heap is unchanged. The cache stays current only
// when the read evidently took that path: no nested expression or statement
// ran, the record and its stored list kept their identity and storage, and
// the result holds exactly the stored elements.
func (vm *VM) evalHeapNeutralChildRead(expr ir.Expr, result *Result) (Value, error) {
	record, stored, ok := vm.heapChildListField(expr.Name)
	if !ok {
		return vm.eval(expr, result)
	}
	root, field, _ := strings.Cut(expr.Name, ".")
	recordSig, storedSig := heapRootSigOf(record), heapRootSigOf(stored)
	instructions, seq := vm.work.instructions, vm.heapEvalSeq
	value, err := vm.eval(expr, result)
	if err != nil || vm.work.instructions != instructions || vm.heapEvalSeq != seq+1 || !vm.heapCheck.valid {
		return value, err
	}
	after, ok := vm.heapRecordLocal(root)
	if !ok || after.Ref != record.Ref || heapRootSigOf(after) != recordSig {
		return value, err
	}
	now, present := after.Fields[field]
	if !present || now.Ref != stored.Ref || heapRootSigOf(now) != storedSig || !heapSameElements(value, now) {
		return value, err
	}
	vm.heapCheck.evalSeq = vm.heapEvalSeq
	return value, err
}

// noteHeapLoopBinding records that an enhanced for bound name to element,
// taken one by one from the list or set local source. The element is then
// reachable through source, which the cache holds unchanged, so the loop
// variable adds its name and nothing else to the heap, and loses nothing when
// it moves to the next element or leaves. Any other binding is left to the
// root comparison, which walks.
//
// The source may also be record.Children (heapChildListField): the iterable is
// then a shallow copy of the list the record local holds, and the element is
// the one that list holds in the same slot, so it is reachable through the
// record, which the cache holds unchanged.
func (vm *VM) noteHeapLoopBinding(name string, source ir.Expr, iterable, element Value, index int) {
	c := &vm.heapCheck
	delete(c.loopVars, name)
	if vm.limitMode != LimitModeStrict || heapStatementPlansOff || source.Kind != ir.ExprVariable ||
		!heapContainerKind(element.Kind) || element.Ref == 0 || element.mapKeySetSource != nil || !vm.heapCheckCurrent(vm.work.instructions) {
		return
	}
	if heapLocalName(source.Name) {
		local, ok := vm.Globals[source.Name]
		root, had := c.roots[source.Name]
		if !ok || !had || local.Ref != iterable.Ref || root.sig != heapRootSigOf(local) || root.sig.kind == "" {
			return
		}
	} else {
		record, stored, ok := vm.heapChildListField(source.Name)
		if !ok || iterable.Kind != ValueList || iterable.Ref == stored.Ref || index < 0 || index >= len(stored.Coll.GetList()) {
			return
		}
		rootName, _, _ := strings.Cut(source.Name, ".")
		root, had := c.roots[rootName]
		held := stored.Coll.GetList()[index]
		// The record is either the unchanged root the cache holds or the
		// element an enclosing enhanced for bound it to since the check
		// (heapLoopBound), which its own source holds unchanged.
		counted := had && root.sig == heapRootSigOf(record) && root.sig.kind != "" && root.value.Ref == record.Ref ||
			vm.heapLoopBound(rootName, record)
		if !counted || held.Ref != element.Ref || held.Kind != element.Kind || heapMapAddr(held.Fields) != heapMapAddr(element.Fields) {
			return
		}
	}
	if c.loopVars == nil {
		c.loopVars = make(map[string]uint64)
	}
	if c.appended == nil {
		c.appended = make(map[uint64]struct{})
	}
	c.loopVars[name] = element.Ref
	// Dropping the variable's value, or rebinding the name, loses nothing.
	c.appended[element.Ref] = struct{}{}
}

// heapLoopBound reports whether value is the element the enhanced for
// variable name is bound to.
func (vm *VM) heapLoopBound(name string, value Value) bool {
	ref, ok := vm.heapCheck.loopVars[name]
	return ok && value.Ref != 0 && value.Ref == ref
}

// heapSizeFromPlan prices the heap after a planned statement from the cache.
// It returns false, leaving the cache as it was, when any condition of the
// plan does not hold.
func (vm *VM) heapSizeFromPlan(plan heapStatementPlan) (int, bool) {
	c := &vm.heapCheck
	switch {
	case plan.kind == heapPlanNone || plan.kind == heapPlanAssertion && !c.assertionRan:
		return 0, false
	case plan.kind == heapPlanControl:
		// Only checks, pure conditions and binding cleanup since the last
		// nested check.
		if !vm.heapCheckCurrent(vm.work.instructions) {
			return 0, false
		}
	case vm.work.instructions != plan.instructions || !sameScope(c.scope, vm.Globals):
		return 0, false
	}
	rowDelta := 0
	staticDelta := 0
	if plan.kind == heapPlanLoopRow || plan.kind == heapPlanStaticAppend {
		if !vm.heapStaticRootsOK || vm.heapStaticRootsLen != len(vm.Classes) {
			return 0, false
		}
		if !vm.heapStaticFlatOK {
			vm.buildStaticHeapFlat()
		}
		staticDelta = vm.heapStaticRootCharge() - plan.staticBase
	}
	if plan.kind == heapPlanLoopRow {
		loop := c.recordLoop
		row := vm.Globals[plan.target]
		if loop == nil || row.Ref != plan.ref || !sameRecordHeapView(row, loop.list.Coll.GetList()[loop.index]) {
			return 0, false
		}
		loop.pass++
		if !loop.coversRoots(vm, true) || !loop.claim(row, loop.index, 0, plan.refMark) {
			return 0, false
		}
		rowDelta = vm.heapTreeSize(row) - plan.before
	}
	if plan.kind == heapPlanStaticAppend {
		if len(vm.heapStaticContainers) != 1 {
			return 0, false
		}
		ref := vm.heapStaticContainers[0]
		list := ref.fields[ref.name].Value
		if list.Kind != ValueList || list.Ref != plan.ref || len(list.Coll.GetList()) != plan.oldLen+1 {
			return 0, false
		}
		size, ok := vm.heapFreshItemSize(list.Coll.GetList()[plan.oldLen], plan.refMark, nil)
		if !ok {
			return 0, false
		}
		staticDelta += heapSlotSize + size
	}
	if !vm.heapStaticFlatOK || !vm.heapStaticRootsOK || vm.heapStaticRootsLen != len(vm.Classes) || c.classesLen != len(vm.Classes) {
		return 0, false
	}
	delta := rowDelta
	var targetSig, targetOld heapRootSig
	var appendedRef uint64
	added := 0
	switch plan.kind {
	case heapPlanAppend:
		target, ok := vm.Globals[plan.target]
		old, had := c.roots[plan.target]
		if !ok || !had || target.Kind != ValueList || target.Ref != plan.ref || old.sig.ref != plan.ref ||
			old.sig.n != plan.oldLen || len(target.Coll.GetList()) != plan.oldLen+1 {
			return 0, false
		}
		item := target.Coll.GetList()[plan.oldLen]
		delta += heapSlotSize
		if plan.item != "" {
			// The record is already counted through its local, which the
			// root comparison below requires unchanged.
			local, ok := c.roots[plan.item]
			if item.Kind != ValueObject || !((ok && item.Ref == local.value.Ref) || vm.heapLoopBound(plan.item, item)) {
				return 0, false
			}
			appendedRef = item.Ref
		} else {
			size, ok := vm.heapFreshItemSize(item, plan.refMark, plan.shared)
			if !ok {
				return 0, false
			}
			delta += size
		}
		targetSig, targetOld = heapRootSigOf(target), old.sig
	case heapPlanPut:
		target, ok := vm.Globals[plan.target]
		old, had := c.roots[plan.target]
		if !ok || !had || target.Kind != ValueMap || target.Ref != plan.ref || old.sig.ref != plan.ref ||
			old.sig.n != plan.oldLen || len(target.Coll.GetMap()) != plan.oldLen+1 || len(target.Coll.GetMapOrder()) != plan.oldOrder+1 ||
			heapRootSigOf(target).ptr != old.sig.ptr {
			return 0, false
		}
		key := target.Coll.GetMapOrder()[plan.oldOrder]
		item, present := target.Coll.GetMap()[key]
		if !present {
			return 0, false
		}
		delta += heapMapEntrySize
		if k := target.Coll.GetMapKeys()[key]; heapObjectKey(k) {
			if !heapIDHandle(k) {
				return 0, false
			}
			delta += heapHandleSize
		} else {
			delta += heapMapKeySize(key)
		}
		if plan.item != "" {
			local, ok := c.roots[plan.item]
			if item.Kind != ValueObject || !((ok && item.Ref == local.value.Ref) || vm.heapLoopBound(plan.item, item)) {
				return 0, false
			}
			appendedRef = item.Ref
		} else {
			size, ok := vm.heapFreshItemSize(item, plan.refMark, plan.shared)
			if !ok {
				return 0, false
			}
			delta += size
		}
		targetSig, targetOld = heapRootSigOf(target), old.sig
	case heapPlanBind:
		bound, ok := vm.Globals[plan.target]
		if !ok || bound.Kind != ValueObject {
			return 0, false
		}
		size, ok := vm.heapFreshItemSize(bound, plan.refMark, plan.shared)
		if !ok {
			return 0, false
		}
		delta += size
		if old, had := c.roots[plan.target]; had {
			dropped, ok := vm.heapDroppedSize(old.value)
			if !ok {
				return 0, false
			}
			delta -= dropped
		}
	case heapPlanField:
		record, ok := vm.heapRecordLocal(plan.target)
		if !ok || record.Ref != plan.ref {
			return 0, false
		}
		after, ok := vm.heapWindowRecordSize(plan.target)
		if !ok {
			return 0, false
		}
		delta += after - plan.before
	}
	scalarTotal, containers := 0, 0
	var localLong heapLongSig
	var changed [4]string
	changes := changed[:0]
	for name, value := range vm.Globals {
		if !heapContainerKind(value.Kind) {
			if heapLongString(value) {
				localLong.add(value.Text)
			}
			scalarTotal += approxValueSizeSeen(value, nil)
			continue
		}
		containers++
		sig := heapRootSigOf(value)
		if sig.kind == "" {
			return 0, false
		}
		old, had := c.roots[name]
		switch {
		case plan.kind == heapPlanBind && name == plan.target:
			// Priced above.
		case !(plan.kind == heapPlanField && name == plan.target) && vm.heapLoopBound(name, value):
			// An enhanced for variable: its element is counted through the
			// iterable, so only a new name adds to the heap.
			if had && sig == old.sig {
				continue
			}
			if !had {
				added++
			} else {
				// The root held another value: the previous element, which
				// the iterable still holds, or a value the body bound to the
				// variable, which leaves the heap with it.
				dropped, ok := vm.heapDroppedSize(old.value)
				if !ok {
					return 0, false
				}
				delta -= dropped
			}
		case !had:
			return 0, false
		case sig == old.sig && !(plan.kind == heapPlanField && name == plan.target):
			continue
		case sig == old.sig:
			// A field write in place.
		case (plan.kind == heapPlanAppend || plan.kind == heapPlanPut) && value.Ref == plan.ref && sig == targetSig && old.sig == targetOld:
			// An alias of the appended list shares its new storage.
		case plan.kind == heapPlanField && name == plan.target && value.Ref == old.value.Ref:
			// Priced above; the write may give the record new storage.
		default:
			return 0, false
		}
		changes = append(changes, name)
	}
	expected := len(c.roots) + added
	if plan.kind == heapPlanBind {
		if _, had := c.roots[plan.target]; !had {
			expected++
		}
	}
	var departed []string
	if containers != expected {
		// A local that left scope (a block exit) takes its name with it, and
		// its value when nothing else reaches it.
		for name, old := range c.roots {
			if _, live := vm.Globals[name]; live {
				continue
			}
			dropped, ok := vm.heapDroppedSize(old.value)
			if !ok {
				return 0, false
			}
			delta -= dropped
			departed = append(departed, name)
		}
		if containers != expected-len(departed) {
			return 0, false
		}
	}
	if c.long || localLong != c.localLong || vm.heapStaticLongSig != c.staticLong {
		// A long string joined, left or moved between roots, or a sized
		// record held one: what it shares is only known to the walk.
		return 0, false
	}
	// Commit.
	for _, name := range departed {
		delete(c.roots, name)
	}
	for _, name := range changes {
		value := vm.Globals[name]
		c.roots[name] = heapRoot{sig: heapRootSigOf(value), value: value}
	}
	if appendedRef != 0 {
		if c.appended == nil {
			c.appended = make(map[uint64]struct{})
		}
		c.appended[appendedRef] = struct{}{}
	}
	c.staticTotal += staticDelta
	c.containerTotal += delta
	c.priced++
	return scalarTotal + c.containerTotal + c.staticTotal + vm.heapOverhead(), true
}

// heapDroppedSize is what the heap loses when a local stops holding value: a
// record appended in the window to a list loses nothing, since that list
// local cannot leave or change without the check walking (a list is never
// priced as dropped), and a record made in the window and never appended
// loses its whole size. Anything else is not priced.
func (vm *VM) heapDroppedSize(value Value) (int, bool) {
	if value.Kind != ValueObject || value.Ref == 0 {
		return 0, false
	}
	if _, ok := vm.heapCheck.appended[value.Ref]; ok {
		return 0, true
	}
	if !heapFreshTree(value, vm.heapCheck.windowMark, 0) {
		return 0, false
	}
	return vm.heapTreeSize(value), true
}

// heapFreshItemSize sizes a value that cannot already be reachable: a scalar,
// or a record created during the statement. Every container in the record,
// the record included, must carry an identity newer than refMark, so no part
// of it was reachable before the statement and the full walk counts all of
// it. Records of a loaded schema hold their own bookkeeping maps, which
// qualify the same way.
func (vm *VM) heapFreshItemSize(item Value, refMark uint64, shared []uint64) (int, bool) {
	if heapScalarKind(item.Kind) {
		return approxValueSizeSeen(item, nil), !heapLongString(item)
	}
	if item.Kind == ValueObject && item.Type == "Id" && item.Ref != 0 && slices.Contains(shared, item.Ref) {
		// An Id read from a record local, which holds only its text.
		return heapHandleSize, true
	}
	if item.Kind != ValueObject || item.classInstance || !vm.isSObjectLikeType(item.Type) || !heapFreshTreeShared(item, refMark, 0, shared) {
		return 0, false
	}
	c := &vm.heapCheck
	if c.itemSeen == nil {
		c.itemSeen = newHeapVisitSet()
	}
	for _, ref := range shared {
		c.itemSeen.visitRef(ref, heapObjectBit)
	}
	c.itemSeen.entryRecords = c.entryRecords
	vm.heapQueueableRoots.visit(c.itemSeen)
	size := approxValueSizeSeen(item, c.itemSeen)
	c.long = c.long || c.itemSeen.long
	if c.itemSeen.size() > 64 {
		c.itemSeen = nil
	} else {
		c.itemSeen.clear()
	}
	return size, true
}

// heapFreshTree reports whether every container under value has an identity
// newer than refMark and holds no shared or derived storage.
func heapFreshTree(value Value, refMark uint64, depth int) bool {
	return heapFreshTreeShared(value, refMark, depth, nil)
}

// heapFreshTreeShared is heapFreshTree where an Id value named in shared
// also qualifies: a record takes its text and any other slot its handle.
func heapFreshTreeShared(value Value, refMark uint64, depth int, shared []uint64) bool {
	if heapScalarKind(value.Kind) {
		return true
	}
	if value.Kind == ValueObject && value.Type == "Id" && value.Ref != 0 && slices.Contains(shared, value.Ref) {
		return true
	}
	if !heapContainerKind(value.Kind) || depth > 4 || value.Ref <= refMark ||
		value.fieldsShared || value.mapEntriesShared || value.mapBackingShared || value.mapKeySetSource != nil {
		return false
	}
	switch value.Kind {
	case ValueObject:
		for _, child := range value.Fields {
			if !heapFreshTreeShared(child, refMark, depth+1, shared) {
				return false
			}
		}
	case ValueList:
		for _, child := range value.Coll.GetList() {
			if !heapFreshTreeShared(child, refMark, depth+1, shared) {
				return false
			}
		}
	case ValueSet:
		for _, child := range value.Coll.GetSet() {
			if !heapFreshTreeShared(child, refMark, depth+1, shared) {
				return false
			}
		}
	case ValueMap:
		for _, child := range value.Coll.GetMap() {
			if !heapFreshTreeShared(child, refMark, depth+1, shared) {
				return false
			}
		}
	}
	return true
}

// heapSizeAndArm measures the live locals and statics and records the split
// the cache prices later statements from.
func (vm *VM) heapSizeAndArm() int {
	c := &vm.heapCheck
	c.framed += len(vm.Globals)
	c.measured++
	c.recordLoop = nil
	c.valid = false
	if c.roots == nil {
		c.roots = make(map[string]heapRoot)
	} else {
		clear(c.roots)
	}
	clear(c.appended)
	clear(c.loopVars)
	c.long = false
	c.windowMark = nextValueRef.Load()
	// The static snapshot is captured separately below, so read the frame
	// state directly: a snapshot priced by frame is stale in another frame.
	entryRecords := vm.inHeapSampleEntry()
	if c.statics != nil && c.statics.byFrame && c.entryRecords != entryRecords {
		c.statics = nil
	}
	c.entryRecords = entryRecords
	if !vm.heapStaticFlatOK || !vm.heapStaticRootsOK || vm.heapStaticRootsLen != len(vm.Classes) {
		vm.buildStaticHeapFlat()
	}
	canReuse := !heapStatementPlansOff && !vm.hasDebugHooks
	snapshot := c.statics
	if !canReuse {
		snapshot = nil
	} else if snapshot == nil {
		snapshot = vm.captureHeapStatics()
	}
	seen := vm.heapSeenScratch()
	seen.describeShares = vm.describeTokenShares
	if snapshot != nil {
		seen.staticWalk = snapshot
		seen.staticStrings = snapshot.strings
	}
	localTotal, scalarByValue := 0, 0
	c.localLong = heapLongSig{}
	for name, value := range vm.Globals {
		localTotal += approxValueSizeSeen(value, seen)
		if heapContainerKind(value.Kind) {
			c.roots[name] = heapRoot{sig: heapRootSigOf(value), value: value}
			continue
		}
		if heapLongString(value) {
			c.localLong.add(value.Text)
			scalarByValue += len(value.Text)
		} else {
			scalarByValue += approxValueSizeSeen(value, nil)
		}
	}
	var statics int
	ok := true
	if snapshot != nil && !seen.conflict {
		statics = snapshot.total
		c.priced++
	} else {
		if snapshot != nil {
			seen.clear()
			vm.heapQueueableRoots.visit(seen)
			seen.entryRecords = c.entryRecords
			seen.describeShares = vm.describeTokenShares
			localTotal = heapLocalSize(vm.Globals, seen)
		}
		// While a separate capture waits to retry, try one during this same
		// walk. A long local string or an identity already claimed by a
		// local prevents it.
		if snapshot == nil && canReuse && c.captureRetry != 0 && len(vm.heapStaticContainers) != 0 && len(seen.strings) == 0 {
			seen.staticWalk = &heapStaticWalk{views: make(map[uint64]heapStaticView)}
			seen.captureStatic = true
		}
		statics, ok = vm.staticHeapSize(seen)
		c.walked++
		if ok && seen.captureStatic && !seen.conflict {
			c.statics = seen.staticWalk
			c.statics.total, c.statics.strings = statics, seen.strings
			seen.strings = nil
		}
	}
	vm.releaseHeapSeen(seen)
	if !ok {
		c.scope = nil
		return vm.heapSizeOver(vm.heapStaticRootMaps())
	}
	total := localTotal + statics + vm.heapOverhead()
	if heapVerifyAgainstFullWalk {
		vm.verifyHeapSize(total)
	}
	c.containerTotal, c.staticTotal, c.classesLen = localTotal-scalarByValue, statics, len(vm.Classes)
	c.staticLong = vm.heapStaticLongSig
	vm.armHeapCheck()
	return total
}

// heapStaticCaptureRetry is how many checks wait after a failed separate
// capture before the next one, so a static graph that cannot be captured costs
// at most one extra walk per that many checks.
const heapStaticCaptureRetry = 64

// captureHeapStatics walks the static graph alone and keeps the result as
// the snapshot. Walking it apart from the locals lets a local hold a static
// record or collection: the statement walk then counts that part once, in
// the snapshot total, as the reuse path always does.
func (vm *VM) captureHeapStatics() *heapStaticWalk {
	c := &vm.heapCheck
	if len(vm.heapStaticContainers) == 0 {
		return nil
	}
	if c.captureRetry > 0 {
		c.captureRetry--
		return nil
	}
	seen := vm.heapSeenScratch()
	seen.describeShares = vm.describeTokenShares
	seen.staticWalk = &heapStaticWalk{views: make(map[uint64]heapStaticView)}
	seen.captureStatic = true
	total, ok := vm.staticHeapSize(seen)
	var snapshot *heapStaticWalk
	if ok && !seen.conflict {
		snapshot = seen.staticWalk
		snapshot.total, snapshot.strings = total, seen.strings
		seen.strings = nil
	} else {
		c.captureRetry = heapStaticCaptureRetry
	}
	c.walked++
	vm.releaseHeapSeen(seen)
	c.statics = snapshot
	return snapshot
}

func (vm *VM) armHeapCheck() {
	c := &vm.heapCheck
	c.valid = true
	c.scope = vm.Globals
	c.evalSeq = vm.heapEvalSeq
	c.instructions = vm.work.instructions
}
