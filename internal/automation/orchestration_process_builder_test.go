package automation

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const backgroundFixtureFlows = "../apextest/testdata/conformance/nulls_order_orchestration_workitem_parent/project/force-app/main/default/flows"

// Registering the orchestration for interviews must not give Process Builder
// a source for a flow action that targets it (merge-base diagnostic).
func TestProcessBuilderKeepsOrchestrationTargetWithoutSource(t *testing.T) {
	parent, _, err := loadFlow(filepath.Join(backgroundFixtureFlows, "SyntheticOrchestration.flow-meta.xml"))
	if err != nil || len(parent.Rules) != 1 || parent.Rules[0].ProcessType != "Orchestrator" {
		t.Fatalf("load orchestration: %v", err)
	}
	process := Flow{ObjectName: "Account", Rules: []storage.FlowRule{{Steps: []storage.FlowStep{{
		Kind: "action", Action: storage.FlowAction{ActionType: "flow", ActionName: "SyntheticOrchestration"},
	}}}}}
	flows := map[string]storage.FlowRule{"syntheticorchestration": parent.Rules[0]}
	const want = `flow action "SyntheticOrchestration" without its flow's source`
	if got := processBuilderUncoveredFlowAction(process, flows); got != want {
		t.Fatalf("diagnostic %q, want %q", got, want)
	}
}
