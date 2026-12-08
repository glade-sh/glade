package dml

import (
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestMessagingInsertValidationWithLowercaseDefinition(t *testing.T) {
	for _, tc := range []struct {
		object  string
		input   map[string]storage.Value
		status  string
		message string
		fields  []string
	}{
		{
			object: "MessagingChannel",
			input: map[string]storage.Value{
				"DeveloperName":        storage.StringValue("Synthetic"),
				"MasterLabel":          storage.StringValue("Synthetic"),
				"MessageType":          storage.StringValue("Text"),
				"MessagingPlatformKey": storage.StringValue("Synthetic"),
			},
			status:  "UNKNOWN_EXCEPTION",
			message: "MessagingDisabled",
			fields:  []string{"MessageType"},
		},
		{
			object:  "MessagingSession",
			input:   map[string]storage.Value{"Status": storage.StringValue("Waiting")},
			status:  "REQUIRED_FIELD_MISSING",
			message: "Required fields are missing: [MessagingChannelId, MessagingEndUserId]",
			fields:  []string{"MessagingChannelId", "MessagingEndUserId"},
		},
		{
			object:  "MessagingSession",
			status:  "REQUIRED_FIELD_MISSING",
			message: "Required fields are missing: [MessagingChannelId, MessagingEndUserId, Status]",
			fields:  []string{"MessagingChannelId", "MessagingEndUserId", "Status"},
		},
	} {
		t.Run(tc.object, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = "67.0"
			storage.EnsureStandardObject(&org, tc.object)
			state := org.Objects[tc.object]
			state.Definition.APIName = strings.ToLower(tc.object)
			org.Objects[tc.object] = state

			engine := NewEngine(&org)
			result := engine.Insert([]storage.Record{{Object: tc.object, Fields: tc.input}})[0]
			if result.Success || result.ID != "" || result.StatusCode != tc.status || result.Error != tc.message || !slices.Equal(result.Fields, tc.fields) {
				t.Fatalf("insert = %+v, want %s, %q, %v", result, tc.status, tc.message, tc.fields)
			}
			if len(org.Objects[tc.object].Records) != 0 {
				t.Fatal("failed insert saved a record")
			}
		})
	}
}
