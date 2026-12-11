package gladecli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Metadata deployment rejects a summary of a hierarchy-setting formula. When
// the request also deploys the referenced setting field, Salesforce reports
// the derived-values dependency on the formula itself.
func withRollupFormulaDiagnostics(result sema.Result, index typesys.Index, p project.Project) sema.Result {
	// The merged index also retains source paths from installed dependencies.
	deployedFiles := make(map[string]bool, len(p.ObjectFiles)+len(p.FieldFiles))
	for _, file := range p.ObjectFiles {
		deployedFiles[file] = true
	}
	for _, file := range p.FieldFiles {
		deployedFiles[file] = true
	}
	type summary struct {
		file, label string
		start       diagnostic.Position
	}
	summaries := make(map[string][]summary)
	settingFields := make(map[string]bool)
	for _, object := range index.Objects {
		for _, field := range object.Fields {
			if deployedFiles[field.File] && strings.EqualFold(object.CustomSettingsType, "Hierarchy") {
				settingFields[strings.ToLower("$Setup."+object.Name+"."+field.Name)] = true
			}
			if field.File == "" || field.SummarizedField == "" || !strings.EqualFold(field.Type, "Summary") {
				continue
			}
			key := strings.ToLower(field.SummarizedField)
			summaries[key] = append(summaries[key], summary{field.File, object.Label + "." + field.Label, field.FieldStart})
		}
	}
	var diagnostics []diagnostic.Diagnostic
	for _, object := range index.Objects {
		for _, field := range object.Fields {
			rollups := summaries[strings.ToLower(object.Name+"."+field.Name)]
			if field.File == "" || field.Formula == "" || len(rollups) == 0 {
				continue
			}
			usesSetting, deploysSetting := false, false
			for _, reference := range dml.FormulaReferencedFields(field.Formula, false) {
				key := strings.ToLower(reference)
				if strings.HasPrefix(key, "$setup.") {
					usesSetting = true
					deploysSetting = deploysSetting || settingFields[key]
				}
			}
			if !usesSetting {
				continue
			}
			if deploysSetting {
				labels := make([]string, 0, len(rollups))
				for _, rollup := range rollups {
					labels = append(labels, rollup.label)
				}
				slices.Sort(labels)
				diagnostics = append(diagnostics, diagnostic.Diagnostic{
					Severity: diagnostic.Error,
					Code:     "GLADEPROJECT005",
					File:     field.File,
					Range:    &diagnostic.Range{Start: field.FieldStart, End: field.FieldStart},
					Message:  fmt.Sprintf("Unable to use this formula containing derived values because the field is included in the following roll-up summary field(s): %s. To continue, remove references to derived values such as current date, current user, or user-role.", strings.Join(labels, ",")),
				})
			}
			for _, rollup := range rollups {
				diagnostics = append(diagnostics, diagnostic.Diagnostic{
					Severity: diagnostic.Error,
					Code:     "GLADEPROJECT005",
					Message:  "The summarized field in not deterministic.",
					File:     rollup.file,
					Range:    &diagnostic.Range{Start: rollup.start, End: rollup.start},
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
