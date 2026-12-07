package apextest

import "testing"

func TestTaskAccountChildRelationshipSavedProbeNativeConformance(t *testing.T) {
	replayVMCoreNativeTests(t, "task_account_child_relationship", 4, "json-b571db2dae768de48f0abd8a")
}
