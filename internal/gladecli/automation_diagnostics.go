package gladecli

import (
	"fmt"
	"io"

	"github.com/glade-sh/glade/internal/automation"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/flowdrops"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/sema"
)

// projectAutomationDiagnostics returns the warnings produced while loading the
// project's workflow and flow files, the same load the test runtime performs, and names
// every part of a flow that does not run as in Salesforce.
func projectAutomationDiagnostics(p project.Project) []diagnostic.Diagnostic {
	if len(p.WorkflowFiles) == 0 && len(p.FlowFiles) == 0 {
		return nil
	}
	idx, err := automation.LoadProject(p)
	if err != nil {
		return nil
	}
	return flowdrops.Diagnostics(idx)
}

// withAutomationDiagnostics appends the project's automation warnings to a
// check result. It copies the diagnostics so a cached result is never mutated.
func withAutomationDiagnostics(result sema.Result, p project.Project) sema.Result {
	extra := projectAutomationDiagnostics(p)
	if len(extra) == 0 {
		return result
	}
	diagnostics := make([]diagnostic.Diagnostic, 0, len(result.Diagnostics)+len(extra))
	diagnostics = append(diagnostics, result.Diagnostics...)
	diagnostics = append(diagnostics, extra...)
	result.Diagnostics = diagnostics
	result.Summary.Diagnostics += len(extra)
	return result
}

// writeFlowsNotRunNotice says once, on starting, that flows of the project do not run as
// in Salesforce. glade check names them. index is the loaded automation of the project,
// or nil to load it here. A command with a database has already named the files that do
// not load, so they are not counted again.
func writeFlowsNotRunNotice(w io.Writer, p project.Project, index *automation.Index, database bool) {
	if len(p.FlowFiles) == 0 {
		return
	}
	if index == nil {
		loaded, err := automation.LoadProject(p)
		if err != nil {
			fmt.Fprintf(w, "warning: no flow or workflow rule of this project runs: %v\n", err)
			return
		}
		index = &loaded
	}
	whole := make(map[string]bool)
	unloaded := make(map[string]bool)
	for _, d := range index.Diagnostics {
		unloaded[d.File] = unloaded[d.File] || database && d.Code == automation.FileNotLoadedCode
	}
	for _, part := range flowdrops.List(*index) {
		if unloaded[part.File] {
			continue
		}
		whole[part.File] = whole[part.File] || part.Effect == automation.DropFlow
	}
	if len(whole) == 0 {
		return
	}
	not := 0
	for _, dropped := range whole {
		if dropped {
			not++
		}
	}
	if len(whole) == 1 {
		how := "in part"
		if not == 1 {
			how = "not at all"
		}
		fmt.Fprintf(w, "warning: 1 flow of this project does not run as in Salesforce (%s); glade check names it\n", how)
		return
	}
	fmt.Fprintf(w, "warning: %d flows of this project do not run as in Salesforce (%d not at all); glade check names them\n", len(whole), not)
}
