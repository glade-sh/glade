package sema

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// A variable whose declared type the code may not see has no usable type:
// Salesforce reports the hidden type at every reference to it, and checks
// nothing else about the expression that reads or writes it. Nor does it check
// the initializer of such a variable. A collection of the hidden type is an
// ordinary variable.
//
// NATIVE hidden-type-references-1..12 internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0

// hiddenVariableType gives the native message for a variable declared with
// typeText that owner's code may not see.
func (a *Analyzer) hiddenVariableType(model *semaTypeMemberView, owner typesys.TypeSymbol, typeText string) (string, bool) {
	if typeText == "" || strings.ContainsAny(typeText, "<[") {
		return "", false
	}
	if model == nil || model.answers == nil {
		return a.nestedTypeVisibilityMessage(model, owner, typeText)
	}
	key := semaNameQuestion{unit: owner.File, owner: owner.Name, name: typeText, api: owner.EffectiveAPIVersion, referenceObjects: model.namedApexReferenceObjects}
	if known, ok := model.answers.hiddenTypes[key]; ok {
		if semaRepeatNameAnswers {
			message, hidden := a.nestedTypeVisibilityMessage(model, owner, typeText)
			semaSameNameAnswer(key, known, semaHiddenAnswer{message: message, hidden: hidden})
		}
		return known.message, known.hidden
	}
	message, hidden := a.nestedTypeVisibilityMessage(model, owner, typeText)
	model.answers.hiddenTypes = semaRemember(model.answers.hiddenTypes, key, semaHiddenAnswer{message: message, hidden: hidden})
	return message, hidden
}

// hiddenMemberType gives a type as the class that declares it means it, and the
// native message if typ may not see that type. A bare name then stands for a
// top-level type, also if typ inherits a hidden nested type of that name.
func (a *Analyzer) hiddenMemberType(model *semaTypeMemberView, typ typesys.TypeSymbol, declaring, typeText string) (resolved, message string, hidden bool) {
	resolved = resolveNestedTypeReference(model, declaring, typeText)
	if hiddenByDeclaringClass(model, typ, declaring, resolved) {
		return resolved, "", false
	}
	if !strings.Contains(resolved, ".") {
		typ.Name = declaring
	}
	message, hidden = a.hiddenVariableType(model, typ, resolved)
	return resolved, message, hidden
}

// declareHiddenVariable declares a local. The type of a hidden one stays
// unknown, so no check judges a value of it.
func (a *Analyzer) declareHiddenVariable(typ typesys.TypeSymbol, scope *irSemaScope, name, typeText string, model *semaTypeMemberView) bool {
	message, hidden := a.hiddenVariableType(model, typ, typeText)
	if !hidden {
		return scope.declare(name, resolveNestedTypeReference(model, typ.Name, typeText))
	}
	if !scope.declare(name, "") {
		return false
	}
	key := normalizeName(name)
	frame := scope.frames[len(scope.frames)-1]
	if binding, ok := frame[key]; ok {
		binding.hidden = message
		frame[key] = binding
	}
	return true
}

// hideVariableTypes clears the types of the fields and parameters in base that
// are declared with a type typ may not see.
func (a *Analyzer) hideVariableTypes(typ typesys.TypeSymbol, member typesys.MemberSymbol, base map[string]string, model *semaTypeMemberView) {
	inherits := a.ownerInheritsSource(model, typ)
	params := semaMemberParameterNames(member)
	for name, typeText := range base {
		if name == semaCurrentTypeScopeKey || name == "this" || !inherits && !strings.Contains(typeText, ".") {
			continue
		}
		if _, param := params[name]; param {
			if _, hidden := a.hiddenVariableType(model, typ, typeText); hidden {
				base[name] = ""
			}
		} else if fieldType, _, hidden := a.hiddenField(typ, typ.Name, name, semaBareName, model); hidden {
			base[name] = ""
		} else if field, ok := nearestField(model, typ.Name, name); ok && fieldType != "" {
			if _, blocked := checkSemaMemberAccess(typ, member, name, field, 0, 0, "", model); blocked {
				base[name] = fieldType
			}
		}
	}
}

// hiddenField resolves a field from receiver and reports a field the code may
// not use: a private or protected one, or one of a hidden type. The type is
// spelled in the scope of the declaring class. A name without a receiver that
// means an inherited private field means the variable of an outer class instead,
// if there is one.
//
// NATIVE Upb04 Upb05 Upb06 Upd01 internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func (a *Analyzer) hiddenField(typ typesys.TypeSymbol, receiver, name string, reader semaFieldReader, model *semaTypeMemberView) (fieldType, message string, hidden bool) {
	if model == nil || model.answers == nil {
		return a.findHiddenField(typ, receiver, name, reader, model)
	}
	key := semaNameQuestion{unit: typ.File, owner: typ.Name, receiver: receiver, name: name, reader: reader, api: typ.EffectiveAPIVersion, referenceObjects: model.namedApexReferenceObjects}
	if known, ok := model.answers.hiddenFields[key]; ok {
		if semaRepeatNameAnswers {
			fieldType, message, hidden = a.findHiddenField(typ, receiver, name, reader, model)
			semaSameNameAnswer(key, known, semaHiddenAnswer{fieldType: fieldType, message: message, hidden: hidden})
		}
		return known.fieldType, known.message, known.hidden
	}
	fieldType, message, hidden = a.findHiddenField(typ, receiver, name, reader, model)
	model.answers.hiddenFields = semaRemember(model.answers.hiddenFields, key, semaHiddenAnswer{fieldType: fieldType, message: message, hidden: hidden})
	return fieldType, message, hidden
}

func (a *Analyzer) findHiddenField(typ typesys.TypeSymbol, receiver, name string, reader semaFieldReader, model *semaTypeMemberView) (fieldType, message string, hidden bool) {
	refused := ""
	for i, owner := range append([]string{receiver}, semaEnclosingTypeNames(receiver)...) {
		members, known := model.lookupName(owner)
		if !known || members.sobject || members.platform {
			break
		}
		field, ok := semaResolveFieldFor(model, owner, name, reader)
		if !ok {
			continue
		}
		if _, blocked := checkSemaMemberAccess(typ, typesys.MemberSymbol{}, name, field, 0, 0, "", model); blocked {
			if i == 0 {
				refused = hiddenFieldPrefix + field.owner + "." + field.member.Name
				if !strings.EqualFold(receiver, typ.Name) {
					break
				}
			}
			continue
		}
		fieldType, message, hidden = a.hiddenMemberType(model, typ, field.owner, field.member.Type)
		if hidden && typ.IsTest && hasModifier(field.member.Modifiers, "testvisible") {
			// @TestVisible on the variable opens it to a test class whatever its
			// type is. The members behind it are judged on their own, and a method
			// with a hidden type in its signature stays out of reach.
			//
			// NATIVE UvtRead UvtVal UvtPub UvtCall internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
			return fieldType, "", false
		}
		return fieldType, message, hidden
	}
	return "", refused, refused != ""
}

// nearestField resolves a field to its first declaration from typeName upwards.
// The field of a class comes before an inherited one of the same name in any
// letter case.
//
// NATIVE UqvOuter internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func nearestField(model *semaTypeMemberView, typeName, name string) (resolvedMember, bool) {
	return semaResolveFieldFor(model, typeName, name, semaBareName)
}

const hiddenFieldPrefix = "Variable is not visible: "

// hiddenReference reports whether d is an error of hiddenReferenceDiagnostic or
// of a hidden type.
func hiddenReference(d diagnostic.Diagnostic) bool {
	return d.Code == nestedTypeVisibilityCode || hiddenFieldReference(d)
}

func hiddenFieldReference(d diagnostic.Diagnostic) bool {
	return d.Code == "GLADESEMA010" && d.HasNativeTokenRange && strings.HasPrefix(d.NativeMessage, hiddenFieldPrefix)
}

// hiddenPathVariable finds the first variable of a dotted name path with a
// hidden type. at is its index in the path.
func (a *Analyzer) hiddenPathVariable(typ typesys.TypeSymbol, member typesys.MemberSymbol, parts []string, scope irSemaScope, model *semaTypeMemberView) (message string, at int, hidden bool) {
	message, at, hidden = a.findHiddenPathVariable(typ, member, parts, scope, model)
	// Hardly any variable is hidden, so the longer question comes second.
	if hidden && len(parts) > 1 && a.semaMayReadSObject(ir.Expr{Kind: ir.ExprVariable, Name: strings.Join(parts, ".")}, scope, model, typ.Name) {
		return "", 0, false
	}
	return message, at, hidden
}

func (a *Analyzer) findHiddenPathVariable(typ typesys.TypeSymbol, member typesys.MemberSymbol, parts []string, scope irSemaScope, model *semaTypeMemberView) (message string, at int, hidden bool) {
	receiver, static := "", false
	switch root := strings.TrimSpace(parts[0]); {
	case strings.EqualFold(root, "this"):
		receiver = typ.Name
	case strings.EqualFold(root, "super"):
		members, _ := model.lookupName(typ.Name)
		receiver = members.superClass
	default:
		binding, scoped := scope.binding(root)
		if !scoped {
			receiver, static = resolveNestedTypeName(model, typ.Name, root), true
			break
		}
		if binding.hidden != "" {
			return binding.hidden, 0, true
		}
		receiver = binding.typ
		if receiver != "" {
			break
		}
		if binding.origin == irSemaOriginParam {
			for _, param := range member.Parameters {
				if strings.EqualFold(strings.TrimSpace(param.Name), root) {
					message, hidden = a.hiddenVariableType(model, typ, param.Type)
				}
			}
		} else if binding.origin == irSemaOriginField {
			_, message, hidden = a.hiddenField(typ, typ.Name, root, semaBareName, model)
		}
		return message, 0, hidden
	}
	for i := 1; i < len(parts) && receiver != ""; i++ {
		members, known := model.lookupName(receiver)
		if !known || members.sobject || members.platform {
			return "", 0, false
		}
		name := strings.TrimSpace(parts[i])
		reader := semaBehindValue
		if static {
			reader = semaBehindType
			// Behind a type, only a static variable of its own comes before
			// a nested type of the same name, as in projectTypePath.
			// members.name and nested.name both leave out the namespace of the
			// project, which receiver may have.
			nested, known := model.lookupName(members.name + "." + name)
			field, declared := members.fields[normalizeName(name)]
			if known && strings.EqualFold(nested.name, members.name+"."+name) && !(declared && hasModifier(field.Modifiers, "static")) {
				if i < len(parts)-1 {
					// A constant of a hidden enum is reported as the enum (UvtTyp).
					if message, hidden := a.hiddenVariableType(model, typ, nested.name); hidden {
						return message, i, true
					}
				}
				receiver = nested.name
				continue
			}
			static = false
		}
		fieldType, message, hidden := a.hiddenField(typ, receiver, name, reader, model)
		if hidden {
			return message, i, true
		}
		receiver = fieldType
	}
	return "", 0, false
}

// hiddenVariablePath gives the name path an expression reads or writes, the
// type it starts from when that is a value, and the offset of its first name.
// A method name counts as the last part of its path.
func hiddenVariablePath(expr ir.Expr) (parts []string, field bool, offset int) {
	name := ""
	switch expr.Kind {
	case ir.ExprVariable:
		name, offset = expr.Name, int(expr.NamePos)
	case ir.ExprCall:
		prefix, rest, prefixed := strings.Cut(expr.Callee, ":")
		switch {
		case prefixed && prefix == "__assign":
			name, offset = rest, int(expr.TokenPos)
		case prefixed && (prefix == "__field" || prefix == "__safe_field" || prefix == "__assignField") && expr.Left != nil:
			name, field, offset = rest, true, expr.FieldPos
		case !prefixed && expr.Left == nil && strings.Contains(expr.Callee, "."):
			name, offset = expr.Callee, int(expr.NamePos)
		}
	}
	if name == "" || strings.ContainsAny(name, "()[]<>?") {
		return nil, false, 0
	}
	return strings.Split(name, "."), field, offset
}

// plainVariable reports a name, or a method call on one, whose variable has a
// type the code may use.
func plainVariable(expr ir.Expr, scope irSemaScope) bool {
	name := expr.Name
	if expr.Kind == ir.ExprCall {
		root, method, dotted := strings.Cut(expr.Callee, ".")
		if expr.Left != nil || !dotted || strings.Contains(method, ".") {
			return false
		}
		name = root
	} else if expr.Kind != ir.ExprVariable || strings.Contains(name, ".") {
		return false
	}
	binding, scoped := scope.binding(name)
	return scoped && binding.typ != "" && binding.hidden == ""
}

func (a *Analyzer) hiddenExprVariable(typ typesys.TypeSymbol, member typesys.MemberSymbol, expr ir.Expr, scope irSemaScope, model *semaTypeMemberView) (message string, parts []string, at, offset int, hidden bool) {
	if plainVariable(expr, scope) {
		return "", nil, 0, 0, false
	}
	parts, field, offset := hiddenVariablePath(expr)
	if len(parts) == 0 {
		return "", nil, 0, 0, false
	}
	if field {
		receiver := a.inferIRExprType(*expr.Left, scope, model, typ.Name)
		if receiver == "" {
			return "", nil, 0, 0, false
		}
		for i, name := range parts {
			receiver, message, hidden = a.hiddenField(typ, resolveNestedTypeReference(model, typ.Name, receiver), strings.TrimSpace(name), semaBehindValue, model)
			if hidden && a.semaMayReadSObject(*expr.Left, scope, model, typ.Name) {
				break
			}
			if hidden || receiver == "" {
				return message, parts, i, offset, hidden
			}
		}
		return "", nil, 0, 0, false
	}
	variables := parts
	if expr.Kind == ir.ExprCall && !strings.HasPrefix(expr.Callee, "__assign:") {
		// A method may have the name of a variable.
		variables = parts[:len(parts)-1]
	}
	message, at, hidden = a.hiddenPathVariable(typ, member, variables, scope, model)
	return message, parts, at, offset, hidden
}

// hiddenReferenceDiagnostic places the error of the hidden variable at parts[at]:
// at its own name when its run of names ends there, and at the start of the run
// when the run goes on to a member of it.
func hiddenReferenceDiagnostic(typ typesys.TypeSymbol, message string, parts []string, at, from int, source string) diagnostic.Diagnostic {
	first, last := pathRun(source, from, parts, at)
	reported := at
	if at < last {
		reported = first
	}
	start, end, found := semaIRNameSpan(source, from, strings.Join(parts[:reported+1], "."))
	if found {
		start = end - len(strings.TrimSpace(parts[reported]))
	} else {
		end = start + max(1, len(parts[reported]))
	}
	d := nestedTypeVisibilityDiagnostic(typ, message, semaRange(source, start, end))
	if strings.HasPrefix(message, hiddenFieldPrefix) {
		d.Code, d.HasNativeTokenRange = "GLADESEMA010", true
	}
	return d
}

// pathRun gives the first and last name of the run that parts[at] belongs to.
// Spaces, line breaks and comments split a path into runs, and Salesforce
// places an error by the run. A leading this or super belongs to none.
//
// NATIVE Uox02 Uoy01 Uoy03 Upa01 internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func pathRun(source string, from int, parts []string, at int) (first, last int) {
	last = len(parts) - 1
	if root := strings.TrimSpace(parts[0]); at > 0 && (strings.EqualFold(root, "this") || strings.EqualFold(root, "super")) {
		first = 1
	}
	_, previous, found := semaIRNameSpan(source, from, parts[0])
	for i := 1; i < len(parts) && found; i++ {
		var end int
		if _, end, found = semaIRNameSpan(source, from, strings.Join(parts[:i+1], ".")); !found {
			break
		}
		if end-len(strings.TrimSpace(parts[i])) != previous+1 {
			if i > at {
				return first, i - 1
			}
			first = i
		}
		previous = end
	}
	return first, last
}

// hiddenVariableReference reports an expression that names a variable of a
// hidden type.
func (a *Analyzer) hiddenVariableReference(typ typesys.TypeSymbol, member typesys.MemberSymbol, expr ir.Expr, scope irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView) (diagnostic.Diagnostic, bool) {
	message, parts, at, offset, hidden := a.hiddenExprVariable(typ, member, expr, scope, model)
	if !hidden {
		return diagnostic.Diagnostic{}, false
	}
	return hiddenReferenceDiagnostic(typ, message, parts, at, bodyOffset+max(pos, offset), source), true
}

// readsHiddenVariable reports whether the value of an expression comes from a
// variable of a hidden type.
func (a *Analyzer) readsHiddenVariable(expr ir.Expr, scope irSemaScope, model *semaTypeMemberView) bool {
	_, hidden := a.hiddenOperand(expr, scope, model)
	return hidden
}

func (a *Analyzer) hiddenOperand(expr ir.Expr, scope irSemaScope, model *semaTypeMemberView) (message string, hidden bool) {
	if model.bodyOwner == nil {
		return "", false
	}
	message, _, _, _, hidden = a.hiddenExprVariable(*model.bodyOwner, *model.bodyMember, expr, scope, model)
	return message, hidden
}

// usesHiddenField reports whether an expression reads a field out of reach
// anywhere. Salesforce does not check the type of its value then.
//
// NATIVE UpgUse internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func (a *Analyzer) usesHiddenField(expr ir.Expr, scope irSemaScope, model *semaTypeMemberView) bool {
	if message, hidden := a.hiddenOperand(expr, scope, model); hidden && strings.HasPrefix(message, hiddenFieldPrefix) {
		return true
	}
	return expr.Left != nil && a.usesHiddenField(*expr.Left, scope, model) ||
		expr.Right != nil && a.usesHiddenField(*expr.Right, scope, model) ||
		slices.ContainsFunc(expr.Args, func(arg ir.Expr) bool { return a.usesHiddenField(arg, scope, model) })
}

// hiddenAssignmentTarget reports an assignment to a variable of a hidden type,
// or to a member of one.
func (a *Analyzer) hiddenAssignmentTarget(typ typesys.TypeSymbol, member typesys.MemberSymbol, name string, scope irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView) ([]diagnostic.Diagnostic, bool) {
	if name == "" || strings.ContainsAny(name, "()[]<>?:") {
		return nil, false
	}
	parts := strings.Split(name, ".")
	message, at, hidden := a.hiddenPathVariable(typ, member, parts, scope, model)
	if !hidden {
		return nil, false
	}
	d := hiddenReferenceDiagnostic(typ, message, parts, at, bodyOffset+pos, source)
	d.Message = hiddenWriteMessage(message)
	return []diagnostic.Diagnostic{d}, true
}

// hiddenWriteMessage tells the write of a compound assignment from its read:
// Salesforce reports both at the same place.
func hiddenWriteMessage(message string) string {
	return message + " (assigned)"
}

// hiddenQueryBindReferences reports the hidden types in the binds of an inline
// query.
func (a *Analyzer) hiddenQueryBindReferences(typ typesys.TypeSymbol, member typesys.MemberSymbol, query ir.Expr, scope *irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	if model.bodyOwner == nil || !strings.Contains(query.Value, ":") {
		return nil
	}
	binds, err := soql.InlineBindExpressions(query.Value)
	if err != nil {
		return nil
	}
	var literal *semaQueryLiteral
	var diagnostics []diagnostic.Diagnostic
	for i, bind := range binds {
		expr, err := vm.CompileSOQLBindExpression(bind.Text)
		if err != nil || len(a.hiddenInitializerReferences(typ, member, expr, scope, 0, 0, source, model)) == 0 {
			continue
		}
		if literal == nil {
			if literal = model.hiddenQueryLiteral(source, bodyOffset+max(pos, int(query.TokenPos)), query.Value); literal == nil {
				return nil
			}
			// The offsets of the written query, not of the lowered one.
			if written, err := soql.InlineBindExpressions(literal.text); err == nil && len(written) == len(binds) {
				binds = written
			}
		}
		if expr, err = vm.CompileSOQLBindExpression(binds[i].Text); err != nil {
			continue
		}
		start := semaQueryStart(source, literal.queryOffset+binds[i].Offset+1)
		diagnostics = append(diagnostics, a.hiddenInitializerReferences(typ, member, expr, scope, 0, start, source, model)...)
	}
	return diagnostics
}

// hiddenQueryLiteral finds the inline query with the given text at or after from.
func (v *semaTypeMemberView) hiddenQueryLiteral(source string, from int, text string) *semaQueryLiteral {
	squeeze := func(text string) string { return strings.Join(strings.Fields(text), "") }
	var first *semaQueryLiteral
	for _, literal := range v.queryLiterals(source) {
		if literal.openingBracket < from {
			continue
		}
		if squeeze(literal.text) == squeeze(text) {
			return &literal
		}
		if first == nil {
			first = &literal
		}
	}
	return first
}

// hiddenInitializerReferences gives the hidden types an expression outside a
// statement uses.
func (a *Analyzer) hiddenInitializerReferences(typ typesys.TypeSymbol, member typesys.MemberSymbol, expr ir.Expr, scope *irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	rows := a.initializerDiagnostics(typ, member, expr, scope, pos, bodyOffset, source, model)
	return slices.DeleteFunc(rows, func(d diagnostic.Diagnostic) bool { return !hiddenReference(d) })
}

func (a *Analyzer) initializerDiagnostics(typ typesys.TypeSymbol, member typesys.MemberSymbol, expr ir.Expr, scope *irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	view := *model
	view.bodyOwner, view.bodyMember = &typ, &member
	view.bodyInherits = a.ownerInheritsSource(model, typ)
	view.checkedReceiver = &checkedReceiver{}
	view.methodErrors = nil
	view.hiddenDeclarations = nil
	return a.checkIRExprVariables(typ, member, expr, scope, pos, bodyOffset, source, &view, nil)
}

// hiddenReferenceOffsets lists the places of the reported hidden types by file.
func hiddenReferenceOffsets(diagnostics []diagnostic.Diagnostic) map[string][]int {
	var out map[string][]int
	for _, d := range diagnostics {
		if !hiddenReference(d) || d.Range == nil {
			continue
		}
		if out == nil {
			out = make(map[string][]int)
		}
		out[d.File] = append(out[d.File], d.Range.Start.Offset)
	}
	return out
}

// hiddenBind reports whether a bind uses a hidden type; the body checks
// report it.
func (c querySemanticsChecker) hiddenBind(ctx queryTextContext, bind soql.BindExpression) bool {
	start := ctx.queryOffset + bind.Offset
	return slices.ContainsFunc(c.hiddenReferences[ctx.file], func(offset int) bool {
		return offset > start && offset <= start+1+len(bind.Text)
	})
}

// withoutHiddenReads drops the errors of the text checks about a value or a
// call that reads a variable the code may not use. The statement checks report
// that variable, and Salesforce reports nothing else about the expression.
//
// NATIVE Upd01 internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func withoutHiddenReads(diagnostics, statements []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	if !slices.ContainsFunc(statements, hiddenReference) {
		return diagnostics
	}
	return slices.DeleteFunc(diagnostics, func(d diagnostic.Diagnostic) bool {
		if d.Range == nil || d.Code != "GLADESEMA018" && d.Code != "GLADESEMA028" && (d.Code != "GLADESEMA019" || !strings.Contains(d.Message, " has invalid return: returns ")) {
			return false
		}
		if slices.ContainsFunc(statements, func(statement diagnostic.Diagnostic) bool { return statement.Range == d.Range }) {
			return false
		}
		return slices.ContainsFunc(statements, func(statement diagnostic.Diagnostic) bool {
			return hiddenReference(statement) && statement.Range != nil &&
				statement.Range.Start.Offset >= d.Range.Start.Offset && statement.Range.Start.Offset < d.Range.End.Offset
		})
	})
}

// withoutHiddenBinds clears the types of the names in binds of a hidden type.
// A bind that starts with an inherited field out of reach names a variable too.
func (c querySemanticsChecker) withoutHiddenBinds(ctx queryTextContext, bindings map[string]string) map[string]string {
	if len(c.hiddenReferences[ctx.file]) == 0 {
		return bindings
	}
	binds, err := soql.InlineBindExpressions(ctx.queryText)
	if err != nil {
		return bindings
	}
	for _, bind := range binds {
		key := strings.ToLower(bind.Text)
		if _, declared := bindings[key]; declared && c.hiddenBind(ctx, bind) {
			bindings[key] = ""
		}
		start := semaQueryStart(ctx.queryText, bind.Offset+1)
		end := start
		for end < len(ctx.queryText) && isSemaIdentifierChar(ctx.queryText[end]) {
			end++
		}
		name := strings.ToLower(ctx.queryText[start:end])
		if _, declared := bindings[name]; !declared && slices.Contains(c.hiddenReferences[ctx.file], ctx.queryOffset+start) {
			bindings[name] = ""
		}
	}
	return bindings
}

// A hiddenSpan is source that Salesforce does not check: the initializer of a
// variable of a hidden type, or the cases of a switch on a hidden value.
type hiddenSpan struct {
	start, end  int
	declaration bool
}

func hiddenDeclarationSpan(source string, start int) hiddenSpan {
	return hiddenSpan{start: start, end: declarationStatementEnd(source, start), declaration: true}
}

func hiddenSwitchSpan(source string, start int) hiddenSpan {
	depth := 0
	for i := start; i >= 0 && i < len(source); i++ {
		switch source[i] {
		case '\'':
			i = skipSemaString(source, i)
		case '/':
			if end, ok := skipSemaComment(source, i); ok {
				i = end
			}
		case '{':
			depth++
		case '}':
			if depth == 0 {
				return hiddenSpan{start: start, end: i}
			}
			depth--
		}
	}
	return hiddenSpan{start: start, end: len(source)}
}

// dropHiddenSpanErrors drops the errors in spans. A declaration keeps the error
// of its type and that of its name.
func dropHiddenSpanErrors(diagnostics []diagnostic.Diagnostic, spans []hiddenSpan, source string) []diagnostic.Diagnostic {
	if len(spans) == 0 {
		return diagnostics
	}
	return slices.DeleteFunc(diagnostics, func(d diagnostic.Diagnostic) bool {
		if d.Range == nil {
			return false
		}
		at := d.Range.Start.Offset
		return slices.ContainsFunc(spans, func(span hiddenSpan) bool {
			if at < span.start || at >= span.end {
				return false
			}
			return !span.declaration || d.Code != "GLADESEMA014" && (at > span.start || d.Code != nestedTypeVisibilityCode)
		})
	})
}

// declaresHiddenType declares the local of inst when the code may not see its
// type: nothing else about the declaration is checked.
func (a *Analyzer) declaresHiddenType(model *semaTypeMemberView, typ typesys.TypeSymbol, scope *irSemaScope, inst ir.Instruction) bool {
	if _, hidden := a.nestedTypeVisibilityMessage(model, typ, inst.Type); !hidden {
		return false
	}
	a.declareHiddenVariable(typ, scope, inst.Name, inst.Type, model)
	return true
}

// hiddenPropertyAccessor reports an accessor of a property with a hidden type;
// Salesforce does not check its body.
func (a *Analyzer) hiddenPropertyAccessor(typ typesys.TypeSymbol, member typesys.MemberSymbol, model *semaTypeMemberView) bool {
	if len(member.Accessors) == 0 {
		return false
	}
	propertyType := member.Type
	if strings.HasSuffix(member.Name, ".set") && len(member.Parameters) > 0 {
		propertyType = member.Parameters[0].Type
	}
	_, hidden := a.nestedTypeVisibilityMessage(model, typ, propertyType)
	return hidden
}

func hiddenTypeName(message string) string {
	return strings.TrimPrefix(message, "Type is not visible: ")
}

// visibleValueType gives the type of a value, or "" when the checked body may
// not see it.
func (a *Analyzer) visibleValueType(model *semaTypeMemberView, typeText string) string {
	if model == nil || model.bodyOwner == nil || !model.bodyInherits && !strings.Contains(typeText, ".") {
		return typeText
	}
	if _, hidden := a.hiddenVariableType(model, *model.bodyOwner, typeText); hidden {
		return ""
	}
	return typeText
}

// visibleMemberType is visibleValueType for a member that declaring declares.
func (a *Analyzer) visibleMemberType(model *semaTypeMemberView, declaring, typeText string) string {
	if model != nil && model.bodyOwner != nil && hiddenByDeclaringClass(model, *model.bodyOwner, declaring, typeText) {
		return typeText
	}
	return a.visibleValueType(model, typeText)
}

// hiddenValue reports whether the value of an expression has a hidden type.
func (a *Analyzer) hiddenValue(expr ir.Expr, scope irSemaScope, model *semaTypeMemberView) bool {
	if model == nil || model.bodyOwner == nil {
		return false
	}
	if a.readsHiddenVariable(expr, scope, model) {
		return true
	}
	if expr.Kind != ir.ExprCall {
		return false
	}
	owner := *model.bodyOwner
	valueType := ""
	if prefix, name, ok := strings.Cut(expr.Callee, ":"); ok && (prefix == "__cast" || prefix == "new") {
		valueType = resolveNestedTypeReference(model, owner.Name, name)
	} else if target, ok := a.resolvedSourceCall(owner, expr, scope, model); ok {
		_, _, hidden := a.hiddenMemberType(model, owner, target.owner, target.member.Type)
		return hidden
	}
	_, hidden := a.hiddenVariableType(model, owner, valueType)
	return hidden
}

// checkedReceiver is the receiver of a call and its type.
type checkedReceiver struct {
	expr *ir.Expr
	typ  string
}

// resolvedSourceCall finds the method or constructor of the project that a
// valid call runs, if one of its candidates names a type the code may not see. A
// call with an argument of an unknown type has one only when no other method
// takes as many arguments.
func (a *Analyzer) resolvedSourceCall(typ typesys.TypeSymbol, expr ir.Expr, scope irSemaScope, model *semaTypeMemberView) (resolvedMember, bool) {
	if expr.Operator != "" || expr.Callee == "" || len(expr.NamedArgs) != 0 {
		return resolvedMember{}, false
	}
	callee := strings.TrimPrefix(expr.Callee, "__safe_call:")
	var candidates []resolvedMember
	constructed, construction := strings.CutPrefix(callee, "new:")
	switch {
	case construction:
	case expr.Left == nil && strings.EqualFold(callee, "this"):
		constructed, construction = typ.Name, true
	case expr.Left == nil && strings.EqualFold(callee, "super"):
		members, _ := model.lookupName(typ.Name)
		constructed, construction = members.superClass, true
	case strings.Contains(callee, ":") || strings.HasPrefix(callee, "__"):
		return resolvedMember{}, false
	}
	switch {
	case construction:
		members, known := model.lookupName(resolveNestedTypeReference(model, typ.Name, constructed))
		if !known || members.platform || members.dependency || members.sobject {
			return resolvedMember{}, false
		}
		for _, constructor := range members.constructors {
			constructor.Name, constructor.Type = "<init>", "void"
			candidates = append(candidates, resolvedMember{owner: members.name, member: constructor})
		}
	case expr.Left != nil:
		method := callee
		if _, name, dotted := strings.Cut(callee, "."); dotted {
			method = name
		}
		receiver := ""
		if checked := model.checkedReceiver; checked != nil && checked.expr == expr.Left {
			receiver = checked.typ
		} else {
			receiver = a.inferIRExprType(*expr.Left, scope, model, typ.Name)
		}
		if receiver == "" {
			return resolvedMember{}, false
		}
		candidates = preferResolvedMethodsByReceiverMode(resolveMemberMethods(model, resolveNestedTypeReference(model, typ.Name, receiver), method), semaIRCallReceiverMode(expr, scope, model))
	default:
		receiver, method, dotted := splitSemaMethodPath(callee)
		if dotted {
			receiverType := resolveNestedTypeReference(model, typ.Name, semaTextCallReceiverType(receiver, method, model.frozen(scope.flat()), model))
			candidates = preferResolvedMethodsByReceiverMode(resolveMemberMethods(model, receiverType, method), semaTextCallReceiverMode(receiver, scope.flat(), model))
		} else {
			candidates = resolveImplicitMemberMethods(model, typ.Name, callee)
		}
	}
	if semaResolvedMembersAllPlatformBacked(model, candidates) || !slices.ContainsFunc(candidates, func(candidate resolvedMember) bool {
		return a.hiddenSignature(model, typ, candidate)
	}) {
		return resolvedMember{}, false
	}
	argTypes := irCallArgTypes(a, expr.Args, scope, model, typ.Name)
	if semaArgTypesContainUnknown(argTypes) {
		signatures := make(map[string]bool)
		for _, candidate := range candidates {
			if len(candidate.member.Parameters) == len(argTypes) {
				signatures[methodSignatureKey(candidate.member)] = true
			}
		}
		if len(signatures) != 1 {
			return resolvedMember{}, false
		}
	}
	target, ok, ambiguous := bestResolvedMemberByArgTypes(candidates, argTypes, model)
	if !ok || ambiguous {
		return resolvedMember{}, false
	}
	return target, true
}

// hiddenSignature reports whether a signature names a type the code may not
// see.
func (a *Analyzer) hiddenSignature(model *semaTypeMemberView, typ typesys.TypeSymbol, target resolvedMember) bool {
	hidden := func(name string) bool {
		_, _, hidden := a.hiddenMemberType(model, typ, target.owner, name)
		return hidden
	}
	return hidden(target.member.Type) || slices.ContainsFunc(target.member.Parameters, func(parameter apexast.Parameter) bool {
		return hidden(parameter.Type)
	})
}

// hiddenCallDiagnostics reports the hidden types of a call that has no other
// error: the type of a cast, and each hidden parameter and the hidden result of
// a method or constructor.
func (a *Analyzer) hiddenCallDiagnostics(typ typesys.TypeSymbol, expr ir.Expr, scope irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	if name, cast := strings.CutPrefix(expr.Callee, "__cast:"); cast {
		message, hidden := a.nestedTypeVisibilityMessage(model, typ, name)
		if !hidden {
			return nil
		}
		start := bodyOffset + max(pos, int(expr.TokenPos))
		return []diagnostic.Diagnostic{nestedTypeVisibilityDiagnostic(typ, message, semaRange(source, start, start+1))}
	}
	if model.bodyOwner == nil {
		return nil
	}
	target, ok := a.resolvedSourceCall(typ, expr, scope, model)
	if !ok {
		return nil
	}
	hiddenType := func(name string) (string, bool) {
		_, message, hidden := a.hiddenMemberType(model, typ, target.owner, name)
		return hiddenTypeName(message), hidden
	}
	var problems []string
	signature := target.member
	signature.Parameters = slices.Clone(signature.Parameters)
	display := func(name string) string {
		if hidden, ok := hiddenType(name); ok {
			return hidden
		}
		return savedReturnTypeText(model, resolveNestedTypeReference(model, target.owner, name))
	}
	for i, parameter := range signature.Parameters {
		if hidden, ok := hiddenType(parameter.Type); ok {
			problems = append(problems, "Method parameter type "+hidden+" is not visible for: ")
		}
		signature.Parameters[i].Type = display(parameter.Type)
	}
	if hidden, ok := hiddenType(signature.Type); ok {
		problems = append(problems, "Method return type "+hidden+" is not visible for: ")
	}
	if len(problems) == 0 {
		return nil
	}
	signature.Type = display(signature.Type)
	start := bodyOffset + max(pos, expr.Pos)
	diagnostics := make([]diagnostic.Diagnostic, len(problems))
	for i, problem := range problems {
		diagnostics[i] = nestedTypeVisibilityDiagnostic(typ, problem+nativeLifecycleSignature(target.owner, signature), semaRange(source, start, start+1))
	}
	return diagnostics
}

// hiddenDeclaredNameDiagnostic reports the hidden type of an earlier variable
// at the name of a second declaration.
func hiddenDeclaredNameDiagnostic(typ typesys.TypeSymbol, message string, inst ir.Instruction, bodyOffset int, source string) diagnostic.Diagnostic {
	start := bodyOffset + inst.Pos
	if _, end, ok := nestedTypeTextAfter(source, start, declarationStatementEnd(source, start), inst.Type); ok {
		start = end
	}
	start, end, _ := semaIRNameSpan(source, start, inst.Name)
	return nestedTypeVisibilityDiagnostic(typ, message, semaRange(source, start, max(end, start+1)))
}

// catchBlockPosition locates the opening brace of the block of the catch
// clause at from, where Salesforce reports the type of its variable.
//
// NATIVE HmA12 Uot13 Uov08 internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func catchBlockPosition(source string, from int) *diagnostic.Position {
	for i := from; i >= 0 && i < len(source); i++ {
		switch source[i] {
		case '/':
			if end, ok := skipSemaComment(source, i); ok {
				i = end
			}
		case '{':
			position := semaPosition(source, i)
			return &position
		}
	}
	return nil
}

// semaNamedUnknownVariables gives the offsets of the unknown names reported
// with their native text.
func semaNamedUnknownVariables(diagnostics []diagnostic.Diagnostic) map[int]bool {
	var out map[int]bool
	for _, d := range diagnostics {
		if d.Code == "GLADESEMA013" && d.Range != nil && strings.HasPrefix(semaNativeDiagnosticText(d), "Variable does not exist: ") {
			if out == nil {
				out = make(map[int]bool)
			}
			out[d.Range.Start.Offset] = true
		}
	}
	return out
}

// atCallName places the error of an ambiguous call at the name of its method.
func atCallName(d diagnostic.Diagnostic, scope irSemaScope, offset int, source string) diagnostic.Diagnostic {
	if !scope.anonymous && offset > 0 && offset < len(source) {
		position := semaPosition(source, offset)
		d.NativePosition = &position
	}
	return d
}

// declarationStatementEnd is the offset of the semicolon that ends the
// declaration at start.
func declarationStatementEnd(source string, start int) int {
	for i := start; i >= 0 && i < len(source); i++ {
		switch source[i] {
		case '\'':
			i = skipSemaString(source, i)
		case '/':
			if end, ok := skipSemaComment(source, i); ok {
				i = end
			}
		case ';':
			return i
		}
	}
	return len(source)
}

// missingSourceField finds the first name of a field path that does not exist,
// when the class it is read from and its parents are project source.
func missingSourceField(model *semaTypeMemberView, receiverType, path string) (parts []string, at int, missing bool) {
	parts = strings.Split(path, ".")
	for i, part := range parts {
		if i > 0 && semaFieldlessPlatformValueType(receiverType, model) {
			return parts, i, true
		}
		members, known := model.lookupName(receiverType)
		if !known || !savedSourceHierarchyWithout(model, members, "", make(map[string]bool)) {
			return nil, 0, false
		}
		field, found := semaResolveFieldFor(model, receiverType, strings.TrimSpace(part), semaBehindValue)
		if !found {
			return parts, i, true
		}
		receiverType = resolveNestedTypeReference(model, field.owner, field.member.Type)
	}
	return nil, 0, false
}

// sourceFieldPathType gives the type of a field path that runs through project
// classes only.
func sourceFieldPathType(model *semaTypeMemberView, receiverType, path string) (string, bool) {
	for _, part := range strings.Split(path, ".") {
		members, known := model.lookupName(receiverType)
		if !known || !savedSourceHierarchyWithout(model, members, "", make(map[string]bool)) {
			return "", false
		}
		field, found := semaResolveFieldFor(model, receiverType, strings.TrimSpace(part), semaBehindValue)
		if !found {
			return "", false
		}
		receiverType = resolveNestedTypeReference(model, field.owner, field.member.Type)
	}
	return receiverType, receiverType != ""
}

// assignedPathPosition places the type error of an assignment to a member at the
// start of the last run of the path. It is nil at the start of the statement.
func assignedPathPosition(source string, from int, target string) *diagnostic.Position {
	parts := strings.Split(target, ".")
	if len(parts) < 2 || strings.ContainsAny(target, "()[]<>?:") {
		return nil
	}
	reported, _ := pathRun(source, from, parts, len(parts)-1)
	_, end, found := semaIRNameSpan(source, from, strings.Join(parts[:reported+1], "."))
	if !found || reported == 0 {
		return nil
	}
	position := semaPosition(source, end-len(strings.TrimSpace(parts[reported])))
	return &position
}

// savedCollectionMissingMethod reports a call of a method that List, Set or
// Map does not have.
//
// NATIVE Uou05 Uoy02 internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func (a *Analyzer) savedCollectionMissingMethod(typ typesys.TypeSymbol, member typesys.MemberSymbol, expr ir.Expr, receiverType, method string, scope irSemaScope, bodyOffset int, source string, model *semaTypeMemberView) (diagnostic.Diagnostic, bool) {
	if expr.Left != nil {
		if inferred := a.inferIRExprType(*expr.Left, scope, model, typ.Name); inferred != "" {
			receiverType = resolveNestedTypeReference(model, typ.Name, inferred)
		}
	}
	base, _ := semaGenericBaseAndArgs(normalizeArrayType(receiverType))
	saved := savedApexType(typ) || member.Kind == apexast.DeclarationTrigger && !skipProjectDiagnosticType(typ)
	if scope.anonymous || !saved || !semaCollectionBase(base) || len(expr.NamedArgs) != 0 || strings.ContainsAny(method, ".:") ||
		semaObjectMethodName(method) || semaProjectTypeShadowsPlatform(model, base) {
		return diagnostic.Diagnostic{}, false
	}
	if _, known := semaCollectionMethodSignature(receiverType, method); known || a.semaCallMayReadSObject(expr, scope, model, typ.Name) {
		return diagnostic.Diagnostic{}, false
	}
	if _, known := semaPlatformMethodSignatureForMode(model, receiverType, method, "instance"); known {
		return diagnostic.Diagnostic{}, false
	}
	start := bodyOffset + expr.Pos
	end := semaCallTokenEnd(source, start, method)
	argTypes := irCallArgTypes(a, expr.Args, scope, model, typ.Name)
	if end == 0 || semaArgTypesContainUnknown(argTypes) {
		return diagnostic.Diagnostic{}, false
	}
	d := unknownCallDiagnostic(typ, member, expr.Callee, start, end, source)
	d.NativeMessage = missingMethodPrefix + source[start:end] + "(" + savedArgumentTexts(model, argTypes) + ") from the type " + savedReturnTypeText(model, normalizeArrayType(receiverType))
	d.CallTokenEnd = end
	return d, true
}

func semaCollectionBase(name string) bool {
	return strings.EqualFold(name, "List") || strings.EqualFold(name, "Set") || strings.EqualFold(name, "Map")
}
