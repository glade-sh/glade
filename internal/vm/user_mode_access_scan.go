package vm

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// A USER_MODE query by a user who cannot read some of the fields it names
// raises one QueryException. Its message names the first denied reference.
// QueryException.getInaccessibleFields() lists every denied field the query
// names, grouped by the object that owns the field. The native rows are in
// apextest/testdata/conformance/user_mode_inaccessible_shapes (API 62, 67, 68;
// static and dynamic forms agree on every shape):
//
//   - The list holds select-list fields (including aggregate arguments, date
//     functions and child subqueries), WHERE, GROUP BY, HAVING and top-level
//     ORDER BY fields, for any WHERE shape, LIMIT, OFFSET, direction and count.
//   - Message order is the select list in source order, GROUP BY, ORDER BY,
//     WHERE in source order, HAVING, then the clauses of child subqueries.
//   - A relationship path lists the denied leaf under the object that owns it.
//     A lookup the user cannot read is listed under its owner, and the message
//     reads "No such relation". A relationship through an object the user
//     cannot read lists the referenced field, Name included, under that object
//     and the message reads "Didn't understand relationship".
//   - A select-list field of an aggregate query, an aggregate argument and a
//     FORMAT argument read "Invalid field: 'F'". FORMAT arguments, ORDER BY
//     relationship paths and semi/anti-join predicates choose the message but
//     are not listed.
//   - A root object the user cannot read lists every non-Id field the query
//     names, and the message reads "sObject type is not supported".
type userModeAccessRef struct {
	message string
	// object and field list the reference in getInaccessibleFields. An empty
	// object means the reference only chooses the message.
	object, field string
}

type userModeDeferredFilters struct {
	query  soql.Query
	object string
}

type userModeAccessScan struct {
	vm       *VM
	rootName string
	// rootDenied marks a root object the user cannot read: every non-Id field
	// of the root counts as denied.
	rootDenied bool
	refs       []userModeAccessRef
	deferred   []userModeDeferredFilters
	// probe only asks whether any reference is denied. It allocates nothing,
	// so a clean query costs permission lookups and no scan state.
	probe, found bool
	// lookupOnly names the first child relationship whose lookup the user
	// cannot read at API 68 (api68ChildRelationshipLookupDenied). It decides
	// the exception only when the query names no other denied reference.
	// lookupObject and lookupField name that lookup when the query wrote the
	// exact custom relationship name.
	lookupOnly, lookupObject, lookupField string

	// writtenRoot is the root object as the query names it.
	writtenRoot string
}

// deniedObjectMessage names an object the user may not read. A component of the
// project's namespace keeps the plain name the query wrote.
//
// NATIVE GpnFld, GpnSeHier, GpnSeList, GpnSeMdt namespaced_profile_access/org.tsv
// istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) deniedObjectMessage(written, objectName string) string {
	if namespace := vm.OrgNamespace(); namespace != "" && strings.EqualFold(namespace+"__"+written, objectName) ||
		strings.EqualFold(written, objectName) && vm.projectPermissionsApply() {
		objectName = written
	}
	if (objectName == "Organization" || objectName == "Profile") && vm.newRefusals() {
		// NATIVE organization_view_setup/org.tsv OrgCapT istest 50.0, 62.0, 67.0,
		// 68.0 and limited_profile_baseline_access/org.tsv R2AccCus, R2AccMin.
		return "sObject type '" + objectName + "' is not supported."
	}
	return soql.MissingObjectMessage(objectName)
}

func (s *userModeAccessScan) add(ref userModeAccessRef) {
	if s.probe {
		s.found = true
		return
	}
	s.refs = append(s.refs, ref)
}

// userModeAccessScanError returns the USER_MODE denial for a query, or nil when
// every field it names is readable or the scan cannot classify a reference. The
// bool reports that the scan covered the whole query, child subqueries included.
func (vm *VM) userModeAccessScanError(query soql.Query, objectName string, rootDenied bool) (error, bool) {
	if vm.Org == nil || query.Count && len(query.Fields) == 1 && strings.EqualFold(query.Fields[0], "COUNT()") && query.Where == nil {
		return nil, false
	}
	var probe userModeAccessScan
	probe = userModeAccessScan{vm: vm, rootName: objectName, rootDenied: rootDenied, probe: true}
	ok := probe.query(query, objectName)
	if !probe.found {
		if ok && !rootDenied && probe.lookupOnly != "" {
			message := soql.MissingRelationshipMessage(probe.lookupOnly, "FROM part of query call")
			err := newExceptionError("QueryException", message)
			if probe.lookupField != "" {
				err = userModeFieldExceptionMessage(probe.lookupObject, []string{probe.lookupField}, message)
			}
			vm.api68ChildLookupDenial = err
			return err, true
		}
		return nil, ok
	}
	scan := &userModeAccessScan{vm: vm, rootName: objectName, writtenRoot: query.Object, rootDenied: rootDenied}
	if !scan.query(query, objectName) {
		return nil, false
	}
	if len(scan.refs) == 0 {
		return nil, true
	}
	return scan.exception(rootDenied, objectName), true
}

func (s *userModeAccessScan) exception(rootDenied bool, objectName string) error {
	message := s.refs[0].message
	if rootDenied {
		message = s.vm.deniedObjectMessage(s.writtenRoot, objectName)
	}
	objects := []string(nil)
	fields := map[string][]string{}
	seen := map[string]bool{}
	for _, ref := range s.refs {
		if ref.object == "" {
			continue
		}
		key := strings.ToLower(ref.object) + "\x00" + strings.ToLower(ref.field)
		if seen[key] {
			continue
		}
		seen[key] = true
		if _, ok := fields[ref.object]; !ok {
			objects = append(objects, ref.object)
		}
		fields[ref.object] = append(fields[ref.object], ref.field)
	}
	if len(objects) == 0 {
		return newExceptionError("QueryException", message)
	}
	inaccessible := Map()
	inaccessible.Type = "Map<String,Set<String>>"
	for _, object := range objects {
		values := make([]Value, len(fields[object]))
		for i, field := range fields[object] {
			values[i] = String(field)
		}
		set := Set(values...)
		set.Type = "Set<String>"
		key := String(object)
		inaccessible.Coll.GetMap()[mapKey(key)] = set
		inaccessible.Coll.GetMapKeys()[mapKey(key)] = key
	}
	exception := Object("QueryException")
	exception.Fields["message"] = String(message)
	exception.Fields["__inaccessibleFields"] = inaccessible
	return &apexThrowError{value: exception}
}

// query scans the select list and filters of one query. It reports false when
// a child subquery cannot be resolved, so the caller keeps its existing checks.
func (s *userModeAccessScan) query(query soql.Query, objectName string) bool {
	if !s.selectList(query, objectName) {
		return false
	}
	s.filters(query, objectName, true)
	for len(s.deferred) > 0 {
		next := s.deferred[0]
		s.deferred = s.deferred[1:]
		s.filters(next.query, next.object, false)
	}
	return true
}

const (
	userModeColumn = iota
	userModeInvalidField
)

func (s *userModeAccessScan) selectList(query soql.Query, objectName string) bool {
	aggregate := len(query.Aggregates) != 0 || len(query.GroupBy) != 0
	children, typeofs := 0, 0
	emit := func(position int) bool {
		for children < len(query.ChildQueries) && query.ChildQueries[children].After <= position {
			if !s.child(objectName, query.ChildQueries[children]) {
				return false
			}
			children++
		}
		for typeofs < len(query.Typeofs) && query.Typeofs[typeofs].After <= position {
			s.typeof(query.Typeofs[typeofs])
			typeofs++
		}
		return true
	}
	for i, field := range query.Fields {
		if !emit(i) {
			return false
		}
		s.selectField(objectName, field, aggregate)
	}
	return emit(len(query.Fields) + 1)
}

func (s *userModeAccessScan) selectField(objectName, expression string, aggregate bool) {
	name, _, function := userModeSelectExpression(expression)
	if !function {
		if aggregate {
			s.path(objectName, name, userModeInvalidField, true)
		} else {
			s.path(objectName, name, userModeColumn, true)
		}
		return
	}
	column, value := userModeFunctionColumn(expression)
	if column == "" {
		return
	}
	switch {
	case value:
		// Aggregate and date functions, FORMAT(MAX(..)) included.
		s.path(objectName, column, userModeInvalidField, true)
	case strings.EqualFold(name, "toLabel") && aggregate:
		s.path(objectName, column, userModeInvalidField, true)
	case (strings.EqualFold(name, "FORMAT") || strings.EqualFold(name, "convertCurrency")) && !soql.FieldFunctionAliased(expression):
		// Without an alias the answer is the plain field's (user_mode_access_modes
		// Ag7Path f_noal, Ag7Mc c_bare and f_ownbare).
		s.path(objectName, column, userModeColumn, true)
	case strings.EqualFold(name, "FORMAT"), strings.EqualFold(name, "toLabel"), strings.EqualFold(name, "convertCurrency"):
		// The field itself is not listed, a lookup on the way to it is
		// (Ag7Path f_num, f_dl, f_x, l_pick, l_dl;
		// Ag7Mc c_cur, c_own, l_own).
		s.pathListed(objectName, column, userModeInvalidField, userModeListing{lookup: true})
	}
}

// userModeFunctionColumn unwraps nested functions down to the column they
// read. value reports an aggregate or date function among them. A function of
// several arguments has no column.
func userModeFunctionColumn(expression string) (column string, value bool) {
	for {
		name, argument, function := userModeSelectExpression(expression)
		if !function {
			if strings.ContainsAny(name, "(),") {
				return "", false
			}
			return name, value
		}
		value = value || userModeValueFunction(name)
		if argument == "" {
			return "", false
		}
		if !strings.Contains(argument, "(") && strings.Contains(argument, ",") {
			return "", false
		}
		expression = argument
	}
}

// userModeValueFunction reports an aggregate or date function, whose argument
// is a field the query reads.
func userModeValueFunction(name string) bool {
	switch strings.ToUpper(name) {
	case "COUNT", "SUM", "MIN", "MAX", "AVG", "COUNT_DISTINCT",
		"CALENDAR_MONTH", "CALENDAR_QUARTER", "CALENDAR_YEAR", "DAY_IN_MONTH", "DAY_IN_WEEK", "DAY_IN_YEAR", "DAY_ONLY",
		"FISCAL_MONTH", "FISCAL_QUARTER", "FISCAL_YEAR", "HOUR_IN_DAY", "WEEK_IN_MONTH", "WEEK_IN_YEAR":
		return true
	}
	return false
}

// userModeSelectExpression splits a select-list entry into its field or
// function name, the single function argument, and whether it is a function.
func userModeSelectExpression(expression string) (name, argument string, function bool) {
	expression = strings.TrimSpace(expression)
	open := strings.IndexByte(expression, '(')
	if open < 0 {
		if space := strings.IndexAny(expression, " \t\r\n"); space >= 0 {
			expression = expression[:space]
		}
		return expression, "", false
	}
	depth, closeAt := 0, -1
	for i := open; i < len(expression) && closeAt < 0; i++ {
		switch expression[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				closeAt = i
			}
		}
	}
	if closeAt < 0 {
		return expression, "", true
	}
	return strings.TrimSpace(expression[:open]), strings.TrimSpace(expression[open+1 : closeAt]), true
}

func (s *userModeAccessScan) typeof(spec soql.TypeofSpec) {
	for _, name := range spec.WhenObjects() {
		objectName, ok := s.vm.resolveObjectName(name)
		if !ok || !s.vm.currentUserObjectPermissionWithScope(objectName, "isAccessible", "") {
			continue
		}
		for _, field := range spec.When[name] {
			s.path(objectName, field, userModeColumn, true)
		}
	}
}

func (s *userModeAccessScan) child(parent string, child soql.ChildQuery) bool {
	childObject, ok := s.vm.soqlChildRelationshipObject(parent, child.Relationship)
	if !ok {
		return false
	}
	if canonical, found := s.vm.resolveObjectName(childObject); found {
		childObject = canonical
	}
	if !s.vm.currentUserObjectPermissionWithScope(childObject, "isAccessible", "") {
		return false
	}
	if s.vm.childRelationshipLookupDenied(parent, childObject, child.Relationship) {
		// Native childsubq_nonadmin rows (APIs 50.0-66.0): a subquery over a
		// relationship whose lookup field the user cannot read is not
		// understood. The rows do not list a field, so the reference only
		// chooses the message.
		s.add(userModeAccessRef{message: soql.MissingRelationshipMessage(child.Relationship, "FROM part of query call")})
		return true
	}
	if s.lookupOnly == "" {
		if relation, denied := s.vm.api68ChildRelationshipLookupDenied(parent, childObject, child.Relationship); denied {
			if api68ChildLookupClauseCaptured(child.Query) {
				s.lookupOnly = child.Relationship
				if exactCustomChildRelationship(relation.ChildRelationship, child.Relationship) {
					s.lookupObject, s.lookupField = childObject, relation.Field
				}
			}
		}
	}
	if !s.selectList(child.Query, childObject) {
		return false
	}
	if s.probe {
		s.filters(child.Query, childObject, false)
		return !s.found
	}
	s.deferred = append(s.deferred, userModeDeferredFilters{query: child.Query, object: childObject})
	return true
}

func (s *userModeAccessScan) filters(query soql.Query, objectName string, root bool) {
	for _, group := range query.GroupBy {
		name, _ := userModeFunctionColumn(group)
		// A grouped relationship field chooses the message but is not listed;
		// a lookup on the way and an own field are (Ag7Path g_dl, g_own, g_par).
		s.pathListed(objectName, name, userModeColumn, userModeListing{own: true, lookup: true})
	}
	for _, order := range query.Order {
		name, argument, function := userModeSelectExpression(order.Field)
		if function {
			name = argument
		}
		if strings.Contains(name, ".") {
			s.path(objectName, name, userModeColumn, false)
			continue
		}
		// The secure-default Contact sort check applies to source columns.
		if !function && root && !s.rootDenied && !soql.IsAggregateOrderAlias(query, order.Field) {
			if denied := s.vm.ungrantedDefaultContactOrderField(objectName, name); denied != "" {
				s.add(userModeAccessRef{message: soql.MissingColumnMessage(name, objectName), object: objectName, field: denied})
				continue
			}
		}
		s.path(objectName, name, userModeColumn, true)
	}
	s.condition(query.Where, objectName, true)
	for _, having := range query.HavingAggregates {
		s.path(objectName, having.Field, userModeColumn, true)
	}
}

// ungrantedDefaultContactOrderField returns the canonical sort field if
// secure defaults hide it from the administrator. Native Contact sort rows
// deny ungranted text, external ID and lookup fields at APIs 67 and 68.
func (vm *VM) ungrantedDefaultContactOrderField(objectName, fieldName string) string {
	if !vm.adminStandardFLSRoute || vm.dynamicSOQLBindRoute != "Database.query" ||
		vm.testContext == nil || vm.testContext.RunAsDepth != 0 ||
		!(apexversion.Range{Since: 67, Until: 69}).Allows(vm.currentMethod.APIVersion) ||
		!strings.EqualFold(objectName, "Contact") || !isCustomSchemaName(fieldName) {
		return ""
	}
	_, field, ok := vm.sObjectFieldDefinition(objectName, fieldName)
	if !ok || field.Formula != "" || vm.customFieldHasIntrinsicAccess(objectName, field.APIName) {
		return ""
	}
	text := field.Type == storage.FieldString && strings.EqualFold(field.DisplayType, "STRING")
	if !text && field.Type != storage.FieldReference {
		return ""
	}
	user := vm.fieldPermissionPrincipal()
	if vm.currentUserProfileName(user) != "System Administrator" ||
		vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), objectName, field.APIName, "isAccessible") {
		return ""
	}
	return field.APIName
}

func (s *userModeAccessScan) condition(condition *soql.Condition, objectName string, listed bool) {
	if condition == nil {
		return
	}
	for i := range condition.And {
		s.condition(&condition.And[i], objectName, listed)
	}
	for i := range condition.Or {
		s.condition(&condition.Or[i], objectName, listed)
	}
	if condition.Formula != nil || strings.TrimSpace(condition.Field) == "" {
		if condition.Subquery != nil {
			s.semiJoin(condition.Subquery)
		}
		return
	}
	field := condition.Field
	if strings.Contains(field, "(") {
		field, _ = userModeFunctionColumn(field)
	}
	s.path(objectName, field, userModeColumn, listed)
	if condition.Subquery != nil {
		s.semiJoin(condition.Subquery)
	}
}

// A semi- or anti-join predicate chooses the message but is not listed.
func (s *userModeAccessScan) semiJoin(inner *soql.Query) {
	objectName, ok := s.vm.resolveObjectName(inner.Object)
	if !ok || !s.vm.currentUserObjectPermissionWithScope(objectName, "isAccessible", "") {
		return
	}
	s.condition(inner.Where, objectName, false)
}

// userModeListing says which denied references of a path are listed in
// getInaccessibleFields: a field of the queried object, a lookup on the way,
// and a field or object behind a relationship.
type userModeListing struct{ own, lookup, related bool }

// path resolves a field path from objectName and records each denied
// reference. A relationship name is checked through its lookup field.
func (s *userModeAccessScan) path(objectName, path string, kind int, listed bool) {
	s.pathListed(objectName, path, kind, userModeListing{listed, listed, listed})
}

func (s *userModeAccessScan) pathListed(objectName, path string, kind int, listed userModeListing) {
	path = strings.TrimSpace(path)
	if path == "" || strings.ContainsAny(path, "() \t") || strings.HasPrefix(path, "\x00") {
		return
	}
	var buffer [8]string
	parts := splitUserModePath(buffer[:0], path)
	if len(parts) >= 2 && s.vm.soqlFieldQualifierMatchesObject(objectName, parts[0]) {
		parts = parts[1:]
	}
	if len(parts) == 1 {
		s.field(objectName, parts[0], kind, listed.own)
		return
	}
	if s.rootDenied && strings.EqualFold(objectName, s.rootName) {
		return
	}
	current := objectName
	for i, part := range parts[:len(parts)-1] {
		relation, ok := s.vm.parentRelationshipMetadata(current, part)
		if !ok || len(relation.ParentObjects) != 1 {
			return
		}
		target, ok := s.vm.resolveObjectName(relation.ParentObjects[0])
		if !ok {
			return
		}
		if lookup, found := s.vm.soqlRelationshipReferenceFieldName(current, relation); found &&
			!s.vm.currentUserFieldPermissionWithScope(current, lookup, "isAccessible", "") {
			message := userModeMissingRelationMessage(part, current)
			s.add(userModeAccessRef{message: message, object: userModeListedObject(current, listed.lookup), field: lookup})
		}
		leaf := parts[len(parts)-1]
		if !s.vm.currentUserObjectPermissionWithScope(target, "isAccessible", "") {
			// Only a custom parent object has native rows.
			if i != len(parts)-2 || !strings.HasSuffix(strings.ToLower(target), "__c") || strings.EqualFold(leaf, "Id") {
				return
			}
			definition := s.vm.Org.Objects[target].Definition
			name, known := s.vm.queryFieldName(definition, leaf)
			if !known {
				return
			}
			s.add(userModeAccessRef{message: soql.MissingRelationshipMessage(part, "field path"), object: userModeListedObject(target, listed.related), field: name})
			return
		}
		current = target
	}
	if kind == userModeInvalidField {
		// An aggregate query names the whole path (user_mode_access_modes
		// Ag7Dot dot_par, dot_grp).
		s.fieldWritten(current, parts[len(parts)-1], path, kind, listed.related)
		return
	}
	s.field(current, parts[len(parts)-1], kind, listed.related)
}

func userModeMissingRelationMessage(relationship, object string) string {
	return strings.Replace(soql.MissingColumnMessage(relationship, object), "No such column", "No such relation", 1)
}

func userModeListedObject(objectName string, listed bool) string {
	if listed {
		return objectName
	}
	return ""
}

// field records a denied field of objectName.
func (s *userModeAccessScan) field(objectName, field string, kind int, listed bool) {
	s.fieldWritten(objectName, field, field, kind, listed)
}

// fieldWritten records a denied field that the query wrote as written.
func (s *userModeAccessScan) fieldWritten(objectName, field, written string, kind int, listed bool) {
	field = strings.TrimSpace(field)
	if field == "" || strings.EqualFold(field, "Id") {
		return
	}
	definition := s.vm.Org.Objects[objectName].Definition
	name, known := s.vm.queryFieldName(definition, field)
	if !known {
		return
	}
	denied := s.rootDenied && strings.EqualFold(objectName, s.rootName) ||
		!s.vm.currentUserFieldPermissionWithScope(objectName, name, "isAccessible", "")
	if !denied {
		return
	}
	message := soql.MissingColumnMessage(field, objectName)
	if kind == userModeInvalidField {
		message = fmt.Sprintf("Invalid field: '%s'", strings.TrimSpace(written))
	}
	s.add(userModeAccessRef{message: message, object: userModeListedObject(objectName, listed), field: name})
}

func splitUserModePath(parts []string, path string) []string {
	for {
		dot := strings.IndexByte(path, '.')
		if dot < 0 {
			return append(parts, path)
		}
		parts = append(parts, path[:dot])
		path = path[dot+1:]
	}
}

// childRelationshipLookupDenied reports a child relationship whose lookup field
// the current user cannot read, for source APIs before 67.0.
func (vm *VM) childRelationshipLookupDenied(parent, childObject, relationship string) bool {
	if vm.Org == nil || !apexversion.Before(vm.currentSourceExecutionPolicy().APIVersion, 67) {
		return false
	}
	return vm.childRelationshipLookupUnreadable(parent, childObject, relationship)
}

// api68ChildRelationshipLookupDenied extends the relationship diagnostic to
// source API 68: a saved test inside System.runAs whose USER_MODE query has a
// child subquery over a custom lookup the user cannot read. It returns the
// declared relationship. The caller raises the diagnostic only when the query
// names no other denied reference. When the query writes the exact custom
// relationship name, getInaccessibleFields() holds the child lookup.
//
//	NATIVE relationship-diagnostic query_projection_child/org.tsv:105 istest 68.0 (message)
//	NATIVE lookup-map child_lookup_api68_routes/org.tsv:2-12 istest 68.0 (map: inline shapes,
//	consumers, 0/2 rows, Account parent, nested runAs and runAs of the current user, sharing
//	keywords, an API 68 trigger, and API 68 helpers called from tests at 50.0, 62.0, 67.0, 68.0)
//
// The relationship written without __r keeps the message with no field entry
// (query_projection_child/org.tsv:209). An inline SOQL for loop raises its own
// error (inlineSOQLForLoopChildLookupError), or keeps the merge-base rows when
// it binds nothing (no row). API 67, anonymous Apex and code outside runAs
// have no row and keep their existing result.
func (vm *VM) api68ChildRelationshipLookupDenied(parent, childObject, relationship string) (storage.Relationship, bool) {
	if vm.Org == nil || vm.testContext == nil || vm.testContext.RunAsDepth == 0 || vm.api68ChildLookupUnbound ||
		!(apexversion.Range{Since: 68, Until: 69}).Allows(vm.currentSourceExecutionPolicy().APIVersion) {
		return storage.Relationship{}, false
	}
	return vm.childRelationshipUnreadableLookup(parent, childObject, relationship)
}

// api68ChildLookupClauseCaptured decides the API 68 denied child lookup rule
// by the clauses of the child subquery. It reports false for clauses no
// native row shows with the diagnostic; the rule then does not apply and the
// query keeps its merge-base result.
//
//	NATIVE lookup-map child_lookup_api68_routes/org.tsv:2 istest 68.0 (inline child WHERE, LIMIT, ORDER BY Name)
//	NATIVE lookup-map child_lookup_api68_shapes/org.tsv:2 istest 68.0 (dynamic child ORDER BY Name,
//	WHERE, LIMIT, Name,Id projection, child first)
//
// Child GROUP BY and FOR UPDATE never reach the diagnostic: Database.query
// raises its own clause error first (databaseQueryChildClauseError), and the
// other routes have no row. OFFSET, HAVING, aggregates, TYPEOF, nested
// subqueries, FOR VIEW, FOR REFERENCE, ALL ROWS and USING SCOPE in the child
// have no row either.
func api68ChildLookupClauseCaptured(child soql.Query) bool {
	return !(child.HasOffset || child.Having != nil || len(child.Aggregates) != 0 || len(child.HavingAggregates) != 0 ||
		len(child.Typeofs) != 0 || len(child.ChildQueries) != 0 || child.Count || child.ForView || child.ForReference ||
		child.AllRows || child.UsingScope != "" || child.GroupMode != "" || len(child.GroupBy) != 0 || child.ForUpdate)
}

// databaseQueryChildClauseError raises the native query error for a child
// subquery that uses GROUP BY or FOR UPDATE, before the query runs and before
// any access check. It applies when all of these hold:
//
//   - Database.query, as Database.query(q) with WITH USER_MODE in q, or as
//     Database.query(q, AccessLevel.USER_MODE) with no security clause in q;
//   - a saved test inside System.runAs (direct, helper, utility class, inner
//     with sharing class, nested runAs, after-insert trigger);
//   - source API 50.0 to 68.0;
//   - the root query is `SELECT Id, (child) FROM <custom object> WHERE Id =
//     :bind` with a non-null Id or String bind and no other clause;
//   - the child subquery names a custom lookup's relationship with its exact
//     __r name, selects plain fields, and has either GROUP BY over exactly its
//     selected fields or FOR UPDATE, and no other clause.
//
// Whether the user can read the lookup does not matter. GROUP BY raises
// "only root queries support aggregate expressions"; FOR UPDATE raises
// "unexpected token: 'FOR'". getInaccessibleFields() is empty.
//
//	NATIVE child-clause-error child_subquery_clause/org.tsv:2-4 istest 50.0 61.0 68.0 (direct, helper, utility,
//	with sharing inner, nested runAs, 2 rows, trigger origin; lookup denied)
//	NATIVE child-clause-error child_subquery_clause/org.tsv:5-7 istest 61.0 67.0 68.0 (AccessLevel overload,
//	GROUP BY Name only, readable lookup)
//	NATIVE child-clause-error child_subquery_clause/org.tsv:8-10 istest 50.0 55.0 62.0 (both overloads, lookup
//	denied and readable)
//	NATIVE child-clause-error child_lookup_api68_shapes/org.tsv:2 istest 68.0 (childGroupBy, childForUpdate)
//
// Inline SOQL, other Database routes, code outside runAs, anonymous Apex,
// system mode, APIs below 50.0, standard parents, the relationship without
// __r, and child clauses combined with WHERE, LIMIT, ORDER BY or OFFSET have
// no row and keep their merge-base result.
func (vm *VM) databaseQueryChildClauseError(raw string, accessLevel []Value) error {
	if vm.Org == nil || vm.testContext == nil || vm.testContext.RunAsDepth == 0 ||
		!(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentSourceExecutionPolicy().APIVersion) {
		return nil
	}
	query, err := vm.parseSOQLAt(raw)
	if err != nil {
		return nil
	}
	switch len(accessLevel) {
	case 0:
		if !strings.EqualFold(query.SecurityMode, "USER_MODE") {
			return nil
		}
	case 1:
		if query.SecurityMode != "" || !isUserModeAccessLevel(accessLevel[0]) || accessLevelPermissionSetID(accessLevel[0]) != "" {
			return nil
		}
	default:
		return nil
	}
	if len(query.Fields) != 1 || !strings.EqualFold(query.Fields[0], "Id") || len(query.ChildQueries) != 1 || len(query.Typeofs) != 0 ||
		len(query.Aggregates) != 0 || len(query.GroupBy) != 0 || query.Having != nil || len(query.Order) != 0 || query.OrderBy != "" ||
		query.HasLimit || query.HasOffset || query.Count || query.ForUpdate || query.ForView || query.ForReference || query.AllRows ||
		query.UsingScope != "" || query.GroupMode != "" || !vm.childClauseIDBind(query.Where) {
		return nil
	}
	child := query.ChildQueries[0]
	inner := child.Query
	grouped := len(inner.GroupBy) != 0
	if child.After != 1 || grouped == inner.ForUpdate || len(inner.Fields) == 0 || inner.Where != nil || inner.Having != nil ||
		len(inner.Order) != 0 || inner.OrderBy != "" || inner.HasLimit || inner.HasOffset || inner.Count || len(inner.Aggregates) != 0 ||
		len(inner.HavingAggregates) != 0 || len(inner.Typeofs) != 0 || len(inner.ChildQueries) != 0 || inner.ForView ||
		inner.ForReference || inner.AllRows || inner.UsingScope != "" || inner.GroupMode != "" || inner.SecurityMode != "" {
		return nil
	}
	for _, field := range inner.Fields {
		if strings.Contains(field, ".") || strings.Contains(field, "(") {
			return nil
		}
	}
	if grouped && !sameFieldSet(inner.GroupBy, inner.Fields) {
		return nil
	}
	parent, ok := vm.resolveObjectName(query.Object)
	if !ok || !isCustomSchemaName(parent) {
		return nil
	}
	childObject, found := vm.soqlChildRelationshipObject(parent, child.Relationship)
	if !found {
		return nil
	}
	if canonical, resolved := vm.resolveObjectName(childObject); resolved {
		childObject = canonical
	}
	relation, _ := vm.childRelationshipUnreadableLookup(parent, childObject, child.Relationship)
	if relation.ChildRelationship == "" || !isCustomSchemaName(relation.Field) ||
		!exactCustomChildRelationship(relation.ChildRelationship, child.Relationship) {
		return nil
	}
	if grouped {
		return newExceptionError("QueryException", "only root queries support aggregate expressions")
	}
	return newExceptionError("QueryException", "unexpected token: 'FOR'")
}

// childClauseIDBind reports a WHERE clause that is exactly `Id = :bind`, with
// the bind holding a non-null Id or String.
func (vm *VM) childClauseIDBind(where *soql.Condition) bool {
	if where == nil || !strings.EqualFold(where.Field, "Id") || where.Op != "=" || where.Not || where.Range || where.Subquery != nil ||
		len(where.And) != 0 || len(where.Or) != 0 {
		return false
	}
	name, bound := strings.CutPrefix(string(where.Value.ID), ":")
	if where.Value.Kind != storage.ValueID || !bound {
		return false
	}
	bind, err := vm.lookupSOQLBind(name)
	if err != nil {
		return false
	}
	switch bind.Kind {
	case ValueString:
		return true
	case ValueObject:
		return strings.EqualFold(bind.Type, "Id") || strings.EqualFold(bind.Type, "String")
	}
	return false
}

// sameFieldSet reports two field lists with the same names, ignoring case and
// order.
func sameFieldSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	seen := make(map[string]int, len(a))
	for _, name := range a {
		seen[strings.ToLower(name)]++
	}
	for _, name := range b {
		key := strings.ToLower(name)
		if seen[key] == 0 {
			return false
		}
		seen[key]--
	}
	return true
}

func (vm *VM) childRelationshipLookupUnreadable(parent, childObject, relationship string) bool {
	_, denied := vm.childRelationshipUnreadableLookup(parent, childObject, relationship)
	return denied
}

// childRelationshipUnreadableLookup returns the custom lookup behind a child
// relationship when the current user cannot read it.
func (vm *VM) childRelationshipUnreadableLookup(parent, childObject, relationship string) (storage.Relationship, bool) {
	state, ok := vm.Org.Objects[childObject]
	if !ok {
		return storage.Relationship{}, false
	}
	for _, relation := range state.Definition.Relations {
		if !relationshipTargetsObject(relation, parent) || relation.ChildRelationship == "" ||
			!vmRelationshipNameMatches(vm.relationshipNamespace(relationship), relation.ChildRelationship, relationship) {
			continue
		}
		return relation, isCustomSchemaName(relation.Field) && !vm.currentUserFieldPermission(childObject, relation.Field, "isAccessible")
	}
	return storage.Relationship{}, false
}
