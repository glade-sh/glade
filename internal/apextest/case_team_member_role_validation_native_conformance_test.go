package apextest

import "testing"

func TestCaseTeamMemberRoleValidationNativeConformance(t *testing.T) {
	runStandardObjectValidationNativeConformance(t, "case-team-member-role-validation")
}
