package vm

import "testing"

func TestApprovalNamedTargetObjectBoundary(t *testing.T) {
	org := testDataOrg()
	testSeedApprovalMetadata(t, &org)
	machine := New(nil)
	machine.SetOrg(&org)
	request := Object("Approval.ProcessSubmitRequest")
	request.Fields["ProcessDefinitionNameOrId"] = String("Account_Local_Approval")
	_, found, err := machine.approvalProcessDefinitionForRequest(request, "Contact")
	if err != nil || found {
		t.Fatalf("foreign-object lookup found = %t, error = %v", found, err)
	}
}
