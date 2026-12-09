package storage

import "testing"

func TestPermissionAssignmentApexFieldsAtExpirationBoundary(t *testing.T) {
	// NATIVE expired internal/apextest/testdata/conformance/g2p_application_menu/org.tsv:25 saved-test-deploy 51.0
	// NATIVE inactive internal/apextest/testdata/conformance/g2p_application_menu/org.tsv:46 saved-test 51.0
	// NATIVE expired internal/apextest/testdata/conformance/g2p_application_menu/org.tsv:68 saved-test 52.0
	// NATIVE inactive internal/apextest/testdata/conformance/g2p_application_menu/org.tsv:69 saved-test 52.0
	for _, field := range []string{"ExpirationDate", "IsActive"} {
		for _, tc := range []struct {
			api     string
			present bool
		}{{"51.0", false}, {"52.0", true}} {
			present, known := StandardFeatureFieldVersion("PermissionSetAssignment", field, tc.api)
			if !known || present != tc.present {
				t.Errorf("%s at API %s: present=%v known=%v, want present=%v", field, tc.api, present, known, tc.present)
			}
		}
	}
	if !StandardFieldDynamicPutReadOnly("PermissionSetAssignment", "IsActive") {
		t.Error("dynamic put must reject an explicit IsActive value")
	}
}
