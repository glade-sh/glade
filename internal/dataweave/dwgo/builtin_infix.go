package dwgo

import (
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/glade-sh/glade/internal/dataweave"
)

const (
	arraysModule  = "dw::core::Arrays"
	objectsModule = "dw::core::Objects"
	valuesModule  = "dw::util::Values"
)

func unsupportedInfix(detail string) error {
	return &dataweave.HostError{Kind: "unsupported-infix", Detail: detail}
}

// Infix and prefix calls resolve the same functions. Only the infix spelling
// permits an implicit callback body using $, $$, and $$$.
func (e *evaluator) infixCall(expr *expression, scope *evalScope) (value, error) {
	fn, err := e.lookup(scope, expr.text)
	if err != nil {
		var name unresolvedNameError
		if errors.As(err, &name) {
			return value{}, compileDiagnostic(fmt.Sprintf("Unable to resolve reference of: `%s`.", string(name)))
		}
		return value{}, err
	}
	left, err := e.eval(expr.args[0], scope)
	if err != nil {
		return value{}, err
	}
	rightExpr := expr.args[1]
	var right value
	if fn.value.infixCallback {
		right, err = e.infixCallback(rightExpr, scope)
	} else {
		right, err = e.eval(rightExpr, scope)
	}
	if err != nil {
		return value{}, err
	}
	return e.call(fn.value, []value{left, right}, false)
}

func (e *evaluator) infixCallback(expr *expression, scope *evalScope) (value, error) {
	if expr.kind == exprLambda {
		return e.eval(expr, scope)
	}
	return value{kind: "function", call: func(args []value) (value, error) {
		if expr.kind == exprName && !strings.HasPrefix(expr.text, "$") {
			named, err := e.lookup(scope, expr.text)
			if err != nil {
				return value{}, err
			}
			if named.value.kind == "function" {
				return e.call(named.value, args, true)
			}
			return named.value, nil
		}
		local := &evalScope{parent: scope, bindings: make(map[string]*evalBinding, len(args))}
		for i, arg := range args {
			local.bindings[strings.Repeat("$", i+1)] = &evalBinding{value: arg}
		}
		return e.eval(expr, local)
	}}, nil
}

func (e *evaluator) infixBuiltin(module, name string) (value, bool) {
	var call func([]value) (value, error)
	callback, arity := false, 2
	switch module {
	case "dw::Core":
		switch name {
		case "pluck", "distinctBy", "maxBy", "minBy", "then":
			callback = true
			call = func(args []value) (value, error) { return e.infixHigherOrder(name, args[0], args[1]) }
		case "with":
			callback = true
			call = func(args []value) (value, error) { return e.call(args[0], args[1:], false) }
		case "replace":
			call = func(args []value) (value, error) { return e.infixReplace(evalKeysAsStrings(args)) }
		case "find", "indexOf", "lastIndexOf":
			call = func(args []value) (value, error) {
				args = evalKeysAsStrings(args)
				return e.infixSearch(name, args[0], args[1])
			}
		case "zip":
			call = func(args []value) (value, error) { return e.infixZip(args[0], args[1]) }
		}
	case arraysModule:
		switch name {
		case "sumBy", "some", "every", "partition", "firstWith":
			callback = true
			call = func(args []value) (value, error) { return e.infixHigherOrder(name, args[0], args[1]) }
		case "take", "drop", "divideBy":
			call = func(args []value) (value, error) { return e.infixSplit(name, args[0], args[1], false) }
		case "indexOf":
			call = func(args []value) (value, error) {
				if !evalIsList(args[0]) {
					return value{}, fmt.Errorf("Arrays::indexOf expects an Array")
				}
				return e.infixSearch(name, args[0], args[1])
			}
		}
	case objectsModule:
		switch name {
		case "divideBy":
			call = func(args []value) (value, error) { return e.infixSplit(name, args[0], args[1], true) }
		case "mergeWith":
			call = func(args []value) (value, error) { return e.infixMerge(args[0], args[1]) }
		}
	case valuesModule:
		switch name {
		case "update":
			call = e.infixUpdate
		case "field", "index":
			arity = 1
			call = func(args []value) (value, error) { return infixPathElement(name, args) }
		}
	}
	if call == nil {
		return value{}, false
	}
	fn := value{kind: "function", class: fmt.Sprint(arity), infixCallback: callback, call: func(args []value) (value, error) {
		if len(args) != arity && !(module == valuesModule && name == "field" && len(args) == 2) {
			return value{}, fmt.Errorf("%s expects %d arguments, got %d", name, arity, len(args))
		}
		return call(args)
	}}
	if module == "dw::Core" && (name == "distinctBy" || name == "with") {
		fn.prefixCallbackArity = 2
	}
	return fn, true
}

func (e *evaluator) infixHigherOrder(name string, input, fn value) (value, error) {
	if fn.kind != "function" {
		return value{}, fmt.Errorf("%s expects a callback", name)
	}
	if input.kind == "null" {
		if name == "some" || name == "every" {
			return evalBool(false), nil
		}
		return input, nil
	}
	switch {
	case name == "then":
		return e.call(fn, []value{input}, true)
	case name == "pluck":
		return e.infixPluck(input, fn)
	case name == "distinctBy":
		return e.infixDistinct(input, fn)
	case !evalIsList(input):
		return value{}, fmt.Errorf("%s expects an Array", name)
	}
	switch name {
	case "maxBy", "minBy":
		return e.infixExtreme(name, input.items, fn)
	case "sumBy":
		return e.infixSum(input.items, fn)
	default:
		return e.infixPredicate(name, input.items, fn)
	}
}

func (e *evaluator) infixPluck(input, fn value) (value, error) {
	if !evalIsObject(input) {
		return value{}, fmt.Errorf("pluck expects an Object")
	}
	if err := e.allocate(len(input.fields), evalValueBytes); err != nil {
		return value{}, err
	}
	result := value{kind: "list", items: make([]value, 0, len(input.fields))}
	for i, item := range input.fields {
		mapped, err := e.call(fn, []value{item.value, evalText(item.name), evalInteger(int64(i))}, true)
		if err != nil {
			return value{}, err
		}
		result.items = append(result.items, mapped)
	}
	return result, nil
}

func (e *evaluator) infixDistinct(input, fn value) (value, error) {
	isObject := evalIsObject(input)
	if !isObject && !evalIsList(input) {
		return value{}, fmt.Errorf("distinctBy expects an Array or Object")
	}
	count := len(input.items) + len(input.fields)
	if err := e.allocate(count, 2*evalValueBytes+evalFieldBytes); err != nil {
		return value{}, err
	}
	type bucket struct{ key, kind, text string }
	seen := make(map[bucket][]value)
	result := value{kind: "list"}
	if isObject {
		result.kind = "map"
	}
	for i := 0; i < count; i++ {
		key, name := evalInteger(int64(i)), ""
		var item value
		if isObject {
			item = input.fields[i].value
			key = evalText(input.fields[i].name)
			name = strings.ToLower(key.text)
		} else {
			item = input.items[i]
		}
		criterion, err := e.call(fn, []value{item, key}, true)
		if err != nil {
			return value{}, err
		}
		b := bucket{key: name}
		switch {
		case criterion.kind == "string":
			b.kind, b.text = "string", criterion.text
		case evalIsNumber(criterion):
			number, err := evalNumber(criterion)
			if err != nil {
				return value{}, err
			}
			b.kind, b.text = "number", number.RatString()
		}
		duplicate := false
		for _, previous := range seen[b] {
			duplicate, err = e.equal(criterion, previous, false)
			if err != nil {
				return value{}, err
			}
			if duplicate {
				break
			}
		}
		if duplicate {
			continue
		}
		seen[b] = append(seen[b], criterion)
		if isObject {
			result.fields = append(result.fields, input.fields[i])
		} else {
			result.items = append(result.items, item)
		}
	}
	return result, nil
}

func (e *evaluator) infixExtreme(name string, items []value, fn value) (value, error) {
	best, criterion := evalNull(), evalNull()
	for i, item := range items {
		key, err := e.call(fn, []value{item}, true)
		if err != nil {
			return value{}, err
		}
		if !evalIsNumber(key) && !evalIsTemporal(key) && key.kind != "string" && key.kind != "boolean" {
			return value{}, fmt.Errorf("%s requires a Comparable criterion", name)
		}
		if i == 0 {
			best, criterion = item, key
			continue
		}
		var cmp int
		switch {
		case key.kind == "boolean" && criterion.kind == "boolean":
			if key.flag != criterion.flag {
				cmp = -1
				if key.flag {
					cmp = 1
				}
			}
		case key.kind == criterion.kind || evalIsNumber(key) && evalIsNumber(criterion):
			cmp, err = evalCompare(key, criterion)
		default:
			return value{}, fmt.Errorf("%s criteria must have the same comparable type", name)
		}
		if err != nil {
			return value{}, err
		}
		if name == "maxBy" && cmp > 0 || name == "minBy" && cmp < 0 {
			best, criterion = item, key
		}
	}
	return best, nil
}

func (e *evaluator) infixSum(items []value, fn value) (value, error) {
	total := new(big.Rat)
	for _, item := range items {
		v, err := e.call(fn, []value{item}, true)
		if err != nil {
			return value{}, err
		}
		if !evalIsNumber(v) {
			return value{}, fmt.Errorf("sumBy callback must return a Number")
		}
		n, err := evalNumber(v)
		if err != nil {
			return value{}, err
		}
		total.Add(total, n)
	}
	return evalFromNumber(total)
}

func (e *evaluator) infixPredicate(name string, items []value, fn value) (value, error) {
	success, failure := value{kind: "list"}, value{kind: "list"}
	if name == "partition" {
		if err := e.allocate(len(items), evalValueBytes); err != nil {
			return value{}, err
		}
	}
	for i, item := range items {
		args := []value{item}
		if name == "firstWith" {
			args = append(args, evalInteger(int64(i)))
		}
		v, err := e.call(fn, args, true)
		if err != nil {
			return value{}, err
		}
		matched, err := evalBoolean(v)
		if err != nil {
			return value{}, err
		}
		switch name {
		case "some":
			if matched {
				return evalBool(true), nil
			}
		case "every":
			if !matched {
				return evalBool(false), nil
			}
		case "firstWith":
			if matched {
				return item, nil
			}
		case "partition":
			if matched {
				success.items = append(success.items, item)
			} else {
				failure.items = append(failure.items, item)
			}
		}
	}
	switch name {
	case "partition":
		return value{kind: "map", fields: []field{{name: "success", value: success}, {name: "failure", value: failure}}}, nil
	case "firstWith":
		return evalNull(), nil
	default:
		return evalBool(name == "every"), nil
	}
}
