package sema

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// RuntimeLoweringCode marks a body that parses as Apex but that the
// interpreter cannot execute.
const RuntimeLoweringCode = "GLADERUNTIME001"

// The text pass defers this historical call to the IR pass, which knows
// whether it initializes a String local (site_url_historical/org.tsv:2-3).
func semaCapturedHistoricalSiteURL(typ typesys.TypeSymbol, member typesys.MemberSymbol, receiver, method, mode string, argumentCount int, _ string) bool {
	return typ.RequestedAPIVersion == "29.0" && typ.Kind == apexast.DeclarationClass && typ.NestingDepth == 0 &&
		!typ.Dependency && typ.SourceBacked && typ.Namespace == "" && len(typ.Modifiers) == 1 && hasModifier(typ.Modifiers, "public") &&
		len(typ.Annotations) == 0 && member.Kind == apexast.DeclarationMethod && len(member.Modifiers) == 1 &&
		hasModifier(member.Modifiers, "public") && len(member.Annotations) == 0 && strings.EqualFold(member.Type, "void") &&
		len(member.Parameters) == 0 && mode == "class" && strings.EqualFold(receiver, "Site") &&
		strings.EqualFold(method, "getCurrentSiteUrl") && argumentCount == 0
}

func (a *Analyzer) checkBodyText(index *typesys.Index, typ typesys.TypeSymbol, member typesys.MemberSymbol, body string, bodyOffset int, source string, model *semaTypeMemberView, constructability map[string]typesys.TypeSymbol) []diagnostic.Diagnostic {
	if model != nil && model.bodyFieldScopeMemo == nil {
		model.bodyFieldScopeMemo = &semaBodyFieldScopeMemo{}
	}
	if model != nil && model.answers == nil {
		model.answers = &semaNameAnswers{}
	}
	bodyModel := *model
	bodyModel.methodErrors = make(map[int]*diagnostic.Range)
	model = &bodyModel
	// Some catalog reference targets are available only in named Apex source.
	// Keep that visibility local to this body, including its hydration cache.
	if typ.Kind == apexast.DeclarationClass && semaNamedApexSourceType(typ) {
		a = a.namedApexSourceAnalyzer()
		bodyModel.savedPaginationBody = paginationBodyScope(index, typ, member)
		bodyModel.savedPaginationReferences = member.Kind != apexast.DeclarationTrigger && savedPaginationDeclaration(index, typ)
		bodyModel.savedNestedCursorLocal = isSavedPaginationMethod(member, model) && apexversion.Before(typ.EffectiveAPIVersion, 62) &&
			apexversion.AtLeast(typ.EffectiveAPIVersion, 50) && typ.NestingDepth > 0 && !hasModifier(member.Modifiers, "static")
		if (member.Kind == apexast.DeclarationMethod || semaStaticInitializer(member)) && apexversion.Before(typ.EffectiveAPIVersion, 61) {
			metadata, _ := index.ApexMetadataForType(typ)
			bodyModel.savedBodyBeforeAPI61 = metadata.Present
		}
		bodyModel.namedApexReferenceObjects = true
		bodyModel.namedApexReferenceMembers = nil
		bodyModel.methodFamilies = nil
		bodyModel.lastMethodFamilyValid = false
	}
	member = semaNormalizeMemberTypes(model, typ.Name, member)
	baseScope := semaBodyBaseScope(typ, member, model)
	bodyModel.bodyOwner = &typ
	bodyModel.bodyInherits = a.ownerInheritsSource(model, typ)
	bodyModel.checkedReceiver = &checkedReceiver{}
	bodyModel.inference = &semaInference{}
	bodyModel.bodyMember = &member
	var hiddenDeclarations []hiddenSpan
	bodyModel.hiddenDeclarations = &hiddenDeclarations
	a.hideVariableTypes(typ, member, baseScope, model)
	if a.hiddenPropertyAccessor(typ, member, model) {
		return nil
	}
	bodyScan := newSemaBodyExpressionScan(body)
	scopes, diagnostics := a.collectBodyScopesWithScannedLocalDecls(typ, member, body, bodyOffset, source, baseScope, model, bodyScan.localDeclMatches)
	diagnostics = semaAsyncLocalTypeDiagnostics(diagnostics, source, model)
	diagnostics = semaDMLLocalAssignmentDiagnostics(diagnostics, typ.Name, body, bodyOffset, scopes, model, bodyScan.localDeclMatches)
	diagnostics = semaAutomationLocalDiagnostics(diagnostics, typ, bodyScan, bodyOffset, source, model)
	diagnostics = semaTriggerLocalAssignmentDiagnostics(diagnostics, typ.Name, body, bodyOffset, scopes, model, bodyScan.localDeclMatches)
	diagnostics = semaMessagingLocalAssignmentDiagnostics(diagnostics, typ.Name, body, bodyOffset, scopes, model, bodyScan.localDeclMatches)
	diagnostics = semaGovernorLocalAssignmentDiagnostics(diagnostics, typ.Name, body, bodyOffset, scopes, model, bodyScan.localDeclMatches)
	diagnostics = semaVisualforceLocalAssignmentDiagnostics(diagnostics, typ.Name, body, bodyOffset, scopes, model, bodyScan.localDeclMatches)
	diagnostics = append(diagnostics, staticThisDiagnostics(typ, member, body, bodyOffset, source)...)
	irDiagnostics, irOK := a.checkBodyIRWithCompileStatus(typ, member, body, bodyOffset, source, baseScope, model, constructability)
	bodyModel.statementsChecked = irOK
	bodyModel.inference = &semaInference{}
	diagnostics = withoutHiddenReads(diagnostics, irDiagnostics)
	diagnostics = append(diagnostics, irDiagnostics...)
	for _, ctor := range constructorTypes(body) {
		for _, ref := range extractTypeNames(ctor.text) {
			if !semaTypePositionKnownAtVersion(a, model, typ.Name, ref, typ.EffectiveAPIVersion) {
				if semaAbsentQualifierConstructorReported(irDiagnostics, model, ref, bodyOffset+ctor.start, source) {
					continue
				}
				message := fmt.Sprintf("%s %q constructs unknown type %q", member.Kind, member.Name, ref)
				if semaCrossNamespaceSourceMismatch(a, model, typ.Name, ref) || a.standardObjectAbsentFromDeclaredShape(model, typ.Name, ref) || a.qualifiedTypeMissRejected(typ.Name, ref, model, false) {
					message = "Invalid type: " + ref
				}
				diagnostics = append(diagnostics, diagnostic.Diagnostic{
					Severity:      diagnostic.Error,
					Code:          "GLADESEMA006",
					Message:       message,
					NativeMessage: "Invalid type: " + ref,
					File:          typ.File,
					Range:         semaRange(source, bodyOffset+ctor.start, bodyOffset+ctor.end),
				})
				continue
			}
			if ref != constructedTypeName(ctor.text) {
				continue
			}
			if target, ok := constructability[normalizeName(ref)]; ok && !isConstructableType(target) {
				diagnostics = append(diagnostics, diagnostic.Diagnostic{
					Severity: diagnostic.Error,
					Code:     "GLADESEMA015",
					Message:  fmt.Sprintf("%s %q constructs non-instantiable %s %q", member.Kind, member.Name, target.Kind, target.Name),
					File:     typ.File,
					Range:    semaRange(source, bodyOffset+ctor.start, bodyOffset+ctor.end),
				})
			}
		}
	}
	diagnostics = append(diagnostics, a.checkBodyAssignments(typ, member, bodyScan, bodyOffset, source, scopes, model)...)
	rejectedTokenReads := semaRejectedSObjectTypeReads(irDiagnostics)
	diagnostics = append(diagnostics, a.checkBodyReturns(typ, member, bodyScan, bodyOffset, source, scopes, model, rejectedTokenReads)...)
	diagnostics = append(diagnostics, a.checkBodyTernaryConditions(typ, member, bodyScan, bodyOffset, source, scopes, model)...)
	if !irOK {
		diagnostics = append(diagnostics, a.checkBodyExpressionTypeReferences(typ, member, bodyScan, bodyOffset, source, model)...)
	}
	diagnostics = a.checkBodyCalls(typ, member, body, bodyOffset, source, scopes, model, diagnostics...)
	diagnostics = withoutHiddenReads(diagnostics, irDiagnostics)
	diagnostics = slices.DeleteFunc(diagnostics, func(d diagnostic.Diagnostic) bool {
		return semaConnectAPIHiddenCall(d, irDiagnostics, source, bodyOffset, scopes, model)
	})
	diagnostics = semaPlatformEventPrioritizeCallDiagnostics(diagnostics, irDiagnostics)
	diagnostics = preserveApexMetadataAssignmentDiagnostics(diagnostics, irDiagnostics, source, model)
	diagnostics = semaSameSpelledSObjectTypeReadPrecedence(diagnostics, irDiagnostics, rejectedTokenReads)
	diagnostics = semaMessagingVisibilityDiagnostics(diagnostics, typ.EffectiveAPIVersion, model)
	saved := !hasModifier(typ.Modifiers, vm.AnonymousClassModifier) && !model.anonymous
	if saved {
		diagnostics = savedCallDiagnostics(diagnostics, source, indexHasSourceBackedDependency(*index))
	}
	diagnostics = dropHiddenSpanErrors(diagnostics, hiddenDeclarations, source)
	if saved {
		// The range of a hidden type starts at the token the compiler reports.
		for i, d := range diagnostics {
			if d.Code == nestedTypeVisibilityCode && d.Range != nil {
				diagnostics[i] = atNativeToken(typ, d, source, d.Range.Start.Offset)
			}
		}
	}
	diagnostics = dedupeBodyDiagnostics(dropConstructionAfterDeclaration(semaHTTPVisibilityDiagnostics(diagnostics, model), source, func(name string) bool {
		return a.standardObjectAbsentFromDeclaredShape(model, typ.Name, name)
	}), source)
	if savedApexType(typ) && !model.anonymous {
		orderHiddenByStatement(diagnostics, typ.EffectiveAPIVersion, source, bodyOffset, bodyOffset+len(body), model)
	}
	return diagnostics
}

// The feature-baseline rows report the hidden receiver followed by its rejected
// constructor argument. Only that pair supersedes the text method fallback.
func semaConnectAPIHiddenCall(call diagnostic.Diagnostic, irDiagnostics []diagnostic.Diagnostic, source string, bodyOffset int, scopes semaScopeModel, model *semaTypeMemberView) bool {
	if call.Code != "GLADESEMA028" || call.NativeMessage != "" || call.Range == nil {
		return false
	}
	receiver, _, _ := splitSemaMethodPath(source[call.Range.Start.Offset:call.Range.End.Offset])
	visibility := semaConnectAPIFeatureGateMessage(receiver, model)
	root, _, _ := strings.Cut(receiver, ".")
	if _, scoped := scopes.visibleAt(root, call.Range.Start.Offset-bodyOffset); scoped || visibility == "" {
		return false
	}
	args, _ := callArgumentsAt(source, call.Range.End.Offset)
	for _, arg := range args {
		expr, err := vm.CompileSOQLBindExpression(source[arg.start:arg.end])
		if err != nil || !strings.HasPrefix(expr.Callee, "new:") {
			continue
		}
		for i, d := range irDiagnostics {
			if i > 0 && irDiagnostics[i-1].Code == "GLADESEMA035" && irDiagnostics[i-1].Message == visibility &&
				d.Code == "GLADESEMA028" && d.HasNativeTokenRange && d.Range != nil && d.Range.Start.Offset == arg.start+expr.Pos {
				return true
			}
		}
	}
	return false
}

// semaMissingMemberNativeCaret locates a missing field inside the operand
// that produced the diagnostic, including trivia between its name tokens.
func semaMissingMemberNativeCaret(d *diagnostic.Diagnostic, source, operand string, from int) {
	if d.NativePosition != nil {
		return
	}
	text := d.NativeMessage
	if text == "" {
		text = d.Message
	}
	field, ok := strings.CutPrefix(text, "Variable does not exist: ")
	if !ok || field == "" || strings.ContainsRune(field, '.') {
		return
	}
	if operand == field {
		if start, _, found := semaIRNameSpan(source, from, field); found && start == from {
			position := semaPosition(source, start)
			d.NativePosition = &position
		}
		return
	}
	start, end, found := semaIRNameSpan(source, from, operand)
	if !found {
		return
	}
	if fieldStart, _, found := semaIRNameSpan(source[:end], start, "."+field); found {
		position := semaPosition(source, fieldStart)
		d.NativePosition = &position
	}
}

func semaRejectedSObjectTypeReads(irDiagnostics []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	var rejected []diagnostic.Diagnostic
	for _, d := range irDiagnostics {
		if d.Range != nil && d.Code == "GLADESEMA021" && d.NativeMessage == "Variable does not exist: SObjectType" {
			rejected = append(rejected, d)
		}
	}
	return rejected
}

func semaOverlapsRejectedSObjectTypeRead(d diagnostic.Diagnostic, rejected []diagnostic.Diagnostic) bool {
	if d.Range == nil {
		return false
	}
	for _, r := range rejected {
		if d.File == r.File && d.Range.Start.Offset < r.Range.End.Offset && r.Range.Start.Offset < d.Range.End.Offset {
			return true
		}
	}
	return false
}

// semaSameSpelledSObjectTypeReadPrecedence keeps the IR "Variable does not
// exist: SObjectType" rejection as the only error on the rejected X.SObjectType
// expression. The text path cannot tell a local from a parameter or field, so
// it still types X.SObjectType as the type token; a type mismatch it reports
// on a range overlapping that expression would be a second error native never
// gives (M1 S109: Integer token = Contact.SObjectType). Errors on other
// expressions of the same line are kept.
func semaSameSpelledSObjectTypeReadPrecedence(diagnostics, irDiagnostics, rejected []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	if len(rejected) == 0 {
		return diagnostics
	}
	key := func(d diagnostic.Diagnostic) string {
		return fmt.Sprintf("%s|%s|%d|%d|%s", d.File, d.Code, d.Range.Start.Offset, d.Range.End.Offset, d.Message)
	}
	fromIR := make(map[string]bool, len(irDiagnostics))
	for _, d := range irDiagnostics {
		if d.Range != nil {
			fromIR[key(d)] = true
		}
	}
	out := make([]diagnostic.Diagnostic, 0, len(diagnostics))
	for _, d := range diagnostics {
		if d.Range != nil && (d.Code == "GLADESEMA018" || d.Code == "GLADESEMA019" || d.Code == "GLADESEMA023") &&
			!fromIR[key(d)] && semaOverlapsRejectedSObjectTypeRead(d, rejected) {
			continue
		}
		out = append(out, d)
	}
	return out
}

// semaIRNameSpan finds the dotted name in source at or after the statement
// offset, token by token: whitespace, line breaks and comments may sit
// between the parts (Contact /*c*/ .SObjectType), and string literals and
// comments are not searched. It returns the expression's start and end, or
// the statement offset and false when the name is not found before the
// statement ends. A leading dot searches for a member token.
func semaIRNameSpan(source string, from int, name string) (int, int, bool) {
	name, member := strings.CutPrefix(name, ".")
	parts := strings.Split(name, ".")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
		if parts[i] == "" {
			return from, from, false
		}
	}
	if from < 0 || from >= len(source) {
		return from, from, false
	}
	identifierEnd := func(i int) int {
		for i < len(source) && isApexIdentifierChar(source[i]) {
			i++
		}
		return i
	}
	// trivia skips whitespace and comments; it reports false for an
	// unterminated block comment.
	trivia := func(i int) (int, bool) {
		for i < len(source) {
			switch {
			case source[i] == ' ' || source[i] == '\t' || source[i] == '\n' || source[i] == '\r' || source[i] == '\f':
				i++
			case strings.HasPrefix(source[i:], "//"):
				newline := strings.IndexByte(source[i:], '\n')
				if newline < 0 {
					return len(source), true
				}
				i += newline + 1
			case strings.HasPrefix(source[i:], "/*"):
				closing := strings.Index(source[i+2:], "*/")
				if closing < 0 {
					return len(source), false
				}
				i += closing + 4
			default:
				return i, true
			}
		}
		return i, true
	}
	matchChain := func(i int) (int, bool) {
		end := identifierEnd(i)
		if source[i:end] != parts[0] {
			return 0, false
		}
		for _, part := range parts[1:] {
			next, ok := trivia(end)
			if !ok || next >= len(source) || source[next] != '.' {
				return 0, false
			}
			next, ok = trivia(next + 1)
			if !ok {
				return 0, false
			}
			partEnd := identifierEnd(next)
			if source[next:partEnd] != part {
				return 0, false
			}
			end = partEnd
		}
		return end, true
	}
	previousIsDot := false
	for i := from; i < len(source); {
		next, ok := trivia(i)
		if !ok || next >= len(source) {
			break
		}
		i = next
		c := source[i]
		switch {
		case c == ';':
			return from, from, false
		case c == '\'':
			// A string literal; skip escapes and stop at the closing quote.
			i++
			for i < len(source) && source[i] != '\'' {
				if source[i] == '\\' {
					i++
				}
				i++
			}
			i++
			previousIsDot = false
		case isApexIdentifierChar(c):
			if previousIsDot == member {
				if end, ok := matchChain(i); ok {
					return i, end, true
				}
			}
			i = identifierEnd(i)
			previousIsDot = false
		default:
			previousIsDot = c == '.'
			i++
		}
	}
	return from, from, false
}

type semaBodyFieldScopeKey struct {
	typeName, sourceUnit string
	epoch                uint64
	anonymous, namedApex bool
}

type semaBodyFieldScopeMemo struct {
	last, cached           semaBodyFieldScopeKey
	lastValid, cachedValid bool
	scope                  map[string]string
}

func semaBodyBaseScope(typ typesys.TypeSymbol, member typesys.MemberSymbol, model *semaTypeMemberView) map[string]string {
	var baseScope map[string]string
	if model != nil {
		if model.bodyFieldScopeMemo == nil {
			model.bodyFieldScopeMemo = &semaBodyFieldScopeMemo{}
		}
		memo := model.bodyFieldScopeMemo
		epoch := model.fieldHydrationEpoch()
		key := semaBodyFieldScopeKey{typ.Name, model.sourceUnit, *epoch, model.anonymous, model.namedApexReferenceObjects}
		if memo.cachedValid && memo.cached == key {
			baseScope = maps.Clone(memo.scope)
		} else {
			baseScope = make(map[string]string)
			baseScope[semaCurrentTypeScopeKey] = typ.Name
			semaCollectFieldScope(model, typ.Name, make(map[string]bool), baseScope)
			if *epoch == key.epoch {
				if memo.lastValid && memo.last == key {
					memo.cached, memo.cachedValid = key, true
					memo.scope = maps.Clone(baseScope)
				}
				memo.last, memo.lastValid = key, true
			}
		}
	} else {
		baseScope = make(map[string]string)
		baseScope[semaCurrentTypeScopeKey] = typ.Name
		semaCollectFieldScope(model, typ.Name, make(map[string]bool), baseScope)
	}
	if model != nil && hasModifier(member.Modifiers, "static") {
		dropHidingInstanceFields(model, typ.Name, baseScope)
	}
	for _, param := range member.Parameters {
		baseScope[normalizeName(param.Name)] = param.Type
	}
	// this_dispatch C001: argument applicability uses the lexical class,
	// including the text-inference fallbacks used after IR overload lookup.
	if !hasModifier(member.Modifiers, "static") || semaTriggerStatements(member) {
		baseScope["this"] = typ.Name
	}
	return baseScope
}

// dropHidingInstanceFields removes the instance fields of typ, its own and the
// inherited ones, that have the name of a type from the scope of static code.
// Static code does not see an instance field, so the name means the type there.
// A static field, a parameter and a local do hide the type.
//
// NATIVE UsaSS UsaPS UsaBlk UsaStat UsaSub internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func dropHidingInstanceFields(model *semaTypeMemberView, owner string, scope map[string]string) {
	for name := range scope {
		if name == semaCurrentTypeScopeKey {
			continue
		}
		if !model.hasName(resolveNestedTypeName(model, owner, name)) {
			continue
		}
		if field, ok := nearestField(model, owner, name); ok && !hasModifier(field.member.Modifiers, "static") {
			delete(scope, name)
		}
	}
}

func staticThisDiagnostics(typ typesys.TypeSymbol, member typesys.MemberSymbol, body string, bodyOffset int, source string) []diagnostic.Diagnostic {
	if !hasModifier(member.Modifiers, "static") {
		return nil
	}
	var diagnostics []diagnostic.Diagnostic
	ignored := newSemaIgnoredText(body)
	// The statements of a trigger have their own this: alone, or before the
	// name of an outermost variable.
	// NATIVE TmcThisField.trigger TmcThisTop.trigger internal/apextest/testdata/conformance/trigger-methods/compile.tsv deploy 50.0, 62.0, 67.0, 68.0
	var variables map[string]typesys.MemberSymbol
	if semaTriggerStatements(member) {
		variables = semaTriggerFields(body)
	}
	// Scan the original bytes: Unicode case folding can change byte lengths.
	for offset := 0; offset+len("this") <= len(body); offset++ {
		if !strings.EqualFold(body[offset:offset+len("this")], "this") {
			continue
		}
		end := offset + len("this")
		leftBoundary := offset == 0 || !isApexIdentifierChar(body[offset-1])
		rightBoundary := end == len(body) || !isApexIdentifierChar(body[end])
		if leftBoundary && rightBoundary && !ignored.contains(offset) {
			if semaTriggerStatements(member) && semaTriggerOwnThis(body[end:], variables) {
				continue
			}
			item := semaFieldAccessDiagnostic(typ, member, "this", "this cannot be referenced from a static method", bodyOffset+offset, bodyOffset+end, source)
			// NATIVE internal/apextest/testdata/conformance/increment-final-fields/org.tsv UvStatMember
			item.NativeMessage = staticThisMessage
			diagnostics = append(diagnostics, item)
		}
	}
	return diagnostics
}

// semaTriggerOwnThis reports what follows a this that a trigger may write.
func semaTriggerOwnThis(rest string, variables map[string]typesys.MemberSymbol) bool {
	rest = strings.TrimLeft(rest, " \t\r\n")
	member, dotted := strings.CutPrefix(rest, ".")
	if !dotted {
		return !strings.HasPrefix(rest, "?.")
	}
	member = strings.TrimLeft(member, " \t\r\n")
	end := 0
	for end < len(member) && isApexIdentifierChar(member[end]) {
		end++
	}
	_, declared := variables[normalizeName(member[:end])]
	return declared && !strings.HasPrefix(strings.TrimLeft(member[end:], " \t\r\n"), "(")
}

func isApexIdentifierChar(value byte) bool {
	return value == '_' || (value >= 'a' && value <= 'z') || (value >= 'A' && value <= 'Z') || (value >= '0' && value <= '9')
}

func isConstructableType(typ typesys.TypeSymbol) bool {
	return typ.Kind == apexast.DeclarationClass && !hasModifier(typ.Modifiers, "abstract")
}

func dedupeBodyDiagnostics(diagnostics []diagnostic.Diagnostic, source string) []diagnostic.Diagnostic {
	type callToken struct {
		file   string
		offset int
	}
	var capturedCalls map[callToken]bool
	seen := make(map[string]bool)
	out := make([]diagnostic.Diagnostic, 0, len(diagnostics))
	unknownNames := semaNamedUnknownVariables(diagnostics)
	for _, diag := range diagnostics {
		if diag.Code == "GLADESEMA013" && strings.Contains(semaNativeDiagnosticText(diag), " unknown variable ") && diag.Range != nil && unknownNames[diag.Range.Start.Offset] {
			continue
		}
		key := ""
		if diag.Range != nil {
			code := diag.Code
			if diag.NativePosition != nil && strings.HasPrefix(diag.NativeMessage, missingMethodPrefix) {
				// savedCallDiagnostics already keeps one error per call.
				code = ""
			} else if diag.NativePosition != nil && code == "GLADESEMA011" {
				key = fmt.Sprintf("%s:%s:%d", diag.File, diag.Code, diag.NativePosition.Offset)
				code = ""
			}
			switch code {
			case "GLADESEMA_VF001":
				if strings.HasPrefix(diag.Message, "Illegal assignment from ") {
					key = fmt.Sprintf("%s:%s:%d:%s", diag.File, diag.Code, diag.Range.Start.Line, diag.Message)
				}
			case nestedTypeVisibilityCode:
				// The declaration walk and the expression walk can name one token
				// twice (nested_type_visibility/org.tsv W09: a declaration with a
				// cast of the hidden type is one error at the declaration).
				// A compound assignment reads and writes its target: two errors.
				key = fmt.Sprintf("%s:%s:%d:%s:%t", diag.File, diag.Code, diag.Range.Start.Offset, semaNativeDiagnosticText(diag), diag.Message == hiddenWriteMessage(diag.NativeMessage))
			case "GLADESEMA013":
				if diag.HasNativeTokenRange && diag.SchemaObject != "" {
					// Receiver and expression traversal can visit the same object token.
					key = fmt.Sprintf("%s:%s:%d", diag.File, diag.Code, diag.Range.Start.Offset)
				}
			case "GLADESEMA019", "GLADESEMA028":
				// A constructor can report several missing fields at the same
				// native position. Deduplicate repeated reports of each field.
				if diag.Code == "GLADESEMA019" && strings.HasPrefix(diag.Message, "Field does not exist: ") {
					key = fmt.Sprintf("%s:%s:%d:%s", diag.File, diag.Code, diag.Range.Start.Offset, diag.Message)
				} else if diag.HasNativeTokenRange {
					key = fmt.Sprintf("%s:%s:%d:%d", diag.File, diag.Code, diag.Range.Start.Line, diag.Range.Start.Column)
				} else {
					key = fmt.Sprintf("%s:%s:%d", diag.File, diag.Code, diag.Range.Start.Line)
				}
			case "GLADESEMA023":
				// Prefer the IR diagnostic for this call, even if a different
				// call's displayed range ends at the same source offset.
				token := callToken{file: diag.File, offset: diag.CallTokenEnd}
				if token.offset != 0 && capturedCalls[token] {
					continue
				}
				if diag.HasNativeTokenRange || diag.NativeMessage == QueryWithBindsOverloadNativeMessage {
					if token.offset != 0 {
						if capturedCalls == nil {
							capturedCalls = make(map[callToken]bool)
						}
						capturedCalls[token] = true
					}
				} else {
					key = fmt.Sprintf("%s:%s:%d", diag.File, diag.Code, diag.Range.Start.Line)
				}
			case "GLADESEMA006", "GLADESEMA008", "GLADESEMA009", "GLADESEMA010", "GLADESEMA011", "GLADESEMA014", "GLADESEMA015", "GLADESEMA018", "GLADESEMA020", "GLADESEMA022", "GLADESEMA024", "GLADESEMA025", "GLADESEMA026", "GLADESEMA027", visualforceControllerAssignmentCode:
				key = fmt.Sprintf("%s:%s:%d", diag.File, diag.Code, diag.Range.Start.Line)
				if diag.Code == "GLADESEMA006" && diag.HasNativeTokenRange {
					key = fmt.Sprintf("%s:%s:%d:%s", diag.File, diag.Code, diag.Range.Start.Offset, diag.NativeMessage)
				}
				if hiddenFieldReference(diag) {
					key = fmt.Sprintf("%s:%s:%d:%s", diag.File, diag.Code, diag.Range.Start.Offset, diag.Message)
				}
				if token := diag.NativePosition; diag.Code == "GLADESEMA027" && token != nil {
					// One statement can read several missing members. Each has
					// its own native token.
					key = fmt.Sprintf("%s:%s:@%d:%s", diag.File, diag.Code, token.Offset, diag.NativeMessage)
				}
				if token := diag.NativePosition; diag.Code == "GLADESEMA008" && token != nil {
					// A saved call can move across lines. Keep both lines in its
					// key so moving the caret cannot merge separate errors.
					if token.Line != diag.Range.Start.Line {
						key += fmt.Sprintf(":%d", token.Line)
					}
					width := diag.Range.End.Offset - diag.Range.Start.Offset
					diag.Range = semaRange(source, token.Offset, token.Offset+width)
					diag.NativePosition = nil
				}
			}
		}
		if key != "" {
			if seen[key] {
				continue
			}
			seen[key] = true
		}
		out = append(out, diag)
	}
	return out
}

func semaFieldScope(model *semaTypeMemberView, typeName string, seen map[string]bool) map[string]string {
	out := make(map[string]string)
	semaCollectFieldScope(model, typeName, seen, out)
	return out
}

func semaCollectFieldScope(model *semaTypeMemberView, typeName string, seen map[string]bool, out map[string]string) {
	key := normalizeName(typeName)
	if key == "" || seen[key] {
		return
	}
	seen[key] = true
	members, ok := model.lookup(key)
	if !ok {
		return
	}
	members = semaEnsureStandardSObjectTypeMembers(model, key, members)
	for _, owner := range semaEnclosingTypeNames(members.name) {
		ownerMembers, ok := model.lookup(normalizeName(owner))
		if !ok {
			continue
		}
		ownerMembers = semaEnsureStandardSObjectTypeMembers(model, normalizeName(owner), ownerMembers)
		for name, field := range ownerMembers.fields {
			if hasModifier(field.Modifiers, "static") {
				out[name] = field.Type
			}
		}
	}
	semaCollectFieldScope(model, members.superClass, seen, out)
	for name, field := range members.fields {
		out[name] = field.Type
	}
}

func semaEnclosingTypeNames(typeName string) []string {
	parts := strings.Split(typeName, ".")
	if len(parts) <= 1 {
		return nil
	}
	out := make([]string, 0, len(parts)-1)
	for i := 1; i < len(parts); i++ {
		out = append(out, strings.Join(parts[:i], "."))
	}
	return out
}

func semaResolveField(model *semaTypeMemberView, typeName, fieldName string, seen map[string]bool) (resolvedMember, bool) {
	return semaResolveFieldByKey(model, typeName, normalizeName(fieldName), semaBareName, seen)
}

// semaFieldReader tells how code names a variable. A class may declare a static
// variable with the name of an inherited instance variable, or the other way
// round. The letter case never chooses between the two.
//
// NATIVE pathThis pathSuper pathCast pathVar pathClass writeInst stInstOther stInstParentSpelling internal/apextest/testdata/conformance/inherited_name_shadowing/org.tsv saved 50.0, 62.0, 67.0, 68.0
type semaFieldReader uint8

const (
	// semaBareName means the nearest declaration, static or not.
	semaBareName semaFieldReader = iota
	// semaBehindValue means the nearest instance variable (a.x, this.x, super.x).
	semaBehindValue
	// semaBehindType means the nearest static variable (Type.x).
	semaBehindType
)

func (r semaFieldReader) prefers(field typesys.MemberSymbol) bool {
	return r == semaBareName || hasModifier(field.Modifiers, "static") == (r == semaBehindType)
}

func semaResolveFieldFor(model *semaTypeMemberView, typeName, fieldName string, reader semaFieldReader) (resolvedMember, bool) {
	return semaResolveFieldByKey(model, typeName, normalizeName(fieldName), reader, make(map[string]bool))
}

// semaResolveFieldByKey resolves fieldKey (a case-normalized field name) starting at
// typeName and walking up the superclass chain. A declaration that reader does not
// prefer is the answer only if no superclass has one that it does.
func semaResolveFieldByKey(model *semaTypeMemberView, typeName, fieldKey string, reader semaFieldReader, seen map[string]bool) (resolvedMember, bool) {
	key := normalizeName(typeName)
	if key == "" || seen[key] {
		return resolvedMember{}, false
	}
	// A field the running user cannot see resolves on no route
	// (schema.Object.WithheldFields).
	if withheld, ok := model.lookup(key); ok && withheld.withheldFields[fieldKey] {
		return resolvedMember{}, false
	}
	if schemaMembers, _, schemaOK := semaExplicitSchemaSObjectMembers(typeName, model); schemaOK {
		if field, ok := semaResolveFieldFromMembers(model, schemaMembers, fieldKey, reader, seen); ok {
			return field, true
		}
	}
	seen[key] = true
	members, ok := model.lookup(key)
	if !ok {
		for _, candidateKey := range semaShortCandidateKeys(model, key) {
			if candidateKey == key || seen[candidateKey] {
				continue
			}
			candidate := model.get(candidateKey)
			if field, ok := semaResolveFieldByKey(model, candidate.name, fieldKey, reader, seen); ok {
				return field, true
			}
		}
		return resolvedMember{}, false
	}
	return semaResolveFieldFromMembers(model, members, fieldKey, reader, seen)
}

func semaResolveFieldFromMembers(model *semaTypeMemberView, members typeMembers, fieldKey string, reader semaFieldReader, seen map[string]bool) (resolvedMember, bool) {
	members = semaEnsureStandardSObjectTypeMembers(model, normalizeName(members.name), members)
	if field, ok := members.fields[fieldKey]; ok {
		resolved := resolvedMember{owner: members.name, member: field}
		if reader.prefers(field) {
			return resolved, true
		}
		if fromSuper, ok := semaResolveFieldByKey(model, members.superClass, fieldKey, reader, seen); ok && reader.prefers(fromSuper.member) {
			return fromSuper, true
		}
		return resolved, true
	}
	if namespaced, ok := semaOwnerNamespacedAPIName(members.name, fieldKey); ok {
		if field, ok := members.fields[normalizeName(namespaced)]; ok {
			return resolvedMember{owner: members.name, member: field}, true
		}
	}
	if members.sobject {
		if (strings.EqualFold(members.name, "Task") || strings.EqualFold(members.name, "Event")) && semaHasAPISuffixFold(fieldKey, "__c") {
			if field, ok := semaResolveFieldByKey(model, "Schema.Activity", fieldKey, reader, seen); ok {
				field.owner = members.name
				return field, true
			}
		}
		if fieldKey == "userrecordaccess" && storage.IsKnownStandardObject(members.name) && storage.SupportsUserRecordAccessRelationship(members.name) {
			return resolvedMember{owner: members.name, member: semaPlatformRelationshipMember("UserRecordAccess", "UserRecordAccess")}, true
		}
		if field, ok := semaStandardChildRelationshipMemberForKey(members.name, fieldKey); ok {
			fields := make(map[string]typesys.MemberSymbol, len(members.fields)+1)
			for key, member := range members.fields {
				fields[key] = member
			}
			fields[fieldKey] = field
			members.fields = fields
			if key := normalizeName(members.name); key != "" {
				if model.holdsClass(key) {
					// Schema.Order is an object beside a class Order, which keeps
					// its name.
					key = "schema." + key
				}
				model.storeHydrated(key, members)
			}
			return resolvedMember{owner: members.name, member: field}, true
		}
	}
	if field, ok := semaResolveFieldByKey(model, members.superClass, fieldKey, reader, seen); ok {
		return field, true
	}
	return resolvedMember{}, false
}

func semaLooksLikeSchemaTokenPath(field string) bool {
	parts := strings.Split(field, ".")
	return len(parts) >= 2 && strings.EqualFold(parts[1], "SObjectType")
}

// semaResolveFieldPath resolves a path behind a value of receiverType.
func semaResolveFieldPath(model *semaTypeMemberView, receiverType, fieldPath string) (resolvedMember, bool) {
	return semaResolveFieldPathFor(model, receiverType, fieldPath, semaBehindValue)
}

// semaResolveFieldPathFor resolves a path whose first name is read by reader.
// Every later name stands behind a value.
func semaResolveFieldPathFor(model *semaTypeMemberView, receiverType, fieldPath string, reader semaFieldReader) (resolvedMember, bool) {
	parts := strings.Split(fieldPath, ".")
	if len(parts) == 0 {
		return resolvedMember{}, false
	}
	currentType := receiverType
	var target resolvedMember
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return resolvedMember{}, false
		}
		if resolved, ok := semaResolveSObjectTypeFieldPath(currentType, part); ok {
			target = resolved
			currentType = resolved.member.Type
			continue
		}
		resolved, ok := semaResolveFieldFor(model, currentType, part, reader)
		reader = semaBehindValue
		if !ok {
			if standardField, standardOK := semaStandardSObjectFieldMember(currentType, part); standardOK {
				resolved = standardField
				ok = true
			}
		}
		if !ok {
			if sobjectField, fieldOK := semaOpenSObjectFieldMember(currentType, part, model); fieldOK {
				resolved = sobjectField
			} else {
				return resolvedMember{}, false
			}
		}
		target = resolved
		currentType = resolved.member.Type
	}
	return target, true
}

func semaStandardSObjectFieldMember(typeName, fieldName string) (resolvedMember, bool) {
	objectName, ok := semaStandardSObjectNameForKey(normalizeName(typeName))
	if !ok {
		return resolvedMember{}, false
	}
	members := semaBuildStandardSObjectMembers(objectName)
	field, ok := members.fields[normalizeName(fieldName)]
	if !ok {
		return resolvedMember{}, false
	}
	return resolvedMember{owner: objectName, member: field}, true
}

// Resolve only concrete schema relationship paths. Open or partial SObjects,
// dynamic polymorphic parents and fields on Apex classes retain their own rules.
// C004 backs rejection of an unknown field reached through a known parent.
func semaSObjectRelationshipPath(model *semaTypeMemberView, receiverType, fieldPath string) (fieldType, missing string, relationship bool) {
	currentType := receiverType
	for i, part := range strings.Split(fieldPath, ".") {
		members, _, ok := semaLookupTypeMembers(model, currentType)
		if !ok || !members.sobject || members.externalPackageSObject || members.partialSObject || strings.EqualFold(members.name, "SObject") || strings.EqualFold(members.name, "AggregateResult") {
			return "", "", false
		}
		part = strings.TrimSpace(part)
		field, ok := semaResolveField(model, currentType, part, make(map[string]bool))
		if !ok {
			// Relationship targets may be project-generated child aliases with
			// only those aliases in their member map. Resolve known standard
			// fields from the catalog before diagnosing a missing relationship leaf.
			field, ok = semaStandardSObjectFieldMember(members.name, part)
		}
		if !ok {
			if i > 0 && relationship && !semaGuessedFieldPath(model, receiverType, strings.Join(strings.Split(fieldPath, ".")[:i], ".")) {
				return "", part, true
			}
			return "", "", false
		}
		currentType = field.member.Type
		if i == 0 {
			if !semaConcreteRelationshipFieldType(currentType, model) {
				return "", "", false
			}
			relationship = true
		}
	}
	return currentType, "", relationship
}

func semaConcreteRelationshipFieldType(typeName string, model *semaTypeMemberView) bool {
	base, args := semaGenericBaseAndArgs(typeName)
	if strings.EqualFold(base, "List") && len(args) == 1 {
		typeName = args[0]
	}
	members, _, ok := semaLookupTypeMembers(model, typeName)
	return ok && members.sobject && !strings.EqualFold(members.name, "SObject") && !strings.EqualFold(members.name, "AggregateResult")
}

func semaRelationshipExpressionType(expr string, bindings map[string]string, model *semaTypeMemberView) string {
	root, path, ok := strings.Cut(strings.TrimSpace(expr), ".")
	if !ok {
		return ""
	}
	receiverType := bindings[normalizeName(root)]
	fieldType, missing, relationship := semaSObjectRelationshipPath(model, receiverType, path)
	if !relationship || missing != "" || !semaConcreteRelationshipFieldType(fieldType, model) {
		return ""
	}
	return fieldType
}

// C020: a child relationship initializer uses the runtime singleton/cardinality
// conversion. A local List, list literal or ordinary class field is not this path.
func semaChildRelationshipSingletonAssignable(targetType, valueType, expr string, bindings map[string]string, model *semaTypeMemberView) bool {
	base, args := semaGenericBaseAndArgs(valueType)
	if !strings.EqualFold(base, "List") || len(args) != 1 ||
		!isSemaSObjectLike(targetType, model) || !semaAssignableToType(targetType, args[0], model) {
		return false
	}
	relationshipType := semaRelationshipExpressionType(expr, bindings, model)
	if relationshipType == "" {
		// C020's named route infers a partial Account from source. Its known
		// standard child relationship still has an authoritative list type;
		// unknown fields and parent diagnostics keep the partial-schema guard.
		root, relationship, ok := strings.Cut(strings.TrimSpace(expr), ".")
		if !ok || strings.Contains(relationship, ".") {
			return false
		}
		members, _, ok := semaLookupTypeMembers(model, bindings[normalizeName(root)])
		if !ok || !members.sobject || !members.partialSObject || members.externalPackageSObject {
			return false
		}
		child, ok := semaStandardChildRelationshipMemberForKey(members.name, normalizeName(relationship))
		if !ok {
			return false
		}
		relationshipType = child.Type
	}
	return sameSemaSignatureType(relationshipType, valueType)
}

// C018/C019/C021: preserve the native diagnostic on SOQL result and concrete
// relationship assignments, without rewriting ordinary assignment diagnostics.
func semaRelationshipAssignmentMessage(targetType, valueType, expr string, bindings map[string]string, model *semaTypeMemberView, fallback string) string {
	if message, ok := semaSearchAssignmentMessage(targetType, valueType, expr, model); ok {
		return message
	}
	queryType := ""
	if semaExprLooksLikeSOQLLiteral(expr) {
		literal := strings.TrimSpace(expr)
		queryType = semaSOQLLiteralType(literal[1 : len(literal)-1])
	}
	queryResult := semaConcreteRelationshipFieldType(queryType, model)
	if queryResult || semaRelationshipExpressionType(expr, bindings, model) != "" {
		return fmt.Sprintf("Illegal assignment from %s to %s", valueType, targetType)
	}
	return fallback
}

// C003: only a scalar COUNT() query assigned to aggregate rows uses this
// native message. Ordinary assignments retain their existing diagnostics.
func semaAggregateAssignmentMessage(targetType, valueType, expr string, model *semaTypeMemberView, fallback string) string {
	if !strings.EqualFold(targetType, "List<AggregateResult>") || !strings.EqualFold(valueType, "Integer") ||
		semaProjectTypeShadowsPlatform(model, "AggregateResult") || !semaExprLooksLikeSOQLLiteral(expr) {
		return fallback
	}
	literal := strings.TrimSpace(expr)
	if semaSOQLLiteralType(literal[1:len(literal)-1]) != "Integer" {
		return fallback
	}
	return fmt.Sprintf("Illegal assignment from %s to %s", valueType, targetType)
}

func semaResolveSObjectTypeFieldPath(currentType, part string) (resolvedMember, bool) {
	switch {
	case strings.EqualFold(currentType, "Schema.SObjectType") && strings.EqualFold(part, "SObjectType"):
		return resolvedMember{owner: currentType, member: typesys.MemberSymbol{
			Kind: apexast.DeclarationField,
			Name: part,
			Type: "Schema.SObjectType",
		}}, true
	case strings.EqualFold(currentType, "Schema.SObjectType") && strings.EqualFold(part, "fields"):
		return resolvedMember{owner: currentType, member: typesys.MemberSymbol{
			Kind: apexast.DeclarationField,
			Name: part,
			Type: "Schema.SObjectTypeFields",
		}}, true
	case strings.EqualFold(currentType, "Schema.SObjectType") && strings.EqualFold(part, "fieldSets"):
		return resolvedMember{owner: currentType, member: typesys.MemberSymbol{
			Kind: apexast.DeclarationField,
			Name: part,
			Type: "Schema.SObjectTypeFieldSets",
		}}, true
	case strings.EqualFold(currentType, "Schema.DescribeSObjectResult") && strings.EqualFold(part, "fields"):
		return resolvedMember{owner: currentType, member: typesys.MemberSymbol{
			Kind: apexast.DeclarationField,
			Name: part,
			Type: "Schema.SObjectTypeFields",
		}}, true
	case strings.EqualFold(currentType, "Schema.DescribeSObjectResult") && strings.EqualFold(part, "fieldSets"):
		return resolvedMember{owner: currentType, member: typesys.MemberSymbol{
			Kind: apexast.DeclarationField,
			Name: part,
			Type: "Schema.SObjectTypeFieldSets",
		}}, true
	case semaIsSObjectTypeFields(currentType) && semaFieldTokenPart(part):
		return resolvedMember{owner: currentType, member: typesys.MemberSymbol{
			Kind: apexast.DeclarationField,
			Name: part,
			Type: "Schema.DescribeFieldResult",
		}}, true
	case strings.EqualFold(currentType, "Schema.SObjectTypeFieldSets") && semaFieldTokenPart(part):
		return resolvedMember{owner: currentType, member: typesys.MemberSymbol{
			Kind: apexast.DeclarationField,
			Name: part,
			Type: "Schema.FieldSet",
		}}, true
	default:
		return resolvedMember{}, false
	}
}

func semaIsSObjectTypeFields(typeName string) bool {
	return strings.EqualFold(typeName, "Schema.SObjectTypeFields") ||
		strings.EqualFold(typeName, "Schema.SObjectFields")
}

// semaOpenStandardSObjectForConstructor reports whether absent constructor
// fields on this standard object cannot be treated as errors.
func semaOpenStandardSObjectForConstructor(members typeMembers, fieldName string) bool {
	if strings.EqualFold(members.name, "AuthSession") {
		return false
	}
	// Custom and managed objects and custom fields have complete metadata,
	// and a field that exists only under an org feature is a compile error
	// when the feature is off. Neither is a catalog gap.
	if strings.Contains(members.name, "__") || strings.Contains(fieldName, "__") {
		return false
	}
	if storage.StandardObjectFieldRequiresFeature(members.name, fieldName) {
		return false
	}
	_, standard := semaStandardSObjectNameForKey(normalizeName(members.name))
	return standard
}

func semaOpenSObjectFieldMember(typeName, fieldName string, model *semaTypeMemberView) (resolvedMember, bool) {
	members, _, ok := semaLookupTypeMembers(model, typeName)
	if !ok || !members.sobject || members.withheldFields[normalizeName(fieldName)] || semaCustomFieldMissing(model, members, fieldName) {
		return resolvedMember{}, false
	}
	if storage.StandardObjectFieldRequiresFeature(members.name, fieldName) {
		// When the effective project shape has already been built, it also
		// carries configured fields inherited from Activity onto Task/Event.
		if cached, ok := model.state.base.constructorDefinitions.Load(normalizeName(members.name)); ok {
			if _, declared := storage.ResolveFieldName(cached.(storage.ObjectDefinition), "", fieldName); !declared {
				return resolvedMember{}, false
			}
		} else {
			return resolvedMember{}, false
		}
	}
	// AuthSession has a complete captured standard field surface. Missing
	// members must not enter the compatibility fallback for partial schemas.
	if strings.EqualFold(members.name, "AuthSession") {
		return resolvedMember{}, false
	}
	_, standardObject := semaStandardSObjectNameForKey(normalizeName(members.name))
	if !members.externalPackageSObject && !members.partialSObject &&
		!standardObject && !strings.HasSuffix(normalizeName(members.name), "__mdt") {
		return resolvedMember{}, false
	}
	return resolvedMember{owner: typeName, member: typesys.MemberSymbol{
		Kind:      apexast.DeclarationField,
		Name:      fieldName,
		Type:      "",
		Modifiers: []string{"public"},
	}}, true
}

func semaExternalPackageSObjectType(typeName string, model *semaTypeMemberView) bool {
	members, _, ok := semaLookupTypeMembers(model, typeName)
	return ok && members.sobject && members.externalPackageSObject
}

func semaExternalPackageSObjectFieldPath(expr string, scope map[string]string, model *semaTypeMemberView) bool {
	parts := strings.Split(strings.TrimSpace(expr), ".")
	if len(parts) < 2 {
		return false
	}
	receiverType := ""
	start := 1
	switch {
	case strings.EqualFold(parts[0], "this"):
		receiverType = scope[semaCurrentTypeScopeKey]
	case strings.EqualFold(parts[0], "super"):
		if members, _, ok := semaLookupTypeMembers(model, scope[semaCurrentTypeScopeKey]); ok {
			receiverType = members.superClass
		}
	default:
		if scoped, ok := scope[normalizeName(parts[0])]; ok {
			receiverType = scoped
		} else if members, _, ok := semaLookupTypeMembers(model, parts[0]); ok {
			receiverType = members.name
		}
	}
	if receiverType == "" {
		return false
	}
	for _, field := range parts[start:] {
		if field == "" {
			return false
		}
		if semaExternalPackageSObjectType(receiverType, model) && semaIsCustomAPIName(field) {
			return true
		}
		resolved, ok := semaResolveFieldPath(model, receiverType, field)
		if !ok {
			return false
		}
		receiverType = resolved.member.Type
	}
	return false
}

func semaParentRelationshipFieldName(fieldName string) string {
	if strings.HasSuffix(fieldName, "__c") {
		return strings.TrimSuffix(fieldName, "__c") + "__r"
	}
	return ""
}

func semaLooksLikeChildRelationship(key string) bool {
	trimmed := strings.TrimRight(key, "0123456789")
	return trimmed != key || strings.HasSuffix(trimmed, "s")
}

type irSemaOrigin int

const (
	irSemaOriginField irSemaOrigin = iota
	irSemaOriginParam
	irSemaOriginLocal
	// A local declared final. Only increment shapes distinguish it.
	irSemaOriginFinalLocal
	// Nonnumeric catch-variable unary operators are distinguished.
	irSemaOriginCatch
)

type irSemaBinding struct {
	typ                string
	hidden             string // native message of a type the code may not see
	origin             irSemaOrigin
	rejectedCollection bool
	rejectedSObject    bool
	// rejectedPaymentRequest marks a local whose initializer constructed a
	// payment request that its API version does not have yet.
	rejectedPaymentRequest bool
	// absentQualifierSpelling is the written type of a local whose
	// absent-qualifier declaration was rejected (packaged_reference_errors).
	absentQualifierSpelling string
}

type irSemaScope struct {
	frames    []map[string]irSemaBinding
	anonymous bool
	// rootFields marks the statements of a trigger: like those of execute
	// anonymous, their outermost variables are fields of the implicit type.
	rootFields bool
	// For-loop header parts and multi-variable declarations are outside the
	// captured increment statement and initializer positions.
	incrementHeader bool
	// Set when a ++/-- statement that only the VM prefix fallback lowers has
	// no captured rule; the body then keeps its name-path compile result.
	uncapturedPrefix *bool
	// Set while the operand of ++ or -- is checked: a write, not a plain read.
	incrementOperand bool
	// The runtime parses methods in place, so approvals use source offsets.
	approvedPrefix map[int]bool
	flatMemo       *irSemaScopeFlatMemo
	flatVersion    *uint64
}

// Value copies share the version of their binding maps. Structural changes
// detach the memo so same-depth sibling scopes cannot reuse one another's map.
type irSemaScopeFlatMemo struct {
	bindings map[string]string
	version  uint64
}

func newIRSemaScope(base map[string]string) irSemaScope {
	return newIRSemaScopeWithOrigins(base, nil)
}

func newIRSemaScopeWithOrigins(base map[string]string, params map[string]struct{}) irSemaScope {
	root := make(map[string]irSemaBinding, len(base))
	for name, typ := range base {
		key := normalizeName(name)
		origin := irSemaOriginField
		if _, ok := params[key]; ok {
			origin = irSemaOriginParam
		}
		if key == semaCurrentTypeScopeKey || key == semaInferenceDepthScopeKey {
			origin = irSemaOriginField
		}
		root[key] = irSemaBinding{typ: typ, origin: origin}
	}
	return irSemaScope{frames: []map[string]irSemaBinding{root}, flatMemo: &irSemaScopeFlatMemo{}, flatVersion: new(uint64)}
}

func (s *irSemaScope) push() {
	s.invalidateFlat()
	s.frames = append(s.frames, make(map[string]irSemaBinding))
}

func (s *irSemaScope) pop() {
	if len(s.frames) > 1 {
		s.invalidateFlat()
		s.frames = s.frames[:len(s.frames)-1]
	}
}

func (s *irSemaScope) declare(name, typ string) bool {
	if len(s.frames) == 0 {
		s.push()
	}
	key := normalizeName(name)
	if key == "" {
		return true
	}
	for i, frame := range s.frames {
		// Execute-anonymous and trigger root declarations are fields of the implicit type.
		// A block-local may shadow them; duplicates in that root still collide.
		// NATIVE topBlock, topLoop, topTwice internal/apextest/testdata/conformance/trigger-methods/compile.tsv deploy 50.0, 62.0, 67.0, 68.0
		if (s.anonymous || s.rootFields) && i == 0 && len(s.frames) > 1 {
			continue
		}
		if binding, ok := frame[key]; ok && binding.origin != irSemaOriginField {
			return false
		}
	}
	s.invalidateFlat()
	s.frames[len(s.frames)-1][key] = irSemaBinding{typ: typ, origin: irSemaOriginLocal}
	return true
}

func (s irSemaScope) lookup(name string) (string, bool) {
	key := normalizeName(name)
	for i := len(s.frames) - 1; i >= 0; i-- {
		if binding, ok := s.frames[i][key]; ok {
			return binding.typ, true
		}
	}
	return "", false
}

func (s irSemaScope) hasNonFieldBinding(name string) bool {
	key := normalizeName(name)
	for i := len(s.frames) - 1; i >= 0; i-- {
		if binding, ok := s.frames[i][key]; ok {
			return binding.origin != irSemaOriginField
		}
	}
	return false
}

func (s irSemaScope) binding(name string) (irSemaBinding, bool) {
	key := normalizeName(name)
	for i := len(s.frames) - 1; i >= 0; i-- {
		if binding, ok := s.frames[i][key]; ok {
			return binding, true
		}
	}
	return irSemaBinding{}, false
}

// markFinalLocal records that the local just declared in the innermost frame
// was written final.
func (s *irSemaScope) markFinalLocal(name string) {
	if len(s.frames) == 0 {
		return
	}
	key := normalizeName(name)
	frame := s.frames[len(s.frames)-1]
	if binding, ok := frame[key]; ok && binding.origin == irSemaOriginLocal {
		binding.origin = irSemaOriginFinalLocal
		frame[key] = binding
	}
}

func (s irSemaScope) rejectedCollection(name string) bool {
	key := normalizeName(name)
	for i := len(s.frames) - 1; i >= 0; i-- {
		if binding, ok := s.frames[i][key]; ok {
			return binding.rejectedCollection
		}
	}
	return false
}

func (s irSemaScope) hasRejectedSObject(name string) bool {
	binding, ok := s.binding(name)
	return ok && binding.rejectedSObject
}

func (a *Analyzer) rejectedCollectionType(name string, expr ir.Expr, model *semaTypeMemberView, owner string) bool {
	name = resolveNestedTypeReference(model, owner, name)
	base, args := semaGenericBaseAndArgs(name)
	if !isCollectionType(base) {
		return false
	}
	unknown := false
	for _, arg := range args {
		if a.hasKnown(arg) {
			continue
		}
		for _, ref := range extractTypeNames(arg) {
			if !semaTypeReferenceKnownAtVersion(a, model, owner, ref, "") {
				unknown = true
				break
			}
		}
		if unknown {
			break
		}
	}
	if !unknown {
		return false
	}
	if expr.Kind == ir.ExprSOQL {
		element, collection := queryBindCollectionElementType(name)
		query, err := soql.ParseInline(expr.Value)
		return isListType(name) && collection && err == nil && strings.EqualFold(query.Object, element)
	}
	return expr.Kind == ir.ExprCall && len(expr.Args) == 0 && len(expr.NamedArgs) == 0 &&
		strings.HasPrefix(expr.Callee, "new:") && strings.EqualFold(resolveNestedTypeReference(model, owner, strings.TrimPrefix(expr.Callee, "new:")), name)
}

func semaStaticInitializer(member typesys.MemberSymbol) bool {
	return member.Kind == apexast.DeclarationInitializer && hasModifier(member.Modifiers, "static")
}

func semaStaticFinalFieldHasDeclarationInitializer(member typesys.MemberSymbol, source string) bool {
	declaration, _, ok := memberSource(source, member.Range)
	if !ok {
		return false
	}
	parenDepth := 0
	bracketDepth := 0
	braceDepth := 0
	ignored := newSemaIgnoredText(declaration)
	for index := 0; index < len(declaration); index++ {
		if ignored.contains(index) {
			continue
		}
		switch declaration[index] {
		case '(':
			parenDepth++
		case ')':
			if parenDepth > 0 {
				parenDepth--
			}
		case '[':
			bracketDepth++
		case ']':
			if bracketDepth > 0 {
				bracketDepth--
			}
		case '{':
			braceDepth++
		case '}':
			if braceDepth > 0 {
				braceDepth--
			}
		case '=':
			if parenDepth != 0 || bracketDepth != 0 || braceDepth != 0 ||
				(index > 0 && strings.ContainsRune("!<>=", rune(declaration[index-1]))) ||
				(index+1 < len(declaration) && declaration[index+1] == '=') {
				continue
			}
			return true
		}
		if declaration[index] == ';' && parenDepth == 0 && bracketDepth == 0 && braceDepth == 0 {
			return false
		}
	}
	return false
}

func (s *irSemaScope) invalidateFlat() {
	if s.flatVersion == nil {
		s.flatVersion = new(uint64)
	}
	*s.flatVersion++
	s.flatMemo = &irSemaScopeFlatMemo{}
}

// flat returns read-only bindings. A consumer that infers text expressions
// under them hands them to semaTypeMemberView.frozen first. One that writes
// bindings must use flatCopy.
func (s *irSemaScope) flat() map[string]string {
	if s.flatMemo == nil {
		s.flatMemo = &irSemaScopeFlatMemo{}
	}
	if s.flatVersion == nil {
		s.flatVersion = new(uint64)
	}
	if s.flatMemo.bindings != nil && s.flatMemo.version == *s.flatVersion {
		return s.flatMemo.bindings
	}
	size := 0
	for _, frame := range s.frames {
		size += len(frame)
	}
	out := make(map[string]string, size)
	for _, frame := range s.frames {
		for name, binding := range frame {
			out[name] = binding.typ
		}
	}
	s.flatMemo.bindings = out
	s.flatMemo.version = *s.flatVersion
	return out
}

func (s *irSemaScope) flatCopy() map[string]string {
	return maps.Clone(s.flat())
}

func (a *Analyzer) checkBodyIR(typ typesys.TypeSymbol, member typesys.MemberSymbol, body string, bodyOffset int, source string, base map[string]string, model *semaTypeMemberView, constructability map[string]typesys.TypeSymbol) []diagnostic.Diagnostic {
	diagnostics, _ := a.checkBodyIRWithCompileStatus(typ, member, body, bodyOffset, source, base, model, constructability)
	return diagnostics
}

func (a *Analyzer) checkBodyIRWithCompileStatus(typ typesys.TypeSymbol, member typesys.MemberSymbol, body string, bodyOffset int, source string, base map[string]string, model *semaTypeMemberView, constructability map[string]typesys.TypeSymbol) ([]diagnostic.Diagnostic, bool) {
	return a.checkBodyIRWithScopeOptions(typ, member, body, bodyOffset, source, base, model, constructability, false, nil)
}

// approved, when not nil, receives the body offsets of the prefix candidates a
// captured rule covers; it stays empty for a body that keeps the name path.
func (a *Analyzer) checkBodyIRWithScopeOptions(typ typesys.TypeSymbol, member typesys.MemberSymbol, body string, bodyOffset int, source string, base map[string]string, model *semaTypeMemberView, constructability map[string]typesys.TypeSymbol, anonymous bool, approved map[int]bool) ([]diagnostic.Diagnostic, bool) {
	// Activity metadata contributes fields to Task and Event. Build the shared
	// effective shape before field-path checks so an inherited declaration is
	// available regardless of whether the first operation is a read or write.
	for _, object := range a.queryDeclaredObjects {
		if strings.EqualFold(object.Name, "Activity") {
			for _, field := range object.Fields {
				if storage.StandardObjectFieldRequiresFeature("Task", field.Name) || storage.StandardObjectFieldRequiresFeature("Event", field.Name) {
					a.standardConstructorDefinition("Task", model.state.base.orgShapeFeatures, model)
					break
				}
			}
			break
		}
	}
	if !anonymous {
		if diagnostics := localAnnotationDiagnostics(typ, body, bodyOffset, source); len(diagnostics) > 0 {
			return diagnostics, false
		}
	}
	if diagnostics := sourceSyntaxDiagnostics(typ, body, bodyOffset, source, anonymous); len(diagnostics) > 0 {
		if rest, ok := bodyWithoutSystemMode(body, diagnostics); ok {
			// An upsert on a field that is no key is refused before the mode of
			// an anonymous query. NATIVE parent_key_access/org.tsv pairDefault
			// and pairSystem anonymous 50.0-68.0.
			later, deferred := a.checkBodyIRWithScopeOptions(typ, member, rest, bodyOffset, source, base, model, constructability, anonymous, approved)
			if len(later) > 0 && strings.HasPrefix(semaNativeDiagnosticText(later[0]), "Invalid field for upsert,") {
				return later, deferred
			}
		}
		return diagnostics, false
	}
	if diagnostics := semaForUpdateDiagnostics(typ, member, body, bodyOffset, source); len(diagnostics) > 0 {
		return diagnostics, false
	}
	program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{PrefixStatementCandidates: true, NoLocalMethods: !anonymous})
	if len(program.SafeWrites()) > 0 && newRefusals(typ) {
		start := bodyOffset + program.SafeWrites()[0]
		return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, "Expression cannot be assigned", start, start+1, source)}, false
	}
	if err != nil {
		return semaBodyLoweringDiagnostics(typ, body, bodyOffset, source, anonymous, err), false
	}
	scope := newIRSemaScopeWithOrigins(base, semaMemberParameterNames(member))
	scope.anonymous = anonymous
	scope.rootFields = semaTriggerStatements(member)
	if scope.rootFields && semaThisWord.MatchString(body) {
		// Keep this.x on the trigger even when a block declares another x.
		// Bare names still enter the scope at their declaration.
		owner, _ := model.lookupName(typ.Name)
		owner.name, owner.kind = typ.Name, apexast.DeclarationClass
		owner.fields = semaTriggerFields(body)
		model = semaModelWithTriggerMembers(model, typ.Name, owner)
	}
	if model.bodyOwner == nil {
		view := *model
		view.bodyOwner, view.bodyMember = &typ, &member
		view.bodyInherits = a.ownerInheritsSource(model, typ)
		view.checkedReceiver = &checkedReceiver{}
		model = &view
	}
	uncapturedPrefix := false
	scope.uncapturedPrefix = &uncapturedPrefix
	scope.approvedPrefix = approved
	diagnostics := a.apexMetadataAdmissionDiagnostics(typ, program, scope, bodyOffset, source, model)
	if a.includePerformanceDiagnostics {
		diagnostics = append(diagnostics, performanceDiagnosticsForProgram(typ, program, bodyOffset, source)...)
	}
	diagnostics = append(diagnostics, a.checkIRExpressionTypeReferences(typ, member, program.Instructions, body, bodyOffset, source, model)...)
	diagnostics = append(diagnostics, a.checkIRStatementContracts(typ, member, program.Instructions, scope, bodyOffset, source, model)...)
	diagnostics = append(diagnostics, a.checkIRInstructions(typ, member, program.Instructions, &scope, bodyOffset, source, model, constructability)...)
	if uncapturedPrefix {
		// No captured rule covers the statement: keep the name-path result.
		if _, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{NoLocalMethods: !anonymous}); err != nil {
			clear(approved)
			return semaBodyLoweringDiagnostics(typ, body, bodyOffset, source, anonymous, err), false
		}
	}
	diagnostics = append(diagnostics, a.checkConstructorChainingIR(typ, member, program.Instructions, bodyOffset, source, model)...)
	returnType := strings.TrimSpace(member.Type)
	memberSource := ""
	if member.Range.Start.Offset >= 0 && member.Range.End.Offset > member.Range.Start.Offset && member.Range.End.Offset <= len(source) {
		memberSource = source[member.Range.Start.Offset:member.Range.End.Offset]
	}
	if returnType != "" && !strings.EqualFold(returnType, "void") && !irInstructionsTerminate(program.Instructions) && !semaBodyEndsWithThrow(body) && !semaBodyEndsWithThrow(memberSource) {
		diagnostics = append(diagnostics, missingReturnDiagnostic(typ, member, fmt.Sprintf("method must return %s on all paths", returnType), source))
	}
	diagnostics = semaMessagingVisibilityDiagnostics(diagnostics, typ.EffectiveAPIVersion, model)
	return semaHTTPVisibilityDiagnostics(reconcileApexMetadataAssignmentDiagnostics(diagnostics), model), true
}

// semaBodyLoweringDiagnostics reports a body the VM cannot compile.
func semaBodyLoweringDiagnostics(typ typesys.TypeSymbol, body string, bodyOffset int, source string, anonymous bool, err error) []diagnostic.Diagnostic {
	if syntax, ok := err.(*vm.ApexSyntaxError); ok {
		if syntax.NativeMessage == "Expression cannot be assigned" {
			start := bodyOffset + syntax.Offset
			return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, syntax.NativeMessage, start, start+1, source)}
		}
		return []diagnostic.Diagnostic{{Severity: diagnostic.Error, Code: "GLADESEMA_BODY_PARSE", Message: syntax.Error(), NativeMessage: exceptionSyntaxMessage(syntax.NativeMessage, anonymous), File: typ.File, Range: semaRange(source, bodyOffset+syntax.Offset, bodyOffset+syntax.Offset+1)}}
	}
	// Keep the direct assignment check when another statement prevents lowering.
	for _, match := range typeContractSafeAssignmentMatches(body) {
		if newSemaCodeSpans(body).contains(match[0]) {
			return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, "Expression cannot be assigned", bodyOffset+match[0], bodyOffset+match[1], source)}
		}
	}
	if semaApexParserAcceptsBody(body, typ.File) {
		return []diagnostic.Diagnostic{{
			Severity: diagnostic.Warning,
			Code:     RuntimeLoweringCode,
			Message:  fmt.Sprintf("local VM cannot lower this Apex body: %v", err),
			File:     typ.File,
			Range:    semaRange(source, bodyOffset, bodyOffset+len(body)),
		}}
	}
	return nil
}

func semaForUpdateDiagnostics(typ typesys.TypeSymbol, member typesys.MemberSymbol, body string, bodyOffset int, source string) []diagnostic.Diagnostic {
	// Native for-loop cases reject multiple update expressions;
	// multiple initial declarations are allowed. Check before VM lowering.
	body = maskInlineQueryComments(body)
	var diagnostics []diagnostic.Diagnostic
	ignored := newSemaIgnoredText(body)
	for _, match := range semaForHeaderMatches(body) {
		if ignored.contains(match[0]) {
			continue
		}
		header, headerStart, ok := semaBalancedUntil(body, match[1]-1, '(', ')')
		if !ok {
			continue
		}
		firstSemi := semaTopLevelByte(header, ';')
		if firstSemi < 0 {
			continue
		}
		secondSemi := semaTopLevelByte(header[firstSemi+1:], ';')
		if secondSemi < 0 {
			continue
		}
		updateStart := firstSemi + 1 + secondSemi + 1
		// The argument-list reader distinguishes clause separators from commas
		// inside calls, collection expressions, generic types and strings.
		updates, ok := callArgumentsAt("("+header[updateStart:]+")", 0)
		if ok && len(updates) > 1 {
			comma := headerStart + updateStart + updates[0].end - 1
			diagnostics = append(diagnostics, statementContractDiagnostic(typ, member, "for update requires one expression", bodyOffset+comma, source))
		}
	}
	return diagnostics
}

func semaApexParserAcceptsBody(body, file string) bool {
	probe := "public class GladeRuntimeLoweringProbe { public void run() {\n" + body + "\n} }"
	parsed := apexast.ParseSource(file, probe)
	for _, diag := range parsed.Diagnostics {
		if diag.Severity == diagnostic.Error {
			return false
		}
	}
	return true
}

func (a *Analyzer) checkConstructorChainingIR(typ typesys.TypeSymbol, member typesys.MemberSymbol, instructions []ir.Instruction, bodyOffset int, source string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	if member.Kind != apexast.DeclarationConstructor {
		return nil
	}
	var chainIndexes []int
	for i, inst := range instructions {
		if isConstructorChainInstruction(inst) {
			chainIndexes = append(chainIndexes, i)
		}
	}
	var diagnostics []diagnostic.Diagnostic
	if len(chainIndexes) > 1 {
		inst := instructions[chainIndexes[1]]
		diagnostics = append(diagnostics, constructorDiagnostic(typ, member, irConstructorChainCallee(inst), "constructor may contain at most one this(...)/super(...) call", bodyOffset+inst.Pos, bodyOffset+inst.Pos+1, source))
	}
	if len(chainIndexes) == 1 && chainIndexes[0] != 0 {
		inst := instructions[chainIndexes[0]]
		diagnostics = append(diagnostics, constructorDiagnostic(typ, member, irConstructorChainCallee(inst), "this(...)/super(...) must be the first statement in a constructor", bodyOffset+inst.Pos, bodyOffset+inst.Pos+1, source))
	}
	if len(chainIndexes) == 0 {
		diagnostics = append(diagnostics, a.checkImplicitSuperConstructor(typ, member, bodyOffset, source, model)...)
	}
	return diagnostics
}

func isConstructorChainInstruction(inst ir.Instruction) bool {
	if inst.Op != ir.OpExpr || inst.Expr.Kind != ir.ExprCall {
		return false
	}
	return strings.EqualFold(inst.Expr.Callee, "this") || strings.EqualFold(inst.Expr.Callee, "super")
}

func irConstructorChainCallee(inst ir.Instruction) string {
	if strings.EqualFold(inst.Expr.Callee, "super") {
		return "super"
	}
	return "this"
}

func (a *Analyzer) checkImplicitSuperConstructor(typ typesys.TypeSymbol, member typesys.MemberSymbol, bodyOffset int, source string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	superName := strings.TrimSpace(typ.SuperClass)
	if superName == "" {
		return nil
	}
	if resolved := resolveNestedTypeName(model, typ.Name, superName); resolved != "" {
		superName = resolved
	}
	target, ok := model.lookup(normalizeName(superName))
	if !ok {
		return nil
	}
	if len(target.constructors) == 0 {
		return nil
	}
	// exception_implicit_super: an exception keeps its inherited public
	// no-argument constructor after it declares other constructors.
	if _, isException := exceptionTypeMembers(target.name, model); isException {
		return nil
	}
	for _, ctor := range target.constructors {
		if len(ctor.Parameters) != 0 {
			continue
		}
		if _, blocked := checkSemaMemberAccess(typ, member, "super", resolvedMember{owner: target.name, member: ctor}, member.Range.Start.Offset, member.Range.End.Offset, source, model); blocked {
			continue
		}
		return nil
	}
	return []diagnostic.Diagnostic{constructorDiagnostic(typ, member, "super", fmt.Sprintf("implicit super() requires an accessible no-argument constructor on %s", superName), member.Range.Start.Offset, member.Range.End.Offset, source)}
}

func (a *Analyzer) checkImplicitDefaultConstructors(index typesys.Index, model *semaTypeMemberView) []diagnostic.Diagnostic {
	if a.sources == nil {
		return nil
	}
	var diagnostics []diagnostic.Diagnostic
	for _, typ := range index.Types {
		if skipProjectDiagnosticType(typ) || typ.Kind != apexast.DeclarationClass || strings.TrimSpace(typ.SuperClass) == "" || !declarationFromParsedSource(typ) {
			continue
		}
		hasConstructor := false
		for _, member := range typ.Members {
			if member.Kind == apexast.DeclarationConstructor {
				hasConstructor = true
				break
			}
		}
		if hasConstructor {
			continue
		}
		source, ok := a.sources.normalizedForType(typ)
		if !ok {
			continue
		}
		member := typesys.MemberSymbol{Kind: apexast.DeclarationConstructor, Name: typ.LocalName, Range: typ.Range}
		diagnostics = append(diagnostics, a.checkImplicitSuperConstructor(typ, member, typ.Range.Start.Offset, source, model)...)
	}
	return diagnostics
}

func (a *Analyzer) checkIRExpressionTypeReferences(typ typesys.TypeSymbol, member typesys.MemberSymbol, instructions []ir.Instruction, body string, bodyOffset int, source string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	var seen map[string]bool
	var diagnostics []diagnostic.Diagnostic
	var walkExpr func(ir.Expr, int)
	var walkInstruction func(ir.Instruction)
	var walkInstructions func([]ir.Instruction)
	appendTypeDiagnostics := func(typeName string, pos int) {
		if seen == nil {
			seen = make(map[string]bool)
		}
		start := bodyOffset + semaIRExpressionTypeReferenceStart(body, pos, typeName)
		diagnostics = append(diagnostics, a.expressionTypeReferenceDiagnostics(typ, member, typeName, start, source, seen, model)...)
	}
	walkExpr = func(expr ir.Expr, pos int) {
		if expr.Kind == "" {
			return
		}
		switch expr.Kind {
		case ir.ExprCall:
			if strings.HasPrefix(expr.Callee, "__cast:") {
				typeName := strings.TrimPrefix(expr.Callee, "__cast:")
				appendTypeDiagnostics(typeName, pos)
			}
			if expr.Left != nil {
				walkExpr(*expr.Left, pos)
			}
			for _, arg := range expr.Args {
				walkExpr(arg, pos)
			}
			for _, arg := range expr.NamedArgs {
				walkExpr(arg.Expr, pos)
			}
		case ir.ExprUnary:
			if expr.Left != nil {
				walkExpr(*expr.Left, pos)
			}
			if expr.Right != nil {
				walkExpr(*expr.Right, pos)
			}
		case ir.ExprBinary:
			if expr.Left != nil {
				walkExpr(*expr.Left, pos)
			}
			if strings.EqualFold(expr.Operator, "instanceof") {
				if expr.Right != nil {
					typeName := expr.Right.Name
					from := len(diagnostics)
					appendTypeDiagnostics(typeName, pos)
					// Native reports an absent object in instanceof at the start of the
					// left operand.
					for i := from; i < len(diagnostics); i++ {
						absent := false
						if ref, ok := strings.CutPrefix(diagnostics[i].NativeMessage, "Invalid type: "); ok && diagnostics[i].Code == "GLADESEMA006" {
							// standard_object_shape_compile/org.tsv named N09.
							absent = a.standardObjectAbsentFromDeclaredShape(model, typ.Name, ref)
						}
						if absent && diagnostics[i].Range != nil {
							if start, end, found := nestedInstanceofOperandRange(source, diagnostics[i].Range.Start.Offset); found {
								diagnostics[i].Range = semaRange(source, start, end)
							}
						}
					}
				}
				return
			}
			if expr.Right != nil {
				walkExpr(*expr.Right, pos)
			}
		}
	}
	walkInstruction = func(inst ir.Instruction) {
		walkExpr(inst.Expr, inst.Pos)
		if inst.Init != nil {
			walkInstruction(*inst.Init)
		}
		walkInstructions(inst.Inits)
		if inst.Update != nil {
			walkInstruction(*inst.Update)
		}
		walkInstructions(inst.Updates)
		walkInstructions(inst.Then)
		walkInstructions(inst.Else)
		walkInstructions(inst.Catch)
		for _, catchClause := range inst.Catches {
			walkInstructions(catchClause.Body)
		}
		walkInstructions(inst.Finally)
		for _, switchCase := range inst.Cases {
			for _, expr := range switchCase.Exprs {
				walkExpr(expr, switchCase.Pos)
			}
			walkInstructions(switchCase.Body)
		}
	}
	walkInstructions = func(instructions []ir.Instruction) {
		for _, inst := range instructions {
			walkInstruction(inst)
		}
	}
	walkInstructions(instructions)
	return diagnostics
}

func semaIRExpressionTypeReferenceStart(body string, pos int, typeName string) int {
	if pos < 0 || pos > len(body) {
		pos = 0
	}
	if typeName == "" {
		return pos
	}
	if idx := strings.Index(body[pos:], typeName); idx >= 0 {
		return pos + idx
	}
	return pos
}

func semaNormalizeMemberTypes(model *semaTypeMemberView, owner string, member typesys.MemberSymbol) typesys.MemberSymbol {
	member.Type = resolveNestedTypeReference(model, owner, member.Type)
	// member is a copy, but Parameters shares its backing array with the
	// shared index. Copy it before the first change so concurrent analyses of
	// one index never write to it.
	copied := false
	for i := range member.Parameters {
		resolved := resolveNestedTypeReference(model, owner, member.Parameters[i].Type)
		if resolved == member.Parameters[i].Type {
			continue
		}
		if !copied {
			member.Parameters = append([]apexast.Parameter(nil), member.Parameters...)
			copied = true
		}
		member.Parameters[i].Type = resolved
	}
	return member
}

// Saved declarations distinguish bare types from placeholders inferred by a self-constructor.
func (a *Analyzer) rejectsUndeclaredCustomObject(typ typesys.TypeSymbol, name string, model *semaTypeMemberView, initializer bool, bareSince int) bool {
	if !semaHasAPISuffixFold(name, "__c") || strings.Contains(name, ".") ||
		!semaNamedApexSourceType(typ) || semaIsExternalManagedPackageAPIName(a.namespace, name) {
		return false
	}
	members, ok := model.lookupName(resolveNestedTypeReference(model, typ.Name, name))
	if !ok {
		// A project namespace in source does not add that prefix to an
		// unprefixed object already present in the deployment target.
		_, ownPrefix := semaProjectLocalAPIName(a.namespace, name)
		return !initializer && ownPrefix && (apexversion.Range{Since: 50, Until: 69}).Allows(typ.EffectiveAPIVersion)
	}
	return members.sobject && members.partialSObject &&
		(initializer || (apexversion.Range{Since: bareSince, Until: 69}).Allows(typ.EffectiveAPIVersion)) &&
		!semaSObjectIdentityEstablished(a, name, model)
}

// A self-constructor with field initializers can infer a placeholder, but it
// cannot establish the type of the variable. Preserve its spelling for a later
// DML diagnostic on the rejected binding (saved_child_query_deployment/org.tsv).
func (a *Analyzer) rejectsInferredCustomObjectInitializer(typ typesys.TypeSymbol, inst ir.Instruction, model *semaTypeMemberView) bool {
	if model.anonymous || inst.Expr.Kind != ir.ExprCall || len(inst.Expr.NamedArgs) == 0 {
		return false
	}
	constructed, isConstructor := strings.CutPrefix(inst.Expr.Callee, "new:")
	return isConstructor && strings.EqualFold(constructed, inst.Type) &&
		a.rejectsUndeclaredCustomObject(typ, inst.Type, model, true, 50)
}

func (a *Analyzer) checkIRInstructions(typ typesys.TypeSymbol, member typesys.MemberSymbol, instructions []ir.Instruction, scope *irSemaScope, bodyOffset int, source string, model *semaTypeMemberView, constructability map[string]typesys.TypeSymbol) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	for instructionIndex, inst := range instructions {
		if d, rejected := semaFinalCollectionUnaryAssignment(typ, inst, *scope, bodyOffset+inst.Pos, source); rejected {
			diagnostics = append(diagnostics, d)
			continue
		}
		if d, rejected := a.semaCapturedUnaryAssignment(typ, member, inst, *scope, bodyOffset+inst.Pos, source, model); rejected {
			diagnostics = append(diagnostics, d)
			continue
		}
		rejectedCollection := inst.Op == ir.OpDeclare && a.rejectedCollectionType(inst.Type, inst.Expr, model, typ.Name)
		// A local declared with a rejected absent-qualifier type reports nothing
		// for its initializer (packaged_reference_errors P_N01, P_N16, PrfOwnProbeT0).
		// T.U w = v from such a local reports the illegal assignment in place
		// of the initializer checks (P_N18).
		absentQualifierDeclared := inst.Op == ir.OpDeclare && a.semaAbsentQualifierSourceType(typ, member, inst.Type, 2, 3, *scope, model)
		absentQualifierInitializer := absentQualifierDeclared
		if inst.Op == ir.OpDeclare && !absentQualifierDeclared {
			if d, rejected := a.semaAbsentQualifierAssignment(typ, inst, *scope, bodyOffset, source, model); rejected {
				diagnostics = append(diagnostics, d)
				absentQualifierInitializer = true
			}
		}
		if inst.Expr.Kind != "" && inst.Op != ir.OpFor && !rejectedCollection && !absentQualifierInitializer {
			diagnostics = append(diagnostics, a.checkIRExpressionContract(typ, member, inst, *scope, bodyOffset, source, model)...)
		}
		switch inst.Op {
		case ir.OpDeclare:
			// NATIVE TmcInnerEnumUse trigger-methods/compile.tsv deploy
			// The outer variable shadows even its own enum in an initializer.
			if semaTriggerStatements(member) && len(scope.frames) == 1 && inst.Expr.Kind == ir.ExprVariable && strings.EqualFold(inst.Name, inst.Type) {
				root, _, qualified := strings.Cut(inst.Expr.Name, ".")
				if enum, ok := model.lookupName(root); ok && qualified && strings.EqualFold(root, inst.Name) && enum.kind == apexast.DeclarationEnum && strings.EqualFold(enum.name, typ.Name+"."+root) {
					at := bodyOffset + int(inst.Expr.NamePos)
					diagnostics = append(diagnostics, typeContractNativeDiagnostic(typ, "Illegal forward reference: "+inst.Name, at, at+len(root), source))
				}
			}
			if name := semaUnavailableFileEventConstructor(typ, inst.Expr, model); name != "" && strings.EqualFold(inst.Type, name) {
				start := bodyOffset + inst.Pos
				message := "Invalid type: " + inst.Type
				diagnostics = append(diagnostics, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA006", Message: message, NativeMessage: message,
					File: typ.File, Range: semaRange(source, start, start+len(inst.Type)), HasNativeTokenRange: true})
				continue
			}
			if message, hidden := a.nestedTypeVisibilityMessage(model, typ, inst.Type); hidden {
				diagnostics = append(diagnostics, nestedTypeVisibilityDiagnostic(typ, message, semaRange(source, bodyOffset+inst.Pos, bodyOffset+inst.Pos+max(1, len(inst.Type)))))
				if model.hiddenDeclarations != nil {
					*model.hiddenDeclarations = append(*model.hiddenDeclarations, hiddenDeclarationSpan(source, bodyOffset+inst.Pos))
				}
				if !a.declareHiddenVariable(typ, scope, inst.Name, inst.Type, model) {
					diagnostics = append(diagnostics, irRedeclareDiagnostic(typ, member, inst.Name, inst.Pos, bodyOffset, source))
				} else if semaIRDeclaredFinal(source, bodyOffset+inst.Pos) {
					scope.markFinalLocal(inst.Name)
				}
				continue
			}
			rejectedSObject := a.rejectsInferredCustomObjectInitializer(typ, inst, model)
			rejectedBareSObject := inst.Expr.Kind == "" && a.rejectsUndeclaredCustomObject(typ, inst.Type, model, false, 50)
			visibility := ""
			if inst.Expr.Kind == "" && (member.IsTest || scope.anonymous && !model.anonymousLocalMethod) {
				visibility = semaCommerceContractVisibilityMessage(typ, member, inst.Type, model)
			}
			for _, ref := range extractTypeNames(inst.Type) {
				resolved := resolveNestedTypeReference(model, typ.Name, ref)
				if message := semaAutomationTypeMessage(resolved, model); message != "" {
					diagnostics = append(diagnostics, semaAutomationDiagnostic(typ, message, bodyOffset+inst.Pos, bodyOffset+inst.Pos+max(1, len(inst.Type)), source))
					continue
				}
				unavailableSavedObject := savedStandardObjectTypeUnavailable(typ, resolved, model)
				if unavailableSavedObject && inst.Expr.Kind == ir.ExprCall && strings.EqualFold(inst.Type, ref) {
					// An initializer constructing the declared type reports the invalid type itself.
					if constructed, ok := strings.CutPrefix(inst.Expr.Callee, "new:"); ok &&
						strings.EqualFold(resolveNestedTypeReference(model, typ.Name, constructed), resolved) {
						unavailableSavedObject = false
					}
				}
				if message, code, rejected := a.dependencySourceTypeRejection(model, ref); rejected {
					diagnostics = append(diagnostics, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: code, Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, bodyOffset+inst.Pos, bodyOffset+inst.Pos+max(1, len(inst.Type)))})
				} else if visibility != "" || rejectedSObject || rejectedBareSObject || unavailableSavedObject || semaSystemQualifiedListScalar(inst.Type, ref, model) || (!strings.Contains(ref, ".") && !a.hasKnown(resolved)) || !semaTypeReferenceKnownAtVersion(a, model, typ.Name, ref, typ.EffectiveAPIVersion) || a.qualifiedLifecycleLocalTypeRejected(typ.Name, ref, model) {
					message := "Invalid type: " + ref
					if visibility != "" {
						message = visibility
					} else if payment := paymentNotificationVisibilityMessage(typ.EffectiveAPIVersion, resolved); payment != "" {
						message = payment
					}
					diagnostics = append(diagnostics, diagnostic.Diagnostic{
						Severity: diagnostic.Error, Code: "GLADESEMA006", Message: message, NativeMessage: message,
						File: typ.File, Range: semaRange(source, bodyOffset+inst.Pos, bodyOffset+inst.Pos+max(1, len(inst.Type))),
						HasNativeTokenRange: rejectedSObject || rejectedBareSObject || unavailableSavedObject && inst.Expr.Kind == ir.ExprSOQL,
					})
				}
			}
			if message := semaAsyncTypeMessage(inst.Type); message != "" && semaAsyncPlatformType(model, resolveNestedTypeReference(model, typ.Name, inst.Type)) {
				d := semaAsyncDiagnostic(typ, message, bodyOffset+inst.Pos, bodyOffset+inst.Pos+max(1, len(inst.Type)), source)
				diagnostics = append(diagnostics, atNativeToken(typ, d, source, bodyOffset+inst.Pos))
			} else if visibility == "" && (semaAPI67RejectedPlatformType(inst.Type) || semaPlatformTypeUnavailableInModel(typ.EffectiveAPIVersion, inst.Type, model)) &&
				!semaProjectTypeShadowsPlatform(model, inst.Type) &&
				!(observedSavedPaginationTypeReference(typ.EffectiveAPIVersion, normalizeName(inst.Type)) && savedPaginationReferenceScope(model, inst.Type)) &&
				!model.allowsSavedNestedCursorLocal(typ.Name, inst.Type) {
				diagnostics = append(diagnostics, unsupportedLocalFeatureDiagnostic(typ, member, inst.Type, bodyOffset+inst.Pos, bodyOffset+inst.Pos+max(1, len(inst.Type)), source))
			}
			rejectedPaymentRequest := false
			if !rejectedCollection && !absentQualifierInitializer {
				initializerModel := model
				if a.semaPaymentFlowContextInitializer(typ, member, inst.Type, inst, *scope, model) {
					initializerModel = semaPaymentFlowView(model)
				}
				initializerOwner := typ
				if typ.RequestedAPIVersion == "29.0" && inst.Expr.Kind == ir.ExprCall && strings.EqualFold(inst.Type, "String") {
					receiver, method, _ := strings.Cut(inst.Expr.Callee, ".")
					if semaCapturedHistoricalSiteURL(typ, member, receiver, method, "class", len(inst.Expr.Args), "") {
						initializerOwner.EffectiveAPIVersion = typ.RequestedAPIVersion
					}
				}
				initializerDiagnostics := a.checkIRIncrementOrExprVariables(initializerOwner, member, inst, scope, bodyOffset, source, initializerModel, constructability)
				rejectedPaymentRequest = semaRejectedReversalRequest(inst.Expr, initializerDiagnostics)
				diagnostics = append(diagnostics, initializerDiagnostics...)
				diagnostics = append(diagnostics, a.checkIRAssignmentType(typ, member, inst.Type, inst.Name, inst.Expr, scope, inst.Pos, bodyOffset, source, model, "initializes")...)
			}
			if !scope.declare(inst.Name, resolveNestedTypeReference(model, typ.Name, inst.Type)) {
				diagnostics = append(diagnostics, irRedeclareDiagnostic(typ, member, inst.Name, inst.Pos, bodyOffset, source))
				if binding, _ := scope.binding(inst.Name); binding.hidden != "" && inst.Expr.Kind != "" {
					// The initializer assigns to the first variable of the name.
					diagnostics = append(diagnostics, hiddenDeclaredNameDiagnostic(typ, binding.hidden, inst, bodyOffset, source))
				}
			} else {
				if rejectedCollection || rejectedSObject || rejectedPaymentRequest || absentQualifierDeclared {
					frame := scope.frames[len(scope.frames)-1]
					binding := frame[normalizeName(inst.Name)]
					binding.rejectedCollection = rejectedCollection
					binding.rejectedSObject = rejectedSObject
					binding.rejectedPaymentRequest = rejectedPaymentRequest
					if absentQualifierDeclared {
						binding.absentQualifierSpelling = inst.Type
					}
					frame[normalizeName(inst.Name)] = binding
				}
				if !rejectedCollection && semaIRDeclaredFinal(source, bodyOffset+inst.Pos) {
					scope.markFinalLocal(inst.Name)
				}
			}
		case ir.OpBlock:
			scope.push()
			diagnostics = append(diagnostics, a.checkIRInstructions(typ, member, inst.Then, scope, bodyOffset, source, model, constructability)...)
			scope.pop()
		case ir.OpDeclGroup:
			// Comma-separated locals share the enclosing scope.
			header := scope.incrementHeader
			scope.incrementHeader = true
			diagnostics = append(diagnostics, a.checkIRInstructions(typ, member, inst.Then, scope, bodyOffset, source, model, constructability)...)
			scope.incrementHeader = header
		case ir.OpAssign:
			targetType, hasTarget := a.irAssignmentTargetType(inst.Name, *scope, model, typ.Name)
			assignmentModel := model
			if !model.anonymous && a.semaPaymentFlowContextInitializer(typ, member, targetType, inst, *scope, model) {
				assignmentModel = semaPaymentFlowView(model)
			}
			readDiagnostics := a.checkIRExprVariables(typ, member, inst.Expr, scope, inst.Pos, bodyOffset, source, assignmentModel, constructability)
			targetDiagnostics, hiddenTarget := a.hiddenAssignmentTarget(typ, member, inst.Name, *scope, inst.Pos, bodyOffset, source, model)
			if !hiddenTarget {
				targetDiagnostics = a.checkIRAssignmentTarget(typ, member, inst.Name, *scope, inst.Pos, bodyOffset, source, model)
			}
			if semaIncrementStatementSpelling(inst, bodyOffset+inst.Pos, source) {
				// ++ and -- lower to an assignment of Name + 1. Natively the
				// operand is one reference, so one unknown-field error
				// (unknown_sobject_field/org.tsv D_* rows); += and an
				// explicit read still report the read and the target.
				readDiagnostics = semaWithoutDuplicateDiagnostics(readDiagnostics, targetDiagnostics)
				if hiddenTarget {
					targetDiagnostics = nil
				}
			}
			diagnostics = append(diagnostics, readDiagnostics...)
			diagnostics = append(diagnostics, targetDiagnostics...)
			if hasTarget && !hiddenTarget {
				diagnostics = append(diagnostics, a.checkIRAssignmentType(typ, member, targetType, inst.Name, inst.Expr, scope, inst.Pos, bodyOffset, source, model, "assigns")...)
			}
		case ir.OpReturn:
			returnType := strings.TrimSpace(member.Type)
			read := a.savedDecimalPostfixOperand(typ, inst.Expr, returnType, *scope, model)
			diagnostics = append(diagnostics, a.checkIRExprVariables(typ, member, read, scope, inst.Pos, bodyOffset, source, model, constructability)...)
			if returnType != "" && !strings.EqualFold(returnType, "void") {
				diagnostics = append(diagnostics, a.checkIRReturnType(typ, member, returnType, inst.Expr, scope, inst.Pos, bodyOffset, source, model)...)
			}
		case ir.OpExpr, ir.OpThrow, ir.OpDML, ir.OpRunAs:
			if inst.Op == ir.OpExpr {
				items := a.checkIRIncrementOrExprVariables(typ, member, inst, scope, bodyOffset, source, model, constructability)
				// NATIVE trigger-methods/compile.tsv:750-753
				if len(items) == 0 && inst.Expr.Kind == ir.ExprBinary && inst.Expr.Operator == "+" {
					start := bodyOffset + inst.Pos
					d := typeContractNativeDiagnostic(typ, "Expression cannot be a statement.", start, start+1, source)
					d.HasNativeTokenRange = true
					items = append(items, d)
				}
				// Standalone publishes of an unqualified FileEvent list report
				// the unavailable type. Saved calls that bind the result and
				// calls with Schema.FileEvent retain the overload diagnostic.
				if len(items) == 1 && items[0].NativeMessage == "Method does not exist or incorrect signature: void publish(List<FileEvent>) from the type EventBus" &&
					strings.EqualFold(inst.Expr.Callee, "EventBus.publish") && len(inst.Expr.Args) == 1 {
					base, elements := semaGenericBaseAndArgs(a.inferIRExprType(inst.Expr.Args[0], *scope, model, typ.Name))
					if strings.EqualFold(base, "List") && len(elements) == 1 && strings.EqualFold(elements[0], "FileEvent") {
						items[0].Message = "Invalid type: " + elements[0]
						items[0].NativeMessage = items[0].Message
					}
				}
				diagnostics = append(diagnostics, items...)
			} else {
				diagnostics = append(diagnostics, a.checkIRExprVariables(typ, member, inst.Expr, scope, inst.Pos, bodyOffset, source, model, constructability)...)
			}
			if inst.Op == ir.OpDML {
				diagnostics = append(diagnostics, a.checkIRDMLContract(typ, member, inst, *scope, bodyOffset, source, model)...)
			}
			if inst.Op == ir.OpRunAs {
				argumentType := a.inferIRExprType(inst.Expr, *scope, model, typ.Name)
				scope.push()
				block := a.checkIRInstructions(typ, member, inst.Then, scope, bodyOffset, source, model, constructability)
				scope.pop()
				if !semaRunAsArgumentAllowed(argumentType, model) && !semaRunAsBlockFails(inst.Then, bodyOffset, block) {
					d := semaDMLDiagnostic(typ, semaRunAsArgumentMessage, bodyOffset+inst.Pos, bodyOffset+inst.Pos+1, source)
					diagnostics = append(diagnostics, atNativeToken(typ, d, source, bodyOffset+inst.Pos))
				}
				diagnostics = append(diagnostics, block...)
			}
		case ir.OpIf:
			diagnostics = append(diagnostics, a.checkIRExprVariables(typ, member, inst.Expr, scope, inst.Pos, bodyOffset, source, model, constructability)...)
			diagnostics = append(diagnostics, a.checkIRConditionType(typ, member, inst.Expr, scope, inst.Pos, bodyOffset, source, model)...)
			scope.push()
			diagnostics = append(diagnostics, a.checkIRInstructions(typ, member, inst.Then, scope, bodyOffset, source, model, constructability)...)
			scope.pop()
			scope.push()
			diagnostics = append(diagnostics, a.checkIRInstructions(typ, member, inst.Else, scope, bodyOffset, source, model, constructability)...)
			scope.pop()
		case ir.OpWhile, ir.OpDoWhile:
			diagnostics = append(diagnostics, a.checkIRExprVariables(typ, member, inst.Expr, scope, inst.Pos, bodyOffset, source, model, constructability)...)
			diagnostics = append(diagnostics, a.checkIRConditionType(typ, member, inst.Expr, scope, inst.Pos, bodyOffset, source, model)...)
			scope.push()
			diagnostics = append(diagnostics, a.checkIRInstructions(typ, member, inst.Then, scope, bodyOffset, source, model, constructability)...)
			scope.pop()
		case ir.OpFor:
			scope.push()
			inits := inst.Inits
			if len(inits) == 0 && inst.Init != nil {
				inits = []ir.Instruction{*inst.Init}
			}
			header := scope.incrementHeader
			scope.incrementHeader = true
			if len(inits) > 0 {
				diagnostics = append(diagnostics, a.checkIRInstructions(typ, member, inits, scope, bodyOffset, source, model, constructability)...)
			}
			scope.incrementHeader = header
			// The initializer establishes loop-local bindings before the condition
			// is checked, including locals that shadow a differently typed member.
			if inst.Expr.Kind != "" {
				diagnostics = append(diagnostics, a.checkIRExpressionContract(typ, member, inst, *scope, bodyOffset, source, model)...)
			}
			diagnostics = append(diagnostics, a.checkIRExprVariables(typ, member, inst.Expr, scope, inst.Pos, bodyOffset, source, model, constructability)...)
			diagnostics = append(diagnostics, a.checkIRConditionType(typ, member, inst.Expr, scope, inst.Pos, bodyOffset, source, model)...)
			diagnostics = append(diagnostics, a.checkIRInstructions(typ, member, inst.Then, scope, bodyOffset, source, model, constructability)...)
			updates := inst.Updates
			if len(updates) == 0 && inst.Update != nil {
				updates = []ir.Instruction{*inst.Update}
			}
			if len(updates) > 0 {
				scope.incrementHeader = true
				diagnostics = append(diagnostics, a.checkIRInstructions(typ, member, updates, scope, bodyOffset, source, model, constructability)...)
				scope.incrementHeader = header
			}
			scope.pop()
		case ir.OpForEach:
			diagnostics = append(diagnostics, a.checkIRExprVariables(typ, member, inst.Expr, scope, inst.Pos, bodyOffset, source, model, constructability)...)
			diagnostics = append(diagnostics, a.checkIRForEachType(typ, member, inst, *scope, bodyOffset, source, model)...)
			scope.push()
			if !a.declareHiddenVariable(typ, scope, inst.Name, inst.Type, model) {
				diagnostics = append(diagnostics, irRedeclareDiagnostic(typ, member, inst.Name, inst.Pos, bodyOffset, source))
			}
			diagnostics = append(diagnostics, a.checkIRInstructions(typ, member, inst.Then, scope, bodyOffset, source, model, constructability)...)
			scope.pop()
		case ir.OpTry:
			scope.push()
			diagnostics = append(diagnostics, a.checkIRInstructions(typ, member, inst.Then, scope, bodyOffset, source, model, constructability)...)
			scope.pop()
			for _, catchClause := range catchClauses(inst) {
				scope.push()
				if catchClause.Name != "" {
					catchType := "Exception"
					if len(catchClause.Types) > 0 {
						catchType = catchClause.Types[0]
					}
					if !a.declareHiddenVariable(typ, scope, catchClause.Name, catchType, model) {
						diagnostics = append(diagnostics, irRedeclareDiagnostic(typ, member, catchClause.Name, catchClause.Pos, bodyOffset, source))
					} else if strings.EqualFold(catchType, "Exception") && !semaProjectTypeShadowsPlatform(model, catchType) {
						scope.markFinalCollectionCatch(catchClause.Name)
					}
				}
				diagnostics = append(diagnostics, a.checkIRInstructions(typ, member, catchClause.Body, scope, bodyOffset, source, model, constructability)...)
				scope.pop()
			}
			scope.push()
			diagnostics = append(diagnostics, a.checkIRInstructions(typ, member, inst.Finally, scope, bodyOffset, source, model, constructability)...)
			scope.pop()
		case ir.OpSwitch:
			diagnostics = append(diagnostics, a.checkIRExprVariables(typ, member, inst.Expr, scope, inst.Pos, bodyOffset, source, model, constructability)...)
			if a.hiddenValue(inst.Expr, *scope, model) {
				if model.hiddenDeclarations != nil && len(inst.Cases) > 0 {
					*model.hiddenDeclarations = append(*model.hiddenDeclarations, hiddenSwitchSpan(source, bodyOffset+inst.Cases[0].Pos))
				}
				continue
			}
			selectorType := a.inferIRExprType(inst.Expr, *scope, model, typ.Name)
			diagnostics = append(diagnostics, forLoopScopeSwitchDiagnostics(typ, member, inst, instructions[instructionIndex+1:], *scope, selectorType, bodyOffset, source, model)...)
			for _, switchCase := range inst.Cases {
				var typeBindings []struct {
					name string
					typ  string
				}
				for _, expr := range switchCase.Exprs {
					if caseType, binding, ok := irSwitchTypeCase(expr); ok {
						typeBindings = append(typeBindings, struct {
							name string
							typ  string
						}{name: binding, typ: caseType})
						continue
					}
					// V001-V004: every enum label resolves against the selector,
					// including labels following a comma in the same when clause.
					if semaSwitchSelectorEnumCaseType(selectorType, expr, model) != "" {
						continue
					}
					diagnostics = append(diagnostics, a.checkIRExprVariables(typ, member, expr, scope, switchCase.Pos, bodyOffset, source, model, constructability)...)
				}
				scope.push()
				for _, binding := range typeBindings {
					if !scope.declare(binding.name, binding.typ) {
						diagnostics = append(diagnostics, irRedeclareDiagnostic(typ, member, binding.name, switchCase.Pos, bodyOffset, source))
					}
				}
				diagnostics = append(diagnostics, a.checkIRInstructions(typ, member, switchCase.Body, scope, bodyOffset, source, model, constructability)...)
				scope.pop()
			}
		}
	}
	return diagnostics
}

// qualifiedStaticFieldReceiverMiss reports a static field read whose
// qualified receiver names no type under a closed namespace, such as
// MissingNamespace.Thing.COUNT in an org without that package. Native:
// namespace_external_positions (Variable does not exist: <receiver>).
func (a *Analyzer) qualifiedStaticFieldReceiverMiss(name string, scope irSemaScope, model *semaTypeMemberView, currentType string) (string, bool) {
	if strings.Contains(name, "?.") || strings.ContainsAny(name, "()[]<>") {
		return "", false
	}
	end := strings.LastIndexByte(name, '.')
	if end <= 0 || strings.EqualFold(name[end+1:], "class") {
		return "", false
	}
	receiver := name[:end]
	root, _, qualified := strings.Cut(receiver, ".")
	if !qualified || scope.hasNonFieldBinding(root) || strings.EqualFold(root, "this") || strings.EqualFold(root, "super") {
		return "", false
	}
	for _, part := range strings.Split(name, ".")[1:] {
		switch strings.ToLower(part) {
		case "fields", "sobjecttype", "fieldsets":
			return "", false // schema token paths, checked by the SObject rules
		}
	}
	if _, scoped := scope.lookup(root); scoped {
		return "", false
	}
	if _, field := semaResolveFieldPathFor(model, currentType, root, semaBareName); field {
		return "", false
	}
	return receiver, a.qualifiedTypeMissRejected(currentType, receiver, model, false)
}

// anonymousUnknownRootMemberRead reports Root.Member, read in anonymous Apex,
// whose root names nothing: no variable, no type, no namespace the project
// owns or declares. Native: namespace_unqualified_root R10 (`RootV035.COUNT`
// is Variable does not exist: RootV035 at 62.0 and 67.0). A capitalized member
// no longer passes as an unconfigured managed-package type (ruling 49).
func (a *Analyzer) anonymousUnknownRootMemberRead(root, member string, scope irSemaScope, model *semaTypeMemberView) bool {
	if root == "" || member == "" || strings.Contains(member, ".") || strings.Contains(root, "__") || strings.EqualFold(member, "class") {
		return false
	}
	if _, scoped := scope.lookup(root); scoped {
		return false
	}
	if model.hasName(root) {
		return false
	}
	normalized := normalizeName(root)
	if a.hasKnown(root) || a.deps[normalized] || semaQualifierNamesProjectSource(a, root) || strings.EqualFold(root, a.namespace) {
		return false
	}
	return true
}

// R201/C055/C056 and N005-N008/N010-N011, including named controls: a qualified local
// type retains captured local-spelling and inheritance restrictions when
// its owner is a complete project declaration. Built-in value/collection types
// captured as String, Integer and List cannot be qualified with System here;
// qualified call receivers still can. Other built-ins retain their current rules.
func (a *Analyzer) qualifiedLifecycleLocalTypeRejected(currentType, spelling string, model *semaTypeMemberView) bool {
	return a.qualifiedTypeMissRejected(currentType, spelling, model, true)
}

// qualifiedTypeMissRejected reports a qualified type spelling that names no
// type under a namespace whose inventory Glade holds: the project's own (or a
// loaded sub-project's) namespace, or an undeclared external namespace, which
// the modelled deployment does not have. Native rows reject both in every
// type position (namespace_external_positions, namespace_owner_nested_inventory,
// ruling 49). localDeclaration adds the captured local-only spelling rules.
func (a *Analyzer) qualifiedTypeMissRejected(currentType, spelling string, model *semaTypeMemberView, localDeclaration bool) bool {
	if a == nil || model == nil {
		return false
	}
	root, localName, qualified := strings.Cut(spelling, ".")
	if !qualified {
		return false
	}
	if absentDatabaseType(model, currentType, spelling) {
		return true
	}
	if members, known := model.lookupName(spelling); known && members.dependency && members.receiverDependencySource &&
		strings.EqualFold(root, members.namespace) && strings.EqualFold(root, a.namespace) &&
		semaDependencyAliasVisible(model, currentType, localName, members) {
		return false
	}
	// Outside local declarations the closure covers a namespace qualifier
	// only. A root that names an indexed type (a project class whose nested
	// or inherited inventory is checked elsewhere, an SObject) or an object
	// API name keeps the existing rules.
	if !localDeclaration && !semaQualifierNamesProjectSource(a, root) {
		if strings.Contains(root, "__") {
			return false
		}
		if model.hasName(root) {
			return false
		}
	}
	if members, known := model.lookupName(spelling); known && !members.platform && !members.dependency {
		if semaQualifierNamesProjectSource(a, root) {
			if semaSourceMemberMatchesQualifier(a, model, currentType, root, members) {
				return false
			}
		} else if semaSourceTypeInCallingScope(model, currentType, members) {
			return false
		}
	}
	if localDeclaration && strings.EqualFold(root, "System") && (strings.EqualFold(localName, "String") || strings.EqualFold(localName, "Integer") || strings.EqualFold(localName, "List")) {
		return true
	}
	// A declared dependency namespace is open when its source is opaque
	// (v0.3.1 a recorded revision), and a qualifier that also names a source subclass
	// still denotes that namespace.
	if a.deps[normalizeName(root)] && (!semaQualifierNamesProjectSource(a, root) || a.opaqueDeps[normalizeName(root)]) {
		return false
	}
	// The project's own or a loaded sub-project's namespace names project
	// source; only a type that source declares resolves through it.
	if semaQualifierNamesProjectSource(a, root) {
		if members, known := model.lookupName(localName); known && !members.platform && !members.dependency && semaSourceMemberMatchesQualifier(a, model, currentType, root, members) {
			return false
		}
		// A loaded sub-project namespace that is not the project's own can be a
		// vendored copy of a package: a nested miss under an outer it holds
		// cannot prove the nested type absent (design 1.2, 2.7).
		if !strings.EqualFold(a.namespace, root) {
			if end := strings.LastIndexByte(localName, '.'); end > 0 {
				if outer, known := model.lookupName(localName[:end]); known && !outer.platform && !outer.dependency {
					return false
				}
			}
		}
		return true
	}
	if members, known := model.lookupName(root); known && members.dependency {
		return false
	}
	// Inner types inherited into an unqualified scope cannot be named
	// through the subclass as though declared there.
	if end := strings.LastIndexByte(spelling, '.'); localDeclaration && end >= 0 {
		owner, name := spelling[:end], spelling[end+1:]
		if members, known := model.lookupName(owner); known && semaSourceTypeInCallingScope(model, currentType, members) {
			if inherited := resolveNestedTypeNameFromSuperclasses(model, owner, name); inherited != "" {
				return true
			}
		}
	}
	if _, knownRoot := a.known[a.canonicalName(root)]; knownRoot {
		return false
	}
	// FormulaEval's platform catalog is partial; a miss proves nothing.
	if semaFormulaEvalQualifiedType(spelling) {
		return false
	}
	// R201/C055/N010/N011 and namespace_external_positions: a qualified type
	// under a namespace that is neither project source, a declared
	// dependency, nor platform is invalid.
	return semaUnknownExternalType(model, resolveNestedTypeReference(model, currentType, spelling))
}

func (a *Analyzer) checkIRDMLContract(typ typesys.TypeSymbol, member typesys.MemberSymbol, inst ir.Instruction, scope irSemaScope, bodyOffset int, source string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	operands := []ir.Expr{inst.Expr}
	if strings.EqualFold(inst.Name, "merge") && inst.Expr.Kind == ir.ExprCall && len(inst.Expr.Args) >= 2 {
		operands = inst.Expr.Args[:2]
	}
	operandTypes := make([]string, len(operands))
	mergeIDDuplicates := false
	for i, operand := range operands {
		operandTypes[i] = a.inferIRExprType(operand, scope, model, typ.Name)
		// Dynamic query results are record lists in a DML operand context.
		// Keep the polymorphic marker for other uses, including singleton
		// assignments, and do not reinterpret a project type with that name.
		if strings.EqualFold(operandTypes[i], "Database.QueryResult") {
			if members, known := model.lookupName(operandTypes[i]); !known || members.platform {
				operandTypes[i] = "List<SObject>"
			}
		}
		if i == 1 && strings.EqualFold(inst.Name, "merge") && len(operandTypes) == 2 {
			mergeIDDuplicates = semaDMLMergeIDDuplicateTypesCompatible(operandTypes[0], operandTypes[1], model)
		}
		if strings.EqualFold(inst.Name, "insert") && operand.Kind == ir.ExprVariable && scope.hasRejectedSObject(operand.Name) {
			message := "DML requires SObject or SObject list type: " + operandTypes[i]
			item := irDMLContractDiagnostic(typ, member, inst, bodyOffset, source, message)
			item.NativeMessage = message
			item.HasNativeTokenRange = true
			return []diagnostic.Diagnostic{item}
		}
		unavailable := savedStandardObjectTypeUnavailable(typ, semaDMLObjectType(operandTypes[i]), model)
		// A direct scalar constructor already reports the unavailable type.
		if unavailable && strings.EqualFold(inst.Name, "insert") && operand.Kind == ir.ExprCall &&
			strings.HasPrefix(operand.Callee, "new:") &&
			savedStandardObjectTypeUnavailable(typ, operandTypes[i], model) {
			return nil
		}
		if unavailable && i == 0 && strings.EqualFold(inst.Name, "merge") {
			message := "Merge requires a concrete SObject type: " + operandTypes[i]
			return []diagnostic.Diagnostic{irDMLContractDiagnostic(typ, member, inst, bodyOffset, source, message)}
		}
		if operandTypes[i] == "" && !scope.anonymous && savedApexType(typ) {
			// The operand has an error of its own (FmExpr).
			continue
		}
		if unavailable || (!semaDMLTargetType(operandTypes[i], model) && !(i == 1 && mergeIDDuplicates)) {
			return []diagnostic.Diagnostic{irDMLContractDiagnostic(typ, member, inst, bodyOffset, source, "DML requires SObject or SObject list type: "+operandTypes[i])}
		}
		if strings.EqualFold(inst.Name, "insert") {
			// The anonymous insert capture includes nested blocks in the top-level body.
			if scope.anonymous && !model.anonymousLocalMethod && (apexversion.Range{Since: 50, Until: 69}).Allows(typ.EffectiveAPIVersion) &&
				inst.DMLMode == ir.DMLModeDefault && operand.Kind == ir.ExprCall &&
				strings.EqualFold(operand.Callee, "new:BatchApexErrorEvent") && len(operand.Args) == 0 && len(operand.NamedArgs) == 0 &&
				!semaProjectTypeShadowsPlatform(model, "BatchApexErrorEvent") && semaDMLRecordType(operandTypes[i], model) {
				message := "DML operation Insert not allowed on BatchApexErrorEvent"
				d := irDMLContractDiagnostic(typ, member, inst, bodyOffset, source, message)
				d.NativeMessage = message
				return []diagnostic.Diagnostic{d}
			}
			if message := semaStaticInsertDenial(typ.EffectiveAPIVersion, operandTypes[i], model); message != "" {
				d := irDMLContractDiagnostic(typ, member, inst, bodyOffset, source, message)
				d.NativeMessage = message
				return []diagnostic.Diagnostic{d}
			}
		}
		if semaOutboundTemplateViewOperand(operandTypes[i], model) {
			message := semaOutboundTemplateViewDMLMessage(inst.Name)
			d := irDMLContractDiagnostic(typ, member, inst, bodyOffset, source, message)
			d.NativeMessage = message
			return []diagnostic.Diagnostic{d}
		}
		if !strings.EqualFold(inst.Name, "merge") && semaBusinessHoursOperand(operandTypes[i], model) {
			operation := strings.ToUpper(inst.Name[:1]) + strings.ToLower(inst.Name[1:])
			message := "DML operation " + operation + " not allowed on " + operandTypes[i]
			d := irDMLContractDiagnostic(typ, member, inst, bodyOffset, source, message)
			d.NativeMessage = message
			return []diagnostic.Diagnostic{d}
		}
		if strings.EqualFold(inst.Name, "update") && strings.EqualFold(operandTypes[i], "PermissionSetAssignment") &&
			apexversion.Before(typ.EffectiveAPIVersion, 52) && !semaProjectTypeShadowsPlatform(model, operandTypes[i]) {
			message := "DML operation Update not allowed on PermissionSetAssignment"
			d := irDMLContractDiagnostic(typ, member, inst, bodyOffset, source, message)
			d.NativeMessage = message
			d.HasNativeTokenRange = true
			return []diagnostic.Diagnostic{d}
		}
		// A custom object's feed rows can be deleted but not updated.
		if strings.EqualFold(inst.Name, "update") && semaGeneratedFeedType(semaDMLObjectType(operandTypes[i]), model) {
			message := "DML operation Update not allowed on " + operandTypes[i]
			d := irDMLContractDiagnostic(typ, member, inst, bodyOffset, source, message)
			d.NativeMessage = message
			return []diagnostic.Diagnostic{d}
		}
		// Typed events and generated history tables cannot be updated or
		// deleted. Generic SObject operands retain runtime validation.
		if semaPlatformEventType(semaDMLObjectType(operandTypes[i]), model) || semaGeneratedHistoryType(semaDMLObjectType(operandTypes[i]), model) {
			operation := ""
			switch strings.ToLower(inst.Name) {
			case "update":
				operation = "Update"
			case "delete":
				operation = "Delete"
			}
			if operation != "" {
				message := "DML operation " + operation + " not allowed on " + operandTypes[i]
				d := irDMLContractDiagnostic(typ, member, inst, bodyOffset, source, message)
				d.NativeMessage = message
				return []diagnostic.Diagnostic{d}
			}
		}
	}
	if a.anonymousCommunityCaseDeleteDenied && len(operandTypes) == 1 && strings.EqualFold(inst.Name, "delete") &&
		(inst.DMLMode == ir.DMLModeUser || inst.DMLMode == ir.DMLModeSystem) && strings.EqualFold(semaDMLObjectType(operandTypes[0]), "Case") &&
		inst.Expr.Kind == ir.ExprCall && inst.Expr.Callee == "get" && inst.Expr.Operator == "[]" && inst.Expr.Left != nil &&
		inst.Expr.Left.Kind == ir.ExprVariable && len(inst.Expr.Args) == 1 {
		message := "DML operation Delete not allowed on Case"
		d := irDMLContractDiagnostic(typ, member, inst, bodyOffset, source, message)
		d.NativeMessage = message
		return []diagnostic.Diagnostic{d}
	}
	if len(operandTypes) > 0 {
		if message := fieldKeyTypedUserUpsert(inst.Name, operandTypes[0], model); message != "" {
			d := irDMLContractDiagnostic(typ, member, inst, bodyOffset, source, message)
			d.NativeMessage = message
			return []diagnostic.Diagnostic{d}
		}
	}
	if strings.EqualFold(inst.Name, "merge") && len(operandTypes) > 0 {
		objectType := semaDMLObjectType(operandTypes[0])
		switch normalizeName(objectType) {
		case "account", "contact", "lead", "sobject":
		case "knowledge__kav": // compiles; the merge fails when it runs. NATIVE knowledge_access_by_user/org.tsv istest N1K7SMerge 50.0-68.0
		default:
			return []diagnostic.Diagnostic{irDMLContractDiagnostic(typ, member, inst, bodyOffset, source, "Specified type "+objectType+" cannot be merged")}
		}
	}
	if strings.EqualFold(inst.Name, "merge") && len(operandTypes) == 2 && !semaDMLMergeTypesCompatible(operandTypes[0], operandTypes[1], model) {
		return []diagnostic.Diagnostic{irDMLContractDiagnostic(typ, member, inst, bodyOffset, source, "merge requires master and duplicate operands of the same SObject type")}
	}
	if strings.EqualFold(inst.Name, "upsert") && inst.Field != "" && !a.semaUpsertSelectorAllowed(operandTypes[0], inst.Field) {
		field := inst.Field
		if _, name, qualified := strings.Cut(field, "."); qualified {
			field = name
		}
		return []diagnostic.Diagnostic{irDMLContractDiagnostic(typ, member, inst, bodyOffset, source, "Invalid field for upsert, must be an External Id custom or standard indexed field: "+field)}
	}
	return nil
}

func (a *Analyzer) semaUpsertSelectorAllowed(operandType, selector string) bool {
	objectName := semaDMLObjectType(operandType)
	selectorObject, fieldName, qualified := strings.Cut(strings.TrimSpace(selector), ".")
	if objectName == "" {
		return false
	}
	if !qualified {
		fieldName = selectorObject
	} else if !semaProjectReferencedSchemaAPINamesMatch(a.namespace, selectorObject, objectName) {
		return false
	}
	if qualified {
		if qualifier, name, found := strings.Cut(fieldName, "."); found && strings.EqualFold(qualifier, "Fields") {
			fieldName = name
		}
	}
	fieldName = strings.TrimSpace(fieldName)
	if fieldName == "" {
		return false
	}
	// The identity selector uses ordinary upsert semantics, including on
	// custom settings whose source metadata does not declare the Id field.
	if strings.EqualFold(fieldName, "Id") {
		return true
	}
	fieldSchemaFound := false
	objectSchemaFound := false
	for _, object := range a.queryDeclaredObjects {
		// Activity owns the custom fields shared by Task and Event, including
		// their explicitly declared external-ID capability.
		activityField := (strings.EqualFold(objectName, "Task") || strings.EqualFold(objectName, "Event")) &&
			strings.EqualFold(object.Name, "Activity") && semaHasAPISuffixFold(fieldName, "__c")
		if !activityField && !semaProjectReferencedSchemaAPINamesMatch(a.namespace, object.Name, objectName) {
			continue
		}
		objectSchemaFound = objectSchemaFound || len(object.Fields) > 0
		if (strings.EqualFold(fieldName, "Name") || strings.EqualFold(fieldName, "Id")) && schema.FieldKeyTextNameLookup(object) {
			return true
		}
		for _, field := range object.Fields {
			if semaProjectReferencedSchemaAPINamesMatch(a.namespace, field.Name, fieldName) {
				fieldSchemaFound = true
				if field.ExternalID || field.IDLookup {
					return true
				}
			}
		}
	}
	if provider := semaStandardSObjectFieldProviderFor(objectName); provider != nil && provider.hasFields() {
		objectSchemaFound = true
		field, ok := provider.lookup(fieldName)
		if ok {
			fieldSchemaFound = true
			if field.ExternalID || field.IDLookup {
				return true
			}
		}
	}
	if fieldSchemaFound || objectSchemaFound {
		return false
	}
	// Do not infer a selector capability from a field name. An unavailable
	// describe source remains unknown rather than a synthetic rejection.
	return true
}

func semaDMLObjectType(typeName string) string {
	if base, args := semaGenericBaseAndArgs(typeName); (strings.EqualFold(base, "List") || strings.EqualFold(base, "Set")) && len(args) == 1 {
		return strings.TrimSpace(args[0])
	}
	return strings.TrimSpace(typeName)
}

func semaDMLTargetType(typeName string, model *semaTypeMemberView) bool {
	typeName = strings.TrimSpace(typeName)
	if semaDMLRecordType(typeName, model) {
		return true
	}
	base, args := semaGenericBaseAndArgs(typeName)
	return (strings.EqualFold(base, "List") || strings.EqualFold(base, "Set")) && len(args) == 1 && semaDMLRecordType(args[0], model)
}

func semaDMLMergeTypesCompatible(left, right string, model *semaTypeMemberView) bool {
	if !semaDMLRecordType(left, model) {
		return false
	}
	if semaDMLMergeIDDuplicateTypesCompatible(left, right, model) {
		return true
	}
	rightObject := right
	if !semaDMLRecordType(right, model) {
		base, args := semaGenericBaseAndArgs(right)
		if !strings.EqualFold(base, "List") || len(args) != 1 || !semaDMLRecordType(args[0], model) {
			return false
		}
		rightObject = args[0]
	}
	return strings.EqualFold(normalizeName(left), normalizeName(rightObject))
}

func semaDMLMergeIDDuplicateTypesCompatible(master, duplicates string, model *semaTypeMemberView) bool {
	if !semaDMLConcreteRecordType(master, model) {
		return false
	}
	base, args := semaGenericBaseAndArgs(duplicates)
	return strings.EqualFold(base, "List") && len(args) == 1 && strings.EqualFold(strings.TrimSpace(args[0]), "Id")
}

func semaDMLConcreteRecordType(typeName string, model *semaTypeMemberView) bool {
	typeName = strings.TrimSpace(typeName)
	if schemaName, ok := semaSchemaQualifiedTypeName(typeName); ok {
		typeName = schemaName
	}
	return !strings.EqualFold(typeName, "SObject") && semaDMLRecordType(typeName, model)
}

func semaDMLRecordType(typeName string, model *semaTypeMemberView) bool {
	typeName = strings.TrimSpace(typeName)
	if schemaName, ok := semaSchemaQualifiedTypeName(typeName); ok {
		typeName = schemaName
	}
	return !strings.EqualFold(typeName, "AggregateResult") && isSemaSObjectLike(typeName, model)
}

func irDMLContractDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, inst ir.Instruction, bodyOffset int, source, message string) diagnostic.Diagnostic {
	start := bodyOffset + inst.Pos
	return semaDMLDiagnostic(typ, message, start, start+max(1, len(inst.Name)), source)
}

func irSwitchTypeCase(expr ir.Expr) (string, string, bool) {
	if expr.Kind != ir.ExprVariable || !strings.HasPrefix(expr.Name, "__typecase:") {
		return "", "", false
	}
	rest := strings.TrimPrefix(expr.Name, "__typecase:")
	typeName, binding, ok := strings.Cut(rest, ":")
	return typeName, binding, ok && typeName != "" && binding != ""
}

func irInstructionsTerminate(instructions []ir.Instruction) bool {
	for _, inst := range instructions {
		if irInstructionTerminates(inst) {
			return true
		}
	}
	return false
}

func irInstructionTerminates(inst ir.Instruction) bool {
	switch inst.Op {
	case ir.OpReturn, ir.OpThrow:
		return true
	case ir.OpBlock, ir.OpDeclGroup:
		return irInstructionsTerminate(inst.Then)
	case ir.OpIf:
		return len(inst.Then) > 0 && len(inst.Else) > 0 && irInstructionsTerminate(inst.Then) && irInstructionsTerminate(inst.Else)
	case ir.OpTry:
		// The try and catch blocks decide; a return or throw in finally does not
		// count. NATIVE unreachable_statement/deploy.tsv HnM00, HnM02, HnM12.
		if !irInstructionsTerminate(inst.Then) {
			return false
		}
		clauses := catchClauses(inst)
		for _, catchClause := range clauses {
			if !irInstructionsTerminate(catchClause.Body) {
				return false
			}
		}
		return true
	case ir.OpSwitch:
		hasElse := false
		if len(inst.Cases) == 0 {
			return false
		}
		for _, switchCase := range inst.Cases {
			if switchCase.Else {
				hasElse = true
			}
			if !irInstructionsTerminate(switchCase.Body) {
				return false
			}
		}
		return hasElse
	default:
		return false
	}
}

func irRedeclareDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, name string, pos, bodyOffset int, source string) diagnostic.Diagnostic {
	start := bodyOffset + pos
	end := start + len(name)
	if end > len(source) {
		end = len(source)
	}
	return diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     "GLADESEMA014",
		Message:  fmt.Sprintf("%s %q redeclares local variable %q in the same scope", member.Kind, member.Name, name),
		File:     typ.File,
		Range:    semaRange(source, start, end),
	}
}

func catchClauses(inst ir.Instruction) []ir.CatchClause {
	if len(inst.Catches) > 0 {
		return inst.Catches
	}
	if len(inst.Catch) == 0 {
		return nil
	}
	return []ir.CatchClause{{Types: catchTypes(inst), Name: inst.Name, Body: inst.Catch, Pos: inst.Pos}}
}

func catchTypes(inst ir.Instruction) []string {
	if len(inst.CatchTypes) > 0 {
		return inst.CatchTypes
	}
	if inst.Type == "" {
		return nil
	}
	return []string{inst.Type}
}

func (a *Analyzer) checkIRExprVariables(typ typesys.TypeSymbol, member typesys.MemberSymbol, expr ir.Expr, scope *irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView, constructability map[string]typesys.TypeSymbol) (diagnostics []diagnostic.Diagnostic) {
	if expr.Kind == "" {
		return nil
	}
	firstOperandDiagnostic := 0
	preserveHiddenFieldPosition := false
	// The caret of a missing member is the same in a method declared in anonymous
	// Apex (anonymous_absent_field_position/positions.tsv cl, clw).
	operand := ""
	operandPos := 0
	switch {
	case expr.Kind == ir.ExprVariable && strings.ContainsRune(expr.Name, '.'):
		operand = expr.Name
		operandPos = int(expr.NamePos)
	case expr.Kind == ir.ExprCall && expr.Left != nil:
		prefix, field, _ := strings.Cut(expr.Callee, ":")
		switch prefix {
		case "__field", "__safe_field", "__assignField":
			operand = field
			operandPos = expr.FieldPos
		}
	}
	if operand != "" && operandPos >= pos {
		defer func() {
			if preserveHiddenFieldPosition {
				return
			}
			for i := firstOperandDiagnostic; i < len(diagnostics); i++ {
				semaMissingMemberNativeCaret(&diagnostics[i], source, operand, bodyOffset+operandPos)
			}
		}()
	}
	if diag, rejected := semaVisualforceSeverityDiagnostic(typ, expr, *scope, model, bodyOffset+pos, source); rejected {
		return []diagnostic.Diagnostic{diag}
	}
	if diag, rejected := a.irStandardControllerRecordMemberDiagnostic(typ, expr, *scope, model, bodyOffset+pos, source); rejected {
		return []diagnostic.Diagnostic{diag}
	}
	if diag, rejected := a.dependencyGateMissingSObjectTypeDiagnostic(typ, member, expr, *scope, model, bodyOffset+pos, bodyOffset, source); rejected {
		return []diagnostic.Diagnostic{diag}
	}
	if d, hidden := a.hiddenVariableReference(typ, member, expr, *scope, pos, bodyOffset, source, model); hidden {
		diagnostics = append(diagnostics, d)
		for _, arg := range expr.Args {
			diagnostics = append(diagnostics, a.checkIRExprVariables(typ, member, arg, scope, pos, bodyOffset, source, model, constructability)...)
		}
		return diagnostics
	}
	switch expr.Kind {
	case ir.ExprVariable:
		if semaExprAtSwitchWhenLabel(source, bodyOffset+pos, expr.Name) {
			return nil
		}
		if model.triggerScope(typ.Name) {
			if d, hidden := triggerPropertyRead(typ, member, expr.Name, *scope, model, bodyOffset+max(pos, int(expr.NamePos)), source); hidden {
				return []diagnostic.Diagnostic{d}
			}
		}
		if d, rejected := a.variableOverTypeBeforeUse(typ, member, expr.Name, *scope, bodyOffset+max(pos, int(expr.NamePos)), source, model); rejected {
			return []diagnostic.Diagnostic{d}
		}
		if d, rejected := semaForwardReference(typ, member, expr.Name, *scope, model, bodyOffset+max(pos, int(expr.NamePos)), source); rejected {
			return []diagnostic.Diagnostic{d}
		}
		if path, field := a.missingCustomFieldToken(expr.Name, *scope, model, typ.Name); field != "" {
			return []diagnostic.Diagnostic{semaObjectUnknownFieldDiagnostic(typ, member, field, path, bodyOffset+pos, source)}
		}
		if message := a.securityAccessFieldMessage(expr.Name, *scope, model); message != "" {
			return []diagnostic.Diagnostic{semaDMLDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Name)), source)}
		}
		if message, rejected := semaChangeEventHeaderPathField(expr.Name, *scope, model); rejected {
			return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Name)), source)}
		}
		if hidden, rejected := semaObjectPermissionsHiddenFieldPath(typ.EffectiveAPIVersion, expr.Name, false, *scope, model); rejected {
			return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, "Variable does not exist: "+hidden, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Name)), source)}
		}
		if field := a.savedStandardTokenAbsent(typ, expr.Name, *scope, model); field != "" {
			return []diagnostic.Diagnostic{semaObjectUnknownFieldDiagnostic(typ, member, field, expr.Name, bodyOffset+pos, source)}
		}
		fieldReceiver := expr.Name
		fieldPath := expr.Name
		fieldMember := ""
		instanceField := false
		if semaHasLowerSuffix(expr.Name, ".class") {
			typeName := expr.Name[:len(expr.Name)-len(".class")]
			if scope.anonymous && unboundQualifiedSourceLiteral(a, model, typeName) {
				start, end, found := semaIRNameSpan(source, bodyOffset+pos, typeName)
				message := "Invalid type: " + typeName
				return []diagnostic.Diagnostic{{
					Severity: diagnostic.Error, Code: "GLADESEMA006", Message: message, NativeMessage: message,
					File: typ.File, Range: semaRange(source, start, end), HasNativeTokenRange: found,
				}}
			}
			if semaCrossNamespaceSourceMismatch(a, model, typ.Name, typeName) {
				message := "Invalid type: " + typeName
				return []diagnostic.Diagnostic{{Severity: diagnostic.Error, Code: "GLADESEMA006", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, bodyOffset+pos, bodyOffset+pos+len(expr.Name))}}
			}
			if d, hidden := a.hiddenPlatformReference(typ, typeName, max(pos, int(expr.NamePos)), bodyOffset, source, model); hidden && !uncapturedPlatformLiteral(typ, member, typeName, model) {
				return []diagnostic.Diagnostic{d}
			}
			if hidden := semaHTTPReferencedInvisibleType(expr.Name, model); hidden != "" {
				return []diagnostic.Diagnostic{semaHTTPDiagnostic(typ, "Type is not visible: "+hidden, bodyOffset+pos, bodyOffset+pos+len(expr.Name), source)}
			}
		}
		if dot := strings.LastIndexByte(fieldReceiver, '.'); dot > 0 {
			fieldMember = fieldReceiver[dot+1:]
			fieldReceiver = fieldReceiver[:dot]
			if receiverType, ok := scope.lookup(fieldReceiver); ok {
				instanceField = true
				fieldPath = receiverType + expr.Name[dot:]
				fieldReceiver = receiverType
				fieldName := expr.Name[dot+1:]
				if d, rejected := semaPaymentPropertyNotAdded(typ, receiverType, fieldName, expr, *scope, bodyOffset, source, model); rejected {
					return []diagnostic.Diagnostic{d}
				}
				if savedMetadataStampFieldUnavailable(typ, receiverType, fieldName, model) {
					start := bodyOffset + expr.Pos
					return []diagnostic.Diagnostic{metadataStampFieldDiagnostic(typ, fieldName, start, source)}
				}
				if a.capturedCustomFieldUnavailable(receiverType, fieldName, scope.anonymous, model) {
					return []diagnostic.Diagnostic{semaHTTPDiagnostic(typ, "Variable does not exist: "+fieldName, bodyOffset+pos, bodyOffset+pos+len(expr.Name), source)}
				}
				visible, captured := sourceFieldVersion(typ, receiverType, fieldName)
				versionHidden := captured && !visible || savedFlowInterviewStatusUnavailable(typ, receiverType, fieldName, model) ||
					savedWebStoreCartOptionUnavailable(typ, receiverType, fieldName, model, false)
				namedHidden := scope.anonymous && storage.StandardFeatureNamedOnlyField(receiverType, fieldName)
				if (versionHidden || namedHidden) && !semaProjectTypeShadowsPlatform(model, receiverType) && !a.explicitFeatureFieldDeclared(receiverType, fieldName) {
					item := semaHTTPDiagnostic(typ, "Variable does not exist: "+fieldName, bodyOffset+pos, bodyOffset+pos+len(expr.Name), source)
					// Anonymous Apex marks the field of a record that its API lacks, as it
					// marks any other missing field
					// (plain_developer_absent_permission_fields/positions.tsv), and in a method
					// declared there too (anonymous_absent_field_position/positions.tsv).
					capturedCaret := capturedAuthProviderFieldCaret(typ, receiverType, fieldName, model) || versionHidden && scope.anonymous
					preserveHiddenFieldPosition = !capturedCaret
					if versionHidden && (!scope.anonymous || capturedCaret) {
						item.NativeMessage = item.Message
						fieldPos := pos
						if capturedCaret {
							fieldPos = max(pos, int(expr.NamePos))
						}
						if _, end, ok := semaIRNameSpan(source, bodyOffset+fieldPos, expr.Name); ok {
							setSavedHiddenFieldRange(&item, source, receiverType, fieldName, end)
						}
					}
					if versionHidden && historicalApexFieldAPI(typ.EffectiveAPIVersion) {
						item.Code = historicalApexFieldDiagnostic
					}
					return []diagnostic.Diagnostic{item}
				}
			}
		}
		if strings.EqualFold(fieldPath, "Schema.SObjectType.ObjectPermissions.fields.PermissionsViewAllFields") &&
			objectPermissionsFieldHidden(typ.EffectiveAPIVersion, "ObjectPermissions", "PermissionsViewAllFields", scope.anonymous) &&
			!semaProjectTypeShadowsPlatform(model, "Schema") {
			message := "Variable does not exist: PermissionsViewAllFields"
			return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Name)), source)}
		}
		if dot := strings.LastIndexByte(fieldPath, '.'); dot > 0 &&
			objectPermissionsFieldHidden(typ.EffectiveAPIVersion, fieldPath[:dot], fieldPath[dot+1:], scope.anonymous) &&
			!semaProjectTypeShadowsPlatform(model, fieldReceiver) {
			message := "Variable does not exist: " + fieldPath[dot+1:]
			return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Name)), source)}
		}
		if message := semaAsyncFieldMessage(fieldPath); message != "" && !semaProjectTypeShadowsPlatform(model, fieldReceiver) {
			return []diagnostic.Diagnostic{semaAsyncDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Name)), source)}
		}
		rng, connectAPIHidden := semaConnectAPIUnavailableFieldRange(typ.EffectiveAPIVersion, fieldReceiver, fieldMember, model)
		if (connectAPIHidden || semaAPI67RejectedPlatformField(fieldPath) || semaPlatformFieldPathUnavailable(typ.EffectiveAPIVersion, fieldPath)) && !semaProjectTypeShadowsPlatform(model, fieldReceiver) {
			if field := semaHTTPFieldName(fieldPath, false); field != "" {
				d := semaHTTPDiagnostic(typ, "Variable is not visible: "+field, bodyOffset+pos, bodyOffset+pos+len(expr.Name), source)
				return []diagnostic.Diagnostic{atExpressionToken(typ, d, source, bodyOffset, expr.Pos)}
			}
			item := unsupportedLocalFeatureDiagnostic(typ, member, expr.Name, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Name)), source)
			// capi2_assigned_outputs/org.tsv captures .type on outputs in saved tests.
			if connectAPIHidden && instanceField && member.IsTest && strings.EqualFold(fieldMember, "type") &&
				apexversion.AtLeast(typ.RequestedAPIVersion, apexversion.MinSourceMajor) && apexversion.Before(typ.EffectiveAPIVersion, rng.Since) &&
				typesys.ConnectAPIOutputType(fieldReceiver) {
				item.NativeMessage = fmt.Sprintf("Property not added until version %d.0: type", rng.Since)
			}
			return []diagnostic.Diagnostic{item}
		}
		if (a.declaredDescribeObjects != nil || scope.anonymous) && expr.Pos > 0 {
			if object, missing := a.missingCustomObjectDescribe(expr.Name, typ.Name, typ.Namespace, *scope, model); missing {
				message := "Variable does not exist: " + object
				token := bodyOffset + expr.Pos
				return []diagnostic.Diagnostic{{
					Severity: diagnostic.Error, Code: "GLADESEMA013", File: typ.File,
					Message: message, NativeMessage: message, HasNativeTokenRange: true,
					SchemaObject: object,
					Range:        semaRange(source, token, token+len(object)),
				}}
			}
		}
		if diag, ok := a.irVariableDiagnostic(typ, member, expr.Name, *scope, model, bodyOffset+pos, bodyOffset+max(pos, int(expr.NamePos)), source, true); ok {
			if types, inherited := a.typeBehindInheritedStatic(typ, member, expr.Name, false, *scope, model); inherited {
				if _, refused := a.irVariableDiagnostic(typ, member, expr.Name, types, model, bodyOffset+pos, bodyOffset+max(pos, int(expr.NamePos)), source, true); !refused {
					return diagnostics
				}
			}
			diagnostics = append(diagnostics, diag)
		} else if d, rejected := a.variableOverType(typ, member, expr.Name, "", nil, *scope, bodyOffset+max(pos, int(expr.NamePos)), source, model); rejected {
			diagnostics = append(diagnostics, d)
		} else if receiver, missing := a.qualifiedStaticFieldReceiverMiss(expr.Name, *scope, model, typ.Name); missing {
			message := "Variable does not exist: " + receiver
			diagnostics = append(diagnostics, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA013", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Name)))})
		} else if !a.irVariableKnown(expr.Name, *scope, model, typ.Name) && (scope.anonymous || !strings.Contains(expr.Name, ".") || !isLikelyTypeReference(expr.Name)) {
			message := fmt.Sprintf("%s %q reads unknown variable %q", member.Kind, member.Name, expr.Name)
			if scope.anonymous {
				message = "Variable does not exist: " + expr.Name
			}
			item := diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "GLADESEMA013",
				Message:  message,
				File:     typ.File,
				Range:    semaRange(source, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Name))),
			}
			if !scope.anonymous && !strings.Contains(expr.Name, ".") {
				if start, end, found := semaIRNameSpan(source, bodyOffset+pos, expr.Name); found {
					item.NativeMessage = "Variable does not exist: " + expr.Name
					setSavedNameRange(&item, source, start, end)
				}
			}
			diagnostics = append(diagnostics, item)
		}
	case ir.ExprCall:
		if literal, ok := strings.CutPrefix(expr.Callee, "newlit:"); ok {
			if message, hidden := a.hiddenLiteralElement(model, typ, literal); hidden {
				start := bodyOffset + max(pos, expr.Pos)
				return []diagnostic.Diagnostic{nestedTypeVisibilityDiagnostic(typ, message, semaRange(source, start, start+len("new")))}
			}
		}
		if expr.Left != nil && expr.Left.Kind == ir.ExprVariable {
			if d, hidden := a.hiddenVariableReference(typ, member, *expr.Left, *scope, pos, bodyOffset, source, model); hidden {
				diagnostics = append(diagnostics, d)
				for _, arg := range expr.Args {
					diagnostics = append(diagnostics, a.checkIRExprVariables(typ, member, arg, scope, pos, bodyOffset, source, model, constructability)...)
				}
				return diagnostics
			}
		}
		// L[0], L?.size() and (L).size() read L like any other name. L.size()
		// keeps its receiver in the callee, and Salesforce accepts that one.
		if expr.Left != nil && expr.Left.Kind == ir.ExprVariable {
			if d, rejected := semaForwardReference(typ, member, expr.Left.Name, *scope, model, bodyOffset+max(pos, int(expr.Left.NamePos)), source); rejected {
				return []diagnostic.Diagnostic{d}
			}
			if d, rejected := a.variableOverType(typ, member, expr.Left.Name, "", nil, *scope, bodyOffset+max(pos, int(expr.Left.NamePos)), source, model); rejected {
				return []diagnostic.Diagnostic{d}
			}
		}
		if semaIRIncrementCall(expr) && expr.Left != nil {
			if increment, covered := a.checkIRNestedIncrement(typ, member, expr, scope, pos, bodyOffset, source, model); covered {
				return append(increment, a.checkIRIncrementOperand(typ, member, *expr.Left, scope, pos, bodyOffset, source, model, constructability)...)
			}
		}
		if item, rejected := a.queryBindMapVariableDiagnostic(typ, expr, *scope, model, bodyOffset+pos, source); rejected {
			return []diagnostic.Diagnostic{item}
		}
		if expr.Left == nil && expr.Callee != "" && !strings.HasPrefix(expr.Callee, "new:") {
			if dot := strings.LastIndexByte(expr.Callee, '.'); dot > 0 {
				method := expr.Callee[dot+1:]
				if d, rejected := a.variableOverType(typ, member, expr.Callee[:dot], method, expr.Args, *scope, bodyOffset+max(pos, int(expr.NamePos)), source, model); rejected {
					return []diagnostic.Diagnostic{d}
				}
				if len(expr.Args) == 0 && (strings.EqualFold(method, "getDescribe") || strings.EqualFold(method, "newSObject")) {
					if item, rejected := savedSObjectTokenDiagnostic(typ, member, expr.Callee[:dot], *scope, model, bodyOffset+int(expr.NamePos), source, true); rejected {
						return []diagnostic.Diagnostic{item}
					}
				}
				receiver := expr.Callee[:dot]
				if path, field := a.missingCustomFieldReceiver(receiver, *scope, model, typ.Name); field != "" {
					return []diagnostic.Diagnostic{semaObjectUnknownFieldDiagnostic(typ, member, field, path, bodyOffset+pos, source)}
				}
				if hidden, rejected := semaObjectPermissionsHiddenFieldPath(typ.EffectiveAPIVersion, receiver, true, *scope, model); rejected {
					item := typeContractNativeDiagnostic(typ, "Variable does not exist: "+hidden, bodyOffset+pos, bodyOffset+pos+max(1, dot), source)
					if call := bodyOffset + expr.Pos; !model.anonymousLocalMethod && bodyOffset+pos <= call && call <= len(source) {
						semaMissingMemberNativeCaret(&item, source[:call], receiver, bodyOffset+pos)
					}
					return []diagnostic.Diagnostic{item}
				}
			}
		}
		if expr.Left != nil {
			diagnostics = append(diagnostics, a.checkIRHTTPReceiverCalls(typ, member, *expr.Left, *scope, pos, bodyOffset, source, model, constructability)...)
		}
		// A fluent call still has to validate the constructor
		// and calls in its receiver; inferring their return type is not enough.
		if expr.Left != nil && expr.Left.Kind == ir.ExprCall {
			receiverModel := model
			if isSavedPaginationMethod(member, model) && apexversion.Before(typ.EffectiveAPIVersion, 62) && strings.EqualFold(expr.Callee, "getNumRecords") && len(expr.Args) == 0 {
				child := *model
				child.cursorCountReceiver = true
				receiverModel = &child
			}
			diagnostics = append(diagnostics, a.checkIRExprVariables(typ, member, *expr.Left, scope, pos, bodyOffset, source, receiverModel, constructability)...)
		}
		if lastDot := strings.LastIndex(expr.Callee, "."); lastDot > 0 && lastDot < len(expr.Callee)-1 {
			typeName := expr.Callee[:lastDot]
			memberName := expr.Callee[lastDot+1:]
			if strings.EqualFold(typeName, "Search") && !scope.hasNonFieldBinding(typeName) && !strings.EqualFold(memberName, "query") && !strings.EqualFold(memberName, "find") && !strings.EqualFold(memberName, "suggest") {
				return []diagnostic.Diagnostic{unsupportedLocalFeatureDiagnostic(typ, member, expr.Callee+" local search/SOSL surface", bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)}
			}
		}
		constructorDiagnosticIndex := -1
		for _, arg := range expr.Args {
			if arg.Callee == semaPostIncrementOnly && strings.HasPrefix(expr.Callee, "newlit:") {
				base, args := semaGenericBaseAndArgs(strings.TrimPrefix(expr.Callee, "newlit:"))
				if strings.EqualFold(base, "List") && len(args) == 1 {
					arg = a.savedDecimalPostfixOperand(typ, arg, args[0], *scope, model)
				}
			}
			argDiagnostics := a.checkIRExprVariables(typ, member, arg, scope, pos, bodyOffset, source, model, constructability)
			if constructorDiagnosticIndex < 0 && strings.HasPrefix(arg.Callee, "new:") && len(arg.Args)+len(arg.NamedArgs) == 0 && len(argDiagnostics) == 1 &&
				argDiagnostics[0].Code == "GLADESEMA028" && argDiagnostics[0].HasNativeTokenRange {
				constructorDiagnosticIndex = len(diagnostics)
			}
			diagnostics = append(diagnostics, argDiagnostics...)
		}
		for _, arg := range expr.NamedArgs {
			diagnostics = append(diagnostics, a.checkIRExprVariables(typ, member, arg.Expr, scope, pos, bodyOffset, source, model, constructability)...)
		}
		callDiagnostics := a.checkIRCall(typ, member, expr, *scope, pos, bodyOffset, source, model, constructability)
		if receiver, _, qualified := splitSemaMethodPath(expr.Callee); qualified && expr.Left == nil && len(callDiagnostics) != 0 {
			if types, inherited := a.typeBehindInheritedStatic(typ, member, receiver, true, *scope, model); inherited && len(a.checkIRCall(typ, member, expr, types, pos, bodyOffset, source, model, constructability)) == 0 {
				callDiagnostics = nil
			}
		}
		for i := range callDiagnostics {
			if callDiagnostics[i].Code == "GLADESEMA011" && savedApexType(typ) && !scope.anonymous && callDiagnostics[i].NativePosition == nil {
				// NATIVE FmCtor testdata/conformance/unknown_methods/org.tsv:2-3060 deploy 50.0-68.0
				if start := bodyOffset + expr.Pos; start+3 <= len(source) && strings.EqualFold(source[start:start+3], "new") {
					position := semaPosition(source, start)
					callDiagnostics[i].NativePosition = &position
				}
			}
			if callDiagnostics[i].Code == "GLADESEMA023" || !scope.anonymous {
				method := strings.TrimPrefix(expr.Callee[strings.LastIndexByte(expr.Callee, '.')+1:], "__safe_call:")
				callDiagnostics[i].CallTokenEnd = semaCallTokenEnd(source, bodyOffset+expr.Pos, method)
			}
		}
		if model.methodErrors != nil && expr.Operator == "" && len(callDiagnostics) == 1 && (callDiagnostics[0].Code == "GLADESEMA008" || callDiagnostics[0].Code == "GLADESEMA009") {
			model.methodErrors[expr.Pos] = callDiagnostics[0].Range
		}
		if constructorDiagnosticIndex >= 0 && len(callDiagnostics) == 1 {
			receiver, _, qualified := splitSemaMethodPath(expr.Callee)
			if !qualified && expr.Left != nil && expr.Left.Kind == ir.ExprVariable {
				receiver = expr.Left.Name
			}
			if message := semaConnectAPIFeatureGateMessage(receiver, model); message != "" && callDiagnostics[0].Message == message {
				// capi2_feature_baseline/org.tsv reports the hidden receiver
				// before its argument's version-gated constructor.
				return slices.Insert(diagnostics, constructorDiagnosticIndex, callDiagnostics[0])
			}
		}
		firstOperandDiagnostic = len(diagnostics)
		diagnostics = append(diagnostics, callDiagnostics...)
		if len(diagnostics) == 0 {
			return a.hiddenCallDiagnostics(typ, expr, *scope, pos, bodyOffset, source, model)
		}
	case ir.ExprUnary:
		if expr.Left != nil {
			diagnostics = append(diagnostics, a.checkIRExprVariables(typ, member, *expr.Left, scope, pos, bodyOffset, source, model, constructability)...)
		}
	case ir.ExprBinary:
		if expr.Left != nil && expr.Right != nil {
			left := a.inferIRExprType(*expr.Left, *scope, model, typ.Name)
			right := a.inferIRExprType(*expr.Right, *scope, model, typ.Name)
			// NATIVE trigger-methods/compile.tsv:118-121,206-209. A call
			// returning void supplies no operand.
			if strings.EqualFold(left, "void") || strings.EqualFold(right, "void") {
				message := ""
				switch expr.Operator {
				case "instanceof":
					if strings.EqualFold(left, "void") {
						message = "Operation instanceof is not allowed on type: void"
					}
				case "+", "-", "*", "/":
					message = "Arithmetic expressions are not allowed on void types"
				}
				if message != "" {
					start := bodyOffset + int(expr.TokenPos)
					d := typeContractNativeDiagnostic(typ, message, start, start+1, source)
					d.HasNativeTokenRange = true
					diagnostics = append(diagnostics, d)
					break
				}
			}
			message := ""
			switch expr.Operator {
			case "instanceof":
				right = expr.Right.Name
				if strings.EqualFold(left, "AggregateResult") && strings.EqualFold(right, "SObject") && !semaProjectTypeShadowsPlatform(model, left) {
					// Retain the native text without the generic
					// source-contract prefix, in anonymous and named code.
					nativeMessage := "Operation instanceof is always true since an instance of AggregateResult is always an instance of SObject"
					diag := typeContractDiagnostic(typ, member, nativeMessage, bodyOffset+pos, bodyOffset+pos+1, source)
					diag.Message = nativeMessage
					diagnostics = append(diagnostics, diag)
				} else if strings.EqualFold(left, "Exception") && strings.EqualFold(right, "Exception") {
					// Preserve canonical R084's structured exception diagnostic.
					d := typeContractDiagnostic(typ, member, "instanceof is always true for the declared type "+left, bodyOffset+pos, bodyOffset+pos+1, source)
					d.NativeMessage = "Operation instanceof is always true since an instance of Exception is always an instance of Exception"
					diagnostics = append(diagnostics, d)
				} else if native := semaInstanceofAlwaysTrueMessage(left, right, model); native != "" {
					diagnostics = append(diagnostics, typeContractNativeDiagnostic(typ, native, bodyOffset+pos, bodyOffset+pos+1, source))
				}
			case "==", "!=":
				// Describe shorthand is a result, not the corresponding token
				// at both API endpoints.
				if shorthand := semaSchemaDescribeShorthandType(*expr.Left, *scope, model); shorthand != "" {
					left = shorthand
				}
				if shorthand := semaSchemaDescribeShorthandType(*expr.Right, *scope, model); shorthand != "" {
					right = shorthand
				}
				if mismatch := collectionComparisonError(left, right, model); mismatch != "" {
					diagnostics = append(diagnostics, typeContractNativeDiagnostic(typ, mismatch, bodyOffset+pos, bodyOffset+pos+1, source))
				}
				if semaSchemaDescribeTokenComparison(left, right) && !semaProjectTypeShadowsPlatform(model, left) && !semaProjectTypeShadowsPlatform(model, right) {
					message = "Comparison arguments must be compatible types: " + left + ", " + right
				}
			case "===", "!==":
				// Native R005/R006 accept Object/String in either order;
				// C005-C007 still reject homogeneous Strings at both APIs.
				mixedObjectString := expr.Operator == "===" && (strings.EqualFold(left, "Object") && strings.EqualFold(right, "String") ||
					strings.EqualFold(left, "String") && strings.EqualFold(right, "Object"))
				if expr.Operator == "===" && strings.EqualFold(left, "String") && strings.EqualFold(right, "String") {
					diagnostics = append(diagnostics, typeContractNativeDiagnostic(typ, "Exact equality operator only allowed for reference types: String", bodyOffset+pos, bodyOffset+pos+1, source))
				} else if !mixedObjectString && (ir.IsNumericType(left) || ir.IsNumericType(right) || strings.EqualFold(left, "Boolean") || strings.EqualFold(right, "Boolean") || strings.EqualFold(left, "String") || strings.EqualFold(right, "String")) {
					message = "exact equality is only allowed for reference types"
				}
			case "+", "-", "*", "/":
				if (left == "null" || right == "null") && left != "String" && right != "String" {
					message = "arithmetic expressions require numeric operands"
				}
				if expr.Operator == "+" && apexversion.Before(typ.EffectiveAPIVersion, 57) &&
					(a.semaIRRecordRecalcCall(*expr.Left, *scope, model, typ.Name) || a.semaIRRecordRecalcCall(*expr.Right, *scope, model, typ.Name)) {
					// NATIVE void SObject.recalculateFormulas() in concatenation below API 57
					// g2p_address/org.tsv:173 methods_anon 50.0
					diagnostics = append(diagnostics, typeContractNativeDiagnostic(typ, "Arithmetic expressions are not allowed on void types", bodyOffset+pos, bodyOffset+pos+1, source))
				}
			case "&", "|", "^":
				if left != "" && right != "" && !(ir.IsIntegralType(left) && ir.IsIntegralType(right)) && !(left == "Boolean" && right == "Boolean") {
					message = "bitwise operators require two integral or two Boolean operands"
				}
			}
			if message != "" {
				d := typeContractDiagnostic(typ, member, message, bodyOffset+pos, bodyOffset+pos+1, source)
				if (expr.Operator == "===" || expr.Operator == "!==") && left == "Integer" && right == "Integer" {
					d.NativeMessage = "Exact equality operator only allowed for reference types: Integer"
				}
				if (expr.Operator == "+" || expr.Operator == "-" || expr.Operator == "*" || expr.Operator == "/") && (left == "null" || right == "null") {
					d.NativeMessage = "Arithmetic expressions must use numeric arguments"
				}
				diagnostics = append(diagnostics, d)
			}
		}
		if expr.Left != nil {
			diagnostics = append(diagnostics, a.checkIRExprVariables(typ, member, *expr.Left, scope, pos, bodyOffset, source, model, constructability)...)
		}
		if expr.Right != nil && !strings.EqualFold(expr.Operator, "instanceof") {
			diagnostics = append(diagnostics, a.checkIRExprVariables(typ, member, *expr.Right, scope, pos, bodyOffset, source, model, constructability)...)
		}
		if expr.Right != nil && strings.EqualFold(expr.Operator, "instanceof") && len(diagnostics) == 0 {
			if message, hidden := a.nestedTypeVisibilityMessage(model, typ, expr.Right.Name); hidden {
				// nested_type_visibility/org.tsv W08, V035VisOut m_v10.
				start := bodyOffset + max(pos, expr.InstanceofOperandPos)
				return []diagnostic.Diagnostic{nestedTypeVisibilityDiagnostic(typ, message, semaRange(source, start, start+1))}
			}
		}
	case ir.ExprSOQL:
		if d, rejected := semaForwardReferenceInQuery(typ, member, expr.Value, *scope, model, bodyOffset+pos, source); rejected {
			return []diagnostic.Diagnostic{d}
		}
		diagnostics = a.hiddenQueryBindReferences(typ, member, expr, scope, pos, bodyOffset, source, model)
		if len(diagnostics) == 0 {
			if d, rejected := a.variableOverTypeInQuery(typ, member, expr, *scope, bodyOffset+max(pos, int(expr.TokenPos)), source, model); rejected {
				return []diagnostic.Diagnostic{d}
			}
		}
	}
	return diagnostics
}

func (a *Analyzer) explicitFeatureFieldDeclared(objectName, fieldName string) bool {
	for _, object := range a.queryDeclaredObjects {
		if !strings.EqualFold(object.Name, objectName) {
			continue
		}
		for _, field := range object.Fields {
			if field.File != "" && strings.EqualFold(field.Name, fieldName) {
				return true
			}
		}
	}
	return false
}

// The API 62 AuthProvider capture gives anonymous reads and writes the
// field token caret as well as the saved compile report.
func capturedAuthProviderFieldCaret(typ typesys.TypeSymbol, receiverType, field string, model *semaTypeMemberView) bool {
	return !model.anonymousLocalMethod && typ.EffectiveAPIVersion == "62.0" && isAuthProviderFlowDefaultField(receiverType, field)
}

// The Contact permission captures use the rejected field token for reads and
// writes and the new token for constructors in the anonymous body.
func capturedAnonymousWithheldContactField(typ typesys.TypeSymbol, object, field string, scope irSemaScope, model *semaTypeMemberView) bool {
	if !scope.anonymous || model.anonymousLocalMethod || !strings.EqualFold(object, "Contact") ||
		(typ.EffectiveAPIVersion != "62.0" && typ.EffectiveAPIVersion != "67.0") {
		return false
	}
	contact, _ := model.lookup("contact")
	return contact.sobject && contact.withheldFields[normalizeName(field)]
}

// Captured custom-field routes distinguish declared custom fields from
// missing ones on feature-isolated objects. Anonymous Apex rejects every
// captured custom field; named source accepts local declarations and rejects
// missing ones. Uncaptured custom fields keep the partial-schema behavior of
// an org the local project does not describe.
func (a *Analyzer) capturedCustomFieldUnavailable(objectName, fieldName string, anonymous bool, model *semaTypeMemberView) bool {
	if !semaHasLowerSuffix(fieldName, "__c") || semaProjectTypeShadowsPlatform(model, objectName) {
		return false
	}
	if members, _, ok := semaLookupTypeMembers(model, objectName); ok && !anonymous && !strings.Contains(fieldName, ".") && semaCustomFieldMissing(model, members, fieldName) {
		return true
	}
	// Package-qualified custom fields were not captured and can belong to an
	// unavailable dependency; retain their existing partial-schema handling.
	if strings.Contains(strings.TrimSuffix(strings.ToLower(fieldName), "__c"), "__") {
		return false
	}
	anonymousAccepted, _, captured := storage.StandardFeatureCustomFieldRoute(objectName, fieldName)
	if !captured {
		return false
	}
	if anonymous {
		return !anonymousAccepted
	}
	if a.explicitFeatureFieldDeclared(objectName, fieldName) {
		return false
	}
	_, found := semaResolveField(model, objectName, fieldName, make(map[string]bool))
	return !found
}

func semaSchemaDescribeShorthandType(expr ir.Expr, scope irSemaScope, model *semaTypeMemberView) string {
	if expr.Kind != ir.ExprVariable {
		return ""
	}
	parts := strings.Split(expr.Name, ".")
	if scope.hasNonFieldBinding(parts[0]) || semaProjectTypeShadowsPlatform(model, parts[0]) {
		return ""
	}
	if len(parts) > 0 && strings.EqualFold(parts[0], "Schema") {
		parts = parts[1:]
	}
	if len(parts) == 2 && strings.EqualFold(parts[0], "SObjectType") {
		return "Schema.DescribeSObjectResult"
	}
	if len(parts) == 4 && strings.EqualFold(parts[0], "SObjectType") && strings.EqualFold(parts[2], "fields") {
		return "Schema.DescribeFieldResult"
	}
	return ""
}

func semaSchemaDescribeTokenComparison(left, right string) bool {
	for _, pair := range [][2]string{
		{"Schema.DescribeSObjectResult", "Schema.SObjectType"},
		{"Schema.DescribeFieldResult", "Schema.SObjectField"},
	} {
		if strings.EqualFold(left, pair[0]) && strings.EqualFold(right, pair[1]) ||
			strings.EqualFold(right, pair[0]) && strings.EqualFold(left, pair[1]) {
			return true
		}
	}
	return false
}

func (a *Analyzer) checkIRAssignmentTarget(typ typesys.TypeSymbol, member typesys.MemberSymbol, name string, scope irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView) (diagnostics []diagnostic.Diagnostic) {
	preserveHiddenFieldPosition := false
	if strings.ContainsRune(name, '.') {
		defer func() {
			if preserveHiddenFieldPosition {
				return
			}
			for i := range diagnostics {
				semaMissingMemberNativeCaret(&diagnostics[i], source, name, bodyOffset+pos)
			}
		}()
	}
	if field, ok := semaTriggerContextField(name, scope, model); ok && semaKnownTriggerContextField(field) {
		// Context properties themselves cannot be assigned.
		return []diagnostic.Diagnostic{semaTriggerDiagnostic(typ, "Expression cannot be assigned", bodyOffset+pos, bodyOffset+pos+max(1, len(name)), source)}
	}
	if strings.Contains(name, "?.") {
		return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, "Expression cannot be assigned", bodyOffset+pos, bodyOffset+pos+max(1, len(name)), source)}
	}
	if !strings.Contains(name, ".") && scope.hasNonFieldBinding(name) {
		return nil
	}
	if d, rejected := semaForwardReference(typ, member, name, scope, model, bodyOffset+pos, source); rejected {
		return []diagnostic.Diagnostic{d}
	}
	if !strings.Contains(name, ".") {
		field, visible, declared := semaUnqualifiedWriteTarget(model, typ, member, name)
		if declared && !visible && !scope.anonymous {
			return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, "Variable does not exist: "+name, bodyOffset+pos, bodyOffset+pos+max(1, len(name)), source)}
		}
		if declared {
			if d, rejected := semaFinalMemberAssignmentDiagnostic(typ, member, field, bodyOffset+pos, bodyOffset+pos+max(1, len(name)), source); rejected {
				return []diagnostic.Diagnostic{d}
			}
		}
	}
	if !strings.Contains(name, ".") {
		if _, ok := scope.lookup(name); !ok {
			return []diagnostic.Diagnostic{{Severity: diagnostic.Error, Code: "GLADESEMA013", Message: "Variable does not exist: " + name, File: typ.File, Range: semaRange(source, bodyOffset+pos, bodyOffset+pos+max(1, len(name)))}}
		}
	}
	root, field, qualified := strings.Cut(name, ".")
	if qualified {
		if receiverType := semaIRReceiverType(root, scope, model, typ.Name); receiverType != "" {
			if objectPermissionsFieldHidden(typ.EffectiveAPIVersion, receiverType, field, scope.anonymous) && !semaProjectTypeShadowsPlatform(model, receiverType) {
				return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, "Variable does not exist: "+field, bodyOffset+pos, bodyOffset+pos+max(1, len(name)), source)}
			}
			if !strings.Contains(field, ".") && a.semaPlainDeveloperAbsentField(receiverType, field, model) {
				message := "Variable does not exist: " + field
				item := semaFieldAccessDiagnostic(typ, member, name, message, bodyOffset+pos, bodyOffset+pos+max(1, len(name)), source)
				item.NativeMessage = message
				return []diagnostic.Diagnostic{item}
			}
			if first, _, _ := strings.Cut(field, "."); scope.anonymous && a.semaRecordTypeFieldAbsent(receiverType, first, model) {
				message := "Variable does not exist: " + first
				item := semaFieldAccessDiagnostic(typ, member, name, message, bodyOffset+pos, bodyOffset+pos+max(1, len(name)), source)
				item.NativeMessage = message
				return []diagnostic.Diagnostic{item}
			}
			if a.capturedCustomFieldUnavailable(receiverType, field, scope.anonymous, model) {
				return []diagnostic.Diagnostic{semaFieldAccessDiagnostic(typ, member, name, "Variable does not exist: "+field, bodyOffset+pos, bodyOffset+pos+max(1, len(name)), source)}
			}
			visible, captured := sourceFieldVersion(typ, receiverType, field)
			namedHidden := scope.anonymous && storage.StandardFeatureNamedOnlyField(receiverType, field)
			// RTEM's API 57 capture covers assignments through a record receiver.
			fileActionHidden := typ.EffectiveAPIVersion == "57.0" && strings.EqualFold(field, "FileAction") &&
				(strings.EqualFold(receiverType, "FileEvent") || strings.EqualFold(receiverType, "FileEventStore")) &&
				scope.hasNonFieldBinding(root) && semaDMLConcreteRecordType(receiverType, model)
			webStoreHidden := savedWebStoreCartOptionUnavailable(typ, receiverType, field, model, false)
			fieldHidden := captured && !visible || fileActionHidden || webStoreHidden
			if (fieldHidden || namedHidden) && !semaProjectTypeShadowsPlatform(model, receiverType) && !a.explicitFeatureFieldDeclared(receiverType, field) {
				capturedCaret := capturedAuthProviderFieldCaret(typ, receiverType, field, model) || captured && !visible && scope.anonymous
				preserveHiddenFieldPosition = !capturedCaret
				item := semaFieldAccessDiagnostic(typ, member, name, "Variable does not exist: "+field, bodyOffset+pos, bodyOffset+pos+max(1, len(name)), source)
				if webStoreHidden && savedStandardObjectShape(model.state.base.orgShapeFeatures, savedDeveloperCommerceShape) {
					item.Message = item.NativeMessage
				}
				if fieldHidden && (!scope.anonymous || fileActionHidden || capturedCaret) {
					if _, end, ok := semaIRNameSpan(source, bodyOffset+pos, name); ok {
						setSavedHiddenFieldRange(&item, source, receiverType, field, end)
						item.HasNativeTokenRange = true
					}
				}
				if fieldHidden && historicalApexFieldAPI(typ.EffectiveAPIVersion) {
					item.Code = historicalApexFieldDiagnostic
				}
				return []diagnostic.Diagnostic{item}
			}
			if child, ok := a.assignedChildRelationship(receiverType, field, typ.EffectiveAPIVersion, model); ok {
				message := "Field is not writeable: " + child.owner + "." + child.member.Name
				item := semaFieldAccessDiagnostic(typ, member, name, message, bodyOffset+pos, bodyOffset+pos+len(name), source)
				item.NativeMessage = message
				return []diagnostic.Diagnostic{atAssignedMember(typ, item, source, bodyOffset+pos, name)}
			}
			featureObject, featureField, featureReadOnly := storage.StandardFeatureReadOnlyField(receiverType, field)
			if captured && visible && featureReadOnly && !semaProjectTypeShadowsPlatform(model, receiverType) && !a.explicitFeatureFieldDeclared(receiverType, field) {
				item := semaFieldAccessDiagnostic(typ, member, name, "field is not writeable", bodyOffset+pos, bodyOffset+pos+max(1, len(name)), source)
				item.NativeMessage = "Field is not writeable: " + featureObject + "." + featureField
				return []diagnostic.Diagnostic{item}
			}
			if message := semaPlatformEventWriteMessage(receiverType, field, model); message != "" {
				d := semaPlatformEventDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(name)), source)
				return []diagnostic.Diagnostic{atAssignedMember(typ, d, source, bodyOffset+pos, name)}
			}
			if fieldName, readOnly := semaFormulaReadOnlyField(model, receiverType, field); readOnly {
				item := semaFieldAccessDiagnostic(typ, member, name, "field is not writeable", bodyOffset+pos, bodyOffset+pos+max(1, len(name)), source)
				item.Message = "Field is not writeable: " + fieldName
				return []diagnostic.Diagnostic{item}
			}
			if !semaProjectTypeShadowsPlatform(model, receiverType) {
				if fieldName := semaHTTPFieldName(receiverType+"."+field, true); fieldName != "" {
					message := "Variable is not visible: " + fieldName
					if savedApexType(typ) && !model.anonymous {
						message = "Final members can only be assigned in their declaration, init blocks, or constructors: " + fieldName[strings.LastIndexByte(fieldName, '.')+1:]
					}
					d := semaHTTPDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+len(name), source)
					return []diagnostic.Diagnostic{atAssignedMember(typ, d, source, bodyOffset+pos, name)}
				}
			}
			if a.inheritedContactShareField(receiverType, field, model) {
				item := semaStandardFieldAssignmentDiagnostic(typ, member, name, "AccountShare", "ContactAccessLevel", bodyOffset+pos, bodyOffset+pos+len(name), source)
				return []diagnostic.Diagnostic{item}
			}
			if semaStandardFieldAssignmentReadOnly(model, receiverType, field, scope.anonymous) {
				item := semaStandardFieldAssignmentDiagnostic(typ, member, name, receiverType, field, bodyOffset+pos, bodyOffset+pos+max(1, len(name)), source)
				return []diagnostic.Diagnostic{item}
			}
			reader := semaBehindValue
			if semaReceiverExprLooksLikeType(root, scope, model) {
				reader = semaBehindType
			}
			if target, resolved := semaResolveFieldPathFor(model, receiverType, field, reader); resolved && !a.semaMayReadSObject(ir.Expr{Kind: ir.ExprVariable, Name: name}, scope, model, typ.Name) {
				if d, rejected := semaFinalMemberAssignmentDiagnostic(typ, member, target, bodyOffset+pos, bodyOffset+pos+max(1, len(name)), source); rejected {
					return []diagnostic.Diagnostic{d}
				}
				if target.member.Kind == apexast.DeclarationProperty && !typeContractPropertyAssignmentAllowed(typ, member, target, false, semaReceiverExprLooksLikeType(name[:strings.LastIndex(name, ".")], scope, model), model) {
					return []diagnostic.Diagnostic{typeContractPropertyAssignmentDiagnostic(typ, member, target, false, bodyOffset+pos, bodyOffset+pos+max(1, len(name)), source)}
				}
				if !semaProjectTypeShadowsPlatform(model, receiverType) && semaAPI67ReadOnlyPlatformField(target.owner+"."+target.member.Name) {
					return []diagnostic.Diagnostic{unsupportedLocalFeatureDiagnostic(typ, member, name, bodyOffset+pos, bodyOffset+pos+max(1, len(name)), source)}
				}
			} else if scope.hasNonFieldBinding(root) && !strings.Contains(field, ".") &&
				strings.EqualFold(semaCanonicalPlatformAlias(receiverType), "Integer") &&
				!semaProjectTypeShadowsPlatform(model, receiverType) {
				// source syntax and version rules C072: an unresolved field on an Integer local is rejected
				// on both compilation routes throughout the captured API window.
				return []diagnostic.Diagnostic{semaFieldAccessDiagnostic(typ, member, name, "Variable does not exist: "+field, bodyOffset+pos, bodyOffset+pos+max(1, len(name)), source)}
			}
		}
	}
	// A local or parameter hides the field for the entire path.
	if !qualified || !scope.hasNonFieldBinding(root) {
		if target, ok := semaResolveFieldPathFor(model, typ.Name, name, semaBareName); ok && target.member.Kind == apexast.DeclarationProperty && !typeContractPropertyAssignmentAllowed(typ, member, target, !qualified, false, model) {
			return []diagnostic.Diagnostic{typeContractPropertyAssignmentDiagnostic(typ, member, target, !qualified, bodyOffset+pos, bodyOffset+pos+max(1, len(name)), source)}
		}
	}
	if diag, ok := a.irVariableDiagnostic(typ, member, name, scope, model, bodyOffset+pos, bodyOffset+pos, source, false); ok {
		if types, inherited := a.typeBehindInheritedStatic(typ, member, name, false, scope, model); inherited {
			if _, refused := a.irVariableDiagnostic(typ, member, name, types, model, bodyOffset+pos, bodyOffset+pos, source, false); !refused {
				return nil
			}
		}
		return []diagnostic.Diagnostic{diag}
	}
	if d, rejected := a.variableOverType(typ, member, name, "", nil, scope, bodyOffset+pos, source, model); rejected {
		return []diagnostic.Diagnostic{d}
	}
	return nil
}

func inheritedContactAccessDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, start, end int, source string) diagnostic.Diagnostic {
	const field = "AccountShare.ContactAccessLevel"
	item := semaFieldAccessDiagnostic(typ, member, field, "field is not writeable", start, end, source)
	item.NativeMessage = "Field is not writeable: " + field
	return item
}

func semaExprAtSwitchWhenLabel(source string, pos int, name string) bool {
	if pos < 0 || pos > len(source) {
		return false
	}
	lineStart := strings.LastIndexAny(source[:pos], "\r\n") + 1
	lineEnd := pos
	for lineEnd < len(source) && source[lineEnd] != '\n' && source[lineEnd] != '\r' {
		lineEnd++
	}
	line := source[lineStart:lineEnd]
	label := strings.ToLower(strings.TrimSpace(name))
	lowerLine := strings.ToLower(line)
	if strings.Contains(lowerLine, "when "+label+" {") || strings.Contains(lowerLine, "when "+label+",") {
		return true
	}
	start := pos - 1
	for start >= 0 && isWhitespace(source[start]) {
		start--
	}
	for start >= 0 && isIdentifierByte(source[start]) {
		start--
	}
	prefix := strings.TrimSpace(source[max(0, start-8):pos])
	if !semaHasLowerSuffix(prefix, "when") {
		return false
	}
	end := pos + len(name)
	for end < len(source) && isWhitespace(source[end]) {
		end++
	}
	return end < len(source) && (source[end] == '{' || source[end] == ',')
}

// semaFieldlessPlatformValueTypes are the platform value types whose instances
// have no readable or writable member of any name. Each was asked for "Name"
// and for the property its getters suggest, at every API from 50.0 to 68.0
// (platform_value_fields/rows.tsv). Types with real or hidden fields, such as
// Messaging.SingleEmailMessage or Approval.ProcessResult, are not listed.
var semaFieldlessPlatformValueTypes = func() map[string]bool {
	types := make(map[string]bool)
	for _, name := range strings.Fields(`Object Boolean String Integer Long Double Decimal Id Blob Date Datetime Time
		List Set Map Network Http HttpRequest HttpResponse Savepoint Pattern Matcher PageReference Url Version Uuid Type
		TimeZone JSONGenerator JSONParser Exception DmlException QueueableContext SchedulableContext Cookie SelectOption
		XmlStreamReader XmlStreamWriter StaticResourceCalloutMock Database.BatchableContext Database.QueryLocator
		Schema.SObjectField ApexPages.Message ApexPages.StandardController Dom.Document Dom.XmlNode Cache.OrgPartition`) {
		types[normalizeName(name)] = true
	}
	return types
}()

func semaFieldlessPlatformValueType(name string, model *semaTypeMemberView) bool {
	base, _ := semaGenericBaseAndArgs(name)
	if members, ok := model.lookupName(base); ok && !members.platform && !members.sobject {
		return false // A saved class of that name hides the platform type.
	}
	if strings.EqualFold(base, "Network") && !model.networkIsPlatformClass() {
		return false
	}
	platform := normalizeName(semaCanonicalPlatformAlias(base))
	return (semaFieldlessPlatformValueTypes[platform] || semaFieldlessPlatformValueTypes[strings.TrimPrefix(platform, "system.")])
}

// networkIsPlatformClass reports that the bare name Network can only be the
// System class. In an org with Digital Experiences it is the SObject
// (absent_type_uses/rows.tsv EnA-EnL), and an undeclared shape leaves it open.
func (m *semaTypeMemberView) networkIsPlatformClass() bool {
	return m != nil && m.state != nil && m.state.base != nil && semaStandardObjectAbsentFromShape(m.state.base.orgShapeFeatures, "Network")
}

// semaReadsQueryRow reports a query, or an indexed row of one. Its row type is
// the SObject, never the platform class of the same name (Network).
func semaReadsQueryRow(expr ir.Expr) bool {
	for expr.Kind == ir.ExprCall && expr.Left != nil && strings.EqualFold(expr.Callee, "get") {
		expr = *expr.Left
	}
	return expr.Kind == ir.ExprSOQL
}

func setSavedHiddenFieldRange(item *diagnostic.Diagnostic, source, receiverType, field string, end int) {
	if strings.EqualFold(receiverType, "AuthProvider") &&
		(strings.EqualFold(field, "FlowDefaultAccountId") || strings.EqualFold(field, "FlowDefaultProfileId")) {
		setSavedNameRange(item, source, end-len(field), end)
		return
	}
	item.Range = semaRange(source, end-len(field), end)
}

// In saved metadata the compiler retains newlines but removes the text of
// block comments before counting the diagnostic column. Keep source offsets
// for editor ranges and let the CLI present the compiler caret.
func setSavedNameRange(item *diagnostic.Diagnostic, source string, start, end int) {
	rng := semaRange(source, start, end)
	if rng == nil {
		return
	}
	item.Range = rng
	item.HasNativeTokenRange = true
	item.NativePosition = savedCommentPosition(source, rng.Start)
}

func savedCommentPosition(source string, at diagnostic.Position) *diagnostic.Position {
	lineStart := at.Offset - at.Column + 1
	if !strings.Contains(source[lineStart:at.Offset], "*/") {
		return nil
	}
	// No block comment is open at the line's start when the last delimiter
	// before it closes one.
	from := 0
	if open := strings.LastIndex(source[:lineStart], "/*"); open < 0 || strings.LastIndex(source[:lineStart], "*/") > open+1 {
		from = lineStart
	}
	for i := from; i < at.Offset; i++ {
		if source[i] == '\'' {
			i = skipSemaString(source, i)
		} else if end, ok := skipSemaComment(source, i); ok {
			if source[i+1] == '*' && end >= lineStart {
				at.Column -= min(end+1, at.Offset) - max(i, lineStart)
			}
			i = end
		}
	}
	return &at
}

func semaObjectUnknownFieldDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, field, path string, start int, source string) diagnostic.Diagnostic {
	_, end, located := semaIRNameSpan(source, start, path)
	if located {
		start = end - len(field)
	}
	return semaObjectUnknownFieldDiagnosticAt(typ, member, field, start, source, located)
}

func semaObjectUnknownFieldDiagnosticAt(typ typesys.TypeSymbol, member typesys.MemberSymbol, field string, start int, source string, located bool) diagnostic.Diagnostic {
	message := "Variable does not exist: " + field
	d := semaFieldAccessDiagnostic(typ, member, field, message, start, start+len(field), source)
	d.HasNativeTokenRange = located
	return d
}

// A dotted call records its method token. The receiver ends at the last
// identifier before that method's dot, including when comments intervene.
func semaIRReceiverTokenStart(expr ir.Expr, bodyOffset int, source string) int {
	if expr.Left != nil {
		return bodyOffset + expr.Left.Pos
	}
	methodStart := bodyOffset + expr.Pos
	if bodyOffset < 0 || methodStart < bodyOffset || methodStart > len(source) {
		return methodStart
	}
	const space = " \t\r\n\f"
	prefix := sourceSyntaxCodeText(source[bodyOffset:methodStart])
	throughDot := strings.TrimRight(prefix, space)
	receiver := strings.TrimRight(strings.TrimSuffix(throughDot, "."), space)
	start := len(receiver)
	for start > 0 && isApexIdentifierChar(receiver[start-1]) {
		start--
	}
	return bodyOffset + start
}

func (a *Analyzer) checkIRCall(typ typesys.TypeSymbol, member typesys.MemberSymbol, expr ir.Expr, scope irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView, constructability map[string]typesys.TypeSymbol) []diagnostic.Diagnostic {
	// Some thirty checks below ask for the types of the arguments. They are
	// worked out once per call and each check gets a list of its own.
	var argTypeList []string
	callArgTypes := func() []string {
		if argTypeList == nil {
			argTypeList = irCallArgTypes(a, expr.Args, scope, model, typ.Name)
		} else if semaRepeatCallArgTypes {
			if again := irCallArgTypes(a, expr.Args, scope, model, typ.Name); !slices.Equal(again, argTypeList) {
				panic(fmt.Sprintf("argument types of %s changed from %q to %q", expr.Callee, argTypeList, again))
			}
		}
		return slices.Clone(argTypeList)
	}
	calleeReceiver, calleeMethod, calleeQualified := splitSemaMethodPath(expr.Callee)
	receiverPath, receiverNamePos := calleeReceiver, expr.NamePos
	if expr.Left != nil && expr.Left.Kind == ir.ExprVariable {
		receiverPath, receiverNamePos = expr.Left.Name, expr.Left.NamePos
	}
	if d, rejected := a.missingNamespacedInnerLiteral(typ, receiverPath, bodyOffset+pos, source, model); rejected {
		return []diagnostic.Diagnostic{d}
	}
	if d, rejected := a.semaAbsentQualifierFollowOn(typ, expr, scope, bodyOffset, source, model); rejected {
		return []diagnostic.Diagnostic{d}
	}
	root, fields, dotted := strings.Cut(receiverPath, ".")
	rootType, rootScoped := scope.lookup(root)
	// Anonymous describe calls on an absent object's unqualified token name
	// the full token in the diagnostic (standard_object_shape_compile b30).
	if scope.anonymous && !rootScoped && strings.EqualFold(fields, "SObjectType") && len(expr.Args) == 0 &&
		(strings.EqualFold(calleeMethod, "getDescribe") || strings.EqualFold(expr.Callee, "getDescribe")) &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(typ.RequestedAPIVersion) &&
		a.standardObjectAbsentFromDeclaredShape(model, typ.Name, root) {
		message := "Variable does not exist: " + receiverPath
		start, end, _ := semaIRNameSpan(source, bodyOffset+int(receiverNamePos), receiverPath)
		return []diagnostic.Diagnostic{{Severity: diagnostic.Error, Code: "GLADESEMA013", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, start, end)}}
	}
	if dotted && !rootScoped && a.unavailablePermissionToken(typ, root, fields, model) {
		message := "Variable does not exist: " + receiverPath
		return []diagnostic.Diagnostic{semaFieldAccessDiagnostic(typ, member, receiverPath, message, bodyOffset+pos, bodyOffset+pos+len(receiverPath), source)}
	}
	if dotted && !rootScoped && absentDatabaseType(model, typ.Name, receiverPath) {
		message := "Variable does not exist: " + receiverPath
		start, end, _ := semaIRNameSpan(source, bodyOffset+int(receiverNamePos), receiverPath)
		return []diagnostic.Diagnostic{{Severity: diagnostic.Error, Code: "GLADESEMA013", Message: message, NativeMessage: message, File: typ.File,
			Range: semaRange(source, start, end), HasNativeTokenRange: true}}
	}
	if dotted {
		if field := a.savedStandardTokenAbsent(typ, receiverPath, scope, model); field != "" {
			return []diagnostic.Diagnostic{semaObjectUnknownFieldDiagnostic(typ, member, field, receiverPath, bodyOffset+pos, source)}
		}
		if rootScoped && (a.savedChildRelationshipUnavailable(typ, rootType, fields, model) ||
			savedMissingCustomChildSize(typ, rootType, fields, calleeMethod, model)) {
			start := semaIRReceiverTokenStart(expr, bodyOffset, source)
			message := "Variable does not exist: " + fields
			item := typeContractNativeDiagnostic(typ, message, start, start+len(fields), source)
			item.NativeMessage = message
			item.HasNativeTokenRange = true
			return []diagnostic.Diagnostic{item}
		}
		if rootScoped && semaFieldlessPlatformValueType(rootType, model) {
			// A .class receiver binds to a type even when a local shares its name.
			classLiteral := semaHasLowerSuffix(receiverPath, ".class") && a.irVariableKnown(receiverPath, scope, model, typ.Name)
			if !classLiteral {
				field, _, _ := strings.Cut(fields, ".")
				return []diagnostic.Diagnostic{semaObjectUnknownFieldDiagnostic(typ, member, field, root+"."+field, bodyOffset+pos, source)}
			}
		}
	}
	if !rootScoped {
		if members, known := model.lookupName(root); known && !semaDependencyAliasVisible(model, typ.Name, receiverPath, members) {
			message := "Variable does not exist: " + receiverPath
			return []diagnostic.Diagnostic{{Severity: diagnostic.Error, Code: "GLADESEMA013", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)))}}
		}
	}
	if dotted && !rootScoped {
		if d, rejected := semaInnerEnumReceiverFieldAccess(typ, member, receiverPath, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source, model); rejected {
			return []diagnostic.Diagnostic{d}
		}
	}
	if calleeQualified && expr.Left == nil && len(expr.NamedArgs) == 0 {
		if d, rejected := a.missingStaticMember(typ, receiverPath, true, scope, model, bodyOffset+max(pos, int(expr.NamePos)), source); rejected {
			return []diagnostic.Diagnostic{d}
		}
		if d, handled := a.missingStaticMethod(typ, member, receiverPath, calleeMethod, callArgTypes(), scope.rootBound(receiverPath), model, bodyOffset+max(pos, int(expr.NamePos)), source); handled {
			return d
		}
	}
	if diagnostics := a.capturedInlineIteratorIRCall(typ, member, expr, scope, pos, bodyOffset, source, model); len(diagnostics) != 0 {
		return diagnostics
	}
	if receiverExpr, method, ok := calleeReceiver, calleeMethod, calleeQualified; ok && strings.Contains(receiverExpr, ".") {
		root, _, _ := strings.Cut(receiverExpr, ".")
		_, scoped := scope.lookup(root)
		if !scoped {
			interfaceType, nestedReceiver := semaLocalNestedInterfaceReceiver(model, typ.Name, receiverExpr)
			if nestedReceiver {
				root, fieldName, _ := strings.Cut(receiverExpr, ".")
				field, hasStaticField := semaStaticClassFieldPathMemberInContext(model, typ.Name, root, fieldName)
				fieldReceiver := false
				if hasStaticField {
					fieldType := resolveNestedTypeName(model, field.owner, field.member.Type)
					fieldMembers, known := model.lookupName(fieldType)
					fieldReceiver = known && !fieldMembers.platform && !fieldMembers.dependency && strings.EqualFold(fieldMembers.name, interfaceType.name)
				}
				argTypes := callArgTypes()
				methods := resolveMemberMethods(model, interfaceType.name, method)
				_, hasMethod, ambiguousMethod := bestResolvedMemberByArgTypes(methods, argTypes, model)
				if !semaArgTypesContainUnknown(argTypes) && !hasMethod && !ambiguousMethod {
					candidates := semaEnclosingStaticMethods(model, interfaceType.name, method, "class")
					target, found, ambiguous := bestResolvedMemberByArgTypes(candidates, argTypes, model)
					if found && !ambiguous && (!hasStaticField || fieldReceiver) {
						start, end := bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee))
						if !hasStaticField {
							if d, blocked := checkSemaMemberAccess(typ, member, expr.Callee, target, start, end, source, model); blocked {
								return []diagnostic.Diagnostic{d}
							}
							return nil
						}
						d := staticAccessDiagnostic(typ, member, expr.Callee, "static method called through an instance", start, end, source)
						d.NativeMessage = "Static method cannot be referenced from a non static context: " + nativeLifecycleSignature(namespacedTypeText(model, target.owner), target.member)
						return []diagnostic.Diagnostic{d}
					}
				}
				if fieldReceiver && len(methods) == 0 {
					d := unknownCallDiagnostic(typ, member, expr.Callee, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)
					d.NativeMessage = missingMethodText(model, method, argTypes, namespacedTypeText(model, interfaceType.name))
					return []diagnostic.Diagnostic{d}
				}
			}
		}
		if !scoped && semaShortSObjectFieldsCall(a, receiverExpr, method, model) {
			message := missingMethodText(model, method, callArgTypes(), "Schema.SObjectField")
			d := collectionCallDiagnostic(typ, member, method, len(expr.Args), bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)
			if message != "" {
				d.Message, d.NativeMessage = message, message
			}
			return []diagnostic.Diagnostic{d}
		}
		if missing, rejected := semaPreIntroductionDynamicDataFields(receiverExpr, typ.EffectiveAPIVersion, scope, model); rejected && !scoped {
			d := unknownCallDiagnostic(typ, member, expr.Callee, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)
			d.NativeMessage = "Variable does not exist: " + missing
			return []diagnostic.Diagnostic{d}
		}
		if message, rejected := semaAnonymousMissingCustomFieldTokenPath(a, typ, receiverExpr, method, scope, model); rejected {
			if strings.Count(receiverExpr, ".") == 1 {
				start := bodyOffset + int(expr.NamePos)
				d := semaFieldAccessDiagnostic(typ, member, receiverExpr, message, start, start+len(receiverExpr), source)
				d.HasNativeTokenRange = true
				return []diagnostic.Diagnostic{d}
			}
			d := unknownCallDiagnostic(typ, member, expr.Callee, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)
			d.NativeMessage = message
			return []diagnostic.Diagnostic{d}
		}
		if d, rejected := a.semaQualifiedReceiverCallDiagnostic(typ, member, expr, receiverExpr, method, scope, pos, bodyOffset, source, model); rejected {
			return []diagnostic.Diagnostic{d}
		}
		rootType := model.hasName(resolveNestedTypeName(model, typ.Name, root))
		if !scoped && (rootType || a.hasExternalDependencyName(receiverExpr)) && !semaQualifiedCallReceiverKnown(a, typ.Name, receiverExpr, scope, model, typ.EffectiveAPIVersion) {
			d := unknownCallDiagnostic(typ, member, expr.Callee, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)
			d.NativeMessage = "Variable does not exist: " + semaUnresolvedCallReceiver(model, typ.Name, receiverExpr)
			a.semaAbsentQualifierReceiverCaret(&d, typ, member, expr, receiverExpr, scope, bodyOffset, source, model)
			parts := strings.Split(receiverExpr, ".")
			if strings.EqualFold(parts[0], "Schema") {
				parts = parts[1:]
			}
			if len(parts) == 2 && strings.EqualFold(parts[1], "fields") &&
				!semaProjectTypeShadowsPlatform(model, root) && semaSObjectExistsInModel(parts[0], model) {
				d.NativeMessage = missingMethodText(model, method, callArgTypes(), "Schema.SObjectField")
			}
			return []diagnostic.Diagnostic{d}
		}
		// The qualified SOAP platform receiver can otherwise be deferred before
		// its captured beginInvoke signature is checked. A local System binding
		// or project type keeps its own receiver semantics.
		if !scoped && strings.EqualFold(receiverExpr, "System.WebServiceCallout") && strings.EqualFold(method, "beginInvoke") && semaLexicalShadowingInner(model, typ.Name, root) == "" {
			rootMembers, rootKnown := model.lookupName(root)
			if !rootKnown || rootMembers.platform || rootMembers.dependency {
				if d, rejected := semaHTTPMethodDiagnostic(typ, receiverExpr, method, callArgTypes(), model, "class", bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source); rejected {
					return []diagnostic.Diagnostic{d}
				}
			}
		}
		if semaQualifiedCallReceiverDeferred(a, typ.Name, receiverExpr, scope, model, typ.EffectiveAPIVersion) {
			// No indexed type or value binds this path. An incomplete type
			// catalog cannot make the later static-root fallback reject it.
			return nil
		}
	}
	literalCall := expr.Callee
	if expr.Left != nil && expr.Left.Kind == ir.ExprVariable && semaHasLowerSuffix(expr.Left.Name, ".class") {
		literalCall = expr.Left.Name + "." + expr.Callee
	}
	if d, rejected := semaStubNamespaceLiteralDiagnostic(typ, literalCall, len(expr.Args), bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source, model); rejected {
		return []diagnostic.Diagnostic{d}
	}
	// Schema.SObjectType.<object> exposes a describe result, not the token
	// returned by <object>.SObjectType or getGlobalDescribe().get(...).
	if receiver, method, ok := calleeReceiver, calleeMethod, calleeQualified; ok && strings.EqualFold(method, "newSObject") && !scope.hasNonFieldBinding("Schema") {
		parts := strings.Split(receiver, ".")
		if len(parts) == 3 && strings.EqualFold(parts[0], "Schema") && strings.EqualFold(parts[1], "SObjectType") && isSemaSObjectLike(parts[2], model) {
			message := fmt.Sprintf("Method does not exist or incorrect signature: void newSObject(%s) from the type Schema.DescribeSObjectResult", strings.Join(callArgTypes(), ","))
			d := collectionCallDiagnostic(typ, member, method, len(expr.Args), bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)
			d.Message, d.NativeMessage = message, message
			return []diagnostic.Diagnostic{d}
		}
		// Native H1XT9-A@62.0/67.0: RecordType.SObjectType is the SobjectType
		// field token as a receiver too, and a field token has no newSObject().
		if _, scoped := scope.lookup(strings.TrimSpace(parts[0])); !scoped && semaSObjectTypeFieldTokenParts(parts, model) {
			message := fmt.Sprintf("Method does not exist or incorrect signature: void newSObject(%s) from the type Schema.SObjectField", strings.Join(callArgTypes(), ","))
			d := collectionCallDiagnostic(typ, member, method, len(expr.Args), bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)
			d.Message, d.NativeMessage = message, message
			return []diagnostic.Diagnostic{d}
		}
	}
	if receiver, _, ok := calleeReceiver, calleeMethod, calleeQualified; ok {
		if item, rejected := a.pageReferenceDiagnostic(typ, receiver, scope, model, bodyOffset+pos, source); rejected {
			return []diagnostic.Diagnostic{item}
		}
	}
	if message := semaAutomationChainedTypeMessage(expr, scope, model); message != "" {
		return []diagnostic.Diagnostic{semaAutomationDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)}
	}
	if message := a.securityAccessCallMessage(expr, scope, model, typ.Name); message != "" {
		return []diagnostic.Diagnostic{semaDMLDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)}
	}
	// Native metadata recovery rejects the list declaration before its receiver
	// can participate in a later call (authorization and request context missing-object/collection controls).
	rawReceiver, rawMethod, rawQualified := strings.Cut(expr.Callee, ".")
	receiver, qualified := rawReceiver, rawQualified
	if expr.Left != nil && expr.Left.Kind == ir.ExprVariable {
		receiver, qualified = expr.Left.Name, true
	}
	if qualified && strings.EqualFold(calleeMethod, "isEmpty") {
		if binding, ok := scope.binding(receiver); ok && (binding.origin == irSemaOriginLocal || binding.origin == irSemaOriginFinalLocal) {
			base, elements := semaGenericBaseAndArgs(binding.typ)
			if strings.EqualFold(base, "List") && len(elements) == 1 && savedStandardObjectTypeUnavailable(typ, elements[0], model) {
				start := semaIRReceiverTokenStart(expr, bodyOffset, source)
				message := "Variable does not exist: " + receiver
				return []diagnostic.Diagnostic{{Severity: diagnostic.Error, Code: "GLADESEMA013", Message: message, NativeMessage: message, File: typ.File,
					Range: semaRange(source, start, start+len(receiver)), HasNativeTokenRange: true}}
			}
		}
	}
	if qualified && scope.rejectedCollection(receiver) {
		return []diagnostic.Diagnostic{{Severity: diagnostic.Error, Code: "GLADESEMA013", Message: "Variable does not exist: " + receiver, File: typ.File, Range: semaRange(source, bodyOffset+pos, bodyOffset+pos+max(1, len(receiver)))}}
	}
	if strings.HasPrefix(expr.Callee, "newlit:") {
		typeName := strings.TrimPrefix(expr.Callee, "newlit:")
		diagnostics, _ := a.checkIRCollectionConstructor(typ, member, typeName, expr, scope, pos, bodyOffset, source, model)
		// Collection row C001 is a literal initializer, not a constructor overload.
		if typeName == "List<Integer>" && len(diagnostics) == 1 && len(expr.Args) == 1 && a.inferIRExprType(expr.Args[0], scope, model, typ.Name) == "String" {
			diagnostics[0].NativeMessage = "Initial expression is of incorrect type, expected: Integer but was: String"
		}
		// The captured row changes only the captured rejected user-class Set literal.
		base, elements := semaGenericBaseAndArgs(typeName)
		if strings.EqualFold(base, "Set") && len(elements) == 1 && len(diagnostics) == 1 && len(expr.Args) == 1 && expr.Args[0].Kind == ir.ExprLiteral && a.inferIRExprType(expr.Args[0], scope, model, typ.Name) == "String" {
			if element, ok := model.lookup(normalizeName(elements[0])); ok && capturedEqualsOnlySetElement(element) {
				diagnostics[0].NativeMessage = "Initial expression is of incorrect type, expected: " + elements[0] + " but was: String"
			}
		}
		return diagnostics
	}
	if strings.HasPrefix(expr.Callee, "new:") {
		return a.checkIRConstructorCall(typ, member, expr, scope, pos, bodyOffset, source, model, constructability)
	}
	if strings.HasPrefix(expr.Callee, "__assign:") {
		return a.checkIRAssignmentTarget(typ, member, strings.TrimPrefix(expr.Callee, "__assign:"), scope, pos, bodyOffset, source, model)
	}
	if diag, rejected := a.semaVisualforceSetControllerField(typ, expr, scope, model, bodyOffset+pos, source); rejected {
		return []diagnostic.Diagnostic{diag}
	}
	if expr.Left != nil {
		if d, rejected := a.staticMemberOnExpression(typ, member, expr, scope, bodyOffset, source, model); rejected {
			return []diagnostic.Diagnostic{d}
		}
	}
	if (strings.HasPrefix(expr.Callee, "__field:") || strings.HasPrefix(expr.Callee, "__safe_field:") || strings.HasPrefix(expr.Callee, "__assignField:")) && expr.Left != nil {
		receiverType := resolveNestedTypeReference(model, typ.Name, a.inferIRExprType(*expr.Left, scope, model, typ.Name))
		field := strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(expr.Callee, "__field:"), "__safe_field:"), "__assignField:")
		// A field of a query reads the single row, not the list.
		if !semaReadsQueryRow(*expr.Left) && semaFieldlessPlatformValueType(receiverType, model) &&
			!a.semaReadsGuessedFieldType(*expr.Left, scope, model, typ.Name) && !a.semaMayReadSObject(*expr.Left, scope, model, typ.Name) {
			if expr.FieldPos > 0 {
				return []diagnostic.Diagnostic{semaObjectUnknownFieldDiagnosticAt(typ, member, field, bodyOffset+expr.FieldPos, source, true)}
			}
			return []diagnostic.Diagnostic{semaObjectUnknownFieldDiagnostic(typ, member, field, "."+field, bodyOffset+pos, source)}
		}
		if strings.HasPrefix(expr.Callee, "__safe_field:") && a.savedDeveloperFieldAbsent(typ, receiverType, field, model) {
			return []diagnostic.Diagnostic{semaObjectUnknownFieldDiagnostic(typ, member, field, "."+field, bodyOffset+pos, source)}
		}
		assigningField := strings.HasPrefix(expr.Callee, "__assignField:")
		if !assigningField && expr.Left.Operator == "[]" && expr.FieldPos > 0 && savedStandardObjectTypeUnavailable(typ, receiverType, model) {
			return []diagnostic.Diagnostic{semaObjectUnknownFieldDiagnosticAt(typ, member, field, bodyOffset+expr.FieldPos, source, true)}
		}
		if assigningField && a.inheritedContactShareField(receiverType, field, model) {
			return []diagnostic.Diagnostic{inheritedContactAccessDiagnostic(typ, member, bodyOffset+pos, bodyOffset+pos+len(field), source)}
		}
		if !assigningField && savedMetadataStampFieldUnavailable(typ, receiverType, field, model) {
			return []diagnostic.Diagnostic{metadataStampFieldDiagnostic(typ, field, bodyOffset+expr.Pos, source)}
		}
		if !assigningField && model.savedBodyBeforeAPI61 && !typ.Dependency && typ.Namespace == "" &&
			(apexversion.Range{Since: 9, Until: 12}).Allows(typ.RequestedAPIVersion) &&
			strings.EqualFold(receiverType, "Schema.DescribeSObjectResult") && strings.EqualFold(field, "fields") &&
			!semaProjectTypeShadowsPlatform(model, receiverType) {
			message := "Variable does not exist: " + field
			item := semaFieldAccessDiagnostic(typ, member, field, message, bodyOffset+pos, bodyOffset+pos+max(1, len(field)), source)
			item.NativeMessage = message
			item.Code = historicalApexFieldDiagnostic
			return []diagnostic.Diagnostic{item}
		}
		if !assigningField && savedFlowInterviewStatusUnavailable(typ, receiverType, field, model) &&
			!semaProjectTypeShadowsPlatform(model, receiverType) && !a.explicitFeatureFieldDeclared(receiverType, field) {
			start, end, _ := semaIRNameSpan(source, bodyOffset+pos, "."+field)
			item := semaHTTPDiagnostic(typ, "Variable does not exist: "+field, start, end, source)
			item.Code = historicalApexFieldDiagnostic
			return []diagnostic.Diagnostic{item}
		}
		rowType := receiverType
		if expr.Left.Kind == ir.ExprSOQL {
			rowType = semaSOQLRowType(receiverType)
		}
		if a.semaPlainDeveloperAbsentField(rowType, field, model) ||
			!assigningField && (a.semaUnavailablePolicyField(receiverType, field, model) || scope.anonymous && a.semaRecordTypeFieldAbsent(receiverType, field, model)) {
			message := "Variable does not exist: " + field
			item := semaFieldAccessDiagnostic(typ, member, field, message, bodyOffset+pos, bodyOffset+pos+max(1, len(field)), source)
			item.NativeMessage = message
			return []diagnostic.Diagnostic{item}
		}
		// A complete custom object or pinned standard-object snapshot closes
		// its custom fields and compound components (__s: custom address
		// rows C06/C07, Home__State__s and Home__Country__s do not exist).
		// Partial and external-package schemas stay open.
		if members, _, known := semaLookupTypeMembers(model, receiverType); known && members.sobject && !members.partialSObject && !members.externalPackageSObject && (semaHasAPISuffixFold(field, "__c") || semaHasAPISuffixFold(field, "__s")) && (semaHasAPISuffixFold(members.name, "__c") || members.completeSchemaSObject && storage.IsKnownStandardObject(members.name) && strings.HasPrefix(expr.Callee, "__field:")) {
			_, found := semaResolveFieldPath(model, receiverType, field)
			if storage.IsKnownStandardObject(members.name) {
				_, found = semaResolveField(model, receiverType, field, make(map[string]bool))
			}
			if !found && !a.semaReadsGuessedFieldType(*expr.Left, scope, model, typ.Name) {
				message := "Variable does not exist: " + field
				item := semaFieldAccessDiagnostic(typ, member, field, message, bodyOffset+pos, bodyOffset+pos+max(1, len(field)), source)
				item.NativeMessage = message
				return []diagnostic.Diagnostic{item}
			}
		}
		// A member access on an index, cast or call result: the rule of
		// semaUnknownSObjectFieldPath (unknown_sobject_field/org.tsv).
		if members, _, known := semaLookupTypeMembers(model, receiverType); known && members.sobject && a.semaStandardSObjectLacksField(model, members, field) {
			if _, resolved := semaResolveField(model, receiverType, field, make(map[string]bool)); !resolved &&
				!a.semaReadsGuessedFieldType(*expr.Left, scope, model, typ.Name) {
				message := "Variable does not exist: " + field
				item := semaFieldAccessDiagnostic(typ, member, field, message, bodyOffset+pos, bodyOffset+pos+max(1, len(field)), source)
				item.NativeMessage = message
				return []diagnostic.Diagnostic{item}
			}
		}
		if a.semaMayReadSObject(*expr.Left, scope, model, typ.Name) {
			return nil
		}
		// A field on an expression result has the same collection contract
		// as a local. Other anonymous field writes retain their own checks.
		// NATIVE internal/apextest/testdata/conformance/collection_conversions/org.tsv fieldSet, propertySet, fieldMap, propertyMap anonymous 50,62,67,68
		if assigningField && expr.FieldPos > 0 && len(expr.Args) == 1 {
			if fieldType, known := sourceFieldPathType(model, receiverType, field); known &&
				(!scope.anonymous || semaRefusedCollection(fieldType, a.inferIRExprType(expr.Args[0], scope, model, typ.Name), model)) {
				diagnostics := a.checkIRAssignmentType(typ, member, fieldType, field, expr.Args[0], &scope, pos, bodyOffset, source, model, "assigns")
				position := semaPosition(source, bodyOffset+expr.FieldPos)
				for i := range diagnostics {
					diagnostics[i].NativePosition = &position
				}
				return diagnostics
			}
		}
		if parts, at, missing := missingSourceField(model, receiverType, field); missing && !scope.anonymous && expr.FieldPos > 0 {
			name := strings.TrimSpace(parts[at])
			if _, end, found := semaIRNameSpan(source, bodyOffset+expr.FieldPos, strings.Join(parts[:at+1], ".")); found {
				return []diagnostic.Diagnostic{semaObjectUnknownFieldDiagnosticAt(typ, member, name, end-len(name), source, true)}
			}
		}
		return nil
	}
	if strings.HasPrefix(expr.Callee, "__field:") ||
		strings.HasPrefix(expr.Callee, "__safe_field:") ||
		strings.HasPrefix(expr.Callee, "__assignField:") ||
		strings.HasPrefix(expr.Callee, "newlit:") ||
		strings.HasPrefix(expr.Callee, "__newArray:") ||
		strings.HasPrefix(expr.Callee, "__cast:") ||
		expr.Callee == "__ternary" {
		return nil
	}
	// System.debug normally bypasses semantic call checks. C027/C031 need
	// its real overloads, and qualified static receivers need the same gate.
	if receiver, method, ok := calleeReceiver, calleeMethod, calleeQualified; ok && semaGovernorCallCandidate(receiver, method, model) {
		// S001-S004: value bindings, including fields, take precedence over
		// platform type names. Resolve them before checking static contracts.
		receiverType, receiverMode := "", "instance"
		if scoped, ok := scope.lookup(receiver); ok {
			receiverType = scoped
		} else if field, ok := semaResolveFieldPathFor(model, typ.Name, receiver, semaBareName); ok {
			receiverType = field.member.Type
		} else {
			receiverType = semaIRReceiverType(receiver, scope, model, typ.Name)
			receiverMode = "class"
		}
		if semaGovernorCallCandidate(receiverType, method, model) {
			if message := semaGovernorCallMessage(typ.EffectiveAPIVersion, receiverType, method, callArgTypes(), model, receiverMode); message != "" {
				return []diagnostic.Diagnostic{semaGovernorDiagnostic(typ, "GLADESEMA009", message, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)}
			}
		}
	}
	if expr.Left == nil && member.Kind == apexast.DeclarationConstructor && strings.EqualFold(expr.Callee, "super") {
		if message := exceptionSuperMessage(typ.SuperClass, callArgTypes(), model); message != "" && (strings.HasPrefix(message, "Ambiguous") || newRefusals(typ)) {
			return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+len(expr.Callee), source)}
		}
	}
	if expr.Callee == "" || expr.Callee == "this" || expr.Callee == "super" || skipSemaCall(expr.Callee) {
		// These native comparison diagnostics must precede
		// the assertEquals skip; Object arguments and shadowed receivers stay
		// on their existing paths (J082-J084).
		if strings.EqualFold(expr.Callee, "System.assertEquals") && len(expr.Args) == 2 {
			if _, bound := scope.lookup("System"); !bound {
				receiverType := resolveNestedTypeName(model, typ.Name, "System")
				if d, rejected := semaTestCallDiagnostic(typ, receiverType, "assertEquals", callArgTypes(), bodyOffset+pos, bodyOffset+pos+len(expr.Callee), source, model); rejected {
					return []diagnostic.Diagnostic{d}
				}
			}
		}
		return nil
	}
	// The qualified namespace receiver can exit through the
	// permissive dotted-name path before the ordinary DML contract check.
	if receiver, method, ok := calleeReceiver, calleeMethod, calleeQualified; ok && strings.EqualFold(receiver, "Datacloud.FindDuplicates") {
		root, _, _ := strings.Cut(receiver, ".")
		_, scoped := scope.lookup(root)
		rootMembers, rootType := model.lookup(normalizeName(root))
		members, projectType := model.lookup(normalizeName(receiver))
		if !scoped && (!rootType || rootMembers.dependency) && (!projectType || members.dependency) {
			if message := a.semaDMLCallMessage(receiver, method, expr.Args, scope, model, typ); message != "" {
				return []diagnostic.Diagnostic{semaDMLDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)}
			}
		}
	}
	if d, rejected := semaCapturedCacheLocalReceiverDiagnostic(typ, member, expr, scope, bodyOffset+pos, source, model); rejected {
		return []diagnostic.Diagnostic{d}
	}
	if expr.Left == nil && len(expr.NamedArgs) == 0 {
		if receiver, method, ok := calleeReceiver, calleeMethod, calleeQualified; ok && !scope.hasNonFieldBinding(receiver) {
			if d, rejected := semaCacheLexicalRequestCall(typ, member, receiver, method, expr.Callee, len(expr.Args), bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source, model); rejected {
				return []diagnostic.Diagnostic{d}
			}
		}
	}
	if d, rejected := a.semaIRShadowReceiverMissingMethod(typ, member, expr, scope, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source, model); rejected {
		return []diagnostic.Diagnostic{d}
	}
	// Resolve a constant's enum owner before permissive dotted/static-value
	// fallbacks can accept the call without checking the method.
	if receiver, method, ok := calleeReceiver, calleeMethod, calleeQualified; ok {
		if diagnostics, handled := a.checkIREnumConstantCall(typ, member, receiver, method, expr.Args, scope, pos, bodyOffset, source, model); handled {
			return diagnostics
		}
	}
	// C034's named control declares the enum inside the test class. Resolve
	// this static enum receiver before a bare-name fallback can accept it.
	if receiver, method, ok := calleeReceiver, calleeMethod, calleeQualified; ok && !scope.hasNonFieldBinding(receiver) && (strings.EqualFold(method, "values") || strings.EqualFold(method, "valueOf")) {
		receiverType := resolveNestedTypeName(model, typ.Name, receiver)
		if members, ok := model.lookupName(receiverType); ok && members.kind == apexast.DeclarationEnum && !members.platform {
			if sig, ok := semaEnumMethodSignature(model, receiverType, method); ok {
				argTypes := callArgTypes()
				if !semaArgsMatchAny(sig.params, argTypes, model) {
					d := collectionCallDiagnostic(typ, member, method, len(expr.Args), bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source)
					d.NativeMessage = missingMethodText(model, method, argTypes, receiverType)
					return []diagnostic.Diagnostic{d}
				}
				return nil
			}
		}
	}
	if scope.anonymous && !rootScoped && strings.EqualFold(calleeReceiver, anonymousLocalTypeName) {
		argTypes := callArgTypes()
		methods := resolveMemberMethods(model, typ.Name, calleeMethod)
		if _, found, ambiguous := bestResolvedMemberByArgTypes(methods, argTypes, model); !found && !ambiguous && !semaArgTypesContainUnknown(argTypes) {
			d := unknownCallDiagnostic(typ, member, expr.Callee, bodyOffset+pos, bodyOffset+pos+len(expr.Callee), source)
			d.NativeMessage = missingMethodText(model, calleeMethod, argTypes, "anon")
			return []diagnostic.Diagnostic{d}
		}
	}
	// Keep this pre-resolution guard for rejected qualified platform receivers.
	// The later platform path is shared, but unknown dotted receivers can exit
	// through permissive fallback before it is reached.
	if receiver, method, ok := calleeReceiver, calleeMethod, calleeQualified; ok && !scope.hasNonFieldBinding(receiver) && !semaProjectTypeShadowsPlatform(model, receiver) && semaLexicalShadowingInner(model, typ.Name, receiver) == "" {
		if strings.EqualFold(receiver, "EventBus") && strings.EqualFold(method, "publish") {
			if items := semaUnavailableFileEventPublishDiagnostics(typ, expr.Args, bodyOffset, source, model); len(items) != 0 {
				return items
			}
		}
		argTypes := callArgTypes()
		if message := semaPlatformEventCallMessage(receiver, method, "class", argTypes, model, typ); message != "" {
			diagnostics := semaPlatformEventCallDiagnostics(typ, message, expr, bodyOffset+pos, bodyOffset, source)
			// The scalar non-event captures locate the error on publish.
			if message == "Argument must be a Platform Event sObject type." && len(argTypes) == 1 &&
				semaDMLConcreteRecordType(argTypes[0], model) && (typ.EffectiveAPIVersion == "62.0" || typ.EffectiveAPIVersion == "67.0") {
				start := bodyOffset + expr.Pos
				if end := semaCallTokenEnd(source, start, method); end > start {
					diagnostics[0].Range = semaRange(source, start, end)
					diagnostics[0].HasNativeTokenRange = true
				}
			}
			return diagnostics
		}
		root, _, _ := strings.Cut(receiver, ".")
		if _, scoped := scope.lookup(root); !scoped {
			// Keep the typed, explicitly qualified factory on its observed
			// availability path before resolving the ordinary dotted receiver.
			if strings.EqualFold(receiver, "System.Database") && observedPaginationSourceCallCandidate(typ, member, receiver, method, "class", model) &&
				observedPaginationSourceCall(typ, member, receiver, method, callArgTypes(), model.cursorCountReceiver || len(expr.Args) == 2 && paginationSystemMode(expr.Args[1], scope, typ.Name, model), "class", model) {
				return nil
			}
			if message := a.semaAutomationCallMessage(receiver, method, expr.Args, scope, model, typ.Name); message != "" {
				return []diagnostic.Diagnostic{semaAutomationDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)}
			}
		}
		if d, rejected := semaMessagingMethodDiagnostic(typ, receiver, method, callArgTypes(), model, bodyOffset+pos, bodyOffset+pos+len(expr.Callee), source); rejected {
			return []diagnostic.Diagnostic{d}
		}
		if d, hidden := a.hiddenPlatformReference(typ, receiver, max(pos, int(expr.NamePos)), bodyOffset, source, model); hidden && !scope.rootBound(receiver) {
			return []diagnostic.Diagnostic{d}
		}
		if hidden := semaHTTPReferencedInvisibleType(receiver, model); hidden != "" {
			return []diagnostic.Diagnostic{semaHTTPDiagnostic(typ, "Type is not visible: "+hidden, bodyOffset+pos, bodyOffset+pos+len(expr.Callee), source)}
		}
		if message := semaJobArgumentMessage(receiver, method, expr.Args, callArgTypes(), model); message != "" {
			return []diagnostic.Diagnostic{semaAsyncDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)}
		}
		if semaAsyncCallCandidate(receiver, method) {
			if message := semaAsyncCallMessage(receiver, method, callArgTypes()); message != "" {
				return []diagnostic.Diagnostic{semaAsyncDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)}
			}
		}
		if !scope.anonymous && len(expr.Args) == 2 && expr.Args[1].Kind == ir.ExprLiteral &&
			strings.EqualFold(method, "join") && (strings.EqualFold(receiver, "String") || strings.EqualFold(receiver, "System.String")) {
			if d := savedJoinSeparatorDiagnostic(typ, source, bodyOffset+expr.Pos+len(method)); d != nil {
				return []diagnostic.Diagnostic{*d}
			}
		}
		if d, rejected := a.checkIRStringJoinSetStaticCall(typ, member, expr, scope, bodyOffset, source, model); rejected {
			return []diagnostic.Diagnostic{d}
		}
		if (scope.anonymous || semaNamedApexSourceType(typ)) && len(expr.Args) == 3 &&
			strings.EqualFold(method, "createExternalUserAsync") && apexversion.Before(typ.EffectiveAPIVersion, 54) &&
			(strings.EqualFold(receiver, "Network") || strings.EqualFold(receiver, "System.Network")) {
			receiverType := resolveNestedTypeName(model, typ.Name, receiver)
			receiverMembers, resolved := model.lookupName(receiverType)
			platformReceiver := receiverMembers.platform
			if (!resolved || receiverMembers.sobject) && model.state.platform != nil && model.state.platform.platform != nil {
				// The catalog can resolve the System alias even when member
				// lookup found the same-named standard SObject or no alias.
				key := normalizeName(semaCanonicalPlatformAlias(receiverType))
				_, platformReceiver = model.state.platform.platform.symbolForKey(key)
			}
			if _, bound := scope.lookup(root); !bound && platformReceiver {
				const message = "Method not added until version 54.0: createExternalUserAsync"
				start := bodyOffset + expr.Pos
				return []diagnostic.Diagnostic{atNativeToken(typ, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA028", File: typ.File,
					Message: message, NativeMessage: message, Range: semaRange(source, start, start+len(method))}, source, start)}
			}
		}
		if !scope.anonymous && len(expr.Args) == 0 && semaSalesforceBaseURLRemoved(typ.EffectiveAPIVersion, receiver, method) && semaNamedApexSourceType(typ) {
			d := semaSalesforceBaseURLRemovalDiagnostic(typ, bodyOffset+expr.Pos, source)
			return []diagnostic.Diagnostic{atExpressionToken(typ, d, source, bodyOffset, expr.Pos)}
		}
		if semaAPI67RejectedPlatformCallAtVersion(typ.EffectiveAPIVersion, receiver, method, "class") || (strings.EqualFold(method, "validateKeys") && semaAPI67RejectedPlatformCallArgs(typ.EffectiveAPIVersion, receiver, method, callArgTypes())) {
			return []diagnostic.Diagnostic{valueCollectionCallDiagnostic(unsupportedLocalFeatureDiagnostic(typ, member, receiver+"."+method, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source), receiver, method, callArgTypes(), model)}
		}
		// C033/C035: namespaced platform types can reach the dotted fallback
		// before ordinary call validation. A bound namespace is a value receiver
		// instead (K080/K081), even for anonymous root declarations.
		if _, reports := semaReportsTypeName(receiver, model); reports {
			root, _, _ := strings.Cut(receiver, ".")
			_, bound := scope.lookup(root)
			rootType := resolveNestedTypeName(model, typ.Name, root)
			if rootMembers, ok := model.lookup(normalizeName(rootType)); ok && !rootMembers.platform {
				bound = true
			}
			if !bound {
				if d, rejected := semaReportsCallDiagnostic(typ, member, receiver, method, callArgTypes(), "class", bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source, model); rejected {
					return []diagnostic.Diagnostic{d}
				}
			}
		}
	}
	// Field validation depends on the record reference, not its primitive value.
	if message := a.safeFieldAddErrorMessage(typ, expr, scope, model); message != "" {
		return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+len("addError"), source)}
	}
	if a.semaIRSObjectFieldAddError(expr, scope, model, typ.Name) {
		return nil
	}
	// A scoped field path supplies the value receiver before static-type
	// fallbacks can interpret its first component as an SObject name.
	if receiver, method, ok := calleeReceiver, calleeMethod, calleeQualified; ok && strings.Contains(receiver, ".") {
		root, _, _ := strings.Cut(receiver, ".")
		if _, scoped := scope.lookup(root); scoped {
			valueType := a.inferIRExprType(ir.Expr{Kind: ir.ExprVariable, Name: receiver}, scope, model, typ.Name)
			if diagnostics, handled := a.checkIRPlatformCall(typ, member, valueType, method, expr, scope, pos, bodyOffset, source, model, "instance"); handled {
				return diagnostics
			}
		}
	}
	if calleeQualified && expr.Left == nil && strings.Contains(calleeReceiver, ".") {
		valueType := a.inferIRExprType(ir.Expr{Kind: ir.ExprVariable, Name: calleeReceiver}, scope, model, typ.Name)
		if d, rejected := a.savedSourceReceiverMissingMethod(typ, member, expr, valueType, calleeMethod, scope, bodyOffset+pos, bodyOffset, source, model); rejected {
			return []diagnostic.Diagnostic{d}
		}
	}
	receiverType := typ.Name
	method := expr.Callee
	explicitReceiver := false
	classLiteralReceiver := false
	platformClassReceiver := false
	projectClassReceiver := false
	lexicalShadowReceiver := false
	if expr.Left != nil {
		explicitReceiver = true
		inferred := a.inferIRExprType(*expr.Left, scope, model, typ.Name)
		if model.checkedReceiver != nil {
			*model.checkedReceiver = checkedReceiver{expr: expr.Left, typ: inferred}
		}
		if inferred == "" {
			return nil
		}
		receiverType = inferred
	}
	if receiver, callee, ok := rawReceiver, rawMethod, rawQualified; ok {
		explicitReceiver = true
		method = callee
		if receiverExpr, methodName, ok := calleeReceiver, calleeMethod, calleeQualified; ok {
			_, receiverScoped := scope.lookup(receiverExpr)
			// A matching instance overload on an inherited static cannot
			// supply arguments the platform method does not take.
			// NATIVE inherited_receiver/org.tsv:2-17 saved 50.0, 62.0, 67.0, 68.0
			if receiverScoped && expr.Left == nil && !strings.Contains(receiverExpr, ".") &&
				a.inheritedStaticType(typ, member, receiverExpr, true, scope, model) {
				if platform, found := model.lookupName(receiverExpr); found && platform.platform {
					receiverExpr, receiverScoped = semaCanonicalPlatformAlias(platform.name), false
				}
			}
			if !receiverScoped && semaKnownPlatformTypeReceiver(receiverExpr) && !semaProjectTypeShadowsPlatform(model, receiverExpr) && semaLexicalShadowingInner(model, typ.Name, receiverExpr) == "" {
				if _, ok := semaPlatformMethodSignatureForMode(model, receiverExpr, methodName, "class"); ok {
					receiverType = receiverExpr
					method = methodName
					platformClassReceiver = true
				}
			}
		}
		if !platformClassReceiver {
			if classMethod, ok := semaClassLiteralMethod(expr.Callee); ok {
				receiverType = "Type"
				method = classMethod
				classLiteralReceiver = true
			} else {
				switch {
				case strings.EqualFold(receiver, "this"):
					receiverType = typ.Name
				case strings.EqualFold(receiver, "super"):
					if members, ok := model.lookup(normalizeName(typ.Name)); ok {
						receiverType = members.superClass
					}
				default:
					if lookupName, ok := semaStaticContextTypeReceiver(
						model,
						typ,
						member,
						receiver,
						method,
						scope.hasNonFieldBinding(receiver),
					); ok {
						receiverType = lookupName
						projectClassReceiver = true
					} else if scoped, ok := scope.lookup(receiver); ok {
						receiverType = scoped
					} else if nested := semaLexicalCallReceiver(model, typ.Name, receiver, method); nested != "" {
						// A dotted value path (Type.B.name()) is an enum or field
						// value, never a static call on the inner type.
						if strings.Contains(method, ".") {
							return nil
						}
						receiverType = nested
						projectClassReceiver = true
						lexicalShadowReceiver = true
					} else if members, ok := model.lookup(normalizeName(receiver)); ok {
						if !semaPlatformReceiverSpellingMatches(receiver, members) {
							return nil
						}
						receiverType = receiver
					} else if enum := semaLexicalSourceInnerEnum(model, typ.Name, receiver); enum != "" && !strings.Contains(method, ".") {
						receiverType = enum
						projectClassReceiver = true
					} else if a.hasKnown(receiver) {
						return nil
					} else {
						receiverExpr := calleeReceiver
						// A namespace need not have its own symbol. Resolve both
						// qualified types and static field values rooted in them.
						if model.hasName(resolveNestedTypeName(model, typ.Name, receiverExpr)) {
							return nil
						}
						if semaIRStaticValueReceiver(model, typ.Name, receiverExpr) {
							return nil
						}
						if semaIRUnresolvedDeclaredReceiver(a, typ.Name, receiverExpr, scope, model) || semaQualifiedCallReceiverKnown(a, typ.Name, receiverExpr, scope, model, typ.EffectiveAPIVersion) {
							return nil
						}
						d := unknownCallDiagnostic(typ, member, expr.Callee, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)
						d.NativeMessage = "Variable does not exist: " + semaUnresolvedCallReceiver(model, typ.Name, receiverExpr)
						a.semaAbsentQualifierReceiverCaret(&d, typ, member, expr, receiverExpr, scope, bodyOffset, source, model)
						return []diagnostic.Diagnostic{d}
					}
				}
			}
		}
	}
	if strings.HasPrefix(method, "__safe_call:") {
		method = strings.TrimPrefix(method, "__safe_call:")
	}
	if strings.EqualFold(receiverType, "AggregateResult") && strings.EqualFold(method, "get") && len(expr.Args) == 1 && !semaProjectTypeShadowsPlatform(model, receiverType) {
		argType := a.inferIRExprType(expr.Args[0], scope, model, typ.Name)
		message := ""
		switch strings.ToLower(argType) {
		case "null":
			message = "Ambiguous method signature: void get(NULL)"
		case "integer":
			message = "Method does not exist or incorrect signature: void get(Integer) from the type AggregateResult"
		}
		if message != "" {
			return []diagnostic.Diagnostic{{Severity: diagnostic.Error, Code: "GLADESEMA_CALL", Message: message, File: typ.File, Range: semaRange(source, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)))}}
		}
	}
	if receiverType == "" {
		return nil
	}
	if message := a.semaAutomationCallMessage(receiverType, method, expr.Args, scope, model, typ.Name); message != "" {
		return []diagnostic.Diagnostic{semaAutomationDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)}
	}
	if name := semaDMLHiddenType(typ.EffectiveAPIVersion, receiverType, model); name != "" {
		start, end, ok := semaIRNameSpan(source, bodyOffset+pos, expr.Callee)
		if !ok {
			start = bodyOffset + expr.Pos
			end = start + len(method)
		}
		return []diagnostic.Diagnostic{nestedTypeVisibilityDiagnostic(typ, "Type is not visible: "+name, semaRange(source, start, end))}
	}
	if message := a.semaDMLCallMessage(receiverType, method, expr.Args, scope, model, typ); message != "" {
		return []diagnostic.Diagnostic{semaDMLDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)}
	}
	if semaSystemRunAsBlockCall(receiverType, method, expr.Callee, expr.Args) {
		return nil
	}
	receiverMode := "implicit"
	if explicitReceiver {
		receiverMode = "instance"
		if platformClassReceiver || projectClassReceiver {
			receiverMode = "class"
		}
		if expr.Left != nil && semaIRExprLooksLikeTypeReceiver(*expr.Left, scope, model) {
			receiverMode = "class"
		}
		if receiver, ok := rawReceiver, rawQualified; ok && !classLiteralReceiver {
			if _, scoped := scope.lookup(receiver); !scoped {
				if members, ok := model.lookup(normalizeName(receiver)); ok && semaPlatformReceiverSpellingMatches(receiver, members) {
					receiverMode = "class"
				}
			}
		}
	}
	// These concrete platform receivers have an enumerated instance surface.
	// A missing member is a compiler error even when the receiver is a fluent call.
	if receiverMode == "instance" && (strings.EqualFold(receiverType, "System.Address") || strings.EqualFold(receiverType, "CartExtension.CartDeliveryGroup")) {
		if receiver, ok := model.lookupName(receiverType); ok && receiver.platform {
			if _, found := semaPlatformMethodSignatureForMode(model, receiverType, method, receiverMode); !found && len(resolveMemberMethods(model, receiverType, method)) == 0 {
				start := bodyOffset + expr.Pos
				d := semaShadowMissingMethod(typ, member, expr.Callee, method, receiverType, callArgTypes(), start, start+len(method), source)
				return []diagnostic.Diagnostic{d}
			}
		}
	}
	if !scope.anonymous && receiverMode == "instance" && len(expr.Args) == 0 &&
		strings.EqualFold(receiverType, "commerce_inventory.UpsertItemReservationRequest") &&
		strings.EqualFold(method, "getAssociatedProducts") && (apexversion.Range{Since: 50, Until: 62}).Allows(typ.EffectiveAPIVersion) {
		if receiver, ok := model.lookupName(receiverType); ok && receiver.platform {
			const message = "Method not added until version 62.0: getAssociatedProducts"
			start := bodyOffset + expr.Pos
			return []diagnostic.Diagnostic{{Severity: diagnostic.Error, Code: "GLADESEMA028", File: typ.File,
				Message: message, NativeMessage: message, Range: semaRange(source, start, start+len(method)), HasNativeTokenRange: true}}
		}
	}
	// Public Apex exposes getSObjectType on the describe result. The VM's
	// internal forwarding on a Schema.SObjectType token is a separate path.
	if receiverMode == "instance" && len(expr.Args) == 0 && strings.EqualFold(method, "getSObjectType") &&
		strings.EqualFold(semaCanonicalPlatformAlias(receiverType), "Schema.SObjectType") {
		if receiver, _, known := semaLookupTypeMembers(model, receiverType); known && receiver.platform {
			item := unknownCallDiagnostic(typ, member, expr.Callee, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)
			item.NativeMessage = fmt.Sprintf("Method does not exist or incorrect signature: void %s() from the type Schema.SObjectType", method)
			return []diagnostic.Diagnostic{item}
		}
	}
	if explicitReceiver && len(expr.Args) == 0 && strings.EqualFold(method, "recalculateFormulas") &&
		!apexversion.Before(typ.EffectiveAPIVersion, 57) && semaRecalcReceiverIsRecord(receiverType, model) {
		// NATIVE SObject.recalculateFormulas() is rejected as deprecated from API 57
		// g2p_address/org.tsv:180 methods_anon 57.0
		return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, "SObject.recalculateFormulas() is deprecated as of API version 57.0. Use Formula.recalculateFormulas() instead", bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)}
	}
	if semaAddressRecordCallCandidate(receiverType, method, model) {
		if d, rejected := semaAddressRecordCallDiagnostic(typ, member, receiverType, method, callArgTypes(), bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source); rejected {
			return []diagnostic.Diagnostic{d}
		}
	}
	if receiverDependencyRejectionAPI(typ) && len(receiverDependencyCallPeers(typ, receiverType, expr.Callee, model)) != 0 {
		if d, rejected := receiverDependencyCallDiagnostic(typ, member, receiverType, method, expr.Callee, receiverMode, callArgTypes(), bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source, model); rejected {
			return []diagnostic.Diagnostic{d}
		}
	}
	// Project enums have their own static signatures even though
	// their declarations shadow the permissive platform-call fallback.
	if members, ok := model.lookup(normalizeName(receiverType)); ok && members.kind == apexast.DeclarationEnum && !members.platform && receiverMode == "class" && (strings.EqualFold(method, "values") || strings.EqualFold(method, "valueOf")) {
		if sig, ok := semaEnumMethodSignature(model, receiverType, method); ok {
			argTypes := callArgTypes()
			if !semaArgsMatchAny(sig.params, argTypes, model) {
				d := collectionCallDiagnostic(typ, member, method, len(expr.Args), bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source)
				d.NativeMessage = missingMethodText(model, method, argTypes, receiverType)
				return []diagnostic.Diagnostic{d}
			}
			return nil
		}
	}
	if d, handled := semaSearchCallDiagnostic(typ, receiverType, method, callArgTypes(), receiverMode, bodyOffset+pos, source, model); handled {
		if d != nil {
			return []diagnostic.Diagnostic{*d}
		}
		return nil
	}
	// Instance receivers can bypass checkIRPlatformCall through its permissive
	// fallback after IR infers their platform type, so guard that path here.
	if semaGovernorCallCandidate(receiverType, method, model) {
		if message := semaGovernorCallMessage(typ.EffectiveAPIVersion, receiverType, method, callArgTypes(), model, receiverMode); message != "" {
			return []diagnostic.Diagnostic{semaGovernorDiagnostic(typ, "GLADESEMA009", message, bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source)}
		}
	}
	if _, reports := semaReportsTypeName(receiverType, model); reports {
		if d, rejected := semaReportsCallDiagnostic(typ, member, receiverType, method, callArgTypes(), receiverMode, bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source, model); rejected {
			return []diagnostic.Diagnostic{d}
		}
	}
	if semaQueryLocatorCall(receiverType, method) {
		if d, rejected := semaQueryLocatorCallDiagnostic(typ, receiverType, method, callArgTypes(), bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source, model); rejected {
			return []diagnostic.Diagnostic{d}
		}
	}
	if _, cache := semaPlatformCacheTypeName(receiverType, model); cache {
		if d, rejected := semaPlatformCacheCallDiagnostic(typ, receiverType, method, callArgTypes(), receiverMode, bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source, model); rejected {
			return []diagnostic.Diagnostic{d}
		}
	}
	if d, rejected := semaHTTPMethodDiagnostic(typ, receiverType, method, callArgTypes(), model, receiverMode, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source); rejected {
		return []diagnostic.Diagnostic{atExpressionToken(typ, d, source, bodyOffset, expr.Pos)}
	}
	if d, rejected := semaTestCallDiagnostic(typ, receiverType, method, callArgTypes(), bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source, model); rejected {
		return []diagnostic.Diagnostic{d}
	}
	if d, rejected := semaMessagingMethodDiagnostic(typ, receiverType, method, callArgTypes(), model, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source); rejected {
		return []diagnostic.Diagnostic{d}
	}
	if message := semaPlatformEventCallMessage(receiverType, method, receiverMode, callArgTypes(), model, typ); message != "" {
		return semaPlatformEventCallDiagnostics(typ, message, expr, bodyOffset+pos, bodyOffset, source)
	}
	if strings.EqualFold(receiverType, "Finalizer") || strings.EqualFold(receiverType, "System.Finalizer") {
		if message := semaFinalizerCallMessage(receiverType, method, callArgTypes(), model); message != "" {
			return []diagnostic.Diagnostic{semaAsyncDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)}
		}
	}
	if semaAsyncCallCandidate(receiverType, method) && !semaProjectTypeShadowsPlatform(model, receiverType) {
		if message := semaAsyncCallMessage(receiverType, method, callArgTypes()); message != "" {
			return []diagnostic.Diagnostic{semaAsyncDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)}
		}
	}
	if !semaProjectTypeShadowsPlatform(model, receiverType) && semaNumericCallRejected(receiverType, method, expr.Args) {
		return []diagnostic.Diagnostic{valueCollectionCallDiagnostic(collectionCallDiagnostic(typ, member, method, len(expr.Args), bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source), receiverType, method, callArgTypes(), model)}
	}
	if !semaProjectTypeShadowsPlatform(model, receiverType) && semaAPI67RejectedPlatformCallAtVersion(typ.EffectiveAPIVersion, receiverType, method, receiverMode) {
		return []diagnostic.Diagnostic{valueCollectionCallDiagnostic(unsupportedLocalFeatureDiagnostic(typ, member, receiverType+"."+method, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source), receiverType, method, callArgTypes(), model)}
	}
	if !semaProjectTypeShadowsPlatform(model, receiverType) {
		argTypes := callArgTypes()
		if semaAPI67RejectedPlatformCallArgs(typ.EffectiveAPIVersion, receiverType, method, argTypes) {
			if semaStringJoinSetUnavailable(typ.EffectiveAPIVersion, receiverType, method, argTypes) {
				return []diagnostic.Diagnostic{stringJoinSetCallDiagnostic(typ, member, method, argTypes, bodyOffset+expr.Pos, source)}
			}
			item := collectionCallDiagnostic(typ, member, method, len(expr.Args), bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source)
			return []diagnostic.Diagnostic{valueCollectionCallDiagnostic(item, receiverType, method, argTypes, model)}
		}
	}
	if !semaProjectTypeShadowsPlatform(model, receiverType) &&
		strings.EqualFold(semaCanonicalPlatformAlias(receiverType), "Database") &&
		strings.EqualFold(method, "getQueryLocator") &&
		len(expr.Args) > 0 && expr.Args[0].Kind != ir.ExprSOQL {
		argType := a.inferIRExprType(expr.Args[0], scope, model, typ.Name)
		argBase, _ := semaGenericBaseAndArgs(argType)
		if strings.EqualFold(argBase, "List") || strings.EqualFold(argType, "Database.QueryResult") {
			return []diagnostic.Diagnostic{{
				Severity: diagnostic.Error,
				Code:     "GLADESEMA009",
				Message:  "Argument must be an inline query",
				File:     typ.File,
				Range:    semaRange(source, bodyOffset+pos, bodyOffset+pos+max(1, len(method))),
			}}
		}
	}
	if message := semaPaymentMethodMessage(typ.EffectiveAPIVersion, receiverType, method, callArgTypes()); message != "" {
		start := bodyOffset + expr.Pos
		return []diagnostic.Diagnostic{atNativeToken(typ, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA028", File: typ.File,
			Message: message, NativeMessage: message, Range: semaRange(source, start, start+len(method))}, source, start)}
	}
	if diagnostics, handled := a.checkIRVisualforceCall(typ, expr, receiverType, method, receiverMode, scope, model, bodyOffset+pos, source); handled {
		return diagnostics
	}
	if strings.EqualFold(semaCanonicalPlatformAlias(receiverType), "String") && strings.EqualFold(method, "valueOf") {
		if diag, rejected := a.unresolvedIRStringValueOfDiagnostic(typ, member, receiverType, method, callArgTypes(), bodyOffset+pos, source, model); rejected {
			return []diagnostic.Diagnostic{diag}
		}
	}
	// Generic collection signatures carry the receiver's element/key types.
	// Generated Object overloads cannot erase those types before validation.
	if strings.HasSuffix(strings.ToLower(receiverType), "exception") {
		if d, rejected := exceptionCallDiagnostic(typ, receiverType, method, callArgTypes(), model, bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source); rejected {
			return []diagnostic.Diagnostic{d}
		}
	}
	if !semaProjectTypeShadowsPlatform(model, receiverType) {
		if diagnostics, handled := a.checkIRCollectionCall(typ, member, receiverType, method, expr, scope, pos, bodyOffset, source, model); handled {
			return diagnostics
		}
	}
	// Native provenance R023/C023: check the explicitly selected platform
	// receiver before canonical catalog owners can resolve to a project shadow.
	if semaHasLowerPrefix(receiverType, "system.") && strings.Count(receiverType, ".") > 1 {
		if diagnostics, handled := a.checkIRPlatformCall(typ, member, receiverType, method, expr, scope, pos, bodyOffset, source, model, receiverMode); handled {
			return diagnostics
		}
	}
	candidates := preferResolvedMethodsByReceiverMode(resolveMemberMethods(model, receiverType, method), receiverMode)
	if !explicitReceiver {
		candidates = resolveImplicitMemberMethods(model, receiverType, method)
	}
	if len(candidates) == 0 && explicitReceiver {
		candidates = semaEnclosingStaticMethods(model, receiverType, method, receiverMode)
	}
	if len(candidates) == 0 {
		if semaCallMayBelongToMissingSuperclass(model, typ, expr.Callee, receiverMode, receiverType) {
			return nil
		}
		if d, rejected := a.savedSourceReceiverMissingMethod(typ, member, expr, receiverType, method, scope, bodyOffset+pos, bodyOffset, source, model); rejected {
			return []diagnostic.Diagnostic{d}
		}
		if selected, rejected := semaInnerReceiverMissingMethodType(receiverType, method, model, expr.Left != nil && expr.Left.Kind == ir.ExprCall && strings.HasPrefix(expr.Left.Callee, "new:")); rejected {
			d := semaShadowMissingMethod(typ, member, expr.Callee, method, selected, callArgTypes(), bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)
			return []diagnostic.Diagnostic{d}
		}
		// A lexical inner type shadows the platform type it is named after; a
		// missing method cannot fall back to the platform signature.
		if !lexicalShadowReceiver && expr.Left == nil && !strings.Contains(method, ".") {
			// A missing static method on a lexical inner enum has no platform
			// fallback (testdata/inner_error_order/org.tsv). Methods
			// every enum declares keep their existing resolution.
			if receiver, ok := rawReceiver, rawQualified; ok {
				if _, scoped := scope.lookup(receiver); !scoped {
					if enum := semaLexicalSourceInnerEnum(model, typ.Name, receiver); enum != "" && !semaEnumTypeHasMethod(model, enum, method) {
						receiverType = enum
						lexicalShadowReceiver = true
					}
				}
			}
		}
		if lexicalShadowReceiver {
			return []diagnostic.Diagnostic{semaShadowMissingMethod(typ, member, expr.Callee, method, receiverType, callArgTypes(), bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)}
		}
		// C003/C004 capture only a receiver named by the callee path. A chained
		// or indexed receiver typed from a platform return keeps canonical flow.
		if expr.Left == nil {
			if d, rejected := semaShadowMissingMethodDiagnostic(typ, member, receiverType, method, expr.Callee, callArgTypes(), bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source, model); rejected {
				return []diagnostic.Diagnostic{d}
			}
		}
		if diagnostics, handled := a.checkIRPlatformCall(typ, member, receiverType, method, expr, scope, pos, bodyOffset, source, model, receiverMode); handled {
			return diagnostics
		}
		if diagnostics, handled := a.checkIRCollectionCall(typ, member, receiverType, method, expr, scope, pos, bodyOffset, source, model); handled {
			return diagnostics
		}
	}
	if len(candidates) == 0 && !strings.Contains(expr.Callee, ".") && bodyOffset >= 0 && bodyOffset <= len(source) {
		if chainedReceiver, chainedMethod, ok := semaChainedCallReceiverNear(source[bodyOffset:], pos, method, model.frozen(scope.flat()), model, typ.Name); ok && strings.EqualFold(chainedMethod, method) {
			receiverType = chainedReceiver
			explicitReceiver = true
			receiverMode = "instance"
			candidates = preferResolvedMethodsByReceiverMode(resolveMemberMethods(model, receiverType, method), receiverMode)
			argTypes := callArgTypes()
			if candidate, ok, _ := bestResolvedMemberByArgTypes(candidates, argTypes, model); ok && !semaResolvedMembersAllPlatformBacked(model, candidates) {
				if staticDiagnostic, blocked := checkSemaStaticAccessWithModel(typ, member, expr.Callee, candidate, receiverMode, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source, model); blocked {
					return []diagnostic.Diagnostic{staticDiagnostic}
				}
				if visibilityDiagnostic, blocked := checkSemaMemberAccess(typ, member, expr.Callee, candidate, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source, model); blocked {
					return []diagnostic.Diagnostic{visibilityDiagnostic}
				}
				return nil
			}
			if diagnostics, handled := a.checkIRPlatformCall(typ, member, receiverType, method, expr, scope, pos, bodyOffset, source, model, "instance"); handled {
				return diagnostics
			}
			if diagnostics, handled := a.checkIRCollectionCall(typ, member, receiverType, method, expr, scope, pos, bodyOffset, source, model); handled {
				return diagnostics
			}
		}
	}
	if len(candidates) == 0 {
		if d, rejected := a.savedCollectionMissingMethod(typ, member, expr, receiverType, method, scope, bodyOffset, source, model); rejected {
			return []diagnostic.Diagnostic{d}
		}
		if semaKnownAddressValueCall(expr.Callee) {
			return nil
		}
		if strings.Contains(expr.Callee, ".") {
			receiverExpr := expr.Callee
			methodName := method
			if lastDot := strings.LastIndex(expr.Callee, "."); lastDot > 0 && lastDot < len(expr.Callee)-1 {
				receiverExpr = expr.Callee[:lastDot]
				methodName = expr.Callee[lastDot+1:]
			}
			if semaExternalPackageSObjectFieldPath(receiverExpr, scope.flat(), model) {
				return nil
			}
			if semaCallReceiverEntersDependencyType(model, typ.Name, receiverExpr, scope) {
				return nil
			}
			receiverTyp := inferSemaFieldAccessType(receiverExpr, model.frozen(scope.flat()), model)
			if receiverTyp == "" {
				receiverParts := strings.Split(receiverExpr, ".")
				if len(receiverParts) > 0 && strings.HasSuffix(normalizeName(receiverParts[len(receiverParts)-1]), "address") {
					receiverTyp = "Address"
				}
			}
			if receiverTyp != "" {
				receiverMode := "instance"
				if semaReceiverExprLooksLikeType(receiverExpr, scope, model) {
					receiverMode = "class"
				}
				if diagnostics, handled := a.checkIRPlatformCall(typ, member, receiverTyp, methodName, expr, scope, pos, bodyOffset, source, model, receiverMode); handled {
					return diagnostics
				}
				if diagnostics, handled := a.checkIRCollectionCall(typ, member, receiverTyp, methodName, expr, scope, pos, bodyOffset, source, model); handled {
					return diagnostics
				}
				if semaValueTypeKnownAtVersion(a, model, typ.Name, receiverTyp, typ.EffectiveAPIVersion) {
					return nil
				}
			}
		}
		if semaRelationshipCollectionMethod(expr.Callee, method) {
			return nil
		}
		if semaKnownFluentHelperMethod(method) {
			return nil
		}
		if expr.Left == nil && strings.Count(expr.Callee, ".") != 1 && semaSourceHasDottedCall(source, method) {
			return nil
		}
		if explicitReceiver && semaValueTypeKnownAtVersion(a, model, typ.Name, receiverType, typ.EffectiveAPIVersion) {
			return nil
		}
		if semaCallMayBelongToMissingSuperclass(model, typ, expr.Callee, receiverMode, receiverType) {
			return nil
		}
		d := unknownCallDiagnostic(typ, member, expr.Callee, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)
		d = valueCollectionCallDiagnostic(d, receiverType, method, callArgTypes(), model)
		return []diagnostic.Diagnostic{a.paginationFactoryDiagnostic(d, typ, receiverType, method, receiverMode, expr.Args, scope, model)}
	}
	argTypes := callArgTypes()
	if candidate, ok, ambiguous := bestResolvedMemberByArgTypes(candidates, argTypes, model); ok {
		if staticDiagnostic, blocked := checkSemaStaticAccessWithModel(typ, member, expr.Callee, candidate, receiverMode, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source, model); blocked {
			if lexicalShadowReceiver {
				staticDiagnostic = semaLexicalShadowStaticAccessNative(staticDiagnostic, candidate, receiverMode)
			}
			return []diagnostic.Diagnostic{staticDiagnostic}
		}
		if d, blocked := checkSemaMemberAccess(typ, member, expr.Callee, candidate, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source, model); blocked {
			if hidden, refused := hiddenClosestMember(d, candidate, candidates, model); refused {
				return []diagnostic.Diagnostic{atCallName(hidden, scope, bodyOffset+expr.Pos, source)}
			}
		}
		return nil
	} else if ambiguous {
		if semaArgTypesContainUnknown(argTypes) {
			return nil
		}
		if semaAmbiguousNewListHelper(method, candidates, argTypes) {
			return nil
		}
		if semaAmbiguousQueryBuilderAdd(method, candidates) {
			return nil
		}
		if semaAmbiguousResolvedSameReturnType(candidates, argTypes) {
			return nil
		}
		if semaKnownFluentHelperMethod(method) {
			return nil
		}
		if message := semaAsyncBatchableAmbiguityMessage(receiverType, method, argTypes, model); message != "" {
			d := semaAsyncDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source)
			return []diagnostic.Diagnostic{atExpressionToken(typ, d, source, bodyOffset, expr.Pos)}
		}
		return []diagnostic.Diagnostic{atCallName(nativeSourceOverloadDiagnostic(ambiguousCallDiagnostic(typ, member, expr.Callee, len(expr.Args), bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source), receiverType, method, argTypes, candidates, model, typ), scope, bodyOffset+expr.Pos, source)}
	}
	if semaResolvedMembersAllPlatformBacked(model, candidates) {
		if diagnostics, handled := a.checkIRPlatformCall(typ, member, receiverType, method, expr, scope, pos, bodyOffset, source, model, receiverMode); handled {
			return diagnostics
		}
		if diagnostics, handled := a.checkIRCollectionCall(typ, member, receiverType, method, expr, scope, pos, bodyOffset, source, model); handled {
			return diagnostics
		}
	}
	if semaObjectMethodName(method) {
		if sig, ok := semaPlatformMethodSignatureForMode(model, receiverType, method, receiverMode); ok {
			argTypes := callArgTypes()
			if semaArgsMatchAny(sig.params, argTypes, model) {
				return nil
			}
		}
	}
	// C012/C018/C019: an expression receiver is already resolved by the IR.
	// A textual dotted call elsewhere cannot excuse its invalid signature.
	if expr.Left == nil && strings.Count(expr.Callee, ".") != 1 && semaSourceHasDottedCall(source, method) {
		return nil
	}
	if semaKnownFluentHelperMethod(method) {
		return nil
	}
	preserveFieldTypes := false
	for i, arg := range expr.Args {
		if arg.Kind == ir.ExprCall && (strings.HasPrefix(arg.Callee, "__field:") || strings.HasPrefix(arg.Callee, "__safe_field:")) && argTypes[i] != "" {
			preserveFieldTypes = true
		}
	}
	if textArgTypes := irVariableTextArgTypes(expr.Args, scope, model); len(textArgTypes) == len(expr.Args) {
		if _, ok, ambiguous := bestResolvedMemberByArgTypes(candidates, textArgTypes, model); ok &&
			(!preserveFieldTypes || !semaArgTypesContainUnknown(textArgTypes)) {
			return nil
		} else if ambiguous && !semaArgTypesContainUnknown(textArgTypes) {
			return []diagnostic.Diagnostic{atCallName(nativeSourceOverloadDiagnostic(ambiguousCallDiagnostic(typ, member, expr.Callee, len(expr.Args), bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source), receiverType, method, textArgTypes, candidates, model, typ), scope, bodyOffset+expr.Pos, source)}
		}
	}
	if sourceArgTypes := irSourceArgTypesForCall(source, bodyOffset+pos, expr.Callee, scope, model); len(sourceArgTypes) == len(expr.Args) {
		// Native provenance C009-C013/C020-C021: an unknown text fallback
		// cannot erase the known final type of an IR field/safe-navigation read.
		if _, ok, ambiguous := bestResolvedMemberByArgTypes(candidates, sourceArgTypes, model); ok &&
			(!preserveFieldTypes || !semaArgTypesContainUnknown(sourceArgTypes)) {
			return nil
		} else if ambiguous && !semaArgTypesContainUnknown(sourceArgTypes) {
			return []diagnostic.Diagnostic{atCallName(nativeSourceOverloadDiagnostic(ambiguousCallDiagnostic(typ, member, expr.Callee, len(expr.Args), bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee)), source), receiverType, method, sourceArgTypes, candidates, model, typ), scope, bodyOffset+expr.Pos, source)}
		}
	}
	// A query literal passed where one SObject is expected is the single-row
	// conversion native accepts (review_round7: MxLog.fmt([SELECT ...]) after a
	// string concatenation reached this path).
	for _, candidate := range candidates {
		if memberApplicableWithIRSOQLSingletonArgs(candidate.member, argTypes, expr.Args, model) {
			return nil
		}
	}
	d := diagnostic.Diagnostic{
		Severity:      diagnostic.Error,
		Code:          "GLADESEMA009",
		NativeMessage: nativeNarrowedBatchableCallRejection(model, candidates, argTypes),
		Message:       fmt.Sprintf("%s %q has no matching overload for call %q with %d argument(s)", member.Kind, member.Name, expr.Callee, len(expr.Args)),
		File:          typ.File,
		Range:         semaRange(source, bodyOffset+pos, bodyOffset+pos+max(1, len(expr.Callee))),
	}
	d = nativeSourceOverloadDiagnostic(d, receiverType, method, argTypes, candidates, model, typ)
	if !scope.anonymous && receiverMode == "class" && strings.HasPrefix(d.NativeMessage, "Method does not exist or incorrect signature: ") {
		start := bodyOffset + expr.Pos
		end := start + len(method)
		// A receiver split from its method by a line break keeps the
		// whole-call range of the captured receiver_split rows.
		if start >= bodyOffset+pos && end <= len(source) && strings.EqualFold(source[start:end], method) &&
			!strings.ContainsAny(source[bodyOffset+pos:start], "\r\n") {
			position := semaPosition(source, start)
			d.NativePosition = &position
			if a.nativeCallTokenRanges {
				d.SavedCallRange = d.Range
				d.Range = semaRange(source, start, end)
				d.HasNativeTokenRange = true
			}
		}
	}
	return []diagnostic.Diagnostic{d}
}

func (a *Analyzer) checkIRStringJoinSetStaticCall(typ typesys.TypeSymbol, member typesys.MemberSymbol, expr ir.Expr, scope irSemaScope, bodyOffset int, source string, model *semaTypeMemberView) (diagnostic.Diagnostic, bool) {
	if expr.Kind != ir.ExprCall || expr.Left != nil || len(expr.Args) != 2 || !apexversion.Before(typ.EffectiveAPIVersion, StringJoinSetMinAPI) {
		return diagnostic.Diagnostic{}, false
	}
	receiver, method, ok := splitSemaMethodPath(expr.Callee)
	if !ok || !strings.EqualFold(method, "join") || !strings.EqualFold(semaCanonicalPlatformAlias(receiver), "String") {
		return diagnostic.Diagnostic{}, false
	}
	root, _, _ := strings.Cut(receiver, ".")
	if _, bound := scope.lookup(root); bound || semaProjectTypeShadowsPlatform(model, receiver) || semaLexicalShadowingInner(model, typ.Name, receiver) != "" {
		return diagnostic.Diagnostic{}, false
	}
	argTypes := irCallArgTypes(a, expr.Args, scope, model, typ.Name)
	if !semaStringJoinSetUnavailable(typ.EffectiveAPIVersion, receiver, method, argTypes) {
		return diagnostic.Diagnostic{}, false
	}
	return stringJoinSetCallDiagnostic(typ, member, method, argTypes, bodyOffset+expr.Pos, source), true
}

func stringJoinSetCallDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, method string, argTypes []string, start int, source string) diagnostic.Diagnostic {
	d := collectionCallDiagnostic(typ, member, method, len(argTypes), start, start+len(method), source)
	// The caller has resolved the platform method. Native names String even
	// when the receiver uses the explicit System namespace.
	d = valueCollectionCallDiagnostic(d, "String", method, argTypes, nil)
	d.HasNativeTokenRange = true
	d.StringJoinSetUnavailable = true
	return d
}

func (a *Analyzer) checkIREnumConstantCall(typ typesys.TypeSymbol, member typesys.MemberSymbol, receiver, method string, args []ir.Expr, scope irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView) ([]diagnostic.Diagnostic, bool) {
	root, _, _ := strings.Cut(receiver, ".")
	if _, bound := scope.lookup(root); bound {
		return nil, false
	}
	enumPath, label, ok := splitSemaMethodPath(receiver)
	if !ok {
		return nil, false
	}
	enumType := resolveNestedTypeName(model, typ.Name, enumPath)
	valueType := semaEnumValuePathType(model, enumType+"."+label)
	if valueType == "" {
		return nil, false
	}
	// Keep the explicit System spelling in native diagnostics; source inner
	// enums use their resolved lexical owner instead.
	displayType := valueType
	if semaExplicitPlatformEnumType(enumPath) {
		displayType = enumPath
	}
	// Look up the bare name first, then the explicit System spelling: a project
	// class with the bare enum name must not hide the platform enum's methods,
	// and methods catalogued only under the bare name stay visible when the
	// call is System.-qualified.
	sig, known := semaEnumMethodSignature(model, valueType, method)
	if !known && displayType != valueType {
		sig, known = semaEnumMethodSignature(model, displayType, method)
	}
	if !known {
		// Enums inherit Object's instance methods in addition to name/ordinal.
		_, known = semaPlatformMethodSignatureForMode(model, valueType, method, "instance")
		if !known && displayType != valueType {
			_, known = semaPlatformMethodSignatureForMode(model, displayType, method, "instance")
		}
	}
	if known && !strings.EqualFold(method, "values") && !strings.EqualFold(method, "valueOf") {
		return nil, true
	}
	// Native rows cover only values() and valueOf(String). Other arities have
	// no captured answer, so leave them to the existing call checks.
	if known && len(sig.params) > 0 && len(args) != len(sig.params[0]) {
		return nil, false
	}
	d := unknownCallDiagnostic(typ, member, receiver+"."+method, bodyOffset+pos, bodyOffset+pos+max(1, len(receiver)+1+len(method)), source)
	if known {
		returnType := strings.ReplaceAll(sig.returnType, valueType, displayType)
		d.NativeMessage = fmt.Sprintf("Static method cannot be referenced from a non static context: %s %s.%s(%s)", returnType, displayType, method, strings.Join(sig.params[0], ", "))
	} else {
		d.NativeMessage = fmt.Sprintf("Method does not exist or incorrect signature: void %s(%s) from the type %s", method, strings.Join(irCallArgTypes(a, args, scope, model, typ.Name), ", "), displayType)
	}
	d.Message = d.NativeMessage
	return []diagnostic.Diagnostic{d}, true
}

func semaIRStaticValueReceiver(model *semaTypeMemberView, currentType, receiver string) bool {
	_, ok := semaStaticValueMember(model, currentType, receiver)
	return ok
}

// A type-qualified value path starts with a static field. Subsequent fields
// belong to its value and may be instance fields.
func semaStaticValueMember(model *semaTypeMemberView, currentType, receiver string) (resolvedMember, bool) {
	parts := strings.Split(receiver, ".")
	for i := 1; i < len(parts); i++ {
		root := strings.Join(parts[:i], ".")
		target, ok := semaStaticClassFieldPathMemberInContext(model, currentType, root, parts[i])
		if !ok {
			continue
		}
		if i == len(parts)-1 {
			return target, true
		}
		valueType := resolveNestedTypeName(model, target.owner, target.member.Type)
		return semaResolveFieldPath(model, valueType, strings.Join(parts[i+1:], "."))
	}
	return resolvedMember{}, false
}

// When a static field supplies a project-class instance, the native compiler
// names the missing instance field in the call receiver (static_object_chain_routes).
func semaUnresolvedCallReceiver(model *semaTypeMemberView, currentType, receiver string) string {
	end := strings.LastIndexByte(receiver, '.')
	if end < 0 || !strings.Contains(receiver[:end], ".") {
		return receiver
	}
	parent, ok := semaStaticValueMember(model, currentType, receiver[:end])
	if !ok {
		return receiver
	}
	valueType := resolveNestedTypeName(model, parent.owner, parent.member.Type)
	owner, known := model.lookupName(valueType)
	if !known || owner.kind != apexast.DeclarationClass || owner.sobject || owner.dependency || owner.platform {
		return receiver
	}
	field := receiver[end+1:]
	if _, found := semaResolveFieldFor(model, valueType, field, semaBehindValue); found || semaTypeHasMissingSuperclass(model, valueType, make(map[string]bool)) {
		return receiver
	}
	return field
}

// A declaration can identify an unavailable package type without supplying its
// members. Keep calls on that same owner unresolved for dependency handling;
// a known suffix or the depth of an otherwise undeclared path is not evidence.
// In a named class body, a declaration whose own type is rejected under a
// closed namespace identifies no package: native receiver_member_opaque_package
// C01, C02, C07-C12 (62.0, 67.0) report the call's Variable does not exist
// beside the declaration's Invalid type. Anonymous Apex reports only its
// first error and triggers were not captured, so both keep the deferral.
func semaIRUnresolvedDeclaredReceiver(a *Analyzer, currentType, receiver string, scope irSemaScope, model *semaTypeMemberView) bool {
	parts := strings.Split(receiver, ".")
	if len(parts) < 2 {
		return false
	}
	owner := strings.Join(parts[:2], ".")
	if !semaLooksLikeUnconfiguredManagedPackageType(owner) || semaModelHasType(model, owner) {
		return false
	}
	owner = normalizeName(owner)
	for _, declared := range scope.flat() {
		for _, ref := range extractTypeNames(declared) {
			normalized := normalizeName(ref)
			if (normalized == owner || strings.HasPrefix(normalized, owner+".")) && !(a.namedApexReferenceObjects && a.qualifiedTypeMissRejected(currentType, ref, model, false)) {
				return true
			}
		}
	}
	return false
}

// Keep the local explanation while exposing the native signature for rejected
// calls to resolved source methods. Platform contracts retain their own text.
func nativeSourceOverloadDiagnostic(d diagnostic.Diagnostic, receiverType, method string, argTypes []string, candidates []resolvedMember, model *semaTypeMemberView, typ typesys.TypeSymbol) diagnostic.Diagnostic {
	if d.NativeMessage != "" || len(candidates) == 0 || semaArgTypesContainUnknown(argTypes) {
		return d
	}
	if captured, rejected := namespaceInterfaceOverloadDiagnostic(d, typ, receiverType, method, argTypes, candidates, model); rejected {
		return captured
	}
	for _, candidate := range candidates {
		if candidate.enclosingBlock {
			continue
		}
		owner, _, ok := semaLookupTypeMembers(model, candidate.owner)
		if !ok || owner.platform || owner.dependency || owner.sobject {
			return d
		}
	}
	args := append([]string(nil), argTypes...)
	for i, arg := range args {
		if strings.EqualFold(arg, "null") {
			args[i] = "NULL"
		}
	}
	signature := "void " + method + "(" + strings.Join(args, ", ") + ")"
	switch d.Code {
	case "GLADESEMA022":
		d.NativeMessage = "Ambiguous method signature: " + signature
	case "GLADESEMA009":
		if receiverType != "" {
			d.NativeMessage = "Method does not exist or incorrect signature: " + signature + " from the type " + receiverType
			if receiver, _, ok := semaLookupTypeMembers(model, receiverType); ok && !receiver.platform && !receiver.dependency && !receiver.sobject {
				d.IncompatibleMethodOwner = receiver.name
			}
		}
	}
	return d
}

func irVariableTextArgTypes(args []ir.Expr, scope irSemaScope, model *semaTypeMemberView) []string {
	argTypes := make([]string, 0, len(args))
	for _, arg := range args {
		if arg.Kind != ir.ExprVariable || strings.TrimSpace(arg.Name) == "" {
			return nil
		}
		argTypes = append(argTypes, inferSemaArgTypeWithModel(arg.Name, model.frozen(scope.flat()), model))
	}
	return argTypes
}

func irSourceArgTypesForCall(source string, calleeStart int, callee string, scope irSemaScope, model *semaTypeMemberView) []string {
	if calleeStart < 0 || calleeStart >= len(source) {
		return nil
	}
	if calleeStart+len(callee) > len(source) || !strings.EqualFold(source[calleeStart:calleeStart+len(callee)], callee) {
		windowStart := max(0, calleeStart-16)
		windowEnd := min(len(source), calleeStart+len(callee)+32)
		window := source[windowStart:windowEnd]
		found := -1
		lowerCallee := strings.ToLower(callee)
		lowerWindow := strings.ToLower(window)
		for offset := strings.Index(lowerWindow, lowerCallee); offset >= 0; {
			end := offset + len(callee)
			for end < len(window) && isWhitespace(window[end]) {
				end++
			}
			if end < len(window) && window[end] == '(' {
				found = offset
				break
			}
			next := strings.Index(lowerWindow[offset+1:], lowerCallee)
			if next < 0 {
				break
			}
			offset += next + 1
		}
		if found < 0 {
			return nil
		}
		calleeStart = windowStart + found
	}
	args, ok := callArgumentsAt(source, calleeStart+len(callee))
	if !ok {
		return nil
	}
	argTypes := make([]string, len(args))
	flat := model.frozen(scope.flat())
	for i, arg := range args {
		argTypes[i] = inferSemaArgTypeWithModel(arg.text, flat, model)
	}
	return argTypes
}

// A project type can have the same name as a standard object.
// NATIVE testdata/receiver_calls/org.tsv:62-97
func (a *Analyzer) addErrorRecordType(receiver ir.Expr, scope irSemaScope, model *semaTypeMemberView, currentType string) string {
	name := resolveNestedTypeName(model, currentType, a.inferIRExprType(receiver, scope, model, currentType))
	if semaDeclaredNonRecord(name, model) || !isSemaSObjectLike(name, model) || semaIRExprLooksLikeTypeReceiver(receiver, scope, model) {
		return ""
	}
	return name
}

// NATIVE testdata/field_add_error/org.tsv. Safe calls on the record
// itself and safe reads in arguments remain valid.
func (a *Analyzer) safeFieldAddErrorMessage(typ typesys.TypeSymbol, expr ir.Expr, scope irSemaScope, model *semaTypeMemberView) string {
	if expr.Left == nil || !strings.EqualFold(strings.TrimPrefix(expr.Callee, "__safe_call:"), "addError") {
		return ""
	}
	safeCall := strings.HasPrefix(expr.Callee, "__safe_call:")
	field := *expr.Left
	switch {
	case field.Kind == ir.ExprVariable:
		record, name, ok := splitSemaMethodPath(field.Name)
		if !ok {
			return ""
		}
		field = ir.Expr{Kind: ir.ExprCall, Callee: "__field:" + name, Left: &ir.Expr{Kind: ir.ExprVariable, Name: record}}
	case !strings.HasPrefix(field.Callee, "__field:") && !strings.HasPrefix(field.Callee, "__safe_field:"):
		return ""
	}
	if field.Left == nil {
		return ""
	}
	safe := safeCall
	for step := &field; step != nil; step = step.Left {
		if strings.HasPrefix(step.Callee, "__safe_field:") || strings.HasPrefix(step.Callee, "__safe_call:") {
			safe = true
			break
		}
	}
	if !safe {
		return ""
	}
	if a.addErrorRecordType(*field.Left, scope, model, typ.Name) == "" {
		return ""
	}
	if apexversion.Before(typ.EffectiveAPIVersion, 67) {
		if safeCall {
			return "Safe navigation operator is not allowed between SObject field and addError"
		}
		return ""
	}
	return "Safe navigation operator is not allowed with addError"
}

func (a *Analyzer) semaIRSObjectFieldAddError(expr ir.Expr, scope irSemaScope, model *semaTypeMemberView, currentType string) bool {
	if expr.Left == nil {
		receiver, method, ok := splitSemaMethodPath(expr.Callee)
		if !ok || !strings.EqualFold(method, "addError") {
			return false
		}
		record, field, ok := splitSemaMethodPath(receiver)
		if !ok {
			return false
		}
		expr.Callee = method
		expr.Left = &ir.Expr{Kind: ir.ExprCall, Callee: "__field:" + field, Left: &ir.Expr{Kind: ir.ExprVariable, Name: record}}
	}
	if !strings.EqualFold(expr.Callee, "addError") || expr.Left == nil || len(expr.Args) != 1 || !strings.EqualFold(a.inferIRExprType(expr.Args[0], scope, model, currentType), "String") {
		return false
	}
	field := *expr.Left
	if field.Kind != ir.ExprCall || field.Left == nil || !strings.HasPrefix(field.Callee, "__field:") {
		return false
	}
	recordType := a.addErrorRecordType(*field.Left, scope, model, currentType)
	if recordType == "" {
		return false
	}
	_, resolved := semaResolveFieldPath(model, recordType, strings.TrimPrefix(field.Callee, "__field:"))
	return resolved
}

func semaReceiverExprLooksLikeType(receiverExpr string, scope irSemaScope, model *semaTypeMemberView) bool {
	receiverExpr = strings.TrimSpace(receiverExpr)
	if receiverExpr == "" {
		return false
	}
	root, _, _ := strings.Cut(receiverExpr, ".")
	if root != "" {
		if _, scoped := scope.lookup(root); scoped {
			return false
		}
	}
	if semaModelHasType(model, receiverExpr) {
		if members, ok := model.lookup(normalizeName(receiverExpr)); ok && !semaPlatformReceiverSpellingMatches(receiverExpr, members) {
			return false
		}
		return true
	}
	canonical := semaCanonicalPlatformAlias(receiverExpr)
	return !strings.EqualFold(canonical, receiverExpr) && semaKnownPlatformTypeReceiver(receiverExpr) && semaModelHasType(model, canonical)
}

func semaIRExprLooksLikeTypeReceiver(expr ir.Expr, scope irSemaScope, model *semaTypeMemberView) bool {
	path, ok := semaIRExprTypeReceiverPath(expr)
	if !ok {
		return false
	}
	root, field, _ := strings.Cut(path, ".")
	if root != "" {
		if _, scoped := scope.lookup(root); scoped {
			return false
		}
	}
	// A static field holds a value even when its name case-insensitively
	// matches a nested type. Safe navigation applies to that value.
	if field != "" {
		if target, ok := semaStaticClassFieldPathMember(model, root, field); ok && !hasModifier(target.member.Modifiers, semaSyntheticStandardSObjectFieldModifier) {
			return false
		}
	}
	if semaModelHasType(model, path) {
		return true
	}
	canonical := semaCanonicalPlatformAlias(path)
	return !strings.EqualFold(canonical, path) && semaKnownPlatformTypeReceiver(path) && semaModelHasType(model, canonical)
}

func semaIRCallReceiverMode(expr ir.Expr, scope irSemaScope, model *semaTypeMemberView) string {
	if expr.Left != nil {
		if semaIRExprLooksLikeTypeReceiver(*expr.Left, scope, model) {
			return "class"
		}
		return "instance"
	}
	receiver, _, ok := strings.Cut(expr.Callee, ".")
	if !ok || receiver == "" {
		return "implicit"
	}
	if strings.EqualFold(receiver, "super") {
		return "super"
	}
	if semaReceiverExprLooksLikeType(receiver, scope, model) {
		return "class"
	}
	return "instance"
}

func semaIRExprTypeReceiverPath(expr ir.Expr) (string, bool) {
	switch expr.Kind {
	case ir.ExprVariable:
		name := strings.TrimSpace(expr.Name)
		return name, name != ""
	case ir.ExprCall:
		if expr.Left == nil {
			return "", false
		}
		field := strings.TrimPrefix(strings.TrimPrefix(expr.Callee, "__safe_field:"), "__field:")
		if field == expr.Callee || strings.TrimSpace(field) == "" {
			return "", false
		}
		left, ok := semaIRExprTypeReceiverPath(*expr.Left)
		if !ok {
			return "", false
		}
		return left + "." + field, true
	default:
		return "", false
	}
}

func (a *Analyzer) sourceReturnValueMethod(expr ir.Expr, scope irSemaScope, model *semaTypeMemberView, currentType string) diagnostic.SourceMethod {
	if !a.trackSavedReturns || expr.Kind != ir.ExprCall {
		return diagnostic.SourceMethod{}
	}
	receiver, method, qualified := splitSemaMethodPath(expr.Callee)
	if !qualified {
		return diagnostic.SourceMethod{}
	}
	if _, local := scope.lookup(receiver); local {
		return diagnostic.SourceMethod{}
	}
	receiver = resolveNestedTypeReference(model, currentType, receiver)
	candidates := preferResolvedMethodsByReceiverMode(resolveMemberMethods(model, receiver, method), "class")
	if len(candidates) == 0 {
		return diagnostic.SourceMethod{}
	}
	argTypes := irCallArgTypes(a, expr.Args, scope, model, currentType)
	candidate, ok, ambiguous := bestResolvedMemberByArgTypes(candidates, argTypes, model)
	if !ok || ambiguous || !hasModifier(candidate.member.Modifiers, "static") {
		return diagnostic.SourceMethod{}
	}
	if owner, _, ok := semaLookupTypeMembers(model, candidate.owner); ok && !owner.platform && !owner.sobject && !owner.dependency {
		return diagnostic.SourceMethod{Owner: normalizeName(owner.name), Name: normalizeName(candidate.member.Name), Signature: methodSignatureKey(candidate.member)}
	}
	return diagnostic.SourceMethod{}
}

func (a *Analyzer) checkIRCollectionCall(typ typesys.TypeSymbol, member typesys.MemberSymbol, receiverType, method string, expr ir.Expr, scope irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView) ([]diagnostic.Diagnostic, bool) {
	args := expr.Args
	sig, ok := semaCollectionMethodSignature(receiverType, method)
	if !ok {
		return nil, false
	}
	argTypes := make([]string, len(args))
	for i, arg := range args {
		argTypes[i] = a.inferIRExprType(arg, scope, model, typ.Name)
	}
	// NATIVE testdata/list_subscript/org.tsv. A literal null is not an
	// Integer index. A variable typed Integer and get(null) are legal.
	if (expr.Operator == "[]" || expr.Operator == "[]=") && len(args) > 0 {
		if base, _ := semaGenericBaseAndArgs(receiverType); strings.EqualFold(base, "List") {
			indexType := ""
			if args[0].Kind == ir.ExprLiteral && strings.EqualFold(args[0].Value, "null") {
				indexType = "NULL"
			} else if strings.EqualFold(argTypes[0], "String") {
				indexType = "String"
			}
			if indexType != "" {
				start := bodyOffset + pos
				return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, "List index must be of type Integer: "+indexType, start, start+1, source)}, true
			}
		}
	}
	if diagnostics, handled := inlineQueryStoreDiagnostic(typ, member, receiverType, method, sig.params, args, argTypes, bodyOffset+pos, source, model, capturedIndexedQueryAssignment(expr, source, bodyOffset+pos)); handled {
		return diagnostics, true
	}
	if d, rejected := semaDeepCloneValueTypeDiagnostic(typ, model, receiverType, method, len(args), bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source); rejected {
		return []diagnostic.Diagnostic{d}, true
	}
	if strings.EqualFold(method, "addError") && semaAddErrorArgsAccepted(argTypes, model) {
		return nil, true
	}
	if newRefusals(typ) {
		sig.params = collectionCallParameters(sig.params, method, argTypes)
	}
	if semaArgsMatchAny(sig.params, argTypes, model) || semaCollatorSortCallAvailable(typ, receiverType, method, argTypes, model) {
		return nil, true
	}
	start := bodyOffset + pos
	enumKeyToken := false
	capturedEnumStringPut := false
	var keyMethod diagnostic.SourceMethod
	// G6-23 points at put when the argument cannot be used as the enum key.
	if len(argTypes) == 2 && strings.EqualFold(method, "put") {
		base, types := semaGenericBaseAndArgs(receiverType)
		if strings.EqualFold(base, "Map") && len(types) == 2 {
			keyType := resolveNestedTypeReference(model, typ.Name, types[0])
			if key, ok := model.lookupName(keyType); ok && key.kind == apexast.DeclarationEnum && !semaArgsMatch([]string{keyType}, argTypes[:1], model) {
				keyMethod = a.sourceReturnValueMethod(args[0], scope, model, typ.Name)
				if expr.Pos > 0 {
					start = bodyOffset + expr.Pos
					capturedVersion := (apexversion.Range{Since: 50, Until: 69}).Allows(typ.EffectiveAPIVersion)
					enumKeyToken = !scope.anonymous && capturedVersion
					capturedEnumStringPut = capturedVersion &&
						strings.EqualFold(argTypes[0], "String") && strings.EqualFold(argTypes[1], "Integer") && strings.EqualFold(types[1], "Integer")
				}
			}
		}
	}
	d := valueCollectionCallDiagnostic(collectionCallDiagnostic(typ, member, method, len(args), start, start+max(1, len(method)), source), receiverType, method, argTypes, model)
	d.ReturnValueMethod = keyMethod
	d.HasNativeTokenRange = enumKeyToken && d.NativeMessage != ""
	if capturedEnumStringPut && d.NativeMessage != "" {
		d.Message = d.NativeMessage
		d.HasNativeTokenRange = true
	}
	if scope.anonymous && d.NativeMessage != "" && (apexversion.Range{Since: 62, Until: 69}).Allows(typ.EffectiveAPIVersion) &&
		(strings.EqualFold(method, "containsKey") || strings.EqualFold(method, "putAll")) {
		mapBase, params := semaGenericBaseAndArgs(receiverType)
		if strings.EqualFold(mapBase, "Map") && len(params) == 2 {
			if _, isEnum := semaEnumMethodSignature(model, params[0], "name"); isEnum {
				at := bodyOffset + expr.Pos
				d.Range = semaRange(source, at, at+len(method))
				d.HasNativeTokenRange = true
				d.Message = d.NativeMessage
			}
		}
	}
	base, _ := semaGenericBaseAndArgs(normalizeArrayType(receiverType))
	if strings.EqualFold(base, "List") && strings.EqualFold(method, "add") && len(args) == 2 && d.NativeMessage != "" {
		d.Message = d.NativeMessage
	}
	return []diagnostic.Diagnostic{d}, true
}

func (a *Analyzer) checkIRPlatformCall(typ typesys.TypeSymbol, member typesys.MemberSymbol, receiverType, method string, expr ir.Expr, scope irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView, receiverMode string) ([]diagnostic.Diagnostic, bool) {
	args := expr.Args
	if semaAddressRecordCallCandidate(receiverType, method, model) {
		if d, rejected := semaAddressRecordCallDiagnostic(typ, member, receiverType, method, irCallArgTypes(a, args, scope, model, typ.Name), bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source); rejected {
			return []diagnostic.Diagnostic{d}, true
		}
	}
	if semaProjectTypeShadowsPlatform(model, receiverType) {
		return nil, false
	}
	if invalidPaginationCountArity(model, receiverType, method, receiverMode, len(args)) {
		d := paginationCountArityDiagnostic(typ, member, receiverType, method, irCallArgTypes(a, args, scope, model, typ.Name), bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source)
		return []diagnostic.Diagnostic{d}, true
	}
	if semaNumericCallRejected(receiverType, method, args) {
		return []diagnostic.Diagnostic{valueCollectionCallDiagnostic(collectionCallDiagnostic(typ, member, method, len(args), bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source), receiverType, method, irCallArgTypes(a, args, scope, model, typ.Name), model)}, true
	}
	if paginationFactorySignatureCandidate(receiverType, method, receiverMode, len(args)) && semaNamedApexSourceType(typ) {
		if d, rejected := paginationFactorySignatureDiagnostic(typ, member, receiverType, method, irCallArgTypes(a, args, scope, model, typ.Name), model, bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source); rejected {
			return []diagnostic.Diagnostic{d}, true
		}
	}
	var argTypes []string
	observedPagination := false
	if observedPaginationSourceCallCandidate(typ, member, receiverType, method, receiverMode, model) {
		argTypes = make([]string, len(args))
		for i, arg := range args {
			argTypes[i] = resolveNestedTypeReference(model, typ.Name, a.inferIRExprType(arg, scope, model, typ.Name))
		}
		observedPagination = observedPaginationSourceCall(typ, member, receiverType, method, argTypes, model.cursorCountReceiver || len(args) == 2 && paginationSystemMode(args[1], scope, typ.Name, model), receiverMode, model)
	}
	if (semaPlatformTypeUnavailableInModel(typ.EffectiveAPIVersion, receiverType, model) ||
		semaPlatformMemberUnavailable(typ.EffectiveAPIVersion, receiverType, method)) && !observedPagination {
		d := unsupportedLocalFeatureDiagnostic(typ, member, receiverType+"."+method, bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source)
		return []diagnostic.Diagnostic{a.paginationFactoryDiagnostic(d, typ, receiverType, method, receiverMode, args, scope, model)}, true
	}
	if semaDatabaseDynamicQueryCall(receiverType, method) {
		return nil, true
	}
	if _, ok := semaCollectionMethodSignature(receiverType, method); ok {
		return nil, false
	}
	candidates := preferResolvedMethodsByReceiverMode(resolveMemberMethods(model, receiverType, method), receiverMode)
	var sig semaCollectionSignature
	qualifiedPlatform := false
	// Native provenance R023/C023: nested System types are catalogued without
	// the namespace. Resolve their signatures in the platform-only view so a
	// project nested type cannot replace the explicitly qualified receiver.
	if semaHasLowerPrefix(receiverType, "system.") && strings.Count(receiverType, ".") > 1 {
		sig, qualifiedPlatform = semaUnshadowedGeneratedPlatformMethodSignature(model, receiverType[len("System."):], method, receiverMode)
	}
	if len(candidates) != 0 && !semaResolvedMembersAllPlatformBacked(model, candidates) && !qualifiedPlatform {
		return nil, false
	}
	ok := qualifiedPlatform
	if !ok {
		sig, ok = semaPlatformMethodSignatureForMode(model, receiverType, method, receiverMode)
	}
	if !ok {
		platformType := semaCanonicalPlatformAlias(receiverType)
		// source syntax and version rules C071 captures unresolved zero-argument Integer instance calls.
		// Lowered increment operators keep the existing increment checks and
		// must not be diagnosed as missing source methods.
		increment := semaIRIncrementCall(ir.Expr{Kind: ir.ExprCall, Callee: method})
		if d, ok := semaMatcherToMatchResultDiagnostic(typ, member, platformType, receiverMode, method, args, bodyOffset+pos, source); ok {
			return []diagnostic.Diagnostic{d}, true
		}
		// A Date or Datetime initializer does not add addDays to Object's method set.
		if receiverMode == "instance" && len(args) == 1 &&
			strings.EqualFold(platformType, "Object") && strings.EqualFold(method, "addDays") {
			argTypes := irCallArgTypes(a, args, scope, model, typ.Name)
			// Both saved and anonymous Apex identify the rejected call token.
			nativeToken := argTypes[0] == "Integer" && !model.anonymousLocalMethod
			start := bodyOffset + pos
			atCall := nativeToken && expr.Pos > 0 && expr.Pos >= pos
			if scope.anonymous && atCall {
				start = bodyOffset + expr.Pos
			} else if token, _, ok := semaIRNameSpan(source, start, "."+method); ok {
				start = token
			}
			item := unknownCallDiagnostic(typ, member, receiverType+"."+method, start, start+len(method), source)
			item = valueCollectionCallDiagnostic(item, platformType, method, argTypes, model)
			if expr.Left != nil {
				item.ReturnValueMethod = a.sourceReturnValueMethod(*expr.Left, scope, model, typ.Name)
			}
			item.HasNativeTokenRange = item.NativeMessage != "" && nativeToken
			if !scope.anonymous && atCall && start != bodyOffset+expr.Pos {
				position := semaPosition(source, bodyOffset+expr.Pos)
				item.NativePosition = &position
			}
			return []diagnostic.Diagnostic{item}, true
		}
		missingIntegerMethod := receiverMode == "instance" && len(args) == 0 && strings.EqualFold(platformType, "Integer") && !increment
		if strings.EqualFold(platformType, "String") || missingIntegerMethod {
			start := bodyOffset + pos
			item := valueCollectionCallDiagnostic(unknownCallDiagnostic(typ, member, receiverType+"."+method, start, start+max(1, len(method)), source), receiverType, method, irCallArgTypes(a, args, scope, model, typ.Name), model)
			if missingIntegerMethod && scope.anonymous && !model.anonymousLocalMethod && item.NativeMessage != "" {
				// The anonymous transport controls point to the missing method.
				if token, _, ok := semaIRNameSpan(source, start, "."+method); ok {
					position := semaPosition(source, token)
					item.NativePosition = &position
				}
			}
			return []diagnostic.Diagnostic{item}, true
		}
		return nil, false
	}
	if argTypes == nil {
		argTypes = make([]string, len(args))
		for i, arg := range args {
			argTypes[i] = resolveNestedTypeReference(model, typ.Name, a.inferIRExprType(arg, scope, model, typ.Name))
		}
	}
	if semaConnectAPICallUnavailable(typ.EffectiveAPIVersion, receiverType, method, argTypes, model) {
		return []diagnostic.Diagnostic{unsupportedLocalFeatureDiagnostic(typ, member, receiverType+"."+method, bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source)}, true
	}
	if d, rejected := a.unresolvedIRStringValueOfDiagnostic(typ, member, receiverType, method, argTypes, bodyOffset+pos, source, model); rejected {
		return []diagnostic.Diagnostic{d}, true
	}
	if d, rejected := semaPlatformCacheCallDiagnostic(typ, receiverType, method, argTypes, receiverMode, bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source, model); rejected {
		return []diagnostic.Diagnostic{d}, true
	}
	if d, rejected := semaQueryLocatorCallDiagnostic(typ, receiverType, method, argTypes, bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source, model); rejected {
		return []diagnostic.Diagnostic{d}, true
	}
	if semaAmbiguousSObjectNullCall(receiverType, method, argTypes, model) {
		return []diagnostic.Diagnostic{ambiguousCallDiagnostic(typ, member, receiverType+"."+method, len(args), bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source)}, true
	}
	if candidate, ok, _ := bestResolvedMemberByArgTypes(candidates, argTypes, model); ok && semaResolvedMembersAllPlatformBacked(model, candidates) && semaPlatformResolvedMemberUnavailable(typ.EffectiveAPIVersion, candidate) && !observedPagination {
		return []diagnostic.Diagnostic{unsupportedLocalFeatureDiagnostic(typ, member, receiverType+"."+method, bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source)}, true
	}
	if semaAPI67RejectedPlatformCallArgs(typ.EffectiveAPIVersion, receiverType, method, argTypes) {
		item := collectionCallDiagnostic(typ, member, method, len(args), bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source)
		return []diagnostic.Diagnostic{versionedPlatformCallDiagnostic(item, typ.EffectiveAPIVersion, receiverType, method, irCallArgTypes(a, args, scope, model, typ.Name), model)}, true
	}
	if semaDatabaseDMLObjectCall(receiverType, method, argTypes, model) {
		return nil, true
	}
	if semaDatabaseUpsertObjectFieldCall(receiverType, method, argTypes, model) {
		return nil, true
	}
	if semaDatabaseDMLReturnType(receiverType, method, argTypes) != "" && len(args) <= 4 && semaFirstArgMatchesAny(sig.params, argTypes[0], model) {
		return nil, true
	}
	if semaSearchSuggestObjectOverload(receiverType, method, argTypes) {
		return nil, true
	}
	if semaArgsMatchAny(sig.params, argTypes, model) {
		return nil, true
	}
	item := collectionCallDiagnostic(typ, member, method, len(args), bodyOffset+pos, bodyOffset+pos+max(1, len(method)), source)
	item = capturedQueryWithBindsDiagnostic(item, typ, member, receiverType, method, receiverMode, args, argTypes, bodyOffset+pos, bodyOffset+expr.Pos, source, scope.anonymous)
	// overload_dispatch C030: an interface's implicit equals(Object) member
	// rejects the wrong arity with the declared receiver's native signature.
	// Keep the existing local code and explanation for platform-call errors.
	owner, _, found := semaLookupTypeMembers(model, receiverType)
	if !semaArgTypesContainUnknown(argTypes) && (qualifiedPlatform ||
		(found && owner.kind == apexast.DeclarationInterface && !owner.platform && !owner.dependency && strings.EqualFold(method, "equals"))) {
		item.NativeMessage = fmt.Sprintf("Method does not exist or incorrect signature: void %s(%s) from the type %s", method, strings.Join(argTypes, ", "), receiverType)
	}
	item = valueCollectionCallDiagnostic(item, receiverType, method, argTypes, model)

	if item.NativeMessage == "" {
		item.NativeMessage = capturedMathAbsAccountNativeMessage(receiverType, method, argTypes, receiverMode, model)
		if item.NativeMessage != "" && scope.anonymous && !model.anonymousLocalMethod {
			// The typed-null transport control points at the inner abs call.
			if token, _, ok := semaIRNameSpan(source, bodyOffset+pos, "."+method); ok {
				position := semaPosition(source, token)
				item.NativePosition = &position
			}
		}
	}
	item = semaFormulaMethodDiagnostic(item, receiverType, method, argTypes)
	item = semaUserInsertAliasDiagnostic(item, typ.EffectiveAPIVersion, receiverType, method, receiverMode, argTypes, model)
	return []diagnostic.Diagnostic{a.paginationFactoryDiagnostic(item, typ, receiverType, method, receiverMode, args, scope, model)}, true
}

func (a *Analyzer) checkIRConstructorCall(typ typesys.TypeSymbol, member typesys.MemberSymbol, expr ir.Expr, scope irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView, constructability map[string]typesys.TypeSymbol) []diagnostic.Diagnostic {
	typeName := strings.TrimPrefix(expr.Callee, "new:")
	if message, hidden := a.nestedTypeConstructionMessage(model, typ, typeName); hidden {
		// nested_type_visibility/org.tsv W06: native reports a constructed
		// hidden type at the `new` token.
		start, end := bodyOffset+pos, bodyOffset+pos+max(1, len(typeName))
		if at := bodyOffset + expr.Pos; at >= 0 && at+3 <= len(source) && strings.EqualFold(source[at:at+3], "new") {
			start, end = at, at+3
		}
		return []diagnostic.Diagnostic{nestedTypeVisibilityDiagnostic(typ, message, semaRange(source, start, end))}
	}
	resolvedTypeName := resolveNestedTypeReference(model, typ.Name, typeName)
	constructed := func(d diagnostic.Diagnostic) []diagnostic.Diagnostic {
		return []diagnostic.Diagnostic{atExpressionToken(typ, d, source, bodyOffset, expr.Pos)}
	}
	if d, rejected := a.semaPaymentConstructorNotAdded(typ, resolvedTypeName, expr, scope, bodyOffset+expr.Pos, source, model); rejected {
		return []diagnostic.Diagnostic{d}
	}
	if members, _, known := semaLookupTypeMembers(model, resolvedTypeName); known && members.sobject {
		features := model.state.base.orgShapeFeatures
		unavailableAtAPI := strings.EqualFold(members.name, "AttributePicklist") && apexversion.Before(typ.EffectiveAPIVersion, 57) ||
			savedStandardObjectUnavailableAtAPI(typ, members.name, model)
		if unavailableAtAPI || !storage.StandardObjectConstructorAvailableForFeatures(members.name, features) {
			start := bodyOffset + pos
			// An inline insert points at new; a declaration points at the declared type.
			if unavailableAtAPI && wordAtFold(source, start, "insert") {
				start = bodyOffset + expr.Pos
			}
			message := "Invalid type: " + resolvedTypeName
			item := typeContractNativeDiagnostic(typ, message, start, start+max(1, len(typeName)), source)
			if unavailableAtAPI {
				item.NativeMessage = message
			}
			return []diagnostic.Diagnostic{item}
		}
		if len(expr.NamedArgs) > 0 {
			definition := a.standardConstructorDefinition(members.name, features, model)
			var diagnostics []diagnostic.Diagnostic
			start := bodyOffset + expr.Pos
			for _, arg := range expr.NamedArgs {
				policyHidden := a.anonymousPolicyFieldHidden(members.name, arg.Name)
				hiddenByGrant := policyHidden || a.anonymousConstructorFieldHidden != nil && a.anonymousConstructorFieldHidden(members.name, arg.Name)
				if hiddenByGrant || storage.StandardIdentityFieldUnavailable(members.name, arg.Name, typ.EffectiveAPIVersion) ||
					savedStandardConstructorFieldUnavailable(typ, members.name, arg.Name, model) && !a.explicitFeatureFieldDeclared(members.name, arg.Name) ||
					semaObjectPermissionsViewAllFieldsHidden(typ.EffectiveAPIVersion, members.name, arg.Name, scope.anonymous) ||
					!storage.StandardObjectConstructorFieldAllowedForFeatures(members.name, arg.Name, features, definition) {
					message := "Field does not exist: " + arg.Name + " on " + resolvedTypeName
					item := typeContractNativeDiagnostic(typ, message, start, start+max(1, len(typeName)), source)
					if policyHidden {
						item = semaFieldAccessDiagnostic(typ, member, arg.Name, message, start, start+len("new"), source)
						item.NativeMessage = message
						item.NativePosition = &item.Range.Start
					}
					// Both Execute Anonymous and a deployment report the position of
					// the constructor expression.
					item.HasNativeTokenRange = scope.anonymous || expr.Pos > 0
					diagnostics = append(diagnostics, item)
				}
			}
			if len(diagnostics) > 0 {
				return diagnostics
			}
		}
	}
	// These abstract platform classes live in the lazy member model rather
	// than the project-only constructability map.
	if strings.HasPrefix(strings.ToLower(resolvedTypeName), "cartextension.") {
		if target, ok := model.lookupName(resolvedTypeName); ok && target.platform && hasModifier(target.modifiers, "abstract") {
			d := typeContractNativeDiagnostic(typ, "Abstract classes cannot be constructed: "+resolvedTypeName, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)
			d.Code = "GLADESEMA015"
			return []diagnostic.Diagnostic{d}
		}
	}
	if d, rejected := receiverDependencyConstructionDiagnostic(typ, typeName, resolvedTypeName, len(expr.Args)+len(expr.NamedArgs), bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source, model); rejected {
		return []diagnostic.Diagnostic{d}
	}
	if strings.HasPrefix(normalizeName(resolvedTypeName), "commercepayments.") {
		if message := semaPaymentRequestConstructorMessage(typ, model, resolvedTypeName, irCallArgTypes(a, expr.Args, scope, model, typ.Name), len(expr.NamedArgs)); message != "" {
			start := bodyOffset + expr.Pos
			d := typeContractNativeDiagnostic(typ, message, start, start+len("new"), source)
			d.NativeMessage = message
			return constructed(d)
		}
	}
	if message := semaPlatformEventConstructorMessage(resolvedTypeName, irCallArgTypes(a, expr.Args, scope, model, typ.Name), len(expr.NamedArgs), model); message != "" {
		return constructed(semaPlatformEventDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source))
	}
	if message := semaAutomationConstructorMessage(resolvedTypeName, model); message != "" {
		return constructed(semaAutomationDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source))
	}
	if d, rejected := semaMessagingConstructorDiagnostic(typ, resolvedTypeName, irCallArgTypes(a, expr.Args, scope, model, typ.Name), model, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source); rejected {
		return []diagnostic.Diagnostic{d}
	}
	if name := semaGovernorType(resolvedTypeName, model); name == "Limit" || name == "System.OrgLimit" {
		if message := semaGovernorConstructorMessage(typeName, irCallArgTypes(a, expr.Args, scope, model, typ.Name), model); message != "" {
			return []diagnostic.Diagnostic{semaGovernorDiagnostic(typ, "GLADESEMA011", message, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)}
		}
	}
	// Object is a declared type, not a constructor.
	if strings.EqualFold(semaCanonicalPlatformAlias(typeName), "Object") && !semaProjectTypeShadowsPlatform(model, typeName) {
		return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, "Type cannot be constructed: Object", bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)}
	}
	if message := semaAsyncConstructorMessage(typeName); message != "" && semaAsyncPlatformType(model, resolvedTypeName) {
		return constructed(semaAsyncDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source))
	}
	if name := semaDMLNonconstructibleType(resolvedTypeName); name != "" && semaDMLPlatformType(model, resolvedTypeName) {
		return constructed(semaDMLDiagnostic(typ, "Type cannot be constructed: "+name, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source))
	}
	if d, rejected := semaSearchConstructorDiagnostic(typ, resolvedTypeName, expr.Args, bodyOffset+pos, source, model); rejected {
		return []diagnostic.Diagnostic{d}
	}
	if len(expr.NamedArgs) == 0 && strings.HasSuffix(strings.ToLower(resolvedTypeName), "exception") {
		if d, rejected := exceptionConstructorDiagnostic(typ, member, resolvedTypeName, irCallArgTypes(a, expr.Args, scope, model, typ.Name), model, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source); rejected {
			return []diagnostic.Diagnostic{d}
		}
	}
	if d, rejected := semaPlatformCacheConstructorDiagnostic(typ, resolvedTypeName, len(expr.Args)+len(expr.NamedArgs), bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source, model); rejected {
		return []diagnostic.Diagnostic{d}
	}
	rejectedConstructor := semaAPI67RejectedPlatformConstructor(typeName)
	if strings.EqualFold(typeName, "Cache.CacheBuilder") {
		// A source-defined Cache.CacheBuilder is not the platform interface.
		_, rejectedConstructor = semaPlatformCacheTypeName(resolvedTypeName, model)
	}
	if members, _, ok := semaLookupTypeMembers(model, resolvedTypeName); ok && !members.platform && !members.sobject {
		// Dotted source classes retain their own constructor contract.
		rejectedConstructor = false
	}
	if strings.EqualFold(resolvedTypeName, "AggregateResult") && !semaProjectTypeShadowsPlatform(model, typeName) {
		return []diagnostic.Diagnostic{{Severity: diagnostic.Error, Code: "GLADESEMA015", Message: "SObject is not constructable: AggregateResult", File: typ.File, Range: semaRange(source, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)))}}
	}
	if !semaProjectTypeShadowsPlatform(model, typeName) {
		if hidden := semaHTTPInvisibleType(typeName); hidden != "" {
			return []diagnostic.Diagnostic{semaHTTPDiagnostic(typ, "Type is not visible: "+hidden, bodyOffset+pos, bodyOffset+pos+len(typeName), source)}
		}
		constructorName := ""
		if semaHTTPReceiver(typeName) == "Continuation" {
			constructorName = "System.Continuation"
		} else if strings.EqualFold(typeName, "commercepayments.PaymentGatewayContext") {
			constructorName = "commercepayments.PaymentGatewayContext"
		}
		if constructorName != "" {
			argTypes := irCallArgTypes(a, expr.Args, scope, model, typ.Name)
			params, known := semaPlatformConstructorSignatures(typeName)
			if known && len(expr.NamedArgs) == 0 && !semaArgsMatchAny(params, argTypes, model) {
				message := "Constructor not defined: [" + constructorName + "].<Constructor>(" + semaHTTPArgNames(argTypes) + ")"
				return constructed(semaHTTPDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+len(typeName), source))
			}
		}
	}
	if (rejectedConstructor || semaPlatformTypeUnavailableInModel(typ.EffectiveAPIVersion, typeName, model)) && !semaProjectTypeShadowsPlatform(model, typeName) {
		contract, captured := semaNativeInterfaceContracts[normalizeName(resolvedTypeName)]
		target, known := model.lookupName(resolvedTypeName)
		if captured && contract.rejectNoArg && known && target.platform && target.kind == apexast.DeclarationInterface && target.constructorsAuthoritative {
			if len(expr.Args)+len(expr.NamedArgs) == 0 {
				return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, "Type cannot be constructed: "+resolvedTypeName, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)}
			}
		} else {
			return []diagnostic.Diagnostic{unsupportedLocalFeatureDiagnostic(typ, member, "new "+typeName, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)}
		}
	}
	constructorName := resolvedTypeName
	if dot := strings.LastIndexByte(constructorName, '.'); dot >= 0 {
		constructorName = constructorName[dot+1:]
	}
	if semaPlatformMemberUnavailable(typ.EffectiveAPIVersion, resolvedTypeName, constructorName) && !semaProjectTypeShadowsPlatform(model, typeName) {
		d := unsupportedLocalFeatureDiagnostic(typ, member, "new "+typeName, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)
		// capi2_feature_baseline/org.tsv: a gated service and a no-argument
		// constructor in its argument can each report their own diagnostic.
		rng, measured := typesys.ConnectAPIMemberAvailability(resolvedTypeName, constructorName)
		if measured && len(expr.Args)+len(expr.NamedArgs) == 0 && apexversion.Before(typ.EffectiveAPIVersion, rng.Since) {
			if target, ok := model.lookupName(resolvedTypeName); ok {
				owner := typesys.ConnectAPICapturedTypeName(resolvedTypeName)
				if owner == "" {
					owner = target.namespace + "." + target.name
				}
				start := bodyOffset + expr.Pos
				d.Range = semaRange(source, start, start+len("new"))
				d.HasNativeTokenRange = true
				d.NativeMessage = fmt.Sprintf("Method not added until version %d.0: void %s.<init>()", rng.Since, owner)
			}
		}
		return []diagnostic.Diagnostic{d}
	}
	for _, ref := range extractTypeNames(typeName) {
		if !semaTypePositionKnownAtVersion(a, model, typ.Name, ref, typ.EffectiveAPIVersion) {
			message := fmt.Sprintf("%s %q constructs unknown type %q", member.Kind, member.Name, ref)
			if semaCrossNamespaceSourceMismatch(a, model, typ.Name, ref) || a.standardObjectAbsentFromDeclaredShape(model, typ.Name, ref) || a.qualifiedTypeMissRejected(typ.Name, ref, model, false) {
				message = "Invalid type: " + ref
			}
			start := bodyOffset + pos
			end := start + max(1, len(typeName))
			qualifiedMiss := scope.anonymous && strings.Contains(ref, ".") && a.qualifiedTypeMissRejected(typ.Name, ref, model, false)
			if !qualifiedMiss && strings.EqualFold(ref, typeName) {
				// packaged_reference_errors P_R01, P_R16: a named class body
				// reports new Q.T.U() at its new token.
				qualifiedMiss = a.semaAbsentQualifierSourceType(typ, member, ref, 3, 3, scope, model)
			}
			if !qualifiedMiss && !scope.anonymous && strings.EqualFold(ref, typeName) && a.standardObjectAbsentFromDeclaredShape(model, typ.Name, ref) {
				// standard_object_shape_compile/org.tsv named N01, N03, N04, N11: a
				// named class reports a constructed absent object at the new token.
				qualifiedMiss = true
			}
			if qualifiedMiss {
				start = bodyOffset + expr.Pos
				end = start + len("new")
			}
			return []diagnostic.Diagnostic{{
				Severity:            diagnostic.Error,
				Code:                "GLADESEMA006",
				Message:             message,
				NativeMessage:       "Invalid type: " + ref,
				File:                typ.File,
				Range:               semaRange(source, start, end),
				HasNativeTokenRange: qualifiedMiss,
			}}
		}
	}
	if target, ok := constructability[normalizeName(resolvedTypeName)]; ok && !isConstructableType(target) {
		item := diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESEMA015",
			Message:  fmt.Sprintf("%s %q constructs non-instantiable %s %q", member.Kind, member.Name, target.Kind, target.Name),
			File:     typ.File,
			Range:    semaRange(source, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName))),
		}
		if scope.anonymous {
			// C014 and C031 point to the new token in the anonymous body.
			position := semaPosition(source, bodyOffset+expr.Pos)
			item.NativePosition = &position
		}
		return []diagnostic.Diagnostic{item}
	}
	if diagnostics, handled := a.checkIRCollectionConstructor(typ, member, typeName, expr, scope, pos, bodyOffset, source, model); handled {
		return diagnostics
	}
	if isSemaSObjectLike(resolvedTypeName, model) && len(expr.Args) == 0 {
		var diagnostics []diagnostic.Diagnostic
		for _, arg := range expr.NamedArgs {
			// Anonymous constructor captures reject these particular fields;
			// saved-class and other-field behavior follows its existing rule.
			anonymousReadOnly := storage.StandardFieldAssignmentRequiresNamedCode(resolvedTypeName, arg.Name) ||
				strings.EqualFold(resolvedTypeName, "ContentAsset") && strings.EqualFold(arg.Name, "ContentDocumentId")
			if a.inheritedContactShareField(resolvedTypeName, arg.Name, model) {
				return []diagnostic.Diagnostic{inheritedContactAccessDiagnostic(typ, member, bodyOffset+pos, bodyOffset+pos+len(typeName), source)}
			}
			if scope.anonymous && anonymousReadOnly {
				fieldName := resolvedTypeName + "." + arg.Name
				item := semaFieldAccessDiagnostic(typ, member, fieldName, "field is not writeable", bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)
				item.NativeMessage = "Field is not writeable: " + fieldName
				return []diagnostic.Diagnostic{item}
			}
			if message := semaReplayDescribeConstructorField(resolvedTypeName, arg.Name, model); message != "" {
				return []diagnostic.Diagnostic{semaPlatformEventDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)}
			}
			if fieldName, readOnly := semaFormulaReadOnlyField(model, resolvedTypeName, arg.Name); readOnly {
				item := semaFieldAccessDiagnostic(typ, member, fieldName, "field is not writeable", bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)
				item.Message = "Field is not writeable: " + fieldName
				return []diagnostic.Diagnostic{item}
			}
			// Constructor initializers require a declared field. Field-path
			// resolution can instead return an opaque compatibility fallback.
			// NATIVE auth_flow_default_positions/org.tsv fd_saved_FlowDefaultCtor
			// (saved 62.0; positions.tsv 3:31): a field the source API version
			// predates is not a constructor field, as it is not a readable one.
			// NATIVE contact_preference_fields_ungranted/org.tsv fls_donotcall_ctor
			// (anonymous 62.0; positions.tsv 1:18): neither is a field the
			// running user has no grant on.
			withheldMembers, _ := model.lookup(normalizeName(resolvedTypeName))
			withheld := withheldMembers.sobject && withheldMembers.withheldFields[normalizeName(arg.Name)]
			if !withheld && !semaProjectTypeShadowsPlatform(model, resolvedTypeName) {
				objectMembers, _, _ := semaLookupTypeMembers(model, resolvedTypeName)
				withheld = semaCustomFieldMissing(model, objectMembers, arg.Name) || a.missingPackageField(model, objectMembers, arg.Name)
			}
			if visible, captured := sourceFieldVersion(typ, resolvedTypeName, arg.Name); withheld || captured && !visible &&
				!semaProjectTypeShadowsPlatform(model, resolvedTypeName) && !a.explicitFeatureFieldDeclared(resolvedTypeName, arg.Name) {
				message := "Field does not exist: " + arg.Name + " on " + resolvedTypeName
				item := semaFieldAccessDiagnostic(typ, member, arg.Name, message, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)
				item.NativeMessage = message
				if expr.Pos > 0 || scope.anonymous {
					position := semaPosition(source, bodyOffset+expr.Pos)
					item.NativePosition = &position
					if withheld && (expr.Pos > 0 && !scope.anonymous || capturedAnonymousWithheldContactField(typ, resolvedTypeName, arg.Name, scope, model)) {
						item.Range = semaRange(source, position.Offset, position.Offset+len("new"))
						item.HasNativeTokenRange = true
					}
				}
				diagnostics = append(diagnostics, item)
				continue
			}
			field, exists := semaResolveField(model, resolvedTypeName, arg.Name, make(map[string]bool))
			// Feature compatibility fields in the shared provider are not
			// declarations in this org's metadata or enabled feature profile.
			if exists && storage.StandardObjectFieldRequiresFeature(resolvedTypeName, arg.Name) && !hasModifier(field.member.Modifiers, semaDeclaredFeatureFieldModifier) {
				exists = false
			}
			if !exists {
				definition := a.standardConstructorDefinition(resolvedTypeName, model.state.base.orgShapeFeatures, model)
				if name, declared := storage.ResolveFieldName(definition, "", arg.Name); declared {
					declaredField := definition.Fields[name]
					if declaredField.Formula != "" {
						fieldName := resolvedTypeName + "." + name
						item := semaFieldAccessDiagnostic(typ, member, fieldName, "field is not writeable", bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)
						item.Message = "Field is not writeable: " + fieldName
						return []diagnostic.Diagnostic{item}
					}
					field.member.Type = semaApexTypeForStorageField(declaredField)
					exists = true
				}
			}
			if !exists {
				// The standard baseline is one clean org's describe export, so it
				// can omit real standard fields (for example Account.Tradestyle).
				// Standard objects keep the open fallback, as field reads do.
				// AuthSession has a complete captured surface and stays strict.
				// Person custom fields come from Contact metadata even when the
				// project omits the Account object definition.
				personCustomField := semaHasAPISuffixFold(arg.Name, "__pc")
				if members, _, known := semaLookupTypeMembers(model, resolvedTypeName); known && members.sobject && (!members.partialSObject || personCustomField && strings.EqualFold(members.name, "Account")) && !strings.EqualFold(members.name, "SObject") && !semaOpenStandardSObjectForConstructor(members, arg.Name) {
					message := "Field does not exist: " + arg.Name + " on " + resolvedTypeName
					item := semaFieldAccessDiagnostic(typ, member, arg.Name, message, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)
					item.NativeMessage = message
					// NATIVE call_stack_depth_routes, contact_preference_fields_ungranted
					// and auth_flow_default_positions positions.tsv: anonymous and
					// saved compiles both point to the new token.
					if expr.Pos > 0 || scope.anonymous {
						position := semaPosition(source, bodyOffset+expr.Pos)
						item.NativePosition = &position
					}
					diagnostics = append(diagnostics, item)
				}
				continue
			}
			// Partial schema fields may exist without a known Apex value type.
			if field.member.Type != "" {
				target := resolvedTypeName + "." + arg.Name
				items := a.checkIRAssignmentType(typ, member, field.member.Type, target, arg.Expr, &scope, pos, bodyOffset, source, model, "initializes")
				for i := range items {
					valueType := resolveNestedTypeReference(model, typ.Name, a.inferIRExprType(arg.Expr, scope, model, typ.Name))
					items[i].NativeMessage = "Illegal assignment from " + valueType + " to " + field.member.Type
					if scope.anonymous && items[i].Code == "GLADESEMA018" {
						items[i].Message = items[i].NativeMessage
					}
				}
				diagnostics = append(diagnostics, items...)
			}
		}
		return diagnostics
	}
	argTypes := irCallArgTypes(a, expr.Args, scope, model, typ.Name)
	namedArgTypes := irCallNamedArgTypes(a, expr.NamedArgs, scope, model, typ.Name)
	if target, ok := model.lookup(normalizeName(resolvedTypeName)); ok && target.platform {
		if _, diagnosticName := semaFormulaPlatformType(resolvedTypeName); diagnosticName != "" {
			if params, ok := semaPlatformConstructorSignatures(resolvedTypeName); ok && len(params) == 0 {
				item := constructorDiagnostic(typ, member, "new "+typeName, "", bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)
				item.Message = fmt.Sprintf("Constructor not defined: [%s].<Constructor>(%s)", diagnosticName, strings.Join(argTypes, ", "))
				return []diagnostic.Diagnostic{item}
			}
		}
	}
	if len(expr.NamedArgs) == 0 {
		if diag, rejected := semaVisualforceConstructorDiagnostic(typ, resolvedTypeName, argTypes, model, bodyOffset+pos, source); rejected {
			return []diagnostic.Diagnostic{diag}
		}
	}
	if semaExplicitPlatformQualifiedName(typeName) {
		if params, ok := semaPlatformConstructorSignatures(resolvedTypeName); ok {
			if len(params) == 0 {
				return []diagnostic.Diagnostic{constructorDiagnostic(typ, member, "new "+typeName, fmt.Sprintf("no matching %s constructor with %d argument(s)", typeName, len(expr.Args)+len(expr.NamedArgs)), bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)}
			}
			if len(namedArgTypes) == 0 && semaArgsMatchAny(params, argTypes, model) {
				return nil
			}
			return []diagnostic.Diagnostic{constructorDiagnostic(typ, member, "new "+typeName, fmt.Sprintf("no matching %s constructor with %d argument(s)", typeName, len(expr.Args)+len(expr.NamedArgs)), bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)}
		}
	}
	target, ok := model.lookup(normalizeName(resolvedTypeName))
	if !ok {
		return nil
	}
	if target.platform && typ.IsTest && len(expr.NamedArgs) == 0 &&
		(typ.EffectiveAPIVersion == "62.0" || typ.EffectiveAPIVersion == "67.0") {
		if message := semaPaymentDecimalClassConstructorMessage(target, argTypes, model); message != "" {
			start := bodyOffset + expr.Pos
			item := constructorDiagnostic(typ, member, "new "+typeName, "", start, start+len("new"), source)
			item.Message = message
			item.NativeMessage = message
			item.HasNativeTokenRange = true
			return []diagnostic.Diagnostic{item}
		}
	}
	if len(target.constructors) == 0 {
		if target.constructorsAuthoritative {
			return []diagnostic.Diagnostic{nativeIRConstructorDiagnostic(typ, member, typeName, resolvedTypeName, argTypes, len(expr.NamedArgs), false, target.platform, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)}
		}
		if len(expr.Args) == 0 || a.allowsInheritedExceptionConstructor(resolvedTypeName, expr.Args, scope, model, typ.Name) {
			return nil
		}
		return []diagnostic.Diagnostic{nativeIRConstructorDiagnostic(typ, member, typeName, resolvedTypeName, argTypes, len(expr.NamedArgs), false, target.platform, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)}
	}
	if len(namedArgTypes) == 0 {
		if candidate, ok, ambiguous := bestConstructorByIRSOQLSingletonArgs(target.constructors, argTypes, expr.Args, model); ok {
			if visibilityDiagnostic, blocked := checkSemaMemberAccess(typ, member, "new "+typeName, resolvedMember{owner: target.name, member: candidate}, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source, model); blocked {
				return []diagnostic.Diagnostic{visibilityDiagnostic}
			}
			return nil
		} else if ambiguous {
			if semaAllowAmbiguousPlatformConstructor(resolvedTypeName, argTypes) || semaArgTypesContainUnknown(argTypes) {
				return nil
			}
			return []diagnostic.Diagnostic{nativeIRConstructorDiagnostic(typ, member, typeName, resolvedTypeName, argTypes, len(expr.NamedArgs), true, target.platform, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)}
		}
	}
	if candidate, ok, ambiguous := bestConstructorByArgTypes(target.constructors, argTypes, namedArgTypes, model); ok {
		if visibilityDiagnostic, blocked := checkSemaMemberAccess(typ, member, "new "+typeName, resolvedMember{owner: target.name, member: candidate}, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source, model); blocked {
			return []diagnostic.Diagnostic{visibilityDiagnostic}
		}
		return nil
	} else if ambiguous {
		if semaAllowAmbiguousPlatformConstructor(resolvedTypeName, argTypes) || semaArgTypesContainUnknown(argTypes) {
			return nil
		}
		return []diagnostic.Diagnostic{nativeIRConstructorDiagnostic(typ, member, typeName, resolvedTypeName, argTypes, len(expr.NamedArgs), true, target.platform, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)}
	}
	if !target.constructorsAuthoritative && a.allowsInheritedExceptionConstructor(resolvedTypeName, expr.Args, scope, model, typ.Name) {
		return nil
	}
	return []diagnostic.Diagnostic{nativeIRConstructorDiagnostic(typ, member, typeName, resolvedTypeName, argTypes, len(expr.NamedArgs), false, target.platform, bodyOffset+pos, bodyOffset+pos+max(1, len(typeName)), source)}
}

func semaAllowAmbiguousPlatformConstructor(typeName string, argTypes []string) bool {
	if !strings.EqualFold(typeName, "ApexPages.StandardSetController") || len(argTypes) != 1 {
		return false
	}
	return argTypes[0] == ""
}

func (a *Analyzer) allowsInheritedExceptionConstructor(typeName string, args []ir.Expr, scope irSemaScope, model *semaTypeMemberView, ownerType string) bool {
	if !semaTypeMatches(model, typeName, "Exception", make(map[string]bool)) {
		return false
	}
	argTypes := irCallArgTypes(a, args, scope, model, ownerType)
	return semaArgsMatchAny(inheritedExceptionConstructorSignatures(typeName), argTypes, model)
}

func semaAllowsInheritedExceptionConstructorArgs(typeName string, args []semaArg, scope map[string]string, model *semaTypeMemberView) bool {
	if !semaTypeMatches(model, typeName, "Exception", make(map[string]bool)) {
		return false
	}
	argTypes := make([]string, len(args))
	for i, arg := range args {
		argTypes[i] = inferSemaArgTypeWithModel(arg.text, scope, model)
	}
	return semaArgsMatchAny(inheritedExceptionConstructorSignatures(typeName), argTypes, model)
}

func inheritedExceptionConstructorSignatures(typeName string) [][]string {
	if strings.EqualFold(strings.TrimPrefix(typeName, "System."), "TouchHandledException") {
		return [][]string{{"String"}}
	}
	return [][]string{{}, {"String"}, {"Exception"}, {"String", "Exception"}}
}

func (a *Analyzer) checkIRCollectionConstructor(typ typesys.TypeSymbol, member typesys.MemberSymbol, typeName string, expr ir.Expr, scope irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView) ([]diagnostic.Diagnostic, bool) {
	args := expr.Args
	base, params := semaGenericBaseAndArgs(typeName)
	baseKey := normalizeName(base)
	if baseKey != "list" && baseKey != "set" && baseKey != "map" {
		return nil, false
	}
	// The parenthesized list constructor resolves its element type even
	// when the resulting list is never passed to EventBus.publish.
	if baseKey == "list" && len(params) == 1 && strings.EqualFold(params[0], "FileEvent") &&
		strings.HasPrefix(expr.Callee, "new:") && semaUnavailableFileEventType(typ, params[0], model) {
		start := bodyOffset + expr.Pos
		item := semaPlatformEventDiagnostic(typ, "Invalid type: "+params[0], start, start+len("new"), source)
		item.HasNativeTokenRange = true
		return []diagnostic.Diagnostic{item}, true
	}
	if len(args) == 0 {
		return nil, true
	}
	if len(args) == 1 && strings.HasPrefix(expr.Callee, "new:") {
		if message, refused := refusedCollectionCopy(typeName, a.inferIRExprType(args[0], scope, model, typ.Name), model); refused {
			d := collectionConstructorDiagnostic(typ, member, typeName, len(args), bodyOffset+pos, source)
			d.NativeMessage = message
			d.Message = message
			return []diagnostic.Diagnostic{d}, true
		}
	}
	if (baseKey == "list" || baseKey == "set") && len(params) == 1 {
		if len(args) == 1 {
			argType := a.inferIRExprType(args[0], scope, model, typ.Name)
			if baseKey == "list" && strings.EqualFold(argType, "Integer") {
				return nil, true
			}
			if argType == "" || strings.EqualFold(argType, "null") || semaAssignableToType(typeName, argType, model) || semaCollectionCopyConstructorAccepts(baseKey, params[0], argType, model) {
				return nil, true
			}
		}
		for _, arg := range args {
			argType := a.inferIRExprType(arg, scope, model, typ.Name)
			// An inline query in a record-list literal has the same single-record
			// context as assigning the query to a standalone record.
			if baseKey == "list" && strings.HasPrefix(expr.Callee, "newlit:") && arg.Kind == ir.ExprSOQL &&
				semaDMLRecordType(params[0], model) && semaSOQLSingletonAssignable(params[0], argType, "["+arg.Value+"]", model) {
				continue
			}
			if argType != "" && !strings.EqualFold(argType, "null") && !semaAssignableToType(params[0], argType, model) {
				d := collectionConstructorDiagnostic(typ, member, typeName, len(args), bodyOffset+pos, source)
				if strings.HasPrefix(expr.Callee, "newlit:") && semaRefusedCollection(params[0], argType, model) {
					d.NativeMessage = "Initial expression is of incorrect type, expected: " + params[0] + " but was: " + argType
				}
				return []diagnostic.Diagnostic{d}, true
			}
		}
		return nil, true
	}
	if baseKey == "map" && len(params) == 2 {
		// Native API 62/67/68, both routes: a String entry cannot initialize
		// a Schema.SObjectField value. Check the captured String-key shape
		// before the copy-constructor shortcut: __mapEntry itself has no
		// inferred type, so a single entry otherwise looks like an unknown arg.
		if len(args) == 1 && strings.EqualFold(params[0], "String") && strings.EqualFold(params[1], "Schema.SObjectField") {
			arg := args[0]
			if arg.Kind == ir.ExprCall && arg.Callee == "__mapEntry" && len(arg.Args) == 2 {
				entryKeyType := a.inferIRExprType(arg.Args[0], scope, model, typ.Name)
				entryValueType := a.inferIRExprType(arg.Args[1], scope, model, typ.Name)
				if strings.EqualFold(entryKeyType, "String") && strings.EqualFold(entryValueType, "String") {
					d := collectionConstructorDiagnostic(typ, member, typeName, len(args), bodyOffset+pos, source)
					d.Message = "Invalid value type String for Schema.SObjectField"
					d.NativeMessage = d.Message
					return []diagnostic.Diagnostic{d}, true
				}
			}
		}
		// The captured String/Object literal reports its unresolved value type
		// even though ordinary Object assignment accepts all known value types.
		if strings.EqualFold(params[0], "String") && strings.EqualFold(params[1], "Object") {
			for _, arg := range args {
				if arg.Kind != ir.ExprCall || arg.Callee != "__mapEntry" || len(arg.Args) != 2 {
					continue
				}
				valueType := a.inferIRExprType(arg.Args[1], scope, model, typ.Name)
				if a.unresolvedIRValueType(valueType, typ, model) {
					d := collectionConstructorDiagnostic(typ, member, typeName, len(args), bodyOffset+pos, source)
					d.NativeMessage = "Invalid value type " + valueType + " for Object"
					return []diagnostic.Diagnostic{d}, true
				}
			}
		}
		if len(args) == 1 {
			argType := a.inferIRExprType(args[0], scope, model, typ.Name)
			if argType == "" || strings.EqualFold(argType, "null") || semaAssignableToType(typeName, argType, model) || semaMapConstructorAccepts(params[0], params[1], argType, model) {
				return nil, true
			}
		}
		if semaMapEntriesAssignable(a, params[0], params[1], args, scope, model, typ.Name) {
			return nil, true
		}
	}
	return []diagnostic.Diagnostic{collectionConstructorDiagnostic(typ, member, typeName, len(args), bodyOffset+pos, source)}, true
}

func (a *Analyzer) unresolvedIRValueType(typeName string, typ typesys.TypeSymbol, model *semaTypeMemberView) bool {
	if typeName == "" || strings.EqualFold(typeName, "null") {
		return false
	}
	resolved := resolveNestedTypeReference(model, typ.Name, typeName)
	for _, ref := range extractTypeNames(resolved) {
		if !semaValueTypeKnownAtVersion(a, model, typ.Name, ref, typ.EffectiveAPIVersion) {
			return true
		}
	}
	return false
}

// The Object overload must not hide an unresolved declared field type.
// Native compiler captures show this recovery for String.valueOf and valid twins.
func (a *Analyzer) unresolvedIRStringValueOfDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, receiverType, method string, argTypes []string, start int, source string, model *semaTypeMemberView) (diagnostic.Diagnostic, bool) {
	if semaProjectTypeShadowsPlatform(model, receiverType) || !strings.EqualFold(semaCanonicalPlatformAlias(receiverType), "String") || !strings.EqualFold(method, "valueOf") || len(argTypes) != 1 || !a.unresolvedIRValueType(argTypes[0], typ, model) {
		return diagnostic.Diagnostic{}, false
	}
	d := collectionCallDiagnostic(typ, member, method, len(argTypes), start, start+max(1, len(method)), source)
	d.NativeMessage = fmt.Sprintf("Method does not exist or incorrect signature: void %s(%s) from the type String", method, argTypes[0])
	return d, true
}

func semaMapEntriesAssignable(a *Analyzer, keyType, valueType string, args []ir.Expr, scope irSemaScope, model *semaTypeMemberView, currentType string) bool {
	if len(args) == 0 {
		return true
	}
	for _, arg := range args {
		if arg.Kind != ir.ExprCall || arg.Callee != "__mapEntry" || len(arg.Args) != 2 {
			return false
		}
		entryKeyType := a.inferIRExprType(arg.Args[0], scope, model, currentType)
		if entryKeyType != "" && !strings.EqualFold(entryKeyType, "null") && !semaAssignableToType(keyType, entryKeyType, model) {
			return false
		}
		entryValueType := a.inferIRExprType(arg.Args[1], scope, model, currentType)
		if entryValueType != "" && !strings.EqualFold(entryValueType, "null") && !semaAssignableToType(valueType, entryValueType, model) {
			return false
		}
	}
	return true
}

func semaCollectionCopyConstructorAccepts(targetBase, targetElement, argType string, model *semaTypeMemberView) bool {
	sourceBase, sourceArgs := semaGenericBaseAndArgs(argType)
	sourceBaseKey := normalizeName(sourceBase)
	if sourceBaseKey != "list" && sourceBaseKey != "set" {
		return false
	}
	if (targetBase != "list" && targetBase != "set") || len(sourceArgs) != 1 {
		return false
	}
	return semaAssignableToType(targetElement, sourceArgs[0], model)
}

func semaMapConstructorAccepts(keyType, valueType, argType string, model *semaTypeMemberView) bool {
	if strings.EqualFold(argType, "Database.QueryResult") && strings.EqualFold(keyType, "Id") {
		return strings.EqualFold(valueType, "SObject") || isSemaSObjectLike(valueType, model)
	}
	sourceBase, sourceArgs := semaGenericBaseAndArgs(argType)
	sourceBaseKey := normalizeName(sourceBase)
	if sourceBaseKey == "map" && len(sourceArgs) == 2 {
		return semaAssignableToType(keyType, sourceArgs[0], model) && semaAssignableToType(valueType, sourceArgs[1], model)
	}
	if sourceBaseKey == "list" && len(sourceArgs) == 1 && (strings.EqualFold(keyType, "Id") || strings.EqualFold(keyType, "String")) {
		return semaAssignableToType(valueType, sourceArgs[0], model)
	}
	return false
}

// semaRepeatCallArgTypes makes checkIRCall infer the arguments again for every
// check and compare the types. The package tests set it.
var semaRepeatCallArgTypes bool

func irCallArgTypes(a *Analyzer, args []ir.Expr, scope irSemaScope, model *semaTypeMemberView, currentType string) []string {
	argTypes := make([]string, len(args))
	for i, arg := range args {
		// An explicitly qualified factory yields a compound location even
		// when the generated signature uses the short SObject name.
		if arg.Kind == ir.ExprCall && strings.EqualFold(arg.Callee, "System.Location.newInstance") {
			if _, shadowed := scope.lookup("System"); !shadowed {
				argTypes[i] = "System.Location"
				continue
			}
		}
		argType := resolveNestedTypeReference(model, currentType, a.inferIRExprType(arg, scope, model, currentType))
		argTypes[i] = semaIRSObjectConstructorPrecedence(model, argType, arg)
	}
	return argTypes
}

func irCallNamedArgTypes(a *Analyzer, args []ir.NamedArg, scope irSemaScope, model *semaTypeMemberView, currentType string) map[string]string {
	if len(args) == 0 {
		return nil
	}
	argTypes := make(map[string]string, len(args))
	for _, arg := range args {
		if arg.Name == "" {
			continue
		}
		argType := resolveNestedTypeReference(model, currentType, a.inferIRExprType(arg.Expr, scope, model, currentType))
		argTypes[arg.Name] = semaIRSObjectConstructorPrecedence(model, argType, arg.Expr)
	}
	return argTypes
}

func irCallArgsMatch(a *Analyzer, params []apexast.Parameter, args []ir.Expr, scope irSemaScope, model *semaTypeMemberView, currentType string) bool {
	if len(params) != len(args) {
		return false
	}
	for i, param := range params {
		argType := a.inferIRExprType(args[i], scope, model, currentType)
		if semaConversionScore(param.Type, argType, model) < 0 {
			return false
		}
	}
	return true
}

func (a *Analyzer) checkIRAssignmentType(typ typesys.TypeSymbol, member typesys.MemberSymbol, targetType, target string, expr ir.Expr, scope *irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView, verb string) []diagnostic.Diagnostic {
	targetType = resolveNestedTypeReference(model, typ.Name, targetType)
	valueType := resolveNestedTypeReference(model, typ.Name, a.inferIRExprType(expr, *scope, model, typ.Name))
	valueType = semaIRSObjectConstructorPrecedence(model, valueType, expr)
	if message := legacyIterableAssignment(typ.EffectiveAPIVersion, targetType, valueType, model); message != "" {
		start := bodyOffset + pos
		if verb == "initializes" && member.Kind != apexast.DeclarationField {
			if at, _, ok := localInitializerTokens(source, start, targetType, target); ok {
				start = at
			}
		}
		return []diagnostic.Diagnostic{{Severity: diagnostic.Error, Code: "GLADESEMA018", Message: message, NativeMessage: message, File: typ.File,
			Range: semaRange(source, start, start+max(1, len(target)))}}
	}
	if expr.Kind == ir.ExprCall && strings.EqualFold(valueType, "SObject") && semaDMLConcreteRecordType(targetType, model) {
		path, method, _ := splitSemaMethodPath(expr.Callee)
		receiverType := semaIRReceiverType(path, *scope, model, typ.Name)
		if expr.Left != nil {
			method = expr.Callee
			receiverType = a.inferIRExprType(*expr.Left, *scope, model, typ.Name)
		}
		if strings.EqualFold(method, "getSObject") && semaDMLRecordType(receiverType, model) {
			message := "Illegal assignment from SObject to " + targetType
			return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(target)), source)}
		}
	}
	if member.Kind != apexast.DeclarationField && verb == "initializes" && !strings.Contains(target, ".") && semaGenericInterfaceDirectAssignmentRejected(targetType, valueType, expr, model) {
		return []diagnostic.Diagnostic{typeContractDiagnostic(typ, member, "generic interface initialization requires an explicit cast", bodyOffset+pos, bodyOffset+pos+max(1, len(target)), source)}
	}
	if expr.Kind == ir.ExprVariable && strings.EqualFold(targetType, "Object") && !strings.EqualFold(valueType, "null") && !semaValueTypeKnownAtVersion(a, model, typ.Name, valueType, typ.EffectiveAPIVersion) {
		refs := extractTypeNames(valueType)
		if len(refs) == 1 && strings.EqualFold(refs[0], valueType) {
			return []diagnostic.Diagnostic{{Severity: diagnostic.Error, Code: "GLADESEMA018", Message: "Illegal assignment from " + valueType + " to Object", File: typ.File, Range: semaRange(source, bodyOffset+pos, bodyOffset+pos+max(1, len(target)))}}
		}
	}
	if strings.EqualFold(valueType, "void") && semaIRExprLooksLikeIndexAssignmentValue(expr, source, bodyOffset+pos) {
		valueType = resolveNestedTypeReference(model, typ.Name, a.inferIRExprType(expr.Args[1], *scope, model, typ.Name))
	}
	if valueType == "" || valueType == "null" || (verb == "initializes" && member.Kind != apexast.DeclarationField && expr.Kind == ir.ExprVariable && (strings.EqualFold(targetType, "commercepayments.GatewayResponse") || !strings.Contains(expr.Name, ".")) && semaPaymentFlowInterfaceAssignment(typ, member, model, targetType, valueType)) || semaAssignableToType(targetType, valueType, model) || semaIRPlatformEnumTypeFieldAssignable(targetType, target, valueType, model) || (expr.Kind == ir.ExprSOQL && semaSOQLSingletonAssignable(targetType, valueType, "["+expr.Value+"]", model)) || semaIRSOQLNullCoalesceAssignable(targetType, valueType, expr, model) || a.semaIRSOQLConditionalAssignable(targetType, expr, *scope, model, typ.Name) {
		return nil
	}
	if semaDMLStringLocaleProperty(targetType, target, valueType, *scope, model, typ.Name) || a.usesHiddenField(expr, *scope, model) {
		return nil
	}
	if verb == "initializes" && strings.EqualFold(valueType, "Object") &&
		a.semaConditionalDatabaseQuery(targetType, expr, *scope, model, typ) {
		return nil
	}
	expression := ""
	switch expr.Kind {
	case ir.ExprSOQL:
		expression = "[" + expr.Value + "]"
	case ir.ExprVariable:
		expression = expr.Name
	}
	bindings := scope.flat()
	if verb == "initializes" && semaChildRelationshipSingletonAssignable(targetType, valueType, expression, bindings, model) {
		return nil
	}
	if a.semaIRPlatformCacheAssignment(typ, targetType, valueType, expr, *scope, model) {
		message := semaPlatformCacheAssignmentMessage(targetType, valueType, model)
		return []diagnostic.Diagnostic{semaPlatformCacheDiagnostic(typ, "GLADESEMA018", message, bodyOffset+pos, bodyOffset+pos+max(1, len(target)), source)}
	}
	if message, reports := semaReportsAssignmentMessage(targetType, valueType, model); reports {
		return []diagnostic.Diagnostic{semaReportsDiagnostic(typ, "GLADESEMA018", message, bodyOffset+pos, bodyOffset+pos+max(1, len(target)), source)}
	}
	if method, standard := a.irStandardControllerCall(expr, *scope, model, typ.Name); standard {
		if message, captured := standardControllerAssignmentMessage(targetType, valueType, method); captured {
			diag := visualforceControllerDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+max(1, len(target)), source)
			diag.Code = visualforceControllerAssignmentCode
			return []diagnostic.Diagnostic{diag}
		}
	}
	if diag, rejected := a.semaVisualforceSetControllerAssignment(typ, targetType, valueType, expr, *scope, model, bodyOffset+pos, bodyOffset+pos+max(1, len(target)), source); rejected {
		return []diagnostic.Diagnostic{diag}
	}
	message := fmt.Sprintf("%s %q %s %s with %s", member.Kind, member.Name, verb, target, valueType)
	if native := a.semaIRGovernorAssignmentMessage(targetType, valueType, expr, *scope, model, typ.Name); native != "" {
		message = native
	}
	message = semaRelationshipAssignmentMessage(targetType, valueType, expression, bindings, model, message)
	message = semaAggregateAssignmentMessage(targetType, valueType, expression, model, message)
	if root, _, qualified := strings.Cut(target, "."); qualified && strings.EqualFold(semaCanonicalPlatformAlias(semaIRReceiverType(root, *scope, model, typ.Name)), "AsyncOptions") && !semaProjectTypeShadowsPlatform(model, "AsyncOptions") {
		message = fmt.Sprintf("Illegal assignment from %s to %s", valueType, targetType)
	}
	nativeMessage := semaDMLAssignmentMessage(targetType, valueType, "", model)
	if triggerMessage := semaTriggerAssignmentMessage(targetType, valueType, expr, *scope, model); triggerMessage != "" {
		nativeMessage = triggerMessage
	}
	if nativeMessage == "" {
		if root, _, qualified := strings.Cut(target, "."); qualified {
			nativeMessage = semaDMLAssignmentMessage(targetType, valueType, semaIRReceiverType(root, *scope, model, typ.Name), model)
		}
	}
	if nativeMessage != "" {
		message = nativeMessage
	}
	if native, ok := semaIRSearchAssignmentMessage(targetType, valueType, expr, *scope, model); ok {
		message = native
	}
	if nativeMessage := semaMessagingAssignmentMessage(targetType, valueType, "", model); nativeMessage != "" {
		message = nativeMessage
	} else if root, _, qualified := strings.Cut(target, "."); qualified {
		if nativeMessage := semaMessagingAssignmentMessage(targetType, valueType, semaIRReceiverType(root, *scope, model, typ.Name), model); nativeMessage != "" {
			message = nativeMessage
		}
	}
	if strings.EqualFold(targetType, "Blob") && strings.EqualFold(valueType, "String") {
		if root, field, ok := strings.Cut(target, "."); ok && strings.EqualFold(field, "responseBody") {
			receiver := semaIRReceiverType(root, *scope, model, typ.Name)
			if semaHTTPReceiver(receiver) == "RestResponse" && !semaProjectTypeShadowsPlatform(model, receiver) {
				message = "Illegal assignment from String to Blob"
			}
		}
	}
	d := diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     "GLADESEMA018",
		Message:  message,
		File:     typ.File,
		Range:    semaRange(source, bodyOffset+pos, bodyOffset+pos+max(1, len(target))),
	}
	if strings.HasPrefix(message, "Illegal assignment from ") {
		d.NativeMessage = message
	} else {
		d.NativeMessage = assignmentDiagnosticMessage(qualifiedDiagnosticType(model, typ.Name, targetType), qualifiedDiagnosticType(model, typ.Name, valueType), model)
	}
	// The captured row preserves rejection of Account assigned to the List-setting
	// Id owner field; the field provider now resolves on both routes.
	if targetType == "Id" && valueType == "Account" && !semaProjectTypeShadowsPlatform(model, valueType) && a.listSettingOwnerAssignment(target, *scope, model, typ.Name) {
		d.NativeMessage = "Illegal assignment from Account to Id"
	}
	if strings.EqualFold(targetType, "Integer") && strings.EqualFold(valueType, "String") {
		d.NativeMessage = "Illegal assignment from String to Integer"
	}
	if verb == "initializes" && member.Kind != apexast.DeclarationField {
		// The org locates the declarator of a local variable.
		// NATIVE local_initializer_position internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
		if nameStart, _, ok := localInitializerTokens(source, bodyOffset+pos, targetType, target); ok {
			position := semaPosition(source, nameStart)
			d.NativePosition = &position
		}
	}
	if verb != "initializes" && !scope.anonymous {
		d.NativePosition = assignedPathPosition(source, bodyOffset+pos, target)
	}
	if target, ok := model.lookupName(targetType); ok && target.kind == apexast.DeclarationEnum && !target.platform {
		d.NativeMessage = "Illegal assignment from " + valueType + " to " + targetType
	}
	return []diagnostic.Diagnostic{d}
}

func semaIRPlatformEnumTypeFieldAssignable(targetType, target, valueType string, model *semaTypeMemberView) bool {
	if !strings.EqualFold(targetType, "String") {
		return false
	}
	lastDot := strings.LastIndex(target, ".")
	if lastDot < 0 || !strings.EqualFold(target[lastDot+1:], "type") {
		return false
	}
	members, _, ok := semaLookupTypeMembers(model, valueType)
	return ok && members.dependency && members.kind == apexast.DeclarationEnum
}

func semaIRExprLooksLikeIndexAssignmentValue(expr ir.Expr, source string, pos int) bool {
	if expr.Kind != ir.ExprCall || !strings.EqualFold(expr.Callee, "set") || expr.Left == nil || len(expr.Args) != 2 {
		return false
	}
	if pos < 0 || pos >= len(source) {
		return false
	}
	end := semaStatementEnd(source, pos)
	if end <= pos || end > len(source) {
		return false
	}
	statement := source[pos:end]
	eq := strings.IndexByte(statement, '=')
	if eq < 0 {
		return false
	}
	for i := eq + 1; i < len(statement); i++ {
		if statement[i] != ']' {
			continue
		}
		next := i + 1
		for next < len(statement) && isWhitespace(statement[next]) {
			next++
		}
		if next < len(statement) && statement[next] == '=' {
			return true
		}
	}
	return false
}

func (a *Analyzer) checkIRReturnType(typ typesys.TypeSymbol, member typesys.MemberSymbol, returnType string, expr ir.Expr, scope *irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	legacyGetter := !scope.anonymous && semaNamedApexSourceType(typ) &&
		semaLegacyGetterReturnAPI(semaGetterSourceAPI(typ, member))
	start := bodyOffset + pos
	if legacyGetter && expr.Kind == "" {
		d := returnTypeDiagnostic(typ, member, fmt.Sprintf("method must return %s", returnType), start, start+len("return"), source)
		d.NativeMessage = "Missing return statement required return type: " + returnType
		return []diagnostic.Diagnostic{d}
	}
	valueType := resolveNestedTypeReference(model, typ.Name, a.inferIRExprType(expr, *scope, model, typ.Name))
	valueType = semaIRSObjectConstructorPrecedence(model, valueType, expr)
	if valueType == "" || valueType == "null" || semaReturnAssignableToType(returnType, valueType, model) || semaQueryLocatorReturnsIterable(returnType, valueType) || (expr.Kind == ir.ExprSOQL && semaSOQLSingletonAssignable(returnType, valueType, "["+expr.Value+"]", model)) || semaIRSOQLNullCoalesceAssignable(returnType, valueType, expr, model) || a.semaIRSOQLConditionalAssignable(returnType, expr, *scope, model, typ.Name) ||
		a.usesHiddenField(expr, *scope, model) {
		return nil
	}
	// A legacy getter may reach this check for a return after another return.
	// Validate the inferred value of this return independently of the others.
	if !legacyGetter && strings.EqualFold(returnType, "Boolean") && semaMemberReturnSourceLooksBoolean(source, 0, len(source)) {
		return nil
	}
	end := start + max(1, len(valueType))
	if legacyGetter {
		end = start + len("return")
	}
	d := returnTypeDiagnostic(typ, member, fmt.Sprintf("returns %s from %s method", valueType, returnType), start, end, source)
	if strings.EqualFold(returnType, "String") && sameSemaSignatureType(valueType, "List<String>") {
		d.IncompatibleMethodOwner = a.lexicalPublisherReturnOwner(typ, expr, scope, model)
	}
	if native := semaQueryLocatorReturnNativeMessage(returnType, valueType, model, typeUsesAPIVersionAtLeast(typ, 62) && capturedInlineIntegerIterator(expr, model)); native != "" {
		d.NativeMessage = native
	} else if native := paginationActionReturnConversion(typ, member, returnType, valueType, model); native != "" {
		d.NativeMessage = native
	} else if native := semaInnerReturnConversion(returnType, valueType, model); native != "" {
		d.NativeMessage = native
	} else if member.Kind == apexast.DeclarationMethod && len(member.Parameters) == 0 {
		d.NativeMessage = capturedListReturnConversion(returnType, valueType, model)
	}
	return []diagnostic.Diagnostic{d}
}

// An enclosing subscriber publisher fixes the result of this call even when
// the reader also inherits a callable publisher from another namespace. The
// captured package classes use API 45 and the subscriber classes share an API.
func (a *Analyzer) lexicalPublisherReturnOwner(typ typesys.TypeSymbol, expr ir.Expr, scope *irSemaScope, model *semaTypeMemberView) string {
	if (typ.EffectiveAPIVersion != "62.0" && typ.EffectiveAPIVersion != "67.0") || typ.IsTest || scope.anonymous ||
		expr.Kind != ir.ExprCall || !strings.EqualFold(expr.Callee, "EventBus.publish") || len(expr.Args) != 1 {
		return ""
	}
	if _, bound := scope.lookup("EventBus"); bound || !strings.EqualFold(a.inferIRExprType(expr.Args[0], *scope, model, typ.Name), "Account") {
		return ""
	}
	selected := semaLexicalCallReceiver(model, typ.Name, "EventBus", "publish")
	if !strings.EqualFold(selected, typ.OwnerName+".EventBus") {
		return ""
	}
	inherited, ok := model.lookupName(typ.SuperClass + ".EventBus")
	if !ok || !inherited.dependency || inherited.requestedAPIVersion != "45.0" ||
		!hasModifier(inherited.modifiers, "global") || strings.EqualFold(inherited.namespace, typ.Namespace) {
		return ""
	}
	methods := filterResolvedMethodsByReceiverMode(resolveMemberMethods(model, inherited.name, "publish"), "class")
	target, found, ambiguous := bestResolvedMemberByArgTypes(methods, []string{"Account"}, model)
	if !found || ambiguous || !hasModifier(target.member.Modifiers, "global") || !strings.EqualFold(target.member.Type, "String") {
		return ""
	}
	if provider, ok := model.lookupName(target.owner); !ok || provider.requestedAPIVersion != inherited.requestedAPIVersion {
		return ""
	}
	localMethods := filterResolvedMethodsByReceiverMode(resolveMemberMethods(model, selected, "publish"), "class")
	local, found, ambiguous := bestResolvedMemberByArgTypes(localMethods, []string{"Account"}, model)
	owner, known := model.lookupName(local.owner)
	if !found || ambiguous || !known || owner.dependency || owner.platform || owner.effectiveAPIVersion != typ.EffectiveAPIVersion {
		return ""
	}
	return selected
}

// semaIRSObjectConstructorPrecedence mirrors semaResolveConstructedExpressionType for the
// IR-based type inference path: when expr is a `new Type(field = value, ...)` call, that
// SObject field-initializer syntax only exists for real SObjects, so a genuine standard
// SObject named Type takes precedence over a same-named nested Apex class that nested-class
// resolution would otherwise prefer.
func semaIRSObjectConstructorPrecedence(model *semaTypeMemberView, resolved string, expr ir.Expr) string {
	if expr.Kind != ir.ExprCall || !strings.HasPrefix(expr.Callee, "new:") || len(expr.NamedArgs) == 0 {
		return resolved
	}
	bareName := strings.TrimPrefix(expr.Callee, "new:")
	return semaSObjectConstructorPrecedence(model, resolved, bareName, true)
}

func semaMemberReturnSourceLooksBoolean(source string, start, end int) bool {
	if start < 0 {
		start = 0
	}
	if end <= start || end > len(source) {
		end = len(source)
	}
	body := source[start:end]
	for offset := 0; ; {
		idx := strings.Index(body[offset:], "return")
		if idx < 0 {
			return false
		}
		returnStart := offset + idx
		exprStart := returnStart + len("return")
		if returnStart > 0 && isIdentifierByte(body[returnStart-1]) || exprStart < len(body) && isIdentifierByte(body[exprStart]) {
			offset = exprStart
			continue
		}
		exprEnd := strings.Index(body[exprStart:], ";")
		if exprEnd < 0 {
			return false
		}
		expr := strings.TrimSpace(body[exprStart : exprStart+exprEnd])
		for _, op := range []string{"&&", "||", "==", "!=", "<=", ">=", "<", ">"} {
			if strings.Contains(expr, op) {
				return true
			}
		}
		if strings.EqualFold(expr, "true") || strings.EqualFold(expr, "false") {
			return true
		}
		offset = exprStart + exprEnd + 1
		if offset >= len(body) {
			return false
		}
	}
}

func (a *Analyzer) checkIRConditionType(typ typesys.TypeSymbol, member typesys.MemberSymbol, expr ir.Expr, scope *irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	valueType := a.inferIRExprType(expr, *scope, model, typ.Name)
	if valueType == "" || strings.EqualFold(valueType, "Boolean") {
		return nil
	}
	return []diagnostic.Diagnostic{{
		Severity: diagnostic.Error,
		Code:     "GLADESEMA020",
		Message:  fmt.Sprintf("%s %q uses %s expression as a Boolean condition", member.Kind, member.Name, valueType),
		File:     typ.File,
		Range:    semaRange(source, bodyOffset+pos, bodyOffset+pos+max(1, len(valueType))),
	}}
}

// NATIVE setup_catalog/org.tsv:6,11,16,21. A relationship call can
// take its record type from the loop, like a query.
func (a *Analyzer) loopOverRecordChildren(expr ir.Expr, scope irSemaScope, model *semaTypeMemberView, currentType string) bool {
	if expr.Kind != ir.ExprCall || len(expr.Args) != 1 {
		return false
	}
	receiver, method, qualified := splitSemaMethodPath(expr.Callee)
	if !qualified {
		method = expr.Callee
	}
	if !strings.EqualFold(strings.TrimPrefix(method, "__safe_call:"), "getSObjects") {
		return false
	}
	if expr.Left != nil {
		return isSemaSObjectLike(a.inferIRExprType(*expr.Left, scope, model, currentType), model)
	}
	return qualified && isSemaSObjectLike(semaTextCallReceiverType(receiver, method, model.frozen(scope.flat()), model), model)
}

func (a *Analyzer) checkIRForEachType(typ typesys.TypeSymbol, member typesys.MemberSymbol, inst ir.Instruction, scope irSemaScope, bodyOffset int, source string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	targetType := resolveNestedTypeReference(model, typ.Name, inst.Type)
	if savedStandardObjectTypeUnavailable(typ, targetType, model) {
		start, end, found := semaIRNameSpan(source, bodyOffset+inst.Pos, inst.Type)
		message := "Invalid type: " + inst.Type
		return []diagnostic.Diagnostic{{Severity: diagnostic.Error, Code: "GLADESEMA006", Message: message, NativeMessage: message, File: typ.File,
			Range: semaRange(source, start, end), HasNativeTokenRange: found}}
	}
	iterableType := a.inferIRExprType(inst.Expr, scope, model, typ.Name)
	if iterableType == "" {
		return nil
	}
	if strings.EqualFold(iterableType, "Object") {
		return nil
	}
	elementType, ok := semaInheritedIterableElementType(iterableType, model)
	if !ok && strings.EqualFold(iterableType, "SObject") && semaIRExprLooksLikeCustomRelationship(inst.Expr) {
		elementType, ok = "SObject", true
	}
	if !ok {
		return []diagnostic.Diagnostic{{
			Severity: diagnostic.Error,
			Code:     "GLADESEMA024",
			Message:  fmt.Sprintf("%s %q enhanced-for iterates non-collection type %s", member.Kind, member.Name, iterableType),
			File:     typ.File,
			Range:    semaRange(source, bodyOffset+inst.Pos, bodyOffset+inst.Pos+max(1, len(iterableType))),
		}}
	}
	if strings.EqualFold(iterableType, "Database.QueryResult") {
		targetBase, targetArgs := semaGenericBaseAndArgs(targetType)
		if strings.EqualFold(targetBase, "List") && (len(targetArgs) == 0 || strings.EqualFold(targetArgs[0], "SObject") || isSemaSObjectLike(targetArgs[0], model)) {
			return nil
		}
	}
	if inst.Expr.Kind == ir.ExprSOQL && strings.EqualFold(semaSOQLLiteralFallbackObject(inst.Expr.Value), "Address") &&
		(strings.EqualFold(targetType, "Address") || strings.EqualFold(targetType, "System.Address")) && !semaProjectTypeShadowsPlatform(model, targetType) {
		// NATIVE the unqualified loop type is System.Address, not the queried record
		// g2p_address/org.tsv:2 vec_anon 50.0
		return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, "Loop variable must be a generic SObject or List or a concrete SObject or List of: Address", bodyOffset+inst.Pos, bodyOffset+inst.Pos+max(1, len(inst.Name)), source)}
	}
	if inst.Expr.Kind == ir.ExprSOQL {
		targetBase, targetArgs := semaGenericBaseAndArgs(targetType)
		if strings.EqualFold(targetBase, "List") && (len(targetArgs) == 0 || semaAssignableToType(targetArgs[0], elementType, model)) {
			return nil
		}
	}
	// NATIVE element_through_a_wider_name/org.tsv:26-29. The declared
	// element type governs the loop. A query can take its type from the loop.
	if (strings.EqualFold(elementType, "SObject") || strings.EqualFold(elementType, "Object")) &&
		!strings.EqualFold(targetType, "SObject") && isSemaSObjectLike(targetType, model) &&
		inst.Expr.Kind != ir.ExprSOQL && !semaDatabaseDynamicQueryTextCall(inst.Expr.Callee) &&
		!semaHasLowerPrefix(inst.Expr.Name, "trigger.") && !a.loopOverRecordChildren(inst.Expr, scope, model, typ.Name) {
		base, args := semaGenericBaseAndArgs(iterableType)
		if len(args) == 1 && (strings.EqualFold(base, "List") || strings.EqualFold(base, "Set")) {
			message := "Invalid loop variable type expected " + elementType + " was " + targetType
			return []diagnostic.Diagnostic{{Severity: diagnostic.Error, Code: "GLADESEMA024", Message: message, NativeMessage: message, File: typ.File,
				Range: semaRange(source, bodyOffset+inst.Pos, bodyOffset+inst.Pos+len("for"))}}
		}
	}
	if elementType == "" || semaAssignableToType(targetType, elementType, model) {
		return nil
	}
	d := diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     "GLADESEMA024",
		Message:  fmt.Sprintf("%s %q enhanced-for assigns %s elements to %s variable %q", member.Kind, member.Name, elementType, targetType, inst.Name),
		File:     typ.File,
		Range:    semaRange(source, bodyOffset+inst.Pos, bodyOffset+inst.Pos+max(1, len(inst.Name))),
	}
	if semaRefusedCollection(targetType, elementType, model) {
		d.NativeMessage = "Invalid loop variable type expected " + elementType + " was " + targetType
	}
	return []diagnostic.Diagnostic{d}
}

func (a *Analyzer) inferIRExprType(expr ir.Expr, scope irSemaScope, model *semaTypeMemberView, currentType string) string {
	if model != nil && model.bodyOwner != nil && (expr.Kind == ir.ExprVariable || expr.Kind == ir.ExprCall && expr.Left == nil) && a.readsHiddenVariable(expr, scope, model) {
		return ""
	}
	switch expr.Kind {
	case ir.ExprLiteral:
		if len(expr.Value) > 1 && semaHasLowerSuffix(expr.Value, "l") && semaIntLiteral(expr.Value[:len(expr.Value)-1]) {
			return "Long"
		}
		return inferSemaArgType(expr.Value, scope.flat())
	case ir.ExprVariable:
		if semaHasLowerSuffix(strings.TrimSpace(expr.Name), ".class") {
			return "Type"
		}
		if typ, ok := scope.lookup(expr.Name); ok {
			return typ
		}
		if semaLooksLikeSObjectFieldStringPropertyPath(expr.Name) {
			return "String"
		}
		if semaLooksLikeCustomShareRowCauseToken(expr.Name, model) {
			return "String"
		}
		if root, field, ok := strings.Cut(expr.Name, "."); ok {
			if _, scoped := scope.lookup(root); !scoped {
				if target, staticOK := semaStaticClassFieldPathMemberInContext(model, currentType, root, field); staticOK && !hasModifier(target.member.Modifiers, semaSyntheticStandardSObjectFieldModifier) {
					return target.member.Type
				}
			}
		}
		if semaIRCustomLabelReference(expr.Name, scope, model, currentType) {
			return "String"
		}
		if semaIRExprLooksLikeStaticSObjectToken(expr.Name, scope, model) {
			if semaLooksLikeSObjectDescribeFieldResultPath(expr.Name) {
				return "Schema.DescribeFieldResult"
			}
			if semaLooksLikeSObjectFieldTokenInModel(expr.Name, model) {
				return "Schema.SObjectField"
			}
			if semaLooksLikeSObjectTypeTokenInModel(expr.Name, model) {
				return "Schema.SObjectType"
			}
		}
		if root, _, hasMember := strings.Cut(expr.Name, "."); !hasMember || root == "" {
			if typ := semaEnumValuePathType(model, expr.Name); typ != "" {
				return typ
			}
		} else if _, scoped := scope.lookup(root); !scoped {
			if typ := semaEnumValuePathType(model, expr.Name); typ != "" {
				return typ
			}
		}
		if root, field, ok := strings.Cut(expr.Name, "."); ok {
			if semaIRSameSpelledLocalSObjectTypeRead(expr.Name, scope, model) {
				return ""
			}
			if receiverType := semaIRReceiverType(root, scope, model, currentType); receiverType != "" {
				if target, ok := semaResolveFieldPath(model, receiverType, field); ok {
					return target.member.Type
				}
			}
		}
	case ir.ExprCall:
		if semaIRIncrementCall(expr) && expr.Left != nil && !scope.anonymous {
			return a.inferIRExprType(*expr.Left, scope, model, currentType)
		}
		if strings.EqualFold(expr.Callee, "__coalesce") && len(expr.Args) == 2 {
			leftType := a.inferIRExprType(expr.Args[0], scope, model, currentType)
			rightType := a.inferIRExprType(expr.Args[1], scope, model, currentType)
			if semaCoalesceSOQLSingletonAssignable(expr.Args[0], leftType, rightType, model) {
				return rightType
			}
			return semaCommonType(leftType, rightType, model)
		}
		if strings.EqualFold(expr.Callee, "__ternary") && len(expr.Args) == 3 {
			trueType := a.inferIRExprType(expr.Args[1], scope, model, currentType)
			falseType := a.inferIRExprType(expr.Args[2], scope, model, currentType)
			return semaCommonType(trueType, falseType, model)
		}
		if (strings.HasPrefix(expr.Callee, "__field:") || strings.HasPrefix(expr.Callee, "__safe_field:")) && expr.Left != nil {
			receiverType := resolveNestedTypeReference(model, currentType, a.inferIRExprType(*expr.Left, scope, model, currentType))
			if receiverType == "" && semaIRExprLooksLikeTypeReceiver(*expr.Left, scope, model) {
				if receiverPath, ok := semaIRExprTypeReceiverPath(*expr.Left); ok {
					receiverType = resolveNestedTypeReference(model, currentType, receiverPath)
				}
			}
			if receiverType == "" {
				return ""
			}
			field := strings.TrimPrefix(strings.TrimPrefix(expr.Callee, "__safe_field:"), "__field:")
			if semaIRExprLooksLikeTypeReceiver(*expr.Left, scope, model) && isSemaSObjectLike(receiverType, model) && semaFieldTokenPart(field) {
				if strings.EqualFold(field, "SObjectType") {
					return "Schema.SObjectType"
				}
				return "Schema.SObjectField"
			}
			if target, ok := semaResolveFieldPath(model, receiverType, field); ok {
				// Native provenance C009-C013/C020-C021: null safe reads
				// still have the final field type resolved in its declaring owner.
				return a.visibleMemberType(model, target.owner, resolveNestedTypeReference(model, target.owner, target.member.Type))
			}
			return ""
		}
		if strings.HasPrefix(expr.Callee, "__assign:") {
			name := strings.TrimPrefix(expr.Callee, "__assign:")
			if typ, ok := scope.lookup(name); ok {
				return typ
			}
			if len(expr.Args) == 1 {
				return a.inferIRExprType(expr.Args[0], scope, model, currentType)
			}
			return ""
		}
		if expr.Operator == "[]=" && expr.Callee == "set" && expr.Left != nil && len(expr.Args) == 2 {
			// Assignment has the slot's declared type; an explicit List.set
			// remains Void and retains its ordinary argument checks.
			target := expr
			target.Callee, target.Operator = "get", "[]"
			target.Args = target.Args[:1]
			return a.inferIRExprType(target, scope, model, currentType)
		}
		if strings.HasPrefix(expr.Callee, "__cast:") {
			return a.visibleValueType(model, resolveNestedTypeReference(model, currentType, strings.TrimPrefix(expr.Callee, "__cast:")))
		}
		if strings.HasPrefix(expr.Callee, "new:") {
			return a.visibleValueType(model, resolveNestedTypeReference(model, currentType, strings.TrimPrefix(expr.Callee, "new:")))
		}
		if strings.HasPrefix(expr.Callee, "newlit:") {
			return resolveNestedTypeReference(model, currentType, strings.TrimPrefix(expr.Callee, "newlit:"))
		}
		if typ := a.inferFlattenedIRCallType(expr, scope, model, currentType); typ != "" {
			return typ
		}
		if expr.Left != nil {
			receiverType := a.inferIRExprType(*expr.Left, scope, model, currentType)
			return a.inferIRCallTypeWithReceiver(expr, receiverType, scope, model, currentType)
		}
		if receiver, method, ok := splitSemaMethodPath(expr.Callee); ok {
			receiverType := semaTextCallReceiverType(receiver, method, model.frozen(scope.flat()), model)
			return semaResolvedIRCallReturnType(a, model, receiverType, method, expr.Args, scope, currentType, semaTextCallReceiverMode(receiver, scope.flat(), model))
		}
		return semaResolvedIRCallReturnType(a, model, currentType, expr.Callee, expr.Args, scope, currentType, "implicit")
	case ir.ExprUnary:
		switch expr.Operator {
		case "!":
			return "Boolean"
		case "-", "~":
			if expr.Left != nil {
				return a.inferIRExprType(*expr.Left, scope, model, currentType)
			}
			if expr.Right != nil {
				return a.inferIRExprType(*expr.Right, scope, model, currentType)
			}
		}
	case ir.ExprBinary:
		leftType := ""
		rightType := ""
		if expr.Left != nil {
			leftType = a.inferIRExprType(*expr.Left, scope, model, currentType)
		}
		if expr.Right != nil {
			rightType = a.inferIRExprType(*expr.Right, scope, model, currentType)
		}
		return ir.BinaryResultType(expr.Operator, leftType, rightType)
	case ir.ExprSOQL:
		return semaSOQLLiteralType(expr.Value)
	}
	return ""
}

// inferIRCallTypeWithReceiver is the ordinary receiver-call branch of inference.
// A caller may reuse a receiver type only while its scope and model are unchanged.
func (a *Analyzer) inferIRCallTypeWithReceiver(expr ir.Expr, receiverType string, scope irSemaScope, model *semaTypeMemberView, currentType string) string {
	method := expr.Callee
	if _, cutMethod, ok := strings.Cut(expr.Callee, "."); ok {
		method = cutMethod
	}
	method = strings.TrimPrefix(method, "__safe_call:")
	if sig, ok := semaEnumMethodSignature(model, receiverType, method); ok {
		return sig.returnType
	}
	if typ := semaResolvedIRCallReturnType(a, model, receiverType, method, expr.Args, scope, currentType, semaIRCallReceiverMode(expr, scope, model)); typ != "" {
		return typ
	}
	if sig, ok := semaSObjectCloneSignature(model, receiverType, method); ok {
		return sig.returnType
	}
	if sig, ok := semaCollectionMethodSignature(receiverType, method); ok {
		return sig.returnTypeForArity(len(expr.Args))
	}
	if strings.EqualFold(method, "set") && len(expr.Args) == 2 && isSemaSObjectLike(receiverType, model) {
		return a.inferIRExprType(expr.Args[1], scope, model, currentType)
	}
	if sig, ok := semaPlatformMethodSignatureFor(model, receiverType, method); ok {
		return sig.returnType
	}
	return ""
}

func semaSOQLLiteralType(queryText string) string {
	if soql.IsSOSLFind(strings.TrimPrefix(strings.TrimSpace(queryText), "[")) {
		return "List<List<SObject>>"
	}
	query, err := soql.ParseInline(queryText)
	if err == nil && query.Count && len(query.GroupBy) > 0 {
		// The query itself is the native error (COUNT() cannot be used with
		// GROUP BY); leave its result untyped so no follow-on diagnostic appears.
		return ""
	}
	if semaLooksLikeSOQLCountLiteral(queryText) {
		return "Integer"
	}
	if err == nil && query.Count {
		return "Integer"
	}
	if err == nil && (len(query.Aggregates) > 0 || slices.ContainsFunc(query.Fields, soql.FieldFunctionTakesAggregate) || len(query.GroupBy) > 0 || query.Having != nil) {
		return "List<AggregateResult>"
	}
	if err == nil && strings.TrimSpace(query.Object) != "" {
		return "List<" + query.Object + ">"
	}
	if semaLooksLikeSOQLAggregateLiteral(queryText) {
		return "List<AggregateResult>"
	}
	if objectName := semaSOQLLiteralFallbackObject(queryText); objectName != "" {
		return "List<" + objectName + ">"
	}
	return "Database.QueryResult"
}

// A list initializer supplies context to both query calls. The same conditional
// used as an overload argument keeps its ordinary common type.
func (a *Analyzer) semaConditionalDatabaseQuery(targetType string, expr ir.Expr, scope irSemaScope, model *semaTypeMemberView, typ typesys.TypeSymbol) bool {
	if _, shadowed := scope.lookup("Database"); shadowed || expr.Callee != "__ternary" || len(expr.Args) != 3 {
		return false
	}
	first, second := expr.Args[1], expr.Args[2]
	if semaDatabaseDynamicQueryTextCall(first.Callee) && semaDatabaseDynamicQueryTextCall(second.Callee) {
		receiver, _, ok := semaClassMembersForReceiver(model, typ, "Database", "query")
		return ok && receiver.platform && strings.EqualFold(semaCanonicalAssignableType(targetType), "List<SObject>") &&
			a.securityAccessCallMessage(first, scope, model, typ.Name) == "" &&
			a.securityAccessCallMessage(second, scope, model, typ.Name) == ""
	}
	// Both queryWithBinds branches use the typed list initializer.
	base, _ := semaGenericBaseAndArgs(targetType)
	if !strings.EqualFold(base, "List") || !semaDynamicQueryResultAssignableTo(targetType, model) {
		return false
	}
	receiver, _, ok := semaClassMembersForReceiver(model, typ, "Database", "queryWithBinds")
	if !ok || !receiver.platform {
		return false
	}
	signature, known := semaPlatformMethodSignatureForMode(model, "Database", "queryWithBinds", "class")
	if !known {
		return false
	}
	for _, branch := range expr.Args[1:] {
		if !strings.EqualFold(branch.Callee, "Database.queryWithBinds") ||
			!semaArgsMatchAny(signature.params, irCallArgTypes(a, branch.Args, scope, model, typ.Name), model) {
			return false
		}
	}
	return true
}

func (a *Analyzer) semaIRSOQLConditionalAssignable(targetType string, expr ir.Expr, scope irSemaScope, model *semaTypeMemberView, currentType string) bool {
	if expr.Kind != ir.ExprCall || expr.Callee != "__ternary" || len(expr.Args) != 3 {
		return false
	}
	hasQuery := false
	for _, branch := range expr.Args[1:] {
		if branch.Kind == ir.ExprSOQL {
			hasQuery = true
			if !semaSOQLSingletonAssignable(targetType, semaSOQLLiteralType(branch.Value), "["+branch.Value+"]", model) {
				return false
			}
			continue
		}
		branchType := resolveNestedTypeReference(model, currentType, a.inferIRExprType(branch, scope, model, currentType))
		if !strings.EqualFold(branchType, "null") && !semaAssignableToType(targetType, branchType, model) {
			return false
		}
	}
	return hasQuery
}

// semaIRSOQLNullCoalesceAssignable preserves direct-query singleton context only
// when the fallback is the null literal. Stored lists keep ordinary list typing.
func semaIRSOQLNullCoalesceAssignable(targetType, valueType string, expr ir.Expr, model *semaTypeMemberView) bool {
	if expr.Kind != ir.ExprCall || !strings.EqualFold(expr.Callee, "__coalesce") || len(expr.Args) != 2 {
		return false
	}
	query, fallback := expr.Args[0], expr.Args[1]
	if query.Kind != ir.ExprSOQL || fallback.Kind != ir.ExprLiteral || !strings.EqualFold(strings.TrimSpace(fallback.Value), "null") {
		return false
	}
	return semaSOQLSingletonAssignable(targetType, valueType, "["+query.Value+"]", model)
}

func semaCoalesceSOQLSingletonAssignable(left ir.Expr, leftType, rightType string, model *semaTypeMemberView) bool {
	return left.Kind == ir.ExprSOQL && semaSOQLSingletonAssignable(rightType, leftType, "["+left.Value+"]", model)
}

func semaLooksLikeSOQLCountLiteral(queryText string) bool {
	queryText = strings.TrimSpace(queryText)
	if strings.HasPrefix(queryText, "[") && strings.HasSuffix(queryText, "]") {
		queryText = strings.TrimSpace(queryText[1 : len(queryText)-1])
	}
	// Most queries end here, before the text is copied.
	if len(queryText) < len("SELECT") || !strings.EqualFold(queryText[:len("SELECT")], "SELECT") {
		return false
	}
	if rest := strings.TrimSpace(queryText[len("SELECT"):]); len(rest) < len("COUNT") || !strings.EqualFold(rest[:len("COUNT")], "COUNT") {
		return false
	}
	normalized := strings.NewReplacer("(", " ( ", ")", " ) ").Replace(queryText)
	tokens := strings.Fields(normalized)
	if len(tokens) < 5 {
		return false
	}
	return strings.EqualFold(tokens[0], "SELECT") &&
		strings.EqualFold(tokens[1], "COUNT") &&
		tokens[2] == "(" &&
		tokens[3] == ")" &&
		strings.EqualFold(tokens[4], "FROM")
}

func semaLooksLikeSOQLAggregateLiteral(queryText string) bool {
	lower := strings.ToLower(queryText)
	if strings.Contains(lower, " group by ") || strings.Contains(lower, " having ") {
		return true
	}
	for _, fn := range []string{"count", "count_distinct", "sum", "avg", "min", "max", "grouping"} {
		if strings.Contains(lower, fn+"(") || strings.Contains(lower, fn+" (") {
			return true
		}
	}
	return false
}

func semaIRExprLooksLikeStaticSObjectToken(expr string, scope irSemaScope, model *semaTypeMemberView) bool {
	if _, missing := semaMissingSObjectFieldsObject(nil, expr, scope, model); missing {
		return false
	}
	root, _, ok := strings.Cut(strings.TrimSpace(expr), ".")
	if !ok || root == "" {
		return false
	}
	if _, scoped := scope.lookup(root); scoped {
		// A local, loop variable, parameter or field is the receiver even when
		// it is spelled like its SObject type: native M1 S01-S08 and
		// H2S1X/H2S5/H2S6 at API 62.0 and 67.0, both routes. The text path
		// (semaExprLooksLikeStaticSObjectTokenInModel) has the same rule.
		return false
	}
	return semaLooksLikeSObjectFieldTokenInModel(expr, model) || semaLooksLikeSObjectTypeTokenInModel(expr, model)
}

// semaIRSObjectSpelledLocal reports a root that is a local written exactly as
// an SObject type name (Contact, Account) and returns the local's concrete
// SObject type. The local is the receiver, whatever its own type: M1 S01-S04
// and H2R1/H2R1L (an Account local spelled Contact) at 62.0 and 67.0.
// A lowercase root, a parameter or a field has no row for the rules below.
func semaIRSObjectSpelledLocal(root string, scope irSemaScope, model *semaTypeMemberView) (string, bool) {
	root = strings.TrimSpace(root)
	binding, scoped := scope.binding(root)
	if !scoped || (binding.origin != irSemaOriginLocal && binding.origin != irSemaOriginFinalLocal) {
		return "", false
	}
	if spelled, ok := model.lookup(normalizeName(root)); !ok || !spelled.sobject || spelled.name != root {
		return "", false
	}
	local, ok := model.lookup(normalizeName(binding.typ))
	if !ok || !local.sobject || strings.EqualFold(local.name, "SObject") || strings.EqualFold(local.name, "AggregateResult") {
		return "", false
	}
	return binding.typ, true
}

// semaAnonymousReferenceOnlySObjectTypeRead reports a bare <Object>.SObjectType
// read of a reference-only standard object (FieldServiceMobileExtension) in
// anonymous Apex. Native rejects the read with "Variable does not exist:
// <Object>"; named source admits the type. Native: reference_only_surfaces
// org.tsv describe_sobjecttype_str at 62.0 and 67.0. Locals, fields and
// declared types named <Object> keep their own rules, and Schema.<Object>
// has no row.
func semaAnonymousReferenceOnlySObjectTypeRead(name string, scope irSemaScope, model *semaTypeMemberView) bool {
	// Anonymous Apex only: named classes and trigger bodies admit the type
	// (native reference_only_sharing/trigger-org.tsv at 62.0-68.0).
	if !scope.anonymous {
		return false
	}
	root, member, ok := strings.Cut(strings.TrimSpace(name), ".")
	if !ok || !strings.EqualFold(member, "SObjectType") || !storage.IsReferenceOnlyStandardObject(root) {
		return false
	}
	if _, scoped := scope.lookup(root); scoped {
		return false
	}
	if model == nil || model.namedApexReferenceObjects {
		return false
	}
	declared := model.has(normalizeName(root))
	return !declared
}

// semaIRSameSpelledLocalSObjectTypeRead reports X.SObjectType where X is such
// a local. A record has no SObjectType member, so native reports "Variable
// does not exist: SObjectType": M1 S09/S109, H2S2X and H2R1T (an Account
// local spelled Contact) at API 62.0 and 67.0, abstract-override R014/C014 at
// 62.0, 65.0, 66.0 and 67.0, both routes. A parameter, a field, another
// spelling or another local name has no row and keeps the type token.
func semaIRSameSpelledLocalSObjectTypeRead(name string, scope irSemaScope, model *semaTypeMemberView) bool {
	root, field, ok := strings.Cut(strings.TrimSpace(name), ".")
	if !ok || !strings.EqualFold(field, "SObjectType") {
		return false
	}
	localType, ok := semaIRSObjectSpelledLocal(root, scope, model)
	return ok && !semaSObjectHasSObjectTypeField(model, localType)
}

// semaIRSObjectSpelledLocalMissingField reports a standard field read through
// such a local of another standard object type that its own object lacks:
// native H2R1B (an Account local spelled Contact reading Contact.LastName)
// gives "Variable does not exist: LastName" at 62.0 and 67.0, both routes.
// The field must be in the object's base standard definition; a field only an
// org feature adds (Account.LastName with Person Accounts) counts as missing,
// as in the native org and the runtime's default org shape. Unqualified custom
// fields use the project's declared schema; namespaced fields remain open.
func semaIRSObjectSpelledLocalMissingField(name, namespace string, scope irSemaScope, model *semaTypeMemberView, declared []schema.Object) (string, bool) {
	root, path, ok := strings.Cut(strings.TrimSpace(name), ".")
	if !ok {
		return "", false
	}
	field, _, _ := strings.Cut(path, ".")
	field = strings.TrimSpace(field)
	customField := semaHasAPISuffixFold(field, "__c") && strings.Count(field, "__") == 1
	if field == "" || (strings.Contains(field, "__") && !customField) || strings.EqualFold(field, "SObjectType") || strings.EqualFold(field, "class") {
		return "", false
	}
	localType, ok := semaIRSObjectSpelledLocal(root, scope, model)
	if !ok || (!customField && strings.EqualFold(localType, strings.TrimSpace(root))) {
		return "", false
	}
	// A project that references a standard object without its metadata
	// marks it partial; the base standard definition still decides here.
	members, ok := model.lookup(normalizeName(localType))
	if !ok || members.externalPackageSObject {
		return "", false
	}
	definition, standard := storage.StandardObjectDefinition(localType)
	if !standard {
		return "", false
	}
	for apiName := range definition.Fields {
		if strings.EqualFold(apiName, field) {
			return "", false
		}
	}
	for _, relation := range definition.Relations {
		if strings.EqualFold(relation.ParentRelationship, field) {
			return "", false
		}
	}
	if _, ok := semaStandardChildRelationshipMemberForKey(members.name, normalizeName(field)); ok {
		return "", false
	}
	// A field the project's own object metadata declares is not a gap.
	qualifiedField, _ := semaProjectNamespacedAPIName(namespace, field)
	for _, object := range declared {
		if !strings.EqualFold(object.Name, members.name) {
			continue
		}
		for _, declaredField := range object.Fields {
			if strings.EqualFold(declaredField.Name, field) || (qualifiedField != "" && strings.EqualFold(declaredField.Name, qualifiedField)) {
				return "", false
			}
		}
	}
	return field, true
}

// semaSObjectHasSObjectTypeField reports an object with a real SobjectType
// field (RecordType, for one). Reading it through a record is a field read,
// so the rule above does not apply; no row covers that shape.
func semaSObjectHasSObjectTypeField(model *semaTypeMemberView, typeName string) bool {
	target, ok := semaResolveFieldPath(model, typeName, "SObjectType")
	return ok && !strings.EqualFold(target.member.Type, "Schema.SObjectType")
}

// semaSetterValueShadowsType reports a dotted name rooted at the implicit
// value parameter of a property setter while a project type of that name is
// visible. The parameter is the receiver, in any case: native GATE3-01/01C
// (named) and H2V-A1/H2V-A3 (anonymous) at API 62.0 and 67.0. Another name,
// such as Valuex, stays the type (H2V-A2).
func semaSetterValueShadowsType(typ typesys.TypeSymbol, member typesys.MemberSymbol, root string, scope irSemaScope, model *semaTypeMemberView) bool {
	if !strings.EqualFold(strings.TrimSpace(root), "value") || len(member.Name) < len(".set") || !strings.EqualFold(member.Name[len(member.Name)-len(".set"):], ".set") || len(member.Parameters) != 1 || !strings.EqualFold(member.Parameters[0].Name, "value") {
		return false
	}
	if binding, ok := scope.binding(root); !ok || binding.origin != irSemaOriginParam {
		return false
	}
	resolved := resolveNestedTypeName(model, typ.Name, strings.TrimSpace(root))
	if resolved == "" {
		return false
	}
	members, ok := model.lookup(normalizeName(resolved))
	return ok && !members.platform && !members.dependency
}

// Label and System.Label reads are strings. A project type named Label
// keeps its own members (M1, H2L1-H2L4 and package_schema_identity).
func semaIRCustomLabelReference(name string, scope irSemaScope, model *semaTypeMemberView, currentType string) bool {
	// Both Label and System.Label can carry a namespace before the label.
	if dots := strings.Count(name, "."); dots < 1 || dots > 3 {
		return false
	}
	parts := strings.Split(strings.TrimSpace(name), ".")
	switch {
	case (len(parts) == 2 || len(parts) == 3) && strings.EqualFold(parts[0], "Label"):
	case (len(parts) == 3 || len(parts) == 4) && strings.EqualFold(parts[0], "System") && strings.EqualFold(parts[1], "Label"):
	default:
		return false
	}
	if _, scoped := scope.lookup(parts[0]); scoped || strings.TrimSpace(parts[len(parts)-1]) == "" || semaProjectTypeShadowsPlatform(model, "Label") {
		return false
	}
	if resolved := resolveNestedTypeName(model, currentType, "Label"); resolved != "" {
		if members, ok := model.lookup(normalizeName(resolved)); ok && !members.platform && !members.dependency {
			return false
		}
	}
	return true
}

func semaIRReceiverType(receiver string, scope irSemaScope, model *semaTypeMemberView, currentType string) string {
	switch {
	case strings.EqualFold(receiver, "this"):
		return currentType
	case strings.EqualFold(receiver, "super"):
		if members, ok := model.lookup(normalizeName(currentType)); ok {
			return members.superClass
		}
	case receiver == "":
		return ""
	default:
		if scoped, ok := scope.lookup(receiver); ok {
			return scoped
		}
		if members, ok := model.lookup(normalizeName(receiver)); ok && semaPlatformReceiverSpellingMatches(receiver, members) {
			return receiver
		}
	}
	return ""
}

func (a *Analyzer) inferFlattenedIRCallType(expr ir.Expr, scope irSemaScope, model *semaTypeMemberView, currentType string) string {
	// Both text helpers require a parenthesized call. Ordinary IR callees
	// cannot reach inference and need no mutable copy of the flat scope.
	if expr.Left != nil || !strings.Contains(expr.Callee, "(") {
		return ""
	}
	scopeMap := model.frozen(scope.flat())
	if typ := inferSemaDescribeFieldChainType(expr.Callee, scopeMap, model); typ != "" {
		return typ
	}
	if typ := inferSemaMethodCallType(expr.Callee, scopeMap, model); typ != "" {
		return typ
	}
	return ""
}

func semaResolvedIRCallReturnType(a *Analyzer, model *semaTypeMemberView, receiverType, method string, args []ir.Expr, scope irSemaScope, currentType, receiverMode string) string {
	argTypes := make([]string, len(args))
	for i, arg := range args {
		argTypes[i] = a.inferIRExprType(arg, scope, model, currentType)
	}
	if stubbedType := semaCreateStubReturnTypeFromIR(model, receiverType, method, args, currentType); stubbedType != "" {
		return stubbedType
	}
	if sig, ok := semaEnumMethodSignature(model, receiverType, method); ok {
		return sig.returnType
	}
	if returnType := semaApprovalActionReturnType(receiverType, method, argTypes); returnType != "" {
		return returnType
	}
	candidates := preferResolvedMethodsByReceiverMode(resolveMemberMethods(model, receiverType, method), receiverMode)
	if receiverMode == "implicit" && (len(candidates) == 0 || len(anonymousBlockMethods(model, receiverType, method)) != 0) {
		candidates = resolveImplicitMemberMethods(model, receiverType, method)
	}
	platformBackedCandidates := semaResolvedMembersAllPlatformBacked(model, candidates)
	if candidate, ok, _ := bestResolvedMemberByArgTypes(candidates, argTypes, model); ok && !platformBackedCandidates {
		return a.visibleMemberType(model, candidate.owner, semaResolvedMemberReturnType(model, candidate))
	}
	if returnType := enclosingListHelperReturnType(model, receiverType, method, currentType, receiverMode, candidates, argTypes); returnType != "" {
		return returnType
	}
	if semaProjectTypeShadowsPlatform(model, receiverType) {
		return ""
	}
	if sig, ok := semaCollectionMethodSignature(receiverType, method); ok {
		return sig.returnTypeForArity(len(args))
	}
	if semaDatabaseDynamicQueryResultCall(receiverType, method) {
		return "Database.QueryResult"
	}
	if returnType := semaDatabaseDMLReturnType(receiverType, method, argTypes); returnType != "" {
		return returnType
	}
	if sig, ok := semaSObjectCloneSignature(model, receiverType, method); ok {
		return sig.returnType
	}
	if candidate, ok, _ := bestResolvedMemberByArgTypes(candidates, argTypes, model); ok {
		return semaResolvedMemberReturnType(model, candidate)
	}
	if sig, ok := semaPlatformMethodSignatureFor(model, receiverType, method); ok {
		return sig.returnType
	}
	return ""
}

func (a *Analyzer) irAssignmentTargetType(name string, scope irSemaScope, model *semaTypeMemberView, currentType string) (string, bool) {
	if typ, ok := scope.lookup(name); ok {
		return typ, true
	}
	root, field, ok := strings.Cut(name, ".")
	if !ok {
		return "", false
	}
	receiverType := semaIRReceiverType(root, scope, model, currentType)
	if receiverType == "" {
		return "", false
	}
	// ToIds is a typed input on EmailMessage even when absent from the
	// describe map used by dynamic put. Use normal List<Id> assignment rules.
	if strings.EqualFold(field, "ToIds") {
		if members, _, found := semaLookupTypeMembers(model, receiverType); found && members.sobject && strings.EqualFold(members.name, "EmailMessage") {
			return "List<Id>", true
		}
	}
	if strings.Contains(field, ".") && !scope.anonymous {
		if a.semaMayReadSObject(ir.Expr{Kind: ir.ExprVariable, Name: name}, scope, model, currentType) {
			return "", false
		}
		return sourceFieldPathType(model, receiverType, field)
	}
	fieldType := semaFieldScope(model, receiverType, make(map[string]bool))[normalizeName(field)]
	if fieldType == "" {
		return "", false
	}
	reader := semaBehindValue
	if semaReceiverExprLooksLikeType(root, scope, model) {
		reader = semaBehindType
	}
	if target, ok := semaResolveFieldFor(model, receiverType, field, reader); ok && target.member.Type != "" {
		fieldType = target.member.Type
	}
	return fieldType, true
}

// Feature candidate types may be inferred from reads even when the field is
// unavailable. The configured object shape, shared with constructors, decides.
func (a *Analyzer) semaUnavailablePolicyField(object, field string, model *semaTypeMemberView) bool {
	features := model.state.base.orgShapeFeatures
	if !storage.StandardObjectFieldRequiresFeature(object, field) && !storage.StandardFieldAbsentFromDeveloperShape(object, field, features) {
		return false
	}
	definition := a.standardConstructorDefinition(object, features, model)
	_, declared := storage.ResolveFieldName(definition, "", field)
	return !declared
}

func (a *Analyzer) irVariableDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, name string, scope irSemaScope, model *semaTypeMemberView, start, nameStart int, source string, reading bool) (diagnostic.Diagnostic, bool) {
	if root, field, ok := strings.Cut(name, "."); reading && ok {
		field, _, _ = strings.Cut(field, ".")
		if receiverType, scoped := scope.lookup(root); scoped && (a.semaUnavailablePolicyField(receiverType, field, model) || scope.anonymous && a.semaRecordTypeFieldAbsent(receiverType, field, model)) {
			message := "Variable does not exist: " + field
			item := semaFieldAccessDiagnostic(typ, member, name, message, start, start+max(1, len(name)), source)
			item.NativeMessage = message
			return item, true
		}
	}
	if field, offset, absent := a.semaPlainDeveloperAbsentFieldReference(typ, name, scope, model); reading && absent {
		message := "Variable does not exist: " + field
		fieldStart := start
		if source[start:min(len(source), start+len(name))] == name {
			fieldStart = start + offset
		}
		item := semaFieldAccessDiagnostic(typ, member, name, message, fieldStart, fieldStart+len(field), source)
		item.NativeMessage = message
		return item, true
	}
	if item, rejected := semaCustomLabelDiagnostic(typ, name, scope, model, start, source); rejected {
		return item, true
	}
	if message := a.customSettingTokenMessage(name, scope, model); message != "" {
		return semaFieldAccessDiagnostic(typ, member, name, message, start, start+max(1, len(name)), source), true
	}
	if item, rejected := a.pageReferenceDiagnostic(typ, name, scope, model, start, source); rejected {
		return item, true
	}
	missing, ok := semaMissingSObjectFieldsObject(a, name, scope, model)
	if !ok {
		missing, ok = semaPreIntroductionDynamicDataFields(name, typ.EffectiveAPIVersion, scope, model)
	}
	if ok {
		message := "Variable does not exist: " + missing
		return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA013", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, start, start+max(1, len(name)))}, true
	}
	if field, ok := semaTriggerContextField(name, scope, model); ok && !semaKnownTriggerContextField(field) {
		return semaTriggerDiagnostic(typ, "Variable does not exist: "+field, start, start+max(1, len(name)), source), true
	}
	if semaUnavailableTriggerOperation(name, scope, model) {
		return semaTriggerDiagnostic(typ, "Variable does not exist: BEFORE_UNDELETE", start, start+max(1, len(name)), source), true
	}
	if prefix, found := strings.CutSuffix(strings.ToLower(name), ".sobjecttype"); found && !scope.hasNonFieldBinding(strings.Split(name, ".")[0]) {
		prefix = name[:len(prefix)]
		if item, rejected := savedSObjectTokenDiagnostic(typ, member, name, scope, model, nameStart, source, false); rejected {
			return item, true
		}
		if a.standardObjectAbsentFromDeclaredShape(model, typ.Name, prefix) {
			message := "Variable does not exist: " + prefix
			literalStart, literalEnd := start, start+max(1, len(name))
			if !scope.anonymous {
				// standard_object_shape_compile/org.tsv named N05: a named class
				// reports the absent object at its token.
				if tokenStart, tokenEnd, found := semaIRNameSpan(source, nameStart, name); found {
					literalStart, literalEnd = tokenStart, tokenEnd
				}
			}
			return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA013", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, literalStart, literalEnd)}, true
		}
		// A nested class named like the absent object is the receiver, and a
		// class has no SObjectType member (standard_object_shape_compile H12).
		if scope.anonymous && model != nil && model.state != nil && model.state.base != nil && semaStandardObjectAbsentFromShape(model.state.base.orgShapeFeatures, prefix, a.queryDeclaredObjects...) && !strings.Contains(prefix, ".") {
			if _, nested := a.scopedNestedType(model, typ.Name, prefix); nested {
				message := "Variable does not exist: SObjectType"
				return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA013", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, start, start+max(1, len(name)))}, true
			}
		}
	}
	if item, rejected := a.missingStaticMember(typ, name, false, scope, model, nameStart, source); rejected {
		return item, true
	}
	classLiteral := semaHasLowerSuffix(name, ".class")
	if classLiteral {
		if d, rejected := a.missingNamespacedInnerLiteral(typ, name, start, source, model); rejected {
			return d, true
		}
		if d, rejected := a.missingCollectionLiteral(typ, name, nameStart, source, model); rejected {
			return d, true
		}
		typeName := name[:len(name)-len(".class")]
		if a.standardObjectAbsentFromDeclaredShape(model, typ.Name, typeName) ||
			!scope.anonymous && typ.Kind == apexast.DeclarationClass && semaCapturedClassLiteralRejected(model, typ, typeName) {
			message := "Invalid type: " + typeName
			literalStart, literalEnd := start, start+len(name)
			if !scope.anonymous && a.standardObjectAbsentFromDeclaredShape(model, typ.Name, typeName) {
				// standard_object_shape_compile/org.tsv named H06: a class literal
				// of an absent object reports at its token.
				if tokenStart, tokenEnd, found := semaIRNameSpan(source, nameStart, name); found {
					literalStart, literalEnd = tokenStart, tokenEnd
				}
			}
			return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA006", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, literalStart, literalEnd)}, true
		}
		prefix, invalid := semaClassLiteralPrefix(model, typ.Name, typeName)
		if _, args := semaGenericBaseAndArgs(typeName); len(args) == 0 && !strings.Contains(typeName, ".") && !a.hasKnown(resolveNestedTypeName(model, typ.Name, typeName)) {
			invalid = true
		}
		if message, code, rejected := a.dependencySourceTypeRejection(model, typeName); rejected {
			return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: code, Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, start, start+len(name))}, true
		}
		if message, hidden := a.nestedTypeVisibilityMessage(model, typ, typeName); hidden && !uncapturedPlatformLiteral(typ, member, typeName, model) {
			// nested_type_visibility/org.tsv W07 (a class literal in an
			// initializer) and the OwnPub class-literal probe: native reports
			// at the type token, not at the statement.
			literalStart, literalEnd := start, start+len(name)
			tokenStart, tokenEnd, found := semaIRNameSpan(source, nameStart, name)
			if !found && savedApexType(typ) && !scope.anonymous {
				// A generic literal (Ag11RXClsList).
				tokenStart, tokenEnd, found = nestedTypeTextAfter(source, nameStart, semaStatementEnd(source, nameStart), typeName)
			}
			if found {
				literalStart, literalEnd = tokenStart, tokenEnd
			}
			return nestedTypeVisibilityDiagnostic(typ, message, semaRange(source, literalStart, literalEnd)), true
		}
		if invalid {
			message := "Invalid type: " + typeName
			return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA006", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, start, start+len(name))}, true
		}
		if prefix != "" {
			return diagnostic.Diagnostic{}, false
		}
	}
	root, field, hasMember := strings.Cut(name, ".")
	if !hasMember {
		return diagnostic.Diagnostic{}, false
	}
	if _, scoped := scope.lookup(root); !scoped {
		if reading && a.unavailablePermissionToken(typ, root, field, model) {
			message := "Variable does not exist: " + name
			return semaFieldAccessDiagnostic(typ, member, name, message, start, start+len(name), source), true
		}
		if members, known := model.lookupName(root); known && !semaDependencyAliasVisible(model, typ.Name, name, members) {
			missing := root
			if first, _, more := strings.Cut(field, "."); more {
				missing += "." + first
			}
			message := "Variable does not exist: " + missing
			return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA013", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, start, start+max(1, len(name)))}, true
		}
	}
	recordType := root
	if binding, ok := scope.binding(root); ok {
		recordType = binding.typ
		// Native rejects a field read through a local whose declared object type is unavailable.
		if (binding.origin == irSemaOriginLocal || binding.origin == irSemaOriginFinalLocal) && savedStandardObjectTypeUnavailable(typ, recordType, model) {
			pos, _, found := semaIRNameSpan(source, start, name)
			message := "Variable does not exist: " + root
			return diagnostic.Diagnostic{
				Severity: diagnostic.Error, Code: "GLADESEMA013", Message: message, NativeMessage: message,
				File: typ.File, Range: semaRange(source, pos, pos+len(root)), HasNativeTokenRange: found,
			}, true
		}
	}
	firstField, _, _ := strings.Cut(field, ".")
	if semaObjectPermissionsViewAllFieldsHidden(typ.EffectiveAPIVersion, recordType, firstField, scope.anonymous) {
		message := "Variable does not exist: " + firstField
		return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA021", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, start, start+max(1, len(name)))}, true
	}
	schemaFieldsPath := !scope.hasNonFieldBinding(root) && strings.EqualFold(root, "AuthSession") && strings.EqualFold(firstField, "Fields")
	if !schemaFieldsPath && (strings.EqualFold(recordType, "AuthSession") || strings.EqualFold(recordType, "Schema.AuthSession")) {
		if members, _, known := semaLookupTypeMembers(model, recordType); known && members.sobject {
			if _, found := semaResolveFieldPath(model, recordType, field); !found {
				missing, _, _ := strings.Cut(field, ".")
				message := "Variable does not exist: " + missing
				item := semaFieldAccessDiagnostic(typ, member, name, message, start, start+max(1, len(name)), source)
				item.NativeMessage = message
				return item, true
			}
		}
	}
	if semaAnonymousReferenceOnlySObjectTypeRead(name, scope, model) {
		message := "Variable does not exist: " + root
		return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA013", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, start, start+max(1, len(name)))}, true
	}
	// In a trigger, an unresolved bare receiver of SObjectType is a missing
	// variable, not an object token. See case377_trigger_token/org.tsv.
	if reading && (typ.Kind == apexast.DeclarationTrigger || member.Kind == apexast.DeclarationTrigger) && strings.EqualFold(field, "SObjectType") {
		if _, scoped := scope.lookup(root); !scoped && !storage.IsReferenceOnlyStandardObject(root) && !semaSObjectIdentityEstablished(a, root, model) {
			members, known := model.lookup(normalizeName(root))
			if !(known && !members.sobject || a.hasKnown(root) && (!known || !members.partialSObject)) {
				message := "Variable does not exist: " + root
				return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA013", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, start, start+max(1, len(name)))}, true
			}
		}
	}
	if semaIRExprLooksLikeStaticSObjectToken(name, scope, model) {
		if missing, ok := semaOutboundTemplateViewTokenMiss(root, field, model); ok {
			message := "Variable does not exist: " + missing
			return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA021", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, start, start+max(1, len(name)))}, true
		}
		// The PermissionSet field token is absent at every captured source API,
		// unlike ObjectPermissions.PermissionsViewAllFields (case376_permissionset
		// org.tsv probe rows at 62.0, 63.0 and 67.0).
		if (apexversion.Range{Since: 62, Until: 68}).Allows(typ.EffectiveAPIVersion) && strings.EqualFold(root, "PermissionSet") && strings.EqualFold(field, "PermissionsViewAllFields") && !semaProjectTypeShadowsPlatform(model, root) {
			message := "Variable does not exist: " + field
			return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA021", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, start, start+max(1, len(name)))}, true
		}
		return diagnostic.Diagnostic{}, false
	}
	if semaIRSameSpelledLocalSObjectTypeRead(name, scope, model) {
		message := "Variable does not exist: " + field
		at, end, found := semaIRNameSpan(source, start, name)
		if !found {
			end = at + max(1, len(name))
		}
		item := diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA021", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, at, end)}
		if found && !scope.anonymous {
			// Named sobject_token_span rows point to the member token.
			if memberStart, memberEnd, ok := semaIRNameSpan(source, at, "."+field); ok && memberEnd == end {
				position := semaPosition(source, memberStart)
				item.NativePosition = &position
			}
		}
		return item, true
	}
	if missing, ok := semaIRSObjectSpelledLocalMissingField(name, a.namespace, scope, model, a.queryDeclaredObjects); ok && (reading || semaHasAPISuffixFold(missing, "__c")) {
		message := "Variable does not exist: " + missing
		return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA021", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, start, start+max(1, len(name)))}, true
	}
	if missingPath, owner, ok := a.semaUnknownSObjectFieldPath(root, field, scope, model, typ.Name); ok {
		missing := strings.TrimSpace(missingPath[strings.LastIndexByte(missingPath, '.')+1:])
		item := diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA021", Message: fmt.Sprintf("%s %q references unknown field %q on %s", member.Kind, member.Name, missing, owner), NativeMessage: "Variable does not exist: " + missing, File: typ.File, Range: semaRange(source, start, start+max(1, len(name)))}
		if _, end, found := semaIRNameSpan(source, nameStart, root+"."+missingPath); found {
			position := semaPosition(source, end-len(missing))
			item.NativePosition = &position
			if capturedAnonymousWithheldContactField(typ, owner, missing, scope, model) {
				item.Range = semaRange(source, position.Offset, end)
				item.HasNativeTokenRange = true
			}
		}
		return item, true
	}
	receiverType := ""
	valueReceiver := false
	switch {
	case strings.EqualFold(root, "this"):
		receiverType = typ.Name
		valueReceiver = true
	case strings.EqualFold(root, "super"):
		if members, ok := model.lookup(normalizeName(typ.Name)); ok {
			receiverType = members.superClass
			valueReceiver = true
		}
	default:
		if scoped, ok := scope.lookup(root); ok {
			receiverType = scoped
			valueReceiver = true
		} else if resolved := resolveNestedTypeName(model, typ.Name, root); resolved != "" {
			if model.has(normalizeName(resolved)) {
				receiverType = resolved
			}
		} else if model.has(normalizeName(root)) {
			receiverType = root
		}
	}
	if receiverType == "" {
		if !a.irVariableKnown(name, scope, model, typ.Name) && !strings.HasSuffix(normalizeName(name), ".class") || scope.anonymous && a.anonymousUnknownRootMemberRead(root, field, scope, model) {
			message := "Variable does not exist: " + root
			return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA013", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, start, start+max(1, len(root)))}, true
		}
		return diagnostic.Diagnostic{}, false
	}
	if valueReceiver && !(reading && classLiteral) && semaFieldlessPlatformValueType(receiverType, model) {
		first, _, _ := strings.Cut(field, ".")
		return semaObjectUnknownFieldDiagnostic(typ, member, first, root+"."+first, start, source), true
	}
	if valueReceiver && semaSetterValueShadowsType(typ, member, root, scope, model) {
		if _, ok := semaResolveFieldPath(model, receiverType, field); !ok {
			missing, _, _ := strings.Cut(field, ".")
			message := "Variable does not exist: " + strings.TrimSpace(missing)
			return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA021", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, start, start+max(1, len(name)))}, true
		}
	}
	if valueReceiver && strings.EqualFold(receiverType, "AggregateResult") && !strings.EqualFold(field, "Id") && !strings.EqualFold(field, "SObjectType") && !semaProjectTypeShadowsPlatform(model, receiverType) {
		return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA021", Message: "Variable does not exist: " + field, File: typ.File, Range: semaRange(source, start, start+max(1, len(name)))}, true
	}
	if missing := semaDMLMissingField(model, receiverType, field); missing != "" {
		return semaDMLDiagnostic(typ, "Variable does not exist: "+missing, start, start+max(1, len(name)), source), true
	}
	if !semaProjectTypeShadowsPlatform(model, receiverType) && semaRejectedDataWeaveResultField(receiverType, field) {
		return semaFieldAccessDiagnostic(typ, member, name, "variable is not visible", start, start+max(1, len(name)), source), true
	}
	if valueReceiver && strings.Contains(field, ".") {
		if _, missing, relationship := semaSObjectRelationshipPath(model, receiverType, field); relationship && missing != "" {
			return diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "GLADESEMA021",
				Message:  "Variable does not exist: " + missing,
				File:     typ.File,
				Range:    semaRange(source, start, start+max(1, len(name))),
			}, true
		}
	}
	if !model.has(normalizeName(receiverType)) {
		return diagnostic.Diagnostic{}, false
	}
	if strings.EqualFold(field, "class") {
		return diagnostic.Diagnostic{}, false
	}
	if semaHasLowerSuffix(field, ".class") {
		nestedType := strings.TrimSpace(field[:len(field)-len(".class")])
		if resolved := resolveNestedTypeName(model, receiverType, nestedType); resolved != "" {
			if model.has(normalizeName(resolved)) {
				return diagnostic.Diagnostic{}, false
			}
		}
	}
	if model.has(normalizeName(receiverType + "." + field)) {
		return diagnostic.Diagnostic{}, false
	}
	if strings.EqualFold(receiverType, "Schema") && semaLooksLikeSchemaTokenPath(field) {
		return diagnostic.Diagnostic{}, false
	}
	if a.semaMayReadSObject(ir.Expr{Kind: ir.ExprVariable, Name: name}, scope, model, typ.Name) &&
		!a.semaPathReadsDeclaredClasses(name, scope, model, typ.Name) {
		return diagnostic.Diagnostic{}, false
	}
	if valueReceiver {
		if target, ok := semaResolveFieldPath(model, receiverType, field); ok {
			// C037/P001/P004 reject reads even within the declaring family;
			// R180/R181/P002 allow writes and P003 preserves explicit getters.
			if reading && target.member.Kind == apexast.DeclarationProperty && !typeContractPropertyHasAccessor(target.member, "get") {
				return semaFieldAccessDiagnostic(typ, member, name, "Variable is not visible: "+target.owner+"."+target.member.Name, start, start+max(1, len(name)), source), true
			}
			if visibilityDiagnostic, blocked := checkSemaMemberAccess(typ, member, field, target, start, start+max(1, len(name)), source, model); blocked {
				return visibilityDiagnostic, true
			}
			return diagnostic.Diagnostic{}, false
		}
	}
	if target, ok := semaResolveNestedStaticField(model, receiverType, field); ok {
		if visibilityDiagnostic, blocked := checkSemaMemberAccess(typ, member, field, target, start, start+max(1, len(name)), source, model); blocked {
			return visibilityDiagnostic, true
		}
		return diagnostic.Diagnostic{}, false
	}
	if target, ok := semaResolveFieldPath(model, receiverType, field); ok {
		if visibilityDiagnostic, blocked := checkSemaMemberAccess(typ, member, field, target, start, start+max(1, len(name)), source, model); blocked {
			return visibilityDiagnostic, true
		}
		return diagnostic.Diagnostic{}, false
	}
	// C020: the declared platform interface exposes its own members, even
	// when generated symbols are marked as dependencies.
	if members, ok := model.lookup(normalizeName(receiverType)); ok && members.platform && members.kind == apexast.DeclarationInterface {
		return semaFieldAccessDiagnostic(typ, member, name, "Variable does not exist: "+field, start, start+max(1, len(name)), source), true
	}
	if !scope.anonymous {
		if parts, at, missing := missingSourceField(model, receiverType, field); missing && (valueReceiver || at > 0) {
			missingName := strings.TrimSpace(parts[at])
			item := diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "GLADESEMA021",
				Message:  fmt.Sprintf("%s %q references unknown field %q on %s", member.Kind, member.Name, field, receiverType),
				File:     typ.File,
				Range:    semaRange(source, start, start+max(1, len(name))),
			}
			item.NativeMessage = "Variable does not exist: " + missingName
			if _, end, found := semaIRNameSpan(source, nameStart, root+"."+strings.Join(parts[:at+1], ".")); found {
				position := semaPosition(source, end-len(missingName))
				item.NativePosition = &position
			}
			return item, true
		}
	}
	if semaDependencyType(model, receiverType) {
		// The loaded local-namespace source inventory can prove that a nested
		// static receiver is absent; opaque dependency members remain open.
		if !valueReceiver && strings.Contains(field, ".") {
			parts := strings.Split(field, ".")
			parent := receiverType
			for i := 0; i < len(parts)-1; i++ {
				parentMembers, known := model.lookupName(parent)
				if !known || !parentMembers.dependency || !model.state.base.completeDependencyNestedTypes[normalizeName(parentMembers.name)] {
					break
				}
				next := parent + "." + parts[i]
				if model.hasName(next) {
					parent = next
					continue
				}
				if _, fieldKnown := semaResolveFieldPath(model, parent, parts[i]); !fieldKnown {
					message := "Variable does not exist: " + root + "." + strings.Join(parts[:i+1], ".")
					return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA013", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, start, start+max(1, len(name)))}, true
				}
				break
			}
		}
		return diagnostic.Diagnostic{}, false
	}
	if semaFieldPathEntersDependencyType(model, receiverType, field) {
		return diagnostic.Diagnostic{}, false
	}
	if semaDynamicFlowInterviewType(receiverType) {
		return diagnostic.Diagnostic{}, false
	}
	if semaTypeHasMissingSuperclass(model, receiverType, map[string]bool{}) {
		return diagnostic.Diagnostic{}, false
	}
	if members, ok := model.lookup(normalizeName(receiverType)); ok && members.kind == apexast.DeclarationEnum && !members.platform {
		return semaFieldAccessDiagnostic(typ, member, name, "Variable does not exist: "+field, start, start+max(1, len(name)), source), true
	}
	item := diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     "GLADESEMA021",
		Message:  fmt.Sprintf("%s %q references unknown field %q on %s", member.Kind, member.Name, field, receiverType),
		File:     typ.File,
		Range:    semaRange(source, start, start+max(1, len(name))),
	}
	// A custom object without the field is "Variable does not exist: <field>"
	// on both routes (unknown_sobject_field/org.tsv, Widget__c rows).
	if valueReceiver && !strings.Contains(field, ".") {
		if members, _, known := semaLookupTypeMembers(model, receiverType); known && members.sobject && semaHasAPISuffixFold(members.name, "__c") {
			item.NativeMessage = "Variable does not exist: " + strings.TrimSpace(field)
		}
	}
	// A source class with a complete nested inventory cannot provide the
	// missing first segment of a static member chain. Native points at that
	// segment rather than at the entire chain (namespace_sweep_shapes 6-7).
	if !valueReceiver && strings.Contains(field, ".") && !semaQualifierNamesKnownNamespace(a, root) &&
		model.state.base.completeSourceNestedTypes[normalizeName(receiverType)] {
		owner, ownerKnown := model.lookupName(receiverType)
		nested := model.hasName(receiverType + "." + firstField)
		_, fieldKnown := semaResolveFieldPath(model, receiverType, firstField)
		if ownerKnown && semaSourceTypeInCallingScope(model, typ.Name, owner) && !nested && !fieldKnown {
			item.NativeMessage = "Variable does not exist: " + root + "." + firstField
		}
	}
	return item, true
}

func semaDynamicFlowInterviewType(typeName string) bool {
	typeName = strings.TrimSpace(typeName)
	return strings.HasPrefix(strings.ToLower(typeName), "flow.interview.")
}

func semaFieldPathEntersDependencyType(model *semaTypeMemberView, receiverType, fieldPath string) bool {
	currentType := strings.TrimSpace(receiverType)
	for _, part := range strings.Split(fieldPath, ".") {
		if semaDependencyType(model, currentType) {
			return true
		}
		if semaUnknownCascadeType(model, currentType) {
			return true
		}
		part = strings.TrimSpace(part)
		if part == "" {
			return false
		}
		target, ok := semaResolveFieldFor(model, currentType, part, semaBehindValue)
		if !ok {
			if sobjectField, fieldOK := semaOpenSObjectFieldMember(currentType, part, model); fieldOK {
				target = sobjectField
			} else {
				return false
			}
		}
		currentType = target.member.Type
	}
	return semaDependencyType(model, currentType) || semaUnknownCascadeType(model, currentType)
}

func semaCallReceiverEntersDependencyType(model *semaTypeMemberView, currentType, receiverExpr string, scope irSemaScope) bool {
	parts := strings.Split(strings.TrimSpace(receiverExpr), ".")
	if len(parts) < 2 {
		return false
	}
	receiverType := ""
	startIndex := 1
	switch {
	case strings.EqualFold(parts[0], "this"):
		receiverType = currentType
	case strings.EqualFold(parts[0], "super"):
		if members, ok := model.lookup(normalizeName(currentType)); ok {
			receiverType = members.superClass
		}
	case parts[0] != "":
		if scoped, ok := scope.lookup(parts[0]); ok {
			receiverType = scoped
		} else if resolved := resolveNestedTypeName(model, currentType, parts[0]); resolved != "" {
			if members, ok := model.lookup(normalizeName(resolved)); ok {
				receiverType = members.name
			}
		} else if members, ok := model.lookup(normalizeName(parts[0])); ok {
			if !semaPlatformReceiverSpellingMatches(parts[0], members) {
				return false
			}
			receiverType = members.name
		}
	}
	if receiverType == "" || startIndex >= len(parts) {
		return false
	}
	return semaFieldPathEntersDependencyType(model, receiverType, strings.Join(parts[startIndex:], "."))
}

func semaTextCallReceiverEntersDependencyType(model *semaTypeMemberView, receiverExpr string, scope map[string]string) bool {
	parts := strings.Split(strings.TrimSpace(receiverExpr), ".")
	if len(parts) < 2 {
		return false
	}
	currentType := scope[semaCurrentTypeScopeKey]
	receiverType := ""
	startIndex := 1
	switch {
	case strings.EqualFold(parts[0], "this"):
		receiverType = currentType
	case strings.EqualFold(parts[0], "super"):
		if members, ok := model.lookup(normalizeName(currentType)); ok {
			receiverType = members.superClass
		}
	case parts[0] != "":
		if scoped, ok := scope[normalizeName(parts[0])]; ok {
			receiverType = scoped
		} else if resolved := resolveNestedTypeName(model, currentType, parts[0]); resolved != "" {
			if members, ok := model.lookup(normalizeName(resolved)); ok {
				receiverType = members.name
			}
		} else if members, ok := model.lookup(normalizeName(parts[0])); ok {
			if !semaPlatformReceiverSpellingMatches(parts[0], members) {
				return false
			}
			receiverType = members.name
		}
	}
	if receiverType == "" || startIndex >= len(parts) {
		return false
	}
	return semaFieldPathEntersDependencyType(model, receiverType, strings.Join(parts[startIndex:], "."))
}

func semaUnknownExternalType(model *semaTypeMemberView, typeName string) bool {
	typeName = strings.TrimSpace(typeName)
	if typeName == "" {
		return false
	}
	if model.has(normalizeName(typeName)) {
		return false
	}
	canonical := semaCanonicalPlatformAlias(typeName)
	if !strings.EqualFold(canonical, typeName) {
		if model.has(normalizeName(canonical)) {
			return false
		}
	}
	return strings.Contains(typeName, ".")
}

func semaUnknownCascadeType(model *semaTypeMemberView, typeName string) bool {
	typeName = strings.TrimSpace(typeName)
	if typeName == "" {
		return false
	}
	base, _ := semaGenericBaseAndArgs(typeName)
	if base != "" {
		typeName = base
	}
	if model.has(normalizeName(typeName)) {
		return false
	}
	canonical := semaCanonicalPlatformAlias(typeName)
	if !strings.EqualFold(canonical, typeName) {
		if model.has(normalizeName(canonical)) {
			return false
		}
	}
	return true
}

func semaResolveNestedStaticField(model *semaTypeMemberView, receiverType, fieldPath string) (resolvedMember, bool) {
	parts := strings.Split(fieldPath, ".")
	if len(parts) < 2 {
		return resolvedMember{}, false
	}
	for i := len(parts) - 1; i > 0; i-- {
		typeName := resolveNestedTypeName(model, receiverType, strings.Join(parts[:i], "."))
		if !model.has(normalizeName(typeName)) {
			continue
		}
		fieldName := strings.Join(parts[i:], ".")
		if strings.Contains(fieldName, ".") {
			continue
		}
		if target, ok := semaResolveFieldFor(model, typeName, fieldName, semaBehindType); ok {
			return target, true
		}
	}
	return resolvedMember{}, false
}

func (a *Analyzer) irVariableKnown(name string, scope irSemaScope, model *semaTypeMemberView, currentType string) bool {
	if name == "" || name == "this" || name == "super" {
		return true
	}
	if semaKeywordLiteralType(name) != "" {
		return true
	}
	if semaHasLowerSuffix(name, ".class") {
		typeName := strings.TrimSpace(name[:len(name)-len(".class")])
		// A missing suffix names the nearest enclosing type, in any spelling
		// case (class_literal_prefix/org.tsv). Static values stay invalid.
		if prefix, invalid := semaClassLiteralPrefix(model, currentType, typeName); prefix != "" && !invalid {
			return true
		}
		for _, ref := range extractTypeNames(resolveNestedTypeReference(model, currentType, typeName)) {
			if !semaTypeReferenceKnownAtVersion(a, model, currentType, ref, "") {
				return false
			}
		}
		return true
	}

	root, _, hasMember := strings.Cut(name, ".")
	if hasMember {
		if strings.EqualFold(root, "this") || strings.EqualFold(root, "super") {
			return true
		}
		if strings.EqualFold(root, "trigger") {
			return true
		}
		if _, ok := scope.lookup(root); ok {
			return true
		}
		if model.has(normalizeName(root)) {
			return true
		}
		if semaEnumValuePathType(model, name) != "" {
			return true
		}
		if root, fieldPath, ok := strings.Cut(name, "."); ok {
			if target, staticOK := semaStaticClassFieldPathMemberInContext(model, currentType, root, fieldPath); staticOK && !hasModifier(target.member.Modifiers, semaSyntheticStandardSObjectFieldModifier) {
				return true
			}
		}
	}
	if _, ok := scope.lookup(root); ok {
		return true
	}
	if _, ok := scope.lookup(name); ok {
		return true
	}
	if hasMember && (a.hasKnown(root) || model.get(normalizeName(root)).name != "") {
		return true
	}
	if a.hasKnown(name) {
		return true
	}
	return false
}

func constructedTypeName(text string) string {
	name := strings.TrimSpace(text)
	if idx := strings.IndexByte(name, '<'); idx >= 0 {
		name = strings.TrimSpace(name[:idx])
	}
	return name
}

type semaLocal struct {
	name       string
	key        string
	typeName   string
	start      int
	scopeStart int
	scopeEnd   int
}

type semaScopeModel struct {
	base        map[string]string
	locals      []semaLocal
	canonical   *semaCanonicalNames
	flatMemo    *semaScopeFlatMemo
	flatVersion *uint64
	// hiddenType tells a type the body may not see: a local of it is kept
	// without a type.
	hiddenType func(string) bool
	// blocks are those of the body whose locals the model holds.
	blocks *semaBlocks
	// rootEnd is the end of a trigger body, whose outermost variables are
	// fields of the type of the trigger. It is 0 in every other body.
	rootEnd int
}

// blockBoundsAt is blockBoundsAt for a body that is asked about many times.
func (s *semaScopeModel) blockBoundsAt(body string, pos int) (int, int) {
	if s.blocks == nil || s.blocks.body != body {
		s.blocks = newSemaBlocks(body)
	}
	return s.blocks.boundsAt(pos)
}

func (s semaScopeModel) visibleType(typeName string) string {
	if s.hiddenType != nil && s.hiddenType(typeName) {
		return ""
	}
	return typeName
}

func (s semaScopeModel) localVisibleAt(name string, pos int) bool {
	key := s.canonicalName(name)
	for _, local := range s.locals {
		if s.localKey(local) == key && pos >= local.start && pos <= local.scopeEnd {
			return true
		}
	}
	return false
}

func (a *Analyzer) collectBodyScopes(typ typesys.TypeSymbol, member typesys.MemberSymbol, body string, bodyOffset int, source string, base map[string]string, model *semaTypeMemberView) (semaScopeModel, []diagnostic.Diagnostic) {
	return a.collectBodyScopesWithLocalDeclMatches(typ, member, body, bodyOffset, source, base, model, nil)
}

func (a *Analyzer) collectBodyScopesWithLocalDeclMatches(typ typesys.TypeSymbol, member typesys.MemberSymbol, body string, bodyOffset int, source string, base map[string]string, model *semaTypeMemberView, localDeclMatches [][]int) (semaScopeModel, []diagnostic.Diagnostic) {
	if localDeclMatches == nil {
		localDeclMatches = findSemaLocalDeclMatches(body)
	}
	return a.collectBodyScopesWithScannedLocalDecls(typ, member, body, bodyOffset, source, base, model, localDeclMatches)
}

// collectBodyScopesWithScannedLocalDecls takes the result of
// findSemaLocalDeclMatches(body). A body without declarations has a nil match
// list, which must not trigger a second scan.
func (a *Analyzer) collectBodyScopesWithScannedLocalDecls(typ typesys.TypeSymbol, member typesys.MemberSymbol, body string, bodyOffset int, source string, base map[string]string, model *semaTypeMemberView, localDeclMatches [][]int) (semaScopeModel, []diagnostic.Diagnostic) {
	scopes := semaScopeModel{base: base, canonical: a.canonicalNames, flatMemo: &semaScopeFlatMemo{}, flatVersion: new(uint64)}
	scopes.hiddenType = func(typeName string) bool {
		_, hidden := a.hiddenVariableType(model, typ, typeName)
		return hidden
	}
	if semaTriggerStatements(member) {
		scopes.rootEnd = len(body)
	}
	var diagnostics []diagnostic.Diagnostic
	diagnostics = append(diagnostics, declareSemaParameters(typ, member, body, bodyOffset, source, &scopes)...)
	ignored := newSemaIgnoredText(body)
	for _, match := range semaEnhancedForLocalMatches(body) {
		if ignored.contains(match[0]) {
			continue
		}
		typeName := strings.TrimSpace(body[match[2]:match[3]])
		name := strings.TrimSpace(body[match[4]:match[5]])
		if isSemaKeyword(typeName) {
			continue
		}
		bodyStart := semaEnhancedForBodySearchStart(body, match[0], match[1])
		scopeStart, scopeEnd := statementOrBlockBoundsAfter(body, bodyStart)
		if scopeStart < match[1] {
			scopeStart = match[1]
		}
		if message, hidden := a.nestedTypeVisibilityMessage(model, typ, typeName); hidden {
			diagnostics = append(diagnostics, nestedTypeVisibilityDiagnostic(typ, message, semaRange(source, bodyOffset+match[2], bodyOffset+match[3])))
		}
		for _, ref := range extractTypeNames(typeName) {
			if !semaTypeReferenceKnownAtVersion(a, model, typ.Name, ref, typ.EffectiveAPIVersion) {
				message := fmt.Sprintf("%s %q declares enhanced-for local %q with unknown type %q", member.Kind, member.Name, name, ref)
				nativeMessage := ""
				if semaCrossNamespaceSourceMismatch(a, model, typ.Name, ref) || a.standardObjectAbsentFromDeclaredShape(model, typ.Name, ref) {
					nativeMessage = "Invalid type: " + ref
					message = nativeMessage
				}
				diagnostics = append(diagnostics, diagnostic.Diagnostic{
					Severity:      diagnostic.Error,
					Code:          "GLADESEMA006",
					Message:       message,
					NativeMessage: nativeMessage,
					File:          typ.File,
					Range:         semaRange(source, bodyOffset+match[2], bodyOffset+match[3]),
				})
			}
		}
		// Like the IR, resolve the iterable before the loop local is visible.
		resolvedType := resolveNestedTypeReference(model, typ.Name, typeName)
		diagnostics = append(diagnostics, scopes.declareLocal(typ, member, name, resolvedType, scopeStart, scopeStart, scopeEnd, bodyOffset, source, match[4], match[5])...)
	}
	// Declarations are processed in source order so that an initializer sees
	// every local declared before it, whichever spelling declared it.
	type semaLocalDeclScan struct {
		match      []int
		additional bool
	}
	var declScans []semaLocalDeclScan
	for _, pattern := range []*regexp.Regexp{lineLocalDeclPattern, wrappedLocalDeclPattern, noSpaceGenericLocalDeclPattern} {
		for _, match := range semaFallbackLocalDeclMatches(pattern, body) {
			declScans = append(declScans, semaLocalDeclScan{match: match})
		}
	}
	for _, match := range localDeclMatches {
		declScans = append(declScans, semaLocalDeclScan{match: match, additional: true})
	}
	sort.SliceStable(declScans, func(i, j int) bool { return declScans[i].match[2] < declScans[j].match[2] })
	// Line-oriented fallback patterns can match a continued assignment value.
	values := semaAssignmentValueSpans(body, ignored)
	valueIndex := 0
	for _, scan := range declScans {
		for valueIndex < len(values) && scan.match[2] >= values[valueIndex].hi {
			valueIndex++
		}
		if valueIndex < len(values) && scan.match[2] >= values[valueIndex].lo {
			continue
		}
		// A line beginning after an initializer's equals sign is still part of
		// the expression, even when its tokens resemble a generic type.
		previous := scan.match[2] - 1
		for previous >= 0 {
			if isWhitespace(body[previous]) || ignored.contains(previous) {
				previous--
				continue
			}
			// Ignored spans exclude the first slash and, for a block comment,
			// the final slash. Skip those delimiters as trivia too.
			if body[previous] == '/' && ((previous+1 < len(body) && (body[previous+1] == '/' || body[previous+1] == '*') && ignored.contains(previous+1)) ||
				(previous > 0 && body[previous-1] == '*' && ignored.contains(previous-1))) {
				previous--
				continue
			}
			break
		}
		if previous >= 0 && body[previous] == '=' {
			continue
		}
		if semaLocalDeclMatchInIgnoredText(ignored, scan.match) {
			continue
		}
		diagnostics = append(diagnostics, a.collectSemaLocalDecl(typ, member, body, bodyOffset, source, &scopes, model, scan.match)...)
		if scan.additional {
			diagnostics = append(diagnostics, a.collectAdditionalSemaLocalDecls(typ, member, body, bodyOffset, source, &scopes, model, scan.match)...)
		}
	}
	for _, local := range collectClassicForLocals(body) {
		if isSemaKeyword(local.typeName) {
			continue
		}
		for _, ref := range extractTypeNames(local.typeName) {
			if !semaTypeReferenceKnownAtVersion(a, model, typ.Name, ref, typ.EffectiveAPIVersion) {
				diagnostics = append(diagnostics, diagnostic.Diagnostic{
					Severity: diagnostic.Error,
					Code:     "GLADESEMA006",
					Message:  fmt.Sprintf("%s %q declares for local %q with unknown type %q", member.Kind, member.Name, local.name, ref),
					File:     typ.File,
					Range:    semaRange(source, bodyOffset+local.start, bodyOffset+local.start+len(local.typeName)),
				})
			}
		}
		local.typeName = resolveNestedTypeReference(model, typ.Name, local.typeName)
		nameEnd := local.start
		nameStart := nameEnd - len(local.name)
		if nameStart < 0 {
			nameStart = 0
		}
		diagnostics = append(diagnostics, scopes.declareScopedLocal(typ, member, local.name, local.typeName, local.start, local.scopeStart, local.scopeEnd, bodyOffset, source, nameStart, nameEnd, true)...)
	}
	for _, match := range semaCatchLocalMatches(body) {
		if ignored.contains(match[0]) {
			continue
		}
		typeName := strings.TrimSpace(body[match[2]:match[3]])
		name := strings.TrimSpace(body[match[4]:match[5]])
		scopeStart, scopeEnd := blockBoundsAfter(body, match[1])
		for _, ref := range extractTypeNames(strings.ReplaceAll(typeName, "|", ",")) {
			if !semaTypeReferenceKnownAtVersion(a, model, typ.Name, ref, typ.EffectiveAPIVersion) {
				message := fmt.Sprintf("%s %q declares catch local %q with unknown type %q", member.Kind, member.Name, name, ref)
				nativeMessage := ""
				if semaCrossNamespaceSourceMismatch(a, model, typ.Name, ref) || a.standardObjectAbsentFromDeclaredShape(model, typ.Name, ref) {
					nativeMessage = "Invalid type: " + ref
					message = nativeMessage
				}
				diagnostics = append(diagnostics, diagnostic.Diagnostic{
					Severity:      diagnostic.Error,
					Code:          "GLADESEMA006",
					Message:       message,
					NativeMessage: nativeMessage,
					File:          typ.File,
					Range:         semaRange(source, bodyOffset+match[2], bodyOffset+match[3]),
				})
			}
		}
		diagnostics = append(diagnostics, scopes.declareCatchLocal(typ, member, name, resolveNestedTypeReference(model, typ.Name, firstCatchType(typeName)), match[4], scopeStart, scopeEnd, bodyOffset, source, match[4], match[5])...)
	}
	collectSemaSwitchTypeBindings(typ, body, &scopes, model)
	return scopes, diagnostics
}

func declareSemaParameters(typ typesys.TypeSymbol, member typesys.MemberSymbol, body string, bodyOffset int, source string, scopes *semaScopeModel) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	seen := make(map[string]apexast.Parameter)
	for _, param := range member.Parameters {
		name := strings.TrimSpace(param.Name)
		if name == "" {
			continue
		}
		key := normalizeName(name)
		if previous, ok := seen[key]; ok {
			diagnostics = append(diagnostics, diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "GLADESEMA014",
				Message:  fmt.Sprintf("%s %q redeclares local variable %q in the same scope", member.Kind, member.Name, name),
				File:     typ.File,
				Range:    parameterNameRange(param, previous, source),
			})
			continue
		}
		seen[key] = param
		scopes.invalidateFlat()
		scopes.locals = append(scopes.locals, semaLocal{
			name:       name,
			key:        scopes.canonicalName(name),
			typeName:   scopes.visibleType(param.Type),
			start:      -1,
			scopeStart: 0,
			scopeEnd:   len(body),
		})
	}
	return diagnostics
}

func parameterNameRange(param, _ apexast.Parameter, source string) *diagnostic.Range {
	r := param.Range
	if r.Start.Offset >= 0 && r.End.Offset > r.Start.Offset && r.End.Offset <= len(source) {
		out := diagnostic.Range{
			Start: r.Start,
			End:   r.End,
		}
		return &out
	}
	return nil
}

func (s *semaScopeModel) declareLocal(typ typesys.TypeSymbol, member typesys.MemberSymbol, name, typeName string, start, scopeStart, scopeEnd, bodyOffset int, source string, nameStart, nameEnd int) []diagnostic.Diagnostic {
	return s.declareScopedLocal(typ, member, name, typeName, start, scopeStart, scopeEnd, bodyOffset, source, nameStart, nameEnd, false)
}

func (s *semaScopeModel) declareScopedLocal(typ typesys.TypeSymbol, member typesys.MemberSymbol, name, typeName string, start, scopeStart, scopeEnd, bodyOffset int, source string, nameStart, nameEnd int, classicFor bool) []diagnostic.Diagnostic {
	key := s.canonicalName(name)
	if existing, exists := s.forLoopScopeConflictingLocal(typ.EffectiveAPIVersion, key, start, scopeStart, scopeEnd, classicFor); exists {
		if existing.start == start {
			return nil
		}
		message := fmt.Sprintf("%s %q redeclares local variable %q in the same scope", member.Kind, member.Name, name)
		if classicFor && typ.RequestedAPIVersion == "45.0" {
			message = "Duplicate variable: " + name
		}
		return []diagnostic.Diagnostic{{
			Severity: diagnostic.Error,
			Code:     "GLADESEMA014",
			Message:  message,
			File:     typ.File,
			Range:    semaRange(source, bodyOffset+nameStart, bodyOffset+nameEnd),
		}}
	}
	s.invalidateFlat()
	s.locals = append(s.locals, semaLocal{name: name, key: key, typeName: s.visibleType(typeName), start: start, scopeStart: scopeStart, scopeEnd: scopeEnd})
	return nil
}

// declareCatchLocal keeps a catch parameter within its catch block. A local
// declared in the enclosing block after that catch is not in scope at the
// catch header and may reuse its name.
func (s *semaScopeModel) declareCatchLocal(typ typesys.TypeSymbol, member typesys.MemberSymbol, name, typeName string, start, scopeStart, scopeEnd, bodyOffset int, source string, nameStart, nameEnd int) []diagnostic.Diagnostic {
	key := s.canonicalName(name)
	if existing, exists := s.conflictingCatchLocalKey(key, start, scopeStart, scopeEnd); exists {
		if existing.start == start {
			return nil
		}
		return []diagnostic.Diagnostic{{
			Severity: diagnostic.Error,
			Code:     "GLADESEMA014",
			Message:  fmt.Sprintf("%s %q redeclares local variable %q in the same scope", member.Kind, member.Name, name),
			File:     typ.File,
			Range:    semaRange(source, bodyOffset+nameStart, bodyOffset+nameEnd),
		}}
	}
	s.invalidateFlat()
	s.locals = append(s.locals, semaLocal{name: name, key: key, typeName: s.visibleType(typeName), start: start, scopeStart: scopeStart, scopeEnd: scopeEnd})
	return nil
}

func (s semaScopeModel) conflictingLocal(name string, scopeStart, scopeEnd int) (semaLocal, bool) {
	return s.conflictingLocalKey(s.canonicalName(name), scopeStart, scopeEnd)
}

func (s semaScopeModel) conflictingLocalKey(key string, scopeStart, scopeEnd int) (semaLocal, bool) {
	for _, local := range s.locals {
		if s.localKey(local) != key {
			continue
		}
		// Same block, or an existing parent scope that encloses this declaration.
		if local.scopeStart <= scopeStart && local.scopeEnd >= scopeEnd && !s.hidesRootField(local, scopeStart, scopeEnd) {
			return local, true
		}
	}
	return semaLocal{}, false
}

func (s semaScopeModel) conflictingCatchLocalKey(key string, start, scopeStart, scopeEnd int) (semaLocal, bool) {
	for _, local := range s.locals {
		if s.localKey(local) != key {
			continue
		}
		// A local in an enclosing scope conflicts only if it was declared at
		// the catch header. Sibling catch blocks remain separate.
		if local.scopeStart <= scopeStart && local.scopeEnd >= scopeEnd && local.start <= start && !s.hidesRootField(local, scopeStart, scopeEnd) {
			return local, true
		}
	}
	return semaLocal{}, false
}

// hidesRootField reports a declaration in a block of a trigger that hides a
// variable of the trigger itself. Those are fields of the trigger's type.
func (s semaScopeModel) hidesRootField(local semaLocal, scopeStart, scopeEnd int) bool {
	return s.rootEnd > 0 && local.scopeStart == 0 && local.scopeEnd == s.rootEnd && (scopeStart != 0 || scopeEnd != s.rootEnd)
}

func (s semaScopeModel) canonicalName(name string) string {
	if s.canonical == nil {
		return normalizeName(name)
	}
	return s.canonical.canonical(name)
}

func (s semaScopeModel) localKey(local semaLocal) string {
	if local.key != "" {
		return local.key
	}
	return s.canonicalName(local.name)
}

// semaIncrementStatementSpelling reports whether the statement at start is
// Name++, Name--, ++Name or --Name, which the statement lowering turns into an
// assignment that no longer carries the operator.
func semaIncrementStatementSpelling(inst ir.Instruction, start int, source string) bool {
	if inst.Op != ir.OpAssign || inst.Expr.Kind != ir.ExprBinary || (inst.Expr.Operator != "+" && inst.Expr.Operator != "-") || start < 0 || start >= len(source) {
		return false
	}
	end := strings.IndexByte(source[start:], ';')
	if end < 0 {
		return false
	}
	spelling := strings.Join(strings.Fields(sourceSyntaxCodeText(source[start:start+end])), "")
	for _, operator := range []string{"++", "--"} {
		if strings.EqualFold(spelling, inst.Name+operator) || strings.EqualFold(spelling, operator+inst.Name) {
			return true
		}
	}
	return false
}

// semaWithoutDuplicateDiagnostics drops the diagnostics of read that target
// already reports with the same code, message and range.
func semaWithoutDuplicateDiagnostics(read, target []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	if len(read) == 0 || len(target) == 0 {
		return read
	}
	var kept []diagnostic.Diagnostic
	for _, item := range read {
		duplicate := false
		for _, other := range target {
			if item.Code == other.Code && item.Message == other.Message && item.NativeMessage == other.NativeMessage && item.File == other.File && ((item.Range == nil && other.Range == nil) || (item.Range != nil && other.Range != nil && *item.Range == *other.Range)) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			kept = append(kept, item)
		}
	}
	return kept
}

func semaRecalcReceiverIsRecord(receiverType string, model *semaTypeMemberView) bool {
	if semaDeclaredNonRecord(receiverType, model) {
		return false
	}
	members, _, ok := semaLookupTypeMembers(model, receiverType)
	return ok && (members.sobject || members.platform && strings.EqualFold(receiverType, "SObject"))
}

// semaIRRecordRecalcCall reports a zero-argument recalculateFormulas call on an SObject record.
func (a *Analyzer) semaIRRecordRecalcCall(expr ir.Expr, scope irSemaScope, model *semaTypeMemberView, currentType string) bool {
	if expr.Kind != ir.ExprCall || len(expr.Args) != 0 {
		return false
	}
	receiver, method, ok := strings.Cut(expr.Callee, ".")
	if !ok || !strings.EqualFold(method, "recalculateFormulas") || strings.Contains(method, ".") {
		return false
	}
	return semaRecalcReceiverIsRecord(semaIRReceiverType(receiver, scope, model, currentType), model)
}
