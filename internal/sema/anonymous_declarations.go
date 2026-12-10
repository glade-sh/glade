package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// WithAnonymousDeclarationContext preserves transient lexical provenance for
// semantic analysis and runtime lowering without renaming observable types.
func WithAnonymousDeclarationContext(index typesys.Index) typesys.Index {
	index.Types = append([]typesys.TypeSymbol(nil), index.Types...)
	for i := range index.Types {
		if !index.Types[i].Dependency && !hasModifier(index.Types[i].Modifiers, vm.AnonymousClassModifier) {
			index.Types[i].Modifiers = append(append([]string(nil), index.Types[i].Modifiers...), vm.AnonymousClassModifier)
		}
	}
	return index
}

// AnalyzeAnonymousDeclarations checks transient types in the implicit enclosing
// type of execute-anonymous, without changing the index used by the runtime.
// Native source observations C049/C051/C053-C055 and C095-C097/C100 cover this path.
func AnalyzeAnonymousDeclarations(index typesys.Index) Result {
	return AnalyzeAnonymousDeclarationsInContext(index, index)
}

// AnalyzeAnonymousDeclarationsInContext resolves transient declarations against
// an index that also contains the loaded project symbols and schema. Anonymous
// nesting rules and reported source diagnostics apply only to transient files.
// Local methods belong to the enclosing anonymous block.
func AnalyzeAnonymousDeclarationsInContext(index, transient typesys.Index, localMethods ...ir.LocalMethod) Result {
	if transient.HasErrors() {
		diagnostics := NativeLifecycleDiagnostics(transient, transient.Diagnostics)
		diagnostics = anonymousReservedStaticPriority(transient, diagnostics)
		return Result{Project: index.Project, Summary: Summary{Diagnostics: len(diagnostics)}, Diagnostics: diagnostics}
	}
	context := index
	context.Diagnostics = transient.Diagnostics
	context.Types = append([]typesys.TypeSymbol(nil), index.Types...)
	transientFiles := make(map[string]bool, len(transient.Types))
	for _, typ := range transient.Types {
		transientFiles[typ.File] = true
	}
	var diagnostics []diagnostic.Diagnostic
	sources := newSemaSourcesWithCaptured(nil, index.CapturedSource(), nil)
	projectTypes := make(map[string]bool)
	for _, typ := range index.Types {
		if !typ.Dependency && typ.HasSourceSnapshot() {
			projectTypes[normalizeName(typ.Name)] = true
		}
	}
	for i := range context.Types {
		typ := &context.Types[i]
		if !transientFiles[typ.File] || typ.Dependency || !typ.HasSourceSnapshot() {
			continue
		}
		if typ.NestingDepth == 0 && strings.EqualFold(typ.LocalName, anonymousLocalTypeName) {
			// The declaration shares the implicit enclosing type's name.
			diagnostics = append(diagnostics, declarationContractDiagnostic(*typ, typ.Range, "Type name already in use: "+anonymousLocalTypeName))
			continue
		}
		typ.Modifiers = append([]string(nil), typ.Modifiers...)
		typ.NestingDepth++
		diagnostics = append(diagnostics, anonymousExposureDiagnostics(*typ)...)
		// Anonymous classes are inner types, so they
		// cannot implement the platform Batchable interface.
		if typ.Kind == apexast.DeclarationClass {
			for _, iface := range typ.Interfaces {
				base, _ := semaGenericBaseAndArgs(iface)
				if strings.EqualFold(base, "Database.Batchable") && !projectTypes[normalizeName(base)] && !projectTypes["database"] {
					diagnostics = append(diagnostics, declarationContractDiagnostic(*typ, typ.Range, "Only top-level classes can implement "+iface))
				}
			}
		}
		if typ.Kind == apexast.DeclarationClass {
			if hasModifier(typ.Modifiers, "protected") {
				diagnostics = append(diagnostics, declarationContractDiagnostic(*typ, typ.Range, "protected is not allowed on classes"))
			}
			if hasModifier(typ.Modifiers, "virtual") {
				diagnostics = append(diagnostics, declarationContractDiagnostic(*typ, typ.Range, "classes are by default virtual"))
			} else if !hasModifier(typ.Modifiers, "abstract") {
				typ.Modifiers = append(typ.Modifiers, "virtual")
			}
		}
		if typ.NestingDepth > 1 {
			diagnostics = append(diagnostics, declarationContractDiagnostic(*typ, anonymousTypeKeywordRange(sources, *typ), "Inner types are not allowed to have inner types"))
		}
		for _, member := range typ.Members {
			// C048: anonymous types have a non-global implicit enclosing type.
			if member.Kind == apexast.DeclarationField && hasModifier(member.Modifiers, "global") {
				diagnostics = append(diagnostics, declarationContractDiagnostic(*typ, member.Range, "Enclosing type for global fields in apex classes must be declared as global"))
			}
			// Enum constants are synthesized static fields, not explicit static
			// declarations. C049 accepts them in anonymous source at API 62/67.
			if typ.Kind == apexast.DeclarationEnum && member.Kind == apexast.DeclarationField {
				continue
			}
			if !hasModifier(member.Modifiers, "static") {
				continue
			}
			switch member.Kind {
			case apexast.DeclarationInitializer:
				diagnostics = append(diagnostics, declarationContractDiagnostic(*typ, member.Range, "Inner types are not allowed to have static blocks"))
			case apexast.DeclarationField, apexast.DeclarationProperty:
				diagnostics = append(diagnostics, declarationContractDiagnostic(*typ, member.Range, "static can only be used on fields of a top level type"))
			case apexast.DeclarationMethod:
				diagnostics = append(diagnostics, declarationContractDiagnostic(*typ, methodDeclarationNameRange(sources, *typ, member), "static can only be used on methods of a top level type"))
			}
		}
	}
	if len(diagnostics) > 0 {
		// W5 anonymous C001-C003/C007-C012 report illegal nesting before
		// redundant virtual modifiers. Move only that competing prefix;
		// retain every diagnostic and other errors' existing precedence.
		// The illegal nesting also precedes an error that starts later in the
		// same file, such as a static field after the nested enum.
		for i, d := range diagnostics {
			if d.Message == "Inner types are not allowed to have inner types" {
				// Types are indexed by name. Report the first illegal nested
				// declaration in this source occurrence.
				for j := i + 1; j < len(diagnostics); j++ {
					candidate := diagnostics[j]
					if candidate.Message == d.Message && candidate.File == d.File &&
						candidate.Range.Start.Offset < d.Range.Start.Offset {
						i, d = j, candidate
					}
				}
				copy(diagnostics[1:i+1], diagnostics[:i])
				diagnostics[0] = d
				break
			}
			if d.Message != "classes are by default virtual" && !anonymousDiagnosticFollowsNesting(d, diagnostics[i+1:]) {
				break
			}
		}
		return Result{Project: index.Project, Summary: Summary{Diagnostics: len(diagnostics)}, Diagnostics: NativeLifecycleDiagnostics(context, diagnostics)}
	}
	analyzer := NewAnalyzer()
	if len(localMethods) != 0 {
		analyzer.anonymousEnclosingMethods = make(map[string][]resolvedMember)
		for _, local := range localMethods {
			member := anonymousLocalMethodSignature(local)
			member.Modifiers = []string{"static", "public"}
			key := normalizeName(member.Name)
			analyzer.anonymousEnclosingMethods[key] = append(analyzer.anonymousEnclosingMethods[key], resolvedMember{
				owner: anonymousLocalTypeName, member: member, enclosingBlock: true,
			})
		}
	}
	result := analyzer.analyzeInContext(context, AnalyzeOptions{Diagnostics: true, ExportTypes: true}, nil, nil)
	diagnostics = nil
	for _, item := range result.Diagnostics {
		if item.File == "" || transientFiles[item.File] {
			diagnostics = append(diagnostics, item)
		}
	}
	// The analysis just built the member model and read the sources this pass
	// needs; reuse them instead of building a private model.
	result.Diagnostics = nativeLifecycleDiagnostics(context, diagnostics, analyzer.typeMemberState, analyzer.sources)
	result.Summary.Diagnostics = len(diagnostics)
	return result
}

// anonymousDiagnosticFollowsNesting reports whether a later illegal-nesting
// diagnostic starts before d in the same file.
func anonymousDiagnosticFollowsNesting(d diagnostic.Diagnostic, rest []diagnostic.Diagnostic) bool {
	if d.Range == nil {
		return false
	}
	for _, nesting := range rest {
		if nesting.Message == "Inner types are not allowed to have inner types" {
			return nesting.File == d.File && nesting.Range != nil && nesting.Range.Start.Offset < d.Range.Start.Offset
		}
	}
	return false
}

// Illegal nesting points at the declaration keyword, which precedes the AST's
// type name and can be separated from it by comments.
func anonymousTypeKeywordRange(sources *semaSources, typ typesys.TypeSymbol) diagnostic.Range {
	facts, ok := sources.factsForType(typ)
	if !ok {
		return typ.Range
	}
	positions, ok := sources.declarationPositionsForType(typ)
	if !ok {
		return typ.Range
	}
	return positions.typeKeywordRange(facts, typ)
}
