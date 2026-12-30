package vm

import (
	"testing"
	"unsafe"

	"github.com/glade-sh/glade/internal/storage"
)

// A test that expects a refusal and passes pays for one note: the check is
// repeated only for a failure that is reported.
func TestRefusedCheckIsRepeatedOnlyForAReport(t *testing.T) {
	org := storage.NewOrgState()
	machine := New(nil)
	machine.SetOrg(&org)
	refused := newExceptionError("QueryException", "Insufficient permissions")
	runs := 0
	check := func(*VM) error { runs++; return refused }
	for range 3 * maxRefusals {
		machine.noteThrown("query", refused, check, nil)
		machine.noteCaught(refused.(*apexThrowError).value)
	}
	if runs != 0 {
		t.Errorf("%d checks ran before a failure", runs)
	}
	if kept := len(machine.permissionTrail.refusals); kept != maxRefusals {
		t.Errorf("%d refusals are kept, want %d", kept, maxRefusals)
	}
	// No grant lifts this refusal, so there is no advice.
	if report := machine.PermissionHint(refused); runs == 0 || len(report.Groups) != 0 {
		t.Errorf("%d checks, report %+v", runs, report)
	}
	t.Logf("a note copies %d bytes", unsafe.Sizeof(VM{}))
}
