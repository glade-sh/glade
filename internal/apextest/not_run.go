package apextest

import (
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/automation"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/flowdrops"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
)

// automationNotRun keeps the automation diagnostics of the last generation, so
// a warm server does not read every flow again for an unchanged project.
var automationNotRun struct {
	sync.Mutex
	key         runtimeCacheKey
	diagnostics []diagnostic.Diagnostic
}

// automationDiagnostics reports the flows and workflow rules that the org of
// this generation holds only in part or not at all.
func (sources *sourceCache) automationDiagnostics(root string, key runtimeCacheKey) []diagnostic.Diagnostic {
	if root == "" {
		return nil
	}
	automationNotRun.Lock()
	defer automationNotRun.Unlock()
	if key != "" && automationNotRun.key == key {
		return automationNotRun.diagnostics
	}
	p, err := sources.capturedProjectSnapshot(root)
	if err != nil || len(p.FlowFiles)+len(p.WorkflowFiles) == 0 {
		return nil
	}
	index, err := automation.LoadProject(p, sources.readCapturedProjectMetadata)
	if err != nil {
		return nil
	}
	automationNotRun.key, automationNotRun.diagnostics = key, flowdrops.Diagnostics(index)
	return automationNotRun.diagnostics
}

// notRunSources lists the files of a finished run that Glade itself could not
// run, one entry for each file, sorted by path. A file that a compile error
// excluded is already in the report.
func notRunSources(diagnostics []diagnostic.Diagnostic, excluded []testreport.CompileExclusion) []testreport.NotRunSource {
	listed := make(map[string]bool, len(excluded))
	for _, entry := range excluded {
		listed[filepath.Clean(entry.File)] = true
	}
	var out []testreport.NotRunSource
	at := make(map[string]int)
	for _, diag := range diagnostics {
		file := filepath.Clean(diag.File)
		if diag.File == "" || listed[file] {
			continue
		}
		i, ok := at[file]
		if !ok {
			i = len(out)
			at[file] = i
			out = append(out, testreport.NotRunSourceFor(file))
		}
		problem := testreport.NotRunProblem{Code: diag.Code, Message: strings.TrimPrefix(diag.Message, out[i].Name+": ")}
		if diag.Range != nil {
			problem.Line = diag.Range.Start.Line
		}
		if !slices.Contains(out[i].Problems, problem) {
			out[i].Problems = append(out[i].Problems, problem)
		}
	}
	slices.SortFunc(out, func(a, b testreport.NotRunSource) int { return strings.Compare(a.File, b.File) })
	return out
}

// packagedNotRun lists the triggers and flows of packages that are loaded from
// an artifact, which has no bodies.
func packagedNotRun(dependencies []typesys.DependencyInfo) []testreport.NotRunSource {
	var out []testreport.NotRunSource
	for _, dependency := range dependencies {
		add := func(kind string, names []string) {
			for _, name := range names {
				if dependency.Namespace != "" {
					name = dependency.Namespace + "." + name
				}
				out = append(out, testreport.NotRunSource{Kind: kind, Name: name, File: dependency.SourceRoot, Problems: []testreport.NotRunProblem{{
					Message: "a package artifact has no " + kind + " bodies; load the package from its source to run it",
				}}})
			}
		}
		add("trigger", dependency.Triggers)
		add("flow", dependency.Flows)
	}
	return out
}

// bodiesNotRun keeps the warnings for class and trigger bodies that parse as
// Apex but that the interpreter cannot execute.
func bodiesNotRun(diagnostics []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	for _, diag := range diagnostics {
		if diag.Code == sema.RuntimeLoweringCode {
			out = append(out, diag)
		}
	}
	return out
}
