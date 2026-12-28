package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// portal_sharing_timing_c4 (API 62.0 and 67.0): inserting a User for a
// Contact with a Customer Community or Customer Community Login profile
// stores UserType CspLitePortal and IsPortalEnabled true at once; a Customer
// Community Plus profile stores PowerCustomerSuccess, gives the user a role
// with PortalType CustomerPortal and PortalRole PersonAccount, and writes an
// AccountShare on the Contact's Account (RowCause PortalImplicit, Read) for
// the user. Visibility is synchronous with the insert, in tests and outside.
func portalUserTypeCaptured(userType string) bool {
	return strings.EqualFold(userType, "CspLitePortal") || strings.EqualFold(userType, "PowerCustomerSuccess")
}

func (e *Engine) portalProfileUserType(record storage.Record) string {
	profileID := idFromStorageValue(record.Fields["ProfileId"])
	if e == nil || e.Org == nil || profileID == "" || idFromStorageValue(record.Fields["ContactId"]) == "" {
		return ""
	}
	_, profile, ok := storage.LookupRecordByID(e.Org.Objects["Profile"].Records, profileID)
	if !ok {
		return ""
	}
	return strings.TrimSpace(profile.Fields["UserType"].String)
}

func (e *Engine) applyUserPortalDefaults(objectName string, definition storage.ObjectDefinition, record *storage.Record) {
	if record == nil || !strings.EqualFold(objectName, "User") {
		return
	}
	userType := e.portalProfileUserType(*record)
	// A stored Partner type would suppress named UserRecordAccess rows.
	// Use the profile for its role and keep the existing user defaults.
	if !portalUserTypeCaptured(userType) {
		return
	}
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	if field, ok := storage.ResolveFieldName(definition, "", "UserType"); ok {
		record.Fields[field] = storage.StringValue(userType)
	}
	if field, ok := storage.ResolveFieldName(definition, "", "IsPortalEnabled"); ok {
		record.Fields[field] = storage.BooleanValue(true)
	}
}

// NATIVE portal_role_groups/org.tsv:2-9 and portal_role_links/org.tsv:2-9.
// Publish the role and its two sharing groups only after the user validates.
func (e *Engine) assignPortalRole(record *storage.Record) {
	if idFromStorageValue(record.Fields["UserRoleId"]) != "" {
		return
	}
	var portalType string
	switch strings.ToLower(e.portalProfileUserType(*record)) {
	case "powercustomersuccess":
		portalType = "CustomerPortal"
	case "powerpartner":
		portalType = "Partner"
	default:
		return
	}
	accountID := e.portalContactAccountID(*record)
	if accountID == "" {
		return
	}
	fields := map[string]storage.Value{
		"PortalRole": storage.StringValue("PersonAccount"),
		"PortalType": storage.StringValue(portalType),
	}
	if portalType == "CustomerPortal" {
		// Keep the local display name until the native naming rule is known.
		_, account, _ := storage.LookupRecordByID(e.Org.Objects["Account"].Records, accountID)
		fields["Name"] = storage.StringValue(strings.TrimSpace(account.Fields["Name"].String + " Customer User"))
	}
	roleID, ok := e.insertPortalSetupRecord("UserRole", fields)
	if !ok {
		return
	}
	deleteExplicitNull(record.ExplicitNulls, "UserRoleId")
	record.Fields["UserRoleId"] = storage.IDValue(roleID)
	for _, kind := range []string{"Role", "RoleAndSubordinates"} {
		e.insertPortalSetupRecord("Group", map[string]storage.Value{
			"Type":      storage.StringValue(kind),
			"RelatedId": storage.IDValue(roleID),
		})
	}
}

func (e *Engine) portalContactAccountID(record storage.Record) storage.ID {
	contactID := idFromStorageValue(record.Fields["ContactId"])
	_, contact, ok := storage.LookupRecordByID(e.Org.Objects["Contact"].Records, contactID)
	if !ok {
		return ""
	}
	return idFromStorageValue(contact.Fields["AccountId"])
}

func (e *Engine) afterInsertPortalUser(record storage.Record) {
	if !strings.EqualFold(e.portalProfileUserType(record), "PowerCustomerSuccess") {
		return
	}
	accountID := e.portalContactAccountID(record)
	if accountID == "" {
		return
	}
	e.insertPortalSetupRecord("AccountShare", map[string]storage.Value{
		"AccountId":          storage.IDValue(accountID),
		"UserOrGroupId":      storage.IDValue(record.ID),
		"RowCause":           storage.StringValue("PortalImplicit"),
		"AccountAccessLevel": storage.StringValue("Read"),
	})
}

// Reparenting removes the stored Plus-user share. Access to the new Account
// follows the user's current Contact without creating another share row.
func (e *Engine) removeReparentedPortalShares(before, after storage.Record) {
	oldAccount := idFromStorageValue(before.Fields["AccountId"])
	newAccount := idFromStorageValue(after.Fields["AccountId"])
	if oldAccount == "" || storage.IDsEqual(oldAccount, newAccount) {
		return
	}
	const object = "AccountShare"
	shares := e.Org.Objects[object]
	for id, share := range shares.Records {
		if share.System.IsDeleted || share.Fields["RowCause"].String != "PortalImplicit" ||
			!storage.IDsEqual(idFromStorageValue(share.Fields["AccountId"]), oldAccount) {
			continue
		}
		userID := idFromStorageValue(share.Fields["UserOrGroupId"])
		_, user, found := storage.LookupRecordByID(e.Org.Objects["User"].Records, userID)
		if !found || !storage.IDsEqual(idFromStorageValue(user.Fields["ContactId"]), after.ID) {
			continue
		}
		storage.EnsureMutableObjectRecords(e.Org, object)
		shares = e.Org.Objects[object]
		if e.IsolationJournal != nil {
			e.IsolationJournal.RecordUpdate(object, id, share)
		}
		shares.DeleteRecord(id)
		e.Org.Objects[object] = shares
	}
}

func (e *Engine) insertPortalSetupRecord(objectName string, fields map[string]storage.Value) (storage.ID, bool) {
	storage.EnsureStandardObject(e.Org, objectName)
	e.recordJournalSequence(objectName)
	id, err := e.IDs.NextUnoccupied(objectName, e.Org.Objects[objectName].Records)
	if err != nil {
		return "", false
	}
	storage.EnsureMutableObjectRecords(e.Org, objectName)
	state := e.Org.Objects[objectName]
	if state.Records == nil {
		state.SetRecords(make(map[storage.ID]storage.Record))
	}
	if e.IsolationJournal != nil {
		e.IsolationJournal.RecordInsert(objectName, id)
	}
	state.PutRecord(id, storage.Record{ID: id, Object: objectName, Fields: fields})
	e.Org.Objects[objectName] = state
	e.RecordCreations.Record(id)
	return id, true
}
