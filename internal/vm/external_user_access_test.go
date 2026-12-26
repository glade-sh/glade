package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// An external user sees the records of others only as the external default and
// the grants on the record say. Where one of these is not followed, the
// internal model decides as before. The rows are in
// TestExternalSharingMatchesNative of internal/apextest.
func TestExternalRecordVisibility(t *testing.T) {
	value := storage.StringValue
	rule := func(kind string, criteria bool) func(*VM) {
		return func(machine *VM) {
			machine.Org.Metadata.SharingRules = []storage.SharingRuleTarget{{Object: "SecondParent__c", Kind: kind, Criteria: criteria}}
		}
	}
	set := func(profile, field, userField string) func(*VM) {
		return func(machine *VM) {
			machine.Org.Metadata.SharingSets = []storage.SharingSetMapping{{Profiles: []string{profile}, Object: "SecondParent__c", ObjectField: field, UserField: userField, AccessLevel: "Read"}}
		}
	}
	nothing := func(*VM) {}
	tests := []struct {
		name, userType, internal, external string
		set                                func(*VM)
		read, write                        bool
	}{
		{"internal user", "Standard", "ReadWrite", "Private", nothing, true, true},
		{"undeclared", "PowerPartner", "ReadWrite", "", nothing, false, false},
		{"undeclared, read only inside", "CspLitePortal", "Read", "", nothing, false, false},
		{"private", "PowerCustomerSuccess", "ReadWrite", "Private", nothing, false, false},
		{"read", "PowerPartner", "ReadWrite", "Read", nothing, true, false},
		{"read/write", "PowerPartner", "ReadWrite", "ReadWrite", nothing, true, true},
		{"guest", "Guest", "ReadWrite", "ReadWrite", nothing, false, false},
		{"user type without rows", "CustomerSuccess", "ReadWrite", "", nothing, true, true},
		{"rule for partners", "PowerPartner", "ReadWrite", "", rule("allPartnerUsers", false), true, true},
		{"rule for internal users", "PowerPartner", "ReadWrite", "", rule("allInternalUsers", false), false, false},
		{"rule for customers, user without a role", "CspLitePortal", "ReadWrite", "", rule("allCustomerPortalUsers", false), false, false},
		{"set of another profile", "CspLitePortal", "ReadWrite", "", set("Other", "Id", "Contact.RelatedAccount"), false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			machine := junctionMatrixMachine(t, "62.0", "no_shares", "U1")
			state := machine.Org.Objects["SecondParent__c"]
			state.Definition.SharingModel, state.Definition.ExternalSharingModel = tc.internal, tc.external
			machine.Org.Objects["SecondParent__c"] = state
			user := junctionMatrixUsers["U1"]
			machine.Org.Objects["User"].Records[storage.ID(user)].Fields["UserType"] = value(tc.userType)
			tc.set(machine)
			record := state.Records["a12000000000001"]
			check := func(route string) {
				t.Helper()
				read := machine.userModeRecordVisible("SecondParent__c", record, user)
				write := machine.currentUserCanWriteRecord("SecondParent__c", record, user, "update")
				if read != tc.read || write != tc.write {
					t.Errorf("%s: read %v, write %v; want %v, %v", route, read, write, tc.read, tc.write)
				}
			}
			check("single")
			defer machine.beginRecordAccessPass()()
			check("pass")
			check("pass, again")
		})
	}
}
