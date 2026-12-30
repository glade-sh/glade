package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// parents answers for the parents whose fields the query reads, by the
// sharing that filters the query's own rows. It is nil when no parent can be
// hidden: in system mode without sharing, for a user who reads every record,
// and for public objects. A hidden parent shows its name only; see
// projectHiddenParent. Code saved before API 50 keeps the answer of 0.5.4.
func (scope querySharing) parents(vm *VM, org *storage.OrgState, query soql.Query, links *contentDocumentLinkLookup, startLead func(string)) func(string, storage.Record) bool {
	if !scope.checksParents(vm, query) {
		return nil
	}
	hides := func(object string) bool {
		return vm.guestUserReadsOnlySelf(object) || scope.enforce && vm.sharingHidesParents(object, scope.reader)
	}
	if !vm.readsParents(org, query.Object, query, hides) {
		return nil
	}
	type parentKey struct {
		object string
		id     storage.ID
	}
	// Many children share a parent, and each selected path asks again.
	answers := make(map[parentKey]bool)
	return func(object string, row storage.Record) bool {
		key := parentKey{object, row.ID}
		visible, known := answers[key]
		if !known {
			visible = !hides(object)
			if !visible {
				startLead(object)
				visible = !vm.parentHidden(object, row, scope.reader, links)
			}
			answers[key] = visible
		}
		return visible
	}
}

// checksParents reports a query with a parent path and a reader whom sharing can
// refuse a record. A guest sees no other user, whatever the class declares.
func (scope querySharing) checksParents(vm *VM, query soql.Query) bool {
	return !scope.exempt && scope.reader != "" && query.ReadsPath() &&
		(scope.enforce || vm.guestUserReadsOnlySelf("User")) && vm.newRefusals()
}

// sharingHidesParents reports an object of which sharing can be known to keep a
// record from the user. A standard object is one only with the model Private,
// or for a Contact that follows its Account: Glade does not follow what else
// controls a standard object, nor who sees a private User.
func (vm *VM) sharingHidesParents(object, userID string) bool {
	if strings.EqualFold(object, "User") {
		return false
	}
	model := vm.objectSharingModel(object)
	return (vm.customObject(object) || strings.EqualFold(model, "Private") || vm.contactFollowsAccount(object) || vm.externalReaderOf(object, userID).covered) &&
		!vm.userModeUnrestrictedObject(object, userID)
}

func (vm *VM) contactFollowsAccount(object string) bool {
	return object == "Contact" && strings.EqualFold(vm.objectSharingModel(object), "ControlledByParent")
}

// parentHidden reports a parent that sharing is known to keep from the user.
// Where a grant is not followed the parent shows, as in Glade 0.5.5; a save
// treats the target of a lookup the same way (lookupReferenceDenied).
func (vm *VM) parentHidden(object string, row storage.Record, userID string, links *contentDocumentLinkLookup) bool {
	if vm.guestUserReadsOnlySelf(object) {
		return !storage.IDsEqual(row.ID, storage.ID(userID))
	}
	if !vm.sharingHidesParents(object, userID) || vm.userModeRecordVisibleWithFileLinks(object, row, userID, false, links) {
		return false
	}
	if !vm.externalReaderOf(object, userID).covered && !vm.customObject(object) {
		if vm.contactFollowsAccount(object) {
			if account, ok := vm.contactAccount(row); ok {
				return vm.parentHidden("Account", account, userID, links)
			}
		}
		if vm.standardGrantNotFollowed(object, row, userID) {
			return false
		}
	}
	read, _, known := vm.masterAccess(object, row, userID, 0)
	return known && (!read || vm.externalQueryHides(object, row, userID))
}

// standardGrantNotFollowed reports what recordRights does not ask for a private
// standard record: a share of a Lead to the user himself.
func (vm *VM) standardGrantNotFollowed(object string, row storage.Record, userID string) bool {
	return !accountChild(object) && vm.directShares(object, userID)[storedRecordIDKey(row.ID)] != recordNone
}

func (vm *VM) readsParents(org *storage.OrgState, object string, query soql.Query, test func(string) bool) bool {
	if query.ReadsParents(org, object, test) {
		return true
	}
	for _, child := range query.ChildQueries {
		if !child.Query.ReadsPath() {
			continue
		}
		// Ask for each parent when the child object is not known here.
		target, ok := vm.soqlChildRelationshipObject(object, child.Relationship)
		if !ok || vm.readsParents(org, target, child.Query, test) {
			return true
		}
	}
	return false
}

// markHiddenParents types the parents that the projection made null. The mark
// keeps a later read from building the parent again from the child's lookup.
func (vm *VM) markHiddenParents(value Value, record storage.Record) {
	for path, field := range record.Fields {
		if field.Kind != storage.ValueNull {
			continue
		}
		parts := strings.Split(path, ".")
		current, object := value, record.Object
		for _, part := range parts[:len(parts)-1] {
			_, next, ok := objectFieldValue(current, part)
			if !ok || next.Kind != ValueObject {
				current = Null
				break
			}
			current, object = next, next.Type
		}
		if current.Kind != ValueObject {
			continue
		}
		leaf := parts[len(parts)-1]
		// A null field is no parent. Ask for a declared field: a custom object
		// answers for any other name with a made-up one.
		if _, definition, ok := vm.sObjectDefinitionForRead(object); ok {
			if name, _, declared := storage.ResolveFieldDefinition(definition, vm.Org.Namespace, leaf); declared && strings.EqualFold(name, leaf) {
				continue
			}
		}
		relation, ok := vm.parentRelationshipMetadata(object, leaf)
		if !ok {
			continue
		}
		name, _, ok := objectFieldValue(current, leaf)
		if !ok {
			name = leaf
		}
		hidden := vm.parentRelationshipTypedNull(relation)
		hidden.Runtime = sharingHiddenParentNullRuntime
		current.Fields[name] = hidden
	}
	for relationship, children := range record.Children {
		_, rows, ok := objectFieldValue(value, relationship)
		if !ok || rows.Kind != ValueList {
			continue
		}
		for i, row := range rows.Coll.GetList() {
			if i < len(children) {
				vm.markHiddenParents(row, children[i])
			}
		}
	}
}
