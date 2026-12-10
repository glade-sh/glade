package server

import (
	"encoding/xml"
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Deployment warning and failure rows are scoped to the components in package.xml.
func (source *SourceMetadata) addApexRetirementProblems(job *metadataLocalJob, selected map[string]bool) {
	p := source.Project
	files := make(map[string]string)
	retiring := false
	for _, path := range p.ApexFiles {
		ext := filepath.Ext(path)
		if !strings.EqualFold(ext, ".cls") {
			continue
		}
		name := strings.TrimSuffix(filepath.Base(path), ext)
		if !selected[metadataComponentKey("ApexClass", name)] && !selected[metadataComponentKey("ApexClass", "*")] {
			continue
		}
		files[filepath.Clean(path)] = name
		if !retiring {
			var sidecar struct {
				Version string `xml:"apiVersion"`
			}
			data, err := p.ReadFile(path + "-meta.xml")
			retiring = err == nil && xml.Unmarshal(data, &sidecar) == nil && strings.TrimSpace(sidecar.Version) == "19.0"
		}
	}
	if !retiring {
		return
	}
	objects, err := schema.LoadProject(p)
	if err != nil {
		return
	}
	analysis := sema.Analyze(typesys.Build(p, objects))
	analysis.Diagnostics = slices.DeleteFunc(analysis.Diagnostics, func(d diagnostic.Diagnostic) bool {
		return files[filepath.Clean(strings.TrimSuffix(d.File, "-meta.xml"))] == ""
	})
	failed := make(map[string]bool)
	for _, d := range analysis.DeploymentDiagnostics() {
		warning := d.Code == "GLADESEMA_VERSION_RETIRING"
		if !warning && d.Severity != diagnostic.Error {
			continue
		}
		path := filepath.Clean(strings.TrimSuffix(d.File, "-meta.xml"))
		name := files[path]
		msg := d.NativeMessage
		if msg == "" {
			msg = d.Message
		}
		fileName := filepath.ToSlash(path)
		if component, found := source.componentBy[metadataComponentKey("ApexClass", name)]; found {
			fileName = component.FileName
		}
		item := metadataDeployFailure{ComponentType: "ApexClass", FullName: name, FileName: fileName, Problem: msg}
		if d.Range != nil {
			item.LineNumber, item.ColumnNumber = d.Range.Start.Line, d.Range.Start.Column
		}
		if warning {
			if len(job.Failures) == 0 {
				item.ProblemType, item.Success = "Warning", true
				job.Warnings = append(job.Warnings, item)
			}
		} else {
			item.ProblemType = "Error"
			job.Failures = append(job.Failures, item)
			failed[name] = true
		}
	}
	job.Components = slices.DeleteFunc(job.Components, func(c metadataComponent) bool {
		return c.Type == "ApexClass" && failed[c.FullName]
	})
}
