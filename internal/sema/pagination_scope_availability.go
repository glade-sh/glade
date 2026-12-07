package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// The fetch-surface sweep records these type references as saved-test
// declarations. Direct construction keeps its separate availability check.
func observedSavedPaginationTypeReference(version, typeKey string) bool {
	switch typeKey {
	case "database.paginationcursor", "database.cursorfetchresult",
		"system.database.paginationcursor", "system.database.cursorfetchresult":
		return apexversion.AtLeast(version, 50) && apexversion.Before(version, 69)
	default:
		return false
	}
}

// At APIs 50–68 the saved-test cursor construction and fetch sweeps
// cover the one-argument and bound factories, cursor readers and counters.
// G3-26 also covers System-qualified factories and counters in ordinary saved classes.
func observedPaginationSourceCallCandidate(typ typesys.TypeSymbol, member typesys.MemberSymbol, receiver, method, mode string, model *semaTypeMemberView) bool {
	receiver, method = paginationSourceCallParts(receiver, method)
	version := typ.EffectiveAPIVersion
	if !apexversion.AtLeast(version, 50) || !apexversion.Before(version, 66) {
		return false
	}
	savedClass := semaNamedApexSourceType(typ)
	savedTest := typ.IsTest && savedClass
	switch normalizeName(method) {
	case "getpaginationcursor", "getpaginationcursorwithbinds":
		return mode == "class" && (strings.EqualFold(receiver, "Database") || strings.EqualFold(receiver, "System.Database")) &&
			(savedTest || apexversion.AtLeast(version, 61) || (savedClass && strings.EqualFold(receiver, "System.Database")) ||
				publicTransientPaginationInstance(typ, member) ||
				strings.EqualFold(method, "getpaginationcursor") && transientPaginationInstance(typ, member) ||
				observedSavedPaginationMethod(typ, member, method, model))
	case "getapexpaginationcursors", "getapexpaginationcursorrows":
		observedSource := savedTest || publicTransientPaginationInstance(typ, member) || observedSavedPaginationMethod(typ, member, method, model)
		return mode == "class" && apexversion.Before(version, 62) &&
			((observedSource && strings.EqualFold(semaCanonicalPlatformAlias(receiver), "Limits")) ||
				(savedClass && strings.EqualFold(receiver, "System.Limits")))
	case "getnumrecords", "fetchpage":
		savedCount := savedClass && strings.EqualFold(method, "getNumRecords") && apexversion.AtLeast(version, 61)
		return mode == "instance" && strings.EqualFold(semaCanonicalPlatformAlias(receiver), "Database.PaginationCursor") &&
			(savedTest || version == "62.0" || savedCount ||
				observedSavedPaginationMethod(typ, member, method, model))
	case "getrecords":
		return mode == "instance" && strings.EqualFold(semaCanonicalPlatformAlias(receiver), "Database.CursorFetchResult") && (savedTest || version == "62.0")
	case "getnextindex", "getnumdeletedrecords":
		return savedTest && mode == "instance" && strings.EqualFold(semaCanonicalPlatformAlias(receiver), "Database.CursorFetchResult")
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

func observedPaginationSourceCall(typ typesys.TypeSymbol, member typesys.MemberSymbol, receiver, method string, argTypes []string, systemMode bool, mode string, model *semaTypeMemberView) bool {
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
			if apexversion.Before(typ.EffectiveAPIVersion, 61) && !transientPaginationInstance(typ, member) {
				if !observedSavedPaginationMethod(typ, member, method, model) {
					return false
				}
				// The ordinary-method two-argument receipt uses SYSTEM_MODE.
				// Earlier test and nested-instance receipts also cover USER_MODE.
				nestedInstance := typ.NestingDepth > 0 && !hasModifier(member.Modifiers, "static")
				if !typ.IsTest && !nestedInstance && !systemMode {
					return false
				}
			}
			if !strings.EqualFold(semaCanonicalPlatformAlias(argTypes[1]), "AccessLevel") || semaProjectTypeShadowsPlatform(model, argTypes[1]) {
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

// g2p_pagination covers factories and fetchPage in deployed methods. Companion
// metadata distinguishes these saved methods from loose declarations.
func observedSavedPaginationMethod(typ typesys.TypeSymbol, member typesys.MemberSymbol, method string, model *semaTypeMemberView) bool {
	if model == nil || !model.savedMethodBeforeAPI62 {
		return false
	}
	switch normalizeName(method) {
	case "getpaginationcursorwithbinds", "getpaginationcursor", "fetchpage", "getapexpaginationcursors", "getapexpaginationcursorrows":
		return true
	case "getnumrecords":
		return typ.NestingDepth > 0 && !hasModifier(member.Modifiers, "static")
	default:
		return false
	}
}

// R3G1-12 invoked these signatures from a public method of a public transient class.
func publicTransientPaginationInstance(typ typesys.TypeSymbol, member typesys.MemberSymbol) bool {
	return transientPaginationInstance(typ, member) && hasModifier(typ.Modifiers, "public") && hasModifier(member.Modifiers, "public")
}

func transientPaginationInstance(typ typesys.TypeSymbol, member typesys.MemberSymbol) bool {
	return hasModifier(typ.Modifiers, vm.AnonymousClassModifier) && !hasModifier(member.Modifiers, "static")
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
