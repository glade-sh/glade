package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// The records that an external user reads and edits: a Customer Community,
// Customer Community Plus, Partner Community or guest user, on custom objects
// with an owner and on Account, Contact, Case and Opportunity.
//
// The external organization-wide default decides, whatever the internal model
// says, and it is Private where the object declares none. Above it stand
// ownership, shares, the Account of the user with its Contacts, and the grants
// of record_grants.go. A guest user gets the records he owns and nothing else.
// Where one of these grants is not followed, the earlier answer stands.
//
// NATIVE external-sharing internal/apextest/testdata/conformance/external_sharing/org.tsv istest 50.0,62.0,67.0,68.0

// externalReader holds what does not depend on the record at hand.
type externalReader struct {
	// covered is false for an internal user, and for a user type or an object
	// without native rows.
	covered  bool
	userType string
	model    recordLevel // of the external organization-wide default
	all      recordLevel // of object and administrative permissions
	account  storage.ID
	contact  storage.ID
	noOwner  bool // the owner has no share, see guestWithoutOwnerShare
	// shares are the shares to the user himself.
	shares map[storage.ID]recordLevel
	// viaAccount is what the shares of an Account give on its Cases or
	// Opportunities (CaseAccessLevel, OpportunityAccessLevel).
	viaAccount map[storage.ID]recordLevel
	// further is false when record_grants.go has nothing for this user but the
	// records of his queues.
	further bool
}

var notExternal = &externalReader{}

func (vm *VM) externalReaderOf(canonical, userID string) *externalReader {
	pass := vm.recordAccess
	if pass == nil {
		return vm.newExternalReader(canonical, userID)
	}
	key := recordGrantsKey{recordAccessActor{userID, vm.permAssignAll}, canonical}
	reader, found := pass.external[key]
	if !found {
		reader = vm.newExternalReader(canonical, userID)
		pass.external[key] = reader
	}
	return reader
}

func (vm *VM) newExternalReader(canonical, userID string) *externalReader {
	if userID == "" || !vm.externalDefaultObject(canonical) {
		return notExternal
	}
	model, external, known := vm.externalUserSharingModel(canonical)
	if !external || !known {
		return notExternal
	}
	reader := &externalReader{
		covered: true, userType: strings.ToLower(vm.currentUserInfoField("UserType", "")),
		account: storage.ID(vm.currentUserContactAccountID()), contact: storage.ID(strings.TrimSpace(vm.currentUserInfoField("ContactId", ""))),
		noOwner: vm.guestWithoutOwnerShare(canonical),
	}
	switch strings.ToLower(model) {
	case "private", "controlledbyparent":
	case "read":
		reader.model = recordRead
	case "readwrite", "readwritetransfer":
		reader.model = recordEdit
	default:
		return notExternal
	}
	if canonical == "Contact" {
		// The Account decides (externalContactLevel). No row has a Contact
		// that is public outside by a model of its own.
		if vm.Org.Objects[canonical].Definition.ExternalSharingModel != "" && reader.model != recordNone {
			return notExternal
		}
		reader.model = recordNone
	}
	if vm.currentUserBypassesRecordSharing() || vm.currentUserObjectRecordGrant(canonical, "PermissionsViewAllRecords") {
		reader.all = recordRead
	}
	if vm.currentUserWritesEveryRecord(canonical) {
		reader.all = recordEdit
	}
	if reader.userType == "guest" {
		return reader
	}
	grants := vm.recordGrantsOf(canonical, userID)
	reader.further = grants.unfollowed || len(grants.sets) != 0 || len(grants.shares) != 0 || len(grants.children) != 0 || len(grants.unfollowedAccounts) != 0 || len(grants.rules) != 0 || len(grants.teams) != 0 || grants.superior
	reader.shares = vm.directShares(canonical, userID)
	if canonical == "Case" || canonical == "Opportunity" {
		followed := true
		reader.viaAccount = make(map[storage.ID]recordLevel)
		accounts := vm.recordGrantsOf("Account", userID)
		vm.eachShare("Account", canonical+"AccessLevel", func(record, recipient storage.ID, level recordLevel) {
			reached := notMember
			if storage.IDsEqual(recipient, storage.ID(userID)) {
				reached = member
			} else if storedObjectPrefix(recipient) == "00G" {
				reached = vm.membership(accounts, recipient, userID, false)
			}
			if reached == member {
				reader.viaAccount[record] = max(reader.viaAccount[record], level)
			}
			followed = followed && reached != unknownMember
		})
		if !followed {
			return notExternal
		}
	}
	return reader
}

// externalDefaultObject reports the objects with native rows.
func (vm *VM) externalDefaultObject(canonical string) bool {
	switch canonical {
	case "Account", "Contact", "Case", "Opportunity":
		return true
	}
	if !hasSuffixFold(canonical, "__c") {
		return false
	}
	definition := vm.Org.Objects[canonical].Definition
	switch strings.ToLower(strings.TrimSpace(definition.SharingModel)) {
	case "readwrite", "read", "private":
		return !storage.IsCustomSettingDefinition(definition)
	}
	return false
}

// externalRecordAccess is the sharing half of the access of an external user
// to one record. ok is false where the earlier answer stands.
func (vm *VM) externalRecordAccess(objectName string, record storage.Record, userID string) (read, write, ok bool) {
	if vm == nil || vm.Org == nil || userID == "" {
		return false, false, false
	}
	canonical, found := vm.resolveObjectName(objectName)
	if !found {
		return false, false, false
	}
	level, ok := vm.externalLevel(vm.externalReaderOf(canonical, userID), canonical, record, userID)
	return ok && level >= recordRead, ok && level >= recordEdit, ok
}

func (vm *VM) externalLevel(reader *externalReader, canonical string, record storage.Record, userID string) (level recordLevel, ok bool) {
	// Salesforce always has an owner here.
	owner := record.System.OwnerID
	if !reader.covered || owner == "" {
		return recordNone, false
	}
	level = max(reader.all, reader.model)
	if level < recordEdit && storage.IDsEqual(owner, storage.ID(userID)) && !reader.noOwner {
		level = recordEdit
	}
	if level < recordEdit && reader.userType != "guest" {
		given, known := vm.externalObjectLevel(reader, canonical, record, userID)
		if !known {
			return recordNone, false
		}
		level = max(level, reader.shares[storedRecordIDKey(record.ID)], given)
	}
	if level < recordEdit && (reader.further || reader.userType == "guest" || storedObjectPrefix(owner) == "00G") {
		further, known := vm.furtherGrant(canonical, vm.storedRecord(canonical, record), userID)
		if level = max(level, further); level < recordEdit && !known {
			return recordNone, false
		}
	}
	return level, true
}

// externalQueryFilter decides the rows of a query with sharing by an external
// user. It is nil for other users, objects and sharing modes. byOwner decides
// most rows of a private custom object, where only the owner and the shares of
// the record count unless record_grants.go has more for this user.
func (vm *VM) externalQueryFilter(query soql.Query) (visible func(storage.Record) bool, byOwner func(owner, id storage.ID) (visible, known bool)) {
	canonical, ok := vm.resolveObjectName(query.Object)
	if !ok || !vm.externalReaderOf(canonical, vm.currentUserID()).covered {
		return nil, nil
	}
	userID := vm.soqlSharingUserID(query)
	if userID == "" {
		return nil, nil
	}
	reader := vm.externalReaderOf(canonical, userID)
	visible = func(record storage.Record) bool { return vm.externalReads(reader, canonical, record, userID) }
	if !hasSuffixFold(canonical, "__c") || max(reader.model, reader.all) != recordNone || reader.further || reader.userType == "guest" {
		return visible, nil
	}
	self := storedRecordIDKey(storage.ID(userID))
	return visible, func(owner, id storage.ID) (bool, bool) {
		if len(owner) < 15 || owner[:3] != "005" {
			return false, false
		}
		return owner[:15] == self || len(reader.shares) != 0 && reader.shares[storedRecordIDKey(id)] >= recordRead, true
	}
}

// externalReads reports whether an external user finds a record of an object
// that his reader covers.
func (vm *VM) externalReads(reader *externalReader, canonical string, record storage.Record, userID string) bool {
	if level, known := vm.externalLevel(reader, canonical, record, userID); known {
		return level >= recordRead && !vm.externalQueryHides(canonical, record, userID)
	}
	// A grant that is not followed: the internal model as before.
	return reader.all >= recordRead || vm.declaredModelHasPublicRead(canonical, vm.Org.Objects[canonical].Definition) || vm.earlierRecordVisible(canonical, record, userID)
}

// externalObjectLevel is what an object gives an external user by itself. known is
// false when the access to the Account of a Contact is not known, and for some
// Cases of the user's Contact.
func (vm *VM) externalObjectLevel(reader *externalReader, canonical string, record storage.Record, userID string) (level recordLevel, known bool) {
	switch canonical {
	case "Account":
		if reader.account != "" && storage.IDsEqual(record.ID, reader.account) {
			return recordRead, true
		}
	case "Contact":
		return vm.externalContactLevel(reader, record, userID)
	case "Case":
		// Customer Community Plus and Partner users work on the Cases of their
		// own Contact, which Salesforce also fills in on a Case that such a
		// user inserts (Glade leaves it empty). A Case that somebody else
		// inserted opens only when the user existed before it, which is not
		// recorded: the earlier answer stands. Customer Community users need a
		// sharing set in both cases.
		stored := vm.storedRecord(canonical, record)
		value, _ := stored.GetField("ContactId")
		contact := storage.ID(storageValueIDText(value))
		created := storage.IDsEqual(stored.System.CreatedByID, storage.ID(userID))
		if reader.userType != "cspliteportal" && reader.contact != "" && (contact == "" && created || contact != "" && storage.IDsEqual(contact, reader.contact)) {
			return recordEdit, created
		}
		level = reader.accountLevel(vm.storedRecord(canonical, record))
		if vm.currentUserHasCriteriaRuleRead(canonical, record, userID) {
			level = max(level, recordRead)
		}
		return level, true
	case "Opportunity":
		return reader.accountLevel(vm.storedRecord(canonical, record)), true
	}
	return recordNone, true
}

func (reader *externalReader) accountLevel(record storage.Record) recordLevel {
	if len(reader.viaAccount) == 0 {
		return recordNone
	}
	account, _ := record.GetField("AccountId")
	return reader.viaAccount[storedRecordIDKey(storage.ID(storageValueIDText(account)))]
}

// externalContactLevel is what the Account of a Contact gives. The owner of the
// Account has the Contact as his own. An Account that is shared with a Customer
// Community Plus user does not open its Contacts for him.
func (vm *VM) externalContactLevel(reader *externalReader, record storage.Record, userID string) (level recordLevel, known bool) {
	account, found := vm.contactAccount(record)
	if !found {
		return recordNone, true
	}
	if storage.IDsEqual(account.System.OwnerID, storage.ID(userID)) {
		return recordEdit, true
	}
	if reader.userType == "powercustomersuccess" && !storage.IDsEqual(account.ID, reader.account) {
		accounts := vm.externalReaderOf("Account", userID)
		return accounts.model, accounts.covered
	}
	read, write, known := vm.externalRecordAccess("Account", account, userID)
	switch {
	case write:
		level = recordEdit
	case read:
		level = recordRead
	}
	return level, known
}

// contactAccount is the live Account of a Contact.
func (vm *VM) contactAccount(record storage.Record) (storage.Record, bool) {
	value, _ := vm.storedRecord("Contact", record).GetField("AccountId")
	id := storage.ID(storageValueIDText(value))
	if id == "" {
		return storage.Record{}, false
	}
	_, account, found := storage.LookupRecordByID(vm.Org.Objects["Account"].Records, id)
	return account, found && !account.System.IsDeleted
}

// externalQueryHides reports a record that no query with sharing returns
// although UserRecordAccess has it: a query of a Customer Community Plus user
// finds the Contacts of his own Account and those he owns, and no others.
func (vm *VM) externalQueryHides(canonical string, record storage.Record, userID string) bool {
	if canonical != "Contact" {
		return false
	}
	reader := vm.externalReaderOf(canonical, userID)
	if !reader.covered || reader.userType != "powercustomersuccess" || reader.all != recordNone || storage.IDsEqual(record.System.OwnerID, storage.ID(userID)) {
		return false
	}
	account, found := vm.contactAccount(record)
	return found && !storage.IDsEqual(account.ID, reader.account)
}

// storedRecord is the whole record of one that a query may have projected.
func (vm *VM) storedRecord(canonical string, record storage.Record) storage.Record {
	if stored, found := vm.findOrgRecord(canonical, record.ID); found {
		return stored
	}
	return record
}

// ownsExternally reports the owner of a record, which a member of its queue and
// the owner of a Contact's Account are as well.
func (vm *VM) ownsExternally(canonical string, record storage.Record, userID string) bool {
	if storage.IDsEqual(record.System.OwnerID, storage.ID(userID)) {
		return true
	}
	if canonical == "Contact" {
		if account, found := vm.contactAccount(record); found && storage.IDsEqual(account.System.OwnerID, storage.ID(userID)) {
			return true
		}
	}
	return storedObjectPrefix(record.System.OwnerID) == "00G" &&
		vm.membership(vm.recordGrantsOf(canonical, userID), record.System.OwnerID, userID, true) == member
}

// externalStandardUpdate reports an update by an external user, after the object
// and field permissions, that Salesforce refuses with the text for the row:
// at every version with sharing, and from 62.0 also in user mode
// (external_sharing/org.tsv). Up to 57.0 user mode throws a SecurityException
// (g2p_case_update/org.tsv communityPlus).
func (vm *VM) externalStandardUpdate(op, objectName string) bool {
	if op != "update" || !vm.explicitRunAsDMLContext() || vm.currentUserID() == "" {
		return false
	}
	switch canonical, _ := vm.resolveObjectName(objectName); canonical {
	case "Account", "Contact", "Case", "Opportunity":
		return vm.externalReaderOf(canonical, vm.currentUserID()).covered && vm.currentUserObjectPermission(canonical, "isUpdateable")
	}
	return false
}
