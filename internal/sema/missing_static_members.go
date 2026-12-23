package sema

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// projectTypePath follows a written path from a class, interface or enum of the
// project through its nested types. It returns the last type and the number of
// path parts that name types. bound tells that a variable has the name of the
// first part: Apex resolves a variable before a type.
func (a *Analyzer) projectTypePath(typ typesys.TypeSymbol, parts []string, bound bool, model *semaTypeMemberView) (typeMembers, int) {
	root := parts[0]
	if bound || model == nil || model.anonymous || semaQualifierNamesKnownNamespace(a, root) || enclosingSuperclassMissing(model, typ.Name) {
		return typeMembers{}, 0
	}
	owner, found := a.scopedNestedType(model, typ.Name, root)
	if !found {
		// A bare name reaches top-level types only.
		owner, found = model.lookupName(root)
		found = found && strings.EqualFold(owner.name, root)
	}
	project := func(members typeMembers) bool {
		return !members.platform && !members.dependency && !members.sobject && slices.Contains([]apexast.DeclarationKind{
			apexast.DeclarationClass, apexast.DeclarationInterface, apexast.DeclarationEnum}, members.kind)
	}
	// A class of another SFDX project says nothing about this one's names.
	if !found || !project(owner) || !closedProjectType(model, owner) || !semaSourceTypeInCallingScope(model, typ.Name, owner) {
		return typeMembers{}, 0
	}
	// A class with the name of an object the org has was not captured.
	if _, standard := storage.ResolveKnownStandardObjectName(root); standard && !semaStandardObjectAbsentFromShape(model.state.base.orgShapeFeatures, root, a.queryDeclaredObjects...) {
		return typeMembers{}, 0
	}
	count := 1
	for ; count < len(parts); count++ {
		name := strings.TrimSpace(parts[count])
		// A static variable of the class comes before its nested type of the
		// same name. An instance or inherited variable does not.
		if field, declared := owner.fields[normalizeName(name)]; declared && hasModifier(field.Modifiers, "static") {
			if nested, found := model.lookupName(owner.name + "." + name); found && strings.EqualFold(nested.name, owner.name+"."+name) {
				return typeMembers{}, 0
			}
			break
		}
		nested, found := model.lookupName(owner.name + "." + name)
		if !found && count == 1 {
			// A nested class may have the name of a namespace too.
			inNamespace := root + "." + name
			if strings.EqualFold(root, "System") {
				inNamespace = name
			}
			if members, known := model.lookupName(inNamespace); known && members.platform {
				return typeMembers{}, 0
			}
		}
		// A platform namespace shares its name with the class: the path goes
		// on to a type of the namespace, or to an object of the org.
		if found && nested.platform || count == 1 && !(found && project(nested)) && strings.EqualFold(root, "Schema") && a.schemaPathObject(name, model) {
			return typeMembers{}, 0
		}
		// A class that names itself also reaches its inherited nested types
		// on the way to a variable, but not as the end of the path.
		if !found && count < len(parts)-1 && strings.EqualFold(owner.name, typ.Name) && !strings.Contains(typ.Name, ".") {
			nested, found = a.scopedNestedType(model, owner.name, name)
		}
		if !found || !project(nested) {
			break
		}
		owner = nested
	}
	return owner, count
}

// schemaPathObject tells whether the org has, or may have, an object that a
// path names after Schema.
func (a *Analyzer) schemaPathObject(name string, model *semaTypeMemberView) bool {
	if _, standard := storage.ResolveKnownStandardObjectName(name); standard || strings.EqualFold(name, "AggregateResult") {
		return true
	}
	if slices.ContainsFunc(a.queryDeclaredObjects, func(object schema.Object) bool { return strings.EqualFold(object.Name, name) }) {
		return true
	}
	// The records of the changes, shares, history and feed of an object.
	for _, suffix := range []string{"ChangeEvent", "Share", "History", "Feed"} {
		if base := len(name) - len(suffix); base > 0 && strings.EqualFold(name[base:], suffix) {
			if strings.HasSuffix(name[:base], "__") {
				return a.schemaPathObject(name[:base]+"c", model)
			}
			return a.schemaPathObject(name[:base], model)
		}
	}
	return strings.Contains(name, "__") && !model.state.base.customSchemaClosed
}

// enclosingSuperclassMissing tells whether a class or a class around it has a
// superclass that is not known.
func enclosingSuperclassMissing(model *semaTypeMemberView, name string) bool {
	for name != "" {
		if semaTypeHasMissingSuperclass(model, name, make(map[string]bool)) {
			return true
		}
		name = name[:max(strings.LastIndexByte(name, '.'), 0)]
	}
	return false
}

// closedProjectType tells whether every member of a type is known: one source
// file declares it, and the same holds for its superclasses in the project.
func closedProjectType(model *semaTypeMemberView, owner typeMembers) bool {
	for range 16 {
		if _, unique := model.state.base.sourceScopeByAlias[normalizeName(owner.name)]; !unique {
			return false
		}
		if owner.superClass == "" {
			return true
		}
		super, found := model.lookupName(resolveNestedTypeName(model, owner.name, owner.superClass))
		if !found || super.dependency {
			return false
		}
		if super.platform {
			return true
		}
		owner = super
	}
	return false
}

// rootBound tells whether a variable has the name of the first part of a path.
func (scope irSemaScope) rootBound(path string) bool {
	root, _, _ := strings.Cut(path, ".")
	_, scoped := scope.lookup(root)
	return scope.anonymous || scoped || scope.hasNonFieldBinding(root)
}

// missingStaticMember reports a member that a class, interface or enum of the
// project does not have. The org names only the member when nothing follows it.
// Otherwise it names the path from its start: up to the member, or all of the
// path before the method in a call.
//
// NATIVE missing_static_members internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func (a *Analyzer) missingStaticMember(typ typesys.TypeSymbol, path string, receiver bool, scope irSemaScope, model *semaTypeMemberView, from int, source string) (diagnostic.Diagnostic, bool) {
	parts := strings.Split(path, ".")
	owner, types := a.projectTypePath(typ, parts, scope.rootBound(path), model)
	if types == 0 || types == len(parts) {
		return diagnostic.Diagnostic{}, false
	}
	// A class literal finds its type without the unknown end of the path.
	if slices.ContainsFunc(parts[types:], func(part string) bool { return strings.EqualFold(strings.TrimSpace(part), "class") }) {
		return diagnostic.Diagnostic{}, false
	}
	// A constant of an enum has no variables.
	if !receiver && types == len(parts)-2 && enumConstant(owner, parts[types]) {
		types++
		owner = typeMembers{}
	}
	name := strings.TrimSpace(parts[types])
	// A static variable belongs to its own class: neither a subclass nor a
	// nested type has it. An instance variable is not a member of the type.
	if field, declared := owner.fields[normalizeName(name)]; declared && (owner.kind == apexast.DeclarationEnum || hasModifier(field.Modifiers, "static")) {
		return diagnostic.Diagnostic{}, false
	}
	reported := parts[:types+1]
	if receiver {
		reported = parts
	}
	missing := strings.Join(reported, ".")
	start, end, found := semaIRNameSpan(source, from, missing)
	if !found || memberOfExpression(source, start) {
		return diagnostic.Diagnostic{}, false
	}
	if !receiver && types == len(parts)-1 {
		missing, start = name, end-len(name)
	}
	return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA013",
		Message: "Variable does not exist: " + strings.Join(reported, "."), NativeMessage: "Variable does not exist: " + missing,
		File: typ.File, Range: semaRange(source, start, end), HasNativeTokenRange: true}, true
}

// missingStaticMethod reports a call of a method that a class, interface or
// enum of the project does not have. handled is true when the call reaches a
// static method of a type around the receiver.
func (a *Analyzer) missingStaticMethod(typ typesys.TypeSymbol, member typesys.MemberSymbol, receiver, method string, args []string, bound bool, model *semaTypeMemberView, from int, source string) (missing []diagnostic.Diagnostic, handled bool) {
	parts := strings.Split(receiver, ".")
	owner, types := a.projectTypePath(typ, parts, bound, model)
	value := types == len(parts)-1 && enumConstant(owner, parts[types])
	if types == 0 || types != len(parts) && !value || semaArgTypesContainUnknown(args) {
		return nil, false
	}
	first, end, found := semaIRNameSpan(source, from, receiver+"."+method)
	if !found || memberOfExpression(source, first) {
		return nil, false
	}
	start := end - len(method)
	report := func(native string) ([]diagnostic.Diagnostic, bool) {
		d := unknownCallDiagnostic(typ, member, receiver+"."+method, start, end, source)
		d.NativeMessage = native
		if value {
			d.Message = native // As checkIREnumConstantCall does for other enums.
		}
		return []diagnostic.Diagnostic{d}, true
	}
	declared := len(resolveMemberMethods(model, owner.name, method)) != 0
	if signature := builtInMethodSignature(owner, method, len(args)); signature != "" && !declared && !value {
		return report("Non static method cannot be referenced from a static context: " + signature)
	}
	known := owner.kind == apexast.DeclarationEnum && semaEnumTypeHasMethod(model, owner.name, method) || semaObjectMethodName(method)
	if known || declared || semaTypeHasMissingSuperclass(model, owner.name, make(map[string]bool)) {
		return nil, false
	}
	if around := semaEnclosingStaticMethods(model, owner.name, method, "class"); len(around) != 0 {
		target, found, ambiguous := bestResolvedMemberByArgTypes(around, args, model)
		if ambiguous {
			return nil, false
		}
		if found && value {
			return report("Static method cannot be referenced from a non static context: " + nativeLifecycleSignature(target.owner, target.member))
		}
		if found {
			_, blocked := checkSemaMemberAccess(typ, member, receiver+"."+method, target, 0, 0, source, model)
			return nil, !blocked
		}
	}
	return report(missingMethodPrefix + method + "(" + savedArgumentTexts(model, args) + ") from the type " + owner.name)
}

// builtInMethodSignature returns how the org shows an instance method that
// every class, interface or enum has, or "".
func builtInMethodSignature(owner typeMembers, method string, args int) string {
	if owner.superClass != "" || args != 0 && !strings.EqualFold(method, "equals") || args != 1 && strings.EqualFold(method, "equals") {
		return ""
	}
	enum := owner.kind == apexast.DeclarationEnum
	switch name := normalizeName(method); {
	case name == "tostring" && owner.kind == apexast.DeclarationInterface:
		return "String Object.toString()"
	case owner.kind == apexast.DeclarationInterface:
		return ""
	case name == "tostring" && enum:
		return "String Enum.toString()"
	case name == "name" && enum:
		return "String Enum.name()"
	case name == "ordinal" && enum:
		return "Integer " + owner.name + ".ordinal()"
	case name == "equals" && enum:
		return "Boolean " + owner.name + ".equals(Object)"
	case name == "hashcode" && enum:
		return "Integer " + owner.name + ".hashCode()"
	case enum:
		return ""
	case name == "tostring":
		return "String System.ApexBaseClass.toString()"
	case name == "equals":
		return "Boolean System.ApexBaseClass.equals(Object)"
	case name == "hashcode":
		return "Integer System.ApexBaseClass.hashCode()"
	case name == "clone":
		return owner.name + " " + owner.name + ".clone()"
	}
	return ""
}

// memberOfExpression tells whether a path continues another expression, as in
// rows[0].path: its first part is then a member and not a type.
func memberOfExpression(source string, start int) bool {
	return strings.HasSuffix(strings.TrimRight(source[:start], " \t\r\n\f"), ".")
}

func enumConstant(owner typeMembers, name string) bool {
	_, declared := owner.fields[normalizeName(strings.TrimSpace(name))]
	return declared && owner.kind == apexast.DeclarationEnum
}

// missingReceiverReported tells whether the receiver of a call was already
// reported as missing: the org then says nothing about the call.
func missingReceiverReported(diagnostics []diagnostic.Diagnostic, callee, source string, start int) bool {
	return start >= 0 && start <= len(source) && slices.ContainsFunc(diagnostics, func(d diagnostic.Diagnostic) bool {
		missing, reported := strings.CutPrefix(d.NativeMessage, "Variable does not exist: ")
		return reported && d.HasNativeTokenRange && d.Range != nil && strings.HasPrefix(callee, missing+".") && d.Range.Start == semaPosition(source, start)
	})
}
