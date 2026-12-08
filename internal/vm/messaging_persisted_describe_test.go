package vm

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestMessagingDescribeRepairsPersistedOverlay(t *testing.T) {
	const api = "67.0"
	for _, tc := range []struct {
		object string
		fields []string
	}{
		{"MessagingChannel", []string{"MessageType", "DeveloperName", "MasterLabel", "MessagingPlatformKey"}},
		{"MessagingEndUser", []string{"MessageType", "MessagingPlatformKey", "Name"}},
		{"MessagingSession", []string{"Status"}},
	} {
		t.Run(tc.object, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			storage.EnsureStandardObject(&org, tc.object)
			state := org.Objects[tc.object]
			state.Definition = state.Definition.Clone()
			// The older stub overlay saved these fields without nillability.
			for _, name := range tc.fields {
				field := state.Definition.Fields[name]
				if field.Nillable == nil || *field.Nillable || field.Required {
					t.Fatalf("fresh %s.%s has unexpected nillability or DML requiredness", tc.object, name)
				}
				field.Nillable = nil
				state.Definition.Fields[name] = field
			}
			org.Objects[tc.object] = state
			data, err := json.Marshal(org)
			if err != nil {
				t.Fatal(err)
			}
			var restored storage.OrgState
			if err := json.Unmarshal(data, &restored); err != nil {
				t.Fatal(err)
			}

			machine := New(nil)
			machine.SetOrg(&restored)
			var source string
			for _, name := range tc.fields {
				source += fmt.Sprintf("System.assertEquals(false, %s.%s.getDescribe().isNillable(), '%s');\n", tc.object, name, name)
			}
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Error(err)
			}
			persisted := restored.Objects[tc.object].Definition
			if !storage.RefreshStandardObjectFieldOverlay(&persisted) {
				t.Fatal("stale persisted overlay did not refresh")
			}
			for _, name := range tc.fields {
				field := persisted.Fields[name]
				if field.Nillable == nil || *field.Nillable || field.Required {
					t.Errorf("repaired %s.%s has unexpected nillability or DML requiredness", tc.object, name)
				}
			}
			if storage.StandardObjectFieldsNeedWrite(persisted) {
				t.Error("completed overlay still requires a write")
			}
		})
	}
}
