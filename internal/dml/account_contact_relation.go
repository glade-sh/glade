package dml

import "github.com/glade-sh/glade/internal/storage"

const accountContactRelation = "AccountContactRelation"

type ContactRelationChange struct {
	Operation string
	Record    storage.Record
}

// The former direct relationship is processed before the new primary pair.
type ContactRelationChanges struct {
	Former  ContactRelationChange
	Primary ContactRelationChange
}

func newDirectContactRelation(contact storage.Record) storage.Record {
	return storage.Record{Object: accountContactRelation, Fields: map[string]storage.Value{
		"AccountId": contact.Fields["AccountId"],
		"ContactId": storage.IDValue(contact.ID),
		"IsActive":  storage.BooleanValue(true),
	}}
}

func (e *Engine) insertDirectContactRelation(contact storage.Record, stamp *string) error {
	relation := newDirectContactRelation(contact)
	if e.PendingContactRelations != nil {
		e.PendingContactRelations[storage.IDIdentityKey(contact.ID)] = ContactRelationChanges{
			Primary: ContactRelationChange{Operation: "insert", Record: relation},
		}
		return nil
	}
	_, err := e.insertOneWithInput(relation, stamp, insertInput{directContactRelation: true})
	return err
}

func (e *Engine) contactRelationChanges(before, after storage.Record) (ContactRelationChanges, error) {
	var changes ContactRelationChanges
	if after.Object != "Contact" || !e.Org.HasFeature("ContactsToMultipleAccounts") {
		return changes, nil
	}
	target := idFromStorageValue(after.Fields["AccountId"])
	if storage.IDsEqual(idFromStorageValue(before.Fields["AccountId"]), target) {
		return changes, nil
	}
	if target != "" {
		changes.Primary = ContactRelationChange{Operation: "insert", Record: newDirectContactRelation(after)}
	}
	for _, row := range e.Org.Objects[accountContactRelation].Records {
		if row.System.IsDeleted || !storage.IDsEqual(idFromStorageValue(row.Fields["ContactId"]), after.ID) {
			continue
		}
		direct := row.Fields["IsDirect"].Boolean
		switch {
		case target != "" && storage.IDsEqual(idFromStorageValue(row.Fields["AccountId"]), target):
			changes.Primary = ContactRelationChange{}
			if !direct {
				changes.Primary = changeContactRelationDirect(row.ID, true)
			}
		case target == "" && !direct:
			return ContactRelationChanges{}, dmlErrorf("CANNOT_REPARENT_RECORD", []string{"AccountId"},
				"Before you can make this contact private, you must remove its relationships to other accounts.")
		case target == "":
			changes.Former = ContactRelationChange{Operation: "delete", Record: storage.Record{Object: accountContactRelation, ID: row.ID}}
		case direct:
			changes.Former = changeContactRelationDirect(row.ID, false)
		}
	}
	return changes, nil
}

func changeContactRelationDirect(id storage.ID, direct bool) ContactRelationChange {
	return ContactRelationChange{Operation: "update", Record: storage.Record{
		ID: id, Object: accountContactRelation,
		Fields: map[string]storage.Value{"IsDirect": storage.BooleanValue(direct)},
	}}
}

func (e *Engine) applyContactRelationChanges(contactID storage.ID, changes ContactRelationChanges) error {
	if changes.Former.Operation == "" && changes.Primary.Operation == "" {
		return nil
	}
	if e.PendingContactRelations != nil {
		e.PendingContactRelations[storage.IDIdentityKey(contactID)] = changes
		return nil
	}
	for _, change := range []ContactRelationChange{changes.Former, changes.Primary} {
		var err error
		switch change.Operation {
		case "insert":
			_, err = e.insertOneWithInput(change.Record, nil, insertInput{directContactRelation: true})
		case "update":
			err = e.updateOneWithInput(change.Record, updateInput{generatedContactRelation: true})
		case "delete":
			err = e.deleteOneWithContext(change.Record, e.buildDeleteContext())
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) validateDirectAccountContactPair(record storage.Record) error {
	contactID := idFromStorageValue(record.Fields["ContactId"])
	accountID := idFromStorageValue(record.Fields["AccountId"])
	_, contact, found := storage.LookupRecordByID(e.Org.Objects["Contact"].Records, contactID)
	if !found || contact.System.IsDeleted || accountID == "" ||
		!storage.IDsEqual(idFromStorageValue(contact.Fields["AccountId"]), accountID) {
		return dmlErrorf("UNKNOWN_EXCEPTION", nil, "expected indirect AccountContactRelation")
	}
	return nil
}

func validateNewAccountContactPair(object storage.ObjectState, record storage.Record) error {
	account := idFromStorageValue(record.Fields["AccountId"])
	contact := idFromStorageValue(record.Fields["ContactId"])
	for _, stored := range object.Records {
		if !stored.System.IsDeleted && storage.IDsEqual(idFromStorageValue(stored.Fields["ContactId"]), contact) &&
			storage.IDsEqual(idFromStorageValue(stored.Fields["AccountId"]), account) {
			return dmlErrorf("DUPLICATE_VALUE", []string{"ContactId"}, "This contact already has a relationship with this account.")
		}
	}
	return nil
}
