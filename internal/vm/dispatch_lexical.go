package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/overload"
)

// An implicit receiver belongs to the enclosing declaration. Do not resolve
// that declaration as a bare type in the ambient namespace: a qualified type
// with the same simple name is a different class.
func (vm *VM) callLexicalMember(owner, member string, args []Value, result *Result) (Value, bool, error) {
	if owner == "" {
		return Null, false, nil
	}
	class, ok := vm.lookupClass(owner)
	if !ok {
		return Null, false, nil
	}
	// A local class and a dependency class can share one runtime name. The
	// executing declaration, not the name lookup, says which one encloses us.
	dependency := class.Dependency
	if current := vm.currentMethod.ClassName; strings.EqualFold(current, owner) || strings.EqualFold(current, class.runtimeName()) {
		dependency = vm.currentMethod.Dependency
	}
	owner = class.runtimeName()
	receiver := vm.Globals["this"]
	allowInstance := receiver.Kind == ValueObject
	var method Method
	var found, ambiguous bool
	if choice := vm.declaredChoice(overloadCall{Kind: overload.Plain, Type: owner, Name: member, InStatic: !allowInstance}, args); choice != nil {
		method, found = *choice.Method, true
	} else {
		method, found, ambiguous = vm.resolveLexicalMember(owner, member, args, allowInstance, dependency)
	}
	if !found && !ambiguous {
		for _, outer := range lexicalOuterClasses(owner) {
			method, found, ambiguous = vm.resolveLexicalMember(outer, member, args, false, dependency)
			if found || ambiguous {
				break
			}
		}
	}
	if ambiguous {
		return Null, true, vm.ambiguousOverloadError(member, args)
	}
	if !found {
		return Null, false, nil
	}
	if err := vm.checkMemberAccess(method.ClassName, method.Access, method.Name, method.Modifiers); err != nil {
		return Null, true, err
	}
	// Select the lexical surface first, then retain instance override dispatch.
	// Private methods bind to their declaration from API 61 onward; older
	// declarations allow overrides even without an explicit virtual modifier.
	if !method.IsStatic && (!strings.EqualFold(method.Access, "private") || apexversion.Before(method.APIVersion, 61)) {
		method = vm.resolveLexicalOverride(method, receiver.Type, member)
	}
	if err := vm.ensureClassInitialized(method.ClassName); err != nil {
		return Null, true, err
	}
	if vm.shouldEnqueueFuture(method) {
		value, err := vm.enqueueFuture(method, args, result)
		return value, true, err
	}
	if method.IsStatic {
		value, err := vm.callMethod(method, args, result)
		return value, true, err
	}
	value, err := vm.callMethodWithReceiver(method, receiver, args, result)
	return value, true, err
}

// Walk exact declaration owners, then their inherited members. Filtering the
// owner also excludes short aliases registered for a different namespace.
// A dependency class never extends a local class, so dependency provenance
// carries up the hierarchy; a local class may extend a dependency base.
func (vm *VM) resolveLexicalMember(owner, member string, args []Value, allowInstance, dependency bool) (Method, bool, bool) {
	var searched [8]string
	for seen := searched[:0]; owner != "" && !holdsFold(seen, owner); {
		seen = append(seen, owner)
		surface := vm.lexicalSurfaceOf(owner, member, dependency)
		if surface == nil {
			break
		}
		if target, ok, ambiguous := vm.matchMethodByArgs(surface.static, args); ok || ambiguous {
			return target, ok, ambiguous
		}
		if allowInstance {
			if target, ok, ambiguous := vm.matchMethodByArgs(surface.instance, args); ok || ambiguous {
				return target, ok, ambiguous
			}
		}
		owner, dependency = surface.super, surface.dependency
	}
	return Method{}, false, false
}

func holdsFold(names []string, name string) bool {
	for _, held := range names {
		if strings.EqualFold(held, name) {
			return true
		}
	}
	return false
}

// lexicalSurface is what a class itself declares under a member name: its
// methods as registered for exactly that owner and provenance.
type lexicalSurface struct {
	owner, super     string
	dependency       bool
	static, instance []Method
}

type lexicalQuestion struct {
	owner, member string
	dependency    bool
}

// lexicalSurfaceOf returns nil for a name that means no class. The lists are
// shared; callers must not write them.
func (vm *VM) lexicalSurfaceOf(owner, member string, dependency bool) *lexicalSurface {
	ctx := vm.typeContextHere()
	if ctx == nil {
		return vm.newLexicalSurface(owner, member, dependency)
	}
	question := lexicalQuestion{owner, member, dependency}
	held, known := ctx.scope.surfaces[question]
	if known && !typeContextVerify {
		return held
	}
	fresh := vm.newLexicalSurface(owner, member, dependency)
	if known && !held.same(fresh) {
		panic(verificationFault("type context: " + owner + "." + member + " has other methods than before"))
	}
	if vm.typeContextNow == ctx {
		if ctx.scope.surfaces == nil || len(ctx.scope.surfaces) >= maxAccessMemoEntries {
			ctx.scope.surfaces = make(map[lexicalQuestion]*lexicalSurface)
		}
		ctx.scope.surfaces[question] = fresh
	}
	return fresh
}

func (vm *VM) newLexicalSurface(owner, member string, dependency bool) *lexicalSurface {
	class, ok := vm.lookupClass(owner)
	if !ok {
		return nil
	}
	surface := &lexicalSurface{owner: class.runtimeName(), dependency: dependency || class.Dependency}
	for _, candidate := range vm.registeredMethodCandidates(surface.owner + "." + member) {
		if !lexicalDeclarationMember(candidate, surface.owner, surface.dependency) {
			continue
		}
		if candidate.IsStatic {
			surface.static = append(surface.static, candidate)
		} else {
			surface.instance = append(surface.instance, candidate)
		}
	}
	surface.super = vm.resolvedSuperClassName(class)
	return surface
}

func (surface *lexicalSurface) same(other *lexicalSurface) bool {
	if surface == nil || other == nil {
		return surface == other
	}
	return surface.owner == other.owner && surface.super == other.super && surface.dependency == other.dependency &&
		slices.EqualFunc(surface.static, other.static, sameRegisteredMethod) && slices.EqualFunc(surface.instance, other.instance, sameRegisteredMethod)
}

func (vm *VM) resolveLexicalOverride(surface Method, runtimeType, member string) Method {
	target := surface
	found := false
	dependency := false
	var searched [8]string
	for seen := searched[:0]; runtimeType != "" && !holdsFold(seen, runtimeType); {
		seen = append(seen, runtimeType)
		level := vm.lexicalSurfaceOf(runtimeType, member, dependency)
		if level == nil {
			break
		}
		if strings.EqualFold(level.owner, surface.ClassName) {
			return target
		}
		if !found {
			for _, candidate := range level.instance {
				if methodHasModifier(candidate.Modifiers, "abstract") || !vm.sameResolvedMethodParams(candidate, surface) {
					continue
				}
				if !found || vm.preferMethodCandidate(candidate, target) {
					target, found = candidate, true
				}
			}
		}
		runtimeType, dependency = level.super, level.dependency
	}
	// A passive type or unrelated same-name class is not an implementation of
	// the selected lexical member.
	return surface
}

// A same-name dependency class registers its methods under the bare
// declaration name too, and a dependency in the project namespace shares the
// qualified name. The owner name alone cannot separate a local class from
// that package class; the declaration's provenance must also match.
func lexicalDeclarationMember(candidate Method, owner string, dependency bool) bool {
	return strings.EqualFold(candidate.ClassName, owner) && candidate.Dependency == dependency
}
