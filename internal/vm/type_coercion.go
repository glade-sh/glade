package vm

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/apexversion"
)

func platformVersionTypeName(typeName string) bool {
	return strings.EqualFold(typeName, "Version") || strings.EqualFold(typeName, "Package.Version")
}
func (vm *VM) resolveTypeNameInCurrentExecutionContext(typeName string) string {
	var owners [3]string
	ownerCount := vm.fillCurrentTypeResolutionOwners(&owners)
	for _, owner := range owners[:ownerCount] {
		if resolved := vm.resolveTypeNameInClass(owner, typeName); resolved != "" && !strings.EqualFold(resolved, typeName) {
			return resolved
		}
	}
	return vm.resolveTypeNameInClass(vm.currentClass, typeName)
}
func (vm *VM) resolveNestedTypeNameInCurrentExecutionContext(typeName string) string {
	if strings.TrimSpace(typeName) == "" || strings.Contains(typeName, ".") {
		return ""
	}
	var owners [3]string
	ownerCount := vm.fillCurrentTypeResolutionOwners(&owners)
	for _, owner := range owners[:ownerCount] {
		if resolved, ok := vm.resolveNestedTypeInClassHierarchy(owner, typeName); ok {
			return resolved
		}
	}
	return ""
}
func (vm *VM) resolveRuntimeTypeName(typeName string) string {
	if resolved := vm.resolveTypeNameInClass(vm.currentClass, typeName); resolved != "" {
		return resolved
	}
	if resolved, ok := vm.resolveClassName(typeName); ok {
		if !strings.Contains(typeName, ".") && !strings.Contains(resolved, ".") {
			if nested, nestedOK := vm.resolveUniqueNestedTypeName(typeName); nestedOK {
				return nested
			}
		}
		return resolved
	}
	if resolved, ok := vm.resolveUniqueNestedTypeName(typeName); ok {
		return resolved
	}
	return typeName
}

// runtimeClassConcreteOverride resolves an abstract (interface or abstract
// class) method against the receiver's own runtime class.
func (vm *VM) runtimeClassConcreteOverride(receiver Value, baseType, method string, args []Value) (Method, bool) {
	className := strings.TrimSpace(receiver.Type)
	if className == "" || strings.EqualFold(className, baseType) {
		return Method{}, false
	}
	class, ok := vm.classEntry(className)
	if !ok {
		return Method{}, false
	}
	if !vm.typeMatches(className, baseType, nil) && !classExtendsType(class, baseType) {
		return Method{}, false
	}
	target, ok, ambiguous := vm.resolveInstanceMethodForArgs(className, method, args)
	if (!ok || methodHasModifier(target.Modifiers, "abstract")) && !ambiguous {
		// A static method satisfies the interface method (native rows).
		if staticTarget, found := vm.staticConcreteOverrideForAbstract(baseType, className, method, args); found {
			return staticTarget, true
		}
	}
	if !ok || ambiguous || methodHasModifier(target.Modifiers, "abstract") {
		return Method{}, false
	}
	return target, true
}

func (vm *VM) uniqueConcreteOverride(receiver Value, baseType, method string, args []Value) (Method, bool) {
	var found Method
	count := 0
	var fieldMatched Method
	fieldMatchCount := 0
	var qualifierMatched Method
	qualifierMatchCount := 0
	consider := func(className string) {
		if vm.classIsTestScoped(className) && !sameLexicalTopLevel(vm.currentClass, className) {
			return
		}
		target, ok, ambiguous := vm.resolveInstanceMethodForArgs(className, method, args)
		if (!ok || methodHasModifier(target.Modifiers, "abstract")) && !ambiguous {
			if staticTarget, found := vm.staticConcreteOverrideForAbstract(baseType, className, method, args); found {
				target = staticTarget
				ok = true
			}
		}
		if !ok || ambiguous || methodHasModifier(target.Modifiers, "abstract") {
			return
		}
		count++
		found = target
		if sameTypeQualifier(baseType, className) {
			qualifierMatched = target
			qualifierMatchCount++
		}
		if class, ok := vm.classEntry(className); ok && receiverHasClassField(receiver, class) {
			fieldMatched = target
			fieldMatchCount++
		}
	}
	for _, className := range vm.concreteOverrideCandidates(baseType) {
		consider(className)
	}
	if count > 1 {
		if qualifierMatchCount == 1 {
			return qualifierMatched, true
		}
		return fieldMatched, fieldMatchCount == 1
	}
	return found, count == 1
}

func (vm *VM) staticTypeNameCandidates(typeName string) []string {
	typeName = strings.TrimSpace(typeName)
	if typeName == "" {
		return nil
	}
	out := make([]string, 0, 4)
	appendUnique := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		for _, existing := range out {
			if strings.EqualFold(existing, name) {
				return
			}
		}
		out = append(out, name)
	}
	if !strings.Contains(typeName, ".") {
		if namespace := strings.TrimSpace(vm.currentExecutionNamespace()); namespace != "" {
			appendUnique(namespace + "." + typeName)
			if class, ok := vm.lookupClassInNamespace(namespace, typeName); ok {
				appendUnique(class.Name)
				if class.Namespace != "" {
					appendUnique(class.Namespace + "." + class.Name)
				}
			}
		}
	}
	appendUnique(typeName)
	return out
}
func (vm *VM) platformQualifiedStaticTypeMatches(staticType, runtimeType string) bool {
	if strings.TrimSpace(staticType) == "" || strings.TrimSpace(runtimeType) == "" {
		return false
	}
	if short, ok := stripLeadingSystemNamespace(staticType); ok && strings.EqualFold(short, runtimeType) {
		return true
	}
	if !strings.Contains(staticType, ".") || !strings.EqualFold(shortTypeName(staticType), runtimeType) {
		return false
	}
	return generatedPlatformTypeName(staticType) ||
		isCanonicalRuntimeTypeName(staticType) ||
		platformVersionTypeName(staticType)
}
func (vm *VM) bestMethodByConversionScore(applicable []Method, args []Value) (Method, bool) {
	// A better conversion in one argument cannot cancel a worse conversion
	// in another. Apex keeps crossed signatures ambiguous.
	for i, left := range applicable {
		for _, right := range applicable[i+1:] {
			if vm.compareMethodSpecificityForArgs(left, right, args) == 2 {
				return Method{}, false
			}
		}
	}
	bestIndex := -1
	bestScore := math.MinInt
	for i, candidate := range applicable {
		if len(candidate.Params) != len(args) {
			return Method{}, false
		}
		score := 0
		for j, param := range candidate.Params {
			resolutionClass := vm.methodTypeResolutionClass(&candidate)
			paramType := vm.resolveTypeNameInClass(resolutionClass, param.Type)
			part := vm.conversionScore(paramType, vm.valueWithTypesResolvedInClass(resolutionClass, args[j]))
			if part < 0 {
				return Method{}, false
			}
			score += part
		}
		if score > bestScore {
			bestScore = score
			bestIndex = i
			continue
		}
		if score == bestScore {
			bestIndex = -1
		}
	}
	if bestIndex < 0 {
		return Method{}, false
	}
	return applicable[bestIndex], true
}

// resolveTypeNameInClassUncached says with itself that the answer is typeName
// without the blanks around it.
func (vm *VM) resolveTypeNameInClassUncached(className, typeName string) (name string, itself bool) {
	typeName = strings.TrimSpace(typeName)
	if typeName == "" {
		return typeName, true
	}
	if strings.EqualFold(typeName, "Type") {
		return "Type", false
	}
	if record, ok := vm.explicitSchemaRecordType(typeName); ok {
		return "Schema." + record, false
	}
	if base := collectionBase(typeName); base != "" {
		element, ok := collectionElementType(typeName)
		if !ok {
			return typeName, true
		}
		return base + "<" + vm.resolveTypeNameInClass(className, element) + ">", false
	}
	if keyType, valueType, ok := mapTypeArgs(typeName); ok {
		return "Map<" + vm.resolveTypeNameInClass(className, keyType) + "," + vm.resolveTypeNameInClass(className, valueType) + ">", false
	}
	if strings.Contains(typeName, ".") && className != "" {
		// Outer.Inner and a lexical Inner must resolve to the same runtime
		// identity when comparing interface and implementation signatures.
		// Prefer the declaring namespace over a bare alias from another package.
		if class, ok := vm.lookupClass(className); ok && class.Namespace != "" {
			qualified := class.Namespace + "." + typeName
			if nested, ok := vm.lookupClass(qualified); ok && strings.Contains(nested.Name, ".") && namespacedRuntimeClassMatch(qualified, nested) {
				return nested.runtimeName(), false
			}
		}
		if nested, ok := vm.lookupClass(typeName); ok && strings.Contains(nested.Name, ".") {
			return nested.runtimeName(), false
		}
		if owner, member, ok := strings.Cut(typeName, "."); ok && strings.EqualFold(owner, shortTypeName(className)) {
			if class, classOK := vm.lookupClass(className); classOK {
				if namespace := strings.TrimSpace(class.Namespace); namespace != "" {
					if topLevel, topLevelOK := vm.lookupClassInNamespace(namespace, member); topLevelOK && !strings.Contains(topLevel.Name, ".") {
						return topLevel.runtimeName(), false
					}
				}
			}
		}
	}
	if strings.Contains(typeName, ".") || className == "" {
		return typeName, true
	}
	if platformType, ok := platformShortTypeAlias(typeName); ok {
		if nested, nestedOK := vm.resolveExactNestedTypeInClassHierarchy(className, typeName); nestedOK {
			return nested, false
		}
		return platformType, false
	}
	if resolved, ok := vm.resolveNestedTypeInClassHierarchy(className, typeName); ok {
		return resolved, false
	}
	if class, ok := vm.lookupClass(className); ok {
		if namespace := strings.TrimSpace(class.Namespace); namespace != "" {
			if sameNamespaceClass, ok := vm.lookupClassInNamespace(namespace, typeName); ok {
				if !strings.Contains(sameNamespaceClass.Name, ".") {
					return sameNamespaceClass.runtimeName(), false
				}
			}
			// Provider-local record parameters and subscriber-qualified spellings
			// identify the same declared schema object, not a prefix-stripped type.
			if objectName, ok := vm.localNamespaceSObjectTypeForName(namespace, typeName); ok {
				return objectName, false
			}
		}
	} else if namespace := strings.TrimSpace(vm.currentCallerNamespace()); namespace != "" {
		if sameNamespaceClass, ok := vm.lookupClassInNamespace(namespace, typeName); ok {
			if !strings.Contains(sameNamespaceClass.Name, ".") {
				return sameNamespaceClass.runtimeName(), false
			}
		}
	}
	return typeName, true
}
func (vm *VM) resolveNestedTypeInClassHierarchy(className, typeName string) (string, bool) {
	key := nestedTypeKey{ClassName: className, TypeName: typeName}
	if cached, ok := vm.nestedTypeHierarchyCache[key]; ok {
		return cached.Name, cached.OK
	}
	name, ok := vm.resolveNestedTypeInClassHierarchyUncached(className, typeName)
	if vm.nestedTypeHierarchyCache == nil {
		vm.nestedTypeHierarchyCache = make(map[nestedTypeKey]nestedTypeResult)
	}
	vm.nestedTypeHierarchyCache[key] = nestedTypeResult{Name: name, OK: ok}
	return name, ok
}
func (vm *VM) resolveNestedTypeInClassHierarchyUncached(className, typeName string) (string, bool) {
	for owner := className; owner != ""; owner = dottedOuterName(owner) {
		if resolved, ok := vm.lookupNestedTypeByOwner(owner, typeName); ok {
			return resolved, true
		}
		if resolved, ok := vm.findTypeInSuperclasses(owner, typeName, vm.lookupNestedTypeByOwner); ok {
			return resolved, true
		}
	}
	return vm.findTypeBesideSuperclass(className, typeName, vm.lookupNestedTypeByOwner, dottedOuterName)
}

func (vm *VM) findTypeInSuperclasses(owner, typeName string, lookup func(string, string) (string, bool)) (string, bool) {
	seen := make(map[string]bool)
	for super := vm.superClassName(owner); super != ""; super = vm.superClassName(super) {
		key := strings.ToLower(super)
		if seen[key] {
			break
		}
		seen[key] = true
		if resolved, ok := lookup(super, typeName); ok {
			return resolved, true
		}
	}
	return "", false
}

func (vm *VM) findTypeBesideSuperclass(owner, typeName string, lookup func(string, string) (string, bool), outerName func(string) string) (string, bool) {
	return vm.findTypeInSuperclasses(owner, typeName, func(super, name string) (string, bool) {
		outer := outerName(super)
		if outer == "" {
			return "", false
		}
		// A platform namespace such as Auth does not contribute siblings.
		if _, ok := vm.lookupClass(outer); !ok {
			return "", false
		}
		return findLexicalNestedType(outer, name, lookup, outerName)
	})
}

func (vm *VM) resolveLexicalNestedTypeName(owner, typeName string) (string, bool) {
	return findLexicalNestedType(owner, typeName, vm.lookupNestedTypeByOwner, dottedOuterName)
}

func findLexicalNestedType(owner, typeName string, lookup func(string, string) (string, bool), outerName func(string) string) (string, bool) {
	for owner = strings.TrimSpace(owner); owner != ""; owner = outerName(owner) {
		if resolved, ok := lookup(owner, typeName); ok {
			return resolved, true
		}
	}
	return "", false
}

func dottedOuterName(name string) string {
	if dot := strings.LastIndexByte(name, '.'); dot > 0 {
		return name[:dot]
	}
	return ""
}

func (vm *VM) lookupNestedTypeByOwner(owner, typeName string) (string, bool) {
	var ownerBuf [2]string
	ownerN := fillLexicalOwnerCandidates(owner, &ownerBuf)
	for _, candidateOwner := range ownerBuf[:ownerN] {
		if class, ok := vm.lookupDottedClassRaw(candidateOwner, typeName); ok {
			candidate := candidateOwner + "." + typeName
			if namespacedRuntimeClassMatch(candidate, class) {
				return class.runtimeName(), true
			}
			if isNamespaceClassAlias(candidate, class) {
				return class.Name, true
			}
			if class.Namespace != "" && !strings.Contains(class.Name, ".") && strings.Contains(candidate, ".") {
				continue
			}
			if strings.Contains(candidate, ".") && !strings.Contains(class.Name, ".") {
				return candidate, true
			}
			return class.Name, true
		}
	}
	return "", false
}

// schemaRecordTypesMatch keeps record qualification distinct from a resolved
// user declaration before general namespace alias matching can erase it.
func (vm *VM) schemaRecordTypesMatch(from, to string) (bool, bool) {
	from = canonicalRuntimePlatformType(from)
	to = canonicalRuntimePlatformType(to)
	fromRecord, fromSchema := vm.explicitSchemaRecordType(from)
	toRecord, toSchema := vm.explicitSchemaRecordType(to)
	if !fromSchema && !toSchema {
		return false, false
	}
	if fromSchema && strings.EqualFold(to, "Object") {
		return true, true
	}
	if fromSchema && strings.EqualFold(to, "SObject") {
		return true, true
	}
	if !fromSchema {
		if _, class := vm.lookupClass(from); class {
			return false, true
		}
		fromRecord = from
	}
	if !toSchema {
		if _, class := vm.lookupClass(to); class {
			return false, true
		}
		toRecord = to
	}
	return vm.isSObjectLikeType(fromRecord) && vm.isSObjectLikeType(toRecord) && sObjectTypeNamespaceEquivalent(fromRecord, toRecord), true
}

// Runtime records use canonical object names, which can also name a user class.
// Consult allocation provenance before matching casts, assignments or instanceof.
func (vm *VM) schemaRecordValueMatches(value Value, target string) (bool, bool) {
	target = canonicalRuntimePlatformType(target)
	_, explicitRecord := vm.explicitSchemaRecordType(target)
	if !explicitRecord && !strings.EqualFold(target, "Object") && !strings.EqualFold(target, "SObject") {
		// Other targets fall through regardless of the source's provenance.
		return false, false
	}
	if value.classInstance {
		if explicitRecord || strings.EqualFold(target, "SObject") {
			return false, true
		}
		return false, false
	}
	if !vm.isSObjectLikeType(runtimeObjectType(value)) {
		return false, false
	}
	if strings.EqualFold(target, "Object") || strings.EqualFold(target, "SObject") {
		return true, true
	}
	if explicitRecord {
		return sObjectTypeNamespaceEquivalent(runtimeObjectType(value), target), true
	}
	return false, false
}

func (vm *VM) typeAssignableToUncached(from, to string) bool {
	if matched, handled := vm.addressLocationTypesMatch(from, to); handled {
		return matched
	}
	if matched, handled := vm.schemaRecordTypesMatch(from, to); handled {
		return matched
	}
	from = canonicalRuntimePlatformType(from)
	to = canonicalRuntimePlatformType(to)
	if strings.EqualFold(from, to) || strings.EqualFold(to, "Object") {
		return true
	}
	if _, ok := vm.generatedPlatformTypeDistance(from, to, nil); ok {
		return true
	}
	if vm.namespaceAliasEquivalent(from, to) {
		return true
	}
	if vm.namespaceTopLevelMemberAliasEquivalent(from, to) {
		return true
	}
	if namespaceQualifiedTypeEquivalent(from, to) {
		return true
	}
	if strings.EqualFold(to, "ApexPages.Component") && hasPrefixFold(strings.TrimSpace(from), "component.") {
		return true
	}
	if platformTokenTypeAlias(from, to) {
		return true
	}
	if (strings.EqualFold(from, "String") && strings.EqualFold(to, "Id")) ||
		(strings.EqualFold(from, "Id") && strings.EqualFold(to, "String")) {
		return true
	}
	if messagingEmailAssignable(from, to) {
		return true
	}
	if strings.EqualFold(shortTypeName(to), "FinalizerContext") && strings.EqualFold(shortTypeName(from), "FinalizerContextImpl") {
		return true
	}
	if strings.EqualFold(to, "Cache.Partition") &&
		(strings.EqualFold(from, "Cache.OrgPartition") || strings.EqualFold(from, "Cache.SessionPartition")) {
		return true
	}
	if strings.EqualFold(from, "Date") && strings.EqualFold(to, "Datetime") {
		return true
	}
	if strings.EqualFold(to, "sObject") && vm.isSObjectLikeType(from) {
		return true
	}
	if vm.isSObjectLikeType(from) && vm.isSObjectLikeType(to) && sObjectTypeNamespaceEquivalent(from, to) {
		return true
	}
	if collectionBase(from) != "" && strings.EqualFold(collectionBase(from), collectionBase(to)) {
		if vm.sObjectCollectionDowncastAssignable(from, to) {
			return true
		}
		fromElement, fromOK := collectionElementType(from)
		toElement, toOK := collectionElementType(to)
		if fromOK && toOK {
			return vm.typeAssignableTo(fromElement, toElement)
		}
	}
	if collectionBase(to) == "Iterable" && (collectionBase(from) == "List" || collectionBase(from) == "Set") {
		fromElement, fromOK := collectionElementType(from)
		toElement, toOK := collectionElementType(to)
		if fromOK && toOK {
			return vm.typeAssignableTo(fromElement, toElement)
		}
	}
	if fromKey, fromValue, fromOK := mapTypeArgs(from); fromOK {
		if isRawMapType(to) {
			return true
		}
		toKey, toValue, toOK := mapTypeArgs(to)
		if toOK {
			return vm.typeAssignableTo(fromKey, toKey) && vm.typeAssignableTo(fromValue, toValue)
		}
	}
	if !strings.Contains(to, ".") && vm.typeHasShortAncestor(from, to, nil) {
		return true
	}
	// A dot in a generic argument does not qualify its outer collection.
	// Otherwise List<Schema.SObjectField> and Iterator<Schema.SObjectField>
	// both collapse to the same trailing fragment during ancestor matching.
	qualifiedTarget := to
	if base, ok := genericBaseName(to); ok {
		qualifiedTarget = base
	}
	if strings.Contains(qualifiedTarget, ".") && !hasPrefixFold(to, "System.") && vm.typeHasShortAncestor(from, to, nil) {
		return true
	}
	if numericConversionScore(to, from) >= 0 {
		return true
	}
	if _, ok := vm.typeDistance(from, to, nil); ok {
		return true
	}
	return false
}

func (vm *VM) generatedPlatformTypeDistance(typeName, target string, seen map[string]bool) (int, bool) {
	// The Address overlay describes System.Address, not a source class that
	// shadows its short name. Such classes use their declared hierarchy below.
	if strings.EqualFold(typeName, "Address") {
		if class, found := vm.lookupClass(typeName); found && !class.PlatformType {
			return 0, false
		}
	}
	typeName = canonicalRuntimePlatformType(typeName)
	target = canonicalRuntimePlatformType(target)
	if strings.EqualFold(typeName, target) {
		return 0, true
	}
	// Native mock assignment and constructor captures supply these two
	// interface edges. Other generated interfaces remain on the prior path.
	if strings.EqualFold(target, "HttpCalloutMock") &&
		(strings.EqualFold(typeName, "StaticResourceCalloutMock") || strings.EqualFold(typeName, "MultiStaticResourceCalloutMock")) {
		from, fromFound := vm.lookupClass(typeName)
		to, toFound := vm.lookupClass(target)
		if (!fromFound || from.PlatformType) && (!toFound || to.PlatformType) {
			return 1, true
		}
	}
	generation, ok := lookupGeneratedPlatformTypeNamed(strings.TrimSpace(typeName))
	if !ok || strings.TrimSpace(generation.SuperClass) == "" {
		return 0, false
	}
	key := strings.ToLower(strings.TrimSpace(typeName))
	if key == "" || seen[key] {
		return 0, false
	}
	if seen == nil {
		seen = make(map[string]bool)
	}
	seen[key] = true
	distance, ok := vm.generatedPlatformTypeDistance(generation.SuperClass, target, seen)
	if !ok {
		return 0, false
	}
	return distance + 1, true
}
func stripLeadingTypeNamespace(typeName string) string {
	first := strings.Index(typeName, ".")
	if first < 0 {
		return typeName
	}
	rest := typeName[first+1:]
	if strings.Contains(rest, ".") {
		return rest
	}
	return typeName
}
func sObjectTypeNamespaceEquivalent(left, right string) bool {
	leftBase := stripSObjectNamespacePrefix(canonicalRuntimePlatformType(left))
	rightBase := stripSObjectNamespacePrefix(canonicalRuntimePlatformType(right))
	return strings.EqualFold(leftBase, rightBase)
}
func messagingEmailAssignable(from, to string) bool {
	if !strings.EqualFold(to, "Messaging.Email") {
		return false
	}
	return strings.EqualFold(from, "Messaging.SingleEmailMessage") ||
		strings.EqualFold(from, "Messaging.MassEmailMessage")
}
func (vm *VM) conversionScore(paramType string, value Value) int {
	// R143/R165: an exact declared Object overload outranks a runtime-only
	// match. Keep runtime conversions available for dynamically described calls.
	if strings.EqualFold(canonicalRuntimePlatformType(value.Static), "Object") &&
		strings.EqualFold(canonicalRuntimePlatformType(paramType), "Object") {
		return 1001
	}
	if value.Kind == ValueNull {
		if value.Type != "" {
			if strings.EqualFold(paramType, value.Type) {
				return 1000
			}
			// A typed null retains the compile-time type of its variable. A
			// collection or map null can be passed to Object (or to a compatible
			// generic surface), but it cannot make an unrelated overload
			// applicable merely because the runtime value is null. Without this
			// guard, a derived class's List<T> overload shadows an inherited
			// Map<K,V> overload when the map argument is null.
			valueCollection := collectionBase(value.Type) != ""
			valueMap := isMapType(value.Type)
			paramCollection := collectionBase(paramType) != ""
			paramMap := isMapType(paramType)
			if (valueCollection && !paramCollection && !paramMap) || (valueMap && !paramMap) {
				if vm.typeAssignableTo(value.Type, paramType) {
					return 900
				}
				return -1
			}
			if valueCollection && paramMap {
				return -1
			}
			if collectionBase(value.Type) != "" && collectionBase(paramType) != "" {
				if vm.typeAssignableTo(value.Type, paramType) {
					return 900
				}
				if vm.sObjectCollectionDowncastAssignable(value.Type, paramType) {
					return 850
				}
				return -1
			}
			if isMapType(value.Type) && isMapType(paramType) {
				if vm.typeAssignableTo(value.Type, paramType) {
					return 900
				}
				return -1
			}
			if vm.typeAssignableTo(value.Type, paramType) {
				return 900
			}
			// Native C002: an Id-typed null cannot make an unrelated overload
			// applicable before lookup reaches the inherited Id declaration.
			// Keep Id/String and Object conversions above, and preserve the
			// existing null behavior for other types outside this capture.
			if strings.EqualFold(canonicalRuntimePlatformType(value.Type), "Id") {
				return -1
			}
			return 1
		}
		if collectionBase(paramType) != "" || isMapType(paramType) {
			return 0
		}
		return 1
	}
	if value.Static != "" {
		if strings.EqualFold(paramType, value.Static) {
			return 1000
		}
		if strings.EqualFold(paramType, "Object") {
			return 10
		}
		if platformTokenTypeAlias(value.Static, paramType) {
			return 1000
		}
		if vm.typeAssignableTo(value.Static, paramType) {
			return 900
		}
	}
	valueType := valueTypeName(value)
	if strings.EqualFold(paramType, valueType) {
		return 1000
	}
	if strings.EqualFold(paramType, "Object") {
		return 10
	}
	if platformTokenTypeAlias(valueType, paramType) {
		return 1000
	}
	if isDescribeSObjectResultType(paramType) && isSObjectTypeToken(value) {
		return 900
	}
	if collectionBase(valueType) != "" && collectionBase(paramType) != "" {
		if vm.typeAssignableTo(valueType, paramType) {
			return 900
		}
		if vm.sObjectCollectionDowncastAssignable(valueType, paramType) {
			return 850
		}
		if vm.collectionElementsAssignable(paramType, value) {
			return 850
		}
		// A collection can retain a concrete static type while its runtime
		// element type is the wider type that was used to construct or pass it.
		// Prefer the runtime generic when the static type is stale or narrower;
		// this is especially important for empty covariant lists, where there
		// are no elements from which to infer assignability.
		if runtimeType := strings.TrimSpace(value.Runtime); runtimeType != "" && collectionBase(runtimeType) != "" {
			if vm.typeAssignableTo(runtimeType, paramType) {
				return 900
			}
			if vm.sObjectCollectionDowncastAssignable(runtimeType, paramType) {
				return 850
			}
		}
		if runtimeIteratorArgumentCaptured(paramType, valueType) {
			return 850
		}
		return -1
	}
	if isMapType(valueType) && isMapType(paramType) {
		if vm.typeAssignableTo(valueType, paramType) {
			return 900
		}
		if vm.mapEntriesAssignable(paramType, value) {
			return 850
		}
		return -1
	}
	if score := numericConversionScore(paramType, valueType); score >= 0 {
		return score
	}
	if value.Kind == ValueObject && strings.EqualFold(paramType, value.Type) {
		return 950
	}
	if value.Kind == ValueObject && value.Runtime != "" && strings.EqualFold(paramType, value.Runtime) {
		return 925
	}
	if vm.typeAssignableTo(valueType, paramType) {
		return 900
	}
	if strings.EqualFold(paramType, "Object") {
		return 10
	}
	if value.Kind == ValueObject {
		if distance, ok := vm.typeDistance(value.Type, paramType, nil); ok {
			return 800 - distance
		}
	}
	if value.Kind == ValueList && collectionBase(paramType) == "" && vm.isSObjectLikeType(paramType) {
		if vm.inlineSOQLListAssignableTo(paramType, value) {
			return 850
		}
		return -1
	}
	// E21 C01/C02, O01-O04, O08: a Map of class or SObject values is never a
	// class or SObject argument. Reject it before ensureAssignable rebuilds the
	// map through JSON, which fails on the cyclic graphs these maps can hold.
	if vm.recordMapToRecordTarget(paramType, value) {
		return -1
	}
	if err := vm.ensureAssignable(paramType, value); err != nil {
		return -1
	}
	return 1
}

// recordMapToRecordTarget reports a Map whose declared value type is an
// ordinary class or an SObject, offered to an ordinary class or SObject target.
// Native E21 captures cover Map<String,GcrNode> to GcrNode and
// Map<String,Account> to Account and SObject, cyclic and acyclic alike. Maps
// with Object or platform values keep their existing JSON DTO coercion.
func (vm *VM) recordMapToRecordTarget(typeName string, value Value) bool {
	if value.Kind != ValueMap {
		return false
	}
	mapType := value.Runtime
	if !isMapType(mapType) {
		mapType = value.Type
	}
	_, elementType, ok := mapTypeArgs(mapType)
	if !ok {
		return false
	}
	return vm.ordinaryRecordType(elementType) && vm.ordinaryRecordType(vm.resolveAssignableTargetType(typeName))
}

func (vm *VM) ordinaryRecordType(typeName string) bool {
	typeName = strings.TrimSpace(typeName)
	if typeName == "" || strings.EqualFold(canonicalRuntimePlatformType(typeName), "Object") {
		return false
	}
	if vm.isSObjectLikeType(typeName) {
		return true
	}
	class, ok := vm.lookupClass(typeName)
	return ok && !class.PlatformType && !class.IsInterface && len(class.EnumValues) == 0
}

func (vm *VM) inlineSOQLListAssignableTo(paramType string, value Value) bool {
	if value.Kind != ValueList || value.listOrigin != queryExpression || !vm.isSObjectLikeType(paramType) {
		return false
	}
	if elementType := vm.inlineSOQLListElementType(value); elementType != "" {
		return vm.typeAssignableTo(elementType, paramType) || vm.typeMatches(elementType, paramType, nil)
	}
	return false
}

// runtimeIteratorArgumentCaptured mirrors sema's semaIteratorArgumentCaptured
// for binding at run time. Native API 62.0 and 67.0 bind an Iterator<Integer>
// (H1SI1, H1SI1-A), Iterator<Long>, Iterator<Double>, Iterator<Decimal> and
// Iterator<Boolean> (H1XS1-A..H1XS4-A) argument to an Iterator<String>
// parameter; the other captured pairs (Integer, Double, SObject -> Object;
// SObject -> Account) already bind through typeAssignableTo.
func runtimeIteratorArgumentCaptured(paramType, valueType string) bool {
	if collectionBase(paramType) != "Iterator" || collectionBase(valueType) != "Iterator" {
		return false
	}
	paramElement, paramOK := collectionElementType(paramType)
	valueElement, valueOK := collectionElementType(valueType)
	if !paramOK || !valueOK {
		return false
	}
	for _, pair := range [][2]string{{"Integer", "Object"}, {"Double", "Object"}, {"SObject", "Object"}, {"Integer", "String"}, {"Long", "String"}, {"Double", "String"}, {"Decimal", "String"}, {"Boolean", "String"}, {"SObject", "Account"}} {
		if strings.EqualFold(canonicalRuntimePlatformType(valueElement), pair[0]) && strings.EqualFold(canonicalRuntimePlatformType(paramElement), pair[1]) {
			return true
		}
	}
	return false
}

func (vm *VM) inlineSOQLListElementType(value Value) string {
	for _, typeName := range []string{value.Type, value.Runtime, value.Static} {
		if elementType, ok := collectionElementType(typeName); ok && strings.TrimSpace(elementType) != "" {
			return elementType
		}
	}
	if len(value.Coll.GetList()) == 1 {
		for _, typeName := range []string{value.Coll.GetList()[0].Static, value.Coll.GetList()[0].Runtime, value.Coll.GetList()[0].Type} {
			if strings.TrimSpace(typeName) != "" {
				return typeName
			}
		}
	}
	if queryText := inlineSOQLQueryText(value); queryText != "" {
		return vm.soqlResultObjectNameWithExpander(queryText, vm.expandSOQLBinds)
	}
	return ""
}

func (vm *VM) sObjectCollectionDowncastAssignable(fromType, toType string) bool {
	fromElement, fromOK := collectionElementType(fromType)
	toElement, toOK := collectionElementType(toType)
	if !fromOK || !toOK {
		return false
	}
	if !strings.EqualFold(fromElement, "sObject") {
		return false
	}
	return vm.isSObjectLikeType(toElement)
}
func (vm *VM) collectionElementsAssignable(paramType string, value Value) bool {
	elementType, ok := collectionElementType(paramType)
	if !ok {
		return false
	}
	paramBase := collectionBase(paramType)
	switch value.Kind {
	case ValueList:
		if paramBase != "List" && paramBase != "Iterable" {
			return false
		}
		if len(value.Coll.GetList()) == 0 {
			return false
		}
		for _, item := range value.Coll.GetList() {
			if err := vm.ensureAssignable(elementType, item); err != nil {
				return false
			}
		}
		return true
	case ValueSet:
		if paramBase != "Set" && paramBase != "Iterable" {
			return false
		}
		if len(value.Coll.GetSet()) == 0 {
			return false
		}
		for _, item := range value.Coll.GetSet() {
			if err := vm.ensureAssignable(elementType, item); err != nil {
				return false
			}
		}
		return true
	default:
		return false
	}
}
func (vm *VM) mapEntriesAssignable(paramType string, value Value) bool {
	keyType, valueType, ok := mapTypeArgs(paramType)
	if !ok || value.Kind != ValueMap {
		return false
	}
	if len(value.Coll.GetMap()) == 0 {
		// Local DTO JSON fields can carry untyped empty maps; overload specificity still picks the surface method.
		return true
	}
	for rawKey, item := range value.Coll.GetMap() {
		if err := vm.ensureAssignable(keyType, valueFromMapKey(rawKey)); err != nil {
			return false
		}
		if err := vm.ensureAssignable(valueType, item); err != nil {
			return false
		}
	}
	return true
}

// Both decimal representations can be read without rewriting shared slots.
func numericView(from, to string) bool {
	return numericConversionScore(to, from) >= 0 || strings.EqualFold(from, "Double") && strings.EqualFold(to, "Decimal")
}

func numericConversionScore(paramType, valueType string) int {
	switch {
	case strings.EqualFold(valueType, "Integer"):
		switch {
		case strings.EqualFold(paramType, "Long"):
			return 900
		case strings.EqualFold(paramType, "Decimal"):
			return 700
		case strings.EqualFold(paramType, "Double"):
			return 800
		}
	case strings.EqualFold(valueType, "Long"):
		switch {
		case strings.EqualFold(paramType, "Decimal"):
			return 700
		case strings.EqualFold(paramType, "Double"):
			return 800
		}
	case strings.EqualFold(valueType, "Decimal") && strings.EqualFold(paramType, "Double"):
		return 800
	}
	return -1
}
func (vm *VM) typeDistanceUncached(typeName, target string, seen map[string]bool) (int, bool) {
	typeName = systemInterfaceAlias(typeName)
	target = systemInterfaceAlias(target)
	if resolved, ok := vm.resolveClassName(typeName); ok {
		typeName = resolved
	}
	if resolved, ok := vm.resolveClassName(target); ok {
		target = resolved
	}
	if typeName == "" || seen[typeName] {
		return 0, false
	}
	if strings.EqualFold(typeName, target) || vm.classNamesReferToSameRuntimeType(typeName, target) {
		return 0, true
	}
	if !strings.Contains(target, ".") && vm.assignableShortTypeMatch(typeName, target) {
		return 0, true
	}
	if seen == nil {
		seen = make(map[string]bool)
	}
	seen[typeName] = true
	class, ok := vm.lookupClass(typeName)
	if !ok {
		return 0, false
	}
	best := 0
	found := false
	if superName := vm.resolvedSuperClassName(class); superName != "" {
		if distance, ok := vm.typeDistance(superName, target, seen); ok {
			best = distance + 1
			found = true
		}
	}
	for _, iface := range class.Interfaces {
		resolvedInterface := vm.resolvedInterfaceName(class, iface)
		if distance, ok := vm.typeDistance(resolvedInterface, target, seen); ok {
			distance++
			if !found || distance < best {
				best = distance
				found = true
			}
		}
		if !strings.Contains(resolvedInterface, ".") {
			if distance, ok := vm.typeDistance(class.Name+"."+iface, target, seen); ok {
				distance++
				if !found || distance < best {
					best = distance
					found = true
				}
			}
		}
	}
	return best, found
}
func valueTypeName(value Value) string {
	switch value.Kind {
	case ValueInt:
		if value.Type != "" {
			return value.Type
		}
		return "Integer"
	case ValueDecimal:
		if isFloatBackedDecimal(value) {
			return "Double"
		}
		return "Decimal"
	case ValueBool:
		return "Boolean"
	case ValueString:
		if value.Type != "" {
			return value.Type
		}
		return "String"
	case ValueList:
		if value.Type != "" {
			return value.Type
		}
		return "List"
	case ValueSet:
		if value.Type != "" {
			return value.Type
		}
		return "Set"
	case ValueMap:
		if value.Type != "" {
			return value.Type
		}
		return "Map"
	case ValueObject:
		if value.Static != "" {
			return value.Static
		}
		return value.Type
	case ValueNull:
		return "null"
	default:
		return string(value.Kind)
	}
}

// typeExceptionDisplayName is the target of "Invalid conversion from runtime
// type X to Y": the canonical name whatever the source spelling. Native
// NS340A-NS342C, NS350A-NS352D, NS384A and NS385A-F: user types print their
// declared name (Outer.Inner for a nested type, also for a bare nested
// spelling and inside List<...>); collections print List<...>, Set<...> and
// Map<K,V>; System types print System.<Name>, except primitives and the base
// Exception.
func (vm *VM) typeExceptionDisplayName(typeName string) string {
	return triggerDisplayName(vm.typeExceptionName(typeName, true))
}

// typeExceptionSourceName canonicalizes the System types in a runtime source
// type (NS352C/NS385E: System.DmlException to Account); user runtime types
// keep their runtime name. Target-side class identity does not affect sources.
func (vm *VM) typeExceptionSourceName(typeName string) string {
	return triggerDisplayName(vm.typeExceptionName(typeName, false))
}

func (vm *VM) typeExceptionName(typeName string, userTypes bool) string {
	typeName = strings.TrimSpace(typeName)
	element := func(name string) string {
		if strings.EqualFold(name, "Object") || strings.EqualFold(name, "System.Object") {
			return "ANY"
		}
		return vm.typeExceptionName(name, userTypes)
	}
	if isMapType(typeName) {
		if keyType, valueType, ok := mapTypeArgs(typeName); ok {
			return "Map<" + element(keyType) + "," + element(valueType) + ">"
		}
		return typeName
	}
	if base := collectionBase(typeName); base != "" {
		if elementType, ok := collectionElementType(typeName); ok {
			return base + "<" + element(elementType) + ">"
		}
		return typeName
	}
	// Only target labels resolve source-class identity; source labels retain
	// their prior name-based platform qualification.
	if !hasPrefixFold(typeName, "System.") {
		lookup := typeName
		if nested := vm.resolveNestedTypeNameInCurrentExecutionContext(typeName); userTypes && nested != "" {
			lookup = nested
		}
		if class, ok := vm.lookupClass(lookup); ok {
			if !userTypes {
				if !generatedPlatformTypeName(class.Name) && !isBuiltinExceptionType(class.Name) {
					return typeName
				}
			} else if !class.PlatformType {
				return vm.classTypeToken(class)
			}
		}
	}
	if name, ok := typeExceptionSystemTypeName(typeName); ok {
		return name
	}
	return typeName
}

func typeExceptionSystemTypeName(typeName string) (string, bool) {
	name := typeName
	if prefix, rest, ok := strings.Cut(name, "."); ok {
		if !strings.EqualFold(prefix, "System") {
			return "", false
		}
		name = rest
	}
	if name == "" || strings.Contains(name, ".") {
		return "", false
	}
	if strings.EqualFold(name, "Object") {
		return "Object", true
	}
	if primitive := apexPrimitiveTypeName(name); primitive != "" {
		return primitive, true
	}
	for known := range builtinExceptionParents {
		if strings.EqualFold(known, name) {
			if known == "Exception" {
				return known, true
			}
			return "System." + known, true
		}
	}
	if canonical, ok := systemNamespaceClassName(name); ok {
		return "System." + canonical, true
	}
	return "", false
}

func apexPrimitiveTypeName(name string) string {
	if unqualified, ok := stripLeadingSystemNamespace(name); ok {
		name = unqualified
	}
	switch strings.ToLower(name) {
	case "blob", "boolean", "date", "datetime", "decimal", "double", "id", "integer", "long", "string", "time":
		return canonicalTypeValueText(name)
	default:
		return ""
	}
}

func runtimeValueTypeName(value Value) string {
	if value.Kind == ValueObject {
		if runtime := runtimeObjectType(value); runtime != "" {
			return runtime
		}
		if value.Static != "" {
			return value.Static
		}
		return "Object"
	}
	if value.Kind == ValueList || value.Kind == ValueSet || value.Kind == ValueMap {
		if value.Kind == ValueList {
			element, _ := collectionElementType(value.Type)
			runtimeElement, _ := collectionElementType(value.Runtime)
			if strings.EqualFold(element, "Object") && collectionBase(value.Runtime) == "List" && collectionElementCarriesSObjectType(runtimeElement) {
				return typeExceptionCollectionName(value.Runtime)
			}
		}
		if typed := typeExceptionCollectionName(value.Type); typed != "" {
			return typed
		}
		if value.Kind == ValueMap {
			keyType := "ANY"
			for _, key := range value.Coll.GetMapKeys() {
				if key.Kind == ValueString {
					keyType = "String"
					break
				}
			}
			return "Map<" + keyType + ",ANY>"
		}
		if value.Kind == ValueList {
			return "List<ANY>"
		}
		return "Set<ANY>"
	}
	return valueTypeName(value)
}
func (vm *VM) typeMatchesUncached(typeName, target string, seen map[string]bool) bool {
	if matched, handled := vm.addressLocationTypesMatch(typeName, target); handled {
		return matched
	}
	if matched, handled := vm.schemaRecordTypesMatch(typeName, target); handled {
		return matched
	}
	typeName = systemInterfaceAlias(typeName)
	target = systemInterfaceAlias(target)
	if resolved, ok := vm.resolveClassName(typeName); ok {
		typeName = resolved
	}
	if resolved, ok := vm.resolveClassName(target); ok {
		target = resolved
	}
	if vm.Org != nil {
		if resolved, ok := vm.resolveObjectName(typeName); ok {
			typeName = resolved
		}
		if resolved, ok := vm.resolveObjectName(target); ok {
			target = resolved
		}
	}
	if typeName == "" || seen[typeName] {
		return false
	}
	if strings.EqualFold(typeName, target) {
		return true
	}
	if vm.classNamesReferToSameRuntimeType(typeName, target) {
		return true
	}
	if collectionBase(typeName) != "" && strings.EqualFold(collectionBase(typeName), collectionBase(target)) {
		fromElement, fromOK := collectionElementType(typeName)
		toElement, toOK := collectionElementType(target)
		if fromOK && toOK && (vm.typeAssignableTo(fromElement, toElement) || vm.typeMatches(fromElement, toElement, nil)) {
			return true
		}
	}
	if !strings.Contains(target, ".") && vm.unresolvedShortTypeMatch(typeName, target) {
		return true
	}
	if platformTokenTypeAlias(typeName, target) {
		return true
	}
	if strings.EqualFold(target, "sObject") && vm.isSObjectLikeType(typeName) {
		return true
	}
	if builtinExceptionTypeMatches(typeName, target) {
		return true
	}
	if seen == nil {
		seen = make(map[string]bool)
	}
	seen[typeName] = true
	class, ok := vm.lookupClassRaw(typeName)
	if !ok {
		return vm.generatedPlatformTypeMatches(typeName, target, seen)
	}
	if superName := vm.resolvedSuperClassName(class); superName != "" {
		if !strings.Contains(superName, ".") {
			if nestedSuperClass, ok := nestedSiblingTypeName(class.Name, superName); ok && vm.typeMatches(nestedSuperClass, target, seen) {
				return true
			}
		}
		if vm.typeMatches(superName, target, seen) {
			return true
		}
	}
	for _, iface := range class.Interfaces {
		resolvedInterface := vm.resolvedInterfaceName(class, iface)
		if strings.EqualFold(resolvedInterface, target) || vm.unresolvedShortTypeMatch(resolvedInterface, target) {
			return true
		}
		if vm.typeMatches(resolvedInterface, target, seen) {
			return true
		}
		if !strings.Contains(resolvedInterface, ".") && vm.typeMatches(class.Name+"."+iface, target, seen) {
			return true
		}
	}
	return false
}

// Without a linked project the platform classes are not registered. Their
// catalog superclass and interfaces give the same hierarchy that linked
// platform classes carry.
func (vm *VM) generatedPlatformTypeMatches(typeName, target string, seen map[string]bool) bool {
	generated, ok := lookupGeneratedPlatformTypeNamed(typeName)
	if !ok {
		return false
	}
	for _, parent := range append([]string{generated.SuperClass}, generated.Interfaces...) {
		if parent != "" && vm.typeMatches(parent, target, seen) {
			return true
		}
	}
	return false
}

// Short names can recover unresolved references. Resolved declarations carry
// their namespace and match by runtime type identity.
func (vm *VM) unresolvedShortTypeMatch(typeName, target string) bool {
	if !strings.EqualFold(shortTypeName(typeName), shortTypeName(target)) {
		return false
	}
	return !vm.runtimeTypeKnown(typeName) || !vm.runtimeTypeKnown(target)
}

func (vm *VM) runtimeTypeKnown(typeName string) bool {
	if _, ok := vm.lookupClassRaw(typeName); ok {
		return true
	}
	_, ok := lookupGeneratedPlatformTypeNamed(strings.TrimSpace(typeName))
	return ok
}

// Assignment and casts keep the short-name recovery, except that a platform
// declaration and a project declaration sharing a short name are different
// types whatever their kind.
func (vm *VM) assignableShortTypeMatch(typeName, target string) bool {
	if !strings.EqualFold(shortTypeName(typeName), shortTypeName(target)) {
		return false
	}
	sourceClass, sourceKnown := vm.lookupClassRaw(typeName)
	targetClass, targetKnown := vm.lookupClassRaw(target)
	return !sourceKnown || !targetKnown || sourceClass.PlatformType == targetClass.PlatformType
}

func nestedSiblingTypeName(className, typeName string) (string, bool) {
	if strings.TrimSpace(typeName) == "" || strings.Contains(typeName, ".") {
		return "", false
	}
	dot := strings.LastIndex(className, ".")
	if dot <= 0 || dot == len(className)-1 {
		return "", false
	}
	return className[:dot+1] + typeName, true
}
func shortTypeName(typeName string) string {
	if i := strings.LastIndex(typeName, "."); i >= 0 {
		return typeName[i+1:]
	}
	return typeName
}
func builtinExceptionTypeMatches(typeName, target string) bool {
	typeName = exceptionTypeName(typeName)
	target = exceptionTypeName(target)
	if typeName == "" || target == "" {
		return false
	}
	for current := typeName; current != ""; current = builtinExceptionParent(current) {
		if current == target {
			return true
		}
	}
	return false
}
func exceptionTypeName(typeName string) string {
	typeName = strings.TrimSpace(typeName)
	typeName = strings.TrimPrefix(typeName, "System.")
	return typeName
}

// queryLocatorKeepsObjectAs reports whether a Database.QueryLocator assigned,
// passed or returned as typeName stays the locator object. Native API 62.0 and
// 67.0: Iterable<Object> local (H1K2L, H1K2L-A), argument (H1K2G, H1K2G-A) and
// return (PB02, PB04), and Iterable<SObject> return (H1K2T1), all report
// instanceof Database.QueryLocator. Casts keep the list view (coerceCast).
func queryLocatorKeepsObjectAs(typeName string) bool {
	element, ok := collectionElementType(typeName)
	if !ok || collectionBase(typeName) != "Iterable" {
		return false
	}
	element = strings.TrimPrefix(canonicalRuntimePlatformType(element), "System.")
	return strings.EqualFold(element, "Object") || strings.EqualFold(element, "SObject")
}

func (vm *VM) coerceAssignable(typeName string, value Value) (Value, error) {
	return vm.coerceLiteralDeclaration(typeName, value, false)
}

// Direct 15-character Id literals require alphanumeric characters at APIs
// 50–53 (invalid-id-literal/G3-16). Other inputs use the versioned conversion.
func (vm *VM) coerceLiteralDeclaration(typeName string, value Value, literal bool) (Value, error) {
	if literal && strings.EqualFold(typeName, "Id") && value.Kind == ValueString && len(value.Text) == 15 &&
		apexversion.AtLeast(vm.currentMethod.APIVersion, 50) && apexversion.Before(vm.currentMethod.APIVersion, 54) {
		if err := validateApexIDShape(value.Text); err != nil {
			return Null, newExceptionError("StringException", strings.TrimPrefix(err.Error(), "System.StringException: "))
		}
	}
	if value.singletonExpression() && !vm.isSObjectLikeType(vm.resolveAssignableTargetType(typeName)) {
		value.keepList()
	}
	if vm.storesUnchanged(typeName, &value) {
		if typeContextVerify {
			vm.verifyStoredUnchanged(typeName, value)
		}
		return value, nil
	}
	return vm.coerceToDeclared(typeName, value, literal)
}

func (vm *VM) coerceToDeclared(typeName string, value Value, literal bool) (Value, error) {
	if coerced, handled, err := vm.coerceNumericSlot(typeName, value); handled {
		return coerced, err
	}
	value = value.currentMapKeySet()
	typeName = vm.resolveAssignableTargetType(typeName)
	if value.Kind == ValueObject {
		if matched, handled := vm.schemaRecordValueMatches(value, typeName); handled {
			if !matched {
				return Null, fmt.Errorf("cannot assign %s to %s", runtimeValueTypeName(value), typeName)
			}
			if !strings.EqualFold(canonicalRuntimePlatformType(typeName), "Object") {
				value.Static = typeName
			}
			return value, nil
		}
	}
	// Apex type names are case-insensitive. Normalize scalar aliases before
	// the case-sensitive conversion branches below (for example, source often
	// spells the Id cast as `ID`).
	typeName = canonicalApexScalarType(typeName)
	canonicalTypeName := typeName
	if rest, ok := stripLeadingSystemNamespace(canonicalTypeName); ok {
		canonicalTypeName = rest
	}
	canonicalValueType := value.Type
	if rest, ok := stripLeadingSystemNamespace(canonicalValueType); ok {
		canonicalValueType = rest
	}
	if canonicalValueType != "" && strings.EqualFold(canonicalValueType, canonicalTypeName) {
		text := ""
		if value.Kind == ValueString {
			text = value.Text
		} else if objectText, ok := platformScalarObjectText(value); ok {
			text = objectText
		} else if value.Kind == ValueObject && value.Text != "" {
			text = value.Text
		}
		if text != "" {
			switch {
			case strings.EqualFold(canonicalTypeName, "Date") && strings.EqualFold(strings.TrimSpace(text), "Today()"):
				return platformScalar("Date", vm.currentLocalNow().Format("2006-01-02")), nil
			case strings.EqualFold(canonicalTypeName, "Date"):
				// Keep the carried clock of a Lightning argument or historical
				// Date.valueOf(Datetime) result when binding another Date.
				if value.Fields[dateSecondOfDayField].Int != 0 {
					return value, nil
				}
				if raw := value.Fields[dateLeakedTimeField]; value.Fields[dateActionTimeField].Kind == ValueString || (raw.Kind == ValueString && raw.Text != "") {
					return value, nil
				}
				parsed, err := parseDateText(text)
				if err == nil {
					return platformScalar("Date", parsed.Format("2006-01-02")), nil
				}
			case strings.EqualFold(canonicalTypeName, "Datetime") && strings.EqualFold(strings.TrimSpace(text), "Now()"):
				return platformScalar("Datetime", formatPlatformDatetime(vm.fakeNow)), nil
			}
		}
		return value, nil
	}
	if strings.EqualFold(canonicalTypeName, "Datetime") && strings.EqualFold(canonicalValueType, "Date") {
		text := ""
		if value.Kind == ValueString {
			text = value.Text
		} else if objectText, ok := platformScalarObjectText(value); ok {
			text = objectText
		} else if value.Kind == ValueObject && value.Text != "" {
			text = value.Text
		}
		if strings.EqualFold(strings.TrimSpace(text), "Today()") {
			local := vm.currentLocalNow()
			today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
			return platformScalar("Datetime", formatPlatformDatetime(today)), nil
		}
	}
	if value.Type != "" && strings.EqualFold(value.Type, typeName) {
		return value, nil
	}
	if value.Kind == ValueNull {
		value.Type = typeName
		return value, nil
	}
	if value.Kind == ValueMap && (vm.isSObjectLikeType(typeName) || vm.isJSONTypedObjectTarget(typeName)) {
		return vm.typedValueFromJSON(typeName, jsonFromValue(value, false), false)
	}
	if strings.EqualFold(typeName, "Object") && (value.Kind == ValueMap || value.Kind == ValueList || value.Kind == ValueSet) {
		if value.Runtime == "" && value.Type != "" && !strings.EqualFold(value.Type, "Object") {
			value.Runtime = value.Type
		}
		value.Static = typeName
		return value, nil
	}
	if strings.EqualFold(typeName, "String") {
		if value.Kind == ValueObject && strings.EqualFold(value.Type, "Id") {
			idText, ok := platformScalarObjectText(value)
			if !ok {
				return String(""), nil
			}
			return vm.queryIDString(value, idText), nil
		}
	}
	if strings.EqualFold(typeName, "Id") && value.Kind == ValueObject && strings.EqualFold(value.Type, "Object") {
		idText, ok := platformScalarObjectText(value)
		if ok {
			idText, err := vm.convertIDText(idText)
			if err != nil {
				return Null, newExceptionError("StringException", strings.TrimPrefix(err.Error(), "System.StringException: "))
			}
			return platformScalar("Id", idText), nil
		}
	}
	if value.Kind == ValueString {
		if strings.EqualFold(typeName, "String") && strings.EqualFold(value.Type, "Id") {
			return String(displayIDText(value.Text)), nil
		}
		if class, ok := vm.resolveEnumClass(typeName); ok {
			valueText := value.Text
			if dot := strings.LastIndexByte(valueText, '.'); dot >= 0 {
				valueText = valueText[dot+1:]
			}
			for _, enumValue := range class.EnumValues {
				if enumValue == valueText {
					return Value{Kind: ValueObject, Type: class.Name, Text: enumValue}, nil
				}
			}
		}
		if apexIdentifierStartsUpper(typeName) && !isBuiltinTypeName(typeName) && !platformScalarObject(typeName) && stringEnumCoercionTarget(typeName) {
			valueText := value.Text
			if dot := strings.LastIndexByte(valueText, '.'); dot >= 0 {
				valueText = valueText[dot+1:]
			}
			return Value{Kind: ValueObject, Type: typeName, Text: valueText}, nil
		}
		switch typeName {
		case "Id":
			if literal && apexversion.Before(vm.currentMethod.APIVersion, 54) && !isASCIIString(value.Text) {
				if err := validateLegacyApexIDConversionShape(value.Text, vm.currentMethod.APIVersion); err != nil {
					return Null, newExceptionError("StringException", strings.TrimPrefix(err.Error(), "System.StringException: "))
				}
				value.Type = "Id"
				return value, nil
			}
			return vm.coerceStringToID(value)
		case "Date":
			if strings.EqualFold(strings.TrimSpace(value.Text), "Today()") {
				return platformScalar("Date", vm.currentLocalNow().Format("2006-01-02")), nil
			}
			parsed, err := parseDateText(value.Text)
			if err != nil {
				return Null, err
			}
			return platformScalar("Date", parsed.Format("2006-01-02")), nil
		case "Datetime":
			if strings.EqualFold(strings.TrimSpace(value.Text), "Now()") {
				return platformScalar("Datetime", formatPlatformDatetime(vm.fakeNow)), nil
			}
			if strings.EqualFold(value.Type, "Date") {
				parsed, err := parseDateText(value.Text)
				if err != nil {
					return Null, err
				}
				return platformScalar("Datetime", formatPlatformDatetime(parsed)), nil
			}
			parsed, err := parseDatetimeTextAllowDateOnly(value.Text)
			if err != nil {
				return Null, err
			}
			return platformScalar("Datetime", formatPlatformDatetime(parsed)), nil
		case "Time":
			parsed, err := parseTimeText(value.Text)
			if err != nil {
				return Null, err
			}
			return platformScalar("Time", parsed), nil
		}
	}
	if value.Kind == ValueObject {
		if isStubProxy(value) && vm.typeMatches(value.Type, typeName, nil) {
			if !strings.EqualFold(typeName, "Object") && !strings.EqualFold(value.Type, typeName) {
				if value.Runtime == "" {
					value.Runtime = value.Type
				}
				value.Static = typeName
			}
			return value, nil
		}
		if strings.EqualFold(typeName, "Database.QueryLocator") && strings.EqualFold(value.Type, "Database.QueryLocator") {
			return value, nil
		}
		if isDescribeSObjectResultType(typeName) && isSObjectTypeToken(value) {
			return vm.describeFromSObjectTypeToken(value)
		}
		if isDescribeFieldResultType(typeName) && isSObjectFieldTokenType(value.Type) {
			return vm.describeFromSObjectFieldToken(value)
		}
		if class, ok := vm.resolveEnumClass(typeName); ok && len(class.EnumValues) > 0 {
			if strings.EqualFold(value.Type, class.Name) || vm.typeAssignableTo(value.Type, class.Name) || namespaceQualifiedTypeEquivalent(value.Type, class.Name) {
				return Value{Kind: ValueObject, Type: class.Name, Text: value.Text}, nil
			}
		}
		if strings.EqualFold(typeName, "Date") && (strings.EqualFold(value.Type, "Datetime") || strings.EqualFold(value.Type, "DateTime")) {
			parsed, err := parsePlatformDatetime(value)
			if err != nil {
				return Null, err
			}
			return platformScalar("Date", parsed.Format("2006-01-02")), nil
		}
		if strings.EqualFold(typeName, "Datetime") && strings.EqualFold(value.Type, "Date") {
			parsed, err := platformDateInstant(value)
			if err != nil {
				return Null, err
			}
			return platformScalar("Datetime", formatPlatformDatetime(parsed)), nil
		}
		if strings.EqualFold(typeName, "String") && (strings.EqualFold(value.Type, "Id") || strings.EqualFold(value.Type, "String") || strings.EqualFold(value.Type, "UUID")) {
			text, err := platformScalarText(value, value.Type)
			if err != nil {
				return Null, err
			}
			return String(text), nil
		}
		if strings.EqualFold(typeName, "Id") && strings.EqualFold(value.Type, "String") {
			text, err := platformScalarText(value, value.Type)
			if err != nil {
				return Null, err
			}
			return platformScalar("Id", text), nil
		}
		if collectionBase(typeName) == "Iterator" && isIteratorValue(value) {
			value.Type = typeName
			return value, nil
		}
		if collectionBase(typeName) == "Iterable" && strings.EqualFold(value.Type, "Database.QueryLocator") {
			if queryLocatorKeepsObjectAs(typeName) {
				value.Static = typeName
				return value, nil
			}
			return vm.queryLocatorIterable(typeName, value)
		}
		if strings.EqualFold(typeName, "Object") || vm.typeAssignableTo(value.Type, typeName) || vm.typeMatches(value.Type, typeName, nil) {
			if !strings.EqualFold(typeName, "Object") && !strings.EqualFold(value.Type, typeName) {
				if value.Runtime == "" {
					value.Runtime = value.Type
				}
				value.Static = typeName
			}
			return value, nil
		}
		for _, valueType := range []string{value.Runtime, value.Static} {
			if strings.TrimSpace(valueType) == "" || strings.EqualFold(valueType, value.Type) {
				continue
			}
			if vm.typeAssignableTo(valueType, typeName) || vm.typeMatches(valueType, typeName, nil) {
				if !strings.EqualFold(typeName, "Object") && !strings.EqualFold(valueType, typeName) {
					if value.Runtime == "" {
						value.Runtime = valueType
					}
					value.Static = typeName
				}
				return value, nil
			}
		}
		if managedAPIVersionedTypeAssignable(value.Type, typeName) {
			if value.Runtime == "" {
				value.Runtime = value.Type
			}
			value.Static = typeName
			return value, nil
		}
		return Null, fmt.Errorf("cannot assign %s to %s", value.Type, typeName)
	}
	if value.Kind == ValueList && vm.isSObjectLikeType(typeName) {
		// An empty assignment to generic SObject retains its no-row error.
		// Explicit casts have already checked the list type.
		if !value.singletonExpression() && vm.recordListValue(value) &&
			(len(value.Coll.GetList()) != 0 || !strings.EqualFold(typeName, "SObject")) {
			return Null, vm.listSObjectCastError(typeName, value)
		}
		row, err := vm.onlyQueriedRow(value)
		if err != nil {
			return Null, err
		}
		if holdsItself(value) {
			return Null, fmt.Errorf("cannot assign %s to %s", value.Type, typeName)
		}
		return vm.coerceAssignable(typeName, row)
	}
	if (strings.EqualFold(typeName, "Integer") || strings.EqualFold(typeName, "Long")) && value.Kind == ValueInt {
		return integerValueForType(value, typeName), nil
	}
	if (strings.EqualFold(typeName, "Decimal") || strings.EqualFold(typeName, "Double")) && value.Kind == ValueInt {
		decimal, err := decimalFromText(strconv.FormatInt(value.Int, 10))
		if err != nil {
			return Null, err
		}
		if strings.EqualFold(typeName, "Double") {
			decimal = decimalAsDouble(decimal)
		}
		return decimal, nil
	}
	if (strings.EqualFold(typeName, "Integer") || strings.EqualFold(typeName, "Long")) && untypedIntegralDecimalLiteral(value) {
		if strings.EqualFold(typeName, "Integer") {
			converted, err := int32FromDecimalValue("decimal assignment", value)
			if err != nil {
				return Null, fmt.Errorf("cannot assign decimal to %s", typeName)
			}
			return Int(int64(converted)), nil
		}
		converted, err := int64FromDecimalValue("decimal assignment", value)
		if err != nil {
			return Null, fmt.Errorf("cannot assign decimal to %s", typeName)
		}
		return longIntValue(converted), nil
	}
	if collectionBase(typeName) == "List" && value.Kind == ValueList {
		sourceTypes := []string{value.Type, value.Runtime, value.Static}
		if value.Runtime == "" && value.Type != "" && !strings.EqualFold(value.Type, typeName) {
			value.Runtime = value.Type
		}
		value.Type = typeName
		elementType, ok := collectionElementType(typeName)
		if !ok {
			return value, nil
		}
		// A numeric view shares the original slots. Converting them in place
		// would put Longs or Decimals into the narrower holder.
		for _, sourceType := range sourceTypes {
			if source, ok := collectionElementType(sourceType); ok && (numericView(source, elementType) || (collectionBase(source) != "" || isMapType(source)) && vm.typeAssignableTo(source, elementType)) {
				return value, nil
			}
		}
		if strings.EqualFold(elementType, "SObject") {
			if len(value.Coll.GetList()) == 0 {
				for _, sourceType := range sourceTypes {
					sourceElementType, ok := collectionElementType(sourceType)
					if !ok || strings.EqualFold(sourceElementType, "SObject") || strings.EqualFold(sourceElementType, "Object") {
						continue
					}
					if strings.EqualFold(sourceElementType, "AggregateResult") {
						value.Runtime = ""
						continue
					}
					if !collectionElementCarriesSObjectType(sourceElementType) && !vm.outboundTemplateStockRowType(sourceElementType) {
						return Null, newExceptionError("System.TypeException", fmt.Sprintf("Invalid conversion from runtime type %s to %s", typeExceptionAnyName(sourceType), typeExceptionAnyName(typeName)))
					}
				}
				value.Static = typeName
			}
			return value, nil
		}
		recordRows := len(value.Coll.GetList()) > 0
		queriedRows := recordRows
		for _, row := range value.Coll.GetList() {
			if row.Kind == ValueNull {
				queriedRows = false
				continue
			}
			if row.Kind != ValueObject || row.classInstance {
				recordRows = false
				queriedRows = false
				break
			}
			if _, queried := row.Fields[sobjectQueriedFieldsField]; !queried {
				queriedRows = false
			}
		}
		if recordRows && !queriedRows {
			if class, found := vm.lookupClass(elementType); found && !class.PlatformType {
				recordRows = false
			}
		}
		if (len(value.Coll.GetList()) == 0 || queriedRows || recordRows && vm.concreteRecordElement(elementType)) && vm.isSObjectLikeType(elementType) {
			queryRecord := ""
			if _, qualified := vm.explicitSchemaRecordType(elementType); qualified {
				if query := inlineSOQLQueryText(value); query != "" {
					queryRecord = vm.soqlResultObjectNameWithExpander(query, vm.expandSOQLBinds)
				}
				for _, row := range value.Coll.GetList() {
					matches, _ := vm.schemaRecordValueMatches(row, elementType)
					if row.classInstance || !matches {
						queryRecord = ""
						break
					}
				}
			}
			for _, sourceType := range sourceTypes {
				sourceElementType, ok := collectionElementType(sourceType)
				if !ok || strings.EqualFold(sourceElementType, "SObject") || strings.EqualFold(sourceElementType, "Object") {
					continue
				}
				// Native assignment also checks nonempty concrete record lists.
				// Generic and class lists retain their existing conversion paths;
				// method returns are handled by coerceMethodReturn.
				if len(value.Coll.GetList()) > 0 && !queriedRows &&
					(collectionBase(sourceType) != "List" || !vm.concreteRecordElement(sourceElementType)) {
					continue
				}
				// SOQL element names denote records even when a local class has
				// the same name. Qualify only this comparison, preserving display.
				if (queriedRows || inlineSOQLQueryText(value) != "") && vm.isSObjectLikeType(sourceElementType) && !strings.HasPrefix(strings.ToLower(sourceElementType), "schema.") {
					sourceElementType = "Schema." + sourceElementType
				}
				if vm.typeAssignableTo(sourceElementType, elementType) {
					continue
				}
				if queryRecord != "" && sObjectTypeNamespaceEquivalent(sourceElementType, queryRecord) &&
					vm.typeAssignableTo("Schema."+queryRecord, elementType) {
					continue
				}
				if queriedRows && sObjectTypeNamespaceEquivalent(sourceElementType, elementType) {
					matchingRecords := true
					for _, row := range value.Coll.GetList() {
						matched, handled := vm.schemaRecordValueMatches(row, elementType)
						if row.classInstance || !handled || !matched {
							matchingRecords = false
							break
						}
					}
					if matchingRecords {
						continue
					}
				}
				return Null, newExceptionError("System.TypeException", fmt.Sprintf("Invalid conversion from runtime type %s to %s", typeExceptionAnyName(sourceType), typeExceptionAnyName(typeName)))
			}
		}
		for _, sourceType := range []string{value.Runtime, value.Static} {
			if sourceElementType, ok := collectionElementType(sourceType); ok &&
				strings.EqualFold(sourceElementType, "SObject") && vm.isSObjectLikeType(elementType) {
				return value, nil
			}
		}
		for i, item := range value.Coll.GetList() {
			if strings.EqualFold(elementType, "Id") && item.Kind == ValueString && item.Text == "" {
				continue
			}
			coerced, err := (memberWrite{kind: ValueList, member: elementType, view: elementType}).prepare(vm, item, initialWrite, nil)
			if err != nil {
				return Null, err
			}
			vm.setListElement(value, i, coerced)
		}
		return value, nil
	}
	if collectionBase(typeName) == "List" && value.Kind == ValueMap {
		if records, ok := queryResultRecordsList(value); ok {
			return vm.coerceAssignable(typeName, records)
		}
	}
	if strings.EqualFold(typeName, "Database.QueryLocator") && value.Kind == ValueList {
		if locator, ok := value.Fields["__queryLocator"]; ok && locator.Kind == ValueObject && strings.EqualFold(locator.Type, "Database.QueryLocator") {
			return locator, nil
		}
	}
	if collectionBase(typeName) == "Set" && value.Kind == ValueSet {
		if collectionBase(value.Type) == "Set" && !strings.EqualFold(typeName, value.Type) {
			value = seenAs(typeName, value)
		} else {
			value.Type = typeName
		}
		elementType, ok := collectionElementType(typeName)
		if !ok {
			return value, nil
		}
		before := value.Coll
		value, err := coerceSetEntries(value, elementType, vm.coerceAssignable)
		if err != nil {
			return Null, err
		}
		// A conversion does not make another Set: every holder gets the members.
		vm.publishConverted(&value, before)
		vm.indexSet(&value)
		return value, nil
	}
	if collectionBase(typeName) == "Iterable" && (value.Kind == ValueList || value.Kind == ValueSet) {
		// Binding an existing interface view must not recheck cast elements.
		if strings.EqualFold(value.Static, typeName) {
			return value, nil
		}
		// An interface view must not erase the concrete collection element type.
		value.Static = typeName
		elementType, ok := collectionElementType(typeName)
		if !ok {
			return value, nil
		}
		items := collectionMembers(value)
		out := make([]Value, 0, len(items))
		for _, item := range items {
			coerced, err := vm.coerceAssignable(elementType, item)
			if err != nil {
				return Null, err
			}
			out = append(out, coerced)
		}
		if sameMembers(items, out) {
			return value, nil // The view shares the content of the collection.
		}
		before := value.Coll
		if value.Kind == ValueSet {
			value.SetSet(out)
		} else {
			value.SetList(out)
		}
		vm.publishConverted(&value, before)
		return value, nil
	}
	if collectionBase(typeName) == "Iterable" && value.Kind == ValueObject && strings.EqualFold(value.Type, "Database.QueryLocator") {
		if queryLocatorKeepsObjectAs(typeName) {
			value.Static = typeName
			return value, nil
		}
		return vm.queryLocatorIterable(typeName, value)
	}
	if isMapType(typeName) && value.Kind == ValueMap {
		sourceType := value.Type
		keyType, valueType, ok := mapTypeArgs(typeName)
		if !ok {
			value.Type = typeName
			return value, nil
		}
		// A typed global describe variable is a private copy of the describe
		// map. Its entries are unchanged by this coercion, so share the cached
		// storage copy-on-write instead of rebuilding both key maps per
		// assignment. Raw app/module maps are not global views: retain their
		// eager private copy, including their live key-set write routes.
		if isGlobalDescribeMap(value) && typedGlobalDescribeViewType(typeName) {
			if view, ok := vm.sharedGlobalDescribeView(value, typeName); ok {
				return view, nil
			}
			if value.mapBackingShared && strings.EqualFold(sourceType, typeName) {
				return value, nil
			}
		}
		if strings.EqualFold(valueType, "sObject") && mapConcreteSObjectValueType(sourceType) != "" {
			return value, nil
		}
		// String to Id checks existing entries during assignment. Other
		// compatible views can skip conversion and key callbacks.
		// NATIVE collection_views_more/org.tsv:1298-1409 istest 50,62,67,68
		if key, member, typed := mapTypeArgs(sourceType); typed && strings.EqualFold(keyType, key) &&
			!(strings.EqualFold(member, "String") && strings.EqualFold(valueType, "Id")) &&
			!strings.EqualFold(valueType, member) && (numericView(member, valueType) || vm.typeAssignableTo(member, valueType)) {
			return seenAs(typeName, value), nil
		}
		resultType := typeName
		type coercedEntry struct {
			key      string
			keyValue Value
			value    Value
		}
		rawKeys := orderedValueMapKeys(value)
		var rollback coercionGraphRollback
		readOnly := vm.mapCoercionBranchesReadOnly(value, rawKeys, keyType, valueType)
		if !readOnly {
			rollback = captureCoercionMapBranches(value, rawKeys)
			// Branches are rewritten in place, outside the mutation sites.
			vm.dropHeapStaticSnapshot()
			defer vm.heapBoundReach([]Value{value})
		}
		restoreBranches := func() {
			if !readOnly {
				// The snapshot restores shared backings outside their mutation sites.
				rollback.restore()
				vm.heapUntrack()
				vm.dropHeapStaticSnapshot()
			}
		}
		canonicalRepresentation := !strings.EqualFold(value.Type, globalDescribeMapType) && value.Coll.GetMapKeys() != nil &&
			len(value.Coll.GetMapKeys()) == len(value.Coll.GetMap()) &&
			(len(value.Coll.GetMap()) == 0 ||
				(value.Coll.GetMapOrder() != nil && slices.Equal(value.Coll.GetMapOrder(), rawKeys)))
		if canonicalRepresentation {
			for _, rawKey := range rawKeys {
				if _, ok := value.Coll.GetMapKeys()[rawKey]; !ok {
					canonicalRepresentation = false
					break
				}
			}
		}
		// A typed map keeps the hashes of the key type it was made with; an
		// untyped one is made here.
		hashType := madeCollectionType(value)
		if _, _, typed := mapTypeArgs(hashType); !typed {
			hashType = typeName
		}
		var entries []coercedEntry
		if !canonicalRepresentation && !readOnly {
			entries = make([]coercedEntry, 0, len(value.Coll.GetMap()))
		}
		var objectKeys Value
		for index, rawKey := range rawKeys {
			item := value.Coll.GetMap()[rawKey]
			keyValue := mapStoredKey(value, rawKey)
			if keyValue.classInstance {
				// Its hashCode or equals runs Apex between the rewrites.
				vm.heapBoundInvalidate("in-place-rewrite")
			}
			coercedKey, err := vm.coerceAssignable(keyType, keyValue)
			if err != nil {
				restoreBranches()
				return Null, fmt.Errorf("key: %w", err)
			}
			coercedValue, err := vm.coerceAssignable(valueType, item)
			if err != nil {
				restoreBranches()
				return Null, fmt.Errorf("value: %w", err)
			}
			encodedKey := vm.mapKey(mapHashValue(hashType, coercedKey))
			if customObjectHashKey(coercedKey, encodedKey) {
				if objectKeys.Kind != ValueMap {
					objectKeys = Map()
				}
				encodedKey, err = vm.mapEntryKeyWithHash(objectKeys, coercedKey, encodedKey)
				if err != nil {
					restoreBranches()
					return Null, err
				}
				if _, exists := objectKeys.Coll.GetMap()[encodedKey]; !exists {
					objectKeys.AddMapOrder(encodedKey)
				}
				objectKeys.Coll.GetMap()[encodedKey] = Null
				objectKeys.Coll.GetMapKeys()[encodedKey] = coercedKey
			}
			entry := coercedEntry{key: encodedKey, keyValue: coercedKey, value: coercedValue}
			if entries == nil &&
				(entry.key != rawKey ||
					!sameCoercionRepresentation(entry.keyValue, keyValue) ||
					!sameCoercionRepresentation(entry.value, item)) {
				entries = make([]coercedEntry, 0, len(value.Coll.GetMap()))
				for _, previousKey := range rawKeys[:index] {
					entries = append(entries, coercedEntry{
						key:      previousKey,
						keyValue: mapStoredKey(value, previousKey),
						value:    value.Coll.GetMap()[previousKey],
					})
				}
			}
			if entries != nil {
				entries = append(entries, entry)
			}
		}
		if _, _, typed := mapTypeArgs(sourceType); typed {
			value = seenAs(resultType, value)
		} else {
			value.Type = resultType
		}
		if entries == nil {
			if !canonicalRepresentation {
				// Read-only coercions cannot invoke key callbacks or change a
				// payload. If every entry kept its representation, repair only
				// the final maps, without staging two Values per entry.
				values := make(map[string]Value, len(rawKeys))
				keys := make(map[string]Value, len(rawKeys))
				for _, rawKey := range rawKeys {
					values[rawKey] = value.Coll.GetMap()[rawKey]
					keys[rawKey] = mapStoredKey(value, rawKey)
				}
				value.Ref = newValueRef()
				value.SetMap(values)
				value.SetMapKeys(keys)
				value.SetMapOrder(rawKeys)
			}
			return value, nil
		}
		uniqueEntryCount := 0
		seenEntryKeys := make(map[string]bool, len(entries))
		for _, entry := range entries {
			if !seenEntryKeys[entry.key] {
				seenEntryKeys[entry.key] = true
				uniqueEntryCount++
			}
		}
		published := value
		preserveAliasRepresentation := canonicalRepresentation && uniqueEntryCount == len(value.Coll.GetMapOrder())
		// Shared backing is never rewritten in place: frozen field-map storage
		// belongs to every holder of this VM, and a global describe view's keys
		// and order belong to every runtime clone of the primed template, so
		// parallel test methods read them without a lock. Detach to a private
		// tuple with the same identity. Private copies that merely carry the
		// shared flag keep the in-place rewrite their retained headers observe.
		detachFieldMapHolder := preserveAliasRepresentation && published.mapBackingShared && namesFrozenFieldMap(published)
		detachSharedBacking := detachFieldMapHolder ||
			(preserveAliasRepresentation && published.mapBackingShared && (isGlobalDescribeMap(published) || published.mapEntriesShared))
		if detachSharedBacking {
			// Frozen field-map storage: this holder and its true aliases get
			// a private tuple with the same identity; siblings keep theirs.
			published.SetMap(make(map[string]Value, uniqueEntryCount))
			published.SetMapKeys(make(map[string]Value, uniqueEntryCount))
			published.SetMapOrder(make([]string, 0, uniqueEntryCount))
			published.mapBackingShared = false
			published.mapEntriesShared = false
			published.globalDescribeEntriesCanonical = false
		} else if preserveAliasRepresentation {
			vm.heapClear(published)
			clear(published.Coll.GetMap())
			clear(published.Coll.GetMapKeys())
			published.SetMapOrder(published.Coll.GetMapOrder()[:0])
		} else {
			published.Ref = newValueRef()
			published.mapEntriesShared = false
			published.SetMap(make(map[string]Value, uniqueEntryCount))
			published.SetMapKeys(make(map[string]Value, uniqueEntryCount))
			published.SetMapOrder(make([]string, 0, uniqueEntryCount))
		}
		for _, entry := range entries {
			if _, exists := published.Coll.GetMap()[entry.key]; !exists {
				published.AddMapOrder(entry.key)
			}
			if preserveAliasRepresentation && !detachSharedBacking {
				vm.setHeapMapPair(published, entry.key, entry.keyValue, entry.value)
			} else {
				published.Coll.GetMap()[entry.key] = entry.value
			}
			published.Coll.GetMapKeys()[entry.key] = entry.keyValue
		}
		if detachFieldMapHolder {
			recordFieldMapHolderDetach(published)
		}
		if detachSharedBacking {
			// The same identity on storage of its own.
			vm.heapBoundReach([]Value{published})
		}
		vm.publishConverted(&published, value.Coll) // Its key order was rewritten with it.
		return published, nil
	}
	return coerceAssignable(typeName, value)
}

func (vm *VM) mapCoercionBranchesReadOnly(value Value, rawKeys []string, keyType, valueType string) bool {
	// String keys cannot invoke Apex hashCode/equals callbacks. For other keys,
	// retain the whole graph snapshot, including otherwise unchanged siblings.
	if !strings.EqualFold(keyType, "String") {
		return false
	}
	valueType = canonicalApexScalarType(vm.resolveAssignableTargetType(valueType))
	for _, rawKey := range rawKeys {
		if mapStoredKey(value, rawKey).Kind != ValueString {
			return false
		}
		item := value.Coll.GetMap()[rawKey]
		switch item.Kind {
		case ValueNull, ValueInt, ValueDecimal, ValueBool, ValueString:
			// Scalar conversions replace the value header, never shared backing.
		case ValueList, ValueSet, ValueMap, ValueObject:
			// These are the early-return paths in coerceAssignable. Object views
			// may change Static/Runtime, but do not traverse or write the payload.
			if !strings.EqualFold(valueType, "Object") &&
				(item.Type == "" || !strings.EqualFold(item.Type, valueType)) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func sameCoercionRepresentation(left, right Value) bool {
	if valueSameHeaderAndBacking(left, right) {
		return true
	}
	if left.idOriginalDisplay != right.idOriginalDisplay ||
		left.soqlEmptyCurrencyDisplay != right.soqlEmptyCurrencyDisplay ||
		left.Kind != right.Kind ||
		left.Int != right.Int ||
		left.Decimal != right.Decimal ||
		left.Bool != right.Bool ||
		left.Text != right.Text ||
		left.Type != right.Type ||
		left.Static != right.Static ||
		left.Runtime != right.Runtime ||
		left.Ref != right.Ref {
		return false
	}
	switch left.Kind {
	case ValueNull, ValueInt, ValueDecimal, ValueBool, ValueString:
		if left.Fields == nil && right.Fields == nil &&
			left.Coll.GetList() == nil && right.Coll.GetList() == nil &&
			left.Coll.GetSet() == nil && right.Coll.GetSet() == nil &&
			left.Coll.GetMap() == nil && right.Coll.GetMap() == nil &&
			left.Coll.GetMapKeys() == nil && right.Coll.GetMapKeys() == nil &&
			left.Coll.GetMapOrder() == nil && right.Coll.GetMapOrder() == nil {
			return true
		}
	}
	return reflect.DeepEqual(left, right)
}

func (vm *VM) typedJSONMapKey(typeName, key string, input jsonTypedInput) (Value, error) {
	resolvedType := vm.resolveAssignableTargetType(typeName)
	if _, ok := vm.resolveEnumClass(resolvedType); ok {
		if input.source != "" {
			value, _, err := vm.typedEnumJSONInput(resolvedType, key, input)
			return value, err
		}
		return vm.coerceAssignable(resolvedType, String(key))
	}
	return typedJSONMapKey(typeName, key, input)
}
func (vm *VM) resolveAssignableTargetTypeUncached(typeName string) string {
	base := collectionBase(typeName)
	element, ok := collectionElementType(typeName)
	if base == "" || !ok || strings.Contains(element, ".") {
		return typeName
	}
	if resolved := vm.resolveTypeNameInCurrentExecutionContext(element); resolved != "" && !strings.EqualFold(resolved, element) {
		return base + "<" + resolved + ">"
	}
	if resolved, ok := vm.resolveCurrentNamespaceTopLevelClassName(element); ok {
		return base + "<" + resolved + ">"
	}
	return typeName
}

// coerceStringToID applies the built-in Id conversion without project type lookup.
func (vm *VM) coerceStringToID(value Value) (Value, error) {
	if strings.EqualFold(value.Type, "Id") || strings.EqualFold(value.Type, "System.Id") {
		return value, nil
	}
	text, err := vm.convertIDText(value.Text)
	if err != nil {
		return Null, newExceptionError("StringException", strings.TrimPrefix(err.Error(), "System.StringException: "))
	}
	value.Text = text
	value.Type = "Id"
	return value, nil
}

func (vm *VM) convertIDText(text string) (string, error) {
	api := vm.currentMethod.APIVersion
	if !apexversion.Before(api, 54) {
		return text, validateApexIDConversionShape(text)
	}
	major, _ := apexversion.Major(api)
	if saved := vm.currentMethod.savedAPIVersion(); apexversion.Before(saved, 50) && apexversion.AtLeast(saved, 49) && vm.inTopLevelAnonymousSource() {
		major, api = 49, saved
	}
	if major == 49 && vm.inTopLevelAnonymousSource() || major >= 50 && vm.currentClassIsTest() {
		if converted, err := legacyUnicodeID(text); converted != "" || err != nil {
			return converted, err
		}
	}
	return text, validateLegacyApexIDConversionShape(text, api)
}
