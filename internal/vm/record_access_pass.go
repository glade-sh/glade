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
	masters map[masterAccessKey]masterAccessAnswer
	grants  map[recordGrantKey]bool
	// shares holds the live custom shares of an object. Presence grants read
	// access, a true entry also edit access.
	shares map[string]map[customShareKey]bool
	// recordGrants holds the further grants of an actor on a master object.
	recordGrants map[recordGrantsKey]*recordGrants
	// external holds an external user as the reader of an object.
	external map[recordGrantsKey]*externalReader
	// shareRows holds the shares of a table whose writes are not counted.
	shareRows map[string]grantingShareRows
}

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
		shares:  make(map[string]map[customShareKey]bool),

		recordGrants: make(map[recordGrantsKey]*recordGrants),
		external:     make(map[recordGrantsKey]*externalReader),
		shareRows:    make(map[string]grantingShareRows),
	}
	return func() { vm.recordAccess = nil }
}

// customShares indexes the live shares of a custom object's share table.
func (pass *recordAccessPass) customShares(shareName string, shares storage.ObjectState) map[customShareKey]bool {
	if index, ok := pass.shares[shareName]; ok {
		return index
	}
	index := make(map[customShareKey]bool, len(shares.Records))
	for _, share := range shares.Records {
		parent, recipient, access, ok := customShareRow(share)
		if !ok {
			continue
		}
		key := customShareKey{storedRecordIDKey(parent), storedRecordIDKey(recipient)}
		switch {
		case strings.EqualFold(access, "Edit"):
			index[key] = true
		case strings.EqualFold(access, "Read"):
			index[key] = index[key]
		}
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
