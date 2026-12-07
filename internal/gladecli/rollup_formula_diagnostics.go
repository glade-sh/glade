package gladecli

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

// A hierarchy custom-setting reference can vary by user, so Salesforce
// rejects a roll-up over a formula that uses it. A deploy that creates the
// roll-up and the formula together reports only the summary field (native
// capture setup_formula_automation/org.tsv); the derived-values message on the
// formula appears only when an existing roll-up's formula is updated, which a
// project check cannot see.
func withRollupFormulaDiagnostics(result sema.Result, index typesys.Index) sema.Result {
	summaries := make(map[string][]string)
	for _, object := range index.Objects {
		for _, field := range object.Fields {
			if field.File == "" || field.SummarizedField == "" || !strings.EqualFold(field.Type, "Summary") {
				continue
			}
			key := strings.ToLower(field.SummarizedField)
			summaries[key] = append(summaries[key], field.File)
		}
	}
	var diagnostics []diagnostic.Diagnostic
	for _, object := range index.Objects {
		for _, field := range object.Fields {
			rollups := summaries[strings.ToLower(object.Name+"."+field.Name)]
			if field.File == "" || field.Formula == "" || len(rollups) == 0 || !referencesHierarchySetting(field.Formula) {
				continue
			}
			for _, rollup := range rollups {
				diagnostics = append(diagnostics, diagnostic.Diagnostic{
					Severity: diagnostic.Error,
					Code:     "GLADEPROJECT005",
					Message:  "The summarized field in not deterministic.",
					File:     rollup,
				})
			}
		}
	}
	if len(diagnostics) > 0 {
		result.Diagnostics = append(slices.Clone(result.Diagnostics), diagnostics...)
		result.Summary.Diagnostics += len(diagnostics)
	}
	return result
}

func referencesHierarchySetting(formula string) bool {
	for _, field := range dml.FormulaReferencedFields(formula, false) {
		if strings.HasPrefix(strings.ToLower(field), "$setup.") {
			return true
		}
	}
	return false
}
