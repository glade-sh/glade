package vm

import (
	"fmt"
	"strings"
)

// typeScope holds the answers to questions about types that are the same for
// every method of a calling class: which type fits which, what a class name or
// a dotted path means, which class another one extends. They depend on the
// class registry, the org's schema and the fields of typeScopeKey, and are
// dropped with the type contexts when one of the first two changes. A method
// name decides about access only, which typeContext keeps.
type typeScope struct {
	relations  map[typeRelation]int
	classNames map[string]keptName
	members    map[memberQuestion]memberAnswer
	supers     map[superOf]string
	sObjects   map[string]bool
	sharing    map[string]nameAnswer
	// holders names the class a field was found in, "" for a missing one.
	holders map[fieldHolderQuestion]string
	// runtimeNames maps a class name to its runtime name, "" for no class.
	runtimeNames map[string]string
	surfaces     map[lexicalQuestion]*lexicalSurface
	slots        map[fieldSlot]string
}

// typeScopeKey is what a type question reads from the calling context.
type typeScopeKey struct {
	class, methodClass                       string
	callerNamespace, namespace, contextSpace string
	api                                      string
	dependency, trigger, bound               bool
}

type relationKind uint8

const (
	relationAssignable relationKind = iota
	relationMatches
	relationDistance
	relationSubclass
)

type typeRelation struct {
	kind     relationKind
	from, to string
}

type nameAnswer struct {
	name string
	ok   bool
}

type memberAnswer struct{ class, member keptName }

type superOf struct{ namespace, name, super string }

// fieldSlot asks for the key a plain instance field of owner has in an object
// of the receiver's type.
type fieldSlot struct{ receiverType, owner, name string }

type fieldHolderQuestion struct {
	typeName, field          string
	static, preferDependency bool
}

// remember keeps a fresh answer, unless finding it changed the registry or the
// schema. An answer that was known already is compared with the fresh one.
func remember[K, V comparable](vm *VM, ctx *typeContext, answers *map[K]V, key K, fresh V) V {
	if held, known := (*answers)[key]; known {
		if typeContextVerify && held != fresh {
			panic(verificationFault(fmt.Sprintf("type context: %+v was %+v, is %+v", key, held, fresh)))
		}
		return fresh
	}
	if vm.typeContextNow == ctx {
		// Apex can make up type names without end, through Type.forName.
		if *answers == nil || len(*answers) >= maxAccessMemoEntries {
			*answers = make(map[K]V)
		}
		(*answers)[key] = fresh
	}
	return fresh
}

func truth(ok bool) int {
	if ok {
		return 1
	}
	return 0
}

// currentCallerNamespace is the namespace the running code belongs to.
func (vm *VM) currentCallerNamespace() string {
	ctx := vm.typeContextHere()
	if ctx == nil {
		return vm.currentCallerNamespaceUncached()
	}
	if typeContextVerify {
		if again := vm.currentCallerNamespaceUncached(); again != ctx.callerNamespace {
			panic(verificationFault("type context: caller namespace was " + ctx.callerNamespace + ", is " + again))
		}
	}
	return ctx.callerNamespace
}

func (vm *VM) typeAssignableTo(from, to string) bool {
	ctx := vm.typeContextHere()
	if ctx == nil {
		return vm.typeAssignableToUncached(from, to)
	}
	key := typeRelation{relationAssignable, from, to}
	if held, ok := ctx.scope.relations[key]; ok && !typeContextVerify {
		return held != 0
	}
	return remember(vm, ctx, &ctx.scope.relations, key, truth(vm.typeAssignableToUncached(from, to))) != 0
}

// typeMatches reports a type that is target, extends or implements it. seen
// holds the types of the chain that led here; the first question has none.
func (vm *VM) typeMatches(typeName, target string, seen map[string]bool) bool {
	ctx := vm.typeContextHere()
	if ctx == nil || len(seen) != 0 {
		return vm.typeMatchesUncached(typeName, target, seen)
	}
	key := typeRelation{relationMatches, typeName, target}
	if held, ok := ctx.scope.relations[key]; ok && !typeContextVerify {
		return held != 0
	}
	return remember(vm, ctx, &ctx.scope.relations, key, truth(vm.typeMatchesUncached(typeName, target, seen))) != 0
}

// typeDistance counts the steps from typeName up to target. seen is that of
// typeMatches.
func (vm *VM) typeDistance(typeName, target string, seen map[string]bool) (int, bool) {
	ctx := vm.typeContextHere()
	if ctx == nil || len(seen) != 0 {
		return vm.typeDistanceUncached(typeName, target, seen)
	}
	key := typeRelation{relationDistance, typeName, target}
	held, ok := ctx.scope.relations[key]
	if !ok || typeContextVerify {
		steps, found := vm.typeDistanceUncached(typeName, target, seen)
		if !found {
			steps = -1
		}
		held = remember(vm, ctx, &ctx.scope.relations, key, steps)
	}
	if held < 0 {
		return 0, false
	}
	return held, true
}

func (vm *VM) isSubclass(child, parent string) bool {
	ctx := vm.typeContextHere()
	if ctx == nil {
		return vm.isSubclassUncached(child, parent)
	}
	key := typeRelation{relationSubclass, child, parent}
	if held, ok := ctx.scope.relations[key]; ok && !typeContextVerify {
		return held != 0
	}
	return remember(vm, ctx, &ctx.scope.relations, key, truth(vm.isSubclassUncached(child, parent))) != 0
}

func (vm *VM) resolveClassName(typeName string) (string, bool) {
	ctx := vm.typeContextHere()
	if ctx == nil || buildsSchemaName(typeName) {
		name, _, ok := vm.resolveClassNameWithNestedScope(typeName, true)
		return name, ok
	}
	held, known := ctx.scope.classNames[typeName]
	if known && !typeContextVerify {
		return held.of(typeName), held.ok
	}
	name, itself, ok := vm.resolveClassNameWithNestedScope(typeName, true)
	if known {
		held.checkBytes(typeName, name)
	}
	remember(vm, ctx, &ctx.scope.classNames, typeName, itselfOr(typeName, name, itself, ok))
	return name, ok
}

// buildsSchemaName reports a name whose record type is spelled anew for each
// question (explicitSchemaRecordType).
func buildsSchemaName(name string) bool {
	return hasPrefixFold(strings.TrimSpace(name), "Schema.")
}

type memberQuestion struct {
	name string
	call bool
}

func (vm *VM) splitClassMemberPath(name string, call bool) (string, string, bool) {
	ctx := vm.typeContextHere()
	if ctx == nil || call && strings.EqualFold(name, "EventBus.publish") || buildsSchemaName(name) {
		class, member, _, ok := vm.splitClassMemberPathUncached(name, call)
		return class, member, ok
	}
	key := memberQuestion{name, call}
	held, known := ctx.scope.members[key]
	if known && !typeContextVerify {
		return held.class.of(name), held.member.of(name), held.class.ok
	}
	class, member, itself, ok := vm.splitClassMemberPathUncached(name, call)
	if known {
		held.class.checkBytes(name, class)
		held.member.checkBytes(name, member)
	}
	answer := memberAnswer{keptName{text: class, ok: ok}, ownPart(name, len(name)-len(member), len(member))}
	if itself {
		answer.class = ownPart(name, 0, len(class))
	}
	remember(vm, ctx, &ctx.scope.members, key, answer)
	return class, member, ok
}

func (vm *VM) resolvedSuperClassName(class Class) string {
	if class.SuperClass == "" {
		return ""
	}
	ctx := vm.typeContextHere()
	if ctx == nil {
		return vm.resolveSuperClass(class, nil)
	}
	key := superOf{class.Namespace, class.Name, class.SuperClass}
	if held, ok := ctx.scope.supers[key]; ok && !typeContextVerify {
		return held
	}
	return remember(vm, ctx, &ctx.scope.supers, key, vm.resolveSuperClass(class, nil))
}

func (vm *VM) isSObjectLikeType(typeName string) bool {
	ctx := vm.typeContextHere()
	if ctx == nil {
		return vm.isSObjectLikeTypeUncached(typeName)
	}
	if held, ok := ctx.scope.sObjects[typeName]; ok && !typeContextVerify {
		return held
	}
	return remember(vm, ctx, &ctx.scope.sObjects, typeName, vm.isSObjectLikeTypeUncached(typeName))
}

// classSharingMode is the sharing keyword a class declares or inherits.
func (vm *VM) classSharingMode(className string) (string, bool) {
	ctx := vm.typeContextHere()
	if ctx == nil {
		return vm.classSharingModeUncached(className)
	}
	if held, ok := ctx.scope.sharing[className]; ok && !typeContextVerify {
		return held.name, held.ok
	}
	mode, ok := vm.classSharingModeUncached(className)
	answer := remember(vm, ctx, &ctx.scope.sharing, className, nameAnswer{mode, ok})
	return answer.name, answer.ok
}

// fieldHolder returns the class to start the search for a field at: the one
// that held it last time, or typeName itself. "" says no class has the field.
// A caller that finds the field, or knows it is missing, says so with
// rememberFieldHolder and the context returned here.
func (vm *VM) fieldHolder(question fieldHolderQuestion, typeName string) (string, *typeContext) {
	ctx := vm.typeContextHere()
	if ctx == nil {
		return typeName, nil
	}
	if held, ok := ctx.scope.holders[question]; ok && !typeContextVerify {
		return held, nil
	}
	return typeName, ctx
}

func (vm *VM) rememberFieldHolder(ctx *typeContext, question fieldHolderQuestion, holder string) {
	if ctx != nil {
		remember(vm, ctx, &ctx.scope.holders, question, holder)
	}
}

// staticInitSettled reports a class whose static initialization has nothing to
// say any more: it is running, it ran, or the name means no class. After any
// failure of static code the long way is taken, because each use of a failed
// class gets its error until Apex has seen it (static_failure.go).
func (vm *VM) staticInitSettled(className string) bool {
	ctx := vm.typeContextHere()
	if ctx == nil {
		return false
	}
	name, ok := ctx.scope.runtimeNames[className]
	if !ok || typeContextVerify {
		class, found := vm.lookupClass(className)
		name = ""
		if found {
			name = class.runtimeName()
		}
		remember(vm, ctx, &ctx.scope.runtimeNames, className, name)
	}
	if name == "" {
		return true
	}
	switch vm.staticInitState[name] {
	case staticInitDone:
		return len(vm.staticFailures) == 0
	case staticInitRunning:
		return true
	}
	return false
}
