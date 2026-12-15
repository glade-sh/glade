package dml

import (
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestB2BTechnicianInsertResolvesStoredProfileName(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{"B2BCommerce", "Communities", "NetworksEnabled", "CommerceEnabled"})
	for _, object := range []string{"Profile", "User", "ServiceResource"} {
		storage.EnsureStandardObject(&org, object)
	}
	const profileID, userID = "00e000000000099", "005000000000099"
	org.Objects["User"].Records[userID] = storage.Record{
		ID: userID, Object: "User",
		Fields: map[string]storage.Value{"ProfileId": storage.IDValue(profileID)},
	}
	for _, key := range []string{"Name", "name"} {
		t.Run(key, func(t *testing.T) {
			org.Objects["Profile"].Records[profileID] = storage.Record{
				ID: profileID, Object: "Profile",
				Fields: map[string]storage.Value{key: storage.StringValue("Minimum Access - Salesforce")},
			}
			engine := NewEngine(&org)
			result := engine.Insert([]storage.Record{{
				Object: "ServiceResource",
				Fields: map[string]storage.Value{
					"Name": storage.StringValue("Restricted technician"), "ResourceType": storage.StringValue("T"),
					"RelatedRecordId": storage.IDValue(userID),
				},
			}})[0]
			want := []Error{{
				StatusCode: "INVALID_FIELD", Fields: []string{"RelatedRecordId"},
				Message: "Looks like the selected user doesn't have permission to be a service resource. Your Salesforce admin can help with that.",
			}}
			if !reflect.DeepEqual(result.Errors, want) {
				t.Errorf("insert errors = %+v, want %+v", result.Errors, want)
			}
		})
	}
}
