package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

// nestedTypeVisibilityCode carries "Type is not visible" for a nested source
// type spelled from outside its top-level type.
const nestedTypeVisibilityCode = "GLADESEMA036"

// nestedTypeVisibilityMessage reports the native rejection for a type text
// that names a private or default-access nested source type from code outside
// its top-level type. Native rows: testdata/conformance/nested_type_visibility
// (owner and plain orgs, API 62/67, anonymous and named): a nested class,
// enum or interface without public or global is visible inside its top-level
// type only; @TestVisible lifts that for @IsTest classes. The message spells
// the type in its declared case, prefixed with the project namespace, and
// keeps a generic wrapper around it.
func (a *Analyzer) nestedTypeVisibilityMessage(model *semaTypeMemberView, owner typesys.TypeSymbol, typeText string) (string, bool) {
	message, _, hidden := a.nestedTypeVisibility(model, owner, typeText)
	return message, hidden
}

// nestedTypeConstructionMessage names only the hidden type for a `new`
// expression: native spells `new List<Outer.Hidden>()` as the bare type.
func (a *Analyzer) nestedTypeConstructionMessage(model *semaTypeMemberView, owner typesys.TypeSymbol, typeText string) (string, bool) {
	_, displays, hidden := a.nestedTypeVisibility(model, owner, typeText)
	if !hidden {
		return "", false
	}
	return "Type is not visible: " + displays[0], true
}

func (a *Analyzer) nestedTypeVisibility(model *semaTypeMemberView, owner typesys.TypeSymbol, typeText string) (string, []string, bool) {
	if a == nil || model == nil {
		return "", nil, false
	}
	if model.anonymous && owner.Namespace == "" {
		owner.Namespace = a.namespace
	}
	if !strings.Contains(typeText, ".") && !a.ownerInheritsSource(model, owner) {
		return "", nil, false
	}
	message := strings.Join(strings.Fields(typeText), "")
	var displays []string
	for _, ref := range extractTypeNames(typeText) {
		display, bad := a.hiddenNestedTypeDisplay(model, owner, ref)
		if !bad {
			continue
		}
		displays = append(displays, display)
		message = replaceTypeToken(message, strings.Join(strings.Fields(ref), ""), display)
	}
	if len(displays) == 0 {
		return "", nil, false
	}
	for strings.HasSuffix(message, "[]") {
		message = "List<" + strings.TrimSuffix(message, "[]") + ">"
	}
	return "Type is not visible: " + message, displays, true
}

func (a *Analyzer) hiddenNestedTypeDisplay(model *semaTypeMemberView, owner typesys.TypeSymbol, ref string) (string, bool) {
	ref = strings.TrimSpace(ref)
	// An installed DataWeave script has a generated class but no Apex
	// declaration for its outer type. Cross-namespace visibility comes from
	// the script metadata.
	if _, name, qualified := strings.Cut(ref, "."); qualified && strings.HasPrefix(strings.ToLower(name), "dataweavescriptresource.") {
		if target, known := model.lookupName(ref); known && target.dataWeaveScriptResource &&
			target.namespace != "" && !strings.EqualFold(target.namespace, owner.Namespace) && !hasModifier(target.modifiers, "global") {
			return ref, true
		}
	}
	if root, rest, ok := strings.Cut(ref, "."); ok && a.namespace != "" && strings.EqualFold(root, a.namespace) {
		ref = rest
	}
	if name := semaDMLHiddenType(owner.EffectiveAPIVersion, ref, model); name != "" {
		return name, true
	}
	if !model.anonymous && savedApexType(owner) {
		// dependent_columns/org.tsv: a hidden platform type reports at the same
		// tokens and with the same wrapper text as a hidden nested type.
		if name := hiddenPlatformType(owner.EffectiveAPIVersion, ref, model); name != "" {
			return name, true
		}
	}
	parts := strings.Split(ref, ".")
	if len(parts) < 2 {
		return a.inheritedHiddenNestedDisplay(model, owner, ref)
	}
	top, ok := model.lookupName(parts[0])
	if !ok || top.platform || top.sobject || (top.dependency && !sameNamespaceVisibilityDependency(owner, top)) {
		return "", false
	}
	topName := visibilityLocalName(owner, top)
	if strings.Contains(topName, ".") {
		return "", false
	}
	ownerTop := owner.Name
	if dot := strings.IndexByte(ownerTop, '.'); dot >= 0 {
		ownerTop = ownerTop[:dot]
	}
	sameTree := strings.EqualFold(ownerTop, topName)
	ownerIsTest := false
	if !sameTree {
		if ownerMembers, found := model.lookupName(ownerTop); found {
			ownerIsTest = ownerMembers.isTest
		}
		ownerIsTest = ownerIsTest || owner.IsTest
	}
	display := topName
	for end := 2; end <= len(parts); end++ {
		members, found := model.lookupName(strings.Join(parts[:end], "."))
		if !found || members.platform || (members.dependency && !sameNamespaceVisibilityDependency(owner, members)) {
			return "", false
		}
		display = visibilityLocalName(owner, members)
		if strings.Count(display, ".") != end-1 {
			return "", false
		}
		if hasModifier(members.modifiers, "public") || hasModifier(members.modifiers, "global") {
			continue
		}
		if sameTree || members.testVisible && ownerIsTest {
			continue
		}
		if a.namespace != "" {
			display = a.namespace + "." + display
		}
		return display, true
	}
	return "", false
}

func sameNamespaceVisibilityDependency(owner typesys.TypeSymbol, members typeMembers) bool {
	return members.dependency && members.receiverDependencySource && owner.Namespace != "" &&
		strings.EqualFold(owner.Namespace, members.namespace)
}

func visibilityLocalName(owner typesys.TypeSymbol, members typeMembers) string {
	if sameNamespaceVisibilityDependency(owner, members) && len(members.name) > len(members.namespace) &&
		strings.EqualFold(members.name[:len(members.namespace)+1], members.namespace+".") {
		return members.name[len(members.namespace)+1:]
	}
	return members.name
}

func nestedTypeVisibilityDiagnostic(typ typesys.TypeSymbol, message string, rng *diagnostic.Range) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: nestedTypeVisibilityCode, Message: message, NativeMessage: message, File: typ.File, Range: rng}
}

// replaceTypeToken replaces the first whole-identifier occurrence of old.
func replaceTypeToken(text, old, replacement string) string {
	isIdent := func(b byte) bool {
		return b == '_' || b == '.' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
	}
	for from := 0; from <= len(text)-len(old); {
		at := strings.Index(text[from:], old)
		if at < 0 {
			break
		}
		at += from
		end := at + len(old)
		if (at == 0 || !isIdent(text[at-1])) && (end == len(text) || !isIdent(text[end])) {
			return text[:at] + replacement + text[end:]
		}
		from = at + 1
	}
	return text
}

// inheritedHiddenNestedDisplay reports a bare name that a class inherits from
// its superclass as a nested type it may not see. Native rows
// (standard_object_shape_compile I01-I16): a subclass of Outer cannot use a
// private or default-access nested type of Outer, spelled bare or qualified;
// the message names the qualified type.
func (a *Analyzer) inheritedHiddenNestedDisplay(model *semaTypeMemberView, owner typesys.TypeSymbol, ref string) (string, bool) {
	members, found := a.scopedNestedType(model, owner.Name, ref)
	if !found || members.platform || members.sobject || (members.dependency && !sameNamespaceVisibilityDependency(owner, members)) {
		return "", false
	}
	if hasModifier(members.modifiers, "public") || hasModifier(members.modifiers, "global") {
		return "", false
	}
	ownerTop := owner.Name
	if dot := strings.IndexByte(ownerTop, '.'); dot >= 0 {
		ownerTop = ownerTop[:dot]
	}
	top := visibilityLocalName(owner, members)
	if dot := strings.IndexByte(top, '.'); dot >= 0 {
		top = top[:dot]
	}
	if strings.EqualFold(ownerTop, top) {
		return "", false
	}
	ownerIsTest := owner.IsTest
	if ownerMembers, known := model.lookupName(ownerTop); known {
		ownerIsTest = ownerIsTest || ownerMembers.isTest
	}
	if members.testVisible && ownerIsTest {
		return "", false
	}
	display := visibilityLocalName(owner, members)
	if a.namespace != "" {
		display = a.namespace + "." + display
	}
	return display, true
}

// nestedTypeVisibilityMemberRange places a hidden-type error where native
// reports it for a declaration (nested_type_visibility/org.tsv, named W01 to
// W04, W16): a field at its type, a parameter at its name, a method
// return type and a property at the member name. A field's range is its name,
// a method's or property's starts at its modifiers, and a parameter's covers
// type and name; the token is found in the source. The member's own range is
// the fallback.
func nestedTypeVisibilityMemberRange(source string, member typesys.MemberSymbol) *diagnostic.Range {
	fallback := member.Range
	start, end := member.Range.Start.Offset, member.Range.End.Offset
	if start < 0 || end > len(source) || start >= end {
		return &fallback
	}
	switch member.Kind {
	case apexast.DeclarationField:
		if typeStart, typeEnd, found := nestedTypeTextBefore(source, start, member.Type); found {
			return semaRange(source, typeStart, typeEnd)
		}
	case apexast.DeclarationMethod, apexast.DeclarationProperty:
		if _, typeEnd, found := nestedTypeTextAfter(source, start, end, member.Type); found {
			if nameStart, nameEnd, ok := nestedIdentifierAfter(source, typeEnd, member.Name); ok {
				return semaRange(source, nameStart, nameEnd)
			}
		}
	}
	return &fallback
}

// nestedParameterRange is the parameter-name token of a parameter whose range
// covers its type and name.
func nestedParameterRange(source string, param apexast.Parameter) *diagnostic.Range {
	fallback := param.Range
	end := param.Range.End.Offset
	if end > len(source) || end-len(param.Name) < param.Range.Start.Offset {
		return &fallback
	}
	if !strings.EqualFold(source[end-len(param.Name):end], param.Name) {
		return &fallback
	}
	return semaRange(source, end-len(param.Name), end)
}

func nestedStripSpace(text string) string {
	return strings.Join(strings.Fields(text), "")
}

// nestedTypeTextBefore finds the type text that ends just before offset.
func nestedTypeTextBefore(source string, offset int, typeText string) (int, int, bool) {
	want := nestedStripSpace(typeText)
	if want == "" || offset > len(source) {
		return 0, 0, false
	}
	j := offset - 1
	for j >= 0 && (source[j] == ' ' || source[j] == '\t' || source[j] == '\r' || source[j] == '\n') {
		j--
	}
	end := j + 1
	for k := len(want) - 1; k >= 0; k-- {
		for j >= 0 && (source[j] == ' ' || source[j] == '\t' || source[j] == '\r' || source[j] == '\n') {
			j--
		}
		if j < 0 || !strings.EqualFold(source[j:j+1], want[k:k+1]) {
			return 0, 0, false
		}
		j--
	}
	return j + 1, end, true
}

// nestedTypeTextAfter finds the first whole-token occurrence of the type text
// in source[from:to], skipping modifiers and annotations before it.
func nestedTypeTextAfter(source string, from, to int, typeText string) (int, int, bool) {
	want := nestedStripSpace(typeText)
	if want == "" {
		return 0, 0, false
	}
	for i := from; i < to; i++ {
		if !isApexIdentifierChar(source[i]) || i > 0 && isApexIdentifierChar(source[i-1]) {
			continue
		}
		j, k := i, 0
		for j < to && k < len(want) {
			if source[j] == ' ' || source[j] == '\t' || source[j] == '\r' || source[j] == '\n' {
				j++
				continue
			}
			if !strings.EqualFold(source[j:j+1], want[k:k+1]) {
				break
			}
			j++
			k++
		}
		if k == len(want) && (j >= len(source) || !isApexIdentifierChar(source[j])) {
			return i, j, true
		}
	}
	return 0, 0, false
}

// nestedIdentifierAfter is the identifier token that follows offset.
func nestedIdentifierAfter(source string, offset int, name string) (int, int, bool) {
	i := offset
	for i < len(source) && (source[i] == ' ' || source[i] == '\t' || source[i] == '\r' || source[i] == '\n') {
		i++
	}
	end := i + len(name)
	if name == "" || end > len(source) || !strings.EqualFold(source[i:end], name) || end < len(source) && isApexIdentifierChar(source[end]) {
		return 0, 0, false
	}
	return i, end, true
}

// nestedTypeNameRange is the declared name of a type. Native reports a hidden
// interface in an implements clause at the implementing class's name
// (nested_type_visibility/org.tsv W16, col 14 of `public class W16 implements`).
func nestedTypeNameRange(source string, typ typesys.TypeSymbol) *diagnostic.Range {
	fallback := typ.Range
	name := typ.LocalName
	if name == "" {
		name = typ.Name
	}
	for i := typ.Range.Start.Offset; i >= 0 && i+len(name) <= len(source); i++ {
		if !strings.EqualFold(source[i:i+len(name)], name) || i > 0 && isApexIdentifierChar(source[i-1]) ||
			i+len(name) < len(source) && isApexIdentifierChar(source[i+len(name)]) {
			continue
		}
		return semaRange(source, i, i+len(name))
	}
	return &fallback
}

// dropConstructionAfterDeclaration removes the hidden-type error at a `new`
// token that initializes a declaration whose own type token already reported
// the same type: nested_type_visibility/org.tsv V035VisOut m_v01 to m_v04 and
// standard_object_shape_compile/org.tsv named H02 report the declaration only. A for-each keeps both
// (W10: the iterable `new` follows a `:`, not an `=`).
func dropConstructionAfterDeclaration(diagnostics []diagnostic.Diagnostic, source string, absentObject func(string) bool) []diagnostic.Diagnostic {
	var reported []diagnostic.Diagnostic
	for _, d := range diagnostics {
		if isDeclaredTypeError(d) {
			reported = append(reported, d)
		}
	}
	if len(reported) == 0 {
		return diagnostics
	}
	diagnostics = dropAssignmentWithRejectedType(diagnostics, reported, source, absentObject)
	if len(reported) < 2 {
		return diagnostics
	}
	isConstruction := func(d diagnostic.Diagnostic) bool {
		at := d.Range.Start.Offset
		return at >= 0 && at+3 <= len(source) && strings.EqualFold(source[at:at+3], "new") && (at+3 == len(source) || !isApexIdentifierChar(source[at+3]))
	}
	out := diagnostics[:0:0]
	for _, d := range diagnostics {
		if isDeclaredTypeError(d) && isConstruction(d) {
			dropped := false
			for _, earlier := range reported {
				from, to := earlier.Range.End.Offset, d.Range.Start.Offset
				if earlier.File == d.File && from <= to && to <= len(source) && !isConstruction(earlier) &&
					semaNativeDiagnosticText(earlier) == semaNativeDiagnosticText(d) {
					between := source[from:to]
					if next := semaQueryStart(source, from); source[next] == '=' || source[next] == '.' {
						continue // a reference to a variable, not a declared type
					}
					if strings.Contains(between, "=") && !strings.ContainsAny(between, ";{}:") {
						dropped = true
						break
					}
				}
			}
			if dropped {
				continue
			}
		}
		out = append(out, d)
	}
	return out
}

// isDeclaredTypeError is a hidden-type error or an unknown-type error with the
// native wording, which is how a rejected type reference reports.
func isDeclaredTypeError(d diagnostic.Diagnostic) bool {
	if d.Range == nil {
		return false
	}
	return d.Code == nestedTypeVisibilityCode || d.Code == "GLADESEMA006" && strings.HasPrefix(d.NativeMessage, "Invalid type: ")
}

// nestedInstanceofOperandRange finds the left operand of the instanceof whose
// type token starts at typeStart: an identifier chain with call and index
// groups, ending just before the keyword.
func nestedInstanceofOperandRange(source string, typeStart int) (int, int, bool) {
	i := typeStart - 1
	skip := func() {
		for i >= 0 && (source[i] == ' ' || source[i] == '\t' || source[i] == '\r' || source[i] == '\n') {
			i--
		}
	}
	skip()
	const keyword = "instanceof"
	if i+1 < len(keyword) || !strings.EqualFold(source[i+1-len(keyword):i+1], keyword) {
		return 0, 0, false
	}
	i -= len(keyword)
	skip()
	end := i + 1
	if end <= 0 {
		return 0, 0, false
	}
	depth := 0
	for ; i >= 0; i-- {
		switch c := source[i]; {
		case c == ')' || c == ']':
			depth++
		case c == '(' || c == '[':
			if depth == 0 {
				return i + 1, end, i+1 < end
			}
			depth--
		case depth > 0 || isApexIdentifierChar(c) || c == '.':
		default:
			return i + 1, end, i+1 < end
		}
	}
	return 0, end, end > 0
}

// dropAssignmentWithRejectedType removes an assignment-compatibility error from
// a statement that already reports a standard object absent from the org
// shape: native reports only the type error
// (standard_object_shape_compile/org.tsv named H03 and H11, API 62.0 and 67.0).
func dropAssignmentWithRejectedType(diagnostics, reported []diagnostic.Diagnostic, source string, absentObject func(string) bool) []diagnostic.Diagnostic {
	// Only a type that the declared org shape lacks is evidenced; hidden nested
	// types and unknown types keep the base assignment error.
	var absent []diagnostic.Diagnostic
	for _, r := range reported {
		if name, ok := strings.CutPrefix(r.NativeMessage, "Invalid type: "); ok && absentObject != nil && absentObject(strings.TrimPrefix(name, "Schema.")) {
			absent = append(absent, r)
		}
	}
	reported = absent
	sameStatement := func(a, b int) bool {
		if a > b {
			a, b = b, a
		}
		return a >= 0 && b <= len(source) && !strings.ContainsAny(source[a:b], ";{}")
	}
	out := diagnostics[:0:0]
	for _, d := range diagnostics {
		if d.Range != nil && !isDeclaredTypeError(d) && (d.Code == "GLADESEMA018" || strings.HasPrefix(semaNativeDiagnosticText(d), "Illegal assignment from ")) {
			dropped := false
			for _, r := range reported {
				if r.File == d.File && sameStatement(r.Range.Start.Offset, d.Range.Start.Offset) {
					dropped = true
					break
				}
			}
			if dropped {
				continue
			}
		}
		out = append(out, d)
	}
	return out
}

// dropAssignmentBesideRejectedQuery removes an assignment-compatibility error
// from a statement whose static SOQL is rejected as an absent object: native
// reports only "Invalid type: Schema.<X>" for it, even when a nested class of
// that name would otherwise type the query
// (standard_object_shape_compile/org.tsv named H11, API 62.0 and 67.0).
func (a *Analyzer) dropAssignmentBesideRejectedQuery(index typesys.Index, earlier, queries []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	var rejected []diagnostic.Diagnostic
	for _, q := range queries {
		// HasNativeTokenRange marks the absent-from-declared-shape branch only;
		// undeclared custom objects and reference-only standard objects have no row.
		if q.Range != nil && q.Severity == diagnostic.Error && q.HasNativeTokenRange && strings.HasPrefix(q.NativeMessage, "Invalid type: Schema.") {
			rejected = append(rejected, q)
		}
	}
	if len(rejected) == 0 {
		return earlier
	}
	sources := map[string]string{}
	for _, typ := range index.Types {
		if _, seen := sources[typ.File]; !seen {
			if text, ok := a.sources.normalizedForType(typ); ok {
				sources[typ.File] = text
			}
		}
	}
	out := earlier[:0:0]
	for _, d := range earlier {
		// The cited target shape is a list declaration (H11: `List<SObject> l = [...]`).
		if d.Range != nil && d.Code == "GLADESEMA018" && strings.Contains(semaNativeDiagnosticText(d)+d.Message, " to List<") {
			text, known := sources[d.File]
			dropped := false
			for _, q := range rejected {
				from, to := d.Range.Start.Offset, q.Range.Start.Offset
				if known && q.File == d.File && 0 <= from && from <= to && to <= len(text) && !strings.ContainsAny(text[from:to], ";{}") {
					dropped = true
					break
				}
			}
			if dropped {
				continue
			}
		}
		out = append(out, d)
	}
	return out
}
