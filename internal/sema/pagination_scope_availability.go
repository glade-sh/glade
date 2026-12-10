package sema

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// G3-34 and G3-39 admit these type references in saved declarations.
// Direct construction keeps its separate availability check.
func observedSavedPaginationTypeReference(version, typeKey string) bool {
	switch typeKey {
	case "database.paginationcursor", "database.cursorfetchresult",
		"system.database.paginationcursor", "system.database.cursorfetchresult":
		return apexversion.AtLeast(version, 50) && apexversion.Before(version, 69)
	default:
		return false
	}
}

type paginationScope uint8

const (
	paginationLoose paginationScope = iota
	paginationLegacyMethod
	paginationClass
	paginationTrigger
)

// Resolve eligibility from this declaration's source occurrence. A type name
// alone can also identify declarations in other files or a same-named trigger.
func savedPaginationDeclaration(index *typesys.Index, typ typesys.TypeSymbol) bool {
	if typ.Dependency || !semaNamedApexSourceType(typ) {
		return false
	}
	return typ.IsTest || hasAnnotation(typ.Annotations, "IsTest") ||
		(typ.HasSourceSnapshot() && apexversion.Before(typ.EffectiveAPIVersion, 66) &&
			!apexversion.Before(typ.RequestedAPIVersion, 49) && paginationHasCompanionMetadata(index, typ))
}

func paginationDeclarationView(model *semaTypeMemberView, index *typesys.Index, typ typesys.TypeSymbol) *semaTypeMemberView {
	if model == nil || !savedPaginationDeclaration(index, typ) {
		return model
	}
	view := *model
	view.savedPaginationReferences = true
	return &view
}

func paginationHasCompanionMetadata(index *typesys.Index, typ typesys.TypeSymbol) bool {
	metadata, _ := index.ApexMetadataForType(typ)
	return metadata.Present
}

func paginationBodyScope(index *typesys.Index, typ typesys.TypeSymbol, member typesys.MemberSymbol) paginationScope {
	// The catalog covers ordinary cursor calls from API 66. Saved Aura actions
	// still need the native return-conversion diagnostic.
	if !apexversion.Before(typ.EffectiveAPIVersion, 66) && !hasAnnotation(member.Annotations, "AuraEnabled") {
		return paginationLoose
	}
	if !paginationHasCompanionMetadata(index, typ) {
		return paginationLoose
	}
	if apexversion.Before(typ.RequestedAPIVersion, 49) {
		// Preserve the original pre-61 method observations through the API
		// floor without granting the newer saved type and signature rules.
		if member.Kind == apexast.DeclarationMethod && apexversion.Before(typ.EffectiveAPIVersion, 61) {
			return paginationLegacyMethod
		}
		return paginationLoose
	}
	if member.Kind == apexast.DeclarationTrigger {
		if typ.EffectiveAPIVersion == "65.0" {
			return paginationTrigger
		}
		return paginationLoose
	}
	return paginationClass
}

func savedPaginationReferenceScope(model *semaTypeMemberView, reference string) bool {
	if model == nil || model.anonymous || semaProjectTypeShadowsPlatform(model, reference) {
		return false
	}
	switch model.savedPaginationBody {
	case paginationClass:
		return true
	case paginationTrigger:
		return strings.EqualFold(semaCanonicalPlatformAlias(reference), "Database.CursorFetchResult")
	}
	return model.savedPaginationReferences
}

func isSavedPaginationMethod(member typesys.MemberSymbol, model *semaTypeMemberView) bool {
	return member.Kind == apexast.DeclarationMethod && model != nil &&
		(model.savedPaginationBody == paginationClass || model.savedPaginationBody == paginationLegacyMethod)
}

func observedPaginationSourceCallCandidate(typ typesys.TypeSymbol, member typesys.MemberSymbol, receiver, method, mode string, model *semaTypeMemberView) bool {
	receiver, method = paginationSourceCallParts(receiver, method)
	version := typ.EffectiveAPIVersion
	if !apexversion.AtLeast(version, 50) || !apexversion.Before(version, 66) {
		return false
	}
	savedClass := semaNamedApexSourceType(typ)
	savedTest := typ.IsTest && savedClass
	savedMethod := isSavedPaginationMethod(member, model)
	deployedMethod := savedMethod && model.savedPaginationBody == paginationClass
	switch normalizeName(method) {
	case "getpaginationcursor", "getpaginationcursorwithbinds":
		return mode == "class" && (strings.EqualFold(receiver, "Database") || strings.EqualFold(receiver, "System.Database")) &&
			(savedMethod || savedTest || apexversion.AtLeast(version, 61) || (savedClass && strings.EqualFold(receiver, "System.Database")) ||
				publicTransientPaginationInstance(typ, member) ||
				strings.EqualFold(method, "getpaginationcursor") && transientPaginationInstance(typ, member) ||
				observedEarlySavedPaginationCall(typ, member, method, model))
	case "getapexpaginationcursors", "getapexpaginationcursorrows":
		observedSource := savedTest || savedMethod || publicTransientPaginationInstance(typ, member)
		return mode == "class" && apexversion.Before(version, 62) &&
			((observedSource && strings.EqualFold(semaCanonicalPlatformAlias(receiver), "Limits")) ||
				(savedClass && strings.EqualFold(receiver, "System.Limits")))
	case "getnumrecords", "fetchpage":
		savedCount := savedClass && strings.EqualFold(method, "getNumRecords") && apexversion.AtLeast(version, 61)
		savedFetch := savedMethod && strings.EqualFold(method, "fetchPage")
		return mode == "instance" && strings.EqualFold(semaCanonicalPlatformAlias(receiver), "Database.PaginationCursor") &&
			(deployedMethod || savedTest || version == "62.0" || savedCount || savedFetch ||
				observedEarlySavedPaginationCall(typ, member, method, model))
	case "getrecords":
		return mode == "instance" && strings.EqualFold(semaCanonicalPlatformAlias(receiver), "Database.CursorFetchResult") && (deployedMethod || savedTest || version == "62.0")
	case "getnextindex", "getnumdeletedrecords":
		return (deployedMethod || savedTest) && mode == "instance" && strings.EqualFold(semaCanonicalPlatformAlias(receiver), "Database.CursorFetchResult")
	case "clone":
		if mode != "instance" {
			return false
		}
		cursor := semaCanonicalPlatformAlias(receiver)
		return (deployedMethod && (strings.EqualFold(cursor, "Database.PaginationCursor") || strings.EqualFold(cursor, "Database.CursorFetchResult"))) ||
			(model != nil && model.savedPaginationBody == paginationTrigger && strings.EqualFold(cursor, "Database.CursorFetchResult"))
	default:
		return false
	}
}

// Call analysis can retain System as the receiver and the type in the callee.
func paginationSourceCallParts(receiver, method string) (string, string) {
	if strings.EqualFold(receiver, "System") {
		if owner, member, ok := splitSemaMethodPath(method); ok {
			return receiver + "." + owner, member
		}
	}
	return receiver, method
}

func observedPaginationSourceCall(typ typesys.TypeSymbol, member typesys.MemberSymbol, receiver, method string, argTypes []string, systemModeOrCountRead bool, mode string, model *semaTypeMemberView) bool {
	if !observedPaginationSourceCallCandidate(typ, member, receiver, method, mode, model) {
		return false
	}
	_, method = paginationSourceCallParts(receiver, method)
	method = normalizeName(method)
	var surfaces []string
	switch method {
	case "getpaginationcursorwithbinds":
		if len(argTypes) != 3 || !strings.EqualFold(semaCanonicalPlatformAlias(argTypes[0]), "String") ||
			!strings.EqualFold(semaCanonicalPlatformAlias(argTypes[2]), "AccessLevel") ||
			semaProjectTypeShadowsPlatform(model, argTypes[2]) {
			return false
		}
		base, parameters := semaGenericBaseAndArgs(semaCanonicalPlatformAlias(argTypes[1]))
		if !strings.EqualFold(base, "Map") || len(parameters) != 2 ||
			!strings.EqualFold(parameters[0], "String") || !strings.EqualFold(parameters[1], "Object") {
			return false
		}
		// The generated catalog represents the AccessLevel parameter as Object;
		// the typed platform view also exposes the AccessLevel signature.
		for _, owner := range []string{"database", "system.database"} {
			surfaces = append(surfaces, "apex:"+owner,
				"apex:"+owner+".getpaginationcursorwithbinds(string,map,object)",
				"apex:"+owner+".getpaginationcursorwithbinds(string,map,accesslevel)")
		}
	case "getpaginationcursor":
		if len(argTypes) < 1 || len(argTypes) > 2 || !strings.EqualFold(semaCanonicalPlatformAlias(argTypes[0]), "String") {
			return false
		}
		if len(argTypes) == 1 && transientPaginationInstance(typ, member) && !publicTransientPaginationInstance(typ, member) && !apexversion.AtLeast(typ.EffectiveAPIVersion, 61) {
			return false
		}
		signature := "getpaginationcursor(string)"
		if len(argTypes) == 2 {
			if !apexversion.AtLeast(typ.EffectiveAPIVersion, 61) && !transientPaginationInstance(typ, member) &&
				!observedEarlySavedPaginationCall(typ, member, method, model) &&
				!(systemModeOrCountRead && isSavedPaginationMethod(member, model)) {
				return false
			}
			second := semaCanonicalPlatformAlias(argTypes[1])
			savedInteger := typ.IsTest && hasModifier(member.Modifiers, "testMethod") && strings.EqualFold(second, "Integer")
			if (!strings.EqualFold(second, "AccessLevel") && !savedInteger) || semaProjectTypeShadowsPlatform(model, argTypes[1]) {
				return false
			}
			signature = "getpaginationcursor(string,object)"
		}
		for _, owner := range []string{"database", "system.database"} {
			surfaces = append(surfaces, "apex:"+owner, "apex:"+owner+"."+signature)
		}
	case "fetchpage":
		if len(argTypes) != 2 || !strings.EqualFold(semaCanonicalPlatformAlias(argTypes[0]), "Integer") ||
			!strings.EqualFold(semaCanonicalPlatformAlias(argTypes[1]), "Integer") {
			return false
		}
		surfaces = []string{"apex:database.paginationcursor", "apex:database.paginationcursor.fetchpage(integer,integer)"}
	case "getnumrecords":
		if len(argTypes) != 0 {
			return false
		}
		surfaces = []string{"apex:database.paginationcursor", "apex:database.paginationcursor.getnumrecords()"}
	case "clone":
		if len(argTypes) != 0 {
			return false
		}
		owner := normalizeName(semaCanonicalPlatformAlias(receiver))
		surfaces = []string{"apex:" + owner, "apex:" + owner + ".clone()"}
	case "getrecords", "getnextindex", "getnumdeletedrecords":
		if len(argTypes) != 0 {
			return false
		}
		surfaces = []string{"apex:database.cursorfetchresult", "apex:database.cursorfetchresult." + method + "()"}
	case "getapexpaginationcursors", "getapexpaginationcursorrows":
		if len(argTypes) != 0 {
			return false
		}
		surfaces = []string{"apex:system.limits", "apex:system.limits." + method + "()"}
	}
	for _, surface := range surfaces {
		if semaPlatformExplicitlyUnsupported(surface) {
			return false
		}
	}
	return true
}

// At APIs 50–60 the deployed ApexClass captures use the access-level factory
// in a test class and read getNumRecords in nested instance helpers. Saved helpers, property accessors,
// and static initializers compile the bound factory. Loose declarations retain their existing gates.
func observedEarlySavedPaginationCall(typ typesys.TypeSymbol, member typesys.MemberSymbol, method string, model *semaTypeMemberView) bool {
	if !apexversion.Before(typ.EffectiveAPIVersion, 61) {
		return false
	}
	if semaStaticInitializer(member) {
		return model != nil && model.savedPaginationBody == paginationClass && strings.EqualFold(method, "getPaginationCursorWithBinds")
	}
	if !isSavedPaginationMethod(member, model) {
		return false
	}
	nestedInstance := typ.NestingDepth > 0 && !hasModifier(member.Modifiers, "static")
	switch normalizeName(method) {
	case "getpaginationcursorwithbinds":
		return true
	case "getpaginationcursor":
		return (typ.IsTest && !semaStaticInitializer(member)) || nestedInstance
	case "getnumrecords":
		return nestedInstance
	default:
		return false
	}
}

// The text checker sees the inner factory separately. Verify that its result
// is the direct receiver of the zero-argument count read, just as the IR does.
func cursorFactoryCountFollows(source string, calleeEnd int) bool {
	args, ok := callArgumentsAt(source, calleeEnd)
	if !ok || len(args) != 2 {
		return false
	}
	pos := args[1].end
	for _, token := range []string{")", ".", "getNumRecords", "(", ")"} {
		pos = semaQueryStart(source, pos)
		if len(source)-pos < len(token) || !strings.EqualFold(source[pos:pos+len(token)], token) {
			return false
		}
		pos += len(token)
	}
	return true
}

func invalidPaginationCountArity(model *semaTypeMemberView, receiver, method, mode string, argc int) bool {
	if argc == 0 || mode != "instance" || !strings.EqualFold(method, "getNumRecords") ||
		!strings.EqualFold(semaCanonicalPlatformAlias(receiver), "Database.PaginationCursor") {
		return false
	}
	members, _, ok := semaLookupTypeMembers(model, receiver)
	return ok && members.platform
}

func paginationCountArityDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, receiver, method string, args []string, start, end int, source string) diagnostic.Diagnostic {
	d := collectionCallDiagnostic(typ, member, method, len(args), start, end, source)
	if apexversion.Before(typ.EffectiveAPIVersion, 66) {
		d = unsupportedLocalFeatureDiagnostic(typ, member, receiver+"."+method, start, end, source)
	}
	d.NativeMessage = "Method does not exist or incorrect signature: void getNumRecords(" + strings.Join(args, ", ") + ") from the type Database.PaginationCursor"
	return d
}

func (model *semaTypeMemberView) allowsSavedNestedCursorLocal(owner, spelling string) bool {
	return model != nil && model.savedNestedCursorLocal && strings.EqualFold(spelling, "Database.PaginationCursor") &&
		!semaProjectTypeShadowsPlatform(model, "Database") && semaLexicalShadowingInner(model, owner, "Database") == ""
}

// g2p_saved_pagination reports the resolved owner on missing bare factories
// and the three-argument Database.getPaginationCursor rejection.
func (a *Analyzer) paginationFactoryDiagnostic(d diagnostic.Diagnostic, typ typesys.TypeSymbol, receiver, method, mode string, args []ir.Expr, scope irSemaScope, model *semaTypeMemberView) diagnostic.Diagnostic {
	if d.NativeMessage != "" || !strings.EqualFold(method, "getPaginationCursor") && !strings.EqualFold(method, "getPaginationCursorWithBinds") {
		return d
	}
	if scope.anonymous || !semaNamedApexSourceType(typ) || !apexversion.AtLeast(typ.EffectiveAPIVersion, 50) || !apexversion.Before(typ.EffectiveAPIVersion, 69) {
		return d
	}
	if mode != "implicit" {
		if mode != "class" || !strings.EqualFold(receiver, "Database") || !strings.EqualFold(method, "getPaginationCursor") || len(args) != 3 {
			return d
		}
		receiver = "Database"
	}
	argTypes := irCallArgTypes(a, args, scope, model, typ.Name)
	if semaArgTypesContainUnknown(argTypes) {
		return d
	}
	for i, arg := range argTypes {
		if strings.EqualFold(semaCanonicalPlatformAlias(arg), "AccessLevel") && !semaProjectTypeShadowsPlatform(model, arg) {
			argTypes[i] = "System.AccessLevel"
		} else {
			argTypes[i] = strings.ReplaceAll(arg, ", ", ",")
		}
	}
	d.NativeMessage = fmt.Sprintf("Method does not exist or incorrect signature: void %s(%s) from the type %s", method, strings.Join(argTypes, ", "), receiver)
	return d
}

// R3G1-12 invoked these signatures from a public method of a public transient class.
func publicTransientPaginationInstance(typ typesys.TypeSymbol, member typesys.MemberSymbol) bool {
	return transientPaginationInstance(typ, member) && hasModifier(typ.Modifiers, "public") && hasModifier(member.Modifiers, "public")
}

func transientPaginationInstance(typ typesys.TypeSymbol, member typesys.MemberSymbol) bool {
	return hasModifier(typ.Modifiers, vm.AnonymousClassModifier) && !hasModifier(member.Modifiers, "static")
}

// The saved Aura negative controls report the record-to-cursor conversion at
// the return statement. The caller has already rejected the assignment.
func paginationActionReturnConversion(typ typesys.TypeSymbol, member typesys.MemberSymbol, target, value string, model *semaTypeMemberView) string {
	if model == nil || model.savedPaginationBody != paginationClass ||
		!(apexversion.Range{Since: 50, Until: 69}).Allows(typ.RequestedAPIVersion) ||
		!strings.EqualFold(semaCanonicalPlatformAlias(target), "Database.PaginationCursor") ||
		!hasAnnotation(member.Annotations, "AuraEnabled") {
		return ""
	}
	from, found := model.lookupName(value)
	if !found || !from.sobject {
		return ""
	}
	if to, found := model.lookupName(target); found && !to.platform {
		return ""
	}
	return "Illegal conversion from " + from.name + " to Database.PaginationCursor"
}

// paginationSystemMode resolves the enum constant used by the two-argument factory.
func paginationSystemMode(arg ir.Expr, scope irSemaScope, currentType string, model *semaTypeMemberView) bool {
	path, ok := semaIRExprTypeReceiverPath(arg)
	if !ok {
		return false
	}
	owner, value, ok := splitSemaMethodPath(path)
	if !ok || !strings.EqualFold(value, "SYSTEM_MODE") || !strings.EqualFold(semaCanonicalPlatformAlias(owner), "AccessLevel") {
		return false
	}
	root, _, _ := strings.Cut(owner, ".")
	_, scoped := scope.lookup(root)
	return !scoped && !semaProjectTypeShadowsPlatform(model, root) && semaLexicalShadowingInner(model, currentType, root) == ""
}

// A saved call with an invalid signature resolves the factory name even at API
// versions where the general catalog lacks the overload. Keep the editor code
// and attach the actual compiler signature for native-facing consumers.
func paginationFactorySignatureCandidate(receiver, method, mode string, argc int) bool {
	if argc < 3 || mode != "class" || !strings.EqualFold(semaCanonicalPlatformAlias(receiver), "Database") {
		return false
	}
	return strings.EqualFold(method, "getPaginationCursor") ||
		strings.EqualFold(method, "getPaginationCursorWithBinds")
}

func paginationFactorySignatureDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, receiver, method string, argTypes []string, model *semaTypeMemberView, start, end int, source string) (diagnostic.Diagnostic, bool) {
	// The three-argument bound factory takes an access level. Its catalog
	// entry also lists Object, which would admit the captured Integer call.
	if strings.EqualFold(method, "getPaginationCursorWithBinds") && len(argTypes) == 3 {
		if !strings.EqualFold(semaCanonicalAssignableType(argTypes[0]), "String") ||
			!strings.EqualFold(semaCanonicalAssignableType(argTypes[1]), "Map<String,Object>") ||
			!strings.EqualFold(semaCanonicalAssignableType(argTypes[2]), "Integer") {
			return diagnostic.Diagnostic{}, false
		}
	}
	d := collectionCallDiagnostic(typ, member, method, len(argTypes), start, end, source)
	if semaPlatformTypeUnavailableInModel(typ.EffectiveAPIVersion, receiver, model) || semaPlatformMemberUnavailable(typ.EffectiveAPIVersion, receiver, method) {
		d = unsupportedLocalFeatureDiagnostic(typ, member, receiver+"."+method, start, end, source)
	}
	if !semaArgTypesContainUnknown(argTypes) {
		for i, arg := range argTypes {
			argTypes[i] = semaCanonicalAssignableType(arg)
			if strings.EqualFold(argTypes[i], "AccessLevel") && !semaProjectTypeShadowsPlatform(model, arg) {
				argTypes[i] = "System.AccessLevel"
			}
		}
		d.NativeMessage = fmt.Sprintf("Method does not exist or incorrect signature: void %s(%s) from the type Database", method, strings.Join(argTypes, ", "))
	}
	return d, true
}
