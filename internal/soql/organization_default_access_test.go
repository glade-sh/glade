package soql

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestOrganizationSharingDefaultsPreserveStoredNull(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Organization")
	org.Objects["Account"] = storage.ObjectState{Definition: storage.ObjectDefinition{SharingModel: "Private"}}
	org.Objects["Case"] = storage.ObjectState{Definition: storage.ObjectDefinition{SharingModel: "ReadWriteTransfer"}}
	org.Objects["Lead"] = storage.ObjectState{Definition: storage.ObjectDefinition{SharingModel: "ReadWriteTransfer"}}
	for _, tc := range []struct{ field, derived string }{
		{"DefaultAccountAccess", "None"},
		{"DefaultCaseAccess", "ReadEditTransfer"},
		{"DefaultLeadAccess", "ReadEditTransfer"},
		{"DefaultContactAccess", "ControlledByParent"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			const nullID storage.ID = "00D000000000001"
			const missingID storage.ID = "00D000000000002"
			organization := org.Objects["Organization"]
			organization.SetRecords(map[storage.ID]storage.Record{
				nullID:    {ID: nullID, Object: "Organization", Fields: map[string]storage.Value{tc.field: storage.NullValue()}},
				missingID: {ID: missingID, Object: "Organization"},
			})
			org.Objects["Organization"] = organization
			query := "SELECT " + tc.field + " FROM Organization"
			for _, check := range []struct {
				filter string
				id     storage.ID
				value  storage.Value
			}{
				{" WHERE Id = '" + string(nullID) + "'", nullID, storage.NullValue()},
				{" WHERE " + tc.field + " = null", nullID, storage.NullValue()},
				{" WHERE " + tc.field + " = '" + tc.derived + "'", missingID, storage.StringValue(tc.derived)},
			} {
				result, err := ParseAndExecute(org, query+check.filter)
				if err != nil || len(result.Records) != 1 || result.Records[0].ID != check.id {
					t.Errorf("%s: rows = %v, err = %v", query+check.filter, result.Records, err)
					continue
				}
				if value, ok := result.Records[0].GetField(tc.field); !ok || value.Kind != check.value.Kind || value.String != check.value.String {
					t.Errorf("%s: projected value = %v, want %v", query+check.filter, value, check.value)
				}
			}
		})
	}
}

func TestOrganizationSharingDefaultsInPlannedScans(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Organization")
	org.Objects["Account"] = storage.ObjectState{Definition: storage.ObjectDefinition{SharingModel: "Private"}}
	const rowCount = 16
	records := make(map[storage.ID]storage.Record, rowCount)
	for i := range rowCount {
		id := storage.ID(fmt.Sprintf("00D%012d", i+1))
		records[id] = storage.Record{ID: id, Object: "Organization"}
	}
	organization := org.Objects["Organization"]
	organization.SetRecords(records)
	org.Objects["Organization"] = organization

	for _, tc := range []struct{ field, derived string }{
		{"DefaultAccountAccess", "None"},
		{"DefaultContactAccess", "ControlledByParent"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			query := "SELECT " + tc.field + " FROM Organization"
			for _, check := range []struct {
				filter string
				count  int
			}{
				{"", rowCount},
				{" WHERE " + tc.field + " = '" + tc.derived + "'", rowCount},
				{" WHERE " + tc.field + " = null", 0},
			} {
				result, err := ParseAndExecute(org, query+check.filter)
				if err != nil || len(result.Records) != check.count {
					t.Errorf("%s: got %d rows, err = %v, want %d rows", query+check.filter, len(result.Records), err, check.count)
					continue
				}
				for _, row := range result.Records {
					if value, ok := row.GetField(tc.field); !ok || value.Kind != storage.ValueString || value.String != tc.derived {
						t.Errorf("%s: row %s projected %v, want %q", query+check.filter, row.ID, value, tc.derived)
					}
				}
			}
		})
	}
}
