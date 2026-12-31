package vm

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// A locator spends a query, but its records belong to the locator row budget.
// A cursor reserves cursor rows at creation and spends queries/rows at fetch.
type soqlHandleAccounting uint8

const (
	soqlOrdinaryAccounting soqlHandleAccounting = iota
	soqlCursorAccounting
	soqlLocatorAccounting
	soqlPaginationAccounting
)

const (
	queryReaderField   = "__queryReader"
	queryExemptField   = "__queryExempt"
	querySharingField  = "__querySharing"
	queryUserModeField = "__queryUserMode"
	// The rows give null for soql.NameColumnOfUser.
	queryNullNamesField = "__queryNullNames"
	queryChildAPIField  = "__queryChildAPI"
	// The saved version of the class that opened the handle: its rules apply
	// to every fetch.
	queryOpenerField = "__queryOpenerAPI"
	// The rules for the UserRecordAccess fields of the query, if it selects any.
	queryRecordAccessField = "__queryRecordAccess"
	// The answers that the query gave for its Orders and those of its children.
	queryOrderAccessField = "__queryOrderAccess"
)

type queryHandleSource struct {
	org               *storage.OrgState
	namespace, object string
	sharing           querySharing
	childAPI          string
	recordAccess      string
	orderAccess       []string
	nullNameColumns   bool
}

// The answers for an Order depend on the queries before this one and on the
// class that asks (case174_overload_controls/org.tsv). The pages of a handle
// keep those of the query that opened it.
var orderAccessFlags = [...]string{"HasReadAccess", "HasEditAccess", "HasDeleteAccess", "HasTransferAccess", "HasAllAccess"}

func orderAccessText(id storage.ID, access storage.Record) string {
	text := string(id) + ","
	for _, name := range orderAccessFlags {
		if access.Fields[name].Boolean {
			text += "1"
		} else {
			text += "0"
		}
	}
	return text + "," + access.Fields["MaxAccessLevel"].String
}

func openedOrderAccess(text string) map[storage.ID]storage.Record {
	if text == "" {
		return nil
	}
	opened := make(map[storage.ID]storage.Record)
	for row := range strings.SplitSeq(text, ";") {
		parts := strings.Split(row, ",")
		if len(parts) != 3 || len(parts[1]) != len(orderAccessFlags) {
			continue
		}
		fields := map[string]storage.Value{"MaxAccessLevel": storage.StringValue(parts[2])}
		for i, name := range orderAccessFlags {
			fields[name] = storage.BooleanValue(parts[1][i] == '1')
		}
		opened[storage.ID(parts[0])] = storage.Record{Object: "UserRecordAccess", Fields: fields}
	}
	return opened
}

// queryRecordAccess holds what the answers of a query's UserRecordAccess
// fields depend on beside the reader: the mode in force, the mode that the
// query or its AccessLevel names, an AccessLevel with a permission set, and the
// API version and sharing declaration of the code that opened the handle.
type queryRecordAccess struct {
	mode, explicit string
	scoped         bool
	api, sharing   string
}

// handleText keeps the rules on a handle, for its pages.
func (access queryRecordAccess) handleText() string {
	return strings.Join([]string{access.mode, access.explicit, strconv.FormatBool(access.scoped), access.api, access.sharing}, "/")
}

func handleRecordAccess(text string) (access queryRecordAccess, ok bool) {
	parts := strings.Split(text, "/")
	if len(parts) != 5 {
		return queryRecordAccess{}, false
	}
	return queryRecordAccess{mode: parts[0], explicit: parts[1], scoped: parts[2] == "true", api: parts[3], sharing: parts[4]}, true
}

// answer fills the UserRecordAccess fields of a page. Like every other field
// they are read when the page is, but by the rules of the code that opened the
// handle and for its reader, whoever fetches.
//
// Without a named mode a page answers as a query in system mode does, also from
// 67.0, where the query itself runs in user mode: Transfer for a record that is
// shared Read (hidden_parent_access/org.tsv q6_pages, 67.0 and 68.0).
func (access queryRecordAccess) answer(vm *VM, context *soql.ExecutionContext, orders map[storage.ID]storage.Record) {
	if access.explicit == "" {
		access.mode = "SYSTEM_MODE"
	}
	asOpened := func(ask func() storage.Record) storage.Record {
		fetcher := vm.currentMethod.APIVersion
		vm.currentMethod.APIVersion = access.api
		defer func() { vm.currentMethod.APIVersion = fetcher }()
		return ask()
	}
	context.UserRecordAccess = func(object string, row storage.Record) storage.Record {
		if opened, ok := orders[row.ID]; ok {
			return opened
		}
		return asOpened(func() storage.Record {
			return vm.userRecordAccessUnder(object, row, access.mode, access.explicit, access.sharing, 0, access.scoped)
		})
	}
	context.NestedUserRecordAccess = func(object string, row storage.Record) storage.Record {
		return asOpened(func() storage.Record { return vm.userRecordAccessForRecord(object, row) })
	}
}

const cursorChildProjectionMessage = "Query contains aggregate relationships, these are not permitted in cursor queries"

// R181/R183/N029/N030: reject locators at the value's serialization point so
// the same restriction applies inside collections and on the pretty route.
type queryLocatorJSONError struct{}

func (*queryLocatorJSONError) Error() string {
	return "Apex Type unsupported in JSON: Database.QueryLocator"
}

func (err *queryLocatorJSONError) MarshalJSON() ([]byte, error) { return nil, err }

func (vm *VM) databaseCursorJSONValue(cursor Value, suppressNulls bool) any {
	var queryID any
	if _, storedID, ok := objectFieldValue(cursor, "queryId"); ok && storedID.Kind == ValueString {
		queryID = storedID.Text
	} else if query, ok := cursor.Fields["Query"]; ok && query.Kind == ValueString {
		// N022/N031: the public payload contains only an opaque String queryId.
		// Retain the creation-time snapshot privately instead of publishing rows.
		token := "local-cursor-" + strconv.FormatUint(cursor.Ref, 16)
		if vm.queryCursors == nil {
			vm.queryCursors = make(map[string]Value)
		}
		vm.queryCursors[token] = cursor
		queryID = token
	}
	if queryID == nil && suppressNulls {
		return orderedJSONObject{}
	}
	return orderedJSONObject{{name: "queryId", value: queryID}}
}

func (vm *VM) databaseCursorFromJSON(raw any, strict bool) (Value, error) {
	fields, ok := jsonObjectFields(raw)
	if !ok {
		return Null, jsonTypeMappingError("Database.Cursor", raw)
	}
	cursor := Object("Database.Cursor")
	for _, field := range fields {
		if field.name != "queryId" {
			if strict {
				return Null, jsonDeserializeException("Unknown field: Database.Cursor.%s", field.name)
			}
			continue
		}
		if field.value == nil {
			continue
		}
		token, ok := field.value.(string)
		if snapshot, found := vm.queryCursors[token]; ok && found {
			cursor.Fields = copyValueMap(snapshot.Fields)
			cursor.Fields["queryId"] = String(token)
			continue
		}
		// API64 C1-C3: ordinary deserialization admits this opaque handle
		// shape for storage and serialization, independently of a live query.
		// API65 also admits ordinary alphanumeric text and suffixed handles.
		// Strict and other token shapes remain outside these observations.
		if !strict && ok && (cursorJSONShellToken(token) || vm.cursorJSONTextShellToken(token)) {
			cursor.Fields["queryId"] = String(token)
			continue
		}
		// N032/N035/N036 yielded no framed native answer for unknown tokens.
		// Remote token resolution is an explicit boundary.
		return Null, unsupportedCallError("Database.Cursor JSON queryId resolution outside the local execution")
	}
	return cursor, nil
}

const cursorQueryIDPrefix = "0r8"

func cursorJSONShellToken(token string) bool {
	if len(token) != 15 || !strings.HasPrefix(token, cursorQueryIDPrefix) {
		return false
	}
	for i := 3; i < len(token); i++ {
		c := token[i]
		if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z') {
			return false
		}
	}
	return true
}

// API65 observations cover an opaque word or one word suffix added to a
// registered query token. Admission does not register a query or resolve rows.
func (vm *VM) cursorJSONTextShellToken(token string) bool {
	api, ok := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion)
	if !ok || api != 65 {
		return false
	}
	if cursorJSONTokenWord(token) {
		return true
	}
	separator := strings.LastIndexByte(token, '-')
	if separator <= 0 || !cursorJSONTokenWord(token[separator+1:]) {
		return false
	}
	_, registered := vm.queryCursors[token[:separator]]
	return registered
}

func cursorJSONTokenWord(token string) bool {
	if token == "" {
		return false
	}
	for i := range token {
		c := token[i]
		if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z') {
			return false
		}
	}
	return true
}

func unresolvedCursorJSON(receiver Value) bool {
	if !strings.EqualFold(receiver.Type, "Database.Cursor") {
		return false
	}
	_, token, hasToken := objectFieldValue(receiver, "queryId")
	_, hasRecords := receiver.Fields["Records"]
	return hasToken && token.Kind == ValueString && !hasRecords
}

const (
	cursorAggregateMessage = "Query contains aggregate expressions, these are not permitted in cursor queries"
	cursorLockMessage      = "You cannot lock records with Cursor using FOR UPDATE"
)

// queryHandleReferenceError is the error that a locator or cursor reports
// before it refuses the shape of the query. The order is: an unknown object, an
// unknown name before WHERE, a removed access clause, ORDER BY or OFFSET with FOR
// UPDATE, a filter that the field does not take, any other unknown name, an
// unknown bind, and a clause next to an AccessLevel argument.
//
// NATIVE soql_handle_refusal_order/org.tsv anonymous 50.0-68.0
func (vm *VM) queryHandleReferenceError(raw string, query soql.Query, accessLevel Value, expand func(string) (string, error)) error {
	if vm.Org == nil {
		return nil
	}
	var selection, reference error
	objectKnown := false
	vm.soqlNamesKnown(query, func(org storage.OrgState, name string, query soql.Query) error {
		objectKnown = true
		selection = soql.ValidateSelectionReferences(org, name, org.Objects[name].Definition, query, "")
		reference = soql.ValidateReferences(org, org.Objects[name].Definition, query)
		return nil
	})
	if !objectKnown {
		return newExceptionError("QueryException", soql.MissingObjectMessage(query.Object))
	}
	if selection == nil {
		if err := vm.validateSOQLSelection(query, true); err != nil {
			return err
		}
	}
	if reference != nil {
		var named *soql.QueryError
		if errors.As(reference, &named) && named.Message != "" {
			return soqlQueryException(named, raw)
		}
		return nil
	}
	if expand != nil {
		if _, err := expand(raw); err != nil {
			var thrown *apexThrowError
			if errors.As(err, &thrown) {
				return err
			}
			return newExceptionError("QueryException", err.Error())
		}
	}
	if !isDatabaseAccessLevelValue(accessLevel) {
		return nil
	}
	return vm.accessLevelClauseConflict(query, databaseAccessLevelSecurityMode(accessLevel), true)
}

// queryHandleCountError refuses COUNT() in a locator or cursor. An unknown
// object comes first. A cursor that runs in user mode, from a clause, an argument
// or the default of its class, then reports only FOR UPDATE, and only for a query
// without other clauses. Every other route reports a removed access clause, FOR
// UPDATE and the errors of the filter.
//
// NATIVE soql_handle_refusal_order/org.tsv anonymous 50.0-68.0
// NATIVE soql_handle_count_lock/org.tsv anonymous, istest 50.0-68.0
func (vm *VM) queryHandleCountError(raw string, query soql.Query, accessLevel Value, expand func(string) (string, error), cursor bool) error {
	if !vm.soqlNamesKnown(query, func(storage.OrgState, string, soql.Query) error { return nil }) {
		return newExceptionError("QueryException", soql.MissingObjectMessage(query.Object))
	}
	locking := newExceptionError("QueryException", "Count queries cannot specify row locking")
	if cursor && vm.cursorCountUserMode(query, accessLevel) {
		plain := query.SecurityMode == "" && query.Where == nil && len(query.Order) == 0 && query.OrderBy == "" &&
			!query.HasLimit && query.LimitBind == "" && !query.HasOffset && query.OffsetBind == ""
		if query.ForUpdate && plain {
			return locking
		}
		if !query.ForUpdate {
			// The binds are read, and only an exception of a getter is reported: an
			// unknown bind is not.
			// NATIVE soql_handle_bind_reads/org.tsv cnt/cur, cntLock/cur istest 50.0-68.0
			_, err := expand(raw)
			var thrown *apexThrowError
			if errors.As(err, &thrown) && exceptionQualifiedTypeName(thrown.value.Type) != "System.QueryException" {
				return err
			}
		}
		return newExceptionError("QueryException", "use countQuery() for [select count()...] queries")
	}
	if err := vm.soqlAccessModeError(query); err != nil {
		return err
	}
	if query.ForUpdate {
		return locking
	}
	return vm.scalarCountRouteError(raw, expand)
}

// cursorCountUserMode reports whether a COUNT() cursor runs in user mode. A
// clause wins over the argument. Without both, saved code has the default of its
// API version, and an anonymous block has none.
func (vm *VM) cursorCountUserMode(query soql.Query, accessLevel Value) bool {
	switch {
	case strings.EqualFold(query.SecurityMode, "USER_MODE"):
		return true
	case strings.EqualFold(query.SecurityMode, "SYSTEM_MODE"):
		return false
	case isDatabaseAccessLevelValue(accessLevel):
		return isUserModeAccessLevel(accessLevel)
	}
	return !vm.inAnonymousBlockSource() && vm.defaultAccessLevelMode() == "USER_MODE"
}

// cursorShapeError refuses COUNT(), aggregates, relationship subqueries and
// FOR UPDATE in a cursor or pagination cursor.
//
// NATIVE soql_handle_refusal_order/org.tsv cur, pag anonymous 50.0-68.0
func (vm *VM) cursorShapeError(raw string, query soql.Query, accessLevel Value, expand func(string) (string, error)) error {
	message := ""
	switch {
	case query.Count:
		return vm.queryHandleCountError(raw, query, accessLevel, expand, true)
	case len(query.Aggregates) > 0 || len(query.GroupBy) > 0:
		message = cursorAggregateMessage
	case len(query.ChildQueries) > 0:
		message = cursorChildProjectionMessage
	case query.ForUpdate:
		message = cursorLockMessage
	default:
		return nil
	}
	if err := vm.queryHandleReferenceError(raw, query, accessLevel, expand); err != nil {
		return err
	}
	return newExceptionError("QueryException", message)
}

func (vm *VM) databaseQueryHandle(query Value, binds Value, accessLevel Value, cursor bool, result *Result) (Value, error) {
	inlineQuery := vm.inlineQueryLocatorCall
	vm.inlineQueryLocatorCall = false
	if query.Kind == ValueNull {
		return Null, newExceptionError("NullPointerException", "Argument 1 cannot be null")
	}
	if query.Kind != ValueString {
		return Null, fmt.Errorf("Database query handle expects query String or inline SOQL")
	}
	if cursor && strings.TrimSpace(query.Text) == "" {
		// R153: the native message includes the exception's type prefix.
		return Null, newExceptionError("InvalidParameterValueException", "System.InvalidParameterValueException: Query must not be empty or null")
	}
	mapBinds := binds.Kind == ValueMap
	if !cursor && isDatabaseAccessLevelValue(accessLevel) {
		if parsed, err := vm.parseSOQLAt(query.Text); err == nil && parsed.SecurityMode == "" {
			if missing := vm.missingSOQLNamespacedColumn(parsed); missing != nil {
				if err := vm.validateExplicitAccessLevel(accessLevel); err != nil {
					return Null, err
				}
				if strings.EqualFold(databaseAccessLevelSecurityMode(accessLevel), "USER_MODE") {
					return Null, missing
				}
			}
		}
	}
	emptySumConstruction := false
	emptyDateConstruction := false
	expand := vm.expandSOQLBinds
	if binds.Kind == ValueMap {
		userLocator := !cursor && isUserModeAccessLevel(accessLevel)
		expand = func(raw string) (string, error) {
			text, err := vm.expandSOQLBindsFromMap(raw, binds, "")
			if err != nil && userLocator && strings.HasPrefix(batchErrorMessage(err), "Key '") {
				// A user-mode locator then looks for the name in the Apex scope.
				// NATIVE soql_handle_refusal_order/org.tsv locB_clause/childBind anonymous 50.0-68.0
				if scopeErr := vm.userModeLocatorScopeBindError(raw); scopeErr != nil {
					return text, scopeErr
				}
			}
			return text, err
		}
	} else {
		binds = typedMap("Map<String,Object>")
	}
	if !cursor && !mapBinds {
		if err := vm.validateDynamicSOQLExceptionBinds(query.Text); err != nil {
			return Null, err
		}
	}
	// Validate restrictions on query handles before the ordinary SOQL engine.
	// Normal queries still support COUNT, aggregates, OFFSET and FOR UPDATE.
	if parsed, err := vm.parseSOQLAt(query.Text); err == nil {
		if cursor {
			// V006/V008: relationship subqueries are rejected on cursor routes,
			// including WithBinds. Locators retain their child projections.
			if err := vm.cursorShapeError(query.Text, parsed, accessLevel, expand); err != nil {
				return Null, err
			}
		}
		if parsed.Count {
			return Null, vm.queryHandleCountError(query.Text, parsed, accessLevel, expand, false)
		}
		aggregate := len(parsed.Aggregates) > 0 || len(parsed.GroupBy) > 0
		if aggregate || parsed.ForUpdate {
			// An inline query may still run: evaluate its binds once.
			checkBinds := expand
			if inlineQuery {
				checkBinds = nil
			}
			if err := vm.queryHandleReferenceError(query.Text, parsed, accessLevel, checkBinds); err != nil {
				return Null, err
			}
		}
		if parsed.ForUpdate {
			return Null, newExceptionError("QueryException", "You cannot lock records in Batch Apex using FOR UPDATE")
		}
		if aggregate {
			if !mapBinds {
				if err := vm.userModeAggregateLocatorDenial(parsed, accessLevel); err != nil {
					return Null, err
				}
			}
			if !mapBinds && accessLevel.Kind == ValueNull {
				emptySumConstruction = vm.emptyReferenceSumLocatorConstruction(parsed) || vm.emptyReferenceSumCriteriaConstruction(parsed, query.Text)
				if !emptySumConstruction {
					emptyDateConstruction = vm.emptyReferenceDateAggregateLocatorConstruction(parsed, query.Text)
				}
			}
			if !emptySumConstruction && !emptyDateConstruction {
				if !mapBinds && accessLevel.Kind == ValueNull {
					if err := vm.emptyReferenceSumMissingCriterion(parsed); err != nil {
						return Null, err
					}
				}
				return Null, newExceptionError("QueryException", "Aggregate query does not support queryMore(), use LIMIT to restrict the results to a single batch")
			}
		}
		// The anonymous_system_mode captures cover explicit SYSTEM_MODE on
		// UserRecordAccess cursor and locator routes from API 50 through 68.
		if strings.EqualFold(parsed.Object, "UserRecordAccess") &&
			(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion) {
			if err := vm.validateExplicitAccessLevel(accessLevel); err != nil {
				return Null, err
			}
		}
	}
	if !cursor && !mapBinds && !inlineQuery {
		if err := vm.validateDynamicSOQLBindSyntaxMode(query.Text, false, true); err != nil {
			return Null, err
		}
	}
	accounting := soqlLocatorAccounting
	typeName := "Database.QueryLocator"
	if cursor {
		accounting = soqlCursorAccounting
		typeName = "Database.Cursor"
	}
	mode := vm.defaultAccessLevelMode()
	if isDatabaseAccessLevelValue(accessLevel) {
		mode = databaseAccessLevelSecurityMode(accessLevel)
	}
	expandedQuery := query.Text
	expandAtCreation := func(raw string) (string, error) {
		text, err := expand(raw)
		if err == nil {
			expandedQuery = text
		}
		return text, err
	}
	var querySource queryHandleSource
	options := soqlExecutionOptions{accessLevelArgument: isDatabaseAccessLevelValue(accessLevel)}
	if mapBinds {
		options.queryRoute = soqlBindMapQuery
	} else if !inlineQuery {
		options.queryRoute = soqlDynamicHandle
	}
	values, err := vm.executeSOQLRowsWithSecurityDetails(query.Text, result, expandAtCreation, binds, mode, accessLevelPermissionSetID(accessLevel), accounting, &querySource, options)
	if err != nil {
		if mapBinds && !cursor && strings.EqualFold(mode, "USER_MODE") && vm.locatorScopeBindPrecedesDenial(err) {
			if scopeErr := vm.userModeLocatorScopeBindError(query.Text); scopeErr != nil {
				return Null, scopeErr
			}
		}
		return Null, err
	}
	records := List(values...)
	records.Type = "List<SObject>"
	handle := Object(typeName)
	handle.Fields["Records"] = records
	handle.Fields["Query"] = query
	// A direct UserRecordAccess user-mode cursor opens successfully, but
	// Salesforce raises an uncatchable fault when anonymous Apex asks for its size.
	if cursor && vm.isAnonymousSOQLExecution() && databaseAccessLevelSecurityMode(accessLevel) == "USER_MODE" && strings.EqualFold(querySource.object, "UserRecordAccess") {
		handle.Fields["__recordAccessCountFault"] = Bool(true)
	}
	if emptySumConstruction || (emptyDateConstruction && len(values) != 0) {
		// SUM iteration remains unobserved. The captured Date aggregate shapes
		// use the ordinary iterator only with a validated empty snapshot.
		handle.Fields["__emptySumConstructionOnly"] = Bool(true)
	}
	// V005/V007: freeze the expansion used at creation, including child binds.
	// Query remains the original public getQuery() text.
	handle.Fields["__expandedQuery"] = String(expandedQuery)
	handle.Fields[queryOpenerField] = String(savedSourceAPIVersion(vm.currentMethod.SavedAPIVersion, vm.currentMethod.APIVersion))
	if querySource.nullNameColumns {
		handle.Fields[queryNullNamesField] = Bool(true)
	}
	// V013/V014: alternate sources contain rows absent from the raw org.
	// Keep that exact creation source; ordinary records still refresh live.
	if querySource.org != nil {
		handle.Fields["__queryNamespace"] = String(querySource.namespace)
		handle.Fields["__queryObject"] = String(querySource.object)
		if scope := querySource.sharing; scope.reader != "" {
			handle.Fields[queryReaderField] = String(scope.reader)
			handle.Fields[queryExemptField] = Bool(scope.exempt)
			handle.Fields[querySharingField] = Bool(scope.enforce)
			handle.Fields[queryUserModeField] = Bool(scope.userMode)
		}
		if querySource.childAPI != "" {
			handle.Fields[queryChildAPIField] = String(querySource.childAPI)
		}
		if querySource.recordAccess != "" {
			handle.Fields[queryRecordAccessField] = String(querySource.recordAccess)
			if len(querySource.orderAccess) != 0 {
				handle.Fields[queryOrderAccessField] = String(strings.Join(querySource.orderAccess, ";"))
			}
		}
	}
	if querySource.org != nil && querySource.org != vm.Org {
		if vm.queryHandleSources == nil {
			vm.queryHandleSources = make(map[string]*storage.OrgState)
		}
		token := strconv.FormatUint(handle.Ref, 16)
		vm.queryHandleSources[token] = querySource.org
		handle.Fields["__querySource"] = String(token)
	}
	if cursor {
		if err := vm.incrementLimit("apexCursors", 1); err != nil {
			return Null, err
		}
	} else if err := vm.incrementQueryLocatorRows(records); err != nil {
		return Null, err
	}
	return handle, nil
}

// A locator over an aggregate query in USER_MODE reports the fields the user
// cannot read before the queryMore() restriction, with WITH USER_MODE in the
// text and with AccessLevel.USER_MODE (user_mode_access_modes Ag7Loc and
// Ag7LocA, APIs 50.0 to 68.0).
func (vm *VM) userModeAggregateLocatorDenial(query soql.Query, accessLevel Value) error {
	mode := query.SecurityMode
	if mode == "" && isDatabaseAccessLevelValue(accessLevel) {
		mode = databaseAccessLevelSecurityMode(accessLevel)
	}
	if !strings.EqualFold(mode, "USER_MODE") || accessLevelPermissionSetID(accessLevel) != "" || vm.Org == nil {
		return nil
	}
	objectName, ok := vm.resolveObjectName(query.Object)
	if !ok || !vm.currentUserObjectPermissionWithScope(objectName, "isAccessible", "") {
		return nil
	}
	err, _ := vm.userModeAccessScanError(query, objectName, false)
	return err
}

// This isolated precedence candidate validates one missing scalar string
// equality criterion before aggregate rejection. Native ordering is pending;
// valid criteria still take the prior rejection path, without new admission.
func (vm *VM) emptyReferenceSumMissingCriterion(query soql.Query) error {
	if len(query.Aggregates) != 1 || len(query.GroupBy) != 1 || len(query.Fields) != 2 ||
		!strings.EqualFold(query.Fields[0], query.GroupBy[0]) || query.Where == nil || len(query.Where.And) != 2 {
		return nil
	}
	criterion := query.Where.And[1]
	if criterion.Op != "=" || criterion.Value.Kind != storage.ValueString || len(criterion.Values) != 0 ||
		criterion.Not || len(criterion.And) != 0 || len(criterion.Or) != 0 || criterion.Range || criterion.Subquery != nil ||
		criterion.Field == "" || !isIdentStart(criterion.Field[0]) {
		return nil
	}
	for i := 1; i < len(criterion.Field); i++ {
		if !isIdentPart(criterion.Field[i]) {
			return nil
		}
	}
	// Reuse the existing empty lexical reference/SUM gate unchanged. Replace
	// only a copied predicate to check its input boundary, never the query
	// executed or admitted by databaseQueryHandle.
	shape := query
	where := *query.Where
	where.And = append([]soql.Condition(nil), query.Where.And...)
	where.And[1] = soql.Condition{Field: query.Aggregates[0].Field, Op: ">", Value: storage.IntegerValue(0)}
	shape.Where = &where
	if !vm.emptyReferenceSumLocatorConstruction(shape) {
		return nil
	}
	objectName, known := storage.ResolveObjectName(*vm.Org, query.Object)
	if !known {
		return nil
	}
	definition := vm.Org.Objects[objectName].Definition
	if _, known := storage.ResolveQueryFieldName(vm.Org, definition, criterion.Field); known {
		return nil
	}
	return newExceptionError("QueryException", soql.MissingColumnMessage(criterion.Field, objectName))
}

// Additional isolated construction forms, pending native observations. Reuse
// the original lexical/reference/SUM boundary and the ordinary query validator;
// do not admit arbitrary criteria, other date literals, or additional Boolean nesting.
func (vm *VM) emptyReferenceSumCriteriaConstruction(query soql.Query, raw string) bool {
	if len(query.Aggregates) != 1 || len(query.GroupBy) != 1 || len(query.Fields) != 2 ||
		!strings.EqualFold(query.Fields[0], query.GroupBy[0]) || query.Where == nil || len(query.Where.And) != 2 {
		return false
	}
	criterion := query.Where.And[1]
	if criterion.Not || len(criterion.And) != 0 || criterion.Subquery != nil || len(criterion.Values) != 0 {
		return false
	}
	shape := query
	where := *query.Where
	where.And = append([]soql.Condition(nil), query.Where.And...)
	where.And[1] = soql.Condition{Field: query.Aggregates[0].Field, Op: ">", Value: storage.IntegerValue(0)}
	shape.Where = &where
	if !vm.emptyReferenceSumLocatorConstruction(shape) {
		return false
	}
	objectName, known := storage.ResolveObjectName(*vm.Org, query.Object)
	if !known {
		return false
	}
	definition := vm.Org.Objects[objectName].Definition
	fieldType := func(condition soql.Condition) storage.FieldType {
		if condition.Not || len(condition.And) != 0 || len(condition.Or) != 0 || condition.Subquery != nil ||
			len(condition.Values) != 0 || condition.Field == "" || !isIdentStart(condition.Field[0]) {
			return ""
		}
		for i := 1; i < len(condition.Field); i++ {
			if !isIdentPart(condition.Field[i]) {
				return ""
			}
		}
		name, known := storage.ResolveQueryFieldName(vm.Org, definition, condition.Field)
		if !known {
			return ""
		}
		return definition.Fields[name].Type
	}
	dateBeforeToday := func(condition soql.Condition) bool {
		return fieldType(condition) == storage.FieldDate && condition.Op == "<" && condition.Range &&
			condition.Value.Kind == storage.ValueDate && condition.Value2.Kind == storage.ValueDate &&
			locatorCriterionHasTodayLiteral(raw, condition.Field)
	}
	amountComparison := func(condition soql.Condition, operator string) bool {
		return fieldType(condition) == storage.FieldDecimal && !condition.Range && condition.Op == operator &&
			strings.EqualFold(condition.Field, query.Aggregates[0].Field) &&
			(condition.Value.Kind == storage.ValueInteger || condition.Value.Kind == storage.ValueDecimal)
	}
	if len(criterion.Or) != 0 {
		return criterion.Parenthesized && criterion.Field == "" && !criterion.Range && len(criterion.Or) == 2 &&
			dateBeforeToday(criterion.Or[0]) && amountComparison(criterion.Or[1], ">")
	}
	return dateBeforeToday(criterion) || amountComparison(criterion, "<") ||
		(fieldType(criterion) == storage.FieldPicklist && !criterion.Range && criterion.Value.Kind == storage.ValueString &&
			(criterion.Op == "=" || criterion.Op == "!="))
}

// The parsed date range does not retain its literal spelling. Check the source
// tokens so a coincidentally equal range cannot generalize TODAY admission.
func locatorCriterionHasTodayLiteral(raw, field string) bool {
	tokens, err := lex(raw)
	if err != nil {
		return false
	}
	for i := 2; i < len(tokens); i++ {
		if tokens[i].kind == tokenIdent && strings.EqualFold(tokens[i].text, "TODAY") && tokens[i-1].text == "<" &&
			tokens[i-2].kind == tokenIdent && strings.EqualFold(tokens[i-2].text, field) {
			return true
		}
	}
	return false
}

// Owned Date aggregate observations confirm these constructor and empty iterator
// shapes with an empty lexical bind. Matching binds retain aggregate rejection.
func (vm *VM) emptyReferenceDateAggregateLocatorConstruction(query soql.Query, raw string) bool {
	if vm.Org == nil || len(query.Fields) != 2 || len(query.Aggregates) != 1 || len(query.GroupBy) != 1 ||
		!strings.EqualFold(query.Fields[0], query.GroupBy[0]) || query.GroupMode != "" || query.Having != nil ||
		len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 || len(query.Order) != 0 || query.OrderBy != "" ||
		query.HasLimit || query.LimitBind != "" || query.HasOffset || query.OffsetBind != "" ||
		query.ForUpdate || query.ForView || query.ForReference || query.AllRows || query.UsingScope != "" || query.SecurityMode != "" {
		return false
	}
	aggregate := query.Aggregates[0]
	maximum := strings.EqualFold(aggregate.Func, "MAX")
	if !maximum && !strings.EqualFold(aggregate.Func, "COUNT") {
		return false
	}
	where := query.Where
	if where == nil || where.Not || len(where.Or) != 0 || len(where.And) != 2 || where.Field != "" {
		return false
	}
	membership, criterion := where.And[0], where.And[1]
	if membership.Not || len(membership.And) != 0 || len(membership.Or) != 0 || membership.Range || membership.Subquery != nil ||
		!strings.EqualFold(membership.Op, "IN") || len(membership.Values) != 1 || !strings.EqualFold(membership.Field, query.GroupBy[0]) ||
		!criterion.Parenthesized || criterion.Not || len(criterion.And) != 0 || criterion.Subquery != nil || len(criterion.Values) != 0 {
		return false
	}
	if !vm.emptyReferenceLocatorBind(membership.Values[0]) {
		return false
	}
	objectName, known := storage.ResolveObjectName(*vm.Org, query.Object)
	if !known {
		return false
	}
	definition := vm.Org.Objects[objectName].Definition
	fieldType := func(field string) storage.FieldType {
		if field == "" || !isIdentStart(field[0]) {
			return ""
		}
		for i := 1; i < len(field); i++ {
			if !isIdentPart(field[i]) {
				return ""
			}
		}
		name, known := storage.ResolveQueryFieldName(vm.Org, definition, field)
		if !known {
			return ""
		}
		return definition.Fields[name].Type
	}
	if fieldType(membership.Field) != storage.FieldReference || fieldType(aggregate.Field) != storage.FieldDate {
		return false
	}
	scalar := func(condition soql.Condition) bool {
		return !condition.Not && len(condition.And) == 0 && len(condition.Or) == 0 && condition.Subquery == nil && len(condition.Values) == 0
	}
	dateBeforeToday := func(condition soql.Condition) bool {
		return scalar(condition) && strings.EqualFold(condition.Field, aggregate.Field) && condition.Op == "<" && condition.Range &&
			condition.Value.Kind == storage.ValueDate && condition.Value2.Kind == storage.ValueDate && locatorCriterionHasTodayLiteral(raw, condition.Field)
	}
	decimalComparison := func(condition soql.Condition, operator string) bool {
		return scalar(condition) && fieldType(condition.Field) == storage.FieldDecimal && !condition.Range && condition.Op == operator &&
			(condition.Value.Kind == storage.ValueInteger || condition.Value.Kind == storage.ValueDecimal)
	}
	if !maximum {
		return decimalComparison(criterion, "<")
	}
	if len(criterion.Or) == 0 {
		return dateBeforeToday(criterion)
	}
	return criterion.Field == "" && !criterion.Range && len(criterion.Or) == 2 &&
		dateBeforeToday(criterion.Or[0]) && decimalComparison(criterion.Or[1], ">")
}

// Restrict empty aggregate construction to an already-active lexical bind.
// In particular, never evaluate a property while testing candidate admission.
func (vm *VM) emptyReferenceLocatorBind(bound storage.Value) bool {
	if bound.Kind != storage.ValueID || !strings.HasPrefix(string(bound.ID), ":") {
		return false
	}
	name := strings.TrimPrefix(string(bound.ID), ":")
	if name == "" || !isIdentStart(name[0]) {
		return false
	}
	for i := 1; i < len(name); i++ {
		if !isIdentPart(name[i]) {
			return false // Member, expression and method binds keep their old path.
		}
	}
	lexical := name
	if _, present := vm.Globals[lexical]; !present {
		var present bool
		lexical, present = vm.lookupGlobalName(name)
		if !present {
			return false
		}
	}
	// Do not evaluate a getter here and again during expansion. Only an
	// explicitly declared lexical binding can opt into this candidate.
	declared := vm.VarTypes[lexical]
	element, typed := collectionElementType(declared)
	if collectionBase(declared) != "Set" || !typed || !strings.EqualFold(canonicalRuntimePlatformType(element), "Id") {
		return false
	}
	value, err := vm.lookup(name) // Reuse the existing lexical lookup unchanged.
	return err == nil && value.Kind == ValueSet && len(value.Coll.GetSet()) == 0
}

// Admit only a grouped numeric SUM, a reference-field IN bind whose declared
// value is an empty Set<Id>, and one scalar amount comparison. This checks the
// input, never whether executing a nonempty bind happens to return no records.
// The ordinary pipeline below still validates fields, literals and syntax.
// Native construction/iteration answers for this shape remain pending.
func (vm *VM) emptyReferenceSumLocatorConstruction(query soql.Query) bool {
	if vm.Org == nil || len(query.Fields) != 2 || len(query.Aggregates) != 1 || len(query.GroupBy) != 1 ||
		!strings.EqualFold(query.Aggregates[0].Func, "SUM") || query.GroupMode != "" || query.Having != nil ||
		len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 || len(query.Order) != 0 || query.OrderBy != "" ||
		query.HasLimit || query.LimitBind != "" || query.HasOffset || query.OffsetBind != "" ||
		query.ForUpdate || query.ForView || query.ForReference || query.AllRows || query.UsingScope != "" || query.SecurityMode != "" {
		return false
	}
	where := query.Where
	if where == nil || where.Not || len(where.Or) != 0 || len(where.And) != 2 || where.Field != "" {
		return false
	}
	membership, amount := where.And[0], where.And[1]
	for _, condition := range []soql.Condition{membership, amount} {
		if condition.Not || len(condition.And) != 0 || len(condition.Or) != 0 || condition.Range || condition.Subquery != nil {
			return false
		}
	}
	if !strings.EqualFold(membership.Op, "IN") || len(membership.Values) != 1 ||
		!strings.EqualFold(membership.Field, query.GroupBy[0]) || amount.Op != ">" ||
		!strings.EqualFold(amount.Field, query.Aggregates[0].Field) ||
		(amount.Value.Kind != storage.ValueInteger && amount.Value.Kind != storage.ValueDecimal) {
		return false
	}
	if !vm.emptyReferenceLocatorBind(membership.Values[0]) {
		return false
	}
	objectName, known := storage.ResolveObjectName(*vm.Org, query.Object)
	if !known {
		return false
	}
	definition := vm.Org.Objects[objectName].Definition
	reference, referenceKnown := storage.ResolveQueryFieldName(vm.Org, definition, membership.Field)
	numeric, numericKnown := storage.ResolveQueryFieldName(vm.Org, definition, amount.Field)
	return referenceKnown && numericKnown && definition.Fields[reference].Type == storage.FieldReference &&
		definition.Fields[numeric].Type == storage.FieldDecimal
}

// R131/R188-R193: positions retain the creation-time IDs, while each retrieval
// reads current stored fields and omits deleted rows. Returned rows are private.
func (vm *VM) databaseQueryHandlePage(handle Value, snapshots []Value) (Value, error) {
	vm.heapQuerySequence++
	if opener := handle.Fields[queryOpenerField]; opener.Text != "" {
		fetcher := vm.currentMethod.SavedAPIVersion
		vm.currentMethod.SavedAPIVersion = opener.Text
		defer func() { vm.currentMethod.SavedAPIVersion = fetcher }()
	}
	page := List(append([]Value(nil), snapshots...)...)
	page.Type = "List<SObject>"
	querySource := vm.Org
	if token := handle.Fields["__querySource"]; token.Kind == ValueString {
		if source, found := vm.queryHandleSources[token.Text]; found {
			querySource = source
		}
	}
	raw, ok := handle.Fields["__expandedQuery"]
	if !ok {
		raw, ok = handle.Fields["Query"]
	}
	if !ok || raw.Kind != ValueString || raw.Text == "" || querySource == nil || len(snapshots) == 0 {
		return page, nil
	}
	query, err := vm.parseSOQLAt(raw.Text)
	if err != nil {
		return Null, err
	}
	useSourceIDs := snapshots[0].Fields[sobjectQuerySourceIDField].Kind == ValueString
	ids := make([]storage.ID, 0, len(snapshots))
	for _, row := range snapshots {
		if useSourceIDs {
			id := row.Fields[sobjectQuerySourceIDField]
			if id.Kind == ValueString {
				ids = append(ids, storage.ID(id.Text))
			}
			continue
		}
		_, id, ok := objectFieldValue(row, "Id")
		if internal, present := row.Fields[sobjectEventSubscriberStorageIDField]; present && strings.EqualFold(row.Type, "EventBusSubscriber") {
			id, ok = internal, true
		}
		if ok && id.Kind != ValueNull {
			if recordID, ok := sObjectIDFromValue(id); ok {
				ids = append(ids, recordID)
			}
		}
	}
	if len(ids) != len(snapshots) {
		return page, nil
	}
	var context soql.ExecutionContext
	if useSourceIDs || strings.EqualFold(query.Object, "SiteDetail") {
		query.Where = nil
		context.SourceRecordIDs = ids
	} else {
		values := make([]storage.Value, len(ids))
		for i, id := range ids {
			values[i] = storage.IDValue(id)
		}
		query.Where = &soql.Condition{Field: "Id", Op: "IN", Values: values}
	}
	query.Limit, query.Offset = 0, 0
	query.HasLimit, query.HasOffset = false, false
	query.LimitBind, query.OffsetBind = "", ""
	query.Order, query.OrderBy = nil, ""
	query.SecurityMode = ""
	if captured := handle.Fields["__queryObject"]; captured.Kind == ValueString {
		query.Object = captured.Text
	} else if object, ok := vm.resolveObjectName(query.Object); ok {
		query.Object = object
	}
	// Root membership was selected at creation. Refresh the same IDs and
	// evaluate child predicates as the reader who opened the handle.
	sharing := querySharing{
		allRows:  query.AllRows,
		exempt:   handle.Fields[queryExemptField].Bool,
		reader:   handle.Fields[queryReaderField].Text,
		enforce:  handle.Fields[querySharingField].Bool,
		userMode: handle.Fields[queryUserModeField].Bool,
	}
	if sharing.reader != "" && sharing.reader != vm.currentUserID() {
		user, ok := vm.findOrgRecord("User", storage.ID(sharing.reader))
		if !ok || user.System.IsDeleted {
			// Rollback can remove a runAs user. Keep the reader's identity
			// without borrowing the fetching user's grants.
			user = storage.Record{Object: "User", ID: storage.ID(sharing.reader)}
		}
		defer vm.actAsNamedUser(vm.vmValueFromRecord(user))()
		// The permission sets that the test gave this user counted in the
		// System.runAs block that opened the handle.
		previousAssignAll, previousReader := vm.permAssignAll, vm.handleReader
		vm.permAssignAll, vm.handleReader = true, true
		defer func() { vm.permAssignAll, vm.handleReader = previousAssignAll, previousReader }()
	}
	defer vm.beginRecordAccessPass()()
	defer vm.beginCaseShareLookup()()
	context.UserID = storage.ID(vm.currentUserID())
	if len(query.ChildQueries) > 0 {
		query.ApexChildRelationshipAPI = handle.Fields[queryChildAPIField].Text
		defer vm.beginPartnerLeadReadPass()()
		sharing.relationships(vm, &context, &contentDocumentLinkLookup{}, func(string) {})
		context.AttachmentViewSourceVisible = func(object string, row storage.Record) bool {
			return vm.attachmentViewSourceVisible(object, row, vm.currentUserID())
		}
	}
	if access, ok := handleRecordAccess(handle.Fields[queryRecordAccessField].Text); ok {
		defer vm.beginPartnerLeadReadPass()()
		access.answer(vm, &context, openedOrderAccess(handle.Fields[queryOrderAccessField].Text))
	}
	querySource = vm.orgWithStandardOwnerShares(querySource, query.Object)
	querySource = vm.orgWithRecordFeed(querySource, query.Object, &sharing)
	querySource = vm.orgWithChildRecordFeeds(querySource, query.Object, query.ChildQueries)
	executionOrg := *querySource
	executionOrg.EarlierChildNames = !vm.newRefusals()
	if !vm.newRefusals() {
		executionOrg.Metadata.DeclaredPackages = nil
	}
	if namespace := handle.Fields["__queryNamespace"]; namespace.Kind == ValueString {
		executionOrg = executionOrg.InNamespace(namespace.Text)
	}
	context.ParentVisible = sharing.parents(vm, &executionOrg, query, &contentDocumentLinkLookup{}, func(string) {})
	context.HidesSetLicenses = vm.hidesSetLicenses()
	context.NullNameColumns = handle.Fields[queryNullNamesField].Bool
	fetched, err := soql.ExecuteWithCacheAndContext(executionOrg, query, vm.soqlExecutionCacheForOrg(querySource), context)
	if err != nil {
		return Null, err
	}
	byID := make(map[storage.ID]storage.Record, len(fetched.Records))
	for _, record := range fetched.Records {
		id := record.ID
		if sourceID := record.QuerySourceID(); sourceID != "" {
			id = sourceID
		}
		byID[id] = record
	}
	page.SetList(nil)
	convertRecord := vm.recordConverterForOrg(querySource)
	var plans soqlRowPlans
	for _, id := range ids {
		_, record, ok := storage.LookupRecordByID(byID, id)
		if !ok {
			continue
		}
		row := convertRecord(record)
		vm.applySOQLRecordProjection(&row, record, query, &executionOrg, childParentProjection{}, &plans)
		vm.hydrateQueriedRecordTypeRelationships(row)
		if context.ParentVisible != nil {
			vm.markHiddenParents(row, record)
		}
		page.SetList(append(page.Coll.GetList(), row))
	}
	return page, nil
}

// handleOfAnotherUser reports a query handle that the running user did not open.
// NATIVE hidden_parent_access/fetch.tsv: iterator() of such a locator is refused
// from 57.0, fetch() of such a cursor from 50.0. An iterator that its opener
// started can be read on.
func (vm *VM) handleOfAnotherUser(handle Value) (opener, fetcher string, other bool) {
	opener, fetcher = handle.Fields[queryReaderField].Text, vm.currentUserID()
	return opener, fetcher, opener != "" && fetcher != "" && !storage.IDsEqual(storage.ID(opener), storage.ID(fetcher))
}

func (vm *VM) databaseQueryLocatorIterator(locator Value) (Value, Value, bool, bool, error) {
	if construction := locator.Fields["__emptySumConstructionOnly"]; construction.Kind == ValueBool && construction.Bool {
		return Null, locator, false, true, newExceptionError("QueryException", "Aggregate query does not support queryMore(), use LIMIT to restrict the results to a single batch")
	}
	records, ok := locator.Fields["Records"]
	if !ok || records.Kind != ValueList {
		return Null, locator, false, true, fmt.Errorf("Database.QueryLocator missing records")
	}
	if opener, fetcher, other := vm.handleOfAnotherUser(locator); other && apexversion.AtLeast(vm.currentMethod.APIVersion, 57) {
		return Null, locator, false, true, newExceptionError("QueryException", fmt.Sprintf("User: %.15s is not allowed to use the QueryLocator created by %.15s", fetcher, opener))
	}
	// R045/R046: the first iterator acquires the locator's records; a second
	// iterator does not acquire them again, even while the first is unexhausted.
	if opened := locator.Fields["__iteratorOpened"]; opened.Kind == ValueBool && opened.Bool {
		records = List()
	}
	iterator := Object("Database.QueryLocatorIterator")
	iterator.Fields["__values"] = List(append([]Value(nil), records.Coll.GetList()...)...)
	iterator.Fields["__index"] = Int(0)
	iterator.Fields["__queryLocator"] = locator
	locator.Fields["__iteratorOpened"] = Bool(true)
	return iterator, locator, true, true, nil
}

func (vm *VM) callQueryLocatorIterator(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	if strings.EqualFold(method, "hasNext") {
		method = "hasNext"
	} else if strings.EqualFold(method, "next") {
		method = "next"
	}
	loaded := receiver.Fields["__loaded"]
	mutated := false
	if len(args) == 0 && (!loaded.Bool || loaded.Kind != ValueBool) {
		page, err := vm.databaseQueryHandlePage(receiver.Fields["__queryLocator"], receiver.Fields["__values"].Coll.GetList())
		if err != nil {
			return Null, receiver, false, true, err
		}
		// N007-N010: acquire/charge the first page lazily on hasNext or next.
		if err := vm.incrementLimit("queryRows", len(page.Coll.GetList())); err != nil {
			return Null, receiver, false, true, err
		}
		written := vm.heapBoundNativeWrite(&receiver)
		receiver.Fields["__values"] = page
		receiver.Fields["__loaded"] = Bool(true)
		written()
		mutated = true
	}
	value, updated, advanced, handled, err := vm.callIteratorMember(receiver, method, args)
	return value, updated, mutated || advanced, handled, err
}

// api67_access_defaults rows std_g5/std_trg_bind/std_trg_dyn: when a Standard
// User's USER_MODE getQueryLocatorWithBinds query names an inaccessible field,
// Salesforce resolves the query's binds from the Apex scope before any field
// check and ignores the bind map. A name that is not in scope is "Variable does
// not exist"; a scope value of the wrong type is a bind type error. Locals of
// completed blocks stay visible (closedSOQLIntegerKey). Queries without an
// inaccessible field use the map as usual, so this runs only on that path.
func (vm *VM) userModeLocatorScopeBindError(raw string) error {
	lookup := func(name string) (Value, error) {
		value, err := vm.lookupSOQLBind(name)
		if err == nil {
			return value, nil
		}
		if departed, ok := vm.closedSOQLLocals[closedSOQLIntegerKey(name)]; ok {
			return departed, nil
		}
		if departed, ok := vm.closedSOQLLocals[strings.ToLower(name)]; ok {
			return departed, nil
		}
		return Null, newExceptionError("QueryException", "Variable does not exist: "+name)
	}
	if _, err := vm.expandSOQLBindsWith(raw, lookup, nil, ""); err != nil {
		return err
	}
	return vm.validateDynamicSOQLBindsWith(raw, lookup)
}

func (vm *VM) locatorScopeBindPrecedesDenial(err error) bool {
	var thrown *apexThrowError
	if !errors.As(err, &thrown) || thrown.value.Fields == nil {
		return false
	}
	message := thrown.value.Fields["message"].Text
	return strings.HasPrefix(message, "No such column ") ||
		vm.testContext != nil && vm.testContext.RunAsDepth > 0 && strings.HasPrefix(message, "sObject type '")
}
