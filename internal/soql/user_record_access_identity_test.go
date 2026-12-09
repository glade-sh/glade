package soql

import (
	"bytes"
	"encoding/gob"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// PermMuteOther's recordAccess methods observe implicit Id at APIs 50–68.
// Distinct user grants on one target must also survive projection into Apex rows.
func TestUserRecordAccessProjectionUsesTargetIdentity(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "UserRecordAccess")
	object := org.Objects["UserRecordAccess"]
	target := storage.ID("a00000000000001")
	grants := map[storage.ID]bool{"005000000000001": true, "005000000000002": false}
	for user, canRead := range grants {
		key := storage.ID("access-" + string(user))
		object.PutRecord(key, storage.Record{
			ID: key, Object: "UserRecordAccess",
			Fields: map[string]storage.Value{
				"UserId":        storage.IDValue(user),
				"RecordId":      storage.IDValue(target),
				"HasReadAccess": storage.BooleanValue(canRead),
			},
		})
	}
	org.Objects["UserRecordAccess"] = object
	result, err := ParseAndExecute(org, "SELECT UserId, RecordId, HasReadAccess FROM UserRecordAccess WHERE RecordId = 'a00000000000001'")
	if err != nil {
		t.Fatal(err)
	}
	observed := make(map[storage.ID]bool)
	for _, row := range result.Records {
		if row.ID != target || row.Fields["RecordId"].ID != target {
			t.Fatalf("projected Id %q and RecordId %q, want %q", row.ID, row.Fields["RecordId"].ID, target)
		}
		user := row.Fields["UserId"].ID
		if want := storage.ID("access-" + string(user)); row.QuerySourceID() != want {
			t.Fatalf("backing key = %q, want %q", row.QuerySourceID(), want)
		}
		var buf bytes.Buffer
		if err := gob.NewEncoder(&buf).Encode(row); err != nil {
			t.Fatal(err)
		}
		var restored storage.Record
		if err := gob.NewDecoder(&buf).Decode(&restored); err != nil {
			t.Fatal(err)
		}
		if restored.QuerySourceID() != "" || restored.ID != target {
			t.Fatal("cached access row must retain only its projected identity")
		}
		observed[user] = row.Fields["HasReadAccess"].Boolean
	}
	if len(result.Records) != len(grants) || !reflect.DeepEqual(observed, grants) {
		t.Fatalf("got %d access rows with grants %v, want %v", len(result.Records), observed, grants)
	}
}

func TestUserRecordAccessIdOperandsBesideRecordIdFilter(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "UserRecordAccess")
	object := org.Objects["UserRecordAccess"]
	const key, target storage.ID = "0UR000000000001", "001000000000002"
	object.PutRecord(key, storage.Record{
		ID: key, Object: "UserRecordAccess",
		Fields: map[string]storage.Value{"UserId": storage.IDValue("005000000000001"), "RecordId": storage.IDValue(target)},
	})
	org.Objects["UserRecordAccess"] = object

	// Direct queries keep their storage-key operands, even when Id projects the target.
	for query, want := range map[string]int{
		"SELECT Id FROM UserRecordAccess WHERE Id = '001000000000002'":                     0,
		"SELECT Id FROM UserRecordAccess WHERE UserRecordAccess.Id IN ('001000000000002')": 0,
		"SELECT Id FROM UserRecordAccess ORDER BY Id":                                      1,
		"SELECT COUNT_DISTINCT(Id) targets FROM UserRecordAccess":                          1,
		"SELECT RecordId FROM UserRecordAccess":                                            1,
	} {
		result, err := ParseAndExecute(org, query)
		if err != nil || len(result.Records) != want {
			t.Errorf("%s: got %d rows and error %v, want %d rows", query, len(result.Records), err, want)
		}
	}

	const valid = " FROM UserRecordAccess WHERE RecordId = '001000000000002'"
	selected, err := ParseAndExecute(org, "SELECT Id, RecordId"+valid)
	if err != nil {
		t.Fatal(err)
	}
	if len(selected.Records) != 1 || selected.Records[0].ID != target || selected.Records[0].Fields["Id"].ID != target {
		t.Fatalf("SELECT Id returned %v, want the target %s", selected.Records, target)
	}
	for _, query := range []string{
		"SELECT RecordId" + valid + " AND Id != null",
		"SELECT RecordId" + valid + " AND UserRecordAccess.Id != null",
		"SELECT RecordId" + valid + " ORDER BY Id",
		"SELECT RecordId, Id" + valid + " GROUP BY RecordId, Id",
		"SELECT COUNT_DISTINCT(Id) targets" + valid,
		"SELECT COUNT()" + valid,
	} {
		if _, err := ParseAndExecute(org, query); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
}
