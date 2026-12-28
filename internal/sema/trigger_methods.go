package sema

import (
	"cmp"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexlang"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// semaTriggerUnit is one body of a trigger: a method that it declares, or its
// statements.
type semaTriggerUnit struct {
	typ        typesys.TypeSymbol
	member     typesys.MemberSymbol
	body       string
	bodyOffset int
	model      *semaTypeMemberView
	// declared lists every method, also those without a body, on the first unit.
	declared []typesys.MemberSymbol
}

// semaTriggerMethodModifier marks the body of a method that a trigger declares.
// No source has it.
const semaTriggerMethodModifier = "trigger-method"

// semaTriggerStatements reports the statements of a trigger itself.
func semaTriggerStatements(member typesys.MemberSymbol) bool {
	return member.Kind == apexast.DeclarationTrigger && !hasModifier(member.Modifiers, semaTriggerMethodModifier)
}

// splitTrigger keeps statement offsets intact for both body and query checks.
func splitTrigger(trigger typesys.TriggerSymbol, source string) (string, []apexast.Declaration, apexast.TriggerParts, error) {
	parts := trigger.TriggerSource().Parts(trigger.File, source)
	statements, methods, err := apexast.SplitTrigger(parts.Statements, apexast.TriggerIdentity{
		File: trigger.File, Name: trigger.Name, ObjectName: trigger.ObjectName, Range: trigger.Range, BodyRange: trigger.BodyRange,
	})
	return statements, methods, parts, err
}

// semaTriggerUnits separates the methods of a trigger from its statements.
// Salesforce compiles a trigger as a type of its own: the methods are static
// methods of the type, and its outermost variables are static fields. So a
// method sees every variable of the trigger, wherever it is declared, and may
// hide it with a parameter or a local.
//
// NATIVE methodReadLater, localSelf, localReadFirstType, readLoop, readBlock internal/apextest/testdata/conformance/trigger-methods/compile.tsv deploy 50.0, 62.0, 67.0, 68.0
func semaTriggerUnits(trigger typesys.TriggerSymbol, body string, bodyOffset int, source string, model *semaTypeMemberView) ([]semaTriggerUnit, []diagnostic.Diagnostic) {
	typ, member := semaTriggerBodyDeclaration(trigger)
	scoped := semaModelWithTriggerScope(model, trigger)
	whole := []semaTriggerUnit{{typ: typ, member: member, body: body, bodyOffset: bodyOffset, model: scoped}}
	statements, methods, parts, err := splitTrigger(trigger, source)
	declarations := parts.Members
	if err != nil {
		return whole, nil
	}
	whole[0].body = statements[bodyOffset : bodyOffset+len(body)]
	if len(methods) == 0 && len(declarations) == 0 {
		return whole, nil
	}

	members := typeMembers{name: typ.Name, kind: apexast.DeclarationClass, methods: map[string][]typesys.MemberSymbol{}, fields: map[string]typesys.MemberSymbol{}}
	var diagnostics []diagnostic.Diagnostic
	var units []semaTriggerUnit
	var declared []typesys.MemberSymbol
	seen := map[string]bool{}
	for _, method := range methods {
		symbol := typesys.MemberSymbol{
			Kind: method.Kind, Name: method.Name, Type: method.Type, Modifiers: method.Modifiers, Annotations: method.Annotations,
			Parameters: method.Parameters, HasBody: method.HasBody, Range: method.Range, BodyRange: method.BodyRange,
		}
		types := make([]string, 0, len(method.Parameters))
		for _, param := range method.Parameters {
			types = append(types, param.Type)
		}
		signature := normalizeName(method.Name) + "(" + normalizeName(strings.Join(types, ", ")) + ")"
		if seen[signature] {
			message := "Method already defined: " + method.Name + " " + method.Type + " " + trigger.Name + "." + method.Name + "(" + strings.Join(types, ", ") + ") from the type " + trigger.Name
			name := anonymousWordOffset(source, method.Range.Start.Offset, method.Name)
			diagnostics = append(diagnostics, diagnostic.Diagnostic{
				Severity: diagnostic.Error, Code: "GLADESEMA014", Message: message, NativeMessage: message, File: trigger.File,
				Range: semaRange(source, name, name+len(method.Name)), HasNativeTokenRange: true,
			})
			continue
		}
		seen[signature] = true
		key := normalizeName(method.Name)
		members.methods[key] = append(members.methods[key], symbol)
		declared = append(declared, symbol)
		if methodBody, offset, ok := semaBodyFromRange(source, method.BodyRange); ok {
			// The body follows the rules of trigger code, not those of a class.
			inTrigger := symbol
			inTrigger.Kind = apexast.DeclarationTrigger
			inTrigger.Modifiers = append(slices.Clone(symbol.Modifiers), semaTriggerMethodModifier)
			units = append(units, semaTriggerUnit{typ: typ, member: inTrigger, body: methodBody, bodyOffset: offset})
		}
	}
	if len(declarations) > 0 {
		local := typesys.TriggerMemberTypes(trigger, typ.Name, declarations)
		whole[0].typ.Members = local[0].Members
		for _, nested := range local[1:] {
			view := semaTypeMembersFromSymbol(nested)
			scoped = semaModelWithTriggerMembers(scoped, nested.Name, view)
			scoped.current[scoped.canonicalName(nested.LocalName)] = view
		}
		diagnostics = append(diagnostics, triggerDeclarationDiagnostics(trigger, local, source, scoped)...)
		if len(diagnostics) == 0 {
			diagnostics = append(diagnostics, parts.Diagnostics...)
		}
		units = append(units, triggerMemberBodies(local, source)...)
	}
	whole[0].model = semaModelWithTriggerMembers(scoped, typ.Name, members)
	members.fields = semaTriggerFields(whole[0].body)
	for _, field := range whole[0].typ.Members {
		if field.Kind == apexast.DeclarationProperty {
			members.fields[normalizeName(field.Name)] = field
		}
	}
	methodModel := semaModelWithTriggerMembers(scoped, typ.Name, members)
	for i := range units {
		units[i].model = methodModel
	}
	units = append(units, whole[0])
	units[0].declared = declared
	return units, diagnostics
}

// semaTriggerFields lists the outermost variables of a trigger.
func semaTriggerFields(statements string) map[string]typesys.MemberSymbol {
	fields := map[string]typesys.MemberSymbol{}
	program, err := vm.CompileAnonymousWithOptions(statements, vm.CompileOptions{PrefixStatementCandidates: true, NoLocalMethods: true})
	if err != nil {
		return fields
	}
	var collect func([]ir.Instruction)
	collect = func(instructions []ir.Instruction) {
		for _, instruction := range instructions {
			switch {
			case instruction.Op == ir.OpDeclGroup:
				collect(instruction.Then)
			case instruction.Op == ir.OpDeclare && instruction.Name != "":
				modifiers := []string{"public", "static"}
				if instruction.Final {
					modifiers = append(modifiers, "final")
				}
				fields[normalizeName(instruction.Name)] = typesys.MemberSymbol{Kind: apexast.DeclarationField, Name: instruction.Name, Type: instruction.Type, Modifiers: modifiers}
			}
		}
	}
	collect(program.Instructions)
	return fields
}

func semaModelWithTriggerMembers(model *semaTypeMemberView, owner string, members typeMembers) *semaTypeMemberView {
	out := *model
	out.current = make(map[string]typeMembers, len(model.current)+1)
	for key, value := range model.current {
		out.current[key] = value
	}
	out.current[out.canonicalName(owner)] = members
	out.answers, out.bodyFieldScopeMemo = nil, nil
	out.changedHydration()
	return &out
}

// checkTriggerUnits checks every declaration and body of a trigger. The
// compiler reports the methods before the statements, wherever they stand.
//
// NATIVE errorOrder, twoErrors internal/apextest/testdata/conformance/trigger-methods/compile.tsv deploy 50.0, 62.0, 67.0, 68.0
func (a *Analyzer) checkTriggerUnits(index *typesys.Index, trigger typesys.TriggerSymbol, body string, bodyOffset int, source string, model *semaTypeMemberView, constructability map[string]typesys.TypeSymbol) []diagnostic.Diagnostic {
	failed := func(diagnostics []diagnostic.Diagnostic) bool {
		return slices.ContainsFunc(diagnostics, func(d diagnostic.Diagnostic) bool { return d.Severity == diagnostic.Error })
	}
	units, diagnostics := semaTriggerUnits(trigger, body, bodyOffset, source, model)
	// The analyzer also resolves type references in casts, catches and
	// signatures through its name table. Keep these names lexical.
	var scoped *Analyzer
	for _, decl := range units[0].model.current {
		if decl.nestingDepth == 0 || !units[0].model.triggerScope(decl.name) {
			continue
		}
		if scoped == nil {
			copy := *a
			copy.known = maps.Clone(a.known)
			scoped = &copy
			a = scoped
		}
		for _, name := range []string{decl.name, shortNestedTypeName(decl.name)} {
			a.known[a.canonicalName(name)] = TypeReference{Name: decl.name, Kind: TypeApex, Source: trigger.File}
		}
	}
	for _, method := range units[0].declared {
		diagnostics = append(diagnostics, a.triggerMethodDeclaration(units[len(units)-1].typ, method, source, units[0].model)...)
	}
	if failed(diagnostics) {
		return diagnostics
	}
	for i, unit := range units {
		if i == len(units)-1 && failed(diagnostics) {
			break
		}
		found := a.checkBodyText(index, unit.typ, unit.member, unit.body, unit.bodyOffset, source, unit.model, constructability)
		diagnostics = append(diagnostics, nativeTriggerDiagnostics(trigger, unit, body, bodyOffset, source, found)...)
	}
	return diagnostics
}

// triggerMethodDeclaration checks what stands before the body of a method that
// a trigger declares: its annotations, modifiers and types. Only what a row
// refuses is an error.
//
// NATIVE ann*, mod*, noBody, type* internal/apextest/testdata/conformance/trigger-methods/compile.tsv deploy 50.0, 62.0, 67.0, 68.0
func (a *Analyzer) triggerMethodDeclaration(typ typesys.TypeSymbol, member typesys.MemberSymbol, source string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	name := anonymousWordOffset(source, member.Range.Start.Offset, member.Name)
	problem := func(code, message string, start, length int) []diagnostic.Diagnostic {
		return []diagnostic.Diagnostic{{
			Severity: diagnostic.Error, Code: code, Message: message, NativeMessage: message, File: typ.File,
			Range: semaRange(source, start, start+length), HasNativeTokenRange: true,
		}}
	}
	for _, annotation := range member.Annotations {
		if _, known := apexlang.LookupAnnotation(annotation.Name); !known && newRefusals(typ) {
			return problem("GLADESEMA032", "Annotation does not exist: "+annotation.Name, annotation.Range.Start.Offset, len(annotation.Name)+1)
		}
	}
	if message := triggerModifierProblem(member, typ.EffectiveAPIVersion); message != "" {
		return problem("GLADESEMA032", message, name, len(member.Name))
	}
	if !member.HasBody {
		return problem("GLADESEMA032", "Method must have a body", name, len(member.Name))
	}
	unknown := func(typeText string) string {
		for _, ref := range extractTypeNames(typeText) {
			if !semaTypePositionKnownAtVersion(a.namedApexSourceAnalyzer(), model, typ.Name, ref, typ.EffectiveAPIVersion) {
				return ref
			}
		}
		return ""
	}
	if hasModifier(member.Modifiers, "future") {
		if !strings.EqualFold(member.Type, "void") {
			return problem("GLADESEMA032", "Future methods do not support return type of "+member.Type, name, len(member.Name))
		}
		for _, param := range member.Parameters {
			if known, ok := model.lookupName(param.Type); ok && known.sobject {
				return problem("GLADESEMA032", "Future methods do not support parameter type of "+param.Type, name, len(member.Name))
			}
		}
	}
	if !strings.EqualFold(member.Type, "void") {
		if ref := unknown(member.Type); ref != "" {
			return problem("GLADESEMA006", "Invalid type: "+ref, name, len(member.Name))
		}
	}
	for _, param := range member.Parameters {
		at := param.Range.End.Offset - len(param.Name)
		if strings.EqualFold(param.Type, "void") {
			return problem("GLADESEMA032", "Parameters cannot be of type void", at, len(param.Name))
		}
		if ref := unknown(param.Type); ref != "" {
			return problem("GLADESEMA006", "Invalid type: "+ref, at, len(param.Name))
		}
	}
	return nil
}

func triggerModifierProblem(member typesys.MemberSymbol, api string) string {
	has := func(name string) bool { return hasModifier(member.Modifiers, name) }
	visible := has("public") || has("global")
	switch {
	case has("webservice"):
		return "Defining type for webService methods must be declared as global"
	case has("global"):
		return "Defining type for global methods must be declared as global"
	case has("public") && has("private"):
		return "Declarations can only have one scope"
	case has("protected"):
		return "protected is not allowed in triggers"
	case has("virtual"):
		return "virtual is not allowed in triggers"
	case has("final"):
		return "methods are by default final"
	case has("with sharing"):
		return "withSharing is not allowed on methods"
	case has("transient"):
		return "transient is not allowed on methods"
	case has("testmethod"):
		return "Defining type for testMethod methods must be declared as IsTest"
	case has("istest"):
		return "Defining type for IsTest methods must be declared as IsTest"
	case has("testsetup"):
		return "Defining type for TestSetup methods must be declared as IsTest"
	case has("invocablemethod"):
		return "InvocableMethod is not allowed in triggers"
	case has("httpget"):
		return "HttpGet methods must be declared as global"
	case has("auraenabled") && !visible:
		return "AuraEnabled methods require at least one of the following global, public"
	case has("remoteaction") && !visible:
		return "RemoteAction methods require at least one of the following global, public"
	case has("namespaceaccessible") && !visible:
		return "NamespaceAccessible methods require at least one of the following public, protected"
	case has("readonly") && !has("remoteaction"):
		return "ReadOnly methods require at least one of the following webService, RemoteAction, HttpGet, HttpPost, HttpPatch, HttpPut, HttpDelete"
	}
	for _, modifier := range []string{"abstract", "override"} {
		if !has(modifier) {
			continue
		}
		if !visible && !has("private") && apexversion.AtLeast(api, 67) {
			return modifier + " methods require at least one of the following global, public, protected"
		}
		return "static methods cannot be " + modifier
	}
	return ""
}

var (
	triggerReturnAhead = regexp.MustCompile(`(?i)^[\s;{}]*return\b`)
	triggerReturnToken = regexp.MustCompile(`(?i)\breturn\s*$`)
	triggerRedeclared  = regexp.MustCompile(`^(?:method|trigger) "[^"]*" redeclares local variable "([^"]+)" in the same scope$`)
	triggerUnknownName = regexp.MustCompile(`^Variable does not exist: (\w+)$`)
	triggerUnknownCall = regexp.MustCompile(`calls unknown method "(\w+)"$`)
)

// nativeTriggerDiagnostics gives the errors of a trigger the text and, where
// it is known, the position of the compiler. The type of a trigger has a name
// of its own in the model (TriggerOwner); the text has the trigger's.
func nativeTriggerDiagnostics(trigger typesys.TriggerSymbol, unit semaTriggerUnit, body string, bodyOffset int, source string, diagnostics []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	if len(diagnostics) == 0 {
		return nil
	}
	diagnostics = slices.Clone(diagnostics)
	statements := semaTriggerStatements(unit.member)
	written, method := `trigger "`+unit.member.Name+`"`, `method "`+unit.member.Name+`"`
	var fields map[string]typesys.MemberSymbol
	for i := range diagnostics {
		d := &diagnostics[i]
		d.Message = typesys.TriggerDisplayName(d.Message)
		d.NativeMessage = typesys.TriggerDisplayName(d.NativeMessage)
		if !statements {
			d.Message = strings.ReplaceAll(d.Message, written, method)
		}
		if d.Severity != diagnostic.Error || d.Range == nil {
			continue
		}
		at := d.Range.Start.Offset
		place := func(message string, start, end int) {
			d.NativeMessage, d.Range, d.NativePosition, d.HasNativeTokenRange = message, semaRange(source, start, end), nil, true
		}
		returned := func(message string) {
			if token := triggerReturnToken.FindStringIndex(source[:at]); token != nil {
				place(message, token[0], token[0]+len("return"))
			} else if token := triggerReturnAhead.FindStringIndex(source[at:]); token != nil {
				place(message, at+token[1]-len("return"), at+token[1])
			}
		}
		switch {
		case d.Code == "GLADESEMA019" && strings.HasSuffix(d.Message, "has invalid return: void method cannot return a value"):
			if statements {
				returned("Trigger bodies must not return a value")
			} else {
				returned("Void method must not return a value")
			}
		case d.Code == "GLADESEMA019" && strings.HasSuffix(d.Message, "has invalid return: method must return "+unit.member.Type):
			returned("Missing return statement required return type: " + unit.member.Type)
		case d.Code == "GLADESEMA014" && triggerRedeclared.MatchString(d.Message):
			name := triggerRedeclared.FindStringSubmatch(d.Message)[1]
			text := "Duplicate variable: "
			if statements && triggerOutermost(body, at-bodyOffset) {
				text = "Duplicate field: "
			}
			if start := anonymousWordOffset(source, at, name); start >= 0 {
				place(text+name, start, start+len(name))
			}
		case triggerUnknownName.MatchString(cmp.Or(d.NativeMessage, d.Message)) && statements:
			name := triggerUnknownName.FindStringSubmatch(cmp.Or(d.NativeMessage, d.Message))[1]
			if fields == nil {
				fields = semaTriggerFields(unit.body)
			}
			if field, later := fields[normalizeName(name)]; later && declaredAfter(unit.body[at-bodyOffset:], field.Name) {
				d.NativeMessage = "Illegal forward reference: " + name
			}
		case d.NativeMessage == "" && triggerUnknownCall.MatchString(d.Message):
			name := triggerUnknownCall.FindStringSubmatch(d.Message)[1]
			if start := anonymousWordOffset(source, at, name); start >= 0 && emptyCall(source[start+len(name):]) {
				place("Method does not exist or incorrect signature: void "+name+"() from the type "+typesys.TriggerDisplayName(unit.typ.Name), start, start+len(name))
			}
		}
	}
	return diagnostics
}

// triggerOutermost reports an offset of a trigger body outside every block.
func triggerOutermost(body string, offset int) bool {
	masked := maskSemaBindingText(body, newSemaCodeSpans(body))
	if offset < 0 || offset > len(masked) {
		return false
	}
	depth := 0
	for _, char := range masked[:offset] {
		switch char {
		case '{', '(':
			depth++
		case '}', ')':
			depth--
		}
	}
	return depth == 0
}

func declaredAfter(rest, name string) bool {
	return regexp.MustCompile(`(?i)[\w>\]]\s+` + regexp.QuoteMeta(name) + `\s*[=;,]`).MatchString(rest)
}

func emptyCall(rest string) bool {
	rest = strings.TrimSpace(rest)
	return strings.HasPrefix(rest, "(") && strings.HasPrefix(strings.TrimSpace(rest[1:]), ")")
}
