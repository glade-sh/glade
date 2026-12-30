package vm

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/glade-sh/glade/internal/ir"
)

// bindBody binds a method body. A unit with a reason stays in the interpreter.
func (vm *VM) bindBody(method *Method) *bunit {
	unit := &bunit{name: method.Name, params: len(method.Params)}
	// Every VM runs the unit, so no question may be answered from the locals of
	// the frame that happens to run now.
	globals, types := vm.Globals, vm.VarTypes
	vm.Globals, vm.VarTypes = make(map[string]Value), make(map[string]string)
	defer func() { vm.Globals, vm.VarTypes = globals, types }()
	class := method.ClassName
	if class == "" {
		class = classNameFromMethod(method.Name)
	}
	// The closures keep the binder, so it gets a copy: the caller's method
	// stays on the caller's stack.
	own := *method
	c := &binder{vm: vm, method: &own, class: class, source: method.Program.Source, unit: unit}
	for _, param := range method.Params {
		if c.peek(param.Name) {
			c.refuse("duplicate parameter")
		}
		typ := vm.resolveTypeNameInClass(vm.methodTypeResolutionClass(method), param.Type)
		c.declare(param.Name, typ, param.Final)
	}
	if c.reason == "" {
		c.scan(method.Program.Instructions)
	}
	if c.reason == "" {
		unit.body = c.block(method.Program.Instructions, false)
	}
	for i := range unit.slots {
		if unit.slots[i].typ != "?" && c.misses[foldKey(unit.slots[i].name)] {
			c.refuse("name used outside its local's scope")
		}
	}
	if c.reason == "" {
		c.reason = c.sharedName()
	}
	unit.reason = c.reason
	if unit.reason != "" {
		unit.body, unit.slots = nil, nil
	} else {
		unit.plain = vm.plainMethod(&own, unit)
	}
	if boundReportPath != "" {
		boundReport.units.Store(unit, true)
	}
	// Closures keep the binder. It must not keep the machine.
	c.vm, c.method, c.visible, c.scope, c.outermost, c.misses, c.alone, c.types, c.caught = nil, nil, nil, nil, nil, nil, nil, nil, nil
	return unit
}

func (c *binder) declare(name, typ string, final bool) int32 {
	slot := bslot{name: name, typ: typ, final: final}
	slot.static = c.vm.resolveTypeNameInClass(c.class, typ)
	slot.kind = c.kindOf(slot.static)
	slot.ref = !scalarKind(slot.kind)
	c.unit.slots = append(c.unit.slots, slot)
	i := int32(len(c.unit.slots) - 1)
	c.visible = append(c.visible, i)
	c.scope = nil
	return i
}

// scan refuses bodies whose locals something outside the frame's own names can
// read: dynamic queries bind them by name, also after their block ended.
func (c *binder) scan(body []ir.Instruction) {
	dynamic, nested := false, false
	var expr func(e *ir.Expr)
	expr = func(e *ir.Expr) {
		if e == nil {
			return
		}
		if e.Kind == ir.ExprCall {
			lower := strings.TrimPrefix(strings.ToLower(e.Callee), "system.")
			if strings.HasPrefix(lower, "database.") || strings.HasPrefix(lower, "search.") {
				if strings.Contains(lower, "query") || strings.Contains(lower, "cursor") || strings.HasPrefix(lower, "search.") {
					dynamic = true
				}
			}
			if strings.HasSuffix(lower, "getheapsize") {
				c.refuse("reads the heap")
			}
		}
		expr(e.Left)
		expr(e.Right)
		for i := range e.Args {
			expr(&e.Args[i])
		}
		for i := range e.NamedArgs {
			expr(&e.NamedArgs[i].Expr)
		}
	}
	var walk func(body []ir.Instruction, depth int)
	walk = func(body []ir.Instruction, depth int) {
		for i := range body {
			inst := &body[i]
			if depth > 0 && inst.Op == ir.OpDeclare || inst.Op == ir.OpForEach || inst.Op == ir.OpFor && (inst.Init != nil || len(inst.Inits) != 0) || len(inst.Catches) != 0 || len(inst.Catch) != 0 {
				nested = true
			}
			expr(&inst.Expr)
			inner := depth + 1
			if inst.Op == ir.OpDeclGroup {
				inner = depth
			}
			if inst.Init != nil {
				walk([]ir.Instruction{*inst.Init}, 0)
			}
			if inst.Update != nil {
				walk([]ir.Instruction{*inst.Update}, 0)
			}
			walk(inst.Inits, 0)
			walk(inst.Updates, 0)
			walk(inst.Then, inner)
			walk(inst.Else, inner)
			walk(inst.Catch, inner)
			for j := range inst.Catches {
				walk(inst.Catches[j].Body, inner)
			}
			walk(inst.Finally, inner)
			for j := range inst.Cases {
				for k := range inst.Cases[j].Exprs {
					expr(&inst.Cases[j].Exprs[k])
				}
				walk(inst.Cases[j].Body, inner)
			}
		}
	}
	walk(body, 0)
	if dynamic && nested {
		c.refuse("may bind locals by name")
	}
}

// block binds statements. With scoped set, their locals end with it.
func (c *binder) block(body []ir.Instruction, scoped bool) []bline {
	mark := len(c.visible)
	if scoped {
		c.depth++
		defer func() { c.depth-- }()
	}
	c.level++
	defer func() { c.level-- }()
	lines := make([]bline, 0, len(body))
	for i := range body {
		if c.level == 1 {
			c.outermost = c.current()
		}
		lines = append(lines, c.statement(&body[i]))
	}
	if scoped && len(c.visible) != mark {
		c.visible = c.visible[:mark]
		c.scope = nil
	}
	return lines
}

// balone is a set of names that nothing else in a body may have: of locals that
// stay in the frame of the interpreter after their statement, see leaves. Another
// local, a field or a class of that name would meet them there.
type balone struct {
	why    string
	names  []string
	inside map[string]int // how often the statements that hold them have a name
}

func (c *binder) keepAlone(why string, names []string, inside ...ir.Instruction) {
	if len(names) == 0 {
		return
	}
	a := balone{why: why, names: names, inside: map[string]int{}}
	for i := range inside {
		usedNames(&inside[i], a.inside)
	}
	c.alone = append(c.alone, a)
}

// caughtNames counts how often the catch clauses of a statement have the name of
// their own variable.
func caughtNames(inst *ir.Instruction, caught map[string]int) {
	for _, clause := range vmCatchClauses(*inst) {
		names, key := map[string]int{}, foldKey(clause.Name)
		usedNames(&ir.Instruction{Op: ir.OpTry, Catches: []ir.CatchClause{clause}}, names)
		caught[key] += names[key]
	}
	forEachStatement(inst, func(inner *ir.Instruction) { caughtNames(inner, caught) })
}

// sharedName says why the body has to stay in the interpreter, if something in
// it has a name that has to be alone.
func (c *binder) sharedName() string {
	if len(c.alone) == 0 && len(c.caught) == 0 {
		return ""
	}
	used, caught := map[string]int{}, map[string]int{}
	for i := range c.method.Program.Instructions {
		usedNames(&c.method.Program.Instructions[i], used)
		caughtNames(&c.method.Program.Instructions[i], caught)
	}
	for _, param := range c.method.Params {
		used[foldKey(param.Name)]++
	}
	for _, a := range c.alone {
		for _, name := range a.names {
			if key := foldKey(name); used[key] > a.inside[key] {
				return a.why
			}
		}
	}
	for _, key := range c.caught {
		if used[key] > caught[key] {
			return "name of a catch variable"
		}
	}
	return ""
}

func (c *binder) statement(inst *ir.Instruction) bline {
	line := bline{heap: true, before: c.current()}
	line.line, line.col = c.vm.currentMethod.sourcePosition(c.vm.sourceLineColumnCached(c.source, inst.Pos))
	line.run = c.run(inst, &line)
	line.scope = c.current()
	return line
}

func (c *binder) run(inst *ir.Instruction, line *bline) bstmt {
	switch inst.Op {
	case ir.OpDeclare:
		return c.declaration(inst, line)
	case ir.OpAssign:
		return c.assignment(inst, line)
	case ir.OpExpr:
		if inst.Expr.Kind == ir.ExprCall && (strings.HasPrefix(inst.Expr.Callee, "__prefix:") || strings.HasPrefix(inst.Expr.Callee, "__postfix:")) {
			return c.bridgeStatement(inst, "increment")
		}
		in := c.expr(&inst.Expr).val
		return func(f *bframe) bsig {
			var v Value
			if err := in(f, &v); err != nil {
				return f.fail(err)
			}
			return bNone
		}
	case ir.OpReturn:
		return c.returned(inst)
	case ir.OpBlock:
		body := c.block(inst.Then, true)
		line.heap = heapful(body)
		return c.nested(body)
	case ir.OpDeclGroup:
		body := c.block(inst.Then, false)
		line.heap = heapful(body)
		return c.nested(body)
	case ir.OpIf:
		return c.branch(inst, line)
	case ir.OpWhile:
		return c.while(inst, line)
	case ir.OpDoWhile:
		return c.doWhile(inst, line)
	case ir.OpFor:
		return c.loop(inst, line)
	case ir.OpForEach:
		return c.each(inst)
	case ir.OpBreak:
		return func(*bframe) bsig { return bBreak }
	case ir.OpContinue:
		return func(*bframe) bsig { return bContinue }
	case ir.OpThrow:
		if inst.Expr.Kind != "" {
			return c.throw(inst)
		}
	case ir.OpTry:
		return c.try(inst)
	case ir.OpSwitch:
		return c.choose(inst)
	}
	return c.bridgeStatement(inst, "statement "+string(inst.Op))
}

// bridgeStatement runs one statement in the interpreter. The caller has
// charged it, so the nested program must not charge it again.
func (c *binder) bridgeStatement(inst *ir.Instruction, what string) bstmt {
	c.note(what)
	site := c.ownSite()
	c.walkStatement(inst, site)
	c.leaves(inst, site)
	program, method := oneStatement(inst, c.source), c.outermost
	return func(f *bframe) bsig {
		f.bridged(what)
		vm := f.vm
		f.flushExact(site.scope)
		// The nested run counts the statement; take the charge back.
		vm.work.instructions--
		vm.cpuBudgetUsed--
		vm.contextPollCount = max(vm.contextPollCount-1, 0)
		out, err := vm.executeProgram(program, f.result)
		f.pend = vm.hb.pending
		f.load(site)
		f.keepLeft(site)
		f.returns = method
		return f.outcome(out, err)
	}
}

// oneStatement is a program of one statement. It has a copy: the interpreter
// keeps answers about a body by the address of its first instruction, and this
// is not the body that starts there.
func oneStatement(inst *ir.Instruction, source string) ir.Program {
	return ir.Program{Instructions: []ir.Instruction{*inst}, Source: source}
}

// leaves settles what becomes of the locals inside a statement that the
// interpreter runs. System.runAs and the loop over an Iterable have no scope of
// their own there: their locals stay in the frame, and their names have to be
// alone. A body that leaves such locals in an inner block goes to the
// interpreter as well.
func (c *binder) leaves(inst *ir.Instruction, site *bsite) {
	for _, name := range site.loose {
		site.left = append(site.left, name)
	}
	slices.Sort(site.left)
	c.keepAlone("name of a local left by the interpreter", site.left, *inst)
	if c.depth > 0 && len(site.loose) != 0 {
		c.refuse("locals left in an inner block")
	}
}

func (f *bframe) keepLeft(site *bsite) {
	for _, name := range site.left {
		if _, ok := f.globals[name]; ok && !slices.Contains(f.left, name) {
			f.left = append(f.left, name)
		}
	}
}

// declaredNames collects the locals a statement and its blocks declare.
func declaredNames(inst *ir.Instruction, names map[string]string) {
	note := func(name string) {
		if name != "" {
			names[foldKey(name)] = name
		}
	}
	switch inst.Op {
	case ir.OpDeclare, ir.OpForEach:
		note(inst.Name)
	case ir.OpTry:
		if len(inst.Catch) != 0 {
			note(inst.Name)
		}
	}
	for i := range inst.Catches {
		note(inst.Catches[i].Name)
	}
	for i := range inst.Cases {
		for _, expr := range inst.Cases[i].Exprs {
			if _, binding, ok := switchTypeCase(expr); ok {
				note(binding)
			}
		}
	}
	forEachStatement(inst, func(inner *ir.Instruction) { declaredNames(inner, names) })
}

// usedNames counts every name of a statement: the locals it declares, the roots
// of what it reads, writes and calls, and all words of a query, which can bind
// them.
func usedNames(inst *ir.Instruction, names map[string]int) {
	note := func(name string) {
		root, _, _ := strings.Cut(name, ".")
		names[foldKey(root)]++
	}
	if len(inst.Catches) == 0 {
		note(inst.Name) // Otherwise that of the first clause.
	}
	var expr func(e *ir.Expr)
	expr = func(e *ir.Expr) {
		if e == nil {
			return
		}
		switch {
		case e.Kind == ir.ExprSOQL:
			for _, word := range strings.FieldsFunc(e.Value+" "+e.Name, func(r rune) bool { return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
				note(word)
			}
		case e.Name != "":
			note(e.Name)
		}
		_, target, special := strings.Cut(e.Callee, ":")
		if special {
			note(target)
		} else {
			note(e.Callee)
		}
		expr(e.Left)
		expr(e.Right)
		for i := range e.Args {
			expr(&e.Args[i])
		}
		for i := range e.NamedArgs {
			expr(&e.NamedArgs[i].Expr)
		}
	}
	expr(&inst.Expr)
	for i := range inst.Catches {
		note(inst.Catches[i].Name)
	}
	for i := range inst.Cases {
		for j := range inst.Cases[i].Exprs {
			expr(&inst.Cases[i].Exprs[j])
			if _, binding, ok := switchTypeCase(inst.Cases[i].Exprs[j]); ok {
				note(binding)
			}
		}
	}
	forEachStatement(inst, func(inner *ir.Instruction) { usedNames(inner, names) })
}

// forEachStatement visits the statements directly inside inst.
func forEachStatement(inst *ir.Instruction, visit func(*ir.Instruction)) {
	all := func(body []ir.Instruction) {
		for i := range body {
			visit(&body[i])
		}
	}
	if inst.Init != nil {
		visit(inst.Init)
	}
	if inst.Update != nil {
		visit(inst.Update)
	}
	all(inst.Inits)
	all(inst.Updates)
	all(inst.Then)
	all(inst.Else)
	if len(inst.Catches) == 0 {
		all(inst.Catch) // Otherwise the body of the first clause.
	}
	for i := range inst.Catches {
		all(inst.Catches[i].Body)
	}
	all(inst.Finally)
	for i := range inst.Cases {
		all(inst.Cases[i].Body)
	}
}

func (f *bframe) outcome(out execOutcome, err error) bsig {
	if err != nil {
		return f.fail(err)
	}
	switch out.signal {
	case signalReturn:
		f.out = out.value
		return bReturn
	case signalBreak:
		return bBreak
	case signalContinue:
		return bContinue
	case signalThrow:
		f.out, f.stack = out.thrown, out.thrownStack
		return bThrow
	}
	return bNone
}

// walkStatement notes names and writes of a bridged statement. Locals it
// declares itself never reach a slot.
func (c *binder) walkStatement(inst *ir.Instruction, site *bsite) {
	if inst == nil {
		return
	}
	mark := len(c.visible)
	hide := func(name, typ string) {
		// A nested declaration hides a miss of the same name in its block.
		if name != "" {
			if typ != "" {
				typ = c.vm.resolveTypeNameInClass(c.class, typ)
			}
			c.unit.slots = append(c.unit.slots, bslot{name: name, typ: "?", static: typ, ref: true})
			c.visible = append(c.visible, int32(len(c.unit.slots)-1))
		}
	}
	// A counting loop's variable is in scope for its condition as well.
	if inst.Init != nil && inst.Init.Op == ir.OpDeclare {
		hide(inst.Init.Name, inst.Init.Type)
	}
	for i := range inst.Inits {
		if inst.Inits[i].Op == ir.OpDeclare {
			hide(inst.Inits[i].Name, inst.Inits[i].Type)
		}
	}
	if inst.Op == ir.OpRunAs || inst.Op == ir.OpForEach && !c.overCollection(&inst.Expr) {
		if site.loose == nil {
			site.loose = map[string]string{}
		}
		for i := range inst.Then {
			declaredNames(&inst.Then[i], site.loose)
		}
	}
	c.walk(&inst.Expr, site)
	if inst.Op == ir.OpAssign {
		root, _, _ := strings.Cut(inst.Name, ".")
		if i, ok := c.local(root); ok {
			site.writes = append(site.writes, i)
		}
	}
	c.walkStatement(inst.Init, site)
	for i := range inst.Inits {
		c.walkStatement(&inst.Inits[i], site)
	}
	if inst.Op == ir.OpForEach {
		hide(inst.Name, inst.Type)
	}
	body := func(body []ir.Instruction) {
		inner := len(c.visible)
		for i := range body {
			if body[i].Op == ir.OpDeclare {
				hide(body[i].Name, body[i].Type)
			}
			if body[i].Op == ir.OpDeclGroup {
				for j := range body[i].Then {
					hide(body[i].Then[j].Name, body[i].Then[j].Type)
				}
			}
			c.walkStatement(&body[i], site)
		}
		c.visible = c.visible[:inner]
	}
	c.walkStatement(inst.Update, site)
	for i := range inst.Updates {
		c.walkStatement(&inst.Updates[i], site)
	}
	body(inst.Then)
	body(inst.Else)
	for i := range inst.Catches {
		inner := len(c.visible)
		hide(inst.Catches[i].Name, "")
		body(inst.Catches[i].Body)
		c.visible = c.visible[:inner]
	}
	if len(inst.Catch) != 0 {
		inner := len(c.visible)
		hide(inst.Name, "")
		body(inst.Catch)
		c.visible = c.visible[:inner]
	}
	body(inst.Finally)
	for i := range inst.Cases {
		for j := range inst.Cases[i].Exprs {
			c.walk(&inst.Cases[i].Exprs[j], site)
		}
		body(inst.Cases[i].Body)
	}
	c.visible = c.visible[:mark]
	c.scope = nil
}

// overCollection reports a for each over a query, a List or a Set. Everything
// else can be an Iterable of the project.
func (c *binder) overCollection(e *ir.Expr) bool {
	if e.Kind == ir.ExprSOQL || databaseQueryCall(*e) {
		return true
	}
	kind := c.kindOf(c.vm.declaredType(e, c))
	return kind == bkList || kind == bkSet
}

func heapful(blocks ...[]bline) bool {
	for _, lines := range blocks {
		for i := range lines {
			if lines[i].heap {
				return true
			}
		}
	}
	return false
}

func (c *binder) nested(body []bline) bstmt {
	return func(f *bframe) bsig { return f.block(body) }
}

func (c *binder) declaration(inst *ir.Instruction, line *bline) bstmt {
	typ, name := inst.Type, inst.Name
	if c.peek(name) {
		c.refuse("shadowed local")
	}
	hasInit := inst.Expr.Kind != ""
	if inst.Final && !hasInit {
		c.refuse("final local without a value")
	}
	if hasInit && (inst.Expr.Kind == ir.ExprSOQL || paymentFlowContextInitializer(typ, inst.Expr) || strings.HasPrefix(strings.ToLower(typ), "commercepayments")) {
		c.note("declare query")
		site := c.ownSite()
		c.walk(&inst.Expr, site)
		i := c.declare(name, typ, inst.Final)
		program := oneStatement(inst, c.source)
		return func(f *bframe) bsig {
			f.bridged("declare query")
			vm := f.vm
			f.flushExact(site.scope)
			vm.work.instructions--
			vm.cpuBudgetUsed--
			vm.contextPollCount = max(vm.contextPollCount-1, 0)
			out, err := vm.executeProgram(program, f.result)
			f.pend = vm.hb.pending
			f.load(site)
			if v, ok := vm.Globals[name]; ok {
				f.s[i] = v
				f.mapped[i] = true
			}
			return f.outcome(out, err)
		}
	}
	var x bexpr
	if hasInit {
		x = c.expr(&inst.Expr)
	}
	i := c.declare(name, typ, inst.Final)
	kind, ref := c.unit.slots[i].kind, c.unit.slots[i].ref
	literal := inst.Expr.Kind == ir.ExprLiteral
	if !hasInit {
		return func(f *bframe) bsig {
			coerced, err := f.vm.coerceLiteralDeclaration(inst.Type, Null, false)
			if err != nil {
				return f.fail(fmt.Errorf("%s %s: %w", inst.Type, inst.Name, err))
			}
			coerced.Static = inst.Type
			f.s[i] = coerced
			f.mark(i)
			f.grown += heapLongSize
			return bNone
		}
	}
	quick, in := c.quick(i, x), x.val
	long := kind == bkLong || strings.EqualFold(typ, "Object")
	return func(f *bframe) bsig {
		if quick != nil && quick(f) {
			return bNone
		}
		var v Value
		if err := in(f, &v); err != nil {
			return f.fail(err)
		}
		v = plainNull(v)
		if !f.unchanged(kind, inst.Type, &v) {
			coerced, err := f.vm.coerceLiteralDeclaration(inst.Type, v, literal)
			if err != nil {
				return f.fail(fmt.Errorf("%s %s: %w", inst.Type, inst.Name, err))
			}
			v = coerced
		}
		v.Static = inst.Type
		f.s[i] = v
		f.mark(i)
		f.wide = f.wide || ref
		if long {
			f.noteLong(&v)
		}
		return bNone
	}
}

func (f *bframe) noteLong(v *Value) {
	vm := f.vm
	if isLongIntValue(*v) && !vm.limits.heapLocalLongUsed && vm.inHeapSampleEntry() {
		vm.limits.heapLocalLongUsed = true
	}
}

func (f *bframe) unchanged(kind bkind, typ string, v *Value) bool {
	return f.vm.boundUnchanged(kind, typ, v)
}

// boundUnchanged reports that coercing v to typ returns v as it is. typ has to
// be the name the interpreter would coerce with: the declared one for a local,
// which for a short class name stores the value differently than the resolved
// one. The package tests compare every answer with the long way.
func (vm *VM) boundUnchanged(kind bkind, typ string, v *Value) bool {
	if !vm.boundFits(kind, typ, v) {
		return false
	}
	if typeContextVerify {
		vm.verifyStoredUnchanged(typ, *v)
	}
	return true
}

// boundFits answers for scalars itself. For containers and objects it asks the
// interpreter's shortcut, which knows which declarations are rewritten.
func (vm *VM) boundFits(kind bkind, typ string, v *Value) bool {
	if v.numericOrigin != 0 {
		return false
	}
	switch kind {
	case bkInteger:
		return v.Kind == ValueInt && v.Type == ""
	case bkLong:
		return isLongIntValue(*v)
	case bkBoolean:
		return v.Kind == ValueBool && v.Type == ""
	case bkString:
		return plainString(v)
	case bkList:
		return v.Kind == ValueList && vm.storesUnchanged(typ, v)
	case bkSet:
		return v.Kind == ValueSet && vm.storesUnchanged(typ, v)
	case bkMap:
		return v.Kind == ValueMap && plainMap(v) && vm.storesUnchanged(typ, v)
	case bkOther:
		return v.Kind == ValueObject && v.Runtime == "" && vm.storesUnchanged(typ, v)
	}
	return false
}

func (f *bframe) setIntLocal(i int32, n int64) {
	s := &f.s[i]
	if s.Kind == ValueInt && s.numericOrigin == 0 && s.Type == "" {
		s.Int = n
	} else {
		*s = Value{Kind: ValueInt, Int: n, Static: f.unit.slots[i].typ}
	}
	f.dirty[i] = true
	f.anyDirty = true
}

// quick stores a scalar lane straight into a local of the same type.
func (c *binder) quick(i int32, x bexpr) func(*bframe) bool {
	slot := c.unit.slots[i]
	typ := slot.typ
	switch slot.kind {
	case bkInteger:
		if in := x.i; in != nil && !x.long {
			return func(f *bframe) bool {
				v, ok := in(f)
				if !ok {
					return false
				}
				f.setIntLocal(i, v)
				return true
			}
		}
	case bkLong:
		if in := x.i; in != nil && x.long {
			return func(f *bframe) bool {
				v, ok := in(f)
				if !ok {
					return false
				}
				f.s[i] = Value{Kind: ValueInt, Int: v, Type: "Long", Static: typ}
				f.mark(i)
				f.noteLong(&f.s[i])
				return true
			}
		}
	case bkBoolean:
		if in := x.b; in != nil {
			return func(f *bframe) bool {
				v, ok := in(f)
				if !ok {
					return false
				}
				f.s[i] = Value{Kind: ValueBool, Bool: v, Static: typ}
				f.mark(i)
				return true
			}
		}
	case bkString:
		if in := x.s; in != nil {
			return func(f *bframe) bool {
				if f.vm.heapMaySample {
					return false // Preserve the full Value, including a literal marker.
				}
				v, ok := in(f)
				if !ok {
					return false
				}
				f.s[i] = Value{Kind: ValueString, Text: v, Static: typ}
				f.mark(i)
				f.grown += len(v)
				return true
			}
		}
	}
	return nil
}

func (c *binder) assignment(inst *ir.Instruction, line *bline) bstmt {
	if inst.Expr.Kind == ir.ExprSOQL || strings.EqualFold(inst.Expr.Callee, "new:commercepayments.PaymentGatewayContext") {
		return c.bridgeStatement(inst, "assign query")
	}
	x := c.expr(&inst.Expr)
	in, store := x.val, c.store(inst.Name)
	i, local := int32(-1), false
	if !strings.Contains(inst.Name, ".") {
		i, local = c.local(inst.Name)
	}
	if local {
		if quick := c.quick(i, x); quick != nil {
			kind := c.unit.slots[i].kind
			// Overwriting one of these leaves the frame as large as it was.
			line.heap = kind != bkInteger && kind != bkBoolean
			return func(f *bframe) bsig {
				if quick(f) {
					return bNone
				}
				if s := &f.s[i]; s.Kind == ValueObject || s.Kind == ValueString {
					if err := f.incrementFault(inst); err != nil {
						return f.fail(err)
					}
				}
				var v Value
				if err := in(f, &v); err != nil {
					return f.fail(err)
				}
				if err := store(f, &v); err != nil {
					return f.fail(err)
				}
				return bNone
			}
		}
	}
	checks := inst.Expr.Kind == ir.ExprBinary && inst.Expr.Operator == "+" && inst.Expr.Right.Kind == ir.ExprLiteral
	// A call without arguments can hand back a heap reading; assigned to an
	// Integer local that holds a number, it counts as overwriting that read.
	reads := local && inst.Expr.Kind == ir.ExprCall && len(inst.Expr.Args) == 0 && canonicalApexScalarType(c.unit.slots[max(i, 0)].typ) == "Integer"
	return func(f *bframe) bsig {
		if checks && local {
			if err := f.incrementFault(inst); err != nil {
				return f.fail(err)
			}
		}
		previousReads := f.vm.limits.heapSampleCount
		var v Value
		if err := in(f, &v); err != nil {
			return f.fail(err)
		}
		if reads && previousReads == f.vm.limits.heapOverwriteCount && f.vm.limits.heapSampleCount == previousReads+1 &&
			v.numericOrigin == heapSampleOrigin+numericValueOrigin(previousReads) && f.s[i].Kind == ValueInt {
			f.vm.limits.heapOverwriteCount++
		}
		if err := store(f, &v); err != nil {
			return f.fail(err)
		}
		return bNone
	}
}

func (f *bframe) incrementFault(inst *ir.Instruction) error {
	f.flushExact(f.scope)
	return f.vm.localConstantIncrementFault(*inst)
}

// store binds an assignment target.
func (c *binder) store(name string) func(*bframe, *Value) error {
	root, _, dotted := strings.Cut(name, ".")
	i, local := c.local(root)
	site := c.site()
	if local && !dotted {
		slot := c.unit.slots[i]
		if slot.final {
			c.refuse("final local assigned")
		}
		kind, typ, ref := slot.kind, slot.typ, slot.ref
		long := kind == bkLong || ref
		return func(f *bframe, v *Value) error {
			out := plainNull(*v)
			if !f.unchanged(kind, typ, &out) {
				coerced, err := f.vm.coerceAssignable(typ, out)
				if err != nil {
					return fmt.Errorf("%s: %w", name, err)
				}
				out = coerced
			}
			out.Static = typ
			f.s[i] = out
			f.mark(i)
			f.wide = f.wide || ref
			f.grown += len(out.Text) + heapDecimalSize
			if long {
				f.noteLong(&out)
			}
			return nil
		}
	}
	target, fields := c.target(name, i, local)
	links := c.links(len(fields))
	parts := strings.Split(name, ".")
	var static bstatics
	return func(f *bframe, v *Value) error {
		// Storing a container or an object updates what else holds it, so the
		// map has to be exact and is read back.
		shares := isRefKind(v)
		if shares {
			f.flushExact(site.scope)
		}
		checks := f.vm.boundVerifyNow() && f.vm.boundVerified%2 == 0
		if s := static.at(f); s != nil && checks {
			if _, _, want, ok := s.stored(f, v); ok {
				f.flushExact(site.scope)
				err := f.vm.assign(name, *v)
				f.load(site)
				s.verifyStored(f, v, &want, err)
				return err
			}
		}
		if s := static.at(f); s != nil && s.write(f, v) {
			f.wide = true
			if shares {
				f.load(site)
			}
			return nil
		}
		if target != nil {
			object := target(f)
			last := len(links) - 1
			for k := 0; k < last && object != nil; k++ {
				if links[k].at(object) == nil {
					links[k].learn(f, object, fields[k])
				}
				object = links[k].read(f, object, fields[k])
			}
			if object != nil && checks {
				if _, want, ok := links[last].stored(f, object, v, fields[last]); ok {
					written := *object
					f.flushExact(site.scope)
					err := f.vm.assign(name, *v)
					f.load(site)
					links[last].verifyStored(&written, v, &want, err)
					return err
				}
			}
			if object != nil && links[last].write(f, object, v, fields[last]) {
				if shares {
					f.load(site)
				}
				return nil
			}
		}
		if boundStatsOn {
			f.bridged("store: " + f.missedStore(static.at(f), target, links, fields, v))
		}
		f.bridgedName("store "+map[bool]string{true: "path", false: "field"}[local], name)
		f.flushExact(site.scope)
		err := f.vm.assign(name, *v)
		f.load(site)
		if err == nil && target == nil && !local && len(parts) <= 2 && static.at(f) == nil && !strings.EqualFold(parts[0], "super") {
			if s := f.vm.boundStatic(c.class, parts); s != nil && !s.getter {
				static.add(f, s)
			}
		}
		if err == nil && target != nil {
			object := target(f)
			for k, field := range fields {
				if object == nil {
					break
				}
				links[k].learn(f, object, field)
				object = links[k].read(f, object, field)
			}
		}
		return err
	}
}

// target finds the object an assignment to a dotted or implicit name starts
// at, and the fields below it.
func (c *binder) target(name string, root int32, local bool) (bref, []string) {
	parts := strings.Split(name, ".")
	switch {
	case local:
		return func(f *bframe) *Value { return &f.s[root] }, parts[1:]
	case c.method.IsStatic:
		return nil, nil
	case strings.EqualFold(parts[0], "this"):
		if len(parts) == 1 {
			return nil, nil
		}
		return func(f *bframe) *Value { return &f.this }, parts[1:]
	case strings.EqualFold(parts[0], "super"):
		return nil, nil
	}
	if field, _, ok := c.vm.lookupField(c.class, parts[0]); !ok || field.Static || c.vm.hidesInstanceField(c.class, parts[0]) {
		return nil, nil
	}
	return func(f *bframe) *Value {
		if !f.hasThis {
			return nil
		}
		return &f.this
	}, parts
}

func (c *binder) returned(inst *ir.Instruction) bstmt {
	scope, method := c.current(), c.outermost
	if inst.Expr.Kind == "" {
		return func(f *bframe) bsig {
			f.out = Null
			f.scope, f.returns = scope, method
			if err := f.heapCheck(scope); err != nil {
				return f.fail(err)
			}
			return bReturn
		}
	}
	if inst.Expr.Kind == ir.ExprSOQL {
		return c.bridgeStatement(inst, "return query")
	}
	in := c.expr(&inst.Expr).val
	return func(f *bframe) bsig {
		if err := in(f, &f.out); err != nil {
			return f.fail(err)
		}
		f.scope, f.returns = scope, method
		if err := f.heapCheck(scope); err != nil {
			return f.fail(err)
		}
		return bReturn
	}
}

func (c *binder) branch(inst *ir.Instruction, line *bline) bstmt {
	test, pure := c.test(&inst.Expr, "if condition")
	yes := c.block(inst.Then, true)
	no := c.block(inst.Else, true)
	line.heap = !pure || heapful(yes, no)
	return func(f *bframe) bsig {
		ok, err := test(f)
		if err != nil {
			return f.fail(err)
		}
		body := no
		if ok {
			body = yes
		}
		relay := f.vm.limits.heapSampleCount != 0 && f.vm.keepsRelayText()
		sig := f.block(body)
		if relay && sig == bNone && len(body) != 0 {
			before, after := body[0].before.slots, body[len(body)-1].scope.slots
			if len(after) > len(before) {
				for _, i := range after[len(before):] {
					if v := f.s[i]; v.Kind == ValueString && !heapIDHandle(v) {
						// A bound local has one slot per declaration.
						f.vm.keepDeparted(-1-int(i), f.unit.slots[i].name, v, 0)
					}
				}
			}
		}
		return sig
	}
}

func (c *binder) while(inst *ir.Instruction, line *bline) bstmt {
	scope := c.current()
	test, pure := c.test(&inst.Expr, "while condition")
	body := c.block(inst.Then, true)
	line.heap = !pure || heapful(body)
	return func(f *bframe) bsig {
		vm := f.vm
		f.enterLoop()
		defer vm.leaveHeapLoop()
		for {
			f.scope = scope
			if err := vm.ctx.Err(); err != nil {
				return f.fail(err)
			}
			vm.work.loopIterations++
			if err := f.charge(); err != nil {
				return f.fail(err)
			}
			ok, err := test(f)
			if err != nil {
				return f.fail(err)
			}
			if !ok {
				return bNone
			}
			switch sig := f.block(body); sig {
			case bNone, bContinue:
			case bBreak:
				return bNone
			default:
				return sig
			}
		}
	}
}

func (c *binder) doWhile(inst *ir.Instruction, line *bline) bstmt {
	scope := c.current()
	body := c.block(inst.Then, true)
	test, pure := c.test(&inst.Expr, "do/while condition")
	line.heap = !pure || heapful(body)
	return func(f *bframe) bsig {
		for iteration := 0; ; iteration++ {
			f.scope = scope
			if err := f.loopPass("do/while", iteration); err != nil {
				return f.fail(err)
			}
			switch sig := f.block(body); sig {
			case bNone, bContinue:
			case bBreak:
				return bNone
			default:
				return sig
			}
			f.scope = scope
			ok, err := test(f)
			if err != nil {
				return f.fail(err)
			}
			if !ok {
				return bNone
			}
		}
	}
}

// bcounter is an Integer that a counting loop declares. It stays in the frame
// after the loop, and what looks at the heap without a call in the source, the
// first use of a class, counts it; see executeFor.
type bcounter struct {
	slot int32
	at   *ir.Instruction
}

func (f *bframe) keepCounters(counters []bcounter) {
	loops := &f.vm.heapLoops
	for _, counter := range counters {
		if f.s[counter.slot].Kind != ValueInt {
			continue
		}
		if loops.integers == nil {
			loops.integers = make(map[*ir.Instruction]struct{})
		}
		loops.integers[counter.at] = struct{}{}
	}
}

func (c *binder) loop(inst *ir.Instruction, line *bline) bstmt {
	mark := len(c.visible)
	inits := inst.Inits
	if len(inits) == 0 && inst.Init != nil {
		inits = []ir.Instruction{*inst.Init}
	}
	start := c.block(inits, false)
	var counters []bcounter
	for i := range inits {
		if inits[i].Op == ir.OpDeclare && strings.EqualFold(canonicalRuntimePlatformType(inits[i].Type), "Integer") {
			if slot, ok := c.local(inits[i].Name); ok {
				counters = append(counters, bcounter{slot, &inits[i]})
			}
		}
	}
	scope := c.current()
	test, pure := c.test(&inst.Expr, "for condition")
	body := c.block(inst.Then, true)
	updates := inst.Updates
	if len(updates) == 0 && inst.Update != nil {
		updates = []ir.Instruction{*inst.Update}
	}
	step := c.block(updates, false)
	line.heap = !pure || heapful(start, body, step)
	if len(c.visible) != mark {
		c.visible = c.visible[:mark]
		c.scope = nil
	}
	return func(f *bframe) bsig {
		vm := f.vm
		f.enterLoop()
		defer vm.leaveHeapLoop()
		if len(counters) != 0 && vm.samplesDepartedForIntegers() {
			for _, counter := range counters {
				delete(vm.heapLoops.integers, counter.at)
				f.s[counter.slot] = Value{} // Its start can throw.
			}
			defer f.keepCounters(counters)
		}
		if sig := f.block(start); sig != bNone {
			return sig
		}
		for iteration := 0; ; iteration++ {
			f.scope = scope
			if err := f.loopPass("for", iteration); err != nil {
				return f.fail(err)
			}
			ok, err := test(f)
			if err != nil {
				return f.fail(err)
			}
			if !ok {
				return bNone
			}
			switch sig := f.block(body); sig {
			case bNone, bContinue:
			case bBreak:
				return bNone
			default:
				return sig
			}
			if sig := f.block(step); sig == bErr || sig == bReturn || sig == bThrow {
				return sig
			}
		}
	}
}

func (c *binder) throw(inst *ir.Instruction) bstmt {
	in := c.expr(&inst.Expr).val
	return func(f *bframe) bsig {
		vm := f.vm
		stack := vm.rawStackFrames()
		var v Value
		if err := in(f, &v); err != nil {
			return f.fail(err)
		}
		if v.Kind == ValueNull {
			return f.fail(newNullDereferenceError(""))
		}
		if len(stack) == 2 && len(vm.callStack) == 1 && stack[0].anonymousDirectCandidate {
			stack[0].anonymousDirectThrow = vm.callStack[0].anonymousDirectThrow
		}
		vm.heapUntrack()
		f.out = annotateException(v, vm.exceptionFrames(stack))
		f.stack = stack
		vm.heapBoundOwn(f.out)
		return bThrow
	}
}

// each is the enhanced for. Queries and loops in chunks stay in the
// interpreter, and so does the loop over an Iterable of the project.
func (c *binder) each(inst *ir.Instruction) bstmt {
	if inst.Expr.Kind == ir.ExprSOQL || collectionBase(inst.Type) != "" || databaseQueryCall(inst.Expr) || strings.Contains(strings.ToLower(inst.Expr.Callee), "query") {
		return c.bridgeStatement(inst, "for each query")
	}
	over := c.kindOf(c.vm.declaredType(&inst.Expr, c))
	probe := c.expr(&inst.Expr).val
	site := c.ownSite()
	c.walkStatement(inst, site)
	if over != bkList && over != bkSet {
		c.leaves(inst, site) // It can be an Iterable.
	}
	mark := len(c.visible)
	if c.peek(inst.Name) {
		c.refuse("shadowed local")
	}
	typ, name := inst.Type, inst.Name
	i := c.declare(name, typ, false)
	slot := c.unit.slots[i]
	inside := c.current()
	body := c.block(inst.Then, true)
	c.visible = c.visible[:mark]
	c.scope = nil
	context := forEachExprContext(inst.Expr)
	outside, method := site.scope, c.outermost
	return func(f *bframe) bsig {
		vm := f.vm
		f.enterLoop()
		defer vm.leaveHeapLoop()
		var list Value
		if err := probe(f, &list); err != nil {
			return f.fail(err)
		}
		if list.Kind == ValueObject {
			f.bridged("for each object")
			f.flushExact(site.scope)
			out, err := vm.executeObjectForEach(f.source, *inst, f.result, list)
			f.pend = vm.hb.pending
			f.load(site)
			f.keepLeft(site)
			f.returns = method
			return f.outcome(out, err)
		}
		list = list.currentMapKeySet()
		if list.Kind == ValueNull {
			if children, ok := vm.emptyChildRelationshipForEach(inst.Expr); ok {
				list = children
			} else {
				return f.fail(newNullDereferenceError("enhanced for over null collection" + context))
			}
		}
		values := list.Coll.GetList()
		if list.Kind == ValueSet {
			values = list.Coll.GetSet()
		}
		if list.Kind != ValueList && list.Kind != ValueSet {
			return f.fail(fmt.Errorf("enhanced for requires List or Set, got %s", list.Kind))
		}
		release := vm.beginCollectionTraversal(list, true)
		defer release()
		epoch := vm.collectionTraversalMutationEpochs[list.Ref]
		expected := &epoch
		legacy := vm.beginLegacySetTraversal(*inst, list, epoch)
		if legacy != nil {
			expected = &legacy.epoch
			defer func() { vm.legacySetTraversal = legacy.parent }()
		}
		member := collectionMemberType(list.Kind, collectionViewType(list))
		for iteration := range values {
			f.scope = outside
			if legacy != nil {
				legacy.current = &values[iteration]
			}
			if err := vm.collectionTraversalMutationError(list, *expected); err != nil {
				return f.fail(err)
			}
			if err := f.loopPass("enhanced for", iteration); err != nil {
				return f.fail(err)
			}
			v := readMember(member, values[iteration], bindingRead)
			if !f.unchanged(slot.kind, typ, &v) {
				coerced, err := vm.coerceAssignable(typ, v)
				if err != nil {
					return f.fail(fmt.Errorf("%s %s: %w", typ, name, err))
				}
				v = coerced
			}
			f.s[i] = v
			f.mark(i)
			f.wide = f.wide || slot.ref
			f.grown += len(v.Text) + heapDecimalSize
			f.scope = inside
			switch sig := f.block(body); sig {
			case bNone, bContinue:
			case bBreak:
				return bNone
			default:
				return sig
			}
			if err := vm.collectionTraversalMutationError(list, *expected); err != nil {
				return f.fail(err)
			}
		}
		return bNone
	}
}

// try is executeTryScoped.
func (c *binder) try(inst *ir.Instruction) bstmt {
	outside := c.current()
	body := c.block(inst.Then, true)
	type clause struct {
		types []string
		pos   int
		slot  int32
		typ   string
		body  []bline
	}
	var clauses []clause
	for _, catch := range vmCatchClauses(*inst) {
		if catch.Name == "" {
			return c.bridgeStatement(inst, "try without a name")
		}
		if c.peek(catch.Name) {
			c.refuse("shadowed local")
		}
		mark := len(c.visible)
		typ := ""
		if len(catch.Types) == 1 {
			typ = c.vm.resolveTypeNameInClass(c.class, catch.Types[0])
		}
		slot := c.declare(catch.Name, typ, false)
		clauses = append(clauses, clause{types: catch.Types, pos: catch.Pos, slot: slot, typ: typ, body: c.block(catch.Body, true)})
		c.visible = c.visible[:mark]
		c.scope = nil
		c.caught = append(c.caught, foldKey(catch.Name))
	}
	finally := c.block(inst.Finally, true)
	return func(f *bframe) bsig {
		vm := f.vm
		sig := f.guarded(body)
		if sig == bErr {
			var thrown *apexThrowError
			if !errors.As(f.err, &thrown) {
				return bErr
			}
			if len(thrown.stack) == 0 {
				thrown.stack = vm.rawStackFrames()
			}
			thrown.value = annotateException(thrown.value, vm.exceptionFrames(thrown.stack))
			f.out, f.stack, f.err = thrown.value, thrown.stack, nil
			sig = bThrow
		}
		var escaped error // the exception that left the catch body by an error
		if sig == bThrow {
			for i := range clauses {
				catch := &clauses[i]
				if !vm.exceptionMatchesAny(catch.types, f.out) {
					continue
				}
				if len(f.stack) > 0 {
					f.stack[0].anonymousDirectThrow = false
				}
				caught := f.out
				vm.noteCaught(caught)
				if catch.typ != "" {
					caught.Static = catch.typ
				}
				f.s[catch.slot] = caught
				f.mark(catch.slot)
				f.wide = true
				depth := len(vm.activeExceptions)
				vm.activeExceptions = append(vm.activeExceptions, activeException{value: f.out, stack: f.stack})
				sig = f.guarded(catch.body)
				vm.activeExceptions = vm.activeExceptions[:depth]
				if sig == bErr {
					if len(finally) == 0 || !vm.holdForFinally(f.err) {
						return bErr
					}
					escaped, f.err = f.err, nil
				}
				break
			}
		}
		if len(finally) != 0 {
			out, stack := f.out, f.stack
			returned := sig == bReturn && mutableCollectionKind(out.Kind)
			if returned {
				vm.markRootCollectionRefsEscaped(out)
			}
			changes := vm.collectionMutationSeq
			if after := f.guarded(finally); after != bNone {
				return after
			}
			// What the statement ends with goes on without the locals of the block.
			f.scope, f.wide = outside, true
			if returned {
				// The value is fixed, but a collection shows what the finally
				// block did to it, as in executeTryScoped.
				waiting := map[string]Value{"": out}
				vm.refreshCallerEscapedCollectionAliases(waiting, changes)
				static := out.Static
				out = waiting[""]
				out.Static = static
			}
			f.out, f.stack = out, stack
		}
		if escaped != nil {
			return f.fail(escaped)
		}
		return sig
	}
}

// guarded runs a block of a try statement. As the block boundary of
// executeProgram does, it turns a JSON conversion failure into its error, notes
// an error of static code that the block ended with, and settles a heap figure
// that was only bounded: the handler can change the heap that it stands for.
func (f *bframe) guarded(lines []bline) (sig bsig) {
	var failure error
	defer func() {
		if failure != nil {
			sig = f.fail(failure)
		}
		if sig == bErr && len(f.vm.staticFailures) != 0 {
			f.vm.seeStaticFailures(f.err)
		}
		if (sig == bErr || sig == bThrow) && f.vm.hb.pending && heapBoundMaySkip() {
			f.flushExact(f.scope)
			f.vm.heapBoundLeave()
			f.pend = false
		}
	}()
	defer recoverJSONConversionError(&failure)
	return f.block(lines)
}

// choose is executeSwitch.
func (c *binder) choose(inst *ir.Instruction) bstmt {
	on := c.expr(&inst.Expr)
	type when struct {
		expr    ir.Expr
		value   bexpr
		typ     string
		binding int32
	}
	type arm struct {
		whens []when
		body  []bline
	}
	var arms []arm
	var other []bline
	hasOther := false
	for i := range inst.Cases {
		k := &inst.Cases[i]
		if k.Else {
			other, hasOther = c.block(k.Body, true), true
			continue
		}
		a := arm{}
		mark := len(c.visible)
		for _, expr := range k.Exprs {
			w := when{expr: expr, binding: -1}
			if typ, binding, ok := switchTypeCase(expr); ok {
				if c.peek(binding) {
					c.refuse("shadowed local")
				}
				w.typ = typ
				w.binding = c.declare(binding, typ, false)
			} else if expr.Kind == ir.ExprLiteral {
				w.value = c.literal(&expr)
			} else {
				w.value = c.whenValue(&expr)
			}
			a.whens = append(a.whens, w)
		}
		a.body = c.block(k.Body, true)
		c.visible = c.visible[:mark]
		c.scope = nil
		arms = append(arms, a)
	}
	leave := func(sig bsig) bsig {
		if sig == bBreak {
			return bNone
		}
		return sig
	}
	return func(f *bframe) bsig {
		vm := f.vm
		var v Value
		if err := on.val(f, &v); err != nil {
			return f.fail(err)
		}
		for i := range arms {
			a := &arms[i]
			for j := range a.whens {
				w := &a.whens[j]
				if w.typ != "" {
					if !vm.switchTypeCaseMatches(v, w.typ) {
						continue
					}
					bound := v
					if coerced, err := vm.coerceAssignable(w.typ, v); err == nil {
						bound = coerced
					}
					bound.Static = w.typ
					f.s[w.binding] = bound
					f.mark(w.binding)
					f.wide = true
					return leave(f.block(a.body))
				}
				if switchCaseEnumLiteralMatch(v, w.expr) {
					return leave(f.block(a.body))
				}
				if v.Kind == ValueNull {
					continue
				}
				var other Value
				if err := w.value.val(f, &other); err != nil {
					matches, handled := switchCaseEnumNameMatch(v, w.expr, err)
					if !handled {
						return f.fail(err)
					}
					if !matches {
						continue
					}
					return leave(f.block(a.body))
				}
				if v.Equal(other) {
					return leave(f.block(a.body))
				}
			}
		}
		if hasOther {
			return leave(f.block(other))
		}
		return bNone
	}
}

// whenValue evaluates a case label in the interpreter: an enum constant is no
// name the binder may look up.
func (c *binder) whenValue(e *ir.Expr) bexpr {
	c.note("case label")
	site := c.site()
	expr := *e
	return bexpr{val: func(f *bframe, out *Value) error {
		f.bridged("case label")
		f.flushExact(site.scope)
		v, err := f.vm.eval(expr, f.result)
		f.load(site)
		*out = v
		return err
	}}
}
