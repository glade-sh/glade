package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// An unqualified alias of a loaded namespaced source dependency belongs only
// to callers in that namespace, including within aggregate project indexes.
func semaDependencyAliasVisible(model *semaTypeMemberView, owner, spelling string, members typeMembers) bool {
	if !members.dependency || !members.receiverDependencySource || members.namespace == "" {
		return true
	}
	if root, _, qualified := strings.Cut(spelling, "."); qualified && strings.EqualFold(root, members.namespace) {
		return true
	}
	callerNamespace := model.state.base.defaultSourceScope.namespace
	if owner != "" {
		if current, known := model.lookupName(owner); known {
			callerNamespace = normalizeName(current.namespace)
		}
	}
	return strings.EqualFold(callerNamespace, members.namespace)
}

func semaCompleteDependencyNestedMiss(a *Analyzer, model *semaTypeMemberView, reference string) bool {
	if model.hasName(reference) {
		return false
	}
	parts := strings.Split(reference, ".")
	for end := len(parts) - 1; end > 0; end-- {
		members, known := model.lookupName(strings.Join(parts[:end], "."))
		if known {
			if !members.dependency || !model.state.base.completeDependencyNestedTypes[normalizeName(members.name)] {
				return false
			}
			return strings.EqualFold(parts[0], members.namespace) || !semaTypeReferenceKnownAtVersion(a, model, "", reference, "")
		}
	}
	return false
}

// A closed, unrelated type root or a complete same-scope source declaration
// proves this two-part type spelling absent. Opaque namespaces remain open.
func semaClosedSourceTypeMiss(a *Analyzer, model *semaTypeMemberView, caller, reference string) bool {
	root, member, qualified := strings.Cut(reference, ".")
	if !qualified || root == "" || member == "" || strings.Contains(member, ".") {
		return false
	}
	if a.qualifiedTypeMissRejected(caller, reference, model, false) {
		return true
	}
	if semaQualifierNamesKnownNamespace(a, root) {
		return false
	}
	owner, known := model.lookupName(root)
	return known && !owner.platform && !owner.dependency &&
		model.state.base.completeSourceNestedTypes[normalizeName(owner.name)] &&
		semaSourceTypeInCallingScope(model, caller, owner) &&
		!semaTypeReferenceKnownAtVersion(a, model, caller, reference, "")
}

func semaTypeReferenceKnownAtVersion(a *Analyzer, model *semaTypeMemberView, owner, reference, version string) bool {
	return semaTypeKnownAtVersion(a, model, owner, reference, version, true)
}

// semaValueTypeKnownAtVersion is semaTypeReferenceKnownAtVersion for the type of
// a value. A hidden platform type is unknown there: only a member of another
// class has such a value, and the error is at its declaration.
func semaValueTypeKnownAtVersion(a *Analyzer, model *semaTypeMemberView, owner, reference, version string) bool {
	return semaTypeKnownAtVersion(a, model, owner, reference, version, false)
}

func semaTypeKnownAtVersion(a *Analyzer, model *semaTypeMemberView, owner, reference, version string, position bool) bool {
	// R5G2-18 finds the standard object absent in anonymous Apex at 50.0.
	if version == "50.0" && model != nil && model.anonymous && strings.EqualFold(reference, "ProductServiceCampaignItem") {
		if members, known := model.lookupName(reference); !known || members.sobject {
			return false
		}
	}
	if a.standardObjectAbsentFromDeclaredShape(model, owner, reference) {
		return false
	}
	if !strings.Contains(reference, ".") {
		// A same-namespace subclass may use its provider's nested type by
		// bare name. Do not make that name global to unrelated callers.
		if members, found := a.scopedNestedType(model, owner, reference); found && members.dependency {
			return a.hasKnownAtVersion(members.name, version)
		}
		return a.hasKnownAtVersion(reference, version)
	}
	// Project source resolves first. A namespace declared by the project or
	// by a sub-project whose source it loads names that source, including
	// inner types: ns.Outer.Inner is the source type Outer.Inner.
	if root, suffix, _ := strings.Cut(reference, "."); semaQualifierNamesProjectSource(a, root) {
		if members, known := model.lookupName(reference); known && !members.platform && !members.dependency && semaSourceMemberMatchesQualifier(a, model, owner, root, members) {
			return a.hasKnownAtVersion(reference, version)
		}
		if members, known := model.lookupName(suffix); known && !members.platform && !members.dependency {
			if semaSourceMemberMatchesQualifier(a, model, owner, root, members) {
				return a.hasKnownAtVersion(suffix, version)
			}
			if !a.opaqueDeps[normalizeName(root)] {
				return false
			}
		}
	}
	// The visibility check reports a hidden platform type of a saved class. It
	// does not run for a trigger: there the reference stays unknown.
	if position && model != nil && !model.anonymous && hiddenPlatformType(version, reference, model) != "" && ownerIsSavedType(model, owner) {
		return true
	}
	// Captured Commerce type visibility applies to signatures as well as bodies.
	if _, observed := observedPlatformSourceTypeRejections[normalizeName(reference)]; observed &&
		semaPlatformTypeUnavailableInModel(version, reference, model) {
		return false
	}
	typeKey := normalizeName(reference)
	if observedSavedPaginationTypeReference(version, typeKey) && (savedPaginationReferenceScope(model, reference) || model.allowsSavedNestedCursorLocal(owner, reference)) {
		return true
	}
	switch typeKey {
	case "schema.address":
		return a.hasKnownAtVersion("Address", version)
	case "cache.org.orgcacheexception":
		return a.hasKnownAtVersion("cache.OrgCacheException", version)
	case "cache.session.sessioncacheexception":
		return a.hasKnownAtVersion("cache.SessionCacheException", version)
	case "auth.jwtvalidationexception":
		// Native API 62/67 accepts this exception, absent from the stubs.
		return a.hasKnownAtVersion(reference, version)
	}
	if semaVisualforceComponentType(reference) {
		return true
	}
	resolved := resolveNestedTypeReference(model, owner, reference)
	if members, known := model.lookupName(resolved); known {
		if !semaDependencyAliasVisible(model, owner, reference, members) {
			return false
		}
		return a.hasKnownAtVersion(resolved, version)
	}
	canonical := semaCanonicalPlatformAlias(reference)
	if _, known := a.known[a.canonicalName(canonical)]; known {
		return a.hasKnownAtVersion(reference, version)
	}
	const systemPrefix = "System."
	if len(reference) > len(systemPrefix) && strings.EqualFold(reference[:len(systemPrefix)], systemPrefix) {
		systemType := reference[len(systemPrefix):]
		resolvedSystemType := resolveNestedTypeReference(model, owner, systemType)
		if members, known := model.lookupName(resolvedSystemType); known && members.platform {
			return a.hasKnownAtVersion(systemType, version)
		}
		if known, ok := a.known[a.canonicalName(systemType)]; ok && known.Kind == TypePlatform {
			return a.hasKnownAtVersion(systemType, version)
		}
	}
	// Schema.<object> names the SObject type itself, also beside a project
	// class named Schema that has no nested type of that name. Native:
	// testdata/schema_relationship_gate/org.tsv:301,307,319,325 and
	// deployed_components classes-named-like-namespaces Oa23.
	if len(reference) > len("Schema.") && strings.EqualFold(reference[:len("Schema.")], "Schema.") {
		object := strings.TrimSpace(reference[len("Schema."):])
		if !strings.Contains(object, ".") && (semaSObjectExistsInModel(object, model) || storage.IsKnownStandardObject(object)) {
			return a.hasKnownAtVersion(object, version)
		}
	}
	// A namespace can be rejected only when its inventory is complete. The
	// project's packaging namespace and dependency namespaces are open, even
	// when a source class happens to have the same name as the qualifier.
	root, tail, _ := strings.Cut(reference, ".")
	if semaQualifierNamesKnownNamespace(a, root) {
		return true
	}
	parts := strings.Split(reference, ".")
	for end := len(parts) - 1; end > 0 && !strings.EqualFold(root, "System"); end-- {
		prefix := resolveNestedTypeReference(model, owner, strings.Join(parts[:end], "."))
		members, known := model.lookupName(prefix)
		if !known || members.platform {
			continue
		}
		if members.dependency {
			// A complete, unambiguous source inventory for an unnamespaced or same-namespace
			// dependency proves that its remaining nested member is absent.
			return !model.state.base.completeDependencyNestedTypes[normalizeName(members.name)]
		}
		if members.sobject {
			// An SObject's short name can also qualify an undeclared installed
			// namespace. Only explicit Schema qualification disambiguates the
			// object type; resolved field/value paths are checked separately.
			if !strings.EqualFold(root, "Schema") {
				return true
			}
			// Source inference can create this shape from the reference being
			// checked. Only established object identity proves no nested types.
			return !semaSObjectIdentityEstablished(a, members.name, model)
		}
		// The deepest indexed source prefix owns the remaining nested name.
		// Its own declaration does not enumerate inherited types. Independent
		// source units with the same name also cannot establish one inventory.
		return !semaSourceTypeInCallingScope(model, owner, members) ||
			!model.state.base.completeSourceNestedTypes[normalizeName(members.name)]
	}
	if strings.EqualFold(root, "System") {
		// System enumerates top-level aliases, not every nested declaration
		// of each platform class. Only an absent top-level alias proves absence.
		platformRoot, _, nested := strings.Cut(tail, ".")
		if nested {
			// Workspace types may shadow a platform name in a.known. The
			// immutable platform inventory still owns explicit System names.
			known, ok := semaBaseKnownTypes()[a.canonicalName(platformRoot)]
			if !ok {
				known, ok = a.known[a.canonicalName(platformRoot)]
			}
			platformKnown := ok && (known.Kind == TypePlatform || known.Kind == TypeBuiltin)
			if !platformKnown && model != nil && model.state != nil {
				// The base known-type table is a subset of the platform catalog.
				// Workspace types can shadow names added from that catalog, so
				// consult the immutable platform model for explicit System roots.
				_, systemRoot := semaPlatformAlias("System." + platformRoot)
				members, found := semaPlatformTypeMembers(model.state.platform, platformRoot)
				platformKnown = systemRoot && found && members.platform
			}
			if platformKnown {
				if storage.IsKnownStandardObject(platformRoot) || isCommonSemaSObjectName(platformRoot) || vm.IsCommonSObjectTypeName(platformRoot) {
					return false
				}
				// Keep explicit System identity; a project class with the same
				// short name cannot close this platform nested-type catalog.
				return !semaAPI67RejectedPlatformType(tail) && !semaCapturedFormulaTypeAbsent(tail) &&
					!semaPlatformTypeUnavailable(version, tail)
			}
		}
		return false // Closed System type/alias inventory; invalid_system native row.
	}
	if strings.EqualFold(root, "Schema") {
		object, _, nested := strings.Cut(tail, ".")
		if nested && semaSObjectIdentityEstablished(a, object, model) {
			return false // An SObject has fields, not nested Apex type declarations.
		}
		if !nested && storage.IsReferenceOnlyStandardObject(object) {
			// Reference-only targets are a closed Schema inventory: the
			// analyzer's own rule decides them, including named-source
			// admission. Native: reference_only_names schema_new rows.
			return a.hasKnownAtVersion(reference, version)
		}
	}
	// Other platform catalogs, platform nested-type catalogs, and installed
	// package namespaces are incomplete. Preserve captured availability rules,
	// but never interpret a catalog miss as proof of absence.
	return !semaAPI67RejectedPlatformType(reference) && !semaCapturedFormulaTypeAbsent(reference) &&
		!semaPlatformTypeUnavailable(version, reference)
}

// semaTypePositionKnownAtVersion is semaTypeReferenceKnownAtVersion for a
// type position (field, parameter, return, new, cast, instanceof): a
// qualified miss under the project's own namespace or an undeclared
// external namespace is Invalid type there, as it is for a local
// declaration (ruling 49; namespace_external_positions,
// namespace_owner_nested_inventory). Receiver and assignment checks keep
// semaTypeReferenceKnownAtVersion, so a value of a rejected type does not
// cascade into further diagnostics.
func semaTypePositionKnownAtVersion(a *Analyzer, model *semaTypeMemberView, owner, reference, version string) bool {
	return semaTypeReferenceKnownAtVersion(a, model, owner, reference, version) && !a.qualifiedTypeMissRejected(owner, reference, model, false)
}

// The captured scalar-list declarations use primitive aliases. System
// qualifies platform classes, but these scalar aliases are bare type names.
func semaSystemQualifiedListScalar(typeName, reference string, model *semaTypeMemberView) bool {
	if !strings.HasPrefix(normalizeName(typeName), "list<") || semaProjectTypeShadowsPlatform(model, "System") {
		return false
	}
	switch normalizeName(reference) {
	case "system.id", "system.decimal", "system.date", "system.datetime", "system.boolean":
		return true
	default:
		return false
	}
}

func semaCapturedFormulaTypeAbsent(reference string) bool {
	// formula_evaluation C016/C017 prove only these spellings absent, not the
	// rest of FormulaEval's partial namespace inventory.
	switch normalizeName(reference) {
	case "formulaeval.formulavalidationexception", "formulaeval.formulaevaluationexception":
		return true
	default:
		return false
	}
}

// A blank symbol namespace can belong to the current project when the
// index was built before its project namespace was supplied. Only its own
// source scope can provide that fallback.
func semaSourceMemberMatchesQualifier(a *Analyzer, model *semaTypeMemberView, owner, root string, members typeMembers) bool {
	if strings.EqualFold(members.namespace, root) ||
		(members.namespace == "" && strings.EqualFold(a.namespace, root) && semaSourceTypeInCallingScope(model, owner, members)) {
		return true
	}
	// A sub-project namespace's class can lose the cross-package selection to
	// an unnamespaced class of the same name (Project.SelectedApexFiles keeps
	// the later path), so the selected unnamespaced copy stands in for it.
	// Another namespace's class still does not satisfy the qualifier.
	return members.namespace == "" && a.sourceNamespaces[normalizeName(root)] && !strings.EqualFold(a.namespace, root)
}

// semaQualifierNamesProjectSource reports whether root is a namespace that
// project source declares: the project's own or a loaded sub-project's.
func semaQualifierNamesProjectSource(a *Analyzer, root string) bool {
	if a == nil || root == "" {
		return false
	}
	return (a.namespace != "" && strings.EqualFold(a.namespace, root)) || a.sourceNamespaces[normalizeName(root)]
}

func semaQualifierNamesKnownNamespace(a *Analyzer, root string) bool {
	if a == nil {
		return false
	}
	return (a.namespace != "" && strings.EqualFold(a.namespace, root)) || a.deps[normalizeName(root)]
}

func semaQualifiedCallReceiverKnown(a *Analyzer, currentType, receiver string, scope irSemaScope, model *semaTypeMemberView, versions ...string) bool {
	receiver = strings.TrimSpace(receiver)
	if receiver == "" {
		return false
	}
	if semaKnownClassLiteralReceiver(a, currentType, receiver, model) {
		return true
	}
	if semaModelHasType(model, resolveNestedTypeName(model, currentType, receiver)) || semaEnumValuePathType(model, receiver) != "" {
		return true
	}
	// As with Schema.SObjectType.<object>.fields, a source-inferred
	// placeholder alone does not establish an object for a field-set path.
	// Unloaded dependencies remain open to their own schema names.
	parts := strings.Split(receiver, ".")
	root := parts[0]
	if len(parts) > 0 && strings.EqualFold(parts[0], "Schema") {
		parts = parts[1:]
	}
	if len(parts) == 4 && strings.EqualFold(parts[0], "SObjectType") && strings.EqualFold(parts[2], "fieldSets") {
		_, scoped := scope.lookup(root)
		objectParts := strings.Split(parts[1], "__")
		external := a != nil && (a.hasExternalDependencyName(parts[1]) || len(objectParts) >= 3 && !strings.EqualFold(objectParts[0], a.namespace))
		fieldSetNamespace, _, qualifiedFieldSet := strings.Cut(parts[3], "__")
		externalFieldSet := a != nil && qualifiedFieldSet && !strings.EqualFold(fieldSetNamespace, a.namespace)
		if a != nil && !scoped && !semaProjectTypeShadowsPlatform(model, root) && !external && !semaSObjectIdentityEstablished(a, parts[1], model) {
			return false
		}
		if a != nil && !scoped && !semaProjectTypeShadowsPlatform(model, root) && !external && !externalFieldSet && semaAbsentCapturedFieldSet(a, parts[1], parts[3], model) {
			return false
		}
	}
	if semaPageReceiverPathKnown(receiver) || semaKnownSObjectFieldTokenPath(receiver, model) ||
		semaKnownSObjectTypeTokenPath(receiver, model) || semaKnownSObjectFieldSetPath(receiver, model) {
		return true
	}
	if semaIRCustomLabelReference(receiver, scope, model, currentType) {
		return true
	}
	if semaQualifiedStaticReceiverPathKnown(model, currentType, receiver) {
		return true
	}
	// Keep an unbound static call with no known root, namespace or
	// declaration behind the compile gate, as the release did. Deferring a
	// type spelling is not a runnable package method: offline execution of
	// the call fails, so its unit stays a compile exclusion and independent
	// tests still run. Native missing_static rows reject it in an org without
	// the package (testdata/conformance/unloaded_dependency/api{62,67}).
	// A loaded dependency namespace is known; a declared but unloaded one
	// supplies no method either. Preserve declaration-backed deferral and
	// positively resolved receivers above.
	root, _, _ = strings.Cut(receiver, ".")
	if !a.hasKnown(root) && !semaIRUnresolvedDeclaredReceiver(a, currentType, receiver, scope, model) {
		if _, bound := scope.lookup(root); !bound {
			return false
		}
	}
	// This is a directly observed receiver rejection, not a claim that the
	// containing platform class has a complete nested-type catalog.
	version := ""
	if len(versions) != 0 {
		version = versions[0]
	}
	if semaCapturedQualifiedReceiverAbsent(currentType, receiver, version, model) {
		return false
	}
	if a.hasExternalDependencyName(receiver) {
		if semaQualifiedReceiverHasIndexedTypePrefix(a, receiver, currentType, model, version) {
			return false
		}
		return true
	}
	root, fieldPath, ok := strings.Cut(receiver, ".")
	if !ok {
		return false
	}
	_, ok = semaStaticClassFieldPathMemberInContext(model, currentType, root, fieldPath)
	if ok {
		return true
	}
	// An unindexed package type is not a missing member of an indexed class.
	// Keep value/member paths and closed project/System/Schema roots strict.
	if semaQualifiedReceiverHasIndexedTypePrefix(a, receiver, currentType, model, version) {
		return false
	}
	if semaQualifierNamesKnownNamespace(a, root) {
		return true
	}
	// Schema.<custom object>.fields is an SObject token path, not an
	// unresolved nested Apex class. Native qualified_receiver_widening
	// org.tsv:24,52 captures rejection of an absent object in this position.
	if strings.EqualFold(root, "Schema") && !semaProjectTypeShadowsPlatform(model, "Schema") {
		parts := strings.Split(fieldPath, ".")
		if len(parts) >= 2 && semaIsCustomAPIName(parts[0]) && strings.EqualFold(parts[1], "fields") {
			return false
		}
	}
	return semaValueTypeKnownAtVersion(a, model, currentType, receiver, version)
}

// Unresolved type receivers share one boundary in the IR and text call walks.
// Positive type/value/token resolutions retain their ordinary member checks.
func semaQualifiedCallReceiverDeferred(a *Analyzer, currentType, receiver string, scope irSemaScope, model *semaTypeMemberView, version string) bool {
	root, _, qualified := strings.Cut(receiver, ".")
	// Colons mark lowered IR intrinsics (constructors, field reads and
	// assignments), never Apex namespace-qualified method receivers.
	if !qualified || strings.Contains(receiver, ":") {
		return false
	}
	if _, bound := scope.lookup(root); bound {
		return false
	}
	return semaQualifiedCallReceiverKnown(a, currentType, receiver, scope, model, version) &&
		!semaModelHasType(model, resolveNestedTypeName(model, currentType, receiver)) &&
		!semaIRStaticValueReceiver(model, currentType, receiver) &&
		!semaKnownClassLiteralReceiver(a, currentType, receiver, model) &&
		!semaPageReceiverPathKnown(receiver) && !semaKnownSObjectFieldTokenPath(receiver, model) &&
		!semaKnownSObjectTypeTokenPath(receiver, model) && !semaKnownSObjectFieldSetPath(receiver, model) &&
		!semaIRCustomLabelReference(receiver, scope, model, currentType)
}

// Each fact proves only the captured receiver expression at its captured API
// versions. It does not close sibling names, aliases or type declarations.
func semaCapturedQualifiedReceiverAbsent(currentType, receiver, version string, model *semaTypeMemberView) bool {
	if shadow, known := model.lookupName("System"); known && !shadow.platform && !shadow.dependency && semaSourceTypeInCallingScope(model, currentType, shadow) {
		return false
	}
	for _, fact := range []struct {
		receiver string
		versions apexversion.Range
	}{
		// testdata/qualified_receiver_widening/org.tsv covers every API in this range.
		{"System.Database.Bogus", apexversion.Range{Since: 50, Until: 69}},
	} {
		if strings.EqualFold(receiver, fact.receiver) && (version == "" || fact.versions.Allows(version)) {
			return true
		}
	}
	return false
}

// The short token spelling is not the describe-result fields collection.
// Native receiver_member_routes accepts neither getMap() nor get(String) here.
func semaShortSObjectFieldsCall(a *Analyzer, receiver, method string, model *semaTypeMemberView) bool {
	if !strings.EqualFold(method, "getMap") && !strings.EqualFold(method, "get") {
		return false
	}
	parts := strings.Split(receiver, ".")
	short := len(parts) == 2 && strings.EqualFold(parts[1], "fields")
	token := len(parts) == 3 && strings.EqualFold(parts[1], "SObjectType") && strings.EqualFold(parts[2], "fields")
	// Both short spellings are captured SObjectField proxies, not a describe
	// result's field map. A declared namespace or inferred object is not proof
	// that this receiver denotes the proxy.
	return (short || token) && !semaQualifierNamesKnownNamespace(a, parts[0]) &&
		!semaProjectTypeShadowsPlatform(model, parts[0]) && semaSObjectIdentityEstablished(a, parts[0], model)
}

func semaKnownClassLiteralReceiver(a *Analyzer, currentType, receiver string, model *semaTypeMemberView) bool {
	if !semaHasLowerSuffix(receiver, ".class") {
		return false
	}
	typeName := strings.TrimSpace(receiver[:len(receiver)-len(".class")])
	for _, ref := range extractTypeNames(resolveNestedTypeReference(model, currentType, typeName)) {
		if !semaTypeReferenceKnownAtVersion(a, model, currentType, ref, "") {
			return semaClassLiteralOfUnknownNested(model, currentType, typeName)
		}
	}
	return true
}

// semaClassLiteralOfUnknownNested reports a class literal of a nested type that
// a class of the project does not have. The org accepts it, but not one of a
// variable.
//
// NATIVE missing_static_members internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func semaClassLiteralOfUnknownNested(model *semaTypeMemberView, currentType, typeName string) bool {
	root, member, nested := strings.Cut(typeName, ".")
	owner, known := model.lookupName(resolveNestedTypeName(model, currentType, root))
	if !nested || !known || owner.platform || owner.dependency || owner.sobject || model.anonymous || !closedProjectType(model, owner) {
		return false
	}
	member, _, _ = strings.Cut(member, ".")
	_, variable := owner.fields[normalizeName(strings.TrimSpace(member))]
	return !variable
}

// A type prefix does not close its nested inventory. Only shared type absence
// or a positively resolved value/member prefix makes a missing receiver strict.
func semaQualifiedReceiverHasIndexedTypePrefix(a *Analyzer, receiver, currentType string, model *semaTypeMemberView, version string) bool {
	if !semaValueTypeKnownAtVersion(a, model, currentType, receiver, version) {
		return true
	}
	parts := strings.Split(receiver, ".")
	for i := 1; i < len(parts); i++ {
		prefix := resolveNestedTypeName(model, currentType, strings.Join(parts[:i], "."))
		members, ok := model.lookupName(prefix)
		if !ok || !(members.platform || members.dependency || members.sobject || semaSourceTypeInCallingScope(model, currentType, members)) {
			continue
		}
		if members.sobject && !semaSObjectIdentityEstablished(a, members.name, model) {
			continue // Inferred fields cannot establish a value receiver's identity.
		}
		if i > 1 && strings.EqualFold(parts[0], "System") && !members.platform {
			if platform, known := semaBaseKnownTypes()[a.canonicalName(parts[1])]; known &&
				(platform.Kind == TypePlatform || platform.Kind == TypeBuiltin) {
				continue // Explicit System prefixes cannot borrow a short schema/source alias.
			}
		}
		if _, known := semaResolveField(model, members.name, parts[i], make(map[string]bool)); known {
			return true
		}
	}
	return false
}

func semaQualifiedStaticReceiverPathKnown(model *semaTypeMemberView, currentType, receiver string) bool {
	parts := strings.Split(receiver, ".")
	if len(parts) < 2 {
		return false
	}
	for end := len(parts) - 1; end > 0; end-- {
		typeName := strings.Join(parts[:end], ".")
		resolvedType := resolveNestedTypeName(model, currentType, typeName)
		members, ok := model.lookup(normalizeName(resolvedType))
		if !ok || members.sobject {
			continue
		}
		first, ok := semaResolveFieldFor(model, members.name, parts[end], semaBehindType)
		if !ok || !hasModifier(first.member.Modifiers, "static") {
			continue
		}
		receiverType := first.member.Type
		for i := end + 1; i < len(parts); i++ {
			field, ok := semaResolveFieldFor(model, receiverType, parts[i], semaBehindValue)
			if !ok {
				return false
			}
			receiverType = field.member.Type
		}
		return true
	}
	return false
}

func semaPageReceiverPathKnown(receiver string) bool {
	root, name, ok := strings.Cut(strings.TrimSpace(receiver), ".")
	return ok && strings.EqualFold(root, "Page") && name != "" && !strings.Contains(name, ".")
}

func semaSObjectFieldTokenPath(receiver string) (string, string) {
	parts := strings.Split(strings.TrimSpace(receiver), ".")
	schemaQualified := len(parts) > 0 && strings.EqualFold(parts[0], "Schema")
	if schemaQualified {
		parts = parts[1:]
	}
	objectName, fieldName := "", ""
	switch {
	case len(parts) == 2:
		objectName, fieldName = parts[0], parts[1]
	case len(parts) == 3 && strings.EqualFold(parts[1], "fields"):
		objectName, fieldName = parts[0], parts[2]
	case len(parts) == 3 && strings.EqualFold(parts[1], "SObjectType") && !strings.EqualFold(parts[2], "fields") && !strings.EqualFold(parts[2], "fieldSets"):
		objectName, fieldName = parts[0], parts[2]
	case len(parts) == 4 && strings.EqualFold(parts[1], "SObjectType") && strings.EqualFold(parts[2], "fields"):
		objectName, fieldName = parts[0], parts[3]
	case len(parts) == 3 && strings.EqualFold(parts[0], "SObjectType") && strings.EqualFold(parts[2], "fields"):
		objectName = parts[1]
	case len(parts) == 4 && strings.EqualFold(parts[0], "SObjectType") && strings.EqualFold(parts[2], "fields"):
		objectName, fieldName = parts[1], parts[3]
	}
	return objectName, fieldName
}

func semaKnownSObjectFieldTokenPath(receiver string, model *semaTypeMemberView) bool {
	objectName, fieldName := semaSObjectFieldTokenPath(receiver)
	if objectName == "" || !semaSObjectExistsInModel(objectName, model) {
		return false
	}
	if fieldName == "" {
		return true
	}
	if _, ok := semaResolveField(model, objectName, fieldName, make(map[string]bool)); ok {
		return true
	}
	if !storage.IsKnownStandardObject(objectName) {
		return false
	}
	provider := semaStandardSObjectFieldProviderFor(objectName)
	if provider == nil {
		return false
	}
	_, ok := provider.lookup(fieldName)
	return ok
}

func semaKnownSObjectTypeTokenPath(receiver string, model *semaTypeMemberView) bool {
	parts := strings.Split(strings.TrimSpace(receiver), ".")
	if len(parts) > 0 && strings.EqualFold(parts[0], "Schema") {
		parts = parts[1:]
		if len(parts) == 1 {
			return semaSObjectExistsInModel(parts[0], model)
		}
	}
	switch {
	case len(parts) == 2 && strings.EqualFold(parts[0], "SObjectType"):
		return semaSObjectExistsInModel(parts[1], model)
	case len(parts) == 2 && strings.EqualFold(parts[1], "SObjectType"):
		return semaSObjectExistsInModel(parts[0], model)
	default:
		return false
	}
}

// Only an explicitly complete, non-partial inventory can prove a missing
// field set. Source files alone and dependency inventories do not close it.
func semaAbsentCapturedFieldSet(a *Analyzer, objectName, fieldSetName string, model *semaTypeMemberView) bool {
	canonical := objectName
	if members, ok := model.lookupName(objectName); ok && members.sobject {
		canonical = members.name
	}
	for _, object := range a.queryDeclaredObjects {
		if !strings.EqualFold(object.Name, objectName) && !strings.EqualFold(object.Name, canonical) {
			continue
		}
		if object.Partial || !object.FieldSetsComplete {
			return false
		}
		for _, known := range object.FieldSetNames {
			if strings.EqualFold(known, fieldSetName) || a.namespace != "" && strings.EqualFold(storage.StripNamespaceToken(a.namespace, known), storage.StripNamespaceToken(a.namespace, fieldSetName)) {
				return false
			}
		}
		return true
	}
	return false
}

func semaKnownSObjectFieldSetPath(receiver string, model *semaTypeMemberView) bool {
	parts := strings.Split(strings.TrimSpace(receiver), ".")
	if len(parts) > 0 && strings.EqualFold(parts[0], "Schema") {
		parts = parts[1:]
	}
	if len(parts) != 3 && len(parts) != 4 {
		return false
	}
	if !strings.EqualFold(parts[0], "SObjectType") || !strings.EqualFold(parts[2], "fieldSets") || !semaSObjectExistsInModel(parts[1], model) {
		return false
	}
	return len(parts) == 3 || semaFieldTokenPart(parts[3])
}

func semaSObjectExistsInModel(name string, model *semaTypeMemberView) bool {
	if model == nil {
		return false
	}
	if members, ok := model.lookup(normalizeName(name)); ok && members.sobject {
		return true
	}
	return isCommonSemaSObjectName(name) || vm.IsCommonSObjectTypeName(name)
}

// A provisional source-inferred shape is not proof that a qualifier is an
// SObject. Standard identities and original declared metadata provide that
// proof even when the object's field catalog is partial.
func semaSObjectIdentityEstablished(a *Analyzer, name string, model *semaTypeMemberView) bool {
	if storage.IsKnownStandardObject(name) || isCommonSemaSObjectName(name) || vm.IsCommonSObjectTypeName(name) {
		return true
	}
	if a == nil {
		return false
	}
	canonical := name
	if members, ok := model.lookupName(name); ok && members.sobject {
		canonical = members.name
		if isOutboundTemplateView(canonical) && members.completeSchemaSObject {
			return true
		}
	}
	for _, object := range a.queryDeclaredObjects {
		if strings.EqualFold(object.Name, name) || strings.EqualFold(object.Name, canonical) {
			return true
		}
	}
	return false
}

// A saved Schema.SObjectType.<custom object> read needs an object declared
// in metadata. A provisional object inferred from the read itself cannot
// satisfy it. Opaque package dependencies retain their own resolution.
func (a *Analyzer) missingCustomObjectDescribe(name, owner, namespace string, scope irSemaScope, model *semaTypeMemberView) (string, bool) {
	const prefix = "Schema.SObjectType."
	if len(name) <= len(prefix) || !strings.EqualFold(name[:len(prefix)], prefix) {
		return "", false
	}
	object := name[len(prefix):]
	if strings.Contains(object, ".") || !strings.HasSuffix(normalizeName(object), "__c") {
		return "", false
	}
	// NATIVE package_token_identity. Keep provisional local names in
	// anonymous Apex and check foreign tokens against the project schema.
	if a.declaredDescribeObjects == nil && (!scope.anonymous || !semaIsExternalManagedPackageAPIName(a.namespace, object)) {
		return "", false
	}
	if _, bound := scope.lookup("Schema"); bound {
		return "", false
	}
	resolved := resolveNestedTypeName(model, owner, "Schema")
	if receiver, known := model.lookupName(resolved); known && !receiver.platform &&
		semaDependencyAliasVisible(model, owner, resolved, receiver) {
		return "", false
	}
	if ns, tail, ok := strings.Cut(object, "__"); ok && strings.Contains(tail, "__") && a.opaqueDeps[normalizeName(ns)] {
		return "", false
	}
	if semaSObjectIdentityEstablished(a, object, model) {
		return "", false
	}
	var declared storage.OrgState
	if a.declaredDescribeObjects != nil {
		declared = a.declaredDescribeObjects()
	} else {
		declared = a.buildDeclaredDescribeObjects()
	}
	// The caller's namespace can supply a match even when the lookup in the
	// org namespace is ambiguous. Only the declared object names are needed.
	if namespace != "" && namespace != declared.Namespace {
		org := declared
		org.Namespace = namespace
		if _, ok := storage.ResolveObjectName(org, object); ok {
			return "", false
		}
	}
	_, exists := storage.ResolveObjectName(declared, object)
	if exists {
		return "", false
	}
	return object, true
}

func semaMissingSObjectFieldsObject(a *Analyzer, name string, scope irSemaScope, model *semaTypeMemberView) (string, bool) {
	if _, scoped := scope.lookup("Schema"); scoped || semaProjectTypeShadowsPlatform(model, "Schema") {
		return "", false
	}
	if strings.Count(name, ".") < 3 {
		return "", false
	}
	parts := strings.Split(strings.TrimSpace(name), ".")
	if len(parts) < 4 || !strings.EqualFold(parts[0], "Schema") || !strings.EqualFold(parts[1], "SObjectType") || !strings.EqualFold(parts[3], "fields") {
		return "", false
	}
	if semaSObjectExistsInModel(parts[2], model) {
		members, indexed := model.lookup(normalizeName(parts[2]))
		if a == nil || !indexed || !members.partialSObject || storage.IsKnownStandardObject(parts[2]) {
			return "", false
		}
		// Named analysis may infer a partial object from this very source
		// reference. Only declared metadata establishes its existence.
		for _, object := range a.queryDeclaredObjects {
			if strings.EqualFold(object.Name, parts[2]) || strings.EqualFold(object.Name, members.name) {
				return "", false
			}
		}
	}
	return strings.Join(parts[:4], "."), true
}

// Resolve a local nested interface only when its complete declaration is known.
func semaLocalNestedInterfaceReceiver(model *semaTypeMemberView, currentType, receiver string) (typeMembers, bool) {
	if len(strings.Split(receiver, ".")) != 2 {
		return typeMembers{}, false
	}
	nestedType := resolveNestedTypeName(model, currentType, receiver)
	members, ok := model.lookupName(nestedType)
	if !ok || members.nestingDepth <= 0 || !semaCompleteLocalInterface(model, members, make(map[string]bool)) {
		return typeMembers{}, false
	}
	return members, true
}

func semaCompleteLocalInterface(model *semaTypeMemberView, members typeMembers, seen map[string]bool) bool {
	key := normalizeName(members.name)
	if key == "" || seen[key] || members.platform || members.dependency || members.kind != apexast.DeclarationInterface || members.superClass != "" {
		return false
	}
	seen[key] = true
	defer delete(seen, key)
	for _, parent := range members.interfaces {
		parent = resolveNestedTypeName(model, members.name, parent)
		parentMembers, ok := model.lookupName(parent)
		if !ok || !semaCompleteLocalInterface(model, parentMembers, seen) {
			return false
		}
	}
	return true
}

// NATIVE DynamicDataCapture does not exist before API 62, so its static
// field-map token is a missing variable: g2p_vmcore/org.tsv:173 anonymous 50.0.
func semaPreIntroductionDynamicDataFields(name, api string, scope irSemaScope, model *semaTypeMemberView) (string, bool) {
	parts := strings.Split(strings.TrimSpace(name), ".")
	if len(parts) < 4 || !strings.EqualFold(parts[0], "Schema") || !strings.EqualFold(parts[1], "SObjectType") ||
		!strings.EqualFold(parts[2], "DynamicDataCapture") || !strings.EqualFold(parts[3], "fields") {
		return "", false
	}
	if _, scoped := scope.lookup("Schema"); scoped || semaProjectTypeShadowsPlatform(model, "Schema") {
		return "", false
	}
	if major, ok := apexversion.Major(api); !ok || major >= 62 {
		return "", false
	}
	return strings.Join(parts[:4], "."), true
}
