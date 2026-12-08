package sema

import (
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

// RuntimeSourceBodyDiagnostics checks one saved Apex source unit at a time.
// Reached units share the project type model, which is built on first use.
// The returned checker is owned by one execution request.
func RuntimeSourceBodyDiagnostics(index typesys.Index, artifacts *typesys.BuildArtifacts) func(string) []diagnostic.Diagnostic {
	var analyzer *Analyzer
	var model *semaTypeMemberView
	var constructability map[string]typesys.TypeSymbol
	var triggersByFile map[string][]int
	return func(file string) []diagnostic.Diagnostic {
		if analyzer == nil {
			analyzer = NewAnalyzer()
			analyzer.prepareAnalysisContext(index, AnalyzeOptions{BuildArtifacts: artifacts})
			index = prepareAnalysisIndexWithSources(index, analyzer.sources)
			analyzer.prepareAnalysisModel(index)
			model = buildSemaTypeMemberState(index, nil, analyzer.sources).view()
			constructability = buildConstructability(index)
			triggersByFile = make(map[string][]int)
			for i, trigger := range index.Triggers {
				if trigger.File != "" && !trigger.Dependency {
					triggersByFile[trigger.File] = append(triggersByFile[trigger.File], i)
				}
			}
		}
		var diagnostics []diagnostic.Diagnostic
		// Reuse the member model's ordered index of types by source file.
		fileIndex := typesys.Index{Types: model.state.base.sourceTypesByFile[file]}
		for _, item := range buildSemaMethodBodyWorkItems(fileIndex, analyzer.sources) {
			typ, member, ok := resolveSemaMethodBodyWorkItem(fileIndex, item)
			if !ok {
				continue
			}
			bodyModel := model
			if semaSourceUnitHasDuplicate(model, typ) {
				bodyModel = semaModelWithCurrentType(model, typ)
			}
			diagnostics = append(diagnostics, analyzer.checkBodyText(&index, typ, member, item.body, item.bodyOffset, item.source, bodyModel, constructability)...)
		}
		for _, i := range triggersByFile[file] {
			trigger := index.Triggers[i]
			source, ok := analyzer.sources.normalizedForTrigger(trigger)
			if !ok {
				continue
			}
			body, offset, ok := semaBodyFromRange(source, trigger.BodyRange)
			if !ok {
				continue
			}
			typ, member := semaTriggerBodyDeclaration(trigger)
			bodyModel := semaModelWithTriggerScope(model, trigger)
			diagnostics = append(diagnostics, analyzer.checkBodyText(&index, typ, member, body, offset, source, bodyModel, constructability)...)
		}
		return diagnostics
	}
}
