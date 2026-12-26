package sema

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// A deployment that names a type the org does not have keeps compiling. The
// missing type stays an unresolved nominal type: equal only to itself, with no
// members, and unrelated to SObject or Object. Every use of it is a separate
// problem, and those problems replace the ones the partial-project analysis
// reports for the same statements.
//
// NATIVE deployed_missing_types internal/apextest/testdata/conformance/deployed_missing_types/deploy.tsv deploy 50.0, 62.0, 68.0

var (
	missingTypeMessage        = regexp.MustCompile(`^Invalid type: ([A-Za-z_][\w.]*)$`)
	missingTypeUnknownMessage = regexp.MustCompile(`unknown type "([A-Za-z_][\w.]*)"`)
	missingTypeObjectName     = regexp.MustCompile(`(?i)__(?:c|e|x|b|mdt|kav|share|history|feed|changeevent)$`)
	missingTypeQueryObject    = regexp.MustCompile(`references unknown SObject "([A-Za-z_]\w*)"`)
	missingTypeSOSLReturning  = regexp.MustCompile(`(?is)\bRETURNING\b(.*)$`)
	missingTypeBindColumn     = regexp.MustCompile(`(?i)([A-Za-z_][\w.]*)\s*(?:=|!=|<>|<=|>=|<|>|\bNOT\s+IN\b|\bIN\b|\bLIKE\b|\bINCLUDES\b|\bEXCLUDES\b)\s*$`)
)

// AnalyzeDeployment analyzes a project as the target org compiles it. A
// project that names no missing type gets the plain analysis. plain is the
// analysis other routes use; the two must not share a cache entry when they can
// differ: HasMissingType reports true for plain, or the index is closed.
func AnalyzeDeployment(index typesys.Index, opts AnalyzeOptions) (deployed, plain Result) {
	a := NewAnalyzer()
	plain = a.AnalyzeWithOptions(index, opts)
	if !opts.Diagnostics || a.typeMemberState == nil {
		return plain, plain
	}
	seeds := missingTypeSeeds(plain.Diagnostics)
	if len(seeds) == 0 && !index.CustomSchemaClosed {
		return plain, plain
	}
	declared := plain
	if len(seeds) != 0 {
		declared = NewAnalyzer().AnalyzeWithOptions(withDeclaredMissingTypes(index, plain.Diagnostics), opts)
	}
	deployed = plain
	pass := &missingTypePass{
		a: a, index: prepareProjectIndex(index, a.sources), model: a.typeMemberState.view(), seeds: seeds,
		declared: declared.Diagnostics,
		prior:    make(map[string][]diagnostic.Diagnostic), bodies: make(map[string][]missingTypeBody),
	}
	deployed.Diagnostics = pass.runRecovered(slices.Clone(plain.Diagnostics))
	deployed.Summary.Diagnostics = len(deployed.Diagnostics)
	return deployed, plain
}

// withDeclaredMissingTypes returns the index with an empty declaration of each
// missing type, about which nothing else is known.
func withDeclaredMissingTypes(index typesys.Index, diagnostics []diagnostic.Diagnostic) typesys.Index {
	index.Types, index.Objects = slices.Clip(index.Types), slices.Clip(index.Objects)
	declared := make(map[string]bool)
	for _, d := range diagnostics {
		name := missingTypeNamed(d)
		if key := normalizeName(name); d.Severity != diagnostic.Error || name == "" || strings.Contains(name, ".") || declared[key] {
			continue
		} else {
			declared[key] = true
		}
		if missingTypeObjectName.MatchString(name) {
			index.Objects = append(index.Objects, schema.Object{Name: name, FieldsComplete: true, CompleteSnapshot: true})
			continue
		}
		index.Types = append(index.Types, typesys.TypeSymbol{
			Kind: apexast.DeclarationClass, Name: name, LocalName: name, Artifact: true, Modifiers: []string{"public"},
			Namespace: index.Project.Namespace, EffectiveAPIVersion: index.Project.SourceAPIVersion,
		})
	}
	return index
}

// HasMissingType reports whether a plain analysis found a type the org does
// not have, so that AnalyzeDeployment gives a different result.
func HasMissingType(diagnostics []diagnostic.Diagnostic) bool {
	return len(missingTypeSeeds(diagnostics)) > 0
}

// missingTypeSeeds collects the names the analysis itself found no type for.
func missingTypeSeeds(diagnostics []diagnostic.Diagnostic) map[string]bool {
	seeds := make(map[string]bool)
	for _, d := range diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		name := missingTypeNamed(d)
		if variable, ok := strings.CutPrefix(d.NativeMessage, "Variable does not exist: "); ok {
			if absent, _ := absentDatabaseTypeName(variable); absent {
				name = variable
			}
		}
		if absent, _ := absentDatabaseTypeName(name); absent || name != "" && !strings.Contains(name, ".") {
			seeds[normalizeName(name)] = true
		}
	}
	return seeds
}

func missingTypeNamed(d diagnostic.Diagnostic) string {
	for _, text := range []string{d.NativeMessage, d.Message} {
		match := missingTypeMessage.FindStringSubmatch(text)
		if match == nil {
			match = missingTypeUnknownMessage.FindStringSubmatch(text)
		}
		if match != nil {
			return missingTypeUnqualified(match[1])
		}
	}
	return ""
}

func missingTypeUnqualified(name string) string {
	if len(name) > len("Schema.") && strings.EqualFold(name[:len("Schema.")], "Schema.") {
		return name[len("Schema."):]
	}
	return name
}

type missingTypePass struct {
	a     *Analyzer
	index typesys.Index
	model *semaTypeMemberView
	seeds map[string]bool
	// first answers for a name that has no seed, as absentTypeDiagnostics does.
	first *absentTypePass
	known map[string]bool
	prior map[string][]diagnostic.Diagnostic
	// declared holds the problems the project has when every missing type is
	// declared. They decide which ordinary problems a statement keeps.
	declared []diagnostic.Diagnostic
	// problems holds the errors of prior and declared. The analysis leaves out
	// some of a class that names a missing type; declared has them.
	problems map[string][]diagnostic.Diagnostic
	bodies   map[string][]missingTypeBody
	// Classes whose header names a missing type, by symbol index.
	failedHeaders map[int]bool
	// The classes of failedHeaders that fail by their own header.
	ownHeaders map[int]bool
	// The spans of all their headers.
	headers map[int][2]int
	fields  map[string][][2]int
	// Declarations of those classes whose own problems stay.
	heads map[string][][2]int
	// Source the org does not analyze, and queries reported here.
	dropped map[string][][2]int
	// Source the pass could not read. The ordinary problems stay there.
	unread map[string][][2]int
	// names collects the missing names of the statement or declaration the pass
	// reads.
	names *missingTypeNames
	out   []diagnostic.Diagnostic
}

// missingTypeNames tells which missing names a statement or declaration uses:
// objects of a package that is not installed, or others.
type missingTypeNames struct {
	ofPackage, other bool
}

// missingTypeBody records which statements of a body the pass reports.
type missingTypeBody struct {
	start, end int
	statements []missingTypeStatement
}

type missingTypeStatement struct {
	pos     int
	touched bool
	names   *missingTypeNames
}

// runRecovered keeps the ordinary problems when the pass fails, and reports
// the failure like the analysis does.
func (p *missingTypePass) runRecovered(existing []diagnostic.Diagnostic) (out []diagnostic.Diagnostic) {
	ordinary := slices.Clone(existing)
	defer func() {
		if recovered := recover(); recovered != nil {
			out = append(ordinary, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA000", Message: fmt.Sprintf("internal sema panic: %v", recovered)})
		}
	}()
	return p.run(existing)
}

func (p *missingTypePass) run(existing []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	p.known = make(map[string]bool)
	p.failedHeaders = make(map[int]bool)
	p.headers = make(map[int][2]int)
	p.fields = make(map[string][][2]int)
	p.heads = make(map[string][][2]int)
	p.dropped = make(map[string][][2]int)
	p.unread = make(map[string][][2]int)
	p.names = &missingTypeNames{}
	for _, d := range existing {
		if d.Range != nil && d.Severity == diagnostic.Error {
			p.prior[d.File] = append(p.prior[d.File], d)
		}
	}
	p.problems = make(map[string][]diagnostic.Diagnostic)
	for _, d := range slices.Concat(existing, p.declared) {
		if d.Range != nil && d.Severity == diagnostic.Error {
			p.problems[d.File] = append(p.problems[d.File], d)
		}
	}
	duplicates := semaDuplicateTypeKeys(p.index)
	view := func(typ typesys.TypeSymbol) *semaTypeMemberView {
		if duplicates[semaTypeSymbolKey(typ)] > 1 || semaSourceUnitHasDuplicate(p.model, typ) {
			return semaModelWithCurrentType(p.model, typ)
		}
		return p.model
	}
	constructability := buildConstructability(p.index)
	eachType := func(check func(at int, typ typesys.TypeSymbol, source string)) {
		for i, typ := range p.index.Types {
			if skipProjectDiagnosticType(typ) {
				continue
			}
			if source, ok := p.a.sources.normalizedForType(typ); ok {
				check(i, typ, source)
			}
		}
	}
	eachType(func(at int, typ typesys.TypeSymbol, source string) { p.checkHeader(at, typ, source, view(typ)) })
	p.failNestedTypes()
	eachType(func(at int, typ typesys.TypeSymbol, source string) {
		p.checkDeclarations(at, typ, source, view(typ), constructability)
	})
	for _, item := range buildSemaMethodBodyWorkItems(p.index, p.a.sources) {
		typ, member, ok := resolveSemaMethodBodyWorkItem(p.index, item)
		if !ok || p.failedHeaders[item.typeIndex] || item.accessorIndex >= 0 && p.missingIn(typ.Name, typ.Members[item.memberIndex].Type, p.model) != "" {
			continue
		}
		p.checkBody(typ, member, item.body, item.bodyOffset, item.source, view(typ), constructability)
	}
	failedTriggers := make(map[string]bool)
	for _, item := range buildSemaTriggerBodyWorkItems(p.index, p.a.sources) {
		trigger := p.index.Triggers[item.triggerIndex]
		if p.rejectedObject(trigger.ObjectName, p.model) {
			failedTriggers[trigger.File] = true
			p.out = append(p.out, missingTypeDiagnostic(trigger.File, item.source, trigger.Range.Start.Offset+len("trigger "), "Invalid type: Schema."+missingTypeUnqualified(trigger.ObjectName)))
			continue
		}
		units, _ := semaTriggerUnits(trigger, item.body, item.bodyOffset, item.source, p.model)
		for _, unit := range units {
			p.checkBody(unit.typ, unit.member, unit.body, unit.bodyOffset, item.source, unit.model, constructability)
		}
	}
	p.keepCodes(existing)
	kept := slices.DeleteFunc(existing, func(d diagnostic.Diagnostic) bool {
		return d.Severity == diagnostic.Error && (d.Range != nil && failedTriggers[d.File] || p.replaces(d))
	})
	if indexHasSourceBackedDependency(p.index) {
		p.out = downgradeSourceDependencySemanticDiagnostics(p.index, p.out, p.a, p.model)
	}
	var ordinary []diagnostic.Diagnostic
	for _, d := range p.declared {
		if d.Severity != diagnostic.Error || d.Range == nil || failedTriggers[d.File] {
			continue
		}
		if span, touched := p.touched(d); touched && !missingTypeQueryProblem(d) && p.stands(d, span) {
			ordinary = append(ordinary, d)
			continue
		} else if !touched {
			if owner := p.enclosingType(d); owner < 0 || !p.failedHeaders[owner] || !p.ofDeclaration(d) || strings.HasPrefix(d.NativeMessage, missingTypeNonVirtual) {
				continue
			}
		} else if !strings.HasPrefix(d.NativeMessage, "Duplicate field: ") {
			continue
		}
		// A field of a missing type repeats a name (TQf, TXf).
		if at := semaDiagnosticAt(d); !slices.ContainsFunc(slices.Concat(kept, p.out, ordinary), func(o diagnostic.Diagnostic) bool { return semaDiagnosticAt(o) == at }) {
			ordinary = append(ordinary, d)
		}
	}
	return savedTriggerDiagnostics(p.index, p.a.settleRunAsArguments(p.index, slices.Concat(kept, p.out, ordinary)))
}

// keepCodes gives a missing type the code of the ordinary problem it replaces
// on the same line.
func (p *missingTypePass) keepCodes(existing []diagnostic.Diagnostic) {
	type use struct {
		file, name string
		line       int
	}
	at := func(d diagnostic.Diagnostic) (use, bool) {
		name := missingTypeNamed(d)
		if name == "" || d.Range == nil || d.Severity != diagnostic.Error {
			return use{}, false
		}
		return use{d.File, normalizeName(name), d.Range.Start.Line}, true
	}
	codes := make(map[use]string)
	for _, d := range existing {
		if key, ok := at(d); ok && codes[key] == "" {
			codes[key] = d.Code
		}
	}
	// A property reports its type twice, and only fields that share one
	// written type have that repeat removed later.
	type report struct {
		file, name string
		offset     int
	}
	repeated := make(map[report]bool)
	for i, d := range p.out {
		if key, ok := at(d); ok && codes[key] != "" {
			once := report{d.File, key.name, d.Range.Start.Offset}
			if !repeated[once] {
				p.out[i].Code = codes[key]
			}
			repeated[once] = true
		}
	}
}

// replaces reports whether the pass owns the problems at the diagnostic.
func (p *missingTypePass) replaces(d diagnostic.Diagnostic) bool {
	if d.Range != nil && slices.ContainsFunc(p.unread[d.File], func(span [2]int) bool {
		return d.Range.Start.Offset >= span[0] && d.Range.Start.Offset < span[1]
	}) {
		return false
	}
	if name := missingTypeNamed(d); name != "" && (p.seeds[normalizeName(name)] || p.ofAbsentPackageClass(name)) {
		owner := p.enclosingType(d)
		ownerName := ""
		if owner >= 0 {
			ownerName = p.index.Types[owner].Name
		}
		if p.rejected(ownerName, name, p.model) {
			return true
		}
	}
	if d.Range == nil {
		return false
	}
	if match := missingTypeQueryObject.FindStringSubmatch(d.Message); match != nil && p.rejectedObject(match[1], p.model) {
		return true
	}
	at := d.Range.Start.Offset
	if owner := p.enclosingType(d); owner >= 0 && p.failedHeaders[owner] {
		return !p.ofDeclaration(d)
	}
	if slices.ContainsFunc(p.dropped[d.File], func(span [2]int) bool { return at >= span[0] && at < span[1] }) {
		return true
	}
	_, touched := p.touched(d)
	return touched && !missingTypeQueryProblem(d)
}

// touched returns the span of the statement or field that holds the
// diagnostic when it mentions a missing type.
func (p *missingTypePass) touched(d diagnostic.Diagnostic) ([2]int, bool) {
	at := d.Range.Start.Offset
	inside := func(span [2]int) bool { return at >= span[0] && at < span[1] }
	if slices.ContainsFunc(p.unread[d.File], inside) || slices.ContainsFunc(p.dropped[d.File], inside) {
		return [2]int{}, false
	}
	if owner := p.enclosingType(d); owner >= 0 && p.failedHeaders[owner] {
		return [2]int{}, false
	}
	if i := slices.IndexFunc(p.fields[d.File], inside); i >= 0 {
		return p.fields[d.File][i], true
	}
	for _, body := range p.bodies[d.File] {
		if at < body.start || at >= body.end {
			continue
		}
		i := sort.Search(len(body.statements), func(i int) bool { return body.statements[i].pos > at })
		if i == 0 || !body.statements[i-1].touched {
			return [2]int{}, false
		}
		span := [2]int{body.statements[i-1].pos, body.end}
		if i < len(body.statements) {
			span[1] = body.statements[i].pos
		}
		return span, true
	}
	return [2]int{}, false
}

// stands reports whether an ordinary problem stays in a statement or field the
// pass read: the pass found no problem there, and this one names no missing
// type, so it does not come from one.
func (p *missingTypePass) stands(d diagnostic.Diagnostic, span [2]int) bool {
	if slices.ContainsFunc(p.out, func(out diagnostic.Diagnostic) bool {
		return out.File == d.File && out.Range != nil && out.Range.Start.Offset >= span[0] && out.Range.Start.Offset < span[1]
	}) {
		return false
	}
	if p.ofAbsentPackageClass(missingTypeNamed(d)) {
		return false
	}
	names := strings.FieldsFunc(d.Message+" "+d.NativeMessage, func(r rune) bool { return r > 127 || !isSemaIdentifierChar(byte(r)) })
	return !slices.ContainsFunc(names, func(name string) bool { return p.seeds[normalizeName(name)] })
}

// missingTypeQueryProblem reports a problem of a query itself. It stays,
// unless the query names a missing object or binds a rejected expression.
func missingTypeQueryProblem(d diagnostic.Diagnostic) bool {
	return strings.HasPrefix(d.Code, "GLADESEMA_QUERY") || strings.HasPrefix(d.Code, "GLADESEMA_SOSL") || strings.HasPrefix(d.NativeMessage, "\n") || strings.HasPrefix(d.NativeMessage, "sObject type '")
}

func (p *missingTypePass) enclosingType(d diagnostic.Diagnostic) int {
	owner, depth := -1, -1
	if d.Range == nil {
		return owner
	}
	at := d.Range.Start.Offset
	for i, typ := range p.index.Types {
		if typ.File == d.File && typ.NestingDepth > depth && at >= typ.Range.Start.Offset && at < typ.Range.End.Offset {
			owner, depth = i, typ.NestingDepth
		}
	}
	return owner
}

// rejected reports whether a type spelling, read inside owner, names a type
// the org does not have. A missing custom object also has no share, history,
// feed or change event type.
func (p *missingTypePass) rejected(owner, name string, model *semaTypeMemberView) bool {
	if !p.rejects(owner, name, model) {
		return false
	}
	if p.ofAbsentPackage(strings.TrimSpace(name)) {
		p.names.ofPackage = true
	} else {
		p.names.other = true
	}
	return true
}

// unseeded reports a name the declaration check rejects as an unknown type.
func (p *missingTypePass) unseeded(typ typesys.TypeSymbol, name string, model *semaTypeMemberView) bool {
	if p.first == nil {
		p.first = &absentTypePass{analyzer: p.a.namedApexSourceAnalyzer(), index: p.index, namespaces: p.a.absentNamespaces, types: make(map[string]typesys.TypeSymbol)}
		for _, typ := range p.index.Types {
			p.first.types[normalizeName(typ.Name)] = typ
		}
	}
	p.first.model = paginationDeclarationView(model, &p.index, typ)
	return semaNamedApexSourceType(typ) && p.first.absentName(typ, name)
}

// ofAbsentPackage reports a class or object of a package absentTypeDiagnostics
// found not to be installed. That analysis does not read the Schema. spelling.
func (p *missingTypePass) ofAbsentPackage(name string) bool {
	if p.ofAbsentPackageClass(name) {
		return true
	}
	namespace, object, qualified := strings.Cut(normalizeName(name), "__")
	return qualified && strings.Contains(object, "__") && p.a.absentNamespaces[namespace]
}

func (p *missingTypePass) ofAbsentPackageClass(name string) bool {
	namespace, _, qualified := strings.Cut(normalizeName(name), ".")
	return qualified && p.a.absentNamespaces[namespace]
}

// yields reports whether the ordinary problems of a span stay and the pass
// reports nothing there. absentTypeDiagnostics reads the uses of a class or
// object of a package that is not installed. It reads no trigger.
func (p *missingTypePass) yields(typ typesys.TypeSymbol, names *missingTypeNames, span [2]int) bool {
	return names.ofPackage && !names.other && (*absentTypePass)(nil).covers(typ) && p.hasPrior(typ.File, span)
}

func (p *missingTypePass) hasPrior(file string, span [2]int) bool {
	return slices.ContainsFunc(p.prior[file], func(d diagnostic.Diagnostic) bool {
		return d.Range.Start.Offset >= span[0] && d.Range.Start.Offset < span[1]
	})
}

func (p *missingTypePass) rejects(owner, name string, model *semaTypeMemberView) bool {
	spelling := strings.TrimSpace(name)
	name = missingTypeUnqualified(spelling)
	if absent, _ := absentDatabaseTypeName(name); absent {
		return absentDatabaseType(model, owner, name)
	}
	if root, _, qualified := strings.Cut(name, "."); qualified {
		if p.ofAbsentPackageClass(spelling) {
			// A type of the class can have the name of the package.
			_, _, known := semaLookupTypeMembers(model, resolveNestedTypeReference(model, owner, root))
			return !known
		}
		return !p.platformClass(root) && p.rejected(owner, strings.TrimSuffix(spelling, name)+root, model)
	}
	if p.a.standardObjectAbsentFromDeclaredShape(model, owner, spelling) {
		return true
	}
	base := normalizeName(name)
	missing := func(name string) bool {
		return p.seeds[name] || p.index.CustomSchemaClosed && semaCustomObjectName(name)
	}
	if !missing(base) {
		derived := false
		for _, suffix := range []string{"__share", "__history", "__feed", "__changeevent"} {
			if object, ok := strings.CutSuffix(base, suffix); ok && missing(object+"__c") {
				base, derived = object+"__c", true
				break
			}
		}
		if !derived {
			return false
		}
	}
	key := normalizeName(owner) + "|" + base
	if rejected, ok := p.known[key]; ok {
		return rejected
	}
	resolved := resolveNestedTypeReference(model, owner, base)
	members, _, found := semaLookupTypeMembers(model, resolved)
	rejected := !found
	if found && members.sobject {
		rejected = members.partialSObject && !semaSObjectIdentityEstablished(p.a, base, model)
		for _, typ := range p.index.Types {
			if !rejected && strings.EqualFold(typ.Name, owner) {
				rejected = savedStandardObjectTypeUnavailable(typ, resolved, model)
				break
			}
		}
	}
	p.known[key] = rejected
	return rejected
}

// rejectedObject reports whether the org does not have an object that is named
// where only an object can be: a query, a trigger, or after Schema. A class of
// the same name does not matter there.
func (p *missingTypePass) rejectedObject(name string, model *semaTypeMemberView) bool {
	return p.rejected("", "Schema."+missingTypeUnqualified(strings.TrimSpace(name)), model)
}

// platformClass reports a name that a platform class or namespace shares with a
// standard object, such as Approval or Site. Before a dot it is the class,
// also in an org that does not have the object.
func (p *missingTypePass) platformClass(name string) bool {
	return semaPlatformClassOrNamespace(p.model, name)
}

func semaPlatformClassOrNamespace(model *semaTypeMemberView, name string) bool {
	members, known := model.lookupName("System." + name)
	return known && !members.sobject || typesys.IsStandardPlatformNamespace(name)
}

// semaCustomObjectName reports a name only an object the org declares can have.
func semaCustomObjectName(name string) bool {
	return slices.ContainsFunc([]string{"__c", "__mdt", "__e", "__b", "__x", "__kav"}, func(suffix string) bool {
		return semaHasAPISuffixFold(name, suffix)
	})
}

// missingIn returns the first missing name a type spelling contains, as
// spelled.
func (p *missingTypePass) missingIn(owner, spelling string, model *semaTypeMemberView) string {
	if spelling == "" {
		return ""
	}
	if names := p.missingNames(owner, spelling, model); len(names) != 0 {
		return names[0]
	}
	return ""
}

// missingNames returns every missing name a written type holds. The org has an
// error for each, also for one written twice (d2-pkgrule).
func (p *missingTypePass) missingNames(owner, spelling string, model *semaTypeMemberView) (names []string) {
	for _, name := range extractTypeNames(spelling) {
		if p.rejected(owner, name, model) {
			names = append(names, name)
		}
	}
	if len(names) > 1 {
		p.names.other = true // absentTypeDiagnostics reports one name of a type
	}
	return names
}

func missingTypeDiagnostic(file, source string, offset int, message string) diagnostic.Diagnostic {
	end := offset
	for end < len(source) && isSemaIdentifierChar(source[end]) {
		end++
	}
	d := diagnostic.Diagnostic{
		Severity: diagnostic.Error, Code: "GLADESEMA006", Message: message, NativeMessage: message,
		File: file, Range: semaRange(source, offset, max(end, offset+1)), HasNativeTokenRange: true,
	}
	d.NativePosition = savedCommentPosition(source, d.Range.Start)
	return d
}

func missingTypeSkipSpace(masked string, at int) int {
	for at < len(masked) && strings.IndexByte(" \t\r\n\f", masked[at]) >= 0 {
		at++
	}
	return at
}

// declarationSource returns the type's source without comments and strings, and
// the places of its declarations. The ordinary problems stay in a type without.
func (p *missingTypePass) declarationSource(typ typesys.TypeSymbol, source string) (string, *semaDeclarationPositions, bool) {
	facts, ok := p.a.sources.factsForType(typ)
	if ok {
		if positions, ok := p.a.sources.declarationPositionsForType(typ); ok {
			return maskSemaBindingText(source, facts.codeSpans()), positions, true
		}
	}
	p.leaveUnread(typ.File, typ.Range.Start.Offset, typ.Range.End.Offset)
	return "", nil, false
}

// checkHeader reports the missing types a class header names. A class with such
// a header, or a batch class whose execute takes a list of a missing type, is
// not compiled further: only the types of its methods and properties are read.
func (p *missingTypePass) checkHeader(at int, typ typesys.TypeSymbol, source string, model *semaTypeMemberView) {
	missing := func(spelling string) string { return p.missingIn(typ.Name, spelling, model) }
	masked, positions, ok := p.declarationSource(typ, source)
	if !ok {
		return
	}
	if missing(typ.SuperClass) != "" || missing(strings.Join(typ.Interfaces, ",")) != "" {
		p.failedHeaders[at] = true
		if missing(typ.SuperClass) == "" && slices.ContainsFunc(p.problems[typ.File], func(d diagnostic.Diagnostic) bool {
			match := missingTypeWrongKind.FindStringSubmatch(d.Message)
			return d.Range.Start.Offset == typ.Range.Start.Offset &&
				(strings.HasPrefix(d.NativeMessage, missingTypeNotException) || typ.Kind == apexast.DeclarationClass && match != nil && match[1] == "extends")
		}) {
			return // No interface is resolved (VIfException, Wa7).
		}
		parts := missingTypeHeaderParts(masked, typ.Range.Start.Offset)
		if missing(typ.SuperClass) != "" && len(parts) > 1 {
			parts = parts[:1] // Interfaces are resolved only under a resolved superclass.
		}
		for _, part := range parts {
			for _, name := range p.missingNames(typ.Name, masked[part[0]:part[1]], model) {
				p.out = append(p.out, missingTypeDiagnostic(typ.File, source, part[0], "Invalid type: "+name))
			}
		}
		return
	}
	if i := strings.IndexByte(masked[typ.Range.Start.Offset:], '{'); i >= 0 {
		header := [2]int{typ.Range.Start.Offset, typ.Range.Start.Offset + i}
		if slices.ContainsFunc(p.prior[typ.File], func(d diagnostic.Diagnostic) bool {
			return d.Range.Start.Offset >= header[0] && d.Range.Start.Offset < header[1] && strings.HasPrefix(d.NativeMessage, missingTypeNonVirtual)
		}) {
			// Such a class is not compiled either (absent_type_uses, DykU).
			p.failedHeaders[at] = true
			return
		}
	}
	for _, iface := range typ.Interfaces {
		base, args := semaGenericBaseAndArgs(iface)
		if len(args) != 1 || !strings.EqualFold(base, "Database.Batchable") {
			continue
		}
		scopes, matched := 0, false
		for _, member := range typ.Members {
			if member.Kind == apexast.DeclarationMethod && strings.EqualFold(member.Name, "execute") && len(member.Parameters) == 2 {
				if missing(member.Parameters[1].Type) != "" {
					scopes++
				} else {
					matched = true
				}
			}
		}
		if hasModifier(typ.Modifiers, "abstract") { // Yb1; no contract, but VBb is not compiled.
			if scopes > 0 && hasModifier(typ.Modifiers, "virtual") {
				p.failedHeaders[at] = true
			}
			return
		}
		if scopes > 0 && !matched {
			p.failedHeaders[at] = true
			p.out = append(p.out, missingTypeDiagnostic(typ.File, source, positions.nameRange("class_declaration", typ.LocalName, typ.Range).Start.Offset,
				semaBatchableContractNativeMessage(typ.Name, args[0], "execute")))
			return
		}
	}
}

// checkUncompiledDeclaration keeps the problems of a declaration in a class that
// is not compiled: the org still adds the member to the class. A member of a
// missing type is not added, so it duplicates nothing (Pz08, DyxxU), and a method
// of a missing return type has only the problems of its written modifiers
// (d2-pkgrest Z?a).
func (p *missingTypePass) checkUncompiledDeclaration(typ typesys.TypeSymbol, member typesys.MemberSymbol, masked, source string, start, end int, model *semaTypeMemberView) {
	name := missingTypeDeclaredName(masked, start, end, member.Name, "")
	if member.Kind == apexast.DeclarationMethod {
		name = missingTypeDeclaredName(masked, start, end, member.Name, "(")
	}
	head := end // An annotation before the name may hold "=".
	if i := strings.IndexAny(masked[name:end], "{=;"); i >= 0 {
		head = name + i
	}
	if member.Kind != apexast.DeclarationMethod {
		p.heads[typ.File] = append(p.heads[typ.File], [2]int{start, head})
		head = start // Only the annotations are left (UQc).
	}
	for _, annotation := range member.Annotations {
		start = min(start, annotation.Range.Start.Offset)
	}
	unresolved := slices.ContainsFunc(member.Parameters, func(param apexast.Parameter) bool { return p.missingIn(typ.Name, param.Type, model) != "" })
	unadded := member.Kind == apexast.DeclarationMethod && p.missingIn(typ.Name, member.Type, model) != ""
	problems := p.prior[typ.File]
	if unresolved {
		problems = p.problems[typ.File] // Only the declared types tell equal parameters (VUi).
	}
	prior := len(p.prior[typ.File])
	for i, d := range problems {
		if i >= prior && !strings.HasPrefix(d.NativeMessage, "Method already defined: ") {
			continue
		}
		at := d.Range.Start.Offset
		if at < start || at >= head {
			continue
		}
		if member.Kind != apexast.DeclarationMethod && !slices.ContainsFunc(member.Annotations, func(annotation apexast.Annotation) bool {
			return at >= annotation.Range.Start.Offset && at < annotation.Range.End.Offset
		}) {
			continue // The fields of one declaration share its annotations (Z?l).
		}
		message := cmp.Or(d.NativeMessage, d.Message)
		if unadded && !strings.HasPrefix(message, "Declarations can only have one scope") && !strings.HasPrefix(message, "Duplicate modifier: ") {
			continue
		}
		if strings.HasPrefix(message, "Method already defined: ") {
			if repeated, added := p.repeats(typ, member, model); !added && (repeated || unresolved) {
				continue
			}
		}
		messages, where := []string{message}, name
		if member.Kind == apexast.DeclarationMethod {
			if native, ok := missingTypeMethodProblems(typ, member, message); ok {
				messages = native
			}
			if match := missingTypeAnnotationProperty.FindStringSubmatch(message); match != nil {
				messages, where = []string{"No such property, " + match[2] + ", defined on this annotation: " + match[1]}, at // Z?f
			}
		}
		for _, message := range messages {
			if missingTypeNotCompiled(message) || unresolved && strings.HasPrefix(message, "Future methods do") {
				continue
			}
			row := missingTypeDiagnostic(typ.File, source, where, message)
			row.Code = d.Code
			if !slices.ContainsFunc(p.out, func(out diagnostic.Diagnostic) bool {
				return out.File == row.File && out.Message == message && out.Range.Start.Offset == where
			}) {
				p.out = append(p.out, row)
			}
		}
	}
}

var missingTypeAnnotationProperty = regexp.MustCompile(`^annotation @(\w+) does not support property "([^"]*)"$`)

// missingTypeMethodProblems returns the org's rows for a problem of a method that
// the analysis words as one rule: the org has a row for each part that is broken
// (d2-pkgrest Z?c to Z?m).
func missingTypeMethodProblems(typ typesys.TypeSymbol, member typesys.MemberSymbol, message string) (native []string, ok bool) {
	add := func(broken bool, text string) {
		if broken {
			native = append(native, text)
		}
	}
	starts := func(prefix string) bool { return strings.HasPrefix(message, prefix) }
	static, returned := hasModifier(member.Modifiers, "static"), strings.TrimSpace(member.Type)
	switch {
	case starts("virtual methods cannot be static"):
		add(true, "static methods cannot be virtual")
	case starts("IsTest methods must be static no-argument"):
		add(len(member.Parameters) != 0, "Test methods must have no arguments")
		add(!static, "IsTest methods must be declared as static")
	case starts("Defining type for IsTest methods must be declared as IsTest"):
		add(true, message)
		add(!static, "IsTest methods must be declared as static") // UUk
	case starts("TestSetup methods must be static void"), starts("invalid annotation usage: TestSetup methods must be static void"):
		if !hasAnnotation(typ.Annotations, "IsTest") {
			return []string{"Defining type for TestSetup methods must be declared as IsTest"}, true
		}
		add(len(member.Parameters) != 0, "Test methods must have no arguments")
		add(!static, "TestSetup methods must be declared as static")
		add(!strings.EqualFold(returned, "void"), "Test setup method must return void")
	case starts("future methods must be static"), starts("invalid annotation usage: future methods must be static"),
		starts("Future methods must be declared as static"):
		add(!static, "Future methods must be declared as static")
		add(!strings.EqualFold(returned, "void"), "Future methods do not support return type of "+returned)
		for _, param := range member.Parameters {
			add(!futureParametersAllowed([]apexast.Parameter{param}), "Future methods do not support parameter type of "+strings.TrimSpace(param.Type))
		}
	case starts(`annotation @Future property "callout" requires a Boolean literal`):
	case starts("webservice methods require "):
		add(!hasModifier(typ.Modifiers, "global"), "Defining type for webService methods must be declared as global")
		add(!static, "webService methods must be declared as static")
		add(!validSOAPType(returned), "webService methods do not support return type of "+returned)
	case starts("webservice parameters cannot use "):
		for _, param := range member.Parameters {
			add(!validSOAPType(param.Type), "webService methods do not support parameter type of "+strings.TrimSpace(param.Type))
		}
	default:
		for _, annotation := range member.Annotations {
			verb := restVerb(annotation.Name)
			if verb == "" {
				continue
			}
			verb = "Http" + strings.ToUpper(verb[:1]) + verb[1:] + " methods "
			// A global method of a class that is not global has that problem only.
			resource := !hasAnnotation(typ.Annotations, "RestResource") && (hasModifier(typ.Modifiers, "global") || !hasModifier(member.Modifiers, "global"))
			switch {
			case starts("invalid annotation usage: HTTP method annotations require a RestResource class"):
				ok = true
				add(resource, "Defining type for "+verb+"must be declared as RestResource")
			case message == verb+"must be declared as global":
				ok = true
				add(true, message)
				add(!static, verb+"must be declared as static") // UUk
				add(resource, "Defining type for "+verb+"must be declared as RestResource")
			case starts(strings.TrimSuffix(verb, " methods ") + " requires a global static method"):
				ok = true
				add(!static, verb+"must be declared as static")
				add(!hasModifier(member.Modifiers, "global"), verb+"must be declared as global")
				add(strings.HasSuffix(message, "no parameters") && len(member.Parameters) != 0, verb+"do not support parameters")
			}
		}
		return native, ok
	}
	return native, true
}

// repeats reports an earlier method with the same parameters that the org has:
// one of a missing return type is not added to the class. The names of missing
// types are compared as written (WUf).
func (p *missingTypePass) repeats(typ typesys.TypeSymbol, member typesys.MemberSymbol, model *semaTypeMemberView) (repeated, added bool) {
	for _, other := range typ.Members {
		if other.Range.Start.Offset < member.Range.Start.Offset && other.Kind == member.Kind && strings.EqualFold(other.Name, member.Name) &&
			slices.EqualFunc(other.Parameters, member.Parameters, func(x, y apexast.Parameter) bool {
				return missingTypeList(x.Type) == missingTypeList(y.Type) || missingTypeEqual(x.Type, y.Type) && p.missingIn(typ.Name, x.Type, model) == ""
			}) {
			repeated = true
			added = added || p.missingIn(typ.Name, other.Type, model) == ""
		}
	}
	return repeated, added
}

func missingTypeList(spelling string) string {
	if element, ok := strings.CutSuffix(spelling, "[]"); ok {
		return "List<" + element + ">" // Yk2
	}
	return spelling
}

type semaDiagnosticPlace struct {
	file, message string
	line, column  int
}

func semaDiagnosticAt(d diagnostic.Diagnostic) semaDiagnosticPlace {
	place := semaDiagnosticPlace{file: d.File, message: cmp.Or(d.NativeMessage, d.Message)}
	if d.Range != nil {
		place.line, place.column = d.Range.Start.Line, d.Range.Start.Column
	}
	return place
}

// ofDeclaration reports a declaration problem that a class that is not compiled keeps.
func (p *missingTypePass) ofDeclaration(d diagnostic.Diagnostic) bool {
	at := d.Range.Start.Offset
	inside := func(span [2]int) bool { return at >= span[0] && at < span[1] }
	message := cmp.Or(d.NativeMessage, d.Message)
	if missingTypeNotCompiled(message) {
		return false
	}
	if owner := p.enclosingType(d); owner >= 0 && inside(p.headers[owner]) {
		native, _ := missingTypeHeaderProblem(p.index.Types[owner], message)
		return native == "" && p.keepsHeaderProblem(owner, message) // checkUncompiledHeader has the others.
	}
	return slices.ContainsFunc(p.heads[d.File], inside)
}

// keepsHeaderProblem reports whether the org has a problem of the header of a
// class that is not compiled. A class inside such a class keeps all of them; the
// class whose own header fails has only those that take no resolved header
// (d2-pkghdr V*, d2-pkginner W*).
func (p *missingTypePass) keepsHeaderProblem(at int, message string) bool {
	starts := func(prefixes ...string) bool {
		return slices.ContainsFunc(prefixes, func(prefix string) bool { return strings.HasPrefix(message, prefix) })
	}
	typ := p.index.Types[at]
	ofHeader := func(prefix string) bool {
		return slices.ContainsFunc(p.prior[typ.File], func(d diagnostic.Diagnostic) bool {
			return strings.HasPrefix(d.NativeMessage, prefix) && p.enclosingType(d) == at && d.Range.Start.Offset < p.headers[at][1]
		})
	}
	if starts(missingTypeNonVirtual) && ofHeader(missingTypeNotException) ||
		starts("No default constructor available in super type: ") && ofHeader(missingTypeNonVirtual) || // WUg
		starts("RestResource requires a top-level global class") && (typ.NestingDepth != 0 || !hasModifier(typ.Modifiers, "global")) {
		return false // The org has the other problem only (VVfException, WUb, WUa).
	}
	if starts("Identifier name is reserved: ", "unknown Apex annotation ") {
		return false // d2-pkgmix2 Px11, Yj4
	}
	if !p.ownHeaders[at] {
		return true
	}
	missing := func(spelling string) bool { return p.missingIn(typ.Name, spelling, p.model) != "" }
	if starts("abstract are by default virtual") { // VQb, VVb; a batch class keeps it (VBb).
		return !missing(typ.SuperClass) && !missing(strings.Join(typ.Interfaces, ",")) && !ofHeader(missingTypeNonVirtual)
	}
	if starts("classes are by default final", "RestResource requires ", "Rest Resource url ", // VQa, VQd, VIj, d2-pkgabs Yi*
		"withSharing classes cannot be withoutSharing", "RestResource classes must be declared as global", // VQl, VQj
		"IsTest can only be used on a top level type") { // VQd
		return false
	}
	if starts("Only top-level classes can implement ") { // d2-pkgrule Qd
		return !missing(strings.Join(typ.Interfaces, ","))
	}
	if missing(typ.SuperClass) && starts(missingTypeNotException, missingTypeNonVirtual) {
		return false // VQfException, d2-pkgrule PdTop
	}
	if missingTypeContract(message) && !strings.Contains(message, "abstract method: ") && slices.ContainsFunc(p.index.Types, func(o typesys.TypeSymbol) bool {
		return strings.EqualFold(o.Name, typ.SuperClass) && hasModifier(o.Modifiers, "abstract")
	}) {
		return false // The org has only the abstract methods of the superclass (Yh2).
	}
	ofInterface := starts("Interface already implemented: ") || missingTypeContract(message)
	if match := missingTypeWrongKind.FindStringSubmatch(message); match != nil {
		if missing(match[2]) {
			return false // The pass reports the missing type (VIa).
		}
		ofInterface = match[1] == "implements"
	}
	// Interfaces are resolved only under a superclass (Wa2, Wa5, Wa8), and one
	// of a missing type has no contract (PhTop, DygU).
	return !ofInterface || !missing(typ.SuperClass) && !ofHeader(missingTypeNonVirtual) &&
		!(missingTypeContract(message) && slices.ContainsFunc(typ.Interfaces, func(name string) bool {
			base, args := semaGenericBaseAndArgs(name)
			return missing(strings.Join(args, ",")) && (strings.Contains(message, base+"<") || strings.Contains(message, " "+missingTypeUnqualified(base)+"."))
		}))
}

// missingTypeContractMessage returns the org's words for a method that a class
// must implement: every type in full, with its arguments (d2-pkgabs Ye*, Yg*).
func missingTypeContractMessage(typ typesys.TypeSymbol, message string) string {
	if rest, ok := strings.CutPrefix(message, "Class "+typ.LocalName+" "); ok {
		message = "Class " + typ.Name + " " + rest
	}
	message = strings.Replace(message, " InboundEmailHandler.", " Messaging.InboundEmailHandler.", 1)
	message = strings.Replace(message, " Comparable.", " System.Comparable.", 1)
	for _, name := range typ.Interfaces {
		base, args := semaGenericBaseAndArgs(name)
		short := missingTypeUnqualified(base)
		if len(args) != 1 || !strings.Contains(message, " "+short+".") {
			continue
		}
		message = strings.Replace(message, " "+short+".", " System."+short+"<"+args[0]+">.", 1)
		message = strings.Replace(message, " Iterator<", " System.Iterator<", 1)
		message = strings.Replace(message, "(Object, Object)", "("+args[0]+", "+args[0]+")", 1) // Comparator
	}
	return message
}

func missingTypeContract(message string) bool {
	return strings.HasPrefix(message, "Class ") && strings.Contains(message, " must implement the ")
}

var missingTypeWrongKind = regexp.MustCompile(`^(?:class|interface) "[^"]*" cannot use (implements|extends) "([^"]*)"$`)

const missingTypeAbstractMethod = " must implement the abstract method: "

const missingTypeNotException = "Exception class must extend another Exception class: "

// missingTypeHeaderProblem returns the org's words for a header problem that the
// analysis words or places differently, and the annotation property or supertype
// it is at.
func missingTypeHeaderProblem(typ typesys.TypeSymbol, message string) (native, at string) {
	const once = "Only one method per type can be defined with: "
	if message == "a class can declare only one InvocableMethod" {
		return once + "InvocableMethod", "" // VUg
	}
	if message == "an IsTest class can declare only one TestSetup method" {
		return once + "TestSetup", "" // VUn
	}
	if verb, ok := strings.CutPrefix(message, "RestResource declares more than one "); ok {
		return once + strings.TrimSuffix(verb, " method"), "" // VUh
	}
	if strings.HasPrefix(message, "Duplicate modifier: ") || message == "AuraEnabled is not allowed on classes" {
		return message, "" // VUp, Yj6
	}
	outer := strings.TrimSuffix(typ.Name, typ.LocalName)
	if name, ok := strings.CutPrefix(message, "Circular definition: "); ok && outer != "" && !strings.Contains(name, ".") {
		return "Circular definition: " + outer + name, "" // Yk1
	}
	if message == "TestSetup cannot be combined with IsTest(SeeAllData=true)" {
		return "Test class cannot be annotated with @isTest(SeeAllData=true)", "" // Yj2
	}
	if strings.HasPrefix(message, "inner type ") && strings.Contains(message, " reuses ancestor type name ") {
		return "Type name already in use: " + strings.Trim(message[strings.LastIndexByte(message, ' ')+1:], `"`), "" // WUe
	}
	if missingTypeContract(message) && !strings.Contains(message, "abstract method: ") {
		return missingTypeContractMessage(typ, message), ""
	}
	if match := missingTypeWrongKind.FindStringSubmatch(message); match != nil { // Wa6, Wa7, WUc, WUg
		if match[1] == "implements" || strings.HasPrefix(message, "interface ") {
			return "Invalid interface: " + match[2], match[2]
		}
		return "Invalid class: " + match[2], match[2]
	}
	if rest, ok := strings.CutPrefix(message, "Annotation property, "); ok {
		at, _, _ = strings.Cut(rest, " ")
		return message, strings.TrimSuffix(at, ",") // VUr
	}
	return "", ""
}

// checkUncompiledHeader records the header of a class that is not compiled, and
// reports its problems that the analysis words or places differently.
func (p *missingTypePass) checkUncompiledHeader(at int, typ typesys.TypeSymbol, masked, source string, positions *semaDeclarationPositions) {
	header := [2]int{typ.Range.Start.Offset, typ.Range.End.Offset}
	if i := strings.IndexByte(masked[header[0]:], '{'); i >= 0 {
		header[1] = header[0] + i
	}
	p.headers[at] = header
	name := positions.nameRange(string(typ.Kind)+"_declaration", typ.LocalName, typ.Range).Start.Offset
	for _, d := range p.problems[typ.File] {
		message := cmp.Or(d.NativeMessage, d.Message)
		if strings.HasPrefix(message, "Class "+typ.Name+missingTypeAbstractMethod) && p.keepsHeaderProblem(at, message) {
			// Its place is not in this class (Wa4).
			if !slices.ContainsFunc(slices.Concat(p.prior[typ.File], p.out), func(o diagnostic.Diagnostic) bool { return semaDiagnosticAt(o) == semaDiagnosticAt(d) }) {
				p.out = append(p.out, d)
			}
			continue
		}
		if d.Range.Start.Offset < header[0] || d.Range.Start.Offset >= header[1] {
			continue
		}
		native, within := missingTypeHeaderProblem(typ, message)
		if native == "" || !p.keepsHeaderProblem(at, message) {
			continue
		}
		where, from, to := name, name, header[1] // A supertype comes after the name.
		if strings.HasPrefix(native, "Annotation ") {
			from, to = d.Range.Start.Offset, name
			from += max(strings.IndexByte(masked[from:to], '('), 0)
		}
		if i := strings.LastIndex(strings.ToLower(masked[from:to]), strings.ToLower(within)); within != "" && i >= 0 {
			where = from + i
		}
		row := missingTypeDiagnostic(typ.File, source, where, native)
		row.Code = d.Code
		if !slices.ContainsFunc(p.out, func(out diagnostic.Diagnostic) bool { return semaDiagnosticAt(out) == semaDiagnosticAt(row) }) {
			p.out = append(p.out, row)
		}
	}
}

// missingTypeNotCompiled reports a problem that takes a compiled class. All
// other problems of a declaration stay in a class that is not compiled; the rows
// are those of the same declaration in a compiled class (d2-pkgmods, U*).
func missingTypeNotCompiled(message string) bool {
	return slices.ContainsFunc([]string{
		"Invalid type: ",           // The pass reports the types that are read (TUd, TUi).
		"Type is not visible: ",    // Sd
		"Illegal assignment from ", // An initializer (TUa).
		"Method must have a body",  // TUe
		"Missing return statement", // TUj
		// The org words or places these differently, in every class.
		"future methods must be static void", "Duplicate variable: ", // TUc, TUe
		"duplicate top-level symbol ", "virtual methods cannot be static", // TUg, UUf
		"TestSetup methods must be static void", "invalid annotation usage: ", "webservice methods require ", // TUh
		"webservice applies only to methods and properties",                                       // Z?g, Z?h
		"Only managed identifiers can be marked deprecated: ",                                     // UUl
		"AuraEnabled methods cannot be overloaded: ", "webservice methods cannot be overloaded: ", // UUd, UUk
	}, func(start string) bool { return strings.HasPrefix(message, start) })
}

const missingTypeNonVirtual = "Non-virtual and non-abstract type cannot be extended: "

// failNestedTypes marks the classes inside a class that is not compiled.
func (p *missingTypePass) failNestedTypes() {
	p.ownHeaders = maps.Clone(p.failedHeaders)
	outer := slices.Collect(maps.Keys(p.failedHeaders))
	for i, typ := range p.index.Types {
		if slices.ContainsFunc(outer, func(at int) bool {
			o := p.index.Types[at]
			return o.File == typ.File && o.Range.Start.Offset <= typ.Range.Start.Offset && typ.Range.End.Offset <= o.Range.End.Offset
		}) {
			p.failedHeaders[i] = true
		}
	}
}

// checkDeclarations reports missing types in the member declarations. A class
// that is not compiled has only its method return and property types read.
func (p *missingTypePass) checkDeclarations(at int, typ typesys.TypeSymbol, source string, model *semaTypeMemberView, constructability map[string]typesys.TypeSymbol) {
	missing := func(spelling string) []string { return p.missingNames(typ.Name, spelling, model) }
	report := func(offset int, names []string) {
		for _, name := range names {
			p.out = append(p.out, missingTypeDiagnostic(typ.File, source, offset, "Invalid type: "+name))
		}
	}
	masked, positions, ok := p.declarationSource(typ, source)
	if !ok {
		return
	}
	if p.failedHeaders[at] {
		p.checkUncompiledHeader(at, typ, masked, source, positions)
	}
	reported := make(map[int]bool)
	for _, member := range typ.Members {
		start, end := member.Range.Start.Offset, min(member.Range.End.Offset, len(source))
		if start < 0 || start >= end {
			continue
		}
		p.names = &missingTypeNames{}
		names := missing(member.Type)
		if p.failedHeaders[at] || len(names) != 0 {
			// absentTypeDiagnostics drops ordinary problems of a class it reads, so
			// a name used only here is no seed.
			names = slices.DeleteFunc(extractTypeNames(member.Type), func(name string) bool {
				return !p.rejected(typ.Name, name, model) && !p.unseeded(typ, name, model)
			})
		}
		head := end
		if member.Kind == apexast.DeclarationMethod || member.Kind == apexast.DeclarationConstructor {
			if brace := strings.IndexByte(masked[start:end], '{'); brace >= 0 {
				head = start + brace
			}
		}
		if !p.failedHeaders[at] {
			for _, param := range member.Parameters {
				missing(param.Type)
			}
			if span := [2]int{start, head}; p.yields(typ, p.names, span) {
				p.leaveUnread(typ.File, span[0], span[1])
				continue
			}
		}
		if member.Kind == apexast.DeclarationMethod {
			if len(names) != 0 {
				report(missingTypeDeclaredName(masked, start, end, member.Name, "("), names)
			}
		}
		if p.failedHeaders[at] {
			if member.Kind == apexast.DeclarationProperty && len(names) != 0 {
				report(missingTypeDeclaredName(masked, start, end, member.Name, "{"), names)
			}
			p.checkUncompiledDeclaration(typ, member, masked, source, start, end, model)
			continue
		}
		switch member.Kind {
		case apexast.DeclarationField:
			if len(names) == 0 {
				p.checkFieldInitializer(typ, member, source, start, end, model, constructability)
				continue
			}
			typeStart, ok := positions.fieldTypeStarts[start]
			if ok && !reported[typeStart] {
				reported[typeStart] = true
				report(typeStart, names)
			}
			if ok {
				start = min(start, typeStart)
			}
			p.fields[typ.File] = append(p.fields[typ.File], [2]int{start, end})
		case apexast.DeclarationProperty:
			if len(names) != 0 {
				p.dropped[typ.File] = append(p.dropped[typ.File], [2]int{start, end})
				offset := missingTypeDeclaredName(masked, start, end, member.Name, "{")
				report(offset, names)
				report(offset, names)
			}
		case apexast.DeclarationMethod, apexast.DeclarationConstructor:
			for _, param := range member.Parameters {
				if names := missing(param.Type); len(names) != 0 {
					offset, limit := param.Range.Start.Offset, min(param.Range.End.Offset, len(masked))
					if offset < 0 || offset >= limit {
						continue
					}
					if i := strings.LastIndex(strings.ToLower(masked[offset:limit]), strings.ToLower(param.Name)); i >= 0 {
						offset += i
					}
					report(offset, names)
				}
			}
		}
	}
}

// missingTypeHeaderParts returns the spans of the supertypes a class header
// lists.
func missingTypeHeaderParts(masked string, from int) [][2]int {
	end := strings.IndexByte(masked[from:], '{')
	if end < 0 {
		return nil
	}
	end += from
	var parts [][2]int
	add := func(start, stop int) {
		start = missingTypeSkipSpace(masked, start)
		for stop > start && strings.IndexByte(" \t\r\n\f", masked[stop-1]) >= 0 {
			stop--
		}
		if start < stop {
			parts = append(parts, [2]int{start, stop})
		}
	}
	start, depth := -1, 0
	for i := from; i < end; i++ {
		switch {
		case masked[i] == '<':
			depth++
		case masked[i] == '>':
			depth--
		case masked[i] == ',' && depth == 0 && start >= 0:
			add(start, i)
			start = i + 1
		case isSemaIdentifierChar(masked[i]):
			word := i
			for i+1 < end && isSemaIdentifierChar(masked[i+1]) {
				i++
			}
			if text := masked[word : i+1]; depth == 0 && (strings.EqualFold(text, "extends") || strings.EqualFold(text, "implements")) {
				if start >= 0 {
					add(start, word)
				}
				start = i + 1
			}
		}
	}
	if start >= 0 {
		add(start, end)
	}
	return parts
}

// missingTypeDeclaredName finds the declared name before its parameter list
// or accessors.
func missingTypeDeclaredName(masked string, start, end int, name, next string) int {
	for i := start; i < end; i++ {
		if !isSemaIdentifierChar(masked[i]) {
			continue
		}
		word := i
		for i+1 < end && isSemaIdentifierChar(masked[i+1]) {
			i++
		}
		if !strings.EqualFold(masked[word:i+1], name) {
			continue
		}
		if after := missingTypeSkipSpace(masked, i+1); after < end && strings.HasPrefix(masked[after:], next) {
			return word
		}
	}
	return start
}

func (p *missingTypePass) checkFieldInitializer(typ typesys.TypeSymbol, member typesys.MemberSymbol, source string, start, end int, model *semaTypeMemberView, constructability map[string]typesys.TypeSymbol) {
	declaration := source[start:end]
	masked := maskSemaBindingText(declaration, newSemaCodeSpans(declaration))
	equals := semaTopLevelByte(masked, '=')
	if equals < 0 {
		return
	}
	rest := declaration[equals+1:]
	initializer := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(rest), ";"))
	const prefix = "return "
	program, err := vm.CompileAnonymous(prefix + initializer + ";")
	if err != nil || len(program.Instructions) != 1 || program.Instructions[0].Op != ir.OpReturn {
		p.leaveUnread(typ.File, start+equals+1, end)
		return
	}
	scope := newIRSemaScope(semaBodyBaseScope(typ, member, model))
	c := &missingTypeChecker{p: p, typ: typ, member: member, source: source, model: model, constructability: constructability, scope: &scope,
		base: start + equals + 1 + strings.Index(rest, initializer) - len(prefix)}
	expr := program.Instructions[0].Expr
	if !c.mentions(expr) {
		return
	}
	reports := len(p.out)
	if value, ok := c.eval(expr); ok {
		c.assign(member.Type, value, start, "Illegal assignment")
	}
	if span := [2]int{start, end}; p.yields(typ, p.names, span) {
		p.out = p.out[:reports]
		p.leaveUnread(typ.File, start, end)
	} else {
		p.fields[typ.File] = append(p.fields[typ.File], span)
	}
}

func (p *missingTypePass) leaveUnread(file string, start, end int) {
	p.unread[file] = append(p.unread[file], [2]int{start, end})
}

func (p *missingTypePass) checkBody(typ typesys.TypeSymbol, member typesys.MemberSymbol, body string, bodyOffset int, source string, model *semaTypeMemberView, constructability map[string]typesys.TypeSymbol) {
	// The body model keeps the visibility checkBodyText gives the same body.
	bodyModel := *model
	bodyModel.methodErrors = make(map[int]*diagnostic.Range)
	a := p.a
	if typ.Kind == apexast.DeclarationClass && semaNamedApexSourceType(typ) {
		a = a.namedApexSourceAnalyzer()
		bodyModel.namedApexReferenceObjects = true
		bodyModel.namedApexReferenceMembers = nil
		bodyModel.methodFamilies = nil
		bodyModel.lastMethodFamilyValid = false
	}
	member = semaNormalizeMemberTypes(&bodyModel, typ.Name, member)
	program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{PrefixStatementCandidates: true, NoLocalMethods: true})
	if err != nil {
		p.leaveUnread(typ.File, bodyOffset, bodyOffset+len(body))
		return
	}
	scope := newIRSemaScopeWithOrigins(semaBodyBaseScope(typ, member, &bodyModel), semaMemberParameterNames(member))
	c := &missingTypeChecker{p: p, a: a, typ: typ, member: member, source: source, model: &bodyModel, constructability: constructability, scope: &scope, base: bodyOffset}
	reports := len(p.out)
	c.block(program.Instructions)
	if !slices.ContainsFunc(c.statements, func(s missingTypeStatement) bool { return s.touched }) {
		return
	}
	slices.SortStableFunc(c.statements, func(x, y missingTypeStatement) int { return x.pos - y.pos })
	for i := range c.statements {
		span := [2]int{c.statements[i].pos, bodyOffset + len(body)}
		if i+1 < len(c.statements) {
			span[1] = c.statements[i+1].pos
		}
		if !c.statements[i].touched || !p.yields(typ, c.statements[i].names, span) {
			continue
		}
		c.statements[i].touched = false
		p.leaveUnread(typ.File, span[0], span[1])
		p.out = append(p.out[:reports], slices.DeleteFunc(slices.Clone(p.out[reports:]), func(d diagnostic.Diagnostic) bool {
			return d.Range != nil && d.Range.Start.Offset >= span[0] && d.Range.Start.Offset < span[1]
		})...)
	}
	p.bodies[typ.File] = append(p.bodies[typ.File], missingTypeBody{start: bodyOffset, end: bodyOffset + len(body), statements: c.statements})
}

// missingTypeChecker walks one body or initializer. base maps an expression
// offset to the source; a bind expression moves it.
type missingTypeChecker struct {
	p                *missingTypePass
	a                *Analyzer
	typ              typesys.TypeSymbol
	member           typesys.MemberSymbol
	source           string
	model            *semaTypeMemberView
	constructability map[string]typesys.TypeSymbol
	scope            *irSemaScope
	base             int
	statements       []missingTypeStatement
	// supplement is set in a loop body the ordinary analysis leaves out.
	supplement bool
	// checkedQueries holds the offsets of the queries whose missing binds are
	// valid.
	checkedQueries map[int]bool
	settled        bool
}

// unsettled reports whether an expression mentions a missing type outside the
// binds of its checked queries. The ordinary rules do not read those binds, so
// such a query keeps its place in the expression: a query of one row, an inline
// query argument and a query of a known type have rules of their own.
func (c *missingTypeChecker) unsettled(expr ir.Expr) bool {
	previous := c.settled
	c.settled = true
	defer func() { c.settled = previous }()
	return c.mentions(expr)
}

func (c *missingTypeChecker) analyzer() *Analyzer {
	if c.a != nil {
		return c.a
	}
	return c.p.a
}

func (c *missingTypeChecker) reportAt(offset int, message string) {
	c.p.out = append(c.p.out, missingTypeDiagnostic(c.typ.File, c.source, offset, message))
}

func (c *missingTypeChecker) report(pos int32, message string) { c.reportAt(c.base+int(pos), message) }

// reportMissing reports every missing name of a written type.
func (c *missingTypeChecker) reportMissing(offset int, spelling string) {
	for _, name := range c.p.missingNames(c.typ.Name, spelling, c.model) {
		c.reportAt(offset, "Invalid type: "+name)
	}
}

func (c *missingTypeChecker) missing(spelling string) string {
	return c.p.missingIn(c.typ.Name, spelling, c.model)
}

func (c *missingTypeChecker) mark(pos int, touched bool) {
	c.statements = append(c.statements, missingTypeStatement{pos: c.base + pos, touched: touched, names: c.p.names})
}

// skip marks statements the org does not analyze.
func (c *missingTypeChecker) skip(instructions []ir.Instruction) {
	for _, inst := range instructions {
		c.mark(inst.Pos, true)
		for _, nested := range [][]ir.Instruction{inst.Inits, inst.Updates, inst.Then, inst.Else, inst.Catch, inst.Finally} {
			c.skip(nested)
		}
		for _, clause := range inst.Catches {
			c.mark(clause.Pos, true)
			c.skip(clause.Body)
		}
		for _, branch := range inst.Cases {
			c.mark(branch.Pos, true)
			c.skip(branch.Body)
		}
	}
}

func (c *missingTypeChecker) nested(instructions []ir.Instruction) {
	c.scope.push()
	c.block(instructions)
	c.scope.pop()
}

func (c *missingTypeChecker) declare(name, typ string) {
	c.scope.declare(name, resolveNestedTypeReference(c.model, c.typ.Name, typ))
}

func (c *missingTypeChecker) block(instructions []ir.Instruction) {
	for _, inst := range instructions {
		c.statement(inst)
	}
}

func (c *missingTypeChecker) statement(inst ir.Instruction) {
	enclosing := c.p.names
	c.p.names = &missingTypeNames{}
	defer func() { c.p.names = enclosing }()
	if inst.Op == ir.OpDeclare && c.analyzer().declaresHiddenType(c.model, c.typ, c.scope, inst) {
		c.mark(inst.Pos, false)
		return
	}
	pos := int32(inst.Pos)
	touched := inst.Op != ir.OpFor && c.mentions(inst.Expr)
	reports := len(c.p.out)
	if c.supplement && !touched && inst.Expr.Kind != "" {
		before := len(c.p.out)
		c.untouched(inst.Expr)
		c.p.out = append(c.p.out[:before], slices.DeleteFunc(slices.Clone(c.p.out[before:]), c.reported)...)
	}
	switch inst.Op {
	case ir.OpBlock:
		c.mark(inst.Pos, false)
		c.nested(inst.Then)
	case ir.OpDeclGroup:
		c.mark(inst.Pos, false)
		if len(inst.Then) > 0 && c.missing(inst.Then[0].Type) != "" {
			c.reportMissing(c.base+inst.Then[0].Pos, inst.Then[0].Type)
			for _, declared := range inst.Then {
				c.mark(declared.Pos, true)
				c.declare(declared.Name, declared.Type)
			}
			return
		}
		c.block(inst.Then)
	case ir.OpDeclare:
		if c.missing(inst.Type) != "" {
			c.mark(inst.Pos, true)
			c.reportMissing(c.base+inst.Pos, inst.Type)
			c.declare(inst.Name, inst.Type)
			return
		}
		c.mark(inst.Pos, touched)
		if touched {
			if value, ok := c.eval(inst.Expr); ok {
				at := c.declaredName(inst)
				if !c.assign(inst.Type, value, at, "Illegal assignment") {
					c.keep(c.analyzer().checkIRAssignmentType(c.typ, c.member, inst.Type, inst.Name, inst.Expr, c.scope, inst.Pos, c.base, c.source, c.model, "initializes"))
				}
			}
			c.ordinaryStatement(inst, reports)
		}
		c.declare(inst.Name, inst.Type)
	case ir.OpAssign:
		target := ir.Expr{Kind: ir.ExprVariable, Name: inst.Name, TokenPos: pos}
		increment := semaIncrementStatementSpelling(inst, c.base+inst.Pos, c.source)
		if increment && c.base+inst.Pos < len(c.source) && strings.IndexByte("+-", c.source[c.base+inst.Pos]) >= 0 && inst.Expr.Left != nil {
			target.TokenPos = inst.Expr.Left.TokenPos
		}
		touched = touched || c.mentions(target)
		c.mark(inst.Pos, touched)
		if !touched {
			return
		}
		targetType, targetOK := c.eval(target)
		if increment {
			if targetOK && c.missing(targetType) != "" {
				c.reportIncrement(targetType, target.TokenPos, pos)
			}
			return
		}
		value, ok := c.eval(inst.Expr)
		if targetOK && ok && !c.assign(targetType, value, c.base+inst.Pos, "Illegal assignment") {
			c.keep(c.analyzer().checkIRAssignmentType(c.typ, c.member, targetType, inst.Name, inst.Expr, c.scope, inst.Pos, c.base, c.source, c.model, "assigns"))
		}
		c.ordinaryStatement(inst, reports)
	case ir.OpReturn:
		returnType := strings.TrimSpace(c.member.Type)
		value := ""
		if inst.Expr.Kind != "" && c.missing(returnType) != "" && !c.isNull(inst.Expr) {
			touched = true
		}
		c.mark(inst.Pos, touched)
		if !touched {
			return
		}
		value, ok := c.eval(inst.Expr)
		if ok && strings.EqualFold(returnType, "void") {
			c.report(pos, "Void method must not return a value")
		}
		if ok && returnType != "" && !strings.EqualFold(returnType, "void") && !c.assign(returnType, value, c.base+inst.Pos, "Illegal conversion") {
			c.keep(c.analyzer().checkIRReturnType(c.typ, c.member, returnType, inst.Expr, c.scope, inst.Pos, c.base, c.source, c.model))
		}
		c.ordinaryStatement(inst, reports)
	case ir.OpExpr:
		c.mark(inst.Pos, touched)
		if touched {
			c.eval(inst.Expr)
			c.ordinaryStatement(inst, reports)
		}
	case ir.OpThrow:
		c.mark(inst.Pos, touched)
		if touched {
			if value, ok := c.eval(inst.Expr); ok && c.missing(value) != "" {
				c.report(pos, "Throw expression must be of type exception: "+value)
			}
			c.ordinaryStatement(inst, reports)
		}
	case ir.OpDML:
		c.mark(inst.Pos, touched)
		if touched {
			c.dml(inst)
			c.ordinaryStatement(inst, reports)
		}
	case ir.OpRunAs:
		c.mark(inst.Pos, touched)
		if touched {
			if value, ok := c.eval(inst.Expr); ok && (c.missing(value) != "" || !semaRunAsArgumentAllowed(value, c.model)) {
				c.keep([]diagnostic.Diagnostic{semaDMLDiagnostic(c.typ, semaRunAsArgumentMessage, c.base+inst.Pos, c.base+inst.Pos+1, c.source)})
			}
			c.ordinaryStatement(inst, reports)
		}
		c.nested(inst.Then)
	case ir.OpIf, ir.OpWhile, ir.OpDoWhile:
		c.mark(inst.Pos, touched)
		if touched && inst.Op != ir.OpDoWhile {
			c.condition(inst)
		}
		c.nested(inst.Then)
		c.nested(inst.Else)
		if touched && inst.Op == ir.OpDoWhile {
			c.condition(inst)
			// The condition follows the body in the source.
			c.mark(int(inst.Expr.TokenPos), true)
		}
	case ir.OpFor:
		c.scope.push()
		inits := inst.Inits
		if len(inits) == 0 && inst.Init != nil {
			inits = []ir.Instruction{*inst.Init}
		}
		c.mark(inst.Pos, false)
		if len(inits) > 0 && inits[0].Op == ir.OpDeclare && c.missing(inits[0].Type) != "" {
			c.statement(ir.Instruction{Op: ir.OpDeclGroup, Then: inits, Pos: inits[0].Pos})
		} else {
			c.block(inits)
		}
		if inst.Expr.Kind != "" && c.mentions(inst.Expr) {
			c.condition(inst)
			// The statement position also covers a condition without its own.
			c.mark(inst.Pos, true)
			c.mark(int(inst.Expr.TokenPos), true)
		}
		updates := inst.Updates
		if len(updates) == 0 && inst.Update != nil {
			updates = []ir.Instruction{*inst.Update}
		}
		c.block(updates)
		c.block(inst.Then)
		c.scope.pop()
	case ir.OpForEach:
		c.forEach(inst, touched)
	case ir.OpTry:
		c.mark(inst.Pos, false)
		c.nested(inst.Then)
		for _, clause := range catchClauses(inst) {
			c.scope.push()
			caught := "Exception"
			if len(clause.Types) > 0 {
				caught = clause.Types[0]
			}
			name := c.missing(strings.Join(clause.Types, ","))
			c.mark(clause.Pos, name != "")
			if name != "" {
				c.reportAt(c.after(c.base+clause.Pos, '{'), "Invalid type: "+name)
			}
			if clause.Name != "" {
				c.declare(clause.Name, caught)
			}
			c.block(clause.Body)
			c.scope.pop()
		}
		c.nested(inst.Finally)
	case ir.OpSwitch:
		c.switchStatement(inst, touched)
	default:
		c.mark(inst.Pos, touched)
		if touched {
			c.eval(inst.Expr)
			c.ordinaryStatement(inst, reports)
		}
	}
}

// reported reports whether the ordinary analysis has the same problem.
func (c *missingTypeChecker) reported(d diagnostic.Diagnostic) bool {
	return slices.ContainsFunc(c.p.prior[c.typ.File], func(prior diagnostic.Diagnostic) bool {
		return d.Range != nil && prior.Range.Start == d.Range.Start && prior.NativeMessage == d.NativeMessage
	})
}

// after finds the next code byte, such as the brace of a catch block.
func (c *missingTypeChecker) after(from int, want byte) int {
	end := min(len(c.source), from+4096)
	masked := maskSemaBindingText(c.source[from:end], newSemaCodeSpans(c.source[from:end]))
	if i := strings.IndexByte(masked, want); i >= 0 {
		return from + i
	}
	return from
}

// declaredName is the offset of the variable a declaration initializes.
func (c *missingTypeChecker) declaredName(inst ir.Instruction) int {
	at := c.base + int(inst.Expr.TokenPos) - 1
	for at >= 0 && c.source[at] != '=' {
		at--
	}
	at--
	for at >= 0 && strings.IndexByte(" \t\r\n\f", c.source[at]) >= 0 {
		at--
	}
	for at > 0 && isSemaIdentifierChar(c.source[at-1]) {
		at--
	}
	if at < 0 || !strings.HasPrefix(strings.ToLower(c.source[at:]), strings.ToLower(inst.Name)) {
		return c.base + inst.Pos
	}
	return at
}

func (c *missingTypeChecker) keep(diagnostics []diagnostic.Diagnostic) {
	c.p.out = append(c.p.out, diagnostics...)
}

func (c *missingTypeChecker) isNull(expr ir.Expr) bool {
	return expr.Kind == ir.ExprLiteral && strings.EqualFold(expr.Value, "null")
}

func missingTypeCanonical(typeName string) string {
	return strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(normalizeArrayType(typeName), " ", ""), "Schema.", ""))
}

func missingTypeEqual(x, y string) bool { return missingTypeCanonical(x) == missingTypeCanonical(y) }

func missingTypeDisplay(typeName string) string {
	return strings.ReplaceAll(normalizeArrayType(typeName), " ", "")
}

const missingTypeNull = "NULL"

// assign reports a value that cannot be stored in target. It returns false
// when neither side is missing, so that the ordinary rules apply.
func (c *missingTypeChecker) assign(target, value string, at int, problem string) bool {
	if c.missing(target) == "" && c.missing(value) == "" {
		return false
	}
	if target != "" && value != "" && value != missingTypeNull && !missingTypeEqual(target, value) {
		c.reportAt(at, problem+" from "+missingTypeDisplay(value)+" to "+missingTypeDisplay(target))
	}
	return true
}

func (c *missingTypeChecker) reportIncrement(typeName string, operand, statement int32) {
	from := c.base + int(statement)
	if operand > statement {
		c.reportAt(from, "Unary prefix increment/decrement can only be applied to numeric expressions: "+missingTypeDisplay(typeName))
		return
	}
	for i := from; i+1 < len(c.source) && c.source[i] != ';'; i++ {
		if text := c.source[i : i+2]; text == "++" || text == "--" {
			from = i
			break
		}
	}
	c.reportAt(from, "Unary postfix increment/decrement can only be applied to numeric expressions: "+missingTypeDisplay(typeName))
}

func (c *missingTypeChecker) condition(inst ir.Instruction) {
	reports := len(c.p.out)
	value, ok := c.eval(inst.Expr)
	if !ok {
		return
	}
	if c.missing(value) != "" {
		c.report(inst.Expr.TokenPos, "Condition expression must be of type Boolean: "+missingTypeDisplay(value))
		return
	}
	c.keep(c.analyzer().checkIRConditionType(c.typ, c.member, inst.Expr, c.scope, inst.Pos, c.base, c.source, c.model))
	c.ordinaryStatement(ir.Instruction{Op: ir.OpWhile, Pos: inst.Pos, Expr: inst.Expr}, reports)
}

func (c *missingTypeChecker) forEach(inst ir.Instruction, touched bool) {
	name := c.missing(inst.Type)
	c.mark(inst.Pos, touched || name != "")
	if name != "" {
		at := missingTypeSkipSpace(c.source, c.after(c.base+inst.Pos, '(')+1)
		if strings.HasPrefix(strings.ToLower(c.source[at:]), "final ") {
			at = missingTypeSkipSpace(c.source, at+len("final "))
		}
		c.reportMissing(at, inst.Type)
	}
	if touched || name != "" {
		reports := len(c.p.out)
		value, ok := c.eval(inst.Expr)
		if ok && name == "" {
			if element, collection := queryBindCollectionElementType(value); collection && c.missing(element) != "" && !missingTypeEqual(element, inst.Type) {
				c.report(int32(inst.Pos), "Invalid loop variable type expected "+missingTypeDisplay(element)+" was "+missingTypeDisplay(inst.Type))
			}
			c.ordinaryStatement(inst, reports)
		}
	}
	c.scope.push()
	c.declare(inst.Name, inst.Type)
	previous := c.supplement
	c.supplement = c.supplement || touched || name != ""
	c.block(inst.Then)
	c.supplement = previous
	c.scope.pop()
}

func (c *missingTypeChecker) switchStatement(inst ir.Instruction, touched bool) {
	c.mark(inst.Pos, touched)
	selector, ok := "", true
	if touched {
		reports := len(c.p.out)
		selector, ok = c.eval(inst.Expr)
		if ok && c.missing(selector) != "" {
			c.report(inst.Expr.TokenPos, missingTypeDisplay(selector)+" is not a valid switch expression type")
			ok = false
		} else if ok {
			ok = !c.ordinaryStatement(inst, reports)
		}
	} else {
		at := c.base + int(inst.Expr.TokenPos)
		ok = !slices.ContainsFunc(c.p.prior[c.typ.File], func(d diagnostic.Diagnostic) bool {
			return d.Range.Start.Offset == at && strings.HasSuffix(d.NativeMessage, " is not a valid switch expression type")
		})
	}
	if !ok {
		c.p.names = &missingTypeNames{other: true} // absentTypeDiagnostics reads the skipped branches
		for _, branch := range inst.Cases {
			c.mark(branch.Pos, true)
			c.skip(branch.Body)
		}
		return
	}
	for _, branch := range inst.Cases {
		failed, reported := false, false
		c.scope.push()
		for _, expr := range branch.Exprs {
			caseType, binding, typed := irSwitchTypeCase(expr)
			if !typed {
				if c.mentions(expr) {
					reported = true
					c.eval(expr)
				}
				continue
			}
			if name := c.missing(caseType); name != "" {
				if selector == "" {
					selector = c.infer(inst.Expr)
				}
				at := c.base + int(expr.TokenPos)
				if start, _, found := semaIRNameSpan(c.source, at+len(caseType), binding); found {
					at = start
				}
				c.reportAt(at, "Invalid type: "+name)
				c.reportAt(at, missingTypeDisplay(caseType)+" value in when expression cannot be implicitly converted to the "+missingTypeDisplay(selector)+" type in switch expression")
				failed = true
			}
			c.scope.declare(binding, caseType)
		}
		c.mark(branch.Pos, failed || reported)
		if failed {
			c.p.names.other = true
			c.skip(branch.Body)
		} else {
			c.block(branch.Body)
		}
		c.scope.pop()
	}
}

func (c *missingTypeChecker) dml(inst ir.Instruction) {
	if strings.EqualFold(inst.Name, "merge") && len(inst.Expr.Args) >= 2 {
		record, recordOK := c.eval(inst.Expr.Args[0])
		duplicate, duplicateOK := c.eval(inst.Expr.Args[1])
		switch {
		case !recordOK || !duplicateOK:
		case c.missing(record) != "":
			c.report(int32(inst.Pos), "Merge requires a concrete SObject type: "+missingTypeDisplay(record))
		case c.missing(duplicate) != "":
			c.report(int32(inst.Pos), "Invalid type for duplicate records")
		}
		return
	}
	value, ok := c.eval(inst.Expr)
	if !ok {
		return
	}
	if c.missing(value) != "" {
		c.report(int32(inst.Pos), "DML requires SObject or SObject list type: "+missingTypeDisplay(value))
		return
	}
	c.keep(c.analyzer().checkIRDMLContract(c.typ, c.member, inst, *c.scope, c.base, c.source, c.model))
}

func (c *missingTypeChecker) infer(expr ir.Expr) string {
	inferred := c.analyzer().inferIRExprType(expr, *c.scope, c.model, c.typ.Name)
	if strings.EqualFold(inferred, "Database.QueryResult") {
		return "List<SObject>"
	}
	return inferred
}

// missingTypePath is a dotted name after its this prefix. reached is the
// number of leading segments that arrive at a missing type.
type missingTypePath struct {
	segments []string
	offset   int
	reached  int
	token    bool
	value    string
	// lost is the segment a class with a missing parent does not declare.
	lost int
}

func (c *missingTypeChecker) path(name string, start int) missingTypePath {
	path := missingTypePath{segments: strings.Split(name, "."), offset: start}
	if len(path.segments) > 1 && strings.EqualFold(path.segments[0], "this") {
		path.offset = c.segment(start, name, 1)
		path.segments = path.segments[1:]
	}
	segments := path.segments
	root := segments[0]
	bound := path.offset != start
	if !bound {
		_, bound = c.scope.lookup(root)
	}
	if !bound {
		prefix := 0
		if strings.EqualFold(root, "Schema") && len(segments) > 1 {
			prefix = 1
		}
		if strings.EqualFold(segments[prefix], "SObjectType") && len(segments) > prefix+1 {
			prefix++
		}
		if prefix > 0 && c.p.rejectedObject(segments[prefix], c.model) || prefix == 0 && !c.p.platformClass(root) && c.p.rejected(c.typ.Name, root, c.model) {
			path.token, path.reached = true, prefix+1
			return path
		}
		for reached := 2; reached <= min(3, len(segments)); reached++ {
			name := strings.Join(segments[:reached], ".")
			if absent, system := absentDatabaseTypeName(name); absent && c.p.rejected(c.typ.Name, name, c.model) {
				if system && reached < len(segments) && strings.EqualFold(segments[reached], "class") {
					break
				}
				path.token, path.reached = true, reached
				return path
			}
		}
	}
	lost := false
	for i := 1; i < len(segments); i++ {
		owner := c.infer(ir.Expr{Kind: ir.ExprVariable, Name: strings.Join(segments[:i], ".")})
		if owner == "" && i == 1 {
			owner, _ = c.receiver(root)
		}
		if owner != "" && c.missing(owner) != "" {
			break
		}
		lost = lost || owner != "" && c.missingParent(owner)
		if lost && c.infer(ir.Expr{Kind: ir.ExprVariable, Name: strings.Join(segments[:i+1], ".")}) == "" {
			path.lost, path.reached = i, i
			return path
		}
	}
	qualifier := ""
	if path.offset != start {
		qualifier = "this."
	}
	for i := range segments {
		value := c.infer(ir.Expr{Kind: ir.ExprVariable, Name: qualifier + strings.Join(segments[:i+1], ".")})
		if c.missing(value) != "" {
			path.reached, path.value = i+1, value
			if i > 0 && c.presentObject(c.infer(ir.Expr{Kind: ir.ExprVariable, Name: qualifier + strings.Join(segments[:i], ".")})) {
				// A relationship to an object the org does not have is itself
				// missing.
				path.lost, path.reached = i, i
			}
			return path
		}
	}
	return path
}

func (c *missingTypeChecker) presentObject(typeName string) bool {
	members, _, ok := semaLookupTypeMembers(c.model, typeName)
	return ok && members.sobject && c.missing(typeName) == ""
}

// segment finds the source offset of a later segment of a dotted name.
func (c *missingTypeChecker) segment(start int, name string, at int) int {
	for i, segment := range strings.Split(name, ".") {
		if i == at {
			break
		}
		start += len(strings.TrimSpace(segment))
		if dot := c.after(start, '.'); dot >= start {
			start = missingTypeSkipSpace(c.source, dot+1)
		}
	}
	return start
}

// mentions reports whether an expression or a part of it names a missing type
// or a declaration that uses one.
func (c *missingTypeChecker) mentions(expr ir.Expr) bool {
	switch expr.Kind {
	case "":
		return false
	case ir.ExprVariable:
		if typeName, ok := missingTypeClassLiteral(expr.Name); ok {
			return c.missing(typeName) != ""
		}
		return c.path(expr.Name, c.base+int(expr.TokenPos)).reached > 0
	case ir.ExprSOQL:
		return c.queryMentions(expr)
	case ir.ExprBinary:
		if strings.EqualFold(expr.Operator, "instanceof") {
			right := expr.Right != nil && c.missing(expr.Right.Name) != ""
			return expr.Left != nil && c.mentions(*expr.Left) || right
		}
	}
	// Every part is read, so names knows all the missing names.
	parts := slices.Clone(expr.Args)
	for _, side := range []*ir.Expr{expr.Left, expr.Right} {
		if side != nil {
			parts = append(parts, *side)
		}
	}
	for _, named := range expr.NamedArgs {
		parts = append(parts, named.Expr)
	}
	found := false
	for _, part := range parts {
		found = c.mentions(part) || found
	}
	if found && (!c.p.names.ofPackage || c.p.names.other) || expr.Kind != ir.ExprCall {
		return found
	}
	return c.calleeMentions(expr) || found
}

// calleeMentions reads the type, member or method a call names.
func (c *missingTypeChecker) calleeMentions(expr ir.Expr) bool {
	head, typeName, _ := strings.Cut(expr.Callee, ":")
	switch head {
	case "new", "newlit", "__newArray", "__cast":
		if c.missing(typeName) != "" {
			return true
		}
		constructors := c.constructors(typeName, len(expr.Args))
		return head == "new" && (slices.ContainsFunc(constructors, c.signatureMissing) || len(constructors) == 0 && c.undefinedConstructor(typeName, len(expr.Args)))
	case "__field", "__safe_field", "__assignField":
		field := c.fieldType(expr, typeName)
		return c.missing(field) != "" || field == "" && expr.Left != nil && c.missingParent(c.infer(*expr.Left))
	case "__assign":
		return c.path(typeName, c.base+int(expr.TokenPos)).reached > 0
	case "__ternary", "__coalesce", "__mapEntry", "__prefix", "__postfix":
		return false
	case "__safe_call":
		return c.callMentions(expr, typeName)
	}
	if expr.Operator == "[]" || expr.Operator == "[]=" {
		return false
	}
	return c.callMentions(expr, expr.Callee)
}

// undefinedConstructor reports whether a class with a missing parent has no
// constructor for these arguments. A class that declares none has the default.
func (c *missingTypeChecker) undefinedConstructor(typeName string, arity int) bool {
	owner := resolveNestedTypeReference(c.model, c.typ.Name, typeName)
	if !c.missingParent(owner) {
		return false
	}
	members, _, ok := semaLookupTypeMembers(c.model, owner)
	return ok && (arity > 0 || len(members.constructors) > 0)
}

func (c *missingTypeChecker) callMentions(expr ir.Expr, callee string) bool {
	owner, method := "", callee
	if expr.Left != nil {
		owner = c.infer(*expr.Left)
	} else if dot := strings.LastIndexByte(callee, '.'); dot >= 0 {
		receiver := callee[:dot]
		if c.path(receiver, c.base+int(expr.TokenPos)).reached > 0 {
			return true
		}
		owner, _ = c.receiver(receiver)
		method = callee[dot+1:]
	} else if strings.EqualFold(callee, "this") || strings.EqualFold(callee, "super") {
		return slices.ContainsFunc(c.constructors(c.constructorOwner(callee), len(expr.Args)), c.signatureMissing)
	} else {
		return slices.ContainsFunc(c.unqualified(method, len(expr.Args)), c.signatureMissing)
	}
	candidates, _ := c.methods(owner, method, len(expr.Args))
	return len(candidates) == 0 && c.missingParent(owner) || slices.ContainsFunc(candidates, c.signatureMissing)
}

func (c *missingTypeChecker) signatureMissing(member missingTypeMethod) bool {
	return c.missing(member.returns) != "" || slices.ContainsFunc(member.params, func(param string) bool { return c.missing(param) != "" })
}

func missingTypeClassLiteral(name string) (string, bool) {
	if dot := strings.LastIndexByte(name, '.'); dot > 0 && strings.EqualFold(name[dot+1:], "class") {
		// System.Database.DeleteFilter.class compiles, like DmlAsyncCallback.
		_, system := absentDatabaseTypeName(name[:dot])
		return name[:dot], !system
	}
	return "", false
}

// eval reports the problems of an expression and returns its type. ok is
// false after a problem, which silences the expressions around it.
func (c *missingTypeChecker) eval(expr ir.Expr) (string, bool) {
	if expr.Kind == "" {
		return "", true
	}
	if !c.mentions(expr) {
		return c.untouched(expr)
	}
	switch expr.Kind {
	case ir.ExprVariable:
		return c.evalVariable(expr)
	case ir.ExprSOQL:
		return c.evalQuery(expr)
	case ir.ExprUnary:
		return c.evalUnary(expr)
	case ir.ExprBinary:
		return c.evalBinary(expr)
	case ir.ExprCall:
		return c.evalCall(expr)
	}
	return c.infer(expr), true
}

// ordinary applies the ordinary rules to an expression whose operands are
// checked and have known types. An operand that mentions a missing type, such
// as the comparison of a missing value with null, stands in as a variable of
// its type.
func (c *missingTypeChecker) ordinary(expr ir.Expr, left, right string, args []string) (string, bool) {
	c.scope.push()
	defer c.scope.pop()
	stands := 0
	stand := func(operand ir.Expr, typeName string) ir.Expr {
		if operand.Kind == "" || !c.unsettled(operand) {
			return operand
		}
		if typeName == missingTypeNull || typeName == "" || c.missing(typeName) != "" {
			return ir.Expr{Kind: ir.ExprLiteral, Value: "null", Pos: operand.Pos, TokenPos: operand.TokenPos}
		}
		stands++
		name := fmt.Sprintf("glade_known_operand_%d", stands)
		c.scope.declare(name, typeName)
		return ir.Expr{Kind: ir.ExprVariable, Name: name, Pos: operand.Pos, TokenPos: operand.TokenPos}
	}
	if expr.Left != nil {
		operand := stand(*expr.Left, left)
		expr.Left = &operand
	}
	if expr.Right != nil && !strings.EqualFold(expr.Operator, "instanceof") {
		operand := stand(*expr.Right, right)
		expr.Right = &operand
	}
	expr.Args = slices.Clone(expr.Args)
	for i, typeName := range args {
		if i < len(expr.Args) {
			expr.Args[i] = stand(expr.Args[i], typeName)
		}
	}
	if c.unsettled(expr) {
		return c.infer(expr), true
	}
	return c.untouched(expr)
}

// ordinaryStatement applies the ordinary rules to the head of a statement when
// the pass found no problem in it. Parts that mention a missing type and have a
// known type stand in as variables of that type. A statement that still
// mentions a missing type has no ordinary rules.
func (c *missingTypeChecker) ordinaryStatement(inst ir.Instruction, reports int) bool {
	if len(c.p.out) > reports {
		return true
	}
	c.scope.push()
	defer c.scope.pop()
	stands := 0
	inst.Expr = c.knownParts(inst.Expr, &stands)
	if c.unsettled(inst.Expr) {
		return false
	}
	inst.Then, inst.Else, inst.Cases = nil, nil, nil
	head := []ir.Instruction{inst}
	diagnostics := c.analyzer().checkIRInstructions(c.typ, c.member, head, c.scope, c.base, c.source, c.model, c.constructability)
	diagnostics = append(diagnostics, c.analyzer().checkIRStatementContracts(c.typ, c.member, head, *c.scope, c.base, c.source, c.model)...)
	c.keep(slices.DeleteFunc(diagnostics, func(d diagnostic.Diagnostic) bool { return d.Severity != diagnostic.Error }))
	return len(c.p.out) > reports
}

// knownParts replaces the smallest parts that mention a missing type and have
// a known type.
func (c *missingTypeChecker) knownParts(expr ir.Expr, stands *int) ir.Expr {
	// A query result has a type only where it is used.
	if !c.unsettled(expr) || expr.Kind == ir.ExprSOQL {
		return expr
	}
	if expr.Left != nil {
		part := c.knownParts(*expr.Left, stands)
		expr.Left = &part
	}
	if expr.Right != nil && !strings.EqualFold(expr.Operator, "instanceof") {
		part := c.knownParts(*expr.Right, stands)
		expr.Right = &part
	}
	expr.Args = slices.Clone(expr.Args)
	for i := range expr.Args {
		expr.Args[i] = c.knownParts(expr.Args[i], stands)
	}
	expr.NamedArgs = slices.Clone(expr.NamedArgs)
	for i := range expr.NamedArgs {
		expr.NamedArgs[i].Expr = c.knownParts(expr.NamedArgs[i].Expr, stands)
	}
	if !c.unsettled(expr) {
		return expr
	}
	typeName := c.infer(expr)
	if typeName == "" || strings.EqualFold(typeName, missingTypeNull) || c.missing(typeName) != "" {
		return expr
	}
	*stands++
	name := fmt.Sprintf("glade_known_part_%d", *stands)
	c.scope.declare(name, typeName)
	return ir.Expr{Kind: ir.ExprVariable, Name: name, Pos: expr.Pos, TokenPos: expr.TokenPos}
}

func (c *missingTypeChecker) untouched(expr ir.Expr) (string, bool) {
	if c.isNull(expr) {
		return missingTypeNull, true
	}
	diagnostics := c.analyzer().checkIRExprVariables(c.typ, c.member, expr, c.scope, int(expr.TokenPos), c.base, c.source, c.model, c.constructability)
	diagnostics = slices.DeleteFunc(diagnostics, func(d diagnostic.Diagnostic) bool { return d.Severity != diagnostic.Error })
	c.keep(diagnostics)
	return c.infer(expr), len(diagnostics) == 0 && !c.queryProblem(expr)
}

// queryProblem reports whether a query inside the expression already failed.
func (c *missingTypeChecker) queryProblem(expr ir.Expr) bool {
	if expr.Kind == ir.ExprSOQL {
		// A problem of a subquery is placed at the name it rejects.
		start := c.base + int(expr.TokenPos)
		text, textStart := c.query(expr)
		return slices.ContainsFunc(c.p.prior[c.typ.File], func(d diagnostic.Diagnostic) bool {
			at := d.Range.Start.Offset
			return (at == start || at > start && at < textStart+len(text)) && missingTypeQueryProblem(d)
		})
	}
	return expr.Left != nil && c.queryProblem(*expr.Left) || expr.Right != nil && c.queryProblem(*expr.Right) || slices.ContainsFunc(expr.Args, c.queryProblem)
}

func (c *missingTypeChecker) evalVariable(expr ir.Expr) (string, bool) {
	if typeName, ok := missingTypeClassLiteral(expr.Name); ok {
		c.reportMissing(c.base+int(expr.TokenPos), typeName)
		return "", false
	}
	path := c.path(expr.Name, c.base+int(expr.TokenPos))
	if path.lost == 0 && !path.token && path.reached == len(path.segments) {
		return path.value, true
	}
	c.reportPath(path, len(path.segments)-1)
	return "", false
}

// reportPath names the part of a path whose type cannot be known: all but its
// last segment, or the whole receiver of a method call.
func (c *missingTypeChecker) reportPath(path missingTypePath, segments int) {
	if path.lost > 0 {
		c.reportAt(c.segment(path.offset, strings.Join(path.segments, "."), path.lost), "Variable does not exist: "+path.segments[path.lost])
		return
	}
	if path.token && path.reached == len(path.segments) && segments < path.reached {
		last := path.segments[len(path.segments)-1]
		c.reportAt(c.segment(path.offset, strings.Join(path.segments, "."), len(path.segments)-1), "Variable does not exist: "+last)
		return
	}
	c.reportAt(path.offset, "Variable does not exist: "+strings.Join(path.segments[:max(1, segments)], "."))
}

func (c *missingTypeChecker) evalUnary(expr ir.Expr) (string, bool) {
	value, ok := c.eval(*expr.Left)
	if !ok {
		return "", false
	}
	if c.missing(value) == "" {
		return c.ordinary(expr, value, "", nil)
	}
	switch expr.Operator {
	case "!":
		c.report(expr.TokenPos, "! operator can only be applied to boolean expressions")
	case "-", "+":
		c.report(expr.TokenPos, "Unary negation must use a numeric argument")
	}
	return "", false
}

func (c *missingTypeChecker) evalBinary(expr ir.Expr) (string, bool) {
	left, leftOK := c.eval(*expr.Left)
	if strings.EqualFold(expr.Operator, "instanceof") {
		if !leftOK {
			return "", false
		}
		if c.missing(expr.Right.Name) != "" {
			c.reportMissing(c.base+int(expr.TokenPos), expr.Right.Name)
			return "", false
		}
		if c.missing(left) != "" {
			display := missingTypeDisplay(left)
			c.report(expr.TokenPos, "Operation instanceof is always false since an instance of "+display+" is never an instance of "+missingTypeDisplay(expr.Right.Name))
			return "", false
		}
		return c.ordinary(expr, left, "", nil)
	}
	right, rightOK := c.eval(*expr.Right)
	if !leftOK || !rightOK {
		return "", false
	}
	if c.missing(left) == "" && c.missing(right) == "" {
		return c.ordinary(expr, left, right, nil)
	}
	message := ""
	switch expr.Operator {
	case "==", "!=", "===", "!==", "<>":
		if left == missingTypeNull || right == missingTypeNull || left == "" || right == "" || missingTypeEqual(left, right) {
			return "Boolean", true
		}
		message = "Comparison arguments must be compatible types: " + missingTypeDisplay(left) + ", " + missingTypeDisplay(right)
	case "<", ">", "<=", ">=":
		operand := left
		if c.missing(left) == "" {
			operand = right
		}
		message = "Inequality operator not allowed for this type: " + missingTypeDisplay(operand)
	case "&&", "||":
		message = "Logical operator can only be applied to Boolean"
	case "+":
		if strings.EqualFold(left, "String") || strings.EqualFold(right, "String") {
			return "String", true
		}
		message = "Arithmetic expressions must use numeric arguments"
	default:
		message = "Arithmetic expressions must use numeric arguments"
	}
	c.report(expr.TokenPos, message)
	return "", false
}

func (c *missingTypeChecker) evalAll(exprs []ir.Expr) ([]string, bool) {
	types, ok := make([]string, len(exprs)), true
	for i, expr := range exprs {
		value, valid := c.eval(expr)
		types[i] = value
		ok = ok && valid
	}
	return types, ok
}

func (c *missingTypeChecker) evalCall(expr ir.Expr) (string, bool) {
	head, name, tagged := strings.Cut(expr.Callee, ":")
	if !tagged && !strings.HasPrefix(head, "__") {
		if expr.Operator == "[]" || expr.Operator == "[]=" {
			return c.evalIndex(expr)
		}
		return c.evalMethod(expr, expr.Callee, false)
	}
	switch head {
	case "new", "newlit", "__newArray":
		return c.evalNew(expr, head, name)
	case "__cast":
		value, ok := c.eval(expr.Args[0])
		if !ok {
			return "", false
		}
		if c.missing(name) != "" {
			c.reportMissing(c.base+int(expr.TokenPos), name)
			return "", false
		}
		if c.missing(value) != "" {
			c.report(expr.TokenPos, "Incompatible types since an instance of "+missingTypeDisplay(value)+" is never an instance of "+missingTypeDisplay(name))
			return "", false
		}
		return c.ordinary(expr, "", "", []string{value})
	case "__field", "__safe_field":
		return c.evalField(expr)
	case "__assignField":
		target := ir.Expr{Kind: ir.ExprCall, Callee: "__field:" + name, Left: expr.Left, Pos: expr.FieldPos, FieldPos: expr.FieldPos, TokenPos: expr.TokenPos}
		return c.evalAssign(expr, target, expr.Args[0])
	case "__assign":
		return c.evalAssign(expr, ir.Expr{Kind: ir.ExprVariable, Name: name, TokenPos: expr.TokenPos}, expr.Args[0])
	case "__postfix", "__prefix":
		value, ok := c.eval(*expr.Left)
		if !ok {
			return "", false
		}
		if c.missing(value) == "" {
			return c.ordinary(expr, value, "", nil)
		}
		kind, at := "postfix", expr.OperatorPos
		if head == "__prefix" {
			kind, at = "prefix", expr.TokenPos
		}
		c.report(at, "Unary "+kind+" increment/decrement can only be applied to numeric expressions: "+missingTypeDisplay(value))
		return "", false
	case "__ternary", "__coalesce":
		return c.evalChoice(expr)
	case "__mapEntry":
		_, ok := c.evalAll(expr.Args)
		return "", ok
	case "__safe_call":
		return c.evalMethod(expr, name, true)
	}
	_, ok := c.evalAll(expr.Args)
	return c.infer(expr), ok
}

// evalAssign checks an assignment expression with its target as a read.
func (c *missingTypeChecker) evalAssign(expr, target, valueExpr ir.Expr) (string, bool) {
	targetType, targetOK := c.eval(target)
	value, valueOK := c.eval(valueExpr)
	if !targetOK || !valueOK {
		return "", false
	}
	before := len(c.p.out)
	if !c.assign(targetType, value, c.base+int(expr.TokenPos), "Illegal assignment") {
		return c.ordinaryAssign(expr, value)
	}
	return targetType, len(c.p.out) == before
}

func (c *missingTypeChecker) ordinaryAssign(expr ir.Expr, value string) (string, bool) {
	left := ""
	if expr.Left != nil {
		left = c.infer(*expr.Left)
	}
	args := []string{value}
	if len(expr.Args) == 2 {
		args = []string{c.infer(expr.Args[0]), value}
	}
	return c.ordinary(expr, left, "", args)
}

func (c *missingTypeChecker) evalIndex(expr ir.Expr) (string, bool) {
	get := ir.Expr{Kind: ir.ExprCall, Callee: "get", Operator: "[]", Left: expr.Left, Args: expr.Args[:1], TokenPos: expr.TokenPos}
	if expr.Operator == "[]=" && len(expr.Args) == 2 {
		return c.evalAssign(expr, get, expr.Args[1])
	}
	receiver, ok := c.eval(*expr.Left)
	index, indexOK := c.eval(expr.Args[0])
	if !ok || !indexOK {
		return "", false
	}
	if c.missing(receiver) == "" && c.missing(index) == "" {
		return c.ordinary(expr, receiver, "", []string{index})
	}
	if element, collection := queryBindCollectionElementType(receiver); collection {
		return element, true
	}
	return c.infer(get), true
}

func (c *missingTypeChecker) evalChoice(expr ir.Expr) (string, bool) {
	types, ok := c.evalAll(expr.Args)
	if !ok {
		return "", false
	}
	first, second := types[len(types)-2], types[len(types)-1]
	if condition := types[0]; expr.Callee == "__ternary" && condition != "" && condition != missingTypeNull && c.missing(condition) == "" && !strings.EqualFold(condition, "Boolean") {
		c.report(expr.Args[0].TokenPos, "Condition expression must be of type Boolean: "+missingTypeDisplay(condition))
		return "", false
	}
	switch {
	case c.missing(first) == "" && c.missing(second) == "":
		return c.ordinary(expr, "", "", types)
	case first == missingTypeNull:
		return second, true
	case second == missingTypeNull || first == "" || second == "" || missingTypeEqual(first, second):
		return first, true
	}
	if expr.Callee == "__ternary" {
		c.report(expr.TokenPos, "Incompatible types in ternary operator: "+missingTypeDisplay(second)+", "+missingTypeDisplay(first))
	}
	return "", false
}

func (c *missingTypeChecker) evalNew(expr ir.Expr, head, typeName string) (string, bool) {
	missing := c.missing(typeName)
	base, params := semaGenericBaseAndArgs(typeName)
	if missing != "" && len(params) == 0 && !strings.HasSuffix(strings.TrimSpace(typeName), "[]") {
		c.reportMissing(c.base+int(expr.TokenPos), typeName)
		return "", false
	}
	if missing != "" {
		ok := true
		if head != "new" {
			c.reportMissing(c.base+int(expr.TokenPos), typeName)
		}
		_, ok = c.evalAll(expr.Args)
		if head == "new" && ok {
			c.reportMissing(c.base+int(expr.TokenPos), typeName)
		}
		return "", false
	}
	if len(expr.NamedArgs) > 0 {
		return c.evalNamedArguments(expr, typeName)
	}
	if head == "newlit" {
		return c.evalLiteral(expr, base, params, typeName)
	}
	types, ok := c.evalAll(expr.Args)
	if !ok {
		return "", false
	}
	if head == "new" {
		if valid, ours := c.construct(typeName, types, expr.Args, expr.TokenPos); ours {
			return typeName, valid
		}
	}
	if slices.ContainsFunc(types, func(arg string) bool { return c.missing(arg) != "" }) {
		return typeName, true
	}
	return c.ordinary(expr, "", "", types)
}

// evalNamedArguments checks the values that use a missing type and leaves the
// field names and other values to the ordinary constructor check.
func (c *missingTypeChecker) evalNamedArguments(expr ir.Expr, typeName string) (string, bool) {
	c.scope.push()
	defer c.scope.pop()
	rest, ok := expr, true
	rest.NamedArgs = slices.Clone(expr.NamedArgs)
	for i, named := range expr.NamedArgs {
		if !c.mentions(named.Expr) {
			continue
		}
		value, valid := c.eval(named.Expr)
		ok = ok && valid
		if valid && !c.unsettled(named.Expr) {
			continue
		}
		rest.NamedArgs[i].Expr = ir.Expr{Kind: ir.ExprLiteral, Value: "null"}
		if valid && value != "" && value != missingTypeNull && c.missing(value) == "" {
			stand := fmt.Sprintf("glade_known_field_%d", i)
			c.scope.declare(stand, value)
			rest.NamedArgs[i].Expr = ir.Expr{Kind: ir.ExprVariable, Name: stand, Pos: named.Expr.Pos, TokenPos: named.Expr.TokenPos}
		}
		if valid && c.missing(value) != "" {
			field, _ := semaResolveFieldPath(c.model, typeName, named.Name)
			ok = false
			if field.member.Type != "" {
				c.report(expr.TokenPos, "Illegal assignment from "+missingTypeDisplay(value)+" to "+missingTypeDisplay(field.member.Type))
			}
		}
	}
	_, restOK := c.untouched(rest)
	return typeName, ok && restOK
}

func (c *missingTypeChecker) evalLiteral(expr ir.Expr, base string, params []string, typeName string) (string, bool) {
	ok := true
	types := make([]string, len(expr.Args))
	rest := expr
	rest.Args = slices.Clone(expr.Args)
	c.scope.push()
	defer c.scope.pop()
	for i, arg := range expr.Args {
		if arg.Callee == "__mapEntry" && len(arg.Args) == 2 && len(params) == 2 {
			entry, valid := c.evalAll(arg.Args)
			ok = ok && valid
			rest.Args[i].Args = slices.Clone(arg.Args)
			for j, kind := range []string{"key", "value"} {
				if valid && c.missing(entry[j]) != "" {
					ok = false
					c.report(arg.Args[j].TokenPos, "Invalid "+kind+" type "+missingTypeDisplay(entry[j])+" for "+missingTypeDisplay(params[j]))
				}
				if valid && c.unsettled(arg.Args[j]) {
					stand := fmt.Sprintf("glade_known_entry_%d_%d", i, j)
					c.scope.declare(stand, entry[j])
					rest.Args[i].Args[j] = ir.Expr{Kind: ir.ExprVariable, Name: stand, Pos: arg.Args[j].Pos, TokenPos: arg.Args[j].TokenPos}
				}
			}
			continue
		}
		value, valid := c.eval(arg)
		if valid && c.missing(value) != "" {
			expected := typeName
			if len(params) == 1 {
				expected = params[0]
			}
			c.report(expr.TokenPos, "Initial expression is of incorrect type, expected: "+missingTypeDisplay(expected)+" but was: "+missingTypeDisplay(value))
			return "", false
		}
		types[i] = value
		ok = ok && valid
	}
	if !ok {
		return "", false
	}
	return c.ordinary(rest, "", "", types)
}

// fieldType is the type of a field read through a call, index or constructor.
func (c *missingTypeChecker) fieldType(expr ir.Expr, field string) string {
	if expr.Left == nil {
		return ""
	}
	owner := c.infer(*expr.Left)
	if owner == "" || c.missing(owner) != "" {
		return owner
	}
	resolved, ok := semaResolveFieldPath(c.model, owner, field)
	if !ok {
		return ""
	}
	return resolved.member.Type
}

// fieldGroup splits a field chain into the expression it starts from and the
// plain field names after it. A safe navigation starts a new group.
func missingTypeFieldGroup(expr ir.Expr) (base ir.Expr, names []string, positions []int) {
	for {
		field, plain := strings.CutPrefix(expr.Callee, "__field:")
		safe := false
		if !plain {
			field, safe = strings.CutPrefix(expr.Callee, "__safe_field:")
		}
		if expr.Kind != ir.ExprCall || !plain && !safe || expr.Left == nil {
			break
		}
		names = append(names, field)
		positions = append(positions, expr.FieldPos)
		expr = *expr.Left
		if safe {
			break
		}
	}
	slices.Reverse(names)
	slices.Reverse(positions)
	return expr, names, positions
}

// evalField types a field chain after an expression. value is false for a
// method receiver, which reports every name of the chain.
func (c *missingTypeChecker) evalGroup(expr ir.Expr, value bool) (string, bool) {
	base, names, positions := missingTypeFieldGroup(expr)
	owner, ok := c.eval(base)
	if !ok {
		return "", false
	}
	reached := -1
	if c.missing(owner) != "" {
		reached = 0
	}
	for i := 0; reached < 0 && i < len(names); i++ {
		resolved, found := semaResolveFieldPath(c.model, owner, names[i])
		if !found && c.missingParent(owner) {
			c.reportAt(c.base+positions[i], "Variable does not exist: "+names[i])
			return "", false
		}
		if !found {
			if c.mentions(base) {
				return c.infer(expr), true
			}
			return c.untouched(expr)
		}
		owner = resolved.member.Type
		if c.missing(owner) != "" {
			reached = i + 1
		}
	}
	if reached < 0 || reached == len(names) && value {
		return owner, true
	}
	shown := len(names)
	if value && shown > 1 {
		shown--
	}
	c.reportAt(c.base+positions[0], "Variable does not exist: "+strings.Join(names[:shown], "."))
	return "", false
}

func (c *missingTypeChecker) evalField(expr ir.Expr) (string, bool) { return c.evalGroup(expr, true) }

// missingTypeMethod is one declared overload with its types resolved in its
// owner.
type missingTypeMethod struct {
	params  []string
	returns string
}

func (c *missingTypeChecker) resolveMember(owner string, member typesys.MemberSymbol) missingTypeMethod {
	method := missingTypeMethod{returns: resolveNestedTypeReference(c.model, owner, member.Type)}
	for _, param := range member.Parameters {
		method.params = append(method.params, resolveNestedTypeReference(c.model, owner, param.Type))
	}
	return method
}

// methods returns the overloads of a project class and whether the class and
// its parents are project source.
func (c *missingTypeChecker) methods(owner, method string, arity int) (out []missingTypeMethod, project bool) {
	seen := make(map[string]bool)
	for owner != "" && !seen[normalizeName(owner)] {
		seen[normalizeName(owner)] = true
		members, _, ok := semaLookupTypeMembers(c.model, owner)
		if !ok || members.platform || members.sobject {
			return out, project
		}
		project = true
		for _, member := range members.methods[normalizeName(method)] {
			if len(member.Parameters) == arity {
				out = append(out, c.resolveMember(members.name, member))
			}
		}
		if members.superClass == "" {
			break
		}
		owner = resolveNestedTypeReference(c.model, members.name, members.superClass)
	}
	return out, project
}

// missingParent reports whether a project class extends a missing type.
func (c *missingTypeChecker) missingParent(owner string) bool {
	seen := make(map[string]bool)
	for owner != "" && !seen[normalizeName(owner)] {
		seen[normalizeName(owner)] = true
		members, _, ok := semaLookupTypeMembers(c.model, owner)
		if !ok || members.platform || members.superClass == "" {
			return false
		}
		if name := c.p.missingIn(members.name, members.superClass, c.model); name != "" {
			return !c.p.ofAbsentPackageClass(name) // absentTypeDiagnostics reads those
		}
		owner = resolveNestedTypeReference(c.model, members.name, members.superClass)
	}
	return false
}

// unqualified returns the overloads an unqualified call can reach: the class,
// its parents, and the enclosing class.
func (c *missingTypeChecker) unqualified(method string, arity int) []missingTypeMethod {
	owner := c.typ.Name
	for {
		candidates, _ := c.methods(owner, method, arity)
		dot := strings.LastIndexByte(owner, '.')
		if len(candidates) > 0 || dot < 0 {
			return candidates
		}
		owner = owner[:dot]
	}
}

func (c *missingTypeChecker) constructorOwner(callee string) string {
	if strings.EqualFold(callee, "super") {
		return resolveNestedTypeReference(c.model, c.typ.Name, c.typ.SuperClass)
	}
	return c.typ.Name
}

func (c *missingTypeChecker) constructors(owner string, arity int) (out []missingTypeMethod) {
	members, _, ok := semaLookupTypeMembers(c.model, resolveNestedTypeReference(c.model, c.typ.Name, owner))
	if !ok || members.platform || members.sobject {
		return nil
	}
	for _, member := range members.constructors {
		if len(member.Parameters) == arity {
			member.Type = ""
			out = append(out, c.resolveMember(members.name, member))
		}
	}
	return out
}

// construct reports a constructor call no declared constructor accepts. ours
// is false when neither the arguments nor the constructors use a missing type.
func (c *missingTypeChecker) construct(owner string, args []string, exprs []ir.Expr, at int32) (valid, ours bool) {
	candidates := c.constructors(owner, len(args))
	if !slices.ContainsFunc(args, func(arg string) bool { return c.missing(arg) != "" }) && !slices.ContainsFunc(candidates, c.signatureMissing) && (len(candidates) > 0 || !c.undefinedConstructor(owner, len(args))) {
		return true, false
	}
	if matched, _ := c.match(candidates, args, exprs); len(matched) > 0 {
		return true, true
	}
	c.report(at, "Constructor not defined: ["+missingTypeDisplay(resolveNestedTypeReference(c.model, c.typ.Name, owner))+"].<Constructor>("+missingTypeArguments(args)+")")
	return false, true
}

func missingTypeArguments(args []string) string {
	shown := make([]string, len(args))
	for i, arg := range args {
		if shown[i] = missingTypeDisplay(arg); arg == "" {
			shown[i] = "Object"
		}
	}
	return strings.Join(shown, ", ")
}

// match returns the overloads that accept the arguments and whether a null
// argument leaves more than one missing parameter type open.
func (c *missingTypeChecker) match(candidates []missingTypeMethod, args []string, exprs []ir.Expr) ([]missingTypeMethod, bool) {
	var matched []missingTypeMethod
	ambiguous := false
	for _, candidate := range candidates {
		accepted := true
		for i, param := range candidate.params {
			switch {
			case args[i] == missingTypeNull || args[i] == "" || param == "":
			case c.missing(param) != "" || c.missing(args[i]) != "":
				accepted = accepted && missingTypeEqual(param, args[i])
			default:
				accepted = accepted && (semaMemoAssignable(param, args[i], c.model) || c.queryRecord(exprs, i, args[i], param))
			}
		}
		if !accepted {
			continue
		}
		for i, param := range candidate.params {
			for _, other := range matched {
				ambiguous = ambiguous || args[i] == missingTypeNull && (c.missing(param) != "" || c.missing(other.params[i]) != "") && !missingTypeEqual(param, other.params[i])
			}
		}
		matched = append(matched, candidate)
	}
	return matched, ambiguous
}

// queryRecord reports a query in square brackets passed where one record is
// expected.
func (c *missingTypeChecker) queryRecord(exprs []ir.Expr, i int, arg, param string) bool {
	if i >= len(exprs) || exprs[i].Kind != ir.ExprSOQL {
		return false
	}
	base, params := semaGenericBaseAndArgs(arg)
	return strings.EqualFold(base, "List") && len(params) == 1 && semaMemoAssignable(param, params[0], c.model)
}

// receiver types the qualifier of a dotted call. static is true when it names
// a type and not a value.
func (c *missingTypeChecker) bound(name string) bool {
	_, bound := c.scope.lookup(name)
	return bound
}

func (c *missingTypeChecker) receiver(name string) (string, bool) {
	root, _, _ := strings.Cut(name, ".")
	if _, bound := c.scope.lookup(root); bound || strings.EqualFold(root, "this") || strings.EqualFold(root, "super") {
		if strings.EqualFold(name, "this") {
			return c.typ.Name, false
		}
		if strings.EqualFold(name, "super") {
			return c.constructorOwner(name), false
		}
		return c.infer(ir.Expr{Kind: ir.ExprVariable, Name: name}), false
	}
	resolved := resolveNestedTypeReference(c.model, c.typ.Name, name)
	if _, _, ok := semaLookupTypeMembers(c.model, resolved); ok {
		return resolved, true
	}
	return c.infer(ir.Expr{Kind: ir.ExprVariable, Name: name}), false
}

func (c *missingTypeChecker) evalMethod(expr ir.Expr, callee string, safe bool) (string, bool) {
	method, owner, ok := callee, "", true
	var candidates []missingTypeMethod
	switch dot := strings.LastIndexByte(callee, '.'); {
	case expr.Left != nil:
		owner, ok = c.evalReceiver(*expr.Left)
		if ok && safe && c.missing(owner) != "" {
			// A safe call keeps the members of a collection of the type.
			if _, params := semaGenericBaseAndArgs(owner); len(params) > 0 {
				_, argsOK := c.evalAll(expr.Args)
				return c.infer(expr), argsOK
			}
		}
	case dot >= 0:
		if root, _, _ := strings.Cut(callee, "."); c.p.ofAbsentPackageClass(callee[:dot]) && !c.bound(root) && c.missing(callee[:dot]) != "" {
			c.report(expr.TokenPos, "Variable does not exist: "+callee[:dot])
			c.evalAll(expr.Args)
			return "", false
		}
		path := c.path(callee[:dot], c.base+int(expr.TokenPos))
		if typeName, ok := missingTypeClassLiteral(callee[:dot]); ok && path.reached > 0 && path.token {
			c.report(expr.TokenPos, "Invalid type: "+typeName)
			c.evalAll(expr.Args)
			return "", false
		}
		if path.reached > 0 {
			c.reportPath(path, len(path.segments))
			c.evalAll(expr.Args)
			return "", false
		}
		owner, _ = c.receiver(callee[:dot])
		method = callee[dot+1:]
	case strings.EqualFold(callee, "this") || strings.EqualFold(callee, "super"):
		args, argsOK := c.evalAll(expr.Args)
		if !argsOK {
			return "", false
		}
		if valid, ours := c.construct(c.constructorOwner(callee), args, expr.Args, expr.TokenPos); ours {
			return "", valid
		}
		return c.ordinary(expr, "", "", args)
	default:
		owner = c.typ.Name
	}
	args, argsOK := c.evalAll(expr.Args)
	if !ok || !argsOK {
		return "", false
	}
	if expr.Left == nil && method == callee {
		candidates = c.unqualified(method, len(args))
	} else {
		candidates, _ = c.methods(owner, method, len(args))
	}
	uses := c.missing(owner) != "" || slices.ContainsFunc(args, func(arg string) bool { return c.missing(arg) != "" }) || slices.ContainsFunc(candidates, c.signatureMissing) ||
		len(candidates) == 0 && c.missingParent(owner)
	at := int32(expr.Pos)
	problem := "Method does not exist or incorrect signature"
	if !uses {
		start := c.base + int(expr.TokenPos)
		if slices.ContainsFunc(c.p.prior[c.typ.File], func(d diagnostic.Diagnostic) bool {
			if d.Range.Start.Offset == c.base+int(at) && strings.HasPrefix(d.NativeMessage, problem+": void "+method+"(") {
				return true // absentTypeDiagnostics already worded it.
			}
			return d.Code == "GLADESEMA008" && d.Range.Start.Offset == start && (strings.HasSuffix(d.Message, "."+method+`"`) || strings.HasSuffix(d.Message, `"`+method+`"`))
		}) && owner != "" && !slices.Contains(args, "") {
			c.report(at, problem+": void "+method+"("+missingTypeArguments(args)+") from the type "+c.ownerDisplay(owner))
			return "", false
		}
		return c.ordinary(expr, owner, "", args)
	}
	if matched, ambiguous := c.match(candidates, args, expr.Args); ambiguous {
		c.report(at, "Ambiguous method signature: void "+method+"("+missingTypeArguments(args)+")")
		return "", false
	} else if len(matched) > 0 {
		returns := matched[0].returns
		for _, candidate := range matched {
			if slices.EqualFunc(candidate.params, args, missingTypeEqual) {
				returns = candidate.returns
			}
		}
		if c.missing(returns) == "" {
			return returns, true
		}
	}
	c.report(at, problem+": void "+method+"("+missingTypeArguments(args)+") from the type "+c.ownerDisplay(owner))
	return "", false
}

func (c *missingTypeChecker) evalReceiver(expr ir.Expr) (string, bool) {
	if strings.HasPrefix(expr.Callee, "__field:") || strings.HasPrefix(expr.Callee, "__safe_field:") {
		if !c.mentions(expr) {
			return c.untouched(expr)
		}
		return c.evalGroup(expr, false)
	}
	return c.eval(expr)
}

// ownerDisplay spells the class of a rejected call. Most System classes carry
// their namespace.
func (c *missingTypeChecker) ownerDisplay(owner string) string {
	owner = missingTypeDisplay(owner)
	if c.missing(owner) != "" || strings.ContainsAny(owner, ".<") {
		return owner
	}
	members, _, ok := semaLookupTypeMembers(c.model, owner)
	if !ok || !members.platform || members.sobject {
		return owner
	}
	if members.name != "" {
		owner = missingTypeDisplay(members.name)
	}
	switch normalizeName(owner) {
	case "string", "integer", "long", "decimal", "double", "boolean", "date", "datetime", "time", "id", "blob", "object",
		"system", "database", "approval", "eventbus", "schema", "sobject":
		return owner
	}
	if strings.Contains(owner, ".") {
		return owner
	}
	return "System." + owner
}

// query returns the text of a bracketed query and its first byte's offset.
func (c *missingTypeChecker) query(expr ir.Expr) (string, int) {
	start := c.base + int(expr.TokenPos)
	if start < 0 || start >= len(c.source) || c.source[start] != '[' {
		return "", start
	}
	masked := maskSemaBindingText(c.source[start:], newSemaCodeSpans(c.source[start:]))
	depth := 0
	for i := 0; i < len(masked); i++ {
		switch masked[i] {
		case '[':
			depth++
		case ']':
			if depth--; depth == 0 {
				return c.source[start+1 : start+i], start + 1
			}
		}
	}
	return "", start
}

type missingTypeBind struct {
	expr   ir.Expr
	base   int
	column string
}

func (c *missingTypeChecker) binds(expr ir.Expr) []missingTypeBind {
	text, start := c.query(expr)
	if text == "" {
		return nil
	}
	found, err := soql.InlineBindExpressions(text)
	if err != nil {
		return nil
	}
	var out []missingTypeBind
	for _, bind := range found {
		at := bind.Offset + 1
		for at < len(text) && strings.IndexByte(" \t\r\n\f", text[at]) >= 0 {
			at++
		}
		compiled, err := vm.CompileSOQLBindExpression(bind.Text)
		if err != nil || !strings.HasPrefix(text[at:], bind.Text) {
			continue
		}
		column := ""
		if match := missingTypeBindColumn.FindStringSubmatch(text[:bind.Offset]); match != nil {
			column = match[1]
		}
		out = append(out, missingTypeBind{expr: compiled, base: start + at, column: column})
	}
	return out
}

func (c *missingTypeChecker) queryObject(expr ir.Expr) string {
	if strings.EqualFold(strings.TrimSpace(expr.Value)[:min(4, len(strings.TrimSpace(expr.Value)))], "FIND") {
		return ""
	}
	query, err := soql.ParseInline(expr.Value)
	if err != nil {
		return ""
	}
	return query.Object
}

// soslObject returns the first missing object a FIND query returns.
func (c *missingTypeChecker) soslObject(expr ir.Expr) string {
	value := strings.TrimSpace(expr.Value)
	if len(value) < 4 || !strings.EqualFold(value[:4], "FIND") {
		return ""
	}
	match := missingTypeSOSLReturning.FindStringSubmatch(maskSemaBindingText(value, newSemaCodeSpans(value)))
	if match == nil {
		return ""
	}
	depth, start := 0, 0
	list := match[1] + ","
	for i := 0; i < len(list); i++ {
		switch list[i] {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				item := strings.TrimSpace(list[start:i])
				if end := strings.IndexFunc(item, func(r rune) bool { return r > 127 || !isSemaIdentifierChar(byte(r)) }); end >= 0 {
					item = item[:end]
				}
				if item != "" && c.p.rejectedObject(item, c.model) {
					return item
				}
				start = i + 1
			}
		}
	}
	return ""
}

// semiJoinObject returns the first missing object a semi-join selects from.
func (c *missingTypeChecker) semiJoinObject(expr ir.Expr) string {
	if c.soslObject(expr) != "" {
		return ""
	}
	query, err := soql.ParseInline(expr.Value)
	if err != nil || query.Where == nil {
		return ""
	}
	var find func(condition soql.Condition) string
	find = func(condition soql.Condition) string {
		if sub := condition.Subquery; sub != nil {
			if c.p.rejectedObject(sub.Object, c.model) {
				return sub.Object
			}
			if sub.Where != nil {
				return find(*sub.Where)
			}
		}
		for _, child := range slices.Concat(condition.And, condition.Or) {
			if name := find(child); name != "" {
				return name
			}
		}
		return ""
	}
	return find(*query.Where)
}

func (c *missingTypeChecker) at(base int, run func()) {
	previous := c.base
	c.base = base
	run()
	c.base = previous
}

func (c *missingTypeChecker) queryMentions(expr ir.Expr) bool {
	if c.settled && c.checkedQueries[c.base+int(expr.TokenPos)] {
		return false
	}
	if object := c.queryObject(expr); object != "" && c.p.rejectedObject(object, c.model) || c.soslObject(expr) != "" || c.semiJoinObject(expr) != "" {
		c.p.names.other = true // only this pass reads every object and bind of a query
		return true
	}
	mentioned := false
	for _, bind := range c.binds(expr) {
		c.at(bind.base, func() { mentioned = c.mentions(bind.expr) || mentioned })
	}
	if mentioned {
		c.p.names.other = true
	}
	return mentioned
}

// evalQuery checks the binds first, then the queried object, then the types
// of the bound values.
func (c *missingTypeChecker) evalQuery(expr ir.Expr) (string, bool) {
	start := c.base + int(expr.TokenPos)
	text, textStart := c.query(expr)
	fail := func() (string, bool) {
		c.p.dropped[c.typ.File] = append(c.p.dropped[c.typ.File], [2]int{start, textStart + len(text) + 1})
		return "", false
	}
	object, ok := c.queryObject(expr), true
	mismatch := ""
	for _, bind := range c.binds(expr) {
		value, valid := "", true
		c.at(bind.base, func() { value, valid = c.eval(bind.expr) })
		ok = ok && valid
		if element, collection := queryBindCollectionElementType(value); collection {
			value = element
		}
		if valid && mismatch == "" && c.missing(value) != "" {
			column := "Id"
			if field, found := semaResolveFieldPath(c.model, object, bind.column); found && field.member.Type != "" {
				column = field.member.Type
			}
			mismatch = "Invalid bind expression type of " + missingTypeDisplay(value) + " for column of type " + missingTypeDisplay(column)
		}
	}
	if !ok {
		return fail()
	}
	if object != "" && c.p.rejectedObject(object, c.model) {
		c.reportAt(start, "Invalid type: Schema."+missingTypeUnqualified(object))
		return fail()
	}
	if name := c.soslObject(expr); name != "" {
		// The returned objects are checked in order: a missing column of an
		// earlier one is the problem of the search.
		if slices.ContainsFunc(c.p.prior[c.typ.File], func(d diagnostic.Diagnostic) bool {
			at := d.Range.Start.Offset
			return at >= start && at <= textStart+len(text) && missingTypeQueryProblem(d) && !missingTypeQueryObject.MatchString(d.Message)
		}) {
			return "", false
		}
		c.reportAt(start, soql.MissingObjectMessage(strings.ToLower(name)))
		return fail()
	}
	if name := c.semiJoinObject(expr); name != "" {
		message := soql.MissingObjectMessage(name)
		if at := regexp.MustCompile(`(?i)\bFROM\s+` + regexp.QuoteMeta(name) + `\b`).FindStringIndex(text); at != nil && !strings.ContainsAny(text, "\r\n") {
			message = nativeQueryProblemText(text, text, at[1]-len(name), message)
		}
		c.reportAt(start, message)
		return fail()
	}
	if mismatch != "" {
		c.reportAt(start, mismatch)
		return fail()
	}
	if c.queryProblem(expr) {
		return c.infer(expr), false
	}
	if c.checkedQueries == nil {
		c.checkedQueries = map[int]bool{}
	}
	c.checkedQueries[start] = true
	return c.infer(expr), true
}
