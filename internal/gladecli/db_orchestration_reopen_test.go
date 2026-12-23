package gladecli

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Review item (db_command.go reopen): registering a startable orchestration
// must not make a database depend on its project. An Orchestrator
// declaration without that registration keeps the merge-base answer.
func TestLegacyFileBackedFlowIgnoresStartableOrchestration(t *testing.T) {
	orchestration := storage.FlowRule{Name: "SyntheticOrchestration", ProcessType: "Orchestrator",
		File: "flows/SyntheticOrchestration.flow-meta.xml", ProjectSourceOwned: true,
		Steps: []storage.FlowStep{{Kind: "backgroundOrchestration", Target: "Stage"}}}
	var registered storage.OrgState
	registered.Metadata.Flows = []storage.FlowRule{orchestration}
	if legacyOrgHasFileBackedFlow(registered, false) || legacyOrgHasFileBackedFlow(registered, true) {
		t.Fatal("startable orchestration registration made the database depend on the project")
	}
	declaration := orchestration
	declaration.Steps = nil
	var declared storage.OrgState
	declared.Metadata.FlowDeclarations = []storage.FlowRule{declaration}
	if !legacyOrgHasFileBackedFlow(declared, false) {
		t.Fatal("an Orchestrator declaration no longer counts as a file-backed flow")
	}
}
