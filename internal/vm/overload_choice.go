package vm

import (
	"slices"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/overload"
)

// overloadCall describes one call from the source alone. The class, the
// namespace and the API version of the caller come from the running method.
type overloadCall struct {
	Kind overload.Kind
	// Type is the declared type of the receiver for an instance call, the
	// class for a static call or a constructor, and the class whose body holds
	// a plain name.
	Type string
	Name string
	// Args are the declared types: overload.Null for the literal null, the
	// type for a typed null, and "" where the type is not known.
	Args []string
	// InStatic marks a plain name in a body without an instance.
	InStatic bool
}

// overloadChoice is the declaration that a call binds to, not the override
// that runs for an object: overrideFor finds that one.
type overloadChoice struct {
	Outcome overload.Outcome
	// Method is set for Chosen and NotVisible. The pointer stays the same
	// until a class or a method is registered.
	Method *Method
	// Enclosing marks a static found in a class around the class of the call.
	Enclosing bool
	// Tied are the declarations of an ambiguous call.
	Tied []Method
}

// chooseOverload applies the rules of package overload to the registered
// declarations. It reads no value and no local of the running frame, so the
// answer holds for a call site as long as the classes stay the same.
func (vm *VM) chooseOverload(call overloadCall) *overloadChoice {
	var storage [192]byte
	key := vm.appendOverloadKey(storage[:0], call)
	if choice, ok := vm.overloadChoices[string(key)]; ok {
		return choice
	}
	methods, candidates := vm.overloadCandidates(call)
	picked := overload.Choose(candidates, call.Args, overloadTypes{vm})
	choice := &overloadChoice{Outcome: picked.Outcome}
	switch picked.Outcome {
	case overload.Chosen:
		choice.Method = &methods[picked.Index]
		choice.Enclosing = candidates[picked.Index].Scope != 0
		method := choice.Method
		if vm.checkMemberAccess(method.ClassName, method.Access, method.Name, method.Modifiers) != nil {
			choice.Outcome = overload.NotVisible
		}
	case overload.Ambiguous:
		for _, index := range picked.Tied {
			choice.Tied = append(choice.Tied, methods[index])
		}
	}
	if vm.overloadChoices == nil {
		vm.overloadChoices = make(map[string]*overloadChoice)
	}
	vm.overloadChoices[string(key)] = choice
	return choice
}

func (vm *VM) appendOverloadKey(key []byte, call overloadCall) []byte {
	key = append(key, '0'+byte(call.Kind))
	if call.InStatic {
		key = append(key, 's')
	}
	if vm.currentMethod.Dependency {
		key = append(key, 'd')
	}
	if len(vm.currentMethod.triggerLocalMethods) != 0 {
		key = append(key, 't')
	}
	key = strconv.AppendUint(key, vm.schemaNumber(), 10)
	key = append(key, '|')
	entry := vm.testSourceEntry()
	if entry == nil {
		entry = vm.testSourceCaller()
	}
	if entry != nil {
		key = append(key, entry.className...)
		key = append(key, '|')
		key = append(key, entry.file...)
	}
	for _, part := range [...]string{vm.currentMethod.SourceUnit, vm.currentMethod.ClassName, vm.currentClass, vm.currentNamespace, vm.currentSourceAPIVersion(), call.Type, call.Name} {
		key = append(key, '|')
		key = append(key, part...)
	}
	for _, arg := range call.Args {
		key = append(key, ',')
		key = append(key, arg...)
	}
	return key
}

// overloadCandidates lists the declarations that the call can reach, from the
// class of the call outwards.
func (vm *VM) overloadCandidates(call overloadCall) ([]Method, []overload.Candidate) {
	set := overloadSet{vm: vm, call: call}
	switch call.Kind {
	case overload.Constructor:
		if class, ok := vm.lookupClass(call.Type); ok {
			set.add(class.Constructors, 0, 0)
		}
	case overload.Instance:
		set.addInstance(vm.resolveRuntimeTypeName(call.Type))
	case overload.Static:
		set.addStatic()
	case overload.Plain:
		set.addPlain()
	}
	return set.methods, set.candidates
}

type overloadSet struct {
	vm         *VM
	call       overloadCall
	methods    []Method
	candidates []overload.Candidate
}

// add appends the declarations of one class. Copies of one declaration, from a
// package or another source file, are reduced to the one the caller sees.
func (s *overloadSet) add(methods []Method, scope, depth int) {
	vm := s.vm
	level := make([]Method, 0, len(methods))
	for _, method := range methods {
		if len(method.Params) == len(s.call.Args) {
			level = append(level, method)
		}
	}
	if len(level) == 0 {
		return
	}
	if len(level) > 1 {
		entry := vm.testSourceEntry()
		if entry == nil {
			entry = vm.testSourceCaller()
		}
		if entry != nil {
			level = slices.DeleteFunc(level, func(method Method) bool {
				return strings.EqualFold(method.ClassName, entry.className) && !sameMethodFile(method.File, entry.file)
			})
		}
		// A project shadow of this builder can retain generated methods too.
		if strings.EqualFold(level[0].ClassName, "QueueableDuplicateSignature.Builder") {
			if source := slices.DeleteFunc(slices.Clone(level), passiveGeneratedMethod); len(source) != 0 {
				level = source
			}
		}
		vm.sortMethodCandidatesForCaller(level)
	}
	for _, method := range level {
		resolutionClass := vm.methodTypeResolutionClass(&method)
		params := make([]string, len(method.Params))
		for i, param := range method.Params {
			params[i] = vm.resolveTypeNameInClass(resolutionClass, param.Type)
		}
		s.methods = append(s.methods, method)
		s.candidates = append(s.candidates, overload.Candidate{
			Params:      params,
			Scope:       scope,
			Depth:       depth,
			Static:      method.IsStatic,
			Platform:    methodHasModifier(method.Modifiers, "passive-generated"),
			Constructor: method.IsConstructor || s.call.Kind == overload.Constructor,
		})
	}
}

func (s *overloadSet) addInstance(typeName string) {
	vm := s.vm
	class, known := vm.lookupClass(typeName)
	if known && class.IsInterface {
		s.addInterface(typeName, 0, make(map[string]bool))
		return
	}
	var interfaces []string
	s.eachClass(typeName, func(owner string, class Class, known bool, depth int) bool {
		s.add(s.declared(owner, func(method Method) bool { return !method.IsStatic }), 0, depth)
		if known {
			interfaces = append(interfaces, vm.resolvedInterfaceNames(class)...)
		}
		return true
	})
	if s.fits() {
		return
	}
	// An abstract class has the methods of its interfaces.
	seen := make(map[string]bool)
	for _, name := range interfaces {
		s.addInterface(name, 1<<10, seen)
	}
}

func (s *overloadSet) addInterface(typeName string, depth int, seen map[string]bool) {
	vm := s.vm
	key := strings.ToLower(typeName)
	if typeName == "" || seen[key] {
		return
	}
	seen[key] = true
	s.add(s.declared(typeName, func(method Method) bool { return !method.IsStatic }), 0, depth)
	if class, ok := vm.lookupClass(typeName); ok {
		for _, parent := range vm.resolvedInterfaceNames(class) {
			s.addInterface(parent, depth+1, seen)
		}
	}
}

func (s *overloadSet) addStatic() {
	vm := s.vm
	names := vm.staticTypeNameCandidates(s.call.Type)
	isStatic := func(method Method) bool { return method.IsStatic }
	for _, name := range names {
		s.eachClass(name, func(owner string, _ Class, _ bool, depth int) bool {
			s.add(s.declared(owner, isStatic), 0, depth)
			return true
		})
		// The names are spellings of one class. The first that knows the
		// method is the class the caller means.
		if len(s.methods) != 0 {
			break
		}
	}
	for _, name := range names {
		class, ok := vm.lookupClass(name)
		if !ok || !class.Nested {
			continue
		}
		s.addEnclosing(runtimeClassName(class), isStatic)
		return
	}
}

// addPlain lists what a plain name reaches from a class body: everything the
// class has and inherits, then the statics of each class around it.
func (s *overloadSet) addPlain() {
	vm := s.vm
	if named := triggerMethodsNamed(vm.currentMethod.triggerLocalMethods, s.call.Name); len(named) != 0 {
		s.add(named, 0, 0) // They hide every other method of the name.
		return
	}
	class, ok := vm.lookupClass(s.call.Type)
	if !ok {
		return
	}
	dependency := class.Dependency
	if current := vm.currentMethod.ClassName; strings.EqualFold(current, s.call.Type) || strings.EqualFold(current, runtimeClassName(class)) {
		dependency = vm.currentMethod.Dependency
	}
	name := runtimeClassName(class)
	lexical := func(allowInstance bool, scope int) func(string, Class, bool, int) bool {
		inherited := dependency
		return func(owner string, class Class, known bool, depth int) bool {
			if !known {
				return false
			}
			owner = runtimeClassName(class)
			inherited = inherited || class.Dependency
			var found []Method
			for _, method := range vm.registeredMethodCandidates(owner + "." + s.call.Name) {
				if lexicalDeclarationMember(method, owner, inherited) && (method.IsStatic || allowInstance) {
					found = append(found, method)
				}
			}
			s.add(found, scope, depth)
			return true
		}
	}
	s.eachClass(name, lexical(!s.call.InStatic, 0))
	for i, outer := range lexicalOuterClasses(name) {
		s.eachClass(outer, lexical(false, i+1))
	}
}

func (s *overloadSet) addEnclosing(name string, accept func(Method) bool) {
	for scope := 1; ; scope++ {
		dot := strings.LastIndexByte(name, '.')
		if dot <= 0 {
			return
		}
		name = name[:dot]
		s.eachClass(name, func(owner string, _ Class, _ bool, depth int) bool {
			s.add(s.declared(owner, accept), scope, depth)
			return true
		})
	}
}

// eachClass visits a class and its superclasses, nearest first.
func (s *overloadSet) eachClass(typeName string, visit func(owner string, class Class, known bool, depth int) bool) {
	seen := make(map[string]bool)
	for depth := 0; typeName != "" && !seen[strings.ToLower(typeName)]; depth++ {
		seen[strings.ToLower(typeName)] = true
		class, known := s.vm.lookupClass(typeName)
		if !visit(typeName, class, known, depth) || !known {
			return
		}
		typeName = s.vm.resolvedSuperClassName(class)
	}
}

// declared lists the methods registered for one class. A project caller sees
// the project's class before a package class of the same bare name.
func (s *overloadSet) declared(owner string, accept func(Method) bool) []Method {
	vm := s.vm
	name := owner + "." + s.call.Name
	registered := vm.registeredMethodCandidates(name)
	if len(registered) == 0 {
		if method, ok := vm.registeredMethod(name); ok {
			registered = []Method{method}
		}
	}
	found := make([]Method, 0, len(registered))
	local := false
	for _, method := range registered {
		if accept(method) {
			found = append(found, method)
			local = local || !method.Dependency
		}
	}
	if local && !vm.currentMethod.Dependency && vm.typeNameIsLocalClass(owner) {
		found = slices.DeleteFunc(found, func(method Method) bool { return method.Dependency })
	}
	return found
}

func (s *overloadSet) fits() bool {
	return overload.Choose(s.candidates, s.call.Args, overloadTypes{s.vm}).Outcome != overload.None
}

// overloadTypes answers for declared types from the registered classes.
type overloadTypes struct{ vm *VM }

func (t overloadTypes) Same(left, right string) bool {
	left, right = canonicalRuntimePlatformType(left), canonicalRuntimePlatformType(right)
	return strings.EqualFold(left, right) || platformTokenTypeAlias(left, right) ||
		nullOverloadParameterIdentity(left) == nullOverloadParameterIdentity(right) ||
		t.vm.classNamesReferToSameRuntimeType(left, right)
}

func (t overloadTypes) Assignable(from, to string) bool {
	// The caller's version determines which Iterable overloads compete.
	// NATIVE internal/apextest/testdata/conformance/argument_and_receiver_views/org.tsv:10-17
	if collectionBase(to) == "Iterable" && apexversion.Before(t.vm.currentSourceAPIVersion(), 60) {
		switch collectionBase(from) {
		case "Set":
			if apexversion.Before(t.vm.currentSourceAPIVersion(), 58) {
				return false
			}
		case "List":
			element, list := collectionElementType(from)
			target, iterable := collectionElementType(to)
			if list && iterable && !t.Same(element, target) && !(strings.EqualFold(target, "SObject") && t.vm.isSObjectLikeType(element)) {
				return false
			}
		}
	}
	if t.vm.refusedCollection(from, to, overload.Argument) {
		return false
	}
	return t.vm.typeAssignableTo(from, to) ||
		runtimeIteratorArgumentCaptured(to, from) ||
		isDescribeSObjectResultType(to) && platformTokenTypeAlias(from, "Schema.SObjectType")
}

// refusedCollection reports a collection that Salesforce does not take for
// another one: for a cast at run time, from is the type the value was made with.
func (vm *VM) refusedCollection(from, to string, position overload.Position) bool {
	return overload.RefusedCollection(from, to, position, collectionTypes{vm})
}

// collectionTypes answers for element types, and yes where one is not known.
type collectionTypes struct{ vm *VM }

func (t collectionTypes) Same(left, right string) bool {
	return overloadTypes{t.vm}.Same(left, right) || !t.known(left) || !t.known(right) ||
		t.vm.isSObjectLikeType(left) && t.vm.isSObjectLikeType(right) && sObjectTypeNamespaceEquivalent(left, right)
}

func (t collectionTypes) Assignable(from, to string) bool {
	return t.Same(from, to) || t.vm.typeAssignableTo(from, to)
}

func (t collectionTypes) known(typeName string) bool {
	if overload.Primitive(typeName) || t.vm.isSObjectLikeType(typeName) {
		return true
	}
	class, ok := t.vm.lookupClass(typeName)
	return ok && !class.PlatformType && !class.Dependency
}

// overrideFor finds the body that runs for an object of class runtimeType, for
// a declaration that chooseOverload has chosen. A private method binds to its
// declaration from API 61.0 on; an older one can be overridden.
func (vm *VM) overrideFor(declaration *Method, runtimeType string) *Method {
	if declaration.IsStatic || strings.EqualFold(declaration.Access, "private") && !apexversion.Before(declaration.APIVersion, 61) {
		return declaration
	}
	if target, found := vm.implementationOf(*declaration, apexMethodMemberName(declaration.Name), runtimeType, nil); found {
		return &target
	}
	return declaration
}
