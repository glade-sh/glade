package vm

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// missingReferenceProblem returns what Database.query answers for a refused
// query that names a custom field or relationship that does not exist. Every
// access mode and API version gives that answer before an access check
// (user_mode_access_modes Ag7Np, APIs 50.0 to 68.0). WITH SECURITY_ENFORCED at
// 67.0 and later reports the removed clause before a missing field outside the
// select list. A FIELDS function that the API version refuses is reported
// before any missing name (g2p_fields and g2p_apex, API 50.0).
func (vm *VM) missingReferenceProblem(query soql.Query) error {
	if vm.Org == nil || vm.dynamicSOQLBindRoute != "Database.query" || vm.inTopLevelAnonymousSource() ||
		vm.validateSOQLFieldFunctions(query) != nil {
		return nil
	}
	objectName, ok := vm.resolveObjectName(query.Object)
	if !ok {
		return nil
	}
	if strings.EqualFold(query.SecurityMode, "SECURITY_ENFORCED") {
		if err := vm.securityEnforcedOwnerProblem(objectName, query); err != nil {
			return err
		}
	}
	for _, field := range query.Fields {
		name, argument, function := userModeSelectExpression(field)
		switch {
		case !function:
			if judged, err := vm.missingCustomReference(objectName, name, false); !judged || err != nil {
				return err
			}
		case userModeValueFunction(name):
			if judged, err := vm.missingCustomReference(objectName, argument, true); !judged || err != nil {
				return err
			}
		}
	}
	if strings.EqualFold(query.SecurityMode, "SECURITY_ENFORCED") &&
		apexversion.Enabled(vm.currentMethod.APIVersion, apexversion.SecureDefaults) {
		return nil
	}
	rest := soqlConditionFields(query.Where)
	rest = append(rest, query.GroupBy...)
	for _, order := range query.Order {
		rest = append(rest, order.Field)
	}
	for _, field := range rest {
		if strings.Contains(field, "(") {
			continue
		}
		if judged, err := vm.missingCustomReference(objectName, field, false); !judged || err != nil {
			return err
		}
	}
	return nil
}

// unlabeledColumnProblem refuses an aliased toLabel of a column without labels,
// which Database.query does in every access mode, before any access check
// (user_mode_access_modes Ag7Lab, APIs 50.0 to 68.0).
func (vm *VM) unlabeledColumnProblem(query soql.Query) error {
	if vm.Org == nil || vm.dynamicSOQLBindRoute != "Database.query" || vm.inTopLevelAnonymousSource() ||
		vm.validateSOQLFieldFunctions(query) != nil || vm.missingReferenceProblem(query) != nil {
		return nil
	}
	objectName, ok := vm.resolveObjectName(query.Object)
	if !ok {
		return nil
	}
	for _, field := range query.Fields {
		name, argument, function := userModeSelectExpression(field)
		if function && strings.EqualFold(name, "toLabel") && soql.FieldFunctionAliased(field) && vm.unlabeledColumn(objectName, argument) {
			return newExceptionError("QueryException", "only picklist fields, field history, or platform entity fields (or Record Type Name, Description in the SELECT list) support translation")
		}
	}
	return nil
}

// missingCustomReference checks the custom names of one field path. judged is
// false for a namespaced name or an unknown standard one: the query engine then
// decides which missing name Salesforce reports first (g2p_dynamic_soql
// org.tsv: a namespaced select field wins over a filter or sort field). It is
// also false below RecordType on an object without record types, where the
// engine reports RecordType itself and not the name after it
// (multi_hop_custom_lookup, missingFirstHop).
func (vm *VM) missingCustomReference(objectName, path string, aggregate bool) (judged bool, err error) {
	path = strings.TrimSpace(path)
	if path == "" || strings.ContainsAny(path, "() \t\r\n") {
		return true, nil
	}
	parts := vm.securityEnforcedPathParts(objectName, path)
	for _, part := range parts {
		if _, qualified := namespaceTokenPrefix(part); qualified {
			return false, nil
		}
	}
	current := objectName
	for _, part := range parts[:len(parts)-1] {
		if strings.EqualFold(part, "RecordType") && dml.RecordTypeFieldAbsent(vm.Org, vm.Org.Objects[current].Definition) {
			return false, nil
		}
		relation, ok := vm.parentRelationshipMetadata(current, part)
		if !ok {
			if strings.HasSuffix(strings.ToLower(part), "__r") {
				return true, newExceptionError("QueryException", soql.MissingRelationshipMessage(part, "field path"))
			}
			return false, nil
		}
		if len(relation.ParentObjects) != 1 {
			return false, nil
		}
		target, ok := vm.resolveObjectName(relation.ParentObjects[0])
		if !ok {
			return false, nil
		}
		current = target
	}
	leaf := parts[len(parts)-1]
	if _, known := vm.queryFieldName(vm.Org.Objects[current].Definition, leaf); known || strings.EqualFold(leaf, "Id") {
		return true, nil
	}
	if !strings.HasSuffix(strings.ToLower(leaf), "__c") {
		return false, nil
	}
	if aggregate {
		return true, newExceptionError("QueryException", fmt.Sprintf("Invalid field: '%s'", path))
	}
	return true, newExceptionError("QueryException", soql.MissingColumnMessage(leaf, current))
}

// unlabeledColumn reports a column toLabel cannot translate, for the captured
// kinds (Ag7Lab, and security_enforced_paths Ag7Lk): custom fields other than
// picklists, a custom object's Name and the names of a custom metadata record.
func (vm *VM) unlabeledColumn(objectName, path string) bool {
	parts := vm.securityEnforcedPathParts(objectName, path)
	current := objectName
	for _, part := range parts[:len(parts)-1] {
		relation, ok := vm.parentRelationshipMetadata(current, part)
		if !ok || len(relation.ParentObjects) != 1 {
			return false
		}
		target, ok := vm.resolveObjectName(relation.ParentObjects[0])
		if !ok {
			return false
		}
		current = target
	}
	definition := vm.Org.Objects[current].Definition
	name, known := vm.queryFieldName(definition, parts[len(parts)-1])
	if !known {
		return false
	}
	// The type's name and description, and the values of a history, have labels.
	if strings.EqualFold(current, "RecordType") || strings.HasSuffix(strings.ToLower(current), "history") {
		return false
	}
	// Below API 50 a standard field answers as in Glade 0.5.4: no row is there.
	if !isCustomSchemaName(name) && !vm.newRefusals() &&
		!(strings.HasSuffix(strings.ToLower(current), "__mdt") && (strings.EqualFold(name, "DeveloperName") || strings.EqualFold(name, "MasterLabel"))) &&
		!(strings.EqualFold(name, "Name") && isCustomSchemaName(current)) {
		return false
	}
	if strings.EqualFold(name, "Name") {
		return true
	}
	if strings.HasSuffix(strings.ToLower(current), "__mdt") &&
		(strings.EqualFold(name, "DeveloperName") || strings.EqualFold(name, "MasterLabel")) {
		return true
	}
	custom := isCustomSchemaName(name)
	switch field := definition.Fields[name]; field.Type {
	case storage.FieldString:
		switch strings.ToUpper(field.DisplayType) {
		case "TEXTAREA", "EMAIL", "PHONE", "URL":
			return true
		case "STRING":
			// Some standard picklists are declared as text.
			return custom
		}
	case storage.FieldDecimal, storage.FieldInteger, storage.FieldDate, storage.FieldDateTime, storage.FieldTime, storage.FieldBoolean, storage.FieldReference, storage.FieldCalculated:
		return true
	}
	return false
}
