package apextest

import (
	"testing"
)

// NATIVE psa-lookup internal/apextest/testdata/conformance/historical_lookup_debug/permission-set-assignment/org.tsv:2-7 istest 50.0-68.0
func TestSavedPermissionSetAssignmentLookupNative(t *testing.T) {
	testHistoricalLookupTraces(t, "permission-set-assignment/org.tsv", []string{
		"PermissionSetAssignment_PermissionSetGroupId",
		"PermissionSetAssignment_PermissionSetId",
	})
}
