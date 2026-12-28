package dwgo

import (
	"fmt"
	"slices"
	"strconv"
)

const (
	treeModule = "dw::util::Tree"
	diffModule = "dw::util::Diff"
)

func (e *evaluator) treeBuiltin(module, name string) (value, bool) {
	var call func([]value) (value, error)
	switch {
	case module == treeModule && name == "mapLeafValues":
		call = func(args []value) (value, error) {
			if len(args) != 2 || args[1].kind != "function" {
				return value{}, gapf("mapLeafValues expects a value and a callback")
			}
			nodes := 0
			return e.mapLeaves(args[0], args[1], nil, &nodes)
		}
	case module == diffModule && name == "diff":
		call = func(args []value) (value, error) {
			if len(args) != 2 {
				return value{}, gapf("diff supports the default two-argument comparison")
			}
			d := treeDiff{e: e}
			if err := d.compare(args[0], args[1], "(root)", 0); err != nil {
				return value{}, err
			}
			slices.Reverse(d.diffs)
			return dwObject(dwEntry("matches", evalBool(len(d.diffs) == 0)), dwEntry("diffs", value{kind: "list", items: d.diffs})), nil
		}
	default:
		return value{}, false
	}
	return value{kind: "function", class: "2", call: call}, true
}

func (e *evaluator) mapLeaves(v, fn value, path []value, nodes *int) (value, error) {
	if err := e.tick(); err != nil {
		return value{}, err
	}
	*nodes++
	if *nodes > maxNodes || len(path) > maxDepth {
		return value{}, gapf("mapLeafValues exceeds tree limits")
	}
	if !evalIsObject(v) && !evalIsList(v) {
		return e.call(fn, []value{v, {kind: "list", items: path}}, true)
	}
	n := len(v.fields) + len(v.items)
	if err := e.allocate(n, (len(path)+2)*evalValueBytes+4*evalFieldBytes); err != nil {
		return value{}, err
	}
	descend := func(item value, kind string, selector value) (value, error) {
		segment := dwObject(dwEntry("kind", evalText(kind)), dwEntry("selector", selector), dwEntry("namespace", evalNull()))
		// A callback can return the path. Don't share a writable tail with siblings.
		return e.mapLeaves(item, fn, append(slices.Clip(path), segment), nodes)
	}
	if evalIsList(v) {
		result := value{kind: "list", items: make([]value, len(v.items))}
		for i, item := range v.items {
			mapped, err := descend(item, "Array", evalInteger(int64(i)))
			if err != nil {
				return value{}, err
			}
			result.items[i] = mapped
		}
		return result, nil
	}
	result := value{kind: "map", fields: make([]field, len(v.fields))}
	for i, f := range v.fields {
		if len(f.attrs) != 0 {
			return value{}, gapf("mapLeafValues with attributes is unsupported")
		}
		mapped, err := descend(f.value, "Object", evalText(f.name))
		if err != nil {
			return value{}, err
		}
		result.fields[i] = dwEntry(f.name, mapped)
	}
	return result, nil
}

type treeDiff struct {
	e     *evaluator
	nodes int
	diffs []value
}

func (d *treeDiff) add(path, expected, actual string) error {
	if err := d.e.allocate(1, 3*evalFieldBytes+evalValueBytes+len(expected)+len(actual)); err != nil {
		return err
	}
	d.diffs = append(d.diffs, dwObject(dwEntry("expected", evalText(expected)), dwEntry("actual", evalText(actual)), dwEntry("path", evalText(path))))
	return nil
}

func (d *treeDiff) compare(a, b value, path string, depth int) error {
	d.nodes++
	if depth > maxDepth || d.nodes > maxNodes {
		return gapf("diff exceeds tree limits")
	}
	if err := d.e.tick(); err != nil {
		return err
	}
	if evalIsList(a) != evalIsList(b) || evalIsObject(a) != evalIsObject(b) {
		left, err := builtinTypeOf([]value{a})
		if err != nil {
			return err
		}
		right, err := builtinTypeOf([]value{b})
		if err != nil {
			return err
		}
		return d.add(path, right.text+" type", left.text+" type")
	}
	switch {
	case evalIsList(b):
		if len(a.items) != len(b.items) {
			return d.add(path, "Array size is "+strconv.Itoa(len(b.items)), "was "+strconv.Itoa(len(a.items)))
		}
		for i, v := range b.items {
			if err := d.e.allocate(len(path)+24, 1); err != nil {
				return err
			}
			if err := d.compare(a.items[i], v, fmt.Sprintf("%s[%d]", path, i), depth+1); err != nil {
				return err
			}
		}
	case evalIsObject(b):
		if len(a.fields) != len(b.fields) {
			return d.add(path, "Object size is "+strconv.Itoa(len(b.fields)), strconv.Itoa(len(a.fields)))
		}
		for i, f := range b.fields {
			if err := d.e.allocate(len(path)+1+len(f.name), 1); err != nil {
				return err
			}
			child := path + "." + f.name
			actual := a.fields[i]
			if len(f.attrs) > 0 || len(actual.attrs) > 0 {
				return gapf("diff with attributes is unsupported")
			}
			if actual.name != f.name {
				typ, err := builtinTypeOf([]value{f.value})
				if err != nil {
					return err
				}
				if err = d.add(child, "Entry "+child+" with type "+typ.text, "was not present in object."); err != nil {
					return err
				}
			} else if err := d.compare(actual.value, f.value, child, depth+1); err != nil {
				return err
			}
		}
	default:
		same, err := d.e.equal(a, b, false)
		if err != nil || same {
			return err
		}
		expected, err := diffText(b)
		if err != nil {
			return err
		}
		actual, err := diffText(a)
		if err != nil {
			return err
		}
		return d.add(path, expected, actual)
	}
	return nil
}

func diffText(v value) (string, error) {
	if v.kind != "string" && v.kind != "boolean" && v.kind != "null" && !evalIsNumber(v) {
		return "", gapf("unsupported diff scalar %s", v.kind)
	}
	var out limitedOutput
	w := jsonValueWriter{out: &out}
	if err := w.write(v, 0); err != nil {
		return "", err
	}
	return out.buf.String(), nil
}
