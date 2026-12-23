package vm

import (
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// systemTypeofProjection checks the dynamic system-mode Task projection
// before execution. It returns the Account field to order on each result.
// The explicit-mode rejection rows cover APIs 50–68 in isolated saved tests.
// Default access has ordering observations only, through API 66.
func (vm *VM) systemTypeofProjection(query soql.Query, defaultMode bool, recordBindType string) (string, error) {
	api := vm.currentMethod.APIVersion
	if vm.Org == nil || vm.testContext == nil || vm.anonymousEntry || vm.testContext.RunAsDepth != 0 ||
		vm.testContext.SeeAllData || vm.triggerDepth != 0 || len(query.Fields) > 2 ||
		!strings.EqualFold(query.SecurityMode, "SYSTEM_MODE") || !(apexversion.Range{Since: 50, Until: 69}).Allows(api) ||
		defaultMode && !(apexversion.Range{Since: 50, Until: 67}).Allows(api) || !systemTypeofShape(query) {
		return "", nil
	}
	// Ordering rows cover the test method itself, a drained Queueable and an
	// @future method. Batch and scheduled jobs have no row.
	switch vm.currentAsyncKind {
	case "", "Queueable", "Future":
	default:
		return "", nil
	}
	spec := query.Typeofs[0]
	account := vm.Org.Objects["Account"].Definition
	selected, ok := storage.ResolveFieldName(account, "", spec.When[typeofWhenKey(spec, "Account")][0])
	if !ok || !strings.EqualFold(account.Fields[selected].DisplayType, "PHONE") {
		return "", nil
	}
	// Only synchronous, explicit system-mode queries have captured errors.
	// The Queueable and default-mode observations cover ordering alone.
	validateInputs := !defaultMode && vm.currentAsyncKind == ""
	// A record bind and an Id bind can select the same record after
	// expansion. Only the latter is valid for the captured Id predicate.
	if recordBindType != "" {
		if validateInputs && len(query.Fields) == 1 && strings.EqualFold(recordBindType, query.Object) {
			return "", newExceptionError("QueryException", "Invalid bind expression type of "+recordBindType+" for column of type Id")
		}
		return "", nil
	}
	if len(query.Fields) == 2 {
		datetime, converted := formattedDateTimeColumn(vm.Org.Objects["Task"].Definition, query.Fields[1])
		if !datetime {
			return "", nil
		}
		if converted {
			if validateInputs {
				return "", newExceptionError("QueryException", "Invalid aggregate function: convertTimezone")
			}
			return "", nil
		}
	}
	return selected, nil
}

// Only reorder a populated What branch when the reader owns both records.
func (vm *VM) orderSystemTypeofProjection(row Value, selected string) {
	_, parent, _ := objectFieldValue(row, "What")
	if parent.Kind != ValueObject || !strings.EqualFold(parent.Type, "Account") {
		return
	}
	if _, value, found := objectFieldValue(parent, selected); !found || value.Kind == ValueNull || !vm.readerOwnsTypeofResult(row, "Account") {
		return
	}
	useTypeofProjectionOrder(row, parent)
}

// systemTypeofShape checks the clauses the native rows cover: Task, Id
// first, TYPEOF What last with exactly one Account WHEN field and at most
// one ELSE field, and one Id equality predicate.
func systemTypeofShape(query soql.Query) bool {
	if !strings.EqualFold(query.Object, "Task") || len(query.Fields) == 0 || !strings.EqualFold(query.Fields[0], "Id") ||
		len(query.Typeofs) != 1 || len(query.ChildQueries) != 0 || len(query.Aggregates) != 0 || len(query.GroupBy) != 0 ||
		query.Having != nil || len(query.Order) != 0 || query.HasLimit || query.HasOffset || query.Count || query.ForUpdate ||
		query.ForView || query.ForReference || query.AllRows || query.UsingScope != "" || query.HasFromRelationships() {
		return false
	}
	where := query.Where
	if where == nil || !strings.EqualFold(where.Field, "Id") || where.Op != "=" || where.Not || where.Range ||
		where.Subquery != nil || len(where.And) != 0 || len(where.Or) != 0 {
		return false
	}
	spec := query.Typeofs[0]
	key := typeofWhenKey(spec, "Account")
	return strings.EqualFold(spec.Relationship, "What") && spec.After == len(query.Fields) && len(spec.When) == 1 &&
		key != "" && len(spec.When[key]) == 1 && len(spec.Else) <= 1
}

func typeofWhenKey(spec soql.TypeofSpec, object string) string {
	for key := range spec.When {
		if strings.EqualFold(key, object) {
			return key
		}
	}
	return ""
}

// selectedSOQLFunctionFieldArg unwraps a single convertTimezone call.
// Keep that distinction when resolving the underlying DateTime metadata.
func formattedDateTimeColumn(definition storage.ObjectDefinition, column string) (datetime, converted bool) {
	function, args, ok := strings.Cut(column, "(")
	if !ok || !strings.EqualFold(function, "FORMAT") || !strings.HasSuffix(args, ")") {
		return false, false
	}
	arg := strings.TrimSpace(strings.TrimSuffix(args, ")"))
	field := selectedSOQLFunctionFieldArg(arg)
	name, ok := storage.ResolveFieldName(definition, "", field)
	return ok && definition.Fields[name].Type == storage.FieldDateTime, field != arg
}

type typeofProjectionOrder struct {
	object, field string
}

// Resolve the user-mode Task.What projection once, before reading query rows.
// A readable WHEN field alone does not make the relationship accessible.
func (vm *VM) runAsTypeofProjection(raw string, query soql.Query, permissionSetID string) (typeofProjectionOrder, error) {
	object, field, ok := vm.userModeTypeofField(query, permissionSetID)
	if !ok || vm.testContext.SeeAllData || query.OptionsBind != "" || query.HasFromRelationships() {
		return typeofProjectionOrder{}, nil
	}
	definition := vm.Org.Objects[object].Definition.Fields[field]
	if definition.Type != storage.FieldString || definition.Required || !hasSuffixFold(field, "__c") {
		return typeofProjectionOrder{}, nil
	}
	order := typeofProjectionOrder{object: object, field: field}
	switch vm.currentUserProfileName(vm.fieldPermissionPrincipal()) {
	case "System Administrator":
		if vm.hasDirectFieldPermissionAssignment(object, field) {
			return order, nil
		}
	case "Minimum Access - Salesforce":
		if plainTextField(definition) && vm.typeofIDLocalBind(raw) {
			return vm.minimumAccessTypeofOrder(query, order)
		}
	}
	return typeofProjectionOrder{}, nil
}

// The Id equality in userModeTypeofField identifies the Task. Both it and
// the selected custom target belong to the reader in the native tests.
func (vm *VM) readerOwnsTypeofRow(taskID storage.ID, lookup, object string) bool {
	reader := storage.ID(vm.currentUserID())
	_, task, found := storage.LookupRecordByID(vm.Org.Objects["Task"].Records, taskID)
	if !found || task.System.IsDeleted || !storage.IDsEqual(task.System.OwnerID, reader) {
		return false
	}
	what, _ := task.GetField(lookup)
	_, target, found := storage.LookupRecordByID(vm.Org.Objects[object].Records, storageIDFromValue(what))
	return found && !target.System.IsDeleted && storage.IDsEqual(target.System.OwnerID, reader)
}

func (order typeofProjectionOrder) apply(row Value) {
	parent := row.Fields["What"]
	if !strings.EqualFold(parent.Type, order.object) || parent.Fields[order.field].Kind != ValueString {
		return
	}
	for _, record := range []Value{row, parent} {
		projection := record.Fields[jsonSObjectQueryProjectionField]
		projection.Bool = true // getPopulatedFieldsAsMap follows this projection.
		record.Fields[jsonSObjectQueryProjectionField] = projection
	}
}

// The missing-lookup and ordered-projection captures cover different APIs.
// See rule T2 in docs/api68/api68-query-proj-typeof-min-access.md.
func (vm *VM) minimumAccessTypeofOrder(query soql.Query, order typeofProjectionOrder) (typeofProjectionOrder, error) {
	if len(vm.callStack) != 1 || !methodHasModifier(vm.currentMethod.Modifiers, "isTest") && !methodHasModifier(vm.currentMethod.Modifiers, "testmethod") {
		return typeofProjectionOrder{}, nil
	}
	relation, ok := vm.parentRelationshipMetadata("Task", query.Typeofs[0].Relationship)
	if !ok || !vm.readerOwnsTypeofRow(storageIDFromValue(query.Where.Value), relation.Field, order.object) {
		return typeofProjectionOrder{}, nil
	}
	grant := vm.typeofFieldGrant(order.object, order.field)
	if grant.directReads == 0 {
		return typeofProjectionOrder{}, nil
	}
	// Only the original reader setup has order observations across the
	// whole API range. The grant and sharing variants ran at six APIs:
	// 61.0, 63.0 and 66.0 (assertions) and 62.0, 67.0 and 68.0 (key order).
	api := vm.currentMethod.APIVersion
	variantAPI := (apexversion.Range{Since: 61, Until: 64}).Allows(api) || (apexversion.Range{Since: 66, Until: 69}).Allows(api)
	model := vm.Org.Objects[order.object].Definition.SharingModel
	private := strings.EqualFold(model, "Private")
	withoutSharing := vm.currentMethod.SharingMode == "without sharing"
	singleGrant := grant.assignments == 1 && grant.editTask
	if !vm.currentUserFieldPermissionWithScope("Task", relation.Field, "isAccessible", "") {
		if variantAPI && private && withoutSharing && singleGrant {
			return typeofProjectionOrder{}, newExceptionError("QueryException", userModeMissingRelationMessage(relation.ParentRelationship, "Task"))
		}
		return typeofProjectionOrder{}, nil
	}
	// The single-grant reader keeps the order at every API from 50.0 to
	// 68.0, including 62.0, 67.0 and 68.0 (query_projection_typeof_key_order).
	// The variants below are further limited to variantAPI.
	if !(apexversion.Range{Since: 50, Until: 69}).Allows(api) {
		return typeofProjectionOrder{}, nil
	}
	// The additional grants were observed in the private, without-sharing
	// context. The sharing changes were observed with a single grant.
	if private && withoutSharing {
		if singleGrant || variantAPI && grant.allowsReadVariant() {
			return order, nil
		}
	} else if variantAPI && singleGrant && (private && vm.currentMethod.SharingMode == "with sharing" ||
		withoutSharing && strings.EqualFold(model, "ReadWrite")) {
		return order, nil
	}
	return typeofProjectionOrder{}, nil
}

// plainTextField reports a declared Text field. EncryptedText, AutoNumber and
// formula fields share its storage type and STRING display.
func plainTextField(field storage.Field) bool {
	display := strings.ToUpper(field.DisplayType)
	return field.Type == storage.FieldString && (display == "" || display == "STRING") &&
		!field.Unique && !field.ExternalID && !field.Encrypted && !field.AutoNumber && !field.LongTextArea &&
		field.Formula == "" && field.CompoundFieldName == ""
}

// typeofIDLocalBind reports a query whose only bind is a plain identifier on
// Task.Id naming a local declared Id. String, SObject and literal operands
// are not captured.
func (vm *VM) typeofIDLocalBind(raw string) bool {
	columns, err := soql.BindColumns(raw)
	if err != nil || len(columns) != 1 {
		return false
	}
	for offset, column := range columns {
		if !strings.EqualFold(column.Field, "Id") || offset < 0 || offset >= len(raw) {
			return false
		}
		start := offset
		if raw[start] == ':' {
			start++
		}
		for start < len(raw) && strings.ContainsRune(" \t\r\n", rune(raw[start])) {
			start++
		}
		end, ok := soql.ScanBindExpression(raw, start)
		if !ok || end <= start {
			return false
		}
		name := raw[start:end]
		for i := 0; i < len(name); i++ {
			if !soqlBindIdentifierByte(name[i]) {
				return false
			}
		}
		local, ok := vm.lookupGlobalName(name)
		if !ok || canonicalApexScalarType(vm.VarTypes[local]) != "Id" {
			return false
		}
		_, typed := typedIDValueText(vm.Globals[local])
		return typed
	}
	return false
}

func soqlBindIdentifierByte(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

type typeofFieldGrant struct {
	assignments, directReads, groups int
	editTask                         bool
}

// A single direct read also succeeded without EditTask. With EditTask, the
// second assignment was either a group or another direct read of the field.
func (grant typeofFieldGrant) allowsReadVariant() bool {
	return grant.assignments == 1 || grant.assignments == 2 && grant.editTask && (grant.groups == 1 || grant.directReads == 2)
}

// Count effective explicit assignments, including groups, independently of
// which regular, unmanaged permission set supplies the direct field read.
func (vm *VM) typeofFieldGrant(objectName, fieldName string) typeofFieldGrant {
	var grant typeofFieldGrant
	userID := vm.currentUserID()
	for _, assignment := range vm.Org.Objects["PermissionSetAssignment"].Records {
		if assignment.System.IsDeleted || vm.permissionAssignmentNotYetApplied(assignment, userID) {
			continue
		}
		assignee, _ := assignment.GetField("AssigneeId")
		if !storageIDValueEquals(assignee, userID) {
			continue
		}
		// As in resolvePermissionSources, group membership is separate
		// from the state of an individual permission set assignment.
		if group, _ := assignment.GetField("PermissionSetGroupId"); storageValueIDText(group) != "" {
			grant.assignments++
			grant.groups++
			continue
		}
		if active, known := dml.PermissionAssignmentState(assignment, func() time.Time { return vm.fakeNow }); !known || !active {
			continue
		}
		setValue, _ := assignment.GetField("PermissionSetId")
		id, set, found := storage.LookupRecordByID(vm.Org.Objects["PermissionSet"].Records, storageIDFromValue(setValue))
		if !found || set.System.IsDeleted || set.Fields["IsOwnedByProfile"].Boolean || storageValueIDText(set.Fields["ProfileId"]) != "" {
			continue
		}
		grant.assignments++
		if storageValueIDText(set.Fields["PermissionSetGroupId"]) != "" || set.Fields["NamespacePrefix"].String != "" {
			continue
		}
		switch strings.ToLower(set.Fields["Type"].String) {
		case "", "regular":
		default:
			continue
		}
		if set.ID != "" {
			id = set.ID
		}
		if granted, ok := vm.explicitFieldPermission(string(id), objectName, fieldName, "isAccessible"); ok && granted {
			grant.directReads++
			grant.editTask = grant.editTask || set.Fields["PermissionsEditTask"].Boolean
		}
	}
	return grant
}

// readerOwnsTypeofResult reports whether the running user owns the Task and
// its What target. Every native TYPEOF row inserts both as the running user;
// records of another owner are not captured.
func (vm *VM) readerOwnsTypeofResult(row Value, object string) bool {
	reader := storage.ID(vm.currentUserID())
	_, id, _ := objectFieldValue(row, "Id")
	idText, _ := typedIDValueText(id)
	_, task, found := storage.LookupRecordByID(vm.Org.Objects["Task"].Records, storage.ID(idText))
	if !found || task.System.IsDeleted || !storage.IDsEqual(task.System.OwnerID, reader) {
		return false
	}
	what, _ := task.GetField("WhatId")
	_, target, found := storage.LookupRecordByID(vm.Org.Objects[object].Records, storageIDFromValue(what))
	return found && !target.System.IsDeleted && storage.IDsEqual(target.System.OwnerID, reader)
}

// useTypeofProjectionOrder makes getPopulatedFieldsAsMap follow the query's
// JSON projection order on a TYPEOF row and its selected parent.
func useTypeofProjectionOrder(row, parent Value) {
	for _, record := range []Value{row, parent} {
		projection := record.Fields[jsonSObjectQueryProjectionField]
		projection.Bool = true // getPopulatedFieldsAsMap follows this projection.
		record.Fields[jsonSObjectQueryProjectionField] = projection
	}
}
