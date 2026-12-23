package sema

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// The Apex compiler keeps a declaration whose type it cannot resolve: the
// variable, field, parameter or method exists with an unresolved type, and each
// later use reports its own error against that type. absentTypePass gives saved
// classes and interfaces those errors. It runs only for a file whose errors
// come from an unresolved type, so a project that compiles is unchanged.
// Every rule here is a row of absent_type_uses/org.tsv.
type absentTypePass struct {
	analyzer *Analyzer
	index    typesys.Index
	model    *semaTypeMemberView
	// objects are the custom object names some reference already rejected.
	// A name missing from the deployment is missing for every reference.
	objects map[string]bool
	// rejected are the names some reference already rejected.
	rejected map[string]bool
	// namespaces are the qualifiers no installed package or source declares.
	namespaces map[string]bool
	cache      map[string]string
	// types are the saved classes and interfaces by name.
	types map[string]typesys.TypeSymbol
	// duplicated are the names more than one saved type has. A deployment holds
	// one of them, and which one is not known.
	duplicated map[string]bool
	// hierarchy holds the hierarchyErrors of each class that has any.
	hierarchy map[string][]string
	// proven, when set, are the only names that may be absent. A loaded source
	// dependency leaves the other rejected names uncertain.
	proven map[string]bool
	// fileTypes are the positions in index.Types of each file's types.
	fileTypes map[string][]int
}

// absentTypeInput is one type to check with what the project scan found for it.
type absentTypeInput struct {
	typeIndex int
	typ       typesys.TypeSymbol
	source    string
	// code is source with comments and string text blanked at the same offsets.
	code string
	// rejects is set when a type reference of the file is known to be rejected.
	// Otherwise the file has some error, and only a type this pass finds
	// unresolved itself changes it.
	rejects bool
	// mentions is set when the file only writes the name of a class that
	// declares a member of an absent type. The name may be anything's, so a use
	// of the absent type must confirm it.
	mentions bool
	view     *semaTypeMemberView
	bodies   []semaMethodBodyWorkItem
}

const absentTypeCode = "GLADESEMA006"

func (p *absentTypePass) covers(typ typesys.TypeSymbol) bool {
	return !skipProjectDiagnosticType(typ) && semaNamedApexSourceType(typ) && typ.File != "" &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(typ.EffectiveAPIVersion)
}

func rejectedTypeName(d diagnostic.Diagnostic) string {
	if d.Severity != diagnostic.Error {
		return ""
	}
	message := d.NativeMessage
	if message == "" {
		message = d.Message
	}
	if name, ok := strings.CutPrefix(message, "Invalid type: "); ok {
		return strings.TrimSpace(name)
	}
	if _, rest, ok := strings.Cut(d.Message, "unknown type \""); ok {
		name, _, _ := strings.Cut(rest, "\"")
		return name
	}
	return ""
}

// absentTypeDiagnostics replaces the errors that follow from an unresolved
// type with the ones the Apex compiler reports.
func (a *Analyzer) absentTypeDiagnostics(index typesys.Index, model *semaTypeMemberView, diagnostics []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	a.absentNamespaces = nil
	// A declared dependency that is not loaded may supply any name the project
	// lacks, and Glade cannot list its names, so no name is known to be absent.
	for _, dependency := range index.Dependencies {
		if len(dependency.Diagnostics) > 0 {
			return diagnostics
		}
	}
	out, namespaces := a.absentTypeRows(index, model, diagnostics, true)
	// known holds the errors that do not depend on what a package may supply.
	var known []diagnostic.Diagnostic
	switch {
	case indexHasSourceBackedDependency(index):
		// One rejected use makes the type absent for every file. In a file that
		// has only warnings without that proof, the package may still supply it.
		known = downgradeSourceDependencySemanticDiagnostics(index, diagnostics, a, model)
	case namespaces > 0:
		known, _ = a.absentTypeRows(index, model, diagnostics, false)
	default:
		return out
	}
	// Mark the errors of the files that fail only because a package is missing.
	failed := make(map[string]bool)
	for _, d := range known {
		if d.Severity == diagnostic.Error {
			failed[d.File] = true
		}
	}
	for i := range out {
		out[i].UndeclaredPackage = out[i].Severity == diagnostic.Error && !failed[out[i].File]
	}
	return out
}

// absentTypeRows runs the pass once. It also returns how many namespaces it
// inferred to be missing, which it does only when inferNamespaces is set.
func (a *Analyzer) absentTypeRows(index typesys.Index, model *semaTypeMemberView, diagnostics []diagnostic.Diagnostic, inferNamespaces bool) ([]diagnostic.Diagnostic, int) {
	files, failed := make(map[string]bool), make(map[string]bool)
	// The compiler checks no type of a file it cannot read (classes lifecycle
	// N012: an inner type of an inner type).
	unread := make(map[string]bool)
	p := &absentTypePass{analyzer: a.namedApexSourceAnalyzer(), index: index, model: model,
		objects: make(map[string]bool), rejected: make(map[string]bool), namespaces: make(map[string]bool), cache: make(map[string]string),
		types: make(map[string]typesys.TypeSymbol), duplicated: make(map[string]bool), fileTypes: make(map[string][]int)}
	if indexHasSourceBackedDependency(index) {
		p.proven = make(map[string]bool)
		for _, d := range downgradeSourceDependencySemanticDiagnostics(index, diagnostics, a, model) {
			if name := rejectedTypeName(d); name != "" {
				p.proven[normalizeName(name)] = true
			}
		}
	}
	for _, d := range diagnostics {
		if d.Severity == diagnostic.Error {
			failed[d.File] = true
			unread[d.File] = unread[d.File] || isInnerTypeNestingDiagnostic(d)
		}
		name := rejectedTypeName(d)
		if name == "" {
			if receiver, ok := strings.CutPrefix(nativeText(d), "Variable does not exist: "); ok && d.Severity == diagnostic.Error && strings.Contains(receiver, ".") {
				files[d.File] = true
				p.rejected[normalizeName(receiver)] = true
			}
			continue
		}
		files[d.File] = true
		p.rejected[normalizeName(name)] = true
		if semaHasAPISuffixFold(name, "__c") && !strings.Contains(name, ".") {
			p.objects[normalizeName(name)] = true
		}
	}
	if len(failed) == 0 {
		return diagnostics, 0
	}
	for i, typ := range index.Types {
		p.fileTypes[typ.File] = append(p.fileTypes[typ.File], i)
		if p.covers(typ) {
			key := normalizeName(typ.Name)
			if _, twice := p.types[key]; twice {
				p.duplicated[key] = true
			}
			p.types[key] = typ
		}
	}
	if inferNamespaces {
		p.findAbsentNamespaces()
		if p.proven == nil {
			a.absentNamespaces = p.namespaces
		}
	}
	// A class that declares a member of an absent type changes the errors of
	// every class that uses the member.
	exposing := make(map[string]bool)
	for _, typ := range index.Types {
		if !p.covers(typ) || !p.declaresAbsent(typ) {
			continue
		}
		files[typ.File] = true
		name := typ.LocalName
		if name == "" {
			name = typ.Name[strings.LastIndexByte(typ.Name, '.')+1:]
		}
		exposing[normalizeName(name)] = true
	}
	sources := a.sources
	if sources == nil {
		sources = newSemaSources(nil, nil)
	}
	unusable := make(map[string][]diagnostic.Diagnostic)
	for _, d := range diagnostics {
		if d.Code == "GLADESEMA017" && d.Severity == diagnostic.Error && d.Range != nil {
			unusable[d.File] = append(unusable[d.File], d)
		}
	}
	p.hierarchy = make(map[string][]string)
	for key, typ := range p.types {
		if messages := p.hierarchyErrors(typ, unusable[typ.File]); len(messages) > 0 {
			p.hierarchy[key] = messages
		}
	}
	duplicates := semaDuplicateTypeKeys(index)
	var inputs []absentTypeInput
	position := make(map[int]int)
	code := make(map[string]string)
	fileErrors := make(map[string][]int)
	for typeIndex, typ := range index.Types {
		if !p.covers(typ) {
			continue
		}
		source, ok := sources.normalizedForType(typ)
		if !ok || unread[typ.File] {
			continue
		}
		rejects := files[typ.File]
		mentions := !rejects && mentionsAnyName(source, exposing)
		if !rejects && !mentions && !failed[typ.File] {
			continue
		}
		view := model
		if duplicates[semaTypeSymbolKey(typ)] > 1 || semaSourceUnitHasDuplicate(model, typ) {
			view = semaModelWithCurrentType(model, typ)
		}
		if _, masked := code[typ.File]; !masked {
			code[typ.File] = maskSemaBindingText(source, newSemaCodeSpans(source))
			fileErrors[typ.File] = nil
		}
		position[typeIndex] = len(inputs)
		inputs = append(inputs, absentTypeInput{typeIndex: typeIndex, typ: typ, source: source, code: code[typ.File], rejects: rejects, mentions: mentions, view: view})
	}
	for _, item := range buildSemaMethodBodyWorkItemsFor(index, sources, func(i int) bool { _, ok := position[i]; return ok }) {
		input := &inputs[position[item.typeIndex]]
		input.bodies = append(input.bodies, item)
	}
	for i, d := range diagnostics {
		if _, checked := fileErrors[d.File]; checked && d.Severity == diagnostic.Error && d.Range != nil {
			fileErrors[d.File] = append(fileErrors[d.File], i)
		}
	}
	replaced := make([]bool, len(diagnostics))
	var rows []diagnostic.Diagnostic
	owned := make(map[string]map[int][]int)
	for _, input := range inputs {
		own, ok := owned[input.typ.File]
		if !ok {
			own = p.ownErrors(input.typ.File, fileErrors[input.typ.File], diagnostics)
			owned[input.typ.File] = own
		}
		rows = append(rows, p.checkType(input, diagnostics, own[input.typeIndex], replaced)...)
	}
	out := make([]diagnostic.Diagnostic, 0, len(diagnostics)+len(rows))
	for i, d := range diagnostics {
		if !replaced[i] {
			out = append(out, d)
		}
	}
	return append(out, rows...), len(p.namespaces)
}

func mentionsAnyName(source string, names map[string]bool) bool {
	if len(names) == 0 {
		return false
	}
	for i := 0; i < len(source); {
		if !isApexIdentifierChar(source[i]) {
			i++
			continue
		}
		start := i
		for i < len(source) && isApexIdentifierChar(source[i]) {
			i++
		}
		if names[normalizeName(source[start:i])] {
			return true
		}
	}
	return false
}

func (p *absentTypePass) eachDeclaredType(typ typesys.TypeSymbol, visit func(string)) {
	visit(typ.SuperClass)
	for _, name := range typ.Interfaces {
		visit(name)
	}
	for _, member := range typ.Members {
		visit(member.Type)
		for _, param := range member.Parameters {
			visit(param.Type)
		}
	}
}

func (p *absentTypePass) declaresAbsent(typ typesys.TypeSymbol) bool {
	found := false
	p.eachDeclaredType(typ, func(name string) { found = found || p.absent(typ, name) != "" })
	return found
}

// findAbsentNamespaces collects the namespaces that a rejected ns.T reference
// proves are not installed. ns__Object__c is then absent as well.
func (p *absentTypePass) findAbsentNamespaces() {
	for _, typ := range p.index.Types {
		if !p.covers(typ) {
			continue
		}
		p.eachDeclaredType(typ, func(name string) {
			if !strings.Contains(name, ".") {
				return
			}
			for _, ref := range extractTypeNames(name) {
				root, _, qualified := strings.Cut(ref, ".")
				if !qualified || p.namespaces[normalizeName(root)] || p.absent(typ, ref) == "" ||
					semaQualifierNamesKnownNamespace(p.analyzer, root) || semaQualifierNamesProjectSource(p.analyzer, root) {
					continue
				}
				if _, known := p.model.lookupName(resolveNestedTypeReference(p.model, typ.Name, root)); known {
					continue
				}
				p.namespaces[normalizeName(root)] = true
			}
		})
	}
	clear(p.cache)
}

// absent returns the first name in a written type that resolves to nothing.
func (p *absentTypePass) absent(owner typesys.TypeSymbol, typeText string) string {
	typeText = strings.TrimSpace(typeText)
	if typeText == "" || strings.EqualFold(typeText, "void") || strings.EqualFold(typeText, "null") {
		return ""
	}
	key := owner.Name + "\x00" + owner.EffectiveAPIVersion + "\x00" + typeText
	if name, ok := p.cache[key]; ok {
		return name
	}
	found := ""
	for _, ref := range extractTypeNames(typeText) {
		if p.absentName(owner, ref) {
			found = ref
			break
		}
	}
	p.cache[key] = found
	return found
}

func (p *absentTypePass) absentName(owner typesys.TypeSymbol, ref string) bool {
	name := normalizeName(ref)
	if p.proven != nil && !p.proven[name] {
		return false
	}
	// The platform symbols list Database.DeleteFilter, which no API version has.
	if absent, _ := absentDatabaseTypeName(ref); absent {
		return absentDatabaseType(p.model, owner.Name, ref)
	}
	if root, _, ok := strings.Cut(name, "."); ok {
		// Database.Batchable stays the platform's beside a saved class Database.
		if _, saved := p.types[root]; saved {
			if members, _, known := semaLookupTypeMembers(p.model, "System."+root); known && members.platform {
				return false
			}
			if _, platform := p.model.state.platform.lookup(root); platform {
				return false
			}
		}
	}
	if namespace, rest, ok := strings.Cut(name, "__"); ok && p.namespaces[namespace] && strings.Contains(rest, "__") {
		return true
	}
	if p.objects[name] {
		return !semaSObjectIdentityEstablished(p.analyzer, ref, p.model)
	}
	if p.analyzer.standardObjectAbsentFromDeclaredShape(p.model, owner.Name, ref) {
		return true
	}
	if _, known := p.model.lookupName(resolveNestedTypeReference(p.model, owner.Name, ref)); known {
		return false
	}
	if semaTypePositionKnownAtVersion(p.analyzer, p.model, owner.Name, ref, owner.EffectiveAPIVersion) {
		return false
	}
	if _, hidden := p.analyzer.nestedTypeVisibilityMessage(p.model, owner, ref); hidden {
		return false
	}
	if _, _, rejected := p.analyzer.dependencySourceTypeRejection(p.model, ref); rejected {
		return false
	}
	return !semaPlatformTypeUnavailable(owner.EffectiveAPIVersion, ref) && !semaAPI67RejectedPlatformType(ref) &&
		semaAutomationTypeMessage(ref, p.model) == "" &&
		paymentNotificationVisibilityMessage(owner.EffectiveAPIVersion, ref) == "" &&
		!semaCommercePricingUnavailable(owner.EffectiveAPIVersion, name, p.model)
}

func absentRow(file, source string, offset int, message string) diagnostic.Diagnostic {
	end := offset
	for end < len(source) && isApexIdentifierChar(source[end]) {
		end++
	}
	d := diagnostic.Diagnostic{Severity: diagnostic.Error, Code: absentTypeCode, Message: message, NativeMessage: message,
		File: file, Range: semaRange(source, offset, max(end, offset+1)), HasNativeTokenRange: true, NativeRow: true}
	// The compiler's column leaves out block comments (DtMethod, DtBody).
	d.NativePosition = savedCommentPosition(source, d.Range.Start)
	return d
}

type absentSpan struct {
	start, end int
	// keep holds the offsets of nodes whose own errors stand.
	keep map[int]bool
	// names are the absent types that took part in the statement.
	names map[string]bool
}

func (s absentSpan) mentions(d diagnostic.Diagnostic) bool {
	message := strings.ToLower(d.Message)
	for name := range s.names {
		if strings.Contains(message, name) {
			return true
		}
	}
	return false
}

// checkType returns the errors of one type and marks the ones they replace.
// errors are the positions in diagnostics of the type's own errors.
func (p *absentTypePass) checkType(input absentTypeInput, diagnostics []diagnostic.Diagnostic, errors []int, replaced []bool) []diagnostic.Diagnostic {
	typ, source, code, view := input.typ, input.source, input.code, input.view
	var rows []rankedRow
	add := func(rank, offset int, message string) {
		rows = append(rows, rankedRow{rank, absentRow(typ.File, source, offset, message)})
	}
	// A declared type keeps the code its declaration check gives it.
	addDeclared := func(code string, rank, offset int, ref string) {
		add(rank, offset, "Invalid type: "+ref)
		rows[len(rows)-1].Code = code
	}

	// Supertypes: one error for each, at the written supertype.
	headerEnd := typ.Range.End.Offset
	if brace := strings.IndexByte(code[min(max(typ.Range.Start.Offset, 0), len(code)):], '{'); brace >= 0 {
		headerEnd = typ.Range.Start.Offset + brace
	}
	headerRejected := false
	cursor := typ.Range.Start.Offset
	for _, supertype := range append([]string{typ.SuperClass}, typ.Interfaces...) {
		ref := p.absent(typ, supertype)
		if ref == "" {
			continue
		}
		start, end, found := nestedTypeTextAfter(code, cursor, headerEnd, supertype)
		if found {
			cursor = end
		} else {
			start = typ.Range.Start.Offset
		}
		headerRejected = true
		add(absentRankHeader, start, "Invalid type: "+ref)
		if supertype == typ.SuperClass {
			// Interfaces are resolved only under a resolved superclass.
			break
		}
	}
	enclosed := p.enclosedByRejectedHeader(typ)
	hierarchyMessages := p.hierarchy[normalizeName(typ.Name)]
	hierarchy := !headerRejected && len(hierarchyMessages) > 0
	if hierarchy {
		if at, _, ok := semaIRNameSpan(code, semaClassNameSearch(code, typ), typ.LocalName); ok {
			for _, message := range hierarchyMessages {
				add(absentRankHeader, at, message)
			}
		}
	}
	skipBodies := headerRejected || enclosed || hierarchy

	failed := make([]int, len(errors))
	for i, at := range errors {
		failed[i] = diagnostics[at].Range.Start.Offset
	}
	slices.Sort(failed)
	// met is set once the header, a body or an initializer used an absent type.
	met := headerRejected || hierarchy
	var spans []absentSpan
	for _, member := range typ.Members {
		if ref := p.absent(typ, member.Type); ref != "" && member.Kind != apexast.DeclarationConstructor {
			offset := nestedTypeVisibilityMemberRange(code, member).Start.Offset
			switch member.Kind {
			case apexast.DeclarationField:
				// Fields that share a declaration share its type token.
				if !skipBodies && !strings.HasSuffix(strings.TrimRight(code[:min(member.Range.Start.Offset, len(code))], " \t\r\n"), ",") {
					addDeclared("GLADESEMA002", absentMemberRank(member), offset, ref)
				}
				spans = append(spans, absentSpan{start: member.Range.Start.Offset, end: absentStatementEnd(code, member.Range.Start.Offset, false)})
			case apexast.DeclarationProperty:
				addDeclared("GLADESEMA002", absentRankProperty, offset, ref)
				if !skipBodies {
					addDeclared("GLADESEMA002", absentRankPropertyUse, offset, ref)
				}
			case apexast.DeclarationMethod:
				addDeclared("GLADESEMA002", absentRankMethod, offset, ref)
			default:
				addDeclared("GLADESEMA002", absentMemberRank(member), offset, ref)
			}
		}
		if skipBodies {
			continue
		}
		future := hasAnnotation(member.Annotations, "future")
		for _, param := range member.Parameters {
			if ref := p.absent(typ, param.Type); ref != "" {
				if future && p.absent(typ, member.Type) == "" {
					add(absentMemberRank(member), nestedTypeVisibilityMemberRange(code, member).Start.Offset, "Future methods do not support parameter type of "+strings.TrimSpace(param.Type))
					future = false
				}
				addDeclared("GLADESEMA004", absentMemberRank(member), nestedParameterRange(code, param).Start.Offset, ref)
			}
		}
	}

	for _, item := range input.bodies {
		owner, member, ok := resolveSemaMethodBodyWorkItem(p.index, item)
		if !ok {
			continue
		}
		span := absentSpan{start: item.bodyOffset, end: item.bodyOffset + len(item.body)}
		property := item.accessorIndex != semaMethodBodyNoAccessor
		if skipBodies || property && p.absent(owner, typ.Members[item.memberIndex].Type) != "" {
			spans = append(spans, span)
			continue
		}
		program, err := vm.CompileAnonymousWithOptions(item.body, vm.CompileOptions{NoLocalMethods: true})
		if err != nil {
			continue
		}
		w := p.walk(owner, member, source, code, item.bodyOffset, view, failed)
		w.block(program.Instructions)
		met = met || w.met
		for _, row := range w.rows {
			rows = append(rows, rankedRow{absentMemberRank(typ.Members[item.memberIndex]), row})
		}
		spans = append(spans, w.spans...)
	}
	for _, member := range typ.Members {
		if member.Kind != apexast.DeclarationField || p.absent(typ, member.Type) != "" {
			continue
		}
		if skipBodies {
			spans = append(spans, absentSpan{start: member.Range.Start.Offset + len(member.Name), end: absentStatementEnd(code, member.Range.Start.Offset, false)})
			continue
		}
		initializer, touched, used := p.fieldInitializer(typ, member, source, code, view, failed)
		met = met || used
		for _, row := range initializer {
			rows = append(rows, rankedRow{absentMemberRank(member), row})
		}
		spans = append(spans, touched...)
	}

	if input.mentions && !met {
		return nil
	}
	if !input.rejects && !input.mentions && !slices.ContainsFunc(rows, func(row rankedRow) bool { return strings.HasPrefix(row.Message, "Invalid type: ") }) {
		return nil
	}

	memberStarts := make(map[int]int, len(typ.Members))
	for i := len(typ.Members) - 1; i >= 0; i-- {
		memberStarts[typ.Members[i].Range.Start.Offset] = i
	}
	memberAt := func(offset int) (typesys.MemberSymbol, bool) {
		if i, ok := memberStarts[offset]; ok {
			return typ.Members[i], true
		}
		return typesys.MemberSymbol{}, false
	}
	unknown := make(map[int]bool)
	type position struct {
		offset int
		text   string
	}
	codes := make(map[position]string)
	for _, i := range errors {
		text := nativeText(diagnostics[i])
		codes[position{diagnostics[i].Range.Start.Offset, text}] = diagnostics[i].Code
		if !strings.HasPrefix(text, "Invalid type: ") {
			codes[position{-1, text}] = diagnostics[i].Code // The error may move within its statement.
		}
		if d := diagnostics[i]; strings.HasPrefix(nativeText(d), "Variable does not exist: ") {
			unknown[d.Range.Start.Offset] = true
		}
	}
	keepRow := func(d diagnostic.Diagnostic) {
		rank := absentRankMethodBody
		for i := range typ.Members {
			if span := &typ.Members[i].Range; d.Range.Start.Offset >= span.Start.Offset && d.Range.Start.Offset < span.End.Offset {
				rank = absentMemberRank(typ.Members[i])
			}
		}
		if d.Code == "GLADESEMA031" {
			rank = absentRankDeclaration
		}
		rows = append(rows, rankedRow{rank, d})
	}
	future := make(map[int]bool)
	for _, i := range errors {
		d := diagnostics[i]
		start := d.Range.Start.Offset
		if replaced[i] {
			continue
		}
		replaced[i] = true
		if start == typ.Range.Start.Offset && d.Code == "GLADESEMA017" && (headerRejected || hierarchy) {
			continue
		}
		member, atMember := memberAt(start)
		if atMember && member.Kind == apexast.DeclarationMethod {
			unresolved := p.absent(typ, member.Type) != ""
			if strings.HasPrefix(nativeText(d), "Method already defined: ") {
				// A method with an unresolved return type is not declared, so it
				// duplicates nothing.
				if !unresolved {
					d.Range = nestedTypeVisibilityMemberRange(code, member)
					keepRow(d)
				}
				continue
			}
			unresolved = unresolved || slices.ContainsFunc(member.Parameters, func(param apexast.Parameter) bool { return p.absent(typ, param.Type) != "" })
			if strings.Contains(d.Message, "future methods must be static") {
				if unresolved {
					continue
				}
				if !strings.EqualFold(member.Type, "void") {
					if !future[start] {
						future[start] = true
						add(absentRankDeclaration, nestedTypeVisibilityMemberRange(code, member).Start.Offset,
							"Future methods do not support return type of "+strings.TrimSpace(member.Type))
					}
					continue
				}
			}
		}
		if name := rejectedTypeName(d); name != "" {
			// Declaration errors move to the compiler's position.
			if start == typ.Range.Start.Offset && p.absent(typ, name) != "" ||
				(d.Code == "GLADESEMA002" || d.Code == "GLADESEMA004") && p.absentName(typ, name) {
				continue
			}
		}
		if slices.ContainsFunc(spans, func(s absentSpan) bool {
			// A query's own problem stands beside the statement's other errors.
			return start >= s.start && start < s.end && (!s.keep[start] && !missingTypeQueryProblem(d) || s.mentions(d)) && !strings.HasPrefix(nativeText(d), "Duplicate ") && !syntaxMessage(nativeText(d))
		}) {
			continue
		}
		if unknown[start] && strings.Contains(nativeText(d), " references unknown variable ") {
			continue
		}
		keepRow(d)
	}
	slices.SortStableFunc(rows, func(a, b rankedRow) int {
		if a.rank != b.rank {
			return a.rank - b.rank
		}
		return a.Range.Start.Offset - b.Range.Start.Offset
	})
	out := make([]diagnostic.Diagnostic, len(rows))
	for i, row := range rows {
		out[i] = row.Diagnostic
		if !row.NativeRow || row.Code != absentTypeCode {
			continue
		}
		// The same error keeps its documented code.
		if code := codes[position{row.Range.Start.Offset, row.Message}]; code != "" {
			out[i].Code = code
		} else if code := codes[position{-1, row.Message}]; code != "" {
			out[i].Code = code
		}
	}
	return out
}

// The compiler's phases, in order. A dependent class quotes the first error.
const (
	absentRankHeader = iota
	absentRankProperty
	absentRankMethod
	absentRankDeclaration
	absentRankPropertyUse
	absentRankField
	absentRankMethodBody
	absentRankStaticField
)

type rankedRow struct {
	rank int
	diagnostic.Diagnostic
}

func absentMemberRank(member typesys.MemberSymbol) int {
	if member.Kind != apexast.DeclarationField {
		return absentRankMethodBody
	}
	if hasModifier(member.Modifiers, "static") {
		return absentRankStaticField
	}
	return absentRankField
}

func nativeText(d diagnostic.Diagnostic) string {
	if d.NativeMessage != "" {
		return d.NativeMessage
	}
	return d.Message
}

// syntaxMessage reports a parse error, which no unresolved type explains.
func syntaxMessage(message string) bool {
	return slices.ContainsFunc([]string{"Missing '", "Expecting '", "Extra '", "Unexpected token '"}, func(prefix string) bool { return strings.HasPrefix(message, prefix) })
}

// ownErrors shares a file's errors among its types: each goes to the innermost
// type that holds it.
func (p *absentTypePass) ownErrors(file string, errors []int, diagnostics []diagnostic.Diagnostic) map[int][]int {
	types := slices.Clone(p.fileTypes[file])
	span := func(i int) *diagnostic.Range { return &p.index.Types[i].Range }
	slices.SortStableFunc(types, func(a, b int) int { return span(a).Start.Offset - span(b).Start.Offset })
	offset := func(i int) int { return diagnostics[i].Range.Start.Offset }
	ordered := slices.Clone(errors)
	slices.SortStableFunc(ordered, func(a, b int) int { return offset(a) - offset(b) })
	own := make(map[int][]int)
	var open []int
	next := 0
	for _, i := range ordered {
		for ; next < len(types) && span(types[next]).Start.Offset <= offset(i); next++ {
			open = append(open, types[next])
		}
		for len(open) > 0 && span(open[len(open)-1]).End.Offset <= offset(i) {
			open = open[:len(open)-1]
		}
		if len(open) > 0 {
			owner := open[len(open)-1]
			own[owner] = append(own[owner], i)
		}
	}
	for _, list := range own {
		slices.Sort(list)
	}
	return own
}

// semaClassNameSearch is the offset after which a declaration writes its name.
func semaClassNameSearch(source string, typ typesys.TypeSymbol) int {
	start := typ.Range.Start.Offset
	keyword := "class"
	if typ.Kind == apexast.DeclarationInterface {
		keyword = "interface"
	}
	if _, end, ok := semaIRNameSpan(source, start, keyword); ok {
		return end
	}
	return start
}

// hierarchyErrors are the errors of a class whose supertypes resolve but cannot
// be used. The compiler reports them at the class name and checks neither the
// fields nor the bodies of the class or its inner types.
func (p *absentTypePass) hierarchyErrors(typ typesys.TypeSymbol, unusable []diagnostic.Diagnostic) []string {
	if typ.Kind != apexast.DeclarationClass {
		return nil
	}
	const mustImplement = " must implement the method: "
	// A contract method that names an absent type is judged here, not by the
	// general check: with an unresolved return type it is not part of the
	// contract, and with an unresolved parameter type nothing implements it.
	var missing, judged []string
	abstract := slices.ContainsFunc(typ.Modifiers, func(m string) bool { return strings.EqualFold(m, "abstract") })
	for _, contract := range p.interfaces(typ) {
		for _, required := range contract.Members {
			if required.Kind != apexast.DeclarationMethod {
				continue
			}
			unresolved := p.absent(contract, required.Type) != ""
			if !unresolved && !slices.ContainsFunc(required.Parameters, func(param apexast.Parameter) bool { return p.absent(contract, param.Type) != "" }) {
				continue
			}
			signature := strings.TrimSpace(required.Type) + " " + contract.Name + "." + required.Name + "("
			judged = append(judged, strings.ToLower(mustImplement+signature))
			if unresolved || abstract || p.implements(typ, required) {
				continue
			}
			params := make([]string, len(required.Parameters))
			for i, param := range required.Parameters {
				params[i] = strings.TrimSpace(param.Type)
			}
			missing = append(missing, "Class "+typ.Name+mustImplement+signature+strings.Join(params, ", ")+")")
		}
	}
	for _, d := range unusable {
		if d.Range.Start.Offset != typ.Range.Start.Offset {
			continue
		}
		if lifecycleNonVirtualBase.MatchString(d.Message) {
			return []string{"Non-virtual and non-abstract type cannot be extended: " + resolveNestedTypeReference(p.model, typ.Name, typ.SuperClass)}
		}
		message := nativeText(d)
		if strings.HasPrefix(message, "Class ") && strings.Contains(message, mustImplement) &&
			!slices.ContainsFunc(judged, func(contract string) bool { return strings.Contains(strings.ToLower(message), contract) }) {
			missing = append(missing, message)
		}
	}
	return missing
}

func (p *absentTypePass) sourceType(owner, name string) (typesys.TypeSymbol, bool) {
	typ, ok := p.types[normalizeName(resolveNestedTypeReference(p.model, owner, name))]
	return typ, ok
}

// lineage is typ and its saved superclasses, and whether every superclass was
// followed. A chain that ends at an absent type is complete.
func (p *absentTypePass) lineage(typ typesys.TypeSymbol) ([]typesys.TypeSymbol, bool) {
	out := []typesys.TypeSymbol{typ}
	for len(out) < 64 {
		last := out[len(out)-1]
		if strings.TrimSpace(last.SuperClass) == "" || p.absent(last, last.SuperClass) != "" {
			return out, true
		}
		next, ok := p.sourceType(last.Name, last.SuperClass)
		if !ok {
			return out, false
		}
		out = append(out, next)
	}
	return out, false
}

func (p *absentTypePass) interfaces(typ typesys.TypeSymbol) []typesys.TypeSymbol {
	var out []typesys.TypeSymbol
	seen := make(map[string]bool)
	var visit func(typesys.TypeSymbol)
	visit = func(from typesys.TypeSymbol) {
		for _, name := range from.Interfaces {
			if contract, ok := p.sourceType(from.Name, name); ok && !seen[contract.Name] {
				seen[contract.Name] = true
				out = append(out, contract)
				visit(contract)
			}
		}
	}
	chain, _ := p.lineage(typ)
	for _, ancestor := range chain {
		visit(ancestor)
	}
	return out
}

func (p *absentTypePass) implements(typ typesys.TypeSymbol, required typesys.MemberSymbol) bool {
	chain, complete := p.lineage(typ)
	return !complete || slices.ContainsFunc(chain, func(ancestor typesys.TypeSymbol) bool {
		return slices.ContainsFunc(ancestor.Members, func(member typesys.MemberSymbol) bool {
			return member.Kind == apexast.DeclarationMethod && strings.EqualFold(member.Name, required.Name) &&
				slices.EqualFunc(member.Parameters, required.Parameters, func(have, want apexast.Parameter) bool { return sameWrittenType(have.Type, want.Type) })
		})
	})
}

// closedSource reports a saved class or interface whose members are all known,
// apart from those every Apex object has.
func (p *absentTypePass) closedSource(name string) bool {
	typ, ok := p.types[normalizeName(name)]
	if !ok || typ.Kind != apexast.DeclarationClass && typ.Kind != apexast.DeclarationInterface {
		return false
	}
	chain, complete := p.lineage(typ)
	return complete && !slices.ContainsFunc(chain, func(ancestor typesys.TypeSymbol) bool { return p.duplicated[normalizeName(ancestor.Name)] })
}

func apexObjectMethod(name string) bool {
	switch normalizeName(name) {
	case "tostring", "equals", "hashcode", "clone", "getclass":
		return true
	}
	return false
}

func (p *absentTypePass) rejectedHeader(typ typesys.TypeSymbol) bool {
	return p.absent(typ, typ.SuperClass) != "" ||
		slices.ContainsFunc(typ.Interfaces, func(name string) bool { return p.absent(typ, name) != "" })
}

// enclosedByRejectedHeader reports an inner type of a class whose supertype is
// absent or unusable: the compiler stops before the bodies of the whole class.
func (p *absentTypePass) enclosedByRejectedHeader(typ typesys.TypeSymbol) bool {
	if typ.NestingDepth == 0 {
		return false
	}
	name := normalizeName(typ.Name)
	for dot := strings.LastIndexByte(name, '.'); dot > 0; dot = strings.LastIndexByte(name[:dot], '.') {
		if outer, ok := p.types[name[:dot]]; ok && (p.rejectedHeader(outer) || len(p.hierarchy[name[:dot]]) > 0) {
			return true
		}
	}
	return false
}

func (p *absentTypePass) walk(typ typesys.TypeSymbol, member typesys.MemberSymbol, source, code string, bodyOffset int, view *semaTypeMemberView, failed []int) *absentTypeWalk {
	base := semaBodyBaseScope(typ, member, view)
	for _, param := range member.Parameters {
		base[normalizeName(param.Name)] = resolveNestedTypeReference(view, typ.Name, param.Type)
	}
	scope := newIRSemaScopeWithOrigins(base, semaMemberParameterNames(member))
	return &absentTypeWalk{pass: p, typ: typ, member: member, source: source, code: code, base: bodyOffset, model: view, scope: scope, failed: failed, keep: make(map[int]bool), names: make(map[string]bool)}
}

func (p *absentTypePass) fieldInitializer(typ typesys.TypeSymbol, member typesys.MemberSymbol, source, code string, view *semaTypeMemberView, failed []int) ([]diagnostic.Diagnostic, []absentSpan, bool) {
	start := member.Range.Start.Offset
	end := absentStatementEnd(code, start, false)
	if start < 0 || end > len(source) || start >= end {
		return nil, nil, false
	}
	text := source[start:end]
	equals := semaTopLevelByte(code[start:end], '=')
	if equals < 0 {
		return nil, nil, false
	}
	const prefix = "return "
	value := strings.TrimRight(strings.TrimRight(text[equals+1:], " \t\r\n"), ";,")
	program, err := vm.CompileAnonymous(prefix + value + ";")
	if err != nil || len(program.Instructions) != 1 || program.Instructions[0].Op != ir.OpReturn {
		return nil, nil, false
	}
	w := p.walk(typ, member, source, code, start+equals+1-len(prefix), view, failed)
	result := w.eval(program.Instructions[0].Expr, semaQueryStart(source, start+equals+1))
	w.assign(member.Type, result, start)
	w.flush(start, end)
	return w.rows, w.spans, w.met
}

// absentStatementEnd returns the end of the statement at start, or of its
// parenthesized header when header is set. code has its comments and strings
// blanked.
func absentStatementEnd(code string, start int, header bool) int {
	if start < 0 {
		return len(code)
	}
	depth := 0
	for i := start; i < len(code); i++ {
		switch code[i] {
		case '(', '[':
			depth++
		case '{':
			if header && depth == 0 {
				return i
			}
			depth++
		case ')', ']', '}':
			depth--
			if depth < 0 || header && depth == 0 && code[i] == ')' {
				return i
			}
		case ';':
			if depth == 0 {
				return i
			}
		}
	}
	return len(code)
}

// absentValue is the type of a checked expression. A bad value already has its
// error, and nothing that consumes it reports another.
type absentValue struct {
	typ  string
	bad  bool
	null bool
	// guess is set when typ is inferred, not read from a declaration that this
	// pass resolved from its own class.
	guess bool
}

type absentTypeWalk struct {
	pass   *absentTypePass
	typ    typesys.TypeSymbol
	member typesys.MemberSymbol
	source string
	code   string
	base   int
	model  *semaTypeMemberView
	scope  irSemaScope
	// failed are the sorted offsets of the errors other checks placed in the file.
	failed []int

	rows    []diagnostic.Diagnostic
	spans   []absentSpan
	keep    map[int]bool
	names   map[string]bool
	touched bool
	// met is set once the body used an absent type.
	met bool
}

func (w *absentTypeWalk) absent(typeText string) string {
	name := w.pass.absent(w.typ, typeText)
	if name != "" {
		w.names[strings.ToLower(name)] = true
		w.met = true
	}
	return name
}

func (w *absentTypeWalk) report(offset int, message string) absentValue {
	w.touched = true
	w.rows = append(w.rows, absentRow(w.typ.File, w.source, offset, message))
	return absentValue{bad: true}
}

// missing reports that the saved class owner does not have a member. When the
// class itself is only inferred, it may be the wrong one, so another check must
// have rejected the same place too; this pass then only words that error.
func (w *absentTypeWalk) missing(owner string, guess bool, start, at int, member string) bool {
	if !w.pass.closedSource(owner) {
		return false
	}
	if !guess {
		return true
	}
	i, _ := slices.BinarySearch(w.failed, min(start, at))
	return i < len(w.failed) && w.failed[i] <= at+len(member)
}

// written is value when the expression spells the type of its result.
func (w *absentTypeWalk) written(value absentValue, typeText string) absentValue {
	if resolved := resolveNestedTypeReference(w.model, w.typ.Name, typeText); !value.bad && w.pass.closedSource(resolved) {
		value.typ, value.guess = resolved, false
	}
	return value
}

// superClass is the superclass as the class itself resolves it.
func (w *absentTypeWalk) superClass() string {
	return resolveNestedTypeReference(w.model, w.typ.Name, w.typ.SuperClass)
}

// memberType is the type of a member of receiver. A platform class or an object
// never means a saved class by the same name, so such a type is unknown here.
func (w *absentTypeWalk) memberType(receiver, typeText string) string {
	if _, saved := w.pass.types[normalizeName(receiver)]; saved {
		return typeText
	}
	if w.pass.absent(w.typ, typeText) != "" {
		return "" // An object whose related object is absent may lack the relationship too.
	}
	for _, name := range extractTypeNames(typeText) {
		if _, saved := w.pass.types[normalizeName(name)]; saved &&
			!slices.ContainsFunc(extractTypeNames(receiver), func(have string) bool { return strings.EqualFold(have, name) }) {
			return ""
		}
	}
	return typeText
}

// flush ends one statement header: when an absent type took part in it, its
// rows replace the errors other checks placed there.
func (w *absentTypeWalk) flush(start, end int) {
	if w.touched {
		w.spans = append(w.spans, absentSpan{start: start, end: end, keep: w.keep, names: w.names})
		w.keep, w.names = make(map[int]bool), make(map[string]bool)
	} else {
		clear(w.keep)
		clear(w.names)
	}
	w.touched = false
}

func (w *absentTypeWalk) block(instructions []ir.Instruction) {
	for _, inst := range instructions {
		w.statement(inst)
	}
}

func (w *absentTypeWalk) scoped(instructions []ir.Instruction) {
	w.scope.push()
	w.block(instructions)
	w.scope.pop()
}

func (w *absentTypeWalk) declare(name, typeText string) bool {
	return w.scope.declare(name, resolveNestedTypeReference(w.model, w.typ.Name, typeText))
}

func (w *absentTypeWalk) statement(inst ir.Instruction) {
	start := w.base + inst.Pos
	headerEnd := func() int { return absentStatementEnd(w.code, start, true) }
	condition := func() {
		open := start
		if at := strings.IndexByte(w.code[start:], '('); at >= 0 {
			open = semaQueryStart(w.source, start+at+1)
		}
		value := w.eval(inst.Expr, open)
		if !value.bad && !value.null && w.absent(value.typ) != "" {
			w.report(w.start(inst.Expr, open), "Condition expression must be of type Boolean: "+w.display(value.typ))
		}
	}
	switch inst.Op {
	case ir.OpDeclare:
		end := absentStatementEnd(w.code, start, false)
		name := start
		if _, typeEnd, ok := nestedTypeTextAfter(w.code, start, end, inst.Type); ok {
			name = semaQueryStart(w.source, typeEnd)
		}
		if at, _, ok := semaIRNameSpan(w.code, name, inst.Name); ok {
			name = at
		}
		if w.pass.analyzer.declaresHiddenType(w.model, w.typ, &w.scope, inst) {
			w.flush(start, end)
			return
		}
		if ref := w.absent(inst.Type); ref != "" {
			// Only the declaration is reported, not its initializer.
			w.report(start, "Invalid type: "+ref)
		} else if inst.Expr.Kind != "" {
			hint := name
			if at := strings.IndexByte(w.code[name:end], '='); at >= 0 {
				hint = semaQueryStart(w.source, name+at+1)
			}
			w.assign(inst.Type, w.eval(inst.Expr, hint), name)
		}
		if !w.declare(inst.Name, inst.Type) && w.touched {
			w.report(name, "Duplicate variable: "+inst.Name)
		}
		w.flush(start, end)
	case ir.OpDeclGroup:
		before := len(w.rows)
		for i, declaration := range inst.Then {
			w.statement(declaration)
			if i == 0 && len(w.rows) > before && w.absent(declaration.Type) != "" {
				// The declarators share one type token.
				for _, rest := range inst.Then[1:] {
					w.declare(rest.Name, rest.Type)
				}
				break
			}
		}
	case ir.OpBlock:
		w.scoped(inst.Then)
	case ir.OpAssign:
		end := absentStatementEnd(w.code, start, false)
		target := w.path(inst.Name, start, false)
		if semaIncrementStatementSpelling(inst, start, w.source) {
			if !target.bad && w.absent(target.typ) != "" {
				form, at := "postfix", strings.Index(w.code[start:end], "++")
				if at < 0 {
					at = strings.Index(w.code[start:end], "--")
				}
				if at == 0 {
					form = "prefix"
				}
				w.report(start+max(at, 0), "Unary "+form+" increment/decrement can only be applied to numeric expressions: "+w.display(target.typ))
			}
		} else {
			hint := start
			if at := strings.IndexByte(w.code[start:end], '='); at >= 0 {
				hint = semaQueryStart(w.source, start+at+1)
				if at > 0 && strings.IndexByte("+-*/&|^<>", w.source[start+at-1]) >= 0 {
					// A compound assignment reads its target as the left operand.
					hint = start
				}
			}
			value := w.eval(inst.Expr, hint)
			if !target.bad {
				w.assign(target.typ, value, start)
			}
		}
		w.flush(start, end)
	case ir.OpReturn:
		end := absentStatementEnd(w.code, start, false)
		if inst.Expr.Kind != "" {
			value := w.eval(inst.Expr, semaQueryStart(w.source, start+len("return")))
			returns := strings.TrimSpace(w.member.Type)
			if !value.bad && !value.null && value.typ != "" && w.member.Kind != apexast.DeclarationConstructor &&
				(w.absent(value.typ) != "" || w.absent(returns) != "") && !sameWrittenType(value.typ, returns) {
				if returns == "" || strings.EqualFold(returns, "void") {
					w.report(start, "Void method must not return a value")
				} else {
					w.report(start, "Illegal conversion from "+w.display(value.typ)+" to "+w.display(returns))
				}
			}
		}
		w.flush(start, end)
	case ir.OpThrow:
		value := w.eval(inst.Expr, semaQueryStart(w.source, start+len("throw")))
		if !value.bad && w.absent(value.typ) != "" {
			w.report(start, "Throw expression must be of type exception: "+w.display(value.typ))
		}
		w.flush(start, absentStatementEnd(w.code, start, false))
	case ir.OpDML:
		message, operands := "DML requires SObject or SObject list type: ", []ir.Expr{inst.Expr}
		if strings.EqualFold(inst.Name, "merge") {
			message, operands = "Merge requires a concrete SObject type: ", inst.Expr.Args
		}
		for _, operand := range operands {
			value := w.eval(operand, start)
			if !value.bad && !value.null && w.absent(value.typ) != "" {
				w.report(start, message+w.display(value.typ))
				break
			}
		}
		w.flush(start, absentStatementEnd(w.code, start, false))
	case ir.OpExpr:
		w.eval(inst.Expr, start)
		w.flush(start, absentStatementEnd(w.code, start, false))
	case ir.OpRunAs:
		w.eval(inst.Expr, start)
		w.flush(start, headerEnd())
		w.scoped(inst.Then)
	case ir.OpIf:
		condition()
		w.flush(start, headerEnd())
		w.scoped(inst.Then)
		w.scoped(inst.Else)
	case ir.OpWhile:
		condition()
		w.flush(start, headerEnd())
		w.scoped(inst.Then)
	case ir.OpDoWhile:
		w.scoped(inst.Then)
		value := w.eval(inst.Expr, start)
		at := w.start(inst.Expr, start)
		if !value.bad && !value.null && w.absent(value.typ) != "" {
			w.report(at, "Condition expression must be of type Boolean: "+w.display(value.typ))
		}
		w.flush(at, absentStatementEnd(w.code, at, false))
	case ir.OpFor:
		w.scope.push()
		inits := inst.Inits
		if len(inits) == 0 && inst.Init != nil {
			inits = []ir.Instruction{*inst.Init}
		}
		w.block(inits)
		if inst.Expr.Kind != "" {
			at := w.start(inst.Expr, start)
			value := w.eval(inst.Expr, at)
			if !value.bad && !value.null && w.absent(value.typ) != "" {
				w.report(at, "Condition expression must be of type Boolean: "+w.display(value.typ))
			}
			w.flush(at, absentStatementEnd(w.code, at, false))
		}
		w.block(inst.Then)
		updates := inst.Updates
		if len(updates) == 0 && inst.Update != nil {
			updates = []ir.Instruction{*inst.Update}
		}
		w.block(updates)
		w.scope.pop()
	case ir.OpForEach:
		end := headerEnd()
		value := w.eval(inst.Expr, start)
		if ref := w.absent(inst.Type); ref != "" {
			at := start
			if from, _, ok := nestedTypeTextAfter(w.code, start, end, inst.Type); ok {
				at = from
			}
			w.report(at, "Invalid type: "+ref)
		} else if !value.bad && w.absent(value.typ) != "" {
			if element := absentElementType(value.typ); element != "" && !sameWrittenType(element, inst.Type) {
				w.report(start, "Invalid loop variable type expected "+w.display(element)+" was "+w.display(inst.Type))
			}
		}
		w.flush(start, end)
		w.scope.push()
		w.declare(inst.Name, inst.Type)
		w.block(inst.Then)
		w.scope.pop()
	case ir.OpTry:
		w.scoped(inst.Then)
		for _, clause := range catchClauses(inst) {
			w.scope.push()
			if clause.Name != "" && len(clause.Types) > 0 {
				if ref := w.absent(clause.Types[0]); ref != "" {
					// The compiler checks a catch type at the clause's block.
					at := w.base + clause.Pos
					block := absentStatementEnd(w.code, at, true)
					if open := strings.IndexByte(w.code[min(block, len(w.code)):], '{'); open >= 0 {
						block += open
					}
					w.report(block, "Invalid type: "+ref)
					w.flush(at, block)
				}
				w.declare(clause.Name, clause.Types[0])
			}
			w.block(clause.Body)
			w.scope.pop()
		}
		w.scoped(inst.Finally)
	case ir.OpSwitch:
		value := w.eval(inst.Expr, start)
		if !value.bad && !value.null && w.absent(value.typ) != "" {
			w.report(w.start(inst.Expr, start), w.display(value.typ)+" is not a valid switch expression type")
		}
		if strings.EqualFold(value.typ, "Object") {
			w.report(w.start(inst.Expr, start), "Object is not a valid switch expression type")
			w.flush(start, absentStatementEnd(w.code, start, false))
			return
		}
		w.flush(start, headerEnd())
		for _, switchCase := range inst.Cases {
			w.scope.push()
			for _, expr := range switchCase.Exprs {
				if caseType, name, ok := irSwitchTypeCase(expr); ok {
					w.declare(name, caseType)
				}
			}
			w.block(switchCase.Body)
			w.scope.pop()
		}
	}
}

func sameWrittenType(left, right string) bool {
	return strings.EqualFold(nestedStripSpace(normalizeArrayType(left)), nestedStripSpace(normalizeArrayType(right)))
}

// absentElementType is the element a list, set or map of an absent type holds.
func absentElementType(collection string) string {
	base, args := semaGenericBaseAndArgs(collection)
	if len(args) == 0 || !isCollectionType(base) {
		return ""
	}
	return strings.TrimSpace(args[len(args)-1])
}

// assign checks a value against its target. Either side being absent leaves
// only the identical type assignable, even to Object.
func (w *absentTypeWalk) assign(target string, value absentValue, offset int) {
	if value.bad || value.null || value.typ == "" || target == "" || sameWrittenType(target, value.typ) {
		return
	}
	if w.absent(target) == "" && w.absent(value.typ) == "" {
		// Between saved classes the declared supertypes decide.
		to := resolveNestedTypeReference(w.model, w.typ.Name, target)
		if !w.pass.closedSource(to) || !w.pass.closedSource(value.typ) || semaAssignableToType(to, value.typ, w.model) {
			return
		}
		clear(w.keep)
	}
	w.report(offset, "Illegal assignment from "+w.display(value.typ)+" to "+w.display(target))
}

// start is the offset of an expression's first token, or hint when no node
// records one.
func (w *absentTypeWalk) start(expr ir.Expr, hint int) int {
	switch {
	case expr.StartPos > 0:
		return w.base + int(expr.StartPos)
	case expr.InstanceofOperandPos > 0:
		return w.base + expr.InstanceofOperandPos
	case expr.Kind == ir.ExprUnary:
		return hint
	case expr.NamePos > 0:
		return w.base + int(expr.NamePos)
	case expr.Left != nil:
		return w.start(*expr.Left, hint)
	case expr.Kind == ir.ExprCall && (expr.Callee == "__ternary" || expr.Callee == "__coalesce") && len(expr.Args) > 0:
		return w.start(expr.Args[0], hint)
	case expr.Kind == ir.ExprCall && expr.Pos > 0 && !strings.Contains(expr.Callee, "."):
		return w.base + expr.Pos
	}
	return hint
}

// delegate leaves an expression to the ordinary checks and keeps their errors.
func (w *absentTypeWalk) delegate(expr ir.Expr, hint int) absentValue {
	w.keep[w.start(expr, hint)] = true
	if expr.Pos > 0 {
		w.keep[w.base+expr.Pos] = true
	}
	if expr.FieldPos > 0 {
		w.keep[w.base+expr.FieldPos] = true
	}
	typ := w.pass.analyzer.inferIRExprType(expr, w.scope, w.model, w.typ.Name)
	if ref := w.absent(typ); ref != "" && expr.Kind == ir.ExprSOQL {
		if strings.Contains(ref, ".") {
			return absentValue{bad: true}
		}
		at := w.start(expr, hint)
		for i := at; i < len(w.code) && w.code[i] != ';'; i++ {
			if w.code[i] == '[' && strings.HasPrefix(strings.ToLower(w.source[semaQueryStart(w.source, i+1):]), "select") {
				at = i
				break
			}
		}
		return w.report(at, "Invalid type: Schema."+ref)
	}
	return absentValue{typ: typ, guess: true}
}

// path checks a dotted read, write or receiver. The error names the whole
// receiver, or the read path without its last member.
func (w *absentTypeWalk) path(name string, start int, receiver bool) absentValue {
	if target, ok := cutSuffixFold(name, ".class"); ok && receiver {
		if ref := w.absentLiteral(target); ref != "" {
			return w.report(start, "Invalid type: "+ref)
		}
		return absentValue{}
	}
	segments := strings.Split(name, ".")
	var current string
	if strings.EqualFold(segments[0], "this") || strings.EqualFold(segments[0], "super") {
		if len(segments) == 1 {
			return absentValue{typ: w.typ.Name}
		}
		root := w.typ.Name
		if strings.EqualFold(segments[0], "super") {
			root = w.superClass()
		}
		field, ok := semaResolveFieldPath(w.model, root, segments[1])
		if !ok {
			return absentValue{}
		}
		current, segments = field.member.Type, segments[1:]
		if at, _, found := semaIRNameSpan(w.code, start, "."+segments[0]); found {
			start = at
		}
	} else if typ, ok := w.scope.lookup(segments[0]); ok {
		current = typ
	} else {
		return w.staticPath(segments, start, receiver)
	}
	return w.follow(segments, 0, current, start, receiver)
}

// absentLiteral is the absent name of a class literal. A literal that starts
// with a known type is that type's, whatever follows (class_literal_prefix).
func (w *absentTypeWalk) absentLiteral(target string) string {
	// System.Database.DeleteFilter.class and System.Database.DmlAsyncCallback.class
	// compile (delete_filter/org.tsv).
	if _, system := absentDatabaseTypeName(target); system || semaFlowInterviewLiteral(target) {
		return ""
	}
	if prefix, static := semaClassLiteralPrefix(w.model, w.typ.Name, target); prefix != "" || static {
		return ""
	}
	return w.absent(target)
}

func (w *absentTypeWalk) follow(segments []string, at int, current string, start int, receiver bool) absentValue {
	last := len(segments) - 1
	for {
		if w.absent(current) != "" {
			w.touched = true
			if receiver {
				return w.report(start, "Variable does not exist: "+strings.Join(segments, "."))
			}
			if at < last {
				return w.report(start, "Variable does not exist: "+strings.Join(segments[:last], "."))
			}
		}
		if at == last {
			return absentValue{typ: current, guess: at > 0}
		}
		field, ok := semaResolveFieldPath(w.model, current, segments[at+1])
		if !ok {
			if _, end, found := semaIRNameSpan(w.code, start, strings.Join(segments[:at+2], ".")); found && w.missing(current, at > 0, start, end, "") {
				return w.report(end-len(segments[at+1]), "Variable does not exist: "+segments[at+1])
			}
			return absentValue{}
		}
		if current = w.memberType(current, field.member.Type); current == "" {
			return absentValue{}
		}
		at++
	}
}

func (w *absentTypeWalk) staticPath(segments []string, start int, receiver bool) absentValue {
	if d, missing := w.pass.analyzer.missingStaticMember(w.typ, strings.Join(segments, "."), receiver, w.scope, w.model, start, w.source); missing {
		return w.report(d.Range.Start.Offset, d.NativeMessage)
	}
	last := len(segments) - 1
	for i := last; i >= 1; i-- {
		owner := strings.Join(segments[:i], ".")
		resolved := resolveNestedTypeReference(w.model, w.typ.Name, owner)
		if members, ok := w.model.lookupName(resolved); ok && !members.platform && !members.sobject {
			if field, ok := semaResolveFieldPathFor(w.model, resolved, segments[i], semaBehindType); ok {
				return w.follow(segments, i, field.member.Type, start, receiver)
			}
			return absentValue{}
		}
	}
	// A static use of a name that is absent as a type is an unknown variable.
	read := segments[:last]
	if receiver {
		read = segments
	}
	for i := len(read); i >= 1; i-- {
		if w.absentQualifier(read[:i]) {
			w.met = true
			return w.report(start, "Variable does not exist: "+strings.Join(read, "."))
		}
	}
	return absentValue{}
}

// absentQualifier reports a static qualifier that is absent as a type. A dotted
// path that is no type may still be a platform member (Schema.Account.fields),
// so it needs more than failing to resolve.
func (w *absentTypeWalk) absentQualifier(segments []string) bool {
	name := strings.Join(segments, ".")
	key := normalizeName(name)
	if w.pass.objects[key] {
		return true
	}
	if len(segments) > 1 && !w.pass.namespaces[normalizeName(segments[0])] && !w.pass.rejected[key] {
		return w.pass.analyzer.standardObjectAbsentFromDeclaredShape(w.model, w.typ.Name, name) &&
			(w.pass.proven == nil || w.pass.proven[key])
	}
	// A class can name the absent object Approval as a type while Approval
	// before a dot is still the platform's class.
	if len(segments) == 1 && semaPlatformClassOrNamespace(w.model, name) {
		return false
	}
	return (len(segments) > 1 || w.pass.rejected[key] || strings.Contains(name, "__")) && w.pass.absentName(w.typ, name)
}

func (w *absentTypeWalk) eval(expr ir.Expr, hint int) absentValue {
	start := w.start(expr, hint)
	switch expr.Kind {
	case ir.ExprLiteral:
		if strings.EqualFold(expr.Value, "null") {
			return absentValue{null: true}
		}
		return absentValue{typ: w.pass.analyzer.inferIRExprType(expr, w.scope, w.model, w.typ.Name)}
	case ir.ExprVariable:
		if target, ok := cutSuffixFold(expr.Name, ".class"); ok {
			if typ, scoped := w.scope.lookup(target); scoped && w.absent(typ) != "" {
				return w.report(start, "Invalid type: "+target)
			}
			if ref := w.absentLiteral(target); ref != "" {
				return w.report(start, "Invalid type: "+ref)
			}
			return w.delegate(expr, hint)
		}
		value := w.path(expr.Name, start, false)
		if value.typ == "" && !value.bad {
			value = w.delegate(expr, hint)
			if strings.Contains(expr.Name, ".") {
				value.typ = w.memberType("", value.typ)
			}
		}
		return value
	case ir.ExprUnary:
		if expr.Left == nil {
			return w.delegate(expr, hint)
		}
		operand := w.eval(*expr.Left, hint)
		if operand.bad {
			return operand
		}
		if w.absent(operand.typ) != "" {
			at := w.start(*expr.Left, hint) - 1
			for at > 0 && !strings.HasPrefix(w.code[at:], expr.Operator) {
				at--
			}
			if expr.Operator == "!" {
				return w.report(at, "! operator can only be applied to boolean expressions")
			}
			return w.report(at, "Unary negation must use a numeric argument")
		}
		return w.delegate(expr, hint)
	case ir.ExprBinary:
		return w.binary(expr, start, hint)
	case ir.ExprCall:
		return w.call(expr, start, hint)
	}
	return w.delegate(expr, hint)
}

func cutSuffixFold(text, suffix string) (string, bool) {
	if len(text) <= len(suffix) || !strings.EqualFold(text[len(text)-len(suffix):], suffix) {
		return text, false
	}
	return text[:len(text)-len(suffix)], true
}

func (w *absentTypeWalk) binary(expr ir.Expr, start, hint int) absentValue {
	if expr.Left == nil || expr.Right == nil {
		return w.delegate(expr, hint)
	}
	left := w.eval(*expr.Left, hint)
	if strings.EqualFold(expr.Operator, "instanceof") {
		if left.bad {
			return left
		}
		tested := expr.Right.Name
		if ref := w.absent(tested); ref != "" {
			return w.report(start, "Invalid type: "+ref)
		}
		if w.absent(left.typ) != "" {
			return w.report(start, "Operation instanceof is always false since an instance of "+w.display(left.typ)+" is never an instance of "+w.display(tested))
		}
		return w.delegate(expr, hint)
	}
	right := w.eval(*expr.Right, hint)
	if left.bad || right.bad {
		return absentValue{bad: true}
	}
	if w.absent(left.typ) == "" && w.absent(right.typ) == "" {
		return w.delegate(expr, hint)
	}
	switch expr.Operator {
	case "==", "!=", "===", "!==":
		if !left.null && !right.null && left.typ != "" && right.typ != "" && !sameWrittenType(left.typ, right.typ) {
			return w.report(start, "Comparison arguments must be compatible types: "+w.display(left.typ)+", "+w.display(right.typ))
		}
		return absentValue{typ: "Boolean"}
	case "+":
		if strings.EqualFold(left.typ, "String") || strings.EqualFold(right.typ, "String") {
			return absentValue{typ: "String"}
		}
	}
	return absentValue{bad: true}
}

func (w *absentTypeWalk) args(args []ir.Expr, hint int) ([]absentValue, bool) {
	values, bad := make([]absentValue, len(args)), false
	for i, arg := range args {
		values[i] = w.eval(arg, hint)
		bad = bad || values[i].bad
	}
	return values, bad
}

func (w *absentTypeWalk) call(expr ir.Expr, start, hint int) absentValue {
	at := hint
	if expr.Pos > 0 {
		at = w.base + expr.Pos
	}
	callee := expr.Callee
	if typeText, ok := strings.CutPrefix(callee, "new:"); ok {
		return w.construct(expr, typeText, at, hint)
	}
	if typeText, ok := strings.CutPrefix(callee, "newlit:"); ok {
		return w.collectionLiteral(expr, typeText, at, hint)
	}
	if typeText, ok := strings.CutPrefix(callee, "__newArray:"); ok {
		if ref := w.absent(typeText); ref != "" {
			return w.report(at, "Invalid type: "+ref)
		}
		w.args(expr.Args, hint)
		return w.delegate(expr, hint)
	}
	if typeText, ok := strings.CutPrefix(callee, "__cast:"); ok && len(expr.Args) == 1 {
		operand := w.eval(expr.Args[0], start)
		if operand.bad {
			return operand
		}
		if ref := w.absent(typeText); ref != "" {
			return w.report(start, "Invalid type: "+ref)
		}
		if w.absent(operand.typ) != "" {
			return w.report(start, "Incompatible types since an instance of "+w.display(operand.typ)+" is never an instance of "+w.display(typeText))
		}
		return w.written(w.delegate(expr, hint), typeText)
	}
	switch callee {
	case "__ternary":
		if len(expr.Args) != 3 {
			return w.delegate(expr, hint)
		}
		w.eval(expr.Args[0], hint)
		then, other := w.eval(expr.Args[1], hint), w.eval(expr.Args[2], hint)
		if then.bad || other.bad {
			return absentValue{bad: true}
		}
		if w.absent(then.typ) == "" && w.absent(other.typ) == "" {
			return w.delegate(expr, hint)
		}
		if then.null {
			return other
		}
		if !other.null && !sameWrittenType(then.typ, other.typ) {
			return w.report(start, "Incompatible types in ternary operator: "+w.display(other.typ)+", "+w.display(then.typ))
		}
		return then
	case "__coalesce":
		values, bad := w.args(expr.Args, hint)
		if bad {
			return absentValue{bad: true}
		}
		for _, value := range values {
			if w.absent(value.typ) != "" {
				return value
			}
		}
		return w.delegate(expr, hint)
	}
	if expr.Left == nil && (strings.HasPrefix(callee, "__") || strings.EqualFold(callee, "super") || strings.EqualFold(callee, "this")) {
		if _, bad := w.args(expr.Args, hint); bad {
			return absentValue{bad: true}
		}
		return w.delegate(expr, hint)
	}
	if expr.Left != nil {
		return w.resultMember(expr, start, at, hint)
	}

	receiver, method, qualified := splitSemaMethodPath(callee)
	if !qualified {
		method = callee
	}
	owner, implicit := w.typ.Name, true
	rejected, guess := false, false
	if qualified && receiver != "" {
		implicit = false
		value := absentValue{typ: owner}
		if !strings.EqualFold(receiver, "this") && !strings.EqualFold(receiver, "super") {
			value = w.path(receiver, start, true)
			if members, _, known := semaLookupTypeMembers(w.model, receiver); known && members.platform {
				// Test.isRunningTest() is the platform's where a variable is named Test.
				value.guess = true
			}
		} else if strings.EqualFold(receiver, "super") {
			value.typ = w.superClass()
		}
		rejected, guess, owner = value.bad, value.guess, value.typ
		if owner == "" && !rejected {
			owner = resolveNestedTypeReference(w.model, w.typ.Name, receiver)
			if w.pass.absent(w.typ, owner) != "" {
				// Neither a variable nor a type: the ordinary checks report it.
				w.args(expr.Args, hint)
				w.delegate(expr, hint)
				w.keep[start] = true
				return absentValue{bad: true}
			}
		}
	}
	return w.invoke(expr, owner, method, implicit, rejected, guess, at, hint)
}

// resultMember checks a use of an expression's result. Unlike a named variable, the
// unresolved result is itself the receiver, so the member is what is missing.
func (w *absentTypeWalk) resultMember(expr ir.Expr, start, at, hint int) absentValue {
	left := w.eval(*expr.Left, hint)
	rows := len(w.rows)
	defer func() {
		// The replaced error of this member may sit at the expression's start.
		if len(w.rows) > rows {
			delete(w.keep, start)
		}
	}()
	fieldAt := at
	if expr.FieldPos > 0 {
		fieldAt = w.base + expr.FieldPos
	}
	name, kind := expr.Callee, ""
	for _, prefix := range []string{"__field:", "__safe_field:", "__assignField:", "__safe_call:"} {
		if rest, ok := strings.CutPrefix(expr.Callee, prefix); ok {
			name, kind = rest, prefix
			break
		}
	}
	leftAbsent := !left.bad && w.absent(left.typ) != ""
	switch {
	case expr.Operator == "[]" || expr.Operator == "[]=":
		values, bad := w.args(expr.Args, hint)
		if left.bad || bad {
			return absentValue{bad: true}
		}
		if !leftAbsent {
			return w.delegate(expr, hint)
		}
		element := absentElementType(left.typ)
		if element == "" {
			return absentValue{bad: true}
		}
		if expr.Operator == "[]=" && len(values) == 2 {
			w.assign(element, values[1], start)
		}
		return absentValue{typ: element}
	case kind == "__field:" || kind == "__safe_field:" || kind == "__assignField:":
		values, bad := w.args(expr.Args, hint)
		if left.bad {
			return left
		}
		if leftAbsent {
			return w.report(fieldAt, "Variable does not exist: "+name)
		}
		if bad {
			return absentValue{bad: true}
		}
		if field, ok := semaResolveFieldPath(w.model, left.typ, name); ok && left.typ != "" {
			if kind == "__assignField:" && len(values) == 1 {
				w.assign(field.member.Type, values[0], fieldAt)
			}
			if w.absent(field.member.Type) != "" {
				w.touched = true
				return absentValue{typ: field.member.Type}
			}
		}
		if !strings.EqualFold(name, "class") && !w.knownField(left.typ, name) && w.missing(left.typ, left.guess, start, fieldAt, name) {
			return w.report(fieldAt, "Variable does not exist: "+name)
		}
		value := w.delegate(expr, hint)
		value.typ = w.memberType(left.typ, value.typ)
		return value
	}
	if leftAbsent && expr.Left.Kind == ir.ExprVariable && kind != "__safe_call:" {
		w.report(start, "Variable does not exist: "+expr.Left.Name)
		left.bad = true
	}
	if left.typ == "" && !left.bad {
		if _, bad := w.args(expr.Args, hint); bad {
			return absentValue{bad: true}
		}
		return w.delegate(expr, hint)
	}
	return w.invoke(expr, left.typ, name, false, left.bad, left.guess, at, hint)
}

// invoke checks a call. A method whose return type is absent does not exist,
// and a parameter of an absent type accepts only null or the same type.
func (w *absentTypeWalk) invoke(expr ir.Expr, owner, method string, implicit, rejected, guess bool, at, hint int) absentValue {
	values, bad := w.args(expr.Args, hint)
	if rejected || bad {
		return absentValue{bad: true}
	}
	var candidates []resolvedMember
	if implicit {
		candidates = resolveImplicitMemberMethods(w.model, owner, method)
	} else {
		candidates = resolveMemberMethods(w.model, owner, method)
	}
	involved := w.absent(owner) != "" || slices.ContainsFunc(values, func(v absentValue) bool { return w.absent(v.typ) != "" })
	matches := candidates[:0:0]
	unresolvedParameter := false
	for _, candidate := range candidates {
		declaring := w.declaring(candidate.owner)
		absentReturn := w.pass.absent(declaring, candidate.member.Type) != ""
		involved = involved || absentReturn
		absentParameter := slices.ContainsFunc(candidate.member.Parameters, func(p apexast.Parameter) bool { return w.pass.absent(declaring, p.Type) != "" })
		involved = involved || absentParameter
		if !absentReturn && w.accepts(declaring, candidate.member.Parameters, values) {
			matches = append(matches, candidate)
			unresolvedParameter = unresolvedParameter || absentParameter
		}
	}
	if !involved {
		// A nested class name also reaches the statics of its enclosing classes.
		if len(candidates) != 0 || apexObjectMethod(method) || len(resolveImplicitMemberMethods(w.model, owner, method)) != 0 ||
			!w.missing(owner, guess, w.start(expr, hint), at, method) {
			value := w.delegate(expr, hint)
			value.typ = w.memberType(owner, value.typ)
			return value
		}
	}
	w.touched, w.met = true, w.met || involved
	if len(matches) == 0 {
		return w.report(at, "Method does not exist or incorrect signature: void "+method+"("+w.displayArgs(values)+") from the type "+w.displayOwner(owner))
	}
	if len(matches) > 1 && unresolvedParameter && !slices.ContainsFunc(values, func(v absentValue) bool { return !v.null }) {
		return w.report(at, "Ambiguous method signature: void "+method+"("+w.displayArgs(values)+")")
	}
	return absentValue{typ: resolveNestedTypeReference(w.model, matches[0].owner, matches[0].member.Type), guess: true}
}

func (w *absentTypeWalk) knownField(owner, name string) bool {
	_, ok := semaResolveFieldPath(w.model, owner, name)
	return ok
}

func (w *absentTypeWalk) declaring(owner string) typesys.TypeSymbol {
	typ := w.typ
	typ.Name = owner
	return typ
}

func (w *absentTypeWalk) accepts(declaring typesys.TypeSymbol, params []apexast.Parameter, values []absentValue) bool {
	if len(params) != len(values) {
		return false
	}
	for i, param := range params {
		value := values[i]
		if value.null {
			continue
		}
		if w.pass.absent(declaring, param.Type) != "" || w.absent(value.typ) != "" {
			if !sameWrittenType(param.Type, value.typ) {
				return false
			}
			continue
		}
		if value.typ != "" && !semaAssignableToType(resolveNestedTypeReference(w.model, declaring.Name, param.Type), value.typ, w.model) {
			return false
		}
	}
	return true
}

func (w *absentTypeWalk) construct(expr ir.Expr, typeText string, at, hint int) absentValue {
	if ref := w.absent(typeText); ref != "" {
		return w.report(at, "Invalid type: "+ref)
	}
	values, bad := w.args(expr.Args, hint)
	for _, arg := range expr.NamedArgs {
		bad = w.eval(arg.Expr, hint).bad || bad
	}
	if bad {
		return absentValue{bad: true}
	}
	resolved := resolveNestedTypeReference(w.model, w.typ.Name, typeText)
	members, known := w.model.lookupName(resolved)
	involved := slices.ContainsFunc(values, func(v absentValue) bool { return w.absent(v.typ) != "" })
	if known && !members.platform {
		declaring, accepted := w.declaring(resolved), false
		for _, constructor := range members.constructors {
			involved = involved || slices.ContainsFunc(constructor.Parameters, func(p apexast.Parameter) bool { return w.pass.absent(declaring, p.Type) != "" })
			accepted = accepted || w.accepts(declaring, constructor.Parameters, values)
		}
		if accepted {
			w.touched, w.met = w.touched || involved, w.met || involved
			return absentValue{typ: resolved}
		}
	}
	if !involved {
		value := w.delegate(expr, hint)
		return w.written(value, typeText)
	}
	return w.report(at, "Constructor not defined: ["+w.displayOwner(resolved)+"].<Constructor>("+w.displayArgs(values)+")")
}

func (w *absentTypeWalk) collectionLiteral(expr ir.Expr, typeText string, at, hint int) absentValue {
	ref := w.absent(typeText)
	if ref != "" {
		w.report(at, "Invalid type: "+ref)
	}
	_, elements := semaGenericBaseAndArgs(typeText)
	bad := ref != ""
	for _, arg := range expr.Args {
		if arg.Callee == "__mapEntry" && len(arg.Args) == 2 {
			for i, side := range []string{"key", "value"} {
				value := w.eval(arg.Args[i], hint)
				if bad = bad || value.bad; !bad && len(elements) == 2 && w.absent(value.typ) != "" {
					w.report(w.start(arg.Args[i], hint), "Invalid "+side+" type "+w.display(value.typ)+" for "+w.display(elements[i]))
					bad = true
				}
			}
			continue
		}
		value := w.eval(arg, hint)
		if bad = bad || value.bad; !bad && len(elements) == 1 && w.absent(value.typ) != "" {
			w.report(at, "Initial expression is of incorrect type, expected: "+w.display(elements[0])+" but was: "+w.display(value.typ))
			bad = true
		}
	}
	if bad {
		return absentValue{bad: true}
	}
	return w.delegate(expr, hint)
}

func (w *absentTypeWalk) displayArgs(values []absentValue) string {
	shown := make([]string, len(values))
	for i, value := range values {
		shown[i] = "NULL"
		if !value.null {
			shown[i] = w.display(value.typ)
		}
	}
	return strings.Join(shown, ", ")
}

func (w *absentTypeWalk) display(typeText string) string {
	if w.absent(typeText) != "" {
		return strings.TrimSpace(typeText)
	}
	return w.displayOwner(typeText)
}

// displayOwner spells a type as the compiler's messages do: a platform class
// carries its System namespace, while primitives, collections, System and
// Database stay bare.
func (w *absentTypeWalk) displayOwner(typeText string) string {
	typeText = resolveNestedTypeReference(w.model, w.typ.Name, strings.TrimSpace(typeText))
	members, _, known := semaLookupTypeMembers(w.model, typeText)
	if !known || !members.platform || members.sobject || strings.ContainsAny(typeText, ".<") {
		return typeText
	}
	switch normalizeName(typeText) {
	case "system", "database", "eventbus", "object", "sobject", "string", "id", "integer", "long", "double", "decimal", "boolean",
		"date", "datetime", "time", "blob", "list", "set", "map", "void":
		return typeText
	}
	if _, ok := semaPlatformAlias("System." + typeText); ok {
		return "System." + typeText
	}
	if qualified, ok := w.model.state.platform.lookup(normalizeName("System." + typeText)); ok && qualified.platform {
		return "System." + typeText
	}
	return typeText
}
