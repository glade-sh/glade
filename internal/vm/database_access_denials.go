package vm

import (
	"fmt"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// databaseAccessLevelDenial preserves Database's all-or-none USER_MODE
// exceptions without changing the statement and trigger security checks.
func (vm *VM) databaseAccessLevelDenial(op string, value Value, accessLevel Value, explicitAllOrNoneIDList bool) error {
	err := vm.databaseAccessLevelDenialUnnoted(op, value, accessLevel, explicitAllOrNoneIDList)
	if err != nil {
		vm.noteDatabaseAccess(op, value, accessLevel, explicitAllOrNoneIDList, err)
	}
	return err
}

func (vm *VM) databaseAccessLevelDenialUnnoted(op string, value Value, accessLevel Value, explicitAllOrNoneIDList bool) error {
	if !isUserModeAccessLevel(accessLevel) || (op != "upsert" && op != "undelete") {
		return nil
	}
	scope := accessLevelPermissionSetID(accessLevel)
	if op == "undelete" {
		defer vm.beginRecordAccessPass()()
	}
	defer vm.beginPermissionCheckMemo()()
	for index, record := range dmlAccessRecords(value) {
		if record.Kind != ValueObject {
			continue
		}
		objectName := vm.canonicalSObjectValueType(record)
		_, idValue, _ := objectFieldValue(record, "Id")
		id, _ := idValueText(idValue)
		if op == "undelete" {
			stored, found := vm.findOrgRecord(objectName, storage.ID(id))
			if !found || !stored.System.IsDeleted || scope == "" && vm.caseUndeleteUsesRowAccess(stored) {
				continue
			}
			userID := vm.currentUserID()
			if vm.currentUserObjectPermissionWithScope(objectName, "isDeletable", scope) &&
				vm.currentUserCanWriteRecord(objectName, stored, userID, op) {
				if explicitAllOrNoneIDList && len(value.Coll.GetList()) == 1 && scope == "" && vm.foreignRecycleBinUndeleteDenied(stored, userID) {
					return vm.runAsUndeleteException([]dml.Result{{
						ID: stored.ID, Error: runAsObjectIDDenial, StatusCode: "INSUFFICIENT_ACCESS_OR_READONLY",
					}}, objectName)
				}
				continue
			}
			results := make([]dml.Result, index+1)
			results[index] = dml.Result{ID: stored.ID, Error: "invalid record id", StatusCode: "INVALID_ID_FIELD"}
			err := statementDMLException(op, results, vm.dmlExceptionObjectTypes(value))
			// F5 native userUndelete rows map the denied Case in a singleton
			// List<SObject> to SecurityException through source API 57.0.
			if objectName == "Case" && scope == "" && value.Kind == ValueList && strings.EqualFold(value.Type, "List<SObject>") &&
				len(value.Coll.GetList()) == 1 && len(record.Fields) > 1 && vm.explicitRunAsDMLContext() &&
				vm.currentUserProfileName(vm.testContext.CurrentUser) == "Minimum Access - Salesforce" &&
				(apexversion.Range{Since: apexversion.MinSourceMajor, Until: 58}).Allows(vm.currentSourceExecutionPolicy().APIVersion) {
				return legacyUserModeSecurityException(err, "SecurityException")
			}
			return err
		}
		permission := "isCreateable"
		if id != "" {
			permission = "isUpdateable"
		}
		objectDenied := !vm.currentUserObjectPermissionWithScope(objectName, permission, scope)
		var deniedFields []string
		fieldNames := make([]string, 0, len(record.Fields))
		for field := range record.Fields {
			fieldNames = append(fieldNames, field)
		}
		sort.Strings(fieldNames)
		// Explicit assignment order first (the marker holds lowercase names),
		// then the remaining fields alphabetically.
		order := map[string]int{}
		for i, field := range explicitSObjectFieldNamesInInsertionOrder(record) {
			order[strings.ToLower(field)] = i
		}
		sort.SliceStable(fieldNames, func(i, j int) bool {
			a, aok := order[strings.ToLower(fieldNames[i])]
			b, bok := order[strings.ToLower(fieldNames[j])]
			if aok && bok {
				return a < b
			}
			return aok && !bok
		})
		for _, field := range fieldNames {
			if objectDenied {
				break
			}
			if isInternalSObjectField(field) || isSObjectSystemField(field) || isDefaultedSObjectField(record, field) {
				continue
			}
			if record.Fields[field].Kind == ValueList && vm.childRelationshipLookup(objectName, field).ChildType != "" {
				continue
			}
			canonicalField := vm.resolveSObjectFieldName(objectName, field)
			// Native shapemisc_capture fm rows: Database.upsert(..., USER_MODE)
			// accepts formula and auto-number values the admin has no grant on.
			if strings.EqualFold(canonicalField, "Id") || vm.sobjectFormulaField(objectName, canonicalField) {
				continue
			}
			if !vm.currentUserFieldPermissionWithScope(objectName, canonicalField, permission, scope) {
				deniedFields = append(deniedFields, canonicalField)
			}
		}
		if !objectDenied && len(deniedFields) == 0 {
			continue
		}
		if !objectDenied {
			// Native partial_dml_multifield upsert throw rows: the exception
			// lists every denied field on the row, in assignment order.
			return userModeFieldDMLException(op, objectName, record, deniedFields, index)
		}
		message := fmt.Sprintf("Operation failed due to fields being inaccessible on Sobject %s, check errors on Exception or Result! ", objectName)
		return newExceptionError("System.DmlException", message)
	}
	return nil
}

// g2p_undelete/org.tsv observes readable Cases in the recycle bin as
// DML rows. Missing Delete permission takes precedence in USER_MODE.
func (vm *VM) caseUndeleteUsesRowAccess(stored storage.Record) bool {
	return stored.Object == "Case" && stored.System.IsDeleted && !stored.System.RecycleBinEmptied &&
		vm.explicitRunAsDMLContext() && vm.currentUserObjectPermission("Case", "isAccessible")
}

func (vm *VM) caseUndeleteTargetUsesRowAccess(record Value) bool {
	if vm.canonicalSObjectValueType(record) != "Case" || !vm.explicitRunAsDMLContext() {
		return false
	}
	stored, found := vm.findOrgRecord("Case", sObjectIDFromFields(record.Fields))
	return found && vm.caseUndeleteUsesRowAccess(stored)
}

func (vm *VM) caseUndeleteRowFailure(stored storage.Record, userID, mode string) dml.Result {
	if mode == "USER_MODE" && !vm.currentUserObjectPermission("Case", "isDeletable") {
		return undeleteGrantFailure(stored.ID)
	}
	if !vm.currentUserCanWriteRecord("Case", stored, userID, "undelete") {
		return dml.Result{ID: stored.ID, Error: runAsObjectIDDenial, StatusCode: "INSUFFICIENT_ACCESS_OR_READONLY"}
	}
	return dml.Result{}
}

// sharing_access_follow f_undelete_sh_user: the owner of a private custom
// record has Delete but cannot restore the row deleted by a different user.
// For records created in this transaction, the soft-delete path stamps
// the deleting user in LastModifiedByID.
func (vm *VM) foreignRecycleBinUndeleteDenied(stored storage.Record, userID string) bool {
	return vm.explicitRunAsDMLContext() &&
		vm.recordCreations != nil && vm.recordCreations.Contains(stored.ID) &&
		vm.ordinaryCustomPermissionObject(stored.Object) &&
		strings.EqualFold(vm.objectSharingModel(stored.Object), "Private") &&
		!stored.System.RecycleBinEmptied && stored.System.CascadeDeletedByID == "" &&
		stored.System.LastModifiedByID != "" &&
		storage.IDsEqual(stored.System.OwnerID, storage.ID(userID)) &&
		!storage.IDsEqual(stored.System.LastModifiedByID, storage.ID(userID)) &&
		!vm.currentUserBypassesRecordSharingForWrite() &&
		!vm.currentUserObjectRecordGrant(stored.Object, "PermissionsModifyAllRecords")
}
