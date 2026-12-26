package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/ir"
)

// A scalar field assignment and DML result publication can also change a
// record's bookkeeping maps. In an enhanced for over disjoint record trees,
// the entire delta is the new size of that one tree minus its old size.
type heapRecordLoop struct {
	name string
	list Value
	// Each identity and physical map belongs to exactly one list element.
	// Keeping both rejects split views and maps shared under different Refs.
	refs  map[uint64]heapRowVisit
	maps  map[uintptr]heapRowVisit
	index int
	pass  int
}

type heapRowVisit struct {
	slot int
	pass int
}

func (vm *VM) startHeapRecordLoop(inst ir.Instruction, list Value) *heapRecordLoop {
	if vm.limitMode != LimitModeStrict || !vm.heapCheckCurrent(vm.work.instructions) || list.Kind != ValueList || list.Ref == 0 ||
		inst.Expr.Kind != ir.ExprVariable || !heapLocalName(inst.Expr.Name) || vm.Globals[inst.Name].Kind != "" {
		return nil
	}
	writes := false
	for _, stmt := range inst.Then {
		root, field, dotted := strings.Cut(stmt.Name, ".")
		if stmt.Op == ir.OpAssign && dotted && root == inst.Name && heapLocalName(field) ||
			stmt.Op == ir.OpDML && stmt.Expr.Kind == ir.ExprVariable && stmt.Expr.Name == inst.Name {
			writes = true
		}
	}
	if !writes {
		return nil
	}
	loop := &heapRecordLoop{name: inst.Name, list: list}
	if !loop.coversRoots(vm, false) {
		return nil
	}
	return loop
}

// Verify disjoint ownership only when the first row write is reached. Loops
// that leave before that statement have no need to examine unvisited rows.
func (loop *heapRecordLoop) claimRows(vm *VM) bool {
	loop.refs = make(map[uint64]heapRowVisit)
	loop.maps = make(map[uintptr]heapRowVisit)
	for i, row := range loop.list.Coll.GetList() {
		if row.Kind != ValueObject || row.classInstance || !vm.isSObjectLikeType(row.Type) || !loop.claim(row, i, 0, 0) {
			return false
		}
	}
	return true
}

func (loop *heapRecordLoop) coversRoots(vm *VM, bound bool) bool {
	sig := heapRootSigOf(loop.list)
	for name, v := range vm.Globals {
		if bound && name == loop.name {
			continue
		}
		if heapContainerKind(v.Kind) && heapRootSigOf(v) != sig {
			return false
		}
	}
	for _, ref := range vm.heapStaticContainers {
		if heapRootSigOf(ref.fields[ref.name].Value) != sig {
			return false
		}
	}
	return true
}

// After a write, each reachable node must still belong to the same slot or
// have been created by this statement. The assignment/DML input is scalar
// or the row itself, so it cannot import backing from another tree.
func (loop *heapRecordLoop) claim(v Value, slot, depth int, mark uint64) bool {
	if heapScalarKind(v.Kind) {
		return true
	}
	if v.Ref == 0 || v.Ref == loop.list.Ref || depth > 2 || v.fieldsShared || v.mapBackingShared || v.mapEntriesShared || v.mapKeySetSource != nil {
		return false
	}
	owner, known := loop.refs[v.Ref]
	if known && (owner.pass == loop.pass || owner.slot != slot) || !known && v.Ref <= mark {
		return false
	}
	visit := heapRowVisit{slot, loop.pass}
	loop.refs[v.Ref] = visit
	var entries map[string]Value
	switch v.Kind {
	case ValueObject:
		if depth != 0 && (v.classInstance || !platformScalarObject(v.Type)) {
			return false
		}
		entries = v.Fields
	case ValueMap:
		entries = v.Coll.GetMap()
	default:
		return false
	}
	for _, m := range [...]map[string]Value{entries, v.Coll.GetMapKeys()} {
		if m == nil {
			continue
		}
		ptr := heapMapAddr(m)
		if owner, ok := loop.maps[ptr]; ok && (owner.pass == loop.pass || owner.slot != slot) {
			return false
		}
		loop.maps[ptr] = visit
	}
	for _, child := range v.Coll.GetMapKeys() {
		if !heapScalarKind(child.Kind) {
			return false
		}
	}
	for _, child := range entries {
		if !loop.claim(child, slot, depth+1, mark) {
			return false
		}
	}
	return true
}

func (vm *VM) planLoopRow(plan *heapStatementPlan, name string) bool {
	loop := vm.heapCheck.recordLoop
	if loop == nil || loop.name != name || !loop.coversRoots(vm, true) {
		return false
	}
	row := vm.Globals[name]
	if !sameRecordHeapView(row, loop.list.Coll.GetList()[loop.index]) {
		return false
	}
	if loop.refs == nil && !loop.claimRows(vm) {
		vm.heapCheck.recordLoop = nil
		return false
	}
	plan.kind, plan.target, plan.ref = heapPlanLoopRow, name, row.Ref
	plan.before = vm.heapTreeSize(row)
	plan.staticBase = vm.heapStaticRootCharge()
	return true
}

func sameRecordHeapView(a, b Value) bool {
	return a.Kind == ValueObject && b.Kind == ValueObject && a.Ref == b.Ref && a.Type == b.Type && sameMap(a.Fields, b.Fields)
}

// A static list adds nothing of its own when a local already owns its tree.
func (vm *VM) heapStaticRootCharge() int { return vm.heapStaticScalarTotal }

func (vm *VM) assignHeapRow(name string, value Value) error {
	vm.heapCheck.rowWrite = true
	defer func() { vm.heapCheck.rowWrite = false }()
	return vm.assign(name, value)
}
