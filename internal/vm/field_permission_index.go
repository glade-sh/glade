package vm

import (
	"strings"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/storage"
)

// fieldPermissionIndex groups the FieldPermissions rows by parent, object and
// field. A describe of one field asks every profile and permission set of the
// user for a grant, and each question used to read all rows of the org.
//
// The index only narrows the search. A row is a candidate under the spelling
// its names have without case and org namespace, and each candidate still has
// to pass the name rules a full scan applies. The token names the content of
// the record map, so any write to a row leaves the index behind.
type fieldPermissionIndex struct {
	token     storage.RecordsToken
	namespace string
	groups    map[fieldPermissionGroupKey]*fieldPermissionGroup
}

type fieldPermissionGroupKey struct{ parent, object string }

func (index *fieldPermissionIndex) groupKey(parent, object string) fieldPermissionGroupKey {
	return fieldPermissionGroupKey{permissionParentKey(parent), fieldPermissionNameKey(index.namespace, object)}
}

type fieldPermissionGroup struct {
	rows    []fieldPermissionRow
	byField map[string][]int
	// earlier reports a row that is no storage.LaterStockFieldRow.
	earlier bool
}

type fieldPermissionRow struct {
	object     string
	field      storage.Value
	read, edit fieldPermissionFlag
	deleted    bool
}

// fieldPermissionFlag is a Boolean column. A row without a Boolean there
// answers the question with no permission at all.
type fieldPermissionFlag uint8

const (
	fieldPermissionAbsent fieldPermissionFlag = iota
	fieldPermissionDenied
	fieldPermissionGranted
)

// fieldPermissionShare is the index clones of one runtime generation share as
// long as they have not written a row.
type fieldPermissionShare struct {
	index  atomic.Pointer[fieldPermissionIndex]
	grants grantIndexShare
}

// verifyFieldPermissionIndex, set by the package tests, compares every answer
// with a scan of all rows and panics on a difference.
var verifyFieldPermissionIndex bool

func fieldPermissionNameKey(namespace, name string) string {
	return strings.ToLower(storage.StripNamespaceToken(namespace, name))
}

// fieldPermissionIndexFor returns the index of state, or nil when its content
// has no token to key on.
func (vm *VM) fieldPermissionIndexFor(state storage.ObjectState) *fieldPermissionIndex {
	token, ok := state.RecordsToken()
	if !ok {
		return nil
	}
	namespace := vm.Org.Namespace
	fits := func(index *fieldPermissionIndex) bool {
		return index != nil && index.token == token && index.namespace == namespace
	}
	if fits(vm.fieldPermissions) {
		return vm.fieldPermissions
	}
	vm.ensureMetadataCacheGeneration()
	share := vm.fieldPermissionShare
	if share != nil {
		if index := share.index.Load(); fits(index) {
			vm.fieldPermissions = index
			return index
		}
	}
	index := newFieldPermissionIndex(state, token, namespace)
	vm.fieldPermissions = index
	if share != nil && state.RecordsShared {
		share.index.CompareAndSwap(nil, index)
	}
	return index
}

func newFieldPermissionIndex(state storage.ObjectState, token storage.RecordsToken, namespace string) *fieldPermissionIndex {
	index := &fieldPermissionIndex{token: token, namespace: namespace, groups: make(map[fieldPermissionGroupKey]*fieldPermissionGroup)}
	flag := func(record storage.Record, name string) fieldPermissionFlag {
		value, ok := record.GetField(name)
		switch {
		case !ok || value.Kind != storage.ValueBoolean:
			return fieldPermissionAbsent
		case value.Boolean:
			return fieldPermissionGranted
		}
		return fieldPermissionDenied
	}
	for _, record := range state.Records {
		parent, parentOK := record.GetField("ParentId")
		object, objectOK := record.GetField("SObjectType")
		if !parentOK || !objectOK || object.Kind != storage.ValueString {
			continue
		}
		key := index.groupKey(storageValueIDText(parent), object.String)
		group := index.groups[key]
		if group == nil {
			group = &fieldPermissionGroup{byField: make(map[string][]int)}
			index.groups[key] = group
		}
		row := fieldPermissionRow{object: object.String, deleted: record.System.IsDeleted, read: flag(record, "PermissionsRead"), edit: flag(record, "PermissionsEdit")}
		if field, ok := record.GetField("Field"); ok && field.Kind == storage.ValueString {
			row.field = field
			name := fieldPermissionNameKey(namespace, field.String[strings.LastIndexByte(field.String, '.')+1:])
			group.byField[name] = append(group.byField[name], len(group.rows))
		}
		group.rows = append(group.rows, row)
		group.earlier = group.earlier || !storage.LaterStockFieldRow(record.ID)
	}
	return index
}

// permission answers explicitFieldPermission. found reports that a row names
// the field, even one without a value in the column asked for.
func (index *fieldPermissionIndex) permission(vm *VM, parentID, objectName, fieldName string, edit bool) (allowed, listed, found bool) {
	group := index.groups[index.groupKey(parentID, objectName)]
	if group == nil {
		return false, false, false
	}
	matches := func(row fieldPermissionRow) bool {
		if row.deleted && vm.runAsFieldReads != nil && vm.runAsFieldReads.reading != nil {
			return false
		}
		return vm.permissionMetadataNameMatches(objectName, row.object) && vm.fieldPermissionFieldMatches(row.field, objectName, fieldName)
	}
	answer := func(row fieldPermissionRow) (bool, bool, bool) {
		flag := row.read
		if edit {
			flag = row.edit
		}
		return flag == fieldPermissionGranted, flag != fieldPermissionAbsent, true
	}
	for _, i := range group.byField[fieldPermissionNameKey(index.namespace, fieldName)] {
		if matches(group.rows[i]) {
			return answer(group.rows[i])
		}
	}
	// A row for a compound field also covers its components.
	if vm.mayBeCompoundComponent(objectName, fieldName) {
		for _, row := range group.rows {
			if matches(row) {
				return answer(row)
			}
		}
	}
	return false, false, false
}

// listsObject answers parentHasFieldPermissionsForObject.
func (index *fieldPermissionIndex) listsObject(vm *VM, parentID, objectName string) bool {
	group := index.groups[index.groupKey(parentID, objectName)]
	if group == nil {
		return false
	}
	for _, row := range group.rows {
		if vm.permissionMetadataNameMatches(objectName, row.object) {
			return true
		}
	}
	return false
}

// mayBeCompoundComponent reports whether compoundFieldPermissionComponents can
// list fieldName for some field of the object. It may be true too often.
func (vm *VM) mayBeCompoundComponent(objectName, fieldName string) bool {
	for _, address := range []string{"Shipping", "Billing", "Mailing", "Other"} {
		if hasPrefixFold(fieldName, address) {
			return true
		}
	}
	resolved, ok := vm.resolveObjectName(objectName)
	if !ok {
		return false
	}
	fields := vm.Org.Objects[resolved].Definition.Fields
	if field, ok := fields[fieldName]; ok {
		return field.CompoundFieldName != ""
	}
	for name, field := range fields {
		if field.CompoundFieldName != "" && strings.EqualFold(name, fieldName) {
			return true
		}
	}
	return false
}

// verifyFieldPermission panics unless some row a full scan could have stopped
// at gives the same answer. The scan's order is not defined.
func (vm *VM) verifyFieldPermission(state storage.ObjectState, parentID, objectName, fieldName, column string, allowed, listed bool) {
	found := false
	for _, record := range state.Records {
		parent, parentOK := record.GetField("ParentId")
		object, objectOK := record.GetField("SObjectType")
		field, fieldOK := record.GetField("Field")
		if !parentOK || !objectOK || !fieldOK || !storageIDValueEquals(parent, parentID) || object.Kind != storage.ValueString ||
			!vm.permissionMetadataNameMatches(objectName, object.String) || !vm.fieldPermissionFieldMatches(field, objectName, fieldName) {
			continue
		}
		value, ok := record.GetField(column)
		ok = ok && value.Kind == storage.ValueBoolean
		if ok == listed && (!ok || value.Boolean == allowed) {
			return
		}
		found = true
	}
	if found || listed {
		panic("field permission index: " + objectName + "." + fieldName + " for " + parentID + " differs from the rows")
	}
}
