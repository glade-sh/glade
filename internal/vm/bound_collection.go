package vm

import (
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/ir"
)

func errorfListType(typ string) error { return fmt.Errorf("Expression must be a list type: %s", typ) }

// bview remembers the element type of the last receiver view seen. The type
// follows from the names the collection carries, which are the key, and from the
// calling context, which is that of the bound body.
type bview struct{ seen atomic.Pointer[bviewed] }

type bviewed struct{ static, typ, elem string }

// elem is the element type collectionReadValue gives a value read from l.
func (b *bview) elem(vm *VM, l *Value) string {
	if s := b.seen.Load(); s != nil && s.static == l.Static && s.typ == l.Type {
		return s.elem
	}
	probe := vm.collectionReadValue(Value{Kind: l.Kind, Static: l.Static, Type: l.Type}, Value{Kind: ValueInt})
	b.seen.Store(&bviewed{l.Static, l.Type, probe.Static})
	return probe.Static
}

// belement gives a value read from a collection its view. The element type
// follows from the declared type of a stamped receiver, and from the names the
// collection itself carries where the interpreter goes by those.
type belement struct {
	typ  string // "" when the collection decides
	view bview
}

func (c *binder) element(receiver bexpr, typ string) *belement {
	if !receiver.stamped {
		return &belement{}
	}
	return &belement{typ: typ}
}

func (b *belement) read(vm *VM, l, v, out *Value) {
	elem := b.typ
	if elem == "" {
		elem = b.view.elem(vm, l)
	}
	*out = *v
	out.keepList()
	if elem != "" {
		out.Static = elem
		if out.Kind == ValueNull {
			out.Type = elem
		}
	}
}

// verifyElement compares a read of a collection with the interpreter's.
func (f *bframe) verifyElement(stamped bool, typ, name string, l *Value, key Value, kept *Value) {
	collection := *l
	if stamped {
		collection.Static = typ
	}
	again, _, err := f.vm.callValueMember(name, collection, "get", []Value{key}, f.result)
	if stamped {
		// The view is the declared type. The interpreter looks up a short name of
		// the element type in the class that reads, not in the one that declares.
		again.Static = kept.Static
		if again.Kind == ValueNull {
			again.Type = kept.Type
		}
	}
	verifySame("element of "+typ+" in "+f.unit.name, kept, &again, err)
}

// plainMap reports a map whose String keys are looked up exactly as written.
func plainMap(m *Value) bool {
	return m.Kind == ValueMap && m.mapKeySetSource == nil && !m.mapBackingShared && !m.mapEntriesShared &&
		(m.Runtime == "" || strings.HasPrefix(m.Runtime, "Map<"))
}

func mapHit(m *Value, key string) (Value, bool) {
	var buffer [96]byte
	v, ok := m.Coll.GetMap()[string(append(append(buffer[:0], "string:"...), key...))]
	return v, ok
}

// collection binds the common reads of a List, Set or Map. Everything that
// writes goes to the interpreter, which updates the other holders.
func (c *binder) collection(e *ir.Expr, receiver bexpr, name, member string, args bargs) (bexpr, bool) {
	kind := c.kindOf(receiver.typ)
	if receiver.ref == nil || receiver.record || kind != bkList && kind != bkMap && kind != bkSet {
		return bexpr{}, false
	}
	lower := strings.ToLower(member)
	arity := len(e.Args)
	ref, stamped, typ := receiver.ref, receiver.stamped, receiver.typ
	var x bexpr
	// general is the exact path every fast form falls back to.
	general := func() bexpr {
		plain := receiver
		plain.typ = ""
		return c.onReceiverWith(e, plain, name, member, args, false)
	}
	switch {
	case (lower == "size" || lower == "isempty") && arity == 0:
		size := func(f *bframe) (int, bool) {
			v := ref(f)
			if v == nil {
				return 0, false
			}
			switch v.Kind {
			case ValueList:
				return len(v.Coll.GetList()), true
			case ValueSet:
				return len(v.Coll.GetSet()), v.mapKeySetSource == nil
			case ValueMap:
				return len(v.Coll.GetMap()), kind == bkMap && plainMap(v)
			}
			return 0, false
		}
		x = bexpr{val: general().val}
		if lower == "size" {
			x.i = func(f *bframe) (int64, bool) { n, ok := size(f); return int64(n), ok }
		} else {
			x.b = func(f *bframe) (bool, bool) { n, ok := size(f); return n == 0, ok }
		}
		return c.scalarFirst(x), true

	case kind == bkList && lower == "get" && arity == 1:
		index := args.in[0].i
		if index == nil {
			return bexpr{}, false
		}
		view, temp := c.element(receiver, c.declared(e)), c.temp()
		slow := general().val
		at := func(f *bframe) (l, v *Value, i int64) {
			l = ref(f)
			if l == nil || l.Kind != ValueList {
				return nil, nil, 0
			}
			i, ok := index(f)
			items := l.Coll.GetList()
			if !ok || i < 0 || i >= int64(len(items)) {
				return nil, nil, 0
			}
			return l, &items[i], i
		}
		x = bexpr{typ: c.declared(e)}
		x.stamped = receiver.stamped && x.typ != ""
		x.ref = func(f *bframe) *Value { _, v, _ := at(f); return v }
		c.lanes(&x)
		if !x.stamped {
			x.ref = func(f *bframe) *Value {
				l, v, _ := at(f)
				if v == nil {
					return nil
				}
				view.read(f.vm, l, v, &f.t[temp])
				return &f.t[temp]
			}
		}
		x.val = func(f *bframe, out *Value) error {
			if l, v, i := at(f); v != nil {
				view.read(f.vm, l, v, out)
				if f.vm.boundVerifyNow() {
					f.verifyElement(stamped, typ, name, l, Int(i), out)
				}
				f.stamp(out)
				return nil
			}
			return slow(f, out)
		}
		return x, true

	case kind == bkMap && (lower == "get" || lower == "containskey") && arity == 1:
		key := args.in[0].s
		keyType, valueType, ok := mapTypeArgs(receiver.typ)
		if !ok || key == nil || c.kindOf(strings.TrimSpace(keyType)) != bkString || strings.Contains(strings.ToLower(valueType), "recordtypeinfo") {
			return bexpr{}, false
		}
		slow := general().val
		// Only a key the map holds is answered here. What a miss means depends
		// on the kind of map, and the interpreter knows the kinds.
		find := func(f *bframe) (m *Value, v Value, k string, ok bool) {
			m = ref(f)
			if m == nil || !plainMap(m) || !stringKeyed(m) {
				return nil, v, "", false
			}
			if k, ok = key(f); !ok {
				return nil, v, "", false
			}
			v, ok = mapHit(m, k)
			return m, v, k, ok
		}
		if lower == "containskey" {
			x = bexpr{val: slow}
			x.b = func(f *bframe) (bool, bool) { _, _, _, ok := find(f); return ok, ok }
			return c.scalarFirst(x), true
		}
		view, temp := c.element(receiver, c.declared(e)), c.temp()
		x = bexpr{typ: c.declared(e)}
		x.stamped = receiver.stamped && x.typ != ""
		read := func(f *bframe, out *Value) bool {
			m, v, k, ok := find(f)
			if !ok {
				return false
			}
			if v.Kind == "" || v.Kind == ValueNull && v.Type == "" {
				v = missingMapValue(*m)
			}
			view.read(f.vm, m, &v, out)
			if f.vm.boundVerifyNow() {
				f.verifyElement(stamped, typ, name, m, String(k), out)
			}
			return true
		}
		x.ref = func(f *bframe) *Value {
			if !read(f, &f.t[temp]) {
				return nil
			}
			return &f.t[temp]
		}
		x.val = func(f *bframe, out *Value) error {
			if read(f, out) {
				f.stamp(out)
				return nil
			}
			return slow(f, out)
		}
		c.lanes(&x)
		return x, true
	}
	return bexpr{}, false
}

func stringKeyed(m *Value) bool {
	return strings.HasPrefix(m.Type, "Map<String,") || strings.HasPrefix(m.Type, "Map<String ,")
}

// scalarFirst puts the scalar lanes in front of an exact path.
func (c *binder) scalarFirst(x bexpr) bexpr {
	x.val = x.lanesFirst(x.val)
	return x
}
