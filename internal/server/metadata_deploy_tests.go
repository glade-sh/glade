package server

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexcov"
	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
)

const testLevelSpecified = "RunSpecifiedTests"

type metadataDeployTestOptions struct {
	TestLevel string   `json:"testLevel"`
	RunTests  []string `json:"runTests"`
}

func (o metadataDeployTestOptions) enabled() bool {
	return o.TestLevel == testLevelSpecified || o.TestLevel == "RunLocalTests" || o.TestLevel == "RunAllTestsInOrg"
}

func metadataDeployTests(w http.ResponseWriter, body map[string]json.RawMessage) (metadataDeployTestOptions, bool) {
	var options metadataDeployTestOptions
	if raw, has := body["deployOptions"]; has {
		if err := json.Unmarshal(raw, &options); err != nil {
			// Keep the pre-existing handling of untyped option values.
			if message := metadataDeployTestRunUnsupported(body); message != "" {
				writeSalesforceError(w, errUnsupportedFeature, message)
				return options, false
			}
			return metadataDeployTestOptions{}, true
		}
	}
	switch {
	case !options.enabled() && options.TestLevel != "" && options.TestLevel != "NoTestRun" && options.TestLevel != "Default":
		// Both multipart captures return this parser diagnostic.
		writeJSON(w, http.StatusBadRequest, []salesforceError{{ErrorCode: "JSON_PARSER_ERROR", Message: "Value does not match expected type at [line:1, column:85]"}})
	case options.TestLevel == testLevelSpecified && len(options.RunTests) == 0:
		writeJSON(w, http.StatusForbidden, []salesforceError{{ErrorCode: "INVALID_OPERATION", Message: "runTests must not be empty when a testLevel of RunSpecifiedTests is used"}})
	case options.TestLevel != testLevelSpecified && len(options.RunTests) != 0:
		writeJSON(w, http.StatusForbidden, []salesforceError{{ErrorCode: "INVALID_OPERATION", Message: "runTests can only be used with a testLevel of RunSpecifiedTests"}})
	default:
		return options, true
	}
	return options, false
}

type metadataTestRun struct {
	completed, total, errors int
	successes, failures      []map[string]any
	coverage, warnings       []map[string]any
	totalTime                int64
}

func (run *metadataTestRun) failed() bool {
	return run != nil && (run.errors != 0 || len(run.warnings) != 0)
}

func (run *metadataTestRun) result() map[string]any {
	return map[string]any{
		"apexLogId": nil, "numTestsRun": run.total, "numFailures": run.errors, "totalTime": float64(run.totalTime),
		"successes": run.successes, "failures": run.failures,
		"codeCoverage": run.coverage, "codeCoverageWarnings": run.warnings,
		"flowCoverage": []any{}, "flowCoverageWarnings": []any{},
	}
}

func runDeployTests(ctx context.Context, index typesys.Index, source SourceMetadata, records []storage.SavedToolingRecord, components []metadataComponent, tests metadataDeployTestOptions) *metadataTestRun {
	run := &metadataTestRun{successes: []map[string]any{}, failures: []map[string]any{}, coverage: []map[string]any{}, warnings: []map[string]any{}}
	opts := apextest.Options{CodeCoverage: true, CoverageIncludeUncovered: true, DeployedResources: records}
	specified := tests.TestLevel == testLevelSpecified
	if specified {
		for _, name := range tests.RunTests {
			if name = strings.TrimSpace(name); name != "" {
				opts.SelectedClasses = append(opts.SelectedClasses, name)
			}
		}
		if len(opts.SelectedClasses) == 0 {
			// An empty selection runs all tests.
			opts.SelectedClasses = []string{"-"}
		}
	} else {
		opts.CoverageGate = testreport.CoverageGateRunLocalTests
	}
	report := apextest.RunContext(ctx, index, opts)
	logTestHints(report)
	var namespace any
	if source.Project.Namespace != "" {
		namespace = source.Project.Namespace
	}
	classID := func(name string) string {
		return string(source.componentBy[metadataComponentKey("ApexClass", name)].ID)
	}
	for _, suite := range report.Suites {
		for _, c := range suite.Cases {
			row := map[string]any{"id": classID(c.ClassName), "name": c.ClassName, "methodName": c.MethodName, "namespace": namespace, "seeAllData": nil, "testCategory": nil, "time": float64(c.DurationMS)}
			run.total++
			run.totalTime += c.DurationMS
			if c.Status == testreport.StatusPass {
				run.completed++
				run.successes = append(run.successes, row)
				continue
			}
			// A test Glade cannot run is never reported as passed.
			run.errors++
			message, stack := string(c.Status), ""
			if c.Problem != nil {
				message, stack = c.Problem.NativeResultMessage(), c.Problem.ApexStackTrace
				// Native rows lead an exception's message with its type.
				if strings.HasSuffix(c.Problem.Type, "Exception") {
					message = c.Problem.Type + ": " + message
				}
			}
			row["message"], row["stackTrace"], row["type"] = message, stack, "Class"
			run.failures = append(run.failures, row)
		}
	}
	if report.Coverage == nil {
		return run
	}
	deployed := make(map[string]bool, len(components))
	for _, c := range components {
		deployed[metadataComponentKey(c.Type, c.FullName)] = true
	}
	for _, c := range report.Coverage.Components {
		kind := "Class"
		if c.Type == apexcov.KindTrigger {
			kind = "Trigger"
		}
		key := metadataComponentKey("Apex"+kind, c.Name)
		id := source.componentBy[key].ID
		if specified {
			if !deployed[key] {
				continue
			}
			count := apexcov.Counts{Covered: c.TotalCovered, Total: c.TotalLines}
			if count.Total > 0 {
				if ok, message := apexcov.SpecifiedComponentGate(c.Type, count); !ok {
					run.warnings = append(run.warnings, map[string]any{"id": id, "name": c.Name, "namespace": namespace, "message": message})
				}
			}
			if c.Type == apexcov.KindClass && c.TotalCovered == 0 && !slices.ContainsFunc(opts.SelectedClasses, func(name string) bool { return strings.EqualFold(name, c.Name) }) {
				continue
			}
		}
		notCovered := make([]map[string]any, 0, len(c.UncoveredLines))
		for _, line := range c.UncoveredLines {
			notCovered = append(notCovered, map[string]any{"line": line, "column": 0, "numExecutions": 0, "time": -1.0})
		}
		run.coverage = append(run.coverage, map[string]any{"id": id, "name": c.Name, "namespace": namespace, "type": kind,
			"numLocations": c.TotalLines, "numLocationsNotCovered": len(c.UncoveredLines), "locationsNotCovered": notCovered})
	}
	if gate := report.Coverage.Gate; gate != nil && report.Coverage.Summary.OrgWideTotalLines > 0 {
		for _, warning := range gate.Warnings {
			row := map[string]any{"id": nil, "name": nil, "namespace": namespace, "message": warning}
			if name, message, ok := strings.Cut(warning, ": "); ok {
				row["id"] = source.componentBy[metadataComponentKey("ApexTrigger", name)].ID
				row["name"], row["message"] = name, message
			}
			run.warnings = append(run.warnings, row)
		}
	}
	return run
}
