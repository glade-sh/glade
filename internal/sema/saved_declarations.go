package sema

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// This file gives the declaration errors of a saved class the text, position
// and company they have in a deployment. The compiler works in steps:
//
//  1. It checks each type's declaration: its name, its modifiers, duplicates
//     and what it overrides. An error is at the declared name.
//  2. It checks the declared names of the members and locals, but not inside a
//     type whose own name is illegal.
//  3. It compiles bodies and initializers, but not those of a type that has an
//     illegal name, a static member it may not have, an override error or a
//     missing required method.
//
// Anonymous Apex reports other text and positions and is not handled here.
//
// NATIVE declaration errors testdata/conformance/declaration_errors/org.tsv:2-898 deploy 50.0-68.0

// savedApexType reports whether a project type was parsed from a class file.
func savedApexType(typ typesys.TypeSymbol) bool {
	return !skipProjectDiagnosticType(typ) && declarationFromParsedSource(typ) && !hasModifier(typ.Modifiers, vm.AnonymousClassModifier)
}

// savedReturnClash reports an override whose return type is not the one of the
// method it overrides. A subtype is a different type (GoRet1, GoRet3).
func savedReturnClash(model *semaTypeMemberView, typ typesys.TypeSymbol, member typesys.MemberSymbol, owner typeMembers, overridden typesys.MemberSymbol) (diagnostic.Diagnostic, bool) {
	if owner.platform || owner.dependency || overridden.Type == "" || member.Type == "" {
		return diagnostic.Diagnostic{}, false
	}
	own := resolvedLifecycleMethod(model, typ.Name, member).Type
	inherited := overridden.Type
	if owner.name != "" {
		inherited = resolvedLifecycleMethod(model, owner.name, overridden).Type
	}
	if savedSameReturnType(own, inherited) {
		return diagnostic.Diagnostic{}, false
	}
	message := "Method return types clash: " + savedReturnTypeText(model, own) + " vs " + savedReturnTypeText(model, inherited) + " from the type " + typ.Name
	return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA016", Message: message, NativeMessage: message, File: typ.File, Range: &member.Range}, true
}

func savedSameReturnType(left, right string) bool {
	if sameInheritedSemaParameterType(left, right) {
		return true
	}
	leftBase, leftArgs := semaGenericBaseAndArgs(left)
	rightBase, rightArgs := semaGenericBaseAndArgs(right)
	if len(leftArgs) != len(rightArgs) {
		return false
	}
	// A spelling with its namespace and one without it name one platform type
	// (HoTypesOk). Two project types never differ only by such a prefix.
	unqualified := func(name string) string {
		namespace, rest, ok := strings.Cut(name, ".")
		if ok && !strings.Contains(rest, ".") && (strings.EqualFold(namespace, "System") || strings.EqualFold(namespace, "Schema")) {
			return rest
		}
		return name
	}
	// One spelling may also carry the project's own namespace. A type of an
	// outer class with that name is not told apart, and reports nothing.
	// The same holds for ns__Foo__c beside Foo__c.
	qualifies := func(long, short string) bool {
		if len(long) <= len(short) || !strings.EqualFold(long[len(long)-len(short):], short) {
			return false
		}
		prefix := long[:len(long)-len(short)]
		return strings.HasSuffix(prefix, ".") || strings.HasSuffix(prefix, "__") && strings.Contains(short, "__")
	}
	if !strings.EqualFold(unqualified(leftBase), unqualified(rightBase)) && !qualifies(leftBase, rightBase) && !qualifies(rightBase, leftBase) {
		return false
	}
	for i := range leftArgs {
		if !savedSameReturnType(leftArgs[i], rightArgs[i]) {
			return false
		}
	}
	return true
}

// savedReturnTypeText is the compiler's spelling of a type in its messages. A
// platform type of the System namespace carries that namespace; primitives,
// Exception and AggregateResult do not.
//
// NATIVE GpTypes GpTypesB GpTypesC GpTypesE testdata/conformance/unknown_methods/org.tsv:2-3060 deploy 50.0-68.0
func savedReturnTypeText(model *semaTypeMemberView, name string) string {
	base, args := semaGenericBaseAndArgs(name)
	if len(args) != 0 {
		texts := make([]string, len(args))
		for i, arg := range args {
			texts[i] = savedReturnTypeText(model, arg)
		}
		return savedReturnTypeText(model, base) + "<" + strings.Join(texts, ",") + ">"
	}
	if semaProjectTypeShadowsPlatform(model, base) {
		return base
	}
	switch strings.ToLower(base) {
	case "type":
		return "System.Type"
	case "iterable":
		return "System.Iterable"
	case "pagereference":
		return "System.PageReference"
	case "sobjecttype":
		return "Schema.SObjectType"
	case "sobjectfield":
		return "Schema.SObjectField"
	}
	if rest, ok := strings.CutPrefix(base, "Schema."); ok {
		if members, _, known := semaLookupTypeMembers(model, rest); known && members.sobject {
			return rest
		}
	}
	if name := savedSystemTypeName(model, base); name != "" {
		return "System." + name
	}
	return base
}

// savedSystemTypeName returns the declared name of a type of the System
// namespace that is written without it, or "".
func savedSystemTypeName(model *semaTypeMemberView, name string) string {
	name = semaCanonicalPlatformAlias(name)
	switch normalizeName(name) {
	case "string", "integer", "long", "double", "decimal", "boolean", "id", "date", "datetime", "time", "blob", "object",
		"sobject", "list", "set", "map", "void", "exception", "aggregateresult":
		return ""
	}
	if strings.Contains(name, ".") || model == nil || model.state == nil || model.state.platform == nil || model.state.platform.platform == nil {
		return ""
	}
	// The registry holds a System type under its bare name, with or without
	// the namespace; a type of another namespace has a dotted name.
	symbol, ok := model.state.platform.platform.symbolForKey(normalizeName(name))
	if !ok || strings.Contains(symbol.Name, ".") && !strings.EqualFold(symbol.Name, "System."+name) || symbol.Namespace != "" && !strings.EqualFold(symbol.Namespace, "System") {
		return ""
	}
	if members, _, known := semaLookupTypeMembers(model, name); !known || !members.platform || members.sobject {
		return ""
	}
	return name
}

// savedObjectToString is Object's String toString() for a declaration of
// toString() with another return type (GoRetToString, GoRetToString2).
// hashCode() and equals(Object) are not inherited that way (HoHash, GoRetEq).
func savedObjectToString(member typesys.MemberSymbol) (typesys.MemberSymbol, bool) {
	if len(member.Parameters) != 0 || !strings.EqualFold(member.Name, "toString") || sameSemaSignatureType(member.Type, "String") {
		return typesys.MemberSymbol{}, false
	}
	return typesys.MemberSymbol{Kind: apexast.DeclarationMethod, Name: "toString", Type: "String", Modifiers: []string{"public", "virtual"}}, true
}

// savedHiddenMethodDiagnostic reports a declaration without override that has
// the signature of an inherited method it cannot replace: a fixed instance
// method, or a static one. Private methods are not inherited (GoHide1).
func savedHiddenMethodDiagnostic(model *semaTypeMemberView, sources *semaSources, typ typesys.TypeSymbol, member typesys.MemberSymbol) (diagnostic.Diagnostic, bool) {
	owner := semaTypeMembersName(typ)
	seen := map[string]bool{normalizeName(owner): true}
	for current := resolveNestedTypeName(model, owner, typ.SuperClass); current != "" && !seen[normalizeName(current)]; {
		seen[normalizeName(current)] = true
		members, ok := model.lookup(normalizeName(current))
		if !ok || members.platform || members.dependency {
			break
		}
		for _, candidate := range members.methods[normalizeName(member.Name)] {
			if !sameInheritedSemaSignature(model, members.name, candidate, owner, member) {
				continue
			}
			if hasModifier(candidate.Modifiers, "private") || !hasExplicitDeclarationVisibility(candidate.Modifiers) ||
				hasModifier(candidate.Modifiers, "virtual") || hasModifier(candidate.Modifiers, "abstract") || hasModifier(candidate.Modifiers, "override") {
				return diagnostic.Diagnostic{}, false
			}
			signature := semaNativeOverrideSignature(model, typ.Name, member)
			if hasModifier(candidate.Modifiers, "static") {
				where := typ.Range
				if positions, ok := sources.declarationPositionsForType(typ); ok {
					where = positions.nameRange("class_declaration", typ.LocalName, typ.Range)
				}
				message := "Cannot override static method: " + semaNativeOverrideSignature(model, members.name, candidate) + " with " + signature
				return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA016", Message: message, NativeMessage: message, File: typ.File, Range: &where}, true
			}
			if hasModifier(member.Modifiers, "override") {
				// The override check reports it.
				return diagnostic.Diagnostic{}, false
			}
			message := "Non-virtual, non-abstract methods cannot be overridden: " + signature
			return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA016", Message: message, NativeMessage: message, File: typ.File, Range: &member.Range}, true
		}
		current = members.superClass
	}
	return diagnostic.Diagnostic{}, false
}

// savedModifierText maps Glade's explanation of a modifier error to the
// compiler's text. rank orders the errors of one method, of which the compiler
// reports the first (GoStat In3, global_method_error_order/org.tsv).
func savedModifierText(message string) (text string, rank int) {
	for i, entry := range []struct{ prefix, part, text string }{
		{"global method ", "requires a global enclosing type", "Defining type for global methods must be declared as global"},
		{"method ", "cannot be both abstract and virtual", "abstract are by default virtual"},
		{"method ", "cannot be both abstract and static", "static methods cannot be abstract"},
		{"method ", "cannot be both virtual and static", "virtual methods cannot be static"},
		{"inner type ", "cannot declare a static method", "static can only be used on methods of a top level type"},
		{"static can only be used on methods", "", "static can only be used on methods of a top level type"},
		{"static can only be used on fields", "", "static can only be used on fields of a top level type"},
		{"method ", "cannot be both override and static", "static methods cannot be override"},
		{"protected method ", "cannot be static", "protected methods cannot be static"},
		{"method ", "cannot explicitly declare final", "methods are by default final"},
		{"abstract method ", "cannot have a body", "Abstract methods cannot have a body"},
		{"method ", "must have a body", "Method must have a body"},
		{"concrete class ", "declares abstract method", "Defining type for abstract methods must be declared as abstract"},
		{"class ", "cannot be both abstract and virtual", "abstract are by default virtual"},
		{"class ", "cannot be declared final", "classes are by default final"},
		{"class ", "cannot be declared static", "static is not allowed on classes"},
	} {
		if strings.HasPrefix(message, entry.prefix) && strings.Contains(message, entry.part) {
			return entry.text, i + 1
		}
	}
	return "", 0
}

type savedTypeErrors struct {
	typ         typesys.TypeSymbol
	facts       *sourceFacts
	positions   *semaDeclarationPositions
	name        diagnostic.Range
	illegalName bool
	// bodiesSkipped: the type has an error of step 1 that keeps the compiler
	// from its bodies.
	bodiesSkipped bool
}

// savedDeclarationDiagnostics applies the steps above to a finished analysis.
func savedDeclarationDiagnostics(index typesys.Index, sources *semaSources, diagnostics []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	files := make(map[string]bool)
	failed := make(map[string]bool)
	for _, d := range diagnostics {
		if d.Severity == diagnostic.Error && d.File != "" {
			failed[d.File] = true
		}
		if d.Severity == diagnostic.Error && d.Range != nil && savedDeclarationCode(d.Code) {
			files[d.File] = true
		}
	}
	if len(files) == 0 {
		return diagnostics
	}
	byFile := make(map[string][]*savedTypeErrors)
	for _, typ := range index.Types {
		if !files[typ.File] || !savedApexType(typ) {
			continue
		}
		facts, known := sources.factsForType(typ)
		positions, parsed := sources.declarationPositionsForType(typ)
		if !known || !parsed {
			continue
		}
		byFile[typ.File] = append(byFile[typ.File], &savedTypeErrors{typ: typ, facts: facts, positions: positions,
			name: positions.nameRange(string(typ.Kind)+"_declaration", typ.LocalName, typ.Range)})
	}
	// A method that a rejected type requires is no error of the class: it only
	// depends on that type (BRG4LeafOwn, compile_gate.json).
	rejected := make(map[string]bool)
	for _, typ := range index.Types {
		if failed[typ.File] {
			rejected[normalizeName(semaTypeMembersName(typ))] = true
		}
	}
	out := make([]diagnostic.Diagnostic, 0, len(diagnostics))
	type memberRow struct {
		file   string
		offset int
	}
	best := make(map[memberRow]int)
	rank := func(d diagnostic.Diagnostic) int {
		if d.Code == "GLADESEMA031" {
			return 0
		}
		if _, r := savedModifierText(d.Message); r != 0 {
			return r
		}
		return 100
	}
	for _, d := range diagnostics {
		owner := savedOwner(byFile[d.File], d)
		if owner == nil {
			out = append(out, d)
			continue
		}
		if match := annotationDuplicateLocal.FindStringSubmatch(d.Message); match != nil && d.NativeMessage == "" {
			d.NativeMessage = "Duplicate variable: " + match[1]
		}
		if d.Code == "APEXPARSE002" || d.Code == "APEXPARSE003" {
			if d.Range.Start.Offset == owner.name.Start.Offset {
				owner.illegalName, owner.bodiesSkipped = true, true
			}
			out = append(out, d)
			continue
		}
		if d.Code == "GLADESEMA032" && strings.Contains(d.Message, "cannot be both abstract and override") && d.NativeMessage == "" {
			// abstract override is legal; the override checks judge it (GoAbsOk).
			continue
		}
		if owner.typ.NestingDepth > 1 && d.Range.Start.Offset > owner.name.Start.Offset {
			// The compiler reports the nested type and nothing inside it
			// (FsNest, GoStat).
			continue
		}
		member, declared := owner.member(d)
		if declared && (d.Code == "GLADESEMA031" || d.Code == "GLADESEMA032") {
			key := memberRow{d.File, member.Range.Start.Offset}
			if r, ok := best[key]; !ok || rank(d) < r {
				best[key] = rank(d)
			}
		}
		skipped := owner.bodiesSkipped
		out = append(out, owner.present(d, member, declared)...)
		if d.Code == "GLADESEMA017" && d.RequiredBy != "" && rejected[normalizeName(d.RequiredBy)] {
			owner.bodiesSkipped = skipped
		}
	}
	for _, types := range byFile {
		for _, nested := range types {
			if nested.typ.NestingDepth < 2 {
				continue
			}
			for _, outer := range types {
				if strings.EqualFold(outer.typ.Name, nested.typ.OwnerName) {
					outer.bodiesSkipped = true
				}
			}
		}
	}
	type row struct {
		file, text string
		offset     int
	}
	reported := make(map[row]bool)
	return savedDeclarationOrder(byFile, slices.DeleteFunc(out, func(d diagnostic.Diagnostic) bool {
		if d.NativePosition != nil && d.NativeMessage != "" && savedDeclarationCode(d.Code) && d.Message != abstractAccessorBody {
			// Two checks can find one error, with ranges of their own.
			key := row{d.File, d.NativeMessage, d.NativePosition.Offset}
			if reported[key] {
				return true
			}
			reported[key] = true
		}
		owner := savedOwner(byFile[d.File], d)
		if owner == nil {
			return false
		}
		if owner.skipped(byFile[d.File], d) {
			return true
		}
		if d.Code != "GLADESEMA032" {
			return false
		}
		r, ok := best[memberRow{d.File, d.Range.Start.Offset}]
		_, own := savedModifierText(d.Message)
		return ok && own != 0 && r < own
	}))
}

// savedDeclarationOrder lists the declaration errors of a file before the
// illegal names, as the compiler does (FsInner2, HoBodyInner, HoResB).
func savedDeclarationOrder(byFile map[string][]*savedTypeErrors, diagnostics []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	step := func(d diagnostic.Diagnostic) int {
		switch d.Code {
		case "GLADESEMA016", "GLADESEMA017", "GLADESEMA030", "GLADESEMA031", "GLADESEMA032":
			return 1
		case "APEXPARSE002", "APEXPARSE003":
			return 2
		}
		return 0
	}
	slots := make(map[string][]int)
	for i, d := range diagnostics {
		if byFile[d.File] != nil && d.Severity == diagnostic.Error && step(d) != 0 {
			slots[d.File] = append(slots[d.File], i)
		}
	}
	for _, slot := range slots {
		rows := make([]diagnostic.Diagnostic, len(slot))
		for i, at := range slot {
			rows[i] = diagnostics[at]
		}
		slices.SortStableFunc(rows, func(a, b diagnostic.Diagnostic) int { return step(a) - step(b) })
		for i, at := range slot {
			diagnostics[at] = rows[i]
		}
	}
	return diagnostics
}

// savedMemberModifierDiagnostics reports modifiers of a member of a saved class.
//
// NATIVE access words testdata/conformance/access_modifiers/rows.tsv:2-471 deploy 50.0, 58.0, 62.0, 67.0, 68.0
func savedMemberModifierDiagnostics(typ typesys.TypeSymbol, member typesys.MemberSymbol) []diagnostic.Diagnostic {
	if !savedApexType(typ) || typ.Kind != apexast.DeclarationClass {
		return nil
	}
	var diagnostics []diagnostic.Diagnostic
	add := func(message string) {
		d := declarationContractDiagnostic(typ, member.Range, message)
		d.NativeMessage = message
		diagnostics = append(diagnostics, d)
	}
	access := accessModifierError(member.Modifiers, member.Kind == apexast.DeclarationMethod)
	if access != "" {
		add(access)
	}
	if access == "" && hasModifier(member.Modifiers, "protected") {
		// NATIVE MfEnProt, MfIfProt testdata/conformance/access_modifiers_inner/rows.tsv deploy 50.0, 62.0, 67.0, 68.0
		switch member.Kind {
		case apexast.DeclarationEnum:
			add("protected is not allowed in enums")
			add("protected is not allowed on enums")
		case apexast.DeclarationInterface:
			add("protected is not allowed on interfaces")
		}
	}
	if member.Kind != apexast.DeclarationField && member.Kind != apexast.DeclarationProperty {
		return diagnostics
	}
	if member.Kind == apexast.DeclarationProperty {
		for _, modifier := range []string{"virtual", "abstract", "override"} {
			if hasModifier(member.Modifiers, modifier) {
				add(modifier + " is not allowed on properties")
			}
		}
		if hasModifier(member.Modifiers, "abstract") {
			for range member.Accessors {
				add(abstractAccessorBody)
			}
		}
	}
	if access == "" && typ.NestingDepth == 0 && hasModifier(member.Modifiers, "protected") && hasModifier(member.Modifiers, "static") {
		if member.Kind == apexast.DeclarationProperty {
			add("protected properties cannot be static")
		} else {
			add("protected fields cannot be static")
		}
	}
	return diagnostics
}

// abstractAccessorBody is reported once for each accessor of a property.
const abstractAccessorBody = "Abstract methods cannot have a body"

// accessModifierError is the error of the access words of a declaration.
// protected goes with one of the others; private, public and global exclude
// each other. every also looks for other repeated modifiers.
func accessModifierError(modifiers []string, every bool) string {
	scopes := 0
	seen := make(map[string]bool, len(modifiers))
	for _, modifier := range modifiers {
		name := normalizeName(modifier)
		access := name == "private" || name == "public" || name == "global"
		if strings.HasPrefix(name, "@") || !every && !access && name != "protected" {
			continue
		}
		if seen[name] {
			return "Duplicate modifier: " + name
		}
		seen[name] = true
		if access {
			scopes++
		}
	}
	if scopes > 1 {
		return "Declarations can only have one scope"
	}
	return ""
}

// savedProtectedMethodDiagnostic reports a protected method that a class adds
// although nothing can extend it (GoConcrete).
func savedProtectedMethodDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol) (diagnostic.Diagnostic, bool) {
	if !hasModifier(member.Modifiers, "protected") || hasModifier(member.Modifiers, "override") || isRemoteActionMethod(member) ||
		hasModifier(typ.Modifiers, "virtual") || hasModifier(typ.Modifiers, "abstract") {
		return diagnostic.Diagnostic{}, false
	}
	d := declarationContractDiagnostic(typ, member.Range, "New protected methods cannot be defined in non-virtual classes")
	d.NativeMessage = d.Message
	return d, true
}

// savedTriggerDiagnostics keeps the first error of each trigger: the compiler
// stops there. A syntax error is left with its companions.
//
// NATIVE FiTrg, FiBad__Trg, GoTrg*, Join testdata/conformance/declaration_errors/org.tsv:2-898 deploy 50.0-68.0
func savedTriggerDiagnostics(index typesys.Index, diagnostics []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	if len(diagnostics) == 0 {
		return diagnostics
	}
	first := make(map[string]int)
	for _, trigger := range index.Triggers {
		if !trigger.Dependency && trigger.File != "" {
			first[trigger.File] = -1
		}
	}
	for i, d := range diagnostics {
		at, ok := first[d.File]
		if !ok || d.Severity != diagnostic.Error {
			continue
		}
		if d.Range == nil || strings.HasPrefix(d.Code, "APEXPARSE") && d.Code != "APEXPARSE002" && d.Code != "APEXPARSE003" {
			delete(first, d.File)
			continue
		}
		if at < 0 || d.Range.Start.Offset < diagnostics[at].Range.Start.Offset {
			first[d.File] = i
		}
	}
	drop := func(i int) bool {
		at, ok := first[diagnostics[i].File]
		return ok && at != i && diagnostics[i].Severity == diagnostic.Error
	}
	out := make([]diagnostic.Diagnostic, 0, len(diagnostics))
	for i, d := range diagnostics {
		if !drop(i) {
			out = append(out, d)
		}
	}
	return out
}

func savedDeclarationCode(code string) bool {
	switch code {
	case "APEXPARSE002", "APEXPARSE003", "GLADESEMA014", "GLADESEMA016", "GLADESEMA017", "GLADESEMA030", "GLADESEMA031", "GLADESEMA032":
		return true
	}
	return false
}

// savedOwner is the innermost type around the diagnostic.
func savedOwner(types []*savedTypeErrors, d diagnostic.Diagnostic) *savedTypeErrors {
	if d.Severity != diagnostic.Error || d.Range == nil {
		return nil
	}
	var owner *savedTypeErrors
	for _, candidate := range types {
		if at := d.Range.Start.Offset; candidate.typ.Range.Start.Offset <= at && at < candidate.typ.Range.End.Offset &&
			(owner == nil || owner.typ.NestingDepth < candidate.typ.NestingDepth) {
			owner = candidate
		}
	}
	return owner
}

// member is the member whose whole declaration the diagnostic is about.
func (t *savedTypeErrors) member(d diagnostic.Diagnostic) (typesys.MemberSymbol, bool) {
	for _, member := range t.typ.Members {
		if member.Range.Start.Offset == d.Range.Start.Offset && member.Range.End.Offset == d.Range.End.Offset {
			return member, true
		}
	}
	return typesys.MemberSymbol{}, false
}

func (t *savedTypeErrors) memberPosition(member typesys.MemberSymbol) (diagnostic.Position, bool) {
	kind := ""
	switch member.Kind {
	case apexast.DeclarationMethod:
		kind = "method_declaration"
	case apexast.DeclarationConstructor:
		kind = "constructor_declaration"
	case apexast.DeclarationProperty:
		kind = "property"
	case apexast.DeclarationInitializer:
		if member.BodyRange != nil {
			return member.BodyRange.Start, true
		}
		return diagnostic.Position{}, false
	default:
		return diagnostic.Position{}, false
	}
	name := member.Name
	if member.Kind == apexast.DeclarationConstructor && name == "" {
		name = t.typ.LocalName
	}
	return t.positions.nameRange(kind, name, member.Range).Start, true
}

// present gives one declaration error its text and position.
func (t *savedTypeErrors) present(d diagnostic.Diagnostic, member typesys.MemberSymbol, declared bool) []diagnostic.Diagnostic {
	switch d.Code {
	case "GLADESEMA016", "GLADESEMA017", "GLADESEMA030", "GLADESEMA031", "GLADESEMA032":
	default:
		return []diagnostic.Diagnostic{d}
	}
	// Without the compiler's text it is Glade's own account of the header, and
	// no reason to drop a type that the compiler does report.
	if d.Code == "GLADESEMA016" || d.Code == "GLADESEMA017" && d.NativeMessage != "" || isInnerTypeNestingDiagnostic(d) {
		t.bodiesSkipped = true
	}
	if d.NativeMessage == "" {
		d.NativeMessage, _ = savedModifierText(d.Message)
	}
	if declared && d.Code == "GLADESEMA031" && member.Kind == apexast.DeclarationConstructor && d.NativeMessage == "" {
		constructor := member
		constructor.Name, constructor.Type = "<init>", "void"
		d.NativeMessage = "Method already defined: <init> " + nativeLifecycleSignature(t.typ.Name, constructor) + " from the type " + t.typ.Name
	}
	var before []diagnostic.Diagnostic
	if t.typ.NestingDepth > 0 && d.Code == "GLADESEMA032" {
		const field = "static can only be used on fields of a top level type"
		switch {
		case d.Message == field && declared && member.Kind == apexast.DeclarationProperty:
			// The property's hidden field has the error too, without a position.
			hidden, noLine := d, 0
			hidden.NativeMessage, hidden.NativeLine = field, &noLine
			before = append(before, hidden)
			d.NativeMessage = "static can only be used on properties of a top level type"
			t.bodiesSkipped = true
		case d.Message == field, d.NativeMessage == "static can only be used on methods of a top level type",
			d.NativeMessage == "Inner types are not allowed to have static blocks":
			t.bodiesSkipped = true
		}
	}
	if d.NativePosition == nil && d.NativeLine == nil {
		if declared {
			if position, ok := t.memberPosition(member); ok {
				d.NativePosition = &position
			}
		} else if !isInnerTypeNestingDiagnostic(d) && d.Range.Start.Offset == t.typ.Range.Start.Offset && d.Range.End.Offset == t.typ.Range.End.Offset {
			position := t.name.Start
			d.NativePosition = &position
		}
	}
	return append(before, d)
}

// skipped reports a diagnostic in a part of the source that the compiler did
// not reach.
func (t *savedTypeErrors) skipped(types []*savedTypeErrors, d diagnostic.Diagnostic) bool {
	at := d.Range.Start.Offset
	identifier := d.Code == "APEXPARSE002" || d.Code == "APEXPARSE003"
	if strings.HasPrefix(d.Code, "APEXPARSE") && !identifier {
		return false // The parser reads the whole file.
	}
	if !identifier && savedDeclarationCode(d.Code) && !t.inBody(at) {
		return false
	}
	// Neither names nor the types of members are resolved inside a type with an
	// illegal name (HoResB, FiBadErr__A).
	for _, outer := range types {
		if outer.illegalName && outer.typ.Range.Start.Offset <= at && at < outer.typ.Range.End.Offset && at > outer.bodyStart() {
			return true
		}
	}
	return !identifier && t.bodiesSkipped && t.inBody(at)
}

// bodyStart is the offset of the type's opening brace.
func (t *savedTypeErrors) bodyStart() int {
	source := t.positions.source
	for at := t.name.End.Offset; at < len(source) && at < t.typ.Range.End.Offset; at++ {
		if source[at] == '{' && t.facts.containsCode(at) {
			return at
		}
	}
	return t.typ.Range.End.Offset
}

// inBody reports an offset inside a method body, an accessor or an initializer.
func (t *savedTypeErrors) inBody(at int) bool {
	for _, member := range t.typ.Members {
		if at < member.Range.Start.Offset || at >= member.Range.End.Offset {
			continue
		}
		switch member.Kind {
		case apexast.DeclarationField:
			return at > member.Range.Start.Offset
		case apexast.DeclarationProperty:
			position, ok := t.memberPosition(member)
			return ok && at > position.Offset
		default:
			return member.BodyRange != nil && at > member.BodyRange.Start.Offset
		}
	}
	return false
}
