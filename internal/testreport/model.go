package testreport

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/profile"
	"github.com/glade-sh/glade/internal/trace"
	"github.com/glade-sh/glade/internal/typesys"
)

type Status string

const (
	StatusPass         Status = "pass"
	StatusFail         Status = "fail"
	StatusSkipped      Status = "skipped"
	StatusCompileError Status = "compile_error"
	StatusRuntimeError Status = "runtime_error"
	StatusUnsupported  Status = "unsupported"
)

// Reason separates terminal causes without changing the legacy status enum.
type Reason string

const (
	ReasonTimeout             Reason = "timeout"
	ReasonCancelled           Reason = "cancelled"
	ReasonUnsupportedFeature  Reason = "unsupported-feature"
	ReasonAssertion           Reason = "assertion"
	ReasonRuntimeError        Reason = "runtime-error"
	ReasonDependencySignature Reason = "dependency-signature"
)

type Run struct {
	RuntimeRESTAPIVersion string                   `json:"runtimeRestApiVersion,omitempty"`
	ToolingAPIVersion     string                   `json:"toolingApiVersion,omitempty"`
	Name                  string                   `json:"name,omitempty"`
	DurationMS            int64                    `json:"durationMs,omitempty"`
	Dependencies          []typesys.DependencyInfo `json:"dependencies,omitempty"`
	Suites                []Suite                  `json:"suites"`
	// SetupResults holds the successful @TestSetup rows of an asynchronous
	// named run. Suites contains the selected test methods.
	SetupResults []Case `json:"-"`
	// ExcludedClasses lists every class the dependency-scoped compile gate kept
	// from running: classes with compile errors and the classes that depend on
	// them. Their selected test methods also appear as compile_error cases.
	ExcludedClasses []CompileExclusion `json:"excludedClasses,omitempty"`
	// NotRun lists the files that Glade itself could not run, whole or in part.
	NotRun []NotRunSource `json:"notRun,omitempty"`
	// Coverage is set only when the run recorded code coverage.
	Coverage *Coverage `json:"coverage,omitempty"`
}

// CompileExclusion is one class excluded by the compile gate. Root names the
// class with its own compile error; for that class Root equals ClassName and
// DependsOn is empty. A dependent names the excluded class it references in
// DependsOn, and Message nests that class's message the way Salesforce does.
type CompileExclusion struct {
	ClassName string `json:"className"`
	File      string `json:"file,omitempty"`
	// Line and Column describe the reported location. A dependent class
	// typically inherits the location of the error it wraps. A trigger with
	// its own reference diagnostic uses the location in the trigger.
	Line      int    `json:"line,omitempty"`
	Column    int    `json:"column,omitempty"`
	Root      string `json:"root"`
	DependsOn string `json:"dependsOn,omitempty"`
	Message   string `json:"message"`
	// Problems lists every compile problem of a root class that has more than
	// one, in the order Salesforce lists them. Line, Column and Message repeat the
	// first, which is the problem a dependent message nests.
	Problems []CompileProblem `json:"problems,omitempty"`
}

// CompileProblem is one compile problem of an excluded root class.
type CompileProblem struct {
	Line    int    `json:"line,omitempty"`
	Column  int    `json:"column,omitempty"`
	Message string `json:"message"`
}

type Suite struct {
	Name       string `json:"name"`
	DurationMS int64  `json:"durationMs,omitempty"`
	Cases      []Case `json:"cases"`
}

type Case struct {
	Name       string `json:"name,omitempty"`
	ClassName  string `json:"className,omitempty"`
	MethodName string `json:"methodName,omitempty"`
	SourceFile string `json:"sourceFile,omitempty"`
	// SelectedSourceFile identifies the planned occurrence, not an executed body.
	SelectedSourceFile string          `json:"selectedSourceFile,omitempty"`
	Status             Status          `json:"status"`
	Reason             Reason          `json:"reason,omitempty"`
	DurationMS         int64           `json:"durationMs,omitempty"`
	Problem            *Problem        `json:"problem,omitempty"`
	Trace              []trace.Event   `json:"trace,omitempty"`
	Profile            *profile.Report `json:"profile,omitempty"`
	// Coverage is this test's per-class and per-trigger coverage, set only
	// when the run recorded code coverage.
	Coverage []TestCoverage `json:"coverage,omitempty"`
	// CoverageNotRun marks, in a coverage run, a case whose method never ran.
	// It travels on the test daemon wire so NativePerTestRows gives the case
	// no rows; the report writers clear it.
	CoverageNotRun bool `json:"coverageNotRun,omitempty"`
	// EntryNotRun marks a Fail row whose test body never ran because its
	// @TestSetup method threw. It is runner bookkeeping, not report output.
	EntryNotRun bool `json:"-"`
}

type Problem struct {
	Type           string       `json:"type,omitempty"`
	Message        string       `json:"message"`
	Detail         string       `json:"detail,omitempty"`
	Stack          []StackFrame `json:"stack,omitempty"`
	ApexStackTrace string       `json:"stackTrace,omitempty"`
	// Hint is Glade's own help, such as the missing permission. It is no part
	// of what Salesforce reports.
	Hint string `json:"hint,omitempty"`
}

// ResultMessage is the full test-result message shown in reports. It omits
// trailing spaces and preserves tabs. Message stores the raw exception text.
func (p *Problem) ResultMessage() string {
	if p == nil {
		return ""
	}
	return strings.TrimRight(p.Message, " ")
}

// NativeResultMessage projects the message as a native named test result.
// It omits trailing spaces and tabs. Apex exception results hold at most
// nativeResultLimit characters of "<type>: <message>", and the cut drops the
// spaces it leaves (grid approval-automation rows, API 50.0 through 68.0).
func (p *Problem) NativeResultMessage() string {
	if p == nil {
		return ""
	}
	message := strings.TrimRight(p.Message, " \t")
	// Apex exception class names end in Exception. Glade diagnostics use
	// problem types such as CompileError and are not cut.
	if !strings.HasSuffix(strings.ToLower(p.Type), "exception") {
		return message
	}
	limit := nativeResultLimit - utf8.RuneCountInString(p.Type) - len(": ")
	if limit < 0 {
		return message
	}
	for index := range message {
		if limit == 0 {
			return strings.TrimRight(message[:index], " ")
		}
		limit--
	}
	return message
}

const nativeResultLimit = 4000

type StackFrame struct {
	Symbol string `json:"symbol,omitempty"`
	File   string `json:"file,omitempty"`
	Line   int    `json:"line,omitempty"`
	Column int    `json:"column,omitempty"`
}

type Summary struct {
	Total         int   `json:"total"`
	Passed        int   `json:"passed"`
	Failed        int   `json:"failed"`
	Skipped       int   `json:"skipped"`
	CompileErrors int   `json:"compileErrors"`
	RuntimeErrors int   `json:"runtimeErrors"`
	Unsupported   int   `json:"unsupported"`
	Errors        int   `json:"errors"`
	DurationMS    int64 `json:"durationMs"`
	// ExcludedClasses counts Run.ExcludedClasses. An excluded class fails the
	// run even when it has no selected test method.
	ExcludedClasses int `json:"excludedClasses,omitempty"`
	// NotRun counts Run.NotRun. It does not fail the run.
	NotRun int `json:"notRun,omitempty"`
	// CoverageGateFailed reports a --coverage-gate rule the run's coverage
	// did not meet. It fails the run.
	CoverageGateFailed bool `json:"coverageGateFailed,omitempty"`
}

// OK reports whether every selected test passed, no class was excluded by a
// compile error, and no requested coverage gate failed.
func (s Summary) OK() bool {
	return s.Failed == 0 && s.Errors == 0 && s.ExcludedClasses == 0 && !s.CoverageGateFailed
}

func (r Run) Summary() Summary {
	var summary Summary
	if r.DurationMS > 0 {
		summary.DurationMS = r.DurationMS
	}
	for _, suite := range r.Suites {
		suiteSummary := suite.Summary()
		summary.Total += suiteSummary.Total
		summary.Passed += suiteSummary.Passed
		summary.Failed += suiteSummary.Failed
		summary.Skipped += suiteSummary.Skipped
		summary.CompileErrors += suiteSummary.CompileErrors
		summary.RuntimeErrors += suiteSummary.RuntimeErrors
		summary.Unsupported += suiteSummary.Unsupported
		summary.Errors += suiteSummary.Errors
		if r.DurationMS == 0 {
			summary.DurationMS += suiteSummary.DurationMS
		}
	}
	summary.ExcludedClasses = len(r.ExcludedClasses)
	summary.NotRun = len(r.NotRun)
	summary.CoverageGateFailed = r.Coverage != nil && r.Coverage.Gate != nil && !r.Coverage.Gate.Passed
	return summary
}

func (s Suite) Summary() Summary {
	var summary Summary
	if s.DurationMS > 0 {
		summary.DurationMS = s.DurationMS
	}
	for _, testCase := range s.Cases {
		summary.Total++
		switch normalizeStatus(testCase.Status) {
		case StatusPass:
			summary.Passed++
		case StatusFail:
			summary.Failed++
		case StatusSkipped:
			summary.Skipped++
		case StatusCompileError:
			summary.CompileErrors++
			summary.Errors++
		case StatusRuntimeError:
			summary.RuntimeErrors++
			summary.Errors++
		case StatusUnsupported:
			summary.Unsupported++
			summary.Errors++
		default:
			summary.RuntimeErrors++
			summary.Errors++
		}
		if s.DurationMS == 0 {
			summary.DurationMS += testCase.DurationMS
		}
	}
	return summary
}

func (r Run) MarshalJSON() ([]byte, error) {
	type jsonRun struct {
		RuntimeRESTAPIVersion string                   `json:"runtimeRestApiVersion,omitempty"`
		ToolingAPIVersion     string                   `json:"toolingApiVersion,omitempty"`
		Name                  string                   `json:"name,omitempty"`
		DurationMS            int64                    `json:"durationMs,omitempty"`
		Dependencies          []typesys.DependencyInfo `json:"dependencies,omitempty"`
		Summary               Summary                  `json:"summary"`
		Suites                []Suite                  `json:"suites"`
		ExcludedClasses       []CompileExclusion       `json:"excludedClasses,omitempty"`
		NotRun                []NotRunSource           `json:"notRun,omitempty"`
		Coverage              *Coverage                `json:"coverage,omitempty"`
	}
	suites := r.Suites
	if suites == nil {
		suites = []Suite{}
	}
	return json.Marshal(jsonRun{
		RuntimeRESTAPIVersion: r.RuntimeRESTAPIVersion,
		ToolingAPIVersion:     r.ToolingAPIVersion,
		Name:                  r.Name,
		DurationMS:            r.DurationMS,
		Dependencies:          r.Dependencies,
		Summary:               r.Summary(),
		Suites:                suites,
		ExcludedClasses:       r.ExcludedClasses,
		NotRun:                r.NotRun,
		Coverage:              r.Coverage,
	})
}

func (s Suite) MarshalJSON() ([]byte, error) {
	type jsonSuite struct {
		Name       string `json:"name"`
		DurationMS int64  `json:"durationMs,omitempty"`
		Cases      []Case `json:"cases"`
	}
	cases := s.Cases
	if cases == nil {
		cases = []Case{}
	}
	return json.Marshal(jsonSuite{
		Name:       s.Name,
		DurationMS: s.DurationMS,
		Cases:      cases,
	})
}

func (c Case) MarshalJSON() ([]byte, error) {
	type jsonCase struct {
		Name       string `json:"name,omitempty"`
		ClassName  string `json:"className,omitempty"`
		MethodName string `json:"methodName,omitempty"`
		SourceFile string `json:"sourceFile,omitempty"`
		// SelectedSourceFile identifies the planned occurrence, not an executed body.
		SelectedSourceFile string          `json:"selectedSourceFile,omitempty"`
		Status             Status          `json:"status"`
		Reason             Reason          `json:"reason,omitempty"`
		DurationMS         int64           `json:"durationMs,omitempty"`
		Problem            *Problem        `json:"problem,omitempty"`
		Trace              []trace.Event   `json:"trace,omitempty"`
		Profile            *profile.Report `json:"profile,omitempty"`
		Coverage           []TestCoverage  `json:"coverage,omitempty"`
		CoverageNotRun     bool            `json:"coverageNotRun,omitempty"`
	}
	problem := c.Problem
	if problem != nil {
		reported := *problem
		// Full JSON reports preserve trailing tabs and omit trailing spaces.
		reported.Message = strings.TrimRight(problem.Message, " ")
		problem = &reported
	}
	return json.Marshal(jsonCase{
		Name:               c.Name,
		ClassName:          c.ClassName,
		MethodName:         c.MethodName,
		SourceFile:         c.SourceFile,
		SelectedSourceFile: c.SelectedSourceFile,
		Status:             normalizeStatus(c.Status),
		Reason:             c.Reason,
		DurationMS:         c.DurationMS,
		Problem:            problem,
		Trace:              c.Trace,
		Profile:            c.Profile,
		Coverage:           c.Coverage,
		CoverageNotRun:     c.CoverageNotRun,
	})
}

func normalizeStatus(status Status) Status {
	if status == "" {
		return StatusPass
	}
	return status
}

func (c Case) displayName(fallbackSuite string) string {
	if c.Name != "" {
		return c.Name
	}
	if c.ClassName != "" && c.MethodName != "" {
		return c.ClassName + "." + c.MethodName
	}
	if c.MethodName != "" {
		return c.MethodName
	}
	if c.ClassName != "" {
		return c.ClassName
	}
	return fallbackSuite
}

func (c Case) junitClassName(fallbackSuite string) string {
	if c.ClassName != "" {
		return c.ClassName
	}
	return fallbackSuite
}

func (c Case) junitName(fallbackSuite string) string {
	if c.MethodName != "" {
		return c.MethodName
	}
	if c.Name != "" {
		return c.Name
	}
	if c.ClassName != "" {
		return c.ClassName
	}
	return fallbackSuite
}
