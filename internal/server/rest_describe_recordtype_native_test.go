package server_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestRESTEnterpriseRecordTypePicklistNativeConformance(t *testing.T) {
	for _, api := range []string{"62", "67"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionEnterprise})
			storage.EnsureStandardObject(&org, "RecordType")
			var native, actual restDescribeFields
			readNativeRESTDescribe(t, "P11", api, "RecordType", &native)
			readRESTDescribe(t, &org, api, "RecordType", &actual)
			var want, got []map[string]json.RawMessage
			if err := json.Unmarshal(native.field(t, "SobjectType")["picklistValues"], &want); err != nil || len(want) != 256 {
				t.Fatalf("expected 256 native RecordType choices, got %d: %v", len(want), err)
			}
			if err := json.Unmarshal(actual.field(t, "SobjectType")["picklistValues"], &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("RecordType choices differ from native: got %d, want %d", len(got), len(want))
			}
		})
	}
}
