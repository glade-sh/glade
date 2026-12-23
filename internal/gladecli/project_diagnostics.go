package gladecli

import (
	"bytes"
	"fmt"
	"path/filepath"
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

const checkboxDefaultMessage = "defaultValue for a Checkbox custom field can only been 'true' or 'false'"

// customFieldDefinitionDiagnostics checks the default value of the custom
// fields this project declares. Apex formulas can be used for other field
// defaults, but checkbox defaults must be Boolean literals.
//
// NATIVE custom_field_defaults internal/apextest/testdata/conformance/deployed_metadata_values/deploy.tsv deploy 50.0, 62.0, 68.0
func customFieldDefinitionDiagnostics(index typesys.Index, p project.Project) []diagnostic.Diagnostic {
	deployed := make(map[string]bool, len(p.ObjectFiles)+len(p.FieldFiles))
	for _, files := range [][]string{p.ObjectFiles, p.FieldFiles} {
		for _, file := range files {
			deployed[file] = true
		}
	}
	var diagnostics []diagnostic.Diagnostic
	for _, object := range index.Objects {
		for _, field := range object.Fields {
			checkbox := strings.EqualFold(field.Type, "Checkbox")
			message := ""
			switch {
			case field.File == "":
				continue
			case field.Formula != "" && field.DefaultValueFromMetadata && deployed[field.File]:
				message = "Can not specify a defaultValue for CustomFields that have a formula"
			case checkbox && field.DefaultValueFromMetadata && !strings.EqualFold(field.DefaultValue, "true") && !strings.EqualFold(field.DefaultValue, "false"):
				message = checkboxDefaultMessage
			case checkbox && field.Formula == "" && !field.DefaultValueFromMetadata && deployed[field.File] && strings.HasSuffix(strings.ToLower(field.Name), "__c"):
				message = "Must specify 'defaultValue' for a CustomField of type Checkbox"
				// The loaded field does not tell an empty default or formula from none.
				if data, err := p.ReadFile(field.File); err == nil && slices.Contains(p.FieldFiles, field.File) {
					switch {
					case bytes.Contains(data, []byte("<formula")):
						continue
					case bytes.Contains(data, []byte("<defaultValue")):
						message = checkboxDefaultMessage
					}
				}
			case checkbox && field.Required && deployed[field.File] && strings.HasSuffix(strings.ToLower(field.Name), "__c"):
				message = "Can not specify 'required' for a CustomField of type Checkbox"
			default:
				continue
			}
			diagnostics = append(diagnostics, diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "GLADEPROJECT003",
				Message:  message,
				File:     field.File,
				Range:    &diagnostic.Range{Start: field.FieldStart, End: field.FieldStart},
			})
		}
	}
	return diagnostics
}

// withoutRepeatedFields drops the component problems of field files whose
// definition is refused: a deployment reports one problem for each field, and
// it checks the definition first.
//
// NATIVE custom_field_defaults internal/apextest/testdata/conformance/deployed_metadata_values/deploy.tsv deploy 50.0, 62.0, 68.0
func withoutRepeatedFields(components, definitions []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	return slices.DeleteFunc(components, func(component diagnostic.Diagnostic) bool {
		return strings.HasSuffix(component.File, ".field-meta.xml") && slices.ContainsFunc(definitions, func(definition diagnostic.Diagnostic) bool {
			return definition.File == component.File
		})
	})
}

// customLabelDescriptionDiagnostics checks the required master label metadata.
// Translation values use a different schema and are not read here.
func customLabelDescriptionDiagnostics(p project.Project) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	for _, label := range project.ComposeLabels(p) {
		if label.Node.Child("shortDescription") != nil {
			continue
		}
		start := diagnostic.Position{Line: label.Node.Line, Column: label.Node.Column}
		diagnostics = append(diagnostics, diagnostic.Diagnostic{
			Severity:       diagnostic.Error,
			Code:           "GLADEPROJECT004",
			Message:        "Required field is missing: shortDescription",
			File:           label.File,
			Component:      label.Name,
			Range:          &diagnostic.Range{Start: start, End: start},
			NativePosition: &diagnostic.Position{Line: label.Line, Column: label.Column},
		})
	}
	return diagnostics
}

// withFieldPositions gives problems of custom fields the position of the field
// in the object file a deployment sends. fields holds problems whose Range
// starts at the field in its own file.
func withFieldPositions(fields []diagnostic.Diagnostic, p project.Project) []diagnostic.Diagnostic {
	if len(fields) == 0 {
		return nil
	}
	files := make(map[string]bool, len(fields))
	for _, item := range fields {
		files[item.File] = true
	}
	objects := make(map[string]bool)
	for file := range files {
		if folder := project.ObjectFolder(file); folder != "" && !strings.HasSuffix(file, ".object") {
			objects[strings.ToLower(filepath.Base(folder))] = true
		}
	}
	positions := make(map[string]diagnostic.Position)
	for _, object := range project.ComposeNamedObjects(p, func(name string) bool { return objects[strings.ToLower(name)] }) {
		for _, child := range object.Children {
			if child.Element == "fields" && child.File != object.File {
				positions[child.File] = diagnostic.Position{Line: child.Line, Column: child.Column}
			}
		}
	}
	for i := range fields {
		// A metadata-format object is sent as it is, so its own positions hold.
		if position, ok := positions[fields[i].File]; ok {
			fields[i].NativePosition = &position
		}
	}
	return fields
}

// withErrors appends project problems to a check result.
func withErrors(result sema.Result, diagnostics []diagnostic.Diagnostic) sema.Result {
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
