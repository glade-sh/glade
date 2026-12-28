package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/ir"
)

// The order that receiver_order.go describes, for bound bodies. A call reads its
// receiver first, and an assignment evaluates its value first. Where a part of
// an assignment is evaluated once and kept while other parts run code, the
// interpreter carries it out.

// A local can hide a getter only at the start of a path.
func (c *binder) namesGetter(name string) bool {
	root, rest, dotted := strings.Cut(name, ".")
	return dotted && c.vm.namesGetter(rest) || c.vm.hasGetterNamed(root) && !strings.EqualFold(root, "this") && !c.peek(root)
}

// callsVariable is that of the VM for the names visible here.
func (c *binder) callsVariable(callee string, args int) bool {
	root, _, dotted := strings.Cut(callee, ".")
	return dotted && (c.peek(root) || c.callsOwn(callee, args))
}

func (c *binder) expressionsRun(exprs []ir.Expr) bool {
	return expressionsRun(exprs, c.namesGetter, c.callsVariable)
}

// assignmentOrder inspects the lowered binary once. Its left operand already
// contains the receiver, the index (if any) and the field being updated.
// A static initializer can replace the target until its class has started.
func (c *binder) assignmentOrder(e *ir.Expr) (bridge bool, owners []string) {
	last := &e.Args[len(e.Args)-1]
	if _, right := compoundAssignment(last); right == nil {
		return e.Operator == "[]=" && c.expressionsRun(e.Args[:1]), nil
	}
	// A chain of plain fields is safe to read again. If a getter, a call
	// or a possible conversion can move the target, retain the root in the
	// interpreter (EvalParent.moved).
	bridge = walkExpression(last, func(part *ir.Expr) bool {
		if !c.onlyReads(part) {
			return true
		}
		if part.Kind == ir.ExprVariable {
			if owner := c.startsStatic(part.Name); owner != "" && !slices.Contains(owners, owner) {
				owners = append(owners, owner)
			}
		}
		return false
	})
	return bridge, owners
}

// onlyReads checks one node. String concatenation can run an Apex toString
// even when neither operand contains an explicit call.
func (c *binder) onlyReads(part *ir.Expr) bool {
	switch part.Kind {
	case ir.ExprSOQL:
		return false
	case ir.ExprVariable:
		return !c.namesGetter(part.Name)
	case ir.ExprBinary:
		switch part.Operator {
		case "+":
			return c.plainOperand(part.Left) && c.plainOperand(part.Right)
		case "-", "*", "/", "&", "|", "^":
			return true
		}
		return false // A comparison can call equals.
	case ir.ExprCall:
		if field, ok := strings.CutPrefix(part.Callee, "__field:"); ok {
			return !c.vm.namesGetter(field)
		}
		if part.Operator == "[]" || strings.HasPrefix(part.Callee, "__cast:") || part.Callee == "__ternary" {
			return true
		}
		canonical, _ := canonicalBuiltinStaticCall(part.Callee)
		return strings.HasPrefix(canonical, "Math.") && canonical != "Math.random" && !c.callsVariable(part.Callee, len(part.Args))
	}
	return true
}

func (c *binder) plainOperand(e *ir.Expr) bool {
	if e == nil {
		return false
	}
	return c.vm.plainOperandType(c.class, c.declared(e))
}

func (vm *VM) plainOperandType(class, typ string) bool {
	return scalarKind(vm.scalarTypeKind(class, typ)) || strings.EqualFold(typ, "Date") || strings.EqualFold(typ, "Datetime")
}

// namesValue tells whether the name before the last dot of a call stands for a
// value, not for a type.
func (c *binder) namesValue(callee string) bool {
	dot := strings.LastIndexByte(callee, '.')
	if dot <= 0 {
		return false
	}
	name := callee[:dot]
	root, _, dotted := strings.Cut(name, ".")
	if strings.EqualFold(name, "this") || strings.EqualFold(root, "super") {
		return false
	}
	if c.peek(root) || strings.EqualFold(root, "this") {
		return true
	}
	if _, _, field := c.vm.lookupField(c.class, root); field {
		return true
	}
	if _, _, static := c.vm.lookupStaticFieldForReceiver(c.class, root, c.method.Dependency); static {
		return true // of the class or of one around it
	}
	if !dotted {
		return false
	}
	if _, class := c.vm.lookupClassRaw(name); class {
		return false
	}
	class, ok := c.vm.lookupClassRaw(root)
	return ok && !class.PlatformType
}

// started tells whether the static code of all these classes has begun.
func (vm *VM) started(owners []string) bool {
	for _, owner := range owners {
		if _, ok := vm.staticInitState[owner]; !ok {
			return false
		}
	}
	return true
}

// startsStatic returns the class whose static code runs when the receiver
// called name is read, or no class.
func (c *binder) startsStatic(name string) string {
	class, field, dotted := strings.Cut(name, ".")
	if !dotted || c.peek(class) || strings.EqualFold(class, "this") {
		return ""
	}
	field, _, _ = strings.Cut(field, ".")
	static, owner, _ := c.vm.lookupStaticFieldForReceiver(class, field, c.method.Dependency)
	if static.Getter != nil {
		return "" // That code runs in either order.
	}
	return owner
}

// readFirst tells whether the receiver called name comes before the arguments.
// It does not while static code of its class still has to run.
func (vm *VM) readFirst(owner string) bool {
	if owner == "" {
		return true
	}
	_, started := vm.staticInitState[owner]
	return started
}

// compoundElement binds the list and index once, then only the right
// operand of the lowered binary.
// updateListElement checks the index and uses it for both the get and set.
// assignmentOrder leaves expressions that can change the list to the interpreter.
func (c *binder) compoundElement(e *ir.Expr, name, op string, right *ir.Expr) bexpr {
	list, index, rhs := c.expr(e.Left).val, c.expr(&e.Args[0]).val, c.expr(right).val
	consumed := e.Args[1].Value == consumedCompoundMark
	site := c.site()
	return bexpr{val: func(f *bframe, out *Value) error {
		target := receiverByName{name: name}
		if err := list(f, &target.value); err != nil {
			*out = Null
			return err
		}
		var at Value
		if err := index(f, &at); err != nil {
			*out = Null
			return err
		}
		f.flushExact(site.scope)
		value, err := f.vm.updateListElement(target, at, false, false, op, consumed, func() (Value, error) {
			var v Value
			err := rhs(f, &v)
			return v, err
		}, f.result)
		f.load(site)
		*out = value
		f.vm.stampExpression(out, err)
		return err
	}}
}
