package server

import (
	"context"
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// The request holds the server write lock. Build the entire replacement
// first. Only the single store save can publish it outside this process.
func (s *Server) prepareDeploy(ctx context.Context, components []metadataComponent, checkOnly bool, tests metadataDeployTestOptions) (metadataLocalJob, error) {
	job := metadataLocalJob{Kind: "deploy", Multipart: true, CheckOnly: checkOnly, Components: components, Failures: []metadataDeployFailure{}}
	next := s.Source
	next.Project = next.Project.WithInputs(nil)
	next.Components = slices.Clone(next.Components)
	next.ToolingOrg = next.ToolingOrg.CloneObjectsShallow(3)
	var saved []storage.SavedToolingRecord
	staged := map[string]metadataComponent{}
	// Old files stay live until we have installed the new index.
	defer func() {
		for path := range s.toolingSources {
			if !slices.Contains(s.Source.Project.ApexFiles, path) {
				_ = s.releaseToolingClass(path)
			}
		}
	}()
	for i := range components {
		c := &components[i]
		record := storage.SavedToolingRecord{Object: c.Type, Name: c.FullName, Body: []byte(c.Content), APIVersion: c.APIVersion, ContentType: c.ContentType, CacheControl: c.CacheControl}
		if c.Type == "StaticResource" {
			next.putDeployedResource(c)
			record.ID = c.ID
		} else {
			path, err := s.stageApex(c.Type, c.FullName, c.Content, c.APIVersion, c.Inactive)
			if err != nil {
				return job, err
			}
			next.putSavedApex(&record, path, c.Inactive)
			c.ID = record.ID
			staged[path] = *c
			record.Object = "Metadata." + c.Type
			if c.Inactive {
				record.Object = storage.SavedInactiveTrigger
			}
		}
		saved = append(saved, record)
	}
	next.indexComponents()
	org := withToolingRecords(*s.Org, saved)
	next.selectDeployComponents(&job)
	if len(job.Failures) != 0 {
		return job, nil
	}
	var index typesys.Index
	var machine *vm.VM
	if len(staged) > 0 || tests.enabled() {
		objects, err := schema.LoadProject(next.Project)
		if err != nil {
			return job, err
		}
		var artifacts typesys.BuildArtifacts
		index, artifacts = typesys.BuildWithArtifacts(next.Project, objects)
		if len(staged) > 0 {
			analysis := sema.AnalyzeWithOptions(index, sema.AnalyzeOptions{Diagnostics: true, SuppressPerformanceDiagnostics: true, BuildArtifacts: &artifacts})
			job.Failures = deployCompileFailures(index, staged, append(slices.Clone(index.Diagnostics), analysis.Diagnostics...))
			if len(job.Failures) != 0 {
				job.Components = nil
				return job, nil
			}
			machine, index, err = apextest.NewProjectRuntimeWithSourceSnapshot(index)
			if err != nil {
				return job, err
			}
		}
		if tests.enabled() {
			job.Tests = runDeployTests(ctx, index, next, org.Metadata.ToolingRecords, components, tests)
		}
	}
	if err := ctx.Err(); err != nil {
		return job, err
	}
	if checkOnly || job.status() != "Succeeded" || len(saved) == 0 {
		return job, nil
	}
	if machine != nil {
		// Derive subscribers on the candidate. A failed save leaves the live rows alone.
		org = org.CloneObjectsShallow(1)
		if err := resource.ApplyProjectEventSubscribers(&org, index, nil); err != nil {
			return job, err
		}
	}
	if err := s.persistOrg(org); err != nil {
		return job, err
	}
	s.Org.Replace(org)
	s.Source = next
	if machine != nil {
		s.setProjectRuntime(index, machine, nil)
		s.resetLightningCacheLocked()
	}
	return job, nil
}

func deployCompileFailures(index typesys.Index, staged map[string]metadataComponent, diagnostics []diagnostic.Diagnostic) []metadataDeployFailure {
	failures := []metadataDeployFailure{}
	seen := map[string]bool{}
	add := func(path, message string, line, column int) {
		path = filepath.Clean(strings.TrimSuffix(path, "-meta.xml"))
		c, ok := staged[path]
		if !ok || seen[path] {
			return
		}
		seen[path] = true
		failures = append(failures, metadataDeployFailure{ComponentType: c.Type, FullName: c.FullName, FileName: c.FileName, Problem: message, ProblemType: "Error", LineNumber: line, ColumnNumber: column})
	}
	for _, d := range diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		message := d.NativeMessage
		if message == "" {
			message = d.Message
		}
		var line, column int
		if d.Range != nil {
			line, column = d.Range.Start.Line, d.Range.Start.Column
		}
		add(d.File, message, line, column)
	}
	for _, excluded := range apextest.DeployCompileExclusions(index, diagnostics) {
		if excluded.DependsOn != "" {
			add(excluded.File, excluded.Message, excluded.Line, excluded.Column)
		}
	}
	return failures
}
