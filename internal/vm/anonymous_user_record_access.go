package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func (vm *VM) anonymousUserRecordAccessSystemModeError(level Value) error {
	if !(apexversion.Range{Since: 62, Until: 69}).Allows(vm.currentMethod.APIVersion) {
		return nil
	}
	return vm.validateExplicitAccessLevel(level)
}

// R5G3-48: the overload rejects SYSTEM_MODE before resolving dynamic binds.
func (vm *VM) validateAnonymousUserRecordAccessArgument(raw string, level Value) error {
	denied := vm.anonymousUserRecordAccessSystemModeError(level)
	if denied == nil {
		return nil
	}
	query, err := vm.parseSOQLAt(raw)
	if err == nil && strings.EqualFold(query.Object, "UserRecordAccess") && query.SecurityMode == "" {
		return denied
	}
	return nil
}

// R5G3-48: WITH SYSTEM_MODE resolves binds and checks the direct query's
// filters before enforcing the anonymous access level restriction.
func (vm *VM) validateAnonymousUserRecordAccessClause(query soql.Query) error {
	if !strings.EqualFold(query.Object, "UserRecordAccess") || !strings.EqualFold(query.SecurityMode, "SYSTEM_MODE") {
		return nil
	}
	denied := vm.anonymousUserRecordAccessSystemModeError(accessLevelValue("SYSTEM_MODE"))
	if denied == nil {
		return nil
	}
	if vm.Org != nil {
		if object, ok := vm.Org.Objects["UserRecordAccess"]; ok && soql.ValidateReferences(*vm.Org, object.Definition, query) != nil {
			return nil
		}
	}
	if len(query.Fields) > 1 {
		for _, name := range soqlConditionFields(query.Where) {
			if field, ok := storage.UserRecordAccessRelationshipField(name); ok && field.Type == storage.FieldBoolean {
				return newExceptionError("QueryException", "Cannot filter on a Has*Access field when selecting a result field in addition to RecordId")
			}
		}
	}
	if query.Where == nil || !userRecordAccessRecordIDFilter(*query.Where) {
		return newExceptionError("QueryException", "Where clause must contain either RecordId = [single ID] or RecordId IN [list of IDs]")
	}
	return denied
}

func userRecordAccessRecordIDFilter(condition soql.Condition) bool {
	if condition.Not || len(condition.Or) != 0 {
		return false
	}
	if strings.EqualFold(condition.Field, "RecordId") && (condition.Op == "=" || (condition.Op == "IN" && condition.Subquery == nil)) {
		return true
	}
	for _, child := range condition.And {
		if userRecordAccessRecordIDFilter(child) {
			return true
		}
	}
	return false
}
