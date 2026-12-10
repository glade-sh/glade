package server

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestStandardCascadeLookupTargetNativeConformance(t *testing.T) {
	org := storage.NewOrgState()
	for _, object := range []string{"Account", "Opportunity", "Case", "Asset"} {
		storage.EnsureStandardObject(&org, object)
	}
	server := New(&org)
	t.Cleanup(func() { server.Close() })
	replayValidationRequests(t, server, "testdata/conformance/standard_cascade_lookup_target")
}
