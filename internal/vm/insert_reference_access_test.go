package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE guest_reference_insert/org.tsv:44-71,130-157 istest 50.0,62.0.
// Other external licenses and required lookups retain the 0.5.4 result.
func TestExternalLookupInsertScope(t *testing.T) {
	for _, tc := range []struct {
		userType string
		required bool
		denied   bool
	}{
		{"Standard", false, true},
		{"Standard", true, false},
		{"Guest", false, true},
		{"CspLitePortal", false, true},
		{"Guest", true, false},
		{"CspLitePortal", true, false},
		{"PowerCustomerSuccess", false, false},
		{"PowerPartner", false, false},
	} {
		m := junctionMatrixMachine(t, "62.0", "no_shares", "U1")
		user := m.currentUserID()
		m.Org.Objects["User"].Records[storage.ID(user)].Fields["UserType"] = storage.StringValue(tc.userType)
		// A deployed Site supplies a Guest profile. A local placeholder may have none.
		profileID := storage.ID(m.currentUserInfoField("ProfileId", ""))
		profiles := storage.NewObjectState(storage.ObjectDefinition{APIName: "Profile"})
		profiles.PutRecord(profileID, storage.Record{Object: "Profile", ID: profileID, Fields: map[string]storage.Value{"UserType": storage.StringValue(tc.userType)}})
		m.Org.Objects["Profile"] = profiles
		widgets := m.Org.Objects["Widget__c"]
		widgets.Definition.SharingModel = "ReadWrite"
		delete(widgets.Definition.Fields, "First__c")
		field := widgets.Definition.Fields["Second__c"]
		field.MasterDetail, field.Required = false, tc.required
		widgets.Definition.Fields["Second__c"] = field
		m.Org.Objects["Widget__c"] = widgets
		parent := m.Org.Objects["SecondParent__c"]
		parent.Definition.ExternalSharingModel = "Private"
		m.Org.Objects["SecondParent__c"] = parent
		var lookup storage.Value
		for _, widget := range widgets.Records {
			lookup, _ = widget.GetField("Second__c")
		}
		row := storage.Record{Object: "Widget__c", Fields: map[string]storage.Value{"Second__c": lookup}}
		if got := m.insertReferenceDenied(row, user, false); got != tc.denied {
			t.Errorf("%s required=%v denied=%v, want %v", tc.userType, tc.required, got, tc.denied)
		}
		if tc.userType == "Guest" && !tc.required {
			delete(m.testContext.CurrentUser.Fields, "ProfileId")
			if m.insertReferenceDenied(row, user, false) {
				t.Error("a local guest with no profile refused the lookup")
			}
		}
	}
}
