package vm

import (
	"maps"
	"strings"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/overload"
)

// A bound site that constructs objects of a source class keeps what the
// interpreter found out for the first one: the class, the fields a new object
// starts with, and the constructors that run.
//
// What the interpreter's way depends on, and what becomes of it here:
//
//   - the class the name means, the classes, the schema, the code around the
//     site: they are the key of the bound body, see bunitKey;
//   - which constructor fits: of several, the declared types of the arguments
//     choose; where they do not, the class is not learned. With one constructor
//     for the number of arguments their kinds are in the key. A number that is
//     still held by its numeric slot is not looked up;
//   - static code of the class that has to run first: asked at every use;
//   - initial values: those the declaration gives as a value are kept. Values
//     that every object needs for itself refuse the class, and initializers
//     with code run every time;
//   - constructors of the base classes that no code calls by name: they follow
//     from the class and the constructor;
//   - what the interpreter does besides: the first object is made by it, and
//     learned only when it ran the same constructors on the same fields and put
//     no other marks on the object, see bmade.

type bnew struct {
	target btarget // the constructor for these argument types, noConstructor when the class declares none
	class  string
	// fields is a new object before the first Apex code runs on it. bodies
	// tells that an initializer has code, which decides the order of all of
	// them; the interpreter runs them then. later tells that the constructor
	// calls another one of its class, which initializes the object instead.
	fields map[string]Value
	bodies bool
	later  bool
	supers []*Method // constructors no Apex code calls by name, base class first
	above  []string  // the superclasses
	// params are the parameters of the constructor, their types resolved in the
	// class resolution.
	params     []bparam
	resolution string
}

// usable tells that a new object needs no static code of a superclass and that
// the constructor takes the arguments. That code runs in the middle of the
// initializers: the interpreter keeps the order. See also bframe.call.
func (n *bnew) usable(vm *VM, args []Value) bool {
	for _, name := range n.above {
		if !vm.classReady(name) {
			return false
		}
	}
	for i := range args {
		q := &n.params[i]
		if vm.boundFits(q.kind, q.typ, &args[i]) {
			continue
		}
		if !convertsUnseen(q.typ, &args[i]) || !n.target.declared && !vm.dispatchTakes(q.typ, &args[i]) {
			return false // The initializers run before the constructor converts it.
		}
		if _, err := vm.coerceMethodArgument(q.typ, vm.valueWithTypesResolvedInClass(n.resolution, args[i])); err != nil {
			return false
		}
	}
	return true
}

// meansOneClass reports that a name written after new means class whatever the
// arguments are. For a plain name the interpreter asks one class after the other
// for a constructor that takes them.
func (vm *VM) meansOneClass(written, class string) bool {
	if strings.Contains(written, ".") {
		return true
	}
	names := []string{vm.resolveTypeNameInCurrentExecutionContext(written)}
	if name, ok := vm.resolveCurrentNamespaceTopLevelClassName(written); ok {
		names = append(names, name)
	}
	if name, ok := vm.resolveTopLevelClassName(written); ok {
		names = append(names, name)
	}
	for _, name := range names {
		if other, ok := vm.lookupClass(name); ok && runtimeClassName(other) != class {
			return false
		}
	}
	return true
}

// noConstructor stands for the constructor of a class that declares none.
var noConstructor Method

type bnewSite struct {
	kept   bfew[bnew]
	misses atomic.Int32
	turns  atomic.Uint32
}

func (s *bnewSite) learned(args []Value) *bnew {
	for _, n := range s.kept.all() {
		if n.target.matches("", args) {
			return n
		}
	}
	return nil
}

func (s *bnewSite) checks() bool { return typeContextVerify && s.turns.Add(1)%2 == 1 }

// learn keeps the answer for made, which the interpreter has just constructed
// while w looked on.
func (s *bnewSite) learn(vm *VM, pool *bpool, w *bmade, made Value, args []Value, call *ir.Expr) {
	s.misses.Add(1)
	if made.Kind != ValueObject || !made.classInstance || !made.projectClass {
		s.misses.Store(boundCallMisses + 1)
		return
	}
	if _, written, _ := strings.Cut(call.Callee, ":"); !vm.meansOneClass(written, made.Type) {
		s.misses.Store(boundCallMisses + 1)
		return
	}
	n := vm.newConstruction(pool, made.Type, args, call)
	if n == nil {
		return
	}
	if !w.like(n, made) {
		s.misses.Store(boundCallMisses + 1)
		return
	}
	s.kept.add(n)
}

func (s *bnewSite) learns() bool { return s.misses.Load() <= boundCallMisses }

// object is a new object without its fields and its identity.
func (n *bnew) object() Value {
	return Value{Kind: ValueObject, Type: n.class, classInstance: true, projectClass: true}
}

// newConstruction finds out how the interpreter constructs an object of class,
// or returns nil when it would do more than the learned way does.
func (vm *VM) newConstruction(pool *bpool, name string, args []Value, call *ir.Expr) *bnew {
	class, ok := vm.lookupClass(name)
	if !ok || class.lazy != nil || class.PlatformType || class.Dependency || class.IsInterface || class.IsAbstract || len(class.EnumValues) != 0 ||
		runtimeClassName(class) != name || isExceptionType(name) || vm.isSObjectType(name) || platformVersionTypeName(name) ||
		!vm.classReady(name) {
		return nil
	}
	same := 0
	for i := range class.Constructors {
		if len(class.Constructors[i].Params) == len(args) {
			same++
		}
	}
	n := &bnew{class: name, bodies: len(class.InstanceInitializers) != 0}
	for super := class; ; {
		superName := vm.resolvedSuperClassName(super)
		if superName == "" {
			break
		}
		parent, ok := vm.lookupClass(superName)
		if !ok || parent.PlatformType || parent.Dependency {
			return nil
		}
		// An implicit subclass runs its parent's constructor inside the
		// initializer walk. A learned plan would run it a second time.
		if implicitInitializerOrder(super) && len(parent.Constructors) != 0 {
			return nil
		}
		super = parent
		n.bodies = n.bodies || len(super.InstanceInitializers) != 0
		if !vm.classReady(superName) {
			return nil // Its first use runs static code: the interpreter keeps the order.
		}
		n.above = append(n.above, superName)
	}
	var ctor Method
	var found bool
	if same > 1 {
		choice := vm.chooseOverload(overloadCall{Kind: overload.Constructor, Type: name, Args: vm.declaredArguments(call)})
		if choice.Outcome != overload.Chosen {
			return nil
		}
		ctor, found = *choice.Method, true
	} else {
		var ambiguous bool
		if ctor, found, ambiguous = vm.matchConstructor(class, args); ambiguous || !found && len(args) != 0 {
			return nil
		}
	}
	if found {
		if same := vm.sameSignatureConstructors(class, ctor, args); len(same) != 1 || ctor.Dependency || ctor.Unsupported != "" || !ctor.IsConstructor {
			return nil
		}
		ctor.ClassName = name
	}
	fresh := Value{Kind: ValueObject, Type: name, Fields: make(map[string]Value), Ref: newValueRef()}
	vm.initializeFields(&fresh, name)
	n.later = vm.laterInitializers(class, ctor) == "this"
	if !n.bodies && !n.later && vm.runInstanceInitializers(class, ctor, fresh, nil, false) != nil {
		return nil
	}
	for _, value := range fresh.Fields {
		if value.Ref != 0 || isRefKind(&value) {
			return nil // Every object needs a value of its own.
		}
	}
	n.fields = fresh.Fields
	supers, ok := vm.implicitSuperConstructors(class, ctor)
	if !ok {
		return nil
	}
	for i := range supers {
		n.supers = append(n.supers, pool.method(&supers[i]))
	}
	n.target = btarget{method: &noConstructor, declared: same > 1}
	if found {
		n.target.method = pool.method(&ctor)
	}
	if !n.target.takes(args) || len(ctor.Params) != len(args) {
		return nil
	}
	if len(args) != 0 {
		n.resolution = vm.methodTypeResolutionClass(&ctor)
	}
	kinds := binder{vm: vm, class: name}
	for _, param := range ctor.Params {
		typ := vm.resolveTypeNameInClass(n.resolution, param.Type)
		n.params = append(n.params, bparam{typ: typ, kind: kinds.kindOf(typ)})
	}
	return n
}

// implicitSuperConstructors lists the constructors callImplicitSuperConstructor
// runs, in its order.
func (vm *VM) implicitSuperConstructors(class Class, ctor Method) ([]Method, bool) {
	superName := vm.resolvedSuperClassName(class)
	if superName == "" || explicitConstructorChain(ctor) != "" {
		return nil, true
	}
	superClass, ok := vm.lookupClass(superName)
	if !ok {
		return nil, true
	}
	superCtor, found, ambiguous := vm.matchConstructor(superClass, nil)
	if ambiguous {
		return nil, false
	}
	if !found {
		return vm.implicitSuperConstructors(superClass, Method{})
	}
	before, ok := vm.implicitSuperConstructors(superClass, superCtor)
	return append(before, superCtor), ok
}

// constructLearned does what constructValueWithOptions does for such a class.
func (vm *VM) constructLearned(n *bnew, args []Value, result *Result) (Value, error) {
	if vm.heapAccount != nil || vm.limits.heapSampleCount != 0 && vm.heapWindow {
		defer vm.suspendHeapAccount()()
	}
	vm.markRootCollectionRefsEscaped(args...)
	if !vm.classReady(n.class) {
		if err := vm.ensureClassInitialized(n.class); err != nil {
			return Null, err
		}
	}
	object := n.object()
	object.Fields, object.Ref = maps.Clone(n.fields), newValueRef()
	if object.Fields == nil {
		object.Fields = make(map[string]Value)
	}
	vm.rememberLocalOnlyObject(object)
	if n.bodies && !n.later {
		class, _ := vm.lookupClass(n.class)
		legacy := vm.currentMethod.usesLegacyHierarchyOrgDefaults()
		if explicitConstructorChain(*n.target.method) == "this" {
			legacy = n.target.method.usesLegacyHierarchyOrgDefaults()
		}
		if err := vm.runInstanceInitializers(class, *n.target.method, object, result, legacy); err != nil {
			return Null, err
		}
	}
	if vm.heapMaySample && !n.target.method.IsConstructor && len(n.supers) != 0 {
		class, _ := vm.lookupClass(n.class)
		if size := vm.implicitSuperFrame(&class); size != 0 {
			vm.heapSampleFrames += size
			defer func() { vm.heapSampleFrames -= size }()
		}
	}
	for i := range n.supers {
		if _, err := vm.callMethodWithReceiver(*n.supers[i], object, nil, result); err != nil {
			return Null, err
		}
	}
	if vm.heapMaySample && !n.target.method.IsConstructor && len(n.supers) == 0 && vm.testExecutionEntry != nil {
		class, _ := vm.lookupClass(n.class)
		vm.noteImplicitConstruction(&class)
	}
	if n.target.method.IsConstructor {
		made, err := vm.callMethodWithReceiver(*n.target.method, object, args, result)
		if err != nil {
			return Null, err
		}
		if made.Kind == ValueObject {
			object = made
		}
	}
	vm.heapBoundConstructed(object)
	return object, nil
}
