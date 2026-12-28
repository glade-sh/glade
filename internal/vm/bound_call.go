package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/ir"
)

func (c *binder) call(e *ir.Expr) bexpr {
	if strings.HasPrefix(e.Callee, "__") {
		return c.intrinsic(e, c.written(e))
	}
	return c.written(e)
}

// intrinsic does what evalExpression does around a call the compiler wrote: it
// names the call token and suspends the heap account around what can change a
// value without reporting it.
func (c *binder) intrinsic(e *ir.Expr, x bexpr) bexpr {
	pos := e.Pos
	if strings.HasPrefix(e.Callee, "__field:") || strings.HasPrefix(e.Callee, "__safe_field:") {
		pos = 0
	}
	opaque := !heapTransparentIntrinsic(*e)
	if (strings.HasPrefix(e.Callee, "__prefix:") || strings.HasPrefix(e.Callee, "__postfix:")) && e.Left != nil && e.Left.Kind == ir.ExprVariable {
		if i, ok := c.local(e.Left.Name); ok && !c.unit.slots[i].ref {
			opaque = false
		}
	}
	inner := x.val
	x.val = func(f *bframe, out *Value) error {
		vm := f.vm
		if opaque && (vm.heapAccount != nil || vm.limits.heapSampleCount != 0 && vm.heapWindow) {
			defer vm.suspendHeapAccount()()
		}
		if pos <= 0 {
			return inner(f, out)
		}
		previous := vm.callPos
		vm.callPos = pos
		err := inner(f, out)
		vm.callPos = previous
		return err
	}
	return x
}

// lineOf is the line of a call token, 0 for a call without one.
func (c *binder) lineOf(pos int) int {
	if pos <= 0 {
		return 0
	}
	line, _ := c.vm.currentMethod.sourcePosition(c.vm.sourceLineColumnCached(c.source, pos))
	return line
}

func (c *binder) written(e *ir.Expr) bexpr {
	callee := e.Callee
	if len(e.NamedArgs) != 0 {
		return c.construct(e)
	}
	if e.Left != nil && e.Left.Kind == ir.ExprCall && strings.HasSuffix(e.Left.Callee, ".getDescribe") {
		return c.bridgeExpr(e, "describe chain")
	}
	if e.Left != nil && (e.Operator == "[]=" && len(e.Args) == 2 || len(e.Args) == 1 && strings.HasPrefix(callee, "__assignField:")) {
		bridge, owners := c.assignmentOrder(e)
		if bridge {
			return c.bridgeExpr(e, "order of an assignment")
		}
		if len(owners) != 0 {
			assign := c.memberCall
			if field, ok := strings.CutPrefix(callee, "__assignField:"); ok {
				assign = func(e *ir.Expr) bexpr { return c.assignField(e, field) }
			}
			quick, first := assign(e).val, c.bridgeExpr(e, "class to start").val
			return c.assignedValue(e, bexpr{val: func(f *bframe, out *Value) error {
				if f.vm.started(owners) {
					return quick(f, out)
				}
				return first(f, out)
			}})
		}
	}
	prefix, rest, special := strings.Cut(callee, ":")
	if special {
		switch prefix {
		case "__assign":
			return c.assignedValue(e, c.assignExpr(e, rest))
		case "__assignField":
			return c.assignedValue(e, c.assignField(e, rest))
		case "__prefix", "__postfix":
			return c.increment(e, prefix == "__postfix", rest)
		case "__cast":
			return c.cast(e, rest)
		case "__field":
			return c.fieldOf(e, rest, false)
		case "__safe_field":
			return c.fieldOf(e, rest, true)
		case "__safe_call":
			if e.Left != nil {
				return c.memberCall(e)
			}
		case "__newArray":
			return c.newArray(e, rest)
		case "new", "newlit":
			return c.construct(e)
		}
		return c.bridgeExpr(e, prefix)
	}
	switch callee {
	case "__ternary":
		return c.ternary(e)
	case "__coalesce":
		return c.coalesce(e)
	}
	if strings.HasPrefix(callee, "__") {
		return c.bridgeExpr(e, callee)
	}
	if e.Left != nil {
		return c.memberCall(e)
	}
	root, member, dotted := strings.Cut(callee, ".")
	if dotted && !c.peek(root) && c.callsOwn(callee, len(e.Args)) {
		own := *e // See boundCallee.
		callee = "this." + callee
		own.Callee = callee
		e = &own
		root, member, _ = strings.Cut(callee, ".")
	}
	if dotted && !strings.Contains(member, ".") {
		if i, ok := c.local(root); ok && c.receiverIsLocal(callee) {
			return c.onReceiver(e, c.rawLocal(i), c.unit.slots[i].name, member)
		}
		if receiver, ok := c.fieldReceiver(root); ok && c.receiverIsLocal(callee) {
			return c.onReceiver(e, receiver, root, member)
		}
	} else if dotted {
		if x, ok := c.pathReceiver(e, callee, root); ok {
			return x
		}
	}
	if x, ok := c.math(e); ok {
		return x
	}
	return c.named(e, c.args(e))
}

// callsOwn reports a call on a field that boundCallee would write with this.
func (c *binder) callsOwn(callee string, args int) bool {
	return !c.method.IsStatic && (c.vm.startsAtInheritedField(callee) || c.vm.callsOwnField(c.class, callee, args))
}

// receiverIsLocal reports that a call written local.member reaches the local,
// not a platform type of the same name.
func (c *binder) receiverIsLocal(callee string) bool {
	if _, builtin := canonicalBuiltinStaticCall(callee); builtin || normalizeStaticCallCasing(callee) != callee {
		return false
	}
	return !c.platformFirst(callee, callee)
}

// platformFirst is shouldUseBuiltinStaticPrecedence, which looks for a variable
// of the name in the running frame, for the locals and fields visible here.
func (c *binder) platformFirst(callee, canonical string) bool {
	root, _, _ := strings.Cut(callee, ".")
	if c.peek(root) {
		return false
	}
	if !c.method.IsStatic && (strings.EqualFold(root, "Limits") || canonical == "EventBus.publish" || canonical == "QueueableDuplicateSignature.builder") {
		if field, _, ok := c.vm.lookupField(c.class, root); ok && !field.Static {
			return false
		}
	}
	return c.vm.shouldUseBuiltinStaticPrecedence(callee, canonical)
}

// pathReceiver binds a call on a field path: local.field.member(),
// this.field.member() or field.field.member().
func (c *binder) pathReceiver(e *ir.Expr, callee, root string) (bexpr, bool) {
	_, local := c.local(root)
	dot := strings.LastIndexByte(callee, '.')
	name, member := callee[:dot], callee[dot+1:]
	this := strings.EqualFold(root, "this") && !c.method.IsStatic
	if !local && !this {
		if _, ok := c.fieldReceiver(root); !ok && !c.classField(name) {
			return bexpr{}, false
		}
	}
	if strings.EqualFold(member, "addError") || strings.HasSuffix(strings.ToLower(name), ".class") || !c.receiverIsLocal(callee) {
		return bexpr{}, false
	}
	for _, part := range strings.Split(name, ".") {
		if strings.EqualFold(part, "sobjecttype") || strings.EqualFold(part, "fields") || strings.EqualFold(part, "class") {
			return bexpr{}, false
		}
	}
	return c.onReceiver(e, c.name(&ir.Expr{Kind: ir.ExprVariable, Name: name}), name, member), true
}

// classField reports Class.field for a static field of a source class that no
// nested type shares its name with.
func (c *binder) classField(name string) bool {
	owner, field, _ := strings.Cut(name, ".")
	if strings.Contains(field, ".") || c.peek(owner) {
		return false
	}
	class, ok := c.vm.lookupClass(owner)
	if !ok || class.PlatformType || class.Dependency || len(class.EnumValues) != 0 {
		return false
	}
	if _, nested := c.vm.lookupClass(name); nested {
		return false
	}
	if _, isField := c.fieldReceiver(owner); isField {
		return false
	}
	// A plain read can use the class while a call starts at the inherited
	// field. Leave that choice to named call dispatch.
	if !c.method.IsStatic {
		if _, declaring, found := c.vm.lookupStaticFieldForReceiver(c.class, owner, c.method.Dependency); found && c.vm.isSubclass(c.class, declaring) {
			return false
		}
	}
	_, ok = c.vm.lookupFieldInMapWithOptions(class.StaticFields, field, c.method.Dependency)
	return ok
}

// fieldReceiver is a field of this or of the class that a call uses as its
// receiver by its plain name. A name that is also a type stays with dispatch.
func (c *binder) fieldReceiver(root string) (bexpr, bool) {
	if strings.EqualFold(root, "this") || strings.EqualFold(root, "super") {
		return bexpr{}, false
	}
	if _, class := c.vm.lookupClass(root); class || isMapType(root) {
		return bexpr{}, false
	}
	found := false
	if !c.method.IsStatic {
		if field, _, ok := c.vm.lookupField(c.class, root); ok && !field.Static {
			found = true
		}
	}
	if entry, ok := c.vm.lookupClass(c.class); ok && !found {
		_, found = c.vm.lookupFieldInMapWithOptions(entry.StaticFields, root, c.method.Dependency)
	}
	if !found {
		return bexpr{}, false
	}
	return c.member(&ir.Expr{Kind: ir.ExprVariable, Name: root}), true
}

// rawLocal is a local as a call receiver: callMember takes the stored value
// without the declared view.
func (c *binder) rawLocal(i int32) bexpr {
	x := c.readLocal(i)
	x.val = func(f *bframe, out *Value) error { *out = f.s[i]; return nil }
	return x
}

// bargs are the arguments of a call as the binder sees them. A closure takes the
// boperands alone: what the binder knows of an expression is many times larger
// than its exact path.
type bargs struct {
	in []bexpr
	boperands
}

type boperands struct {
	vals  []bval
	holds bool // a later argument can run Apex while earlier ones are held
}

func (c *binder) args(e *ir.Expr) bargs {
	a := bargs{}
	for i := range e.Args {
		x := c.expr(&e.Args[i])
		a.in, a.vals = append(a.in, x), append(a.vals, x.val)
		a.holds = a.holds || i > 0 && c.mayRunApex(&e.Args[i])
	}
	return a
}

func (a *boperands) eval(f *bframe) ([]Value, error) {
	if len(a.vals) == 0 {
		return nil, nil
	}
	args := make([]Value, len(a.vals))
	held := 0
	for i, val := range a.vals {
		if err := f.held(held, val, &args[i]); err != nil {
			return nil, err
		}
		args[i] = plainNull(args[i])
		if a.holds && i+1 < len(a.vals) {
			held += f.vm.savedHelperOperandBytes(args[i])
		}
	}
	return args, nil
}

// held evaluates an operand while bytes of earlier ones are still on the stack.
func (f *bframe) held(bytes int, operand bval, out *Value) error {
	if bytes != 0 {
		vm := f.vm
		vm.heapSampleOperandBytes += bytes
		defer func() { vm.heapSampleOperandBytes -= bytes }()
	}
	return operand(f, out)
}

// named is a call without a receiver expression: a method of the class or its
// outer classes, Class.method, a platform static, or a member of a field.
func (c *binder) named(e *ir.Expr, args bargs) bexpr {
	callee := e.Callee
	lower := strings.ToLower(callee)
	site := c.site()
	canonical, builtin := canonicalBuiltinStaticCall(callee)
	if builtin && strings.EqualFold(canonical, "Database.getQueryLocator") {
		return c.bridgeExpr(e, "query locator")
	}
	if strings.HasPrefix(lower, "system.runas") {
		return c.bridgeExpr(e, "runAs")
	}
	pos := e.Pos
	if platform, pure, ok := c.platformStatic(callee); ok {
		return c.callPlatform(platform, pure, pos, args, site)
	}
	// A local can have the name of the platform class that builtin stands for.
	if first, _, dotted := strings.Cut(callee, "."); dotted && (!builtin || c.peek(first)) && (expressionsAct(e.Args, c.peek) || strings.HasSuffix(lower, ".adderror")) && c.namesValue(callee) {
		return c.bridgeExpr(e, "receiver before arguments")
	}
	member := callee[strings.LastIndexByte(callee, '.')+1:]
	line := c.lineOf(pos)
	var calls bcall
	// Behind any other prefix than this and super stands a class or a field, so
	// an instance method is not called on this.
	root, _, dotted := strings.Cut(callee, ".")
	onThis := !dotted || (strings.EqualFold(root, "this") || strings.EqualFold(root, "super")) && len(root)+1+len(member) == len(callee)
	view := ""
	if dotted && strings.EqualFold(root, "this") {
		view = c.thisView()
	}
	operands := args.boperands
	return bexpr{val: func(f *bframe, out *Value) error {
		vm := f.vm
		previous := vm.callPos
		if e.Pos > 0 {
			vm.callPos = e.Pos
		}
		values, err := operands.eval(f)
		if err != nil {
			vm.callPos = previous
			*out = Null
			return err
		}
		self := ""
		if f.hasThis {
			self = f.this.Type
		}
		run := func() (Value, error) {
			return vm.finishBoundCall(e, e.Callee, "", Value{}, false, "", values, f.result)
		}
		var v Value
		t := calls.learned(self, values)
		receiver := Null
		if t != nil && !t.method.IsStatic {
			receiver = f.this
			if view != "" {
				receiver.Static = view
			}
		}
		if boundStatsOn {
			countBound(&boundStats.calls, calls.kind(t, self, values), 1)
		}
		done := true
		if t != nil && !calls.checks() {
			vm.markRootCollectionRefsEscaped(values...)
			f.suspend(site)
			v, done, err = f.call(t, receiver, values, line)
			f.resume(site)
			if done {
				vm.callPos = previous
				*out = v
				f.vm.stampExpression(out, err)
				return err
			}
		}
		f.flushExact(site.scope)
		if !done {
			v, err = run()
		} else if t != nil {
			v, err = f.verifyTarget(t, receiver, member, values, run)
		} else {
			if boundStatsOn {
				if builtin, ok := canonicalBuiltinStaticCall(e.Callee); ok {
					f.bridged("call platform " + builtin)
				} else {
					f.bridged("call: " + calls.missed(self, values))
					f.bridgedName("call", e.Callee)
				}
			}
			implicit := uint64(0)
			if onThis {
				implicit = f.this.Ref
			}
			v, err = f.dispatch(&calls, self, implicit, blearn{member: member, args: values, callee: e.Callee, call: e}, run)
		}
		f.load(site)
		vm.callPos = previous
		*out = v
		f.vm.stampExpression(out, err)
		return err
	}}
}

// finishBoundCall is the part of evalExpr that follows the arguments.
func (vm *VM) finishBoundCall(e *ir.Expr, callee, receiverName string, receiver Value, hasReceiver bool, operator string, args []Value, result *Result) (Value, error) {
	if (vm.heapAccount != nil || vm.limits.heapSampleCount != 0 && vm.heapWindow) && !vm.heapObservedCall(callee, receiver, args) {
		if vm.heapApexCallee(callee, receiver, hasReceiver) {
			defer vm.suspendHeapAccountForApexCall()()
		} else {
			defer vm.suspendHeapAccount()()
		}
	}
	section := vm.heapOpaqueCall(callee, receiver, hasReceiver, args)
	if section != nil {
		defer vm.closeHeapSection(section)
	}
	if len(args) != 0 {
		vm.callSite = callSite{args: e.Args, first: &args[0]}
	}
	if hasReceiver {
		if operator == "[]=" {
			if err := vm.numericSlotIndexStore(receiver, args); err != nil {
				return Null, err
			}
		}
		value, handled, err := vm.callValueMember(receiverName, receiver, callee, args, result)
		vm.heapBoundResult(section, value)
		if handled || err != nil {
			if handled && err == nil && operator == "[]=" && receiver.Kind == ValueList && len(args) == 2 {
				return indexedAssignmentResult(receiver, args), nil
			}
			return value, err
		}
		return Null, unsupportedCallError(callee)
	}
	if err := vm.validateSOQLCallAccess(callee, args); err != nil {
		return Null, err
	}
	if len(vm.currentMethod.triggerLocalMethods) == 0 {
		if value, handled, err := vm.callDirectPrimitiveMember(callee, args, result); handled || err != nil {
			return value, err
		}
	}
	value, err := vm.callWithIterationType(callee, args, nil, "", result)
	vm.heapBoundResult(section, value)
	if err == nil && len(args) == 0 {
		vm.rememberHeapDescribeRead(callee, value)
	}
	return value, err
}

// memberCall is a call with a receiver expression: chained calls, brackets,
// this.member().
func (c *binder) memberCall(e *ir.Expr) bexpr {
	callee := e.Callee
	callee, safe := strings.CutPrefix(callee, "__safe_call:")
	if strings.EqualFold(callee, "addError") ||
		strings.EqualFold(callee, "values") || strings.EqualFold(callee, "valueOf") || e.Left.Kind == ir.ExprSOQL {
		return c.bridgeExpr(e, "member "+callee)
	}
	name := exprReceiverName(*e.Left)
	if name != "" {
		root, _, _ := strings.Cut(name, ".")
		_, local := c.local(root)
		if !local && !strings.EqualFold(root, "this") {
			static := name + "." + callee
			if _, ok := canonicalBuiltinStaticCall(static); ok {
				return c.bridgeExpr(e, "static member")
			}
			if c.vm.staticReceiverName(name, callee) {
				return c.bridgeExpr(e, "static member")
			}
			if typeName, field, ok := splitDottedTypeMember(name); ok {
				if _, ok := builtinStaticField(typeName, field); ok {
					return c.bridgeExpr(e, "static member")
				}
			}
		} else if local {
			if _, ok := canonicalBuiltinStaticCall(name + "." + callee); ok {
				return c.bridgeExpr(e, "static member")
			}
		}
	}
	if e.Operator == "[]=" && len(e.Args) == 2 {
		if op, right := compoundAssignment(&e.Args[1]); right != nil {
			return c.compoundElement(e, name, op, right)
		}
	}
	if safe {
		return c.onReceiverWith(e, c.expr(e.Left), name, callee, c.args(e), true)
	}
	return c.onReceiver(e, c.expr(e.Left), name, callee)
}

// onReceiver calls a member on an evaluated receiver.
func (c *binder) onReceiver(e *ir.Expr, receiver bexpr, name, member string) bexpr {
	args := c.args(e)
	if x, ok := c.collection(e, receiver, name, member, args); ok {
		return x
	}
	return c.onReceiverWith(e, receiver, name, member, args, false)
}

func (c *binder) onReceiverWith(e *ir.Expr, receiver bexpr, name, member string, args bargs, safe bool) bexpr {
	x := bexpr{}
	site := c.site()
	leftFirst := e.Left != nil
	// A static read can run an initializer even without a call or getter.
	// Only the owner is shared. Its startup state belongs to the machine.
	nameFirst := !leftFirst && expressionsAct(e.Args, c.peek)
	owner := ""
	if nameFirst {
		if c.peek(name) {
			// Only an assignment in the argument can rebind a local.
			nameFirst = expressionsAssign(e.Args, name)
		} else {
			owner = c.startsStatic(name)
		}
	}
	valueFirst := e.Operator == "[]=" && len(e.Args) == 2
	// A plain write has already evaluated its RHS when the list is read.
	// assignmentOrder leaves an index that can make changes to the interpreter.
	changes := nameFirst || leftFirst && !valueFirst && c.expressionsRun(e.Args)
	plainIndex := valueFirst && args.holds && ofLocals(&e.Args[0], c.peek)
	line := c.lineOf(e.Pos)
	from := e.Left
	if from == nil {
		from = &ir.Expr{Kind: ir.ExprVariable, Name: name}
	}
	view := c.declared(from)
	var calls bcall
	c.stringMember(&x, member, receiver, args.in)
	stringMember := boundStringMembers[strings.ToLower(member)]
	of, operands := receiver.val, args.boperands
	x.val = x.lanesFirst(func(f *bframe, out *Value) error {
		vm := f.vm
		previous := vm.callPos
		if e.Pos > 0 {
			vm.callPos = e.Pos
		}
		var self Value
		var values []Value
		var err error
		if valueFirst {
			values = make([]Value, 2)
			held := 0
			if plainIndex && vm.inHeapOperandHelper() {
				if operands.vals[0](f, &values[0]) == nil {
					held = vm.savedHelperOperandBytes(values[0])
				}
			}
			err = f.held(held, operands.vals[1], &values[1])
			values[1] = plainNull(values[1])
		}
		first := leftFirst || nameFirst && vm.readFirst(owner)
		getter := false
		if first && err == nil {
			accessorRuns := vm.accessorRuns
			err = of(f, &self)
			getter = vm.accessorRuns != accessorRuns
			if changes && err == nil && mutableCollectionKind(self.Kind) {
				vm.markRootCollectionRefsEscaped(self)
			}
		}
		beforeArgs := vm.collectionMutationSeq
		if err == nil {
			if safe && self.Kind == ValueNull {
				vm.callPos = previous
				f.flushExact(site.scope)
				*out = vm.safeNavigationNullForExpression(*e)
				return nil
			}
			if safe && self.Kind == ValueObject && platformScalarObject(self.Type) {
				if raw, ok := self.Fields["value"]; ok && raw.Kind == ValueNull {
					vm.callPos = previous
					*out = safeNavigationNullOfType(self.Type)
					return nil
				}
			}
			if leftFirst && e.Operator == "[]" && self.Kind == ValueMap {
				err = mapIndexError(self)
			} else if leftFirst && isSafeNavigationNull(self) {
				vm.callPos = previous
				*out = self
				return nil
			} else if valueFirst {
				err = operands.vals[0](f, &values[0])
				values[0] = plainNull(values[0])
			} else {
				values, err = operands.eval(f)
				if err != nil && !leftFirst && !first && strings.Contains(name, ".") {
					f.flushExact(site.scope)
					err = vm.failureOnTheWay(name+"."+member, len(e.Args), err)
				}
			}
		}
		if err == nil && !first {
			err = of(f, &self)
		} else if err == nil && changes && mutableCollectionKind(self.Kind) {
			self = vm.upToDate(self, beforeArgs)
		}
		if err != nil {
			vm.callPos = previous
			*out = Null
			return err
		}
		if view != "" && self.classInstance {
			self.Static = view // Whatever variable the object was last seen through.
		}
		if plainString(&self) {
			// callValueMember reaches the String table unchanged by the frame.
			v, handled, err := vm.callCachedStringMember(self, member, values)
			if !handled && err == nil && stringMember && scalars(values) {
				v, _, _, handled, err = vm.callStdlibMember(self, member, values, false)
			}
			if handled || err != nil {
				if fault, ok := err.(*RuntimeError); ok && len(fault.Stack) == 0 {
					fault.Stack = vm.stackFrames()
				}
				vm.callPos = previous
				*out = v
				f.vm.stampExpression(out, err)
				return err
			}
		}
		if !leftFirst {
			vm.markRootCollectionRefsEscaped(values...)
		}
		var v Value
		object := self.Kind == ValueObject && self.classInstance && !isStubProxy(self) && (self.Runtime == "" || strings.EqualFold(self.Runtime, self.Type))
		call := func() (Value, error) {
			name := name
			if first && changes {
				name = vm.nameAfter(name, self, getter)
			}
			return vm.finishBoundCall(e, member, name, self, true, e.Operator, values, f.result)
		}
		t := calls.learned(self.Type, values)
		if boundStatsOn && object {
			countBound(&boundStats.calls, calls.kind(t, self.Type, values), 1)
		}
		done := true
		if t != nil && object && !calls.checks() {
			f.suspend(site)
			v, done, err = f.call(t, self, values, line)
			f.resume(site)
			if done {
				vm.callPos = previous
				*out = v
				f.vm.stampExpression(out, err)
				return err
			}
		}
		f.flushExact(site.scope)
		if !done {
			v, err = call()
		} else if t != nil && object {
			v, err = f.verifyTarget(t, self, member, values, call)
		} else {
			if boundStatsOn {
				if self.Kind == ValueObject && self.classInstance {
					f.bridged("member of a class: " + calls.missed(self.Type, values))
					f.bridgedName("member class instance", member)
				} else {
					f.bridged("member " + vm.valueClass(&self) + " " + strings.ToLower(member))
				}
			}
			if object {
				v, err = f.dispatch(&calls, self.Type, self.Ref, blearn{member: member, args: values, call: e, from: from}, call)
			} else {
				v, err = call()
			}
		}
		f.load(site)
		vm.callPos = previous
		*out = v
		f.vm.stampExpression(out, err)
		return err
	})
	return x
}

func mapIndexError(receiver Value) error {
	typ := receiver.Static
	if typ == "" {
		typ = receiver.Type
	}
	return errorfListType(typ)
}

// stringMember adds pure lanes for String reads.
func (c *binder) stringMember(x *bexpr, member string, receiver bexpr, args []bexpr) {
	if receiver.s == nil || c.kindOf(receiver.typ) != bkString {
		return
	}
	text := receiver.s
	switch {
	case strings.EqualFold(member, "length") && len(args) == 0:
		x.i = func(f *bframe) (int64, bool) {
			s, ok := text(f)
			if !ok || !f.vm.stringIsASCII(s) {
				return 0, false
			}
			return int64(len(s)), true
		}
	case strings.EqualFold(member, "substring") && (len(args) == 1 || len(args) == 2) && args[0].i != nil && (len(args) == 1 || args[1].i != nil):
		from := args[0].i
		var to bint
		if len(args) == 2 {
			to = args[1].i
		}
		x.s = func(f *bframe) (string, bool) {
			s, ok := text(f)
			if !ok || !f.vm.stringIsASCII(s) {
				return "", false
			}
			a, ok := from(f)
			if !ok {
				return "", false
			}
			b := int64(len(s))
			if to != nil {
				if b, ok = to(f); !ok {
					return "", false
				}
			}
			if a < 0 || b > int64(len(s)) || a > b {
				return "", false
			}
			return s[a:b], true
		}
	case strings.EqualFold(member, "charAt") && len(args) == 1 && args[0].i != nil:
		at := args[0].i
		x.i = func(f *bframe) (int64, bool) {
			s, ok := text(f)
			if !ok || !f.vm.stringIsASCII(s) {
				return 0, false
			}
			i, ok := at(f)
			if !ok || i < 0 || i >= int64(len(s)) {
				return 0, false
			}
			return int64(s[i]), true
		}
	case (strings.EqualFold(member, "startsWith") || strings.EqualFold(member, "endsWith") || strings.EqualFold(member, "contains") || strings.EqualFold(member, "equals")) && len(args) == 1 && args[0].s != nil:
		other := args[0].s
		var test func(a, b string) bool
		switch strings.ToLower(member) {
		case "startswith":
			test = strings.HasPrefix
		case "endswith":
			test = strings.HasSuffix
		case "contains":
			test = strings.Contains
		default:
			test = func(a, b string) bool { return a == b }
		}
		x.b = func(f *bframe) (bool, bool) {
			s, ok := text(f)
			if !ok {
				return false, false
			}
			o, ok := other(f)
			if !ok {
				return false, false
			}
			return test(s, o), true
		}
	}
}

// math binds Math and Integer statics on Integer operands.
func (c *binder) math(e *ir.Expr) (bexpr, bool) {
	callee := e.Callee
	name := strings.ToLower(callee)
	switch name {
	case "math.mod", "math.min", "math.max", "math.abs":
	default:
		return bexpr{}, false
	}
	if _, _, ok := c.platformStatic(callee); !ok {
		return bexpr{}, false // A variable or a class of the project has the name.
	}
	args := c.args(e)
	x := c.named(e, args)
	in := args.in
	want := 2
	if name == "math.abs" {
		want = 1
	}
	if len(in) != want || in[0].i == nil || in[0].long || want == 2 && (in[1].i == nil || in[1].long) {
		return x, true
	}
	a := in[0].i
	var b bint
	if want == 2 {
		b = in[1].i
	}
	x.i = func(f *bframe) (int64, bool) {
		p, ok := a(f)
		if !ok {
			return 0, false
		}
		var q int64
		if b != nil {
			if q, ok = b(f); !ok {
				return 0, false
			}
		}
		switch name {
		case "math.mod":
			if q == 0 {
				return 0, false
			}
			p %= q
		case "math.min":
			p = min(p, q)
		case "math.max":
			p = max(p, q)
		default:
			if p == -1<<31 {
				return 0, false
			}
			p = max(p, -p)
		}
		f.vm.integerMathRan(callee)
		return p, true
	}
	x.val = x.lanesFirst(x.val)
	return x, true
}

// either is the lane of a ternary.
func either[T any](cond bbool, yes, no func(*bframe) (T, bool)) func(*bframe) (T, bool) {
	return func(f *bframe) (v T, ok bool) {
		first, ok := cond(f)
		if !ok {
			return v, false
		}
		if first {
			return yes(f)
		}
		return no(f)
	}
}

func (c *binder) ternary(e *ir.Expr) bexpr {
	if len(e.Args) != 3 {
		return c.bridgeExpr(e, "ternary")
	}
	null := func(e *ir.Expr) bool { return e.Kind == ir.ExprLiteral && strings.EqualFold(e.Value, "null") }
	test, _ := c.test(&e.Args[0], "ternary condition")
	cond := c.expr(&e.Args[0])
	yes, no := c.expr(&e.Args[1]), c.expr(&e.Args[2])
	site := c.site()
	x := bexpr{}
	if cond.b != nil && yes.i != nil && no.i != nil && yes.long == no.long {
		x.long = yes.long
		x.i = either(cond.b, yes.i, no.i)
	}
	if cond.b != nil && yes.b != nil && no.b != nil {
		x.b = either(cond.b, yes.b, no.b)
	}
	nullYes, nullNo := null(&e.Args[1]), null(&e.Args[2])
	ifTrue, ifFalse := yes.val, no.val
	promote := strings.EqualFold(c.declared(e), "Long")
	x.val = func(f *bframe, out *Value) error {
		v, err := test(f)
		if err != nil {
			*out = Null
			return err
		}
		if v {
			err = ifTrue(f, out)
		} else {
			err = ifFalse(f, out)
		}
		if err == nil && (v && nullYes || !v && nullNo) {
			selected, other := e.Args[2], e.Args[1]
			if v {
				selected, other = other, selected
			}
			f.flushExact(site.scope)
			*out = f.vm.typedNullTernaryResult(*e, selected, other, *out)
		}
		if err == nil && promote && out.Kind == ValueInt {
			out.Type, out.Static = "Long", "Long"
		}
		return err
	}
	return x
}

func (c *binder) cast(e *ir.Expr, typeName string) bexpr {
	if len(e.Args) != 1 {
		return c.bridgeExpr(e, "cast")
	}
	in, operand := c.expr(&e.Args[0]), &e.Args[0]
	site := c.site()
	query := e.CastQueryOperand
	x := bexpr{typ: typeName}
	if kind := c.kindOf(typeName); in.i != nil {
		switch {
		case kind == bkInteger && !in.long, kind == bkLong && in.long:
			x.i, x.long = in.i, in.long
		}
	}
	from := in.val
	x.val = func(f *bframe, out *Value) error {
		if err := from(f, out); err != nil {
			return err
		}
		if (out.Kind == ValueMap || out.Kind == ValueSet) && !f.vm.newRefusals() {
			f.flushExact(site.scope) // The earlier cast asks for the declared type of its operand.
		}
		v, err := f.vm.coerceCastOf(operand, typeName, *out, query)
		*out = v
		f.vm.stampExpression(out, err)
		return err
	}
	return x
}

func (c *binder) newArray(e *ir.Expr, typeName string) bexpr {
	if len(e.Args) != 1 {
		return c.bridgeExpr(e, "newArray")
	}
	size := c.expr(&e.Args[0]).val
	return bexpr{val: func(f *bframe, out *Value) error {
		if err := size(f, out); err != nil {
			return err
		}
		v, err := f.vm.constructArrayValue(typeName, *out)
		*out = v
		f.vm.stampExpression(out, err)
		return err
	}}
}

// construct is new T(...) and collection literals.
func (c *binder) construct(e *ir.Expr) bexpr {
	if len(e.Args) != 0 && e.Args[0].Callee == "__mapEntry" {
		return c.mapLiteral(e)
	}
	kind, typ, _ := strings.Cut(e.Callee, ":")
	if kind != "new" && kind != "newlit" {
		return c.bridgeExpr(e, "named arguments")
	}
	callee := e.Callee
	for i := range e.Args {
		if e.Args[i].Callee == "__postfix:++" || e.Args[i].Kind == ir.ExprSOQL {
			return c.bridgeExpr(e, "construct")
		}
	}
	operands := c.args(e).boperands
	// The elements of a collection literal are counted by the literal.
	operands.holds = operands.holds && kind == "new"
	var named []bval
	for i := range e.NamedArgs {
		named = append(named, c.expr(&e.NamedArgs[i].Expr).val)
	}
	site := c.site()
	payment := strings.Contains(strings.ToLower(typ), "payment")
	if payment {
		return c.bridgeExpr(e, "construct")
	}
	plain := kind == "new" && len(e.NamedArgs) == 0
	var news bnewSite
	return bexpr{typ: typ, val: func(f *bframe, out *Value) error {
		vm := f.vm
		previous := vm.callPos
		if e.Pos > 0 {
			vm.callPos = e.Pos
		}
		values, err := operands.eval(f)
		var fields map[string]Value
		var order []string
		if err == nil && len(named) != 0 {
			fields = make(map[string]Value, len(named))
			for i := range named {
				var v Value
				if err = named[i](f, &v); err != nil {
					break
				}
				fields[e.NamedArgs[i].Name] = plainNull(v)
				order = append(order, e.NamedArgs[i].Name)
			}
		}
		if err != nil {
			vm.callPos = previous
			*out = Null
			return err
		}
		if values == nil {
			values = []Value{}
		}
		n := news.learned(values)
		usable := n != nil && n.usable(vm, values)
		if usable && !news.checks() {
			f.suspend(site)
			v, err := vm.constructLearned(n, values, f.result)
			f.resume(site)
			vm.callPos = previous
			*out = v
			return err
		}
		f.flushExact(site.scope)
		learns := plain && n == nil && news.learns()
		outer := vm.boundMade
		w := bmade{depth: len(vm.callStack)}
		if usable || learns {
			vm.boundMade = &w
		}
		v, err := vm.finishBoundConstruct(e, callee, values, fields, order, f.result)
		vm.boundMade = outer
		if usable && err == nil && !w.like(n, v) {
			boundFault("construction of "+n.class, n.fields, w)
		}
		if boundStatsOn && err == nil {
			f.bridged("construct " + vm.valueClass(&v) + map[bool]string{true: ", first", false: ""}[news.misses.Load() == 0])
		}
		if learns && err == nil {
			news.learn(vm, f.unit.pool, &w, v, values, e)
		}
		f.load(site)
		vm.callPos = previous
		*out = v
		f.vm.stampExpression(out, err)
		return err
	}}
}

func (vm *VM) finishBoundConstruct(e *ir.Expr, callee string, args []Value, named map[string]Value, order []string, result *Result) (Value, error) {
	if (vm.heapAccount != nil || vm.limits.heapSampleCount != 0 && vm.heapWindow) && !vm.heapObservedCall(callee, Value{}, args) {
		defer vm.suspendHeapAccount()()
	}
	if err := vm.paymentConstructorOutsideTestError(*e, args); err != nil {
		return Null, err
	}
	if len(args) != 0 {
		vm.callSite = callSite{args: e.Args, first: &args[0]}
	}
	value, err := vm.callConstructorWithNamedArgOrder(callee, args, named, order, result)
	vm.heapBoundConstructed(value)
	return value, err
}

func (c *binder) mapLiteral(e *ir.Expr) bexpr {
	for i := range e.Args {
		// A sample taken while an entry is evaluated counts the entries before it.
		if e.Args[i].Callee != "__mapEntry" || len(e.Args[i].Args) != 2 || c.mayRunApex(&e.Args[i].Args[0]) || c.mayRunApex(&e.Args[i].Args[1]) {
			return c.bridgeExpr(e, "map literal")
		}
	}
	callee := e.Callee
	var keys, items []bval
	for i := range e.Args {
		keys = append(keys, c.expr(&e.Args[i].Args[0]).val)
		items = append(items, c.expr(&e.Args[i].Args[1]).val)
	}
	site := c.site()
	pos := e.Pos
	_, typ, _ := strings.Cut(callee, ":")
	return bexpr{typ: typ, val: func(f *bframe, out *Value) error {
		vm := f.vm
		previous := vm.callPos
		if pos > 0 {
			vm.callPos = pos
		}
		values := make([]Value, 0, len(keys))
		for i := range keys {
			var key, item Value
			err := keys[i](f, &key)
			if err == nil {
				err = items[i](f, &item)
			}
			if err != nil {
				vm.callPos = previous
				*out = Null
				return err
			}
			entry := Object("__mapEntry")
			entry.Fields["__key"] = key
			entry.Fields["__value"] = item
			values = append(values, entry)
		}
		f.flushExact(site.scope)
		v, err := vm.finishBoundConstruct(e, callee, values, nil, nil, f.result)
		f.load(site)
		vm.callPos = previous
		*out = v
		f.vm.stampExpression(out, err)
		return err
	}}
}

// field is receiver.member below an expression that is no plain name.
func (c *binder) fieldOf(e *ir.Expr, name string, safe bool) bexpr {
	if e.Left == nil || e.Left.Kind == ir.ExprSOQL {
		return c.bridgeExpr(e, "field")
	}
	left := c.expr(e.Left)
	parts := splitFieldPath(name)
	hops := 0
	if e.Left.Kind == ir.ExprCall && (strings.HasPrefix(e.Left.Callee, "__field:") || strings.HasPrefix(e.Left.Callee, "__safe_field:")) {
		hops = 1
	}
	site := c.site()
	x := bexpr{}
	if x.record = left.record || c.vm.isSObjectLikeType(left.typ); left.typ != "" {
		x.typ = c.declared(e)
		x.stamped = x.typ != "" && !x.record
	}
	link := &blink{temp: c.temp()}
	var getter bgetters
	if ref := left.ref; ref != nil && len(parts) == 1 {
		x.ref = func(f *bframe) *Value {
			r := ref(f)
			if r == nil {
				return nil
			}
			v := link.read(f, r, parts[0])
			if v != nil {
				// v is the frame's own copy. It gets the view val gives.
				if at := link.at(r); at.typ != "" {
					v.Static = at.typ
				}
			}
			return v
		}
	}
	from := left.val
	x.val = func(f *bframe, out *Value) error {
		var r Value
		if err := from(f, &r); err != nil {
			*out = Null
			return err
		}
		vm := f.vm
		if len(parts) == 1 {
			if v := link.read(f, &r, parts[0]); v != nil {
				at := link.at(&r)
				receiverType := r.Static
				if receiverType == "" || strings.EqualFold(receiverType, r.Type) {
					*out = *v
					if at.typ != "" {
						out.Static = at.typ
						if out.Kind == ValueNull {
							out.Type = at.typ
						}
					}
					f.vm.stampExpression(out, nil)
					return nil
				}
			}
		}
		receiverType := r.Static
		if receiverType == "" {
			receiverType = r.Type
		}
		if len(parts) == 1 && strings.EqualFold(receiverType, r.Type) {
			if g := getter.find(vm, f.unit.pool, &r, parts[0], false); g != nil {
				var find func(*bframe) (Value, error)
				if typeContextVerify {
					object := r
					find = func(f *bframe) (Value, error) { return f.vm.lookupPathFromHop(object, parts, hops) }
				}
				err := f.callAccessor(g, r, site, out, find)
				if err == nil && g.typ != "" {
					out.Static = g.typ
					if out.Kind == ValueNull {
						out.Type = g.typ
					}
				}
				return err
			}
		}
		if boundStatsOn {
			f.bridgedName("field on "+vm.valueClass(&r), name)
		}
		fieldType := vm.fieldPathTargetType(receiverType, parts)
		if safe && r.Kind == ValueNull && !isSafeNavigationNull(r) {
			*out = safeNavigationNull()
			if fieldType != "" {
				*out = safeNavigationNullOfType(fieldType)
			}
			return nil
		}
		if isSafeNavigationNull(r) {
			*out = r
			if fieldType != "" {
				*out = safeNavigationNullOfType(fieldType)
			}
			return nil
		}
		f.flushExact(site.scope)
		v, err := vm.lookupPathFromHop(r, parts, hops)
		f.load(site)
		if err == nil && fieldType != "" {
			v.Static = fieldType
			if v.Kind == ValueNull {
				v.Type = fieldType
			}
		}
		if err == nil && len(parts) == 1 {
			link.learn(f, &r, parts[0])
		}
		*out = v
		f.vm.stampExpression(out, err)
		return err
	}
	c.lanes(&x)
	return x
}

// assignedValue is assignedView for a bound assignment.
func (c *binder) assignedValue(e *ir.Expr, x bexpr) bexpr {
	typ := c.declared(e)
	if typ == "" {
		return x
	}
	in := x.val
	x.val = func(f *bframe, out *Value) error {
		err := in(f, out)
		*out = fieldReceiver(*out, typ)
		return err
	}
	return x
}

func (c *binder) assignExpr(e *ir.Expr, target string) bexpr {
	if len(e.Args) != 1 || e.Args[0].Kind == ir.ExprSOQL {
		return c.bridgeExpr(e, "assign query")
	}
	in := c.expr(&e.Args[0]).val
	store := c.store(target)
	return bexpr{val: func(f *bframe, out *Value) error {
		if err := in(f, out); err != nil {
			return err
		}
		v := *out
		return store(f, &v)
	}}
}

func (c *binder) assignField(e *ir.Expr, field string) bexpr {
	if e.Left == nil || len(e.Args) != 1 {
		return c.bridgeExpr(e, "assignField")
	}
	left, in := c.expr(e.Left).val, c.expr(&e.Args[0]).val
	site := c.site()
	link := &blink{temp: c.temp()}
	return bexpr{val: func(f *bframe, out *Value) error {
		if err := in(f, out); err != nil {
			return err
		}
		var r Value
		if err := left(f, &r); err != nil {
			*out = Null
			return err
		}
		if f.vm.boundVerifyNow() && f.vm.boundVerified%2 == 0 {
			if _, want, ok := link.stored(f, &r, out, field); ok {
				f.flushExact(site.scope)
				err := f.vm.assignPath(r, []string{field}, *out)
				f.load(site)
				link.verifyStored(&r, out, &want, err)
				return err
			}
		}
		if link.write(f, &r, out, field) {
			f.wide = f.wide || isRefKind(out)
			return nil
		}
		f.bridged("assignField")
		f.flushExact(site.scope)
		err := f.vm.assignPath(r, []string{field}, *out)
		f.load(site)
		if err != nil {
			*out = Null
			return err
		}
		link.learn(f, &r, field)
		return nil
	}}
}

// incrementName is evalIncrementExpression for any other name.
func (c *binder) incrementName(e *ir.Expr, postfix bool, sign string) bexpr {
	read, store := c.expr(e.Left).val, c.store(e.Left.Name)
	operator := "+"
	if sign == "--" {
		operator = "-"
	}
	return bexpr{val: func(f *bframe, out *Value) error {
		var current Value
		if err := read(f, &current); err != nil {
			*out = Null
			return err
		}
		next, err := f.vm.evalBinary(operator, current, Int(1), f.result)
		if err != nil {
			*out = Null
			return err
		}
		*out = next
		if postfix {
			*out = current
		}
		return store(f, &next)
	}}
}

func (c *binder) coalesce(e *ir.Expr) bexpr {
	if len(e.Args) != 2 || e.Args[0].Kind == ir.ExprSOQL {
		return c.bridgeExpr(e, "coalesce")
	}
	left, right := c.expr(&e.Args[0]).val, c.expr(&e.Args[1]).val
	promote := strings.EqualFold(c.declared(e), "Long")
	return bexpr{val: func(f *bframe, out *Value) error {
		err := left(f, out)
		if err == nil && out.Kind == ValueNull {
			err = right(f, out)
		}
		if err == nil && promote && out.Kind == ValueInt {
			out.Type, out.Static = "Long", "Long"
		}
		return err
	}}
}

func (c *binder) increment(e *ir.Expr, postfix bool, sign string) bexpr {
	if e.Left == nil || e.Left.Kind != ir.ExprVariable {
		return c.bridgeExpr(e, "increment")
	}
	i, ok := c.local(e.Left.Name)
	if !ok || c.unit.slots[i].kind != bkInteger || c.unit.slots[i].final {
		return c.incrementName(e, postfix, sign)
	}
	step := int64(1)
	operator := "+"
	if sign == "--" {
		step, operator = -1, "-"
	}
	local := c.readLocal(i)
	quick, read := local.i, local.val
	store := c.store(e.Left.Name)
	return bexpr{typ: "Integer", val: func(f *bframe, out *Value) error {
		if v, ok := quick(f); ok {
			next := int64(int32(v + step))
			f.setIntLocal(i, next)
			if !postfix {
				v = next
			}
			setInt(out, v, false)
			if postfix {
				out.Static = f.unit.slots[i].static
			}
			return nil
		}
		var current Value
		if err := read(f, &current); err != nil {
			*out = Null
			return err
		}
		next, err := f.vm.evalBinary(operator, current, Int(1), f.result)
		if err != nil {
			*out = Null
			return err
		}
		*out = next
		if postfix {
			*out = current
		}
		return store(f, &next)
	}}
}

// boundPlatformRoots are the classes whose statics dispatch reaches without
// asking a fixture, a hosted service or the project first. The value tells
// that a call on scalars reads and returns scalars.
var boundPlatformRoots = map[string]bool{
	"String": true, "Math": true, "Integer": true, "Long": true, "Decimal": true, "Double": true, "Boolean": true,
	"Assert": true, "Date": false, "Datetime": false, "Time": false, "JSON": false, "Pattern": false, "EncodingUtil": false, "Blob": false,
}

var boundPlatformMembers = map[string]bool{
	"System.assert": true, "System.assertEquals": true, "System.assertNotEquals": true, "System.debug": false, "System.now": false, "System.today": false,
	"System.currentTimeMillis": false, "Test.isRunningTest": true, "UserInfo.getUserId": false, "Limits.getCpuTime": true,
}

// platformStatic resolves a call that reaches a platform static whatever the
// arguments are.
func (c *binder) platformStatic(callee string) (canonical string, pure, ok bool) {
	canonical = normalizeStaticCallCasing(callee)
	if builtin, found := canonicalBuiltinStaticCall(canonical); found {
		canonical = builtin
	}
	root, member, dotted := strings.Cut(canonical, ".")
	if !dotted || strings.Contains(member, ".") {
		return "", false, false
	}
	pure, ok = boundPlatformRoots[root]
	if !ok {
		pure, ok = boundPlatformMembers[canonical]
	}
	if !ok || !c.platformFirst(callee, normalizeStaticCallCasing(callee)) || normalizeStaticCallCasing(canonical) != canonical {
		return "", false, false
	}
	if _, hidden := unsupportedIntegrationSurface(canonical); hidden {
		return "", false, false
	}
	if _, hidden := unsupportedCoreStaticSurface(canonical); hidden {
		return "", false, false
	}
	return canonical, pure, true
}

func (c *binder) callPlatform(callee string, pure bool, pos int, args bargs, site *bsite) bexpr {
	getCPU, operands := callee == "Limits.getCpuTime" && len(args.in) == 0, args.boperands
	x := bexpr{}
	switch callee {
	case "String.isBlank", "String.isNotBlank", "String.isEmpty", "String.isNotEmpty":
		if len(args.in) == 1 && args.in[0].s != nil {
			text, want := args.in[0].s, strings.Contains(callee, ".is") && !strings.Contains(callee, "Not")
			blank := strings.HasSuffix(callee, "Blank")
			x.b = func(f *bframe) (bool, bool) {
				s, ok := text(f)
				if !ok || s != "" && blank && (s[0] <= ' ' || s[0] >= 0x7f) {
					return false, false
				}
				f.vm.loadHeapLibraryCall(callee)
				return (s == "") == want, true
			}
		}
	}
	x.val = x.lanesFirst(func(f *bframe, out *Value) error {
		vm := f.vm
		if getCPU {
			vm.loadHeapLibraryCall(callee)
			v, _ := vm.limitValue("getCpuTime")
			*out = v
			return nil
		}
		previous := vm.callPos
		if pos > 0 {
			vm.callPos = pos
		}
		values, err := operands.eval(f)
		if err != nil {
			vm.callPos = previous
			*out = Null
			return err
		}
		plain := pure
		for i := range values {
			plain = plain && !isRefKind(&values[i])
		}
		var v Value
		if plain {
			vm.loadHeapLibraryCall(callee)
			v, err = vm.platformStaticMember(callee, values, nil, "", f.result, nil)
		} else {
			if boundStatsOn {
				f.bridged("platform " + callee)
			}
			f.flushExact(site.scope)
			v, err = vm.finishBoundPlatform(callee, values, f.result)
			f.load(site)
		}
		vm.callPos = previous
		*out = v
		f.vm.stampExpression(out, err)
		return err
	})
	return x
}

func (vm *VM) finishBoundPlatform(callee string, args []Value, result *Result) (Value, error) {
	if (vm.heapAccount != nil || vm.limits.heapSampleCount != 0 && vm.heapWindow) && !vm.heapObservedCall(callee, Value{}, args) {
		defer vm.suspendHeapAccount()()
	}
	section := vm.heapOpaqueCall(callee, Value{}, false, args)
	if section != nil {
		defer vm.closeHeapSection(section)
	}
	vm.markRootCollectionRefsEscaped(args...)
	vm.loadHeapLibraryCall(callee)
	value, err := vm.platformStaticMember(callee, args, nil, "", result, nil)
	vm.heapBoundResult(section, value)
	return value, err
}

// integerMathRan does what an Integer Math call notes about the heap.
func (vm *VM) integerMathRan(callee string) {
	vm.loadHeapLibraryCall(callee)
	if !vm.limits.heapIntegerMathLoaded {
		vm.rememberIntegerMathResult(Value{Kind: ValueInt}, nil)
	}
}

// boundStringMembers are String members that read their receiver and plain
// arguments and nothing else, under the same rules in every API version.
var boundStringMembers = map[string]bool{
	"tolowercase": true, "touppercase": true, "trim": true, "contains": true, "lastindexof": true, "startswith": true, "endswith": true,
	"containsignorecase": true, "startswithignorecase": true, "endswithignorecase": true, "equalsignorecase": true, "isnumeric": true,
	"removestart": true, "removeend": true, "substringbefore": true, "substringafter": true, "substringbeforelast": true, "substringafterlast": true,
	"substringbetween": true, "leftpad": true, "rightpad": true, "capitalize": true, "uncapitalize": true, "reverse": true, "isalphanumeric": true,
	"isalpha": true, "replace": true, "remove": true, "deletewhitespace": true, "normalizespace": true, "containsany": true, "countmatches": true, "containsonly": true,
}

func scalars(values []Value) bool {
	for i := range values {
		if isRefKind(&values[i]) {
			return false
		}
	}
	return true
}
