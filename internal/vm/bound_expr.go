package vm

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/ir"
)

// binder turns one method body into closures. vm answers questions about the
// class registry only: a unit is shared by every VM of a class generation.
type binder struct {
	vm      *VM
	method  *Method
	class   string
	source  string
	unit    *bunit
	visible []int32
	alone   []balone
	types   map[*ir.Expr]string // see declared
	caught  []string            // the variables of catch clauses
	scope   *bscope
	depth   int // of blocks whose locals end with them
	level   int // of blocks
	// outermost is what the running statement of the method itself can see.
	outermost *bscope
	misses    map[string]bool // roots looked up while no local of that name was visible
	reason    string
}

// note records a construct the binder leaves to the interpreter.
func (c *binder) note(what string) {
	if boundReportPath != "" {
		if c.unit.sites == nil {
			c.unit.sites = make(map[string]bool)
		}
		c.unit.sites[what] = true
	}
}

func (c *binder) refuse(reason string) {
	if c.reason == "" {
		c.reason = reason
	}
}

func (c *binder) local(name string) (int32, bool) {
	for i := len(c.visible) - 1; i >= 0; i-- {
		if strings.EqualFold(c.unit.slots[c.visible[i]].name, name) {
			return c.visible[i], true
		}
	}
	if c.misses == nil {
		c.misses = make(map[string]bool)
	}
	c.misses[foldKey(name)] = true
	return -1, false
}

// localType is the declared type of a visible local; see declared_type.go.
func (c *binder) localType(name string) (string, bool) {
	for i := len(c.visible) - 1; i >= 0; i-- {
		if slot := &c.unit.slots[c.visible[i]]; strings.EqualFold(slot.name, name) {
			return slot.static, true
		}
	}
	return "", false
}

// peek is local without noting a miss.
func (c *binder) peek(name string) bool {
	for _, i := range c.visible {
		if strings.EqualFold(c.unit.slots[i].name, name) {
			return true
		}
	}
	return false
}

func (c *binder) current() *bscope {
	if c.scope == nil {
		s := &bscope{slots: append([]int32(nil), c.visible...)}
		s.plain.scope = s
		for _, i := range s.slots {
			if c.unit.slots[i].ref {
				s.refs = append(s.refs, i)
			}
		}
		c.scope = s
	}
	return c.scope
}

// site is a place where the interpreter only reads the locals, ownSite one that
// notes what the interpreter writes there.
func (c *binder) site() *bsite    { return &c.current().plain }
func (c *binder) ownSite() *bsite { return &bsite{scope: c.current()} }

// lanesFirst puts the lanes of an expression in front of its exact path.
func (x *bexpr) lanesFirst(exact bval) bval {
	first := exact
	if s := x.s; s != nil {
		first = func(f *bframe, out *Value) error {
			if f.vm.heapMaySample {
				return exact(f, out) // The text lane cannot carry literal provenance.
			}
			if v, ok := s(f); ok {
				*out = Value{Kind: ValueString, Text: v}
				return nil
			}
			return exact(f, out)
		}
	}
	if b := x.b; b != nil {
		next := first
		first = func(f *bframe, out *Value) error {
			if v, ok := b(f); ok {
				*out = Value{Kind: ValueBool, Bool: v}
				return nil
			}
			return next(f, out)
		}
	}
	if i, long := x.i, x.long; i != nil {
		next := first
		first = func(f *bframe, out *Value) error {
			if v, ok := i(f); ok {
				setInt(out, v, long)
				return nil
			}
			return next(f, out)
		}
	}
	return first
}

func (c *binder) temp() int {
	c.unit.temps++
	return c.unit.temps - 1
}

// kindOf classifies a declared type. A project class that hides a platform
// scalar resolves to another name and stays bkOther.
func (c *binder) kindOf(typ string) bkind {
	if typ == "" {
		return bkOther
	}
	if base := collectionBase(typ); base != "" {
		switch base {
		case "List":
			return bkList
		case "Set":
			return bkSet
		}
		return bkOther
	}
	if isMapType(typ) {
		return bkMap
	}
	return c.vm.scalarTypeKind(c.class, typ)
}

func (vm *VM) scalarTypeKind(class, typ string) bkind {
	kind := bkOther
	switch strings.ToLower(typ) {
	case "integer":
		kind = bkInteger
	case "long":
		kind = bkLong
	case "boolean":
		kind = bkBoolean
	case "string":
		kind = bkString
	case "double":
		kind = bkDouble
	case "decimal":
		kind = bkDecimal
	default:
		return bkOther
	}
	if !strings.EqualFold(vm.resolveTypeNameInClass(class, typ), typ) {
		return bkOther
	}
	return kind
}

func scalarKind(k bkind) bool {
	switch k {
	case bkInteger, bkLong, bkBoolean, bkString, bkDouble, bkDecimal:
		return true
	}
	return false
}

// declared is the type of an expression by the one rule that overloads are
// chosen with, see declared_type.go, or "" when it is not known. The binder has
// no types of its own.
func (c *binder) declared(e *ir.Expr) string {
	if typ, known := c.types[e]; known {
		return typ
	}
	typ := c.vm.declaredType(e, c)
	if typ == "null" {
		typ = ""
	}
	if c.types == nil {
		c.types = make(map[*ir.Expr]string)
	}
	c.types[e] = typ
	return typ
}

// throughRecord reports a path of names that reads a field of a record. A slot
// never answers for one.
func (c *binder) throughRecord(name string) bool {
	for i := range name {
		if name[i] == '.' && c.vm.isSObjectLikeType(c.vm.declaredType(&ir.Expr{Kind: ir.ExprVariable, Name: name[:i]}, c)) {
			return true
		}
	}
	return false
}

// lanes adds the scalar lanes a value of the declared type can take.
func (c *binder) lanes(e *bexpr) {
	ref := e.ref
	if ref == nil || e.record {
		return
	}
	switch c.kindOf(e.typ) {
	case bkInteger:
		e.i = func(f *bframe) (int64, bool) {
			v := ref(f)
			if v == nil || v.Kind != ValueInt || v.numericOrigin != 0 || v.Type != "" {
				return 0, false
			}
			return v.Int, true
		}
	case bkLong:
		e.long = true
		e.i = func(f *bframe) (int64, bool) {
			v := ref(f)
			if v == nil || v.numericOrigin != 0 || !isLongIntValue(*v) {
				return 0, false
			}
			return v.Int, true
		}
	case bkBoolean:
		e.b = func(f *bframe) (bool, bool) {
			v := ref(f)
			if v == nil || v.Kind != ValueBool {
				return false, false
			}
			return v.Bool, true
		}
	case bkString:
		e.s = func(f *bframe) (string, bool) {
			v := ref(f)
			if v == nil || !plainString(v) {
				return "", false
			}
			return v.Text, true
		}
	}
}

func setInt(out *Value, v int64, long bool) {
	*out = Value{Kind: ValueInt, Int: v}
	if long {
		out.Type = "Long"
	}
}

func (c *binder) bridgeExpr(e *ir.Expr, why string) bexpr {
	c.note("expression " + why)
	site := c.ownSite()
	c.walk(e, site)
	return bexpr{val: func(f *bframe, out *Value) error {
		f.bridged(why)
		f.flushExact(site.scope)
		v, err := f.vm.evalExpression(*e, evalOptions{}, f.result)
		f.load(site)
		*out = v
		return err
	}}
}

// walk notes the names a bridged tree uses and the locals it writes.
func (c *binder) walk(e *ir.Expr, site *bsite) {
	if e == nil {
		return
	}
	write := func(name string) {
		root, _, _ := strings.Cut(name, ".")
		if i, ok := c.local(root); ok {
			site.writes = append(site.writes, i)
		}
	}
	switch e.Kind {
	case ir.ExprVariable:
		root, _, _ := strings.Cut(e.Name, ".")
		c.local(root)
	case ir.ExprCall:
		if target, ok := strings.CutPrefix(e.Callee, "__assign:"); ok {
			write(target)
		} else if strings.HasPrefix(e.Callee, "__prefix:") || strings.HasPrefix(e.Callee, "__postfix:") {
			if e.Left != nil && e.Left.Kind == ir.ExprVariable {
				write(e.Left.Name)
			}
		} else if !strings.Contains(e.Callee, ":") {
			if root, _, dotted := strings.Cut(e.Callee, "."); dotted {
				c.local(root)
			}
		}
	}
	c.walk(e.Left, site)
	c.walk(e.Right, site)
	for i := range e.Args {
		c.walk(&e.Args[i], site)
	}
	for i := range e.NamedArgs {
		c.walk(&e.NamedArgs[i].Expr, site)
	}
}

func (c *binder) expr(e *ir.Expr) bexpr {
	x := c.exprOf(e)
	x.typ = c.declared(e)
	return x
}

func (c *binder) exprOf(e *ir.Expr) bexpr {
	switch e.Kind {
	case ir.ExprLiteral:
		return c.literal(e)
	case ir.ExprVariable:
		return c.name(e)
	case ir.ExprUnary:
		return c.unary(e)
	case ir.ExprBinary:
		return c.binary(e)
	case ir.ExprCall:
		return c.call(e)
	}
	return c.bridgeExpr(e, string(e.Kind))
}

func (c *binder) literal(e *ir.Expr) bexpr {
	value, err := parseLiteral(e.Value)
	if err != nil {
		return c.bridgeExpr(e, "literal")
	}
	switch value.Kind {
	case ValueInt:
		v, long := value.Int, isLongIntValue(value)
		return bexpr{long: long, i: func(*bframe) (int64, bool) { return v, true },
			val: func(f *bframe, out *Value) error { setInt(out, v, long); return nil }}
	case ValueBool:
		v := value.Bool
		return bexpr{b: func(*bframe) (bool, bool) { return v, true },
			val: func(f *bframe, out *Value) error { *out = Bool(v); return nil }}
	case ValueString:
		v := value.Text
		if v != "" && strings.ContainsAny(e.Value[1:len(e.Value)-1], `'\`) {
			// The heap counts a text by its bytes, and the interpreter makes a new
			// one of a literal with an escape each time.
			return bexpr{s: func(*bframe) (string, bool) { return strings.Clone(v), true },
				val: func(f *bframe, out *Value) error { *out = f.vm.literalString(strings.Clone(v)); return nil }}
		}
		return bexpr{s: func(*bframe) (string, bool) { return v, true },
			val: func(f *bframe, out *Value) error { *out = f.vm.literalString(v); return nil }}
	}
	keep := &value
	return bexpr{val: func(f *bframe, out *Value) error { *out = *keep; return nil }, ref: func(f *bframe) *Value { return keep }}
}

// readLocal is what lookup does with a local: the declaration decides the view.
func (c *binder) readLocal(i int32) bexpr {
	slot := &c.unit.slots[i]
	typ, static := slot.typ, slot.static
	x := bexpr{typ: static, stamped: static != ""}
	x.val = func(f *bframe, out *Value) error {
		*out = f.s[i]
		if static != "" {
			out.Static = static
		}
		if out.Kind == ValueNull && out.Type == "" {
			out.Type = typ
		}
		f.vm.stampExpression(out, nil)
		return nil
	}
	x.ref = func(f *bframe) *Value { return &f.s[i] }
	c.lanes(&x)
	return x
}

func (c *binder) name(e *ir.Expr) bexpr {
	if strings.EqualFold(e.Name, "this") {
		if c.method.IsStatic {
			return c.bridgeExpr(e, "this")
		}
		class := c.thisView()
		return bexpr{typ: class, val: func(f *bframe, out *Value) error {
			*out = f.this
			if class != "" {
				out.Static = class
			}
			return nil
		}, ref: func(f *bframe) *Value { return &f.this }}
	}
	root, rest, dotted := strings.Cut(e.Name, ".")
	if i, ok := c.local(root); ok {
		if !dotted {
			return c.readLocal(i)
		}
		return c.path(e, i, strings.Split(rest, "."))
	}
	return c.member(e)
}

// thisView is the declared view a read of this has: the class of the method.
func (c *binder) thisView() string {
	if class := c.vm.methodTypeResolutionClass(c.method); class != "" {
		return class
	}
	return c.class
}

// path reads fields below a local.
func (c *binder) path(e *ir.Expr, root int32, parts []string) bexpr {
	if strings.HasSuffix(strings.ToLower(e.Name), ".class") {
		return c.bridgeExpr(e, "class literal")
	}
	site := c.site()
	x := bexpr{typ: c.declared(e), record: c.throughRecord(e.Name)}
	var getter bgetters
	links := c.links(len(parts))
	read := func(f *bframe) *Value {
		v := &f.s[root]
		for i, part := range parts {
			if v = links[i].read(f, v, part); v == nil {
				return nil
			}
		}
		return v
	}
	x.ref = read
	x.val = func(f *bframe, out *Value) error {
		if v := read(f); v != nil {
			*out = *v
			f.vm.stampExpression(out, nil)
			return nil
		}
		if len(parts) == 1 {
			if g := getter.find(f.vm, f.unit.pool, &f.s[root], parts[0], false); g != nil {
				var find func(*bframe) (Value, error)
				if typeContextVerify {
					find = func(f *bframe) (Value, error) { return f.vm.lookupPath(f.s[root], parts) }
				}
				return f.callAccessor(g, f.s[root], site, out, find)
			}
		}
		if boundStatsOn {
			f.bridged("path: " + f.missedName(nil, nil, &f.s[root], links, parts))
			f.bridgedName("path on "+f.vm.valueClass(&f.s[root]), e.Name)
		}
		f.flushExact(site.scope)
		// The first missing link is learned from what the interpreter resolves.
		v, err := f.vm.lookupPath(fieldReceiver(f.s[root], f.unit.slots[root].static), parts)
		f.load(site)
		*out = v
		f.vm.stampExpression(out, err)
		if err == nil {
			at := &f.s[root]
			for i, part := range parts {
				if at == nil {
					break
				}
				links[i].learn(f, at, part)
				at = links[i].read(f, at, part)
			}
		}
		return err
	}
	c.lanes(&x)
	return x
}

// blink is one learned field: objects of one class keep the field under one
// storage name. Only plain fields of source classes are learned; a getter, a
// record field or a missing slot goes back to the interpreter.
//
// What the interpreter's answer depends on, and what becomes of it here:
//
//   - the classes, the schema, the class and method that read, and with them
//     access and private fields of the same name: they are the key of the bound
//     body, see bunitKey;
//   - the class of the object: in the key;
//   - marks on the object: one from JSON that keeps values for its properties,
//     one with shared fields, one with another runtime name, an enum constant
//     and anything but an object of a source class are never looked up, see at.
//     A stub has the plain fields of its class; nothing is learned from it;
//   - a field params of this: a map in it answers for plain names first. A class
//     that has one is not learned for plain names;
//   - whether the field has been written: asked at every use;
//   - the type of the field: Date, Datetime, Time, Id and names with recordType
//     are converted when they are read, and are not learned. A Datetime in a
//     field declared Object gets the view Object, but not in a read from this;
//   - a final field: whether it has a value is asked at every write.
type blink struct {
	learned bfew[bfield]
	temp    int
	own     bool // read from this, not through another reference
}

// at returns what is known about the field for the class of v. It holds for
// plain instances: boundField refuses the other objects as well.
func (l *blink) at(v *Value) *bfield {
	if v.Kind != ValueObject || !v.classInstance || v.fieldsShared || v.jsonDecodedPropertyBacking || v.Text != "" {
		return nil
	}
	for _, at := range l.learned.all() {
		if strings.EqualFold(at.class, v.Type) {
			return at
		}
	}
	return nil
}

type bfield struct {
	class, storage string
	name, typ      string // name says why there is no slot when none is set
	declared       string
	kind           bkind
	none, writable bool
	anything       bool // declared Object
	final          bool // may be written once
	initial        bool // declared with a value
}

func (l *blink) read(f *bframe, v *Value, part string) *Value {
	at := l.at(v)
	if at == nil || at.none || v.Runtime != "" && !strings.EqualFold(v.Runtime, v.Type) {
		return nil
	}
	slot, ok := v.Fields[at.storage]
	hold := &f.t[l.temp]
	if !ok {
		// A field nobody has written yet has no slot.
		if at.initial {
			return nil
		}
		slot = Null
		if l.own {
			slot.Type = at.declared
		}
	}
	if at.anything && !l.own && slot.Kind == ValueObject && strings.EqualFold(slot.Type, "Datetime") {
		slot.Static = at.typ // See datetimeFieldReadValue.
	}
	if f.vm.boundVerifyNow() {
		l.verifySlot(f, v, part, &slot)
	}
	*hold = slot
	return hold
}

func (l *blink) learn(f *bframe, v *Value, part string) {
	if v.Kind == ValueObject && v.classInstance && !v.fieldsShared && !v.jsonDecodedPropertyBacking && v.Text == "" && !l.learned.full() && l.at(v) == nil {
		l.learned.add(f.vm.boundField(*v, part))
	}
}

// boundField resolves a plain instance field the way lookupPathFromHop does.
func (vm *VM) boundField(v Value, part string) *bfield {
	none := func(why string) *bfield {
		if boundStatsNames {
			countBound(&boundStats.refused, "field "+why+" "+v.Type+"."+part, 1)
		}
		return &bfield{class: v.Type, none: true, name: why}
	}
	if v.fieldsShared || v.Text != "" || v.jsonDecodedPropertyBacking || isStubProxy(v) || v.Runtime != "" && !strings.EqualFold(v.Runtime, v.Type) ||
		vm.isSObjectLikeType(v.Type) || vm.hasPlatformEventMetadata(v.Type) || isExceptionType(v.Type) {
		return none("object kind")
	}
	if vm.packageTwinFieldName(v, part) != part {
		return none("package twin")
	}
	field, owner, ok := vm.lookupReceiverField(runtimeObjectType(v), part)
	if !ok || field.Static || field.Getter != nil || field.Setter != nil || field.Dependency {
		return none("accessor or static")
	}
	switch strings.ToLower(field.Type) {
	case "date", "datetime", "time", "id":
		return none("date or id") // Reads of these convert what is stored.
	}
	if strings.Contains(strings.ToLower(field.Name), "recordtype") {
		return none("record type")
	}
	if vm.lexicalInstanceFieldStorageName(v, owner, field, field.Name) != field.Name {
		return none("lexical name")
	}
	if err := vm.checkMemberAccess(owner, field.Access, owner+"."+part, field.Modifiers); err != nil {
		return none("access")
	}
	storage := field.Name
	if plainInstanceField(field) {
		if storage = vm.instanceFieldStorageName(runtimeObjectType(v), owner, field); storage != field.Name || isInheritedInstanceFieldStorage(storage) {
			return none("inherited storage")
		}
	} else if storage = sourcePropertyStorageName(field, field.Name); storage == "" || isInheritedInstanceFieldStorage(storage) {
		return none("property storage")
	}
	if vm.fieldNameCollides(v.Type, field.Name) {
		return none("name twice")
	}
	at := &bfield{class: v.Type, storage: storage, typ: vm.resolveTypeNameInClass(owner, field.Type)}
	at.declared, at.initial = field.Type, field.InitialValue.Kind != ""
	at.anything = strings.EqualFold(canonicalRuntimePlatformType(at.typ), "Object")
	at.writable, at.final = !v.projectionLike(), methodHasModifier(field.Modifiers, "final")
	at.kind = (&binder{vm: vm, class: owner}).kindOf(at.typ)
	at.name = v.Type + "." + part
	return at
}

func (v *Value) projectionLike() bool { return v.soqlProjection != nil || v.jsonGeneratorBuffer != nil }

// stored returns what a write leaves in a learned field of the object. It
// reports false when the interpreter has to do it.
func (l *blink) stored(f *bframe, object, v *Value, part string) (at *bfield, value Value, ok bool) {
	if at = l.at(object); at == nil {
		l.learn(f, object, part)
		at = l.at(object)
	}
	// An object with a second field map under its number needs the write in both.
	if at == nil || at.none || !at.writable || object.fieldsShared || object.Fields == nil || f.vm.splitBacking(object.Ref) {
		return nil, Value{}, false
	}
	previous := object.Fields[at.storage]
	if at.final && previous.Kind != "" && previous.Kind != ValueNull {
		return nil, Value{}, false
	}
	value = plainNull(*v)
	if !f.unchanged(at.kind, at.typ, &value) {
		coerced, err := f.vm.coerceAssignable(at.typ, value)
		if err != nil {
			return nil, Value{}, false
		}
		value = coerced
	}
	return at, value, value.Kind == ValueObject || value.Ref == 0 || value.Ref != previous.Ref
}

// write stores into a field of the object. It reports false when the
// interpreter has to do it. The interpreter also writes the object, with the
// view of the variable at hand, over other holders of it; here they keep theirs,
// at the first write of a place as well.
func (l *blink) write(f *bframe, object, v *Value, part string) bool {
	at, value, ok := l.stored(f, object, v, part)
	if !ok {
		return false
	}
	vm := f.vm
	previous := object.Fields[at.storage]
	if !isRefKind(&value) && value.Ref == 0 {
		vm.clearNestedReceiverCache()
		vm.aliasContainmentMutationSeq++
		vm.heapFieldChange(*object, at.storage, value)
		object.Fields[at.storage] = value
		return true
	}
	vm.markCollectionRefsEscapedSince(previous, value)
	vm.setGraphFieldValue(object, at.storage, value)
	vm.rememberPublishedObjectFieldRefs(*object, previous, value)
	return true
}

// verifyStored compares what the interpreter's write has left with want.
func (l *blink) verifyStored(object, v, want *Value, err error) {
	at := l.at(object)
	now := object.Fields[at.storage]
	verifyWritten("write to "+at.name, v, want, &now, err)
}

// fieldNameCollides reports a second field of the hierarchy that differs from
// name only in case or namespace. Object reads then depend on what is stored.
func (vm *VM) fieldNameCollides(className, name string) bool {
	count := 0
	for current := className; current != ""; {
		class, ok := vm.lookupClass(current)
		if !ok {
			break
		}
		for key, field := range class.Fields {
			if strings.EqualFold(key, name) || strings.EqualFold(field.Name, name) {
				count++
			}
		}
		current = vm.resolvedSuperClassName(class)
	}
	return count != 1
}

// bname is a place that reads a name whose root is no local.
type bname struct {
	name    string
	parts   []string
	through int // 1 behind this.
	links   []blink
	site    *bsite
	class   string // of the code
	held    int

	static, staticGetter bstatics
	constant             atomic.Pointer[benum]
	getter               bgetters
}

func (n *bname) fields() []string { return n.parts[n.through:] }

// find reads what the place has learned.
func (n *bname) find(f *bframe) *Value {
	if s := n.static.at(f); s != nil {
		return s.read(f)
	}
	if s := n.constant.Load(); s != nil {
		if s.loads && !f.vm.classReady(s.value.Type) {
			return nil // The first use loads the class.
		}
		f.vm.rememberHeapEnumClass(*s.class)
		return &s.value
	}
	if !f.hasThis {
		return nil
	}
	v := &f.this
	for i, part := range n.fields() {
		if v = n.links[i].read(f, v, part); v == nil {
			return nil
		}
	}
	return v
}

func (n *bname) read(f *bframe) *Value {
	v := n.find(f)
	if v != nil && f.vm.boundVerifyNow() {
		f.verifyName(n.site, n.name, v, n.static.at(f) != nil)
	}
	return v
}

func (n *bname) val(f *bframe, out *Value) error {
	if v := n.read(f); v != nil {
		*out = *v
		f.vm.stampExpression(out, nil)
		return nil
	}
	var lookup func(*bframe) (Value, error)
	if typeContextVerify {
		lookup = func(f *bframe) (Value, error) { return f.vm.lookup(n.name) }
	}
	if g := n.getter.known(&f.this); f.hasThis && g != nil {
		return f.callAccessor(g, f.this, n.site, out, lookup)
	}
	if g := n.staticGetter.at(f); g != nil && f.vm.classReady(g.owner) {
		if field, owner, ok := f.vm.lookupStaticFieldForReceiver(g.owner, g.name, f.vm.currentMethod.Dependency); ok && field.Getter != nil {
			return f.callAccessor(&bgetter{owner: owner, field: &field}, Null, n.site, out, lookup)
		}
	}
	if boundStatsOn {
		kind := "name"
		if len(n.parts) > 1 {
			kind = "dotted name"
		}
		f.bridged(kind + ": " + f.missedName(n.static.at(f), n.constant.Load(), &f.this, n.links, n.fields()))
		f.bridgedName(kind, n.name)
	}
	f.flushExact(n.site.scope)
	v, err := f.vm.lookup(n.name)
	f.load(n.site)
	*out = v
	f.vm.stampExpression(out, err)
	if err == nil {
		n.learn(f, v, out)
	}
	return err
}

// learn finds out what the interpreter has read.
func (n *bname) learn(f *bframe, v Value, out *Value) {
	vm, fields := f.vm, n.fields()
	if n.constant.Load() != nil {
		return
	}
	if s := n.static.at(f); s != nil {
		s.view(out)
		return
	}
	if n.through == 0 && len(n.parts) > 1 {
		if s := vm.boundEnum(f.unit.pool, n.parts, v); s != nil {
			n.constant.Store(s)
			return
		}
	}
	if n.through == 0 {
		if s := vm.boundStatic(n.class, n.parts); s != nil {
			s.temp = n.held
			if s.getter {
				n.staticGetter.add(f, s)
			} else {
				n.static.add(f, s)
				s.view(out)
			}
			return
		}
		if !f.hasThis || vm.hidesInstanceField(n.class, n.parts[0]) || vm.paramsFieldAnswers(f.this.Type) {
			return
		}
		if len(n.parts) > 1 {
			if _, class := vm.lookupClass(n.parts[0]); class {
				return
			}
		}
	}
	if len(fields) == 1 && n.getter.find(vm, f.unit.pool, &f.this, fields[0], true) != nil {
		return
	}
	at := &f.this
	for i, part := range fields {
		if at == nil {
			break
		}
		n.links[i].learn(f, at, part)
		at = n.links[i].read(f, at, part)
	}
}

// member reads a name whose root is no local: an instance field of this, a
// static field, or anything else lookup knows.
func (c *binder) member(e *ir.Expr) bexpr {
	n := &bname{name: e.Name, parts: strings.Split(e.Name, "."), site: c.site(), class: c.class}
	x := bexpr{typ: c.declared(e), record: c.throughRecord(n.name)}
	if strings.EqualFold(n.parts[0], "this") && !c.method.IsStatic {
		n.through = 1
	}
	n.links = c.links(len(n.fields()))
	if len(n.links) != 0 {
		n.links[0].own = true
	}
	n.held = c.temp()
	x.ref, x.val = n.read, n.val
	c.lanes(&x)
	return x
}

func (c *binder) links(n int) []blink {
	links := make([]blink, n)
	for i := range links {
		links[i].temp = c.temp()
	}
	return links
}

// paramsFieldAnswers reports a class with a field params. When a map is in it,
// the interpreter looks there for a plain name before it asks for a field; see
// selectorBindParamValue.
func (vm *VM) paramsFieldAnswers(class string) bool {
	_, _, found := vm.lookupReceiverField(class, "params")
	return found
}

// bgetter is a property whose accessor has a body.
//
// What decides that the interpreter runs this accessor, and what becomes of it
// here:
//
//   - the classes, the schema, the class and method that read, and with them
//     access and the accessor that is running itself: they are the key of the
//     bound body, see bunitKey;
//   - the class of the object: in the key;
//   - marks on the object: as for a field, see blink;
//   - a value stored in a property without a setter: a read through another
//     reference takes it. Only reads of this and properties with a setter are
//     learned;
//   - a field params of this: as for a field;
//   - accessors and setters that are running: callGetter asks at every use.
type bgetter struct {
	class, owner string
	field        *Field
	typ          string
	part         string
	own          bool
}

// bgetters keeps the accessors one place runs, by the class of the object. A
// class without one is kept too, with no owner.
type bgetters struct{ bfew[bgetter] }

func (k *bgetters) at(v *Value) *bgetter {
	for _, g := range k.all() {
		if strings.EqualFold(g.class, v.Type) {
			return g
		}
	}
	return nil
}

// known returns the accessor that reads v, when that is known.
func (k *bgetters) known(v *Value) *bgetter {
	if v.Kind != ValueObject || !v.classInstance || v.fieldsShared || v.jsonDecodedPropertyBacking || v.Runtime != "" && !strings.EqualFold(v.Runtime, v.Type) {
		return nil
	}
	if g := k.at(v); g != nil && g.owner != "" {
		return g
	}
	return nil
}

// find is known, and finds out about a class it has not seen.
func (k *bgetters) find(vm *VM, pool *bpool, v *Value, part string, own bool) *bgetter {
	if g := k.known(v); g != nil {
		return g
	}
	if v.Kind != ValueObject || !v.classInstance || v.fieldsShared || v.jsonDecodedPropertyBacking || v.Runtime != "" && !strings.EqualFold(v.Runtime, v.Type) ||
		isStubProxy(*v) || k.full() || k.at(v) != nil {
		return nil
	}
	g := vm.accessor(pool, *v, part, own)
	if g == nil {
		k.add(&bgetter{class: v.Type})
		return nil
	}
	k.add(g)
	return g
}

// accessor learns the getter a read of part on v runs. own is a read from
// this inside the class; other reads can take a stored value instead.
func (vm *VM) accessor(pool *bpool, v Value, part string, own bool) *bgetter {
	if v.Kind != ValueObject || !v.classInstance || v.fieldsShared || v.Text != "" || v.jsonDecodedPropertyBacking || isStubProxy(v) ||
		v.Runtime != "" && !strings.EqualFold(v.Runtime, v.Type) || vm.isSObjectLikeType(v.Type) || isExceptionType(v.Type) || vm.packageTwinFieldName(v, part) != part {
		return nil
	}
	field, owner, ok := vm.lookupReceiverField(v.Type, part)
	if !ok || field.Static || field.Getter == nil || field.Dependency || vm.isCurrentGetter(field.Getter) || field.Getter.Name == vm.currentMethod.Name ||
		!own && !field.HasSetter || vm.fieldNameCollides(v.Type, field.Name) {
		return nil
	}
	if vm.checkMemberAccess(owner, field.Access, owner+"."+part, field.Modifiers) != nil {
		return nil
	}
	return &bgetter{class: v.Type, owner: owner, field: pool.property(&field), typ: vm.resolveTypeNameInClass(owner, field.Type), part: part, own: own}
}

// callAccessor runs a learned accessor. find is the interpreter's way to it,
// for verify mode.
func (f *bframe) callAccessor(g *bgetter, receiver Value, site *bsite, out *Value, find func(*bframe) (Value, error)) error {
	f.flushExact(site.scope)
	var v Value
	var err error
	if f.vm.boundVerifyNow() && f.vm.boundVerified%2 == 0 {
		v, err = f.verifyAccessor(g, receiver, find)
	} else {
		v, err = f.vm.callGetter(g.owner, *g.field, receiver)
	}
	f.load(site)
	*out = v
	f.vm.stampExpression(out, err)
	return err
}

// benum is a constant of a source enum. It is the same value everywhere, and
// after the locals the interpreter asks for it before anything else: only the
// key of the bound body decides what the name means. The class is loaded by the
// first use, which is asked at every use.
type benum struct {
	class *Class
	value Value
	loads bool // the interpreter's read initializes the class
}

func (vm *VM) boundEnum(pool *bpool, parts []string, v Value) *benum {
	if v.Kind != ValueObject || v.Text == "" || v.Fields != nil || v.Ref != 0 || !strings.EqualFold(v.Text, parts[len(parts)-1]) {
		return nil
	}
	className, member, ok := vm.splitStaticFieldMember(strings.Join(parts, "."))
	if !ok || !strings.EqualFold(member, v.Text) {
		return nil
	}
	class, ok := vm.lookupClass(className)
	if !ok || class.PlatformType || class.Dependency || len(class.EnumValues) == 0 || class.Name != v.Type || !strings.EqualFold(shortTypeName(class.Name), parts[len(parts)-2]) {
		return nil
	}
	return &benum{class: pool.class(&class), value: v, loads: vm.staticInitState[class.Name] == staticInitDone}
}

// bstatic is a static field: a plain one, read from its class value, or one
// whose accessor has a body.
//
// What the interpreter's answer depends on, and what becomes of it here:
//
//   - the classes, the schema, the class and method that read: they are the key
//     of the bound body, see bunitKey;
//   - a local of the same name: known when the body is bound;
//   - a field of this that hides the name or the class before the dot. This is
//     the object's class, not the class of the source, so a place keeps the
//     classes it has asked for, see bstatics;
//   - a field params of this: a map in it answers for plain names first. A class
//     that has one is not learned;
//   - static code of the class that has to run first: asked at every use;
//   - a class value this VM still shares with others: asked at every use;
//   - the view of an object in the field: the interpreter can leave the view of
//     a variable there that the object was changed through. Here it is that of
//     the declaration, which decides about overloads.
type bstatic struct {
	class      string   // that read it
	byThis     bool     // an object's fields could hide the name
	parts      []string // as written
	owner, key string
	name       string
	temp       int
	getter     bool
	typ        string
	kind       bkind
}

// bstatics keeps the static field a name stands for, and the classes of this
// it stands for it in.
type bstatics struct {
	kept    atomic.Pointer[bstatic]
	classes atomic.Pointer[[]string]
}

const boundStaticClasses = 32

func (k *bstatics) at(f *bframe) *bstatic {
	s := k.kept.Load()
	if s == nil || !s.byThis {
		return s
	}
	if classes := k.classes.Load(); classes != nil {
		for _, class := range *classes {
			if class == f.this.Type {
				return s
			}
		}
	}
	return nil
}

func (k *bstatics) add(f *bframe, s *bstatic) {
	if !k.kept.CompareAndSwap(nil, s) {
		if old := k.kept.Load(); old.owner != s.owner || old.name != s.name || old.byThis != s.byThis {
			return
		}
	}
	if !s.byThis {
		return
	}
	old := k.classes.Load()
	var classes []string
	if old != nil {
		classes = *old
	}
	if len(classes) < boundStaticClasses && !slices.Contains(classes, f.this.Type) {
		next := append(slices.Clone(classes), f.this.Type)
		k.classes.CompareAndSwap(old, &next)
	}
}

func (s *bstatic) read(f *bframe) *Value {
	vm := f.vm
	class, ok := vm.lookupClassRaw(s.owner)
	if !ok || class.lazy != nil || !vm.classReady(s.owner) {
		return nil
	}
	field, ok := class.StaticFields[s.key]
	if !ok || field.Value.Kind == "" {
		return nil
	}
	if vm.sharedStaticClasses && !vm.ownedStaticClasses[s.owner] && staticFieldValueMayMutate(field) {
		return nil
	}
	if boundStatsNames && field.Value.Kind == ValueNull {
		f.bridged("null static " + s.owner + "." + s.key)
	}
	hold := &f.t[s.temp]
	*hold = field.Value
	s.view(hold)
	return hold
}

// view gives an object read from the field the type of the declaration, also
// when the interpreter has read it. See bstatic.
func (s *bstatic) view(v *Value) {
	if v.classInstance && s.typ != "" {
		v.Static = s.typ
	}
}

// stored returns what a write leaves in a plain static field. It reports false
// when the interpreter has to do it.
func (s *bstatic) stored(f *bframe, v *Value) (class Class, field Field, value Value, ok bool) {
	vm := f.vm
	class, ok = vm.lookupClassRaw(s.owner)
	if !ok || class.lazy != nil || !vm.classReady(s.owner) {
		return Class{}, Field{}, Value{}, false
	}
	field, ok = class.StaticFields[s.key]
	if !ok || field.Setter != nil || field.Getter != nil || methodHasModifier(field.Modifiers, "final") {
		return Class{}, Field{}, Value{}, false
	}
	field.StorageName = s.key
	value = plainNull(*v)
	if !f.unchanged(s.kind, s.typ, &value) {
		coerced, err := vm.coerceAssignable(s.typ, value)
		if err != nil {
			return Class{}, Field{}, Value{}, false
		}
		value = coerced
	}
	return class, field, value, true
}

func (s *bstatic) write(f *bframe, v *Value) bool {
	class, field, value, ok := s.stored(f, v)
	if ok {
		f.vm.writeStaticFieldAfterInsertion(s.owner, s.name, class, field, value, nil)
	}
	return ok
}

// verifyStored compares what the interpreter's write has left with want.
func (s *bstatic) verifyStored(f *bframe, v, want *Value, err error) {
	class, _ := f.vm.lookupClassRaw(s.owner)
	now := class.StaticFields[s.key].Value
	verifyWritten("write to "+s.owner+"."+s.name, v, want, &now, err)
}

// boundStatic binds Name of the current class or Class.Name.
func (vm *VM) boundStatic(class string, parts []string) *bstatic {
	var field Field
	var owner, name string
	var ok, byThis bool
	switch len(parts) {
	case 1:
		name = parts[0]
		entry, found := vm.lookupClass(class)
		if !found {
			return nil
		}
		if _, direct := vm.lookupFieldInMapWithOptions(entry.StaticFields, name, vm.currentMethod.Dependency); direct {
			field, owner, ok = vm.lookupStaticFieldForReceiver(runtimeClassName(entry), name, vm.currentMethod.Dependency)
			break
		}
		// An instance field comes before a static of a base class, and before one
		// of an outer class only if the class itself declares it.
		if this, has := vm.Globals["this"]; has && !vm.bindsToEnclosingStatic(name) {
			if this.Kind != ValueObject || !this.classInstance {
				return nil
			}
			if _, _, stored := objectFieldValue(this, name); stored {
				return nil
			}
			if _, _, declared := vm.lookupReceiverField(this.Type, name); declared || vm.paramsFieldAnswers(this.Type) {
				return nil
			}
			byThis = true
		}
		for _, context := range vm.lookupContextClasses() {
			if field, owner, ok = vm.lookupStaticFieldForReceiver(context, name, vm.currentMethod.Dependency); ok {
				break
			}
		}
	case 2:
		name = parts[1]
		if vm.hasRuntimeReceiver(parts[0]) {
			return nil
		}
		_, byThis = vm.Globals["this"]
		if _, builtin := builtinStaticField(parts[0], parts[1]); builtin {
			return nil
		}
		if _, enum := builtinEnumStaticValue(parts[0], parts[1]); enum {
			return nil
		}
		if vm.classMemberReferenceUsesExplicitNamespace(parts[0]+"."+parts[1], parts[0]) {
			return nil
		}
		entry, found := vm.lookupClass(parts[0])
		if !found || entry.PlatformType || len(entry.EnumValues) != 0 {
			return nil
		}
		field, owner, ok = vm.lookupStaticFieldForReceiver(parts[0], parts[1], false)
	}
	if !ok || field.Dependency {
		return nil
	}
	if vm.checkMemberAccess(owner, field.Access, owner+"."+name, field.Modifiers) != nil {
		return nil
	}
	if field.Getter != nil {
		if vm.isCurrentGetter(field.Getter) {
			return nil
		}
		return &bstatic{class: class, byThis: byThis, parts: parts, owner: owner, name: name, getter: true}
	}
	entry, found := vm.lookupClassRaw(owner)
	if !found || entry.lazy != nil || entry.PlatformType {
		return nil
	}
	// Two projects can declare a class of one name. The key is that of the field
	// that the code at hand means, not the first with the name.
	key := vm.staticFieldWritebackKey(owner, name, field)
	if stored, ok := entry.StaticFields[key]; !ok || !stored.Static {
		return nil
	}
	typ := vm.resolveTypeNameInClass(owner, field.Type)
	return &bstatic{class: class, byThis: byThis, parts: parts, owner: owner, key: key, name: name, typ: typ, kind: (&binder{vm: vm, class: owner}).kindOf(typ)}
}

func (c *binder) unary(e *ir.Expr) bexpr {
	if e.Left == nil {
		return c.bridgeExpr(e, "unary")
	}
	op := e.Operator
	left := c.expr(e.Left)
	x := bexpr{long: left.long}
	switch {
	case op == "-" && left.i != nil:
		in, long := left.i, left.long
		x.i = func(f *bframe) (int64, bool) {
			v, ok := in(f)
			if long {
				return -v, ok
			}
			return int64(int32(-v)), ok
		}
	case op == "~" && left.i != nil:
		in, long := left.i, left.long
		x.i = func(f *bframe) (int64, bool) {
			v, ok := in(f)
			if long {
				return ^v, ok
			}
			return int64(int32(^v)), ok
		}
	case op == "!" && left.b != nil:
		in := left.b
		x.b = func(f *bframe) (bool, bool) { v, ok := in(f); return !v, ok }
	}
	in := left.val
	x.val = x.lanesFirst(func(f *bframe, out *Value) error {
		if err := in(f, out); err != nil {
			return err
		}
		if handled, err := numericSlotUnary(op, *out); handled {
			*out = Null
			return err
		}
		v, err := evalUnary(op, *out)
		*out = v
		return err
	})
	return x
}

func isRefKind(v *Value) bool {
	switch v.Kind {
	case ValueObject, ValueList, ValueSet, ValueMap:
		return true
	}
	return false
}

func (c *binder) binary(e *ir.Expr) bexpr {
	if e.Left == nil || e.Right == nil {
		return c.bridgeExpr(e, "binary")
	}
	pair := literalJoin(e)
	op := e.Operator
	site := c.site()
	left := c.expr(e.Left)
	if op == "instanceof" {
		target, in := e.Right.Name, left.val
		return bexpr{val: func(f *bframe, out *Value) error {
			if err := in(f, out); err != nil {
				return err
			}
			if brokenDecimal(*out) {
				*out = Null
				return incrementPlatformFault(-1542390046)
			}
			v, err := f.vm.evalInstanceOfChecked(*out, target)
			*out = v
			return err
		}}
	}
	right := c.expr(e.Right)
	holds := op != "&&" && op != "||" && c.mayRunApex(e.Right)
	x := bexpr{}
	c.intOps(&x, op, left, right)
	c.boolOps(&x, op, left, right)
	c.nullOps(&x, op, e, left, right)
	c.stringOps(&x, op, left, right)
	concat, lval, rval := op == "+", left.val, right.val
	// An Integer that is null in the target of a compound assignment throws
	// before the value runs.
	compound := e.Value == compoundMark && e.Left.Kind == ir.ExprVariable && strings.Contains(e.Left.Name, ".")
	integer := e.Value == compoundMark && e.Left.Kind == ir.ExprCall && strings.EqualFold(c.declared(e.Left), "Integer")
	x.val = x.lanesFirst(func(f *bframe, out *Value) error {
		var l, r Value
		if err := lval(f, &l); err != nil {
			*out = Null
			return err
		}
		if op == "&&" || op == "||" {
			if l.Kind == ValueNull {
				*out = Null
				return newNullDereferenceError("Boolean operand")
			}
			if l.Kind == ValueBool && l.Bool == (op == "||") {
				*out = Value{Kind: ValueBool, Bool: l.Bool}
				return nil
			}
		}
		if l.Kind == ValueNull && (integer || compound && isNullInteger(l)) {
			*out = Null
			return newNullDereferenceError("compound assignment")
		}
		if err := f.operand(holds, l, rval, &r); err != nil {
			*out = Null
			return err
		}
		if concat {
			if done, err := f.concat(&l, &r, out); done {
				if pair && f.vm.heapMaySample {
					*out = sourceLiteral(*out)
				}
				return err
			}
		}
		vm := f.vm
		if isRefKind(&l) || isRefKind(&r) {
			f.flushExact(site.scope)
			v, err := vm.evalBinary(op, l, r, f.result)
			f.load(site)
			*out = v
			f.vm.stampExpression(out, err)
			return err
		}
		v, err := vm.evalBinary(op, l, r, f.result)
		*out = v
		return err
	})
	return x
}

// mayRunApex reports an expression that can run Apex code while it is
// evaluated, including an implicit toString during concatenation.
func (c *binder) mayRunApex(e *ir.Expr) bool {
	return mayRunApex(e, c.peek, c.plainOperand)
}

func (vm *VM) mayRunApex(e *ir.Expr) bool {
	return mayRunApex(e, vm.isLocal, func(part *ir.Expr) bool {
		return vm.plainOperandType(vm.codeClass(), vm.declaredType(part, runningLocals{vm}))
	})
}

func mayRunApex(e *ir.Expr, local func(string) bool, plainOperand func(*ir.Expr) bool) bool {
	switch e.Kind {
	case ir.ExprLiteral:
		return false
	case ir.ExprVariable:
		return !strings.EqualFold(e.Name, "this") && !local(e.Name)
	case ir.ExprUnary:
		return e.Left != nil && mayRunApex(e.Left, local, plainOperand)
	case ir.ExprBinary:
		if e.Left == nil || e.Right == nil || mayRunApex(e.Left, local, plainOperand) || mayRunApex(e.Right, local, plainOperand) {
			return true
		}
		return e.Operator == "+" && (!plainOperand(e.Left) || !plainOperand(e.Right))
	}
	return true
}

// operand evaluates the right operand. Code it calls can read the heap while
// the left operand is still held.
func (f *bframe) operand(holds bool, left Value, right bval, out *Value) error {
	if holds {
		if bytes := f.vm.savedHelperOperandBytes(left); bytes != 0 {
			vm := f.vm
			vm.heapSampleOperandBytes += bytes
			defer func() { vm.heapSampleOperandBytes -= bytes }()
		}
	}
	return right(f, out)
}

// concat joins two plain texts, or a plain text and an Integer.
func (f *bframe) concat(l, r, out *Value) (bool, error) {
	if l.Kind != ValueString && r.Kind != ValueString {
		return false, nil
	}
	left, ok := concatText(l)
	if !ok {
		return false, nil
	}
	right, ok := concatText(r)
	if !ok {
		return false, nil
	}
	value, err := concatApexStrings(left, right)
	if err == nil && left != "" && right != "" {
		vm := f.vm
		if vm.limitMode == LimitModeStrict && vm.limitCaps.nativeDefaults && !(vm.hb.pending && vm.hb.estimate+len(value.Text) <= min(anonymousHeapThreshold, vm.heapEnforcementThreshold())) {
			f.flushExact(f.scope)
			err = vm.checkHeapStringAllocation(len(value.Text))
			f.pend = f.pend && vm.hb.pending
		}
	}
	*out = value
	return true, err
}

func concatText(v *Value) (string, bool) {
	switch v.Kind {
	case ValueString:
		if plainString(v) {
			return v.Text, true
		}
	case ValueInt:
		if v.numericOrigin == 0 {
			return strconv.FormatInt(v.Int, 10), true
		}
	}
	return "", false
}

func (c *binder) intOps(x *bexpr, op string, left, right bexpr) {
	l, r := left.i, right.i
	if l == nil || r == nil {
		return
	}
	long := left.long || right.long
	pair := func(fn func(a, b int64) int64) bint {
		if long {
			return func(f *bframe) (int64, bool) {
				a, ok := l(f)
				if !ok {
					return 0, false
				}
				b, ok := r(f)
				if !ok {
					return 0, false
				}
				return fn(a, b), true
			}
		}
		return func(f *bframe) (int64, bool) {
			a, ok := l(f)
			if !ok {
				return 0, false
			}
			b, ok := r(f)
			if !ok {
				return 0, false
			}
			return int64(int32(fn(a, b))), true
		}
	}
	compare := func(fn func(a, b int64) bool) bbool {
		return func(f *bframe) (bool, bool) {
			a, ok := l(f)
			if !ok {
				return false, false
			}
			b, ok := r(f)
			if !ok {
				return false, false
			}
			return fn(a, b), true
		}
	}
	switch op {
	case "+":
		x.i = pair(func(a, b int64) int64 { return a + b })
	case "-":
		x.i = pair(func(a, b int64) int64 { return a - b })
	case "*":
		x.i = pair(func(a, b int64) int64 { return a * b })
	case "&":
		x.i = pair(func(a, b int64) int64 { return a & b })
	case "|":
		x.i = pair(func(a, b int64) int64 { return a | b })
	case "^":
		x.i = pair(func(a, b int64) int64 { return a ^ b })
	case "/", "%":
		mod := op == "%"
		x.i = func(f *bframe) (int64, bool) {
			a, ok := l(f)
			if !ok {
				return 0, false
			}
			b, ok := r(f)
			if !ok || b == 0 || b == -1 && a == math.MinInt64 {
				return 0, false
			}
			v := a / b
			if mod {
				v = a % b
			}
			if !long {
				v = int64(int32(v))
			}
			return v, true
		}
	case "<<", ">>", ">>>":
		wide := left.long
		mask := int64(31)
		if wide {
			mask = 63
		}
		x.i = func(f *bframe) (int64, bool) {
			a, ok := l(f)
			if !ok {
				return 0, false
			}
			b, ok := r(f)
			if !ok {
				return 0, false
			}
			shift := uint(b & mask)
			var v int64
			switch op {
			case "<<":
				v = a << shift
			case ">>":
				v = a >> shift
			default:
				if wide {
					v = int64(uint64(a) >> shift)
				} else {
					v = int64(uint32(a) >> shift)
				}
			}
			if !wide {
				v = int64(int32(v))
			}
			return v, true
		}
		x.long = wide
		return
	case "<":
		x.b = compare(func(a, b int64) bool { return a < b })
	case "<=":
		x.b = compare(func(a, b int64) bool { return a <= b })
	case ">":
		x.b = compare(func(a, b int64) bool { return a > b })
	case ">=":
		x.b = compare(func(a, b int64) bool { return a >= b })
	case "==":
		x.b = compare(func(a, b int64) bool { return a == b })
	case "!=":
		x.b = compare(func(a, b int64) bool { return a != b })
	}
	x.long = long
}

func (c *binder) boolOps(x *bexpr, op string, left, right bexpr) {
	l, r := left.b, right.b
	if l == nil || r == nil {
		return
	}
	switch op {
	case "&&":
		x.b = func(f *bframe) (bool, bool) {
			a, ok := l(f)
			if !ok || !a {
				return false, ok
			}
			return r(f)
		}
	case "||":
		x.b = func(f *bframe) (bool, bool) {
			a, ok := l(f)
			if !ok || a {
				return a, ok
			}
			return r(f)
		}
	case "==", "!=":
		same := op == "=="
		x.b = func(f *bframe) (bool, bool) {
			a, ok := l(f)
			if !ok {
				return false, false
			}
			b, ok := r(f)
			return (a == b) == same, ok
		}
	}
}

// nullOps compares a readable value with the null literal.
func (c *binder) nullOps(x *bexpr, op string, e *ir.Expr, left, right bexpr) {
	if op != "==" && op != "!=" || x.b != nil {
		return
	}
	null := func(e *ir.Expr) bool { return e.Kind == ir.ExprLiteral && strings.EqualFold(e.Value, "null") }
	var ref bref
	switch {
	case null(e.Right):
		ref = left.ref
	case null(e.Left):
		ref = right.ref
	}
	if ref == nil {
		return
	}
	want := op == "=="
	x.b = func(f *bframe) (bool, bool) {
		v := ref(f)
		if v == nil {
			return false, false
		}
		switch v.Kind {
		case ValueNull:
			if isImplicitCurrentPageNull(*v) {
				return false, false
			}
			return want, true
		case ValueInt, ValueBool, ValueList, ValueSet, ValueDecimal:
			return !want, true
		case ValueString:
			return !want, v.numericOrigin == 0
		case ValueObject:
			return !want, v.classInstance
		case ValueMap:
			return !want, v.mapKeySetSource == nil
		}
		return false, false
	}
}

func (c *binder) stringOps(x *bexpr, op string, left, right bexpr) {
	l, r := left.s, right.s
	if l == nil || r == nil || op != "==" && op != "!=" {
		return
	}
	want := op == "=="
	x.b = func(f *bframe) (bool, bool) {
		a, ok := l(f)
		if !ok {
			return false, false
		}
		b, ok := r(f)
		if !ok {
			return false, false
		}
		return f.vm.apexStringEqualFold(a, b) == want, true
	}
}

// test binds a condition.
func (c *binder) test(e *ir.Expr, context string) (test func(*bframe) (bool, error), pure bool) {
	x := c.expr(e)
	quick, in := x.b, x.val
	return func(f *bframe) (bool, error) {
		if quick != nil {
			if v, ok := quick(f); ok {
				return v, nil
			}
		}
		var v Value
		if err := in(f, &v); err != nil {
			return false, err
		}
		return apexConditionBool(v, context)
	}, quick != nil
}

func foldKey(name string) string { return strings.ToLower(name) }
