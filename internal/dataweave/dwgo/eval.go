package dwgo

import (
	"context"
	"errors"
	"fmt"
	"math"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/dataweave"
)

const (
	evalMaxBytes      = dataweave.MaxPayloadBytes
	evalMaxItems      = 500_000
	evalMaxDepth      = 256
	evalMaxNesting    = 20000
	evalMaxSteps      = 5000000
	evalMaxAllocation = 8 * evalMaxBytes
	evalValueBytes    = 128
	evalFieldBytes    = 160
)

type evaluator struct {
	ctx       context.Context
	modules   map[string]*program
	loaded    map[string]*evalScope
	loading   map[string]bool
	depth     int
	steps     int
	allocated int
	// liveHeap measures live heap bytes. When set, reaching the allocation
	// ceiling rechecks live memory instead of failing on garbage already freed.
	liveHeap func() int
}

type evalScope struct {
	parent   *evalScope
	bindings map[string]*evalBinding
}

type evalBinding struct {
	value   value
	attrs   []field
	pending *expression
	scope   *evalScope
	active  bool
}

func evaluate(ctx context.Context, main *program, inputs map[string]value, modules map[string]*program) (value, error) {
	if err := ctx.Err(); err != nil {
		return value{}, err
	}
	if main == nil {
		return value{}, &diagnostic{message: "missing transformation"}
	}
	e := evaluator{ctx: ctx, modules: modules, loaded: make(map[string]*evalScope), loading: make(map[string]bool), liveHeap: processLiveHeap}
	scope, err := e.programScope(main, inputs)
	if err != nil {
		return value{}, e.diagnostic(position{}, err)
	}
	result, err := e.eval(main.body, scope)
	if canceled := ctx.Err(); canceled != nil {
		return value{}, canceled
	}
	return result, err
}

func (e *evaluator) diagnostic(at position, err error) error {
	if err == nil {
		return nil
	}
	if canceled := e.ctx.Err(); canceled != nil {
		return canceled
	}
	if d, ok := err.(*diagnostic); ok {
		if d.at.line != 0 || at.line == 0 {
			return d
		}
		return &diagnostic{at: at, message: d.message, cause: d.cause}
	}
	return &diagnostic{at: at, message: err.Error(), cause: err}
}

func (e *evaluator) tick() error {
	if err := e.ctx.Err(); err != nil {
		return err
	}
	e.steps++
	if e.steps > evalMaxSteps {
		return gapf("evaluation work limit exceeded")
	}
	return nil
}

// allocate charges count items against the allocation ceiling. The running
// total also counts copies that are already garbage, such as the lists an
// accumulating ++ replaces, so at the ceiling it is reset to the measured live
// heap and only live memory over the ceiling fails.
func (e *evaluator) allocate(count, itemBytes int) error {
	if count > (evalMaxAllocation-e.allocated)/itemBytes && e.liveHeap != nil {
		e.allocated = min(max(e.liveHeap(), 0), evalMaxAllocation)
	}
	if count > (evalMaxAllocation-e.allocated)/itemBytes {
		return gapf("evaluation allocation limit exceeded")
	}
	e.allocated += count * itemBytes
	return nil
}

// processLiveHeap collects garbage and returns the bytes still reachable. The
// worker process serves one request, so this is that evaluation's live data.
func processLiveHeap() int {
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return int(min(stats.HeapAlloc, uint64(math.MaxInt)))
}

func evalOutputLimit() error {
	return outputLimit()
}

func evalCollectionLimit() error {
	return &gapError{err: &diagnostic{message: "evaluation collection limit exceeded"}}
}

func evalNull() value          { return value{kind: "null"} }
func evalBool(flag bool) value { return value{kind: "boolean", flag: flag} }
func evalText(s string) value  { return value{kind: "string", text: s} }
func evalInteger(n int64) value {
	return value{kind: "decimal", text: strconv.FormatInt(n, 10)}
}

func evalIsList(v value) bool   { return v.kind == "list" || v.kind == "query-list" }
func evalIsObject(v value) bool { return v.kind == "map" || v.kind == "object" }

func (e *evaluator) programScope(p *program, inputs map[string]value) (*evalScope, error) {
	base := &evalScope{bindings: make(map[string]*evalBinding)}
	var imports importScope
	for _, imp := range p.imports {
		if err := e.tick(); err != nil {
			return nil, err
		}
		if err := e.addImport(base, &imports, imp); err != nil {
			return nil, err
		}
	}
	for name := range p.inputs {
		if _, supplied := inputs[name]; !supplied {
			base.bindings[name] = &evalBinding{value: evalNull()}
		}
	}
	for name, input := range inputs {
		base.bindings[name] = &evalBinding{value: input}
	}
	if _, ok := base.bindings["payload"]; !ok {
		base.bindings["payload"] = &evalBinding{value: evalNull()}
	}
	scope := &evalScope{parent: base, bindings: make(map[string]*evalBinding, len(p.declarations))}
	functions := make(map[string][]declaration)
	for _, decl := range p.declarations {
		if decl.isFunc {
			functions[decl.name] = append(functions[decl.name], decl)
		}
	}
	for _, decl := range p.declarations {
		group := functions[decl.name]
		if !decl.isFunc {
			if len(group) != 0 {
				return nil, gapf("overloaded or redeclared function %s is not supported", decl.name)
			}
			scope.bindings[decl.name] = &evalBinding{pending: decl.body, scope: scope}
			continue
		}
		if scope.bindings[decl.name] == nil {
			fn, err := e.declaredFunction(group, scope)
			if err != nil {
				return nil, err
			}
			scope.bindings[decl.name] = &evalBinding{value: fn}
		}
	}
	return scope, nil
}

func (e *evaluator) module(name string) (*evalScope, error) {
	if e.loading[name] {
		return nil, fmt.Errorf("module import cycle involving %s", name)
	}
	if scope := e.loaded[name]; scope != nil {
		return scope, nil
	}
	p := e.modules[name]
	if p == nil || strings.HasPrefix(name, "dw::") {
		return nil, gapf("unknown module %s", name)
	}
	if len(e.loading) >= evalMaxDepth {
		return nil, gapf("module import depth limit exceeded")
	}
	e.loading[name] = true
	defer delete(e.loading, name)
	scope, err := e.programScope(p, nil)
	if err != nil {
		return nil, err
	}
	e.loaded[name] = scope
	return scope, nil
}

func (imp importDecl) bindingName() string {
	if imp.alias != "" {
		return imp.alias
	}
	if imp.name != "" {
		return imp.name
	}
	if n := strings.LastIndex(imp.module, "::"); n >= 0 {
		return imp.module[n+2:]
	}
	return imp.module
}

func (e *evaluator) addImport(scope *evalScope, imports *importScope, imp importDecl) error {
	moduleName, name, alias := imp.module, imp.name, imp.bindingName()
	if isStandardModule(moduleName) {
		switch name {
		case "":
			scope.bindings[alias+"::"] = &evalBinding{value: evalText(moduleName)}
		case "*":
			imports.wildcards = append(imports.wildcards, moduleName)
			scope.bindings["*"+moduleName] = &evalBinding{value: evalText(moduleName)}
		default:
			v, ok := e.standard(moduleName, name)
			if !ok {
				if slices.Contains(projectBuiltinModules, moduleName) && moduleName != projectRuntimeModule && moduleName != projectStringsModule && moduleName != cryptoModule && moduleName != urlModule {
					return gapf("unsupported export %s::%s", moduleName, name)
				}
				return fmt.Errorf("module %s has no export %s", moduleName, name)
			}
			if imports.claim(imp) {
				scope.bindings[alias] = &evalBinding{value: v}
			}
		}
		return nil
	}
	module, err := e.module(moduleName)
	if err != nil {
		return err
	}
	switch name {
	case "", "*":
		for exported, binding := range module.bindings {
			if err := e.tick(); err != nil {
				return err
			}
			key := exported
			if name == "" {
				key = alias + "::" + exported
			} else if !imports.claim(importDecl{module: moduleName, name: exported}) {
				continue
			}
			scope.bindings[key] = binding
		}
	default:
		binding := module.bindings[name]
		if binding == nil {
			return fmt.Errorf("module %s has no export %s", moduleName, name)
		}
		if imports.claim(imp) {
			scope.bindings[alias] = binding
		}
	}
	return nil
}

var standardModules = append([]string{"dw::Core", "dw::System", binaryModule, arraysModule, objectsModule, valuesModule}, projectBuiltinModules...)

func isStandardModule(name string) bool {
	return slices.Contains(standardModules, name)
}

func (e *evaluator) standard(module, name string) (value, bool) {
	if builtin, ok := e.treeBuiltin(module, name); ok {
		return builtin, true
	}
	if builtin, ok := e.infixBuiltin(module, name); ok {
		return builtin, true
	}
	if builtin, ok := projectBuiltin(module, name); ok {
		return e.budgetBuiltin(name, builtin), true
	}
	switch module {
	case "dw::Core":
		if evalIsHigherOrder(name) {
			return value{kind: "function", call: func(args []value) (value, error) {
				if len(args) != 2 || args[1].kind != "function" {
					return value{}, fmt.Errorf("%s expects a value and a function", name)
				}
				return e.higherOrder(name, args[0], args[1], func(params []value) (value, error) {
					return e.call(args[1], params, true)
				})
			}}, true
		}
		if name == "envVar" || name == "envVars" {
			return value{}, false
		}
		if fn, ok := e.coreOperation(name); ok {
			return fn, true
		}
		fn, ok := builtinValue(name)
		if ok {
			fn = e.budgetBuiltin(name, fn)
		}
		return fn, ok
	case "dw::System", "dw::Runtime":
		return builtinValue(module + "::" + name)
	case binaryModule:
		fn, ok := binaryBuiltin(name)
		if ok {
			fn = e.budgetBuiltin(name, fn)
		}
		return fn, ok
	}
	return value{}, false
}

func (e *evaluator) resolve(binding *evalBinding, name string) (field, error) {
	if binding.pending == nil {
		return field{value: binding.value, attrs: binding.attrs}, nil
	}
	if binding.active {
		return field{}, fmt.Errorf("declaration cycle involving %s", name)
	}
	binding.active = true
	result, err := e.baseSelection(binding.pending, binding.scope)
	binding.active = false
	if err != nil {
		return field{}, err
	}
	binding.value, binding.attrs, binding.pending = result.value, result.attrs, nil
	return result, nil
}

func (e *evaluator) lookup(scope *evalScope, name string) (field, error) {
	namespace, member, qualified := strings.Cut(name, "::")
	for current := scope; current != nil; current = current.parent {
		if binding := current.bindings[name]; binding != nil {
			return e.resolve(binding, name)
		}
		if qualified {
			if alias := current.bindings[namespace+"::"]; alias != nil {
				if v, ok := e.standard(alias.value.text, member); ok {
					return field{value: v}, nil
				}
			}
		} else {
			for _, module := range standardModules {
				if current.bindings["*"+module] != nil {
					if v, ok := e.standard(module, name); ok {
						return field{value: v}, nil
					}
				}
			}
		}
	}
	if qualified {
		last := strings.LastIndex(name, "::")
		if v, ok := e.standard(name[:last], name[last+2:]); ok {
			return field{value: v}, nil
		}
	} else {
		if _, known := projectBuiltinRegistry[typesModule]["is"+name+"Type"]; known {
			return field{value: value{kind: "type", text: name}}, nil
		}
		if v, ok := e.standard("dw::Core", name); ok {
			return field{value: v}, nil
		}
		if name == "envVar" || name == "envVars" {
			if v, ok := e.standard("dw::System", name); ok {
				return field{value: v}, nil
			}
		}
	}
	// Java interop is delegated only to the builtin that denies it.
	if strings.HasPrefix(name, "java!") {
		if v, ok := builtinValue(name); ok {
			return field{value: v}, nil
		}
		return field{}, gapf("Java interop is not permitted")
	}
	return field{}, &gapError{err: unresolvedNameError(name)}
}

func (e *evaluator) declaredFunction(group []declaration, scope *evalScope) (value, error) {
	first := group[0]
	if len(group) == 1 {
		return e.function(first.params, first.defaults, first.body, scope), nil
	}
	// Leave signatures outside the captured scalar overloads on the engine-gap path.
	for _, decl := range group {
		for _, typ := range decl.paramTypes {
			switch typ {
			case "", "Any", "String", "Number", "Date":
			default:
				return value{}, gapf("unsupported overload parameter type %s in %s", typ, first.name)
			}
		}
	}
	return value{kind: "function", call: func(args []value) (value, error) {
		// In declaration order, try direct matches (including Any) before coercion.
		for _, coerce := range []bool{false, true} {
			for _, decl := range group {
				if err := e.tick(); err != nil {
					return value{}, err
				}
				bound, ok, err := e.overloadArguments(decl, args, coerce)
				if err != nil {
					return value{}, err
				}
				if ok {
					return e.function(decl.params, decl.defaults, decl.body, scope).call(bound)
				}
			}
		}
		return value{}, fmt.Errorf("no matching overload of %s for the supplied arguments", first.name)
	}}, nil
}

func (e *evaluator) overloadArguments(decl declaration, args []value, coerce bool) ([]value, bool, error) {
	if len(args) > len(decl.params) {
		return nil, false, nil
	}
	if len(args) < len(decl.params) && (decl.defaults == nil || slices.Contains(decl.defaults[len(args):], nil)) {
		return nil, false, nil
	}
	var converted []value
	for i, arg := range args {
		typ := decl.paramTypes[i]
		if typ == "" || evalIsType(arg, typ) {
			continue
		}
		if !coerce {
			return nil, false, nil
		}
		v, err := evalCast(arg, typ, evalNull())
		if err != nil {
			var gap *gapError
			var host *dataweave.HostError
			if errors.As(err, &gap) || errors.As(err, &host) {
				return nil, false, err
			}
			return nil, false, nil
		}
		if converted == nil {
			if err := e.allocate(len(args), evalValueBytes); err != nil {
				return nil, false, err
			}
			converted = slices.Clone(args)
		}
		converted[i] = v
	}
	if converted != nil {
		return converted, true, nil
	}
	return args, true, nil
}

type userFunction struct {
	names    []string
	defaults []*expression
	body     *expression
	parent   *evalScope
}

type tailCall struct {
	function *userFunction
	args     []value // non-nil for a requested call, even with no arguments
	at       position
}

type unresolvedNameError string

func (name unresolvedNameError) Error() string { return "unknown name " + string(name) }

func (e *evaluator) function(names []string, defaults []*expression, body *expression, parent *evalScope) value {
	user := &userFunction{names: names, defaults: defaults, body: body, parent: parent}
	// Function values carry their lexical arity for higher-order callbacks,
	// which may supply more context than the callback declares.
	fn := value{
		kind: "function", class: strconv.Itoa(len(names)), userFunction: user,
		call: func(args []value) (value, error) { return e.callUserFunction(user, args) },
	}
	if defaults != nil {
		fn.defaultArg = func(index int) (value, bool, error) {
			return user.defaultAt(e, index, &evalScope{parent: parent, bindings: map[string]*evalBinding{}})
		}
	}
	return fn
}

func (fn *userFunction) defaultAt(e *evaluator, index int, scope *evalScope) (value, bool, error) {
	if index >= len(fn.defaults) || fn.defaults[index] == nil {
		return value{}, false, nil
	}
	v, err := e.eval(fn.defaults[index], scope)
	return v, true, err
}

func (fn *userFunction) bind(e *evaluator, args []value) (*evalScope, error) {
	if len(args) > len(fn.names) {
		return nil, fmt.Errorf("function expects %d arguments, got %d", len(fn.names), len(args))
	}
	scope := &evalScope{parent: fn.parent, bindings: make(map[string]*evalBinding, len(fn.names))}
	for i, name := range fn.names {
		if i < len(args) {
			scope.bindings[name] = &evalBinding{value: args[i]}
			continue
		}
		// Defaults may refer to parameters bound earlier in this call.
		v, ok, err := fn.defaultAt(e, i, scope)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("function expects %d arguments, got %d", len(fn.names), len(args))
		}
		scope.bindings[name] = &evalBinding{value: v}
	}
	return scope, nil
}

func (e *evaluator) callUserFunction(fn *userFunction, args []value) (value, error) {
	next := tailCall{function: fn}
	for {
		// Each call has fresh bindings so closures retain their original scope.
		scope, err := fn.bind(e, args)
		if err != nil {
			return value{}, e.diagnostic(next.at, err)
		}
		result, err := e.evalTail(fn.body, scope, &next)
		if err != nil || next.args == nil {
			return result, err
		}
		args, next.args = next.args, nil
	}
}

func (e *evaluator) call(fn value, args []value, callback bool) (value, error) {
	if err := e.tick(); err != nil {
		return value{}, err
	}
	if fn.kind != "function" || fn.call == nil {
		return value{}, fmt.Errorf("expected function, got %s", fn.kind)
	}
	if callback && fn.class != "" {
		if arity, err := strconv.Atoi(fn.class); err == nil && arity >= 0 && arity < len(args) {
			args = args[:arity]
		}
	}
	return fn.call(args)
}

func (e *evaluator) eval(expr *expression, scope *evalScope) (value, error) {
	return e.evalTail(expr, scope, nil)
}

// Only expressions that can return the callee's result directly carry a tail call.
func (e *evaluator) evalTail(expr *expression, scope *evalScope, tail *tailCall) (result value, err error) {
	if expr == nil {
		return evalNull(), e.ctx.Err()
	}
	defer func() { err = e.diagnostic(expr.at, err) }()
	if err := e.tick(); err != nil {
		return value{}, err
	}
	if e.depth >= evalMaxNesting {
		return value{}, gapf("evaluation depth limit exceeded")
	}
	e.depth++
	defer func() { e.depth-- }()
	switch expr.kind {
	case exprLiteral:
		return expr.value, nil
	case exprInterpolation:
		return e.interpolate(expr.args, scope)
	case exprName:
		binding, err := e.lookup(scope, expr.text)
		return binding.value, err
	case exprArray:
		items, err := e.arguments(expr.args, scope)
		return value{kind: "list", items: items}, err
	case exprObject:
		fields, err := e.object(expr.items, scope)
		return value{kind: "map", fields: fields}, err
	case exprUnary:
		arg, err := e.eval(expr.args[0], scope)
		if err != nil {
			return value{}, err
		}
		return evalUnary(expr.text, arg)
	case exprInfixCall:
		return e.infixCall(expr, scope)
	case exprBinary:
		return e.binary(expr, scope)
	case exprCall:
		fn, err := e.eval(expr.args[0], scope)
		if err != nil {
			return value{}, err
		}
		args, err := e.arguments(expr.args[1:], scope)
		if err != nil {
			return value{}, err
		}
		if want := fn.prefixCallbackArity; want > 0 && len(args) == 2 && args[1].kind == "function" {
			if actual, err := strconv.Atoi(args[1].class); err == nil && actual != want {
				return value{}, compileDiagnostic(fmt.Sprintf("Expects `%d` argument but got `%d`", want, actual))
			}
		}
		if tail != nil && fn.userFunction == tail.function {
			if err := e.tick(); err != nil {
				return value{}, err
			}
			tail.args, tail.at = args, expr.at
			return value{}, nil
		}
		return e.call(fn, args, false)
	case exprUpdateField:
		input, err := e.eval(expr.args[0], scope)
		if err != nil || input.kind == "null" {
			return input, err
		}
		replacement := e.function(expr.names, nil, expr.args[1], scope)
		return e.updatePath(input, []value{evalText(expr.text)}, replacement, 0, 0)
	case exprDescendant, exprKeyPair:
		return e.collectionSelection(expr, scope)
	case exprSelect, exprIndex:
		selected, err := e.selection(expr, scope)
		return selected.value, err
	case exprLambda:
		return e.function(expr.names, expr.defaults, expr.args[0], scope), nil
	case exprIf:
		condition, err := e.eval(expr.args[0], scope)
		if err != nil {
			return value{}, err
		}
		flag, err := evalBoolean(condition)
		if err != nil {
			return value{}, err
		}
		if flag {
			return e.evalTail(expr.args[1], scope, tail)
		}
		return e.evalTail(expr.args[2], scope, tail)
	case exprCast:
		target, err := e.eval(expr.args[0], scope)
		if err != nil {
			return value{}, err
		}
		options := evalNull()
		if len(expr.args) > 1 {
			options, err = e.eval(expr.args[1], scope)
			if err != nil {
				return value{}, err
			}
		}
		switch strings.ToLower(expr.text) {
		case "binary", "blob":
			if target.kind == "string" {
				if len(target.text) > evalMaxBytes {
					return value{}, evalOutputLimit()
				}
				if err := e.allocate(len(target.text), 2); err != nil {
					return value{}, err
				}
			}
		case "string", "key":
			if target.kind == "blob" {
				if len(target.text) > evalMaxBase64Bytes {
					return value{}, evalOutputLimit()
				}
				if err := e.allocate(len(target.text), 2); err != nil {
					return value{}, err
				}
			}
		}
		return evalCast(target, expr.text, options)
	case exprMatch:
		return e.match(expr, scope)
	case exprDo:
		local := &evalScope{parent: scope, bindings: make(map[string]*evalBinding, len(expr.items))}
		for _, item := range expr.items {
			if item.key == nil {
				return value{}, fmt.Errorf("local declaration needs a name")
			}
			name := item.key.text
			if item.key.kind == exprLiteral {
				name = item.key.value.text
			}
			local.bindings[name] = &evalBinding{pending: item.value, scope: local}
		}
		return e.eval(expr.args[0], local)
	}
	return value{}, gapf("unsupported expression kind %d", expr.kind)
}

func (e *evaluator) arguments(expressions []*expression, scope *evalScope) ([]value, error) {
	if len(expressions) > evalMaxItems {
		return nil, evalCollectionLimit()
	}
	if err := e.allocate(len(expressions), evalValueBytes); err != nil {
		return nil, err
	}
	args := make([]value, 0, len(expressions))
	for _, expr := range expressions {
		if expr.kind == exprConditionalElement {
			include, err := e.elementCondition(expr.args[0], scope)
			if err != nil {
				return nil, err
			}
			if !include {
				continue
			}
			expr = expr.args[1]
		}
		arg, err := e.eval(expr, scope)
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
	}
	return args, nil
}

func (e *evaluator) match(expr *expression, scope *evalScope) (value, error) {
	v, err := e.eval(expr.args[0], scope)
	if err != nil {
		return value{}, err
	}
	for i := 1; i+1 < len(expr.args); i += 2 {
		if expr.args[i] == nil {
			return e.eval(expr.args[i+1], scope)
		}
		patternExpr := expr.args[i]
		if patternExpr.kind == exprCollectionPattern || patternExpr.kind == exprRegexPattern {
			local, err := e.patternScope(patternExpr, scope)
			if err != nil {
				return value{}, err
			}
			if local != nil {
				return e.eval(expr.args[i+1], local)
			}
			continue
		}
		pattern, err := e.eval(patternExpr, scope)
		if err != nil {
			return value{}, err
		}
		matches, err := e.equal(v, pattern, false)
		if err != nil {
			return value{}, err
		}
		if matches {
			return e.eval(expr.args[i+1], scope)
		}
	}
	return value{}, fmt.Errorf("none of the DataWeave match cases matched")
}

func (e *evaluator) object(items []objectItem, scope *evalScope) ([]field, error) {
	if len(items) > evalMaxItems {
		return nil, evalCollectionLimit()
	}
	if err := e.allocate(len(items), evalFieldBytes); err != nil {
		return nil, err
	}
	fields := make([]field, 0, len(items))
	for _, item := range items {
		if item.condition != nil {
			include, err := e.elementCondition(item.condition, scope)
			if err != nil {
				return nil, err
			}
			if !include {
				continue
			}
		}
		if item.spread || item.key == nil {
			spread, err := e.eval(item.value, scope)
			if err != nil {
				return nil, err
			}
			fields, err = e.appendFields(fields, spread, 0)
			if err != nil {
				return nil, err
			}
			continue
		}
		key, err := e.eval(item.key, scope)
		if err != nil {
			return nil, err
		}
		if key.kind == "key" && len(key.fields) != 0 {
			return nil, unsupportedDataWeaveFeature("object entries reconstructed from attributed keys")
		}
		key, err = evalCast(key, "String", evalNull())
		if err != nil {
			return nil, err
		}
		v, err := e.eval(item.value, scope)
		if err != nil {
			return nil, err
		}
		var attrs []field
		if len(item.attrs) > 0 {
			attrs, err = e.object(item.attrs, scope)
			if err != nil {
				return nil, err
			}
		}
		if len(fields) == evalMaxItems {
			return nil, evalCollectionLimit()
		}
		fields = append(fields, field{name: key.text, value: v, attrs: attrs})
	}
	return fields, nil
}

func (e *evaluator) appendFields(fields []field, spread value, depth int) ([]field, error) {
	if err := e.tick(); err != nil {
		return nil, err
	}
	switch {
	case evalIsObject(spread):
		if len(spread.fields) > evalMaxItems-len(fields) {
			return nil, evalCollectionLimit()
		}
		if err := e.allocate(len(spread.fields), evalFieldBytes); err != nil {
			return nil, err
		}
		return append(fields, spread.fields...), nil
	case evalIsList(spread):
		if depth >= evalMaxDepth {
			return nil, gapf("object spread depth limit exceeded")
		}
		for _, item := range spread.items {
			var err error
			fields, err = e.appendFields(fields, item, depth+1)
			if err != nil {
				return nil, err
			}
		}
	case spread.kind != "null":
		return nil, fmt.Errorf("cannot spread %s into an object", spread.kind)
	}
	return fields, nil
}

func (e *evaluator) baseSelection(expr *expression, scope *evalScope) (selected field, err error) {
	if expr.kind == exprSelect || expr.kind == exprIndex || expr.kind == exprName {
		// Keep the selected field attached while following a selector or
		// lexical binding that can expose XML attributes.
		defer func() { err = e.diagnostic(expr.at, err) }()
		if err := e.tick(); err != nil {
			return field{}, err
		}
		if e.depth >= evalMaxNesting {
			return field{}, gapf("evaluation depth limit exceeded")
		}
		e.depth++
		defer func() { e.depth-- }()
		if expr.kind == exprName {
			return e.lookup(scope, expr.text)
		}
		return e.selection(expr, scope)
	}
	v, err := e.eval(expr, scope)
	return field{value: v}, err
}

func (e *evaluator) selection(expr *expression, scope *evalScope) (field, error) {
	target, err := e.baseSelection(expr.args[0], scope)
	if err != nil {
		return field{}, err
	}
	if expr.kind == exprSelect {
		return e.selectField(target, expr.text)
	}
	index, err := e.eval(expr.args[1], scope)
	if err != nil {
		return field{}, err
	}
	if len(expr.args) == 2 && (index.kind == "string" || index.kind == "key") {
		if expr.text == "!" {
			found, err := e.selectNamed(target, index.text, false, false, true)
			if err != nil {
				return field{}, err
			}
			if !found.value.flag {
				return field{}, fmt.Errorf("required key %q was not found", index.text)
			}
		}
		return e.selectNamed(target, index.text, false, false, false)
	}
	start, err := evalIndex(index)
	if err != nil {
		return field{}, err
	}
	if len(expr.args) == 2 {
		return evalAt(target.value, start, expr.text == "!")
	}
	end, err := e.eval(expr.args[2], scope)
	if err != nil {
		return field{}, err
	}
	last, err := evalIndex(end)
	if err != nil {
		return field{}, err
	}
	v, err := e.slice(target.value, start, last)
	return field{value: v}, err
}

func (e *evaluator) selectField(target field, selector string) (field, error) {
	presence := strings.HasSuffix(selector, "?")
	required := strings.HasSuffix(selector, "!")
	name := strings.TrimSuffix(strings.TrimSuffix(selector, "?"), "!")
	multi := strings.HasPrefix(name, "*")
	name = strings.TrimPrefix(name, "*")
	attribute := strings.HasPrefix(name, "@")
	name = strings.TrimPrefix(name, "@")
	if required {
		found, err := e.selectNamed(target, name, multi, attribute, true)
		if err != nil {
			return field{}, err
		}
		if !found.value.flag {
			return field{}, fmt.Errorf("required key %q was not found", name)
		}
	}
	return e.selectNamed(target, name, multi, attribute, presence)
}

func (e *evaluator) selectNamed(target field, name string, multi, attribute, presence bool) (field, error) {
	if attribute && target.value.kind == "key" && len(target.value.fields) != 0 {
		return field{}, unsupportedDataWeaveFeature("attribute selections on attributed keys")
	}
	if evalIsTemporal(target.value) && !multi && !attribute && !presence {
		if part, ok := evalTemporalPart(target.value, name); ok {
			return field{value: part}, nil
		}
	}
	if !evalIsList(target.value) && !multi {
		source := target.value.fields
		if target.value.kind == "key" {
			source = nil
		}
		if attribute {
			source = target.attrs
			if name == "" {
				if presence {
					return field{value: evalBool(len(source) != 0)}, nil
				}
				return field{value: value{kind: "map", fields: source}}, nil
			}
		}
		for _, item := range source {
			if name == item.name {
				if presence {
					return field{value: evalBool(true)}, nil
				}
				return item, nil
			}
		}
		if presence {
			return field{value: evalBool(false)}, nil
		}
		return field{value: evalNull()}, nil
	}
	var matches []value
	found, err := e.project(target, name, multi, attribute, presence, &matches, 0)
	if err != nil {
		return field{}, err
	}
	if presence {
		return field{value: evalBool(found)}, nil
	}
	if multi && !found {
		return field{value: evalNull()}, nil
	}
	return field{value: value{kind: "list", items: matches}}, nil
}

func (e *evaluator) project(target field, name string, multi, attribute, presence bool, matches *[]value, depth int) (bool, error) {
	if err := e.tick(); err != nil {
		return false, err
	}
	if depth >= evalMaxDepth {
		return false, gapf("array projection depth limit exceeded")
	}
	found := false
	if evalIsList(target.value) {
		for _, item := range target.value.items {
			matched, err := e.project(field{value: item}, name, multi, attribute, presence, matches, depth+1)
			if err != nil || (matched && presence) {
				return matched, err
			}
			found = found || matched
		}
		return found, nil
	}
	source := target.value.fields
	if target.value.kind == "key" {
		source = nil
	}
	if attribute {
		source = target.attrs
	}
	for _, item := range source {
		if item.name != name {
			continue
		}
		if presence {
			return true, nil
		}
		if len(*matches) == evalMaxItems {
			return false, evalCollectionLimit()
		}
		if err := e.allocate(1, evalValueBytes); err != nil {
			return false, err
		}
		*matches = append(*matches, item.value)
		found = true
		if !multi {
			break
		}
	}
	return found, nil
}

func evalAt(target value, index int64, required bool) (field, error) {
	target = evalKeyAsString(target)
	switch {
	case evalIsList(target):
		if i, ok := evalNormalizeIndex(index, len(target.items)); ok {
			return field{value: target.items[i]}, nil
		}
	case evalIsObject(target):
		if i, ok := evalNormalizeIndex(index, len(target.fields)); ok {
			return target.fields[i], nil
		}
	case target.kind == "string":
		if i, ok := evalNormalizeIndex(index, utf8.RuneCountInString(target.text)); ok {
			for offset := range target.text {
				if i == 0 {
					_, size := utf8.DecodeRuneInString(target.text[offset:])
					return field{value: evalText(target.text[offset : offset+size])}, nil
				}
				i--
			}
		}
	case target.kind != "null":
		return field{}, fmt.Errorf("cannot index %s", target.kind)
	}
	if required {
		return field{}, fmt.Errorf("required index %d was not found", index)
	}
	return field{value: evalNull()}, nil
}

func evalNormalizeIndex(index int64, length int) (int, bool) {
	if index < 0 {
		index += int64(length)
	}
	return int(index), index >= 0 && index < int64(length)
}

func (e *evaluator) slice(target value, start, end int64) (value, error) {
	target = evalKeyAsString(target)
	var length int
	switch {
	case evalIsList(target):
		length = len(target.items)
	case target.kind == "string":
		length = utf8.RuneCountInString(target.text)
	case target.kind == "null":
		return target, nil
	default:
		return value{}, fmt.Errorf("cannot slice %s", target.kind)
	}
	first, startOK := evalNormalizeIndex(start, length)
	last, endOK := evalNormalizeIndex(end, length)
	if !startOK || !endOK {
		return evalNull(), nil
	}
	if target.kind == "string" {
		low, high := first, last
		if low > high {
			low, high = high, low
		}
		from, to, index := 0, len(target.text), 0
		for offset := range target.text {
			if index == low {
				from = offset
			}
			if index == high+1 {
				to = offset
				break
			}
			index++
		}
		if first <= last {
			return evalText(target.text[from:to]), nil
		}
		if to-from > evalMaxBytes {
			return value{}, evalOutputLimit()
		}
		if err := e.allocate(to-from, 1); err != nil {
			return value{}, err
		}
		var reversed strings.Builder
		reversed.Grow(to - from)
		for to > from {
			_, width := utf8.DecodeLastRuneInString(target.text[from:to])
			reversed.WriteString(target.text[to-width : to])
			to -= width
		}
		return evalText(reversed.String()), nil
	}
	if first <= last {
		return value{kind: "list", items: target.items[first : last+1]}, nil
	}
	count := first - last + 1
	if count > evalMaxItems {
		return value{}, evalCollectionLimit()
	}
	if err := e.allocate(count, evalValueBytes); err != nil {
		return value{}, err
	}
	items := make([]value, count)
	for i := range items {
		items[i] = target.items[first-i]
	}
	return value{kind: "list", items: items}, nil
}

func evalIsHigherOrder(op string) bool {
	switch op {
	case "map", "mapObject", "filter", "flatMap", "reduce", "orderBy",
		"groupBy", "filterObject", "distinctBy", "minBy", "maxBy", "pluck", "then":
		return true
	}
	return false
}

func (e *evaluator) binary(expr *expression, scope *evalScope) (value, error) {
	left, err := e.eval(expr.args[0], scope)
	if err != nil {
		return value{}, err
	}
	rightExpr := expr.args[1]
	switch expr.text {
	case "orElse":
		fn, err := e.lookup(scope, expr.text)
		if err != nil {
			return value{}, err
		}
		delegate := e.function(nil, nil, rightExpr, scope)
		if rightExpr.kind == exprLambda {
			delegate = e.function(rightExpr.names, rightExpr.defaults, rightExpr.args[0], scope)
		}
		return e.call(fn.value, []value{left, delegate}, false)
	case "appendIfMissing", "prependIfMissing":
		fn, err := e.lookup(scope, expr.text)
		if err != nil {
			return value{}, err
		}
		right, err := e.eval(rightExpr, scope)
		if err != nil {
			return value{}, err
		}
		return e.call(fn.value, []value{left, right}, false)
	case "onNull":
		if left.kind != "null" {
			return left, nil
		}
		fallback, err := e.eval(rightExpr, scope)
		if err == nil && fallback.kind == "function" {
			return e.call(fallback, nil, false)
		}
		return fallback, err
	case "default":
		if left.kind != "null" {
			return left, nil
		}
		return e.eval(rightExpr, scope)
	case "or", "and", "||", "&&":
		flag, err := evalBoolean(left)
		if err != nil {
			return value{}, err
		}
		isOr := expr.text == "or" || expr.text == "||"
		if flag == isOr {
			return evalBool(flag), nil
		}
		right, err := e.eval(rightExpr, scope)
		if err != nil {
			return value{}, err
		}
		flag, err = evalBoolean(right)
		return evalBool(flag), err
	}
	if evalIsHigherOrder(expr.text) {
		if left.kind == "null" {
			return left, nil
		}
		if rightExpr.kind == exprLambda {
			fn := e.function(rightExpr.names, rightExpr.defaults, rightExpr.args[0], scope)
			return e.higherOrder(expr.text, left, fn, func(args []value) (value, error) {
				return e.call(fn, args, true)
			})
		}
		// A function passed by name is resolved once, so reduce can read its
		// accumulator default the same way the prefix call form does.
		if rightExpr.kind == exprName && !strings.HasPrefix(rightExpr.text, "$") {
			if named, err := e.lookup(scope, rightExpr.text); err == nil && named.value.kind == "function" {
				fn := named.value
				return e.higherOrder(expr.text, left, fn, func(args []value) (value, error) {
					return e.call(fn, args, true)
				})
			}
		}
		return e.higherOrder(expr.text, left, value{}, func(args []value) (value, error) {
			local := &evalScope{parent: scope, bindings: make(map[string]*evalBinding, len(args))}
			for i, arg := range args {
				local.bindings[strings.Repeat("$", i+1)] = &evalBinding{value: arg}
			}
			return e.eval(rightExpr, local)
		})
	}
	right, err := e.eval(rightExpr, scope)
	if err != nil {
		return value{}, err
	}
	return e.operation(expr.text, left, right)
}

// higherOrder applies callback over input. fn is the callback's function value
// when it is known; reduce reads the accumulator default from it.
func (e *evaluator) higherOrder(op string, input, fn value, callback func([]value) (value, error)) (value, error) {
	if input.kind == "null" {
		return input, nil
	}
	switch op {
	case "groupBy":
		return e.groupBy(evalKeyAsString(input), callback)
	case "filterObject", "pluck":
		return e.coreObjectCallback(op, input, callback)
	case "distinctBy":
		return e.distinctBy(input, callback)
	case "then":
		return callback([]value{input})
	}
	if op == "mapObject" {
		if !evalIsObject(input) {
			return value{}, fmt.Errorf("mapObject expects an object")
		}
		if len(input.fields) > evalMaxItems {
			return value{}, evalCollectionLimit()
		}
		var fields []field
		for i, item := range input.fields {
			mapped, err := callback([]value{item.value, evalText(item.name), evalInteger(int64(i))})
			if err != nil {
				return value{}, err
			}
			if !evalIsObject(mapped) {
				return value{}, fmt.Errorf("mapObject callback must return an object")
			}
			fields, err = e.appendFields(fields, mapped, 0)
			if err != nil {
				return value{}, err
			}
		}
		return value{kind: "map", fields: fields}, nil
	}
	if (input.kind == "string" || input.kind == "key") && (op == "filter" || op == "reduce") {
		return e.higherOrderText(op, evalKeyAsString(input), fn, callback)
	}
	if !evalIsList(input) {
		return value{}, fmt.Errorf("%s expects an array", op)
	}
	if len(input.items) > evalMaxItems {
		return value{}, evalCollectionLimit()
	}
	if op == "minBy" || op == "maxBy" {
		return coreExtremeBy(op, input.items, callback)
	}
	if op == "orderBy" {
		return e.orderBy(input.items, callback)
	}
	if op == "reduce" {
		// An accumulator default seeds the fold and every item is visited.
		// Without one the first item seeds it, and an empty array is null.
		acc, seeded, err := reduceSeed(fn)
		if err != nil {
			return value{}, err
		}
		rest := input.items
		switch {
		case seeded:
		case len(rest) == 0:
			return evalNull(), nil
		default:
			acc, rest = rest[0], rest[1:]
		}
		for _, item := range rest {
			var err error
			acc, err = callback([]value{item, acc})
			if err != nil {
				return value{}, err
			}
		}
		return acc, nil
	}
	if err := e.allocate(len(input.items), evalValueBytes); err != nil {
		return value{}, err
	}
	items := make([]value, 0, len(input.items))
	for i, item := range input.items {
		mapped, err := callback([]value{item, evalInteger(int64(i))})
		if err != nil {
			return value{}, err
		}
		switch op {
		case "map":
			items = append(items, mapped)
		case "filter":
			keep, err := evalBoolean(mapped)
			if err != nil {
				return value{}, err
			}
			if keep {
				items = append(items, item)
			}
		case "flatMap":
			if !evalIsList(mapped) {
				return value{}, fmt.Errorf("flatMap callback must return an array")
			}
			if len(mapped.items) > evalMaxItems-len(items) {
				return value{}, evalCollectionLimit()
			}
			if err := e.allocate(len(mapped.items), evalValueBytes); err != nil {
				return value{}, err
			}
			items = append(items, mapped.items...)
		}
	}
	return value{kind: "list", items: items}, nil
}

// reduceSeed returns the reduce callback's accumulator default, if it has one.
func reduceSeed(fn value) (value, bool, error) {
	if fn.defaultArg == nil {
		return value{}, false, nil
	}
	return fn.defaultArg(1)
}

func (e *evaluator) higherOrderText(op string, input, fn value, callback func([]value) (value, error)) (value, error) {
	if len(input.text) > evalMaxBytes {
		return value{}, evalOutputLimit()
	}
	if op == "reduce" {
		acc, seeded, err := reduceSeed(fn)
		if err != nil {
			return value{}, err
		}
		remaining := input.text
		if !seeded {
			if remaining == "" {
				return input, nil
			}
			_, width := utf8.DecodeRuneInString(remaining)
			acc, remaining = evalText(remaining[:width]), remaining[width:]
		}
		for remaining != "" {
			_, width := utf8.DecodeRuneInString(remaining)
			var err error
			acc, err = callback([]value{evalText(remaining[:width]), acc})
			if err != nil {
				return value{}, err
			}
			remaining = remaining[width:]
		}
		return acc, nil
	}
	if err := e.allocate(len(input.text), 1); err != nil {
		return value{}, err
	}
	var out strings.Builder
	index := int64(0)
	for remaining := input.text; remaining != ""; index++ {
		_, width := utf8.DecodeRuneInString(remaining)
		item := remaining[:width]
		mapped, err := callback([]value{evalText(item), evalInteger(index)})
		if err != nil {
			return value{}, err
		}
		keep, err := evalBoolean(mapped)
		if err != nil {
			return value{}, err
		}
		if keep {
			out.WriteString(item)
		}
		remaining = remaining[width:]
	}
	return evalText(out.String()), nil
}

func (e *evaluator) operation(op string, left, right value) (value, error) {
	if op == "is" {
		return evalBool(evalIsType(left, right.text)), nil
	}
	if op == "==" || op == "!=" || op == "~=" {
		// Equality compares two Keys by name and attributes, and a Key with a
		// String by name, so it reads Keys itself.
		same, err := e.equal(left, right, op == "~=")
		return evalBool(same != (op == "!=")), err
	}
	left, right = evalKeyAsString(left), evalKeyAsString(right)
	switch op {
	case "<", "<=", ">", ">=":
		cmp, err := evalCompare(left, right)
		flag := op == "<" && cmp < 0 || op == "<=" && cmp <= 0 || op == ">" && cmp > 0 || op == ">=" && cmp >= 0
		return evalBool(flag), err
	case "++":
		return e.concat(left, right)
	case "to":
		return e.numberRange(left, right)
	case "--":
		return e.subtractCollections(left, right)
	case "<<":
		if !evalIsList(left) {
			return value{}, fmt.Errorf("<< expects an Array on the left")
		}
		return e.concat(left, value{kind: "list", items: []value{right}})
	case ">>":
		if evalIsList(right) {
			return e.concat(value{kind: "list", items: []value{left}}, right)
		}
		return evalShiftZone(left, right)
	case "splitBy", "joinBy", "match", "scan", "matches", "startsWith",
		"pow", "zip", "find", "indexOf", "lastIndexOf", "replace", "with":
		fn, _ := e.standard("dw::Core", op)
		return fn.call([]value{left, right})
	case "contains":
		return e.contains(left, right)
	case "+", "-":
		if evalIsTemporal(left) && right.kind == "period" {
			return evalAddPeriod(left, right, op == "-")
		}
		if op == "+" && evalIsList(left) {
			return e.concat(left, value{kind: "list", items: []value{right}})
		}
		if op == "-" && evalIsList(left) {
			if len(left.items) > evalMaxItems {
				return value{}, evalCollectionLimit()
			}
			if err := e.allocate(len(left.items), evalValueBytes); err != nil {
				return value{}, err
			}
			items := make([]value, 0, len(left.items))
			for _, item := range left.items {
				same, err := e.equal(item, right, false)
				if err != nil {
					return value{}, err
				}
				if !same {
					items = append(items, item)
				}
			}
			return value{kind: "list", items: items}, nil
		}
		if op == "-" && evalIsObject(left) && right.kind == "string" {
			if len(left.fields) > evalMaxItems {
				return value{}, evalCollectionLimit()
			}
			if err := e.allocate(len(left.fields), evalFieldBytes); err != nil {
				return value{}, err
			}
			fields := make([]field, 0, len(left.fields))
			for _, item := range left.fields {
				if item.name != right.text {
					fields = append(fields, item)
				}
			}
			left.fields = fields
			return left, nil
		}
		return evalArithmetic(op, left, right)
	case "*", "/", "%", "mod":
		return evalArithmetic(op, left, right)
	}
	return value{}, gapf("unsupported operator %s for %s and %s", op, left.kind, right.kind)
}

func (e *evaluator) contains(left, right value) (value, error) {
	if right.kind == "regex" {
		return regexPredicate("contains", []value{left, right})
	}
	if (left.kind == "string" || evalIsNumber(left)) && (right.kind == "string" || evalIsNumber(right)) {
		return evalBool(strings.Contains(left.text, right.text)), nil
	}
	if evalIsList(left) {
		for _, item := range left.items {
			same, err := e.equal(item, right, false)
			if same || err != nil {
				return evalBool(same), err
			}
		}
		return evalBool(false), nil
	}
	return value{}, &gapError{err: fmt.Errorf("unsupported operator contains for %s and %s", left.kind, right.kind), recoverable: true}
}

func (e *evaluator) concat(left, right value) (value, error) {
	switch {
	case evalIsList(left) && evalIsList(right):
		if len(right.items) > evalMaxItems-len(left.items) {
			return value{}, evalCollectionLimit()
		}
		if err := e.allocate(len(left.items)+len(right.items), evalValueBytes); err != nil {
			return value{}, err
		}
		items := make([]value, 0, len(left.items)+len(right.items))
		items = append(items, left.items...)
		items = append(items, right.items...)
		return value{kind: "list", items: items}, nil
	case evalIsObject(left) && evalIsObject(right):
		if len(right.fields) > evalMaxItems-len(left.fields) {
			return value{}, evalCollectionLimit()
		}
		if err := e.allocate(len(left.fields)+len(right.fields), evalFieldBytes); err != nil {
			return value{}, err
		}
		fields := make([]field, 0, len(left.fields)+len(right.fields))
		fields = append(fields, left.fields...)
		fields = append(fields, right.fields...)
		return value{kind: "map", fields: fields}, nil
	case left.kind == "string" && right.kind == "string":
		if len(right.text) > evalMaxBytes-len(left.text) {
			return value{}, evalOutputLimit()
		}
		if err := e.allocate(len(left.text)+len(right.text), 1); err != nil {
			return value{}, err
		}
		return evalText(left.text + right.text), nil
	}
	return value{}, fmt.Errorf("cannot concatenate %s and %s", left.kind, right.kind)
}

func (e *evaluator) numberRange(left, right value) (value, error) {
	if !evalIsNumber(left) || !evalIsNumber(right) {
		return value{}, fmt.Errorf("to expects Number endpoints")
	}
	start, err := evalIndex(left)
	if err != nil {
		return value{}, err
	}
	end, err := evalIndex(right)
	if err != nil {
		return value{}, err
	}
	step := int64(1)
	if start > end {
		step = -1
	}
	// Subtract as unsigned so even a span across both int64 extremes is safe.
	delta := uint64(max(start, end)) - uint64(min(start, end))
	if delta >= evalMaxItems {
		return value{}, evalCollectionLimit()
	}
	if err := e.allocate(int(delta)+1, evalValueBytes); err != nil {
		return value{}, err
	}
	items := make([]value, int(delta)+1)
	for i := range items {
		items[i] = evalInteger(start + step*int64(i))
	}
	return value{kind: "list", items: items}, nil
}

func (e *evaluator) equal(left, right value, coerce bool) (bool, error) {
	return e.equalAt(left, right, coerce, 0)
}

func (e *evaluator) equalAt(left, right value, coerce bool, depth int) (bool, error) {
	if err := e.tick(); err != nil {
		return false, err
	}
	if depth >= evalMaxDepth {
		return false, gapf("comparison depth limit exceeded")
	}
	switch {
	case evalIsList(left) && evalIsList(right):
		if len(left.items) != len(right.items) {
			return false, nil
		}
		for i, item := range left.items {
			same, err := e.equalAt(item, right.items[i], coerce, depth+1)
			if !same || err != nil {
				return false, err
			}
		}
		return true, nil
	case evalIsObject(left) && evalIsObject(right):
		if len(left.fields) != len(right.fields) {
			return false, nil
		}
		// Sort indices stably so duplicate occurrences retain their order.
		if len(left.fields) > evalMaxItems {
			return false, evalCollectionLimit()
		}
		leftOrder := evalFieldOrder(left.fields)
		rightOrder := evalFieldOrder(right.fields)
		for i, l := range leftOrder {
			a, b := left.fields[l], right.fields[rightOrder[i]]
			if a.name != b.name {
				return false, nil
			}
			same, err := e.equalAt(a.value, b.value, coerce, depth+1)
			if !same || err != nil {
				return false, err
			}
		}
		return true, nil
	case evalIsNumber(left) && evalIsNumber(right):
		cmp, err := evalCompare(left, right)
		return cmp == 0, err
	case left.kind == "key" && right.kind == "key":
		if left.text != right.text {
			return false, nil
		}
		return e.equalAt(value{kind: "map", fields: left.fields}, value{kind: "map", fields: right.fields}, coerce, depth+1)
	case left.kind == "key" && right.kind == "string", left.kind == "string" && right.kind == "key":
		return left.text == right.text, nil
	case left.kind != right.kind:
		if coerce {
			if converted, err := evalCast(right, left.kind, evalNull()); err == nil {
				return e.equalAt(left, converted, false, depth+1)
			}
			if converted, err := evalCast(left, right.kind, evalNull()); err == nil {
				return e.equalAt(converted, right, false, depth+1)
			}
		}
		return false, nil
	case left.kind == "function":
		return false, nil
	case evalIsTemporal(left):
		cmp, err := evalCompare(left, right)
		return cmp == 0, err
	}
	return left.text == right.text && left.flag == right.flag, nil
}

func evalFieldOrder(fields []field) []int {
	order := make([]int, len(fields))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool { return fields[order[i]].name < fields[order[j]].name })
	return order
}
