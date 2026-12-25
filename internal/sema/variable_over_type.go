package sema

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Apex resolves the first name of a path to a variable in scope before it looks
// for a type: a local or parameter, a field or property of the class or of a
// superclass, or a static one of an enclosing class. Everything behind the
// variable is then a member of its declared type. A static member or an enum
// constant cannot be read through a value, and a name that only the hidden type
// has does not exist. A class literal, new, a cast, instanceof and a declaration
// name a type, so no variable hides it there.
//
// The same holds one step on: Outer.Kind means the static variable kind of
// Outer before its nested type Kind.
//
// NATIVE variable over type internal/apextest/testdata/conformance/variable-over-type/org.tsv saved 50.0, 62.0, 67.0, 68.0
// NATIVE field over type internal/apextest/testdata/conformance/field-named-as-type/org.tsv saved 50.0, 58.0, 62.0, 67.0, 68.0

// variableOverType reports a path, or a call of method behind it, that means a
// member of a type hidden by a variable. from is the source offset of the path.
// It answers only for a first name that is a variable and a type. Members that
// the model does not know for certain are left to the other checks.
func (a *Analyzer) variableOverType(typ typesys.TypeSymbol, member typesys.MemberSymbol, path, method string, args []ir.Expr, scope irSemaScope, from int, source string, model *semaTypeMemberView) (diagnostic.Diagnostic, bool) {
	// Execute anonymous and trigger bodies have no native rows.
	if model == nil || scope.anonymous || typ.Kind == apexast.DeclarationTrigger || member.Kind == apexast.DeclarationTrigger || path == "" || strings.ContainsAny(path, "()[]<>?:'\"") {
		return diagnostic.Diagnostic{}, false
	}
	parts := strings.Split(path, ".")
	for i := range parts {
		if parts[i] = strings.TrimSpace(parts[i]); parts[i] == "" || strings.EqualFold(parts[i], "class") {
			return diagnostic.Diagnostic{}, false
		}
	}
	if len(parts) == 1 && method == "" {
		return diagnostic.Diagnostic{}, false
	}
	written := path
	if method != "" {
		written += "." + method
	}
	place := func() (int, bool) {
		first, _, found := semaIRNameSpan(source, from, written)
		return first, found && !memberOfExpression(source, first)
	}
	report := func(code, message string, last int, name string) (diagnostic.Diagnostic, bool) {
		first, found := place()
		if !found {
			return diagnostic.Diagnostic{}, false
		}
		upTo := strings.Join(parts[:min(last+1, len(parts))], ".")
		if last == len(parts) {
			upTo += "." + name
		}
		_, end, _ := semaIRNameSpan(source, first, upTo)
		return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: code, Message: message, NativeMessage: message, File: typ.File,
			Range: semaRange(source, end-len(name), end), HasNativeTokenRange: true}, true
	}
	receiver, at := a.variableNamedAsType(typ, member, parts[0], method != "", scope, model), 1
	if receiver == "" {
		field, behind, qualified := a.staticVariableNamedAsNestedType(typ, parts, scope, model)
		if !qualified {
			return diagnostic.Diagnostic{}, false
		}
		if fieldOutOfReach(typ, member, field, model) {
			first, found := place()
			if !found {
				return diagnostic.Diagnostic{}, false
			}
			return hiddenReferenceDiagnostic(typ, hiddenFieldPrefix+field.owner+"."+field.member.Name, parts, behind-1, first, source), true
		}
		receiver, at = resolveNestedTypeReference(model, field.owner, field.member.Type), behind
	}
	for ; at < len(parts); at++ {
		next, owner, known := a.memberBehindValue(typ, member, receiver, parts[0], parts[at], model)
		switch {
		case !known:
			return diagnostic.Diagnostic{}, false
		case owner != "":
			return report("GLADESEMA027", "Static field cannot be referenced from a non static context: "+next+" from the type "+owner, at, parts[at])
		case next == "":
			name := parts[at]
			if strings.EqualFold(name, "SObjectType") {
				name = "SObjectType" // In any letter case (sobject_token_span/org.tsv:3).
			}
			return report("GLADESEMA021", "Variable does not exist: "+name, at, parts[at])
		}
		receiver = next
	}
	if method == "" {
		return diagnostic.Diagnostic{}, false
	}
	hiddenType := ""
	if len(parts) == 1 {
		hiddenType = parts[0]
	}
	if message, mismatch := a.methodBehindValue(typ, member, receiver, hiddenType, method, args, scope, model); message != "" {
		code := "GLADESEMA027"
		if mismatch {
			code = "GLADESEMA009"
		} else if strings.HasPrefix(message, missingMethodPrefix) {
			code = "GLADESEMA008"
		}
		return report(code, message, len(parts), method)
	}
	return diagnostic.Diagnostic{}, false
}

// memberBehindVariableReported tells whether diagnostics hold an error inside a
// call at start whose first name is a variable and a type. That error is the
// only one: the call does not mean the type.
//
// NATIVE EsVFnVarMissing EsVFnVarNoMember EsVSaleVarNoMember internal/apextest/testdata/conformance/dependent_columns/variables.tsv saved 50.0, 62.0, 67.0, 68.0
func (a *Analyzer) memberBehindVariableReported(typ typesys.TypeSymbol, callee string, start int, source string, scope map[string]string, model *semaTypeMemberView, diagnostics []diagnostic.Diagnostic) bool {
	root, _, path := strings.Cut(callee, ".")
	if root = strings.TrimSpace(root); !path || len(diagnostics) == 0 || scope[normalizeName(root)] == "" || !a.simpleTypeName(typ, root, model) {
		return false
	}
	span := semaRange(source, start, start+len(callee))
	return span != nil && slices.ContainsFunc(diagnostics, func(d diagnostic.Diagnostic) bool {
		return d.Severity == diagnostic.Error && d.HasNativeTokenRange && d.Range != nil && d.Range.Start.Offset >= span.Start.Offset && d.Range.End.Offset <= span.End.Offset
	})
}

// variableNamedAsType returns the type of the variable that name means here, or
// "" when name is no variable, when it is not the name of a type, or when the
// type of the variable is not known. called tells that a method call follows
// the path.
func (a *Analyzer) variableNamedAsType(typ typesys.TypeSymbol, member typesys.MemberSymbol, name string, called bool, scope irSemaScope, model *semaTypeMemberView) string {
	binding, bound := scope.binding(name)
	if !bound || binding.typ == "" || binding.hidden != "" || strings.EqualFold(name, "this") || strings.EqualFold(name, "super") {
		return ""
	}
	if !a.simpleTypeName(typ, name, model) {
		return ""
	}
	if scope.hasNonFieldBinding(name) {
		return resolveNestedTypeReference(model, typ.Name, binding.typ)
	}
	for i, owner := range append([]string{typ.Name}, reversed(semaEnclosingTypeNames(typ.Name))...) {
		field, found := semaResolveFieldFor(model, owner, name, semaBareName)
		if !found {
			continue
		}
		// Static code sees no instance variable, and a nested class none of the
		// classes around it: the name means the type there.
		static := hasModifier(field.member.Modifiers, "static")
		if (i > 0 || hasModifier(member.Modifiers, "static")) && !static {
			return ""
		}
		// A static variable belongs to the class that declares it: a subclass
		// names the type (RooEnum, RooCallS). Only a call in an
		// instance method still means the variable (RooCall, RooEnumName).
		if static && !strings.EqualFold(field.owner, owner) && (i > 0 || !called || hasModifier(member.Modifiers, "static")) {
			return ""
		}
		if fieldOutOfReach(typ, member, field, model) {
			return ""
		}
		return resolveNestedTypeReference(model, field.owner, field.member.Type)
	}
	return ""
}

// namespacedTypeText is the name of a type in the compiler's messages: a type of
// a project with a namespace carries it.
//
// NATIVE field_missing internal/apextest/testdata/native_conformance/static_field_type_boundary/org.tsv metadata-validation 62.0, 67.0
func namespacedTypeText(model *semaTypeMemberView, name string) string {
	if members, known := model.lookupName(name); known && !members.platform && members.namespace != "" && !strings.HasPrefix(strings.ToLower(name), strings.ToLower(members.namespace)+".") {
		return members.namespace + "." + name
	}
	return name
}

// fieldOutOfReach tells whether typ may not use a variable. One without an
// access modifier is private.
func fieldOutOfReach(typ typesys.TypeSymbol, member typesys.MemberSymbol, field resolvedMember, model *semaTypeMemberView) bool {
	if owner, found := model.lookupName(field.owner); found && owner.kind == apexast.DeclarationClass && !owner.platform && !owner.sobject && accessModifier(field.member.Modifiers) == "" {
		field.member.Modifiers = append(slices.Clone(field.member.Modifiers), "private")
	}
	_, blocked := checkSemaMemberAccess(typ, member, field.member.Name, field, 0, 0, "", model)
	return blocked
}

func reversed(names []string) []string {
	slices.Reverse(names)
	return names
}

// staticVariableNamedAsNestedType follows a path that starts with a type to a
// static variable with the name of a type nested beside it. behind is the index
// of the part after the variable.
func (a *Analyzer) staticVariableNamedAsNestedType(typ typesys.TypeSymbol, parts []string, scope irSemaScope, model *semaTypeMemberView) (field resolvedMember, behind int, ok bool) {
	if scope.rootBound(parts[0]) {
		return resolvedMember{}, 0, false
	}
	for i := 1; i < len(parts); i++ {
		owner, types := a.projectTypePath(typ, parts[:i], false, model)
		if types != i {
			return resolvedMember{}, 0, false
		}
		declared, found := owner.fields[normalizeName(parts[i])]
		if !found || !hasModifier(declared.Modifiers, "static") || owner.kind == apexast.DeclarationEnum {
			continue
		}
		nested, found := model.lookupName(owner.name + "." + parts[i])
		if !found || !strings.EqualFold(nested.name, owner.name+"."+parts[i]) {
			return resolvedMember{}, 0, false
		}
		return resolvedMember{owner: owner.name, member: declared}, i + 1, true
	}
	return resolvedMember{}, 0, false
}

// memberBehindValue follows one name behind a value of receiver. A static
// member gives its name and its owner, an instance member its type, and a name
// that the type does not have gives "". known is false when the model cannot
// tell. root is the first name of the path.
func (a *Analyzer) memberBehindValue(typ typesys.TypeSymbol, member typesys.MemberSymbol, receiver, root, name string, model *semaTypeMemberView) (next, owner string, known bool) {
	if semaFieldlessPlatformValueType(receiver, model) {
		return "", "", true
	}
	members, found := model.lookupName(receiver)
	if found && !members.platform && !members.sobject {
		if field, declared := semaResolveFieldFor(model, receiver, name, semaBehindValue); declared {
			if fieldOutOfReach(typ, member, field, model) {
				return "", "", false
			}
			if members.kind == apexast.DeclarationEnum || hasModifier(field.member.Modifiers, "static") {
				return field.member.Name, namespacedTypeText(model, field.owner), true
			}
			next = resolveNestedTypeReference(model, field.owner, field.member.Type)
			return next, "", next != ""
		}
		if members.kind == apexast.DeclarationEnum {
			return "", "", !members.dependency && !members.enumValuesUnknown
		}
		return "", "", savedSourceHierarchyWithout(model, members, "", make(map[string]bool))
	}
	if semaEnumValuePathType(model, receiver+"."+name) != "" {
		return name, savedReturnTypeText(model, receiver), true
	}
	if strings.EqualFold(name, "SObjectType") || strings.EqualFold(name, "fields") {
		// An object token stands behind the name of the object, not behind a
		// record of it. Some objects have a field of that name.
		if strings.EqualFold(semaCanonicalPlatformAlias(receiver), "Schema.SObjectType") {
			return "", "", true
		}
		_, object := storage.ResolveKnownStandardObjectName(root)
		if object && isSemaSObjectLike(receiver, model) && !strings.EqualFold(receiver, "SObject") {
			if strings.EqualFold(name, "SObjectType") {
				return "", "", !semaSObjectHasSObjectTypeField(model, receiver)
			}
			// EntityDefinition has a child relationship Fields.
			_, field := semaResolveFieldPath(model, receiver, name)
			return "", "", !field
		}
		return "", "", false
	}
	if field, declared := semaResolveFieldPath(model, receiver, name); declared && isSemaSObjectLike(receiver, model) {
		// The type of an object's field is a simple type or an object, never a
		// class of the project or the platform with the name of the object.
		next = field.member.Type
		switch normalizeName(next) {
		case "string", "id", "boolean", "integer", "long", "double", "decimal", "date", "datetime", "time", "blob":
			// Some relationships carry a simple type in the object catalog
			// (ServiceAppointment.WorkType beside WorkTypeId).
			_, relationship := semaResolveFieldPath(model, receiver, name+"Id")
			return next, "", !relationship && !semaProjectTypeShadowsPlatform(model, next)
		}
		related, found := model.lookupName(next)
		return next, "", found && related.sobject
	}
	return "", "", false
}

// methodBehindValue returns the compiler's text for a call through a value of
// receiver when the method is static or when the type does not have it, or "".
// hiddenType is the type the name of the variable would mean without it.
// mismatch tells that the type has the method, but not for these arguments.
func (a *Analyzer) methodBehindValue(typ typesys.TypeSymbol, member typesys.MemberSymbol, receiver, hiddenType, method string, args []ir.Expr, scope irSemaScope, model *semaTypeMemberView) (message string, mismatch bool) {
	const throughValue = "Static method cannot be referenced from a non static context: "
	argTypes := irCallArgTypes(a, args, scope, model, typ.Name)
	open := semaArgTypesContainUnknown(argTypes)
	members, found := model.lookupName(receiver)
	project := found && !members.platform && !members.sobject
	shown := namespacedTypeText(model, receiver)
	if !project {
		shown = savedReturnTypeText(model, receiver)
	}
	if sig, enum := semaEnumMethodSignature(model, receiver, method); enum {
		if !strings.EqualFold(method, "values") && !strings.EqualFold(method, "valueOf") || len(args) != len(sig.params[0]) {
			return "", false
		}
		result := shown
		if strings.EqualFold(method, "values") {
			result = "List<" + shown + ">"
		}
		return throughValue + result + " " + shown + "." + method + "(" + strings.Join(sig.params[0], ", ") + ")", false
	}
	candidates := resolveMemberMethods(model, receiver, method)
	if len(candidates) == 0 && project {
		// A type nested in a class reaches the static methods of that class.
		candidates = semaEnclosingStaticMethods(model, receiver, method, "class")
	}
	if len(candidates) == 0 {
		if semaObjectMethodName(method) || strings.EqualFold(method, "getClass") || open {
			return "", false
		}
		if project {
			if members.kind == apexast.DeclarationEnum && !members.dependency || savedSourceHierarchyWithout(model, members, method, make(map[string]bool)) {
				return missingMethodText(model, method, argTypes, shown), false
			}
			return "", false
		}
		if platformValueLacksMethod(receiver, method, len(args), model) || a.recordLacksMethod(typ, receiver, hiddenType, method, model) {
			return missingMethodText(model, method, argTypes, shown), false
		}
		return "", false
	}
	static := func(candidate resolvedMember) bool { return hasModifier(candidate.member.Modifiers, "static") }
	anyStatic := slices.ContainsFunc(candidates, static)
	allStatic := !slices.ContainsFunc(candidates, func(candidate resolvedMember) bool { return !static(candidate) })
	target, matched, ambiguous := bestResolvedMemberByArgTypes(candidates, argTypes, model)
	switch {
	case ambiguous:
		return "", false
	case !matched && !anyStatic && project:
		return "", false // The type hides nothing here: the call checks judge the arguments.
	case !matched && project && !open && savedSourceHierarchyWithout(model, members, "", make(map[string]bool)):
		return missingMethodText(model, method, argTypes, shown), true
	case !matched && !project && !open && platformValueLacksMethod(receiver, method, len(args), model) &&
		!slices.ContainsFunc(candidates, func(candidate resolvedMember) bool { return len(candidate.member.Parameters) == len(args) }):
		return missingMethodText(model, method, argTypes, shown), true
	case !matched || open && !allStatic || !hasModifier(target.member.Modifiers, "static"):
		return "", false
	}
	if !project {
		target.member.Type = savedReturnTypeText(model, target.member.Type)
		return throughValue + nativeLifecycleSignature(shown, target.member), false
	}
	if _, blocked := checkSemaMemberAccess(typ, member, method, target, 0, 0, "", model); blocked {
		return "", false
	}
	return throughValue + nativeLifecycleSignature(namespacedTypeText(model, target.owner), target.member), false
}

// platformValueLacksMethod tells whether receiver is a platform value type
// without an instance method of this name and number of arguments.
func platformValueLacksMethod(receiver, method string, args int, model *semaTypeMemberView) bool {
	if !semaFieldlessPlatformValueType(receiver, model) {
		return false
	}
	sig, known := semaCollectionMethodSignature(receiver, method)
	if !known {
		sig, known = semaPlatformMethodSignatureForMode(model, receiver, method, "instance")
	}
	return !known || len(sig.params) != 0 && !slices.ContainsFunc(sig.params, func(params []string) bool { return len(params) == args })
}

// recordLacksMethod tells whether a call that only the hidden type could take
// goes to a record, which has no such method.
func (a *Analyzer) recordLacksMethod(typ typesys.TypeSymbol, receiver, hiddenType, method string, model *semaTypeMemberView) bool {
	if hiddenType == "" || !isSemaSObjectLike(receiver, model) {
		return false
	}
	if _, known := semaPlatformMethodSignatureForMode(model, receiver, method, "instance"); known {
		return false
	}
	return slices.ContainsFunc(resolveMemberMethods(model, resolveNestedTypeName(model, typ.Name, hiddenType), method), func(candidate resolvedMember) bool {
		return hasModifier(candidate.member.Modifiers, "static")
	})
}

// variableOverTypeBeforeUse checks the names before the last one of a path.
// Salesforce resolves them before it looks at the order of the declarations, so
// in an initializer an unknown one comes before an illegal forward reference.
//
// NATIVE IniOuterEarly IniDeepGood internal/apextest/testdata/conformance/variable-over-type/org.tsv saved 50.0, 62.0, 67.0, 68.0
func (a *Analyzer) variableOverTypeBeforeUse(typ typesys.TypeSymbol, member typesys.MemberSymbol, path string, scope irSemaScope, from int, source string, model *semaTypeMemberView) (diagnostic.Diagnostic, bool) {
	last := strings.LastIndexByte(path, '.')
	if last < 0 || member.Kind != apexast.DeclarationField && member.Kind != apexast.DeclarationInitializer || strings.HasSuffix(strings.ToLower(path), ".class") {
		return diagnostic.Diagnostic{}, false
	}
	return a.variableOverType(typ, member, path[:last], "", nil, scope, from, source, model)
}

// variableOverTypeInExpr checks every name and call of an expression outside a
// statement, the queries in it included.
func (a *Analyzer) variableOverTypeInExpr(typ typesys.TypeSymbol, member typesys.MemberSymbol, expr ir.Expr, scope irSemaScope, bodyOffset int, source string, model *semaTypeMemberView) (diagnostic.Diagnostic, bool) {
	from := bodyOffset + int(expr.NamePos)
	switch expr.Kind {
	case ir.ExprVariable:
		return a.variableOverType(typ, member, expr.Name, "", nil, scope, from, source, model)
	case ir.ExprSOQL:
		return a.variableOverTypeInQuery(typ, member, expr, scope, bodyOffset+int(expr.TokenPos), source, model)
	case ir.ExprCall:
		if receiver, method, qualified := splitSemaMethodPath(expr.Callee); qualified && expr.Left == nil && !strings.HasPrefix(expr.Callee, "new:") {
			if d, rejected := a.variableOverType(typ, member, receiver, method, expr.Args, scope, from, source, model); rejected {
				return d, true
			}
		}
	}
	var operands []ir.Expr
	if expr.Left != nil {
		operands = append(operands, *expr.Left)
	}
	// The right side of instanceof is a type name.
	if expr.Right != nil && !strings.EqualFold(expr.Operator, "instanceof") {
		operands = append(operands, *expr.Right)
	}
	operands = append(operands, expr.Args...)
	for _, arg := range expr.NamedArgs {
		operands = append(operands, arg.Expr)
	}
	for _, operand := range operands {
		if d, rejected := a.variableOverTypeInExpr(typ, member, operand, scope, bodyOffset, source, model); rejected {
			return d, true
		}
	}
	return diagnostic.Diagnostic{}, false
}

// variableOverTypeInQuery checks the bind expressions of an inline query.
func (a *Analyzer) variableOverTypeInQuery(typ typesys.TypeSymbol, member typesys.MemberSymbol, query ir.Expr, scope irSemaScope, from int, source string, model *semaTypeMemberView) (diagnostic.Diagnostic, bool) {
	if !strings.Contains(query.Value, ":") {
		return diagnostic.Diagnostic{}, false
	}
	literal := model.hiddenQueryLiteral(source, from, query.Value)
	if literal == nil {
		return diagnostic.Diagnostic{}, false
	}
	// The offsets of the written query, not of the lowered one.
	binds, err := soql.InlineBindExpressions(literal.text)
	if err != nil {
		return diagnostic.Diagnostic{}, false
	}
	for _, bind := range binds {
		expr, err := vm.CompileSOQLBindExpression(bind.Text)
		if err != nil {
			continue
		}
		start := semaQueryStart(source, literal.queryOffset+bind.Offset+1)
		if d, rejected := a.variableOverTypeInExpr(typ, member, expr, scope, start, source, model); rejected {
			return d, true
		}
	}
	return diagnostic.Diagnostic{}, false
}
