package sema

import (
	"cmp"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// AnalyzeAnonymous applies the project semantic model to an execute-anonymous
// body. The synthetic method keeps diagnostics in the caller's original source
// offsets, so consumers do not need to compensate for a wrapper class.
func AnalyzeAnonymous(index typesys.Index, source, apiVersion string) Result {
	return analyzeAnonymous(index, source, apiVersion, false, nil, nil, nil, nil)
}

// AnalyzeAnonymousWithCommunityCaseDeletePolicy applies the request's captured
// Community Case delete compile policy without changing shared analyzer state.
func AnalyzeAnonymousWithCommunityCaseDeletePolicy(index typesys.Index, source, apiVersion string, denied bool) Result {
	return AnalyzeAnonymousWithAccess(index, source, apiVersion, denied, nil)
}

// AnalyzeAnonymousWithAccess checks the caller's org and field grants for
// this request. Saved source and cached semantic models remain independent
// of the executing principal.
func AnalyzeAnonymousWithAccess(index typesys.Index, source, apiVersion string, denied bool, hiddenConstructorField func(string, string) bool) Result {
	baseline := analyzeAnonymous(index, source, apiVersion, false, hiddenConstructorField, nil, nil, nil)
	if !denied || len(baseline.Diagnostics) != 0 {
		return baseline
	}
	return analyzeAnonymous(index, source, apiVersion, true, hiddenConstructorField, nil, nil, nil)
}

// AnalyzeAnonymousSavedAt is AnalyzeAnonymousWithAccess for a request whose
// body runs at apiVersion but names the older savedVersion: the refusals that
// start at API 50 read the named one, as the runtime does.
func AnalyzeAnonymousSavedAt(index typesys.Index, source, apiVersion, savedVersion string, denied bool, hiddenConstructorField func(string, string) bool) Result {
	baseline := analyzeAnonymous(index, source, apiVersion, false, hiddenConstructorField, nil, nil, nil, savedVersion)
	if !denied || len(baseline.Diagnostics) != 0 {
		return baseline
	}
	return analyzeAnonymous(index, source, apiVersion, true, hiddenConstructorField, nil, nil, nil, savedVersion)
}

// anonymousFormulaObjectDiagnostic returns the unknown object of a query the
// compiler rejected for FORMULA. The compiler has no schema, and native reports
// the object first (soql_version_error_position/org.tsv Obj 50.0-67.0).
func anonymousFormulaObjectDiagnostic(index typesys.Index, source, apiVersion, requestedAPI string, err error) (diagnostic.Diagnostic, bool) {
	var syntaxErr *vm.ApexSyntaxError
	if !errors.As(err, &syntaxErr) || syntaxErr.Message != soql.FormulaWhereVersionMessage {
		return diagnostic.Diagnostic{}, false
	}
	checker := anonymousSetupForSource(index, source, apiVersion).newQueryChecker()
	checker.apiVersion, _ = apexversion.Major(apiVersion)
	checker.requestedAPI = requestedAPI
	checker.anonymousRoute = true
	items := checker.checkFile("", source)
	if len(items) == 0 || items[0].Code != "GLADESEMA_QUERY_OBJECT" {
		return diagnostic.Diagnostic{}, false
	}
	return items[0], true
}

func analyzeAnonymous(index typesys.Index, source, apiVersion string, denied bool, hiddenConstructorField func(string, string) bool, hiddenFields map[string][]string, org *storage.OrgState, approved map[int]bool, saved ...string) Result {
	requestedAPIVersion, _ := apexversion.NormalizeSource(apiVersion)
	rng := diagnostic.Range{Start: diagnostic.Position{Line: 1, Column: 1, Offset: 0}, End: diagnostic.Position{Line: 1, Column: 1 + len(source), Offset: len(source)}}
	apiVersion, err := apexversion.PreserveSource(apiVersion)
	if err != nil {
		item := diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA_VERSION", Message: err.Error(), Range: &rng}
		return Result{Project: index.Project, Summary: Summary{Diagnostics: 1}, Diagnostics: []diagnostic.Diagnostic{item}}
	}
	if diagnostics := apexast.SharingDeclarationDiagnostics("", source); len(diagnostics) != 0 {
		return Result{Project: index.Project, Summary: Summary{Diagnostics: len(diagnostics)}, Diagnostics: diagnostics}
	}
	major, _ := apexversion.Major(apiVersion)
	var receiverTrivia []receiverTrivia
	if receiverTriviaAPISupported(major) {
		receiverTrivia = scanReceiverTrivia(source)
	}
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: apiVersion, PrefixStatementCandidates: true})
	if len(program.SafeWrites()) > 0 && apexversion.NewRefusalsApply(cmp.Or(append(saved, requestedAPIVersion)...)) {
		err = &vm.ApexSyntaxError{Message: "Expression cannot be assigned", NativeMessage: "Expression cannot be assigned", Offset: program.SafeWrites()[0]}
	}
	if err != nil {
		if item, ok := anonymousFormulaObjectDiagnostic(index, source, apiVersion, requestedAPIVersion, err); ok {
			return Result{Project: index.Project, Summary: Summary{Diagnostics: 1}, Diagnostics: []diagnostic.Diagnostic{item}}
		}
		return anonymousCompileFailure(index, source, rng, err)
	}
	if len(receiverTrivia) != 0 {
		var receiverModel *semaTypeMemberView
		followupModel := func() *semaTypeMemberView {
			if receiverModel == nil {
				receiverModel = anonymousSetupForSource(index, source, apiVersion).typeMembers.anonymousView()
			}
			return receiverModel
		}
		for _, item := range receiverTrivia {
			if d, _ := receiverFollowupDiagnostic(source, "", "anonymous", item, followupModel); d != nil {
				return Result{Project: index.Project, Summary: Summary{Diagnostics: 1}, Diagnostics: []diagnostic.Diagnostic{*d}, ReceiverTriviaDiagnostic: true}
			}
		}
		for _, item := range receiverTrivia {
			if d := receiverControlDiagnostic(source, item); d != nil {
				return Result{Project: index.Project, Summary: Summary{Diagnostics: 1}, Diagnostics: []diagnostic.Diagnostic{*d}, ReceiverTriviaDiagnostic: true}
			}
			if item.kind == receiverBoundBreak && item.dot > 0 {
				root := item.tokens[item.dot-1].text
				if strings.EqualFold(root, "this") || strings.EqualFold(root, "super") || strings.EqualFold(root, "Trigger") {
					continue
				}
			}
			if d := receiverBoundDiagnostic(source, "", "anonymous", item); d != nil {
				return Result{Project: index.Project, Summary: Summary{Diagnostics: 1}, Diagnostics: []diagnostic.Diagnostic{*d}, ReceiverTriviaDiagnostic: true}
			}
		}
	}
	if diagnostics := anonymousThisDiagnostic(program, source); len(diagnostics) != 0 {
		return Result{Project: index.Project, Summary: Summary{Diagnostics: len(diagnostics)}, Diagnostics: diagnostics}
	}
	setup := anonymousSetupForSource(index, source, apiVersion)
	analyzer := setup.analyzer()
	analyzer.anonymousConstructorFieldHidden = hiddenConstructorField
	analyzer.anonymousPolicyHiddenFields = hiddenFields
	analyzer.anonymousCommunityCaseDeleteDenied = denied && (apexversion.Range{Since: 50, Until: 69}).Allows(requestedAPIVersion) && len(program.LocalMethods) == 0
	index = setup.index
	model := setup.typeMembers.anonymousView()
	typ, member := anonymousExecuteSymbols(apiVersion, rng)
	typ.RequestedAPIVersion = cmp.Or(append(saved, requestedAPIVersion)...)
	for _, item := range receiverTrivia {
		if item.kind != receiverFreeName {
			continue
		}
		scopes, _ := analyzer.collectBodyScopes(typ, member, source, 0, source, map[string]string{}, model)
		for _, candidate := range receiverTrivia {
			if receiverLocalMethodParameter(program, candidate) {
				continue
			}
			if d := receiverFreeDiagnostic(source, index.Project.Namespace, candidate, scopes, model); d != nil {
				return Result{Project: index.Project, Summary: Summary{Diagnostics: 1}, Diagnostics: []diagnostic.Diagnostic{*d}, ReceiverTriviaDiagnostic: true}
			}
		}
		break
	}
	if diagnostics := installAnonymousLocalMethods(model, typ, program, source); len(diagnostics) != 0 {
		return Result{Project: index.Project, Summary: Summary{Diagnostics: len(diagnostics)}, Diagnostics: diagnostics}
	}
	queryChecker := setup.newQueryChecker()
	queryChecker.apiVersion, _ = apexversion.Major(apiVersion)
	queryChecker.requestedAPI = requestedAPIVersion
	if !apexversion.NewRefusalsApply(cmp.Or(append(saved, requestedAPIVersion)...)) {
		queryChecker.declaredPackages = nil
	}
	queryChecker.anonymousRoute = true
	if major >= apexversion.MinSourceMajor && major <= 68 {
		queryChecker.unavailablePolicyField = func(object, field string) bool {
			// A project-bound request can target a database with Person Accounts.
			if strings.EqualFold(object, "RecordType") && strings.EqualFold(field, "IsPersonType") && org.HasFeatureReadOnly("PersonAccounts") {
				return false
			}
			return analyzer.semaUnavailablePolicyField(object, field, model)
		}
	}
	diagnostics := queryChecker.checkFile(typ.File, source)
	bodyDiagnostics, compiled := analyzer.checkBodyIRWithScopeOptions(typ, member, source, 0, source, map[string]string{}, model, buildConstructability(index), true, approved)
	if compiled && len(program.LocalMethods) > 0 {
		outer := anonymousTopLevelScope(program)
		localModel := *model
		localModel.anonymousLocalMethod = true
		for _, local := range program.LocalMethods {
			// A parameter hides an outer variable regardless of spelling.
			scope := map[string]string{}
			for name, decl := range outer {
				scope[normalizeName(name)] = decl.Type
			}
			for _, param := range local.Params {
				scope[normalizeName(param.Name)] = param.Type
			}
			symbol := anonymousLocalMemberSymbol(local, source)
			body := source[local.BodyStart+1 : local.BodyEnd-1]
			methodDiagnostics, _ := analyzer.checkBodyIRWithScopeOptions(typ, symbol, body, local.BodyStart+1, source, scope, &localModel, buildConstructability(index), true, approved)
			bodyDiagnostics = append(bodyDiagnostics, anonymousLocalMethodNativeDiagnostics(methodDiagnostics, local, source)...)
		}
		bodyDiagnostics = anonymousVoidAssignmentNativeDiagnostics(bodyDiagnostics, outer, source)
	}
	if !compiled {
		// A body that does not compile with a ++/-- statement only the VM
		// prefix fallback lowers keeps the name-path compile error.
		if _, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: apiVersion}); err != nil {
			return anonymousCompileFailure(index, source, rng, err)
		}
	}
	// Anonymous requests expose one compiler error, in source order: an error in
	// an earlier statement or in a bind of the query comes before the query's own
	// error. A historical field reference or a constructor rejected by field
	// permissions in the same statement also fails first (ordinary_controls
	// C168RP_077).
	// NATIVE soql_access_mode_order/org.tsv bMethod, bTwoA-bTwoD anonymous 50.0-68.0
	if len(diagnostics) > 0 && diagnostics[0].Range != nil && len(bodyDiagnostics) > 0 {
		query, first := diagnostics[0], -1
		statement, open, end := anonymousQuerySpan(source, query.Range.Start.Offset)
		for i, item := range bodyDiagnostics {
			if item.Range == nil || item.Severity != diagnostic.Error || first >= 0 && item.Range.Start.Offset >= bodyDiagnostics[first].Range.Start.Offset {
				continue
			}
			offset := item.Range.Start.Offset
			earlier := offset < query.Range.Start.Offset
			historicalField := earlier && query.HistoricalQueryField && item.Code == historicalApexFieldDiagnostic
			hiddenConstructorField := earlier && len(hiddenFields) != 0 && query.Code == "GLADESEMA_QUERY_FIELD" &&
				(item.Code == "GLADESEMA019" || item.Code == "GLADESEMA027") &&
				item.HasNativeTokenRange && strings.HasPrefix(item.NativeMessage, "Field does not exist: ")
			if historicalField || hiddenConstructorField || offset < statement || offset > open && offset < end {
				first = i
			}
		}
		if first >= 0 {
			diagnostics = append([]diagnostic.Diagnostic{bodyDiagnostics[first]}, diagnostics...)
			bodyDiagnostics = slices.Delete(bodyDiagnostics, first, first+1)
		}
	}
	diagnostics = append(diagnostics, bodyDiagnostics...)
	if !compiled {
		diagnostics = append(diagnostics, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA_ANONYMOUS_PARSE", Message: "anonymous Apex could not be compiled", Range: &rng})
	}
	return Result{Project: index.Project, Summary: Summary{Diagnostics: len(diagnostics)}, Diagnostics: nativeLifecycleDiagnostics(index, diagnostics, setup.typeMembers, analyzer.sources)}
}

// anonymousQuerySpan returns the start of the statement around an offset and the
// brackets of the query there. Without a query both brackets are the offset.
func anonymousQuerySpan(source string, offset int) (statement, open, end int) {
	spans := newSemaCodeSpans(source)
	open, end = offset, offset
	for _, literal := range semaSOQLLiterals(source, spans) {
		if close := literal.queryOffset + len(literal.text); literal.openingBracket <= offset && offset <= close {
			open, end = literal.openingBracket, close
		}
	}
	for i := open - 1; i >= 0; i-- {
		if strings.IndexByte(";{}", source[i]) >= 0 && spans.contains(i) {
			return i + 1, open, end
		}
	}
	return 0, open, end
}

// AnonymousStringJoinDiagnostics applies the Set overload gate to routes
// that compile anonymous Apex directly with the VM.
func AnonymousStringJoinDiagnostics(index typesys.Index, source, apiVersion string) []diagnostic.Diagnostic {
	if !apexversion.Before(apiVersion, StringJoinSetMinAPI) {
		return nil
	}
	var diagnostics []diagnostic.Diagnostic
	for _, item := range AnalyzeAnonymous(index, source, apiVersion).Diagnostics {
		if item.StringJoinSetUnavailable {
			if item.NativeMessage != "" {
				item.Message = item.NativeMessage
			}
			diagnostics = append(diagnostics, item)
		}
	}
	return diagnostics
}

// CheckAnonymousAuthProviderInsert returns the static insert diagnostic for
// interactive runners that otherwise defer semantic validation to runtime.
func CheckAnonymousAuthProviderInsert(index typesys.Index, source, apiVersion string) *diagnostic.Diagnostic {
	if !strings.Contains(strings.ToLower(source), "insert") {
		return nil
	}
	for _, item := range AnalyzeAnonymous(index, source, apiVersion).Diagnostics {
		if item.Code == "GLADESEMA034" && item.NativeMessage == authProviderInsertDeniedMessage {
			return &item
		}
	}
	return nil
}

func anonymousExecuteSymbols(apiVersion string, rng diagnostic.Range) (typesys.TypeSymbol, typesys.MemberSymbol) {
	typ := typesys.TypeSymbol{Kind: apexast.DeclarationClass, Name: "__GladeAnonymous", LocalName: "__GladeAnonymous", EffectiveAPIVersion: apiVersion, Range: rng}
	member := typesys.MemberSymbol{Kind: apexast.DeclarationMethod, Name: "execute", Type: "void", Modifiers: []string{"static"}, HasBody: true, Range: rng}
	return typ, member
}

// ApprovedAnonymousPrefixStatements returns the source offsets of prefix
// statements that need expression lowering, including those inside methods.
func ApprovedAnonymousPrefixStatements(index typesys.Index, source, apiVersion string) map[int]bool {
	if !strings.Contains(source, "++") && !strings.Contains(source, "--") {
		return nil
	}
	if _, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: apiVersion}); err == nil {
		return nil
	}
	approved := map[int]bool{}
	analyzeAnonymous(index, source, apiVersion, false, nil, nil, nil, approved)
	if len(approved) == 0 {
		return nil
	}
	return approved
}

func anonymousCompileFailure(index typesys.Index, source string, rng diagnostic.Range, err error) Result {
	item := diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA_ANONYMOUS_PARSE", Message: err.Error(), Range: &rng}
	if syntax, ok := err.(*vm.ApexSyntaxError); ok && syntax.NativeMessage != "" {
		item.NativeMessage = syntax.NativeMessage
		item.Range = semaRange(source, syntax.Offset, syntax.Offset+1)
	}
	if syntax, ok := err.(*vm.ApexSyntaxError); ok && syntax.Offset >= 0 && syntax.Offset < len(source) && (source[syntax.Offset] == '@' || strings.HasPrefix(source[syntax.Offset:], "webservice")) {
		item.NativeMessage = syntax.Message
		item.Range = semaRange(source, syntax.Offset, syntax.Offset+1)
	}
	// Q003-Q004: preserve the measured reserved-name text and occurrence
	// line rather than reporting the synthetic method's first line.
	if nameAndOffset, reserved := strings.CutPrefix(err.Error(), "identifier name is reserved: "); reserved {
		if name, offset, ok := strings.Cut(nameAndOffset, " at byte "); ok {
			if pos, parseErr := strconv.Atoi(offset); parseErr == nil {
				item.NativeMessage = "Identifier name is reserved: " + name
				item.Range = semaRange(source, pos, pos+len(name))
			}
		}
	}
	if message := soqlBindMalformedAnonymousMessage(source, err); message != "" {
		item.NativeMessage = message
	}
	return Result{Project: index.Project, Summary: Summary{Diagnostics: 1}, Diagnostics: []diagnostic.Diagnostic{item}}
}

func anonymousDiagnosticMessage(result Result) string {
	if len(result.Diagnostics) == 0 {
		return ""
	}
	var messages []string
	for _, item := range result.Diagnostics {
		messages = append(messages, item.Message)
	}
	return strings.Join(messages, "; ")
}
