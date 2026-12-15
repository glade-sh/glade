package gladecli

import (
	"encoding/xml"
	"fmt"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/gladehome"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func withProjectSourceWarnings(result sema.Result, p project.Project) sema.Result {
	if len(p.SourceWarnings) == 0 {
		return result
	}
	diagnostics := make([]diagnostic.Diagnostic, 0, len(result.Diagnostics)+len(p.SourceWarnings))
	diagnostics = append(diagnostics, result.Diagnostics...)
	for _, warning := range p.SourceWarnings {
		diagnostics = append(diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Warning,
			Code:     "GLADEPROJECT001",
			Message:  warning,
		})
	}
	result.Diagnostics = diagnostics
	result.Summary.Diagnostics += len(p.SourceWarnings)
	return result
}

// withCustomMetadataTypeDiagnostics checks the declared types of source records
// before deployment. Test execution can still load the valid records in a batch.
func withCustomMetadataTypeDiagnostics(result sema.Result, index typesys.Index) sema.Result {
	if len(index.CustomMetadataRecords) == 0 {
		return result
	}

	org := storage.OrgState{
		Namespace: index.Project.Namespace,
		Objects:   make(map[string]storage.ObjectState),
	}
	for _, object := range index.Objects {
		if strings.HasSuffix(strings.ToLower(object.Name), "__mdt") {
			org.Objects[object.Name] = storage.ObjectState{}
		}
	}
	declaredNamespaces := index.DeclaredPackageNamespaces()

	var diagnostics []diagnostic.Diagnostic
	for _, record := range index.CustomMetadataRecords {
		if record.ObjectName == "" {
			continue
		}
		if _, ok := storage.ResolveCustomMetadataType(org, record.ObjectName, declaredNamespaces); ok {
			continue
		}
		diagnostics = append(diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADEPROJECT002",
			Message:  fmt.Sprintf("Custom metadata type %s is not available in this organization.", record.ObjectName),
			File:     record.File,
		})
	}
	if len(diagnostics) > 0 {
		result.Diagnostics = append(slices.Clone(result.Diagnostics), diagnostics...)
		result.Summary.Diagnostics += len(diagnostics)
	}
	return result
}

// withCustomCheckboxDefaultDiagnostics checks authored metadata values. Apex
// formulas can be used for other field defaults, but checkbox defaults must
// be Boolean literals.
func withCustomCheckboxDefaultDiagnostics(result sema.Result, index typesys.Index) sema.Result {
	var diagnostics []diagnostic.Diagnostic
	for _, object := range index.Objects {
		for _, field := range object.Fields {
			if field.File == "" || !field.DefaultValueFromMetadata || !strings.EqualFold(field.Type, "Checkbox") {
				continue
			}
			if strings.EqualFold(field.DefaultValue, "true") || strings.EqualFold(field.DefaultValue, "false") {
				continue
			}
			diagnostics = append(diagnostics, diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "GLADEPROJECT003",
				Message:  "defaultValue for a Checkbox custom field can only been 'true' or 'false'",
				File:     field.File,
			})
		}
	}
	if len(diagnostics) > 0 {
		result.Diagnostics = append(slices.Clone(result.Diagnostics), diagnostics...)
		result.Summary.Diagnostics += len(diagnostics)
	}
	return result
}

// withCustomLabelDescriptionDiagnostics checks the required master label
// metadata. Translation values use a different schema and are not read here.
func withCustomLabelDescriptionDiagnostics(result sema.Result, p project.Project) sema.Result {
	var diagnostics []diagnostic.Diagnostic
	for _, file := range p.LabelFiles {
		body, err := p.ReadFile(file)
		if err != nil {
			continue
		}
		var source struct {
			XMLName xml.Name `xml:"CustomLabels"`
			Labels  []struct {
				ShortDescription *string `xml:"shortDescription"`
			} `xml:"labels"`
		}
		if err := xml.Unmarshal(body, &source); err != nil {
			continue
		}
		for _, label := range source.Labels {
			if label.ShortDescription != nil {
				continue
			}
			diagnostics = append(diagnostics, diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "GLADEPROJECT004",
				Message:  "Required field is missing: shortDescription",
				File:     file,
			})
		}
	}
	if len(diagnostics) > 0 {
		result.Diagnostics = append(slices.Clone(result.Diagnostics), diagnostics...)
		result.Summary.Diagnostics += len(diagnostics)
	}
	return result
}

func withDataWeaveToolchainWarning(result sema.Result, p project.Project) sema.Result {
	file := firstDataWeaveScript(&p)
	if file == "" || gladehome.DataWeaveStatus().OK {
		return result
	}
	result.Diagnostics = append(slices.Clone(result.Diagnostics), diagnostic.Diagnostic{
		Severity: diagnostic.Warning,
		Code:     "GLADEDATAWEAVE002",
		File:     file,
		Message:  "This project contains DataWeave scripts and the optional DataWeave toolchain is unavailable. To run them, use glade toolchain install dataweave. See glade toolchain status dataweave for details.",
	})
	result.Summary.Diagnostics++
	return result
}

func firstDataWeaveScript(p *project.Project) string {
	if len(p.DataWeaveFiles) != 0 {
		return p.DataWeaveFiles[0]
	}
	for _, dep := range p.ManagedPackageDependencies {
		if dep.Status != "loaded" || dep.Project == nil {
			continue
		}
		if file := firstDataWeaveScript(dep.Project); file != "" {
			return file
		}
	}
	return ""
}
