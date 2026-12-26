package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func plainTextNameField(definition storage.ObjectDefinition) bool {
	name, ok := definition.Fields["Name"]
	return ok && strings.EqualFold(definition.Metadata["nameFieldType"], "Text") && name.Type == storage.FieldString && strings.EqualFold(name.DisplayType, "STRING") && name.Formula == "" && !name.AutoNumber
}

// The captured rows capture the same flat USER_MODE denial
// map at 59/62/67/68. C138_FIELD_*/OBJECT_* bracket named-route answers at
// every API 59-67; the same rule therefore covers 59-68. Anonymous twins reject
// runAs. Documented USER_MODE access details also cover the narrowly admitted
// ordered four-field projection below; its exact native maps remain pending.
// The whole-query scan (user_mode_access_scan.go) now runs at API 50 to 68.
// The shape-gated checks here still run before it at API 50 to 61, for the
// details route and for scoped permissions.
func (vm *VM) userModeInaccessibleDenial(query soql.Query, permissionSetID string) error {
	if (apexversion.Range{Since: 62, Until: 69}).Allows(vm.currentMethod.APIVersion) {
		// Native rows for 104 query shapes (user_mode_inaccessible_shapes) show
		// one general rule at API 62 to 68, applied by userModeAccessScanError
		// in enforceSOQLSecurity. Only the child-to-parent lookup row, which
		// the scan does not model, is checked here.
		if vm.testContext == nil || vm.testContext.RunAsDepth == 0 || permissionSetID != "" || !strings.EqualFold(query.SecurityMode, "USER_MODE") {
			return nil
		}
		if objectName, field, relationship, denied := vm.userModeInaccessibleChildLookup(query, permissionSetID); denied {
			return userModeFieldExceptionMessage(objectName, []string{field}, soql.MissingRelationshipMessage(relationship, "FROM part of query call"))
		}
		return nil
	}
	if objectName, field, denied := vm.userModeInaccessibleTypeofField(query, permissionSetID); denied {
		return userModeFieldException(objectName, []string{field}, false)
	}
	if objectName, field, relationship, denied := vm.userModeInaccessibleChildLookup(query, permissionSetID); denied {
		return userModeFieldExceptionMessage(objectName, []string{field}, soql.MissingRelationshipMessage(relationship, "FROM part of query call"))
	}
	objectName, fields, objectDenied := vm.userModeInaccessibleDeniedFields(query, permissionSetID)
	if len(fields) == 0 {
		return nil
	}
	return userModeFieldException(objectName, fields, objectDenied)
}

// A captured USER_MODE child query rejects an inaccessible child-to-parent
// lookup, even when the lookup was omitted from the child SELECT list.
// APIs 62–67 keep the 050b shape conditions. APIs 50–61 and 68 add the
// conditions of the only native rows that record the lookup entry there
// (capturedChildLookupShape; rule C1 in
// docs/api68/api68-query-proj-child-lookup.md).
func (vm *VM) userModeInaccessibleChildLookup(query soql.Query, permissionSetID string) (string, string, string, bool) {
	widened := !(apexversion.Range{Since: 62, Until: 68}).Allows(vm.currentMethod.APIVersion)
	if vm.Org == nil || vm.testContext == nil || vm.testContext.RunAsDepth == 0 || permissionSetID != "" ||
		!(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion) || !strings.EqualFold(query.SecurityMode, "USER_MODE") ||
		len(query.Fields) != 1 || !strings.EqualFold(query.Fields[0], "Id") || len(query.ChildQueries) != 1 || len(query.Typeofs) != 0 ||
		len(query.Aggregates) != 0 || len(query.GroupBy) != 0 || query.Having != nil || len(query.Order) != 0 || query.HasLimit || query.HasOffset ||
		query.ForUpdate || query.ForView || query.ForReference || query.AllRows || query.UsingScope != "" {
		return "", "", "", false
	}
	where := query.Where
	if where == nil || !strings.EqualFold(where.Field, "Id") || where.Op != "=" || where.Not || where.Range || where.Subquery != nil || len(where.And) != 0 || len(where.Or) != 0 {
		return "", "", "", false
	}
	child := query.ChildQueries[0]
	if len(child.Query.Fields) != 2 || !strings.EqualFold(child.Query.Fields[0], "Id") || !strings.EqualFold(child.Query.Fields[1], "Name") ||
		child.Query.Where != nil || child.Query.HasLimit || child.Query.HasOffset || len(child.Query.ChildQueries) != 0 || len(child.Query.Typeofs) != 0 {
		return "", "", "", false
	}
	if widened && !vm.capturedChildLookupShape(where.Value, child) {
		return "", "", "", false
	}
	parent, ok := vm.resolveObjectName(query.Object)
	if !ok || !vm.currentUserObjectPermissionWithScope(parent, "isAccessible", "") {
		return "", "", "", false
	}
	childName := vm.childRelationshipLookup(parent, child.Relationship).ChildType
	state, ok := vm.Org.Objects[childName]
	if !ok || !vm.currentUserObjectPermissionWithScope(childName, "isAccessible", "") {
		return "", "", "", false
	}
	for _, relation := range state.Definition.Relations {
		if relation.Field != "" && relation.ChildRelationship != "" && relationshipTargetsObject(relation, parent) &&
			vmRelationshipNameMatches(vm.soqlExecutionNamespace(), relation.ChildRelationship, child.Relationship) &&
			(!widened || exactCustomChildRelationship(relation.ChildRelationship, child.Relationship)) &&
			!vm.currentUserFieldPermissionWithScope(childName, relation.Field, "isAccessible", "") {
			return childName, relation.Field, child.Relationship, true
		}
	}
	return "", "", "", false
}

// capturedChildLookupShape holds the conditions under which native rows record
// the denied child lookup in getInaccessibleFields() at APIs 50–61 and 68
// (c11sharing_child_denied/org.tsv:4-6): Database.query run directly in the
// saved test method (not a helper or utility), the child subquery after the
// outer Id, a child subquery with no ORDER BY, GROUP BY, aggregate or FOR
// clause, and an Id predicate bound to a null, String or Id value. Inline
// SOQL (query_projection_child/org.tsv:93), child ORDER BY (:106), the child
// first (:119) and helpers (:210) record only the diagnostic and keep the
// 050b empty field map. A record bind fails earlier as an invalid bind
// (:158-170, dynamicRecordBindIDColumnError).
func (vm *VM) capturedChildLookupShape(value storage.Value, child soql.ChildQuery) bool {
	entry := vm.testExecutionEntry
	if vm.dynamicSOQLBindRoute != "Database.query" || entry == nil || !strings.EqualFold(vm.currentClass, entry.className) ||
		len(vm.callStack) != entry.depth || child.After != 1 {
		return false
	}
	inner := child.Query
	if len(inner.Order) != 0 || inner.OrderBy != "" || len(inner.GroupBy) != 0 || inner.Having != nil || len(inner.Aggregates) != 0 ||
		inner.ForUpdate || inner.ForView || inner.ForReference || inner.AllRows || inner.UsingScope != "" {
		return false
	}
	name, bound := strings.CutPrefix(string(value.ID), ":")
	if value.Kind != storage.ValueID || !bound {
		return true
	}
	bind, err := vm.lookupSOQLBind(name)
	if err != nil {
		return false
	}
	switch bind.Kind {
	case ValueNull, ValueString:
		return true
	case ValueObject:
		return strings.EqualFold(bind.Type, "Id") || strings.EqualFold(bind.Type, "String")
	}
	return false
}

// dynamicRecordBindIDColumnError rejects a custom record bound to the Id
// predicate of a one-argument Database.query before the query runs.
// NATIVE invalid-record-bind query_projection_child/org.tsv:158-170 istest
// 50.0-61.0 and 68.0: in a saved test inside System.runAs, a USER_MODE query
// with a child subquery and the single predicate `Id = :record`, where the
// record is of the queried custom object, fails with "Invalid bind expression
// type of <object> for column of type Id". APIs 62-67, standard objects,
// queries without a child subquery, other predicates and other routes have no
// row and keep their existing result.
//
//	NATIVE invalid-record-bind child_lookup_api68_routes/org.tsv:7-8 istest 68.0 (sharing keywords, API 68 trigger)
//	NATIVE invalid-record-bind child_lookup_api68_routes/org.tsv:9-12 istest 50.0 62.0 67.0 68.0 (helpers at 60.0 and 68.0)
//	NATIVE invalid-record-bind child_lookup_api68_routes/org.tsv:13-24 istest 50.0 55.0 61.0 68.0 (readable lookup,
//	runAs of the current user, query shapes, SObject variable, unsaved record)
func (vm *VM) dynamicRecordBindIDColumnError(raw string) error {
	api := vm.currentMethod.APIVersion
	if vm.Org == nil || vm.testContext == nil || vm.testContext.RunAsDepth == 0 ||
		!((apexversion.Range{Since: 50, Until: 62}).Allows(api) || (apexversion.Range{Since: 68, Until: 69}).Allows(api)) {
		return nil
	}
	query, err := vm.parseSOQLAt(raw)
	if err != nil || !strings.EqualFold(query.SecurityMode, "USER_MODE") || len(query.ChildQueries) == 0 {
		return nil
	}
	where := query.Where
	if where == nil || !strings.EqualFold(where.Field, "Id") || where.Op != "=" || where.Not || where.Range || where.Subquery != nil ||
		len(where.And) != 0 || len(where.Or) != 0 {
		return nil
	}
	name, bound := strings.CutPrefix(string(where.Value.ID), ":")
	if where.Value.Kind != storage.ValueID || !bound {
		return nil
	}
	value, err := vm.lookupSOQLBind(name)
	if err != nil || value.Kind != ValueObject {
		return nil
	}
	parent, ok := vm.resolveObjectName(query.Object)
	record, known := vm.resolveObjectName(value.Type)
	if !ok || !known || !strings.EqualFold(parent, record) || !isCustomSchemaName(parent) {
		return nil
	}
	for _, child := range query.ChildQueries {
		childObject, found := vm.soqlChildRelationshipObject(parent, child.Relationship)
		if !found {
			continue
		}
		if canonical, resolved := vm.resolveObjectName(childObject); resolved {
			childObject = canonical
		}
		relation, denied := vm.childRelationshipUnreadableLookup(parent, childObject, child.Relationship)
		if relation.ChildRelationship == "" || exactCustomChildRelationship(relation.ChildRelationship, child.Relationship) {
			continue
		}
		// NATIVE relationship-before-bind child_lookup_api68_routes/org.tsv:17-20
		// istest 50.0 55.0 61.0 68.0 (relationshipNoSuffix): a custom child
		// relationship written without __r over the unreadable lookup fails
		// as a relationship the query does not understand, with no field
		// entry, before the bind is checked. A readable lookup has no row and
		// keeps the merge-base result.
		if !denied {
			return nil
		}
		return newExceptionError("QueryException", soql.MissingRelationshipMessage(child.Relationship, "FROM part of query call"))
	}
	return newExceptionError("QueryException", "Invalid bind expression type of "+record+" for column of type Id")
}

// exactCustomChildRelationship reports whether the query names the declared
// custom child relationship with its __r suffix and no other namespace.
func exactCustomChildRelationship(declared, written string) bool {
	if !hasSuffixFold(declared, "__r") {
		declared += "__r"
	}
	return strings.EqualFold(declared, written)
}

// Captured Task.What custom-object TYPEOF queries reject an inaccessible WHEN
// projection with the target object and field in the exception details.
func (vm *VM) userModeInaccessibleTypeofField(query soql.Query, permissionSetID string) (string, string, bool) {
	object, field, ok := vm.userModeTypeofField(query, permissionSetID)
	if ok && !vm.currentUserFieldPermissionWithScope(object, field, "isAccessible", "") {
		return object, field, true
	}
	return "", "", false
}

func (vm *VM) userModeTypeofField(query soql.Query, permissionSetID string) (string, string, bool) {
	if vm.Org == nil || vm.testContext == nil || vm.testContext.RunAsDepth == 0 || permissionSetID != "" ||
		!(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion) || !strings.EqualFold(query.SecurityMode, "USER_MODE") ||
		!strings.EqualFold(query.Object, "Task") || len(query.Fields) != 1 || !strings.EqualFold(query.Fields[0], "Id") ||
		len(query.Typeofs) != 1 || len(query.ChildQueries) != 0 || len(query.Aggregates) != 0 || len(query.GroupBy) != 0 || query.Having != nil || len(query.Order) != 0 ||
		query.HasLimit || query.HasOffset || query.ForUpdate || query.ForView || query.ForReference || query.AllRows || query.UsingScope != "" {
		return "", "", false
	}
	where := query.Where
	if where == nil || !strings.EqualFold(where.Field, "Id") || where.Op != "=" || where.Not || where.Range || where.Subquery != nil || len(where.And) != 0 || len(where.Or) != 0 {
		return "", "", false
	}
	spec := query.Typeofs[0]
	if !strings.EqualFold(spec.Relationship, "What") || len(spec.When) != 1 || len(spec.Else) != 0 {
		return "", "", false
	}
	for name, fields := range spec.When {
		objectName, ok := vm.resolveObjectName(name)
		if !ok || len(fields) != 1 || !strings.HasSuffix(strings.ToLower(objectName), "__c") ||
			!strings.EqualFold(vm.Org.Objects[objectName].Definition.Metadata["enableActivities"], "true") ||
			!vm.currentUserObjectPermissionWithScope(objectName, "isAccessible", "") {
			return "", "", false
		}
		definition := vm.Org.Objects[objectName].Definition
		field, ok := storage.ResolveFieldName(definition, vm.soqlExecutionNamespace(), fields[0])
		return objectName, field, ok
	}
	return "", "", false
}

func userModeFieldException(objectName string, fields []string, objectDenied bool) error {
	message := soql.MissingColumnMessage(fields[0], objectName)
	if objectDenied {
		message = soql.MissingObjectMessage(objectName)
	}
	return userModeFieldExceptionMessage(objectName, fields, message)
}

func userModeFieldExceptionMessage(objectName string, fields []string, message string) error {
	values := make([]Value, len(fields))
	for i, field := range fields {
		values[i] = String(field)
	}
	set := Set(values...)
	set.Type = "Set<String>"
	inaccessible := Map()
	inaccessible.Type = "Map<String,Set<String>>"
	key := String(objectName)
	inaccessible.Coll.GetMap()[mapKey(key)] = set
	inaccessible.Coll.GetMapKeys()[mapKey(key)] = key
	exception := Object("QueryException")
	exception.Fields["message"] = String(message)
	exception.Fields["__inaccessibleFields"] = inaccessible
	return &apexThrowError{value: exception}
}

// Selecting the details route must not change execution of readable queries.
// This shared predicate allocates no Apex values and applies the same captured
// permission/shape checks as exception construction.
func (vm *VM) userModeInaccessibleDeniedFields(query soql.Query, permissionSetID string) (string, []string, bool) {
	if vm.testContext == nil || vm.testContext.RunAsDepth == 0 || permissionSetID != "" ||
		!strings.EqualFold(query.SecurityMode, "USER_MODE") {
		return "", nil, false
	}
	projection := vm.userModeInaccessibleProjectionQuery(query)
	expanded := apexversion.AtLeast(vm.currentMethod.APIVersion, 62) && vm.userModeInaccessibleExpandedIDQuery(query)
	single := (apexversion.Range{Since: 62, Until: 68}).Allows(vm.currentMethod.APIVersion) && vm.userModeInaccessibleSingleFieldQuery(query, permissionSetID)
	if !projection && !expanded && !single && !vm.userModeInaccessibleFlatIDQuery(query) {
		return "", nil, false
	}
	if !(apexversion.Range{Since: 59, Until: 69}).Allows(vm.currentMethod.APIVersion) {
		return "", nil, false
	}
	if projection && apexversion.Before(vm.currentMethod.APIVersion, 62) {
		return "", nil, false // Preserve the older captured flat-query boundary.
	}
	objectName, _ := vm.resolveObjectName(query.Object) // Validated by the shape guards.
	objectDenied := !vm.currentUserObjectPermissionWithScope(objectName, "isAccessible", permissionSetID)
	if objectDenied && !projection && !expanded && len(query.Fields) != 2 {
		return "", nil, false // The object-denial capture projects one string field.
	}
	definition := vm.Org.Objects[objectName].Definition
	var fields []string
	selected := query.Fields[1:]
	if projection || expanded || single {
		selected = query.Fields
	}
	for _, field := range selected {
		name, ok := storage.ResolveFieldName(definition, vm.soqlExecutionNamespace(), field)
		if !ok {
			return "", nil, false
		}
		if (projection || expanded || single) && strings.EqualFold(name, "Id") {
			continue // Identity fields retain their existing readable boundary.
		}
		if objectDenied || !vm.currentUserFieldPermissionWithScope(objectName, name, "isAccessible", permissionSetID) {
			fields = append(fields, name)
		} else if !projection && !expanded && !single {
			return "", nil, false // Mixed readable/denied projections have no native row.
		}
	}
	return objectName, fields, objectDenied
}

// C11 Q5 and corrected Q14 capture direct single-field denials for a
// readable object with an identity equality or membership predicate.
func (vm *VM) userModeInaccessibleSingleFieldQuery(query soql.Query, permissionSetID string) bool {
	if vm.Org == nil || len(query.Fields) != 1 || len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 ||
		len(query.Aggregates) != 0 || len(query.GroupBy) != 0 || query.Having != nil || len(query.Order) != 0 ||
		query.HasLimit || query.HasOffset || query.ForUpdate || query.ForView || query.ForReference || query.AllRows || query.UsingScope != "" || query.Count {
		return false
	}
	where := query.Where
	if where == nil || !strings.EqualFold(where.Field, "Id") || (where.Op != "=" && !strings.EqualFold(where.Op, "IN")) ||
		where.Not || len(where.And) != 0 || len(where.Or) != 0 || where.Range || where.Subquery != nil {
		return false
	}
	objectName, ok := vm.resolveObjectName(query.Object)
	if !ok || !vm.currentUserObjectPermissionWithScope(objectName, "isAccessible", permissionSetID) {
		return false
	}
	definition := vm.Org.Objects[objectName].Definition
	name, ok := storage.ResolveFieldName(definition, vm.soqlExecutionNamespace(), query.Fields[0])
	if !ok {
		return false
	}
	return definition.Fields[name].Type == storage.FieldString || definition.Fields[name].Type == storage.FieldDecimal
}

// USER_MODE reports the full set of access errors, rather than only the first
// denied projection (Salesforce Secure Coding Guide, CRUD/FLS protection).
// Admit only four flat fields, one scalar identity membership condition, and
// one ascending text-field ordering. Field types and permissions come from
// schema/permission metadata, never from application or field names.
// Exact native maps, order-clause denials and API63 helper twins are pending in
// apextest/testdata/conformance/user_mode_projection_pending.json.
func (vm *VM) userModeInaccessibleProjectionQuery(query soql.Query) bool {
	if vm.Org == nil || len(query.Fields) != 4 || len(query.Order) != 1 || query.Order[0].Desc ||
		(query.Order[0].Nulls != "" && !strings.EqualFold(query.Order[0].Nulls, "FIRST")) ||
		len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 || len(query.Aggregates) != 0 || len(query.GroupBy) != 0 ||
		query.Having != nil || query.HasLimit || query.HasOffset || query.ForUpdate || query.ForView ||
		query.ForReference || query.AllRows || query.UsingScope != "" || query.Count {
		return false
	}
	where := query.Where
	if where == nil || !strings.EqualFold(where.Field, "Id") || !strings.EqualFold(where.Op, "IN") ||
		where.Not || len(where.And) != 0 || len(where.Or) != 0 || where.Range || where.Subquery != nil {
		return false
	}
	objectName, ok := vm.resolveObjectName(query.Object)
	if !ok {
		return false
	}
	definition := vm.Org.Objects[objectName].Definition
	identity, text, number, date := 0, 0, 0, 0
	orderedText := false
	seen := make(map[string]bool, len(query.Fields))
	for _, field := range query.Fields {
		if strings.ContainsAny(field, ". ()\t\r\n") {
			return false
		}
		name, known := storage.ResolveFieldName(definition, vm.soqlExecutionNamespace(), field)
		if !known || seen[name] {
			return false
		}
		seen[name] = true
		if strings.EqualFold(name, "Id") {
			identity++
			continue
		}
		switch definition.Fields[name].Type {
		case storage.FieldString:
			text++
			orderedText = orderedText || strings.EqualFold(query.Order[0].Field, name)
		case storage.FieldDecimal:
			number++
		case storage.FieldDate:
			date++
		default:
			return false
		}
	}
	return identity == 1 && number == 1 && orderedText && (text == 2 && date == 0 || text == 1 && date == 1)
}

// USER_MODE exposes all FLS errors through getInaccessibleFields. Keep the
// additional route limited to flat Id-IN queries with two to four scalar
// projections and at most one selected sort field. Relationships, aggregates,
// other predicates and scoped permissions retain their existing routes.
func (vm *VM) userModeInaccessibleExpandedIDQuery(query soql.Query) bool {
	if vm.Org == nil || len(query.Fields) < 2 || len(query.Fields) > 4 ||
		len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 || len(query.Aggregates) != 0 || len(query.GroupBy) != 0 ||
		query.Having != nil || len(query.Order) > 1 || query.HasLimit || query.HasOffset ||
		query.ForUpdate || query.ForView || query.ForReference || query.AllRows || query.UsingScope != "" || query.Count {
		return false
	}
	where := query.Where
	if where == nil || !strings.EqualFold(where.Field, "Id") || !strings.EqualFold(where.Op, "IN") ||
		where.Not || len(where.And) != 0 || len(where.Or) != 0 || where.Range || where.Subquery != nil {
		return false
	}
	objectName, ok := vm.resolveObjectName(query.Object)
	if !ok {
		return false
	}
	definition := vm.Org.Objects[objectName].Definition
	hasID := false
	sortSelected := query.OrderBy == ""
	for _, field := range query.Fields {
		if strings.ContainsAny(field, ". ()\t\r\n") {
			return false
		}
		name, ok := storage.ResolveFieldName(definition, vm.soqlExecutionNamespace(), field)
		if !ok {
			return false
		}
		if strings.EqualFold(name, "Id") {
			hasID = true
		} else {
			switch definition.Fields[name].Type {
			case storage.FieldString, storage.FieldPicklist, storage.FieldDate:
			default:
				return false
			}
		}
		if strings.EqualFold(name, query.OrderBy) {
			sortSelected = true
		}
		if len(query.Order) == 1 && !strings.EqualFold(query.Order[0].Field, query.OrderBy) {
			return false
		}
	}
	return hasID && sortSelected
}

func (vm *VM) userModeInaccessibleFlatIDQuery(query soql.Query) bool {
	if vm.Org == nil || len(query.Fields) < 2 || len(query.Fields) > 3 || !strings.EqualFold(query.Fields[0], "Id") ||
		len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 || len(query.Aggregates) != 0 || len(query.GroupBy) != 0 ||
		query.Having != nil || len(query.Order) != 0 || query.OrderBy != "" || query.HasLimit || query.HasOffset ||
		query.ForUpdate || query.ForView || query.ForReference || query.AllRows || query.UsingScope != "" || query.Count {
		return false
	}
	where := query.Where
	if where == nil || !strings.EqualFold(where.Field, "Id") || where.Op != "=" ||
		where.Not || len(where.And) != 0 || len(where.Or) != 0 || where.Range || where.Subquery != nil {
		return false
	}
	objectName, ok := vm.resolveObjectName(query.Object)
	if !ok {
		return false
	}
	definition := vm.Org.Objects[objectName].Definition
	for _, field := range query.Fields[1:] {
		if strings.ContainsAny(field, ". ()\t\r\n") {
			return false
		}
		name, ok := storage.ResolveFieldName(definition, vm.soqlExecutionNamespace(), field)
		if !ok || definition.Fields[name].Type != storage.FieldString {
			return false
		}
	}
	return true
}

// The captured rows reject the single-argument Database.query SYSTEM_MODE
// suffix on the anonymous route at every captured API. Named tests 034/040
// succeed. Do not extend this boundary to queryWithBinds, handles or other APIs.
func (vm *VM) userModeInaccessibleAnonymousSystemQuery(raw string) error {
	if vm.testContext != nil || vm.currentClass != "" || vm.currentMethod.ClassName != "" || vm.currentTrigger {
		return nil
	}
	switch vm.currentMethod.APIVersion {
	case "59.0", "62.0", "67.0", "68.0":
	default:
		return nil
	}
	query, err := vm.parseSOQLAt(raw)
	if err != nil || !strings.EqualFold(query.SecurityMode, "SYSTEM_MODE") || !(vm.userModeInaccessibleFlatIDQuery(query) || vm.anonymousSystemProjectionDenied(query)) {
		return nil
	}
	return newExceptionError("SecurityException", "Cannot use SYSTEM_MODE access level in anonymous execution of Apex.")
}
