package vm

import (
	"maps"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/overload"
)

// TypedExpression is one expression of the registered classes with the type
// that running code gives it and the one that the checker gives it.
type TypedExpression struct {
	Class, Method string
	Pos           int
	Expr          ir.Expr
	Running       string
	Checked       string
	// RunningChoice and CheckedChoice are set for a call with a choice of
	// methods: what the types of its arguments bind it to, either way.
	RunningChoice string
	CheckedChoice string
}

// CompareDeclaredTypes types every expression in the bodies of the project's
// classes twice, so that a test can hold the two against each other. Nothing
// runs.
func (vm *VM) CompareDeclaredTypes(report func(TypedExpression)) {
	if vm.expressionTypeResolver == nil {
		return
	}
	method, class, namespace := vm.currentMethod, vm.currentClass, vm.currentNamespace
	defer func() { vm.currentMethod, vm.currentClass, vm.currentNamespace = method, class, namespace }()
	classes := maps.Collect(vm.ClassEntries())
	seen := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(classes)) {
		class := classes[name]
		if class.PlatformType || class.Dependency || seen[strings.ToLower(runtimeClassName(class))] {
			continue
		}
		seen[strings.ToLower(runtimeClassName(class))] = true
		bodies := slices.Collect(maps.Values(class.Methods))
		bodies = append(append(append(bodies, class.Constructors...), class.StaticInitializers...), class.InstanceInitializers...)
		for _, fields := range []map[string]Field{class.Fields, class.StaticFields} {
			for _, field := range fields {
				for _, accessor := range []*Method{field.Getter, field.Setter} {
					if accessor != nil {
						bodies = append(bodies, *accessor)
					}
				}
			}
		}
		slices.SortStableFunc(bodies, func(left, right Method) int { return left.Line - right.Line })
		for _, body := range bodies {
			body.ClassName = runtimeClassName(class)
			vm.currentMethod, vm.currentClass, vm.currentNamespace = body, body.ClassName, class.Namespace
			walk := typeComparison{vm: vm, report: report, locals: map[string]string{}}
			for _, param := range body.Params {
				walk.declare(param.Name, param.Type)
			}
			walk.statements(body.Program.Instructions)
		}
	}
}

type typeComparison struct {
	vm     *VM
	report func(TypedExpression)
	locals map[string]string
}

func (c *typeComparison) localType(name string) (string, bool) {
	for local, typ := range c.locals {
		if strings.EqualFold(local, name) {
			return typ, true
		}
	}
	return "", false
}

func (c *typeComparison) declare(name, typ string) {
	c.locals[name] = c.vm.resolveTypeNameInClass(c.vm.currentClass, typ)
}

// block types statements that have names of their own.
func (c *typeComparison) block(statements ...[]ir.Instruction) {
	outer := maps.Clone(c.locals)
	for _, list := range statements {
		c.statements(list)
	}
	c.locals = outer
}

func (c *typeComparison) statements(list []ir.Instruction) {
	for i := range list {
		c.statement(&list[i])
	}
}

func (c *typeComparison) statement(inst *ir.Instruction) {
	outer := c.locals
	scoped := inst.Op != ir.OpDeclare && inst.Op != ir.OpDeclGroup
	if scoped {
		c.locals = maps.Clone(outer)
	}
	if inst.Init != nil {
		c.statement(inst.Init)
	}
	c.statements(inst.Inits)
	c.expression(&inst.Expr)
	if inst.Name != "" && inst.Type != "" && (inst.Op == ir.OpDeclare || inst.Op == ir.OpForEach) {
		c.declare(inst.Name, inst.Type)
	}
	c.block(inst.Then)
	c.block(inst.Else)
	if inst.Update != nil {
		c.block([]ir.Instruction{*inst.Update})
	}
	c.block(inst.Updates)
	for _, clause := range inst.Catches {
		saved := maps.Clone(c.locals)
		if clause.Name != "" && len(clause.Types) != 0 {
			c.declare(clause.Name, clause.Types[0])
		}
		c.block(clause.Body)
		c.locals = saved
	}
	c.block(inst.Finally)
	for _, branch := range inst.Cases {
		saved := maps.Clone(c.locals)
		for i := range branch.Exprs {
			if rest, ok := strings.CutPrefix(branch.Exprs[i].Name, "__typecase:"); ok {
				if typ, name, bound := strings.Cut(rest, ":"); bound && name != "" {
					c.declare(name, typ)
				}
				continue
			}
			c.expression(&branch.Exprs[i])
		}
		c.block(branch.Body)
		c.locals = saved
	}
	if scoped {
		c.locals = outer
	}
}

func (c *typeComparison) expression(e *ir.Expr) {
	if e == nil || e.Kind == "" {
		return
	}
	d := c.vm.declaredTypesOf(c)
	typed := TypedExpression{Class: c.vm.currentClass, Method: c.vm.currentMethod.Name, Pos: e.Pos, Expr: *e, Running: d.of(e), Checked: c.checked(e)}
	if e.Kind == ir.ExprCall && len(e.Args) != 0 {
		typed.RunningChoice, typed.CheckedChoice = c.choices(&d, e)
	}
	c.report(typed)
	if e.Left != nil && !(e.Kind == ir.ExprCall && d.of(e.Left) == "" && exprReceiverName(*e.Left) != "") {
		c.expression(e.Left)
	}
	if e.Operator != "instanceof" {
		c.expression(e.Right)
	}
	for i := range e.Args {
		c.expression(&e.Args[i])
	}
	for i := range e.NamedArgs {
		c.expression(&e.NamedArgs[i].Expr)
	}
}

func (c *typeComparison) checked(e *ir.Expr) string {
	typ := c.vm.expressionTypeResolver(*e, c.locals, c.vm.currentClass)
	if typ == "" || strings.EqualFold(typ, "null") {
		return strings.ToLower(typ)
	}
	if strings.EqualFold(typ, "Database.QueryResult") {
		return "List<SObject>" // the checker's name for a dynamic query, see semaOverloadArgs
	}
	return c.vm.resolveTypeNameInClass(c.vm.currentClass, typ)
}

func (c *typeComparison) choices(d *declaredTypes, e *ir.Expr) (string, string) {
	if strings.HasPrefix(e.Callee, "__") && !strings.HasPrefix(e.Callee, "__safe_call:") || strings.HasPrefix(e.Callee, "newlit:") {
		return "", ""
	}
	call := d.callOf(e)
	call.Args = make([]string, len(e.Args))
	if call.Type == "" || c.vm.chooseOverload(call).Outcome != overload.Unknown {
		return "", ""
	}
	choose := func(typeOf func(*ir.Expr) string) string {
		bound := call
		bound.Args = make([]string, len(e.Args))
		for i := range e.Args {
			if typ := typeOf(&e.Args[i]); !strings.EqualFold(typ, "void") {
				bound.Args[i] = typ
			}
		}
		choice := c.vm.chooseOverload(bound)
		if choice.Method == nil {
			return choice.Outcome.String()
		}
		return choice.Method.ClassName + "." + apexMethodMemberName(choice.Method.Name) + methodParamSignature(*choice.Method)
	}
	return choose(d.of), choose(c.checked)
}
