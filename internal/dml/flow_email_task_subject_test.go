package dml

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestFlowEmailTaskSubjectWidth(t *testing.T) {
	prefix := strings.Repeat("x", 244)
	const pair = "😀"
	for _, tc := range []struct{ subject, want string }{
		{prefix + pair + "yy", "Email: " + prefix + pair + "yy"},
		{prefix + pair + "yyyyy", "Email: " + prefix + "\uFFFD..."},
	} {
		if got := flowEmailTaskSubject(tc.subject); got != tc.want {
			t.Errorf("Task.Subject = %q, want %q", got, tc.want)
		}
	}
}

func TestFlowEmailRelatedRecordFaultMessages(t *testing.T) {
	fault := (&Engine{}).flowEmailRelatedRecordFault()
	const generic = " An unhandled fault has occurred in this flow  An unhandled fault has occurred while processing the flow.  Please contact your system administrator for more information."
	if got, ok := FlowUnhandledDetail(fault); !ok || got != generic {
		t.Errorf("direct interview fault = %q, want %q", got, generic)
	}
	rule := storage.FlowRule{Name: "G3VTrigger62", TriggerType: "RecordAfterSave"}
	err := flowCoreRecordTriggerError(rule, fault)
	got, ok := FlowSavedRecordFailureResult(err)
	const trigger = "We can't save this record because the “G3VTrigger62” process failed. Give your Salesforce admin these details. SaveAsActivity is not allowed with whatId that is not supported as a task whatId.\n Error ID: 0-0 (0)"
	if !ok || got.StatusCode != "CANNOT_EXECUTE_FLOW_TRIGGER" || got.Error != trigger {
		t.Errorf("triggering save fault = %+v, want CANNOT_EXECUTE_FLOW_TRIGGER and %q", got, trigger)
	}
}
