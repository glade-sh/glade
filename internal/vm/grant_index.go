package vm

import (
	"strings"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/storage"
)

// grantIndexes finds the rows an access check asks for without a scan: the
// permission set a profile owns, the object permissions of a parent, and the
// grants of a custom setting or metadata type. As with fieldPermissionIndex the
// token names the content of a record map, so any write leaves its part behind,
// and object rows still pass the name rules a scan applies.
type grantIndexes struct {
	owned    *grantPart[string]
	objects  *grantPart[[]objectPermissionRow]
	entities *grantPart[[]storage.ID]
}

type grantPart[T any] struct {
	token     storage.RecordsToken
	namespace string
	rows      map[string]T
}

// grantIndexShare hands the parts to the clones of one runtime generation that
// have not written a row.
type grantIndexShare struct {
	owned    atomic.Pointer[grantPart[string]]
	objects  atomic.Pointer[grantPart[[]objectPermissionRow]]
	entities atomic.Pointer[grantPart[[]storage.ID]]
}

type objectPermissionRow struct {
	object string
	record storage.Record // empty for an object a deployed profile denies
	view   storage.ObjectPermissionView
}

// grantRows returns the rows of state under key from an index built on first
// use. The build function lists the rows of one key, or of all for "": content
// without a token to key on is read for the one question only.
func grantRows[T any](vm *VM, state storage.ObjectState, key string, held **grantPart[T], shared func(*grantIndexShare) *atomic.Pointer[grantPart[T]], build func(storage.ObjectState, string) map[string]T) T {
	token, ok := state.RecordsToken()
	if !ok {
		return build(state, key)[key]
	}
	fits := func(part *grantPart[T]) bool {
		return part != nil && part.token == token && part.namespace == vm.Org.Namespace
	}
	if fits(*held) {
		return (*held).rows[key]
	}
	vm.ensureMetadataCacheGeneration()
	if vm.fieldPermissionShare != nil {
		if part := shared(&vm.fieldPermissionShare.grants).Load(); fits(part) {
			*held = part
			return part.rows[key]
		}
	}
	part := &grantPart[T]{token: token, namespace: vm.Org.Namespace, rows: build(state, "")}
	*held = part
	if vm.fieldPermissionShare != nil && state.RecordsShared {
		shared(&vm.fieldPermissionShare.grants).CompareAndSwap(nil, part)
	}
	return part.rows[key]
}

func ownedPermissionSets(state storage.ObjectState, only string) map[string]string {
	sets := make(map[string]string)
	for id, record := range state.Records {
		if owned, ok := record.Fields["IsOwnedByProfile"]; !ok || owned.Kind != storage.ValueBoolean || !owned.Boolean {
			continue
		}
		if record.ID != "" {
			id = record.ID
		}
		profile := string(storage.IDIdentityKey(storage.ID(storageValueIDText(record.Fields["ProfileId"]))))
		if only != "" && profile != only {
			continue
		}
		if held, ok := sets[profile]; !ok || string(id) < held {
			sets[profile] = string(id)
		}
	}
	return sets
}

func (vm *VM) profileOwnedPermissionSetID(profileID string) string {
	if vm == nil || vm.Org == nil || strings.TrimSpace(profileID) == "" {
		return ""
	}
	state, ok := vm.Org.Objects["PermissionSet"]
	if !ok {
		return ""
	}
	return grantRows(vm, state, string(storage.IDIdentityKey(storage.ID(profileID))), &vm.grants.owned,
		func(share *grantIndexShare) *atomic.Pointer[grantPart[string]] { return &share.owned }, ownedPermissionSets)
}

func permissionParentKey(parent string) string {
	return string(storage.IDIdentityKey(storage.ID(parent)))
}

func objectPermissionKey(namespace, parent, object string) string {
	return permissionParentKey(parent) + "/" + fieldPermissionNameKey(namespace, object)
}

// objectPermissionRows returns the rows of parentID that name the object. A deleted row
// gives nothing: in an org it is gone.
// NATIVE object_permissions_deleted/org.tsv istest 62.0 67.0
func (vm *VM) objectPermissionRows(parentID, objectName string) []objectPermissionRow {
	state, ok := vm.Org.Objects["ObjectPermissions"]
	if !ok {
		return nil
	}
	build := func(state storage.ObjectState, only string) map[string][]objectPermissionRow {
		rows := make(map[string][]objectPermissionRow)
		for _, record := range state.Records {
			if record.System.IsDeleted {
				continue
			}
			parent, parentOK := record.GetField("ParentId")
			object, objectOK := record.GetField("SObjectType")
			if !parentOK || !objectOK || object.Kind != storage.ValueString {
				continue
			}
			key := objectPermissionKey(vm.Org.Namespace, storageValueIDText(parent), object.String)
			if only != "" && key != only {
				continue
			}
			rows[key] = append(rows[key], objectPermissionRow{object.String, record, storage.ObjectPermissionViewOf(vm.Org, record)})
		}
		for _, denied := range storage.DeniedProfileObjects(vm.Org) {
			key := objectPermissionKey(vm.Org.Namespace, string(denied.Set), denied.Object)
			if len(rows[key]) == 0 && (only == "" || key == only) {
				rows[key] = []objectPermissionRow{{object: denied.Object, view: denied.View}}
			}
		}
		return rows
	}
	return grantRows(vm, state, objectPermissionKey(vm.Org.Namespace, parentID, objectName), &vm.grants.objects,
		func(share *grantIndexShare) *atomic.Pointer[grantPart[[]objectPermissionRow]] { return &share.objects }, build)
}

// objectPermissionFlag returns the flag of a row the running code's access
// follows. A stock row whose effect was captured in tests counts only for the
// callers those rows cover, and one whose effect no row shows for none. The
// other callers keep the stock flags Glade 0.4.3 held against a deployed file.
func (vm *VM) objectPermissionFlag(record storage.Record, view storage.ObjectPermissionView, objectName, field string) (flag storage.Value, counts bool) {
	captured := (view.Access != "" || view.Earlier != nil) && vm.grantRuleCaptured(objectName)
	switch {
	case view.Access != "" && !(view.Access == "istest" && captured):
		return storage.Value{}, false
	case view.Earlier != nil && !captured:
		return view.Earlier[field], true
	case view.Denied:
		return storage.BooleanValue(false), true
	}
	flag, _ = record.GetField(field)
	return flag, true
}

// customEntityParents returns the profiles' sets and permission sets that hold a
// SetupEntityAccess row for a custom setting or metadata type.
func (vm *VM) customEntityParents(canonical string) []storage.ID {
	state, ok := vm.Org.Objects["SetupEntityAccess"]
	if !ok {
		return nil
	}
	build := func(state storage.ObjectState, only string) map[string][]storage.ID {
		parents := make(map[string][]storage.ID)
		for _, row := range state.Records {
			parent, ok := row.GetField("ParentId")
			if !ok || row.System.IsDeleted || !storageStringValueEquals(row.Fields["SetupEntityType"], "CustomEntityDefinition") {
				continue
			}
			key := strings.ToLower(strings.TrimSpace(row.Fields["SetupEntityId"].String))
			if only != "" && key != only {
				continue
			}
			parents[key] = append(parents[key], storage.ID(storageValueIDText(parent)))
		}
		return parents
	}
	return grantRows(vm, state, strings.ToLower(canonical), &vm.grants.entities,
		func(share *grantIndexShare) *atomic.Pointer[grantPart[[]storage.ID]] { return &share.entities }, build)
}
