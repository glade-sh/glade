package sema

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/sosl"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func (a *Analyzer) checkTriggers(index typesys.Index) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	for _, trigger := range index.Triggers {
		if trigger.Dependency {
			continue
		}
		diagnostics = append(diagnostics, triggerEventDiagnostics(trigger)...)
		if trigger.ObjectName == "" {
			continue
		}
		if !a.hasKnown(trigger.ObjectName) {
			item := diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "GLADESEMA001",
				Message:  fmt.Sprintf("trigger %q references unknown SObject %q", trigger.Name, trigger.ObjectName),
				File:     trigger.File,
				Range:    &trigger.Range,
			}
			if strings.HasSuffix(normalizeName(trigger.ObjectName), "__changeevent") {
				// Native deploy reports an unresolved custom change event on
				// the trigger identifier in the declaration.
				item.NativeMessage = "Invalid type: Schema." + trigger.ObjectName
				if source, ok := a.sources.normalizedForTrigger(trigger); ok {
					start := semaQueryStart(source, trigger.Range.Start.Offset+len("trigger"))
					end := start + len(trigger.Name)
					if end <= len(source) && source[start:end] == trigger.Name {
						item.Range = semaRange(source, start, end)
						item.HasNativeTokenRange = true
					}
				}
			}
			diagnostics = append(diagnostics, item)
			continue
		}
		if supported, known := triggerObjectSupportsTriggers(index, trigger.ObjectName); known && !supported {
			diagnostics = append(diagnostics, diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "GLADESEMA029",
				Message:  fmt.Sprintf("trigger %q targets SObject %q, which does not support triggers", trigger.Name, trigger.ObjectName),
				File:     trigger.File,
				Range:    &trigger.Range,
			})
		}
	}
	return diagnostics
}

func triggerEventDiagnostics(trigger typesys.TriggerSymbol) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	seen := make(map[string]bool, len(trigger.Events))
	for _, event := range trigger.Events {
		canonical := normalizeTriggerEvent(event)
		if canonical == "" {
			continue
		}
		if !seen[canonical] {
			seen[canonical] = true
			continue
		}
		diagnostics = append(diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESEMA030",
			Message:  fmt.Sprintf("trigger %q declares duplicate event %q", trigger.Name, event),
			File:     trigger.File,
			Range:    &trigger.Range,
		})
	}
	return diagnostics
}

func normalizeTriggerEvent(event string) string {
	var canonical strings.Builder
	for _, r := range strings.ToLower(event) {
		if unicode.IsSpace(r) {
			continue
		}
		canonical.WriteRune(r)
	}
	return canonical.String()
}

// triggerObjectSupportsTriggers reports describe-provided trigger capability.
// Project metadata never states the flag, so an object without describe
// evidence stays allowed.
func triggerObjectSupportsTriggers(index typesys.Index, objectName string) (supported, known bool) {
	for _, object := range index.Objects {
		if !strings.EqualFold(object.Name, objectName) {
			continue
		}
		if supported, known := object.SupportsTriggers(); known {
			return supported, true
		}
		break
	}
	return storage.StandardObjectTriggerable(objectName)
}
func (a *Analyzer) checkMemberTypes(index typesys.Index, model *semaTypeMemberView) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	named := a.namedApexSourceAnalyzer()
	for _, typ := range index.Types {
		if skipProjectDiagnosticType(typ) {
			continue
		}
		// Native named classes and interfaces accept the named-source reference
		// object types in field, property, return and collection signatures.
		analyzer := a
		if semaNamedApexSourceType(typ) {
			analyzer = named
		}
		declarationModel := paginationDeclarationView(model, &index, typ)
		// namespace_external_positions ExtExtendsV035/ExtImplementsV035: a
		// qualified supertype under a closed namespace that names no type is
		// Invalid type, like every other type position.
		supertypes := make([]string, 0, 1+len(typ.Interfaces))
		supertypes = append(supertypes, typ.SuperClass)
		supertypes = append(supertypes, typ.Interfaces...)
		for _, supertype := range supertypes {
			for _, ref := range extractTypeNames(supertype) {
				if !strings.Contains(ref, ".") || !analyzer.qualifiedTypeMissRejected(typ.Name, ref, model, false) {
					continue
				}
				diagnostics = append(diagnostics, diagnostic.Diagnostic{
					Severity:      diagnostic.Error,
					Code:          "GLADESEMA006",
					Message:       "Invalid type: " + ref,
					NativeMessage: "Invalid type: " + ref,
					File:          typ.File,
					Range:         &typ.Range,
				})
			}
		}
		for _, member := range typ.Members {
			if member.Type == "" || member.Type == "void" {
				continue
			}
			if member.Kind == apexast.DeclarationField {
				if message := semaCommerceContractVisibilityMessage(typ, member, member.Type, model); message != "" {
					diagnostics = append(diagnostics, nestedTypeVisibilityDiagnostic(typ, message, &member.Range))
					continue
				}
			}
			if message, hidden := analyzer.nestedTypeVisibilityMessage(model, typ, member.Type); hidden {
				rng := &member.Range
				source, ok := a.sources.normalizedForType(typ)
				if ok {
					rng = nestedTypeVisibilityMemberRange(source, member)
				}
				d := nestedTypeVisibilityDiagnostic(typ, message, rng)
				if *rng != member.Range {
					d = atNativeToken(typ, d, source, rng.Start.Offset)
				}
				diagnostics = append(diagnostics, d)
			}
			rejectedField := member.Kind == apexast.DeclarationField && analyzer.rejectsUndeclaredCustomObject(typ, member.Type, model, false, 50)
			for _, ref := range extractTypeNames(member.Type) {
				if !rejectedField && semaTypePositionKnownAtVersion(analyzer, declarationModel, typ.Name, ref, typ.EffectiveAPIVersion) {
					continue
				}
				rng := &member.Range
				hasNativeTypeRange := false
				if rejectedField {
					if positions, ok := a.sources.declarationPositionsForType(typ); ok {
						if typeRange := positions.fieldTypeRange(member.Range.Start.Offset, ref); typeRange != nil {
							rng = typeRange
							hasNativeTypeRange = true
						}
					}
				}
				nativeMessage := "Invalid type: " + ref
				if semaNamedApexSourceType(typ) && semaCommercePricingUnavailable(typ.EffectiveAPIVersion, normalizeName(ref), declarationModel) {
					nativeMessage = "Type is not visible: " + ref
				}
				copies := 1
				if !rejectedField && analyzer.standardObjectAbsentFromDeclaredShape(model, typ.Name, ref) {
					// standard_object_shape_compile/org.tsv named N12 and H04 (field at its
					// type), N14 (return type at the method name), N15 (a property at its
					// name, once per accessor).
					if source, ok := a.sources.normalizedForType(typ); ok {
						rng = nestedTypeVisibilityMemberRange(source, member)
						hasNativeTypeRange = member.Kind == apexast.DeclarationField
						if member.Kind == apexast.DeclarationProperty && len(member.Accessors) > 1 {
							copies = len(member.Accessors)
						}
					}
				}
				for range copies {
					diagnostics = append(diagnostics, diagnostic.Diagnostic{
						Severity:            diagnostic.Error,
						Code:                "GLADESEMA002",
						Message:             fmt.Sprintf("%s %q references unknown type %q", member.Kind, member.Name, ref),
						NativeMessage:       nativeMessage,
						File:                typ.File,
						Range:               rng,
						HasNativeTokenRange: hasNativeTypeRange,
					})
				}
			}
		}
	}
	return diagnostics
}

// DiagnosticsWithSharedFieldTypesCollapsed copies diagnostics in order, keeping
// one error per rejected field type token. Analysis keeps an error for each
// field declared with the type, even when the fields share one declaration.
func DiagnosticsWithSharedFieldTypesCollapsed(diagnostics []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	type fieldTypeToken struct {
		file, problem string
		span          diagnostic.Range
	}
	seen := make(map[fieldTypeToken]bool)
	presented := make([]diagnostic.Diagnostic, 0, len(diagnostics))
	for _, d := range diagnostics {
		if d.Code == "GLADESEMA002" && d.HasNativeTokenRange && !d.NativeRow && d.Range != nil {
			key := fieldTypeToken{d.File, d.NativeMessage, *d.Range}
			if seen[key] {
				continue
			}
			seen[key] = true
		}
		presented = append(presented, d)
	}
	return presented
}

func (a *Analyzer) checkMethodParameters(index typesys.Index, model *semaTypeMemberView) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	named := a.namedApexSourceAnalyzer()
	for _, typ := range index.Types {
		if skipProjectDiagnosticType(typ) {
			continue
		}
		analyzer := a
		if semaNamedApexSourceType(typ) {
			analyzer = named
		}
		declarationModel := paginationDeclarationView(model, &index, typ)
		for _, member := range typ.Members {
			if member.Kind != apexast.DeclarationMethod && member.Kind != apexast.DeclarationConstructor {
				continue
			}
			for _, param := range member.Parameters {
				if message, hidden := analyzer.nestedTypeVisibilityMessage(model, typ, param.Type); hidden {
					rng := &param.Range
					source, ok := a.sources.normalizedForType(typ)
					if ok {
						rng = nestedParameterRange(source, param)
					}
					d := nestedTypeVisibilityDiagnostic(typ, message, rng)
					if *rng != param.Range {
						d = atNativeToken(typ, d, source, rng.Start.Offset)
					}
					diagnostics = append(diagnostics, d)
				}
				for _, ref := range extractTypeNames(param.Type) {
					if semaTypePositionKnownAtVersion(analyzer, declarationModel, typ.Name, ref, typ.EffectiveAPIVersion) {
						continue
					}
					item := diagnostic.Diagnostic{
						Severity: diagnostic.Error,
						Code:     "GLADESEMA004",
						Message:  fmt.Sprintf("%s %q parameter %q references unknown type %q", member.Kind, member.Name, param.Name, ref),
						File:     typ.File,
						Range:    &param.Range,
					}
					// Captured reference-only parameter rejections (named-org.tsv).
					crossNamespace := semaCrossNamespaceSourceMismatch(analyzer, model, typ.Name, ref) || analyzer.qualifiedTypeMissRejected(typ.Name, ref, model, false) || semaCompleteDependencyNestedMiss(analyzer, model, ref) || (!index.Subset && semaClosedSourceTypeMiss(analyzer, model, typ.Name, ref))
					absentFromShape := analyzer.standardObjectAbsentFromDeclaredShape(model, typ.Name, ref)
					if storage.IsReferenceOnlyStandardObject(ref) || crossNamespace || absentFromShape {
						item.NativeMessage = "Invalid type: " + ref
						if crossNamespace || absentFromShape {
							item.Message = item.NativeMessage
						}
						if absentFromShape {
							// standard_object_shape_compile/org.tsv named N13 and H05: a
							// parameter of an absent standard object reports at its name.
							if source, ok := a.sources.normalizedForType(typ); ok {
								item.Range = nestedParameterRange(source, param)
							}
						}
					}
					if visibility := paymentNotificationVisibilityMessage(typ.EffectiveAPIVersion, ref); visibility != "" {
						item.NativeMessage = visibility
					}
					diagnostics = append(diagnostics, item)
				}
			}
		}
	}
	return diagnostics
}
func (a *Analyzer) checkSchemaReferences(index typesys.Index) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	for _, object := range index.Objects {
		for _, field := range object.Fields {
			// The org does not check the target in the file of a standard field
			// (deployed_components/deploy.tsv, bundle standard-field-types).
			if !semaCustomFieldName(field.Name) {
				continue
			}
			for _, referenceTo := range field.ReferenceTo {
				if referenceTo == "" || a.hasKnown(referenceTo) || storage.IsReferenceOnlyStandardObject(referenceTo) || storage.StandardFeatureCapturedReference(object.Name, field.Name, referenceTo) {
					continue
				}
				diagnostics = append(diagnostics, diagnostic.Diagnostic{
					Severity:     diagnostic.Error,
					Code:         "GLADESEMA003",
					Message:      fmt.Sprintf("field %s.%s references unknown SObject %q", object.Name, field.Name, referenceTo),
					File:         field.File,
					SchemaObject: object.Name,
				})
			}
		}
	}
	return diagnostics
}

// semaQueryJob is the query check of one source.
type semaQueryJob struct {
	checker querySemanticsChecker
	file    string
	facts   *sourceFacts
}

// runSemaQueryJobs runs the jobs on up to workers goroutines and returns their
// diagnostics in job order. The result is that of one check after the other: a
// panic is the one of the first job that panicked, and where a job added an
// object that later sources can see, those sources are checked again behind it.
func runSemaQueryJobs(jobs []semaQueryJob, workers int) []diagnostic.Diagnostic {
	results := make([][]diagnostic.Diagnostic, len(jobs))
	added := make([]*queryAddedObjects, len(jobs))
	recovered := make([]map[string]map[int]bool, len(jobs))
	panics := make([]any, len(jobs))
	run := func(i int) {
		defer func() { panics[i] = recover() }()
		checker := jobs[i].checker
		added[i] = newQueryAddedObjects()
		checker.added = added[i]
		if checker.recoveredStatements != nil {
			// Other jobs write the analyzer's table too.
			recovered[i] = make(map[string]map[int]bool)
			checker.recoveredStatements = recovered[i]
		}
		results[i] = checker.checkFileWithFacts(jobs[i].file, jobs[i].facts)
	}
	var next atomic.Int64
	var group sync.WaitGroup
	for range min(workers, len(jobs)) {
		group.Go(func() {
			for i := int(next.Add(1)) - 1; i < len(jobs); i = int(next.Add(1)) - 1 {
				run(i)
			}
		})
	}
	group.Wait()
	var diagnostics []diagnostic.Diagnostic
	again := false
	for i := range jobs {
		if again {
			run(i)
		}
		if panics[i] != nil {
			panic(panics[i])
		}
		diagnostics = append(diagnostics, results[i]...)
		for file, offsets := range recovered[i] {
			for offset := range offsets {
				jobs[i].checker.replaceStatementProblems(file, offset)
			}
		}
		if added[i].reachOtherSources() {
			again = true
			for _, object := range added[i].order {
				jobs[i].checker.addObject(object)
			}
		}
	}
	return diagnostics
}

func (a *Analyzer) checkQuerySemantics(index typesys.Index) []diagnostic.Diagnostic {
	checker := newQuerySemanticsChecker(index, a.queryDeclaredObjects...)
	a.recoveredStatements = make(map[string]map[int]bool)
	checker.recoveredStatements = a.recoveredStatements
	checker.hiddenReferences = a.hiddenReferences
	var jobs []semaQueryJob
	sources := a.sources
	if sources == nil {
		sources = newSemaSources(nil, nil)
	}
	seenSources := make(map[string]bool)
	for _, typ := range index.Types {
		if skipProjectDiagnosticType(typ) || typ.File == "" {
			continue
		}
		sourceKey := semaSourceCacheKey(typ.File, typ.Namespace, typ.SourceNamespaceRemaps) + "\x00" + typ.EffectiveAPIVersion
		if seenSources[sourceKey] {
			continue
		}
		seenSources[sourceKey] = true
		facts, ok := sources.factsForType(typ)
		if !ok {
			continue
		}
		sourceChecker := checker
		if version, ok := apexversion.Major(typ.EffectiveAPIVersion); ok {
			sourceChecker.apiVersion = version
		}
		sourceChecker.requestedAPI = cmp.Or(typ.RequestedAPIVersion, typ.EffectiveAPIVersion)
		sourceChecker.namedApexReferenceObjects = semaNamedApexSourceType(typ)
		sourceChecker.savedApexClass = sourceChecker.namedApexReferenceObjects
		sourceChecker.readDeclaredAsEarlier()
		jobs = append(jobs, semaQueryJob{sourceChecker, typ.File, facts})
	}
	for _, trigger := range index.Triggers {
		if trigger.Dependency || trigger.File == "" {
			continue
		}
		sourceKey := semaSourceCacheKey(trigger.File, trigger.Namespace, trigger.SourceNamespaceRemaps) + "\x00" + trigger.EffectiveAPIVersion
		if seenSources[sourceKey] {
			continue
		}
		seenSources[sourceKey] = true
		source, ok := sources.normalizedForTrigger(trigger)
		if !ok {
			continue
		}
		sourceChecker := checker
		if version, ok := apexversion.Major(trigger.EffectiveAPIVersion); ok {
			sourceChecker.apiVersion = version
		}
		sourceChecker.requestedAPI = cmp.Or(trigger.RequestedAPIVersion, trigger.EffectiveAPIVersion)
		sourceChecker.namedApexReferenceObjects = true
		sourceChecker.trigger = &trigger
		sourceChecker.readDeclaredAsEarlier()
		jobs = append(jobs, semaQueryJob{sourceChecker, trigger.File, newSourceFacts(source)})
	}
	return runSemaQueryJobs(jobs, semaMethodBodyWorkerCount())
}

// The query pass runs after method-body checks. Merge errors within a method
// in source order so a dependent class receives its first failing statement.
// Other files, declarations, and non-error diagnostics retain their slots.
func mergeQueryDiagnostics(index typesys.Index, earlier, queries []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	all := append(earlier, queries...)
	if len(earlier) == 0 || len(queries) == 0 {
		return all
	}
	byFile := make(map[string][]int)
	for _, q := range queries {
		if q.Severity == diagnostic.Error && q.Range != nil {
			byFile[q.File] = nil
		}
	}
	for i, d := range all {
		if _, affected := byFile[d.File]; affected && d.Severity == diagnostic.Error && d.Range != nil {
			byFile[d.File] = append(byFile[d.File], i)
		}
	}
	for _, typ := range index.Types {
		fileSlots := byFile[typ.File]
		if len(fileSlots) < 2 {
			continue
		}
		for _, member := range typ.Members {
			body := member.BodyRange
			if body == nil {
				continue
			}
			order := methodDiagnosticOrder{diagnostics: all}
			for _, i := range fileSlots {
				offset := all[i].Range.Start.Offset
				if body.Start.Offset <= offset && offset < body.End.Offset {
					order.slots = append(order.slots, i)
				}
			}
			if len(order.slots) > 1 && order.slots[0] < len(earlier) && order.slots[len(order.slots)-1] >= len(earlier) {
				sort.Stable(order)
			}
		}
	}
	return all
}

type methodDiagnosticOrder struct {
	diagnostics []diagnostic.Diagnostic
	slots       []int
}

func (o methodDiagnosticOrder) Len() int { return len(o.slots) }

func (o methodDiagnosticOrder) Less(i, j int) bool {
	return o.diagnostics[o.slots[i]].Range.Start.Offset < o.diagnostics[o.slots[j]].Range.Start.Offset
}

func (o methodDiagnosticOrder) Swap(i, j int) {
	a, b := o.slots[i], o.slots[j]
	o.diagnostics[a], o.diagnostics[b] = o.diagnostics[b], o.diagnostics[a]
}

var semaSOQLChildQueryStart = regexp.MustCompile(`(?i)\(\s*SELECT\b`)

func semaSOQLHasNegativeChildLimit(text string) bool {
	spans := newSemaCodeSpans(text)
	for _, match := range semaSOQLChildQueryStart.FindAllStringIndex(text, -1) {
		if !spans.contains(match[0]) {
			continue
		}
		child, _, ok := semaBalancedUntil(text, match[0], '(', ')')
		if !ok {
			continue
		}
		_, err := soql.ParseInline(child)
		var queryErr *soql.QueryError
		if errors.As(err, &queryErr) && queryErr.Message == "Limit must be a non-negative value" {
			return true
		}
	}
	return false
}

// C008/C016 and authorization and request context WITH controls: a malformed inline query can prevent the Apex parser
// from retaining the enclosing class. Refine only generic syntax diagnostics
// whose source parses successfully after repairing those query bodies.
func (a *Analyzer) refineRelationshipSOQLParserDiagnostics(index typesys.Index) []diagnostic.Diagnostic {
	replacements := make(map[string][]diagnostic.Diagnostic)
	seen := make(map[string]bool)
	out := make([]diagnostic.Diagnostic, 0, len(index.Diagnostics))
	for _, item := range index.Diagnostics {
		if item.Code != "APEXPARSE001" || item.Message != "syntax error" || item.File == "" || item.Severity != diagnostic.Error {
			out = append(out, item)
			continue
		}
		if !seen[item.File] {
			seen[item.File] = true
			replacements[item.File] = a.relationshipSOQLParserDiagnostics(index, item.File)
			out = append(out, replacements[item.File]...)
		}
		if len(replacements[item.File]) == 0 {
			out = append(out, item)
		}
	}
	return out
}

func (a *Analyzer) relationshipSOQLParserDiagnostics(index typesys.Index, file string) []diagnostic.Diagnostic {
	if a.sources == nil {
		return nil
	}
	source, ok := a.sources.normalizedForType(typesys.TypeSymbol{File: file, SourceRoot: index.Project.Root, Namespace: index.Project.Namespace})
	if !ok {
		return nil
	}
	if diagnostics := soqlBindMalformedDiagnostics(file, source, false); len(diagnostics) != 0 {
		return diagnostics
	}
	facts := newSourceFacts(source)
	repaired := []byte(source)
	apiVersion, _ := apexversion.Major(project.EffectiveSourceAPIVersion(file, index.Project.SourceAPIVersion))
	const validQuery = "SELECT Id FROM Account"
	var diagnostics []diagnostic.Diagnostic
	for _, literal := range semaSOQLLiterals(source, facts.codeSpans()) {
		_, err := soql.ParseInline(literal.text)
		ctx := queryTextContext{file: file, queryText: literal.text, queryOffset: literal.queryOffset, openingBracket: literal.openingBracket, locator: newSemaSourceLocator(source)}
		item, withDiagnostic := bindSyntaxProblem(ctx, false)
		if !withDiagnostic {
			item, withDiagnostic = inlineQueryWithDiagnostic(ctx, apiVersion, err)
		}
		if !withDiagnostic && soql.BindCompileDiagnosticMessage(err) != "" {
			item = ctx.diagnostic("GLADESEMA_QUERY_PARSE", queryCompileDiagnosticMessage(ctx, err), literal.text, 0)
			withDiagnostic = true
		}
		if !withDiagnostic {
			var queryErr *soql.QueryError
			if !errors.As(err, &queryErr) || (queryErr.Message != "Missing 'END' at 'FROM'" &&
				(queryErr.Message != "Limit must be a non-negative value" || !semaSOQLHasNegativeChildLimit(literal.text))) {
				continue
			}
			item = ctx.diagnostic("GLADESEMA_QUERY_PARSE", queryCompileDiagnosticMessage(ctx, err), literal.text, 0)
		}
		if len(literal.text) < len(validQuery) {
			return nil
		}
		start, end := literal.queryOffset, literal.queryOffset+len(literal.text)
		for i := start; i < end; i++ {
			repaired[i] = ' '
		}
		copy(repaired[start:end], validQuery)
		diagnostics = append(diagnostics, item)
	}
	if len(diagnostics) == 0 {
		return nil
	}
	// An unrelated Apex syntax error must retain the original diagnostics.
	parsed := apexast.ParseSource(file, string(repaired))
	for _, item := range parsed.Diagnostics {
		if item.Severity == diagnostic.Error {
			return nil
		}
	}
	return diagnostics
}

type querySemanticsChecker struct {
	// recoveredStatements is Analyzer.recoveredStatements; nil when no caller reads it.
	recoveredStatements map[string]map[int]bool
	// hiddenReferences is Analyzer.hiddenReferences.
	hiddenReferences map[string][]int

	namespace        string
	sourceNamespaces []string
	declaredPackages []string
	apiVersion       int
	// requestedAPI is the source version before the 50.0 floor; "" when the
	// route does not record one.
	requestedAPI   string
	objects        map[string]schema.Object
	providers      map[string]semaSObjectFieldProvider
	declaredFields map[string]int
	added          *queryAddedObjects // takes new objects if set, instead of the tables above
	// declaredCustomFields holds "object.field" for each custom field that a
	// declaration, not its use in the source, gives.
	declaredCustomFields map[string]bool
	projectObjects       map[string]bool
	knownTypes           map[string]bool
	topLevelTypes        map[string]bool
	bindingTypes         []typesys.TypeSymbol
	trigger              *typesys.TriggerSymbol
	hasBaseline          bool
	shapeFeatures        []string
	// permissionProfile is storage.PermissionCaptureProfile of shapeFeatures.
	permissionProfile func() (string, bool)
	// customSchemaClosed is typesys.Index.CustomSchemaClosed.
	customSchemaClosed bool

	completeFieldSnapshots map[string][]schema.Field

	// packageFieldsNarrow and sourcelessPackageNamespaces come from the
	// project's declared dependencies (typesys.ProjectInfo).
	packageFieldsNarrow         bool
	sourcelessPackageNamespaces []string
	// namedApexReferenceObjects is set for files declaring named classes.
	namedApexReferenceObjects bool
	savedApexClass            bool
	// anonymousRoute is set for the execute-anonymous body.
	anonymousRoute bool
	// this is what this means at the query.
	this                   bindThis
	unavailablePolicyField func(object, field string) bool
}

func newQuerySemanticsChecker(index typesys.Index, declaredObjects ...schema.Object) querySemanticsChecker {
	checker := querySemanticsChecker{
		namespace:        index.Project.Namespace,
		sourceNamespaces: index.SourceNamespaces,
		declaredPackages: index.AllDeclaredPackages(),
		objects:          make(map[string]schema.Object, len(index.Objects)),
		providers:        make(map[string]semaSObjectFieldProvider, len(index.Objects)),
		declaredFields:   make(map[string]int, len(index.Objects)),
		projectObjects:   make(map[string]bool, len(declaredObjects)),

		declaredCustomFields: declaredCustomFieldNames(declaredObjects),
		knownTypes:           make(map[string]bool, len(index.Types)),
		topLevelTypes:        make(map[string]bool, len(index.Types)),
		bindingTypes:         index.Types,
		shapeFeatures:        index.OrgShapeFeatures,

		permissionProfile: sync.OnceValues(func() (string, bool) {
			return storage.PermissionCaptureProfile(index.OrgShapeFeatures)
		}),
		customSchemaClosed: index.CustomSchemaClosed,

		packageFieldsNarrow:         index.Project.PackageFieldsNarrow,
		sourcelessPackageNamespaces: strings.FieldsFunc(index.Project.SourcelessPackageNamespaces, func(r rune) bool { return r == ',' }),
	}
	checker.apiVersion, _ = apexversion.Major(index.Project.SourceAPIVersion)
	for _, typ := range index.Types {
		checker.knownTypes[strings.ToLower(typ.Name)] = true
		checker.knownTypes[strings.ToLower(typ.LocalName)] = true
		if !strings.Contains(typ.Name, ".") {
			checker.topLevelTypes[strings.ToLower(typ.Name)] = true
		}
	}
	snapshotObjects := declaredObjects
	if len(snapshotObjects) == 0 {
		snapshotObjects = index.Objects
	}
	checker.completeFieldSnapshots = completeQueryFieldSnapshots(snapshotObjects)
	for _, object := range declaredObjects {
		if !object.WithheldFieldsOnly {
			checker.hasBaseline = true
			checker.recordDeclaredFields(object)
			checker.projectObjects[normalizeName(object.Name)] = true
		}
	}
	for _, object := range index.Objects {
		checker.addObject(object)
	}
	checker.addActivityFields()
	return checker
}

var semaPlatformKnownTypesCache typesys.PlatformViewCache[map[string]bool]

// semaPlatformKnownTypes returns the lowered standard-platform type names.
// The set is identical for every index, so every checker shares one copy
// built once instead of lowering the whole platform symbol table per
// analysis. Its sole input is the immutable compiled platform symbol view;
// it needs no project/API/org invalidation. Project names belong exclusively
// to querySemanticsChecker.knownTypes. Readers never mutate the shared map.
func semaPlatformKnownTypes() map[string]bool {
	return semaPlatformKnownTypesCache.GetWithExcluded(func(view []typesys.TypeSymbol, excluded typesys.ExcludedPlatformTypes) map[string]bool {
		known := make(map[string]bool)
		for _, typ := range view {
			known[strings.ToLower(typ.Name)] = true
			if typ.Namespace != "" {
				known[strings.ToLower(typ.Namespace+"."+typ.Name)] = true
			}
		}
		// Gated stub types the view leaves out keep the names they had.
		excluded.Each(func(_ int, namespace, name string, _ apexast.DeclarationKind) {
			known[strings.ToLower(name)] = true
			if namespace != "" {
				known[strings.ToLower(namespace+"."+name)] = true
			}
		})
		return known
	})
}

// isKnownType reports whether key, already lowered exactly as the previous
// single-map lookups lowered it, names a project or standard-platform type.
func (c querySemanticsChecker) isKnownType(key string) bool {
	return c.knownTypes[key] || semaPlatformKnownTypes()[key]
}

func (c querySemanticsChecker) checkFile(file, source string) []diagnostic.Diagnostic {
	return c.checkFileWithFacts(file, newSourceFacts(source))
}

func (c querySemanticsChecker) checkFileWithFacts(file string, facts *sourceFacts) []diagnostic.Diagnostic {
	source := facts.sourceText()
	spans := facts.codeSpans()
	queries := semaSOQLLiterals(source, spans)
	searches := semaSOSLLiterals(source, spans)
	if len(queries) == 0 && len(searches) == 0 {
		return nil
	}
	locator := newSemaSourceLocator(source)
	bindingResolver := newSemaBindingResolverForQueries(source, spans, queries, searches)
	bindingResolver.typeSymbols = c.bindingTypes
	bindingResolver.file = file
	if c.trigger != nil && semaThisWord.MatchString(source) {
		statements, _, _, err := splitTrigger(*c.trigger, source)
		if body, _, ok := semaBodyFromRange(statements, c.trigger.BodyRange); err == nil && ok {
			bindingResolver.triggerStatements = statements
			bindingResolver.triggerFields = semaTriggerFields(body)
		}
	}
	var diagnostics []diagnostic.Diagnostic
	var recovery apexRecoveryState
	for _, literal := range queries {
		ctx := queryTextContext{file: file, queryText: literal.text, writtenQuery: literal.written, queryOffset: literal.queryOffset, openingBracket: literal.openingBracket, locator: locator, codeSpans: spans}
		problems, repaired, found := c.semiJoinClauseProblems(facts, &recovery, literal, ctx, bindingResolver)
		if found {
			diagnostics = append(diagnostics, problems...)
			if repaired == "" {
				continue
			}
			literal.text, ctx.queryText = repaired, repaired
		}
		if item, bad := bindSyntaxProblem(ctx, c.anonymousRoute); bad {
			diagnostics = append(diagnostics, item)
			continue
		}
		query, err := soql.ParseInline(literal.text)
		if item, ok := inlineQueryWithDiagnostic(ctx, c.apiVersion, err); ok {
			diagnostics = append(diagnostics, item)
			continue
		}
		if errors.Is(err, soql.ErrSemiJoinAccessMode) {
			// NATIVE soql_nested_access_mode/org.tsv EnfSemi, UserSemi, SysSemi anonymous and istest 50.0-68.0
			var syntax *soql.QueryError
			errors.As(err, &syntax)
			message := syntax.Message
			if ctx.file == "" {
				message = cmp.Or(anonymousQuerySyntaxMessage(ctx, err), message)
			}
			item := ctx.openingBracketDiagnostic("GLADESEMA_QUERY_PARSE", message)
			item.NativeMessage = item.Message
			diagnostics = append(diagnostics, item)
			continue
		}
		if err != nil {
			if selection, rejected := soql.RejectedInlineJoinSelection(literal.text, err); rejected {
				if names := c.checkSOQLQuery(selection, selection.Object, ctx, 0, nil, true); len(names) != 0 {
					diagnostics = append(diagnostics, names...)
					continue
				}
				if objects := c.rejectedJoinObjectDiagnostics(ctx, err); len(objects) != 0 {
					diagnostics = append(diagnostics, objects...)
					continue
				}
			}
			code := "GLADESEMA_QUERY_PARSE"
			var contract *soql.ContractError
			if errors.As(err, &contract) {
				code = "GLADESEMA_QUERY_CONTRACT"
				if contract.Query != nil && !c.anonymousRoute {
					if problems := c.unresolvedNameProblems(*contract.Query, ctx, bindingResolver.bindingsAt(literal.queryOffset)); len(problems) > 0 {
						diagnostics = append(diagnostics, problems...)
						continue
					}
				}
			}
			item := c.semiJoinRefusal(ctx, err, ctx.diagnostic(code, queryCompileDiagnosticMessage(ctx, err), literal.text, 0))
			if found {
				item = ctx.atOpeningBracket(item)
			}
			diagnostics = append(diagnostics, item)
			continue
		}
		if item, rejected := queryFieldsVersionDiagnostic(query, ctx, c.apiVersion); rejected {
			diagnostics = append(diagnostics, item)
			continue
		}
		if c.apiVersion >= 50 && c.apiVersion <= 68 && query.Where != nil && semiJoinHasDeepChildProjection(*query.Where) {
			const message = "unexpected token: ','"
			item := ctx.openingBracketDiagnostic("GLADESEMA_QUERY_PARSE", message)
			item.NativeMessage = message
			diagnostics = append(diagnostics, item)
			continue
		}
		if item, rejected := c.childProjectionDiagnostic(query, ctx); rejected {
			diagnostics = append(diagnostics, item)
			continue
		}
		if item, captured := c.capturedAccountChildDiagnostic(ctx); captured {
			diagnostics = append(diagnostics, item)
			continue
		}
		columnProblems := c.withQueryVersionDiagnostics(query, ctx,
			c.checkSOQLQuery(query, query.Object, ctx, 0, nil, true))
		if c.anonymousRoute && slices.Contains([]int{50, 62, 67}, c.apiVersion) &&
			strings.EqualFold(query.Object, "UserRecordAccess") && !query.Count && len(query.Aggregates) == 0 &&
			!slices.ContainsFunc(query.Fields, func(field string) bool {
				return strings.EqualFold(field, "RecordId") || strings.EqualFold(field, "UserRecordAccess.RecordId")
			}) {
			item := ctx.openingBracketDiagnostic("GLADESEMA_QUERY_CONTRACT", "RecordId field must be selected")
			item.HasNativeTokenRange = true // ura_package_version_floors captures the opening bracket.
			columnProblems = append(columnProblems, item)
		}
		bindings := c.withoutHiddenBinds(ctx, bindingResolver.bindingsAt(literal.queryOffset))
		undeclared := inlineQueryBindDiagnostics(ctx, bindings, c.isKnownType, c.anonymousRoute)
		named := len(undeclared)
		if c.anonymousRoute {
			// NATIVE soql_access_mode_order/org.tsv bSel, bObj anonymous 50.0-68.0
			undeclared = append(undeclared, anonymousBindMethodDiagnostics(ctx, source, bindings)...)
		}
		var bindTypes []diagnostic.Diagnostic
		if strings.Contains(literal.text, ":") {
			c.this = bindingResolver.thisAt(literal.queryOffset)
		}
		for _, item := range c.soqlBindExpressionDiagnostics(ctx, bindings) {
			if soqlBindNameProblem(item.Message) {
				// The bind scan above already reports a leading name.
				if !slices.ContainsFunc(undeclared[:named], func(d diagnostic.Diagnostic) bool { return d.Message == item.Message }) {
					undeclared = append(undeclared, item)
				}
			} else {
				bindTypes = append(bindTypes, item)
			}
		}
		if len(bindTypes) == 0 {
			bindTypes = append(bindTypes, c.queryBindTypeDiagnostics(ctx, bindings)...)
		}
		bindTypes = append(bindTypes, queryOptionsBindDiagnostics(query, ctx, bindings)...)
		diagnostics = append(diagnostics, staticQueryProblems(columnProblems, undeclared, bindTypes)...)
	}
	for _, literal := range searches {
		ctx := queryTextContext{file: file, queryText: literal.text, writtenQuery: literal.written, queryOffset: literal.queryOffset, openingBracket: literal.openingBracket, locator: locator}
		// executeAnonymous reports a leading block comment at the opening
		// bracket. The SOSL parser otherwise starts at FIND on every route.
		if c.anonymousRoute && c.apiVersion >= 50 && c.apiVersion <= 68 && strings.HasPrefix(strings.TrimSpace(source[literal.openingBracket+1:literal.queryOffset]), "/*") {
			item := ctx.openingBracketDiagnostic("GLADESEMA_SOSL_PARSE", "unexpected token: /")
			item.NativeMessage = item.Message
			diagnostics = append(diagnostics, item)
			continue
		}
		if message := soql.SearchBindProblem(literal.text, c.anonymousRoute); message != "" {
			diagnostics = append(diagnostics, ctx.diagnostic("GLADESEMA_SOSL_PARSE", message, ctx.queryText, 0))
			continue
		}
		query, err := sosl.ParseInline(literal.text)
		if item, ok := c.capturedSpacedReturningDiagnostic(ctx); ok {
			diagnostics = append(diagnostics, item)
			continue
		}
		if item, ok := inlineSOSLNativeDiagnostic(ctx, query, err); ok {
			diagnostics = append(diagnostics, item)
			continue
		}
		if err != nil {
			diagnostics = append(diagnostics, ctx.diagnostic("GLADESEMA_SOSL_PARSE", fmt.Sprintf("invalid SOSL query: %v", err), literal.text, 0))
			continue
		}
		if item, captured := c.capturedParentReturningDiagnostic(ctx); captured {
			diagnostics = append(diagnostics, item)
			continue
		}
		diagnostics = append(diagnostics, c.checkSOSLQuery(query, ctx)...)
		bindings := c.withoutHiddenBinds(ctx, bindingResolver.bindingsAt(literal.queryOffset))
		c.this = bindingResolver.thisAt(literal.queryOffset)
		diagnostics = append(diagnostics, c.searchBindExpressionDiagnostics(ctx, bindings, query.SearchBind)...)
		if bindType := bindings[strings.ToLower(query.SearchBind)]; strings.EqualFold(bindType, "Integer") || strings.EqualFold(bindType, "Boolean") {
			diagnostics = append(diagnostics, ctx.diagnostic("GLADESEMA_QUERY_BIND", "Specified search expression cannot be converted to string", ":"+query.SearchBind, findQueryIdentifier(ctx.queryText, ":"+query.SearchBind, 0)))
		}
		diagnostics = append(diagnostics, inlineQueryBindDiagnostics(ctx, bindings, c.isKnownType, false)...)
		diagnostics = append(diagnostics, soslAssignmentDiagnostics(source, literal, ctx)...)
		diagnostics = append(diagnostics, queryNumericBindDiagnostics(ctx, bindings, query.Limit.Bind, "LIMIT")...)
		diagnostics = append(diagnostics, queryStringBindDiagnostics(ctx, bindings, query.DivisionBind, "WITH DIVISION")...)
		for _, returning := range query.Returning {
			diagnostics = append(diagnostics, queryNumericBindDiagnostics(ctx, bindings, returning.Limit.Bind, "RETURNING LIMIT")...)
			diagnostics = append(diagnostics, queryNumericBindDiagnostics(ctx, bindings, returning.Offset.Bind, "RETURNING OFFSET")...)
		}
		diagnostics = append(diagnostics, c.soslFieldBindDiagnostics(query, ctx, bindings)...)
	}
	return diagnostics
}

func inlineSOSLNativeDiagnostic(ctx queryTextContext, query sosl.Query, err error) (diagnostic.Diagnostic, bool) {
	message := sosl.InlineCompileDiagnosticMessage(ctx.queryText, query, err)
	if message == "" {
		return diagnostic.Diagnostic{}, false
	}
	return ctx.diagnostic("GLADESEMA_SOSL_PARSE", message, ctx.queryText, 0), true
}

func (c querySemanticsChecker) soslFieldBindDiagnostics(query sosl.Query, ctx queryTextContext, bindings map[string]string) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	var check func(string, *sosl.Condition)
	check = func(object string, bind *sosl.Condition) {
		if bind == nil {
			return
		}
		for i := range bind.And {
			check(object, &bind.And[i])
		}
		for i := range bind.Or {
			check(object, &bind.Or[i])
		}
		if bind.Bind == "" {
			return
		}
		field, ok := c.field(object, bind.Field)
		if !ok {
			return
		}
		typeName := bindings[strings.ToLower(bind.Bind)]
		if bind.Operator == "IN" || bind.Operator == "NOT IN" {
			if elementType, collection := queryBindCollectionElementType(typeName); collection {
				typeName = elementType
			}
		}
		if typeName == "" || queryFieldAcceptsBindType(field.Type, typeName) {
			return
		}
		columnType := field.Type
		switch strings.ToLower(field.Type) {
		case "text", "string", "textarea", "email", "phone", "url", "picklist":
			columnType = "String"
		case "number", "currency", "percent", "double", "decimal":
			columnType = "Decimal"
		case "checkbox", "boolean":
			columnType = "Boolean"
		}
		offset := findQueryIdentifier(ctx.queryText, ":"+bind.Bind, 0)
		diagnostics = append(diagnostics, ctx.diagnostic("GLADESEMA_QUERY_BIND", fmt.Sprintf("Invalid bind expression type of %s for column of type %s", typeName, columnType), ":"+bind.Bind, offset))
	}
	for _, returning := range query.Returning {
		check(returning.Object, returning.Where)
	}
	return diagnostics
}

var (
	semaInlineBindPattern  = regexp.MustCompile(`:\s*([A-Za-z_][A-Za-z0-9_]*)`)
	semaBindingDeclaration = regexp.MustCompile(semaBindingDeclarationPrefix + semaSpacedBindingNames)
	semaTypeHeader         = regexp.MustCompile(`(?i)\b(?:class|interface|enum|trigger)\s+[A-Za-z_][A-Za-z0-9_]*`)
	semaSOSLAssignmentType = regexp.MustCompile(`(?s)([A-Za-z_][A-Za-z0-9_.]*(?:\s*<[^;=(){}]+>)?(?:\s*\[\s*\])*)\s+[A-Za-z_][A-Za-z0-9_]*\s*=\s*$`)
)

func soslAssignmentDiagnostics(source string, literal semaQueryLiteral, ctx queryTextContext) []diagnostic.Diagnostic {
	if literal.queryOffset <= 0 || literal.queryOffset > len(source) {
		return nil
	}
	prefix := strings.TrimSpace(source[:literal.queryOffset])
	prefix = strings.TrimSpace(strings.TrimSuffix(prefix, "["))
	statementStart := strings.LastIndexAny(prefix, ";{}\n") + 1
	match := semaSOSLAssignmentType.FindStringSubmatch(prefix[statementStart:])
	suffix := strings.TrimSpace(source[literal.queryOffset+len(literal.text):])
	suffix = strings.TrimSpace(strings.TrimPrefix(suffix, "]"))
	if strings.HasPrefix(suffix, ".") || strings.HasPrefix(suffix, "[") {
		return nil
	}
	if len(match) != 2 || sameSemaSignatureType(match[1], "List<List<SObject>>") || sameSemaSignatureType(match[1], "Object") {
		return nil
	}
	return []diagnostic.Diagnostic{ctx.diagnostic("GLADESEMA018", fmt.Sprintf("SOSL query result List<List<SObject>> is not assignable to %s", strings.TrimSpace(match[1])), "FIND", findQueryIdentifier(ctx.queryText, "FIND", 0))}
}

type semaBindingResolver struct {
	triggerStatements string
	triggerFields     map[string]typesys.MemberSymbol
	source            string
	declarations      string
	file              string
	typeSymbols       []typesys.TypeSymbol
	spans             semaCodeSpans
	locations         []semaMethodLocation
	methods           map[int]semaBindingScope
	// typeFields caches field declarations per enclosing type start. Every
	// method of a type sees the same field declarations, so scanning the type
	// body once per type instead of once per method keeps large classes linear.
	typeFields map[int][]semaScopedBinding
	// Direct declarations are shared by all nested owners that can see them.
	// Cache them separately from each owner's inherited and enclosing fields.
	directTypeFields map[int][]semaScopedBinding
}

type semaMethodLocation struct {
	methodStart int
	methodEnd   int
	headerStart int
	typeStart   int
	typeEnd     int
}

type semaBindingScope struct {
	methodStart int
	typeStart   int
	bindings    []semaScopedBinding
}

type semaScopedBinding struct {
	name     string
	typeName string
	start    int
	end      int
	field    bool
	static   bool
}

func newSemaBindingResolver(source string, spans semaCodeSpans) *semaBindingResolver {
	return newSemaBindingResolverForQueries(source, spans, semaSOQLLiterals(source, spans), semaSOSLLiterals(source, spans))
}

func newSemaBindingResolverForQueries(source string, spans semaCodeSpans, queries, searches []semaQueryLiteral) *semaBindingResolver {
	// Query fields can look like local declarations, such as a line beginning
	// SELECT DeveloperName. Mask literal contents for declaration discovery,
	// retaining offsets and the original source for method/brace resolution.
	declarations := []byte(maskSemaBindingText(source, spans))
	for _, literals := range [2][]semaQueryLiteral{queries, searches} {
		for _, literal := range literals {
			for i := literal.queryOffset; i < literal.queryOffset+len(literal.text); i++ {
				if declarations[i] != '\n' && declarations[i] != '\r' {
					declarations[i] = ' '
				}
			}
		}
	}
	return &semaBindingResolver{
		source:           source,
		declarations:     string(declarations),
		spans:            spans,
		locations:        semaMethodLocations(source, spans),
		methods:          make(map[int]semaBindingScope),
		typeFields:       make(map[int][]semaScopedBinding),
		directTypeFields: make(map[int][]semaScopedBinding),
	}
}

// fieldBindings returns the cached field declarations visible from a type
// start, computing them on first use.
func (r *semaBindingResolver) fieldBindings(typeStart int) []semaScopedBinding {
	if typeStart < 0 {
		return nil
	}
	if fields, ok := r.typeFields[typeStart]; ok {
		return fields
	}
	fields := r.inheritedFieldBindings(typeStart)
	for _, typeRange := range semaEnclosingTypeRanges(r.declarations, typeStart, r.spans) {
		direct, ok := r.directTypeFields[typeRange[0]]
		if !ok {
			direct = semaDirectTypeFieldBindings(r.declarations, typeRange[0], typeRange[1], r.spans)
			r.directTypeFields[typeRange[0]] = direct
		}
		fields = append(fields, direct...)
	}
	r.typeFields[typeStart] = fields
	return fields
}

// bindingsAt returns source-backed parameter, field, and local declarations
// visible at a query literal. Per-method declarations are cached because large
// classes commonly contain many literals in the same method.
func (r *semaBindingResolver) bindingsAt(offset int) map[string]string {
	bindings := make(map[string]string)
	location, ok := r.methodAt(offset)
	if !ok {
		braces := semaOpenBraces(r.source, 0, offset, r.spans)
		// A field initializer, an instance initializer block or an accessor
		// sees the fields of the class, and the block's own locals below.
		localsStart := 0
		if typeStart, _ := semaEnclosingTypeRange(r.source, braces, r.spans); typeStart >= 0 {
			start, end := r.memberHeader(typeStart, offset)
			header := r.declarations[start:end]
			localsStart = end
			staticContext := semaBindingStaticHeader(header)
			for _, field := range r.fieldBindings(typeStart) {
				if field.static || !staticContext {
					bindings[strings.ToLower(field.name)] = field.typeName
				}
			}
			if names := strings.Fields(header); len(names) > 1 && r.inSetter(typeStart, braces) {
				for _, field := range r.fieldBindings(typeStart) {
					if strings.EqualFold(field.name, names[len(names)-1]) {
						bindings["value"] = field.typeName
					}
				}
			}
		}
		for _, match := range semaBindingDeclarationMatches(r.declarations) {
			if match[4] < localsStart || match[4] >= offset || offset > semaDeclarationScopeEnd(r.declarations, 0, match[4], r.spans) {
				continue
			}
			bindings[strings.ToLower(r.source[match[4]:match[5]])] = strings.TrimSpace(r.source[match[2]:match[3]])
		}
		for _, binding := range semaWhenTypeBindings(r.declarations, localsStart, len(r.declarations), r.spans) {
			if binding.start < offset && offset <= binding.end {
				bindings[strings.ToLower(binding.name)] = binding.typeName
			}
		}
		return bindings
	}
	scope, ok := r.methods[location.methodStart]
	if !ok {
		scope = semaMethodBindingScope(r.declarations, location.methodStart, location.methodEnd, location.headerStart, location.typeStart, r.spans)
		scope.bindings = append(scope.bindings, r.fieldBindings(location.typeStart)...)
		r.methods[location.methodStart] = scope
	}
	header := r.declarations[location.headerStart:location.methodStart]
	if location.typeStart >= 0 {
		// A getter is static when its property is.
		start, end := r.memberHeader(location.typeStart, offset)
		header = r.declarations[start:end]
	}
	staticContext := semaBindingStaticHeader(header)
	for _, field := range scope.bindings {
		if !field.field || !field.static && staticContext {
			continue
		}
		bindings[strings.ToLower(field.name)] = field.typeName
	}
	for _, binding := range scope.bindings {
		if binding.field || binding.start >= offset || offset > binding.end {
			continue
		}
		bindings[strings.ToLower(binding.name)] = binding.typeName
	}
	return bindings
}

// memberHeader returns the range of the header of the class member around
// offset: from its first modifier to its "=" or "{".
func (r *semaBindingResolver) memberHeader(typeStart, offset int) (start, end int) {
	start, end = typeStart+1, -1
	depth := 0
	for i := typeStart + 1; i < offset; i++ {
		if !r.spans.contains(i) {
			continue
		}
		switch r.declarations[i] {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case '{':
			if depth == 0 && end < 0 {
				end = i
			}
			depth++
		case '}':
			depth--
			// The brace of a collection initializer does not end its field.
			if depth == 0 && end >= 0 && r.declarations[end] == '{' {
				start, end = i+1, -1
			}
		case '=':
			if depth == 0 && end < 0 {
				end = i
			}
		case ';':
			if depth == 0 {
				start, end = i+1, -1
			}
		}
	}
	if end < 0 {
		end = offset
	}
	return start, end
}

// inSetter reports whether the innermost member braces are those of a
// property's set accessor, which has the parameter "value".
func (r *semaBindingResolver) inSetter(typeStart int, braces []int) bool {
	for i, brace := range braces {
		if brace != typeStart || i+2 >= len(braces) {
			continue
		}
		words := strings.Fields(r.declarations[semaHeaderStart(r.source, braces[i+2], r.spans):braces[i+2]])
		return len(words) > 0 && strings.EqualFold(words[len(words)-1], "set")
	}
	return false
}

func (r *semaBindingResolver) methodAt(offset int) (semaMethodLocation, bool) {
	var found semaMethodLocation
	for _, location := range r.locations {
		if offset <= location.methodStart || offset >= location.methodEnd || (found.methodStart != 0 && location.methodStart <= found.methodStart) {
			continue
		}
		found = location
	}
	return found, found.methodStart != 0
}

func semaMethodLocations(source string, spans semaCodeSpans) []semaMethodLocation {
	var locations []semaMethodLocation
	var braces []int
	for i := 0; i < len(source); i++ {
		if !spans.contains(i) {
			continue
		}
		switch source[i] {
		case '{':
			headerStart := semaHeaderStart(source, i, spans)
			header := source[headerStart:i]
			staticInitializer := false
			if len(braces) > 0 && len(header) >= 6 && strings.EqualFold(header[:6], "static") {
				staticInitializer = true
				for j := headerStart + 6; j < i; j++ {
					if spans.contains(j) && !unicode.IsSpace(rune(source[j])) {
						staticInitializer = false
						break
					}
				}
				if staticInitializer {
					parent := braces[len(braces)-1]
					staticInitializer = semaTypeHeader.MatchString(source[semaHeaderStart(source, parent, spans):parent])
				}
			}
			// SB01 captures initializer-local binds on both routes at API62/67/68.
			// Reuse method scope rules only for a direct type-member initializer.
			if semaMethodHeader(header) || staticInitializer {
				if end := semaMatchingCodeBrace(source, i, spans); end >= 0 {
					typeStart, typeEnd := semaEnclosingTypeRange(source, braces, spans)
					locations = append(locations, semaMethodLocation{methodStart: i, methodEnd: end, headerStart: headerStart, typeStart: typeStart, typeEnd: typeEnd})
				}
			}
			braces = append(braces, i)
		case '}':
			if len(braces) > 0 {
				braces = braces[:len(braces)-1]
			}
		}
	}
	return locations
}

// semaEnclosingTypeRange identifies the closest containing type rather than
// merely the closest brace. Apex callback blocks such as System.runAs(...) use
// braces too, and query binds inside them still see the containing class fields.
func semaEnclosingTypeRange(source string, braces []int, spans semaCodeSpans) (int, int) {
	for i := len(braces) - 1; i >= 0; i-- {
		start := braces[i]
		headerStart := semaHeaderStart(source, start, spans)
		if !semaTypeHeader.MatchString(source[headerStart:start]) {
			continue
		}
		return start, semaMatchingCodeBrace(source, start, spans)
	}
	return -1, -1
}

// semaEnclosingTypeRanges returns containing type bodies from outermost to
// innermost. Nested Apex types can read static fields declared by an enclosing
// type, including from SOQL bind expressions.
func semaEnclosingTypeRanges(source string, typeStart int, spans semaCodeSpans) [][2]int {
	if typeStart < 0 {
		return nil
	}
	braces := semaOpenBraces(source, 0, typeStart+1, spans)
	out := make([][2]int, 0, len(braces))
	for _, start := range braces {
		headerStart := semaHeaderStart(source, start, spans)
		if !semaTypeHeader.MatchString(source[headerStart:start]) {
			continue
		}
		end := semaMatchingCodeBrace(source, start, spans)
		if end > start {
			out = append(out, [2]int{start, end})
		}
	}
	return out
}

func semaBuildBindingScope(source string, methodStart, methodEnd, headerStart, typeStart, typeEnd int, spans semaCodeSpans) semaBindingScope {
	scope := semaMethodBindingScope(source, methodStart, methodEnd, headerStart, typeStart, spans)
	scope.bindings = append(scope.bindings, semaTypeFieldBindings(source, typeStart, spans)...)
	return scope
}

// semaMethodBindingScope collects the parameter and local declarations of one
// method body. Its cost is proportional to that method alone.
func semaMethodBindingScope(source string, methodStart, methodEnd, headerStart, typeStart int, spans semaCodeSpans) semaBindingScope {
	scope := semaBindingScope{methodStart: methodStart, typeStart: typeStart}
	for _, match := range semaBindingDeclarationMatches(source[headerStart:methodStart]) {
		scope.bindings = append(scope.bindings, semaScopedBinding{name: source[headerStart+match[4] : headerStart+match[5]], typeName: strings.TrimSpace(source[headerStart+match[2] : headerStart+match[3]]), start: headerStart + match[2], end: methodEnd})
	}
	for _, match := range semaBindingDeclarationMatches(source[methodStart+1 : methodEnd]) {
		// The regexp consumes a preceding delimiter. Scope belongs to the type
		// token after that delimiter, especially a just-closed catch/block.
		start := methodStart + 1 + match[4]
		scope.bindings = append(scope.bindings, semaScopedBinding{name: source[methodStart+1+match[4] : methodStart+1+match[5]], typeName: strings.TrimSpace(source[methodStart+1+match[2] : methodStart+1+match[3]]), start: start, end: semaDeclarationScopeEnd(source, methodStart+1, start, spans)})
	}
	scope.bindings = append(scope.bindings, semaWhenTypeBindings(source, methodStart+1, methodEnd, spans)...)
	return scope
}

// semaTypeFieldBindings collects field declarations from every enclosing type
// body of typeStart, outermost first. The result depends only on the type, not
// on the method asking, so callers may cache it per type start.
func semaTypeFieldBindings(source string, typeStart int, spans semaCodeSpans) []semaScopedBinding {
	var fields []semaScopedBinding
	for _, typeRange := range semaEnclosingTypeRanges(source, typeStart, spans) {
		fields = append(fields, semaDirectTypeFieldBindings(source, typeRange[0], typeRange[1], spans)...)
	}
	return fields
}

func semaDirectTypeFieldBindings(source string, rangeStart, rangeEnd int, spans semaCodeSpans) []semaScopedBinding {
	var fields []semaScopedBinding
	// Only type-scope declarations survive the filter below, so the scan reads
	// the type body with nested block interiors removed when that cannot
	// change the matches (see semaTypeScopeDeclarationText).
	body := source[rangeStart+1 : rangeEnd]
	scanText, cuts := semaTypeScopeDeclarationText(body, spans.nestedBlocks(rangeStart+1, rangeEnd), rangeStart+1)
	for _, match := range semaBindingDeclarationMatches(scanText) {
		match = cuts.restore(match)
		if !semaDeclarationAtTypeScope(source, rangeStart+1, rangeStart+1+match[4], spans) {
			continue
		}
		fields = append(fields, semaScopedBinding{name: source[rangeStart+1+match[4] : rangeStart+1+match[5]], typeName: strings.TrimSpace(source[rangeStart+1+match[2] : rangeStart+1+match[3]]), field: true, static: semaBindingStaticHeader(source[rangeStart+1+match[0] : rangeStart+1+match[2]])})
	}
	return fields
}

func semaMethodHeader(header string) bool {
	header = strings.TrimSpace(header)
	for _, control := range []string{"if", "for", "while", "switch", "catch", "else"} {
		if len(header) >= len(control) && strings.EqualFold(header[:len(control)], control) && (len(header) == len(control) || !semaIdentifierByte(header[len(control)])) {
			return false
		}
	}
	accessor := strings.Fields(header)
	if len(accessor) == 1 && strings.EqualFold(accessor[0], "get") {
		return true
	}
	if len(accessor) == 2 && strings.EqualFold(accessor[1], "get") {
		switch strings.ToLower(accessor[0]) {
		case "private", "protected", "public", "global":
			return true
		}
	}
	if !strings.HasSuffix(header, ")") {
		return false
	}
	open := matchingOpenParenBefore(header, len(header)-1)
	if open < 0 {
		return false
	}
	nameFields := strings.Fields(header[:open])
	if len(nameFields) == 0 || strings.Contains(nameFields[len(nameFields)-1], ".") {
		return false
	}
	return true
}

func semaIdentifierByte(value byte) bool {
	return value == '_' || value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z' || value >= '0' && value <= '9'
}

func semaHeaderStart(source string, brace int, spans semaCodeSpans) int {
	start := 0
	for i := brace - 1; i >= 0; i-- {
		if !spans.contains(i) {
			continue
		}
		if source[i] == '{' || source[i] == '}' || source[i] == ';' {
			start = i + 1
			break
		}
	}
	// A leading comment belongs to neither a method signature nor a control
	// keyword. Keep it from disguising an if/for block as a nested method.
	for start < brace && (!spans.contains(start) || unicode.IsSpace(rune(source[start]))) {
		start++
	}
	return start
}

func semaOpenBraces(_ string, start, offset int, spans semaCodeSpans) []int {
	return spans.openBraces(start, offset)
}

func semaMatchingCodeBrace(_ string, start int, spans semaCodeSpans) int {
	return spans.matchingBrace(start)
}

func semaEnclosingCodeBraceEnd(source string, start, offset int, spans semaCodeSpans) int {
	braces := semaOpenBraces(source, start, offset, spans)
	if len(braces) == 0 {
		return len(source)
	}
	if end := semaMatchingCodeBrace(source, braces[len(braces)-1], spans); end >= 0 {
		return end
	}
	return len(source)
}

// semaDeclarationScopeEnd returns where a local variable stops being visible:
// at the end of its block, or of its statement when the header of a for or a
// catch declares it.
//
// NATIVE soql_bind_types internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func semaDeclarationScopeEnd(source string, start, declaration int, spans semaCodeSpans) int {
	end := semaEnclosingCodeBraceEnd(source, start, declaration, spans)
	depth := 0
	for i := declaration - 1; i >= start; i-- {
		if !spans.contains(i) {
			continue
		}
		switch source[i] {
		case ')':
			depth++
		case '{', '}':
			return end
		case ';':
			if depth == 0 {
				return end
			}
		case '(':
			if depth > 0 {
				depth--
				continue
			}
			word := strings.TrimRight(source[start:i], " \t\r\n\f")
			from := len(word)
			for from > 0 && semaIdentifierByte(word[from-1]) {
				from--
			}
			if keyword := word[from:]; !strings.EqualFold(keyword, "for") && !strings.EqualFold(keyword, "catch") {
				return end
			}
			return min(end, semaControlledStatementEnd(source, i, end, spans))
		}
	}
	return end
}

// semaControlledStatementEnd returns the end of the statement that follows the
// parentheses at open.
func semaControlledStatementEnd(source string, open, limit int, spans semaCodeSpans) int {
	return semaControlledEnd(source, semaAfterParentheses(source, open, limit, spans), limit, spans)
}

// semaAfterParentheses returns the offset after the parentheses that open at or
// after start.
func semaAfterParentheses(source string, start, limit int, spans semaCodeSpans) int {
	depth := 0
	for i := start; i < limit; i++ {
		if !spans.contains(i) {
			continue
		}
		switch source[i] {
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return i + 1
			}
		}
	}
	return limit
}

// semaNextCode returns the next offset of code that is not space, and the word
// that starts there in lower case.
func semaNextCode(source string, start, limit int, spans semaCodeSpans) (int, string) {
	for start < limit && (!spans.contains(start) || strings.IndexByte(" \t\r\n\f", source[start]) >= 0) {
		start++
	}
	end := start
	for end < limit && semaIdentifierByte(source[end]) {
		end++
	}
	return start, strings.ToLower(source[start:end])
}

// semaControlledEnd returns the offset of the last byte of the statement that
// starts at or after start, with the statements it controls.
func semaControlledEnd(source string, start, limit int, spans semaCodeSpans) int {
	start, word := semaNextCode(source, start, limit, spans)
	if start >= limit {
		return limit
	}
	block := func(from int) int {
		for ; from < limit; from++ {
			if spans.contains(from) && source[from] == '{' {
				if closing := semaMatchingCodeBrace(source, from, spans); closing >= 0 {
					return closing
				}
				return limit
			}
		}
		return limit
	}
	after := start + len(word)
	switch word {
	case "":
		if source[start] == '{' {
			return block(start)
		}
	case "for", "while":
		return semaControlledEnd(source, semaAfterParentheses(source, after, limit, spans), limit, spans)
	case "if":
		end := semaControlledEnd(source, semaAfterParentheses(source, after, limit, spans), limit, spans)
		if next, word := semaNextCode(source, min(end+1, limit), limit, spans); word == "else" {
			return semaControlledEnd(source, next+len(word), limit, spans)
		}
		return end
	case "do":
		end := semaControlledEnd(source, after, limit, spans)
		if next, word := semaNextCode(source, min(end+1, limit), limit, spans); word == "while" {
			end, _ = semaNextCode(source, semaAfterParentheses(source, next, limit, spans), limit, spans)
		}
		return end
	case "try":
		end := block(after)
		for {
			next, word := semaNextCode(source, min(end+1, limit), limit, spans)
			if word != "catch" && word != "finally" {
				return end
			}
			end = block(next)
		}
	case "switch":
		// The value may hold the braces of a collection.
		for ; after < limit; after++ {
			if spans.contains(after) && source[after] == '{' {
				if _, first := semaNextCode(source, after+1, limit, spans); first == "when" {
					return block(after)
				}
			}
		}
		return limit
	}
	depth, before := 0, byte(0)
	for i := start; i < limit; i++ {
		if !spans.contains(i) || strings.IndexByte(" \t\r\n\f", source[i]) >= 0 {
			continue
		}
		switch source[i] {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case '{':
			closing := semaMatchingCodeBrace(source, i, spans)
			if closing < 0 {
				return limit
			}
			// Only the block of System.runAs(user) follows parentheses. Other
			// braces hold the elements of a collection.
			if depth == 0 && before == ')' {
				return closing
			}
			i = closing
		case ';':
			if depth == 0 {
				return i
			}
		}
		before = source[i]
	}
	return limit
}

func semaDeclarationAtTypeScope(source string, start, declaration int, spans semaCodeSpans) bool {
	return len(semaOpenBraces(source, start, declaration, spans)) == 0
}

func inlineQueryBindDiagnostics(ctx queryTextContext, bindings map[string]string, isKnown func(string) bool, anonymousSOQL bool) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	// Literal and comment colons are query text, not executable Apex binds.
	// Keep the original byte offsets for diagnostics on real bind expressions.
	scanText := maskSemaBindingText(ctx.queryText, newSemaCodeSpans(ctx.queryText))
	for _, match := range semaInlineBindPattern.FindAllStringSubmatchIndex(scanText, -1) {
		if len(match) != 4 {
			continue
		}
		if strings.TrimSpace(maskInlineQueryComments(ctx.queryText[match[0]+1:match[2]])) != "" {
			// The bind is a masked string literal: = :'Approved' LIMIT 1.
			continue
		}
		name := ctx.queryText[match[2]:match[3]]
		if strings.EqualFold(name, "true") || strings.EqualFold(name, "false") || strings.EqualFold(name, "null") || strings.EqualFold(name, "new") {
			continue
		}
		if _, ok := bindings[strings.ToLower(name)]; ok {
			continue
		}
		if match[3] < len(ctx.queryText) && ctx.queryText[match[3]] == '(' {
			// Call expressions require the enclosing type/member model, including
			// inherited methods. The lexical bind resolver intentionally leaves
			// them to body semantic analysis rather than mistaking the call head
			// for a variable.
			continue
		}
		dotted := match[3] < len(ctx.queryText) && ctx.queryText[match[3]] == '.'
		if dotted && (strings.EqualFold(name, "this") || isKnown(strings.ToLower(name))) {
			continue
		}
		offset := match[0]
		message := fmt.Sprintf("query bind variable %q is not declared", name)
		if startsWithQueryKeyword(ctx.queryText, "SELECT") || startsWithQueryKeyword(ctx.queryText, "FIND") {
			message = "Variable does not exist: " + name
		}
		item := ctx.diagnostic("GLADESEMA_QUERY_BIND", message, ctx.queryText[match[0]:match[1]], offset)
		if anonymousSOQL && dotted || !anonymousSOQL && ctx.file != "" && startsWithQueryKeyword(ctx.queryText, "SELECT") {
			// Native points at the unresolved name after the bind colon.
			item.NativePosition = new(ctx.locator.position(ctx.queryOffset + match[2]))
		}
		diagnostics = append(diagnostics, item)
	}
	return diagnostics
}

func maskInlineQueryComments(source string) string {
	if source == "" {
		return source
	}
	out := []byte(source)
	const (
		normal = iota
		lineComment
		blockComment
		singleQuote
		doubleQuote
	)
	mode := normal
	escaped := false
	for i := 0; i < len(source); i++ {
		value := source[i]
		switch mode {
		case normal:
			switch {
			case value == '/' && i+1 < len(source) && source[i+1] == '/':
				out[i], out[i+1] = ' ', ' '
				mode = lineComment
				i++
			case value == '/' && i+1 < len(source) && source[i+1] == '*':
				out[i], out[i+1] = ' ', ' '
				mode = blockComment
				i++
			case value == '\'':
				mode = singleQuote
				escaped = false
			case value == '"':
				mode = doubleQuote
				escaped = false
			}
		case lineComment:
			if value == '\n' || value == '\r' {
				mode = normal
			} else {
				out[i] = ' '
			}
		case blockComment:
			if value == '*' && i+1 < len(source) && source[i+1] == '/' {
				out[i], out[i+1] = ' ', ' '
				mode = normal
				i++
			} else if value != '\n' && value != '\r' {
				out[i] = ' '
			}
		case singleQuote, doubleQuote:
			if escaped {
				escaped = false
			} else if value == '\\' {
				escaped = true
			} else if mode == singleQuote && value == '\'' || mode == doubleQuote && value == '"' {
				mode = normal
			}
		}
	}
	return string(out)
}

// queryOptionsBindMessage is the deploy problem for a SET OPTIONS bind of
// another declared type (api68_native queryoptions QO-COMPILE-BAD-67/68).
const queryOptionsBindMessage = "SET OPTIONS bind variable must be of type Database.QueryOptions"

func queryOptionsBindDiagnostics(query soql.Query, ctx queryTextContext, bindings map[string]string) []diagnostic.Diagnostic {
	name := query.OptionsBind
	if name == "" || !semaBindName(name) {
		return nil
	}
	typeName, declared := bindings[strings.ToLower(name)]
	typeName = strings.ToLower(strings.Join(strings.Fields(typeName), ""))
	if !declared || typeName == "" || typeName == "database.queryoptions" || typeName == "system.database.queryoptions" {
		return nil
	}
	item := ctx.diagnostic("GLADESEMA_QUERY_BIND", queryOptionsBindMessage, ":"+name, findQueryIdentifier(ctx.queryText, ":"+name, 0))
	item.NativeMessage = queryOptionsBindMessage
	return []diagnostic.Diagnostic{item}
}

func queryNumericBindDiagnostics(ctx queryTextContext, bindings map[string]string, name, clause string) []diagnostic.Diagnostic {
	if name == "" || !semaBindName(name) {
		return nil
	}
	typeName := strings.ToLower(strings.TrimSpace(bindings[strings.ToLower(name)]))
	if typeName == "integer" || typeName == "int" || typeName == "long" || typeName == "decimal" || typeName == "double" {
		return nil
	}
	offset := findQueryIdentifier(ctx.queryText, ":"+name, 0)
	return []diagnostic.Diagnostic{ctx.diagnostic("GLADESEMA_QUERY_BIND", fmt.Sprintf("%s bind variable %q must have a numeric type", clause, name), ":"+name, offset)}
}

func queryStringBindDiagnostics(ctx queryTextContext, bindings map[string]string, name, clause string) []diagnostic.Diagnostic {
	if name == "" || !semaBindName(name) {
		return nil
	}
	typeName := strings.ToLower(strings.TrimSpace(bindings[strings.ToLower(name)]))
	if typeName == "string" {
		return nil
	}
	offset := findQueryIdentifier(ctx.queryText, ":"+name, 0)
	return []diagnostic.Diagnostic{ctx.diagnostic("GLADESEMA_QUERY_BIND", fmt.Sprintf("%s bind variable %q must have a String type", clause, name), ":"+name, offset)}
}

func queryBindCollectionElementType(typeName string) (string, bool) {
	typeName = strings.TrimSpace(typeName)
	if strings.HasSuffix(typeName, "[]") {
		elementType := strings.TrimSpace(strings.TrimSuffix(typeName, "[]"))
		if elementType != "" {
			return elementType, true
		}
	}
	open := strings.Index(typeName, "<")
	if open <= 0 || !strings.HasSuffix(typeName, ">") {
		return "", false
	}
	switch strings.ToLower(strings.TrimSpace(typeName[:open])) {
	case "list", "set":
		return strings.TrimSpace(typeName[open+1 : len(typeName)-1]), true
	default:
		return "", false
	}
}

func soqlBindName(value storage.Value) (string, bool) {
	if value.Kind != storage.ValueID {
		return "", false
	}
	name := string(value.ID)
	if !strings.HasPrefix(name, ":") || !semaBindName(name[1:]) {
		return "", false
	}
	return name[1:], true
}

func semaBindName(name string) bool {
	for index, char := range name {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || char == '_' || (index > 0 && char >= '0' && char <= '9') {
			continue
		}
		return false
	}
	return name != ""
}

func queryFieldAcceptsBindType(fieldType, bindType string) bool {
	fieldType = strings.ToLower(strings.ReplaceAll(fieldType, " ", ""))
	bindType = strings.ToLower(strings.ReplaceAll(bindType, " ", ""))
	if strings.Contains(bindType, "<") || bindType == "object" || bindType == "sobject" {
		return true
	}
	switch fieldType {
	case "text", "string", "textarea", "longtextarea", "richtextarea", "email", "phone", "url", "picklist", "multipicklist", "encryptedtext":
		return bindType == "string" || bindType == "id"
	case "number", "currency", "percent", "double", "decimal", "integer", "long":
		return bindType == "integer" || bindType == "int" || bindType == "long" || bindType == "decimal" || bindType == "double"
	case "checkbox", "boolean":
		return bindType == "boolean"
	}
	return true
}

type queryTextContext struct {
	file                 string
	queryText            string
	queryOffset          int
	openingBracket       int
	locator              semaSourceLocator
	codeSpans            semaCodeSpans
	selectProjection     bool
	selectFieldOffset    int
	fieldStart, fieldEnd int
	implicitHavingGroup  bool
	// writtenQuery is the bracket content.
	writtenQuery string
	// semiJoins receives the problems of WHERE subqueries, which the query
	// compiler resolves before the outer filter columns.
	semiJoins *[]diagnostic.Diagnostic
}

func (ctx queryTextContext) writtenField() string {
	if ctx.fieldStart < 0 || ctx.fieldEnd <= ctx.fieldStart || ctx.fieldEnd > len(ctx.queryText) {
		return ""
	}
	return ctx.queryText[ctx.fieldStart:ctx.fieldEnd]
}

func queryCompileDiagnosticMessage(ctx queryTextContext, err error) string {
	if ctx.file == "" {
		if message := anonymousQuerySyntaxMessage(ctx, err); message != "" {
			return message
		}
	}
	if message, captured := semiJoinCompileDiagnosticMessage(ctx, err); captured {
		return message
	}
	if message := soql.BindCompileDiagnosticMessage(err); message != "" {
		return message
	}
	var queryErr *soql.QueryError
	if errors.As(err, &queryErr) {
		if queryErr.Uncatchable {
			return queryErr.Message
		}
		if queryErr.CompileSyntax {
			// Native grammar recovery points at the local assignment target.
			// Keep this source context separate from dynamic QueryExceptions.
			prefix := strings.TrimSpace(ctx.locator.source[:ctx.queryOffset])
			if bracket := strings.LastIndex(prefix, "["); bracket >= 0 {
				prefix = strings.TrimSpace(prefix[:bracket])
				statement := prefix[strings.LastIndexAny(prefix, ";{}\n")+1:]
				if equal := strings.LastIndex(statement, "="); equal >= 0 && strings.TrimSpace(statement[equal+1:]) == "" {
					words := strings.Fields(statement[:equal])
					if len(words) >= 2 && semaBindName(words[len(words)-1]) {
						return "Unexpected token '" + words[len(words)-1] + "'."
					}
				}
			}
		}
		if queryErr.Message == "Limit must be a non-negative value" || strings.HasPrefix(queryErr.Message, "WHEN clause operand [") || queryErr.Message == "Missing 'END' at 'FROM'" {
			return queryErr.Message
		}
	}
	return fmt.Sprintf("invalid SOQL query: %v", err)
}

func (c querySemanticsChecker) checkSOQLQuery(query soql.Query, objectName string, ctx queryTextContext, cursor int, aggregateAliases map[string]bool, checkDepth bool) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	// Each relationship tree is checked at its root. Descending into its
	// child selections still checks their fields and other query contracts.
	if checkDepth && c.apiVersion > 0 && c.apiVersion < 61 && soql.ChildQueryDepth(query) > 1 {
		item := ctx.diagnostic("GLADESEMA_QUERY_CONTRACT", "SOQL statements cannot query aggregate relationships more than 1 level away from the root entity object.", "FROM", findQueryIdentifier(ctx.queryText, "FROM", 0))
		diagnostics = append(diagnostics, ctx.atOpeningBracket(item))
	}
	diagnostics = append(diagnostics, queryShapeDiagnostics(query, ctx, c.apiVersion)...)
	if err := soql.UserRecordAccessQueryError(query); err != nil {
		message := err.Error()
		var native *soql.QueryError
		if errors.As(err, &native) {
			message = native.Message
		}
		diagnostics = append(diagnostics, ctx.nativeSOQLDiagnostic("GLADESEMA_QUERY_RELATIONSHIP", message, "UserRecordAccess", findQueryIdentifier(ctx.queryText, "UserRecordAccess", cursor), true))
	}

	object, ok := c.object(objectName)
	objectCursor := findSOQLFromObject(ctx.queryText, objectName, cursor)
	if ok && !c.topLevelTypes[normalizeName(objectName)] &&
		semaStandardObjectAbsentFromShapeWithSchema(c.shapeFeatures, objectName, c.projectObjects[normalizeName(object.Name)]) {
		// Native (standard_object_shape_compile): a static query over an
		// object the declared shape lacks is "Invalid type: Schema.<name>".
		item := ctx.diagnostic("GLADESEMA_QUERY_OBJECT", unknownQueryObjectMessage(objectName), objectName, objectCursor)
		item.NativeMessage = "Invalid type: Schema." + objectName
		if !c.anonymousRoute {
			// standard_object_shape_compile/org.tsv named N02, N07, N08, N10,
			// H11: a named class reports the statement's query at its opening
			// bracket.
			item = ctx.atOpeningBracket(item)
			item.HasNativeTokenRange = true
		}
		return append(diagnostics, item)
	}
	if !ok {
		if !c.isKnownType(normalizeName(objectName)) && ctx.rejectedListQueryDeclaration(objectName) {
			return diagnostics
		}
		// Native named source compiles static SOQL over these reference
		// objects; the query fails at runtime as an unsupported sObject type.
		if _, named := storage.ResolveNamedApexReferenceObjectName(objectName); named && c.namedApexReferenceObjects {
			return diagnostics
		}
		item := ctx.diagnostic("GLADESEMA_QUERY_OBJECT", unknownQueryObjectMessage(objectName), objectName, objectCursor)
		if semaIsExternalManagedPackageAPIName(c.namespace, objectName) && semaRootSOQLFromObject(ctx.queryText, objectCursor) {
			// NATIVE semi_join_package_twin/org.tsv aRoot, aOut, aBoth.
			item.NativeMessage = "Invalid type: Schema." + objectName
			if !c.anonymousRoute {
				item.Message = item.NativeMessage
			}
			item = ctx.atOpeningBracket(item)
		} else if storage.IsReferenceOnlyStandardObject(objectName) {
			item.NativeMessage = "Invalid type: Schema." + objectName
		} else if len(c.projectObjects) > 0 && (apexversion.Range{Since: 50, Until: 69}).Allows(c.requestedAPI) &&
			semaUndeclaredLocalCustomQueryObject(objectName) && semaRootSOQLFromObject(ctx.queryText, objectCursor) {
			// Native (invalid_type_sobject_soql): the statement's own static
			// FROM over a local custom object or custom share the org lacks is
			// "Invalid type: Schema.<name>" at the opening bracket, anonymous,
			// named class and trigger, API 50.0-68.0. Child and semi-join
			// subqueries name their object inside parentheses and keep the
			// merge-base message. Only a project that declares object
			// metadata establishes that the object is absent.
			item.NativeMessage = "Invalid type: Schema." + objectName
			position := ctx.locator.rangeFor(ctx.openingBracket, ctx.openingBracket+1).Start
			item.NativePosition = &position
		}
		return append(diagnostics, item)
	}
	if query.ForUpdate && c.outboundTemplateView(object.Name) {
		item := ctx.openingBracketDiagnostic("GLADESEMA_QUERY_CONTRACT", "SObject type does not allow locking rows")
		item.NativeMessage = item.Message
		return append(diagnostics, item)
	}
	// In API 62 the absent field yields one compile error even when it is
	// repeated in SELECT, GROUP BY and HAVING. Native distinguishes the
	// selected grouping key from a grouping-only reference.
	if c.apiVersion == 62 {
		for _, group := range query.GroupBy {
			field := objectPermissionsQueryField(object.Name, semaSOQLFieldReference(group))
			if !objectPermissionsFieldHidden("62.0", object.Name, field, c.anonymousRoute) {
				continue
			}
			message, token := soql.MissingColumnMessage(field, object.Name), group
			for _, selected := range query.Fields {
				selectedField := objectPermissionsQueryField(object.Name, semaSOQLFieldReference(selected))
				if objectPermissionsFieldHidden("62.0", object.Name, selectedField, c.anonymousRoute) {
					message, token = "Invalid field: '"+field+"'", selected
					break
				}
			}
			offset := findQueryIdentifier(ctx.queryText, token, cursor)
			return append(diagnostics, ctx.objectPermissionsFieldDiagnostic(message, token, offset))
		}
	}
	if item, grouped := c.plainDeveloperAbsentGroupedSelection(object.Name, query, ctx, cursor); grouped {
		return append(diagnostics, item)
	}
	diagnostics = append(diagnostics, contentChildInnerEntityDiagnostics(object, query, ctx, cursor)...)
	order := soqlCheckOrder{}
	if aggregateAliases == nil {
		aggregateAliases = make(map[string]bool)
	}
	for _, aggregate := range query.Aggregates {
		if aggregate.Alias != "" {
			aggregateAliases[strings.ToLower(aggregate.Alias)] = true
		}
		at := findQueryIdentifier(ctx.queryText, aggregate.Field, cursor)
		order.selectAt(at, c.groupedSelectionProblem(ctx, query, aggregate.Field, at, c.checkSOQLAggregateField(object.Name, aggregate, ctx, cursor, true)))
		order.selectAt(at, c.checkSOQLAggregateFieldType(object.Name, aggregate, ctx, cursor))
		order.selectAt(at, c.checkSOQLFieldCapability(object.Name, aggregate.Field, "aggregatable", ctx, cursor))
	}
	projectionCtx := ctx
	projectionCtx.selectProjection = true
	for i, field := range query.Fields {
		projectionCtx.selectFieldOffset = query.SelectFieldOffset(i)
		if strings.EqualFold(query.SecurityMode, "USER_MODE") && c.userGroupContactProjection(object.Name, field) {
			continue
		}
		at := projectionCtx.selectFieldOffset
		if at < 0 {
			at = findQueryIdentifier(ctx.queryText, field, cursor)
		}
		if item, absent := c.plainDeveloperAbsentToLabel(object.Name, field, projectionCtx, cursor); absent {
			order.selectAt(at, []diagnostic.Diagnostic{item})
			continue
		}
		if function, columns := soql.FieldFunctionColumns(field); function != "" && !c.anonymousRoute {
			for _, column := range columns {
				columnCtx, offset := ctx.functionColumn(column.Name, at)
				problems := c.checkSOQLField(object.Name, column.Name, columnCtx, offset)
				// A text function selects the column itself, unless it is in a further call.
				if text := function == "FORMAT" || function == "TOLABEL" || function == "CONVERTCURRENCY"; text && !column.Nested {
					problems = c.groupedSelectionProblem(ctx, query, column.Name, offset, problems)
				} else {
					problems = c.selectionProblem(ctx, column.Name, offset, problems)
				}
				order.selectAt(at, problems)
			}
			order.selectAt(at, c.queryFunctionProblem(querySelect, object.Name, field, ctx, at, len(query.GroupBy) > 0))
			continue
		}
		order.selectAt(at, c.groupedSelectionProblem(ctx, query, field, at, c.checkSOQLField(object.Name, field, projectionCtx, cursor)))
	}
	for i, field := range query.GroupBy {
		if aggregateAliases[strings.ToLower(field)] {
			continue
		}
		fieldCtx := ctx
		fieldCtx.fieldStart, fieldCtx.fieldEnd = query.GroupByFieldSpan(i)
		order.grouped = append(order.grouped, c.checkSOQLField(object.Name, field, fieldCtx, cursor)...)
		order.grouped = append(order.grouped, c.checkSOQLFieldCapability(object.Name, field, "groupable", ctx, cursor)...)
		order.grouped = append(order.grouped, c.queryFunctionProblem(queryGroupBy, object.Name, field, ctx, fieldCtx.fieldStart, true)...)
	}
	for _, key := range query.Order {
		if aggregateAliases[strings.ToLower(key.Field)] || key.RewrittenAggregate {
			continue
		}
		fieldCtx := ctx
		fieldCtx.fieldStart, fieldCtx.fieldEnd = key.FieldSpan[0], key.FieldSpan[1]
		order.sorted = append(order.sorted, c.checkSOQLField(object.Name, key.Field, fieldCtx, cursor)...)
		order.sorted = append(order.sorted, c.checkSOQLFieldCapability(object.Name, key.Field, "sortable", ctx, cursor)...)
		order.sorted = append(order.sorted, c.queryFunctionProblem(queryOrderBy, object.Name, key.Field, ctx, fieldCtx.fieldStart, false)...)
	}
	if query.Where != nil {
		whereCtx := ctx
		whereCtx.semiJoins = nil
		if !c.anonymousRoute {
			whereCtx.semiJoins = &order.semiJoins
		}

		order.filtered = c.checkSOQLCondition(object.Name, *query.Where, whereCtx, cursor, aggregateAliases)
	}
	if query.Having != nil {
		// A select alias is not a column in HAVING.
		havingCursor := findQueryIdentifier(ctx.queryText, "HAVING", cursor) + len("HAVING")
		havingCtx := ctx
		havingCtx.implicitHavingGroup = !query.Having.Parenthesized && query.Having.SourceAnd
		order.having = append(order.having, c.checkSOQLHavingCondition(object.Name, *query.Having, query.HavingAggregates, havingCtx, havingCursor, aggregateAliases)...)
	}
	seenChildren := map[string]bool{}
	childSearch := cursor
	for _, child := range query.ChildQueries {
		childCursor := findChildQueryCursor(ctx.queryText, child.Query.Object, childSearch)
		childOffset := findQueryIdentifier(ctx.queryText, child.Relationship, childCursor)
		childSearch = childOffset + len(child.Relationship)
		if seenChildren[strings.ToLower(child.Relationship)] {
			message := "Cannot follow the same aggregate relationship twice: " + child.Relationship
			item := ctx.nativeSOQLDiagnosticAtColumn("GLADESEMA_QUERY_RELATIONSHIP", message, child.Relationship, childOffset, nativeSOQLColumn(ctx.queryText, childOffset))
			native := ctx.nativeMissingColumnDiagnostic(message, child.Relationship, childOffset, c.anonymousRoute)
			item.NativeMessage, item.NativePosition = native.NativeMessage, native.NativePosition
			order.selectAt(childOffset, []diagnostic.Diagnostic{item})
			continue
		}
		seenChildren[strings.ToLower(child.Relationship)] = true
		if query.InvalidChildOffset(child.Query) {
			order.selectAt(childOffset, []diagnostic.Diagnostic{ctx.diagnostic("GLADESEMA_QUERY_CONTRACT", soql.ChildOffsetMessage, child.Relationship, childOffset)})
		}
		childObject, ok := c.childObjectForRelationship(object.Name, child.Relationship)
		if ok && c.objectAbsentFromOrg(childObject.Name) {
			ok = false
		} else if !ok {
			childObject, ok = c.contentChildObjectForRelationship(object, child)
		}
		if !ok {
			// Native names the relationship as written, also when the parent
			// object precedes it (deployed_components query-relationships Rm08).
			message := soql.MissingRelationshipMessage(child.Query.Object, "FROM part of query call")
			item := ctx.nativeSOQLDiagnostic("GLADESEMA_QUERY_RELATIONSHIP", message, child.Relationship, childOffset, true)
			if c.savedApexClass && (c.apiVersion == 50 || publicSectorChildUnavailableAtAPI(object.Name, child.Relationship, c.apiVersion)) &&
				savedStandardObjectShape(c.shapeFeatures, savedPublicSectorShape) {
				item = ctx.savedQueryDeploymentProblem(item, childOffset, message)
			} else if c.savedApexClass {
				item = ctx.savedChildQueryDeploymentProblem(item, childOffset, message)
			} else if c.anonymousRoute {
				native := ctx.nativeMissingColumnDiagnostic(message, child.Relationship, childOffset, true)
				item.NativeMessage, item.NativePosition = native.NativeMessage, native.NativePosition
			}
			item = c.deployedQueryProblem(ctx, item, childOffset, message)
			order.selectAt(childOffset, []diagnostic.Diagnostic{item})
			continue
		}
		childChecker := c
		if _, synthetic := storage.VersionedPlatformChildObject(childObject.Name, strconv.Itoa(c.apiVersion)+".0"); synthetic {
			// The observed Id-only shape is scoped to this child query; do not
			// publish it into the checker's shared root-object catalog.
			childChecker.added = c.added.clone()
			childChecker.addObject(childObject)
		}
		order.selectAt(childOffset, childChecker.checkSOQLQuery(child.Query, childObject.Name, ctx, childCursor, nil, false))
	}
	for _, spec := range query.Typeofs {
		at := findQueryIdentifier(ctx.queryText, spec.Relationship, cursor)
		field, _, known := c.relationshipField(object.Name, spec.Relationship)
		if !known {
			order.selectAt(at, []diagnostic.Diagnostic{ctx.diagnostic("GLADESEMA_QUERY_RELATIONSHIP", fmt.Sprintf("SOQL query references unknown relationship %q on %s", spec.Relationship, object.Name), spec.Relationship, findQueryIdentifier(ctx.queryText, spec.Relationship, cursor))})
			continue
		}
		if len(field.ReferenceTo) == 1 && !strings.EqualFold(field.ReferenceTo[0], "Name") {
			order.selectAt(at, []diagnostic.Diagnostic{ctx.diagnostic("GLADESEMA_QUERY_RELATIONSHIP", "TYPEOF operand '"+spec.Relationship+"' is not a polymorphic relationship field", spec.Relationship, findQueryIdentifier(ctx.queryText, spec.Relationship, cursor))})
			continue
		}
		for _, whenObject := range spec.WhenObjects() {
			fields := spec.When[whenObject]
			branch, ok := c.object(whenObject)
			whenCursor := findTypeofWhenObject(ctx.queryText, whenObject, cursor)
			if !ok {
				message := "sObject type '" + whenObject + "' is not supported. If you are attempting to use a custom object, be sure to append the '__c' after the entity name. Please reference your WSDL or the describe call for the appropriate names."
				order.selectAt(at, []diagnostic.Diagnostic{ctx.nativeSOQLDiagnostic("GLADESEMA_QUERY_OBJECT", message, whenObject, whenCursor, true)})
				continue
			}
			for _, field := range fields {
				if _, known := c.field(branch.Name, field); !known && !strings.Contains(field, ".") {
					item := ctx.diagnostic("GLADESEMA_QUERY_FIELD", soql.MissingColumnMessage(field, branch.Name), field, findQueryIdentifier(ctx.queryText, field, whenCursor))
					order.selectAt(at, []diagnostic.Diagnostic{c.deployedQueryMessage(ctx, item)})
				} else {
					order.selectAt(at, c.checkSOQLField(branch.Name, field, ctx, whenCursor))
				}
			}
		}
		for _, field := range spec.Else {
			if _, known := c.field("Name", field); !known {
				item := ctx.diagnostic("GLADESEMA_QUERY_FIELD", soql.MissingColumnMessage(field, "Name"), field, findQueryIdentifier(ctx.queryText, field, cursor))
				order.selectAt(at, []diagnostic.Diagnostic{c.deployedQueryMessage(ctx, item)})
			}
		}
	}
	if c.anonymousRoute {
		return append(diagnostics, c.anonymousQueryProblems(object.Name, query, order, ctx, cursor, aggregateAliases)...)
	}
	return append(diagnostics, order.first()...)
}

// The compiler reports an invalid leading root field before a deep child
// projection. Before API 61, the depth itself rejects at the opening bracket.
func (c querySemanticsChecker) childProjectionDiagnostic(query soql.Query, ctx queryTextContext) (diagnostic.Diagnostic, bool) {
	if c.apiVersion <= 0 || c.apiVersion > 68 {
		return diagnostic.Diagnostic{}, false
	}
	for _, child := range query.ChildQueries {
		if soql.ChildQueryDepth(child.Query) == 0 {
			continue
		}
		for _, field := range query.Fields[:child.After] {
			name := semaSOQLFieldReference(field)
			problems := c.checkSOQLField(query.Object, field, ctx, 0)
			if len(problems) == 0 {
				// Named source may carry only a partial standard-object shape.
				// Resolve leading columns against the standard catalog and its
				// project field overlays before diagnosing query depth.
				if strings.ContainsAny(name, ".(") || !storage.IsKnownStandardObject(query.Object) {
					continue
				}
				if _, known := c.field(query.Object, name); known {
					continue
				}
				problems = []diagnostic.Diagnostic{{Code: "GLADESEMA_QUERY_FIELD", Message: soql.MissingColumnMessage(name, query.Object)}}
			}
			problem := problems[0]
			item := ctx.openingBracketDiagnostic(problem.Code, problem.Message)
			item.NativeMessage = problem.NativeMessage
			if item.NativeMessage == "" && !strings.Contains(name, ".") {
				message := soql.MissingColumnMessage(name, query.Object)
				offset := findQueryIdentifier(ctx.queryText, name, 0)
				first, _, _ := strings.Cut(ctx.queryText, "\n")
				item.NativeMessage = firstLineQueryExcerpt(first, offset+1, message)
				if ctx.file == "" {
					item.NativeMessage = "\n" + item.NativeMessage
				}
			}
			return item, true
		}
		if c.apiVersion >= 61 {
			return diagnostic.Diagnostic{}, false
		}
		const message = "SOQL statements cannot query aggregate relationships more than 1 level away from the root entity object."
		item := ctx.openingBracketDiagnostic("GLADESEMA_QUERY_CONTRACT", message)
		item.NativeMessage = message
		item.HasNativeTokenRange = ctx.file != ""
		return item, true
	}
	return diagnostic.Diagnostic{}, false
}

func (c querySemanticsChecker) checkSOQLAggregateFieldType(objectName string, aggregate soql.Aggregate, ctx queryTextContext, cursor int) []diagnostic.Diagnostic {
	function := strings.ToUpper(strings.TrimSpace(aggregate.Func))
	view := function == "COUNT" && c.outboundTemplateView(objectName)
	if function != "SUM" && function != "AVG" && !view {
		return nil
	}
	field, ok := c.field(objectName, aggregate.Field)
	if !ok || semaSOQLNumericAggregateFieldType(field.Type) {
		return nil
	}
	message := fmt.Sprintf("field %s does not support aggregate operator %s", aggregate.Field, function)
	if view {
		offset := findQueryIdentifier(ctx.queryText, aggregate.Field, cursor)
		return []diagnostic.Diagnostic{ctx.nativeMissingColumnDiagnostic(message, aggregate.Field, offset, c.anonymousRoute)}
	}
	return []diagnostic.Diagnostic{ctx.nativeAggregateDiagnostic("GLADESEMA_QUERY_CONTRACT", message, aggregate.Field, findQueryIdentifier(ctx.queryText, aggregate.Field, cursor)-1)}
}

// checkSOQLAggregateField reports an unknown field inside an aggregate function:
// an invalid field in the select list and a missing column in the HAVING clause.
// NATIVE soql_excerpt_columns/org.tsv aSel*, aHav* anonymous 50.0-68.0
func (c querySemanticsChecker) checkSOQLAggregateField(objectName string, aggregate soql.Aggregate, ctx queryTextContext, cursor int, selected bool) []diagnostic.Diagnostic {
	diagnostics := c.checkSOQLField(objectName, aggregate.Field, ctx, cursor)
	if selected && !strings.Contains(aggregate.Field, ".") &&
		len(diagnostics) == 1 && diagnostics[0].Code == "GLADESEMA_QUERY_FIELD" {
		message := "Invalid field: '" + aggregate.Field + "'"
		diagnostics[0] = ctx.nativeSOQLFieldDiagnostic("GLADESEMA_QUERY_FIELD", message, aggregate.Field, cursor, false)
		diagnostics = c.anonymousMissingColumn(diagnostics, objectName, aggregate.Field, ctx, cursor)
	}
	return diagnostics
}

func (c querySemanticsChecker) checkSOQLHavingCondition(objectName string, condition soql.Condition, aggregates []soql.Aggregate, ctx queryTextContext, cursor int, aggregateAliases map[string]bool) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	if condition.Field != "" && !condition.RewrittenAggregate {
		_, known := c.field(objectName, condition.Field)
		if !known && aggregateAliases[strings.ToLower(condition.Field)] {
			// C013: the native alias diagnostic points at the predicate operand.
			offset := findQueryIdentifier(ctx.queryText, condition.Field, cursor) + len(condition.Field)
			for offset < len(ctx.queryText) && isWhitespace(ctx.queryText[offset]) {
				offset++
			}
			if strings.HasPrefix(ctx.queryText[offset:], condition.Op) {
				offset += len(condition.Op)
			}
			for offset < len(ctx.queryText) && isWhitespace(ctx.queryText[offset]) {
				offset++
			}
			diagnostics = append(diagnostics, ctx.nativeAggregateDiagnostic("GLADESEMA_QUERY_FIELD", soql.AggregateHavingColumnMessage(condition.Field, objectName), condition.Field, offset))
		} else {
			fieldCtx := ctx
			fieldCtx.fieldStart, fieldCtx.fieldEnd = condition.FieldSpan[0], condition.FieldSpan[1]
			diagnostics = append(diagnostics, c.checkSOQLField(objectName, condition.HavingField(), fieldCtx, cursor)...)
		}
	} else if condition.RewrittenAggregate {
		// The aggregate is not selected, so its field is read here.
		// NATIVE soql_excerpt_columns/org.tsv nHaving, nHavingOne anonymous 50.0 and 68.0
		for _, aggregate := range aggregates {
			if aggregate.Alias == condition.Field && aggregate.Field != "" {
				diagnostics = append(diagnostics, c.checkSOQLAggregateField(objectName, aggregate, ctx, max(cursor, condition.FieldSpan[0]), false)...)
			}
		}
	}
	for _, nested := range condition.And {
		diagnostics = append(diagnostics, c.checkSOQLHavingCondition(objectName, nested, aggregates, ctx, cursor, aggregateAliases)...)
	}
	for _, nested := range condition.Or {
		diagnostics = append(diagnostics, c.checkSOQLHavingCondition(objectName, nested, aggregates, ctx, cursor, aggregateAliases)...)
	}
	return diagnostics
}

func semaSOQLNumericAggregateFieldType(fieldType string) bool {
	switch strings.ToLower(strings.ReplaceAll(strings.TrimSpace(fieldType), " ", "")) {
	case "number", "currency", "percent", "double", "decimal", "integer", "int", "long":
		return true
	default:
		return false
	}
}

func unknownQueryObjectMessage(name string) string {
	return fmt.Sprintf("SOQL query references unknown SObject %q", name)
}

// queryVersionDiagnostics reports a query form the source API rejects, once per
// written query and at its opening bracket, for class and anonymous source.
// NATIVE soql_version_error_position/org.tsv istest and anonymous 50.0-68.0
func queryVersionDiagnostics(query soql.Query, ctx queryTextContext, apiVersion int) []diagnostic.Diagnostic {
	version := fmt.Sprintf("%d.0", apiVersion)
	if err := soql.ValidateFormulaVersion(query, version); err != nil {
		return []diagnostic.Diagnostic{ctx.openingBracketDiagnostic("GLADESEMA_QUERY_CONTRACT", soql.FormulaWhereVersionMessage)}
	}
	if message, _ := soql.AccessModeError(query, version); message != "" {
		return []diagnostic.Diagnostic{ctx.openingBracketDiagnostic("GLADESEMA_QUERY_CONTRACT", message)}
	}
	return nil
}

// withQueryVersionDiagnostics combines a query's version error with its other
// errors. Native reports one error for the query. Only the unknown object of the
// outer query comes before FORMULA. An unknown name comes before an access mode
// error when the query names it before the mode, and the mode error comes before
// every error after it.
// NATIVE soql_nested_access_mode/org.tsv 50.0-68.0
// NATIVE soql_access_mode_order/org.tsv anonymous 50.0-68.0
func (c querySemanticsChecker) withQueryVersionDiagnostics(query soql.Query, ctx queryTextContext, others []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	version := queryVersionDiagnostics(query, ctx, c.apiVersion)
	if len(version) == 0 {
		return others
	}
	if version[0].Message != soql.FormulaWhereVersionMessage {
		_, before := soql.AccessModeError(query, fmt.Sprintf("%d.0", c.apiVersion))
		if slices.ContainsFunc(c.checkSOQLQuery(before, before.Object, ctx, 0, nil, true), func(item diagnostic.Diagnostic) bool {
			return unknownQueryName(item) || soql.IsSemiJoinOperandMessage(item.Message)
		}) {
			return others
		}
		return version
	}
	if slices.ContainsFunc(others, func(item diagnostic.Diagnostic) bool {
		return item.Code == "GLADESEMA_QUERY_OBJECT" && item.Message == unknownQueryObjectMessage(query.Object)
	}) {
		return others
	}
	return append(version, slices.DeleteFunc(others, unknownQueryName)...)
}

func unknownQueryName(item diagnostic.Diagnostic) bool {
	return item.Code == "GLADESEMA_QUERY_OBJECT" || item.Code == "GLADESEMA_QUERY_RELATIONSHIP" || item.Code == "GLADESEMA_QUERY_FIELD"
}

// FIELDS is rejected before other projection checks below API 51, including
// when the first use is inside a child query.
func soqlFieldsUnavailable(apiVersion int) bool {
	return apiVersion > 0 && apiVersion < 51
}

func queryFieldsVersionDiagnostic(query soql.Query, ctx queryTextContext, apiVersion int) (diagnostic.Diagnostic, bool) {
	if !soqlFieldsUnavailable(apiVersion) || !hasFieldsProjection(query) {
		return diagnostic.Diagnostic{}, false
	}

	const message = "The SOQL FIELDS function is not supported in this version of the API"
	item := ctx.openingBracketDiagnostic("GLADESEMA_QUERY_CONTRACT", message)
	spans := newSemaCodeSpans(ctx.queryText)
	for offset := 0; offset < len(ctx.queryText); offset++ {
		if !spans.contains(offset) || !wordAtFold(ctx.queryText, offset, "FIELDS") {
			continue
		}
		next := semaQueryStart(ctx.queryText, offset+len("FIELDS"))
		if next < len(ctx.queryText) && ctx.queryText[next] == '(' {
			item.NativeMessage = fieldsVersionExcerpt(ctx.queryText, offset, message)
			if ctx.file != "" {
				item.Message = fieldsVersionLocalExcerpt(ctx.queryText, offset, message)
			}
			break
		}
	}
	return item, true
}

func fieldsVersionLocalExcerpt(text string, offset int, message string) string {
	lineStart := strings.LastIndexByte(text[:offset], '\n') + 1
	row := strings.Count(text[:lineStart], "\n") + 1
	line, _, _ := strings.Cut(text[lineStart:], "\n")
	return savedQueryLineExcerpt(line, row, offset-lineStart+1, message, false)
}

// Saved-class deployment points to the opening bracket in Apex source and
// locates the offending token separately inside the query excerpt.
func (ctx queryTextContext) savedQueryDeploymentProblem(item diagnostic.Diagnostic, offset int, message string) diagnostic.Diagnostic {
	if offset >= 0 {
		position := ctx.locator.position(ctx.openingBracket)
		item.NativePosition = &position
		item.NativeMessage = fieldsVersionLocalExcerpt(ctx.queryText, offset, message)
	}
	return item
}

func hasFieldsProjection(query soql.Query) bool {
	for _, field := range query.Fields {
		if strings.HasPrefix(strings.ToUpper(field), "FIELDS(") {
			return true
		}
	}
	for _, child := range query.ChildQueries {
		if hasFieldsProjection(child.Query) {
			return true
		}
	}
	return false
}

// The native excerpt shows the first query line. The caret for a later
// projection uses its offset within that projection's line.
func fieldsVersionExcerpt(text string, offset int, message string) string {
	first, _, _ := strings.Cut(text, "\n")
	if strings.EqualFold(strings.TrimSpace(first), "SELECT") {
		return message
	}
	column := len([]rune(text[:offset])) + 1
	if lineStart := strings.LastIndexByte(text[:offset], '\n'); lineStart >= 0 {
		column = len([]rune(text[lineStart+1 : offset]))
	}
	return firstLineQueryExcerpt(first, column, message)
}

func firstLineQueryExcerpt(line string, column int, message string) string {
	column = max(1, column)
	start := min(len(line), max(0, column-31))
	for start > 0 && !isWhitespace(line[start-1]) {
		start--
	}
	end := min(len(line), column+30)
	for end < len(line) && !isWhitespace(line[end]) {
		end++
	}
	return fmt.Sprintf("%s\n%s^\nERROR at Row:1:Column:%d\n%s",
		strings.TrimRightFunc(line[start:end], unicode.IsSpace), strings.Repeat(" ", max(0, column-1-start)), column, message)
}

func queryShapeDiagnostics(query soql.Query, ctx queryTextContext, apiVersion int) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	diagnosticFor := func(message, token string) {
		diagnostics = append(diagnostics, ctx.diagnostic("GLADESEMA_QUERY_CONTRACT", message, token, findQueryIdentifier(ctx.queryText, token, 0)))
	}
	if knowledgeLatestWithoutArchived(query) {
		diagnosticFor("Implementation restriction: When filtering by isLatestVersion=false, you also filter by PublishStatus = 'archived'", "IsLatestVersion")
	}
	if len(query.Aggregates) > 0 && !query.Count && query.HasLimit && len(query.GroupBy) == 0 {
		diagnosticFor("aggregate SOQL queries require GROUP BY before LIMIT", "LIMIT")
	}
	if query.Count && len(query.GroupBy) > 0 {
		// Native count_query_shapes rows (62.0, 67.0) report this at the query's opening
		// bracket for assignment, for-loop and indexed uses alike.
		start := max(0, ctx.queryOffset-1)
		rng := ctx.locator.rangeFor(start, start+1)
		diagnostics = append(diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESEMA_QUERY_CONTRACT",
			Message:  "COUNT() cannot be used with GROUP BY - use COUNT(Id) instead",
			File:     ctx.file,
			Range:    &rng,
		})
	}
	if strings.EqualFold(query.GroupMode, "ROLLUP") && len(query.GroupBy) > 2 {
		diagnosticFor("ROLLUP supports at most two grouping fields", "ROLLUP")
	}
	if len(query.Typeofs) > 0 && len(query.GroupBy) > 0 {
		diagnosticFor("TYPEOF cannot be combined with GROUP BY", "TYPEOF")
	}
	if query.ForUpdate && len(query.Order) > 0 {
		diagnosticFor("Explicit ORDER BY not allowed when locking rows (Id order is implied)", "FOR UPDATE")
	}
	// For saved Apex, the version rejection at API 50 takes precedence over
	// validating whether the field set is bounded.
	if ctx.file == "" || !soqlFieldsUnavailable(apiVersion) {
		for _, field := range query.Fields {
			if strings.EqualFold(strings.TrimSpace(field), "FIELDS(ALL)") || strings.EqualFold(strings.TrimSpace(field), "FIELDS(CUSTOM)") {
				item := ctx.diagnostic("GLADESEMA_QUERY_CONTRACT", "The SOQL FIELDS function is not supported with an unbounded set of fields in this API.", field, findQueryIdentifier(ctx.queryText, field, 0))
				diagnostics = append(diagnostics, ctx.atOpeningBracket(item))
			}
		}
	}
	return diagnostics
}

func (c querySemanticsChecker) checkSOQLCondition(objectName string, condition soql.Condition, ctx queryTextContext, cursor int, aggregateAliases map[string]bool) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	if function, _, call := strings.Cut(condition.Field, "("); call {
		switch strings.ToUpper(strings.TrimSpace(function)) {
		case "COUNT", "COUNT_DISTINCT", "SUM", "AVG", "MIN", "MAX", "GROUPING":
			// Owned API65/66/67/68 compiler observations reject aggregate
			// operators in WHERE; selected and HAVING aggregates stay valid.
			return []diagnostic.Diagnostic{ctx.diagnostic("GLADESEMA_QUERY_CONTRACT", "WHERE expressions cannot use an aggregate operator, use a HAVING clause instead", condition.Field, cursor)}
		}
	}
	if condition.Subquery != nil {
		problems, accepted := c.semiJoinProblems(objectName, condition, ctx, cursor)
		if ctx.semiJoins != nil {
			*ctx.semiJoins = append(*ctx.semiJoins, problems...)
		} else {
			diagnostics = problems
		}
		if !accepted {
			return diagnostics
		}
	}
	if condition.Formula != nil {
		for _, field := range []string{condition.Formula.Left, condition.Formula.Right} {
			diagnostics = append(diagnostics, c.checkSOQLField(objectName, field, ctx, cursor)...)
			diagnostics = append(diagnostics, c.checkSOQLFieldCapability(objectName, field, "filterable", ctx, cursor)...)
		}
	} else if condition.Field != "" && !aggregateAliases[strings.ToLower(condition.Field)] {
		fieldCtx := ctx
		if c.anonymousRoute || strings.Contains(condition.Field, "(") {
			fieldCtx.fieldStart, fieldCtx.fieldEnd = condition.FieldSpan[0], condition.FieldSpan[1]
		}
		diagnostics = append(diagnostics, c.checkSOQLField(objectName, condition.Field, fieldCtx, cursor)...)
		diagnostics = append(diagnostics, c.queryFunctionProblem(queryWhere, objectName, condition.Field, ctx, condition.FieldSpan[0], false)...)
		values := []storage.Value{condition.Value}
		collection := condition.Op == "IN" || condition.Op == "NOT IN"
		if collection {
			values = condition.Values
			// Retain the existing capability path for unprobed IN diagnostics.
			diagnostics = append(diagnostics, c.checkSOQLFieldCapability(objectName, condition.Field, "filterable", ctx, cursor)...)
		}
		numeric := false
		bound := false
		for _, value := range values {
			numeric = numeric || value.Kind == storage.ValueInteger || value.Kind == storage.ValueDecimal
			bound = bound || value.Kind == storage.ValueID && strings.HasPrefix(string(value.ID), ":")
		}
		field, known := c.field(objectName, condition.Field)
		if !collection && known && schema.IsCustomAddressField(field) {
			// Address compounds have a specific WHERE diagnostic, independent
			// of the literal-type checks for other fields.
			diagnostics = append(diagnostics, c.checkSOQLFieldCapability(objectName, condition.Field, "filterable", ctx, cursor)...)
		} else if bound && !numeric {
			if !collection {
				diagnostics = append(diagnostics, c.checkSOQLFieldCapability(objectName, condition.Field, "filterable", ctx, cursor)...)
			}
		} else {
			diagnostics = append(diagnostics, c.checkQueryFilterLiteral(objectName, condition.Field, numeric, collection, ctx, cursor)...)
		}
	}
	for _, child := range condition.And {
		diagnostics = append(diagnostics, c.checkSOQLCondition(objectName, child, ctx, cursor, aggregateAliases)...)
	}
	for _, child := range condition.Or {
		diagnostics = append(diagnostics, c.checkSOQLCondition(objectName, child, ctx, cursor, aggregateAliases)...)
	}
	return diagnostics
}

// semiJoinProblems returns the problems of one semi-join. It is not accepted
// when its left operand needs no further check.
func (c querySemanticsChecker) semiJoinProblems(objectName string, condition soql.Condition, ctx queryTextContext, cursor int) (problems []diagnostic.Diagnostic, accepted bool) {
	inner := c.checkSOQLQuery(*condition.Subquery, condition.Subquery.Object, ctx, cursor, nil, true)
	if _, known := c.object(condition.Subquery.Object); !known && c.anonymousRoute {
		for i, item := range inner {
			if item.Code == "GLADESEMA_QUERY_OBJECT" && item.NativeMessage == "" {
				// NATIVE soql_excerpt_columns/org.tsv aInnerObj anonymous 50.0-68.0
				object := condition.Subquery.Object
				native := ctx.nativeMissingColumnDiagnostic(soql.MissingObjectMessage(object), object, semiJoinInnerObjectOffset(ctx.queryText, object, cursor), true)
				inner[i].NativeMessage, inner[i].NativePosition = native.NativeMessage, native.NativePosition
			}
		}
	}

	if c.semiJoinTargetName(condition.Subquery.Object) == c.semiJoinTargetName(objectName) {
		object := condition.Subquery.Object
		offset := semiJoinInnerObjectOffset(ctx.queryText, object, cursor)
		return append([]diagnostic.Diagnostic{ctx.nativeMissingColumnDiagnostic(soql.SemiJoinSameObjectMessage, object, offset, c.anonymousRoute)}, inner...), false
	}
	if len(c.semiJoinNameDiagnostics(condition, ctx, cursor)) != 0 {
		return inner, false
	}
	if item, rejected := c.semiJoinFieldDiagnostic(objectName, condition, ctx, cursor); rejected {
		return append([]diagnostic.Diagnostic{item}, inner...), false
	}
	if item, rejected := c.semiJoinOperandDiagnostic(objectName, condition, ctx, cursor); rejected {
		return append([]diagnostic.Diagnostic{item}, inner...), false
	}
	return inner, true
}

// Both inline query languages reject numeric literals on textual fields at
// compile time. Explicit unfilterable metadata takes precedence over type errors.
func (c querySemanticsChecker) checkQueryFilterLiteral(objectName, fieldPath string, numeric, collection bool, ctx queryTextContext, cursor int) []diagnostic.Diagnostic {
	if strings.ContainsAny(fieldPath, ".(") {
		return nil
	}
	field, ok := c.field(objectName, fieldPath)
	if !ok {
		return nil
	}
	filterable := field.Filterable
	if filterable == nil {
		// Source-inferred standard fields can omit describe capabilities.
		if standard := semaStandardSObjectFieldProviderFor(objectName); standard != nil {
			if declared, ok := standard.lookup(fieldPath); ok {
				filterable = declared.Filterable
			}
		}
	}
	message, code := "", "GLADESEMA_QUERY_CONTRACT"
	if filterable != nil && !*filterable {
		if collection {
			return nil // No new unfilterable-field IN behavior without native rows.
		}
		message, code = "field '"+fieldPath+"' can not be filtered in a query call", "GLADESEMA_QUERY_CAPABILITY"
	} else if numeric {
		switch strings.ToLower(field.Type) {
		case "string", "text", "textarea", "picklist", "id":
			message = "value of filter criterion for field '" + fieldPath + "' must be of type string and should be enclosed in quotes"
		}
	}
	if message == "" {
		return nil
	}
	offset := findQueryIdentifier(ctx.queryText, fieldPath, cursor)
	if c.anonymousRoute {
		item := ctx.nativeMissingColumnDiagnostic(message, fieldPath, offset, true)
		item.Code = code
		return []diagnostic.Diagnostic{item}
	}
	return []diagnostic.Diagnostic{c.deployedQueryProblem(ctx, ctx.nativeSOQLDiagnostic(code, message, fieldPath, offset, true), offset, message)}
}

func (c querySemanticsChecker) checkSOQLFieldCapability(objectName, fieldPath, capability string, ctx queryTextContext, cursor int) []diagnostic.Diagnostic {
	// The API 62 field-absence error takes precedence over capability checks.
	if c.apiVersion == 62 && objectPermissionsFieldHidden("62.0", objectName, semaSOQLFieldReference(fieldPath), c.anonymousRoute) {
		return nil
	}
	// Native accepts this ORDER BY at compile time and rejects it at execution.
	// case289_followups/static-adjacent.tsv records APIs 63 through 67 and
	// ORG-RUN.txt records that 68 agrees with 67.
	if c.apiVersion >= 63 && (capability == "sortable" || capability == "groupable") && strings.EqualFold(objectName, "ObjectPermissions") && strings.EqualFold(semaSOQLFieldReference(fieldPath), "PermissionsViewAllFields") {
		return nil
	}
	fieldPath = semaSOQLFieldReference(fieldPath)
	if fieldPath == "" || strings.Contains(fieldPath, ".") || strings.Contains(fieldPath, "(") || !c.hasFieldMetadata(objectName) {
		return nil
	}
	field, ok := c.field(objectName, fieldPath)
	if !ok {
		return nil
	}
	if schema.IsCustomAddressField(field) {
		// Native static SOQL compiles ORDER BY on a custom Address compound and
		// fails only at runtime; WHERE has its own compile-time message.
		if capability == "filterable" {
			offset := findQueryIdentifier(ctx.queryText, fieldPath, cursor)
			return []diagnostic.Diagnostic{ctx.diagnostic("GLADESEMA_QUERY_CAPABILITY", "Address fields can only be filtered using Distance expressions", fieldPath, offset)}
		}
		if capability == "sortable" {
			return nil
		}
	}
	var supported *bool
	switch capability {
	case "filterable":
		supported = field.Filterable
	case "groupable":
		supported = field.Groupable
	case "sortable":
		supported = field.Sortable
	case "aggregatable":
		supported = field.Aggregatable
	}
	if supported == nil || *supported {
		return nil
	}
	offset := findQueryIdentifier(ctx.queryText, fieldPath, cursor)
	return []diagnostic.Diagnostic{ctx.diagnostic("GLADESEMA_QUERY_CAPABILITY", fmt.Sprintf("SOQL field %s.%s is not %s according to describe metadata", objectName, fieldPath, capability), fieldPath, offset)}
}

const maxSOQLParentHops = 5

func (c querySemanticsChecker) checkSOQLField(objectName, fieldPath string, ctx queryTextContext, cursor int) []diagnostic.Diagnostic {
	if function, columns := soql.FieldFunctionColumns(fieldPath); function != "" && !c.anonymousRoute {
		start := cursor
		if ctx.writtenField() != "" {
			start = ctx.fieldStart
		}
		var problems []diagnostic.Diagnostic
		for _, column := range columns {
			columnCtx, offset := ctx.functionColumn(column.Name, start)
			problems = append(problems, c.checkSOQLField(objectName, column.Name, columnCtx, offset)...)
		}
		return problems
	}
	field := objectPermissionsQueryField(objectName, semaSOQLFieldReference(fieldPath))
	if c.anonymousRoute && ctx.selectProjection && strings.EqualFold(objectName, "RecordType") && strings.EqualFold(fieldPath, "IsPersonType") &&
		slices.Contains(c.shapeFeatures, project.PlainDeveloperObjectShape) && c.unavailablePolicyField != nil && c.unavailablePolicyField(objectName, fieldPath) {
		item := ctx.openingBracketDiagnostic("GLADESEMA_QUERY_FIELD", soql.MissingColumnMessage(fieldPath, objectName))
		item.NativeMessage = item.Message
		return []diagnostic.Diagnostic{item}
	}
	if c.apiVersion == 62 && objectPermissionsFieldHidden("62.0", objectName, field, c.anonymousRoute) {
		offset := findQueryIdentifier(ctx.queryText, fieldPath, cursor)
		return []diagnostic.Diagnostic{ctx.objectPermissionsFieldDiagnostic(soql.MissingColumnMessage(field, objectName), fieldPath, offset)}
	}
	if item, missing := c.missingInlineNamespacedField(objectName, semaSOQLFieldReference(fieldPath), ctx, cursor); missing {
		return []diagnostic.Diagnostic{item}
	}
	return c.anonymousMissingColumn(c.checkQueryField(objectName, fieldPath, ctx, cursor, true), objectName, fieldPath, ctx, cursor)
}

// anonymousMissingColumn gives an unknown query field of anonymous Apex the
// native excerpt, which points at the start of the written path.
// NATIVE soql_excerpt_columns/org.tsv aTwo, aNested, nChildAlias, nLines anonymous 50.0-68.0
func (c querySemanticsChecker) anonymousMissingColumn(items []diagnostic.Diagnostic, objectName, fieldPath string, ctx queryTextContext, cursor int) []diagnostic.Diagnostic {
	if !c.anonymousRoute {
		return items
	}
	for i, item := range items {
		at := -1
		for _, text := range []string{"No such column '", "Invalid field: '", "Didn't understand relationship '"} {
			if at < 0 {
				at = strings.Index(item.Message, text)
			}
		}
		if item.NativeMessage != "" || item.Code != "GLADESEMA_QUERY_FIELD" && at < 0 {
			continue
		}
		name := semaSOQLFieldReference(fieldPath)
		message := soql.MissingColumnMessage(name[strings.LastIndexByte(name, '.')+1:], objectName)
		if at >= 0 {
			message = item.Message[at:]
		}
		offset := findQueryIdentifier(ctx.queryText, name, cursor)
		if ctx.writtenField() != "" {
			offset = ctx.fieldStart
		} else if ctx.selectProjection && ctx.selectFieldOffset > 0 {
			for offset = ctx.selectFieldOffset; offset > 0 && isQueryIdentPart(ctx.queryText[offset-1]); offset-- {
			}
		}
		native := ctx.nativeMissingColumnDiagnostic(message, name, offset, true)
		items[i].NativeMessage, items[i].NativePosition = native.NativeMessage, native.NativePosition
	}
	return items
}

func (c querySemanticsChecker) checkQueryField(objectName, fieldPath string, ctx queryTextContext, cursor int, allowIncompleteStandardParent bool) []diagnostic.Diagnostic {
	fieldPath = semaSOQLFieldReference(fieldPath)
	if fieldPath == "" || fieldPath == "COUNT()" || strings.HasPrefix(strings.ToUpper(fieldPath), "FIELDS(") || strings.Contains(fieldPath, "(") {
		return nil
	}
	missing := func(item diagnostic.Diagnostic, field, object string) diagnostic.Diagnostic {
		offset := findQueryIdentifier(ctx.queryText, fieldPath, cursor)
		if ctx.writtenField() != "" {
			offset = ctx.fieldStart
		}
		return c.deployedQueryProblem(ctx, item, offset, soql.MissingColumnMessage(field, object))
	}
	if c.describedUserColumn(objectName, fieldPath) {
		return nil
	}
	if c.savedApexClass && metadataStampUnavailable(c.apiVersion, objectName, fieldPath) {
		if _, known := c.object(objectName); known {
			offset := findQueryIdentifier(ctx.queryText, fieldPath, cursor)
			message := soql.MissingColumnMessage(fieldPath, objectName)
			item := ctx.nativeSOQLDiagnostic("GLADESEMA_QUERY_FIELD", message, fieldPath, offset, true)
			item.HistoricalQueryField = true
			return []diagnostic.Diagnostic{ctx.savedQueryDeploymentProblem(item, offset, message)}
		}
	}
	// A project that only references the standard object marks it partial,
	// so the source API gate runs before the field-metadata check.
	if semaObjectPermissionsViewAllFieldsHidden(fmt.Sprintf("%d.0", c.apiVersion), objectName, fieldPath, c.anonymousRoute) {
		offset := findQueryIdentifier(ctx.queryText, fieldPath, cursor)
		if cursor > 0 {
			return []diagnostic.Diagnostic{missing(ctx.nativeSOQLDiagnostic("GLADESEMA_QUERY_FIELD", soql.MissingColumnMessage(fieldPath, objectName), fieldPath, offset, true), fieldPath, objectName)}
		}
		return []diagnostic.Diagnostic{ctx.diagnostic("GLADESEMA_QUERY_FIELD", fmt.Sprintf("SOQL query references unknown field %s.%s", objectName, fieldPath), fieldPath, offset)}
	}
	// Feature profiles are represented by partial schema objects. Their
	// captured version boundaries remain authoritative for these fields even
	// though unrelated unknown fields on a partial object stay open.
	if !strings.Contains(fieldPath, ".") && c.featureFieldUnavailable(objectName, fieldPath) {
		offset := findQueryIdentifier(ctx.queryText, fieldPath, cursor)
		message := soql.MissingColumnMessage(fieldPath, objectName)
		item := ctx.nativeSOQLDiagnostic("GLADESEMA_QUERY_FIELD", message, fieldPath, offset, true)
		interviewStatus := c.apiVersion == 50 && strings.EqualFold(objectName, "FlowInterview") && strings.EqualFold(fieldPath, "InterviewStatus")
		authFlowDefault := isAuthProviderFlowDefaultField(objectName, fieldPath)
		webStoreColumn := storage.StandardWebStoreOptionUnavailable(objectName, fieldPath, c.apiVersion, c.shapeFeatures, true)
		if webStoreColumn || c.savedKnowledgeQueryFieldUnavailable(objectName, fieldPath) ||
			c.savedApexClass && (interviewStatus || strings.EqualFold(objectName, "PermissionSetAssignment")) {
			// The assignment deployment excerpt counts the separator space
			// after a compact projection comma in its caret column.
			if strings.EqualFold(objectName, "PermissionSetAssignment") && offset > 0 && ctx.queryText[offset-1] == ',' {
				offset++
			}
			item = ctx.savedQueryDeploymentProblem(item, offset, message)
			if webStoreColumn && offset >= 0 {
				if c.anonymousRoute {
					excerpt, rest, _ := strings.Cut(item.NativeMessage, "\n")
					item.NativeMessage = strings.TrimSuffix(excerpt, ",") + "\n" + rest
				} else {
					item.NativeMessage = nativeQueryProblemText(ctx.queryText, cmp.Or(ctx.writtenQuery, ctx.queryText), offset, message)
				}
				if ctx.selectProjection && (c.savedApexClass || c.anonymousRoute) {
					item.Message = item.NativeMessage
				}
			}
		} else if c.plainDeveloperAbsentField(objectName, fieldPath) {
			item = c.plainDeveloperAbsentColumn(ctx, "GLADESEMA_QUERY_FIELD", message, fieldPath, offset)
		} else if c.savedApexClass && authFlowDefault || c.anonymousRoute && (authFlowDefault || c.queryFieldWithheld(objectName, fieldPath)) {
			item = ctx.nativeMissingColumnDiagnostic(message, fieldPath, offset, c.anonymousRoute)
		} else {
			item = missing(item, fieldPath, objectName)
		}
		item.HistoricalQueryField = historicalApexFieldAPI(strconv.Itoa(c.apiVersion) + ".0")
		return []diagnostic.Diagnostic{item}
	}
	// Case lacks a name that no configured feature supplies, even when feature
	// profiles made the schema object partial. A field the project declares
	// itself stays.
	if !strings.Contains(fieldPath, ".") && c.unsuppliedFieldLacking(objectName, fieldPath) {
		if ctx.selectProjection && c.unavailablePolicyField != nil && strings.EqualFold(objectName, "Case") && strings.EqualFold(fieldPath, "SourceId") {
			return []diagnostic.Diagnostic{missing(ctx.nativeSOQLFieldDiagnostic("GLADESEMA_QUERY_FIELD", soql.MissingColumnMessage(fieldPath, objectName), fieldPath, cursor, false), fieldPath, objectName)}
		}
		offset := findQueryIdentifier(ctx.queryText, fieldPath, cursor)
		return []diagnostic.Diagnostic{missing(ctx.nativeSOQLDiagnostic("GLADESEMA_QUERY_FIELD", soql.MissingColumnMessage(fieldPath, objectName), fieldPath, offset, true), fieldPath, objectName)}
	}
	// record_type_shape c2: RecordTypeId of an object with no record type in a
	// declared shape is "No such column" (semaRecordTypeFieldAbsent).
	if c.anonymousRoute && strings.EqualFold(fieldPath, "RecordTypeId") && c.recordTypeFieldUnavailable(objectName) {
		offset := findQueryIdentifier(ctx.queryText, fieldPath, cursor)
		return []diagnostic.Diagnostic{missing(ctx.nativeSOQLDiagnostic("GLADESEMA_QUERY_FIELD", soql.MissingColumnMessage(fieldPath, objectName), fieldPath, offset, true), fieldPath, objectName)}
	}
	// EntityDefinition has no custom columns. Check its anonymous SELECT
	// projections even when a loaded org object contributes a partial schema.
	entityDefinitionCustomProjection := c.anonymousRoute && ctx.selectProjection &&
		c.apiVersion >= 50 && c.apiVersion <= 68 && strings.EqualFold(objectName, "EntityDefinition") &&
		!strings.Contains(fieldPath, ".") && semaHasLowerSuffix(fieldPath, "__c")
	if item, missing := c.withheldPathProblem(objectName, fieldPath, ctx, cursor); missing {
		return []diagnostic.Diagnostic{item}
	}
	// A standard object can be partial even when the local field is declared.
	if apexversion.NewRefusalsApply(c.requestedAPI) && storage.IsNamespacedCustomFieldName(fieldPath) && !c.localPrefix(fieldPath) &&
		!storage.PackageFieldNamespaceAllowed(true, c.sourcelessPackageNamespaces, semaNamespaceFromAPIName(fieldPath)) &&
		c.customFieldDeclared(objectName, storage.StripAnyNamespaceToken(fieldPath)) {
		if _, known := c.field(objectName, fieldPath); !known {
			offset := findQueryIdentifier(ctx.queryText, fieldPath, cursor)
			return []diagnostic.Diagnostic{ctx.nativeMissingColumnDiagnostic(soql.MissingColumnMessage(fieldPath, objectName), fieldPath, offset, c.anonymousRoute)}
		}
	}
	if !entityDefinitionCustomProjection && !c.hasFieldMetadata(objectName) {
		if parts := strings.Split(fieldPath, "."); len(parts) == 2 {
			if target, absent := c.plainDeveloperAbsentParentLeaf(objectName, parts); absent {
				offset := findQueryIdentifier(ctx.queryText, fieldPath, cursor)
				return []diagnostic.Diagnostic{c.plainDeveloperAbsentColumn(ctx, "GLADESEMA_QUERY_FIELD", soql.MissingColumnMessage(parts[1], target), fieldPath, offset)}
			}
		}
		return nil
	}
	offset := findQueryIdentifier(ctx.queryText, fieldPath, cursor)
	if !strings.Contains(fieldPath, ".") {
		if _, ok := c.field(objectName, fieldPath); ok {
			return nil
		}
		if c.allowsIncompleteExternalManagedPackageField(objectName, fieldPath) {
			return nil
		}
		if c.allowsIncompleteExternalManagedPackageObject(objectName) {
			return nil
		}
		if written := ctx.writtenField(); semaNamespaceFromAPIName(fieldPath) != "" || written != "" && !strings.EqualFold(written, fieldPath) {
			return []diagnostic.Diagnostic{missing(ctx.nativeSOQLFieldDiagnostic("GLADESEMA_QUERY_FIELD", soql.MissingColumnMessage(fieldPath, objectName), fieldPath, cursor, false), fieldPath, objectName)}
		}
		if cursor > 0 {
			return []diagnostic.Diagnostic{missing(ctx.nativeSOQLDiagnostic("GLADESEMA_QUERY_FIELD", soql.MissingColumnMessage(fieldPath, objectName), fieldPath, offset, true), fieldPath, objectName)}
		}
		if entityDefinitionCustomProjection && ctx.selectFieldOffset > 0 {
			offset = ctx.selectFieldOffset
		}
		item := ctx.diagnostic("GLADESEMA_QUERY_FIELD", fmt.Sprintf("SOQL query references unknown field %s.%s", objectName, fieldPath), fieldPath, offset)
		if entityDefinitionCustomProjection && offset >= 0 {
			item.NativeMessage = "\n" + fieldsVersionLocalExcerpt(ctx.queryText, offset, soql.MissingColumnMessage(fieldPath, objectName))
			item.HasNativeTokenRange = true
		}
		return []diagnostic.Diagnostic{missing(item, fieldPath, objectName)}
	}
	parts := strings.Split(fieldPath, ".")
	current := objectName
	if len(parts) > 1 && c.apiNamesMatch(objectName, parts[0]) {
		parts = parts[1:]
		if len(parts) == 1 {
			if _, ok := c.field(current, parts[0]); ok {
				return nil
			}
			if c.allowsIncompleteExternalManagedPackageField(current, parts[0]) {
				return nil
			}
			if c.allowsIncompleteExternalManagedPackageObject(current) {
				return nil
			}
			if semaNamespaceFromAPIName(parts[0]) != "" {
				return []diagnostic.Diagnostic{missing(ctx.nativeSOQLFieldDiagnostic("GLADESEMA_QUERY_FIELD", soql.MissingColumnMessage(parts[0], current), fieldPath, cursor, false), parts[0], current)}
			}
			return []diagnostic.Diagnostic{missing(ctx.diagnostic("GLADESEMA_QUERY_FIELD", fmt.Sprintf("SOQL query references unknown field %s.%s via %q", current, parts[0], fieldPath), fieldPath, offset), parts[0], current)}
		}
	}
	// Ordinary paths use the bracket-inclusive column. Namespaced leaves
	// use the query-relative column.
	leaf := parts[len(parts)-1]
	namespacedLeaf := storage.IsNamespacedCustomFieldName(leaf)
	if len(parts)-1 > maxSOQLParentHops {
		message := "cannot query foreign key relationships more than 5 levels away from the root SObject"
		return []diagnostic.Diagnostic{ctx.nativeSOQLFieldDiagnostic("GLADESEMA_QUERY_RELATIONSHIP", message, fieldPath, cursor, !namespacedLeaf)}
	}
	for i, relationship := range parts[:len(parts)-1] {
		if !c.hasFieldMetadata(current) {
			return nil
		}
		if strings.EqualFold(relationship, "UserRecordAccess") {
			if err := soql.UserRecordAccessProjectionError(current, strings.Join(parts[i+1:], ".")); err != nil {
				message := err.Error()
				var native *soql.QueryError
				if errors.As(err, &native) {
					message = native.Message
				}
				return []diagnostic.Diagnostic{ctx.nativeSOQLDiagnostic("GLADESEMA_QUERY_RELATIONSHIP", message, fieldPath, offset, true)}
			}
			return nil
		}
		field, target, ok := c.relationshipField(current, relationship)
		if !ok {
			if c.allowsIncompleteExternalManagedPackageObject(current) {
				return nil
			}
			message := soql.MissingRelationshipMessage(relationship, "field path")
			return []diagnostic.Diagnostic{c.deployedQueryProblem(ctx, ctx.nativeSOQLDiagnostic("GLADESEMA_QUERY_RELATIONSHIP", message, fieldPath, offset, true), offset, message)}
		}
		if i == len(parts)-2 && strings.EqualFold(parts[len(parts)-1], "Type") && (len(field.ReferenceTo) > 1 || len(field.ReferenceTo) == 1 && strings.EqualFold(field.ReferenceTo[0], "Name")) {
			return nil
		}
		current = target
	}
	// A parent field the declared plain Developer shape lacks is rejected
	// even when the parent's schema object is partial.
	if c.plainDeveloperAbsentField(current, leaf) {
		return []diagnostic.Diagnostic{c.plainDeveloperAbsentColumn(ctx, "GLADESEMA_QUERY_FIELD", soql.MissingColumnMessage(leaf, current), fieldPath, offset)}
	}
	if allowIncompleteStandardParent && storage.IsKnownStandardObject(current) && !c.hasFieldMetadata(current) {
		return nil
	}
	if _, ok := c.field(current, leaf); !ok {
		if c.allowsIncompleteExternalManagedPackageField(current, leaf) {
			return nil
		}
		if c.allowsIncompleteExternalManagedPackageObject(current) {
			return nil
		}
		message := soql.MissingColumnMessage(leaf, current)
		return []diagnostic.Diagnostic{missing(ctx.nativeSOQLFieldDiagnostic("GLADESEMA_QUERY_FIELD", message, fieldPath, cursor, !namespacedLeaf), leaf, current)}
	}
	return nil
}

func semaSOQLFieldReference(fieldPath string) string {
	fieldPath = strings.TrimSpace(fieldPath)
	if fieldPath == "" || strings.Contains(fieldPath, "(") {
		return fieldPath
	}
	parts := strings.Fields(fieldPath)
	switch {
	case len(parts) >= 3 && strings.EqualFold(parts[len(parts)-2], "AS"):
		return strings.Join(parts[:len(parts)-2], " ")
	case len(parts) >= 2:
		return parts[0]
	default:
		return fieldPath
	}
}

func (c querySemanticsChecker) checkSOSLQuery(query sosl.Query, ctx queryTextContext) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	cursor := keywordIndexFold(ctx.queryText, "RETURNING")
	if cursor < 0 {
		cursor = 0
	} else {
		cursor += len("RETURNING")
	}
	for _, returning := range query.Returning {
		objectCursor := findQueryIdentifier(ctx.queryText, returning.Object, cursor)
		object, ok := c.object(returning.Object)
		if !ok {
			item := ctx.diagnostic("GLADESEMA_QUERY_OBJECT", fmt.Sprintf("SOSL RETURNING references unknown SObject %q", returning.Object), returning.Object, objectCursor)
			if !c.anonymousRoute || semaIsExternalManagedPackageAPIName(c.namespace, returning.Object) {
				item.NativeMessage = soql.MissingObjectMessage(strings.ToLower(returning.Object))
				item.NativePosition = new(ctx.locator.position(ctx.openingBracket))
			}
			diagnostics = append(diagnostics, item)
			cursor = maxInt(objectCursor+len(returning.Object), cursor)
			continue
		}
		cursor = maxInt(objectCursor+len(returning.Object), cursor)
		if c.customSchemaClosed && !c.anonymousRoute && !object.EnableSearch && semaHasAPISuffixFold(object.Name, "__c") || c.outboundTemplateView(object.Name) {
			item := ctx.diagnostic("GLADESEMA_QUERY_OBJECT", "entity type "+object.Name+" does not support search", returning.Object, objectCursor)
			item.NativeMessage = item.Message
			item.NativePosition = new(ctx.locator.position(ctx.openingBracket))
			diagnostics = append(diagnostics, item)
			continue
		}
		for _, field := range returning.Fields {
			fieldCursor := findQueryIdentifier(ctx.queryText, field.Field, cursor)
			// C012: named-source inference can mark Account partial even though
			// its standard field provider remains authoritative for SOSL.
			if !c.hasFieldMetadata(object.Name) && !storage.IsKnownStandardObject(object.Name) {
				cursor = maxInt(fieldCursor+len(field.Field), cursor)
				continue
			}
			if strings.Contains(field.Field, ".") {
				path := c.checkQueryField(object.Name, field.Field, ctx, cursor, false)
				if len(path) == 0 {
					cursor = maxInt(fieldCursor+len(field.Field), cursor)
					continue
				}
				if !c.anonymousRoute {
					for i := range path {
						if path[i].Code == "GLADESEMA_QUERY_FIELD" {
							path[i].Code = "GLADESEMA_SOSL_FIELD"
						}
					}
					diagnostics = append(diagnostics, path...)
					cursor = maxInt(fieldCursor+len(field.Field), cursor)
					continue
				}
			}
			if c.plainDeveloperAbsentField(object.Name, field.Field) {
				diagnostics = append(diagnostics, c.plainDeveloperAbsentColumn(ctx, "GLADESEMA_SOSL_FIELD", soql.MissingColumnMessage(field.Field, object.Name), field.Field, fieldCursor))
			} else if _, ok := c.field(object.Name, field.Field); !ok {
				message := soql.MissingColumnMessage(field.Field, object.Name)
				item := ctx.nativeSOQLDiagnostic("GLADESEMA_SOSL_FIELD", message, field.Field, fieldCursor, true)
				// NATIVE package_search_identity and package_schema_identity.
				if !object.EnableSearch && !object.Partial && semaHasAPISuffixFold(object.Name, "__c") {
					item.NativeMessage = "entity type " + object.Name + " does not support search"
				} else if c.anonymousRoute && storage.IsNamespacedCustomFieldName(field.Field) && fieldCursor >= 0 {
					item.NativeMessage = "\n" + savedQueryLineExcerpt(ctx.queryText, 1, fieldCursor+1, message, false)
				}
				diagnostics = append(diagnostics, c.deployedQueryProblem(ctx, item, fieldCursor, message))
			}
			cursor = maxInt(fieldCursor+len(field.Field), cursor)
		}
		diagnostics = append(diagnostics, c.checkSOSLFilterLiteral(object.Name, returning.Where, ctx, cursor)...)
		for _, order := range returning.OrderBy {
			diagnostics = append(diagnostics, c.checkSOSLNamespacedField(object.Name, order.Field, ctx, cursor)...)
		}
	}
	if !c.anonymousRoute && len(diagnostics) > 1 {
		// Deployment stops at the first problem of a search.
		return diagnostics[:1]
	}
	return diagnostics
}

func (c querySemanticsChecker) checkSOSLFilterLiteral(objectName string, condition *sosl.Condition, ctx queryTextContext, cursor int) []diagnostic.Diagnostic {
	if condition == nil {
		return nil
	}
	numeric := false
	if !condition.ValueQuoted && !condition.ValueIsNull && condition.Bind == "" {
		_, err := strconv.ParseFloat(condition.Value, 64)
		numeric = err == nil
	}
	for i := range condition.UnquotedValues {
		if _, err := strconv.ParseFloat(condition.Values[i], 64); err == nil {
			numeric = true
		}
	}
	collection := condition.Operator == "IN" || condition.Operator == "NOT IN"
	diagnostics := c.checkSOSLNamespacedField(objectName, condition.Field, ctx, cursor)
	if condition.Bind == "" {
		diagnostics = append(diagnostics, c.checkQueryFilterLiteral(objectName, condition.Field, numeric, collection, ctx, cursor)...)
	}
	for _, child := range condition.And {
		diagnostics = append(diagnostics, c.checkSOSLFilterLiteral(objectName, &child, ctx, cursor)...)
	}
	for _, child := range condition.Or {
		diagnostics = append(diagnostics, c.checkSOSLFilterLiteral(objectName, &child, ctx, cursor)...)
	}
	return diagnostics
}

// Qualified package field names can be checked against an authoritative
// schema before an inline search runs, including filters and sort keys.
func (c querySemanticsChecker) checkSOSLNamespacedField(objectName, path string, ctx queryTextContext, cursor int) []diagnostic.Diagnostic {
	leaf := path[strings.LastIndexByte(path, '.')+1:]
	if semaNamespaceFromAPIName(leaf) == "" && !c.queryFieldWithheld(objectName, path) {
		return nil
	}
	return c.checkQueryField(objectName, path, ctx, cursor, false)
}

// localPrefix reports a prefix that can stand for the project's own names: its
// namespace, a nested project's, or one that is declared nowhere.
// readDeclaredAsEarlier lets a source saved before API 50 read a local name
// under the prefix of a declared package, as Glade 0.5.4 did.
func (c *querySemanticsChecker) readDeclaredAsEarlier() {
	if !apexversion.NewRefusalsApply(c.requestedAPI) {
		c.declaredPackages = nil
	}
}

func (c querySemanticsChecker) localPrefix(name string) bool {
	return localSchemaPrefix(c.namespace, c.sourceNamespaces, name) || c.undeclaredPrefix(name)
}

// undeclaredPrefix matches storage.OrgState.UndeclaredLocalName.
func (c querySemanticsChecker) undeclaredPrefix(name string) bool {
	return semaNamespaceFromAPIName(name) != "" && !localSchemaPrefix(c.namespace, c.sourceNamespaces, name) &&
		!localSchemaPrefix("", c.declaredPackages, name)
}

func localSchemaPrefix(namespace string, sources []string, name string) bool {
	prefix := semaNamespaceFromAPIName(name)
	return prefix != "" && (strings.EqualFold(prefix, namespace) || slices.ContainsFunc(sources, func(ns string) bool { return strings.EqualFold(ns, prefix) }))
}

func (c querySemanticsChecker) object(name string) (schema.Object, bool) {
	key := normalizeName(name)
	if object, ok := c.knownObject(key); ok {
		// The project's own object comes before a stub inferred from source.
		if object.Partial && !c.projectObjects[key] && c.undeclaredPrefix(name) {
			if own, ok := c.knownObject(normalizeName(semaSchemaLocalAPIName(name))); ok {
				return own, true
			}
		}
		return object, true
	}
	if namespaced, ok := semaProjectNamespacedAPIName(c.namespace, name); ok {
		if object, ok := c.knownObject(normalizeName(namespaced)); ok {
			return object, true
		}
	}
	// A nested project can still be addressed by its unique short name.
	var nested schema.Object
	for _, namespace := range c.sourceNamespaces {
		qualified, ok := semaProjectNamespacedAPIName(namespace, name)
		if !ok {
			break
		}
		if object, found := c.knownObject(normalizeName(qualified)); found {
			if nested.Name != "" && !strings.EqualFold(nested.Name, object.Name) {
				return schema.Object{}, false
			}
			nested = object
		}
	}
	if nested.Name != "" {
		return nested, true
	}
	if local := semaSchemaLocalAPIName(name); !strings.EqualFold(local, name) && c.localPrefix(name) {
		if object, ok := c.knownObject(normalizeName(local)); ok {
			return object, true
		}
	}
	if strings.EqualFold(name, "Name") {
		object := schema.Object{Name: "Name", Fields: []schema.Field{
			{Name: "Id", Type: "Id"},
			{Name: "Name", Type: "Text"},
			{Name: "Type", Type: "Text"},
		}}
		c.addObject(object)
		return object, true
	}
	canonical, ok := storage.ResolveKnownStandardObjectName(name)
	if !ok {
		return schema.Object{}, false
	}
	object := schema.Object{Name: canonical}
	c.addObject(object)
	return object, true
}

func (c querySemanticsChecker) field(objectName, fieldName string) (schema.Field, bool) {
	object, ok := c.object(objectName)
	if !ok {
		return schema.Field{}, false
	}
	provider := c.provider(normalizeName(object.Name))
	if provider == nil {
		return schema.Field{}, false
	}
	if c.featureFieldUnavailable(object.Name, fieldName) {
		return schema.Field{}, false
	}
	if field, ok := provider.lookup(fieldName); ok {
		return field, true
	}
	if c.localPrefix(fieldName) {
		if field, ok := provider.lookup(semaSchemaLocalAPIName(fieldName)); ok {
			return field, true
		}
	}
	if field, ok := c.locationComponentField(object.Name, fieldName); ok {
		return field, true
	}
	if token, present, _ := c.permissionToken(object.Name, fieldName); present {
		return semaSchemaFieldsFromStandardDefinition(storage.ObjectDefinition{Fields: map[string]storage.Field{token.APIName: token}})[0], true
	}
	return schema.Field{}, false
}

// permissionToken reads the captured permission inventory of the org shape. It
// also holds the fields that the schema leaves out because they need a feature.
func (c querySemanticsChecker) permissionToken(objectName, fieldName string) (field storage.Field, present, observed bool) {
	if !storage.PermissionTokenName(objectName, fieldName) {
		return storage.Field{}, false, false
	}
	profile, known := c.permissionProfile()
	if !known {
		return storage.Field{}, false, false
	}
	return storage.PermissionToken(profile, objectName, fieldName, c.apiVersion)
}

func (c querySemanticsChecker) unsuppliedFieldLacking(objectName, fieldName string) bool {
	canonical, standard := storage.ResolveKnownStandardObjectName(objectName)
	// The shared catalog can include a Case field absent from the active shape.
	if standard && canonical == "Case" && c.unavailablePolicyField != nil && c.unavailablePolicyField(canonical, fieldName) {
		return true
	}
	if !standard || !storage.StandardObjectUnsuppliedFieldRejected(canonical, fieldName, c.shapeFeatures) {
		return false
	}
	if _, present, _ := c.permissionToken(canonical, fieldName); present {
		return false
	}
	if object, ok := c.object(objectName); ok {
		if provider := c.provider(normalizeName(object.Name)); provider != nil {
			declared := false
			provider.visitDeclared(func(field schema.Field) {
				if field.File != "" && strings.EqualFold(field.Name, fieldName) {
					declared = true
				}
			})
			return !declared
		}
	}
	return true
}

func (c querySemanticsChecker) savedKnowledgeQueryFieldUnavailable(objectName, fieldName string) bool {
	// knowledge_saved_class/org.tsv pins these inline SOQL boundaries on a
	// Knowledge-enabled Developer org.
	if !c.savedApexClass || !strings.EqualFold(objectName, "KnowledgeArticleVersion") || c.apiVersion < 50 ||
		!slices.Contains(c.shapeFeatures, "KnowledgeEnabled") || !slices.Contains(c.shapeFeatures, project.StandardFieldEditionDeveloper) {
		return false
	}
	return (c.apiVersion < 58 && strings.EqualFold(fieldName, "NextReviewDate")) ||
		(c.apiVersion < 59 && strings.EqualFold(fieldName, "LargeLanguageModel"))
}

func isAuthProviderFlowDefaultField(objectName, fieldName string) bool {
	return strings.EqualFold(objectName, "AuthProvider") &&
		(strings.EqualFold(fieldName, "FlowDefaultAccountId") || strings.EqualFold(fieldName, "FlowDefaultProfileId"))
}

func (c querySemanticsChecker) queryFieldWithheld(objectName, fieldName string) bool {
	object, ok := c.object(objectName)
	for _, withheld := range object.WithheldFields {
		if strings.EqualFold(withheld, fieldName) {
			return true
		}
	}
	if !c.customSchemaClosed || !semaHasAPISuffixFold(fieldName, "__c") && !semaHasAPISuffixFold(fieldName, "__s") || strings.Contains(fieldName, ".") {
		return false
	}
	if !ok {
		canonical, standard := storage.ResolveKnownStandardObjectName(objectName)
		return standard && !semaHasAPISuffixFold(canonical, "ChangeEvent")
	}
	return !semaHasAPISuffixFold(object.Name, "ChangeEvent") && !schema.CustomFieldDeclared(object.Name, fieldName, func(owner, name string) (string, bool) {
		declared := object
		if owner != object.Name {
			declared, _ = c.object(owner)
		}
		for _, field := range declared.Fields {
			if strings.EqualFold(field.Name, name) {
				return field.Type, true
			}
		}
		return "", false
	})
}

func (c querySemanticsChecker) featureFieldUnavailable(objectName, fieldName string) bool {
	// NATIVE a query knows the permission fields that a field token knows
	// permission_fields_by_shape/tokens.tsv istest 50.0-68.0
	_, present, permissionUnknown := c.permissionToken(objectName, fieldName)
	if present {
		return false
	}
	if c.queryFieldWithheld(objectName, fieldName) {
		return true
	}
	capturedFlowField := c.savedApexClass && c.apiVersion == 50 &&
		strings.EqualFold(objectName, "FlowInterview") && strings.EqualFold(fieldName, "InterviewStatus") &&
		savedFlowInterviewStatusShape(c.shapeFeatures)
	sourceUnavailable := permissionUnknown || capturedFlowField || c.savedKnowledgeQueryFieldUnavailable(objectName, fieldName) ||
		storage.StandardWebStoreOptionUnavailable(objectName, fieldName, c.apiVersion, c.shapeFeatures, true) ||
		storage.StandardFieldAbsentFromDeveloperShape(objectName, fieldName, c.shapeFeatures)
	if !sourceUnavailable && !storage.StandardFeatureHasVersionedFields(objectName) && !storage.StandardFeatureHasNamedOnlyFields(objectName) &&
		(!storage.StandardAccountTier(objectName, fieldName) || !apexversion.NewRefusalsApply(c.requestedAPI)) {
		return false
	}
	visible, captured := storage.StandardSourceFieldVersion(objectName, fieldName, strconv.Itoa(c.apiVersion)+".0")
	if !sourceUnavailable && !(captured && !visible) && (c.namedApexReferenceObjects || !storage.StandardFeatureNamedOnlyField(objectName, fieldName)) {
		return false
	}
	if object, ok := c.object(objectName); ok {
		if provider := c.provider(normalizeName(object.Name)); provider != nil {
			declared := false
			provider.visitDeclared(func(field schema.Field) {
				if field.File != "" && strings.EqualFold(field.Name, fieldName) {
					declared = true
				}
			})
			return !declared
		}
	}
	return true
}

func (c querySemanticsChecker) recordTypeFieldUnavailable(objectName string) bool {
	object, ok := c.object(objectName)
	return ok && !semaIsExternalManagedPackageAPIName(c.namespace, object.Name) &&
		semaDeclaredShapeLacksRecordTypeField(c.shapeFeatures, object.Name, []schema.Object{object})
}

func (c querySemanticsChecker) locationComponentField(objectName, fieldName string) (schema.Field, bool) {
	component := ""
	baseName := ""
	switch {
	case strings.HasSuffix(fieldName, "__Latitude__s"):
		component = "Latitude"
		baseName = strings.TrimSuffix(fieldName, "__Latitude__s") + "__c"
	case strings.HasSuffix(fieldName, "__Longitude__s"):
		component = "Longitude"
		baseName = strings.TrimSuffix(fieldName, "__Longitude__s") + "__c"
	default:
		return schema.Field{}, false
	}
	baseField, ok := c.field(objectName, baseName)
	if !ok || !strings.EqualFold(baseField.Type, "Location") {
		return schema.Field{}, false
	}
	return schema.Field{Name: fieldName, Label: baseField.Label + " " + component, Type: "Number"}, true
}

func (c querySemanticsChecker) hasFieldMetadata(objectName string) bool {
	object, ok := c.object(objectName)
	if !ok {
		return false
	}
	if object.Partial {
		return false
	}
	provider := c.provider(normalizeName(object.Name))
	return provider != nil && provider.hasFields()
}

func (c querySemanticsChecker) hasDeclaredFieldMetadata(objectName string) bool {
	object, ok := c.object(objectName)
	if !ok {
		return false
	}
	return c.declaredFieldCount(normalizeName(object.Name)) > 0
}

func (c querySemanticsChecker) allowsIncompleteExternalManagedPackageObject(objectName string) bool {
	object, ok := c.object(objectName)
	if !ok {
		return false
	}
	namespace := semaNamespaceFromAPIName(object.Name)
	if namespace == "" {
		return false
	}
	return c.namespace == "" || !strings.EqualFold(namespace, c.namespace)
}

func (c querySemanticsChecker) allowsIncompleteExternalManagedPackageField(objectName, fieldName string) bool {
	fieldNamespace := semaNamespaceFromAPIName(fieldName)
	if fieldNamespace == "" || strings.EqualFold(fieldNamespace, c.namespace) {
		return false
	}
	object, ok := c.object(objectName)
	if !ok {
		return false
	}
	if objectNamespace := semaNamespaceFromAPIName(object.Name); objectNamespace != "" {
		return !strings.EqualFold(objectNamespace, c.namespace)
	}
	if _, ok = storage.StandardObjectDefinition(object.Name); !ok {
		return false
	}
	// Native rows accept a namespaced field on a standard object only for an
	// installed package. Declared dependencies stand for installed packages;
	// a project that declares none keeps every namespace open.
	return storage.PackageFieldNamespaceAllowed(c.packageFieldsNarrow, c.sourcelessPackageNamespaces, fieldNamespace)
}

func (c querySemanticsChecker) relationshipField(objectName, relationshipName string) (schema.Field, string, bool) {
	object, ok := c.object(objectName)
	if !ok {
		return schema.Field{}, "", false
	}
	provider := c.provider(normalizeName(object.Name))
	if provider == nil {
		return c.inferredPackageParentRelationshipField(relationshipName)
	}
	var matched schema.Field
	found := false
	provider.visit(func(field schema.Field) {
		if found {
			return
		}
		if c.apiNamesMatch(field.RelationshipName, relationshipName) && len(field.ReferenceTo) > 0 {
			matched = field
			found = true
		}
	})
	if found {
		target := matched.ReferenceTo[0]
		targetObject, hasTargetObject := c.object(target)
		canonicalTarget, hasCanonicalTarget := c.standardTargetForPackageRelationship(matched.RelationshipName, target)
		if !hasCanonicalTarget {
			canonicalTarget, hasCanonicalTarget = c.standardTargetForPackageRelationship(relationshipName, target)
		}
		if hasTargetObject && (!hasCanonicalTarget || c.hasDeclaredFieldMetadata(targetObject.Name)) {
			return matched, targetObject.Name, true
		}
		if hasCanonicalTarget {
			target = canonicalTarget
		}
		if targetObject, ok := c.object(target); ok {
			target = targetObject.Name
		}
		return matched, target, true
	}
	return c.inferredPackageParentRelationshipField(relationshipName)
}

func (c querySemanticsChecker) standardTargetForPackageRelationship(relationshipName, target string) (string, bool) {
	relationshipName = strings.TrimSpace(relationshipName)
	if !semaHasLowerSuffix(relationshipName, "__r") {
		return "", false
	}
	hasNamespace := semaHasNamespaceToken(relationshipName)
	if !hasNamespace && c.namespace == "" {
		return "", false
	}
	candidates := []string{}
	if local, ok := semaProjectLocalAPIName(c.namespace, relationshipName); ok {
		candidates = append(candidates, strings.TrimSuffix(local, "__r"))
	}
	// Another package's lookup can point at a standard object, which is no local
	// twin: npe01__Opportunity__r reads an Opportunity.
	if local := semaSchemaLocalAPIName(relationshipName); !strings.EqualFold(local, relationshipName) {
		candidates = append(candidates, strings.TrimSuffix(local, "__r"))
	}
	if !hasNamespace {
		candidates = append(candidates, strings.TrimSuffix(relationshipName, "__r"))
	}
	for _, candidate := range candidates {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		targetLocal := semaSchemaLocalAPIName(target)
		if !strings.EqualFold(targetLocal, candidate+"__c") {
			continue
		}
		if _, ok := storage.StandardObjectDefinition(candidate); ok {
			return candidate, true
		}
	}
	return "", false
}

func (c querySemanticsChecker) inferredPackageParentRelationshipField(relationshipName string) (schema.Field, string, bool) {
	relationshipName = strings.TrimSpace(relationshipName)
	if !semaHasLowerSuffix(relationshipName, "__r") {
		return schema.Field{}, "", false
	}
	candidates := []string{}
	if local, ok := semaProjectLocalAPIName(c.namespace, relationshipName); ok {
		candidates = append(candidates, strings.TrimSuffix(local, "__r"))
		candidates = append(candidates, strings.TrimSuffix(local, "__r")+"__c")
	}
	if local := semaSchemaLocalAPIName(relationshipName); !strings.EqualFold(local, relationshipName) && c.localPrefix(relationshipName) {
		candidates = append(candidates, strings.TrimSuffix(local, "__r"))
		candidates = append(candidates, strings.TrimSuffix(local, "__r")+"__c")
	}
	if c.namespace != "" && !semaHasNamespaceToken(relationshipName) {
		candidates = append(candidates, strings.TrimSuffix(relationshipName, "__r"))
	}
	candidates = append(candidates, strings.TrimSuffix(relationshipName, "__r")+"__c")
	seen := make(map[string]bool, len(candidates))
	for _, candidate := range candidates {
		candidate = strings.TrimSpace(candidate)
		key := normalizeName(candidate)
		if candidate == "" || seen[key] {
			continue
		}
		seen[key] = true
		if object, ok := c.object(candidate); ok {
			return schema.Field{Name: strings.TrimSuffix(relationshipName, "__r") + "__c", Type: "Lookup", RelationshipName: relationshipName, ReferenceTo: []string{object.Name}}, object.Name, true
		}
	}
	return schema.Field{}, "", false
}

// The saved Industries fixture rejects forms and applicants through API 58, and fees only at API 50.
func publicSectorChildUnavailableAtAPI(parentObject, relationship string, api int) bool {
	if api < 50 || api > 58 || !strings.EqualFold(parentObject, "Account") {
		return false
	}
	return strings.EqualFold(relationship, "ApplicationForms") || strings.EqualFold(relationship, "AccountApplicants") ||
		api == 50 && strings.EqualFold(relationship, "RegulatoryTrxnFees")
}

func (c querySemanticsChecker) childObjectForRelationship(parentObject, relationship string) (schema.Object, bool) {
	if c.savedApexClass && publicSectorChildUnavailableAtAPI(parentObject, relationship, c.apiVersion) &&
		savedStandardObjectShape(c.shapeFeatures, savedPublicSectorShape) {
		return schema.Object{}, false
	}
	var child schema.Object
	found := false
	c.eachObject(func(object schema.Object) bool {
		provider := c.provider(normalizeName(object.Name))
		if provider == nil {
			return true
		}
		provider.visitDeclared(func(field schema.Field) {
			if found {
				return
			}
			if !storage.PlatformChildRelationshipAvailableAtVersion(parentObject, object.Name, field.Name, strconv.Itoa(c.apiVersion)+".0") {
				return
			}
			if !c.apiNamesMatch(field.ChildRelationshipName, relationship) {
				return
			}
			for _, target := range field.ReferenceTo {
				if c.apiNamesMatch(target, parentObject) {
					child, found = object, true
					return
				}
			}
		})
		return !found
	})
	if found {
		return child, true
	}
	for _, relationshipMember := range semaStandardChildRelationshipMembers(parentObject) {
		if !c.apiNamesMatch(relationshipMember.name, relationship) {
			continue
		}
		base, args := semaGenericBaseAndArgs(relationshipMember.typ)
		if !strings.EqualFold(base, "List") || len(args) != 1 {
			continue
		}
		if object, ok := c.object(args[0]); ok {
			return object, true
		}
	}
	if parent, known := c.object(parentObject); known && parent.CustomSettingsType == "" {
		definition := storage.ObjectDefinition{APIName: parent.Name}
		if child, _, ok := storage.LookupPlatformChildRelationshipAtVersion(definition, relationship, strconv.Itoa(c.apiVersion)+".0"); ok {
			if object, ok := c.object(child); ok {
				return object, true
			}
			if object, ok := storage.VersionedPlatformChildObject(child, strconv.Itoa(c.apiVersion)+".0"); ok {
				return schema.Object{Name: object.APIName, Fields: []schema.Field{{Name: "Id", Type: "Id"}}}, true
			}
			if share, ok := semaShareObjectForSchemaObject(parent); ok && strings.EqualFold(share.Name, child) {
				c.addObject(share)
				return share, true
			}
		}
	}
	if object, ok := c.inferredPackageChildRelationshipObject(relationship); ok {
		return object, true
	}
	return schema.Object{}, false
}

// objectAbsentFromOrg reports a standard object the org of a complete
// deployment does not have. The relationships to it do not exist either.
func (c querySemanticsChecker) objectAbsentFromOrg(name string) bool {
	return c.customSchemaClosed && semaStandardObjectAbsentFromShapeWithSchema(c.shapeFeatures, name, c.projectObjects[normalizeName(name)])
}

func (c querySemanticsChecker) inferredPackageChildRelationshipObject(relationship string) (schema.Object, bool) {
	relationship = strings.TrimSpace(relationship)
	if !semaHasLowerSuffix(relationship, "__r") {
		return schema.Object{}, false
	}
	candidates := []string{}
	if local, ok := semaProjectLocalAPIName(c.namespace, relationship); ok {
		candidates = append(candidates, strings.TrimSuffix(local, "__r")+"__c")
	}
	if local := semaSchemaLocalAPIName(relationship); !strings.EqualFold(local, relationship) && c.localPrefix(relationship) {
		candidates = append(candidates, strings.TrimSuffix(local, "__r")+"__c")
	}
	candidates = append(candidates, strings.TrimSuffix(relationship, "__r")+"__c")
	seen := make(map[string]bool, len(candidates))
	for _, candidate := range candidates {
		candidate = strings.TrimSpace(candidate)
		key := normalizeName(candidate)
		if candidate == "" || seen[key] {
			continue
		}
		seen[key] = true
		if object, ok := c.object(candidate); ok {
			return object, true
		}
	}
	return schema.Object{}, false
}

func (c querySemanticsChecker) addObject(object schema.Object) {
	if strings.TrimSpace(object.Name) == "" {
		return
	}
	if !c.hasBaseline {
		c.recordDeclaredFields(object)
	}
	key := normalizeName(object.Name)
	existing, duplicate := c.knownObject(key)
	objects, providers := c.objects, c.providers
	if c.added != nil {
		objects, providers = c.added.objects, c.added.providers
		c.added.order = append(c.added.order, object)
		c.added.replaced = c.added.replaced || duplicate
	}
	if duplicate {
		object = mergeQueryDuplicateObject(existing, object)
	}
	provider := newSemaSObjectFieldProvider(c.namespace, object)
	objects[key] = object
	providers[key] = provider
	if localName, ok := semaProjectLocalAPIName(c.namespace, object.Name); ok {
		objects[normalizeName(localName)] = object
		providers[normalizeName(localName)] = provider
	}
}

func (c querySemanticsChecker) recordDeclaredFields(object schema.Object) {
	if strings.TrimSpace(object.Name) == "" {
		return
	}
	declared := c.declaredFields
	if c.added != nil {
		declared = c.added.declaredFields
	}
	declaredFieldCount := len(object.Fields)
	key := normalizeName(object.Name)
	if declaredFieldCount > c.declaredFieldCount(key) {
		declared[key] = declaredFieldCount
	}
	if localName, ok := semaProjectLocalAPIName(c.namespace, object.Name); ok {
		localKey := normalizeName(localName)
		if declaredFieldCount > c.declaredFieldCount(localKey) {
			declared[localKey] = declaredFieldCount
		}
	}
}

func (c querySemanticsChecker) addActivityFields() {
	activity, ok := c.object("Activity")
	if !ok {
		return
	}
	activityProvider := c.providers[normalizeName(activity.Name)]
	if activityProvider == nil || !activityProvider.hasFields() {
		return
	}
	for _, target := range schema.ActivityFieldObjects {
		object, ok := c.object(target)
		if !ok {
			object = schema.Object{Name: target}
		}
		if _, exists := c.providers[normalizeName(object.Name)]; !exists {
			c.addObject(object)
		}
		targetProvider := c.providers[normalizeName(object.Name)]
		provider := &semaLayeredSObjectFieldProvider{
			layers:         []semaSObjectFieldProvider{targetProvider, activityProvider},
			declaredLayers: 2,
		}
		c.providers[normalizeName(object.Name)] = provider
		if localName, ok := semaProjectLocalAPIName(c.namespace, object.Name); ok {
			c.providers[normalizeName(localName)] = provider
		}
	}
}

func mergeQueryDuplicateObject(existing, incoming schema.Object) schema.Object {
	merged := existing
	if merged.Name == "" {
		merged.Name = incoming.Name
	}
	if merged.Label == "" {
		merged.Label = incoming.Label
	}
	if merged.PluralLabel == "" {
		merged.PluralLabel = incoming.PluralLabel
	}
	merged.ApplySharingOverlay(incoming)
	merged.NameField = mergeQueryNameField(merged.NameField, incoming.NameField)
	merged.Fields = mergeQueryFields(existing.Fields, incoming.Fields)
	merged.RecordTypes = mergeQueryRecordTypes(existing.RecordTypes, incoming.RecordTypes)
	merged.ValidationRules = mergeQueryValidationRules(existing.ValidationRules, incoming.ValidationRules)
	return merged
}

func mergeQueryNameField(existing, incoming schema.NameField) schema.NameField {
	if existing.Label == "" {
		existing.Label = incoming.Label
	}
	if existing.Type == "" {
		existing.Type = incoming.Type
	}
	if existing.DisplayFormat == "" {
		existing.DisplayFormat = incoming.DisplayFormat
	}
	if existing.Length == 0 {
		existing.Length = incoming.Length
	}
	return existing
}

func mergeQueryFields(existing, incoming []schema.Field) []schema.Field {
	out := make([]schema.Field, 0, len(existing)+len(incoming))
	seen := make(map[string]int, len(existing)+len(incoming))
	for _, field := range existing {
		key := normalizeName(field.Name)
		if key == "" {
			continue
		}
		seen[key] = len(out)
		out = append(out, field)
	}
	for _, field := range incoming {
		key := normalizeName(field.Name)
		if key == "" {
			continue
		}
		if i, ok := seen[key]; ok {
			out[i] = mergeQueryField(out[i], field)
			continue
		}
		seen[key] = len(out)
		out = append(out, field)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out
}

func mergeQueryField(existing, incoming schema.Field) schema.Field {
	if existing.Label == "" {
		existing.Label = incoming.Label
	}
	if existing.InlineHelpText == "" {
		existing.InlineHelpText = incoming.InlineHelpText
	}
	if existing.Type == "" {
		existing.Type = incoming.Type
	}
	if existing.Length == 0 {
		existing.Length = incoming.Length
	}
	if existing.Precision == 0 {
		existing.Precision = incoming.Precision
	}
	if existing.Scale == 0 {
		existing.Scale = incoming.Scale
	}
	if len(existing.ReferenceTo) == 0 {
		existing.ReferenceTo = append([]string(nil), incoming.ReferenceTo...)
	}
	if existing.RelationshipName == "" {
		existing.RelationshipName = incoming.RelationshipName
	}
	if existing.ChildRelationshipName == "" {
		existing.ChildRelationshipName = incoming.ChildRelationshipName
	}
	if existing.DeleteConstraint == "" {
		existing.DeleteConstraint = incoming.DeleteConstraint
	}
	if existing.DefaultValue == "" {
		existing.DefaultValue = incoming.DefaultValue
	}
	if existing.Formula == "" {
		existing.Formula = incoming.Formula
	}
	if existing.SummarizedField == "" {
		existing.SummarizedField = incoming.SummarizedField
	}
	if existing.SummaryForeignKey == "" {
		existing.SummaryForeignKey = incoming.SummaryForeignKey
	}
	if existing.SummaryOperation == "" {
		existing.SummaryOperation = incoming.SummaryOperation
	}
	if len(existing.SummaryFilterItems) == 0 {
		existing.SummaryFilterItems = append([]schema.SummaryFilter(nil), incoming.SummaryFilterItems...)
	}
	if len(existing.FilteredLookupInfo.ControllingFields) == 0 && !existing.FilteredLookupInfo.Dependent && !existing.FilteredLookupInfo.OptionalFilter {
		existing.FilteredLookupInfo = incoming.FilteredLookupInfo
	}
	if existing.PicklistController == "" {
		existing.PicklistController = incoming.PicklistController
	}
	if len(existing.PicklistValueSettings) == 0 {
		existing.PicklistValueSettings = append([]schema.PicklistSetting(nil), incoming.PicklistValueSettings...)
	}
	if existing.ValueSetName == "" {
		existing.ValueSetName = incoming.ValueSetName
	}
	if len(existing.PicklistValues) == 0 {
		existing.PicklistValues = append([]schema.PicklistValue(nil), incoming.PicklistValues...)
	}
	return existing
}

func mergeQueryRecordTypes(existing, incoming []schema.RecordType) []schema.RecordType {
	out := make([]schema.RecordType, 0, len(existing)+len(incoming))
	seen := make(map[string]bool, len(existing)+len(incoming))
	for _, recordType := range existing {
		key := normalizeName(recordType.DeveloperName)
		if key == "" {
			continue
		}
		seen[key] = true
		out = append(out, recordType)
	}
	for _, recordType := range incoming {
		key := normalizeName(recordType.DeveloperName)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, recordType)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].DeveloperName < out[j].DeveloperName
	})
	return out
}

func mergeQueryValidationRules(existing, incoming []schema.ValidationRule) []schema.ValidationRule {
	out := make([]schema.ValidationRule, 0, len(existing)+len(incoming))
	seen := make(map[string]bool, len(existing)+len(incoming))
	for _, rule := range existing {
		key := normalizeName(rule.Namespace + "." + rule.Name)
		if key == "." {
			continue
		}
		seen[key] = true
		out = append(out, rule)
	}
	for _, rule := range incoming {
		key := normalizeName(rule.Namespace + "." + rule.Name)
		if key == "." || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, rule)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Namespace != out[j].Namespace {
			return out[i].Namespace < out[j].Namespace
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func (c querySemanticsChecker) apiNamesMatch(left, right string) bool {
	return storage.MatchesAPIName(c.namespace, left, right) || c.localPrefix(right) && strings.EqualFold(left, semaSchemaLocalAPIName(right))
}

func hasQuerySchemaField(fields []schema.Field, name string) bool {
	key := normalizeName(name)
	for _, field := range fields {
		if normalizeName(field.Name) == key {
			return true
		}
	}
	return false
}

func schemaObjectFromStorageDefinition(definition storage.ObjectDefinition) schema.Object {
	object := schema.Object{
		Name:         definition.APIName,
		Label:        definition.Label,
		PluralLabel:  definition.PluralLabel,
		SharingModel: definition.SharingModel,
		Fields:       make([]schema.Field, 0, len(definition.Fields)),
	}
	relationships := make(map[string]storage.Relationship, len(definition.Relations))
	for _, relationship := range definition.Relations {
		if relationship.Field != "" {
			relationships[strings.ToLower(relationship.Field)] = relationship
		}
	}
	for _, field := range definition.Fields {
		relationship := relationships[strings.ToLower(field.APIName)]
		referenceTo := append([]string(nil), field.ReferenceTo...)
		if len(referenceTo) == 0 && len(relationship.ParentObjects) > 0 {
			referenceTo = append(referenceTo, relationship.ParentObjects...)
		}
		relationshipName := field.RelationshipName
		if relationshipName == "" {
			relationshipName = relationship.ParentRelationship
		}
		childRelationshipName := field.ChildRelationshipName
		if childRelationshipName == "" {
			childRelationshipName = relationship.ChildRelationship
		}
		object.Fields = append(object.Fields, schema.Field{
			Name:                  field.APIName,
			Label:                 field.Label,
			Type:                  string(field.Type),
			Length:                field.Length,
			Precision:             field.Precision,
			Scale:                 field.Scale,
			ScaleSpecified:        field.ScaleSpecified,
			ReferenceTo:           referenceTo,
			RelationshipName:      relationshipName,
			ChildRelationshipName: childRelationshipName,
			DefaultValue:          field.DefaultValue,
			Required:              field.Required,
			ExternalID:            field.ExternalID,
			IDLookup:              field.IDLookup,
			Filterable:            semaCloneBoolPointer(field.Filterable),
			Groupable:             semaCloneBoolPointer(field.Groupable),
			Sortable:              semaCloneBoolPointer(field.Sortable),
			Aggregatable:          semaCloneBoolPointer(field.Aggregatable),
			Unique:                field.Unique,
			Encrypted:             field.Encrypted,
			Formula:               field.Formula,
			FormulaTreatBlanksAs:  field.FormulaTreatBlanksAs,
		})
	}
	fieldNames := make(map[string]bool, len(object.Fields)+len(definition.Relations))
	for _, field := range object.Fields {
		fieldNames[normalizeName(field.Name)] = true
	}
	for _, relationship := range definition.Relations {
		if relationship.Field == "" || fieldNames[normalizeName(relationship.Field)] {
			continue
		}
		object.Fields = append(object.Fields, schema.Field{
			Name:                  relationship.Field,
			Type:                  "Reference",
			ReferenceTo:           append([]string(nil), relationship.ParentObjects...),
			RelationshipName:      relationship.ParentRelationship,
			ChildRelationshipName: relationship.ChildRelationship,
		})
		fieldNames[normalizeName(relationship.Field)] = true
	}
	sort.Slice(object.Fields, func(i, j int) bool {
		return object.Fields[i].Name < object.Fields[j].Name
	})
	return object
}

func semaCloneBoolPointer(value *bool) *bool {
	if value == nil {
		return nil
	}
	clone := *value
	return &clone
}

func (ctx queryTextContext) openingBracketDiagnostic(code, message string) diagnostic.Diagnostic {
	rng := ctx.locator.rangeFor(ctx.openingBracket, ctx.openingBracket+1)
	return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: code, Message: message, File: ctx.file, Range: &rng}
}

func (ctx queryTextContext) diagnostic(code, message, token string, queryOffset int) diagnostic.Diagnostic {
	if queryOffset < 0 {
		queryOffset = 0
	}
	start := ctx.queryOffset + queryOffset
	end := start + len(token)
	rng := ctx.locator.rangeFor(start, end)
	return diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     code,
		Message:  message,
		File:     ctx.file,
		Range:    &rng,
	}
}

func (ctx queryTextContext) atOpeningBracket(item diagnostic.Diagnostic) diagnostic.Diagnostic {
	if ctx.file != "" {
		rng := ctx.locator.rangeFor(ctx.openingBracket, ctx.openingBracket+1)
		item.Range = &rng
	}
	return item
}

// C006/C007/C013: aggregate compile rejections include the native,
// word-aligned query excerpt. Other query diagnostics keep their base format.
func (ctx queryTextContext) nativeAggregateDiagnostic(code, message, token string, offset int) diagnostic.Diagnostic {
	if offset >= 0 {
		column := offset + 2
		start := min(len(ctx.queryText), max(0, column-30))
		for start > 0 && !isWhitespace(ctx.queryText[start-1]) {
			start--
		}
		end := min(len(ctx.queryText), column+30)
		for end < len(ctx.queryText) && !isWhitespace(ctx.queryText[end]) {
			end++
		}
		message = " " + ctx.queryText[start:end] + strings.Repeat(" ", column-start) + "^ ERROR at Row:1:Column:" + fmt.Sprint(column) + " " + message
	}
	return ctx.diagnostic(code, message, token, offset)
}

// Native SOQL compile diagnostics show a word-aligned window around the
// failing query column. Capture truncation belongs to the conformance harness.
func (ctx queryTextContext) nativeSOQLDiagnostic(code, message, token string, offset int, excerpt bool) diagnostic.Diagnostic {
	if !excerpt || offset < 0 {
		return ctx.diagnostic(code, message, token, offset)
	}
	column := offset + 2
	// Inline SOSL's native column excludes SELECT's leading bracket.
	if startsWithQueryKeyword(ctx.queryText, "FIND") {
		column = offset + 1
	}
	return ctx.nativeSOQLDiagnosticAtColumn(code, message, token, offset, column)
}

// nativeMissingColumnDiagnostic renders the captured missing-column query error.
//
// NATIVE auth_flow_default_positions/org.tsv fd_saved_FlowDefaultSelect,
// fd_anon_select, fd_saved_FlowDefaultWhere and fd_anon_where (62.0) and
// contact_preference_fields_ungranted/org.tsv fls_optout_soql and
// fls_donotcall_soql (62.0 and 67.0), with their positions.tsv carets: the
// excerpt column is that of the printed query (nativeSOQLColumn), the excerpt
// shows only the first line of the written query, and the Apex caret is the
// opening bracket.
func (ctx queryTextContext) nativeMissingColumnDiagnostic(message, token string, offset int, anonymous bool) diagnostic.Diagnostic {
	if offset < 0 {
		return ctx.diagnostic("GLADESEMA_QUERY_FIELD", message, token, offset)
	}
	item := ctx.diagnostic("GLADESEMA_QUERY_FIELD", message, token, offset)
	item.NativeMessage = message
	if !anonymous {
		if !strings.ContainsAny(ctx.queryText, "\r\n") {
			item.NativeMessage = nativeQueryProblemText(ctx.queryText, cmp.Or(ctx.writtenQuery, ctx.queryText), offset, message)
		}
	} else if line, column := ctx.firstQueryLine(), nativeSOQLColumn(ctx.queryText, offset); line != "" && column-31 < len(line) {
		item.NativeMessage = "\n" + savedQueryLineExcerpt(line, 1, column, message, false)
	}
	if ctx.file != "" || ctx.openingBracket > 0 {
		position := ctx.locator.rangeFor(ctx.openingBracket, ctx.openingBracket+1).Start
		item.NativePosition = &position
	}
	return item
}

// firstQueryLine returns the first line of the query. It is empty when the
// query starts on a later line than its opening bracket.
// NATIVE soql_excerpt_columns/org.tsv m* anonymous 50.0-68.0
func (ctx queryTextContext) firstQueryLine() string {
	if source := ctx.locator.source; ctx.openingBracket >= 0 && ctx.openingBracket < len(source) && source[ctx.openingBracket] == '[' {
		rest := source[ctx.openingBracket+1:]
		blank := rest[:len(rest)-len(strings.TrimLeft(rest, " \t\r\n"))]
		if strings.ContainsAny(blank, "\r\n") {
			return ""
		}
	}
	line, _, _ := strings.Cut(ctx.queryText, "\n")
	return strings.TrimSuffix(line, "\r")
}

func (ctx queryTextContext) nativeSOQLDiagnosticAtColumn(code, message, token string, offset, column int) diagnostic.Diagnostic {
	start := max(0, column-30)
	for start > 0 && !isWhitespace(ctx.queryText[start-1]) {
		start--
	}
	end := min(len(ctx.queryText), column+30)
	for end < len(ctx.queryText) && !isWhitespace(ctx.queryText[end]) {
		end++
	}
	message = " " + ctx.queryText[start:end] + strings.Repeat(" ", column-start) + "^ ERROR at Row:1:Column:" + fmt.Sprint(column) + " " + message
	return ctx.diagnostic(code, message, token, offset)
}

// Keep the source range on the identifier. Native columns use the normalized
// query excerpt, which can be shorter than the source when it contains trivia.
func (ctx queryTextContext) nativeSOQLFieldDiagnostic(code, message, token string, cursor int, includeBracket bool) diagnostic.Diagnostic {
	offset := queryIdentifierInCode(ctx.queryText, token, cursor)
	if written := ctx.writtenField(); written != "" {
		if !strings.EqualFold(written, token) {
			includeBracket = false
		}
		offset, token = ctx.fieldStart, written
	}
	if offset >= 0 {
		prefix := normalizeQueryExcerpt(ctx.queryText[:offset])
		column := len(prefix) + 1
		if ctx.implicitHavingGroup {
			column++
		}
		// N18 includes the bracket for an over-depth path after a SELECT-list comma.
		if ctx.selectProjection && code == "GLADESEMA_QUERY_RELATIONSHIP" && strings.HasSuffix(strings.TrimSpace(prefix), ",") {
			includeBracket = true
		}
		if includeBracket && !startsWithQueryKeyword(ctx.queryText, "FIND") {
			column++
		}
		message = nativeQueryExcerpt(normalizeQueryExcerpt(ctx.queryText), message, column)
	}
	return ctx.diagnostic(code, message, token, offset)
}

func nativeQueryExcerpt(query, message string, column int) string {
	start := max(0, column-30)
	for start > 0 && !isWhitespace(query[start-1]) {
		start--
	}
	end := min(len(query), column+30)
	for end < len(query) && !isWhitespace(query[end]) {
		end++
	}
	return " " + query[start:end] + strings.Repeat(" ", column-start) + "^ ERROR at Row:1:Column:" + fmt.Sprint(column) + " " + message
}

type semaQueryLiteral struct {
	text           string
	written        string // the bracket content
	queryOffset    int
	openingBracket int
}

func semaSOQLLiterals(source string, spans semaCodeSpans) []semaQueryLiteral {
	var out []semaQueryLiteral
	for i := 0; i < len(source); i++ {
		if source[i] != '[' || !spans.contains(i) {
			continue
		}
		end := semaMatchingBracket(source, i)
		if end < 0 {
			continue
		}
		raw := source[i+1 : end]
		leading := semaQueryStart(raw, 0)
		trimmed := raw[leading:]
		if startsWithQueryKeyword(trimmed, "SELECT") {
			out = append(out, semaQueryLiteral{text: strings.TrimSpace(trimmed), written: raw, queryOffset: i + 1 + leading, openingBracket: i})
		}
		i = end
	}
	return out
}

func semaSOSLLiterals(source string, spans semaCodeSpans) []semaQueryLiteral {
	var out []semaQueryLiteral
	for i := 0; i < len(source); i++ {
		if source[i] != '[' || !spans.contains(i) {
			continue
		}
		end := semaMatchingBracket(source, i)
		if end < 0 {
			continue
		}
		raw := source[i+1 : end]
		leading := semaQueryStart(raw, 0)
		trimmed := raw[leading:]
		if startsWithQueryKeyword(trimmed, "FIND") {
			out = append(out, semaQueryLiteral{text: strings.TrimSpace(trimmed), written: raw, queryOffset: i + 1 + leading, openingBracket: i})
		}
		i = end
	}
	return out
}

type semaCodeSpans struct {
	facts *sourceFacts
}

func newSemaCodeSpans(source string) semaCodeSpans {
	return newSourceFacts(source).codeSpans()
}

func (s semaCodeSpans) contains(offset int) bool {
	return s.facts != nil && s.facts.containsCode(offset)
}

func (s semaCodeSpans) openBraces(start, offset int) []int {
	if s.facts == nil {
		return nil
	}
	return s.facts.openBraces(start, offset)
}

func (s semaCodeSpans) matchingBrace(offset int) int {
	if s.facts == nil {
		return -1
	}
	return s.facts.matchingBrace(offset)
}

func (s semaCodeSpans) nestedBlocks(start, end int) [][2]int {
	if s.facts == nil {
		return nil
	}
	return s.facts.nestedBlocks(start, end)
}

func semaMatchingBracket(source string, start int) int {
	quote := byte(0)
	depth := 1
	for i := start + 1; i < len(source); i++ {
		if quote != 0 {
			if source[i] == '\\' {
				i++
				continue
			}
			if source[i] == quote {
				quote = 0
			}
			continue
		}
		if end, ok := skipSemaComment(source, i); ok {
			i = end
			continue
		}
		switch source[i] {
		case '\'', '"':
			quote = source[i]
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

type semaSourceLocator struct {
	source    string
	lineStart []int
}

func newSemaSourceLocator(source string) semaSourceLocator {
	starts := []int{0}
	for offset, ch := range source {
		if ch == '\n' {
			starts = append(starts, offset+1)
		}
	}
	return semaSourceLocator{source: source, lineStart: starts}
}

func (l semaSourceLocator) rangeFor(start, end int) diagnostic.Range {
	return diagnostic.Range{Start: l.position(start), End: l.position(end)}
}

func (l semaSourceLocator) position(offset int) diagnostic.Position {
	if offset < 0 {
		offset = 0
	}
	if offset > len(l.source) {
		offset = len(l.source)
	}
	line := sort.Search(len(l.lineStart), func(i int) bool {
		return l.lineStart[i] > offset
	})
	if line == 0 {
		line = 1
	}
	lineStart := l.lineStart[line-1]
	column := 1
	for range l.source[lineStart:offset] {
		column++
	}
	return diagnostic.Position{Line: line, Column: column, Offset: offset}
}

func findQueryIdentifier(source, ident string, start int) int {
	if start < 0 {
		start = 0
	}
	for i := start; i+len(ident) <= len(source); i++ {
		if i > 0 && isQueryIdentPart(source[i-1]) {
			continue
		}
		if source[i:i+len(ident)] != ident {
			continue
		}
		if i+len(ident) < len(source) && isQueryIdentPart(source[i+len(ident)]) {
			continue
		}
		return i
	}
	return strings.Index(source, ident)
}

func findSOQLFromObject(source, objectName string, start int) int {
	for i := start; i+len("FROM") <= len(source); i++ {
		if !wordAtFold(source, i, "FROM") {
			continue
		}
		offset := findQueryIdentifier(source, objectName, i+len("FROM"))
		if offset >= 0 {
			return offset
		}
	}
	return findQueryIdentifier(source, objectName, start)
}

func findChildQueryCursor(source, objectName string, start int) int {
	offset := findSOQLFromObject(source, objectName, start)
	if offset < 0 {
		return start
	}
	for i := offset; i >= 0; i-- {
		if source[i] == '(' {
			return i
		}
	}
	return offset
}

func findTypeofWhenObject(source, objectName string, start int) int {
	for i := start; i+len("WHEN") <= len(source); i++ {
		if !wordAtFold(source, i, "WHEN") {
			continue
		}
		offset := findQueryIdentifier(source, objectName, i+len("WHEN"))
		if offset >= 0 {
			return offset
		}
	}
	return findQueryIdentifier(source, objectName, start)
}

func keywordIndexFold(source, keyword string) int {
	for i := 0; i+len(keyword) <= len(source); i++ {
		if wordAtFold(source, i, keyword) {
			return i
		}
	}
	return -1
}

func startsWithQueryKeyword(source, keyword string) bool {
	if len(source) < len(keyword) || !strings.EqualFold(source[:len(keyword)], keyword) {
		return false
	}
	return len(source) == len(keyword) || !isQueryIdentPart(source[len(keyword)])
}

func wordAtFold(source string, offset int, word string) bool {
	if offset < 0 || offset+len(word) > len(source) || !strings.EqualFold(source[offset:offset+len(word)], word) {
		return false
	}
	if offset > 0 && isQueryIdentPart(source[offset-1]) {
		return false
	}
	if offset+len(word) < len(source) && isQueryIdentPart(source[offset+len(word)]) {
		return false
	}
	return true
}

func isQueryIdentPart(ch byte) bool {
	return ch == '_' || ch == '$' || ch == '.' || ('0' <= ch && ch <= '9') || ('A' <= ch && ch <= 'Z') || ('a' <= ch && ch <= 'z')
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func (a *Analyzer) checkAnnotations(index typesys.Index) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	for _, typ := range index.Types {
		if skipProjectDiagnosticType(typ) {
			continue
		}
		if hasModifier(typ.Modifiers, "RestResource") && typ.Kind != apexast.DeclarationClass {
			diagnostics = append(diagnostics, annotationDiagnostic(typ.File, typ.Range, "RestResource is only valid on classes"))
		}
		for _, member := range typ.Members {
			diagnostics = append(diagnostics, checkMemberAnnotations(typ, member)...)
		}
	}
	return diagnostics
}
func checkMemberAnnotations(typ typesys.TypeSymbol, member typesys.MemberSymbol) []diagnostic.Diagnostic {
	// Preserve the legacy diagnostic code while using the measured declaration
	// text for the same invalid annotation usages.
	if hasAnyAnnotation(member.Modifiers, "TestSetup", "future", "HttpDelete", "HttpGet", "HttpPatch", "HttpPost", "HttpPut", "InvocableMethod", "InvocableVariable") {
		if placement := annotationPlacementDiagnostics(typ, annotationTarget(member.Kind), member.Name, member.Type, member.Modifiers, member.Annotations); len(placement) > 0 {
			placement[0].Code = "GLADESEMA026"
			return placement[:1]
		}
	}
	var diagnostics []diagnostic.Diagnostic
	if hasModifier(member.Modifiers, "TestSetup") {
		if member.Kind != apexast.DeclarationMethod || !hasModifier(typ.Modifiers, "IsTest") || !hasModifier(member.Modifiers, "static") || !strings.EqualFold(member.Type, "void") || len(member.Parameters) != 0 {
			diagnostics = append(diagnostics, annotationDiagnostic(typ.File, member.Range, "TestSetup methods must be static void no-arg methods inside IsTest classes"))
		}
	}
	if hasModifier(member.Modifiers, "future") {
		if member.Kind == apexast.DeclarationMethod && !hasModifier(member.Modifiers, "static") {
			diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, member.Range, "Future methods must be declared as static"))
		} else if member.Kind != apexast.DeclarationMethod || !strings.EqualFold(member.Type, "void") {
			diagnostics = append(diagnostics, annotationDiagnostic(typ.File, member.Range, "future methods must be static void methods"))
		}
	}
	if hasAnyAnnotation(member.Modifiers, "HttpDelete", "HttpGet", "HttpPatch", "HttpPost", "HttpPut") {
		if member.Kind != apexast.DeclarationMethod {
			diagnostics = append(diagnostics, annotationDiagnostic(typ.File, member.Range, "HTTP method annotations are only valid on methods"))
		}
		if !hasModifier(typ.Modifiers, "RestResource") {
			diagnostics = append(diagnostics, annotationDiagnostic(typ.File, member.Range, "HTTP method annotations require a RestResource class"))
		}
	}
	if hasModifier(member.Modifiers, "InvocableMethod") {
		if member.Kind != apexast.DeclarationMethod || !hasModifier(member.Modifiers, "static") {
			diagnostics = append(diagnostics, annotationDiagnostic(typ.File, member.Range, "InvocableMethod is only valid on static methods"))
		}
	}
	if hasModifier(member.Modifiers, "InvocableVariable") {
		if member.Kind != apexast.DeclarationField && member.Kind != apexast.DeclarationProperty {
			diagnostics = append(diagnostics, annotationDiagnostic(typ.File, member.Range, "InvocableVariable is only valid on fields and properties"))
		}
	}
	return diagnostics
}
func (a *Analyzer) checkVisibility(index typesys.Index) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	for _, typ := range index.Types {
		if skipProjectDiagnosticType(typ) {
			continue
		}
		// declarationModifierDiagnostics reports the inner classes of saved source.
		if hasAnyModifier(typ.Modifiers, "public", "global") && (typ.Kind != apexast.DeclarationClass || typ.NestingDepth == 0 || !savedApexType(typ)) {
			diagnostics = append(diagnostics, diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "GLADESEMA005",
				Message:  fmt.Sprintf("%s %q cannot be both public and global", typ.Kind, typ.Name),
				File:     typ.File,
				Range:    &typ.Range,
			})
		}
		if typ.Kind != apexast.DeclarationInterface {
			continue
		}
		for _, member := range typ.Members {
			if hasModifier(member.Modifiers, "private") || hasModifier(member.Modifiers, "protected") {
				diagnostics = append(diagnostics, diagnostic.Diagnostic{
					Severity: diagnostic.Error,
					Code:     "GLADESEMA005",
					Message:  fmt.Sprintf("interface method %q cannot be private or protected", member.Name),
					File:     typ.File,
					Range:    &member.Range,
				})
			}
		}
	}
	return diagnostics
}
func (a *Analyzer) checkManagedPackageAccess(index typesys.Index, model *semaTypeMemberView) []diagnostic.Diagnostic {
	dependencyNamespaces := make(map[string]typesys.DependencyInfo)
	for _, dep := range index.Dependencies {
		if dep.Status == "loaded" && semaDependencyBackedByArtifact(index, dep.Namespace) {
			dependencyNamespaces[strings.ToLower(dep.Namespace)] = dep
		}
	}
	if len(dependencyNamespaces) == 0 {
		return nil
	}
	// Group package access diagnostics by case-insensitive namespace within each file.
	namespaces := make([]string, 0, len(dependencyNamespaces))
	for namespace := range dependencyNamespaces {
		namespaces = append(namespaces, namespace)
	}
	sort.Strings(namespaces)
	typesByNamespace := make(map[string][]typesys.TypeSymbol)
	for _, typ := range index.Types {
		if typ.Namespace == "" {
			continue
		}
		typesByNamespace[strings.ToLower(typ.Namespace)] = append(typesByNamespace[strings.ToLower(typ.Namespace)], typ)
	}
	var diagnostics []diagnostic.Diagnostic
	sources := a.sources
	if sources == nil {
		sources = newSemaSources(nil, nil)
	}
	seen := make(map[string]bool)
	labels := managedPackageLabels(index)
	fields := sync.OnceValue(func() map[string]bool { return fieldNames(index) })
	for _, typ := range index.Types {
		if typ.Dependency {
			continue
		}
		source, ok := sources.normalizedForType(typ)
		if !ok {
			continue
		}
		scope := managedPackageScope{analyzer: a, index: index, model: model, file: typ.File, source: source, fields: fields}
		for _, namespace := range namespaces {
			dep := dependencyNamespaces[namespace]
			for _, ref := range scope.references(dep.Namespace) {
				if ref.Label {
					key := typ.File + ":Label." + ref.Namespace + "." + ref.TypeName
					if known := labels[namespace]; len(known) != 0 && !known[strings.ToLower(ref.TypeName)] && !seen[key] {
						seen[key] = true
						diagnostics = append(diagnostics, diagnostic.Diagnostic{
							Severity: diagnostic.Error,
							Code:     "dependency_unknown_symbol",
							Message:  fmt.Sprintf("managed package dependency %s does not expose label %q", dep.Namespace, ref.TypeName),
							File:     typ.File,
						})
					}
					continue
				}
				key := typ.File + ":" + ref.Namespace + "." + ref.TypeName + ":" + ref.MemberName
				if seen[key] {
					continue
				}
				seen[key] = true
				depType, ok := findManagedPackageType(typesByNamespace[namespace], ref.TypeName)
				if !ok {
					diagnostics = append(diagnostics, diagnostic.Diagnostic{
						Severity: diagnostic.Error,
						Code:     "dependency_unknown_symbol",
						Message:  fmt.Sprintf("managed package dependency %s does not expose type %q", dep.Namespace, ref.TypeName),
						File:     typ.File,
					})
					continue
				}
				if !hasModifier(depType.Modifiers, "global") && !hasModifier(depType.Modifiers, "webservice") {
					diagnostics = append(diagnostics, diagnostic.Diagnostic{
						Severity: diagnostic.Error,
						Code:     "dependency_access_denied",
						Message:  fmt.Sprintf("managed package dependency %s type %q is not global", dep.Namespace, depType.Name),
						File:     typ.File,
					})
					continue
				}
				if ref.MemberName == "" {
					continue
				}
				member, ok := findManagedPackageMember(depType, ref.MemberName)
				if !ok {
					continue
				}
				if !hasModifier(member.Modifiers, "global") && !hasModifier(member.Modifiers, "webservice") {
					diagnostics = append(diagnostics, diagnostic.Diagnostic{
						Severity: diagnostic.Error,
						Code:     "dependency_member_access_denied",
						Message:  fmt.Sprintf("managed package dependency %s member %q on %q is not global", dep.Namespace, member.Name, depType.Name),
						File:     typ.File,
					})
				}
			}
		}
	}
	return diagnostics
}

func semaDependencyBackedByArtifact(index typesys.Index, namespace string) bool {
	for _, typ := range index.Types {
		if typ.Dependency && typ.Artifact && strings.EqualFold(typ.Namespace, namespace) {
			return true
		}
	}
	return false
}

func (a *Analyzer) checkInheritanceContracts(index typesys.Index) []diagnostic.Diagnostic {
	return a.checkInheritanceContractsWithRecorder(index, nil)
}

func (a *Analyzer) checkInheritanceContractsWithRecorder(index typesys.Index, recorder *perfRecorder) []diagnostic.Diagnostic {
	return a.checkInheritanceContractsWithState(index, buildSemaTypeMemberState(index, recorder, a.sources), recorder)
}

func (a *Analyzer) checkInheritanceContractsWithState(index typesys.Index, state *semaTypeMemberState, recorder *perfRecorder) []diagnostic.Diagnostic {
	return a.checkInheritanceContractsWithView(index, state.view(), recorder)
}

func (a *Analyzer) checkInheritanceContractsWithView(index typesys.Index, model *semaTypeMemberView, recorder *perfRecorder) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	sources := semaSourcesOrDisk(a.sources)
	inheritanceStarted := recorder.beginPhase()
	sharedModel := model
	duplicateTypes := semaDuplicateTypeKeys(index)
	for _, typ := range index.Types {
		if skipProjectDiagnosticType(typ) {
			continue
		}
		model := sharedModel
		if duplicateTypes[semaTypeSymbolKey(typ)] > 1 || semaSourceUnitHasDuplicate(sharedModel, typ) {
			// Inheritance must use the same source-unit view as method bodies;
			// global duplicate winners can belong to different projects.
			model = semaModelWithCurrentType(sharedModel, typ)
		}
		if typ.Kind == apexast.DeclarationClass && semaHasSuperclassCycle(model, typ) {
			nameRange := typ.Range
			if positions, ok := sources.declarationPositionsForType(typ); ok {
				nameRange = positions.nameRange("class_declaration", typ.LocalName, typ.Range)
			}
			diagnostics = append(diagnostics, diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "GLADESEMA017",
				Message:  "Circular definition: " + typ.SuperClass,
				File:     typ.File,
				Range:    &nameRange,
			})
			continue
		}
		diagnostics = append(diagnostics, inheritanceTargetDiagnostics(a, model, typ)...)
		if typ.Kind != apexast.DeclarationClass {
			continue
		}
		abstractClass := hasModifier(typ.Modifiers, "abstract")
		missingSuperclass := semaTypeMissingSuperclass(model, typ)
		var invalidOverrides map[string]int
		// Signatures of saved declarations that wrongly say override; they
		// implement no interface method either (FoNone4, GoImpOv).
		var rejectedOverrides, clashingOverrides map[string]bool
		// Inherited abstract methods whose same-signature declaration here was
		// rejected by an override check; that declaration does not implement them.
		var unimplementedAbstract map[string]bool
		// Errors native compilation reports after the must-implement errors.
		var trailing []diagnostic.Diagnostic
		for _, member := range typ.Members {
			if member.Kind != apexast.DeclarationMethod {
				continue
			}
			saved := savedApexType(typ)
			if saved && hasModifier(member.Modifiers, "static") {
				// A static method overrides nothing (HoStat1-HoStat3); its
				// modifiers are checked with the declaration.
				continue
			}
			if saved {
				if d, ok := savedProtectedMethodDiagnostic(typ, member); ok {
					trailing = append(trailing, d)
				}
			}
			overridden, overriddenOwner, hasOverridden, objectFallback := overridableInheritedMethod(model, typ, member)
			if saved && !hasOverridden {
				if inherited, ok := savedObjectToString(member); ok {
					overridden, hasOverridden, objectFallback = inherited, true, true
				}
			}
			if saved && !missingSuperclass && !hasOverridden {
				if d, ok := savedHiddenMethodDiagnostic(model, sources, typ, member); ok {
					diagnostics = append(diagnostics, d)
				}
			}
			if hasModifier(member.Modifiers, "override") && !missingSuperclass && !hasOverridden && !hasPlatformInheritedMethodSignature(typ, member) && !hasInheritedExceptionMethodSignature(model, typ, member) {
				if invalidOverrides == nil {
					invalidOverrides = make(map[string]int)
				}
				invalidOverrides[normalizeName(member.Name)]++
				if saved {
					if rejectedOverrides == nil {
						rejectedOverrides = make(map[string]bool)
					}
					rejectedOverrides[methodSignatureKey(member)] = true
				}
				nativeMessage := nativeLifecycleOverrideMessage(model, typ, member)
				// AO C006/C010 (isTest, API 62-64), C011 (isTest, API 62-67),
				// PB21O/PB22O and AOJ rows (API 62-67): a method without an
				// access modifier is private to its top-level class, so override
				// names no inherited method outside it.
				if hidden, ok := semaHiddenDefaultAccessMethod(model, typ, member); ok {
					nativeMessage = "@Override specified for non-overriding method: " + semaNativeOverrideSignature(model, typ.Name, member)
					if hasModifier(hidden.Modifiers, "abstract") {
						if unimplementedAbstract == nil {
							unimplementedAbstract = make(map[string]bool)
						}
						unimplementedAbstract[methodSignatureKey(hidden)] = true
					}
				}
				diagnostics = append(diagnostics, diagnostic.Diagnostic{
					Severity:      diagnostic.Error,
					Code:          "GLADESEMA016",
					Message:       fmt.Sprintf("method %q is marked override but no inherited method has the same signature", member.Name),
					NativeMessage: nativeMessage,
					File:          typ.File,
					Range:         &member.Range,
				})
			}
			// NATIVE api60_61_private/org.tsv private_override rows
			// (saved-class 60.0 and 61.0): sibling nested classes with a
			// public child method and private parent method reject. The
			// private_virtual_dispatch and private_superclass_neighbors/org.tsv
			// accept a cross-scope child; the latter also captures sibling
			// rejection at 52, 59, 62 and 67 on both routes.

			hasOverride := hasModifier(member.Modifiers, "override")
			privateParent, redeclaresPrivate := privateSuperclassMethod(model, typ, member)
			if !hasOverride && redeclaresPrivate {
				nameRange := methodDeclarationNameRange(sources, typ, member)
				nativePrefix := "Non-virtual, non-abstract methods cannot be overridden: "
				if hasModifier(privateParent.Modifiers, "virtual") || hasModifier(privateParent.Modifiers, "abstract") {
					nativePrefix = "Method must use the override keyword: "
				}
				diagnostics = append(diagnostics, diagnostic.Diagnostic{
					Severity:      diagnostic.Error,
					Code:          "GLADESEMA016",
					Message:       nativePrefix + semaNativeOverrideSignature(model, typ.Name, member),
					NativeMessage: nativePrefix + semaNativeOverrideSignature(model, typ.Name, member),
					File:          typ.File,
					Range:         &nameRange,
				})
			}
			// AO R001-R003, R007-R009 and R012 (both routes), AOJ and PC07-PC12
			// rows, and FoMust1/FoMust2 (deploy, API 50.0-68.0): an inherited
			// abstract method requires override at every version. An anonymous
			// declaration below API 62.0 has no row and keeps its exemption, and
			// a default-access abstract method of a class nested in another
			// top-level class keeps the former API 66.0 requirement.
			// AOL rows (deploy and anonymous, API 62, 67): a private
			// implementation follows the same rule and errors. A private
			// toString() has no row and keeps its former acceptance.
			abstract := hasModifier(overridden.Modifiers, "abstract")
			unrowedDefaultAccess := abstract && !objectFallback && semaDefaultAccessFromOtherScope(typ, overriddenOwner, overridden)
			requiredFrom := 62
			if saved {
				requiredFrom = 0
			}
			if unrowedDefaultAccess {
				requiredFrom = 66
			}
			abstractOverrideNotRequired := abstract && !typeUsesAPIVersionAtLeast(typ, requiredFrom)
			if !hasOverride && !redeclaresPrivate && hasOverridden && !abstractOverrideNotRequired && !semaAuthProviderCallbackOverrideOptional(typ, member) && (!objectFallback || semaObjectToStringRequiresOverride(typ, member) && !hasModifier(member.Modifiers, "private")) {
				d := diagnostic.Diagnostic{
					Severity:      diagnostic.Error,
					Code:          "GLADESEMA016",
					Message:       fmt.Sprintf("method %q overrides inherited method and must use the override modifier", member.Name),
					NativeMessage: "Method must use the override keyword: " + semaNativeOverrideSignature(model, typ.Name, member),
					File:          typ.File,
					Range:         &member.Range,
				}
				if abstract && abstractClass && !objectFallback && hasModifier(member.Modifiers, "abstract") &&
					hasModifier(typ.Modifiers, vm.AnonymousClassModifier) {
					position := methodDeclarationNameRange(sources, typ, member).Start
					d.NativePosition = &position
				}
				diagnostics = append(diagnostics, d)
				if abstract && !objectFallback && !unrowedDefaultAccess {
					if unimplementedAbstract == nil {
						unimplementedAbstract = make(map[string]bool)
					}
					unimplementedAbstract[methodSignatureKey(overridden)] = true
					// AOJ expressions null Boolean and control flow (API 63, 64) and AOK rows (API 62, 67)
					// deploys: a protected implementation without override is also a
					// new protected method of a non-virtual class, for protected,
					// public and global bases, nested or not. AOK collections shows that a
					// virtual implementing class gets only the first two errors.
					// savedProtectedMethodDiagnostic covers saved classes.
					if !saved && hasModifier(member.Modifiers, "protected") && !hasModifier(typ.Modifiers, "virtual") && !abstractClass {
						protected := declarationContractDiagnostic(typ, member.Range, "New protected methods cannot be defined in non-virtual classes")
						protected.NativeMessage = protected.Message
						trailing = append(trailing, protected)
					}
				}
			}
			if saved && hasOverridden && hasModifier(member.Modifiers, "override") {
				if d, clash := savedReturnClash(model, typ, member, overriddenOwner, overridden); clash {
					// The clash is the only error about this method (HoClashConc).
					if clashingOverrides == nil {
						clashingOverrides = make(map[string]bool)
					}
					clashingOverrides[methodSignatureKey(member)] = true
					diagnostics = append(diagnostics, d)
				}
			}
			capturedOmittedOverride := semaOmittedOverrideVisibility(typ, member, overridden)
			if hasModifier(member.Modifiers, "override") && hasOverridden && !semaOverriddenMethodFromDependency(model, typ, member) && (hasExplicitDeclarationVisibility(member.Modifiers) || capturedOmittedOverride) && declarationVisibilityRank(member.Modifiers) < declarationVisibilityRank(overridden.Modifiers) && !semaGlobalMethodMayBePublicOverride(overridden, member) {
				nameRange := methodDeclarationNameRange(sources, typ, member)
				// AOL source syntax and version rules (protected override of a public virtual method), AOK
				// rows and AOL rows (protected or private overrides of
				// abstract methods), deploy and anonymous, API 62 and 67.
				nativeMessage := "Cannot reduce the visibility of method: " + semaNativeOverrideSignature(model, typ.Name, member)
				message := fmt.Sprintf("method %q cannot reduce inherited visibility", member.Name)
				if capturedOmittedOverride && !hasModifier(member.Modifiers, "abstract") && declarationFromParsedSource(typ) {
					message = nativeMessage
					if typeUsesAPIVersionAtLeast(typ, 65) {
						const nativeAccess = "override methods require at least one of the following global, public, protected"
						localAccess := nativeAccess
						if hasModifier(overridden.Modifiers, "protected") {
							localAccess = fmt.Sprintf("override method %q requires an explicit protected, public, or global access modifier in API version 65.0 or later", member.Name)
						}
						access := declarationContractDiagnostic(typ, nameRange, localAccess)
						access.NativeMessage = nativeAccess
						trailing = append(trailing, access)
					}
				}
				diagnostics = append(diagnostics, diagnostic.Diagnostic{
					Severity:      diagnostic.Error,
					Code:          "GLADESEMA016",
					Message:       message,
					NativeMessage: nativeMessage,
					File:          typ.File,
					Range:         &nameRange,
				})
				// The narrowed override does not implement an abstract method
				// (AOK rows, AOL rows); a virtual one has no such
				// requirement (AOL source syntax and version rules).
				if abstract && !objectFallback {
					if unimplementedAbstract == nil {
						unimplementedAbstract = make(map[string]bool)
					}
					unimplementedAbstract[methodSignatureKey(overridden)] = true
				}
			}
			// AOL rows deploys: from API 65.0 (absent at 62.0-64.0,
			// present at 65.0-67.0) and G2-31: a concrete override with
			// private or omitted access reports the access error after
			// the visibility and must-implement errors.
			if semaPrivateClassOverride(typ, member) && typeUsesAPIVersionAtLeast(typ, 65) {
				access := declarationContractDiagnostic(typ, methodDeclarationNameRange(sources, typ, member), fmt.Sprintf("%s method %q requires an explicit protected, public, or global access modifier in API version 65.0 or later", methodModifierKind(false), member.Name))
				access.NativeMessage = "override methods require at least one of the following global, public, protected"
				trailing = append(trailing, access)
			}
			if hasModifier(member.Modifiers, "abstract") && !abstractClass {
				diagnostics = append(diagnostics, diagnostic.Diagnostic{
					Severity: diagnostic.Error,
					Code:     "GLADESEMA017",
					Message:  fmt.Sprintf("concrete class %q declares abstract method %q", typ.Name, member.Name),
					File:     typ.File,
					Range:    &member.Range,
				})
			}
		}
		if abstractClass {
			diagnostics = append(diagnostics, trailing...)
			continue
		}
		required := requiredMethodSignatures(model, typ)
		var abstractRequirements map[string]int
		if len(invalidOverrides) != 0 {
			abstractRequirements = make(map[string]int)
			for _, requirement := range required {
				if requirement.sourceKind == "abstract" {
					abstractRequirements[normalizeName(requirement.member.Name)]++
				}
			}
		}
		var unimplemented []semaUnimplementedAbstract
		for _, requirement := range required {
			if clashingOverrides[methodSignatureKey(requirement.member)] {
				continue
			}
			// Check-only deploys PC07/PC09 (API 66, 67), PC11/PC12 (API 62),
			// PB21O/PB22O and AOJ rows also report each abstract
			// method that the rejected declaration fails to implement, at the
			// abstract declaration's line.
			if requirement.sourceKind == "abstract" && unimplementedAbstract[methodSignatureKey(requirement.member)] {
				if !semaAncestorImplementsAbstract(model, typ, requirement) {
					line := requirement.member.Range.Start.Line
					unimplemented = append(unimplemented, semaUnimplementedAbstract{offset: requirement.member.Range.Start.Offset, diagnostic: diagnostic.Diagnostic{
						Severity:       diagnostic.Error,
						Code:           "GLADESEMA017",
						Message:        fmt.Sprintf("concrete class %q must implement %s method %q from %q", typ.Name, requirement.sourceKind, requirement.member.Name, requirement.owner),
						NativeMessage:  semaNativeUnimplementedAbstractMessage(model, typ, requirement),
						NativeLine:     &line,
						NativePosition: missingMethodPosition(index, sources, typ, requirement),
						File:           typ.File,
						Range:          &typ.Range,
					}})
				}
				continue
			}
			// A rejected override already diagnoses this abstract method. Native
			// compilation reports the signature error without a missing-method
			// cascade (public-override C001 at API 62 and 67). Preserve missing
			// requirements when overloads make the intended override ambiguous.
			name := normalizeName(requirement.member.Name)
			// HoNoneSame reports both errors on a saved class.
			if !savedApexType(typ) && requirement.sourceKind == "abstract" && invalidOverrides[name] == 1 && abstractRequirements[name] == 1 {
				continue
			}
			requirePublic := requirement.sourceKind == "interface" && typ.Range.End.Offset > typ.Range.Start.Offset
			inheritedStaticAsync := semaAsyncInheritedStaticOnly(model, typ, requirement)
			if hasConcreteMethodSignature(model, typ.Name, requirement.member, requirePublic) && !inheritedStaticAsync &&
				(requirement.sourceKind != "interface" || !rejectedOverrides[methodSignatureKey(requirement.member)]) {
				continue
			}
			message, nativeHTTP := semaHTTPRequiredMethodMessage(typ.Name, requirement, model)
			if !nativeHTTP {
				message = fmt.Sprintf("concrete class %q must implement %s method %q from %q", typ.Name, requirement.sourceKind, requirement.member.Name, requirement.owner)
			}
			nativeMessage := nativeLifecycleMissingMethodMessage(model, typ, requirement)
			if nativeHTTP && strings.HasPrefix(nativeMessage, "Class "+typ.Name+" must implement the method: ") {
				nativeMessage = message // C029/C030/C032; retain distinct lifecycle visibility errors.
			}
			// An existing private callback needs the lifecycle
			// visibility diagnostic, not the async missing-method text.
			if !hasConcreteMethodSignature(model, typ.Name, requirement.member, false) || inheritedStaticAsync {
				if native := semaAsyncRequirementMessage(typ, requirement); native != "" && !semaProjectTypeShadowsPlatform(model, requirement.owner) {
					message = native
					nativeMessage = native
				}
				if native := semaTestRequiredMethodMessage(typ, requirement, model); native != "" {
					message = native
					nativeMessage = native
				}
			}
			diagnostics = append(diagnostics, diagnostic.Diagnostic{
				Severity:       diagnostic.Error,
				Code:           "GLADESEMA017",
				Message:        message,
				NativeMessage:  nativeMessage,
				File:           typ.File,
				Range:          &typ.Range,
				NativePosition: missingMethodPosition(index, sources, typ, requirement),
				RequiredBy:     requirement.owner,
			})
		}
		// PB21O/PB22O list these in abstract declaration order.
		sort.SliceStable(unimplemented, func(i, j int) bool { return unimplemented[i].offset < unimplemented[j].offset })
		for _, item := range unimplemented {
			diagnostics = append(diagnostics, item.diagnostic)
		}
		diagnostics = append(diagnostics, trailing...)
		diagnostics = append(diagnostics, checkDatabaseBatchableGenericContract(model, typ)...)
	}
	if recorder != nil {
		recorder.endPhase(&recorder.counters.Inheritance, inheritanceStarted)
	}
	return diagnostics
}

// Saved class and anonymous captures establish visibility reduction for an
// omitted-access, zero-argument void override of a public or protected virtual method.
// Test-class owners below requested API 49 keep their earlier behavior.
func semaOmittedOverrideVisibility(typ typesys.TypeSymbol, member, overridden typesys.MemberSymbol) bool {
	requested, known := apexversion.Major(typ.RequestedAPIVersion)
	if typ.IsTest && known && requested < 49 || hasExplicitDeclarationVisibility(member.Modifiers) ||
		!hasModifier(overridden.Modifiers, "virtual") || hasModifier(overridden.Modifiers, "abstract") ||
		!typeUsesAPIVersionAtLeast(typ, 50) {
		return false
	}
	if hasModifier(overridden.Modifiers, "public") {
		return true
	}
	// apex_access_modifier_boundary/org.tsv covers the protected base on
	// the saved and anonymous routes at every API from 50.0 through 68.0.
	if len(member.Parameters) != 0 || !strings.EqualFold(member.Type, "void") {
		return false
	}
	if !known {
		requested, known = apexversion.Major(typ.EffectiveAPIVersion)
	}
	return known && requested >= 50 && requested <= 68 && hasModifier(overridden.Modifiers, "protected")
}

func semaGlobalMethodMayBePublicOverride(overridden, member typesys.MemberSymbol) bool {
	return hasModifier(overridden.Modifiers, "global") && hasModifier(member.Modifiers, "public")
}

type semaUnimplementedAbstract struct {
	offset     int
	diagnostic diagnostic.Diagnostic
}

// M2 R037/C037 (top-level class without a superclass, both routes, API 62 and
// 67): toString() requires override, while hashCode() compiles either way
// (R036/C036). Another return type changes nothing (GoRetToString2). Inner, anonymous and subclass declarations have no row and keep
// their previous acceptance.
func semaObjectToStringRequiresOverride(typ typesys.TypeSymbol, member typesys.MemberSymbol) bool {
	return typ.NestingDepth == 0 && !hasModifier(typ.Modifiers, vm.AnonymousClassModifier) && strings.TrimSpace(typ.SuperClass) == "" &&
		strings.EqualFold(member.Name, "toString") && len(member.Parameters) == 0
}

// semaPrivateClassOverride identifies concrete private overrides whose access
// diagnostic follows the inheritance diagnostics.
func semaPrivateClassOverride(typ typesys.TypeSymbol, member typesys.MemberSymbol) bool {
	return typ.Kind == apexast.DeclarationClass && member.Kind == apexast.DeclarationMethod && declarationFromParsedSource(typ) &&
		hasModifier(member.Modifiers, "override") && !hasModifier(member.Modifiers, "abstract") &&
		hasModifier(member.Modifiers, "private") && !hasAnyAccessModifier(member.Modifiers) && accessModifierError(member.Modifiers, true) == ""
}

// missingMethodPosition is where the compiler reports that a saved class lacks
// a required method: the class's name for an interface method (DxkC, GqMiss),
// and the name in the abstract declaration, a position in that class's own
// file, for an abstract method (GrMiss).
func missingMethodPosition(index typesys.Index, sources *semaSources, typ typesys.TypeSymbol, requirement methodRequirement) *diagnostic.Position {
	if hasModifier(typ.Modifiers, vm.AnonymousClassModifier) {
		return nil
	}
	if requirement.sourceKind == "abstract" {
		for _, owner := range index.Types {
			if declarationFromParsedSource(owner) && strings.EqualFold(semaTypeMembersName(owner), requirement.owner) {
				if _, ok := sources.declarationPositionsForType(owner); ok {
					position := methodDeclarationNameRange(sources, owner, requirement.member).Start
					return &position
				}
			}
		}
		return nil
	}
	if positions, ok := sources.declarationPositionsForType(typ); ok {
		position := positions.nameRange("class_declaration", typ.LocalName, typ.Range).Start
		return &position
	}
	return nil
}

func methodDeclarationNameRange(sources *semaSources, typ typesys.TypeSymbol, member typesys.MemberSymbol) diagnostic.Range {
	positions, ok := sources.declarationPositionsForType(typ)
	if !ok {
		return member.Range
	}
	return positions.nameRange("method_declaration", member.Name, member.Range)
}

// semaDefaultAccessMethodHidden reports a method without an access modifier,
// which is private to its top-level class, seen from outside that class. Rows:
// AO R006/R010/R011 and their C twins on the isTest route (API 62-64;
// R011/C011 through 67), PB21/PB22 across class API versions, and AOJ rows
// (nested and @IsTest inner children) and C01/C02 (anonymous children) at API
// 62-67. Anonymous peer declarations share one enclosing type and see such
// methods (anonymous R006/R010/R011). Owners nested in a top-level class,
// @TestVisible methods and dependency types have no row and keep visibility.
func semaDefaultAccessMethodHidden(child typesys.TypeSymbol, owner typeMembers, member typesys.MemberSymbol) bool {
	if hasModifier(member.Modifiers, "private") || hasAnyAccessModifier(member.Modifiers) || hasAnnotation(member.Annotations, "TestVisible") {
		return false
	}
	if child.Dependency || owner.dependency || owner.platform || owner.nestingDepth != 0 || hasModifier(owner.modifiers, vm.AnonymousClassModifier) {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(child.Namespace), strings.TrimSpace(owner.namespace)) &&
		semaTopLevelScope(semaTypeMembersName(child), child.Modifiers) != semaTopLevelScope(owner.name, owner.modifiers)
}

// semaTopLevelScope names the top-level class that bounds private access.
// Anonymous declarations share the request's implicit enclosing type.
func semaTopLevelScope(name string, modifiers []string) string {
	if hasModifier(modifiers, vm.AnonymousClassModifier) {
		return vm.AnonymousClassModifier
	}
	if dot := strings.IndexByte(name, '.'); dot >= 0 {
		name = name[:dot]
	}
	return normalizeName(name)
}

// semaDefaultAccessFromOtherScope reports an inherited method without an access
// modifier that is still an override target from outside its top-level scope:
// an owner nested in another top-level class, or a dependency or platform
// owner. Neither has a row.
func semaDefaultAccessFromOtherScope(child typesys.TypeSymbol, owner typeMembers, member typesys.MemberSymbol) bool {
	if owner.name == "" || hasModifier(member.Modifiers, "private") || hasAnyAccessModifier(member.Modifiers) {
		return false
	}
	return semaTopLevelScope(semaTypeMembersName(child), child.Modifiers) != semaTopLevelScope(owner.name, owner.modifiers)
}

// semaHiddenDefaultAccessMethod finds the virtual or abstract method that an
// override would have targeted if its default access did not hide it.
func semaHiddenDefaultAccessMethod(model *semaTypeMemberView, typ typesys.TypeSymbol, member typesys.MemberSymbol) (typesys.MemberSymbol, bool) {
	if hasModifier(member.Modifiers, "static") {
		return typesys.MemberSymbol{}, false
	}
	owner := semaTypeMembersName(typ)
	for current := resolveNestedTypeName(model, owner, typ.SuperClass); current != ""; {
		members, ok := model.lookup(normalizeName(current))
		if !ok {
			break
		}
		for _, candidate := range members.methods[normalizeName(member.Name)] {
			if sameInheritedSemaSignature(model, members.name, candidate, owner, member) &&
				(hasModifier(candidate.Modifiers, "virtual") || hasModifier(candidate.Modifiers, "abstract")) &&
				semaDefaultAccessMethodHidden(typ, members, candidate) {
				return candidate, true
			}
		}
		current = members.superClass
	}
	return typesys.MemberSymbol{}, false
}

// semaNativeOverrideSignature renders a method resolved in its declaring scope.
// Native override text qualifies the platform Type class: AO R002 on both
// routes and PC07/PC09/PC11/PC12 print System.Type.
func semaNativeOverrideSignature(model *semaTypeMemberView, owner string, member typesys.MemberSymbol) string {
	member = resolvedLifecycleMethod(model, owner, member)
	display := func(name string) string { return savedReturnTypeText(model, strings.TrimSpace(name)) }
	member.Type = display(member.Type)
	for i := range member.Parameters {
		member.Parameters[i].Type = display(member.Parameters[i].Type)
	}
	return nativeLifecycleSignature(owner, member)
}

// semaNativeUnimplementedAbstractMessage keeps the lifecycle text for platform
// abstract types, whose namespace rules it owns.
func semaNativeUnimplementedAbstractMessage(model *semaTypeMemberView, typ typesys.TypeSymbol, requirement methodRequirement) string {
	if owner, ok := model.lookupName(requirement.owner); ok && owner.platform {
		return nativeLifecycleMissingMethodMessage(model, typ, requirement)
	}
	return "Class " + typ.Name + " must implement the abstract method: " + semaNativeOverrideSignature(model, requirement.owner, requirement.member)
}

// semaAncestorImplementsAbstract reports a concrete implementation inherited
// from a superclass, which satisfies the requirement without this class.
func semaAncestorImplementsAbstract(model *semaTypeMemberView, typ typesys.TypeSymbol, requirement methodRequirement) bool {
	parent := resolveNestedTypeName(model, semaTypeMembersName(typ), typ.SuperClass)
	if parent == "" || strings.EqualFold(parent, requirement.owner) {
		return false
	}
	return hasConcreteMethodSignature(model, parent, requirement.member, false)
}

func semaTypeMissingSuperclass(model *semaTypeMemberView, typ typesys.TypeSymbol) bool {
	superClass := strings.TrimSpace(typ.SuperClass)
	if superClass == "" {
		return false
	}
	currentType := semaTypeMembersName(typ)
	resolved := resolveNestedTypeName(model, currentType, superClass)
	if resolved == "" {
		resolved = superClass
	}
	ok := model.has(normalizeName(resolved))
	return !ok
}

func hasExplicitDeclarationVisibility(modifiers []string) bool {
	return hasModifier(modifiers, "private") || hasModifier(modifiers, "protected") || hasModifier(modifiers, "public") || hasModifier(modifiers, "global")
}

func inheritanceTargetDiagnostics(a *Analyzer, model *semaTypeMemberView, typ typesys.TypeSymbol) []diagnostic.Diagnostic {
	if typ.Kind != apexast.DeclarationClass && typ.Kind != apexast.DeclarationInterface {
		return nil
	}
	var diagnostics []diagnostic.Diagnostic
	// One diagnostic per inner Batchable class, with the native text when the
	// platform interface resolves; this also covers abstract classes, which
	// skip checkDatabaseBatchableGenericContract.
	if d, rejected := semaInnerDatabaseBatchableDiagnostic(model, typ); rejected {
		diagnostics = append(diagnostics, d)
	} else if semaGenericInterfaceInnerBatchRejected(typ, model) {
		diagnostics = append(diagnostics, declarationContractDiagnostic(typ, typ.Range, "inner class cannot implement the Batchable<SObject> interface"))
	}
	if semaComparatorQualifiedDatetimeRejected(typ, model) {
		diagnostics = append(diagnostics, declarationContractDiagnostic(typ, typ.Range, "qualified Datetime argument is invalid for this Comparator declaration"))
	}

	checkTarget := func(target, role string, expected apexast.DeclarationKind) {
		if strings.TrimSpace(target) == "" {
			return
		}
		resolved := resolveNestedTypeName(model, typ.Name, target)
		if resolved == "" {
			resolved = target
		}
		members, _, ok := semaLookupTypeMembers(model, resolved)
		if ok && role == "implements" {
			if message, hidden := a.nestedTypeVisibilityMessage(model, typ, target); hidden {
				rng := &typ.Range
				source, ok := a.sources.normalizedForType(typ)
				if ok {
					rng = nestedTypeNameRange(source, typ)
				}
				d := nestedTypeVisibilityDiagnostic(typ, message, rng)
				if *rng != typ.Range {
					d = atNativeToken(typ, d, source, rng.Start.Offset)
				}
				diagnostics = append(diagnostics, d)
				return
			}
		}
		if ok && role == "implements" && expected == apexast.DeclarationInterface {
			if d, rejected := namespaceInterfaceVisibilityDiagnostic(typ, target, members); rejected {
				diagnostics = append(diagnostics, d)
				return
			}
		}
		if !ok || members.kind == expected {
			return
		}
		diagnostics = append(diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESEMA017",
			Message:  fmt.Sprintf("%s %q cannot use %s %q", typ.Kind, typ.Name, role, target),
			File:     typ.File,
			Range:    &typ.Range,
		})
	}
	if typ.Kind == apexast.DeclarationClass {
		checkTarget(typ.SuperClass, "extends", apexast.DeclarationClass)
		if superClass := strings.TrimSpace(typ.SuperClass); superClass != "" {
			resolved := resolveNestedTypeName(model, typ.Name, superClass)
			if resolved == "" {
				resolved = superClass
			}
			members, ok := inheritanceTargetMembers(model, resolved)
			if ok {
				if d, rejected := receiverDependencyInheritanceDiagnostic(typ, members); rejected {
					diagnostics = append(diagnostics, d)
				}
			}
			// Platform dependencies normally bypass this check, but
			// the captured LimitException superclass is explicitly non-virtual.
			platformLimitException := members.platform && strings.EqualFold(semaCanonicalPlatformAlias(members.name), "LimitException")
			// Native ConnectApi classes follow the normal non-virtual superclass rule.
			platformConnectAPI := members.platform && (strings.EqualFold(members.namespace, "ConnectApi") || strings.HasPrefix(strings.ToLower(members.name), "connectapi."))
			if ok && (!members.dependency || platformLimitException || platformConnectAPI) && members.kind == apexast.DeclarationClass &&
				!hasModifier(members.modifiers, "virtual") && !hasModifier(members.modifiers, "abstract") {
				d := diagnostic.Diagnostic{
					Severity: diagnostic.Error,
					Code:     "GLADESEMA017",
					Message:  fmt.Sprintf("class %q cannot extend non-virtual, non-abstract class %q", typ.Name, superClass),
					File:     typ.File,
					Range:    &typ.Range,
				}
				if platformLimitException {
					d.NativeMessage = "Non-virtual and non-abstract type cannot be extended: System.LimitException"
				}
				diagnostics = append(diagnostics, d)
			}
		}
		for _, iface := range typ.Interfaces {
			checkTarget(iface, "implements", apexast.DeclarationInterface)
		}
	} else {
		for _, parent := range typ.Interfaces {
			checkTarget(parent, "extends", apexast.DeclarationInterface)
		}
	}
	return diagnostics
}

// semaHasSuperclassCycle follows the resolved class identities in the member model.
func semaHasSuperclassCycle(model *semaTypeMemberView, typ typesys.TypeSymbol) bool {
	if typ.SuperClass == "" {
		return false
	}
	owner := semaTypeMembersName(typ)
	seen := map[string]bool{normalizeName(owner): true}
	for current := resolveNestedTypeName(model, owner, typ.SuperClass); current != ""; {
		members, ok := model.lookup(normalizeName(current))
		if !ok || members.kind != apexast.DeclarationClass {
			return false
		}
		key := normalizeName(members.name)
		if seen[key] {
			return true
		}
		seen[key] = true
		current = members.superClass
	}
	return false
}

// inheritanceTargetMembers gives a declared project type precedence over a
// same-named schema object hydrated while body analysis runs. Extends clauses
// name Apex declarations, never schema objects.
func inheritanceTargetMembers(model *semaTypeMemberView, typeName string) (typeMembers, bool) {
	key := normalizeName(typeName)
	if model != nil && model.state != nil && model.state.base != nil {
		if members, ok := model.state.base.lookup(key); ok {
			return members, true
		}
	}
	members, _, ok := semaLookupTypeMembers(model, typeName)
	return members, ok
}

// privateSuperclassMethod finds a same-signature private instance method
// in a superclass that shares the nested declaration's enclosing class.
func privateSuperclassMethod(model *semaTypeMemberView, typ typesys.TypeSymbol, member typesys.MemberSymbol) (typesys.MemberSymbol, bool) {
	if member.Kind != apexast.DeclarationMethod || hasModifier(member.Modifiers, "static") || typ.NestingDepth != 1 {
		return typesys.MemberSymbol{}, false
	}
	owner := semaTypeMembersName(typ)
	parent := resolveNestedTypeName(model, owner, typ.SuperClass)
	if parent == "" {
		return typesys.MemberSymbol{}, false
	}
	parentMembers, ok := model.lookup(normalizeName(parent))
	if !ok || parentMembers.dependency || parentMembers.platform || parentMembers.namespace != "" ||
		parentMembers.nestingDepth != 1 || !hasModifier(parentMembers.modifiers, "virtual") ||
		semaTopLevelScope(owner, typ.Modifiers) != semaTopLevelScope(parentMembers.name, parentMembers.modifiers) ||
		parentMembers.effectiveAPIVersion != typ.EffectiveAPIVersion {
		return typesys.MemberSymbol{}, false
	}
	for _, candidate := range parentMembers.methods[normalizeName(member.Name)] {
		if hasModifier(candidate.Modifiers, "private") && !hasModifier(candidate.Modifiers, "static") &&
			sameInheritedSemaSignature(model, parentMembers.name, candidate, owner, member) {
			return candidate, true
		}
	}
	return typesys.MemberSymbol{}, false
}

// overridableInheritedMethod also returns the declaring type of the overridden
// method; the Object fallback has no declaring type.
func overridableInheritedMethod(model *semaTypeMemberView, typ typesys.TypeSymbol, member typesys.MemberSymbol) (typesys.MemberSymbol, typeMembers, bool, bool) {
	if hasModifier(member.Modifiers, "static") {
		return typesys.MemberSymbol{}, typeMembers{}, false, false
	}
	owner := semaTypeMembersName(typ)
	seen := map[string]bool{normalizeName(owner): true}
	for current := resolveNestedTypeName(model, owner, typ.SuperClass); current != "" && !seen[normalizeName(current)]; {
		key := normalizeName(current)
		seen[key] = true
		members, ok := model.lookup(key)
		if !ok {
			break
		}
		for _, candidate := range members.methods[normalizeName(member.Name)] {
			if sameInheritedSemaSignature(model, members.name, candidate, owner, member) &&
				(hasModifier(candidate.Modifiers, "virtual") || hasModifier(candidate.Modifiers, "abstract")) &&
				semaInheritedMethodVisible(typ, members, candidate) {
				return candidate, members, true, false
			}
		}
		current = members.superClass
	}
	if isObjectOverrideSignature(member) {
		return typesys.MemberSymbol{Modifiers: []string{"public", "virtual"}}, typeMembers{}, true, true
	}
	return typesys.MemberSymbol{}, typeMembers{}, false, false
}

// Salesforce's AuthProviderPluginClass example implements these callbacks
// without the override modifier. Keep that documented platform contract
// narrow; ordinary virtual and abstract methods still require override.
func semaAuthProviderCallbackOverrideOptional(typ typesys.TypeSymbol, member typesys.MemberSymbol) bool {
	if normalizeName(typ.SuperClass) != normalizeName("Auth.AuthProviderPluginClass") {
		return false
	}

	matches := func(name, returnType string, parameters ...string) bool {
		if !strings.EqualFold(member.Name, name) || !sameSemaSignatureType(member.Type, returnType) || len(member.Parameters) != len(parameters) {
			return false
		}
		for index, parameter := range parameters {
			if !sameSemaSignatureType(member.Parameters[index].Type, parameter) {
				return false
			}
		}
		return true
	}

	return matches("getCustomMetadataType", "String") ||
		matches("initiate", "PageReference", "Map<String,String>", "String") ||
		matches("handleCallback", "Auth.AuthProviderTokenResponse", "Map<String,String>", "Auth.AuthProviderCallbackState") ||
		matches("getUserInfo", "Auth.UserData", "Map<String,String>", "Auth.AuthProviderTokenResponse")
}

func semaInheritedMethodVisible(child typesys.TypeSymbol, owner typeMembers, member typesys.MemberSymbol) bool {
	if hasModifier(member.Modifiers, "private") {
		sameNamespace := strings.EqualFold(strings.TrimSpace(child.Namespace), strings.TrimSpace(owner.namespace))
		major, knownVersion := apexversion.Major(child.EffectiveAPIVersion)
		if sameNamespace && !child.Dependency && !owner.dependency && !owner.platform &&
			(hasModifier(member.Modifiers, "virtual") || hasModifier(member.Modifiers, "abstract")) &&
			knownVersion && major >= 45 && major < 65 &&
			semaTopLevelScope(semaTypeMembersName(child), child.Modifiers) == semaTopLevelScope(owner.name, owner.modifiers) {
			return true
		}
		return sameNamespace && child.IsTest && hasAnnotation(member.Annotations, "TestVisible")
	}
	if semaDefaultAccessMethodHidden(child, owner, member) {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(child.Namespace), strings.TrimSpace(owner.namespace)) {
		return true
	}
	if owner.platform && hasModifier(member.Modifiers, "public") {
		return true
	}
	return hasModifier(member.Modifiers, "global") || hasModifier(member.Modifiers, "protected")
}

func semaOverriddenMethodFromDependency(model *semaTypeMemberView, typ typesys.TypeSymbol, member typesys.MemberSymbol) bool {
	seen := map[string]bool{normalizeName(semaTypeMembersName(typ)): true}
	for current := typ.SuperClass; current != "" && !seen[normalizeName(current)]; {
		key := normalizeName(current)
		seen[key] = true
		members, ok := model.lookup(key)
		if !ok {
			return false
		}
		for _, candidate := range members.methods[normalizeName(member.Name)] {
			if sameSemaSignature(candidate, member) && (hasModifier(candidate.Modifiers, "virtual") || hasModifier(candidate.Modifiers, "abstract")) {
				return members.dependency
			}
		}
		current = members.superClass
	}
	return false
}

// Overrides require parameter identity, rather than the short-name or subtype
// compatibility used elsewhere. Resolve each declaration in its own scope;
// collection arguments retain their full identities after normalization.
func sameInheritedSemaSignature(model *semaTypeMemberView, inheritedOwner string, inherited typesys.MemberSymbol, owner string, member typesys.MemberSymbol) bool {
	if !strings.EqualFold(inherited.Name, member.Name) || len(inherited.Parameters) != len(member.Parameters) {
		return false
	}
	inherited = semaNormalizeMemberTypes(model, inheritedOwner, semaCloneMemberSymbol(inherited))
	member = semaNormalizeMemberTypes(model, owner, semaCloneMemberSymbol(member))
	for i, param := range inherited.Parameters {
		if !sameInheritedSemaParameterType(param.Type, member.Parameters[i].Type) {
			return false
		}
	}
	return true
}

func sameInheritedSemaParameterType(left, right string) bool {
	leftBase, leftArgs := semaGenericBaseAndArgs(left)
	rightBase, rightArgs := semaGenericBaseAndArgs(right)
	// Preserve existing platform alias equivalence, without discarding the
	// declaring outer scope of user types as short-name comparison would.
	if len(leftArgs) != len(rightArgs) || !strings.EqualFold(semaCanonicalPlatformAlias(leftBase), semaCanonicalPlatformAlias(rightBase)) {
		return false
	}
	for i := range leftArgs {
		if !sameInheritedSemaParameterType(leftArgs[i], rightArgs[i]) {
			return false
		}
	}
	return true
}

func checkDatabaseBatchableGenericContract(model *semaTypeMemberView, typ typesys.TypeSymbol) []diagnostic.Diagnostic {
	// inheritanceTargetDiagnostics reports an inner Batchable class; native
	// compilation adds no generic-contract errors for it.
	if _, rejected := semaInnerDatabaseBatchableDiagnostic(model, typ); rejected {
		return nil
	}
	var diagnostics []diagnostic.Diagnostic
	interfaces := semaBatchableContractInterfaces(model, typ.Name)
	// platform_batch_superclass/org.tsv:4,11: only a platform superclass's
	// Batchable is observed to conflict with a second one.
	if len(interfaces) > 1 && semaBatchableFromPlatformSuperclass(model, typ.Name) {
		diagnostics = append(diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESEMA017",
			Message:  "Generic Interface already implemented: Database.Batchable",
			File:     typ.File,
			Range:    &typ.Range,
		})
	}
	for _, iface := range interfaces {
		base, args := semaGenericBaseAndArgs(iface)
		if !strings.EqualFold(base, "Database.Batchable") && !strings.EqualFold(base, "Batchable") {
			continue
		}
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			diagnostics = append(diagnostics, diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "GLADESEMA017",
				Message:  fmt.Sprintf("concrete class %q must parameterize Database.Batchable", typ.Name),
				File:     typ.File,
				Range:    &typ.Range,
			})
			continue
		}
		itemType := "Object"
		if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
			itemType = strings.TrimSpace(args[0])
		}
		for _, methodName := range []string{"start", "execute", "finish"} {
			methods := concreteMethodsByName(model, typ.Name, methodName)
			if len(methods) == 0 {
				diagnostics = append(diagnostics, diagnostic.Diagnostic{
					Severity:      diagnostic.Error,
					Code:          "GLADESEMA017",
					Message:       fmt.Sprintf("concrete class %q must implement Database.Batchable<%s> method %q with the matching signature", typ.Name, itemType, methodName),
					NativeMessage: semaBatchableContractNativeMessage(typ.Name, itemType, methodName),
					File:          typ.File,
					Range:         &typ.Range,
				})
				continue
			}
			if methodName == "execute" && strings.EqualFold(itemType, "SObject") && ambiguousBatchRecordScopes(typ.EffectiveAPIVersion, methods, model) && newRefusals(typ) {
				const message = "Ambiguous method signature: void execute(Database.BatchableContext, List<SObject>)"
				diagnostics = append(diagnostics, diagnostic.Diagnostic{
					Severity: diagnostic.Error, Code: "GLADESEMA017", Message: message, NativeMessage: message,
					File: typ.File, Range: &typ.Range,
				})
				continue
			}
			if databaseBatchableMethodCompatible(methodName, itemType, methods, model) {
				continue
			}
			diagnostics = append(diagnostics, diagnostic.Diagnostic{
				Severity:      diagnostic.Error,
				Code:          "GLADESEMA017",
				Message:       fmt.Sprintf("concrete class %q must implement Database.Batchable<%s> method %q with the matching signature", typ.Name, itemType, methodName),
				NativeMessage: semaBatchableContractNativeMessage(typ.Name, itemType, methodName),
				File:          typ.File,
				Range:         &typ.Range,
			})
		}
	}
	return diagnostics
}

// semaInnerDatabaseBatchableDiagnostic rejects an inner class that directly
// implements the platform Database.Batchable interface, whatever its type
// argument. Native inner_batchable_change_event_header org.tsv (class and
// isTest deploys, API 62.0 and 67.0): "Only top-level classes can implement
// Database.Batchable<String>" for List and Iterable start methods, and the
// same for <SObject>, <Object>, <Integer> and <Account>; the top-level classes
// of the same shapes compile. The anonymous route has its own check
// (AnalyzeAnonymousDeclarationsInContext).
func semaInnerDatabaseBatchableDiagnostic(model *semaTypeMemberView, typ typesys.TypeSymbol) (diagnostic.Diagnostic, bool) {
	if typ.Kind != apexast.DeclarationClass || typ.NestingDepth == 0 || hasModifier(typ.Modifiers, vm.AnonymousClassModifier) {
		return diagnostic.Diagnostic{}, false
	}
	for _, iface := range typ.Interfaces {
		base, args := semaGenericBaseAndArgs(iface)
		if !strings.EqualFold(base, "Database.Batchable") || len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			continue
		}
		if members, known := model.lookupName(resolveNestedTypeReference(model, typ.Name, base)); !known || !members.platform {
			continue
		}
		return diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESEMA017",
			Message:  "Only top-level classes can implement Database.Batchable<" + strings.TrimSpace(args[0]) + ">",
			File:     typ.File,
			Range:    &typ.Range,
		}, true
	}
	return diagnostic.Diagnostic{}, false
}

func concreteMethodsByName(model *semaTypeMemberView, typeName, methodName string) []typesys.MemberSymbol {
	var out []typesys.MemberSymbol
	for current := typeName; current != ""; {
		members, ok := model.lookup(normalizeName(current))
		if !ok {
			return out
		}
		for _, method := range members.methods[normalizeName(methodName)] {
			if !hasModifier(method.Modifiers, "abstract") && (strings.EqualFold(current, typeName) || !hasModifier(method.Modifiers, "static")) {
				out = append(out, method)
			}
		}
		current = members.superClass
	}
	return out
}

// NATIVE batch_two_execute_methods/org.tsv:2-37. Two different concrete
// record scopes compete unless there is an exact List<SObject> overload.
func ambiguousBatchRecordScopes(api string, methods []typesys.MemberSymbol, model *semaTypeMemberView) bool {
	first := ""
	ambiguous := false
	exact, iterable := false, false
	for _, method := range methods {
		if len(method.Parameters) != 2 || !sameSemaSignatureType(method.Parameters[0].Type, "Database.BatchableContext") ||
			!strings.EqualFold(method.Type, "void") || hasModifier(method.Modifiers, "static") ||
			(!hasModifier(method.Modifiers, "public") && !hasModifier(method.Modifiers, "global")) {
			continue
		}
		base, args := semaGenericBaseAndArgs(method.Parameters[1].Type)
		if len(args) != 1 {
			continue
		}
		if strings.EqualFold(semaCanonicalPlatformAlias(base), "Iterable") && sameSemaSignatureType(args[0], "SObject") {
			iterable = true
			continue
		}
		if !strings.EqualFold(base, "List") {
			continue
		}
		if sameSemaSignatureType(args[0], "SObject") {
			exact = true
			continue
		}
		if !isSemaSObjectLike(args[0], model) {
			continue
		}
		if first == "" {
			first = args[0]
		} else if !(semaCollectionTypes{model}).Same(first, args[0]) {
			ambiguous = true
		}
	}
	// NATIVE testdata/batch_iterable/org.tsv. Since API 60, both the
	// generic list and iterable overloads match the interface.
	if exact {
		return iterable && !apexversion.Before(api, 60)
	}
	return ambiguous
}

func databaseBatchableMethodCompatible(methodName, itemType string, methods []typesys.MemberSymbol, model *semaTypeMemberView) bool {
	for _, method := range methods {
		if !hasModifier(method.Modifiers, "public") && !hasModifier(method.Modifiers, "global") {
			continue
		}
		switch strings.ToLower(methodName) {
		case "start":
			if len(method.Parameters) != 1 || !sameSemaSignatureType(method.Parameters[0].Type, "Database.BatchableContext") {
				continue
			}
			if strings.EqualFold(method.Type, "Database.QueryLocator") {
				if sameSemaSignatureType(itemType, "Object") || sameSemaSignatureType(itemType, "SObject") {
					return true
				}
				continue
			}
			if databaseBatchableStartReturnCompatible(itemType, method.Type, model) {
				return true
			}
		case "execute":
			if len(method.Parameters) != 2 ||
				!sameSemaSignatureType(method.Parameters[0].Type, "Database.BatchableContext") ||
				!databaseBatchableExecuteScopeCompatible(itemType, method.Parameters[1].Type, model) {
				continue
			}
			if strings.EqualFold(strings.TrimSpace(method.Type), "void") || strings.TrimSpace(method.Type) == "" {
				return true
			}
		case "finish":
			if len(method.Parameters) != 1 || !sameSemaSignatureType(method.Parameters[0].Type, "Database.BatchableContext") {
				continue
			}
			if strings.EqualFold(strings.TrimSpace(method.Type), "void") || strings.TrimSpace(method.Type) == "" {
				return true
			}
		}
	}
	return false
}

func databaseBatchableExecuteScopeCompatible(itemType, scopeType string, model *semaTypeMemberView) bool {
	required := "List<" + itemType + ">"
	if sameSemaSignatureType(scopeType, required) {
		return true
	}
	if semaBatchableIterableScopeCaptured(itemType, scopeType) {
		return true
	}
	scopeBase, scopeArgs := semaGenericBaseAndArgs(scopeType)
	if !strings.EqualFold(scopeBase, "List") || len(scopeArgs) != 1 {
		return false
	}
	return semaAssignableToType(itemType, scopeArgs[0], model) || semaAssignableToType(scopeArgs[0], itemType, model)
}

func databaseBatchableStartReturnCompatible(itemType, returnType string, model *semaTypeMemberView) bool {
	returnType = semaCanonicalPlatformAlias(returnType)
	base, args := semaGenericBaseAndArgs(returnType)
	if (strings.EqualFold(base, "Iterable") || strings.EqualFold(base, "List")) && len(args) == 1 {
		return sameSemaSignatureType(args[0], itemType) ||
			semaAssignableToType(itemType, args[0], model) ||
			semaAssignableToType(args[0], itemType, model)
	}
	// A concrete class implementing Iterable<T> is also a valid start() return type
	// (e.g. a custom scratch-proven Iterable), not just the literal Iterable<T>/List<T> spelling.
	elementType, ok := semaIterableElementTypeInModel(returnType, model)
	if !ok {
		return false
	}
	return sameSemaSignatureType(elementType, itemType) ||
		semaAssignableToType(itemType, elementType, model) ||
		semaAssignableToType(elementType, itemType, model)
}

// semaUnqualifiedWriteTarget finds the project field or property that a bare
// name in a body writes. The class itself and then its outer classes are
// searched. An instance member is visible only in an instance body of the
// class itself. So is a static member that the class inherits: a static body
// or an inner class has to name the class that declares it.
// NATIVE inherited static variables internal/apextest/testdata/conformance/increment-final-fields/org.tsv
func semaUnqualifiedWriteTarget(model *semaTypeMemberView, typ typesys.TypeSymbol, member typesys.MemberSymbol, name string) (field resolvedMember, visible, declared bool) {
	for owner := typ.Name; owner != ""; owner = owner[:max(strings.LastIndexByte(owner, '.'), 0)] {
		found, ok := semaResolveField(model, owner, name, make(map[string]bool))
		if !ok {
			continue
		}
		own := hasModifier(found.member.Modifiers, "static") && strings.EqualFold(found.owner, owner)
		if own || owner == typ.Name && !hasModifier(member.Modifiers, "static") {
			return found, true, true
		}
		if !declared {
			field, declared = found, true
		}
	}
	return field, false, declared
}

// semaFinalMemberWritable reports whether a body of this kind may assign a
// final member. Initializer blocks of any class may, static or not. A
// constructor may assign instance members only. An accessor of any property may
// assign final properties, not final fields. Whether the member already has a
// value is checked when the code runs.
// NATIVE writes to final members internal/apextest/testdata/conformance/increment-final-fields/org.tsv
func semaFinalMemberWritable(member typesys.MemberSymbol, field resolvedMember) bool {
	switch {
	case member.Kind == apexast.DeclarationInitializer:
		return true
	case member.Kind == apexast.DeclarationConstructor:
		return !hasModifier(field.member.Modifiers, "static")
	case field.member.Kind == apexast.DeclarationProperty:
		name := normalizeName(member.Name)
		return strings.HasSuffix(name, ".get") || strings.HasSuffix(name, ".set")
	}
	return false
}

// semaFinalMemberAssignmentDiagnostic rejects a write to a final field, or to
// a final property with a set accessor, from a body that may not assign it. A
// property without a set accessor is not visible to a write at all.
func semaFinalMemberAssignmentDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, field resolvedMember, start, end int, source string) (diagnostic.Diagnostic, bool) {
	property := field.member.Kind == apexast.DeclarationProperty
	if !hasModifier(field.member.Modifiers, "final") ||
		!property && field.member.Kind != apexast.DeclarationField ||
		property && !typeContractPropertyHasAccessor(field.member, "set") {
		return diagnostic.Diagnostic{}, false
	}
	// A private member of another top-level class is not visible, which the
	// inherited-final rows report at the same place.
	if semaFinalMemberWritable(member, field) && (!hasModifier(field.member.Modifiers, "private") || semaSameTypeFamily(field.owner, typ.Name)) {
		return diagnostic.Diagnostic{}, false
	}
	return semaFinalMemberDiagnostic(typ, field, start, end, source), true
}

func semaFinalMemberDiagnostic(typ typesys.TypeSymbol, field resolvedMember, start, end int, source string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     "GLADESEMA027",
		Message:  "Final members can only be assigned in their declaration, init blocks, or constructors: " + field.member.Name,
		File:     typ.File,
		Range:    semaRange(source, start, end),
	}
}

func (a *Analyzer) checkBodyAssignments(typ typesys.TypeSymbol, member typesys.MemberSymbol, scan *semaBodyExpressionScan, bodyOffset int, source string, scopes semaScopeModel, model *semaTypeMemberView) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	body := scan.body
	// A declaration name can start a new line after its type. Reuse the
	// declaration scan so preceding comments do not turn it into an assignment.
	declarationTargets := make(map[int]bool, len(scan.localDeclMatches))
	for _, declaration := range scan.localDeclMatches {
		if !semaLocalDeclMatchInIgnoredText(scan.ignored, declaration) {
			declarationTargets[declaration[4]] = true
		}
	}
	for _, match := range scan.assignmentMatches {
		if scan.ignored.contains(match[0]) {
			continue
		}
		if semaAssignmentLooksLikeComparison(body, match[1]) {
			continue
		}
		target := strings.TrimSpace(body[match[2]:match[3]])
		if semaAssignmentLooksLikeNamedArg(body, match[2]) {
			continue
		}
		if semaAssignmentLooksLikeMapEntry(body, match[1]) {
			continue
		}
		if declarationTargets[match[2]] || semaAssignmentLooksLikeLocalDeclaration(body, match[2]) {
			continue
		}
		if !scopes.localVisibleAt(target, match[2]) {
			if field, visible, _ := semaUnqualifiedWriteTarget(model, typ, member, target); visible {
				if d, rejected := semaFinalMemberAssignmentDiagnostic(typ, member, field, bodyOffset+match[2], bodyOffset+match[3], source); rejected {
					diagnostics = append(diagnostics, d)
					continue
				}
			}
		}
		targetType, ok := scopes.visibleAt(target, match[2])
		if ok {
			value := trimSemaArg(body, match[1], semaStatementEnd(body, match[1]))
			valueType := scopes.visibleType(semaResolveConstructedExpressionType(model, typ.Name, value.text, model.frozen(scopes.flatAt(match[1]))))
			if targetType == "" {
				continue
			}
			queryText := strings.TrimSpace(value.text)
			if strings.HasPrefix(queryText, "[") && strings.HasSuffix(queryText, "]") {
				if queryType := semaSOQLLiteralType(queryText); queryType != "" {
					valueType = queryType
				}
			}
			if valueType == "" || valueType == "null" || semaAssignableToType(targetType, valueType, model) {
				continue
			}
			message := fmt.Sprintf("%s %q assigns %s to %s variable %q", member.Kind, member.Name, valueType, targetType, target)
			message = semaRelationshipAssignmentMessage(targetType, valueType, value.text, scopes.flat(), model, message)
			message = semaAggregateAssignmentMessage(targetType, valueType, value.text, model, message)
			diagnostics = append(diagnostics, diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "GLADESEMA018",
				Message:  message,
				File:     typ.File,
				Range:    semaRange(source, bodyOffset+value.start, bodyOffset+value.end),
			})
			continue
		}
		if field, found := semaResolveField(model, typ.Name, target, make(map[string]bool)); found {
			if hasModifier(member.Modifiers, "static") && !hasModifier(field.member.Modifiers, "static") {
				diagnostics = append(diagnostics, semaFieldAccessDiagnostic(typ, member, target, "instance fields cannot be accessed from a static method", bodyOffset+match[2], bodyOffset+match[3], source))
			}
			continue
		}
		if semaAnyKnownField(model, target) {
			continue
		}
		diagnostics = append(diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESEMA013",
			Message:  fmt.Sprintf("%s %q assigns unknown variable %q", member.Kind, member.Name, target),
			File:     typ.File,
			Range:    semaRange(source, bodyOffset+match[2], bodyOffset+match[3]),
		})
	}
	for _, match := range semaDottedAssignmentMatches(body) {
		if scan.ignored.contains(match[0]) {
			continue
		}
		// Map literals use `=>`; the assignment-shaped prefix is not a
		// write to the key expression (for example `f.DeveloperName => ...`).
		next := match[1]
		for next < len(body) && unicode.IsSpace(rune(body[next])) {
			next++
		}
		if next < len(body) && body[next] == '>' {
			continue
		}
		if match[1] < len(body) && body[match[1]] == '=' {
			continue
		}
		receiver := body[match[2]:match[3]]
		fieldName := body[match[4]:match[5]]
		receiverType, visible := scopes.visibleAt(receiver, match[2])
		if !visible {
			continue
		}
		if semaStandardFieldAssignmentReadOnly(model, receiverType, fieldName, false) {
			item := semaStandardFieldAssignmentDiagnostic(typ, member, receiver+"."+fieldName, receiverType, fieldName, bodyOffset+match[2], bodyOffset+match[5], source)
			diagnostics = append(diagnostics, item)
			continue
		}
		field, found := semaResolveFieldPath(model, receiverType, fieldName)
		if found && !semaProjectTypeShadowsPlatform(model, receiverType) && semaAPI67ReadOnlyPlatformField(field.owner+"."+field.member.Name) {
			diagnostics = append(diagnostics, unsupportedLocalFeatureDiagnostic(typ, member, receiver+"."+fieldName, bodyOffset+match[2], bodyOffset+match[5], source))
			continue
		}
		if found && hasModifier(field.member.Modifiers, "static") && !hasModifier(field.member.Modifiers, semaSyntheticStandardSObjectFieldModifier) {
			d := semaFieldAccessDiagnostic(typ, member, receiver+"."+fieldName, "static fields cannot be accessed through an instance", bodyOffset+match[2], bodyOffset+match[5], source)
			// NATIVE explicit_static_receiver/org.tsv:6-9. Writes name the
			// declaring class just as reads do.
			d.NativeMessage = "Static field cannot be referenced from a non static context: " + field.member.Name + " from the type " + namespacedTypeText(model, field.owner)
			d.Range = semaRange(source, bodyOffset+match[4], bodyOffset+match[5])
			d.HasNativeTokenRange = true
			diagnostics = append(diagnostics, d)
		}
	}
	return diagnostics
}

func semaStandardFieldAssignmentDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, target, receiver, field string, start, end int, source string) diagnostic.Diagnostic {
	item := semaFieldAccessDiagnostic(typ, member, target, "field is not writeable", start, end, source)
	item.NativeMessage = "Field is not writeable: " + receiver + "." + field
	if strings.EqualFold(receiver, "AccountShare") && strings.EqualFold(field, "ContactAccessLevel") {
		if _, fieldEnd, ok := semaIRNameSpan(source, start, target); ok {
			item.Range = semaRange(source, fieldEnd-len(field), fieldEnd)
			item.HasNativeTokenRange = true
		}
	}
	return item
}

func semaFieldAccessDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, field, detail string, start, end int, source string) diagnostic.Diagnostic {
	d := diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     "GLADESEMA027",
		Message:  fmt.Sprintf("method %q accesses field %q incorrectly: %s", member.Name, field, detail),
		File:     typ.File,
		Range:    semaRange(source, start, end),
	}
	if strings.HasPrefix(detail, "Variable is not visible: ") || strings.HasPrefix(detail, "Variable does not exist: ") {
		d.NativeMessage = detail
	}
	return d
}
func (a *Analyzer) checkBodyReturns(typ typesys.TypeSymbol, member typesys.MemberSymbol, scan *semaBodyExpressionScan, bodyOffset int, source string, scopes semaScopeModel, model *semaTypeMemberView, rejectedTokenReads []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	if member.Type == "" {
		return nil
	}
	body := scan.body
	var diagnostics []diagnostic.Diagnostic
	returnType := strings.TrimSpace(member.Type)
	namedGetter := len(member.Accessors) != 0 && strings.HasSuffix(member.Name, ".get") && semaNamedApexSourceType(typ)
	foundReturn := false
	for _, match := range scan.returnMatches {
		keywordStart, ok := semaReturnKeywordOffset(scan.ignored, match)
		if !ok {
			continue
		}
		foundReturn = true
		valueStart, valueEnd, hasValue := semaReturnValueRange(match)
		if strings.EqualFold(returnType, "void") {
			if hasValue {
				diagnostics = append(diagnostics, returnTypeDiagnostic(typ, member, "void method cannot return a value", bodyOffset+valueStart, bodyOffset+valueEnd, source))
			}
			continue
		}
		if !hasValue {
			start, end := match[0], match[1]
			if namedGetter && semaLegacyGetterReturnAPI(semaGetterSourceAPI(typ, member)) {
				start, end = keywordStart, keywordStart+len("return")
			}
			diagnostics = append(diagnostics, returnTypeDiagnostic(typ, member, fmt.Sprintf("method must return %s", returnType), bodyOffset+start, bodyOffset+end, source))
			continue
		}
		value := trimSemaArg(body, valueStart, valueEnd)
		if hasModifier(member.Modifiers, "static") && semaSimpleIdentifier(value.text) && !scopes.localVisibleAt(value.text, value.start) {
			if field, found := semaResolveField(model, typ.Name, value.text, make(map[string]bool)); found && !hasModifier(field.member.Modifiers, "static") {
				diagnostics = append(diagnostics, semaFieldAccessDiagnostic(typ, member, value.text, "instance fields cannot be accessed from a static method", bodyOffset+value.start, bodyOffset+value.end, source))
				continue
			}
		}
		valueType := scopes.visibleType(semaResolveConstructedExpressionType(model, typ.Name, value.text, model.frozen(scopes.flatAt(value.start))))
		if strings.EqualFold(returnType, "Boolean") && semaExprContainsComparison(value.text) {
			valueType = "Boolean"
		}
		if valueType == "" || valueType == "null" || semaReturnAssignableToType(returnType, valueType, model) || semaQueryLocatorReturnsIterable(returnType, valueType) {
			continue
		}
		d := returnTypeDiagnostic(typ, member, fmt.Sprintf("returns %s from %s method", valueType, returnType), bodyOffset+value.start, bodyOffset+value.end, source)
		if namedGetter {
			// Give the rejected expression precedence before anchoring the
			// conversion at the return keyword.
			if semaOverlapsRejectedSObjectTypeRead(d, rejectedTokenReads) {
				continue
			}
			d.Range = semaRange(source, bodyOffset+keywordStart, bodyOffset+keywordStart+len("return"))
		}
		if native := semaQueryLocatorReturnNativeMessage(returnType, valueType, model, typeUsesAPIVersionAtLeast(typ, 62) && capturedIntegerIteratorText.MatchString(value.text)); native != "" {
			d.NativeMessage = native
		} else if native := paginationActionReturnConversion(typ, member, returnType, valueType, model); native != "" {
			d.NativeMessage = native
			d.NativePosition = &semaRange(source, bodyOffset+keywordStart, bodyOffset+keywordStart+len("return")).Start
		} else if native := semaInnerReturnConversion(returnType, valueType, model); native != "" {
			d.NativeMessage = native
		}
		diagnostics = append(diagnostics, d)
	}
	if !foundReturn && !strings.EqualFold(returnType, "void") && !semaBodyEndsWithThrow(body) && !semaBodyContainsReturnKeyword(body) && !semaBodyTerminates(body) {
		diagnostics = append(diagnostics, missingReturnDiagnostic(typ, member, fmt.Sprintf("method must return %s", returnType), source))
	}
	return diagnostics
}

// semaBodyTerminates reports whether no path reaches the end of the body. A
// throw ends it even when statements follow.
func semaBodyTerminates(body string) bool {
	program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{PrefixStatementCandidates: true, NoLocalMethods: true})
	return err == nil && irInstructionsTerminate(program.Instructions)
}

func semaBodyContainsReturnKeyword(body string) bool {
	ignored := newSemaIgnoredText(body)
	for _, match := range semaReturnKeywordPattern.FindAllStringIndex(body, -1) {
		if !ignored.contains(match[0]) {
			return true
		}
	}
	return false
}

var semaReturnKeywordPattern = regexp.MustCompile(`\breturn\b`)

func (a *Analyzer) checkBodyTernaryConditions(typ typesys.TypeSymbol, member typesys.MemberSymbol, scan *semaBodyExpressionScan, bodyOffset int, source string, scopes semaScopeModel, model *semaTypeMemberView) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	seen := make(map[int]bool)
	for _, expr := range scan.expressions() {
		if seen[expr.start] {
			continue
		}
		seen[expr.start] = true
		diagnostics = append(diagnostics, checkSemaTernaryCondition(typ, member, expr.text, bodyOffset+expr.start, source, model.frozen(scopes.flat()), model)...)
	}
	return diagnostics
}
func checkSemaTernaryCondition(typ typesys.TypeSymbol, member typesys.MemberSymbol, expr string, exprStart int, source string, scope map[string]string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	question, colon, ok := semaTernaryPositions(expr)
	if !ok {
		return nil
	}
	var diagnostics []diagnostic.Diagnostic
	condition := strings.TrimSpace(expr[:question])
	if semaTopLevelByte(condition, '=') >= 0 {
		return nil
	}
	conditionStart := exprStart + leadingWhitespaceLen(expr[:question])
	conditionType := inferSemaArgTypeWithModel(condition, scope, model)
	if conditionType != "" && !strings.EqualFold(conditionType, "Boolean") {
		diagnostics = append(diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESEMA020",
			Message:  fmt.Sprintf("%s %q uses %s expression as a ternary condition", member.Kind, member.Name, conditionType),
			File:     typ.File,
			Range:    semaRange(source, conditionStart, conditionStart+max(1, len(condition))),
		})
	}
	whenTrue := strings.TrimSpace(expr[question+1 : colon])
	trueStart := exprStart + question + 1 + leadingWhitespaceLen(expr[question+1:colon])
	whenFalse := strings.TrimSpace(expr[colon+1:])
	falseStart := exprStart + colon + 1 + leadingWhitespaceLen(expr[colon+1:])
	diagnostics = append(diagnostics, checkSemaTernaryCondition(typ, member, whenTrue, trueStart, source, scope, model)...)
	diagnostics = append(diagnostics, checkSemaTernaryCondition(typ, member, whenFalse, falseStart, source, scope, model)...)
	return diagnostics
}
func (a *Analyzer) checkBodyExpressionTypeReferences(typ typesys.TypeSymbol, member typesys.MemberSymbol, scan *semaBodyExpressionScan, bodyOffset int, source string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	seen := make(map[string]bool)
	for _, expr := range scan.expressions() {
		diagnostics = append(diagnostics, a.checkSemaExpressionTypeReferences(typ, member, expr.text, bodyOffset+expr.start, source, seen, model)...)
	}
	return diagnostics
}
func (a *Analyzer) checkSemaExpressionTypeReferences(typ typesys.TypeSymbol, member typesys.MemberSymbol, expr string, exprStart int, source string, seen map[string]bool, model *semaTypeMemberView) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	if _, whenTrue, whenFalse, ok := splitSemaTernary(expr); ok {
		question, colon, _ := semaTernaryPositions(expr)
		condition := strings.TrimSpace(expr[:question])
		conditionStart := exprStart + leadingWhitespaceLen(expr[:question])
		trueStart := exprStart + question + 1 + leadingWhitespaceLen(expr[question+1:colon])
		falseStart := exprStart + colon + 1 + leadingWhitespaceLen(expr[colon+1:])
		diagnostics = append(diagnostics, a.checkSemaExpressionTypeReferences(typ, member, condition, conditionStart, source, seen, model)...)
		diagnostics = append(diagnostics, a.checkSemaExpressionTypeReferences(typ, member, strings.TrimSpace(whenTrue), trueStart, source, seen, model)...)
		diagnostics = append(diagnostics, a.checkSemaExpressionTypeReferences(typ, member, strings.TrimSpace(whenFalse), falseStart, source, seen, model)...)
		return diagnostics
	}
	if castType, _, ok := splitSemaCast(expr); ok {
		diagnostics = append(diagnostics, a.expressionTypeReferenceDiagnostics(typ, member, castType, exprStart+1, source, seen, model)...)
	}
	if _, instanceType, ok := splitSemaInstanceOf(expr); ok {
		typeStart := strings.LastIndex(expr, instanceType)
		if typeStart < 0 {
			typeStart = len(expr) - len(instanceType)
		}
		diagnostics = append(diagnostics, a.expressionTypeReferenceDiagnostics(typ, member, instanceType, exprStart+typeStart, source, seen, model)...)
	}
	return diagnostics
}

// Schema lookup can hydrate a record under the name of a project class.
func semaDeclaredNonRecord(receiverType string, model *semaTypeMemberView) bool {
	if model == nil || model.state == nil || model.state.base == nil {
		return false
	}
	base := model.state.base
	key := normalizeName(receiverType)
	for _, layer := range []map[string]typeMembers{model.current, base.sourceMembersByUnit[model.sourceUnit], base.members} {
		if members, declared := layer[key]; declared {
			return !members.sobject
		}
	}
	return false
}

// The compound-value getters and distance calculation belong to System.Address
// and System.Location. The explicitly qualified Schema.Address is a record.
func semaAddressRecordCallCandidate(receiverType, method string, model *semaTypeMemberView) bool {
	if strings.EqualFold(receiverType, "Schema.Address") {
		if semaDeclaredNonRecord(receiverType, model) {
			return false
		}
		// NATIVE the record keeps its SObject methods (clone, recalculateFormulas)
		// g2p_address/org.tsv:173 methods_anon 50.0; only compound getters are missing.
		switch strings.ToLower(method) {
		case "getstreet", "getcity", "getstate", "getpostalcode", "getcountry", "getlatitude", "getlongitude",
			"getgeocodeaccuracy", "getcountrycode", "getstatecode", "getdistance":
			return true
		}
		return false
	}
	return strings.EqualFold(method, "getDistance") &&
		strings.EqualFold(semaCanonicalPlatformAlias(receiverType), "Location") &&
		!semaProjectTypeShadowsPlatform(model, receiverType)
}

func semaAddressRecordCallDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, receiverType, method string, argTypes []string, start, end int, source string) (diagnostic.Diagnostic, bool) {
	owner := "Address"
	if !strings.EqualFold(receiverType, "Schema.Address") {
		owner = "System.Location"
		var recordArgument bool
		for _, argType := range argTypes {
			if strings.EqualFold(argType, "Schema.Address") {
				recordArgument = true
				break
			}
		}
		if !recordArgument {
			return diagnostic.Diagnostic{}, false
		}
	}
	for i, argType := range argTypes {
		switch normalizeName(argType) {
		case "schema.address":
			argTypes[i] = "Address"
		case "location", "system.location":
			argTypes[i] = "System.Location"
		case "null":
			argTypes[i] = "NULL"
		}
	}
	d := unknownCallDiagnostic(typ, member, receiverType+"."+method, start, end, source)
	d.Message = fmt.Sprintf("Method does not exist or incorrect signature: void %s(%s) from the type %s", method, strings.Join(argTypes, ", "), owner)
	d.NativeMessage = d.Message
	return d, true
}

func checkSemaPlatformCall(typ typesys.TypeSymbol, member typesys.MemberSymbol, receiverType, method string, args []semaArg, start, end int, source string, scope map[string]string, model *semaTypeMemberView, receiverMode string) ([]diagnostic.Diagnostic, bool) {
	if semaAddressRecordCallCandidate(receiverType, method, model) {
		if d, rejected := semaAddressRecordCallDiagnostic(typ, member, receiverType, method, semaArgTypes(args, scope, model), start, end, source); rejected {
			return []diagnostic.Diagnostic{d}, true
		}
	}
	if semaProjectTypeShadowsPlatform(model, receiverType) {
		return nil, false
	}
	if invalidPaginationCountArity(model, receiverType, method, receiverMode, len(args)) {
		return []diagnostic.Diagnostic{paginationCountArityDiagnostic(typ, member, receiverType, method, semaArgTypes(args, scope, model), start, end, source)}, true
	}
	if semaHTTPReceiver(receiverType) != "" {
		httpArgTypes := make([]string, len(args))
		for i, arg := range args {
			httpArgTypes[i] = inferSemaArgTypeWithModel(arg.text, scope, model)
		}
		if d, rejected := semaHTTPMethodDiagnostic(typ, receiverType, method, httpArgTypes, model, receiverMode, start, end, source); rejected {
			return []diagnostic.Diagnostic{d}, true
		}
	}
	if paginationFactorySignatureCandidate(receiverType, method, receiverMode, len(args)) && semaNamedApexSourceType(typ) {
		if d, rejected := paginationFactorySignatureDiagnostic(typ, member, receiverType, method, semaArgTypes(args, scope, model), model, start, end, source); rejected {
			return []diagnostic.Diagnostic{d}, true
		}
	}
	var argTypes []string
	observedPagination := false
	if observedPaginationSourceCallCandidate(typ, member, receiverType, method, receiverMode, model) {
		argTypes = make([]string, len(args))
		for i, arg := range args {
			argTypes[i] = inferSemaArgTypeWithModel(arg.text, scope, model)
		}
		observedAccess := false
		_, factory := paginationSourceCallParts(receiverType, method)
		if len(args) == 2 && strings.EqualFold(factory, "getPaginationCursor") {
			// The text-based fallback resolves the access-level operand with the Apex expression parser.
			if expr, err := vm.CompileSOQLBindExpression(args[1].text); err == nil {
				observedAccess = paginationSystemMode(expr, newIRSemaScope(scope), typ.Name, model)
			}
			observedAccess = observedAccess || isSavedPaginationMethod(member, model) && apexversion.Before(typ.EffectiveAPIVersion, 62) && cursorFactoryCountFollows(source, end)
		}
		observedPagination = observedPaginationSourceCall(typ, member, receiverType, method, argTypes, observedAccess, receiverMode, model)
	}
	if (semaPlatformTypeUnavailableInModel(typ.EffectiveAPIVersion, receiverType, model) ||
		semaPlatformMemberUnavailable(typ.EffectiveAPIVersion, receiverType, method)) && !observedPagination {
		return []diagnostic.Diagnostic{unsupportedLocalFeatureDiagnostic(typ, member, receiverType+"."+method, start, end, source)}, true
	}
	if semaAPI67RejectedPlatformCallAtVersion(typ.EffectiveAPIVersion, receiverType, method, receiverMode) && !semaCapturedHistoricalSiteURL(typ, member, receiverType, method, receiverMode, len(args), source) {
		return []diagnostic.Diagnostic{unsupportedLocalFeatureDiagnostic(typ, member, receiverType+"."+method, start, end, source)}, true
	}
	if _, reports := semaReportsTypeName(receiverType, model); reports {
		argTypes := make([]string, len(args))
		for i, arg := range args {
			argTypes[i] = inferSemaArgTypeWithModel(arg.text, scope, model)
		}
		if d, rejected := semaReportsCallDiagnostic(typ, member, receiverType, method, argTypes, receiverMode, start, end, source, model); rejected {
			return []diagnostic.Diagnostic{d}, true
		}
	}
	if strings.EqualFold(receiverType, "System") && strings.EqualFold(method, "runAs") && len(args) == 1 {
		argType := inferSemaArgTypeWithModel(args[0].text, scope, model)
		if d, rejected := semaTestRunAsDiagnostic(typ, argType, start, end, source, model); rejected {
			if model.statementsChecked {
				if _, _, block := semaRunAsCall(source, start); block {
					// The statement check judged the argument.
					return nil, true
				}
			}
			return []diagnostic.Diagnostic{d}, true
		}
		return nil, true
	}
	if semaDatabaseDynamicQueryCall(receiverType, method) {
		return nil, true
	}
	if _, ok := semaCollectionMethodSignature(receiverType, method); ok {
		return nil, false
	}
	candidates := preferResolvedMethodsByReceiverMode(resolveMemberMethods(model, receiverType, method), receiverMode)
	if len(candidates) != 0 && !semaResolvedMembersAllPlatformBacked(model, candidates) && !semaCallSpellsUnqualifiedPlatformReceiver(source, start, end, receiverType) {
		return nil, false
	}
	if staticDiagnostic, blocked := checkGeneratedPlatformStaticAccess(typ, member, receiverType, method, receiverMode, start, end, source, model); blocked {
		return []diagnostic.Diagnostic{staticDiagnostic}, true
	}
	sig, ok := semaPlatformMethodSignatureForMode(model, receiverType, method, receiverMode)
	if !ok && semaCallSpellsUnqualifiedPlatformReceiver(source, start, end, receiverType) {
		sig, ok = semaUnshadowedGeneratedPlatformMethodSignature(model, receiverType, method, receiverMode)
	}
	if !ok {
		return nil, false
	}
	if argTypes == nil {
		argTypes = make([]string, len(args))
		for i, arg := range args {
			argTypes[i] = inferSemaArgTypeWithModel(arg.text, scope, model)
		}
	}
	if semaConnectAPICallUnavailable(typ.EffectiveAPIVersion, receiverType, method, argTypes, model) {
		return []diagnostic.Diagnostic{unsupportedLocalFeatureDiagnostic(typ, member, receiverType+"."+method, start, end, source)}, true
	}
	if d, rejected := semaTestCallDiagnostic(typ, receiverType, method, argTypes, start, end, source, model); rejected {
		return []diagnostic.Diagnostic{d}, true
	}
	if d, rejected := semaPlatformCacheCallDiagnostic(typ, receiverType, method, argTypes, receiverMode, start, end, source, model); rejected {
		return []diagnostic.Diagnostic{d}, true
	}
	if d, rejected := semaQueryLocatorCallDiagnostic(typ, receiverType, method, argTypes, start, end, source, model); rejected {
		return []diagnostic.Diagnostic{d}, true
	}
	if semaAmbiguousSObjectNullCall(receiverType, method, argTypes, model) {
		return []diagnostic.Diagnostic{ambiguousCallDiagnostic(typ, member, receiverType+"."+method, len(args), start, end, source)}, true
	}
	if candidate, ok, _ := bestResolvedMemberByArgTypes(candidates, argTypes, model); ok && semaResolvedMembersAllPlatformBacked(model, candidates) && semaPlatformResolvedMemberUnavailable(typ.EffectiveAPIVersion, candidate) && !observedPagination {
		return []diagnostic.Diagnostic{unsupportedLocalFeatureDiagnostic(typ, member, receiverType+"."+method, start, end, source)}, true
	}
	if semaAPI67RejectedPlatformCallArgs(typ.EffectiveAPIVersion, receiverType, method, argTypes) {
		return []diagnostic.Diagnostic{collectionCallDiagnostic(typ, member, method, len(args), start, end, source)}, true
	}
	if semaDatabaseDMLObjectCall(receiverType, method, argTypes, model) {
		return nil, true
	}
	fieldArgTypes := argTypes
	if len(args) >= 2 && semaLooksLikeSObjectFieldTokenInModel(args[1].text, model) {
		fieldArgTypes = append([]string(nil), argTypes...)
		fieldArgTypes[1] = "Schema.SObjectField"
	}
	if semaDatabaseUpsertObjectFieldCall(receiverType, method, fieldArgTypes, model) {
		return nil, true
	}
	if semaDatabaseDMLReturnType(receiverType, method, argTypes) != "" && len(args) <= 4 && semaFirstArgMatchesAny(sig.params, argTypes[0], model) {
		return nil, true
	}
	if semaSearchSuggestObjectOverload(receiverType, method, argTypes) {
		return nil, true
	}
	if semaArgsMatchAny(sig.params, argTypes, model) || semaCollectionFieldPathArgsMatch(sig.params, args, scope, model) {
		return nil, true
	}
	item := collectionCallDiagnostic(typ, member, method, len(args), start, end, source)
	item = semaUserInsertAliasDiagnostic(item, typ.EffectiveAPIVersion, receiverType, method, receiverMode, argTypes, model)
	return []diagnostic.Diagnostic{item}, true
}

func semaCallSpellsUnqualifiedPlatformReceiver(source string, start, end int, receiverType string) bool {
	if start < 0 || end > len(source) || start >= end || strings.Contains(strings.TrimSpace(receiverType), ".") || !semaKnownPlatformTypeReceiver(receiverType) {
		return false
	}
	receiver, _, ok := strings.Cut(strings.TrimSpace(source[start:end]), ".")
	return ok && strings.EqualFold(strings.TrimSpace(receiver), strings.TrimSpace(receiverType))
}

func semaUnshadowedGeneratedPlatformMethodSignature(model *semaTypeMemberView, receiverType, method, receiverMode string) (semaCollectionSignature, bool) {
	if model == nil || model.state == nil || model.state.platform == nil || semaProjectTypeShadowsPlatform(model, receiverType) {
		return semaCollectionSignature{}, false
	}
	platformModel := &semaTypeMemberView{
		state:    &semaTypeMemberState{base: model.state.platform},
		hydrated: make(map[string]typeMembers),
	}
	return semaGeneratedPlatformMethodSignature(platformModel, receiverType, method, receiverMode)
}
func checkGeneratedPlatformStaticAccess(typ typesys.TypeSymbol, member typesys.MemberSymbol, receiverType, method, receiverMode string, start, end int, source string, model *semaTypeMemberView) (diagnostic.Diagnostic, bool) {
	switch receiverMode {
	case "class", "instance", "implicit":
	default:
		return diagnostic.Diagnostic{}, false
	}
	candidates := resolveMemberMethods(model, receiverType, method)
	if len(candidates) == 0 {
		canonical := semaCanonicalPlatformAlias(receiverType)
		if !strings.EqualFold(canonical, receiverType) {
			candidates = resolveMemberMethods(model, canonical, method)
		}
	}
	if len(candidates) == 0 {
		return diagnostic.Diagnostic{}, false
	}
	owner, ok := model.lookup(normalizeName(candidates[0].owner))
	if !ok || (!owner.dependency && !owner.sobject) {
		return diagnostic.Diagnostic{}, false
	}
	if len(filterResolvedMethodsByReceiverMode(candidates, receiverMode)) != 0 {
		return diagnostic.Diagnostic{}, false
	}
	return checkSemaStaticAccess(typ, member, method, candidates[0], receiverMode, start, end, source, owner.platform)
}
func checkUnknownCallArgs(typ typesys.TypeSymbol, member typesys.MemberSymbol, args []semaArg, bodyOffset int, source string, scopes semaScopeModel, lexicallyBound func(string, int) bool, model *semaTypeMemberView, onlySObjects bool) ([]diagnostic.Diagnostic, bool) {
	var diagnostics []diagnostic.Diagnostic
	unboundSObject := false
	for _, arg := range args {
		name := strings.TrimSpace(arg.text)
		if !semaSimpleIdentifier(name) || strings.EqualFold(name, "this") || strings.EqualFold(name, "super") {
			continue
		}
		members, known := model.lookupName(name)
		if known && members.nestingDepth > 0 {
			// A nested type can occupy the short name without binding a value.
			members, _, known = semaExplicitSchemaSObjectMembers("Schema."+name, model)
		}
		sobject := known && members.sobject && !members.dependency
		if _, visible := scopes.visibleAt(name, arg.start); visible || (sobject && lexicallyBound(name, arg.start)) {
			continue
		}
		if !sobject && (onlySObjects || inferSemaArgType(name, scopes.flat()) != "") {
			continue
		}
		item := diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESEMA013",
			Message:  fmt.Sprintf("%s %q references unknown variable %q", member.Kind, member.Name, name),
			File:     typ.File,
			Range:    semaRange(source, semaQueryStart(source, bodyOffset+arg.start), bodyOffset+arg.end),
		}
		if sobject {
			item.NativeMessage = "Variable does not exist: " + name
			unboundSObject = true
		}
		diagnostics = append(diagnostics, item)
	}
	return diagnostics, unboundSObject
}

// describedUserColumn reports a column that User describe lists in a default
// Developer org: Salesforce queries every one of them, child queries included.
// NATIVE user_describe_field_soql/org.tsv 50.0-68.0
func (c querySemanticsChecker) describedUserColumn(objectName, field string) bool {
	if !strings.EqualFold(objectName, "User") || !slices.Contains(c.shapeFeatures, project.PlainDeveloperObjectShape) {
		return false
	}
	fields, _ := storage.PlainDeveloperApexFieldInventory("User", strconv.Itoa(c.apiVersion)+".0")
	return slices.ContainsFunc(fields, func(name string) bool { return strings.EqualFold(name, field) })
}
