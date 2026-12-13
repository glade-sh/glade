package server

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/automation"
	"github.com/glade-sh/glade/internal/project"
)

// Check the selected Flows for deployment failures at the manifest version.
func (source *SourceMetadata) selectDeployComponents(job *metadataLocalJob) {
	p := source.Project
	if p.Root == "" || len(p.FlowFiles) == 0 && len(p.ApexFiles) == 0 {
		return
	}
	data, err := p.ReadFile(filepath.Join(p.Root, "manifest", "package.xml"))
	if errors.Is(err, fs.ErrNotExist) {
		data, err = p.ReadFile(filepath.Join(p.Root, "package.xml"))
	}
	var manifest struct {
		XMLName xml.Name `xml:"Package"`
		Version string   `xml:"version"`
		Types   []struct {
			Name    string   `xml:"name"`
			Members []string `xml:"members"`
		} `xml:"types"`
	}
	if err != nil || xml.Unmarshal(data, &manifest) != nil {
		return
	}
	api := strings.TrimSpace(manifest.Version)
	major, ok := apexversion.Major(api)
	if !ok || major < 50 || major > 68 || api != fmt.Sprintf("%d.0", major) {
		return
	}
	selected := map[string]bool{}
	for _, typ := range manifest.Types {
		for _, member := range typ.Members {
			selected[metadataComponentKey(typ.Name, member)] = true
		}
	}
	defer source.addApexRetirementProblems(job, selected)
	// Only explicit Flow selections have a captured deployment result.
	if selected[metadataComponentKey("Flow", "*")] {
		return
	}
	p.FlowFiles = slices.DeleteFunc(slices.Clone(p.FlowFiles), func(path string) bool {
		name := trimKnownSuffix(trimKnownSuffix(filepath.Base(path), "-meta.xml"), ".flow")
		return !selected[metadataComponentKey("Flow", name)]
	})
	versionProblems := make(map[string]string)
	var rejectionOrder []string
	if major == 50 {
		p.RequestedSourceAPIVersion = api
		for _, rejection := range project.FlowVersionRejectionsFromShapes(p, project.FlowVersionShapes(p, nil)) {
			if versionProblems[rejection.File] == "" {
				versionProblems[rejection.File] = rejection.Message
				rejectionOrder = append(rejectionOrder, rejection.File)
			}
		}
	}
	failures := []metadataDeployFailure{}
	visited := make(map[string]bool)
	for _, path := range p.FlowFiles {
		// Keep other files in place while consuming version rejections in deployment order.
		if versionProblems[path] != "" && !visited[path] {
			visited[path] = true
			path, rejectionOrder = rejectionOrder[0], rejectionOrder[1:]
		}
		name := trimKnownSuffix(trimKnownSuffix(filepath.Base(path), "-meta.xml"), ".flow")
		data, err := p.ReadFile(path)
		var problem string
		if err != nil {
			problem = err.Error()
		} else if problem = installedDependencyAwareActionProblem(path, data, major); problem == "" {
			if problem = versionProblems[path]; problem == "" {
				problem = automation.SelectedFlowDeploymentProblem(api, path, data)
			}
		}
		if problem != "" {
			failures = append(failures, metadataDeployFailure{ComponentType: "Flow", FullName: name, FileName: path, Problem: problem})
		}
	}
	if len(failures) == 0 {
		return
	}
	var components []metadataComponent
	for _, component := range job.Components {
		if selected[metadataComponentKey(component.Type, component.FullName)] || selected[metadataComponentKey(component.Type, "*")] {
			components = append(components, component)
		}
	}
	job.Components = components
	job.Failures = failures
}

// Installed dependency packages deploy under their own version, so the
// manifest-version email-action check does not apply to them.
func installedDependencyAwareActionProblem(path string, data []byte, major int) string {
	if project.IsInstalledDependencyFile(path) {
		return ""
	}
	return flowActionDeploymentProblem(data, major)
}

// The Flow criteria deployments use package.xml's version to validate email actions.
func flowActionDeploymentProblem(data []byte, major int) string {
	if major > 60 {
		return ""
	}
	var flow struct {
		XMLName xml.Name `xml:"Flow"`
		Actions []struct {
			Type             string  `xml:"actionType"`
			TransactionModel *string `xml:"flowTransactionModel"`
			NameSegment      *string `xml:"nameSegment"`
			Offset           *string `xml:"offset"`
		} `xml:"actionCalls"`
	}
	if xml.Unmarshal(data, &flow) != nil {
		return ""
	}
	for _, action := range flow.Actions {
		if action.Type != "emailSimple" {
			continue
		}
		var property string
		switch {
		case major == 50 && action.TransactionModel != nil:
			property = "flowTransactionModel"
		case major >= 51 && major <= 57 && action.NameSegment != nil:
			property = "nameSegment"
		case major >= 58 && action.Offset != nil:
			property = "offset"
		default:
			continue
		}
		return fmt.Sprintf("Property '%s' not valid in version %d.0", property, major)
	}
	return ""
}
