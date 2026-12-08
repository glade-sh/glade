package storage

import "testing"

// Both saved inventory probes emit all 88 PermissionSet records in ID order.
// See permission_set_inventory/carrier-native.tsv for the live counts.
func TestPermissionSetLabelRelationshipByOwnership(t *testing.T) {
	org := NewOrgState()
	EnsureDeterministicPlatformData(&org)
	ApplyProfilePermissionSetNameLabels(&org)
	owned, standalone, matching := 0, 0, 0
	for _, record := range org.Objects["PermissionSet"].Records {
		matches := record.Fields["Name"].String == "X"+record.Fields["Label"].String
		if record.Fields["IsOwnedByProfile"].Boolean {
			owned++
			if matches {
				matching++
			}
		} else {
			standalone++
			if matches {
				t.Fatal("standalone permission set unexpectedly has the profile label relationship")
			}
		}
	}
	if owned != 38 || standalone != 50 || matching != owned {
		t.Fatalf("%d of %d profile labels match, %d standalone sets", matching, owned, standalone)
	}
}
