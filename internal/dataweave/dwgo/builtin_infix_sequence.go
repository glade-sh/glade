package dwgo

import (
	"fmt"
	"slices"
)

func (e *evaluator) infixZip(left, right value) (value, error) {
	if !evalIsList(left) || !evalIsList(right) {
		return value{}, fmt.Errorf("zip expects two Arrays")
	}
	count := min(len(left.items), len(right.items))
	if err := e.allocate(count, 3*evalValueBytes); err != nil {
		return value{}, err
	}
	items := make([]value, count)
	for i := range items {
		if err := e.tick(); err != nil {
			return value{}, err
		}
		items[i] = value{kind: "list", items: []value{left.items[i], right.items[i]}}
	}
	return value{kind: "list", items: items}, nil
}

func (e *evaluator) infixSplit(name string, input, amount value, object bool) (value, error) {
	if input.kind == "null" && !object {
		return input, nil
	}
	if object && !evalIsObject(input) || !object && !evalIsList(input) {
		return value{}, fmt.Errorf("%s received an invalid collection type", name)
	}
	count, err := evalNumber(amount)
	if err != nil {
		return value{}, err
	}
	if !count.IsInt() {
		return value{}, unsupportedInfix(name + " requires an integer count")
	}
	length := len(input.items) + len(input.fields)
	chunk := 0
	if count.Sign() > 0 {
		chunk = length
		if count.Num().IsInt64() {
			chunk = int(min(count.Num().Int64(), int64(length)))
		}
	}
	switch name {
	case "take":
		return value{kind: "list", items: input.items[:chunk]}, nil
	case "drop":
		return value{kind: "list", items: input.items[chunk:]}, nil
	}
	if count.Sign() <= 0 {
		return value{}, fmt.Errorf("divideBy requires a positive count")
	}
	result := value{kind: "list"}
	if length == 0 {
		return result, nil
	}
	if err := e.allocate(1+(length-1)/chunk, evalValueBytes); err != nil {
		return value{}, err
	}
	for start := 0; start < length; start += chunk {
		if err := e.tick(); err != nil {
			return value{}, err
		}
		end := min(start+chunk, length)
		if object {
			result.items = append(result.items, value{kind: "map", fields: input.fields[start:end]})
		} else {
			result.items = append(result.items, value{kind: "list", items: input.items[start:end]})
		}
	}
	return result, nil
}

func (e *evaluator) infixMerge(left, right value) (value, error) {
	switch {
	case left.kind == "null" && (evalIsObject(right) || right.kind == "null"):
		return right, nil
	case right.kind == "null" && evalIsObject(left):
		return left, nil
	case !evalIsObject(left) || !evalIsObject(right):
		return value{}, fmt.Errorf("mergeWith expects two Objects")
	}
	if err := e.allocate(len(left.fields)+len(right.fields), evalFieldBytes); err != nil {
		return value{}, err
	}
	keys := make(map[string]struct{}, len(right.fields))
	for _, item := range right.fields {
		if err := e.tick(); err != nil {
			return value{}, err
		}
		keys[item.name] = struct{}{}
	}
	fields := make([]field, 0, len(left.fields)+len(right.fields))
	for _, item := range left.fields {
		if err := e.tick(); err != nil {
			return value{}, err
		}
		if _, replaced := keys[item.name]; !replaced {
			fields = append(fields, item)
		}
	}
	if len(fields)+len(right.fields) > evalMaxItems {
		return value{}, evalCollectionLimit()
	}
	return value{kind: "map", fields: append(fields, right.fields...)}, nil
}

func infixPathElement(name string, args []value) (value, error) {
	selector := args[len(args)-1]
	var kind string
	switch {
	case name == "field" && selector.kind == "string":
		kind = "Object"
	case name == "index" && evalIsNumber(selector):
		kind = "Array"
	default:
		return value{}, fmt.Errorf("invalid %s selector", name)
	}
	if len(args) == 2 && args[0].kind != "null" {
		return value{}, unsupportedInfix("DataWeave namespaced update paths are unavailable")
	}
	return value{kind: "map", fields: []field{
		{name: "kind", value: evalText(kind)},
		{name: "namespace", value: evalNull()},
		{name: "selector", value: selector},
	}}, nil
}

func (e *evaluator) infixUpdate(args []value) (value, error) {
	input, selector := args[0], args[1]
	if input.kind != "null" && !evalIsList(input) && !evalIsObject(input) {
		return value{}, fmt.Errorf("update expects an Object or Array")
	}
	path := []value{selector}
	if evalIsList(selector) {
		path = selector.items
	}
	return value{kind: "function", class: "1", call: func(args []value) (value, error) {
		if len(args) != 1 || args[0].kind != "function" {
			return value{}, fmt.Errorf("update requires a replacement callback")
		}
		if input.kind == "null" {
			return input, nil
		}
		if len(path) == 0 || len(path) > evalMaxDepth {
			return value{}, unsupportedInfix("DataWeave update path length is unsupported")
		}
		return e.updatePath(input, path, args[0], 0, 0)
	}}, nil
}

// updatePath copies only the containers on the selected path. An object
// selector applied to an array projects the update across its elements.
func (e *evaluator) updatePath(input value, path []value, fn value, index, depth int) (value, error) {
	if err := e.tick(); err != nil {
		return value{}, err
	}
	if depth > evalMaxDepth {
		return value{}, evalCollectionLimit()
	}
	if len(path) == 0 {
		return e.call(fn, []value{input, evalInteger(int64(index))}, true)
	}
	selector := path[0]
	if evalIsObject(selector) {
		kind, ns := evalNull(), evalNull()
		for _, f := range selector.fields {
			switch f.name {
			case "kind":
				kind = f.value
			case "namespace":
				ns = f.value
			case "selector":
				selector = f.value
			}
		}
		if ns.kind != "null" {
			return value{}, unsupportedInfix("DataWeave namespaced update paths are unavailable")
		}
		if !(kind.text == "Object" && selector.kind == "string" || kind.text == "Array" && evalIsNumber(selector)) {
			return value{}, fmt.Errorf("update received an invalid path element")
		}
	}
	switch {
	case evalIsObject(input) && selector.kind == "string":
		if err := e.allocate(len(input.fields), evalFieldBytes); err != nil {
			return value{}, err
		}
		input.fields = slices.Clone(input.fields)
		for i, f := range input.fields {
			if err := e.tick(); err != nil {
				return value{}, err
			}
			if f.name != selector.text {
				continue
			}
			updated, err := e.updatePath(f.value, path[1:], fn, i, depth+1)
			if err != nil {
				return value{}, err
			}
			input.fields[i].value = updated
		}
		return input, nil
	case evalIsList(input) && evalIsNumber(selector):
		n, err := evalIndex(selector)
		if err != nil {
			return value{}, unsupportedInfix("DataWeave update requires an index within the supported integer range")
		}
		i, ok := evalNormalizeIndex(n, len(input.items))
		if !ok {
			return value{}, unsupportedInfix("DataWeave update of an out-of-bounds index is unavailable")
		}
		updated, err := e.updatePath(input.items[i], path[1:], fn, i, depth+1)
		if err != nil {
			return value{}, err
		}
		if err := e.allocate(len(input.items), evalValueBytes); err != nil {
			return value{}, err
		}
		input.items = slices.Clone(input.items)
		input.items[i] = updated
		return input, nil
	case evalIsList(input) && selector.kind == "string":
		if err := e.allocate(len(input.items), evalValueBytes); err != nil {
			return value{}, err
		}
		input.items = slices.Clone(input.items)
		for i, item := range input.items {
			updated, err := e.updatePath(item, path, fn, i, depth+1)
			if err != nil {
				return value{}, err
			}
			input.items[i] = updated
		}
		return input, nil
	default:
		return value{}, unsupportedInfix("DataWeave update path cannot be applied to this value")
	}
}
