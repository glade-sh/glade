package dml

import "errors"

// FlowActionInputError marks a rejected numeric input without choosing the
// caller-specific interview exception, DML row failure, or action result.
type FlowActionInputError struct{ Cause error }

func (e *FlowActionInputError) Error() string { return e.Cause.Error() }
func (e *FlowActionInputError) Unwrap() error { return e.Cause }

func flowActionFailure(name string, err error) error {
	return flowActionFailureWithDetail(name, err, "")
}

// flowActionFailureWithDetail keeps the $Flow.FaultMessage text of an Apex
// action that threw (empty when the failure did not come from Apex).
func flowActionFailureWithDetail(name string, err error, detail string) error {
	failure := flowActionFailureError(name, err)
	if detail == "" {
		return failure
	}
	return &flowElementFault{err: failure, message: detail}
}

func flowActionFailureError(name string, err error) error {
	var input *FlowActionInputError
	if errors.As(err, &input) {
		return &FlowActionInputError{Cause: dmlErrorf("CANNOT_EXECUTE_FLOW_TRIGGER", nil, "dml: flow action %s failed: %v", name, err)}
	}
	return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow action %s failed: %v", name, err)
}

// FlowActionInputFailureResult exposes only numeric input rejections. Other
// automation and unsupported-engine failures retain their existing boundary.
func FlowActionInputFailureResult(err error) (Result, bool) {
	var input *FlowActionInputError
	if !errors.As(err, &input) {
		return Result{}, false
	}
	return failedResult("", err.Error(), "CANNOT_EXECUTE_FLOW_TRIGGER", nil), true
}

// interviewStartApexFault is implemented by an Apex action failure that
// Flow.Interview.start reports as System.FlowException.
type interviewStartApexFault interface{ InterviewStartApexFault() bool }

// flowInterviewApexFault keeps the ordinary action failure and adds the
// FlowException text that Flow.Interview.start raises for it.
type flowInterviewApexFault struct {
	err    error
	detail string
}

func (f *flowInterviewApexFault) Error() string { return f.err.Error() }
func (f *flowInterviewApexFault) Unwrap() error { return f.err }

// FlowInterviewApexFaultDetail returns the System.FlowException message for
// an Apex action failure marked by InterviewStartApexFault.
func FlowInterviewApexFaultDetail(err error) (string, bool) {
	var fault *flowInterviewApexFault
	if !errors.As(err, &fault) {
		return "", false
	}
	// The captured interview comparisons fail against the bare action
	// detail. Use the existing unhandled action format at this boundary.
	// NATIVE letterhead-action-comparison internal/apextest/testdata/conformance/letterhead_copy_interviews/org.tsv:2-9 istest 68.0
	return unhandledFlowActionText(fault.detail), true
}
