package sema

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/namespaceremap"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/typesys"
)

// CheckProjectKnowledgeDataCategories checks inline queries against the group
// names in a Knowledge-enabled scratch project. Package dependencies can
// supply groups outside the source snapshot, so their absence is inconclusive.
func CheckProjectKnowledgeDataCategories(index typesys.Index, p project.Project, opts AnalyzeOptions) []diagnostic.Diagnostic {
	if !slices.Contains(index.OrgShapeFeatures, "KnowledgeEnabled") || len(index.Dependencies) != 0 {
		return nil
	}
	groups := make(map[string]bool, len(p.DataCategoryGroupFiles))
	for _, file := range p.DataCategoryGroupFiles {
		name := strings.TrimSuffix(strings.ToLower(filepath.Base(file)), ".datacategorygroup-meta.xml")
		groups[name] = true
	}

	sources := newSemaSourcesWithCaptured(opts.BuildArtifacts, opts.CapturedSource, nil)
	seen := make(map[typesys.SourceOccurrenceKey]bool)
	var diagnostics []diagnostic.Diagnostic
	check := func(key typesys.SourceOccurrenceKey, namespace string, remaps []namespaceremap.Rule) {
		if seen[key] {
			return
		}
		seen[key] = true
		file := key.RequestedPath()
		text, ok := sources.forOccurrence(key, file, namespace, remaps)
		source := text.normalized
		if !ok || !strings.Contains(strings.ToLower(source), "category") {
			return
		}
		locator := newSemaSourceLocator(source)
		for _, literal := range semaSOQLLiterals(source, newSemaCodeSpans(source)) {
			query, err := soql.ParseInline(literal.text)
			if err != nil || query.DataCategoryGroup == "" {
				continue
			}
			// The query parser requires __c. The metadata developer name
			// and the diagnostic both omit it.
			group := query.DataCategoryGroup[:len(query.DataCategoryGroup)-len("__c")]
			if groups[strings.ToLower(group)] {
				continue
			}
			message := fmt.Sprintf("Invalid data category group name provided: %s. There is no category group matching the provided data category group developer name.", group)
			rng := locator.rangeFor(literal.openingBracket, literal.openingBracket+1)
			diagnostics = append(diagnostics, diagnostic.Diagnostic{
				Severity:            diagnostic.Error,
				Code:                "GLADESEMA_QUERY_DATA_CATEGORY",
				Message:             message,
				NativeMessage:       message,
				File:                file,
				Range:               &rng,
				HasNativeTokenRange: true,
			})
		}
	}
	for _, typ := range index.Types {
		if !skipProjectDiagnosticType(typ) && typ.File != "" {
			check(typ.SourceOccurrenceKey(), typ.Namespace, typ.SourceNamespaceRemaps)
		}
	}
	for _, trigger := range index.Triggers {
		if !trigger.Dependency && trigger.HasSourceSnapshot() {
			check(trigger.SourceOccurrenceKey(), trigger.Namespace, trigger.SourceNamespaceRemaps)
		}
	}
	return diagnostics
}

// MergeKnowledgeDataCategoryDiagnostics puts a query error before a later
// unresolved variable read (CategoryFirst). Stop at any other diagnostic
// in that file to preserve declaration priority.
func MergeKnowledgeDataCategoryDiagnostics(base, categories []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	result := slices.Clone(base)
	for _, query := range categories {
		at := len(result)
		for i, item := range slices.Backward(result) {
			if item.File != query.File {
				continue
			}
			if item.Code != "GLADESEMA013" || !strings.Contains(item.Message, " reads unknown variable ") ||
				item.Range == nil || query.Range == nil || item.Range.Start.Offset <= query.Range.Start.Offset {
				break
			}
			at = i
		}
		result = slices.Insert(result, at, query)
	}
	return result
}
