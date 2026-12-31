package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// recordAccessPass keeps the answers that do not depend on the record at hand
// for one read-only pass over records: the access to a master, which its
// details share, the object-wide record grants of an actor, and the shares of a
// custom object by record and recipient. A query over many details of a few
// masters then decides each master once.
type recordAccessPass struct {
	// Group, GroupMember, User and UserRole can all change membership.
	// The pass ends before any write, even for unversioned tables.
	identities       map[string]map[storage.ID]storage.ID
	standardShares   map[string]map[storage.ID][]storage.ID
	publicGroups     map[string]storage.ID
	shareGroups      map[shareGroupKey]bool
	unrestricted     map[recordGrantsKey]bool
	groups           *groupMemberIndex
	groupMemberScans int
	ownerRules       map[string]bool
	masters          map[masterAccessKey]masterAccessAnswer
	hiddenParents    map[masterAccessKey]bool // Of lookups, see lookupParentHidden.
	grants           map[recordGrantKey]bool
	// A live custom share grants at least read access.
	shares map[string]map[customShareKey]customShareGrant
	// recordGrants holds the further grants of an actor on a master object.
	recordGrants map[recordGrantsKey]*recordGrants
	// external holds an external user as the reader of an object.
	external map[recordGrantsKey]*externalReader
	// shareRows holds the shares of a table whose writes are not counted.
	shareRows map[string]grantingShareRows
}

type shareGroupKey struct{ group, user storage.ID }

type recordGrantsKey struct {
	actor  recordAccessActor
	object string
}

// recordAccessActor names whose access an answer is. UserRecordAccess rows are
// computed for several users in one pass, and a direct query counts permission
// set assignments that another one does not yet count (permAssignAll).
type recordAccessActor struct {
	userID    string
	assignAll bool
}

type masterAccessKey struct {
	actor  recordAccessActor
	object string
	id     storage.ID
}

type masterAccessAnswer struct{ read, write, ok bool }

type recordGrantKey struct {
	actor             recordAccessActor
	profileID, object string
	fields            string
}

type customShareKey struct{ record, recipient storage.ID }
type customShareGrant struct{ read, edit, manual, manualEdit bool }

func (g *customShareGrant) include(share storage.Record, access string) {
	if strings.EqualFold(access, "Edit") {
		g.read, g.edit = true, true
		g.manualEdit = g.manualEdit || storage.IsManualShareOrDefault(share)
	} else if strings.EqualFold(access, "Read") {
		g.read = true
	} else {
		return
	}
	g.manual = g.manual || storage.IsManualShareOrDefault(share)
}

// beginRecordAccessPass starts a pass and returns the function that ends it.
// Callers hold it only across a statement that runs no Apex and writes no org
// state. A pass inside another one uses the outer one's answers.
func (vm *VM) beginRecordAccessPass() func() {
	if vm == nil || vm.recordAccess != nil {
		return func() {}
	}
	vm.recordAccess = &recordAccessPass{
		masters: make(map[masterAccessKey]masterAccessAnswer),
		grants:  make(map[recordGrantKey]bool),
		shares:  make(map[string]map[customShareKey]customShareGrant),

		recordGrants: make(map[recordGrantsKey]*recordGrants),
		external:     make(map[recordGrantsKey]*externalReader),
		shareRows:    make(map[string]grantingShareRows),
	}
	return func() { vm.recordAccess = nil }
}

// customShares indexes the live shares of a custom object's share table.
func (pass *recordAccessPass) customShares(shareName string, shares storage.ObjectState) map[customShareKey]customShareGrant {
	if index, ok := pass.shares[shareName]; ok {
		return index
	}
	index := make(map[customShareKey]customShareGrant, len(shares.Records))
	for _, share := range shares.Records {
		parent, recipient, access, ok := customShareRow(share)
		if !ok {
			continue
		}
		key := customShareKey{storedRecordIDKey(parent), storedRecordIDKey(recipient)}
		grant := index[key]
		grant.include(share, access)
		index[key] = grant
	}
	pass.shares[shareName] = index
	return index
}

// customShareRow reads a live row of a custom object's share table.
func customShareRow(share storage.Record) (parent, recipient storage.ID, access string, ok bool) {
	if share.System.IsDeleted {
		return "", "", "", false
	}
	parentValue, parentOK := share.GetField("ParentId")
	recipientValue, recipientOK := share.GetField("UserOrGroupId")
	level, levelOK := share.GetField("AccessLevel")
	return storage.ID(storageValueIDText(parentValue)), storage.ID(storageValueIDText(recipientValue)), level.String, parentOK && recipientOK && levelOK
}

// sharingRecord resolves alternate Id spellings at most once per table and pass.
func (vm *VM) sharingRecord(object string, id storage.ID) (storage.Record, bool) {
	if id == "" || vm == nil || vm.Org == nil {
		return storage.Record{}, false
	}
	state := vm.Org.Objects[object]
	records := state.Records
	if row, found := records[id]; found || len(records) == 0 {
		return row, found
	}
	pass := vm.recordAccess
	if pass == nil {
		_, row, found := storage.LookupRecordByID(records, id)
		return row, found
	}
	index := pass.identities[object]
	if index == nil {
		if pass.identities == nil {
			pass.identities = make(map[string]map[storage.ID]storage.ID)
		}
		index = make(map[storage.ID]storage.ID, len(records))
		for key, identity := range state.RecordIdentities() {
			index[identity] = key
		}
		pass.identities[object] = index
	}
	key, ok := index[storage.IDIdentityKey(id)]
	if !ok {
		return storage.Record{}, false
	}
	return records[key], true
}

// Account and Contact grants use different level fields and row causes.
// Index the live rows by parent and let each grant read its own fields.
func (vm *VM) standardShareIDs(object string, parent storage.ID) []storage.ID {
	pass := vm.recordAccess
	if pass != nil && pass.standardShares[object] != nil {
		return pass.standardShares[object][storedRecordIDKey(parent)]
	}
	var matches []storage.ID
	var index map[storage.ID][]storage.ID
	if pass != nil {
		if pass.standardShares == nil {
			pass.standardShares = make(map[string]map[storage.ID][]storage.ID)
		}
		index = make(map[storage.ID][]storage.ID)
		pass.standardShares[object] = index
	}
	field := object + "Id"
	for id, share := range vm.Org.Objects[object+"Share"].Records {
		if share.System.IsDeleted {
			continue
		}
		value, ok := share.GetField(field)
		if !ok {
			continue
		}
		key := storedRecordIDKey(storage.ID(storageValueIDText(value)))
		if pass != nil {
			index[key] = append(index[key], id)
		} else if key == storedRecordIDKey(parent) {
			matches = append(matches, id)
		}
	}
	if pass != nil {
		return index[storedRecordIDKey(parent)]
	}
	return matches
}
