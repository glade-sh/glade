package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

func TestIndexedListAddSignatureNativeConformance(t *testing.T) {
	checkCapturedApexObservationsWithDiagnostic(t, "testdata/conformance/list_add_assignment/incompatible-value", func(d diagnostic.Diagnostic, want string) bool {
		return d.Severity == diagnostic.Error && d.Message == want
	})
}
