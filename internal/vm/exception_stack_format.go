package vm

import "github.com/glade-sh/glade/internal/ir"

// stackLead names the non-Apex line native Salesforce reports at the top of
// an uncaught exception's stack text. A failure site records only where the
// failure came from; stackTraceText is the one place that turns that origin
// into text, so the debug log, the trigger wrap, and the named test report
// cannot drift apart.
type stackLead uint8

const (
	// Apex frames only.
	stackLeadNone stackLead = iota
	// Assert class methods other than areEqual and areNotEqual.
	// NATIVE apextest/testdata/trigger_assert_wrap/org.tsv:7-9 and
	// apextest/testdata/conformance/test_runner_stacks/org.tsv T060-T206 (APIs 62.0, 67.0).
	stackLeadAssertEntry
	// Test.startTest() and Test.stopTest() state errors.
	// NATIVE apextest/testdata/conformance/test_runner_stacks/org.tsv T014-T017 (APIs 62.0, 67.0).
	stackLeadTestState
	// Heap exhaustion in a named test, synchronous or drained by stopTest, or
	// in a synchronous anonymous block.
	// NATIVE apextest/testdata/conformance/source_boundary/heap/org.tsv isTest,
	// queueable, and anonymous rows.
	stackLeadHeapLimit
	// Unsampled allocation faults in a saved helper retain the saved caller.
	stackLeadHeapWithCallers
	// A put, putAll, or remove on a getPopulatedFieldsAsMap() result.
	// NATIVE apextest/testdata/conformance/source_boundary/observations/org.tsv
	// isTest mutation rows.
	stackLeadPopulatedFieldsMutation
)

// stackLeadRules is the captured shape for each origin: the lead line, whether
// the Apex frames follow it, and whether only a named test result shows it.
var stackLeadRules = [...]struct {
	line      string
	frames    bool
	namedOnly bool
}{
	stackLeadNone:                    {frames: true},
	stackLeadAssertEntry:             {line: "External entry point", frames: true},
	stackLeadTestState:               {line: "(System Code)", frames: true},
	stackLeadHeapLimit:               {line: "External entry point"},
	stackLeadHeapWithCallers:         {line: "External entry point", frames: true},
	stackLeadPopulatedFieldsMutation: {line: "External entry point", namedOnly: true},
}

// stackTraceText renders the stack text of an uncaught failure. named selects
// the named test result; otherwise the text is the debug-log and wrap form.
func (e *RuntimeError) stackTraceText(named bool) string {
	rule := stackLeadRules[e.stackLead]
	if rule.namedOnly && !named {
		rule = stackLeadRules[stackLeadNone]
	}
	if !rule.frames {
		return rule.line
	}
	var frames string
	if e.asyncJobFrames != nil {
		// A failure from a job drained by Test.stopTest() shows the job's
		// frames, or only the external entry when the job ran none.
		// NATIVE apextest/testdata/conformance/async-ordering/observations.txt
		// ao01, ao02, ao04 (APIs 62.0, 67.0).
		if *e.asyncJobFrames == 0 {
			if rule.line == "" {
				return "External entry point"
			}
			return rule.line
		}
		frames = apexStackTraceString(e.Stack[:*e.asyncJobFrames])
	} else {
		frames = e.apexFrameText()
	}
	if rule.line == "" {
		return frames
	}
	if frames == "" {
		return rule.line
	}
	return rule.line + "\n" + frames
}

// apexFrameText renders the Apex frames below any lead line.
func (e *RuntimeError) apexFrameText() string {
	if e.stackText != "" {
		return e.stackText
	}
	// A direct anonymous custom throw uses the anonymous block label in the
	// rendered stack. The structured frame still identifies the statement.
	if e.fromClassInstance && len(e.Stack) == 1 {
		frame := e.Stack[0]
		if frame.File == "" && frame.Symbol == string(ir.OpThrow) {
			frame.Symbol = "AnonymousBlock"
			return apexStackTraceString([]StackFrame{frame})
		}
	}
	return apexStackTraceString(e.Stack)
}

// ApexStackTraceString renders the failure's stack text for diagnostic output.
func (e *RuntimeError) ApexStackTraceString() string { return e.stackTraceText(false) }

// TestApexStackTraceString renders the stack text for a named test report.
func (e *RuntimeError) TestApexStackTraceString() string { return e.stackTraceText(true) }
