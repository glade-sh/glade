package vm

import (
	"maps"
	"math"
	"os"
	"reflect"
	"slices"
	"strings"
	"unsafe"

	"github.com/glade-sh/glade/internal/ir"
)

// typeContext holds what names mean inside one executing method: the declared
// types it spells, resolved, and the members it may use. The answers depend on
// the class registry, the org's schema and the calling context only, and none
// of these change while the method runs. The interpreter asks for them at every
// read of a local, so they are worked out once per method and VM.
//
// vm.typeContextNow is nil whenever the calling context may have changed. The
// next question looks the context up again. So does a question after the schema
// changed, which the storage layer can do without telling the VM. An object
// installed on first use ends no answer: a question about its name installs it.
type typeContext struct {
	inClass    map[typeInClass]keptName
	assignable map[string]string
	fits       map[string]typeFit
	access     map[memberAccessKey]struct{}
	topLevel   map[string]keptName
	epoch      uint64
	// scope is shared with the other methods of the calling class.
	scope           *typeScope
	callerNamespace string
	// units finds the bound bodies of this context without the long key.
	units map[*ir.Instruction]*bunit
	key   typeContextKey
}

type typeInClass struct{ class, typ string }

type typeContextKey struct {
	typeScopeKey
	method, sourceUnit string
}

// memberAccessKey names a member by its full name, or a field by its own name
// beside the owner.
type memberAccessKey struct {
	owner, access, member string
	modifiers             *string
	count                 int
	field                 bool
}

// typeFit says which plain values a declared type stores unchanged.
type typeFit uint8

const (
	fitUnknown typeFit = iota
	fitNone
	fitInteger
	fitLong
	fitBoolean
	fitString
	fitSame // a value whose Type is spelled like the declared one
)

var typeContextMode = os.Getenv("GLADE_TYPE_CONTEXT")

var (
	typeContextOff    = typeContextMode == "off"
	typeContextVerify = typeContextMode == "verify"
)

// SetTypeContextVerification makes every remembered answer compare itself
// with a fresh one and panic when they differ. The package tests turn it on.
func SetTypeContextVerification(on bool) (restore func()) {
	previous := typeContextVerify
	typeContextVerify = on
	return func() { typeContextVerify = previous }
}

func (vm *VM) typeContextHere() *typeContext {
	if ctx := vm.typeContextNow; ctx != nil && ctx.epoch == vm.typeContextEpoch &&
		vm.typeContextOrg == unsafe.Pointer(vm.Org) && vm.typeContextSchema == vm.Org.RuntimeGenerationID() {
		return ctx
	}
	if typeContextOff || vm.typeContextOpening || vm.classLookupGeneration == 0 || vm.Org == nil {
		return nil
	}
	vm.ensureMetadataCacheGeneration()
	// Finding the caller's namespace can ask what a class name means. Such a
	// question gets a fresh answer, because its context is not known yet.
	vm.typeContextOpening = true
	callerNamespace := vm.currentCallerNamespaceUncached()
	vm.typeContextOpening = false
	m := &vm.currentMethod
	key := typeContextKey{typeScopeKey: typeScopeKey{
		class: vm.currentClass, methodClass: m.ClassName,
		callerNamespace: callerNamespace, namespace: vm.currentNamespace, contextSpace: m.Namespace,
		api: m.APIVersion, dependency: m.Dependency, trigger: vm.currentTrigger, bound: m.SourceContextBound,
	}, method: m.Name, sourceUnit: m.SourceUnit}
	ctx := vm.typeContexts[key]
	if ctx == nil {
		if vm.typeContexts == nil {
			vm.typeContexts = make(map[typeContextKey]*typeContext)
		}
		scope := vm.typeScopes[key.typeScopeKey]
		if scope == nil {
			if vm.typeScopes == nil {
				vm.typeScopes = make(map[typeScopeKey]*typeScope)
			}
			scope = new(typeScope)
			vm.typeScopes[key.typeScopeKey] = scope
		}
		ctx = &typeContext{epoch: vm.typeContextEpoch, scope: scope, callerNamespace: callerNamespace, key: key}
		vm.typeContexts[key] = ctx
	}
	vm.typeContextNow, vm.typeContextOrg, vm.typeContextSchema = ctx, unsafe.Pointer(vm.Org), vm.Org.RuntimeGenerationID()
	return ctx
}

// dropTypeContexts forgets every answer: the registry or the schema changed.
func (vm *VM) dropTypeContexts() {
	vm.typeContextNow = nil
	vm.typeContextEpoch++ // Callers still hold theirs.
	clear(vm.typeContexts)
	clear(vm.typeScopes)
}

// resolveTypeNameInClass keeps generic names as well, which are built. None
// becomes the text of a value: a class literal spells its name anew
// (typeDisplayName).
func (vm *VM) resolveTypeNameInClass(className, typeName string) string {
	ctx := vm.typeContextHere()
	if ctx == nil {
		resolved, _ := vm.resolveTypeNameInClassUncached(className, typeName)
		return resolved
	}
	key := typeInClass{className, typeName}
	held, known := ctx.inClass[key]
	if known && !typeContextVerify {
		return held.of(typeName)
	}
	resolved, itself := vm.resolveTypeNameInClassUncached(className, typeName)
	if known && !buildsSchemaName(resolved) && strings.IndexByte(resolved, '<') < 0 {
		held.checkBytes(typeName, resolved)
	}
	remember(vm, ctx, &ctx.inClass, key, itselfOr(typeName, resolved, itself, true))
	return resolved
}

func (vm *VM) resolveAssignableTargetType(typeName string) string {
	if strings.IndexByte(typeName, '<') < 0 && strings.IndexByte(typeName, '[') < 0 {
		return typeName // Only List<T>, Set<T> and T[] name an element.
	}
	ctx := vm.typeContextHere()
	if ctx == nil {
		return vm.resolveAssignableTargetTypeUncached(typeName)
	}
	if resolved, ok := ctx.assignable[typeName]; ok {
		if typeContextVerify {
			if again := vm.resolveAssignableTargetTypeUncached(typeName); again != resolved {
				panic(verificationFault("type context: target " + typeName + " was " + resolved + ", is " + again))
			}
		}
		return resolved
	}
	resolved := vm.resolveAssignableTargetTypeUncached(typeName)
	if vm.typeContextNow != ctx {
		return resolved
	}
	if ctx.assignable == nil {
		ctx.assignable = make(map[string]string)
	}
	ctx.assignable[typeName] = resolved
	return resolved
}

// storesUnchanged reports a value coerceLiteralDeclaration returns as it is.
func (vm *VM) storesUnchanged(typeName string, value *Value) bool {
	if value.numericOrigin != 0 || value.mapKeySetSource != nil || value.singletonExpression() {
		return false
	}
	ctx := vm.typeContextHere()
	if ctx == nil {
		return false
	}
	fit := ctx.fits[typeName]
	if fit == fitUnknown {
		fit = vm.fitOf(typeName)
		if vm.typeContextNow != ctx {
			return false
		}
		if ctx.fits == nil {
			ctx.fits = make(map[string]typeFit)
		}
		ctx.fits[typeName] = fit
	}
	switch fit {
	case fitInteger:
		return value.Kind == ValueInt && value.Type == ""
	case fitLong:
		return value.Kind == ValueInt && value.Type == "Long"
	case fitBoolean:
		return value.Kind == ValueBool && value.Type == ""
	case fitString:
		return plainString(value)
	case fitSame:
		switch value.Kind {
		case ValueList, ValueSet, ValueMap:
			return value.Type == typeName
		case ValueObject:
			return value.Type == typeName && value.classInstance && value.Text == ""
		}
	}
	return false
}

// plainString is a String no platform value or Id stands behind.
func plainString(v *Value) bool {
	return v.Kind == ValueString && v.Type == "" && v.numericOrigin == 0 && !v.idOriginalDisplay && !v.soqlEmptyCurrencyDisplay && v.Fields == nil
}

func (vm *VM) fitOf(typeName string) typeFit {
	if vm.resolveAssignableTargetType(typeName) != typeName {
		return fitNone
	}
	// Coercion gives a value the canonical spelling of its declared type, so
	// that a System.Type element reads Type and Integer[] reads List<Integer>.
	// A value spelled like any other declaration is not stored unchanged.
	same := fitSame
	if canonicalApexScalarType(typeName) != typeName {
		same = fitNone
	}
	if collectionBase(typeName) != "" || isMapType(typeName) {
		return same
	}
	switch strings.ToLower(typeName) {
	case "integer":
		return fitInteger
	case "long":
		return fitLong
	case "boolean":
		return fitBoolean
	case "string":
		if _, shadowed := vm.resolveEnumClass(typeName); shadowed {
			return fitNone
		}
		return fitString
	case "decimal", "double", "id", "date", "datetime", "time", "blob", "object", "sobject", "type":
		return fitNone
	}
	return same
}

// accessAllowed reports a member this context was already allowed to use.
func (vm *VM) accessAllowed(key memberAccessKey) (*typeContext, bool) {
	ctx := vm.typeContextHere()
	if ctx == nil {
		return nil, false
	}
	_, ok := ctx.access[key]
	return ctx, ok
}

func modifierIdentity(sets [][]string) (*string, int, bool) {
	switch {
	case len(sets) == 0:
		return nil, 0, true
	case len(sets) == 1 && len(sets[0]) == 0:
		return nil, 0, true
	case len(sets) == 1:
		return &sets[0][0], len(sets[0]), true
	}
	return nil, 0, false
}

func (vm *VM) checkMemberAccess(ownerClass, access, member string, modifierSets ...[]string) error {
	first, count, simple := modifierIdentity(modifierSets)
	if !simple {
		return vm.checkMemberAccessUncached(ownerClass, access, member, modifierSets...)
	}
	key := memberAccessKey{owner: ownerClass, access: access, member: member, modifiers: first, count: count}
	ctx, allowed := vm.accessAllowed(key)
	if allowed {
		if typeContextVerify {
			if err := vm.checkMemberAccessUncached(ownerClass, access, member, modifierSets...); err != nil {
				panic(verificationFault("type context: access to " + member + " is " + err.Error()))
			}
		}
		return nil
	}
	err := vm.checkMemberAccessUncached(ownerClass, access, member, modifierSets...)
	if err == nil {
		vm.rememberAccess(ctx, key)
	}
	return err
}

func (vm *VM) rememberAccess(ctx *typeContext, key memberAccessKey) {
	if ctx == nil || vm.typeContextNow != ctx {
		return
	}
	if ctx.access == nil {
		ctx.access = make(map[memberAccessKey]struct{})
	}
	ctx.access[key] = struct{}{}
}

// checkFieldAccess is checkMemberAccess for the member owner + "." + field. It
// builds that text only when the answer is not known yet.
func (vm *VM) checkFieldAccess(owner, access, field string, modifiers []string) error {
	key := memberAccessKey{owner: owner, access: access, member: field, count: len(modifiers), field: true}
	if len(modifiers) != 0 {
		key.modifiers = &modifiers[0]
	}
	ctx, allowed := vm.accessAllowed(key)
	if allowed && !typeContextVerify {
		return nil
	}
	member := owner + "." + field
	err := vm.checkMemberAccessUncached(owner, access, member, modifiers)
	if allowed && err != nil {
		panic(verificationFault("type context: access to " + member + " is " + err.Error()))
	}
	if err == nil {
		vm.rememberAccess(ctx, key)
	}
	return err
}

// verificationFault is what a verify mode finds. It stops the process: as the
// error of one Apex run it could pass a test that expects an error.
type verificationFault string

// verifyStoredUnchanged takes the long way for a value the shortcut let
// through and compares every field and the contents.
func (vm *VM) verifyStoredUnchanged(typeName string, value Value) {
	vm.verifyStoredUnchangedBy(vm.coerceToDeclared, typeName, value)
}

// Contents that the long way puts in another place are compared at every
// store. A change in place shows only against a copy from before: of the whole
// collection if copiesContents grants it, else of its last elements, where a
// loop adds.
func (vm *VM) verifyStoredUnchangedBy(coerce func(string, Value, bool) (Value, error), typeName string, value Value) {
	before := value
	whole := vm.copiesContents(value.Ref, len(value.Coll.GetList())+len(value.Coll.GetSet())+len(value.Coll.GetMap()))
	if c := value.Coll.root(); c != nil {
		// Not with the setters: one that changes nothing leaves the value its Coll.
		kept := *c
		if whole {
			kept.List, kept.Set, kept.Map = slices.Clone(c.List), slices.Clone(c.Set), maps.Clone(c.Map)
			kept.MapKeys, kept.MapOrder = maps.Clone(c.MapKeys), slices.Clone(c.MapOrder)
		}
		before.Coll = &kept
	}
	var last []Value
	if !whole {
		last = lastContents(value)
	}
	before.Fields = maps.Clone(value.Fields)
	again, err := coerce(typeName, value, false)
	again.Coll = again.Coll.root()
	if err != nil || again.Coll.getPrimitive() != before.Coll.getPrimitive() || !reflect.DeepEqual(markNaN(again), markNaN(before)) ||
		!whole && !reflect.DeepEqual(markNaN(Value{Coll: NewColl(Coll{List: lastContents(value)})}), markNaN(Value{Coll: NewColl(Coll{List: last})})) {
		panic(verificationFault("type context: a " + string(before.Kind) + " " + before.Type + " does not fit " + typeName + " unchanged"))
	}
}

// markNaN puts a mark that is equal to itself in the place of each NaN, in a
// value and among its contents. Deeper contents are shared by what the check
// compares, and equal by their address.
func markNaN(value Value) Value {
	isNaN := func(v Value) bool { return math.IsNaN(v.Decimal) }
	mark := func(v Value) Value {
		if isNaN(v) {
			v.Decimal, v.Text = 0, v.Text+" NaN"
		}
		return v
	}
	members := func(contents []Value) []Value {
		if slices.ContainsFunc(contents, isNaN) {
			contents = slices.Clone(contents)
			for i, v := range contents {
				contents[i] = mark(v)
			}
		}
		return contents
	}
	entries := func(contents map[string]Value) map[string]Value {
		cloned := false
		for key, v := range contents {
			if !isNaN(v) {
				continue
			}
			if !cloned {
				contents, cloned = maps.Clone(contents), true
			}
			contents[key] = mark(v)
		}
		return contents
	}
	if c := value.Coll.root(); c != nil {
		// Not with the setters: they keep the books of a collection that is in use.
		kept := *c
		kept.List, kept.Set, kept.Map, kept.MapKeys = members(c.List), members(c.Set), entries(c.Map), entries(c.MapKeys)
		value.Coll = &kept
	}
	value.Fields = entries(value.Fields)
	return mark(value)
}

// copiesContents reports whether the check of a store copies the whole
// collection. Up to 256 elements it always does. A loop that fills a larger one
// stores it at every element, and a copy each time would cost the square of
// its size: its first store is copied, then the next one after a store for
// every 32 elements it has.
func (vm *VM) copiesContents(ref uint64, size int) bool {
	if size <= 256 {
		return true
	}
	stores, known := vm.storesSinceCopy[ref]
	if known && (stores+1)*32 < size {
		vm.storesSinceCopy[ref] = stores + 1
		return false
	}
	if vm.storesSinceCopy == nil {
		vm.storesSinceCopy = make(map[uint64]int)
	}
	vm.storesSinceCopy[ref] = 0
	return true
}

// lastContents copies up to eight elements from the end of a collection.
func lastContents(value Value) []Value {
	tail := func(values []Value) []Value { return values[max(0, len(values)-8):] }
	last := slices.Concat(tail(value.Coll.GetList()), tail(value.Coll.GetSet()))
	for _, key := range value.Coll.GetMapOrder()[max(0, len(value.Coll.GetMapOrder())-8):] {
		last = append(last, value.Coll.GetMap()[key], value.Coll.GetMapKeys()[key])
	}
	return last
}
