package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Glade 0.5.4 checked the stored and the new masters of a junction update in
// user mode, so code saved before API 50 is still refused a hidden new master.
func TestAJunctionMoveToAHiddenMasterIsRefusedBeforeTheFloor(t *testing.T) {
	for _, api := range []string{"49.0", "62.0"} {
		machine := recordSharingControlMachine(t, "Private")
		machine.currentMethod = Method{APIVersion: "62.0", SavedAPIVersion: api}
		state := machine.Org.Objects["Widget__c"]
		state.Definition.SharingModel = "ControlledByParent"
		for field, parent := range map[string]string{"First__c": "FirstParent__c", "Second__c": "SecondParent__c"} {
			state.Definition.Fields[field] = storage.Field{APIName: field, Type: storage.FieldReference, ReferenceTo: []string{parent}, MasterDetail: true, WriteRequiresMasterRead: true}
		}
		record := state.Records["a00000000000001"]
		record.Fields["First__c"] = storage.IDValue("a11000000000001")
		record.Fields["Second__c"] = storage.IDValue("a12000000000001")
		state.Records[record.ID] = record
		machine.Org.Objects["Widget__c"] = state
		for parent, id := range map[string]storage.ID{"FirstParent__c": "a11000000000001", "SecondParent__c": "a12000000000001"} {
			share := parent[:len(parent)-3] + "__Share"
			machine.Org.Objects[share] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: share}, Records: map[storage.ID]storage.Record{"a13000000000001": {ID: "a13000000000001", Object: share, Fields: map[string]storage.Value{"ParentId": storage.IDValue(id), "UserOrGroupId": storage.IDValue("005000000000002"), "AccessLevel": storage.StringValue("Read")}}}}
			records := map[storage.ID]storage.Record{id: {ID: id, Object: parent, System: storage.SystemFields{OwnerID: "005000000000001"}}}
			if parent == "FirstParent__c" {
				records["a11000000000002"] = storage.Record{ID: "a11000000000002", Object: parent, System: storage.SystemFields{OwnerID: "005000000000001"}}
			}
			machine.Org.Objects[parent] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: parent, SharingModel: "Private"}, Records: records}
		}
		changes := storage.Record{Object: "Widget__c", ID: record.ID, Fields: map[string]storage.Value{"First__c": storage.IDValue("a11000000000002")}}
		if allowed, _ := machine.updateReferenceAccess(record, changes, machine.currentUserID()); allowed {
			t.Errorf("%s: a hidden new master is allowed", api)
		}
		changes.Fields["First__c"] = storage.IDValue("a11000000000001")
		if allowed, _ := machine.updateReferenceAccess(record, changes, machine.currentUserID()); !allowed {
			t.Errorf("%s: the stored master is refused", api)
		}
	}
}
