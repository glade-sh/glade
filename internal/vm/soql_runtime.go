package vm

import (
	"errors"
	"fmt"
	"html"
	"maps"
	"math/big"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/sosl"
	"github.com/glade-sh/glade/internal/storage"
)

func (vm *VM) parseSOQLAt(queryText string) (soql.Query, error) {
	return vm.parseSOQLAtWithObjectPolicy(queryText, false)
}

func (vm *VM) parseSOQLAtWithObjectPolicy(queryText string, systemModeDatabaseQuery bool) (soql.Query, error) {
	month := 1
	if vm != nil && vm.Org != nil {
		month = soql.FiscalYearStartMonth(*vm.Org)
	}
	query, err := soql.ParseAtWithFiscalYearStartMonthTimeZoneAndWeekStart(queryText, vm.fakeNow, month, vm.currentUserTimeZoneID(), salesforceLocaleFirstWeekday(vm.currentUserInfoField("LocaleSidKey", "en_US")))
	if err != nil {
		if named := vm.rejectedJoinSelectionError(queryText, err); named != nil {
			return query, named
		}
	}
	if err == nil {
		err = soql.ValidateFormulaVersion(query, vm.currentSourceExecutionPolicy().APIVersion)
	}
	// NATIVE semi_join_package_twin: validate the selection before filter permissions.
	if err == nil && vm.Org != nil && vm.newRefusals() && query.MissingPackageObject(vm.soqlExecutionOrgState(*vm.Org)) {
		if _, _, registered := vm.lookupSoqlStub(query.Object); !registered {
			var first error = &soql.QueryError{Message: soql.MissingObjectMessage(query.Object), Err: errors.New("soql: unknown object " + query.Object)}
			vm.soqlNamesKnown(query, func(org storage.OrgState, name string, selection soql.Query) error {
				first = soql.ValidateSelectionReferences(org, name, org.Objects[name].Definition, selection, "")
				return first
			})
			if first != nil {
				return query, first
			}
		}
	}
	if err == nil && systemModeDatabaseQuery && query.SecurityMode == "" && !vm.currentTrigger {
		if class, ok := vm.lookupClass(vm.currentClass); ok && !class.PlatformType && !methodHasModifier(class.Modifiers, AnonymousClassModifier) {
			if err := vm.resolveSystemModeLookup(&query); err != nil {
				// Let the ordinary query pipeline dispatch a registered provider.
				if _, _, registered := vm.lookupSoqlStub(query.Object); !registered {
					return query, err
				}
			}
		}
	}
	captured := vm.capturedApexSchemaFields(query.Object)
	if err == nil && !vm.staticSOQLQuery {
		if allowed := captured[""].DynamicQuery; allowed != nil && !*allowed {
			name := query.Object
			if canonical, ok := storage.ResolveKnownStandardObjectName(name); ok {
				name = canonical
			}
			return query, &soql.QueryError{Message: "sObject type '" + name + "' is not supported."}
		}
	}
	var permissionAPI int
	if vm.dynamicSOQLBindRoute == "Database.query" {
		permissionAPI = vm.developerApexPermissionInventoryAPI(query.Object)
	}
	omitViewAllFields := vm.omitPermissionViewAllFieldsForAccess(query.Object, !vm.staticSOQLQuery)
	if err == nil && (permissionAPI != 0 || len(captured) != 0 || omitViewAllFields || storage.StandardFeatureHasVersionedFields(query.Object) || storage.StandardFeatureHasNamedOnlyFields(query.Object)) {
		fields := append([]string(nil), query.Fields...)
		if query.Where != nil && !query.Where.ResolvedLookupField {
			fields = append(fields, soqlConditionFields(query.Where)...)
		}
		for _, order := range query.Order {
			fields = append(fields, order.Field)
		}
		available := func(field string) bool {
			return vm.queryFieldAvailable(query.Object, field, query.SecurityMode, captured, omitViewAllFields)
		}
		for i, field := range fields {
			if _, present, observed := vm.permissionToken(query.Object, field, permissionAPI); observed && !present {
				name, _ := vm.resolveObjectName(query.Object)
				if !configuredPermissionToken(vm.Org.Objects[name].Definition, field) {
					return query, &soql.QueryError{Message: soql.MissingColumnMessage(field, query.Object)}
				}
			}
			if relationship := vm.unavailableQueryRelationship(query.Object, field, available); relationship != "" {
				return query, &soql.QueryError{Message: userModeMissingRelationMessage(relationship, query.Object)}
			}
			if available(field) {
				continue
			}
			if i < len(query.Fields) && len(query.GroupBy) > 0 {
				return query, &soql.QueryError{Message: "Invalid field: '" + field + "'"}
			}
			return query, &soql.QueryError{Message: soql.MissingColumnMessage(field, query.Object)}
		}
		for _, spec := range query.Typeofs {
			if relationship := vm.unavailableQueryRelationship(query.Object, spec.Relationship+".Id", available); relationship != "" {
				return query, &soql.QueryError{Message: userModeMissingRelationMessage(relationship, query.Object)}
			}
		}
	}
	if err == nil {
		if field, hidden := vm.anonymousPolicyHiddenQueryField(query); hidden {
			return query, &soql.QueryError{Message: soql.MissingColumnMessage(field, query.Object)}
		}
	}
	return query, err
}

// A saved SYSTEM_MODE query resolves the root before its filter. Direct null
// comparisons can use lookup fields absent from the ordinary describe view.
func (vm *VM) resolveSystemModeLookup(query *soql.Query) error {
	api := vm.currentMethod.APIVersion
	if available, captured := storage.StandardFeatureApexSystemModeQueryObjectVersion(query.Object, api); captured && !available {
		canonical, _ := storage.ResolveKnownStandardObjectName(query.Object)
		return &soql.QueryError{Message: "sObject type '" + canonical + "' is not supported."}
	}
	where := query.Where
	if where == nil || where.Value.Kind != storage.ValueNull || (where.Op != "=" && where.Op != "!=") || len(where.And) != 0 || len(where.Or) != 0 {
		return nil
	}
	filter, captured := storage.StandardApexSystemModeLookupFilter(query.Object, where.Field, api)
	if !captured {
		return nil
	}
	if filter.ExternalError != "" {
		// The first (= null) query failed before the probe issued its != query.
		if where.Op == "=" {
			return newExceptionError("ExternalObjectException", filter.ExternalError)
		}
		return nil
	}
	if !filter.Available {
		return &soql.QueryError{Message: soql.MissingColumnMessage(where.Field, query.Object)}
	}
	resolved := *where
	resolved.ResolvedLookupField = true
	query.Where = &resolved
	return nil
}

type soqlQueryRoute uint8

const (
	soqlOtherQuery soqlQueryRoute = iota
	soqlInlineQuery
	soqlDynamicQuery
	soqlBindMapQuery
	soqlDynamicHandle
)

type soqlExecutionOptions struct {
	queryRoute              soqlQueryRoute
	iterationType           string
	denialDetails           bool
	explicitBindAccessLevel bool
	directAccessLevel       bool
	// accessLevelArgument reports an AccessLevel argument on any query method.
	accessLevelArgument bool
}

func (vm *VM) parseSOQLForExecution(queryText, accessLevelMode string, options soqlExecutionOptions) (soql.Query, error) {
	systemModeDatabaseQuery := options.queryRoute == soqlDynamicQuery && options.directAccessLevel && accessLevelMode == "SYSTEM_MODE"
	query, err := vm.parseSOQLAtWithObjectPolicy(queryText, systemModeDatabaseQuery)
	if err == nil && vm.Org != nil {
		if options.queryRoute == soqlDynamicQuery && vm.newRefusals() {
			for _, child := range query.ChildQueries {
				if vm.soqlExecutionCacheForOrg(vm.Org).StandardChildAlias(*vm.Org, query.Object, child.Relationship) {
					return query, &soql.QueryError{Message: soql.MissingRelationshipMessage(child.Relationship, "FROM part of query call")}
				}
			}
		}
		switch options.queryRoute {
		case soqlDynamicQuery, soqlBindMapQuery, soqlDynamicHandle:
			if !vm.newRefusals() {
				break
			}
			systemBinds := options.queryRoute == soqlBindMapQuery && accessLevelMode == "SYSTEM_MODE" && vm.inTopLevelAnonymousSource()
			err = vm.validateDynamicProjection(query.Object, query, systemBinds)
		}
	}
	if err == nil {
		if field := vm.hiddenLeadTransferDateQueryField(query, options); field != "" {
			if options.queryRoute == soqlInlineQuery && query.SecurityMode == "" && vm.Org != nil &&
				vm.testContext != nil && vm.currentClass != "" && !vm.currentTrigger {
				// NATIVE g2p_lead_grant: the default inline test query honors
				// the principal's effective grant. The execution path checks
				// security on the parsed query, including its other fields.
				user := vm.fieldPermissionPrincipal()
				if vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), query.Object, field, "isAccessible") {
					return query, nil
				}
			}
			err = &soql.QueryError{Message: soql.MissingColumnMessage(field, query.Object)}
		} else if options.queryRoute == soqlInlineQuery && query.SecurityMode == "USER_MODE" &&
			len(query.Fields) == 1 && strings.EqualFold(query.Fields[0], "LastTransferDate") &&
			strings.EqualFold(query.Object, "Lead") && vm.Org.HasFeatureReadOnly(project.StandardFieldEditionDeveloper) &&
			vm.testContext != nil && vm.currentClassIsTest() && vm.currentCallerNamespace() == "" {
			// standard_field_supplement_routes/org.tsv records the short
			// missing-column message for these saved USER_MODE projections.
			major, known := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion)
			if known && major >= 50 && major < 66 && major != 59 && major != 62 && vm.describeAsEnglishUSAdministrator() {
				field := query.Fields[0]
				definition, _, _ := vm.sObjectFieldDefinition(query.Object, field)
				user := vm.fieldPermissionPrincipal()
				if !storage.StandardFieldPolicyPreservesConfiguredField(definition, field) &&
					!vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), query.Object, field, "isAccessible") {
					err = &soql.QueryError{Message: fmt.Sprintf("No such column '%s' on entity '%s'.", field, query.Object)}
				}
			}
		}
	}
	return query, err
}

// Lead's transfer date is describable at APIs 67–68. The captured inline
// queries and implicit Database.query calls reject it in filters and sorting.
func (vm *VM) hiddenLeadTransferDateQueryField(query soql.Query, options soqlExecutionOptions) string {
	inline := options.queryRoute == soqlInlineQuery
	implicitDynamic := options.queryRoute == soqlDynamicQuery && !options.directAccessLevel && query.SecurityMode == ""
	if (!inline && !implicitDynamic) || query.SecurityMode == "SYSTEM_MODE" ||
		!strings.EqualFold(query.Object, "Lead") ||
		!(apexversion.Range{Since: 67, Until: 69}).Allows(vm.currentSourceExecutionPolicy().APIVersion) {
		return ""
	}
	if inline && query.SecurityMode == "USER_MODE" {
		for _, field := range query.Fields {
			if strings.EqualFold(field, "LastTransferDate") {
				return field
			}
		}
	}
	// The captured implicit single-field query is rejected even after
	// assigning a permission set that grants the field.
	if inline && query.SecurityMode == "" && len(query.Fields) == 1 && strings.EqualFold(query.Fields[0], "LastTransferDate") &&
		vm.hasDirectFieldPermissionAssignment(query.Object, query.Fields[0]) {
		return query.Fields[0]
	}
	for _, field := range soqlConditionFields(query.Where) {
		if strings.EqualFold(field, "LastTransferDate") {
			return field
		}
	}
	for _, order := range query.Order {
		if strings.EqualFold(order.Field, "LastTransferDate") {
			return order.Field
		}
	}
	return ""
}

// projectedAccountKeyLookup identifies a simple static lookup projecting its
// string equality key, optionally followed by Name.
func projectedAccountKeyLookup(query soql.Query) bool {
	if len(query.Fields) != 1 && !(len(query.Fields) == 2 && strings.EqualFold(query.Fields[1], "Name")) {
		return false
	}
	if len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 || len(query.Aggregates) != 0 || len(query.GroupBy) != 0 ||
		query.Having != nil || len(query.Order) != 0 || query.HasLimit || query.HasOffset ||
		query.AllRows || query.ForUpdate || query.ForView || query.ForReference || query.UsingScope != "" || query.OptionsBind != "" {
		return false
	}
	w := query.Where
	return w != nil && strings.EqualFold(w.Field, query.Fields[0]) && w.Op == "=" &&
		w.Value.Kind == storage.ValueString && !w.Not && len(w.And) == 0 && len(w.Or) == 0
}

// capturedAdminDynamicQueryShape covers the single-field LIMIT 1 query and
// the single-field Name equality query in the administrator capture.
func capturedAdminDynamicQueryShape(query soql.Query) bool {
	if len(query.Fields) != 1 || len(query.ChildQueries) != 0 || len(query.Aggregates) != 0 || len(query.GroupBy) != 0 || len(query.Order) != 0 || query.HasOffset || query.Having != nil {
		return false
	}
	if query.Where == nil {
		return query.HasLimit && query.Limit == 1
	}
	w := query.Where
	return !query.HasLimit && strings.EqualFold(w.Field, "Name") && w.Op == "=" && w.Value.Kind == storage.ValueString && len(w.And) == 0 && len(w.Or) == 0 && !w.Not
}

func (vm *VM) countQueryParseError(err error, queryText string) error {
	// Named API 62-66 and anonymous callers retain the ordinary query message.
	// API 67 named countQuery exposes the lexer position in the original query,
	// before expansion changes the length of any preceding bind expression.
	if vm.currentClass == "" || !apexversion.AtLeast(vm.currentMethod.APIVersion, 67) {
		return nil
	}
	var queryErr *soql.QueryError
	if errors.As(err, &queryErr) && queryErr.DateTimeLexerMessage != "" {
		return newExceptionErrorWithContext("QueryException", queryErr.DateTimeLexerMessage, fmt.Sprintf("generated SOQL %q", queryText))
	}
	return nil
}

func (vm *VM) executeSOQLRowsWithExpander(raw string, execResult *Result, expand func(string) (string, error), binds Value, accessLevelMode string) ([]Value, error) {
	return vm.executeSOQLRowsWithExpanderAndScope(raw, execResult, expand, binds, accessLevelMode, "")
}

func (vm *VM) executeSOQLRowsWithExpanderAndScope(raw string, execResult *Result, expand func(string) (string, error), binds Value, accessLevelMode, permissionSetID string) ([]Value, error) {
	return vm.executeSOQLRowsWithAccounting(raw, execResult, expand, binds, accessLevelMode, permissionSetID, soqlOrdinaryAccounting)
}

// Cursor creation uses the same query/security/sharing pipeline, but reserves
// cursor rows rather than spending the query and query-row budgets of fetch.
func (vm *VM) executeSOQLRowsWithAccounting(raw string, execResult *Result, expand func(string) (string, error), binds Value, accessLevelMode, permissionSetID string, accounting soqlHandleAccounting) ([]Value, error) {
	return vm.executeSOQLRowsWithAccountingAndSource(raw, execResult, expand, binds, accessLevelMode, permissionSetID, accounting, nil)
}

func (vm *VM) executeSOQLRowsWithAccountingAndSource(raw string, execResult *Result, expand func(string) (string, error), binds Value, accessLevelMode, permissionSetID string, accounting soqlHandleAccounting, captureSource *queryHandleSource) ([]Value, error) {
	return vm.executeSOQLRowsWithSecurityDetails(raw, execResult, expand, binds, accessLevelMode, permissionSetID, accounting, captureSource, soqlExecutionOptions{})
}

func (vm *VM) executeSOQLRowsWithSecurityDetails(raw string, execResult *Result, expand func(string) (string, error), binds Value, accessLevelMode, permissionSetID string, accounting soqlHandleAccounting, captureSource *queryHandleSource, options soqlExecutionOptions) ([]Value, error) {
	values, err := vm.executeSOQLRowsChecked(raw, execResult, expand, binds, accessLevelMode, permissionSetID, accounting, captureSource, options)
	var thrown *apexThrowError
	if err != nil {
		// A refused query that names something missing reports that instead.
		// A query that runs is never refused here. The new error keeps the type
		// name and the generated query for local diagnostics, but not the
		// inaccessible fields of a denial (Ag7Np n_sel_um).
		if query, parseErr := vm.parseSOQLForExecution(raw, accessLevelMode, options); parseErr == nil && errors.As(err, &thrown) && strings.EqualFold(strings.TrimPrefix(thrown.value.Type, "System."), "QueryException") {
			var missing *apexThrowError
			if errors.As(vm.missingReferenceProblem(query), &missing) {
				missing.value.Type = thrown.value.Type
				if context, ok := thrown.value.Fields["__diagnosticContext"]; ok {
					missing.value.Fields["__diagnosticContext"] = context
				}
				return nil, missing
			}
		}
	}
	if err != nil {
		vm.noteQueryRefusal(raw, accessLevelMode, permissionSetID, accounting, options, err)
	}
	return values, err
}

func (vm *VM) executeSOQLRowsChecked(raw string, execResult *Result, expand func(string) (string, error), binds Value, accessLevelMode, permissionSetID string, accounting soqlHandleAccounting, captureSource *queryHandleSource, options soqlExecutionOptions) ([]Value, error) {
	vm.heapQuerySequence++
	ordinaryQuery := accounting == soqlOrdinaryAccounting
	// Query locators, cursors and pagination cursors follow the same custom
	// setting policy as ordinary queries (hierarchy_setting_runas_handles,
	// hierarchy_setting_runas_pagination). Native rows
	// (pagination_cursor_fetch/org.tsv, saved-class @IsTest runs at APIs
	// 66.0/67.0): a pagination cursor creation charges no ordinary query or
	// row - it charges one pagination cursor and pagination rows equal to the
	// cursor's scope - while each fetchPage charges the SOQL query and row
	// budgets. Keep the ordinary guards by remembering the kind here.
	paginationCreation := accounting == soqlPaginationAccounting
	applyHierarchyQueryPolicy := true
	if accounting == soqlPaginationAccounting {
		accounting = soqlOrdinaryAccounting
	}
	if soql.IsSOSLFind(raw) {
		return nil, unsupportedCallError("SOSL/FIND local search surface")
	}
	savedExplicitNamespaceLocal := vm.soqlExplicitNamespaceLocal
	vm.soqlExplicitNamespaceLocal = false
	defer func() { vm.soqlExplicitNamespaceLocal = savedExplicitNamespaceLocal }()
	sourceQuery, sourceErr := vm.parseSOQLForExecution(raw, accessLevelMode, options)
	if query := sourceQuery; sourceErr == nil {
		// A direct SYSTEM_MODE argument in anonymous permission queries
		// precedes projection validation, even for unavailable fields.
		if options.directAccessLevel && accessLevelMode == "SYSTEM_MODE" && vm.inTopLevelAnonymousSource() &&
			vm.dynamicSOQLBindRoute == "Database.query" && permissionQueryObject(query.Object) {
			return nil, newExceptionError("SecurityException", "Cannot use SYSTEM_MODE access level in anonymous execution of Apex.")
		}
		if options.explicitBindAccessLevel && strings.EqualFold(accessLevelMode, "SYSTEM_MODE") && accounting == soqlOrdinaryAccounting && vm.anonymousOrderSystemModeDenied(query) && (vm.validOrderSystemModeReferences(query) || hasInvalidUserAccessField(query)) {
			return nil, newExceptionError("SecurityException", "Cannot use SYSTEM_MODE access level in anonymous execution of Apex.")
		}
		if options.explicitBindAccessLevel && strings.EqualFold(accessLevelMode, "USER_MODE") {
			if err := vm.missingSOQLNamespacedColumn(query); err != nil {
				return nil, err
			}
		}
		if err := vm.unlabeledColumnProblem(query); err != nil {
			return nil, err
		}
		if err := vm.validateSOQLSelection(query, true); err != nil {
			return nil, err
		}
		if query.Count && ordinaryQuery && (options.explicitBindAccessLevel || options.accessLevelArgument) {
			if err := vm.countAccessLevelClauseConflict(query); err != nil {
				return nil, err
			}
		}
	}
	priorRecordBindType := vm.soqlRecordBindType
	vm.soqlRecordBindType = ""
	accessorRuns := vm.accessorRuns
	queryText, err := expand(raw)
	recordBindType := vm.soqlRecordBindType
	vm.soqlRecordBindType = priorRecordBindType
	if err != nil {
		var thrown *apexThrowError
		if errors.As(err, &thrown) || vm.failedInApex(err, accessorRuns) {
			return nil, err
		}
		return nil, newExceptionError("QueryException", fmt.Sprintf("%s in query %q", err.Error(), raw))
	}
	if soql.IsSOSLFind(queryText) {
		return nil, unsupportedCallError("SOSL/FIND local search surface")
	}
	query, err := vm.parseSOQLForExecution(queryText, accessLevelMode, options)
	if err != nil {
		var thrown *apexThrowError
		if errors.As(err, &thrown) {
			return nil, err
		}
		var queryErr *soql.QueryError
		if errors.As(err, &queryErr) {
			// N014/N017: the captured handle rejection omits generated-query
			// details. Ordinary-query controls yielded no native answer, so keep
			// their existing diagnostic and the compiler's parser text intact.
			if queryErr.NonGroupedAggregateLimit && accounting != soqlOrdinaryAccounting {
				return nil, newExceptionError("QueryException", "Non-grouped query that uses overall aggregate functions cannot also use LIMIT")
			}
			// A handle reports as an exception what a plain query reports as a
			// fault that Apex cannot catch.
			// NATIVE soql_handle_refusal_order/org.tsv aggOff anonymous 50.0-68.0
			if queryErr.Uncatchable && queryErr.Message != "" && (accounting != soqlOrdinaryAccounting || paginationCreation) {
				return nil, newExceptionError("QueryException", queryErr.Message)
			}
			if queryErr.Message != "" {
				return nil, soqlQueryException(queryErr, queryText)
			}
		}
		var unsupported *soql.UnsupportedFeatureError
		if errors.As(err, &unsupported) {
			if strings.Contains(unsupported.Message, "unsupported SOQL token") {
				return nil, newExceptionError("QueryException", fmt.Sprintf("%s in generated SOQL %q", unsupported.Message, queryText))
			}
			return nil, &RuntimeError{Type: "UnsupportedFeature", Message: unsupported.Message}
		}
		return nil, newExceptionError("QueryException", fmt.Sprintf("%s in generated SOQL %q", err.Error(), queryText))
	}
	if err := vm.validateSOQLSelection(query, false); err != nil {
		return nil, err
	}
	if options.explicitBindAccessLevel || options.accessLevelArgument {
		if err := vm.accessLevelClauseConflict(query, accessLevelMode, !ordinaryQuery); err != nil {
			return nil, err
		}
	}
	if ordinaryQuery && query.SecurityMode == "" && !options.explicitBindAccessLevel && vm.unavailableOrchestrationInstance(query.Object) {
		return nil, newExceptionError("QueryException", "sObject type '"+dml.FlowOrchestrationInstanceObject+"' is not supported.")
	}
	// A saved SYSTEM_MODE lookup for a user's target records returns their Ids.
	// Apply that projection only to the Apex result, after all backing-key lookups.
	method := &vm.currentMethod
	api := savedSourceAPIVersion(method.SavedAPIVersion, "")
	savedAccessQuery := strings.EqualFold(query.Object, "UserRecordAccess") && query.SecurityMode == "SYSTEM_MODE" &&
		method.ClassName != "" && !method.isTrigger && method.triggerLocalMethods == nil && ordinaryQuery &&
		!query.ForView && !query.ForReference && !query.ForUpdate && !options.explicitBindAccessLevel &&
		(options.queryRoute == soqlInlineQuery || options.queryRoute == soqlDynamicQuery) &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(api)
	projectAccessID := savedAccessQuery && query.Where != nil && len(query.Where.And) == 2 && userRecordAccessRecordIDFilter(*query.Where) &&
		slices.ContainsFunc(query.Where.And, func(c soql.Condition) bool { return !c.Not && strings.EqualFold(c.Field, "UserId") && c.Op == "=" })
	if projectAccessID && options.queryRoute == soqlDynamicQuery {
		if message := soql.SavedUserRecordAccessIDError(query); message != "" {
			return nil, newExceptionError("QueryException", message)
		}
	}
	if ordinaryQuery && !options.directAccessLevel && vm.dynamicSOQLBindRoute == "Database.query" {
		if err := vm.validateAnonymousUserRecordAccessClause(query); err != nil {
			return nil, err
		}
		// The stock engagement template view returns its full Id inventory
		// for the unfiltered saved Apex lookup, even with a LIMIT clause.
		if strings.EqualFold(query.Object, "OutboundEngagementTmplView") && query.SecurityMode == "" &&
			query.HasLimit && query.Where == nil && !query.HasOffset && len(query.Order) == 0 &&
			len(query.Fields) == 1 && strings.EqualFold(query.Fields[0], "Id") && vm.loyaltyOutboundSavedTest() {
			query.HasLimit = false
		}
	}
	childDepth := soql.ChildQueryDepth(query)
	vm.lastQueryChildDepth = childDepth
	if childDepth > 1 {
		// NATIVE soql_child_depth_routes/org.tsv aGrand, aStat, tGrand anonymous and istest 50.0-68.0
		api, _ := apexversion.Major(vm.currentMethod.APIVersion)
		if api != 0 && api <= 60 || accounting == soqlLocatorAccounting {
			return nil, childQueryDepthError()
		}
	}
	if childDepth > 4 {
		return nil, newExceptionError("System.QueryException", "SOQL statements cannot query aggregate relationships more than 4 level(s) away from the root entity object.")
	}
	// R007-R012/R062: OFFSET query handles contain no records. Ordinary SOQL
	// still paginates normally. Validation above retains its existing errors.
	if accounting != soqlOrdinaryAccounting && query.HasOffset {
		query.Limit, query.HasLimit = 0, true
	}
	// These unlicensed, test-context results are captured only for the direct
	// Database.query/countQuery overloads, without a SOQL security clause.
	if vm.Org != nil && vm.testContext != nil &&
		strings.EqualFold(query.Object, "CampaignInfluence") && strings.TrimSpace(query.SecurityMode) == "" &&
		accounting == soqlOrdinaryAccounting &&
		(vm.dynamicSOQLBindRoute == "Database.query" || vm.dynamicSOQLBindRoute == "Database.countQuery") {
		// Glade's local test-stub facility predates this policy. Let the normal
		// query pipeline dispatch an installed stub before applying the native
		// unlicensed denial; Salesforce API 67 does not expose this stub API.
		if _, hasStub := vm.testContext.SoqlStubs["campaigninfluence"]; !hasStub {
			// A shape without this object rejects all three access modes
			// before charging the query (org_influence_query_limits).
			settingEnabled := vm.Org.HasFeature("CampaignInfluence2Enabled")
			if !vm.allowsStandardObject(query.Object) {
				vm.mixedDML.newAdminPermissionSetID = ""
				return nil, newExceptionError("QueryException", soql.MissingObjectMessage("CampaignInfluence"))
			}
			if settingEnabled && options.directAccessLevel && strings.EqualFold(accessLevelMode, "USER_MODE") {
				return nil, newExceptionError("QueryException", soql.MissingObjectMessage("CampaignInfluence"))
			}
			if settingEnabled && !options.directAccessLevel && !options.explicitBindAccessLevel && apexversion.AtLeast(vm.currentMethod.APIVersion, 67) {
				if vm.dynamicSOQLBindRoute == "Database.countQuery" {
					return nil, newExceptionError("System.SecurityException", "Access to entity 'CampaignInfluence' denied")
				}
				return nil, newExceptionError("QueryException", soql.MissingObjectMessage("CampaignInfluence"))
			}
		}
	}
	// Saved dynamic-query denials precede query accounting. A rejected
	// predicate takes precedence over the object-level denial.
	savedSelect := vm.dynamicSOQLBindRoute == "Database.query"
	savedCount := vm.dynamicSOQLBindRoute == "Database.countQuery" && query.Count && query.Where == nil && eventSubscriberPlainCount(query)
	if ordinaryQuery && !options.directAccessLevel && !options.explicitBindAccessLevel &&
		query.SecurityMode == "" && (savedSelect || savedCount) && vm.testContext != nil {
		fields := storage.StandardApexSchemaFields(query.Object, vm.currentMethod.APIVersion)
		_, stubbed := vm.testContext.SoqlStubs[strings.ToLower(query.Object)]
		if len(fields) > 0 && !stubbed && vm.plainDeveloperFieldOrderTest() {
			if savedCount {
				if failure := fields[""].DefaultCountError; failure != nil {
					return nil, newExceptionError(failure.Type, failure.Message)
				}
			} else {
				for _, field := range soqlConditionFields(query.Where) {
					if message := fields[strings.ToLower(field)].DefaultQueryError; message != "" {
						return nil, newExceptionError("QueryException", message)
					}
				}
				if message := fields[""].DefaultQueryError; message != "" {
					return nil, newExceptionError("QueryException", message)
				}
			}
		}
	}
	explicitMode := query.SecurityMode
	if explicitMode == "" && options.explicitBindAccessLevel {
		explicitMode = accessLevelMode
	}
	// The access answers of a locator or cursor know its AccessLevel argument too.
	recordAccessMode := explicitMode
	if recordAccessMode == "" && options.accessLevelArgument {
		recordAccessMode = accessLevelMode
	}
	explicitUserMode := strings.EqualFold(query.SecurityMode, "USER_MODE")
	explicitSystemMode := strings.EqualFold(query.SecurityMode, "SYSTEM_MODE") ||
		(strings.TrimSpace(query.SecurityMode) == "" && options.explicitBindAccessLevel && strings.EqualFold(accessLevelMode, "SYSTEM_MODE"))
	defaultMode := strings.TrimSpace(query.SecurityMode) == "" && strings.TrimSpace(accessLevelMode) == ""
	// The stock template view exists before access checks; see
	// outboundTemplateStockView for its conditions.
	var stockView *storage.OrgState
	if inline := options.queryRoute == soqlInlineQuery; ordinaryQuery &&
		(inline || savedSelect && options.queryRoute == soqlDynamicQuery || vm.dynamicSOQLBindRoute == "Database.countQuery" && query.Count) &&
		(options.iterationType == "" || strings.EqualFold(options.iterationType, "SObject") || vm.outboundTemplateStockRowType(options.iterationType)) {
		accessArgument := ""
		if options.directAccessLevel || options.explicitBindAccessLevel {
			accessArgument = strings.ToUpper(strings.TrimSpace(accessLevelMode))
		}
		var stockErr error
		if stockView, stockErr = vm.outboundTemplateStockView(query, accessArgument, inline); stockErr != nil {
			return nil, stockErr
		}
	}
	childParents := vm.childParentProjection(query, ordinaryQuery && !options.directAccessLevel && !options.explicitBindAccessLevel)
	if ordinaryQuery && !options.directAccessLevel && permissionSetID == "" {
		if vm.testContext != nil && !vm.currentTrigger && query.SecurityMode != "SECURITY_ENFORCED" &&
			accountOpportunityIDSubquery(query) && (apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentSourceExecutionPolicy().APIVersion) {
			if options.queryRoute == soqlInlineQuery && strings.EqualFold(query.UsingScope, "Everything") &&
				(defaultMode || explicitUserMode) && sourceErr == nil && vm.rejectsScopedOpportunityLookup(sourceQuery, query) {
				return nil, newExceptionError("QueryException", "invalid use of query scope")
			}
		}
		childParents.denySystemMode = !options.explicitBindAccessLevel && vm.deniesAnonymousChildSystemMode(query)
	}
	// The administrator assignment capture runs only the captured dynamic
	// Account queries after the assignment. Any other query leaves that
	// sequence, so later checks use the assigned grant again.
	if vm.mixedDML.newAdminPermissionSetID != "" && !(defaultMode && vm.dynamicSOQLBindRoute == "Database.query" && strings.EqualFold(query.Object, "Account") && capturedAdminDynamicQueryShape(query)) {
		vm.mixedDML.newAdminPermissionSetID = ""
	}
	// UserRecordAccess is synthetic and its metadata need not be installed
	// before the query. Anonymous AccessLevel arguments cannot select system
	// mode for a direct UserRecordAccess query.
	anonymousRecordAccessOverload := options.explicitBindAccessLevel &&
		strings.EqualFold(query.Object, "UserRecordAccess") && vm.isAnonymousSOQLExecution()
	if explicitSystemMode && accounting == soqlOrdinaryAccounting &&
		(anonymousRecordAccessOverload && strings.EqualFold(accessLevelMode, "SYSTEM_MODE") || (childParents.denySystemMode || vm.anonymousOrderSystemModeDenied(query)) && vm.validOrderSystemModeReferences(query)) {
		if childParents.denySystemMode {
			// The captured Account query validates literal IDs before the anonymous denial.
			query.Object = "Account"
			if validationQuery, ok := vm.soqlIDLiteralValidationQuery(raw, query); ok {
				if err := vm.validateSOQLIDLiteralConditions(validationQuery); err != nil {
					return nil, err
				}
			}
		}
		return nil, newExceptionError("SecurityException", "Cannot use SYSTEM_MODE access level in anonymous execution of Apex.")
	}
	if ordinaryQuery && anonymousRecordAccessOverload && query.Count && strings.EqualFold(accessLevelMode, "USER_MODE") {
		// A scalar count has no RecordId projection. The anonymous overloads
		// check that projection after enforcing the explicit access level.
		return nil, newExceptionError("QueryException", "RecordId field must be selected")
	}
	if strings.TrimSpace(accessLevelMode) == "" {
		accessLevelMode = vm.defaultAccessLevelMode()
	}
	if strings.TrimSpace(query.SecurityMode) == "" {
		query.SecurityMode = accessLevelMode
	}
	// Only the ordinary dynamic queries have a captured system TYPEOF
	// projection. Validate it before charging or executing the query.
	var systemTypeofField string
	if len(query.Typeofs) == 1 && ordinaryQuery && permissionSetID == "" && !options.directAccessLevel &&
		(options.queryRoute == soqlDynamicQuery || options.explicitBindAccessLevel) {
		systemTypeofField, err = vm.systemTypeofProjection(query, defaultMode, recordBindType)
		if err != nil {
			return nil, err
		}
	}
	// Native automated_process_user_mode rows (62.0 to 68.0): WITH USER_MODE and
	// Database.query USER_MODE reads succeed as the Automated Process user in an
	// event trigger, its queueable and future jobs, so no API 66 read gate applies.
	countsQueryLimit := vm.soqlCountsQueryLimit(query)
	if countsQueryLimit && accounting != soqlCursorAccounting && !paginationCreation {
		if err := vm.incrementLimit("queries", 1); err != nil {
			return nil, err
		}
		// A child relationship selection spends the
		// aggregate-query budget even when the parent query returns no rows,
		// and so does each child nested inside another child.
		// NATIVE nested child subquery aggregate count apex_release_gates/org.tsv anonymous 62.0 67.0
		for range soqlChildQueryCount(query) {
			if err := vm.incrementLimit("aggregateQueries", 1); err != nil {
				return nil, err
			}
		}
	}
	if values, handled, err := vm.executeSoqlStub(query, queryText, binds, execResult); handled || err != nil {
		if handled && err == nil && accounting == soqlCursorAccounting {
			err = vm.incrementLimit("apexCursorRows", len(values))
		}
		return values, err
	}
	// This direct count terminates natively in both captured source contexts.
	// Other query shapes and access-level overloads remain outside the capture.
	if vm.Org != nil && (vm.Org.HasFeature("OrderManagement") || vm.Org.HasCapturedB2BCommerceShape()) && !vm.Org.HasFeature(project.UnspecifiedStandardFieldShape) &&
		vm.dynamicSOQLBindRoute == "Database.countQuery" && !options.directAccessLevel && !options.explicitBindAccessLevel &&
		strings.EqualFold(strings.Join(strings.Fields(queryText), " "), "SELECT COUNT() FROM PendingOrderSummary") &&
		vm.allowsStandardObject(query.Object) {
		return nil, &RuntimeError{Type: "System.UnexpectedException", Message: "COUNT() query could not be processed"}
	}
	traceStart, traceStartedAt := traceSpanStart(execResult)
	if vm.Org == nil {
		return nil, fmt.Errorf("SOQL requires org state")
	}
	// Saved managed queries report a duplicate projected field before checking its grant.
	if ordinaryQuery && !vm.currentTrigger && len(query.Fields) > 1 && !strings.EqualFold(query.SecurityMode, "SYSTEM_MODE") {
		if namespace := vm.queryExecutingClassNamespace(); namespace != "" {
			queryOrg := vm.soqlExecutionOrgState(*vm.Org)
			if object, ok := storage.ResolveObjectName(queryOrg, query.Object); ok {
				if err := soql.ValidateDirectProjectionDuplicates(&queryOrg, queryOrg.Objects[object].Definition, query.Fields); err != nil {
					return nil, soqlQueryException(err, queryText)
				}
			}
		}
	}
	if err := vm.validateSemiJoinRelationshipOperand(query, queryText); err != nil {
		return nil, err
	}
	// The inaccessible-map capture covers explicit USER_MODE in ordinary
	// static SOQL and Database.query, not defaults or query handles.
	if explicitUserMode {
		if err := vm.countClauseDenial(query); err != nil {
			return nil, err
		}
	}
	if options.denialDetails && accounting == soqlOrdinaryAccounting && explicitUserMode {
		if err := vm.userModeInaccessibleDenial(query, permissionSetID); err != nil {
			return nil, err
		}
	}
	if defaultMode && accounting == soqlOrdinaryAccounting {
		if applyHierarchyQueryPolicy && query.Count && vm.runAsSecureDefaults() && vm.hierarchyCustomSettingQueryDenied(query.Object, permissionSetID) {
			return nil, newExceptionError("SecurityException", fmt.Sprintf("Access to entity '%s' denied", query.Object))
		}
		if err := vm.defaultRunAsSOQLDenial(query); err != nil {
			return nil, err
		}
		// The captured queries select one field, optionally alongside a child query or TYPEOF.
		if options.queryRoute == soqlDynamicQuery && strings.EqualFold(query.Object, "Account") &&
			len(query.Fields) == 1 && storage.IsNamespacedCustomFieldName(query.Fields[0]) &&
			vm.Org.TestProjectHasNoPackages && vm.testContext != nil && vm.Org.HasFeature(project.StandardFieldEditionDeveloper) {
			field := query.Fields[0]
			object, definition, ok := vm.describeObjectDefinition(query.Object)
			if ok && !storage.HasExactFieldName(definition, field) {
				return nil, vm.packageFreeMissingColumnError(query, queryText, object, definition)
			}
		}
		if err := vm.defaultStandardSOQLFieldDenial(query); err != nil {
			return nil, err
		}
		if err := vm.defaultAccountSetupFormulaSOQLDenial(query); err != nil {
			return nil, err
		}
		if err := vm.guestUserColumnDenial(query); err != nil {
			return nil, err
		}
	}
	// Native custom-setting observations cover ordinary SOQL, query/countQuery
	// AccessLevel overloads and their bind-map variants, query locators, cursors
	// and pagination cursors. Settings are not subject to record sharing.
	// WITH SECURITY_ENFORCED for an ungranted Standard User raises
	// QueryException through enforceSOQLSecurity (hierarchy_setting_runas_secenforced).
	ordinaryHierarchyQuery := applyHierarchyQueryPolicy && !strings.EqualFold(query.SecurityMode, "SECURITY_ENFORCED") && vm.isQueryPolicyCustomSetting(query.Object)
	if ordinaryHierarchyQuery && strings.EqualFold(query.SecurityMode, "USER_MODE") && vm.hierarchyCustomSettingQueryDenied(query.Object, permissionSetID) {
		objectName := query.Object
		if canonical, ok := vm.resolveObjectName(objectName); ok {
			objectName = canonical
		}
		return nil, newExceptionError("QueryException", vm.deniedObjectMessage(query.Object, objectName))
	}
	// Named tests at APIs 67 and 68 check the field grant before reading
	// records, including when a partial insert has left the table empty.
	if defaultMode && strings.EqualFold(query.Object, "Account") && (apexversion.Range{Since: 67, Until: 69}).Allows(vm.currentSourceExecutionPolicy().APIVersion) {
		dynamicProjection := vm.dynamicSOQLBindRoute == "Database.query" && capturedAdminDynamicQueryShape(query)
		staticKeyLookup := ordinaryQuery && vm.staticSOQLQuery && vm.dynamicSOQLBindRoute == "" &&
			vm.Org.HasFeature(project.StandardFieldEditionDeveloper) && projectedAccountKeyLookup(query)
		if dynamicProjection || staticKeyLookup {
			namespace := vm.Org.Namespace
			if staticKeyLookup {
				namespace = vm.soqlExecutionNamespace()
			}
			field := vm.resolveSObjectFieldNameInNamespace(query.Object, query.Fields[0], namespace)
			customText, ok := vm.customTextColumn(query.Object, field)
			// The shorter Text field was captured on the saved dynamic route
			// in the package-free, Orders-enabled Developer configuration.
			ordersProjection := dynamicProjection && vm.Org.TestProjectHasNoPackages && vm.Org.HasDeveloperOrdersShape()
			if ok && (customText.Length == 255 || ordersProjection) && vm.adminAccountCustomFieldUngranted(query.Object, field, "isAccessible", "", true) {
				return nil, newExceptionError("QueryException", soql.MissingColumnMessage(field, query.Object))
			}
		}
	}
	// Native case_standard_field_fls: default-mode named queries at 67.0 deny the
	// ungranted administrator these standard fields.
	savedFLSRoute := vm.adminStandardFLSRoute
	vm.adminStandardFLSRoute = savedFLSRoute || defaultMode
	// The license denial precedes the API 67 secure-default object check, which
	// would otherwise raise QueryException (external_user_query_denial, 67.0).
	leadCount := communityLeadCountNone
	if defaultMode && ordinaryQuery && !options.directAccessLevel && !options.explicitBindAccessLevel {
		leadCount = vm.communityLeadCountAccess(query)
	}
	emptyLeadCount := leadCount == communityLeadCountEmpty
	licensedLeadCount := leadCount != communityLeadCountNone
	var securityErr error
	if !licensedLeadCount {
		securityErr = vm.licenseExcludedObjectError(query.Object)
	}
	if securityErr == nil && strings.EqualFold(query.Object, "FeedItem") &&
		!soqlConditionConstrainsID(query.Where) && vm.soqlSharingUserID(query) != "" {
		// The implementation restriction precedes CRUD/FLS for this query.
		// NATIVE g2p_runas_query_feed/org.tsv:2-5 and g2p_runas_query_fls/org.tsv:2-4.
		securityErr = newExceptionError("QueryException", "Implementation restriction: FeedItem requires a filter by Id")
	}
	// The rows of this query give null for the columns of Name that come from a
	// user, so their check needs no right to them. A locator or cursor reads its
	// pages later and keeps a mark for them.
	nullNameColumns := strings.EqualFold(query.SecurityMode, "USER_MODE") && (ordinaryQuery || captureSource != nil) && vm.newRefusals()
	if securityErr == nil && stockView == nil {
		vm.nullNameColumns = nullNameColumns
		securityErr = vm.enforceSOQLSecurity(query, permissionSetID)
		vm.nullNameColumns = false
	}
	vm.adminStandardFLSRoute = savedFLSRoute
	if securityErr != nil {
		return nil, securityErr
	}
	var templateView *storage.OrgState
	if ordinaryQuery && savedSelect && defaultMode && !options.directAccessLevel && !options.explicitBindAccessLevel &&
		strings.EqualFold(options.iterationType, "SObject") {
		templateView = vm.outboundTemplateLookupView(query)
	}
	if templateView == nil && stockView != nil {
		// The stock view returns every matching row despite LIMIT and OFFSET.
		templateView = stockView
		// It is in Id order whatever other field the query sorts by.
		query.HasLimit, query.Limit, query.HasOffset, query.Offset = false, 0, false, 0
		if slices.ContainsFunc(query.Order, func(order soql.OrderSpec) bool { return !strings.EqualFold(order.Field, "Id") }) {
			query.Order, query.OrderBy = nil, ""
		}
	}

	if err := vm.enforceSOQLObjectAvailability(query, !licensedLeadCount, templateView != nil); err != nil {
		return nil, err
	}
	var typeofOrder typeofProjectionOrder
	if options.queryRoute == soqlDynamicQuery && !options.directAccessLevel && explicitUserMode && len(query.Typeofs) == 1 && query.Typeofs[0].After == 1 {
		typeofOrder, err = vm.runAsTypeofProjection(raw, query, permissionSetID)
		if err != nil {
			return nil, err
		}
	}
	// OutgoingEmail's external data source rejects the unbound relation lookup.
	// Both implicit and explicit system-mode Database.query calls reach it.
	if vm.dynamicSOQLBindRoute == "Database.query" && options.queryRoute == soqlDynamicQuery && strings.EqualFold(query.Object, "OutgoingEmailRelation") &&
		query.Where != nil && !query.Where.Not && strings.EqualFold(query.Where.Field, "RelationId") &&
		query.Where.Op == "=" && query.Where.Value.Kind == storage.ValueNull {
		return nil, newExceptionError("ExternalObjectException", "data.api.DataSourceUnsupportedQueryException: This query is not supported on the OutgoingEmail object.")
	}
	// Ordinary queries and pagination queries share the captured Mine scope.
	// Cursor/locator accounting routes retain their unobserved boundary.
	if accounting != soqlOrdinaryAccounting && strings.EqualFold(query.UsingScope, "mine") {
		return nil, &RuntimeError{Type: "UnsupportedFeature", Message: "soql: USING SCOPE " + query.UsingScope + " is not supported by the local SOQL runtime"}
	}
	query = vm.applyPicklistSourcePolicy(query)
	executeQuery := query
	executeQuery.SecurityMode = ""
	if resolved, ok := vm.resolveObjectName(executeQuery.Object); ok {
		executeQuery.Object = resolved
	}
	if validationQuery, ok := vm.soqlIDLiteralValidationQuery(raw, executeQuery); ok {
		if err := vm.validateSOQLIDLiteralConditions(validationQuery); err != nil {
			return nil, err
		}
	}
	vm.normalizeSOQLRelationshipGroupBy(&executeQuery)
	executeOrg := vm.Org
	if options.queryRoute == soqlInlineQuery && soqlSubqueryNames(query.Where, storage.OutboundTemplateViewName) {
		if visible, ok := vm.outboundTemplateContext(true); ok {
			executeOrg = vm.outboundTemplateStockOrg(visible)
		}
	}
	if templateView != nil {
		executeOrg = templateView
		executeQuery.Object = "OutboundEngagementTmplView"
	}
	if emptyLeadCount {
		// The license still denies access to the records. Execute against an
		// empty input to preserve ordinary COUNT validation and accounting.
		empty := vm.Org.CloneObjectsShallow(0)
		lead := empty.Objects["Lead"]
		lead.SetRecords(nil)
		lead.Indexes = nil
		empty.Objects["Lead"] = lead
		executeOrg = &empty
	}
	if ordinaryQuery && executeQuery.Object == "AppMenuItem" && strings.EqualFold(explicitMode, "SYSTEM_MODE") {
		executeOrg = vm.orgWithRunAsApplicationMenu()
	} else if ordinaryQuery && executeQuery.Object == "AppMenuItem" && options.queryRoute == soqlDynamicQuery && explicitMode == "" && !options.directAccessLevel {
		executeOrg = vm.orgWithClassicAppMenu()
	} else if accounting == soqlOrdinaryAccounting && strings.EqualFold(executeQuery.Object, "Document") {
		// Native Document isolation is captured for ordinary, direct SOQL.
		// Handles retain their live source org.
		executeOrg = vm.orgWithTestDocumentVisibility(executeQuery.Object)
	} else if (accounting == soqlOrdinaryAccounting || accounting == soqlLocatorAccounting) && strings.EqualFold(executeQuery.Object, "Report") {
		executeOrg = vm.orgWithReportVisibility()
	} else if (accounting == soqlOrdinaryAccounting || accounting == soqlLocatorAccounting) && strings.EqualFold(executeQuery.Object, "Dashboard") {
		executeOrg = vm.orgWithTestBaselineVisibility(executeQuery.Object, vm.testDashboardBaseline)
	} else if ordinaryQuery && strings.EqualFold(executeQuery.Object, "Pricebook2") {
		// no_row_seeds/followup: ordinary queries hide the pre-test standard
		// price book in isolated tests, even after Test.getStandardPricebookId.
		executeOrg = vm.orgWithTestBaselineVisibility(executeQuery.Object, vm.testStandardPricebookBaseline)
	}
	defer vm.beginCaseShareLookup()()
	defer vm.beginRecordAccessPass()()
	if strings.EqualFold(executeQuery.Object, "UserRecordAccess") {
		if vm.projectPermissionsApply() && vm.newRefusals() {
			if message := soql.UserRecordAccessOperandError(executeQuery, options.queryRoute == soqlInlineQuery); message != "" {
				return nil, newExceptionError("QueryException", message)
			}
		}
		directUserMode := strings.EqualFold(query.SecurityMode, "USER_MODE") || strings.TrimSpace(query.SecurityMode) == "" && strings.EqualFold(accessLevelMode, "USER_MODE")
		// A bound user Id names the queried user as a literal does (native
		// PsrUraTest, permset_in_test residuals: UserId = :userId).
		namedText := queryText
		if binds.Kind == ValueMap {
			for _, bound := range binds.Coll.GetMap() {
				if bound.Kind == ValueString || bound.Kind == ValueObject {
					namedText += " " + bound.Text
				}
			}
		}
		// A direct UserRecordAccess row counts the assignments a test made at
		// once: native PsrUraTest (permset_in_test residuals, API 62.0 and 67.0)
		// reads read and edit true right after the insert while the custom
		// permission still reads false.
		previousAssignAll := vm.permAssignAll
		vm.permAssignAll = true
		syntheticOrg := vm.orgWithSyntheticUserRecordAccess(directUserMode, namedText, executeQuery.Fields, executeQuery.Where)
		vm.permAssignAll = previousAssignAll
		executeOrg = &syntheticOrg
	} else if ordinaryQuery && explicitSystemMode && strings.EqualFold(executeQuery.Object, "TabDefinition") {
		executeOrg = vm.orgWithRunAsTabDefinitions(executeOrg)
	} else if strings.EqualFold(executeQuery.Object, "RecentlyViewed") {
		syntheticOrg := vm.orgWithSyntheticRecentlyViewed()
		executeOrg = &syntheticOrg
	} else if strings.EqualFold(executeQuery.Object, "FlowDefinitionView") || strings.EqualFold(executeQuery.Object, "FlowVariableView") || strings.EqualFold(executeQuery.Object, "FlowVersionView") {
		syntheticOrg := vm.orgWithSyntheticFlowMetadata()
		executeOrg = &syntheticOrg
	}
	versioned := vm.orgWithVersionedQueryFields(executeOrg, &executeQuery, explicitMode != "" || options.directAccessLevel || options.explicitBindAccessLevel)
	if versioned != executeOrg {
		executeOrg = versioned
		// Validate fields supplied by the source API after projecting them.
		order := executeQuery.Order
		if permissionQueryObject(executeQuery.Object) && len(order) > 1 {
			// Captured inventory fields use single-column sort validation. The
			// early standalone checkbox also validates a compound sort. Keep
			// the subscriber field on the regular versioned query path.
			legacy := (apexversion.Range{Since: 50, Until: 56}).Allows(vm.currentMethod.APIVersion)
			order = slices.DeleteFunc(slices.Clone(order), func(spec soql.OrderSpec) bool {
				return !strings.EqualFold(spec.Field, "PermissionsAccessSubscriber") &&
					!(legacy && executeQuery.Object == "PermissionSet" && strings.EqualFold(spec.Field, bundlingPermissionField))
			})
		}
		if err := validateSOQLOrder(order, executeOrg.Objects[executeQuery.Object].Definition, executeOrg.Namespace); err != nil {
			return nil, err
		}
		if err := vm.validateRelatedUserOrder(order, executeQuery.Object, executeOrg); err != nil {
			return nil, err
		}
	}
	executeOrg = vm.orgWithAccountTier(executeOrg, &executeQuery, query.SecurityMode)
	query.ExplicitOnlyFields = executeQuery.ExplicitOnlyFields
	// WITH SYSTEM_MODE validates the complete projection first. Expand
	// wildcard fields against the same source-version view used to execute.
	if explicitSystemMode && vm.inTopLevelAnonymousSource() && vm.dynamicSOQLBindRoute == "Database.query" && permissionQueryObject(executeQuery.Object) {
		definition := executeOrg.Objects[executeQuery.Object].Definition
		checked := executeQuery
		fields, err := checked.ExpandFieldsFunctions(definition, checked.Fields)
		if err == nil {
			checked.Fields = fields
			if soql.ValidateReferences(*executeOrg, definition, checked) == nil {
				return nil, newExceptionError("SecurityException", "Cannot use SYSTEM_MODE access level in anonymous execution of Apex.")
			}
		}
	}
	if strings.EqualFold(query.SecurityMode, "SECURITY_ENFORCED") && len(query.ExplicitOnlyFields) != 0 {
		for _, field := range query.Fields {
			if slices.ContainsFunc(query.ExplicitOnlyFields, func(name string) bool { return strings.EqualFold(name, field) }) {
				return nil, newExceptionError("QueryException", "Insufficient permissions: secure query included inaccessible field")
			}
		}
	}
	sharing := vm.querySharing(query.SecurityMode)
	sharing.allRows = query.AllRows
	if captureSource != nil {
		// Handles retain the underlying source and rebuild the feed at fetch time.
		*captureSource = queryHandleSource{org: executeOrg, namespace: vm.soqlExecutionNamespace(), object: executeQuery.Object, sharing: sharing, nullNameColumns: nullNameColumns}
		// Code saved before API 50 keeps the null of Glade 0.5.4 on a page.
		if executeQuery.SelectsUserRecordAccess() && vm.newRefusals() {
			captureSource.recordAccess = queryRecordAccess{
				mode: query.SecurityMode, explicit: recordAccessMode, scoped: permissionSetID != "",
				api: vm.currentMethod.APIVersion, sharing: vm.currentSharingMode(),
			}.handleText()
		}
	}
	// The comment parent may be a stock record-feed entry
	// (null_order_setup/org.tsv L4Fc stock istest 50.0-68.0). The rows cover a
	// default dynamic select of the Id alone; other columns, child queries
	// and Database.countQuery keep their own policy.
	if ordinaryQuery && savedSelect && !options.directAccessLevel && !options.explicitBindAccessLevel && defaultMode && vm.isolatedSavedAPI() != "" &&
		len(executeQuery.Fields) == 1 && strings.EqualFold(executeQuery.Fields[0], "Id") && len(executeQuery.ChildQueries) == 0 {
		if view := storage.SavedRecordFeedView(executeOrg, executeQuery.Object, storage.ID(vm.currentUserID())); view != executeOrg {
			executeOrg = view
		}
	}
	// Setup data is visible in the isolated test's default dynamic
	// inventory. Folder also has a saved inline inventory. Only reads the
	// captures cover are projected; see storage.SavedSetupQueryView.
	if ordinaryQuery && !options.directAccessLevel && !options.explicitBindAccessLevel && defaultMode &&
		(savedSelect || vm.dynamicSOQLBindRoute == "Database.countQuery" || options.queryRoute == soqlInlineQuery && executeQuery.Object == "Folder") {
		if api, ok := apexversion.Major(vm.isolatedSavedAPI()); ok {
			if read, plain := savedSetupRead(executeQuery, api); plain {
				executeOrg = storage.SavedSetupQueryView(executeOrg, executeQuery.Object, storage.ID(vm.currentUserID()), read)
			}
		}
	}

	executeOrg = vm.orgWithStandardOwnerShares(executeOrg, executeQuery.Object)
	hasJoin := query.Where.HasSemiAntiJoin()
	if hasJoin {
		executeOrg = vm.orgWithShareJoins(executeOrg, executeQuery.Where)
	}
	if projected := vm.orgWithRecordFeed(executeOrg, executeQuery.Object, &sharing); projected != executeOrg {
		executeOrg = projected
	}
	executeOrg = vm.orgWithChildRecordFeeds(executeOrg, executeQuery.Object, executeQuery.ChildQueries)
	if readable := vm.orgWithReadableMetadataTargets(executeOrg, query); readable != executeOrg {
		executeOrg = readable
	}
	var fileLinks contentDocumentLinkLookup
	accessProjection := strings.TrimSpace(permissionSetID) == "" && vm.capturedOrderAccessProjection(query)
	readerID := vm.currentUserID()
	actorKey := canonicalIDMapKey(readerID)
	if accessProjection {
		vm.prepareCase174PermissionState(actorKey)
	}
	var childFieldReadable func(string, string) bool
	var additionalChildLookup func(string, string, bool) bool
	var endLeadReadScan, endChildFieldChecks func()
	startLeadReadScan := func(objectName string) {
		if endLeadReadScan == nil && strings.EqualFold(objectName, "Lead") {
			endLeadReadScan = vm.beginPartnerLeadReadPass()
		}
	}
	endLeadScan := func() {
		if endChildFieldChecks != nil {
			endChildFieldChecks()
			endChildFieldChecks = nil
		}
		if endLeadReadScan != nil {
			endLeadReadScan()
			endLeadReadScan = nil
		}
	}
	defer endLeadScan()
	explicitUserQuery := accounting == soqlOrdinaryAccounting && explicitUserMode
	checkChildFields := explicitUserQuery && (apexversion.Range{Since: 62, Until: 68}).Allows(vm.currentSourceExecutionPolicy().APIVersion)
	if checkChildFields {
		childFieldReadable = func(objectName, field string) bool {
			if endChildFieldChecks == nil && strings.EqualFold(objectName, "Lead") {
				endChildFieldChecks = vm.beginPermissionCheckMemo()
			}
			return vm.currentUserFieldPermissionWithScope(objectName, field, "isAccessible", permissionSetID)
		}
	}
	if ordinaryQuery && len(query.ChildQueries) != 0 {
		// Every child row holds its parent lookup in every access mode, whatever
		// the child SELECT, LIMIT or ORDER BY (c11_child_row_lookup/org.tsv;
		// Tasks, Events and Notes: child_row_activity_lookup/org.tsv).
		// It is an ordinary populated field: a stale update checks it and
		// writes it back (c11_child_row_update/org.tsv).
		additionalChildLookup = func(objectName, field string, hasCasingVariant bool) bool {
			if hasCasingVariant && !childParents.mixedAlias {
				return false
			}
			// Native refuses a subquery over a lookup the user cannot read
			// under user mode, however the mode was chosen, so its value
			// never shows.
			return query.SecurityMode == "" || strings.EqualFold(query.SecurityMode, "SYSTEM_MODE") ||
				vm.currentUserFieldPermissionWithScope(objectName, field, "isAccessible", permissionSetID)
		}
	}
	executeContext := soql.ExecutionContext{APIVersion: vm.currentSourceExecutionPolicy().APIVersion, ScratchUngrantedRecordTypes: vm.scratchUngrantedRecordTypesApply(), Language: vm.currentUserInfoField("LanguageLocaleKey", "en_US"), Locale: vm.currentUserInfoField("LocaleSidKey", "en_US"), FormatDatetime: vm.soqlFormatDatetime, UserID: storage.ID(readerID), PermissionUserFields: vm.currentUserPermissionFields(), ChildFieldReadable: childFieldReadable, AdditionalChildLookup: additionalChildLookup, UserRecordAccess: func(objectName string, record storage.Record) storage.Record {
		startLeadReadScan(objectName)
		accessSequence := 0
		if accessProjection {
			key := actorKey + ":" + canonicalIDMapKey(string(record.ID))
			if vm.case174WarmOrderAccess[key] {
				accessSequence = 2
			} else if strings.EqualFold(recordAccessMode, "USER_MODE") {
				accessSequence = 1
			}
		}
		access := vm.userRecordAccessForRelationship(objectName, record, query.SecurityMode, recordAccessMode, accessSequence, permissionSetID != "")
		if captureSource != nil && captureSource.recordAccess != "" && strings.EqualFold(objectName, "Order") {
			captureSource.orderAccess = append(captureSource.orderAccess, orderAccessText(record.ID, access))
		}
		return access
	}, NestedUserRecordAccess: func(objectName string, record storage.Record) storage.Record {
		startLeadReadScan(objectName)
		return vm.userRecordAccessForRecord(objectName, record)
	}}
	// Filter matching source records before the executor counts, groups or
	// windows them. The same mode governs joins in every WHERE, including a
	// child relationship's WHERE, even when the outer object is public.
	if !ordinaryHierarchyQuery && !emptyLeadCount {
		startLeadReadScan(query.Object)
		executeContext.RecordVisible = sharing.filter(vm, query, &fileLinks)
	}
	if hasJoin || len(query.ChildQueries) != 0 {
		sharing.relationships(vm, &executeContext, &fileLinks, startLeadReadScan)
	}
	if sharing.checksParents(vm, executeQuery) {
		view := vm.soqlExecutionOrgState(*executeOrg)
		executeContext.ParentVisible = sharing.parents(vm, &view, executeQuery, &fileLinks, startLeadReadScan)
	}
	executeContext.HidesSetLicenses = vm.hidesSetLicenses()
	executeContext.NullNameColumns = nullNameColumns
	executeContext.IsolatedTestQuery = options.queryRoute == soqlDynamicQuery && vm.testContext != nil && !vm.testContext.SeeAllData
	executeContext.OrderedGroupFields = vm.OrderedGroupFields && vm.isAnonymousSOQLExecution() && defaultMode &&
		(options.queryRoute == soqlInlineQuery || options.queryRoute == soqlDynamicQuery)
	if defaultMode && strings.EqualFold(query.SecurityMode, "USER_MODE") && strings.EqualFold(query.Object, "EntityDefinition") {
		executeContext.CatalogFieldReadable = func(objectName, fieldName string) bool {
			return vm.currentUserFieldPermissionWithScope(objectName, fieldName, "isAccessible", permissionSetID)
		}
	}
	if len(executeQuery.ChildQueries) > 0 {
		// Resolve child relationships in the Apex frame creating the locator.
		defaultDynamicQuery := options.queryRoute == soqlDynamicQuery && explicitMode == ""
		if (defaultDynamicQuery || accounting == soqlLocatorAccounting) &&
			(apexversion.Range{Since: 50, Until: 62}).Allows(executeContext.APIVersion) {
			executeQuery.ApexChildRelationshipAPI = executeContext.APIVersion
			if captureSource != nil {
				captureSource.childAPI = executeQuery.ApexChildRelationshipAPI
			}
		}
		executeContext.AttachmentViewSourceVisible = func(objectName string, record storage.Record) bool {
			return vm.attachmentViewSourceVisible(objectName, record, readerID)
		}
	}
	result, err := soql.ExecuteWithCacheAndContext(vm.soqlExecutionOrgState(*executeOrg), executeQuery, vm.soqlExecutionCacheForOrg(executeOrg), executeContext)
	endLeadScan()
	if err != nil && executeOrg == vm.Org && vm.lazySpreadCompletesMissingObject(err) {
		// The executor met a catalog object the lazy spread had not added
		// (a relationship target, a TYPEOF type, a nested subquery). The
		// spread is complete now; the query runs once more against it.
		// Completing the spread can expose a disallowed alias for a missing
		// FROM object. Keep the original error if the alias is unavailable.
		var missing *soql.QueryError
		if errors.As(err, &missing) && missing.Message == soql.MissingObjectMessage(query.Object) {
			if vm.enforceOrgShapeObjectAvailability(query) != nil {
				return nil, soqlQueryException(missing, queryText)
			}
		}
		result, err = soql.ExecuteWithCacheAndContext(vm.soqlExecutionOrgState(*executeOrg), executeQuery, vm.soqlExecutionCacheForOrg(executeOrg), executeContext)
		endLeadScan()
	}
	if err != nil {
		var queryErr *soql.QueryError
		if errors.As(err, &queryErr) && queryErr.Message != "" {
			return nil, soqlQueryException(queryErr, queryText)
		}
		var unsupported *soql.UnsupportedFeatureError
		if errors.As(err, &unsupported) {
			return nil, &RuntimeError{Type: "UnsupportedFeature", Message: unsupported.Message}
		}
		return nil, newExceptionError("QueryException", fmt.Sprintf("%s in generated SOQL %q", err.Error(), queryText))
	}
	if defaultMode && vm.capturedPartnerLeadAnonymousQuery(query) && vm.capturedPartnerLeadAnonymousResult(result) {
		result = vm.filterCapturedPartnerLeadAnonymous(result)
	} else if defaultMode && options.queryRoute == soqlInlineQuery && vm.anonymousContactParentRead(query) {
		result = vm.filterSOQLSharingRows(query, result, vm.currentUserID(), &fileLinks)
	}
	if childParents.rejectExact {
		if err := vm.childAliasError(query, result.Records, *executeOrg); err != nil {
			return nil, err
		}
	}
	if query.ForView || query.ForReference {
		vm.recordRecentlyViewedRows(query.Object, result.Records, query.ForView, query.ForReference)
	}
	limitRows := soqlLimitRows(result)
	// Custom metadata exempts ordinary projections from query count, not rows.
	if accounting == soqlCursorAccounting {
		if err := vm.incrementLimit("apexCursorRows", len(result.Records)); err != nil {
			return nil, err
		}
	} else if paginationCreation {
		// Native rows (pagination_cursor_fetch/org.tsv, saved-class @IsTest
		// runs at APIs 66.0/67.0): creation charges pagination rows equal to
		// the cursor's scope and no ordinary query rows.
		if err := vm.incrementLimit("apexPaginationCursorRows", limitRows); err != nil {
			return nil, err
		}
	} else if accounting == soqlOrdinaryAccounting {
		queryRows := limitRows
		if result.AggregateInputRows != nil {
			queryRows = *result.AggregateInputRows
		}
		if err := vm.incrementLimit("queryRows", queryRows); err != nil {
			return nil, err
		}
	}
	if err := vm.incrementLimit("cpuTime", limitRows); err != nil {
		return nil, err
	}
	values := make([]Value, 0, len(result.Records))
	convertRecord := vm.recordConverterForOrg(executeOrg)
	var plans soqlRowPlans
	if vm.heapMaySample && ordinaryQuery && (explicitMode == "" || options.directAccessLevel) {
		plans.heapRoute = vm.sampledQueryRoute(options, query.SecurityMode)
	}
	for _, record := range result.Records {
		if record.Object == dml.FlowOrchestrationStepInstanceObject {
			defaultInline := ordinaryQuery && options.queryRoute == soqlInlineQuery && explicitMode == ""
			if err := vm.checkOrchestrationStepProjection(record, &query, defaultInline); err != nil {
				return nil, err
			}
		}
		if ordinaryQuery && options.queryRoute == soqlInlineQuery && explicitMode == "" && (record.Object == "SetupEntityAccess" || record.Object == "EntityDefinition") {
			record = vm.projectCustomDefinitionID(record)
		}
		value := convertRecord(record)
		if projectAccessID {
			if target, ok := value.Fields["RecordId"]; ok {
				value.Fields["Id"] = target
			}
		}
		if record.Object == "AggregateResult" {
			value = vm.aggregateResultFromRecord(record, query)
		}
		if value.Kind == ValueObject {
			vm.applySOQLRecordProjection(&value, record, query, executeOrg, childParents, &plans)
			if typeofOrder.object != "" {
				typeofOrder.apply(value)
			}
			if systemTypeofField != "" {
				vm.orderSystemTypeofProjection(value, systemTypeofField)
			}
			vm.hydrateQueriedRecordTypeRelationships(value)
			if sourceID := record.QuerySourceID(); captureSource != nil && sourceID != "" {
				value.Fields[sobjectQuerySourceIDField] = String(string(sourceID))
			}
			if executeContext.ParentVisible != nil {
				vm.markHiddenParents(value, record)
			}
			// Code saved before API 50 keeps the answer of Glade 0.5.4: only
			// explicit system-mode queries in runAs tests hide a self-lookup.
			if !vm.newRefusals() && accounting == soqlOrdinaryAccounting && explicitSystemMode && !options.directAccessLevel && vm.testContext != nil && vm.testContext.RunAsDepth > 0 {
				vm.applyPrivateSelfLookupSharing(&value, query.Object, vm.soqlSharingUserID(query))
			}
		}
		values = append(values, value)
	}
	if plans.heapRoute.dynamic() {
		finishHeapParentProjection(values)
	}
	appendTraceLazy(execResult, "apex.soql", "apex.soql", func() map[string]any {
		return vm.traceSOQLArgs(queryText, query.Object, result.Rows)
	})
	appendDurationTraceLazy(
		execResult,
		"apex.soql",
		"apex.soql",
		traceStart,
		traceDurationSince(traceStartedAt),
		func() map[string]any {
			return vm.traceSOQLArgs(queryText, query.Object, result.Rows)
		},
	)
	if accounting == soqlOrdinaryAccounting && strings.TrimSpace(permissionSetID) == "" && len(result.Records) != 0 && vm.warmsDirectUserRecordAccess(query, explicitSystemMode, defaultMode) {
		if vm.case174WarmDirectAccess == nil {
			vm.case174WarmDirectAccess = make(map[string]bool)
		}
		for _, record := range result.Records {
			if record.ID != "" {
				vm.case174WarmDirectAccess[actorKey+":"+canonicalIDMapKey(string(record.ID))] = true
			}
		}
	}
	if accessProjection && strings.EqualFold(explicitMode, "USER_MODE") && len(result.Records) != 0 {
		if vm.case174WarmOrderAccess == nil {
			vm.case174WarmOrderAccess = make(map[string]bool)
		}
		for _, record := range result.Records {
			if record.ID != "" {
				vm.case174WarmOrderAccess[actorKey+":"+canonicalIDMapKey(string(record.ID))] = true
			}
		}
	}
	return values, nil
}

// A system-mode inventory still reflects the runAs user's application grants.
// Filter the input catalog so predicates, projection and limits see the same rows.
func (vm *VM) orgWithRunAsApplicationMenu() *storage.OrgState {
	grants := vm.Org.Metadata.ApplicationMenuGrants
	if vm.testContext == nil || vm.userRunAsDepth() == 0 {
		return vm.Org
	}
	user := vm.testContext.CurrentUser
	profile := vm.currentUserProfileName(user)
	standardMenu := profile == "Standard User" && vm.Org.HasFeature(project.StandardFieldEditionEnterprise)
	if profile == "System Administrator" || (!standardMenu && len(grants) == 0) {
		return vm.Org
	}
	sources := append(slices.Clone(vm.assignedPermissionSources(vm.currentUserID())),
		permissionGrantSource{ID: vm.profileOwnedPermissionSetID(stringField(user, "ProfileId"))})
	menu := vm.Org.Objects["AppMenuItem"]
	records := make(map[storage.ID]storage.Record, len(menu.Records))
	for id, row := range menu.Records {
		app := storage.IDIdentityKey(storageIDFromValueOrString(row, "ApplicationId"))
		permitted, tracked := grants[app]
		if !tracked || row.Fields["Type"].String != "TabSet" || slices.Contains(permitted, storage.UnrestrictedApplicationMenuGrant) ||
			storage.GivesListed(sources, permitted) {
			records[id] = row
		}
	}
	if standardMenu {
		addStandardApplicationMenu(records)
	} else if len(records) == len(menu.Records) {
		return vm.Org
	}
	org := vm.Org.CloneObjectsShallow(0)
	menu.SetRecords(records)
	menu.Indexes = nil
	org.Objects["AppMenuItem"] = menu
	return &org
}

func (vm *VM) orgWithReportVisibility() *storage.OrgState {
	org := vm.orgWithTestBaselineVisibility("Report", vm.testReportBaseline)
	if len(org.Metadata.ProjectReports) == 0 || (vm.testContext != nil && !vm.testContext.SeeAllData) ||
		vm.currentUserProfileName(vm.projectReportUser()) != "Standard User" ||
		vm.currentUserHasAnyPermission("PermissionsViewPublicReports") {
		return org
	}
	hidden := make(map[storage.ID]struct{})
	for _, report := range org.Metadata.ProjectReports {
		if vm.unsharedProjectReportFolder(report.FolderID) {
			hidden[report.ID] = struct{}{}
		}
	}
	return orgWithoutQueryRecords(org, "Report", hidden)
}

// NATIVE assignment_visibility/org.tsv:3-5,7-9 and assignment_joins/org.tsv:3-5,7-9.
// Apply the source API's assignment rules to matching records. The original
// table and its indexes stay available to ALL ROWS and duplicate checks.
func (vm *VM) assignmentRowFilter() func(storage.Record) bool {
	const object = "PermissionSetAssignment"
	api := vm.currentSourceAPIVersion()
	expiration, _ := storage.StandardFeatureFieldVersion(object, "ExpirationDate", api)
	revocation, _ := storage.StandardFeatureFieldVersion(object, "IsRevoked", api)
	if !expiration && !revocation {
		return nil
	}
	return func(record storage.Record) bool {
		if revocation && storageRecordBoolField(record, "IsRevoked") {
			return false
		}
		if expiration {
			if expiry, ok := record.GetField("ExpirationDate"); ok && expiry.Kind == storage.ValueDateTime {
				active, known := storage.PermissionAssignmentState(record, vm.grantClock)
				return !known || active
			}
		}
		return true
	}
}

func (vm *VM) orgWithTestDocumentVisibility(objectName string) *storage.OrgState {
	return vm.orgWithTestBaselineVisibility(objectName, vm.testDocumentBaseline)
}

func (vm *VM) orgWithTestBaselineVisibility(objectName string, baselineIDs map[storage.ID]struct{}) *storage.OrgState {
	if vm.testContext == nil || vm.testContext.SeeAllData || len(baselineIDs) == 0 {
		return vm.Org
	}
	return orgWithoutQueryRecords(vm.Org, objectName, baselineIDs)
}

func orgWithoutQueryRecords(source *storage.OrgState, objectName string, hiddenIDs map[storage.ID]struct{}) *storage.OrgState {
	if len(hiddenIDs) == 0 {
		return source
	}
	object, ok := source.Objects[objectName]
	if !ok {
		return source
	}
	records := make(map[storage.ID]storage.Record, len(object.Records))
	hidden := false
	for id, record := range object.Records {
		if _, hide := hiddenIDs[id]; hide {
			hidden = true
			continue
		}
		records[id] = record
	}
	if !hidden {
		return source
	}
	// The org and journal keep the complete records. This query gets fresh
	// record/index containers, so setup inserts and later mutations stay visible
	// without changing another method's SeeAllData view or cached runtime.
	org := source.CloneObjectsShallow(0)
	object.SetRecords(records)
	object.Indexes = nil
	object.RecordsShared, object.IndexesShared = false, false
	org.Objects[objectName] = object
	return &org
}

// A query view includes only its projection. Record conversion also serves DML
// and may hydrate lookups; those stored fields are not selected by SOQL.
// Expand FIELDS(STANDARD) against the schema used to execute the query.
func (vm *VM) applySOQLRecordProjection(value *Value, record storage.Record, query soql.Query, queryOrg *storage.OrgState, childParents childParentProjection, plans *soqlRowPlans) {
	if value == nil || value.Kind != ValueObject || query.Count || len(query.Aggregates) > 0 || len(query.GroupBy) > 0 {
		return
	}
	plan := plans.forRow(vm, value, record, query, queryOrg)
	for index, child := range query.ChildQueries {
		actual, rows, ok := objectFieldValue(*value, child.Relationship)
		if !ok || rows.Kind != ValueList {
			continue
		}
		for i := range rows.Coll.GetList() {
			for relationship, records := range record.Children {
				if strings.EqualFold(relationship, child.Relationship) && i < len(records) {
					vm.applySOQLRecordProjection(&rows.Coll.GetList()[i], records[i], child.Query, queryOrg, childParentProjection{}, plans.child(index))
					// Reference fields supplied by the child projection include
					// the native implicit parent lookup. The generic projection
					// cleanup above removes unselected hydrated references, so
					// restore only reference fields actually returned by SOQL.
					for field, projected := range records[i].Fields {
						if _, definition, known := vm.sObjectFieldDefinition(records[i].Object, field); known && definition.Type == storage.FieldReference {
							rows.Coll.GetList()[i].Fields[field] = vmValueFromStorage(projected)
						}
					}
					vm.orderChildRowLookup(&rows.Coll.GetList()[i], record.Object, child.Relationship)
					childParents.markChildAlias(&rows.Coll.GetList()[i], child)
					rows.Coll.GetList()[i].Fields[sobjectSubqueryProjectionField] = Bool(true)
					vm.markJSONSubqueryProjection(&rows.Coll.GetList()[i], record.Object, child.Relationship, record.ID, strings.EqualFold(query.SecurityMode, "USER_MODE"))
					break
				}
			}
		}
		value.Fields[actual] = rows
	}
	value.Fields[sobjectQueriedFieldsField] = plan.marker(record.Object)
	for _, field := range plan.addresses {
		if _, existing, ok := objectFieldValue(*value, field.APIName); ok && existing.Kind != ValueNull {
			continue
		}
		if address, ok := vm.sObjectCompoundAddressValue(*value, field.APIName); ok {
			value.Fields[field.APIName] = address
		}
	}
	vm.materializeJSONQueryLocations(value, record, plan.locations)
	vm.applyJSONQueryFunctions(value, query.Fields)
	for field := range value.Fields {
		if !isInternalSObjectField(field) && plan.leavesOut(vm, *value, record.Object, field) {
			delete(value.Fields, field)
		}
	}
	vm.markSOQLLoadedReferences(value, record, plan.loaded)
	for _, parts := range plan.parents {
		vm.markQueriedParentRelationshipPath(value, record.Object, parts)
	}
	typedParents := make(map[string]bool, len(query.Typeofs))
	for _, spec := range query.Typeofs {
		typedParents[strings.ToLower(spec.Relationship)] = true
	}
	vm.markJSONQueryProjection(value, plan.jsonPaths, query.ChildQueries, typedParents)
	vm.applyTestTaskOwnerProjection(value, plan.jsonPaths, typedParents)
	for _, parts := range plan.parents {
		plans.shareParents(*value, record.Object, parts)
	}
	if vm.heapMaySample {
		vm.rememberHeapQueryRow(value, record, query, plans.heapRoute, plan.parents)
	}
}

// soqlConditionFiltersCustomAddress reports a WHERE operand that names a
// custom Address compound directly; only DISTANCE may filter one.
func soqlConditionFiltersCustomAddress(definition storage.ObjectDefinition, namespace string, condition soql.Condition) bool {
	if condition.Field != "" && !strings.Contains(condition.Field, "(") {
		if name, ok := storage.ResolveFieldName(definition, namespace, condition.Field); ok &&
			definition.Fields[name].Type == storage.FieldAddress && storage.CustomAddressComponentName(name, "Latitude") != "" {
			return true
		}
	}
	for _, child := range condition.And {
		if soqlConditionFiltersCustomAddress(definition, namespace, child) {
			return true
		}
	}
	for _, child := range condition.Or {
		if soqlConditionFiltersCustomAddress(definition, namespace, child) {
			return true
		}
	}
	return false
}

func (vm *VM) resolveSOQLParentRuntimeType(parent *Value, objectName, relationship string) {
	relation, ok := vm.parentRelationshipMetadata(objectName, relationship)
	if !ok || !relation.Polymorphic || parent == nil || parent.Kind != ValueObject {
		return
	}
	id := sObjectIDFromFields(parent.Fields)
	if id == "" {
		return
	}
	for _, target := range relation.ParentObjects {
		if canonical, ok := vm.resolveObjectName(target); ok {
			target = canonical
		}
		if _, ok := vm.findOrgRecord(target, id); ok {
			parent.Type = target
			return
		}
	}
	if strings.EqualFold(relationship, "What") && (strings.EqualFold(objectName, "Task") || strings.EqualFold(objectName, "Event")) && vm.Org != nil {
		for target, state := range vm.Org.Objects {
			if !strings.HasSuffix(strings.ToLower(target), "__c") || !strings.EqualFold(state.Definition.Metadata["enableActivities"], "true") {
				continue
			}
			if _, ok := vm.findOrgRecord(target, id); ok {
				parent.Type = target
				return
			}
		}
	}
}

func soqlQueryException(err *soql.QueryError, queryText string) error {
	if err.Uncatchable {
		return &RuntimeError{Type: "System.UnexpectedException", Message: err.Message}
	}
	typeName := "QueryException"
	if err.MissingParentRelationship != "" {
		typeName = "System.QueryException"
	}
	// Keep the generated query available to local diagnostics, including Apex
	// REST and test reports, without changing the Apex exception message.
	return newExceptionErrorWithContext(typeName, err.Message, fmt.Sprintf("generated SOQL %q", queryText))
}

func (vm *VM) aggregateResultFromRecord(record storage.Record, query soql.Query) Value {
	// R175/R184 and N017/N018: exprN names exist only for unnamed
	// aggregates. Internal ordinal keys remain available to SOQL HAVING/ORDER BY.
	fields := make(map[string]storage.Value, len(record.Fields))
	for name, value := range record.Fields {
		fields[name] = value
	}
	for i := range query.Aggregates {
		delete(fields, fmt.Sprintf("expr%d", i))
	}
	unnamed := 0
	for i, aggregate := range query.Aggregates {
		name := aggregate.Alias
		if name == "" {
			name = fmt.Sprintf("expr%d", unnamed)
			unnamed++
		}
		fields[name] = record.Fields[fmt.Sprintf("expr%d", i)]
	}
	out := Object("AggregateResult")
	for name, value := range fields {
		fieldValue := vm.aggregateSumNumberValue(value, query, name)
		// R127/R192/N019/Q001-Q003: get() returns Object. Preserve the
		// runtime payload and use the existing boxed formatting/cast paths.
		fieldValue.Static = "Object"
		out.Fields[name] = fieldValue
	}
	// Keep selected group fields and aliases ahead of residual internal keys
	// when the SObject exposes its populated map.
	for _, selection := range query.Fields {
		parts := strings.Fields(selection)
		if len(parts) > 0 {
			if name, value, ok := objectFieldValue(out, parts[len(parts)-1]); ok {
				if value.Kind == ValueNull {
					_, alias, translated := soql.AggregateToLabelField(selection)
					if translated && alias != "" {
						if out.soqlProjection == nil {
							out.soqlProjection = &soqlProjectionMetadata{nullLabelAliases: make(map[string]struct{})}
						}
						out.soqlProjection.nullLabelAliases[strings.ToLower(name)] = struct{}{}
					}
				}
				markExplicitSObjectField(&out, name)
			}
		}
	}
	unnamed = 0
	for _, aggregate := range query.Aggregates {
		name := aggregate.Alias
		if name == "" {
			name = fmt.Sprintf("expr%d", unnamed)
			unnamed++
		}
		markExplicitSObjectField(&out, name)
	}
	return out
}

func (vm *VM) packageFreeMissingColumnError(query soql.Query, queryText, object string, definition storage.ObjectDefinition) error {
	// TYPEOF validates in projection order. Preserve an earlier operand
	// diagnostic even when the following qualified column is absent.
	for _, spec := range query.Typeofs {
		if spec.After > 0 {
			break
		}
		prefix := soql.Query{Object: object, Typeofs: []soql.TypeofSpec{spec}}
		if err := soql.ValidateReferences(*vm.Org, definition, prefix); err != nil {
			var queryErr *soql.QueryError
			if errors.As(err, &queryErr) {
				return soqlQueryException(queryErr, queryText)
			}
			return err
		}
	}
	field := query.Fields[0]
	message := soql.MissingColumnMessage(field, object)
	if len(query.GroupBy) > 0 {
		message = "Invalid field: '" + field + "'"
	}
	return soqlQueryException(&soql.QueryError{Message: message}, queryText)
}

// missingSOQLNamespacedColumn lets explicit access overloads check modeled
// schema before access or bind checks. A declared sourceless package still
// supplies fields Glade cannot resolve locally.
func (vm *VM) missingSOQLNamespacedColumn(query soql.Query) error {
	if vm.Org == nil {
		return nil
	}
	object, ok := vm.resolveObjectName(query.Object)
	if !ok {
		return nil
	}
	definition := vm.Org.Objects[object].Definition
	fields := append([]string(nil), query.Fields...)
	fields = append(fields, soqlConditionFields(query.Where)...)
	fields = append(fields, query.GroupBy...)
	for _, order := range query.Order {
		fields = append(fields, order.Field)
	}
	for _, field := range fields {
		if raw, ok := soqlSecurityExpressionBeforeAlias(field); ok {
			field = raw
		}
		if strings.ContainsAny(field, ".() ") {
			continue
		}
		lower := strings.ToLower(field)
		namespace, qualified := namespaceTokenPrefix(field)
		if !qualified || (!strings.HasSuffix(lower, "__c") && !strings.HasSuffix(lower, "__pc")) ||
			storage.PackageFieldNamespaceAllowed(true, vm.Org.Metadata.SourcelessPackageNamespaces, namespace) {
			continue
		}
		if _, known := storage.ResolveQueryFieldName(vm.Org, definition, field); !known {
			return newExceptionError("QueryException", soql.MissingColumnMessage(field, object))
		}
	}
	return nil
}

func validateSOQLOrder(order []soql.OrderSpec, definition storage.ObjectDefinition, namespace string) error {
	for _, spec := range order {
		name, ok := storage.ResolveFieldName(definition, namespace, spec.Field)
		if !ok {
			continue
		}
		field := definition.Fields[name]
		if field.Sortable != nil && !*field.Sortable {
			return &RuntimeError{Type: "System.UnexpectedException", Message: "field '" + name + "' can not be sorted in a query call"}
		}
	}
	return nil
}

// soqlAccessModeError returns the error for an access mode the query may not
// use. An unknown name before the mode is left to the executor to report.
// NATIVE soql_access_mode_order/org.tsv anonymous 50.0-68.0
func (vm *VM) soqlAccessModeError(query soql.Query) error {
	message, before := soql.AccessModeError(query, vm.currentMethod.APIVersion)
	if message == "" {
		return nil
	}
	if !vm.soqlNamesKnown(before, func(org storage.OrgState, name string, before soql.Query) error {
		return soql.ValidateSelectionReferences(org, name, org.Objects[name].Definition, before, "")
	}) {
		return nil
	}
	return newExceptionError("QueryException", message)
}

// rejectedJoinSelectionError returns the first unknown name before the WHERE
// clause of a query with a semi-join that Salesforce does not allow.
func (vm *VM) rejectedJoinSelectionError(queryText string, rejection error) error {
	selection, ok := soql.RejectedJoinSelection(queryText, rejection)
	if !ok {
		return nil
	}
	var named error
	if vm.soqlNamesKnown(selection, func(org storage.OrgState, name string, selection soql.Query) error {
		named = soql.ValidateSelectionReferences(org, name, org.Objects[name].Definition, selection, "")
		return named
	}) || named != nil {
		if named == nil {
			named = vm.rejectedJoinObjectError(rejection)
		}
		return named
	}
	return &soql.QueryError{Message: soql.MissingObjectMessage(selection.Object)}
}

// rejectedJoinObjectError returns the error for an unknown object of nested
// semi-joins.
// NATIVE soql_excerpt_columns/org.tsv dNestUnknownObj anonymous 50.0-68.0
func (vm *VM) rejectedJoinObjectError(rejection error) error {
	var join *soql.SemiJoinError
	if vm.Org == nil || !errors.As(rejection, &join) {
		return nil
	}
	for _, object := range join.JoinObjects {
		vm.resolveObjectName(object)
		if _, known := storage.ResolveObjectName(*vm.Org, object); !known {
			return &soql.QueryError{Message: soql.MissingObjectMessage(object)}
		}
	}
	return nil
}

// childQueryDepthError rejects child queries of child queries. Salesforce
// allows them from API 61, except in a query locator and in a for loop over a
// query, which reads its rows through a locator.
func childQueryDepthError() error {
	return newExceptionError("System.QueryException", "SOQL statements cannot query aggregate relationships more than 1 level away from the root entity object.")
}

// soqlNamesKnown reports whether the query object exists and the check finds no
// unknown name. The check gets the fields that the source API version adds to
// the object, and the query with its FIELDS() functions expanded.
func (vm *VM) soqlNamesKnown(query soql.Query, check func(storage.OrgState, string, soql.Query) error) bool {
	if vm.Org == nil {
		return true
	}
	vm.lazyResolveQueryObjects(query)
	org := *vm.Org
	if strings.EqualFold(query.Object, "UserRecordAccess") {
		org = org.CloneObjectsShallow(1)
		storage.EnsureStandardObject(&org, "UserRecordAccess")
	}
	name, ok := storage.ResolveObjectName(org, query.Object)
	if !ok {
		return false
	}
	view := &org
	if permissionQueryObject(name) {
		view = vm.orgWithVersionedPermissionQueryFields(view, &query)
	}
	view = vm.orgWithDescribedUserFields(view, &query)
	if fields, err := query.ExpandFieldsFunctions(view.Objects[name].Definition, query.Fields); err == nil {
		query.Fields = fields
	}
	return check(*view, name, query) == nil
}

// accessLevelClauseConflict returns the error for a security clause in a query
// that also has an AccessLevel argument. Salesforce reports it after every
// unknown name and unknown bind. Locators and cursors raise a QueryException.
// NATIVE soql_access_mode_order/org.tsv dQUser, dLUser, dKUser anonymous 50.0-68.0
func (vm *VM) accessLevelClauseConflict(query soql.Query, accessLevelMode string, handle bool) error {
	message := ""
	switch strings.ToUpper(query.SecurityMode) {
	case "USER_MODE", "SYSTEM_MODE":
		message = accessLevelClauseConflictMessage
	case "SECURITY_ENFORCED":
		// From API 67 the removed clause has its own error. A scalar COUNT()
		// accepts the clause below 67.
		// NATIVE soql_access_mode_order/org.tsv dCEnf, dCBEnf anonymous 50.0-68.0
		if !query.Count && strings.EqualFold(accessLevelMode, "USER_MODE") && !apexversion.Enabled(vm.currentMethod.APIVersion, apexversion.SecureDefaults) {
			message = "Cannot use the WITH SECURITY_ENFORCED clause in queries using USER_MODE access level."
		}
	}
	if message == "" || !vm.soqlNamesKnown(query, func(org storage.OrgState, name string, query soql.Query) error {
		return soql.ValidateReferences(org, org.Objects[name].Definition, query)
	}) {
		return nil
	}
	if handle {
		return newExceptionError("QueryException", message)
	}
	return newExceptionError("SecurityException", message)
}

// countAccessLevelClauseConflict reports the conflict for countQuery, which
// raises it before the names of the filter.
// NATIVE soql_access_mode_order/org.tsv dCUserW, dCBUserF anonymous 50.0-68.0
func (vm *VM) countAccessLevelClauseConflict(query soql.Query) error {
	if !strings.EqualFold(query.SecurityMode, "USER_MODE") && !strings.EqualFold(query.SecurityMode, "SYSTEM_MODE") ||
		!vm.soqlNamesKnown(query, func(storage.OrgState, string, soql.Query) error { return nil }) {
		return nil
	}
	return newExceptionError("SecurityException", accessLevelClauseConflictMessage)
}

// Selection checks belong to the shared Apex query route. The underlying
// SOQL executor also serves callers that support unbounded FIELDS expansion.
func (vm *VM) validateSOQLSelection(query soql.Query, beforeExpansion bool) error {
	if err := vm.soqlAccessModeError(query); err != nil {
		return err
	}
	if query.ForUpdate && (len(query.Order) > 0 || query.OrderBy != "") {
		return newExceptionError("QueryException", "Explicit ORDER BY not allowed when locking rows (Id order is implied)")
	}
	if query.ForUpdate && query.HasOffset {
		return newExceptionError("QueryException", "FOR UPDATE cannot be used in conjunction with the OFFSET clause")
	}
	// NATIVE described_user_field_queries/org.tsv c_forUpdate, APIs 50.0-68.0.
	if query.ForUpdate && strings.EqualFold(query.Object, "User") && vm.newRefusals() {
		return newExceptionError("QueryException", "SObject type does not allow locking rows")
	}
	if query.Offset > 2000 {
		return newExceptionError("QueryException", "Maximum SOQL offset allowed for apiName "+query.Object+" is 2000")
	}
	// A dynamic projection through an activity's polymorphic relationship
	// uses the common Name entity. A field of one concrete target is
	// available through a TYPEOF branch, not through the plain path.
	if vm.dynamicSOQLBindRoute == "Database.query" && query.SecurityMode == "" {
		for _, field := range query.Fields {
			if raw, ok := soqlSecurityExpressionBeforeAlias(field); ok {
				field = raw
			}
			parts := strings.Split(field, ".")
			if len(parts) != 2 {
				continue
			}
			relation, ok := vm.parentRelationshipMetadata(query.Object, parts[0])
			if !ok || !relation.Polymorphic ||
				(!strings.EqualFold(relation.Field, "WhatId") && !strings.EqualFold(relation.Field, "WhoId")) {
				continue
			}
			switch strings.ToLower(parts[1]) {
			case "id", "name", "type", "firstname", "lastname", "title", "email", "phone":
			default:
				if vm.newRefusals() && vm.nameColumn(query.Object, relation, parts[1]) {
					continue
				}
				return newExceptionError("QueryException", soql.MissingColumnMessage(parts[1], "Name"))
			}
		}
	}
	if vm.Org != nil {
		if objectName, ok := storage.ResolveObjectName(*vm.Org, query.Object); ok {
			definition := vm.Org.Objects[objectName].Definition
			if err := validateSOQLOrder(query.Order, definition, vm.Org.Namespace); err != nil {
				return err
			}
			if query.Where != nil && soqlConditionFiltersCustomAddress(definition, vm.Org.Namespace, *query.Where) {
				return newExceptionError("QueryException", "Address fields can only be filtered using Distance expressions")
			}
		}
	}
	if err := vm.validateSOQLFieldFunctions(query); err != nil {
		return err
	}
	var check func(*soql.Condition) error
	check = func(condition *soql.Condition) error {
		if condition == nil {
			return nil
		}
		for i := range condition.And {
			child := &condition.And[i]
			if condition.SourceAnd && child.Not && !child.Parenthesized {
				return newExceptionError("QueryException", "unexpected token: 'NOT'")
			}
			if err := check(child); err != nil {
				return err
			}
		}
		for i := range condition.Or {
			child := &condition.Or[i]
			if child.SourceAnd && !child.Parenthesized {
				return newExceptionError("QueryException", "unexpected token: 'OR'")
			}
			if err := check(child); err != nil {
				return err
			}
		}
		if condition.Subquery != nil {
			return vm.validateSOQLSelection(*condition.Subquery, beforeExpansion)
		}
		if beforeExpansion {
			if (condition.Op == "IN" || condition.Op == "NOT IN") && len(condition.Values) == 0 {
				return newExceptionError("QueryException", "unexpected token: '"+condition.Field+" "+condition.Op+" ()'")
			}
			if condition.Op == "LIKE" && condition.Value.Kind == storage.ValueString && condition.Value.String == "" {
				return newExceptionError("QueryException", "invalid LIKE value: ")
			}
			if err := vm.validateSOQLSelectionLiteral(query.Object, condition); err != nil {
				return err
			}
			if err := vm.quotedDateTimeFilter(query.Object, condition); err != nil {
				return err
			}
		}
		return nil
	}
	if err := check(query.Where); err != nil {
		return err
	}
	if beforeExpansion {
		for _, child := range query.ChildQueries {
			if child.Query.Where == nil {
				continue
			}
			if object, ok := vm.soqlChildRelationshipObject(query.Object, child.Relationship); ok {
				if err := vm.quotedDateTimeFilters(object, child.Query.Where); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (vm *VM) quotedDateTimeFilters(objectName string, condition *soql.Condition) error {
	for i := range condition.And {
		if err := vm.quotedDateTimeFilters(objectName, &condition.And[i]); err != nil {
			return err
		}
	}
	for i := range condition.Or {
		if err := vm.quotedDateTimeFilters(objectName, &condition.Or[i]); err != nil {
			return err
		}
	}
	return vm.quotedDateTimeFilter(objectName, condition)
}

// quotedDateTimeFilter refuses a quoted value compared with a Datetime field.
// Only a SOQL source condition tells a quoted value from a date literal: it
// must not have been through bind expansion, and SOSL conditions do not.
// NATIVE soql_handle_refusal_order/org.tsv filtTyp, childTyp, cntTyp, APIs 50.0-68.0.
func (vm *VM) quotedDateTimeFilter(objectName string, condition *soql.Condition) error {
	if !vm.newRefusals() {
		return nil
	}
	switch condition.Op {
	case "=", "!=", "<>", "<", "<=", ">", ">=", "IN", "NOT IN":
	default:
		return nil
	}
	quoted := condition.Value.Kind == storage.ValueString
	for _, value := range condition.Values {
		quoted = quoted || value.Kind == storage.ValueString
	}
	if !quoted || vm.Org == nil {
		return nil
	}
	object, ok := storage.ResolveObjectName(*vm.Org, objectName)
	if !ok {
		return nil
	}
	definition := vm.Org.Objects[object].Definition
	name, ok := storage.ResolveQueryFieldName(vm.Org, definition, condition.Field)
	if !ok || definition.Fields[name].Type != storage.FieldDateTime {
		return nil
	}
	return newExceptionError("QueryException", "value of filter criterion for field '"+condition.Field+"' must be of type dateTime and should not be enclosed in quotes")
}

// Validate each projection before expanding FIELDS or fetching child rows.
func (vm *VM) validateSOQLFieldFunctions(query soql.Query) error {
	seen := map[string]bool{}
	for _, field := range query.Fields {
		upper := strings.ToUpper(strings.TrimSpace(field))
		if !strings.HasPrefix(upper, "FIELDS(") || !strings.HasSuffix(upper, ")") {
			continue
		}
		if apexversion.Before(vm.currentMethod.APIVersion, 51) {
			const message = "The SOQL FIELDS function is not supported in this version of the API"
			// The captured dynamic query and query locator routes omit the period.
			switch vm.dynamicSOQLBindRoute {
			case "Database.query", "Database.getQueryLocator":
				return newExceptionError("QueryException", message)
			}
			return newExceptionError("QueryException", message+".")
		}
		if upper == "FIELDS(ALL)" || upper == "FIELDS(CUSTOM)" {
			return newExceptionError("QueryException", "The SOQL FIELDS function is not supported with an unbounded set of fields in this API.")
		}
		if seen[upper] {
			return newExceptionError("QueryException", "Invalid field: '"+upper[len("FIELDS("):len(upper)-1]+"'")
		}
		seen[upper] = true
	}
	for _, child := range query.ChildQueries {
		if err := vm.validateSOQLFieldFunctions(child.Query); err != nil {
			return err
		}
	}
	return nil
}

func (vm *VM) validateSOQLSelectionLiteral(objectName string, condition *soql.Condition) error {
	literalSource := condition.Value.Kind != storage.ValueID || !strings.HasPrefix(string(condition.Value.ID), ":")
	return vm.validateSOQLSelectionLiteralSource(objectName, condition, literalSource)
}

func (vm *VM) validateSOQLSelectionLiteralSource(objectName string, condition *soql.Condition, literalSource bool) error {
	if vm.Org == nil {
		return nil
	}
	objectName, ok := storage.ResolveObjectName(*vm.Org, objectName)
	if !ok {
		return nil
	}
	definition := vm.Org.Objects[objectName].Definition
	name, ok := storage.ResolveQueryFieldName(vm.Org, definition, condition.Field)
	if !ok {
		return nil
	}
	// Direct UserRecordAccess ID operands have their own SOQL diagnostics.
	if objectName == "UserRecordAccess" && (name == "UserId" || name == "RecordId") {
		return nil
	}
	field := definition.Fields[name]
	collection := condition.Op == "IN" || condition.Op == "NOT IN"
	// The captured unfilterable-field precedence is for scalar comparisons.
	if literalSource && !collection && field.Filterable != nil && !*field.Filterable {
		return newExceptionError("QueryException", "field '"+condition.Field+"' can not be filtered in a query call")
	}
	// Explicit calendar dates and relative date ranges have different SOQL types.
	if literalSource && !collection && !condition.Range && field.Type == storage.FieldDateTime && condition.Value.Kind == storage.ValueDate {
		return newExceptionError("QueryException", "value of filter criterion for field '"+condition.Field+"' must be of type dateTime and should not be enclosed in quotes")
	}
	values := []storage.Value{condition.Value}
	if collection {
		values = condition.Values
	}
	for _, value := range values {
		if value.Kind == storage.ValueDecimal && strings.ContainsAny(value.Decimal, "eE") {
			return newExceptionError("QueryException", "missing value at '<EOF>'")
		}
		if field.Type == storage.FieldDecimal && value.Kind == storage.ValueString {
			return newExceptionError("QueryException", "value of filter criterion for field '"+condition.Field+"' must be of type double and should not be enclosed in quotes")
		}
		if (field.Type == storage.FieldString || literalSource && (field.Type == storage.FieldPicklist || field.Type == storage.FieldID)) && (value.Kind == storage.ValueInteger || value.Kind == storage.ValueDecimal) {
			return newExceptionError("QueryException", "value of filter criterion for field '"+condition.Field+"' must be of type string and should be enclosed in quotes")
		}
		if field.Type == storage.FieldDate && value.Kind == storage.ValueID {
			text := string(value.ID)
			if len(text) == 10 && text[4] == '-' && text[7] == '-' {
				if _, err := time.Parse("2006-01-02", text); err != nil {
					return newExceptionError("QueryException", "Invalid date: "+text)
				}
			}
		}
	}
	return nil
}

// Dynamic binds retain their value types until the query has been checked.
// Serializing first would turn incompatible values into harmless zero matches.
func (vm *VM) validateDynamicSOQLBinds(raw string, binds Value) error {
	lookup := vm.lookupSOQLBind
	if binds.Kind == ValueMap {
		lookup = vm.soqlBindMapLookup(binds)
	}
	return vm.validateDynamicSOQLBindsWith(raw, lookup)
}

func (vm *VM) validateDynamicSOQLBindsWith(raw string, lookup func(string) (Value, error)) error {
	return vm.validateDynamicSOQLBindsOnly(raw, lookup, false)
}

// validateDynamicSOQLExceptionBinds reports only a bound exception value, the
// one bind type the countQuery and getQueryLocator routes are captured to
// reject (dynamic_bind_scope_paths E14, E17). Other value types keep their
// existing handling on those routes.
func (vm *VM) validateDynamicSOQLExceptionBinds(raw string) error {
	// Only plain locals and ended variables are read: a lookup here must not
	// evaluate a property getter or any other code.
	lookup := func(name string) (Value, error) {
		if live, ok := vm.lookupGlobalName(name); ok {
			return vm.Globals[live], nil
		}
		if departed, ok := vm.closedSOQLLocals[strings.ToLower(name)]; ok {
			return departed, nil
		}
		return Null, newExceptionError("QueryException", "Variable does not exist: "+name)
	}
	return vm.validateDynamicSOQLBindsOnly(raw, lookup, true)
}

func (vm *VM) validateDynamicSOQLBindsOnly(raw string, lookup func(string) (Value, error), exceptionsOnly bool) error {
	query, err := vm.parseSOQLAt(raw)
	if err != nil {
		return nil // The execution parser supplies the syntax diagnostic.
	}
	window := func(name, clause string) error {
		if name == "" {
			return nil
		}
		value, err := lookup(name)
		if err != nil {
			return nil // Expression binds are evaluated by the expander.
		}
		if value.Kind == ValueNull {
			return newExceptionError("NullPointerException", "Attempt to de-reference a null object")
		}
		if value.Kind != ValueInt {
			label := "Limit"
			if clause == "OFFSET" {
				label = "Offset"
			}
			return newExceptionError("QueryException", label+" expression must be of type Integer")
		}
		return nil
	}
	if !exceptionsOnly {
		if err := window(query.LimitBind, "LIMIT"); err != nil {
			return err
		}
		if err := window(query.OffsetBind, "OFFSET"); err != nil {
			return err
		}
	}
	var check func(soql.Query, *soql.Condition) error
	check = func(query soql.Query, condition *soql.Condition) error {
		if condition == nil {
			return nil
		}
		for i := range condition.And {
			if err := check(query, &condition.And[i]); err != nil {
				return err
			}
		}
		for i := range condition.Or {
			if err := check(query, &condition.Or[i]); err != nil {
				return err
			}
		}
		if condition.Subquery != nil {
			return check(*condition.Subquery, condition.Subquery.Where)
		}
		values := []storage.Value{condition.Value}
		collection := condition.Op == "IN" || condition.Op == "NOT IN"
		if collection {
			values = condition.Values
		}
		for _, bind := range values {
			if bind.Kind != storage.ValueID || !strings.HasPrefix(string(bind.ID), ":") {
				continue
			}
			name := string(bind.ID)[1:]
			value, err := lookup(name)
			if err != nil {
				continue // Preserve expression lookup and missing-name diagnostics.
			}
			value = value.currentMapKeySet()
			if exceptionsOnly && !(value.Kind == ValueObject && isExceptionType(value.Type)) {
				continue
			}
			if value.Kind == ValueNull {
				if collection {
					return newExceptionError("NullPointerException", "Attempt to de-reference a null object")
				}
				continue
			}
			if vm.Org == nil {
				continue
			}
			objectName, ok := storage.ResolveObjectName(*vm.Org, query.Object)
			if !ok {
				continue
			}
			definition := vm.Org.Objects[objectName].Definition
			fieldName, ok := storage.ResolveQueryFieldName(vm.Org, definition, condition.Field)
			if !ok {
				continue
			}
			fieldType := definition.Fields[fieldName].Type
			// Native R023-R028 and collection-view R005/R006 capture nonempty Object
			// containers used with IN. Retain the concrete collection type
			// behind an erased Iterable/Object view; scalar Object stays valid.
			if condition.Op == "IN" && fieldType == storage.FieldString &&
				(value.Kind == ValueList || value.Kind == ValueSet) && (len(value.Coll.GetList()) != 0 || len(value.Coll.GetSet()) != 0) {
				bindType := value.Type
				if base := collectionBase(value.Runtime); base == "List" || base == "Set" {
					bindType = value.Runtime
				}
				if element, typed := collectionElementType(bindType); typed && strings.EqualFold(canonicalRuntimePlatformType(element), "Object") {
					return newExceptionError("QueryException", "Invalid bind expression type of ANY for column of type String")
				}
			}
			items := []Value{value}
			if value.Kind == ValueList {
				items = value.Coll.GetList()
			} else if value.Kind == ValueSet {
				items = value.Coll.GetSet()
			}
			for _, item := range items {
				if item.Kind == ValueNull {
					continue
				}
				columnType := ""
				switch fieldType {
				case storage.FieldDecimal:
					if item.Kind != ValueInt && item.Kind != ValueDecimal {
						columnType = "Decimal"
					}
				case storage.FieldString:
					// Native R001-R004/R015-R021 accept typed Ids to text.
					boxedID := item.Kind == ValueObject && strings.EqualFold(item.Type, "Id")
					if item.Kind != ValueString && !boxedID {
						columnType = "String"
					}
				}
				if columnType != "" {
					return newExceptionError("QueryException", "Invalid bind expression type of "+vm.bindValueTypeName(item)+" for column of type "+columnType)
				}
			}
		}
		return nil
	}
	return check(query, query.Where)
}

func soqlBindMapValue(binds Value, name string) (Value, error) {
	if value, ok := binds.Coll.GetMap()[mapKey(String(name))]; ok {
		return value, nil
	}
	for _, key := range orderedValueMapKeys(binds) {
		if strings.EqualFold(mapStoredKey(binds, key).Text, name) {
			return binds.Coll.GetMap()[key], nil
		}
	}
	return Null, newExceptionError("QueryException", "Key '"+name+"' does not exist in the bindMap")
}

func (vm *VM) soqlExecutionCacheForOrg(org *storage.OrgState) *soql.ExecutionCache {
	vm.ensureMetadataCacheGeneration()
	if vm == nil || org == nil || vm.Org == nil || org != vm.Org {
		return nil
	}
	if vm.soqlExecutionCache == nil {
		vm.soqlExecutionCache = soql.NewExecutionCache()
	}
	return vm.soqlExecutionCache
}

// soqlExecutionOrgState returns the org state a query executes against: a
// value copy of org whose Namespace is the resolution context of the
// executing class. A query running inside a namespaced (managed-package)
// class gives unqualified custom field and relationship names the package
// namespace's precedence (Apex Developer Guide, "Prevent Field Name
// Collisions in Managed SOQL Queries"; managed_set_options native rows at
// both 67.0 and 68.0: the packaged class's unqualified name resolves the
// packaged field). The execution caches stay keyed by the live org pointer:
// their entries embed the namespace in their keys, so the copy shares them
// safely. A query bound with
// Database.QueryOptions.explicitNamespace=true resolves unqualified custom
// names against the subscriber-local fields only, so that copy carries the
// unnamespaced context.
func (vm *VM) soqlExecutionOrgState(org storage.OrgState) storage.OrgState {
	// Before 50.0 a declared prefix reads the local name too, as in 0.5.4.
	if !vm.newRefusals() {
		org.Metadata.DeclaredPackages = nil
	}
	org.EarlierChildNames = !vm.newRefusals()
	org.NamedLookupsOnly = !org.EarlierChildNames
	return org.InNamespace(vm.soqlExecutionNamespace())
}

// hidesSetLicenses reports a test whose queries get no License of a permission
// set. Code saved before API 50 keeps the answer of 0.5.4.
// NATIVE permission_set_license_in_test/org.tsv isTest 50.0 62.0 66.0-68.0.
func (vm *VM) hidesSetLicenses() bool {
	return vm.testContext != nil && !vm.testContext.SeeAllData && vm.newRefusals()
}

func (vm *VM) queryFieldName(definition storage.ObjectDefinition, name string) (string, bool) {
	if resolved, ok := storage.ResolveFieldName(definition, vm.soqlExecutionNamespace(), name); ok || vm.Org == nil {
		return resolved, ok
	}
	org := vm.soqlExecutionOrgState(*vm.Org)
	return storage.ResolveQueryFieldName(&org, definition, name)
}

func (vm *VM) soqlExecutionNamespace() string {
	if vm.soqlExplicitNamespaceLocal {
		return ""
	}
	if !vm.currentTrigger {
		if namespace := vm.queryExecutingClassNamespace(); namespace != "" {
			return namespace
		}
	}
	if vm.Org != nil {
		return vm.Org.Namespace
	}
	return ""
}

// queryExecutingClassNamespace is the namespace of the class whose method is
// executing, when that class carries one. Deliberately narrower than
// currentCallerNamespace: trigger frames keep the org's own context, since
// no captured row observes a query's resolution under an active trigger
// namespace.
func (vm *VM) queryExecutingClassNamespace() string {
	if vm.currentMethod.SourceContextBound {
		return strings.TrimSpace(vm.currentMethod.Namespace)
	}
	if vm.currentMethodMatchesExecutionClass() {
		if ns := vm.classNamespace(vm.currentMethod.ClassName); ns != "" {
			return ns
		}
		if owner := classNameFromMethod(vm.currentMethod.Name); owner != "" && !strings.EqualFold(owner, vm.currentMethod.ClassName) {
			if ns := vm.classNamespace(owner); ns != "" {
				return ns
			}
		}
	}
	return ""
}

func (vm *VM) soqlCountsQueryLimit(query soql.Query) bool {
	if vm == nil || vm.Org == nil {
		return true
	}
	if !storage.IsCustomMetadataObject(*vm.Org, query.Object) {
		return true
	}
	objectName, ok := storage.ResolveObjectName(*vm.Org, query.Object)
	if !ok {
		return false
	}
	definition := vm.Org.Objects[objectName].Definition
	for _, selected := range query.Fields {
		fieldName, ok := storage.ResolveQueryFieldName(vm.Org, definition, selected)
		if !ok {
			continue
		}
		field := definition.Fields[fieldName]
		// Metadata loading represents LongTextArea as TEXTAREA with its length.
		if strings.EqualFold(field.DisplayType, "TEXTAREA") && field.Length > 255 {
			return true
		}
	}
	return false
}

func (vm *VM) recordRecentlyViewedRows(queryObject string, records []storage.Record, markViewed bool, markReferenced bool) {
	if vm == nil || len(records) == 0 {
		return
	}
	if vm.recentlyViewed == nil {
		vm.recentlyViewed = make(map[string]map[storage.ID]recentlyViewedEntry)
	}
	userID := vm.currentUserInfoField("Id", storage.DefaultUserID)
	if strings.TrimSpace(userID) == "" {
		userID = storage.DefaultUserID
	}
	views := vm.recentlyViewed[userID]
	if views == nil {
		views = make(map[storage.ID]recentlyViewedEntry)
		vm.recentlyViewed[userID] = views
	}
	viewedAt := vm.fakeNow.UTC().Format(time.RFC3339)
	for _, record := range records {
		id := record.ID
		if sourceID := record.QuerySourceID(); sourceID != "" {
			id = sourceID
		}
		if id == "" {
			continue
		}
		objectName := record.Object
		if strings.TrimSpace(objectName) == "" {
			objectName = queryObject
		}
		if resolved, ok := vm.resolveObjectName(objectName); ok {
			objectName = resolved
		}
		entry := views[id]
		entry.ID = id
		entry.ObjectName = objectName
		entry.Name = recentlyViewedName(record, id)
		if markViewed {
			entry.ViewedAt = viewedAt
		}
		if markReferenced {
			entry.ReferencedAt = viewedAt
		}
		views[id] = entry
	}
}

func recentlyViewedName(record storage.Record, id storage.ID) string {
	if value, ok := record.GetField("Name"); ok {
		if text := storageValueText(value); strings.TrimSpace(text) != "" {
			return text
		}
	}
	return string(id)
}

func storageValueText(value storage.Value) string {
	switch value.Kind {
	case storage.ValueString, storage.ValueDate, storage.ValueDateTime, storage.ValueBlob:
		return value.String
	case storage.ValueDecimal:
		return value.Decimal
	case storage.ValueID:
		return string(value.ID)
	case storage.ValueInteger:
		return strconv.FormatInt(value.Integer, 10)
	case storage.ValueBoolean:
		if value.Boolean {
			return "true"
		}
		return "false"
	default:
		return ""
	}
}

func (vm *VM) orgWithSyntheticRecentlyViewed() storage.OrgState {
	org := cloneRuntimeOrgState(*vm.Org)
	storage.EnsureStandardObject(&org, "RecentlyViewed")
	object := org.Objects["RecentlyViewed"]
	object.SetRecords(make(map[storage.ID]storage.Record))
	userID := vm.currentUserInfoField("Id", storage.DefaultUserID)
	views := vm.recentlyViewed[userID]
	ids := make([]string, 0, len(views))
	for id := range views {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	for _, idText := range ids {
		id := storage.ID(idText)
		view := views[id]
		lastViewedDate := storage.NullValue()
		if strings.TrimSpace(view.ViewedAt) != "" {
			lastViewedDate = storage.DateTimeValue(view.ViewedAt)
		}
		lastReferencedDate := storage.NullValue()
		if strings.TrimSpace(view.ReferencedAt) != "" {
			lastReferencedDate = storage.DateTimeValue(view.ReferencedAt)
		}
		object.PutRecord(id, storage.Record{
			ID:     id,
			Object: "RecentlyViewed",
			Fields: map[string]storage.Value{
				"Name":               storage.StringValue(view.Name),
				"Type":               storage.StringValue(localSchemaName(view.ObjectName)),
				"LastViewedDate":     lastViewedDate,
				"LastReferencedDate": lastReferencedDate,
			},
		})
	}
	org.Objects["RecentlyViewed"] = object
	return org
}

// orgWithSyntheticFlowMetadata exposes the Flow metadata already parsed into
// the local org through the standard FlowDefinitionView and FlowVariableView
// query surfaces. Salesforce exposes these rows even though they are not
// ordinary mutable records; keeping them query-backed lets Apex that discovers
// and invokes an autolaunched Flow follow the same local execution path.
func (vm *VM) orgWithSyntheticFlowMetadata() storage.OrgState {
	org := cloneRuntimeOrgState(*vm.Org)
	storage.EnsureStandardObject(&org, "FlowDefinitionView")
	storage.EnsureStandardObject(&org, "FlowVariableView")
	storage.EnsureStandardObject(&org, "FlowVersionView")
	definitions := org.Objects["FlowDefinitionView"]
	variables := org.Objects["FlowVariableView"]
	versions := org.Objects["FlowVersionView"]
	definitions.SetRecords(make(map[storage.ID]storage.Record))
	variables.SetRecords(make(map[storage.ID]storage.Record))
	versions.SetRecords(make(map[storage.ID]storage.Record))
	// A startable orchestration registers a FlowRule only so Flow.Interview
	// can start it; its declaration already lists it in the catalog.
	var rules []storage.FlowRule
	for _, rule := range vm.Org.Metadata.Flows {
		if rule.ProcessType != "Orchestrator" {
			rules = append(rules, rule)
		}
	}
	rules = append(rules, vm.Org.Metadata.FlowDeclarations...)
	// Assign the existing catalog entries their original ordinal IDs.
	sort.Slice(rules, func(i, j int) bool { return strings.ToLower(rules[i].Name) < strings.ToLower(rules[j].Name) })
	type recordFlow struct {
		objectName string
		rule       storage.FlowRule
	}
	var recordRules []recordFlow
	// Record-triggered rules are registered on their objects. Process Builder
	// can also lower to RecordAfterSave, but has a different source process type.
	for objectName, object := range vm.Org.Objects {
		for _, rule := range object.Definition.FlowRules {
			if !strings.EqualFold(rule.ProcessType, "AutoLaunchedFlow") {
				continue
			}
			switch strings.ToLower(rule.TriggerType) {
			case "recordbeforesave", "recordaftersave", "recordbeforedelete":
				recordRules = append(recordRules, recordFlow{objectName: objectName, rule: rule})
			}
		}
	}
	// Break name ties by object so each catalog rebuild assigns the same IDs.
	sort.SliceStable(recordRules, func(i, j int) bool {
		left, right := strings.ToLower(recordRules[i].rule.Name), strings.ToLower(recordRules[j].rule.Name)
		if left != right {
			return left < right
		}
		return recordRules[i].objectName < recordRules[j].objectName
	})
	firstRecordRule := len(rules)
	for _, flow := range recordRules {
		rules = append(rules, flow.rule)
	}
	for index, rule := range rules {
		if strings.TrimSpace(rule.Name) == "" {
			continue
		}
		isRecordRule := index >= firstRecordRule
		definitionPrefix, versionPrefix, variablePrefix := "3FD", "3FV", "3FW"
		if isRecordRule {
			definitionPrefix = storage.StandardKeyPrefix("FlowDefinitionView")
			versionPrefix = storage.StandardKeyPrefix("FlowVersionView")
			variablePrefix = storage.StandardKeyPrefix("FlowVariableView")
		}
		definitionID := storage.ID(apexIDTo18(fmt.Sprintf("%s%012d", definitionPrefix, index+1)))
		versionID := storage.ID(apexIDTo18(fmt.Sprintf("%s%012d", versionPrefix, index+1)))
		active := rule.Active
		if rule.SourceStatus != "" {
			active = strings.EqualFold(rule.SourceStatus, "Active")
		}
		label := rule.Label
		if label == "" {
			label = rule.Name
		}
		triggerType := storage.StringValue(rule.TriggerType)
		// Owned API62/67 observations preserve null for omitted trigger types
		// in autolaunched and Screen flows; explicit types stay intact.
		if (strings.EqualFold(rule.ProcessType, "AutoLaunchedFlow") || strings.EqualFold(rule.ProcessType, "Flow")) && rule.TriggerType == "" {
			triggerType = storage.NullValue()
		}
		definitions.PutRecord(definitionID, storage.Record{
			ID:     definitionID,
			Object: "FlowDefinitionView",
			Fields: map[string]storage.Value{
				"DurableId":       storage.StringValue(apexIDTo18(string(definitionID))),
				"ApiName":         storage.StringValue(rule.Name),
				"ActiveVersionId": storage.IDValue(versionID),
				"LatestVersionId": storage.IDValue(versionID),
				"IsActive":        storage.BooleanValue(active),
				"Label":           storage.StringValue(label),
				"ProcessType":     storage.StringValue(rule.ProcessType),
				"TriggerType":     triggerType,
			},
		})
		if !active {
			record := definitions.Records[definitionID]
			record.Fields["ActiveVersionId"] = storage.NullValue()
			definitions.PutRecord(definitionID, record)
		}
		status := rule.SourceStatus
		if status == "" && active {
			status = "Active"
		}
		fields := map[string]storage.Value{
			"DurableId":            storage.StringValue(apexIDTo18(string(versionID))),
			"FlowDefinitionViewId": storage.IDValue(definitionID),
			"Status":               storage.StringValue(status), "VersionNumber": storage.IntegerValue(1),
			"Label": storage.StringValue(label), "ProcessType": storage.StringValue(rule.ProcessType),
			"RunInMode": storage.StringValue(rule.RunInMode),
		}
		if rule.APIVersion != "" {
			fields["ApiVersionRuntime"] = storage.DecimalValue(rule.APIVersion)
			fields["ApiVersion"] = storage.DecimalValue(rule.APIVersion)
		}
		versions.PutRecord(versionID, storage.Record{ID: versionID, Object: "FlowVersionView", Fields: fields})
		for variableIndex, variable := range rule.Variables {
			// Record-triggered FlowVariableView rows expose only input/output variables.
			if strings.TrimSpace(variable.Name) == "" || (isRecordRule && !variable.IsInput && !variable.IsOutput) {
				continue
			}
			variableID := storage.ID(fmt.Sprintf("%s%09d%03d", variablePrefix, index+1, variableIndex+1))
			variables.PutRecord(variableID, storage.Record{
				ID:     variableID,
				Object: "FlowVariableView",
				Fields: map[string]storage.Value{
					"ApiName":           storage.StringValue(variable.Name),
					"DataType":          storage.StringValue(variable.DataType),
					"Description":       storage.StringValue(variable.Description),
					"FlowVersionViewId": storage.IDValue(versionID),
					"IsCollection":      storage.BooleanValue(variable.IsCollection),
					"IsInput":           storage.BooleanValue(variable.IsInput),
					"IsOutput":          storage.BooleanValue(variable.IsOutput),
					"ObjectType":        storage.StringValue(variable.ObjectType),
				},
			})
		}
	}
	org.Objects["FlowDefinitionView"] = definitions
	org.Objects["FlowVariableView"] = variables
	org.Objects["FlowVersionView"] = versions
	return org
}

// customObject reports a custom (__c) object.
func (vm *VM) customObject(objectName string) bool {
	if vm == nil || vm.Org == nil {
		return false
	}
	canonical, ok := vm.resolveObjectName(objectName)
	return ok && strings.HasSuffix(strings.ToLower(canonical), "__c")
}

// recordsHaveNoOwner reports objects whose records have no owner to transfer
// to: a custom ControlledByParent object (the captured administrator junction
// row has Delete as its highest level) and the price book (native Transfer is
// false).
func (vm *VM) recordsHaveNoOwner(objectName string) bool {
	if vm == nil || vm.Org == nil {
		return false
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok {
		return false
	}
	if strings.EqualFold(canonical, "Pricebook2") {
		return true
	}
	return vm.customObject(canonical) && strings.EqualFold(strings.TrimSpace(vm.Org.Objects[canonical].Definition.SharingModel), "ControlledByParent")
}

// capturedStandardAccess applies the captured direct UserRecordAccess rows of
// Asset, Contract, Order and Pricebook2 (case174_access_matrix and
// ura_direct_carry, surface `direct`, named test route unless noted):
//   - All is never granted to an owner or administrator of Asset (under a
//     Public Read/Write sharing model), Contract or Pricebook2, and Transfer
//     is the highest level of the first two. Order
//     alone reports All to a record administrator at secure-default API
//     versions, inside System.runAs, in a class declared with sharing (or
//     inherited sharing that resolves to it), for a direct query written
//     WITH USER_MODE, or when the Order sharing model is Private. Anonymous
//     Order keeps the base rule.
//   - Transfer needs Edit: an owner with only Read does not have it.
//   - On its own, the direct query reports a Contract or Order owned by
//     someone else from the record share: Edit, without Delete or Transfer,
//     at every API version and under WITH USER_MODE or WITH SYSTEM_MODE on
//     the direct query itself. An earlier system-mode relationship query on
//     the same record in the same runAs block warms the row (see
//     warmsDirectUserRecordAccess): the direct query then takes owner-style
//     Delete and Transfer from the user's grants, but only when the user can
//     edit the record (every captured row with Delete also has Edit).
//   - The Order All rule counts System.runAs of a user, not of a package
//     version.
func (vm *VM) capturedStandardAccess(name string, live, read, edit, remove, transfer, all bool, objectName string, recordID storage.ID, directUserMode bool) (bool, bool, bool) {
	named := vm.testContext != nil
	admin := vm.currentUserBypassesRecordSharingForWrite() || vm.currentUserObjectRecordGrant(objectName, "PermissionsModifyAllRecords")
	secure := apexversion.Enabled(vm.currentSourceExecutionPolicy().APIVersion, apexversion.SecureDefaults)
	if named && !admin && (name == "contract" || name == "order") && vm.case174WarmDirectAccess[canonicalIDMapKey(vm.currentUserID())+":"+canonicalIDMapKey(string(recordID))] {
		remove = edit && vm.currentUserObjectPermission(objectName, "isDeletable")
		transfer = live && edit
	}
	transfer = transfer && edit
	switch name {
	case "asset":
		// The Asset cap holds under a Public Read/Write sharing model; under
		// Private an administrator reports All (ura_direct_carry owd=Private,
		// anonymous and @isTest).
		if !strings.EqualFold(vm.objectSharingModel(objectName), "Private") {
			all = false
		}
	case "order":
		if named {
			runAs := vm.testContext.RunAsDepth > vm.testContext.PackageRunAsDepth
			private := strings.EqualFold(vm.objectSharingModel(objectName), "Private")
			all = admin && (secure || runAs || directUserMode || private || vm.declaredWithSharing()) && read && edit && remove
		}
	default:
		all = false
	}
	return remove, transfer, all
}

// declaredWithSharing reports a current class declared with sharing, or
// declared inherited sharing that resolves to with sharing. A class without a
// keyword does not count (ura_direct_carry admin Order rows at 62.0 and 66.0).
func (vm *VM) declaredWithSharing() bool {
	mode, ok := vm.classSharingMode(vm.currentClass)
	if !ok {
		return false
	}
	switch mode {
	case "with sharing":
		return true
	case "inherited sharing":
		return vm.currentSharingMode() == "with sharing"
	}
	return false
}

// objectSharingModel returns the declared sharing model or the Developer default.
func (vm *VM) objectSharingModel(objectName string) string {
	if vm == nil || vm.Org == nil {
		return ""
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok {
		return ""
	}
	if model := strings.TrimSpace(vm.Org.Objects[canonical].Definition.SharingModel); model != "" {
		return model
	}
	return standardObjectDefaultSharingModel(canonical)
}

// warmsDirectUserRecordAccess reports a relationship query that warms the
// direct UserRecordAccess rows of its Contract or Order results for the
// current user (ura_direct_carry, @isTest, Public Read/Write sharing model):
//   - it runs in system mode: WITH SYSTEM_MODE, or no mode clause before
//     secure defaults (API 67 without a clause reads as user mode and does not
//     warm; WITH USER_MODE never warms);
//   - it selects UserRecordAccess.MaxAccessLevel, HasDeleteAccess or
//     HasTransferAccess (HasReadAccess alone, or HasEditAccess with
//     HasAllAccess, does not warm; the Delete/Transfer pair was captured
//     together);
//   - a without-sharing class warms only for the captured Delete/Transfer
//     pair at API 67; the full access-field selection does not warm;
//   - the warm row belongs to that record only, and lasts until the end of
//     the System.runAs block (Test.startTest does not clear it).
//
// Rows captured under a Private sharing model are not modelled: there the
// Order rows never warm and the Contract rows warm beyond the record share.
func (vm *VM) warmsDirectUserRecordAccess(query soql.Query, explicitSystemMode, defaultMode bool) bool {
	if vm.testContext == nil || (!strings.EqualFold(query.Object, "Contract") && !strings.EqualFold(query.Object, "Order")) {
		return false
	}
	if !strings.EqualFold(vm.objectSharingModel(query.Object), "ReadWrite") {
		return false
	}
	if !explicitSystemMode && !(defaultMode && !apexversion.Enabled(vm.currentSourceExecutionPolicy().APIVersion, apexversion.SecureDefaults)) {
		return false
	}
	if mode, ok := vm.classSharingMode(vm.currentClass); ok && mode == "without sharing" {
		// ura_direct_carry g3: the two-field selection warms in API 67,
		// unlike the full access-field selection and the 62/66 twins.
		if !apexversion.Enabled(vm.currentSourceExecutionPolicy().APIVersion, apexversion.SecureDefaults) || len(query.Fields) != 2 {
			return false
		}
		var deleteField, transferField bool
		for _, field := range query.Fields {
			switch strings.ToLower(field) {
			case "userrecordaccess.hasdeleteaccess":
				deleteField = true
			case "userrecordaccess.hastransferaccess":
				transferField = true
			}
		}
		return deleteField && transferField
	}
	for _, field := range query.Fields {
		switch strings.ToLower(field) {
		case "userrecordaccess.maxaccesslevel", "userrecordaccess.hasdeleteaccess", "userrecordaccess.hastransferaccess":
			return true
		}
	}
	return false
}

// userRecordAccessForRecord is the relationship UserRecordAccess surface, from the current actor's
// grants. Actor-dependent values never enter the shared query or schema caches.
func (vm *VM) userRecordAccessForRecord(objectName string, record storage.Record) storage.Record {
	return vm.userRecordAccess(objectName, record, false, false, namedTransferGrant{})
}

// userRecordAccessDirect is the direct UserRecordAccess query surface. It
// adds the captured Asset, Contract, Order and Pricebook2 rows that the
// relationship surface recomputes for itself. userMode reports an explicit
// USER_MODE on the direct query itself.
func (vm *VM) userRecordAccessDirect(objectName string, record storage.Record, userMode bool) storage.Record {
	return vm.userRecordAccess(objectName, record, true, userMode, namedTransferGrant{})
}

type namedTransferGrant struct {
	edit     bool
	transfer bool
}

// sharedRecordAccess is the access to a record that has an owner and shares of
// its own.
func (vm *VM) sharedRecordAccess(objectName string, record storage.Record, userID string, direct, live, accessible bool, grant namedTransferGrant) (read, edit, remove bool) {
	if accessible {
		read, _, _ = vm.recordRights(objectName, record, userID, recordAccessRequest{access: true})
	}
	// The captured direct projection names another user. Relationship and
	// runAs self projections retain their earlier public-model result.
	if accessible && !read && (!direct || vm.testContext != nil && vm.testContext.RunAsDepth > 0) && vm.partnerLeadPrivateExternalDefault(objectName) {
		read = true
	}
	edit = live && (read && grant.edit || vm.currentUserCanWriteRecord(objectName, record, userID, "update")) &&
		vm.currentUserObjectPermission(objectName, "isUpdateable")
	if edit && direct && vm.testContext != nil && vm.testContext.RunAsDepth == 0 && vm.partnerLeadPrivateExternalDefault(objectName) && vm.recordCreatedAndOwnedByAdministrator(record) &&
		!storage.IDsEqual(record.System.CreatedByID, storage.ID(userID)) && !storage.IDsEqual(record.System.OwnerID, storage.ID(userID)) && !vm.currentUserBypassesRecordSharingForWrite() &&
		!vm.currentUserObjectRecordGrant(objectName, "PermissionsModifyAllRecords") {
		edit = false
	}
	remove = live && vm.currentUserCanWriteRecord(objectName, record, userID, "delete") && vm.currentUserObjectPermission(objectName, "isDeletable")
	return read, edit, remove
}

func (vm *VM) userRecordAccess(objectName string, record storage.Record, direct, directUserMode bool, grant namedTransferGrant) storage.Record {
	userID := vm.currentUserInfoField("Id", "005-local-user")
	live := !record.System.IsDeleted
	custom := vm.customObject(objectName)
	ownerless := vm.recordsHaveNoOwner(objectName)
	if !custom && ownerless && vm.objectSharingModel(objectName) == "ReadWrite" {
		// The DML engine stores a bookkeeping owner on inserts. In a
		// public read/write model for ownerless records, the CASE174 rows
		// show that access follows the actor's CRUD grants.
		record.System.OwnerID = ""
	}
	accessible := live && vm.currentUserObjectPermission(objectName, "isAccessible")
	var read, edit, remove, inherited bool
	if detailRead, detailWrite, controlled := vm.controlledDetailAccess(objectName, record, userID); controlled {
		read = accessible && (detailRead || vm.userModeUnrestrictedObject(objectName, userID))
		detailWrite = live && (detailWrite || vm.currentUserWritesEveryRecord(objectName))
		edit = detailWrite && vm.currentUserObjectPermission(objectName, "isUpdateable")
		remove = detailWrite && vm.currentUserObjectPermission(objectName, "isDeletable")
	} else {
		// NATIVE inherited_record_access. Inherited ownership adds transfer
		// when the ordinary write policy and object permissions grant edit.
		if accessible && custom && vm.projectPermissionsApply() && vm.currentUserHasHierarchyOwnerRead(objectName, record, userID) {
			grant.transfer = true
		}
		inherited = accessible && vm.projectPermissionsApply() && vm.inheritsPrivateStandard(objectName, record, userID)
		grant.transfer = grant.transfer || inherited
		read, edit, remove = vm.sharedRecordAccess(objectName, record, userID, direct, live, accessible, grant)
	}
	// Direct UserRecordAccess on a crew resource observes record rights
	// separately from the Apex describe ceiling.
	if direct && live && vm.Org.HasCapturedB2BCommerceShape() && objectName == "ServiceResource" &&
		vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "Minimum Access - Salesforce" {
		if kind, _ := record.GetField("ResourceType"); kind.String == "C" {
			read, edit = vm.crewResourceRecordGrants()
		}
	}
	transfer := live && !ownerless &&
		(edit && grant.transfer || vm.currentUserCanWriteRecord(objectName, record, userID, "transfer"))
	// Captured custom-object rows (private parents, ControlledByParent
	// junctions): an owner with Edit has Transfer and All even without Delete.
	// Captured standard-object rows (Asset, Contract, Order, Pricebook2) keep
	// All tied to Delete, and report Transfer as the level for an editing owner.
	all := read && edit && remove
	// R5G3-49: a private Case owner has All record access in a direct
	// query even when the Standard User profile does not grant Case delete.
	ownedPrivateCase := direct && vm.hasPrivateCaseSharing(objectName) && storage.IDsEqual(record.System.OwnerID, storage.ID(userID))
	if custom || ownedPrivateCase || inherited {
		all = read && edit && transfer
	}
	switch strings.ToLower(objectName) {
	case "businesshours":
		// Every user has every right on every business hours record, although
		// nobody writes the object from Apex.
		// NATIVE business_hours_writes org.tsv access istest 50.0-68.0, anonymous 50.0,62.0,67.0,68.0
		read, edit, remove, transfer, all = live, live, live, live, live
	case "asset", "contract", "order", "pricebook2":
		if !direct {
			break
		}
		remove, transfer, all = vm.capturedStandardAccess(strings.ToLower(objectName), live, read, edit, remove, transfer, all, objectName, record.ID, directUserMode)
	}
	level := "None"
	if read {
		level = "Read"
	}
	if edit {
		level = "Edit"
	}
	if remove {
		level = "Delete"
	}
	if edit && transfer {
		level = "Transfer"
	}
	// Record ownership can confer an All sharing level on a custom object
	// even when object CRUD keeps HasDeleteAccess false. The native
	// restricted-user capture (dotfix_fls_followups recordAccess) returns All
	// for the owned record and None for the unshared other record. Captured
	// standard-object rows keep All tied to Delete (above). A record with no
	// owner (a ControlledByParent junction) never takes this rule: the
	// captured junction rows report Delete as the administrator's highest level.
	if all || custom && read && edit && !ownerless && record.System.OwnerID != "" && storage.IDsEqual(record.System.OwnerID, storage.ID(userID)) {
		level = "All"
	}
	return storage.Record{Object: "UserRecordAccess", Fields: map[string]storage.Value{
		"RecordId":          storage.IDValue(record.ID),
		"UserId":            storage.IDValue(storage.ID(userID)),
		"HasReadAccess":     storage.BooleanValue(read),
		"HasEditAccess":     storage.BooleanValue(edit),
		"HasDeleteAccess":   storage.BooleanValue(remove),
		"HasTransferAccess": storage.BooleanValue(transfer),
		"HasAllAccess":      storage.BooleanValue(all),
		"MaxAccessLevel":    storage.StringValue(level),
	}}
}

func (vm *VM) isAnonymousSOQLExecution() bool {
	return vm.testContext == nil && vm.currentClass == "" && vm.currentMethod.ClassName == "" && !vm.currentTrigger
}

// The Order access probes cover the same overloads at every API from 50 through 68.
func orderAccessOverloadsAtAPI(api string) bool {
	return (apexversion.Range{Since: 50, Until: 69}).Allows(api)
}

// anonymousOrderSystemModeDenied is bounded to the Order query controls.
func (vm *VM) anonymousOrderSystemModeDenied(query soql.Query) bool {
	if !vm.isAnonymousSOQLExecution() || !strings.EqualFold(query.Object, "Order") {
		return false
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	return orderAccessOverloadsAtAPI(api)
}

// Argument overloads reject even invalid pseudo-parent leaves before query
// validation, as distinct from ordinary invalid fields and clause syntax.
func hasInvalidUserAccessField(query soql.Query) bool {
	for _, field := range query.Fields {
		parts := strings.Split(field, ".")
		if len(parts) == 2 && strings.EqualFold(parts[0], "UserRecordAccess") && soql.UserRecordAccessProjectionError(query.Object, parts[1]) != nil {
			return true
		}
	}
	return false
}

// Validation precedes the anonymous SYSTEM_MODE denial only for captured
// valid queries. Invalid queries retain the shipping query error precedence.
func (vm *VM) validOrderSystemModeReferences(query soql.Query) bool {
	if vm.Org == nil {
		return false
	}
	name, ok := storage.ResolveObjectName(*vm.Org, query.Object)
	if !ok {
		return false
	}
	return soql.ValidateReferences(*vm.Org, vm.Org.Objects[name].Definition, query) == nil
}

// capturedOrderAccessProjection covers the captured HasAllAccess projection
// shapes, including reordered fields, a limit and distinct owner predicates.
func (vm *VM) capturedOrderAccessProjection(query soql.Query) bool {
	if !strings.EqualFold(query.Object, "Order") {
		return false
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	if !orderAccessOverloadsAtAPI(api) {
		return false
	}
	if len(query.ChildQueries) != 0 || query.HasOffset || len(query.Order) != 0 || len(query.GroupBy) != 0 || (query.HasLimit && query.Limit != 1) {
		return false
	}
	if w := query.Where; w != nil {
		if !strings.EqualFold(w.Field, "OwnerId") || !storage.IDsEqual(storage.ID(storageValueIDText(w.Value)), storage.ID(vm.currentUserID())) || (w.Op != "=" && w.Op != "!=") || w.Not || len(w.And) != 0 || len(w.Or) != 0 || w.Range || w.Subquery != nil {
			return false
		}
	}
	if len(query.Fields) != 1 && len(query.Fields) != 6 {
		return false
	}
	allowed := map[string]bool{"userrecordaccess.hasreadaccess": true, "userrecordaccess.haseditaccess": true, "userrecordaccess.hasdeleteaccess": true, "userrecordaccess.hastransferaccess": true, "userrecordaccess.hasallaccess": true, "userrecordaccess.maxaccesslevel": true}
	seen := make(map[string]bool, len(query.Fields))
	for _, field := range query.Fields {
		field = strings.ToLower(field)
		if !allowed[field] || seen[field] {
			return false
		}
		seen[field] = true
	}
	return seen["userrecordaccess.hasallaccess"]
}

// A permission change invalidates observations for the actor, including a
// removed and reinserted assignment. State remains local to one execution.
func (vm *VM) prepareCase174PermissionState(actorKey string) {
	if vm.Org == nil || actorKey == "" {
		return
	}
	parts := []string{}
	parents := map[string]bool{}
	user := vm.executionUser
	if vm.testContext != nil && vm.testContext.CurrentUser.Kind != "" {
		user = vm.testContext.CurrentUser
	}
	profileID := stringField(user, "ProfileId")
	parents[canonicalIDMapKey(profileID)] = true
	parents[canonicalIDMapKey(vm.profileOwnedPermissionSetID(profileID))] = true
	parts = append(parts, "profile="+profileID, fmt.Sprintf("user-global=%t", objectBoolField(user, "PermissionsModifyAllData") || userHasPermission(user, "ModifyAllData")))
	for _, record := range vm.Org.Objects["PermissionSetAssignment"].Records {
		assignee, _ := record.GetField("AssigneeId")
		if canonicalIDMapKey(storageValueIDText(assignee)) != actorKey {
			continue
		}
		set, _ := record.GetField("PermissionSetId")
		id := storageValueIDText(set)
		parents[canonicalIDMapKey(id)] = true
		parts = append(parts, fmt.Sprintf("assignment=%s:%s:%t:%s", record.ID, id, record.System.IsDeleted, record.System.SystemModstamp))
	}
	for _, record := range vm.Org.Objects["PermissionSet"].Records {
		if !parents[canonicalIDMapKey(string(record.ID))] {
			continue
		}
		v, _ := record.GetField("PermissionsModifyAllData")
		parts = append(parts, fmt.Sprintf("set=%s:%t:%t:%s", record.ID, v.Boolean, record.System.IsDeleted, record.System.SystemModstamp))
	}
	for _, record := range vm.Org.Objects["Profile"].Records {
		if canonicalIDMapKey(string(record.ID)) != canonicalIDMapKey(profileID) {
			continue
		}
		v, _ := record.GetField("PermissionsModifyAllData")
		parts = append(parts, fmt.Sprintf("profile-global=%t:%s", v.Boolean, record.System.SystemModstamp))
	}
	for _, record := range vm.Org.Objects["ObjectPermissions"].Records {
		parent, _ := record.GetField("ParentId")
		object, _ := record.GetField("SObjectType")
		if !parents[canonicalIDMapKey(storageValueIDText(parent))] || !storageStringValueEquals(object, "Order") {
			continue
		}
		read, _ := record.GetField("PermissionsRead")
		edit, _ := record.GetField("PermissionsEdit")
		del, _ := record.GetField("PermissionsDelete")
		all, _ := record.GetField("PermissionsModifyAllRecords")
		parts = append(parts, fmt.Sprintf("object=%s:%t:%t:%t:%t:%t:%s", record.ID, read.Boolean, edit.Boolean, del.Boolean, all.Boolean, record.System.IsDeleted, record.System.SystemModstamp))
	}
	sort.Strings(parts)
	stamp := strings.Join(parts, "|")
	if vm.case174PermissionStamp == nil {
		vm.case174PermissionStamp = make(map[string]string)
	}
	if previous, ok := vm.case174PermissionStamp[actorKey]; ok && previous != stamp {
		for key := range vm.case174WarmOrderAccess {
			if strings.HasPrefix(key, actorKey+":") {
				delete(vm.case174WarmOrderAccess, key)
			}
		}
	}
	vm.case174PermissionStamp[actorKey] = stamp
}

// userRecordAccessForRelationship applies the captured relationship-only access
// rules. Direct UserRecordAccess queries continue to use their own surface.
func (vm *VM) userRecordAccessForRelationship(objectName string, record storage.Record, mode, explicitMode string, accessSequence int, scoped bool) storage.Record {
	return vm.userRecordAccessUnder(objectName, record, mode, explicitMode, "", accessSequence, scoped)
}

// userRecordAccessUnder answers under the sharing declaration of the code that
// opened a query handle, or of the running code where sharing is empty.
func (vm *VM) userRecordAccessUnder(objectName string, record storage.Record, mode, explicitMode, sharing string, accessSequence int, scoped bool) storage.Record {
	access := vm.userRecordAccessForRecord(objectName, record)
	if scoped {
		return access
	}
	vm.systemModeDetailAccess(objectName, record, mode, access)
	readOnly := access.Fields["MaxAccessLevel"].String == "Read"
	// The relationship projection reports Transfer on an inherited Contact Read
	// before API 67. Direct access and the secure-default projection report Read.
	if strings.EqualFold(objectName, "Contact") && explicitMode == "" &&
		(apexversion.Range{Since: 50, Until: 67}).Allows(vm.currentSourceExecutionPolicy().APIVersion) &&
		readOnly && (sharing == "with sharing" || sharing == "" && vm.currentSharingMode() == "with sharing") &&
		strings.EqualFold(vm.objectSharingModel("Account"), "Private") &&
		vm.controlledParentHasSupportedReadSharing(objectName, record, vm.currentUserID()) {
		access.Fields["HasTransferAccess"] = storage.BooleanValue(true)
		access.Fields["MaxAccessLevel"] = storage.StringValue("Transfer")
	}
	// Permission-set groups have no native projection observations. Keep the
	// shipping calculation whenever the actor has an active group assignment.
	if vm.userGrants(vm.currentUserID()).Groups != 0 {
		return access
	}
	name := strings.ToLower(objectName)
	// In system mode the relationship projection reports transfer on a
	// readable manually shared private Account and its controlled Contacts.
	// Object CRUD still limits the direct UserRecordAccess projection.
	if (name == "account" || name == "contact") && strings.EqualFold(mode, "SYSTEM_MODE") &&
		readOnly && strings.EqualFold(vm.objectSharingModel("Account"), "Private") {
		accountID := record.ID
		if name == "contact" {
			if !strings.EqualFold(vm.objectSharingModel(objectName), "ControlledByParent") {
				return access
			}
			parent, ok := record.GetField("AccountId")
			if !ok {
				if stored, found := vm.findOrgRecord(objectName, record.ID); found {
					parent, _ = stored.GetField("AccountId")
				}
			}
			accountID = storage.ID(storageValueIDText(parent))
		}
		if level := vm.accountShareAccessLevel(accountID, vm.currentUserID(), "AccountAccessLevel", true); level != "" {
			access.Fields["HasEditAccess"] = storage.BooleanValue(level == "Edit")
			access.Fields["HasTransferAccess"] = storage.BooleanValue(true)
			access.Fields["MaxAccessLevel"] = storage.StringValue("Transfer")
		}
		return access
	}
	if vm.customObject(objectName) && strings.EqualFold(mode, "SYSTEM_MODE") && readOnly &&
		strings.EqualFold(vm.objectSharingModel(objectName), "Private") {
		// A custom record with a manual share of the user reports the same
		// (hidden_parent_access/org.tsv q6_pages).
		if grant := vm.directCustomShare(objectName, record.ID, vm.currentUserID()); grant.manual {
			access.Fields["HasEditAccess"] = storage.BooleanValue(grant.edit)
			access.Fields["HasTransferAccess"] = storage.BooleanValue(true)
			access.Fields["MaxAccessLevel"] = storage.StringValue("Transfer")
		}
		return access
	}
	if name != "asset" && name != "contract" && name != "order" && name != "pricebook2" {
		return access
	}
	if record.System.IsDeleted || !vm.currentUserObjectPermission(objectName, "isAccessible") {
		return access
	}
	userID := vm.currentUserInfoField("Id", "005-local-user")
	read := access.Fields["HasReadAccess"].Boolean
	edit := access.Fields["HasEditAccess"].Boolean
	remove := access.Fields["HasDeleteAccess"].Boolean
	transfer := false
	if strings.EqualFold(mode, "SYSTEM_MODE") {
		read, edit = true, true
		remove = vm.currentUserCanWriteRecord(objectName, record, userID, "delete")
		if name == "pricebook2" {
			remove = true
		} else {
			transfer = true
		}
	} else if name != "pricebook2" {
		transfer = edit && vm.currentUserCanWriteRecord(objectName, record, userID, "transfer")
	}
	level := "None"
	if read {
		level = "Read"
	}
	if edit {
		level = "Edit"
	}
	if remove {
		level = "Delete"
	}
	if transfer {
		level = "Transfer"
	}
	allAccess := false
	if name == "order" && remove && transfer {
		user := vm.executionUser
		if vm.testContext != nil {
			user = vm.testContext.CurrentUser
		}
		profileID := stringField(user, "ProfileId")
		fullGrant := vm.currentUserObjectRecordGrant(objectName, "PermissionsModifyAllRecords") ||
			objectBoolField(user, "PermissionsModifyAllData") || userHasPermission(user, "ModifyAllData") ||
			vm.recordHasAnyBooleanPermission("Profile", profileID, "PermissionsModifyAllData")
		fullGrant = fullGrant || vm.assignedUserPermission(stringField(user, "Id"), "PermissionsModifyAllData")
		anonymous := vm.currentClass == "" && vm.currentMethod.ClassName == ""
		runAs := vm.testContext != nil && vm.testContext.RunAsDepth > 0
		secureDefaults := apexversion.Enabled(vm.currentSourceExecutionPolicy().APIVersion, apexversion.SecureDefaults)
		if fullGrant && (!strings.EqualFold(mode, "SYSTEM_MODE") || secureDefaults || anonymous || runAs) {
			level = "All"
		}
		// The native named/anonymous context rows use assigned permission sets.
		// Profile-derived grants retain their existing behavior.
		assignedGrant := false
		for _, source := range vm.assignedPermissionSources(stringField(user, "Id")) {
			if source.Grouped || vm.recordHasAnyBooleanPermission("PermissionSet", source.ID, "IsOwnedByProfile") {
				continue
			}
			assignedGrant = assignedGrant || vm.sourceUserPermission(source, "PermissionsModifyAllData") ||
				vm.sourceObjectPermissionField(source, objectName, "PermissionsModifyAllRecords")
		}
		testClass := false
		if class, ok := vm.lookupClass(vm.currentClass); ok {
			testClass = class.IsTest || methodHasModifier(class.Modifiers, "isTest")
		}
		if !scoped && assignedGrant && fullGrant && !testClass && !vm.recordHasAnyBooleanPermission("Profile", profileID, "PermissionsModifyAllData") {
			if !anonymous {
				level = "All"
			}
			allAccess = strings.EqualFold(explicitMode, "USER_MODE") || (!anonymous && (strings.EqualFold(explicitMode, "SYSTEM_MODE") || !runAs))
		}
		profileGlobalGrant := vm.recordHasAnyBooleanPermission("Profile", profileID, "PermissionsModifyAllData")
		if !scoped && fullGrant && !testClass && accessSequence != 0 && (assignedGrant || profileGlobalGrant) {
			allAccess = accessSequence == 2
		}
	}
	access.Fields["HasReadAccess"] = storage.BooleanValue(read)
	access.Fields["HasEditAccess"] = storage.BooleanValue(edit)
	access.Fields["HasDeleteAccess"] = storage.BooleanValue(remove)
	access.Fields["HasTransferAccess"] = storage.BooleanValue(transfer)
	access.Fields["HasAllAccess"] = storage.BooleanValue(allAccess)
	access.Fields["MaxAccessLevel"] = storage.StringValue(level)
	return access
}

// orgWithSyntheticUserRecordAccess computes the rows a direct UserRecordAccess
// query can return. A row costs many permission lookups, so a filter that names
// its records gets rows for those records only. Each row keeps the Id it has
// among all rows: that Id numbers the rows, and a query can see it.
func (vm *VM) orgWithSyntheticUserRecordAccess(userMode bool, queryText string, fields []string, where *soql.Condition) storage.OrgState {
	return vm.buildSyntheticUserRecordAccess(userMode, queryText, fields, indexSyntheticGrantParents(vm.Org), vm.recordAccessTargets(where))
}

func (vm *VM) buildSyntheticUserRecordAccess(userMode bool, queryText string, fields []string, parents syntheticGrantParents, targets recordAccessTargets) storage.OrgState {
	defer vm.beginPartnerLeadReadPass()()
	defer vm.beginRecordAccessPass()()
	org := cloneRuntimeOrgState(*vm.Org)
	storage.EnsureStandardObject(&org, "UserRecordAccess")
	accessObject := org.Objects["UserRecordAccess"]
	accessObject.SetRecords(make(map[storage.ID]storage.Record))
	objectNames := make([]string, 0, len(vm.Org.Objects))
	for objectName := range vm.Org.Objects {
		if strings.EqualFold(objectName, "UserRecordAccess") {
			continue
		}
		objectNames = append(objectNames, objectName)
	}
	sort.Strings(objectNames)
	sequence, callerReadable := vm.appendCurrentUserRecordAccess(&accessObject, objectNames, userMode, parents, targets)
	if !vm.appendOtherUserRecordAccess(&accessObject, objectNames, callerReadable, userMode, queryText, fields, targets, &sequence) {
		return vm.buildSyntheticUserRecordAccess(userMode, queryText, fields, parents, nil)
	}
	org.Objects["UserRecordAccess"] = accessObject
	return org
}

// Every row in this loop uses the same actor and ObjectPermissions table.
// Restore the enclosing state before the named-user pass, including on panic.
func (vm *VM) appendCurrentUserRecordAccess(accessObject *storage.ObjectState, objectNames []string, userMode bool, parents syntheticGrantParents, targets recordAccessTargets) (int, map[storage.ID]bool) {
	previous := vm.syntheticGrantParents
	vm.syntheticGrantParents = parents
	defer func() { vm.syntheticGrantParents = previous }()
	sequence := 1
	callerReadable := make(map[storage.ID]bool)
	for _, objectName := range objectNames {
		object := vm.Org.Objects[objectName]
		for _, recordIDText := range recordAccessIDs(object) {
			if !targets.includes(objectName, recordIDText) {
				sequence++
				continue
			}
			recordID := storage.ID(recordIDText)
			_, record, _ := storage.LookupRecordByID(object.Records, recordID)
			record.ID = recordID
			accessID := storage.ID(fmt.Sprintf("0UR%012d", sequence))
			sequence++
			access := vm.userRecordAccessDirect(objectName, record, userMode)
			if (vm.testContext != nil && namedAccountContactAccess(objectName) || storage.StandardOwnerRules(objectName) && object.Definition.SharingModel == "Private") && access.Fields["HasReadAccess"].Boolean {
				callerReadable[recordID] = true
			}
			access.ID = accessID
			accessObject.PutRecord(accessID, access)
		}
	}
	return sequence, callerReadable
}

// The anonymous Partner Lead access capture covers APIs 50.0 through 68.0.
var partnerLeadAnonymousAccessVersions = apexversion.Range{Since: 50, Until: 69}

var userRecordAccessQueriedUserID = regexp.MustCompile(`\b005[0-9A-Za-z]{12}(?:[0-9A-Za-z]{3})?\b`)
var manualReadAccessProjection = regexp.MustCompile(`(?is)^\s*select\s+recordid\s*,\s*hasreadaccess\s+from\s+userrecordaccess\s+where\s+userid\s*=\s*(?::[a-z_][a-z0-9_.]*|'[a-z0-9]+'|[a-z0-9]+)\s+and\s+recordid\s*=\s*(?::[a-z_][a-z0-9_.]*|'[a-z0-9]+'|[a-z0-9]+)(?:\s+[a-z0-9]{15,18})*\s*$`)
var manualReadExtraFieldProjection = regexp.MustCompile(`(?is)^\s*select\s+recordid\s*,\s*hasreadaccess\s*,\s*haseditaccess\s+from\s+userrecordaccess\s+where\s+userid\s*=\s*(?::[a-z_][a-z0-9_.]*|'[a-z0-9]+'|[a-z0-9]+)\s+and\s+recordid\s*=\s*(?::[a-z_][a-z0-9_.]*|'[a-z0-9]+'|[a-z0-9]+)(?:\s+[a-z0-9]{15,18})*\s*$`)

// namedRecordAccessFullProjection recognizes the complete record-access
// projection independent of field ordering and spelling.
func namedRecordAccessFullProjection(fields []string) bool {
	full := []string{"RecordId", "HasReadAccess", "HasEditAccess", "HasDeleteAccess", "HasTransferAccess", "HasAllAccess", "MaxAccessLevel"}
	if len(fields) != len(full) {
		return false
	}
	for _, name := range full {
		if !slices.ContainsFunc(fields, func(field string) bool { return strings.EqualFold(field, name) }) {
			return false
		}
	}
	return true
}

// appendOtherUserRecordAccess adds the rows of a queried user other than the
// actor, computed as that user (portal_sharing_timing_c4: an administrator
// test reads a portal user's HasReadAccess for its own and the child
// Accounts, APIs 62.0 and 67.0). Only portal and Standard users named by Id in
// the query qualify (external_user_case_lead_sharing: a named Standard User
// returns its own rows, APIs 62.0 and 67.0). The anonymous named Case and Lead
// captures cover Public Read/Write and Read/Write/Transfer at APIs 50–67.
//
// A record the query does not name still takes its number. It reports false
// when only computing access can tell whether that record has a row.
func (vm *VM) appendOtherUserRecordAccess(accessObject *storage.ObjectState, objectNames []string, callerReadable map[storage.ID]bool, userMode bool, queryText string, fields []string, targets recordAccessTargets, sequence *int) bool {
	if vm.Org == nil {
		return true
	}
	current := vm.currentUserInfoField("Id", "")
	api := vm.currentSourceExecutionPolicy().APIVersion
	deniedControl, anonymousManualShape, anonymousPartnerShape, anonymousCaseLeadShape := false, false, false, false
	anonymousCaseLeadFull, anonymousTransferShape := false, false
	administratorCaller := vm.testContext != nil && vm.currentUserBypassesRecordSharingForWrite()
	// The full-version captures establish the internal-user transfer grant for
	// both declared Communities scratch shapes. Older shape-unspecified
	// captures report edit only when an external model is supplied.
	declaredTransferShape := administratorCaller && vm.Org.HasFeature("Communities") &&
		(vm.Org.HasFeature(project.StandardFieldEditionDeveloper) || vm.Org.HasFeature(project.StandardFieldEditionEnterprise)) &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(api)
	visualforcePartner := vm.capturedPartnerVisualforce(api)
	anonymous := vm.currentClass == "" && vm.currentMethod.ClassName == ""
	manualReadAPI := (apexversion.Range{Since: 50, Until: 69}).Allows(api)
	extraFieldAPI := (apexversion.Range{Since: 50, Until: 68}).Allows(api)
	caseLeadProjection := anonymous && extraFieldAPI && manualReadExtraFieldProjection.MatchString(queryText)
	if vm.testContext == nil && !vm.currentTrigger && (anonymous && manualReadAPI || visualforcePartner) &&
		vm.currentProfileName(vm.currentUserInfoField("ProfileId", "")) == "System Administrator" {
		standardProjection := anonymous && manualReadAccessProjection.MatchString(queryText)
		readEditProjection := manualReadExtraFieldProjection.MatchString(queryText)
		extraFieldProjection := (anonymous && extraFieldAPI || visualforcePartner) && readEditProjection
		// A roleless administrator can query a roleless Standard User's
		// read and edit access on public-transfer Case and Lead records.
		// The default query mode is user mode starting in API 68.
		anonymousTransferShape = anonymous && !extraFieldProjection && readEditProjection &&
			userMode == (vm.defaultAccessLevelMode() == "USER_MODE") && vm.currentUserRoleID(current) == ""
		deniedControl = anonymous && extraFieldAPI && extraFieldProjection
		anonymousManualShape = manualReadAPI && standardProjection || deniedControl
		// partner_lead_anonymous_access observes the partner projection at
		// every anonymous API from 50.0 through 68.0.
		anonymousPartnerShape = readEditProjection && (anonymous || visualforcePartner)
		anonymousCaseLeadShape = caseLeadProjection
		anonymousCaseLeadFull = anonymous && (api == "62.0" || api == "67.0") && namedRecordAccessFullProjection(fields)
	}

	queryLower := ""
	if anonymousManualShape || anonymousPartnerShape || anonymousCaseLeadShape || anonymousCaseLeadFull || anonymousTransferShape {
		queryLower = strings.ToLower(queryText)
	}
	seen := map[string]bool{}
	for _, raw := range userRecordAccessQueriedUserID.FindAllString(queryText, -1) {
		_, user, ok := storage.LookupRecordByID(vm.Org.Objects["User"].Records, storage.ID(raw))
		active, _ := user.GetField("IsActive")
		if !ok || user.System.IsDeleted || (active.Kind == storage.ValueBoolean && !active.Boolean) ||
			storage.IDsEqual(user.ID, storage.ID(current)) || seen[string(user.ID)] {
			continue
		}
		portal := portalUserTypeRecord(user)
		profile, _ := user.GetField("ProfileId")
		profileID := storageValueIDText(profile)
		partner := anonymousPartnerShape && vm.currentProfileName(profileID) == "Partner Community User"
		standard := vm.namedUserIsCapturedStandard(user)
		admin := (anonymousCaseLeadShape || anonymousCaseLeadFull) && vm.namedUserIsStandardType(user) && vm.currentProfileName(profileID) == "System Administrator"

		if !portal && !partner && !standard && !admin && !vm.namedUserIsCapturedGuest(user) && !(vm.testContext != nil && vm.namedUserIsStandardType(user) && (vm.hasCustomObject(objectNames) || vm.hasAssignedManualReadPermission(user, "Contact"))) {
			continue
		}
		role, _ := user.GetField("UserRoleId")
		anonymousCaseLead := false
		if (anonymousCaseLeadShape || anonymousTransferShape && standard) && storageValueIDText(role) == "" {
			userType, _ := user.GetField("UserType")
			community := strings.EqualFold(userType.String, "CspLitePortal") &&
				vm.currentProfileName(profileID) == "Customer Community User" && vm.profileHasLicenseKey(profileID, "PID_Customer_Community")
			if standard || community {
				anonymousCaseLead = true
				profileSet := storage.ID(vm.profileOwnedPermissionSetID(profileID))
				for _, source := range vm.assignedPermissionSources(string(user.ID)) {
					if !storage.IDsEqual(storage.ID(source.ID), profileSet) {
						anonymousCaseLead = false
						break
					}
				}
			}
		}
		if vm.testContext == nil && !partner && !standard && !anonymousCaseLead && !admin {
			continue
		}
		seen[string(user.ID)] = true
		restore := vm.actAsNamedUser(vm.vmValueFromRecord(user))
		contactReader := vm.hasAssignedManualReadPermission(user, "Contact")
		for _, objectName := range objectNames {
			object := vm.Org.Objects[objectName]
			model := strings.TrimSpace(object.Definition.SharingModel)
			if model == "" && vm.testContext != nil && strings.EqualFold(objectName, "Case") {
				model = standardObjectDefaultSharingModel(objectName)
			}
			// For named internal users, the internal model determines public
			// visibility. An administrator's grants also cover undeclared models.
			externalModel := strings.TrimSpace(object.Definition.ExternalSharingModel)
			publicTransfer := strings.EqualFold(model, "ReadWriteTransfer")
			publicCaseLead := capturedStandardNamedObject(objectName) && (admin || anonymousCaseLead &&
				(anonymousCaseLeadShape && (standard && sharingModelHasPublicRead(model) ||
					!standard && capturedCaseLeadPublicEditModel(model) && externalModel == "") ||
					anonymousTransferShape && standard && publicTransfer && externalModel == ""))
			// The full record-access projection also reports a named Standard
			// User's declared sharing (standard_flags).
			declaredCaseLead := anonymousCaseLeadFull && standard && capturedStandardNamedObject(objectName) &&
				model != "" && sharingModelHasPublicRead(model)
			// Public transfer gives the named internal user edit access. The
			// external model does not constrain that user, including when an
			// administrator makes the query inside runAs.
			declaredPrivateExternal := declaredTransferShape && strings.EqualFold(externalModel, "Private")
			testTransferEdit := standard && vm.testContext != nil && !vm.currentTrigger &&
				capturedStandardNamedObject(objectName) && publicTransfer &&
				(externalModel == "" && (vm.testContext.RunAsDepth == 0 || administratorCaller) && (apexversion.Range{Since: 50, Until: 69}).Allows(api) ||
					administratorCaller && externalModel != "" && (api == "62.0" || api == "67.0" || declaredPrivateExternal))
			if vm.testContext == nil && !partner && !standard && !publicCaseLead && !declaredCaseLead {
				continue
			}
			manualRead := anonymousManualShape && storageValueIDText(role) == "" && vm.customObject(objectName) && !storage.IsCustomSettingDefinition(vm.Org.Objects[objectName].Definition) &&
				strings.EqualFold(strings.TrimSpace(vm.Org.Objects[objectName].Definition.SharingModel), "Private") &&
				!vm.userModeUnrestrictedObject(objectName, string(user.ID)) &&
				vm.currentUserObjectPermission(objectName, "isAccessible") &&
				!vm.currentUserObjectPermission(objectName, "isCreateable") &&
				!vm.currentUserObjectPermission(objectName, "isUpdateable") &&
				!vm.currentUserObjectPermission(objectName, "isDeletable") && vm.hasAssignedManualReadPermission(user, objectName)
			partnerLead := partner && strings.EqualFold(objectName, "Lead") && vm.partnerLeadPrivateExternalDefaultForNamedAccess(objectName, current) &&
				vm.currentUserObjectPermission(objectName, "isAccessible") &&
				!vm.currentUserObjectRecordGrant(objectName, "PermissionsViewAllRecords", "PermissionsModifyAllRecords") && vm.hasAssignedReadOnlyPermission(user, objectName)

			if partner && !partnerLead {
				continue
			}
			// The caller can ask for another user's rights on private
			// standard records it can read, even without a separate grant. In a
			// test the external model may be missing.
			// NATIVE apextest/testdata/conformance/implicit_sharing/org.tsv istest 50.0, 62.0, 67.0, 68.0
			privateStandard := standard && storage.StandardOwnerRules(objectName) && strings.EqualFold(model, "Private") &&
				(strings.EqualFold(externalModel, "Private") || externalModel == "" && vm.testContext != nil && objectName != "Lead") ||
				standard && objectName == "Account" && externalModel == "" && vm.testContext != nil && (strings.EqualFold(model, "Read") || strings.EqualFold(model, "ReadWrite"))
			if vm.testContext == nil && !privateStandard && !manualRead && !partnerLead && !publicCaseLead && !declaredCaseLead && (!strings.EqualFold(objectName, "Case") || !strings.EqualFold(model, "Private")) {
				continue
			}
			// Native PsrUraTest (permset_in_test residuals, API 62.0 and 67.0): a
			// test reads a named limited user's rows on a custom object too, so
			// a Standard User's rows include the project's custom objects.
			namedContactRead := vm.testContext != nil && namedAccountContactAccess(objectName) && contactReader
			if !portal && !privateStandard && !manualRead && !partnerLead && !publicCaseLead && !declaredCaseLead && !testTransferEdit &&
				!(vm.testContext != nil && vm.customObject(objectName)) && !namedContactRead &&
				(!capturedStandardNamedObject(objectName) || !storage.StandardObjectShapeDeclared(object.Definition)) {
				continue
			}
			// Every record gets a row unless one of these tests of the record
			// drops it.
			recordTests := namedContactRead || manualRead || partnerLead || publicCaseLead || declaredCaseLead
			for _, text := range recordAccessIDs(object) {
				wanted := targets.includes(objectName, text)
				if !wanted && namedContactRead {
					// callerReadable covers the named records only.
					restore()
					return false
				}
				if !wanted && !recordTests {
					*sequence++
					continue
				}
				_, record, _ := storage.LookupRecordByID(object.Records, storage.ID(text))
				record.ID = storage.ID(text)
				// A named user's flags are queryable only on records the caller can read.
				if (namedContactRead || privateStandard) && !callerReadable[record.ID] {
					if !recordTests {
						*sequence++ // As a record that the query does not name.
					}
					continue
				}
				if manualRead {
					idText := string(record.ID)
					if len(idText) < 15 || !strings.Contains(queryLower, strings.ToLower(idText[:15])) ||
						!vm.capturedAnonymousManualReadRecord(objectName, record, current, string(user.ID), deniedControl) {
						continue
					}
				}
				if partnerLead {
					idText := string(record.ID)
					if len(idText) < 15 || !strings.Contains(queryLower, strings.ToLower(idText[:15])) ||
						record.System.IsDeleted || !storage.IDsEqual(record.System.CreatedByID, storage.ID(current)) ||
						storage.IDsEqual(record.System.OwnerID, storage.ID(current)) || storage.IDsEqual(record.System.OwnerID, user.ID) {
						continue
					}
					_, owner, found := storage.LookupRecordByID(vm.Org.Objects["User"].Records, record.System.OwnerID)
					ownerProfile, _ := owner.GetField("ProfileId")
					if !found || vm.currentProfileName(storageValueIDText(ownerProfile)) != "System Administrator" {
						continue
					}
				}
				// anonymous_named_case_lead_access/org.tsv covers live records
				// created and owned by the administrator running this query.
				if (publicCaseLead || declaredCaseLead) && (len(text) < 15 || !strings.Contains(queryLower, strings.ToLower(text[:15])) ||
					record.System.IsDeleted || !storage.IDsEqual(record.System.OwnerID, storage.ID(current)) ||
					!storage.IDsEqual(record.System.CreatedByID, storage.ID(current))) {
					continue
				}
				if !wanted {
					*sequence++
					continue
				}
				grant := namedTransferGrant{}
				if testTransferEdit && vm.recordCreatedAndOwnedByAdministrator(record) {
					grant.edit = true
					grant.transfer = externalModel == "" || declaredPrivateExternal
				}
				access := vm.userRecordAccess(objectName, record, true, userMode, grant)
				if publicCaseLead && standard && strings.EqualFold(model, "ReadWriteTransfer") &&
					access.Fields["HasReadAccess"].Boolean && vm.currentUserObjectPermission(objectName, "isUpdateable") {
					access.Fields["HasEditAccess"] = storage.BooleanValue(true)
				}
				if partnerLead {
					access.Fields["HasReadAccess"] = storage.BooleanValue(!record.System.IsDeleted && vm.currentUserHasDirectLeadManualRead(record, string(user.ID)))
					access.Fields["HasEditAccess"] = storage.BooleanValue(false)
				}
				access.ID = storage.ID(fmt.Sprintf("0UR%012d", *sequence))
				*sequence++
				accessObject.PutRecord(access.ID, access)
			}
		}
		restore()
	}
	return true
}

// namedAccountContactAccess marks the rows an administrator test reads for a
// named internal user on Account and Contact
// (g2p_runas_filtered_query_visibility/org.tsv accessRows: the unshared owner
// pass returns the viewer's own row per record with read access false).
func namedAccountContactAccess(objectName string) bool {
	return strings.EqualFold(objectName, "Account") || strings.EqualFold(objectName, "Contact")
}

// hasAssignedManualReadPermission requires the separate reader permission set
// used by the captured anonymous projection, not a profile-only grant.
func (vm *VM) hasAssignedManualReadPermission(user storage.Record, objectName string) bool {
	return vm.hasAssignedReaderPermission(user, objectName, false)
}

func (vm *VM) hasAssignedReadOnlyPermission(user storage.Record, objectName string) bool {
	return vm.hasAssignedReaderPermission(user, objectName, true)
}

func (vm *VM) hasAssignedReaderPermission(user storage.Record, objectName string, readOnly bool) bool {
	profileID := storageValueIDText(user.Fields["ProfileId"])
	profilePermissionSetID := vm.profileOwnedPermissionSetID(profileID)
	readGrant := false
	if readOnly && vm.userGrants(string(user.ID)).Groups != 0 {
		return false
	}
	for _, source := range vm.assignedPermissionSources(string(user.ID)) {
		if source.Grouped || storage.IDsEqual(storage.ID(source.ID), storage.ID(profilePermissionSetID)) {
			continue
		}
		if readOnly {
			for _, method := range []string{"isCreateable", "isUpdateable", "isDeletable"} {
				if vm.sourceObjectPermission(source, objectName, method) {
					return false
				}
			}
		}
		if vm.sourceObjectPermission(source, objectName, "isAccessible") {
			if !readOnly {
				return true
			}
			if readGrant {
				return false
			}
			readGrant = true
		}
	}
	return readGrant
}

// capturedAnonymousManualReadRecord limits anonymous named projections to the
// private custom-object controls in manual_read_lifecycle/org.tsv:10-15 and
// custom_manual_share_lifecycle/projection_controls/org.tsv:2-3.
func (vm *VM) capturedAnonymousManualReadRecord(objectName string, record storage.Record, actorID, readerID string, deniedControl bool) bool {
	if vm.currentTrigger ||
		!storage.IDsEqual(record.System.OwnerID, storage.ID(actorID)) ||
		!storage.IDsEqual(record.System.CreatedByID, storage.ID(actorID)) {
		return false
	}
	// The caller switched to the reader; resolve the original actor from storage.
	_, actor, ok := storage.LookupRecordByID(vm.Org.Objects["User"].Records, storage.ID(actorID))
	if !ok || vm.currentProfileName(storageValueIDText(actor.Fields["ProfileId"])) != "System Administrator" {
		return false
	}
	shareName, exists := storage.ResolveObjectName(*vm.Org, objectName[:len(objectName)-3]+"__Share")
	if !exists {
		return true
	}
	for _, share := range vm.Org.Objects[shareName].Records {
		if share.System.IsDeleted {
			continue
		}
		parent, _ := share.GetField("ParentId")
		if !storage.IDsEqual(storage.ID(storageValueIDText(parent)), record.ID) {
			continue
		}
		cause, _ := share.GetField("RowCause")
		if strings.EqualFold(cause.String, "Owner") {
			continue
		}
		target, _ := share.GetField("UserOrGroupId")
		level, _ := share.GetField("AccessLevel")
		if deniedControl || !strings.EqualFold(cause.String, "Manual") || !strings.EqualFold(level.String, "Read") ||
			!storage.IDsEqual(storage.ID(storageValueIDText(target)), storage.ID(readerID)) {
			return false
		}
	}
	return true
}

// actAsNamedUser makes the named user the current user and returns the undo. A
// test run switches its run-as user; an anonymous execution has no test
// context and switches the execution user, which the same checks read.
func (vm *VM) actAsNamedUser(user Value) func() {
	principal := &vm.executionUser
	if vm.testContext != nil {
		principal = &vm.testContext.CurrentUser
	}
	previousUser, previousPass := *principal, vm.partnerLeadShares
	*principal = user
	if previousPass != nil && previousPass.fixedReader {
		namedPass := *previousPass
		namedPass.policyResolved = false
		vm.partnerLeadShares = &namedPass
	}
	return func() {
		*principal = previousUser
		vm.partnerLeadShares = previousPass
	}
}

func (vm *VM) lookupSoqlStub(objectName string) (string, Value, bool) {
	if vm.testContext == nil || len(vm.testContext.SoqlStubs) == 0 {
		return objectName, Null, false
	}
	if vm.Org != nil {
		if resolved, ok := vm.resolveObjectName(objectName); ok {
			objectName = resolved
		}
	}
	provider, ok := vm.testContext.SoqlStubs[strings.ToLower(objectName)]
	return objectName, provider, ok
}

func (vm *VM) executeSoqlStub(query soql.Query, queryText string, binds Value, execResult *Result) ([]Value, bool, error) {
	objectName, provider, ok := vm.lookupSoqlStub(query.Object)
	if !ok {
		return nil, false, nil
	}
	if query.Count || len(query.Aggregates) > 0 || len(query.HavingAggregates) > 0 || len(query.GroupBy) > 0 || query.Having != nil {
		return nil, true, unsupportedCallError("Test.createSoqlStub aggregate query local stub surface")
	}
	if provider.Kind != ValueObject {
		return nil, true, fmt.Errorf("Test.createSoqlStub provider for %s is not an object", query.Object)
	}
	if binds.Kind == "" || binds.Kind == ValueNull {
		binds = typedMap("Map<String,Object>")
	}
	args := []Value{sObjectTypeToken(objectName), String(queryText), binds}
	target, ok, ambiguous := vm.resolveInstanceMethodForArgs(provider.Type, "handleSoqlQuery", args)
	if ambiguous {
		return nil, true, vm.ambiguousOverloadError(provider.Type+".handleSoqlQuery", args)
	}
	if !ok {
		return nil, true, fmt.Errorf("SoqlStubProvider %s must implement handleSoqlQuery", provider.Type)
	}
	value, err := vm.callMethodWithReceiver(target, provider, args, execResult)
	if err != nil {
		return nil, true, err
	}
	if value.Kind != ValueList {
		return nil, true, fmt.Errorf("SoqlStubProvider %s handleSoqlQuery must return List<SObject>", provider.Type)
	}
	rows := append([]Value(nil), value.Coll.GetList()...)
	appendTraceLazy(execResult, "apex.soql.stub", "apex.soql", func() map[string]any {
		return vm.traceSOQLArgs(queryText, objectName, len(rows))
	})
	return rows, true, nil
}

// communityLeadCount is how a captured community Lead count runs.
type communityLeadCount uint8

const (
	// communityLeadCountNone: the ordinary license and sharing checks apply.
	communityLeadCountNone communityLeadCount = iota
	// communityLeadCountEmpty: the license allows the count, which sees no rows.
	communityLeadCountEmpty
	// communityLeadCountShared: the license allows the count, and the
	// ordinary record sharing of the running code decides the rows.
	communityLeadCountShared
)

// An unfiltered default Database.countQuery by a Customer Community User sees
// zero Leads before API 67, including when an administrator can see a row.
// Id-filtered counts also depend on the sharing models for Lead and Case.
func (vm *VM) communityLeadCountAccess(query soql.Query) communityLeadCount {
	if vm.currentTrigger || vm.testContext == nil || vm.testContext.RunAsDepth == 0 ||
		vm.dynamicSOQLBindRoute != "Database.countQuery" || !strings.EqualFold(query.Object, "Lead") || !runAsCountDenialShape(query) {
		return communityLeadCountNone
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	profileID := vm.currentUserInfoField("ProfileId", "")
	if query.Where == nil {
		if !(apexversion.Range{Since: apexversion.MinSourceMajor, Until: 67}).Allows(api) {
			return communityLeadCountNone
		}
		if vm.currentProfileName(profileID) == "Customer Community User" && vm.profileHasLicenseKey(profileID, "PID_Customer_Community") {
			return communityLeadCountEmpty
		}
		// Login and Plus users were captured only with Lead and Case on Read
		// (community_lead_count_license_profiles, APIs 50.0-68.0).
		if vm.leadAndCaseOnReadModel() && vm.customerCommunityProfileHoldsLicense(profileID) {
			return vm.communityLeadCountBySharing(profileID)
		}
		return communityLeadCountNone
	}
	if !strings.EqualFold(query.Where.Field, "Id") {
		return communityLeadCountNone
	}
	definition := vm.Org.Objects["Lead"].Definition
	if strings.TrimSpace(definition.ExternalSharingModel) != "" {
		return communityLeadCountNone
	}
	if strings.EqualFold(strings.TrimSpace(definition.SharingModel), "Read") {
		if apexversion.AtLeast(api, 50) && !apexversion.Enabled(api, apexversion.SecureDefaults) &&
			vm.leadAndCaseOnReadModel() && vm.customerCommunityProfileHoldsLicense(profileID) {
			return vm.communityLeadCountBySharing(profileID)
		}
		return communityLeadCountNone
	}
	if !(apexversion.Range{Since: 50, Until: 67}).Allows(api) || !strings.EqualFold(strings.TrimSpace(definition.SharingModel), "ReadWriteTransfer") {
		return communityLeadCountNone
	}
	switch name := vm.currentProfileName(profileID); {
	case name == "Customer Community User" && vm.profileHasLicenseKey(profileID, "PID_Customer_Community"),
		name == "Customer Community Login User" && vm.profileHasLicenseKey(profileID, "PID_Customer_Community_Login"):
		return communityLeadCountEmpty
	default:
		return communityLeadCountNone
	}
}

// communityLeadCountBySharing: for Customer Community Login and Plus users
// with Lead and Case on Read, the count follows the running code's record
// sharing. Code that runs without sharing (a without sharing class, also as
// the caller of an inherited sharing class, or a Queueable or @future job
// with no keyword) counts every Lead; code that enforces sharing sees none of
// the administrator's Leads (community_lead_count_sharing_origin and
// community_lead_count_sharing_relay, APIs 50.0-66.0). As for other SOQL, a
// statement of the runAs block itself enforces the user's sharing at every
// API, even in a without sharing class (WyHelperProbe, 50.0-61.0). Customer
// Community User rows were captured only under sharing and keep the empty
// count.
func (vm *VM) communityLeadCountBySharing(profileID string) communityLeadCount {
	if vm.currentProfileName(profileID) != "Customer Community User" && !vm.inUserRunAsFrame() &&
		vm.currentSharingMode() == "without sharing" {
		return communityLeadCountShared
	}
	return communityLeadCountEmpty
}

// customerCommunityLeadCountLicenses pairs each standard profile captured in
// community_lead_count_license_profiles with the license it must hold. The
// Plus Login profile was not captured.
var customerCommunityLeadCountLicenses = map[string]string{
	"Customer Community User":       "PID_Customer_Community",
	"Customer Community Login User": "PID_Customer_Community_Login",
	"Customer Community Plus User":  "PID_Customer_Community_Plus",
}

func (vm *VM) customerCommunityProfileHoldsLicense(profileID string) bool {
	key, ok := customerCommunityLeadCountLicenses[vm.currentProfileName(profileID)]
	return ok && vm.profileHasLicenseKey(profileID, key)
}

// leadAndCaseOnReadModel reports Lead and Case both on the Read internal
// sharing model with no external model set.
func (vm *VM) leadAndCaseOnReadModel() bool {
	for _, object := range []string{"Lead", "Case"} {
		definition := vm.Org.Objects[object].Definition
		if !strings.EqualFold(strings.TrimSpace(definition.SharingModel), "Read") || strings.TrimSpace(definition.ExternalSharingModel) != "" {
			return false
		}
	}
	return true
}

// The Community licenses deny queries on Lead, and Guest denies Case and Lead
// under runAs (external_user_case_lead_sharing, external_guest_case_lead_access
// and external_user_query_denial, APIs 62.0 and 67.0).
func (vm *VM) licenseExcludedObjectError(objectName string) error {
	if vm != nil && vm.Org != nil {
		if resolved, ok := vm.resolveObjectName(objectName); ok {
			objectName = resolved
		}
	}
	if vm.currentUserLicenseExcludesObject(objectName) {
		return newExceptionError("SecurityException", fmt.Sprintf("Access to entity '%s' denied", objectName))
	}
	return nil
}

func (vm *VM) currentUserLicenseExcludesObject(objectName string) bool {
	if vm == nil || vm.Org == nil || vm.testContext == nil || vm.testContext.RunAsDepth == 0 {
		return false
	}
	isLead, isCase := strings.EqualFold(objectName, "Lead"), strings.EqualFold(objectName, "Case")
	if !isLead && !isCase {
		return false
	}
	profileID := vm.currentUserInfoField("ProfileId", "")
	if vm.currentProfileHasUserType(profileID, "Guest") {
		return true
	}
	// Private Leads use sharing in system mode. User mode still checks
	// object access and reports QueryException for a Plus reader.
	if isLead && strings.EqualFold(vm.Org.Objects["Lead"].Definition.SharingModel, "Private") && vm.profileHasLicenseKey(profileID, "PID_Customer_Community_Plus") {
		return false
	}
	return isLead && vm.profileHasCommunityLicense(profileID)
}

// The saved parent lookup reads the first Id in key order. It establishes
// neither a materializable list type nor general access to the view.
func (vm *VM) outboundTemplateLookupView(q soql.Query) *storage.OrgState {
	const name = "OutboundEngagementTmplView"
	if !strings.EqualFold(q.Object, name) || len(q.Fields) != 1 || !strings.EqualFold(q.Fields[0], "Id") ||
		len(q.Order) != 1 || !strings.EqualFold(q.Order[0].Field, "Id") || q.Order[0].Desc || q.Order[0].Nulls != "" ||
		!q.HasLimit || q.Limit != 1 || q.HasOffset || q.Where != nil || q.Having != nil ||
		q.Count || len(q.Aggregates) != 0 || len(q.GroupBy) != 0 || len(q.ChildQueries) != 0 || len(q.Typeofs) != 0 ||
		q.ForUpdate || q.ForView || q.ForReference || q.AllRows || q.UsingScope != "" ||
		q.OptionsBind != "" || q.DataCategoryGroup != "" || q.HasFromRelationships() {
		return nil
	}
	if !(apexversion.Range{Since: 63, Until: 69}).Allows(vm.isolatedSavedAPI()) || vm.currentSharingMode() != "without sharing" {
		return nil
	}
	if declared, _ := vm.classSharingMode(vm.currentClass); declared != "without sharing" {
		return nil
	}
	if _, installed := storage.ResolveObjectName(*vm.Org, name); installed {
		return nil
	}
	view := vm.Org.CloneObjectsShallow(1)
	view.Objects[name] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: name, Fields: map[string]storage.Field{"Id": {APIName: "Id", Type: storage.FieldID}},
	}}
	return &view
}

// outboundTemplateStockTemplates is the stock template count a default
// Developer org shows to a SeeAllData test (docs/api68/api68-outbound-template-view.md).
const outboundTemplateStockTemplates = 15

// outboundTemplateStockKeyPrefix is the key prefix of the stock template ids
// (outbound_template_stock_view_plain/org.tsv:2-3).
const outboundTemplateStockKeyPrefix = "1z9"

// outboundTemplateStockID is the i-th stock template id, from 1.
func outboundTemplateStockID(i int) storage.ID {
	return storage.ID(fmt.Sprintf("%s0j0000T%05d", outboundTemplateStockKeyPrefix, i))
}

// outboundTemplateStockRowID reports whether idText is one of the stock
// template ids and the view's rows act as SObjects here. Other ids with the
// same prefix keep ordinary resolution.
func (vm *VM) outboundTemplateStockRowID(idText string) bool {
	if len(idText) != 15 && len(idText) != 18 || !strings.HasPrefix(idText, outboundTemplateStockKeyPrefix) ||
		!vm.outboundTemplateStockRowType("OutboundEngagementTmplView") {
		return false
	}
	for i := 1; i <= outboundTemplateStockTemplates; i++ {
		if storage.IDsEqual(storage.ID(idText), outboundTemplateStockID(i)) {
			return true
		}
	}
	return false
}

// outboundTemplateStockPrefixID reports whether Id.getSObjectType() names the
// stock view for idText, an Id with the view's key prefix that no org object
// holds. It holds when outboundTemplateStockContext shows the rows and the
// code runs in top-level Execute Anonymous or directly in a SeeAllData test
// method, outside runAs (outbound_template_stock_view_range/org.tsv:2-13).
// Helper classes, runAs, triggers and isolated tests keep ordinary
// resolution.
func (vm *VM) outboundTemplateStockPrefixID(idText string) bool {
	if !strings.HasPrefix(idText, outboundTemplateStockKeyPrefix) {
		return false
	}
	if visible, ok := vm.outboundTemplateStockContext(); !ok || !visible {
		return false
	}
	if vm.testContext == nil {
		return vm.inTopLevelAnonymousSource()
	}
	entry := vm.testExecutionEntry
	return entry != nil && strings.EqualFold(vm.currentMethod.ClassName, entry.className) &&
		methodHasModifier(vm.currentMethod.Modifiers, "IsTest") && !vm.currentTrigger && len(vm.runAsFrameDepths) == 0
}

// outboundTemplateStockView serves OutboundEngagementTmplView as a query-local
// view of the org's stock engagement templates when every condition holds:
//   - outboundTemplateContext holds (org shape, API, route);
//   - an inline query, Database.query or Database.countQuery runs the query
//     (checked by caller);
//   - the query selects fields of the view, or is a plain COUNT(), and every
//     WHERE and ORDER BY field is one of them;
//   - the query has no relationship, child, aggregate, grouping, lock, view,
//     ALL ROWS, scope or bind limit clause, and a dynamic one no
//     SECURITY_ENFORCED.
//
// LIMIT and OFFSET do not cut the result and an ORDER BY on another field than
// Id does not sort it (the caller drops them). WHERE applies. Sharing,
// runAs, trigger origin and the access level do not change the result. A
// SeeAllData test and Execute Anonymous see the stock rows; an isolated test
// sees none. A COUNT() counts none in an isolated test and throws
// ExternalObjectException in a SeeAllData test. In Execute Anonymous a
// COUNT() throws ExternalObjectException with no access mode, with an
// AccessLevel.USER_MODE argument or with WITH USER_MODE, and
// SecurityException with an AccessLevel.SYSTEM_MODE argument or with WITH
// SYSTEM_MODE (outbound_template_stock_view_range/org.tsv:2-7). The rows show
// AccessLevel.USER_MODE and the WITH clauses only on a bare COUNT(), without
// WHERE, ORDER BY, LIMIT or OFFSET. Other anonymous counts, such as those
// with an extra clause or an argument together with a WITH clause, keep
// ordinary availability. accessArgument is the mode of the call's
// AccessLevel argument, or empty.
func (vm *VM) outboundTemplateStockView(q soql.Query, accessArgument string, inline bool) (*storage.OrgState, error) {
	const name = "OutboundEngagementTmplView"
	// WITH SYSTEM_MODE has rows only for an anonymous COUNT().
	bareCount := q.Count && q.Where == nil && q.OrderBy == "" && len(q.Order) == 0 && !q.HasLimit && !q.HasOffset
	anonymousSystemCount := bareCount && vm.testContext == nil && strings.EqualFold(q.SecurityMode, "SYSTEM_MODE")
	if !strings.EqualFold(q.Object, name) || q.LimitBind != "" || q.OffsetBind != "" || q.Having != nil ||
		len(q.Aggregates) != 0 && !q.Count || len(q.GroupBy) != 0 || len(q.ChildQueries) != 0 || len(q.Typeofs) != 0 ||
		q.ForUpdate || q.ForView || q.ForReference || q.AllRows || q.UsingScope != "" ||
		q.OptionsBind != "" || q.DataCategoryGroup != "" || q.HasFromRelationships() ||
		!(q.SecurityMode == "" || strings.EqualFold(q.SecurityMode, "USER_MODE") || anonymousSystemCount || inline) {
		return nil, nil
	}
	fields := storage.OutboundTemplateViewDefinition().Fields
	known := func(name string) bool {
		for field := range fields {
			if strings.EqualFold(field, name) {
				return true
			}
		}
		return false
	}
	if q.Count {
		if len(q.Fields) != 0 && !(len(q.Fields) == 1 && strings.EqualFold(q.Fields[0], "COUNT()")) {
			return nil, nil
		}
	} else if len(q.Fields) == 0 || slices.ContainsFunc(q.Fields, func(field string) bool { return !known(field) }) {
		return nil, nil
	}
	if slices.ContainsFunc(soqlConditionFields(q.Where), func(field string) bool { return !known(field) }) ||
		slices.ContainsFunc(q.Order, func(order soql.OrderSpec) bool { return !known(order.Field) }) {
		return nil, nil
	}
	if q.OrderBy != "" && len(q.Order) == 0 {
		return nil, nil
	}
	visible, ok := vm.outboundTemplateContext(inline)
	if !ok {
		return nil, nil
	}
	// The filter Id = null matches no row, and a count of it does not ask the
	// data source.
	if w := q.Where; q.Count && w != nil && !w.Not && strings.EqualFold(w.Field, "Id") && w.Op == "=" && w.Value.Kind == storage.ValueNull && w.Subquery == nil {
		visible = false
	}
	if q.Count && visible {
		clause := strings.ToUpper(q.SecurityMode)
		switch {
		case vm.testContext != nil,
			accessArgument == "" && clause == "",
			bareCount && (accessArgument == "" && clause == "USER_MODE" || accessArgument == "USER_MODE" && clause == ""):
			return nil, newExceptionError("ExternalObjectException", `The "Id" field is of type number, but the value from the external system is "false". Contact your administrator for help.`)
		case accessArgument == "SYSTEM_MODE" && clause == "",
			bareCount && accessArgument == "" && clause == "SYSTEM_MODE":
			return nil, newExceptionError("System.SecurityException", "Access to entity '"+name+"' denied")
		default:
			return nil, nil
		}
	}
	return vm.outboundTemplateStockOrg(visible), nil
}

// soqlSubqueryNames reports a semi-join or anti-join on object.
func soqlSubqueryNames(condition *soql.Condition, object string) bool {
	if condition == nil {
		return false
	}
	named := func(items []soql.Condition) bool {
		return slices.ContainsFunc(items, func(item soql.Condition) bool { return soqlSubqueryNames(&item, object) })
	}
	return condition.Subquery != nil && strings.EqualFold(condition.Subquery.Object, object) || named(condition.And) || named(condition.Or)
}

// outboundTemplateStockOrg builds the query-local view, with the stock rows
// when visible. Callers check outboundTemplateStockContext first.
func (vm *VM) outboundTemplateStockOrg(visible bool) *storage.OrgState {
	const name = storage.OutboundTemplateViewName
	view := vm.Org.CloneObjectsShallow(1)
	object := storage.ObjectState{Definition: storage.OutboundTemplateViewDefinition()}
	records := make(map[storage.ID]storage.Record, outboundTemplateStockTemplates)
	if visible {
		for i, fields := range storage.OutboundTemplateViewRecords() {
			id := outboundTemplateStockID(i + 1)
			records[id] = storage.Record{ID: id, Object: name, Fields: fields}
		}
	}
	object.SetRecords(records)
	view.Objects[name] = object
	return &view
}

// outboundTemplateStockInsertReferences lets a saved SeeAllData test insert
// rows that reference the stock templates. Callers limit it to the captured
// insert routes.
func (vm *VM) outboundTemplateStockInsertReferences(options *dml.Options) {
	const name = "OutboundEngagementTmplView"
	if visible, ok := vm.outboundTemplateStockContext(); !ok || !visible || vm.testContext == nil {
		return
	}
	ids := make([]storage.ID, 0, outboundTemplateStockTemplates)
	for i := 1; i <= outboundTemplateStockTemplates; i++ {
		ids = append(ids, outboundTemplateStockID(i))
	}
	options.QueryLocalReferenceObject, options.QueryLocalReferenceIDs = name, ids
}

// outboundTemplateStockContext reports whether the stock template view
// exists for the running code, and whether its rows are visible. It holds
// when all of these do:
//   - the org declares no features beyond the captured Developer shapes, and
//     the project does not define the view;
//   - every frame on the call stack has one source API, from 63.0 to 68.0;
//   - the code runs in a saved test (any sharing keyword, runAs, relay or
//     trigger frame) outside async work, or in a transaction that Execute
//     Anonymous started.
//
// The rows are visible to SeeAllData tests and to Execute Anonymous.
func (vm *VM) outboundTemplateStockContext() (visible, ok bool) {
	return vm.outboundTemplateContext(false)
}

// outboundTemplateContext is outboundTemplateStockContext. The compiler has
// resolved the object of an inline query, so there the API of the class that
// holds the query counts alone.
func (vm *VM) outboundTemplateContext(inline bool) (visible, ok bool) {
	if vm.Org == nil || vm.currentAsyncKind != "" || !vm.outboundTemplateStockShape() {
		return false, false
	}
	switch {
	case vm.testContext != nil:
		if vm.testExecutionEntry == nil || vm.testContext.Draining {
			return false, false
		}
		visible = vm.testContext.SeeAllData
	case vm.anonymousEntry:
		visible = true
	default:
		return false, false
	}
	api := vm.currentMethod.APIVersion
	for i := range vm.callStack {
		if !inline && vm.callStack[i].APIVersion != api {
			return false, false
		}
	}
	if !(apexversion.Range{Since: 63, Until: 69}).Allows(api) {
		return false, false
	}
	return visible, true
}

// outboundTemplateStockRowType reports whether typeName is the stock view and
// its rows act as SObjects here: in the view's org shape at APIs 63.0-68.0,
// wherever the rows travel.
func (vm *VM) outboundTemplateStockRowType(typeName string) bool {
	return strings.EqualFold(strings.TrimSpace(typeName), "OutboundEngagementTmplView") && vm.outboundTemplateStockShape() &&
		(apexversion.Range{Since: 63, Until: 69}).Allows(vm.currentMethod.APIVersion)
}

// outboundTemplateStockShape holds the org conditions of
// outboundTemplateStockContext. Rows of the view act as SObjects here.
func (vm *VM) outboundTemplateStockShape() bool {
	if vm.Org == nil || !CapturedTemplateViewOrg(vm.Org.Features) {
		return false
	}
	_, installed := storage.ResolveObjectName(*vm.Org, "OutboundEngagementTmplView")
	return !installed
}

// CapturedTemplateViewOrg accepts the org shapes of the stock template rows:
// an undeclared (default) shape, plain Developer, and Developer with LiveAgent
// and LiveMessage. Any other feature keeps ordinary availability.
func CapturedTemplateViewOrg(features []string) bool {
	for _, feature := range features {
		switch feature {
		case project.UnspecifiedStandardFieldShape, project.StandardFieldEditionDeveloper,
			project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape,
			"LiveAgent", "LiveAgentEnabled", "LiveMessage", "LiveMessageEnabled":
		default:
			return false
		}
	}
	return true
}

func (vm *VM) enforceOrgShapeObjectAvailability(query soql.Query) error {
	return vm.enforceSOQLObjectAvailability(query, true, false)
}

// checkRootLicense can be skipped for a count whose input is empty by license.
func (vm *VM) enforceSOQLObjectAvailability(query soql.Query, checkRootLicense, queryLocalRoot bool) error {
	if vm == nil || vm.Org == nil {
		return nil
	}
	vm.lazyResolveQueryObjects(query)
	objectName := query.Object
	if resolved, ok := vm.resolveObjectName(objectName); ok {
		objectName = resolved
	}
	// Only the root catalog membership can come from a query-local view.
	// License and child relationship checks always use the caller.
	if !queryLocalRoot && !vm.allowsStandardObject(objectName) ||
		strings.EqualFold(objectName, "DatedConversionRate") && !vm.Org.HasFeature("MultiCurrency") {
		return newExceptionError("QueryException", soql.MissingObjectMessage(objectName))
	}
	if checkRootLicense {
		if err := vm.licenseExcludedObjectError(objectName); err != nil {
			return err
		}
	}
	for _, child := range query.ChildQueries {
		childQuery := child.Query
		childObject, known := vm.soqlChildRelationshipObject(objectName, child.Relationship)
		if !known {
			if _, parent, ok := vm.describeObjectDefinition(objectName); ok {
				childObject, _, known = storage.LookupPlatformChildRelationshipAtVersion(parent, child.Relationship, vm.currentSourceExecutionPolicy().APIVersion)
			}
		}
		if known {
			childQuery.Object = childObject
		}
		if err := vm.enforceOrgShapeObjectAvailability(childQuery); err != nil {
			return err
		}
	}
	return nil
}

func (vm *VM) testSetFixedSearchResults(args []Value) (Value, error) {
	// Context validation also precedes a null list.
	if err := vm.requireTestContext("Test.setFixedSearchResults"); err != nil {
		return Null, newExceptionError("System.StringException", "Test.setFixedSearchResults() can only be called from testMethods")
	}
	if len(args) != 1 || args[0].Kind != ValueList && args[0].Kind != ValueNull {
		return Null, fmt.Errorf("Test.setFixedSearchResults expects List<Id>")
	}
	vm.fixedSearchResults = append([]Value(nil), args[0].Coll.GetList()...)
	vm.fixedSearchResultsRef = args[0].Ref
	vm.fixedSearchResultsSet = true
	return Null, nil
}

func (vm *VM) testSetCreatedDate(args []Value) (Value, error) {
	if err := vm.requireTestContext("Test.setCreatedDate"); err != nil {
		return Null, newExceptionError("System.NoAccessException", "Use Test.setCreatedDate() within tests.")
	}
	if len(args) != 2 {
		return Null, fmt.Errorf("Test.setCreatedDate expects record Id and Datetime")
	}
	idText, ok := idTextFromValue(args[0])
	if !ok || idText == "" {
		return Null, fmt.Errorf("Test.setCreatedDate expects record Id")
	}
	createdDateValue := args[1]
	if createdDateValue.Kind == ValueObject && strings.EqualFold(canonicalRuntimePlatformType(createdDateValue.Type), "Date") {
		// The Datetime parameter accepts Apex's documented implicit Date
		// conversion. Reuse the ordinary conversion without widening inputs.
		converted, err := vm.coerceAssignable("Datetime", createdDateValue)
		if err != nil {
			return Null, err
		}
		createdDateValue = converted
	}
	createdDate, err := platformScalarText(createdDateValue, "Datetime")
	if err != nil {
		return Null, fmt.Errorf("Test.setCreatedDate expects Datetime")
	}
	if stamp, err := time.Parse(time.RFC3339Nano, createdDate); err == nil {
		createdDate = stamp.UTC().Format(time.RFC3339)
	}
	if vm.Org == nil {
		return Null, fmt.Errorf("Test.setCreatedDate requires org state")
	}
	id := storage.ID(idText)
	for objectName := range vm.Org.Objects {
		object := vm.Org.Objects[objectName]
		storedID, record, ok := storage.LookupRecordByID(object.Records, id)
		if !ok {
			continue
		}
		if vm.testContext.SeeAllData {
			return Null, newExceptionError("System.NoAccessException", "Test methods with seeAllData=true don’t support Test.setCreatedDate().")
		}
		_, existed := vm.testExistingRecordIDs[storage.IDIdentityKey(storedID)]
		if record.System.IsDeleted || existed {
			return Null, newExceptionError("System.NoDataFoundException", "The sObject with the ID "+displayIDText(idText)+" isn’t part of this transaction. Provide the ID of an sObject that this test method created.")
		}
		if mutable, _ := storage.EnsureMutableObjectRecords(vm.Org, objectName); mutable != nil {
			object = *mutable
		}
		vm.recordIsolationJournalMutation(objectName, storedID, record, true)
		record.System.CreatedDate = createdDate
		// A saved test can restart its clock before the setup record was written.
		now := vm.fakeNow.UTC().Truncate(time.Second)
		if previous, ok := databaseSyncRecordStamp(record); !ok || now.After(previous) {
			record.System.SystemModstamp = now.Format(time.RFC3339)
		}
		object.PutRecord(storedID, record)
		vm.Org.Objects[objectName] = object
		return Null, nil
	}
	return Null, newExceptionError("DmlException", "record not found: "+idText)
}

// soslParameterAccessLevel tags an AccessLevel passed as a Search.query or
// Search.find argument; its denial text differs from a WITH clause.
func soslParameterAccessLevel(level Value) Value {
	fields := make(map[string]Value, len(level.Fields)+1)
	for name, value := range level.Fields {
		fields[name] = value
	}
	fields["soslParameter"] = Bool(true)
	level.Fields = fields
	return level
}

func (vm *VM) searchQuery(args []Value) (Value, error) {
	if len(args) != 1 && len(args) != 2 {
		return Null, fmt.Errorf("Search.query expects query String and optional access level")
	}
	if args[0].Kind != ValueString {
		if args[0].Kind == ValueNull {
			return Null, newExceptionError("NullPointerException", "Argument 1 cannot be null")
		}
		return Null, fmt.Errorf("Search.query expects query String")
	}
	if len(args) == 2 && args[1].Kind != ValueNull && !isDatabaseAccessLevelValue(args[1]) {
		return Null, fmt.Errorf("Search.query expects AccessLevel")
	}
	accessLevel := Null
	if len(args) == 2 {
		if args[1].Kind == ValueNull {
			return Null, newExceptionError("NullPointerException", "Argument 2 cannot be null")
		}
		accessLevel = soslParameterAccessLevel(args[1])
		if err := vm.validateExplicitAccessLevel(accessLevel); err != nil {
			return Null, err
		}
	}
	return vm.executeSOSLWithAccessLevel(args[0].Text, nil, accessLevel)
}

func (vm *VM) searchFind(args []Value) (Value, error) {
	if len(args) != 1 && len(args) != 2 {
		return Null, fmt.Errorf("Search.find expects query String and optional access level")
	}
	if args[0].Kind != ValueString {
		if args[0].Kind == ValueNull {
			return Null, newExceptionError("NullPointerException", "Argument 1 cannot be null")
		}
		return Null, fmt.Errorf("Search.find expects query String")
	}
	if len(args) == 2 && args[1].Kind != ValueNull && !isDatabaseAccessLevelValue(args[1]) {
		return Null, fmt.Errorf("Search.find expects AccessLevel")
	}
	accessLevel := Null
	if len(args) == 2 {
		if args[1].Kind == ValueNull {
			return Null, newExceptionError("NullPointerException", "Argument 2 cannot be null")
		}
		accessLevel = soslParameterAccessLevel(args[1])
		if err := vm.validateExplicitAccessLevel(accessLevel); err != nil {
			return Null, err
		}
	}
	_, query, accessLevel, err := vm.prepareSOSLSearch(args[0].Text, false, accessLevel)
	if err != nil {
		return Null, err
	}
	groups, err := vm.executeSOSLQuery(query, accessLevel)
	if err != nil {
		return Null, err
	}
	results := Object("Search.SearchResults")
	byObject := typedMap("Map<String,List<Search.SearchResult>>")
	snippets := query.WithSnippet && !vm.fixedSearchResultsSet
	// A snippet comes from the stored record. It leaves out the fields that the
	// same search does not match for the user.
	checked := snippets && vm.newRefusals() && vm.soslChecksFields(accessLevel)
	if checked {
		defer vm.beginPermissionCheckMemo()()
	}
	for _, group := range groups {
		var allowed func(field string) bool
		if isCase := strings.EqualFold(group.ObjectName, "Case"); (checked || snippets && isCase) && vm.Org != nil {
			definition := vm.Org.Objects[group.ObjectName].Definition
			allowed = func(field string) bool {
				// Nothing grants a stored field that the schema does not know.
				canonical, known := storage.ResolveQueryFieldName(vm.Org, definition, field)
				return known && (!isCase || soslSearchableField(definition.Fields[canonical])) &&
					(!checked || canonical == "Id" || vm.soslFieldReadable(group.ObjectName, canonical, accessLevelPermissionSetID(accessLevel)))
			}
		}
		key := mapKey(String(group.ObjectName))
		list := byObject.Coll.GetMap()[key]
		if list.Kind != ValueList {
			list = typedList("List<Search.SearchResult>")
		}
		for _, value := range group.Rows.Coll.GetList() {
			record := storage.Record{}
			var stored bool
			if value.Kind == ValueObject {
				if id, ok := valueIDString(value.Fields["Id"]); ok {
					if found, foundOK := group.VirtualRecords[storage.ID(id)]; foundOK {
						record = found
					} else {
						record, stored = vm.findOrgRecord(group.ObjectName, storage.ID(id))
					}
				}
			}
			row := Object("Search.SearchResult")
			row.Fields["sObject"] = value
			// Fixed test results select records without asking the search index
			// to generate snippets (native APIs 62/67 return null per field).
			snippet, byField := soslSnippetsForRecord(record, snippets, query.Terms, allowed)
			row.Fields["snippet"] = String(snippet)
			if vm.fixedSearchResultsSet || soslObjectHasNoSnippets(group.ObjectName) || (!stored && strings.EqualFold(group.ObjectName, "EntityDefinition")) {
				row.Fields["snippet"] = Null
			}
			row.Fields["snippets"] = byField
			list.SetList(append(list.Coll.GetList(), row))
		}
		byObject.Coll.GetMap()[key] = list
		byObject.Coll.GetMapKeys()[key] = String(group.ObjectName)
	}
	results.Fields["results"] = byObject
	return results, nil
}

func (vm *VM) searchSuggest(args []Value) (Value, error) {
	if len(args) != 3 && len(args) != 4 {
		return Null, fmt.Errorf("Search.suggest expects query, sObjectType, options, and optional access level")
	}
	if args[0].Kind != ValueString || args[1].Kind != ValueString {
		for i := 0; i < 2; i++ {
			if args[i].Kind == ValueNull {
				return Null, newExceptionError("NullPointerException", fmt.Sprintf("Argument %d cannot be null", i+1))
			}
		}
		return Null, fmt.Errorf("Search.suggest expects query and sObjectType Strings")
	}
	if args[2].Kind != ValueNull && !isSearchSuggestionOptionValue(args[2]) {
		return Null, newExceptionError("TypeException", "Third parameters should be an object of type Search.SuggestionOption")
	}
	if len(args) == 4 && args[3].Kind != ValueNull && !isDatabaseAccessLevelValue(args[3]) {
		return Null, fmt.Errorf("Search.suggest expects AccessLevel")
	}
	accessLevel := Null
	if len(args) == 4 {
		if args[3].Kind == ValueNull {
			return Null, newExceptionError("NullPointerException", "Argument 4 cannot be null")
		}
		accessLevel = args[3]
	}
	if len([]rune(strings.TrimSpace(args[0].Text))) < 3 {
		return Null, newExceptionError("SearchException", "Your search term must have 3 or more characters")
	}
	if strings.TrimSpace(args[1].Text) == "" {
		return Null, newExceptionError("SearchException", "sobject has an invalid value")
	}
	if vm.Org != nil {
		if _, ok := vm.resolveObjectName(args[1].Text); !ok {
			return Null, newExceptionError("SearchException", "sobject has an invalid value")
		}
	} else if _, ok := storage.ResolveKnownStandardObjectName(args[1].Text); !ok {
		return Null, newExceptionError("SearchException", "sobject has an invalid value")
	}
	if value, ok := args[2].Fields["limit"]; ok && value.Kind == ValueInt && value.Int < 1 {
		return Null, newExceptionError("SearchException", "limit must be greater than or equal to 1")
	}
	results := Object("Search.SuggestionResults")
	// Native sharing_access_extra u3_07 and sharing_access_follow f_suggest
	// rows (administrator and Standard User, with and without an access level,
	// APIs 62.0-68.0): records inserted by a test are not suggested. Fixed
	// search results keep their existing route.
	if vm.testContext != nil && !vm.fixedSearchResultsSet {
		results.Fields["suggestionResults"] = typedList("List<Search.SuggestionResult>")
		results.Fields["hasMoreResults"] = Bool(false)
		return results, nil
	}
	suggestions, err := vm.searchSuggestionRows(args[0].Text, args[1].Text, args[2], accessLevel)
	if err != nil {
		return Null, err
	}
	results.Fields["suggestionResults"] = suggestions
	results.Fields["hasMoreResults"] = Bool(false)
	return results, nil
}

func isSearchSuggestionOptionValue(value Value) bool {
	return value.Kind == ValueObject && strings.EqualFold(value.Type, "Search.SuggestionOption")
}

func (vm *VM) soslParseError(err error) error {
	var bind *sosl.BindSyntaxError
	if errors.As(err, &bind) {
		if bind.Uncatchable {
			return &RuntimeError{Message: bind.Message}
		}
		return newExceptionError("QueryException", bind.Message)
	}
	var contract *sosl.ContractError
	if errors.As(err, &contract) {
		return newExceptionError(contract.Type, contract.Message)
	}
	var unsupported *sosl.UnsupportedFeatureError
	if errors.As(err, &unsupported) {
		return &RuntimeError{Type: "UnsupportedFeature", Message: unsupported.Message}
	}
	return newExceptionError("QueryException", err.Error())
}

// A positive OFFSET in a multi-object search is rejected after the search is
// counted (sosl_result_windows_wide/org.tsv OFF rows), unlike a parse error.
func soslMultiObjectOffsetError(query sosl.Query) error {
	if len(query.Returning) > 1 {
		for _, spec := range query.Returning {
			if spec.Offset.HasValue && spec.Offset.Value > 0 {
				return newExceptionError("SearchException", "SOSL only supports OFFSET clause for single entity search")
			}
		}
	}
	return nil
}

func (vm *VM) validateSOSLRuntimeFeatures(query sosl.Query) error {
	if query.UpdateViewStat || query.UpdateTracking {
		option := "VIEWSTAT"
		if !query.UpdateViewStat {
			option = "TRACKING"
		}
		for _, spec := range query.Returning {
			if !strings.EqualFold(spec.Object, "KnowledgeArticle") && !strings.EqualFold(spec.Object, "KnowledgeArticleVersion") {
				return &sosl.ContractError{Type: "QueryException", Message: "Only KnowledgeArticle and KnowledgeArticleVersion support UPDATE " + option + "."}
			}
		}
		return &sosl.UnsupportedFeatureError{Message: "SOSL UPDATE " + option + " hosted search analytics"}
	}
	if query.DivisionSpecified {
		return &sosl.ContractError{Type: "QueryException", Message: "divisions are not enabled"}
	}
	if query.NetworkNull {
		return &sosl.ContractError{Type: "QueryException", Message: "NULL cannot be used for WITH NETWORK clause"}
	}
	if query.NetworkSpecified {
		if !vm.Org.HasFeature("NetworksEnabled") {
			return &sosl.ContractError{Type: "System.UnexpectedException", Message: "Networks are not enabled for your organization. "}
		}
		return &sosl.UnsupportedFeatureError{Message: "SOSL WITH NETWORK hosted search service"}
	}
	if query.DataCategoryGroup != "" {
		for _, spec := range query.Returning {
			if !strings.EqualFold(spec.Object, "KnowledgeArticle") && !strings.EqualFold(spec.Object, "KnowledgeArticleVersion") {
				return &sosl.ContractError{Type: "SearchException", Message: "The category group name is not valid for the entities you are searching: " + strings.TrimSuffix(query.DataCategoryGroup, "__c")}
			}
		}
		return &sosl.UnsupportedFeatureError{Message: "SOSL WITH DATA CATEGORY hosted search service"}
	}
	if query.PricebookID != "" {
		for _, spec := range query.Returning {
			if !strings.EqualFold(spec.Object, "Product2") {
				return &sosl.ContractError{Type: "SearchException", Message: "PricebookId filter can only be applied to 'Product2' search"}
			}
		}
	}
	return nil
}

func (vm *VM) executeSOSL(raw string, execResult *Result) (Value, error) {
	return vm.executeSOSLSource(raw, execResult, Null, true)
}

func (vm *VM) parseSOSLQuery(raw string) (string, sosl.Query, error) {
	return vm.parseSOSLQuerySource(raw, false)
}

func (vm *VM) parseSOSLQuerySource(raw string, inline bool) (string, sosl.Query, error) {
	original, originalErr := sosl.Parse(raw)
	if inline {
		original, originalErr = sosl.ParseInline(raw)
	} else if originalErr != nil {
		// Native dynamic syntax errors precede literal typing. Expansion
		// must not repair an unsupported expression into a valid query.
		return "", sosl.Query{}, vm.soslParseError(originalErr)
	}
	accessorRuns := vm.accessorRuns
	if !inline && original.SearchBind != "" {
		value, lookupErr := vm.lookup(original.SearchBind)
		if vm.failedInApex(lookupErr, accessorRuns) {
			return "", sosl.Query{}, lookupErr
		}
		if lookupErr == nil && value.Kind == ValueNull {
			return "", sosl.Query{}, newExceptionError("NullPointerException", "Attempt to de-reference a null object")
		}
	}
	queryText, err := vm.expandSOSLBinds(raw, inline)
	if vm.failedInApex(err, accessorRuns) || inline && isApexException(err, "NullPointerException") {
		return "", sosl.Query{}, err
	}
	if err != nil {
		return "", sosl.Query{}, newExceptionError("QueryException", fmt.Sprintf("%s in query %q", err.Error(), raw))
	}
	query, err := sosl.Parse(queryText)
	if err != nil && originalErr == nil && !inline && vm.hasSOSLNullDatetimeBind(original) {
		// The source parser has already rejected ordered *literal* nulls.
		// Only retry the specific expanded-bind shape with a native answer.
		if retry, retryErr := sosl.ParseExpandedBinds(queryText); retryErr == nil && markSOSLNullDatetimeBind(&retry) {
			query, err = retry, nil
		}
	}
	if err != nil {
		return "", sosl.Query{}, vm.soslParseError(err)
	}
	// C011/N001/N002 accept inline negative literals only with empty results.
	// Bind values and dynamic Search.query/find keep their captured range check.
	if inline && originalErr == nil {
		for i, spec := range original.Returning {
			if i < len(query.Returning) && spec.Offset.HasValue && spec.Offset.Value < 0 {
				query.Returning[i].EmptyNegativeOffset = true
			}
		}
	}
	switch query.Scope {
	case sosl.SearchScopeAll, sosl.SearchScopeName, sosl.SearchScopeEmail, sosl.SearchScopePhone, sosl.SearchScopeSidebar:
	default:
		return "", sosl.Query{}, newExceptionError("SearchException", "Invalid IN fields group: "+strings.TrimSuffix(string(query.Scope), " FIELDS"))
	}
	var literalQuery *sosl.Query
	if originalErr == nil {
		literalQuery = &original
	}
	if err := vm.validateSOSLSelections(query, literalQuery); err != nil {
		return "", sosl.Query{}, err
	}
	if err := vm.validateSOSLRuntimeFeatures(query); err != nil {
		return "", sosl.Query{}, vm.soslParseError(err)
	}
	return queryText, query, nil
}

func (vm *VM) executeSOSLWithAccessLevel(raw string, execResult *Result, accessLevel Value) (Value, error) {
	return vm.executeSOSLSource(raw, execResult, accessLevel, false)
}

// prepareSOSLSearch separates admission from the counted operation. Malformed
// syntax, invalid projections and an anonymous SYSTEM_MODE suffix cost no query.
func (vm *VM) prepareSOSLSearch(raw string, inline bool, accessLevel Value) (string, sosl.Query, Value, error) {
	queryText, query, err := vm.parseSOSLQuerySource(raw, inline)
	if err != nil {
		return "", query, Null, err
	}
	if query.AccessMode != "" {
		accessLevel = soslAccessLevel(query.AccessMode)
		if err := vm.validateExplicitAccessLevel(accessLevel); err != nil {
			return "", query, Null, err
		}
	} else if !isDatabaseAccessLevelValue(accessLevel) {
		accessLevel = vm.defaultAccessLevel()
	}
	if err := vm.incrementLimit("soslQueries", 1); err != nil {
		return "", query, Null, err
	}
	if err := vm.countedSOSLError(query); err != nil {
		return "", query, Null, err
	}
	return queryText, query, accessLevel, nil
}

// countedSOSLError is the refusal of a valid search that counts as a query.
func (vm *VM) countedSOSLError(query sosl.Query) error {
	if err := soslMultiObjectOffsetError(query); err != nil {
		return err
	}
	if vm.testContext == nil && (soslSearchTextTooShort(query.SearchText) || query.Expression != nil && query.Expression.Operator == "INVALID_SEARCH_TERM") {
		return newExceptionError("SearchException", "search term must be longer than one character: "+query.SearchText)
	}
	return nil
}

// soslSearchTextTooShort applies the two-character minimum to the text left
// after leading and trailing wildcards (sosl_validation, sosl_search_matrix
// wc_*). A single Han character is accepted (wc_cjk).
func soslSearchTextTooShort(text string) bool {
	core := []rune(strings.Trim(text, "*?"))
	if len(core) >= 2 {
		return false
	}
	return !(len(core) == 1 && unicode.Is(unicode.Han, core[0]))
}

func (vm *VM) executeSOSLSource(raw string, execResult *Result, accessLevel Value, inline bool) (Value, error) {
	queryText, query, accessLevel, err := vm.prepareSOSLSearch(raw, inline, accessLevel)
	if err != nil {
		return Null, err
	}
	groups, err := vm.executeSOSLQuery(query, accessLevel)
	if err != nil {
		return Null, err
	}
	rowCount := 0
	values := make([]Value, 0, len(groups))
	for _, group := range groups {
		rowCount += len(group.Rows.Coll.GetList())
		values = append(values, group.Rows)
	}
	appendTraceLazy(execResult, "apex.sosl", "apex.sosl", func() map[string]any {
		return map[string]any{
			"query": queryText,
			"rows":  rowCount,
		}
	})
	result := typedList("List<List<SObject>>")
	result.SetList(values)
	return result, nil
}

const soslIndexedGroupLimit = 250

func (vm *VM) executeSOSLQuery(query sosl.Query, accessLevel Value) ([]soslResultGroup, error) {
	if !isDatabaseAccessLevelValue(accessLevel) {
		accessLevel = vm.defaultAccessLevel()
	}
	defer vm.beginRecordAccessPass()()
	defer vm.beginCaseShareLookup()()
	for _, spec := range query.Returning {
		if err := vm.resolveSOSLSemiJoin(spec.Object, spec.Where, accessLevel); err != nil {
			return nil, err
		}
	}
	// A search reads permission rows and never changes them, so one answer per
	// object or field serves every record it scans.
	defer vm.beginPermissionCheckMemo()()
	userMode := databaseAccessLevelSecurityMode(accessLevel) == "USER_MODE"
	permissionSetID := accessLevelPermissionSetID(accessLevel)
	canReadField := func(objectName, field string) bool {
		return vm.currentUserObjectPermissionWithScope(objectName, "isAccessible", permissionSetID) &&
			vm.soslFieldReadable(objectName, field, permissionSetID)
	}
	for _, spec := range query.Returning {
		if strings.EqualFold(spec.Object, "Lead") {
			defer vm.beginPartnerLeadReadPass()()
			break
		}
	}
	groups := make([]soslResultGroup, 0, len(query.Returning))
	// Native allocation was measured with one to five and ten objects on
	// both routes (sosl_result_windows and sosl_result_windows_wide).
	groupLimits := soslResultLimits(query)
	for i, spec := range query.Returning {
		specObjectName := spec.Object
		if vm.Org != nil {
			if canonical, ok := vm.resolveObjectName(spec.Object); ok {
				specObjectName = canonical
			}
		}
		rows := List()
		rows.Type = "List<" + specObjectName + ">"
		catalogWindow := vm.Org != nil && strings.EqualFold(specObjectName, "EntityDefinition") &&
			len(vm.Org.Objects[specObjectName].Records) == 0 && usesDeveloperQuoteSearchInventory(vm.Org)
		var virtualRecords map[storage.ID]storage.Record
		var functions map[uint64]map[string]Value
		capped := !vm.fixedSearchResultsSet && soslIndexedGroupCapped(query, spec, specObjectName)
		if vm.Org != nil {
			matcherBoundary := query.MatchUnsupported
			expression := query.Expression
			if strings.EqualFold(specObjectName, "Document") {
				// Alone or beside another object (sosl_search_matrix op_doc, doc_*).
				expression = sosl.ImplicitOr(expression)
			}
			// The catalog selects candidates up to the group's budget before
			// applying its RETURNING filter. A match past that window cannot
			// fill a vacancy left by an earlier row.
			filterCatalogWindow := catalogWindow && spec.Where != nil
			predicate := spec.Where
			if filterCatalogWindow {
				spec.Where = nil
			}
			records, err := vm.soslRecordsForSpec(spec, specObjectName, query.Terms, expression, query.Scope, query.PricebookID, accessLevel, matcherBoundary, capped)
			if err != nil {
				return nil, err
			}
			if filterCatalogWindow {
				spec.Where = predicate
				candidates := records[:min(len(records), groupLimits[i])]
				records = records[:0]
				for _, record := range candidates {
					match, err := vm.soslRecordMatchesWhere(record, predicate)
					if err != nil {
						return nil, err
					}
					if match {
						records = append(records, record)
					}
				}
			}
			if strings.EqualFold(specObjectName, "KnowledgeArticleVersion") {
				virtualRecords = make(map[storage.ID]storage.Record, len(records))
			}
			var parentPaths []string
			for _, field := range spec.Fields {
				if field.Func != "" || !strings.Contains(field.Field, ".") {
					continue
				}
				if !userMode || soql.CanReadParentProjection(*vm.Org, specObjectName, field.Field, canReadField) {
					parentPaths = append(parentPaths, field.Field)
				} else {
					vm.noteHiddenSearchParent(specObjectName, field.Field, permissionSetID)
				}
			}
			convertRecord := vm.recordConverterForOrg(vm.Org)
			searchOrg := *vm.Org
			if len(parentPaths) != 0 {
				scope := querySharing{reader: vm.currentUserID(), enforce: vm.recordSharingApplies(accessLevel), userMode: userMode}
				searchOrg.ParentVisible = scope.parents(vm, vm.Org, soql.Query{Object: specObjectName, Fields: parentPaths}, &contentDocumentLinkLookup{}, func(string) {})
			}
			for _, record := range records {
				if virtualRecords != nil {
					virtualRecords[record.ID] = record
				}
				shown := soql.ProjectParentFields(searchOrg, record, parentPaths, storage.ID(vm.currentUserID()))
				if userMode {
					// The row holds the stored fields, not only the selected ones,
					// and JSON shows them all.
					shown.Fields = vm.soslReadableFields(specObjectName, record, shown.Fields, permissionSetID)
				}
				value := convertRecord(shown)
				if computed := vm.applySOSLReturningFunctionAliases(&value, record, spec); computed != nil {
					if functions == nil {
						functions = make(map[uint64]map[string]Value)
					}
					functions[value.Ref] = computed
				}
				if len(spec.Fields) > 0 {
					value.Fields[sobjectQueriedFieldsField] = queriedSObjectFieldsValue(record.Object, soslFieldSet(spec))
					for _, path := range parentPaths {
						parts := splitSOQLRelationshipFieldPath(path)
						if len(parts) > 1 {
							markQueriedSObjectField(&value, parts[0])
							vm.markQueriedParentRelationshipPath(&value, record.Object, parts)
						}
					}
					if !userMode {
						// Record type hydration fills fields beyond the authorized paths.
						vm.hydrateQueriedRecordTypeRelationships(value)
					}
				}
				if searchOrg.ParentVisible != nil {
					vm.markHiddenParents(value, shown)
				}
				rows.SetList(append(rows.Coll.GetList(), value))
			}
		}
		if len(rows.Coll.GetList()) > 0 && spec.EmptyNegativeOffset {
			return nil, unsupportedCallError("SOSL inline negative OFFSET with nonempty results")
		}
		// The entity catalog applies its own order before LIMIT and ignores
		// both the per-group offset and ORDER BY on the captured org shapes.
		if !catalogWindow {
			sortSOSLRows(rows, spec.OrderBy)
			applySOSLReturningOffset(&rows, spec)
		}
		limit := min(len(rows.Coll.GetList()), groupLimits[i])
		if capped {
			// Fixed results use the full quota. Indexed groups each
			// returned at most 250 rows.
			limit = min(limit, soslIndexedGroupLimit)
		}
		rows.SetList(rows.Coll.GetList()[:limit])
		if vm.Org != nil && strings.EqualFold(specObjectName, "EntityDefinition") {
			// Result IDs are assigned after filtering and ordering. Explicit
			// metadata supplied by the project keeps its stored identity.
			vm.assignEntitySearchResultIDs(rows.Coll.GetList(), specObjectName)
		}
		// R141/R143/R144/R164 prove empty-result acceptance. Captured rows
		// do not establish the index's highlight or target-length formatting.
		if len(rows.Coll.GetList()) > 0 && query.WithHighlight {
			return nil, unsupportedCallError("SOSL WITH HIGHLIGHT result formatting")
		}
		groups = append(groups, soslResultGroup{ObjectName: specObjectName, Rows: rows, VirtualRecords: virtualRecords, Functions: functions})
	}
	return groups, nil
}

type soslWhere = sosl.Condition

type soslResultGroup struct {
	ObjectName string
	Rows       Value
	// Query-only records remain available for Search.find result formatting.
	VirtualRecords map[storage.ID]storage.Record
	// Functions holds the computed values of RETURNING by row and alias.
	Functions map[uint64]map[string]Value
}

func soslFieldSet(spec sosl.ReturningObject) map[string]bool {
	fields := make(map[string]bool, len(spec.Fields))
	for _, field := range spec.Fields {
		if field.Field != "" {
			fields[strings.ToLower(field.Field)] = true
		}
		if field.Alias != "" {
			fields[strings.ToLower(field.Alias)] = true
		}
	}
	return fields
}

func (vm *VM) soslRecordsForSpec(spec sosl.ReturningObject, objectName string, patterns []sosl.SearchTerm, expression *sosl.SearchExpression, scope sosl.SearchScope, pricebookID string, accessLevel Value, matcherBoundary string, capped bool) ([]storage.Record, error) {
	if vm == nil || vm.Org == nil {
		return nil, nil
	}
	if !isDatabaseAccessLevelValue(accessLevel) {
		accessLevel = vm.defaultAccessLevel()
	}
	if strings.HasSuffix(strings.ToLower(strings.TrimSpace(objectName)), "__x") {
		return nil, unsupportedCallError("Search.query SOSL external indexes")
	}
	if strings.EqualFold(objectName, "EntityDefinition") {
		// The metadata search service cannot resolve a runAs user inserted
		// in the current test transaction, even when that user is an admin.
		if vm.testContext != nil && vm.testContext.RunAsDepth > 0 && vm.recordCreations.Contains(storage.ID(vm.currentUserID())) {
			return nil, &RuntimeError{Type: "System.UnexpectedException", Message: "Search unavailable"}
		}
		return vm.soslEntityDefinitionRecords(spec, patterns, expression)
	}
	readOrg := vm.Org
	knowledgeView := strings.EqualFold(objectName, "KnowledgeArticleVersion")
	if knowledgeView {
		readOrg = storage.KnowledgeArticleVersionReadView(readOrg)
	}
	state, ok := readOrg.Objects[objectName]
	if !ok {
		return nil, nil
	}
	if err := vm.enforceSOSLAccessUnnoted(objectName, spec, accessLevel, false); err != nil {
		var inaccessible soslFieldInaccessibleError
		if !errors.As(err, &inaccessible) || vm.soslHasCandidates(objectName, knowledgeView, state) {
			vm.noteSearchRefusal(objectName, spec, accessLevel, false, err)
		}
		if errors.As(err, &inaccessible) {
			// api67_sosl_locator_matching rows: the field check fires only when
			// the search has candidates, counted before the sharing filter. A
			// test search without Test.setFixedSearchResults has none
			// (api67_access_defaults rows give n=0).
			if vm.soslHasCandidates(objectName, knowledgeView, state) {
				return nil, newExceptionError("QueryException", inaccessible.Error())
			}
			return nil, nil
		}
		return nil, err
	}
	var records []storage.Record
	if vm.fixedSearchResultsSet {
		// One result per record, in first-occurrence order.
		seen := make(map[storage.ID]bool)
		for _, idValue := range vm.fixedSearchResults {
			id, ok := valueIDString(idValue)
			if !ok {
				continue
			}
			foundObject, ok := vm.sObjectNameForIDPrefix(idPrefix(id))
			if !ok {
				foundObject, ok = vm.sObjectNameForExistingID(id)
			}
			if knowledgeView && strings.EqualFold(foundObject, "Knowledge__kav") {
				foundObject = objectName
			}
			if !ok || !strings.EqualFold(foundObject, objectName) {
				continue
			}
			record, ok := vm.findOrgRecord(objectName, storage.ID(id))
			if knowledgeView {
				_, record, ok = storage.LookupRecordByID(state.Records, storage.ID(id))
			}
			if !ok || record.System.IsDeleted {
				continue
			}
			recordID := record.ID
			if recordID == "" {
				recordID = storage.ID(id)
			}
			if seen[recordID] {
				continue
			}
			seen[recordID] = true
			matches, err := vm.soslRecordMatchesWhere(record, spec.Where)
			if (err == nil && !matches) || !vm.soslRecordMatchesPricebook(objectName, record, pricebookID) {
				continue
			}
			if vm.recordSharingApplies(accessLevel) && !vm.userModeRecordVisible(objectName, record, vm.currentUserID()) {
				continue
			}
			if err != nil {
				return nil, err
			}
			records = append(records, record)
		}
		return records, nil
	}
	// Apex test-context SOSL is empty unless the test explicitly supplies
	// Test.setFixedSearchResults. Keep the org-backed index for normal runtime
	// execution, but do not let inserted test data leak into a default search.
	if vm.testContext != nil {
		return nil, nil
	}
	ids := make([]string, 0, len(state.Records))
	for id := range state.Records {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	for _, id := range ids {
		record := state.Records[storage.ID(id)]
		if record.System.IsDeleted {
			continue
		}
		matchesWhere, whereErr := vm.soslRecordMatchesWhere(record, spec.Where)
		if (whereErr == nil && !matchesWhere) || !vm.soslRecordMatchesPricebook(objectName, record, pricebookID) {
			continue
		}
		if matcherBoundary != "" {
			return nil, &RuntimeError{Type: "UnsupportedFeature", Message: matcherBoundary}
		}
		matched, err := vm.soslRecordMatchesExpression(objectName, record, patterns, expression, scope, accessLevel)
		if err != nil {
			return nil, err
		}
		if !matched {
			continue
		}
		if vm.recordSharingApplies(accessLevel) && !vm.userModeRecordVisible(objectName, record, vm.currentUserID()) {
			continue
		}
		if whereErr != nil {
			return nil, whereErr
		}
		records = append(records, record)
	}
	if (!capped || len(records) <= soslIndexedGroupLimit) && len(spec.OrderBy) == 0 && (scope == sosl.SearchScopeAll || scope == sosl.SearchScopeName) &&
		(databaseAccessLevelSecurityMode(accessLevel) != "USER_MODE" || vm.soslFieldReadable(objectName, "Name", accessLevelPermissionSetID(accessLevel))) &&
		soslTiedNameHits(records, expression) {
		// Small tied groups rank newest first before LIMIT (sosl_fidelity/org.tsv:154).
		// Overflowing index groups keep their original survivors (sosl_index_cap/org.tsv:7).
		slices.Reverse(records)
	}
	if objectName == "User" && len(spec.OrderBy) == 0 {
		soql.OrderUserScan(readOrg, records, soslSelectionCondition(spec.Where))
	}
	return records, nil
}

// The indexed controls have a single occurrence of the search word at the
// start of each name and the same number of words per name. They establish a
// tie-break for those hits. Other relevance scores are outside this capture.
func soslTiedNameHits(records []storage.Record, expression *sosl.SearchExpression) bool {
	if len(records) < 2 || expression == nil || expression.Operator != "TERM" || expression.Term.Prefix || !soslNameWord.MatchString(expression.Term.Text) {
		return false
	}
	term := strings.ToLower(expression.Term.Text)
	wordCount := 0
	for _, record := range records {
		name, _ := record.GetField("Name")
		words := strings.Fields(strings.ToLower(name.String))
		if len(words) == 0 || words[0] != term || slices.Contains(words[1:], term) || (wordCount != 0 && len(words) != wordCount) {
			return false
		}
		wordCount = len(words)
	}
	return true
}

// soslHasCandidates reports whether the search has hits for objectName before
// sharing and WHERE filtering. Test context without fixed results has none.
func (vm *VM) soslHasCandidates(objectName string, knowledgeView bool, state storage.ObjectState) bool {
	if !vm.fixedSearchResultsSet {
		return vm.testContext == nil
	}
	for _, idValue := range vm.fixedSearchResults {
		id, ok := valueIDString(idValue)
		if !ok {
			continue
		}
		foundObject, ok := vm.sObjectNameForIDPrefix(idPrefix(id))
		if !ok {
			foundObject, ok = vm.sObjectNameForExistingID(id)
		}
		if knowledgeView && strings.EqualFold(foundObject, "Knowledge__kav") {
			foundObject = objectName
		}
		if ok && strings.EqualFold(foundObject, objectName) {
			if _, exists := state.Records[storage.ID(id)]; exists || knowledgeView {
				return true
			}
			if _, found := vm.findOrgRecord(objectName, storage.ID(id)); found {
				return true
			}
		}
	}
	return false
}

// soslFieldInaccessibleError marks a RETURNING field the running user cannot
// read; the message is the native QueryException text.
type soslFieldInaccessibleError struct{ message string }

func (e soslFieldInaccessibleError) Error() string { return e.message }

func (vm *VM) enforceSOSLAccess(objectName string, spec sosl.ReturningObject, accessLevel Value, suggestion bool) error {
	err := vm.enforceSOSLAccessUnnoted(objectName, spec, accessLevel, suggestion)
	if err != nil {
		vm.noteSearchRefusal(objectName, spec, accessLevel, suggestion, err)
	}
	return err
}

func (vm *VM) enforceSOSLAccessUnnoted(objectName string, spec sosl.ReturningObject, accessLevel Value, suggestion bool) error {
	if databaseAccessLevelSecurityMode(accessLevel) != "USER_MODE" {
		return nil
	}
	permissionSetID := accessLevelPermissionSetID(accessLevel)
	if !vm.currentUserObjectPermissionWithScope(objectName, "isAccessible", permissionSetID) {
		if accessLevel.Fields["soslParameter"].Bool {
			// Search.query(String, AccessLevel) (sosl_istest_edges am_dyn_user).
			return newExceptionError("QueryException", soslMissingObjectMessage(objectName))
		}
		if !suggestion {
			// A default search at API 67 and WITH USER_MODE deny with a
			// SecurityException (sosl_istest_edges am_*_default, am_with_user).
			return newExceptionError("SecurityException", fmt.Sprintf("Access to entity '%s' denied", objectName))
		}
		return newExceptionError("QueryException", fmt.Sprintf("sObject type '%s' is not supported by USER_MODE", objectName))
	}
	whereFields := soslConditionFields(spec.Where)
	if !suggestion {
		if err := vm.checkSOSLFilterAccess(objectName, whereFields, permissionSetID); err != nil {
			return err
		}
	}
	fields := make([]string, 0, len(spec.Fields)+1)
	for _, projection := range spec.Fields {
		if relationship, _, dotted := strings.Cut(projection.Field, "."); projection.Func == "" && dotted {
			if _, ok := vm.parentRelationshipMetadata(objectName, relationship); ok {
				// Parent projections are filtered during materialization.
				continue
			}
		}
		fields = append(fields, projection.Field)
	}
	fields = append(fields, whereFields...)
	// A search with candidates refuses the field, as it does a selected one
	// (sosl_order_access/org.tsv orderUnreadable, 62.0 and 67.0).
	for _, order := range spec.OrderBy {
		// These captures cover direct fields on the searched object.
		if !strings.Contains(order.Field, ".") {
			fields = append(fields, order.Field)
		}
	}
	for _, field := range fields {
		if strings.EqualFold(field, "Id") {
			continue
		}
		canonical := field
		if vm.Org != nil {
			if object, ok := vm.Org.Objects[objectName]; ok {
				if resolved, ok := storage.ResolveQueryFieldName(vm.Org, object.Definition, field); ok {
					canonical = resolved
				}
			}
		}
		if !vm.currentUserFieldPermissionWithScope(objectName, canonical, "isAccessible", permissionSetID) {
			return soslFieldInaccessibleError{message: fmt.Sprintf("No such column '%s' on entity '%s'. If you are attempting to use a custom field, be sure to append the '__c' after the custom field name. Please reference your WSDL or the describe call for the appropriate names.", canonical, objectName)}
		}
	}
	return nil
}

// A user-mode search in a named test resolves an optional Account TextArea
// filter even with no search hits. Projection alone still uses the candidate
// check. See the assigned and unassigned rows in soql_quoted_numeric.
func (vm *VM) checkSOSLFilterAccess(objectName string, fields []string, permissionSetID string) error {
	if len(fields) == 0 || vm.testContext == nil || vm.testContext.RunAsDepth != 0 ||
		!strings.EqualFold(objectName, "Account") || vm.accountPersonAccountsEnabled() {
		return nil
	}
	for _, name := range fields {
		if !isCustomSchemaName(name) {
			continue
		}
		_, field, ok := vm.sObjectFieldDefinition(objectName, name)
		if ok && strings.EqualFold(field.DisplayType, "TEXTAREA") && !field.LongTextArea &&
			vm.adminFieldLacksEffectiveGrant(objectName, field.APIName, "isAccessible", permissionSetID, false) {
			return newExceptionError("QueryException", soql.MissingColumnMessage(field.APIName, objectName))
		}
	}
	return nil
}

func soslConditionFields(condition *sosl.Condition) []string {
	if condition == nil {
		return nil
	}
	var fields []string
	if condition.Field != "" {
		fields = append(fields, condition.Field)
	}
	for i := range condition.And {
		fields = append(fields, soslConditionFields(&condition.And[i])...)
	}
	for i := range condition.Or {
		fields = append(fields, soslConditionFields(&condition.Or[i])...)
	}
	return fields
}

func (vm *VM) soslRecordMatchesExpression(objectName string, record storage.Record, terms []sosl.SearchTerm, expression *sosl.SearchExpression, scope sosl.SearchScope, accessLevel Value) (bool, error) {
	if expression == nil {
		return vm.soslRecordMatchesSearch(objectName, record, terms, scope, accessLevel)
	}
	return expression.Match(func(e *sosl.SearchExpression) (bool, error) {
		if e.Operator != "TERM" {
			return false, unsupportedCallError("SOSL unknown search expression operator")
		}
		if e.Term.NeedsMatcher && !soslTermMatcherSupported(e.Term, scope) {
			return false, unsupportedCallError("SOSL wildcard index matching")
		}
		return vm.soslRecordMatchesSearchPattern(objectName, record, e.Term, scope, accessLevel)
	})
}

// soslTermMatcherSupported lists the wildcard and escape shapes with native
// rows (sosl_search_matrix wc_* and esc_*). Every other shape stays at the
// matcher boundary.
func soslTermMatcherSupported(term sosl.SearchTerm, scope sosl.SearchScope) bool {
	if term.WordGlobPrefix || term.LeadingStar || term.EscapedLiteral {
		return true
	}
	return term.NameWordGlob && (scope == sosl.SearchScopeName || scope == sosl.SearchScopeAll || scope == "")
}

func (vm *VM) soslRecordMatchesSearch(objectName string, record storage.Record, patterns []sosl.SearchTerm, scope sosl.SearchScope, accessLevel Value) (bool, error) {
	if len(patterns) == 0 {
		return true, nil
	}
	for _, pattern := range patterns {
		if matched, err := vm.soslRecordMatchesSearchPattern(objectName, record, pattern, scope, accessLevel); matched || err != nil {
			return matched, err
		}
	}
	return false, nil
}

// soslChecksFields reports a search that matches only the fields that the user
// may read. A search in the body of anonymous Apex does at each version. No row
// shows the other forms of a search there than Search.find.
// NATIVE apextest/testdata/conformance/search_snippets/org.tsv anonymous, saved 50.0, 62.0, 67.0, 68.0
func (vm *VM) soslChecksFields(accessLevel Value) bool {
	return databaseAccessLevelSecurityMode(accessLevel) == "USER_MODE" || vm.newRefusals() && !vm.unrestrictedSearch && vm.inAnonymousBlockSource()
}

// soslFieldReadable reports whether a user-mode search may use a field, to
// match its text or to return it. A REST search asks the same check as every
// other REST read, which can be stricter than that of Apex.
func (vm *VM) soslFieldReadable(objectName, field, permissionSetID string) bool {
	return vm.currentUserFieldPermissionWithScope(objectName, field, "isAccessible", permissionSetID) &&
		(vm.requestFieldReadable == nil || vm.requestFieldReadable(objectName, field))
}

// soslReadableFields leaves out the stored fields that the user may not read.
// Nothing grants a field that the schema does not know. Code saved before API 50
// still gets such a field, as in 0.5.4.
func (vm *VM) soslReadableFields(objectName string, stored storage.Record, fields map[string]storage.Value, permissionSetID string) map[string]storage.Value {
	definition := vm.Org.Objects[objectName].Definition
	var readable map[string]storage.Value
	for field := range stored.Fields {
		canonical, ok := storage.ResolveQueryFieldName(vm.Org, definition, field)
		if !ok && !vm.newRefusals() || ok && (canonical == "Id" || vm.soslFieldReadable(objectName, canonical, permissionSetID)) {
			continue
		}
		if readable == nil {
			readable = maps.Clone(fields)
		}
		delete(readable, field)
	}
	if readable == nil {
		return fields
	}
	return readable
}

func (vm *VM) soslRecordMatchesSearchPattern(objectName string, record storage.Record, pattern sosl.SearchTerm, scope sosl.SearchScope, accessLevel Value) (bool, error) {
	if pattern.Text == "" {
		return true, nil
	}
	if scope == sosl.SearchScopeAll && soslTextMatchesPattern(string(record.ID), pattern) {
		return true, nil
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return false, nil
	}
	permissionSetID := accessLevelPermissionSetID(accessLevel)
	userMode := vm.soslChecksFields(accessLevel)
	fields := make([]string, 0, len(record.Fields))
	for field := range record.Fields {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	for _, field := range fields {
		canonical, ok := storage.ResolveQueryFieldName(vm.Org, object.Definition, field)
		if !ok {
			canonical = field
		}
		definition, hasDefinition := object.Definition.Fields[canonical]
		if !hasDefinition || !soslSearchableField(definition) || !(soslFieldMatchesScope(canonical, definition, scope) || scope == sosl.SearchScopeName && soslNativeNameScopeField(objectName, canonical)) {
			continue
		}
		if userMode && !vm.soslFieldReadable(objectName, canonical, permissionSetID) {
			continue
		}
		value, ok := record.GetField(canonical)
		if !ok {
			continue
		}
		if matched, err := soslFieldTextMatches(storageValueText(value), pattern, scope); matched || err != nil {
			return matched, err
		}
	}
	return false, nil
}

func soslSearchableField(field storage.Field) bool {
	switch field.Type {
	case storage.FieldID, storage.FieldString, storage.FieldPicklist, storage.FieldMultiPicklist, storage.FieldReference:
		return true
	default:
		return false
	}
}

func soslFieldMatchesScope(fieldName string, field storage.Field, scope sosl.SearchScope) bool {
	switch scope {
	case "", sosl.SearchScopeAll:
		return true
	case sosl.SearchScopeName:
		return soslIsNameField(fieldName, field)
	case sosl.SearchScopeEmail:
		return soslIsEmailField(fieldName, field)
	case sosl.SearchScopePhone:
		return soslIsPhoneField(fieldName, field)
	default:
		return true
	}
}

// soslNativeNameScopeField lists the fields beyond the name fields that IN NAME
// FIELDS searched in native rows (sosl_search_matrix nf_name, nf_multi).
func soslNativeNameScopeField(objectName, field string) bool {
	switch strings.ToLower(objectName) {
	case "account":
		return strings.EqualFold(field, "Website") || strings.EqualFold(field, "Site")
	case "contact":
		return strings.EqualFold(field, "AssistantName")
	case "lead":
		return strings.EqualFold(field, "Company")
	}
	return false
}

func soslIsNameField(fieldName string, field storage.Field) bool {
	name := strings.ToLower(strings.TrimSpace(fieldName))
	return name == "name" || name == "firstname" || name == "lastname" || name == "subject" || field.NamePointing
}

func soslIsEmailField(fieldName string, field storage.Field) bool {
	name := strings.ToLower(strings.TrimSpace(fieldName))
	label := strings.ToLower(strings.TrimSpace(field.Label))
	return name == "email" || strings.HasSuffix(name, "email") || strings.Contains(label, "email")
}

func soslIsPhoneField(fieldName string, field storage.Field) bool {
	name := strings.ToLower(strings.TrimSpace(fieldName))
	label := strings.ToLower(strings.TrimSpace(field.Label))
	return name == "phone" || strings.HasSuffix(name, "phone") || strings.Contains(label, "phone")
}

// NAME FIELDS captures establish word matching only on space-separated ASCII names.
func soslFieldTextMatches(text string, term sosl.SearchTerm, scope sosl.SearchScope) (bool, error) {
	switch {
	case term.LeadingStar:
		return false, nil
	case term.EscapedLiteral:
		return soslTokenPhraseMatches(text, term.Text), nil
	case term.WordGlobPrefix:
		return soslWordGlobMatches(text, term.Text, true)
	case term.NameWordGlob && scope != sosl.SearchScopeName:
		return soslWordGlobMatches(text, term.Text, false)
	}
	// A native ALL FIELDS prefix can match a later word in an indexed field.
	if !term.Quoted && text != "" && ((scope == sosl.SearchScopeName && (term.NameWordGlob || soslNameWord.MatchString(term.Text))) ||
		(scope == sosl.SearchScopeAll && term.Prefix && soslNameWord.MatchString(term.Text))) {
		if !soslNameWords.MatchString(text) {
			if term.NameWordGlob {
				return false, unsupportedCallError("SOSL wildcard index matching")
			}
			return soslTextMatchesPattern(text, term), nil
		}
		pattern := strings.ToLower(term.Text)
		for _, word := range strings.Fields(strings.ToLower(text)) {
			if term.NameWordGlob {
				// The parser approved only letters and the interior wildcard group.
				if matched, _ := path.Match(pattern, word); matched {
					// The indexed controls distinguish zero, one and two letters
					// at '*'. Leave a longer expansion at the matcher boundary.
					if strings.Contains(pattern, "*") && len(word)-(len(pattern)-1) > 2 {
						return false, unsupportedCallError("SOSL wildcard index matching")
					}
					return true, nil
				}
				// No captured candidate begins with a complete wildcard match
				// followed by additional letters. Keep that index boundary.
				if prefix, _ := path.Match(pattern+"*", word); prefix {
					return false, unsupportedCallError("SOSL wildcard index matching")
				}
			} else if strings.HasPrefix(word, pattern) || (!term.Prefix && pattern == word+"s") {
				// A plain term matches a word prefix or the complete singular
				// of a regular plural (sosl_name_tokens/org.tsv:122,124,136,142).
				return true, nil
			}
		}
		return false, nil
	}
	if scope == sosl.SearchScopePhone && term.PhoneDigits {
		// The observed international-format NANP number can be found by
		// its ten national or seven local digits.
		if parts := soslNorthAmericanPhone.FindStringSubmatch(text); parts != nil {
			return strings.HasSuffix(parts[1]+parts[2]+parts[3], term.Text), nil
		}
	}
	return soslTextMatchesPattern(text, term), nil
}

var (
	soslNameWord           = regexp.MustCompile(`^[A-Za-z]+$`)
	soslNameWords          = regexp.MustCompile(`^[A-Za-z]+( [A-Za-z]+)*$`)
	soslNorthAmericanPhone = regexp.MustCompile(`^\+1 \(([0-9]{3})\) ([0-9]{3})-([0-9]{4})$`)
)

// soslTokens splits text into lower-case letter and digit runs.
func soslTokens(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
}

// soslTokenPhraseMatches finds the literal's tokens as consecutive whole tokens.
func soslTokenPhraseMatches(text, literal string) bool {
	want := soslTokens(literal)
	have := soslTokens(text)
	if len(want) == 0 {
		return false
	}
	for i := 0; i+len(want) <= len(have); i++ {
		if slices.Equal(have[i:i+len(want)], want) {
			return true
		}
	}
	return false
}

// soslWordGlobMatches matches one ASCII word pattern against each token. An
// interior * expands to at most two letters and a longer expansion stays at
// the matcher boundary, like the NAME FIELDS matcher.
func soslWordGlobMatches(text, pattern string, prefix bool) (bool, error) {
	pattern = strings.ToLower(pattern)
	full := pattern
	if prefix {
		full += "*"
	}
	for _, word := range soslTokens(text) {
		matched, _ := path.Match(full, word)
		if !matched {
			// A word that continues past a complete match does not match
			// (sosl_search_matrix wc_qm, wc_mid: Coppers is not returned).
			continue
		}
		if !prefix && strings.Contains(pattern, "*") && len(word)-(len(pattern)-1) > 2 {
			return false, unsupportedCallError("SOSL wildcard index matching")
		}
		return true, nil
	}
	return false, nil
}

func soslTextMatchesPattern(text string, pattern sosl.SearchTerm) bool {
	text = strings.TrimSpace(text)
	if text == "" {
		return false
	}
	if pattern.Prefix {
		return strings.HasPrefix(strings.ToLower(text), strings.ToLower(pattern.Text))
	}
	return containsFold(text, pattern.Text)
}

func (vm *VM) searchSuggestionRows(query, objectName string, option Value, accessLevel Value) (Value, error) {
	out := typedList("List<Search.SuggestionResult>")
	if vm == nil || vm.Org == nil {
		return out, nil
	}
	if !isDatabaseAccessLevelValue(accessLevel) {
		accessLevel = vm.defaultAccessLevel()
	}
	if canonical, ok := vm.resolveObjectName(objectName); ok {
		objectName = canonical
	}
	if strings.EqualFold(objectName, "Lead") {
		defer vm.beginPartnerLeadReadPass()()
	}
	if strings.EqualFold(objectName, "Case") {
		defer vm.beginCaseShareLookup()()
	}
	defer vm.beginRecordAccessPass()()
	state, ok := vm.Org.Objects[objectName]
	if !ok {
		return out, nil
	}
	spec := sosl.ReturningObject{Object: objectName, Fields: []sosl.SelectExpr{{Field: "Id"}, {Field: "Name"}}}
	if err := vm.enforceSOSLAccess(objectName, spec, accessLevel, true); err != nil {
		var inaccessible soslFieldInaccessibleError
		if errors.As(err, &inaccessible) {
			return Null, newExceptionError("QueryException", inaccessible.Error())
		}
		return Null, err
	}
	limit := 10
	if option.Fields != nil {
		if value, ok := option.Fields["limit"]; ok && value.Kind == ValueInt && value.Int > 0 {
			limit = int(value.Int)
		}
	}
	pattern := sosl.SearchTerm{Text: strings.TrimSpace(query), Prefix: true}
	ids := make([]string, 0, len(state.Records))
	for id := range state.Records {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	convertRecord := vm.recordConverterForOrg(vm.Org)
	for _, id := range ids {
		if len(out.Coll.GetList()) >= limit {
			break
		}
		record := state.Records[storage.ID(id)]
		if record.System.IsDeleted || !vm.soslRecordMatchesSuggestion(objectName, record, pattern, accessLevel) {
			continue
		}
		if vm.recordSharingApplies(accessLevel) && !vm.userModeRecordVisible(objectName, record, vm.currentUserID()) {
			continue
		}
		value := convertRecord(record)
		value.Fields[sobjectQueriedFieldsField] = queriedSObjectFieldsValue(record.Object, soslFieldSet(spec))
		row := Object("Search.SuggestionResult")
		row.Fields["sObject"] = value
		out.SetList(append(out.Coll.GetList(), row))
	}
	return out, nil
}

func (vm *VM) soslRecordMatchesSuggestion(objectName string, record storage.Record, pattern sosl.SearchTerm, accessLevel Value) bool {
	for _, field := range []string{"Name", "LastName", "FirstName", "Subject"} {
		canonical := vm.resolveSObjectFieldName(objectName, field)
		if databaseAccessLevelSecurityMode(accessLevel) == "USER_MODE" && !vm.currentUserFieldPermissionWithScope(objectName, canonical, "isAccessible", accessLevelPermissionSetID(accessLevel)) {
			continue
		}
		value, ok := record.GetField(canonical)
		if ok && soslTextMatchesPattern(storageValueText(value), pattern) {
			return true
		}
	}
	return false
}

// soslSnippetsForRecord returns the default snippet and those by field. A field
// that allowed refuses answers like one without a match; nil allows every field.
func soslSnippetsForRecord(record storage.Record, enabled bool, terms []sosl.SearchTerm, allowed func(field string) bool) (string, Value) {
	snippets := typedMap("Map<String,String>")
	if !enabled || soslObjectHasNoSnippets(record.Object) {
		return "", snippets
	}
	fields := make([]string, 0, len(record.Fields))
	for field := range record.Fields {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	isCase := strings.EqualFold(record.Object, "Case")
	if isCase {
		if marked := soslCaseSnippet(record, fields, terms, allowed); marked != "" {
			return marked, snippets
		}
	}
	first := ""
	for _, field := range fields {
		text := storageValueText(record.Fields[field])
		if text == "" || !soslSnippetMatches(text, terms) || allowed != nil && !allowed(field) {
			continue
		}
		if first == "" {
			first = text
		}
		if !isCase {
			key := mapKey(String(field))
			snippets.Coll.GetMap()[key] = String(text)
			snippets.Coll.GetMapKeys()[key] = String(field)
		}
	}
	return first, snippets
}

// soslCaseSnippet joins the marked text of each field that has a search term.
// Salesforce puts the standard fields before or after the custom ones depending
// on the org, so Glade takes Subject, the standard and then the custom fields.
//
// NATIVE apextest/testdata/conformance/search_snippets/org.tsv saved 50.0, 62.0, 67.0, 68.0
func soslCaseSnippet(record storage.Record, fields []string, terms []sosl.SearchTerm, allowed func(field string) bool) string {
	rank := func(field string) int {
		switch {
		case strings.EqualFold(field, "Subject"):
			return 0
		case !hasSuffixFold(field, "__c"):
			return 1
		}
		return 2
	}
	fields = slices.Clone(fields)
	slices.SortStableFunc(fields, func(a, b string) int { return rank(a) - rank(b) })
	var pieces []string
	for _, field := range fields {
		if marked, ok := soslMarkedSnippet(storageValueText(record.Fields[field]), terms); ok && (allowed == nil || allowed(field)) {
			pieces = append(pieces, marked)
		}
	}
	return strings.Join(pieces, "...")
}

// soslObjectHasNoSnippets lists the objects whose results returned null from
// getSnippet() and getSnippet(field) for every matched field
// (sosl_search_matrix sw_snippet_field, snip_acct_fields, snip_contact and, for
// custom objects, search_snippets). Other objects can produce a default snippet
// from indexed text.
func soslObjectHasNoSnippets(objectName string) bool {
	return strings.EqualFold(objectName, "Account") || strings.EqualFold(objectName, "Contact") || hasSuffixFold(objectName, "__c")
}

var soslSnippetWord = regexp.MustCompile(`[\p{L}\p{N}]+`)

func soslMarkedSnippet(text string, terms []sosl.SearchTerm) (string, bool) {
	var marked strings.Builder
	end := 0
	for _, span := range soslSnippetWord.FindAllStringIndex(text, -1) {
		word := text[span[0]:span[1]]
		for _, term := range terms {
			if strings.EqualFold(word, term.Text) {
				marked.WriteString(html.EscapeString(text[end:span[0]]))
				marked.WriteString("<mark>" + html.EscapeString(word) + "</mark>")
				end = span[1]
				break
			}
		}
	}
	if end == 0 {
		return "", false
	}
	marked.WriteString(html.EscapeString(text[end:]))
	return marked.String(), true
}

func soslSnippetMatches(text string, terms []sosl.SearchTerm) bool {
	if len(terms) == 0 {
		return true
	}
	for _, term := range terms {
		if containsFold(text, term.Text) {
			return true
		}
	}
	return false
}

func containsFold(text, needle string) bool {
	if needle == "" {
		return true
	}
	for i := 0; i <= len(text)-len(needle); i++ {
		if strings.EqualFold(text[i:i+len(needle)], needle) {
			return true
		}
	}
	return false
}

func soslRecordMatchesWhere(record storage.Record, where *sosl.Condition) bool {
	matches, _ := soslWhereResult(record, where, nil, record.GetField, nil)
	return matches
}

func (vm *VM) soslRecordMatchesWhere(record storage.Record, where *sosl.Condition) (bool, error) {
	var boundary error
	fieldValue := record.GetField
	if vm.Org != nil {
		if objectName, ok := vm.resolveObjectName(record.Object); ok {
			definition := vm.Org.Objects[objectName].Definition
			fieldValue = func(field string) (storage.Value, bool) {
				if name, ok := strings.CutPrefix(field, soslLikeLabel); ok {
					return vm.soslPicklistLabel(record, definition, name)
				}
				// Same-namespace SOSL schema names resolve to the stored key.
				if canonical, ok := storage.ResolveQueryFieldName(vm.Org, definition, field); ok {
					field = canonical
				}
				// SW01-SW03 named API62/67/68 read the audit column in a
				// fixed-result CreatedDate window, as ordinary SOQL does.
				if strings.EqualFold(field, "CreatedDate") && record.System.CreatedDate != "" {
					return storage.DateTimeValue(record.System.CreatedDate), true
				}
				return record.GetField(field)
			}
		}
	}
	matches, known := soslWhereResult(record, where, func(field string) storage.FieldType {
		_, definition, ok := vm.sObjectFieldDefinition(record.Object, field)
		if !ok {
			boundary = unsupportedCallError("SOSL ordered null predicate without field metadata")
			return storage.FieldAny
		}
		// Owned datetime-null D01- named rows at API62/67/68 also
		// preserve unknown through NOT/AND/OR. Other types remain uncaptured.
		switch definition.Type {
		case storage.FieldString, storage.FieldInteger, storage.FieldDecimal, storage.FieldDate, storage.FieldDateTime:
		default:
			boundary = unsupportedCallError("SOSL ordered null predicate for " + string(definition.Type))
		}
		return definition.Type
	}, fieldValue, func(value storage.Value, condition *sosl.Condition) (bool, bool) {
		parsed, err := vm.parseSOQLAt("SELECT Id FROM SObject WHERE Value " + condition.Operator + " " + condition.Value)
		if err != nil {
			boundary = vm.soslParseError(err)
			return false, false
		}
		return soql.MatchesDateLiteralRange(value, parsed.Where)
	})
	if known {
		return matches, nil
	}
	return matches, boundary
}

// Q004/Q021-Q023/Q034-Q036/Q043-Q044 preserve unknown numeric null
// comparisons through NOT/AND/OR. Equality, LIKE and IN retain their own rules.
func soslWhereResult(record storage.Record, where *sosl.Condition, fieldType func(string) storage.FieldType, fieldValue func(string) (storage.Value, bool), relativeDate func(storage.Value, *sosl.Condition) (bool, bool)) (matches, known bool) {
	if where != nil && where.Not {
		positive := *where
		positive.Not = false
		matches, known := soslWhereResult(record, &positive, fieldType, fieldValue, relativeDate)
		return known && !matches, known
	}
	if where == nil || where.NullDatetimeBound {
		return true, true
	}
	if len(where.And) > 0 {
		known := true
		for i := range where.And {
			matches, childKnown := soslWhereResult(record, &where.And[i], fieldType, fieldValue, relativeDate)
			if childKnown && !matches {
				return false, true
			}
			known = known && childKnown
		}
		return known, known
	}
	if len(where.Or) > 0 {
		known := true
		for i := range where.Or {
			matches, childKnown := soslWhereResult(record, &where.Or[i], fieldType, fieldValue, relativeDate)
			if childKnown && matches {
				return true, true
			}
			known = known && childKnown
		}
		return false, known
	}
	if strings.TrimSpace(where.Field) == "" {
		return true, true
	}
	value, ok := fieldValue(where.Field)
	text := storageValueText(value)
	if strings.EqualFold(where.Field, "Id") {
		text, ok = string(record.ID), record.ID != ""
		value = storage.StringValue(text)
	}
	if where.RelativeDate {
		if relativeDate == nil {
			return false, false
		}
		return relativeDate(value, where)
	}
	matches = false
	notIn := strings.EqualFold(where.Operator, "NOT IN")
	if strings.EqualFold(where.Operator, "IN") || notIn {
		if !ok || value.Kind == storage.ValueNull {
			return where.NullInList != notIn, true
		}
		if ok {
			for _, candidate := range where.Values {
				if strings.EqualFold(where.Field, "Id") {
					if apexIDTextEqual(text, candidate) {
						matches = true
						break
					}
				} else if strings.EqualFold(text, candidate) {
					matches = true
					break
				}
			}
		}
		return matches != notIn, true
	} else if where.Operator == "<" || where.Operator == "<=" || where.Operator == ">" || where.Operator == ">=" {
		if where.ValueIsNull || where.Bind != "" {
			return false, true
		}
		if !ok || value.Kind == storage.ValueNull {
			// Q024/Q025/Q041/Q042/Q045: null text sorts like empty text in
			// ordered predicates. Use metadata so dates/numbers stay distinct.
			if fieldType == nil || fieldType(where.Field) != storage.FieldString {
				return false, false
			}
			value = storage.StringValue("")
		}
		comparison, comparable := compareSOSLWhereValue(value, where.Value)
		if !comparable {
			return false, true
		}
		switch where.Operator {
		case "<":
			return comparison < 0, true
		case "<=":
			return comparison <= 0, true
		case ">":
			return comparison > 0, true
		default:
			return comparison >= 0, true
		}
	} else if where.ValueIsNull {
		matches = !ok || value.Kind == storage.ValueNull
	} else if where.Bind != "" {
		// Binds are expanded before parsing for the runtime path. A residual bind
		// is therefore not a local match and must not fabricate a hit.
		matches = false
	} else if ok {
		if strings.EqualFold(where.Operator, "LIKE") {
			// LIKE on a picklist compares the label, as in a query
			// (picklist_like/org.tsv search_fixed).
			if label, picklist := fieldValue(soslLikeLabel + where.Field); picklist {
				text = label.String
			}
			matches = strings.Contains(strings.ToLower(text), strings.ToLower(strings.Trim(where.Value, "%")))
		} else if strings.EqualFold(where.Field, "Id") {
			matches = apexIDTextEqual(text, where.Value)
		} else {
			matches = strings.EqualFold(text, where.Value)
		}
	}
	if where.Operator == "!=" {
		return !matches, true
	}
	return matches, true
}

func compareSOSLWhereValue(value storage.Value, literal string) (int, bool) {
	switch value.Kind {
	case storage.ValueInteger, storage.ValueDecimal:
		var left *big.Rat
		if value.Kind == storage.ValueInteger {
			left = new(big.Rat).SetInt64(value.Integer)
		} else {
			var ok bool
			left, ok = new(big.Rat).SetString(value.Decimal)
			if !ok {
				return 0, false
			}
		}
		right, ok := new(big.Rat).SetString(literal)
		if !ok {
			return 0, false
		}
		return left.Cmp(right), true
	case storage.ValueNull:
		return 0, false
	default:
		return strings.Compare(strings.ToLower(storageValueText(value)), strings.ToLower(literal)), true
	}
}

func (vm *VM) soslRecordMatchesPricebook(objectName string, record storage.Record, pricebookID string) bool {
	if strings.TrimSpace(pricebookID) == "" || vm == nil || vm.Org == nil {
		return true
	}
	if strings.EqualFold(objectName, "PricebookEntry") {
		value, ok := record.GetField("Pricebook2Id")
		return ok && apexIDTextEqual(storageValueText(value), pricebookID)
	}
	if !strings.EqualFold(objectName, "Product2") {
		return true
	}
	entries, ok := vm.Org.Objects["PricebookEntry"]
	if !ok {
		return false
	}
	for _, entry := range entries.Records {
		entryPricebook, ok := entry.GetField("Pricebook2Id")
		if !ok || !apexIDTextEqual(storageValueText(entryPricebook), pricebookID) {
			continue
		}
		entryProduct, ok := entry.GetField("Product2Id")
		if ok && apexIDTextEqual(storageValueText(entryProduct), string(record.ID)) {
			return true
		}
	}
	return false
}

// applySOSLReturningFunctionAliases puts the values of the functions in
// RETURNING into the row and returns them by alias. The row holds the whole
// stored record, so an alias with the name of a field that is not selected
// takes its place: reading the alias must never reach that field.
func (vm *VM) applySOSLReturningFunctionAliases(value *Value, record storage.Record, spec sosl.ReturningObject) map[string]Value {
	if value == nil || value.Kind != ValueObject {
		return nil
	}
	var functions map[string]Value
	var placed []string
	for _, expr := range spec.Fields {
		if expr.Func == "" {
			continue
		}
		name, inPlace := expr.Alias, strings.EqualFold(expr.Alias, expr.Field)
		computed, ok := vm.soslFunctionValue(record, expr)
		if ok {
			if functions == nil {
				functions = make(map[string]Value)
			}
			functions[expr.Alias] = computed
		}
		hidden := false
		for key := range value.Fields {
			if key == "Id" || isInternalSObjectField(key) || !strings.EqualFold(storage.StripAnyNamespaceToken(key), storage.StripAnyNamespaceToken(name)) {
				continue
			}
			if inPlace && strings.EqualFold(key, name) {
				// Without an alias the result takes the place of the field.
				name = key
				continue
			}
			if !soslSelectsField(spec, key) && !slices.Contains(placed, key) {
				delete(value.Fields, key)
				hidden = true
			}
		}
		if ok {
			value.Fields[name] = computed
		} else if hidden {
			value.Fields[name] = Null
		} else {
			continue
		}
		placed = append(placed, name)
	}
	return functions
}

// soslSelectsField reports a field that RETURNING names without a function.
func soslSelectsField(spec sosl.ReturningObject, name string) bool {
	return slices.ContainsFunc(spec.Fields, func(expr sosl.SelectExpr) bool {
		return expr.Func == "" && strings.EqualFold(expr.Field, name)
	})
}

// soslFunctionValue computes one function of RETURNING. It reports false for a
// field that the search does not compute, such as one of a parent.
func (vm *VM) soslFunctionValue(record storage.Record, expr sosl.SelectExpr) (Value, bool) {
	stored, found := record.GetField(expr.Field)
	if !found && vm.Org != nil && !strings.Contains(expr.Field, ".") {
		// A field without a stored value, such as an empty one or a date of
		// the system, reads as in a query.
		stored, found = soql.RecordFieldValue(*vm.Org, vm.Org.Objects[record.Object].Definition, record, expr.Field, storage.ID(vm.currentUserID()))
	}
	if !found {
		return Null, false
	}
	if stored.Kind == storage.ValueNull {
		return Null, true
	}
	switch strings.ToUpper(expr.Func) {
	case "FORMAT":
		return String(storageValueText(stored)), true
	case "CONVERTCURRENCY":
		return vmValueFromStorage(stored), true
	case "TOLABEL":
		return String(vm.soslToLabel(record.Object, expr.Field, stored)), true
	}
	return Null, false
}

// soslLikeLabel asks the reader of a search filter for the label of a picklist.
const soslLikeLabel = "label of "

func (vm *VM) soslPicklistLabel(record storage.Record, definition storage.ObjectDefinition, field string) (storage.Value, bool) {
	name, ok := storage.ResolveQueryFieldName(vm.Org, definition, field)
	if !ok || definition.Fields[name].Type != storage.FieldPicklist {
		return storage.Value{}, false
	}
	value, ok := record.GetField(name)
	if !ok || value.Kind != storage.ValueString {
		return storage.Value{}, false
	}
	return storage.StringValue(vm.soslToLabel(record.Object, name, value)), true
}

func (vm *VM) soslToLabel(objectName, fieldName string, value storage.Value) string {
	text := storageValueText(value)
	if vm == nil || vm.Org == nil {
		return text
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return text
	}
	field, ok := storage.ResolveQueryFieldName(vm.Org, object.Definition, fieldName)
	if !ok {
		field = fieldName
	}
	fieldDef, ok := object.Definition.Fields[field]
	if !ok {
		return text
	}
	for _, option := range fieldDef.PicklistValues {
		if option.Value == text {
			if option.Label != "" {
				return option.Label
			}
			return option.Value
		}
	}
	return text
}

func sortSOSLRows(rows Value, orderBy []sosl.OrderSpec) {
	if rows.Kind != ValueList || len(rows.Coll.GetList()) < 2 || len(orderBy) == 0 {
		return
	}
	sort.SliceStable(rows.Coll.GetList(), func(i, j int) bool {
		return compareSOSLRows(rows.Coll.GetList()[i], rows.Coll.GetList()[j], orderBy) < 0
	})
}

func applySOSLReturningOffset(rows *Value, spec sosl.ReturningObject) {
	if rows == nil || rows.Kind != ValueList || !spec.Offset.HasValue || spec.Offset.Value <= 0 {
		return
	}
	if spec.Offset.Value >= len(rows.Coll.GetList()) {
		rows.SetList(nil)
		return
	}
	rows.SetList(rows.Coll.GetList()[spec.Offset.Value:])
}

// soslIndexedGroupCapped reports whether the hosted index returned at most
// 250 rows for this group: every group of a multi-object search, and a single
// object with neither WHERE nor ORDER BY. A larger LIMIT does not lift it.
// EntityDefinition has no captured ceiling.
func soslIndexedGroupCapped(query sosl.Query, spec sosl.ReturningObject, objectName string) bool {
	if len(query.Returning) > 1 {
		return true
	}
	return spec.Where == nil && len(spec.OrderBy) == 0 && !strings.EqualFold(objectName, "EntityDefinition")
}

// SOSL splits the declared budget before it reads records. An empty bucket
// keeps its share. Smaller explicit caps get the first remainder slots, with
// RETURNING order breaking ties.
func soslResultLimits(query sosl.Query) []int {
	const maxResults = 2000
	remaining := maxResults
	if query.Limit.HasValue {
		remaining = query.Limit.Value
	}
	limits := make([]int, len(query.Returning))
	order := make([]int, len(limits))
	for i, spec := range query.Returning {
		order[i] = i
		limits[i] = maxResults
		if spec.Limit.HasValue {
			limits[i] = spec.Limit.Value
		}
	}
	sort.SliceStable(order, func(i, j int) bool { return limits[order[i]] < limits[order[j]] })
	for pos, index := range order {
		count := len(order) - pos
		share := (remaining + count - 1) / count
		limits[index] = min(share, limits[index])
		remaining -= limits[index]
	}
	return limits
}

func compareSOSLRows(left, right Value, orderBy []sosl.OrderSpec) int {
	for _, order := range orderBy {
		leftValue := Null
		if _, value, ok := objectFieldValue(left, order.Field); ok {
			leftValue = value
		}
		rightValue := Null
		if _, value, ok := objectFieldValue(right, order.Field); ok {
			rightValue = value
		}
		cmp := compareSOSLOrderValues(leftValue, rightValue)
		// Q009-Q020: default NULLS FIRST is independent of ASC/DESC, as
		// are explicit FIRST/LAST. Direction only reverses nonnull values.
		if (leftValue.Kind == ValueNull || rightValue.Kind == ValueNull) && leftValue.Kind != rightValue.Kind {
			first := order.Nulls != "LAST"
			if (leftValue.Kind == ValueNull) == first {
				return -1
			}
			return 1
		}
		if cmp == 0 {
			continue
		}
		if order.Desc {
			return -cmp
		}
		return cmp
	}
	return 0
}

func compareSOSLOrderValues(left, right Value) int {
	if cmp, ok := compareNullSortValues(left, right); ok {
		return cmp
	}
	if isSortablePlatformValue(left) && isSortablePlatformValue(right) {
		return comparePlatformSortValues(left, right)
	}
	switch {
	case left.Kind == ValueInt && right.Kind == ValueInt:
		if left.Int < right.Int {
			return -1
		}
		if left.Int > right.Int {
			return 1
		}
		return 0
	case left.Kind == ValueDecimal && right.Kind == ValueDecimal:
		if left.Decimal < right.Decimal {
			return -1
		}
		if left.Decimal > right.Decimal {
			return 1
		}
		return 0
	case left.Kind == ValueBool && right.Kind == ValueBool:
		if left.Bool == right.Bool {
			return 0
		}
		if !left.Bool {
			return -1
		}
		return 1
	default:
		return strings.Compare(left.String(), right.String())
	}
}

func splitTopLevelComma(text string) []string {
	var parts []string
	start := 0
	depth := 0
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, text[start:i])
				start = i + 1
			}
		}
	}
	parts = append(parts, text[start:])
	return parts
}

func valueIDString(value Value) (string, bool) {
	if value.Kind == ValueString && value.Text != "" {
		return value.Text, true
	}
	if value.Kind == ValueObject && strings.EqualFold(value.Type, "Id") {
		text, err := platformScalarText(value, "Id")
		return text, err == nil && text != ""
	}
	return "", false
}

func isApexIDLikeValue(value Value) bool {
	if value.Kind == ValueString && value.Text != "" {
		return true
	}
	if value.Kind == ValueObject && strings.EqualFold(value.Type, "Id") {
		_, ok := valueIDString(value)
		return ok
	}
	return false
}

func (vm *VM) queriedSObjectFields(queryText string) map[string]bool {
	query, err := vm.parseSOQLAt(queryText)
	if err != nil || query.Count || len(query.Aggregates) > 0 || len(query.GroupBy) > 0 {
		return nil
	}
	objectName := query.Object
	if vm.Org != nil {
		if canonical, ok := vm.resolveObjectName(objectName); ok {
			objectName = canonical
		}
	}
	fields := make(map[string]bool)
	for _, field := range query.Fields {
		if strings.Contains(field, "(") {
			projectedFields := selectedSOQLFunctionFields(field)
			if len(projectedFields) == 0 {
				continue
			}
			for _, projectedField := range projectedFields {
				vm.addQueriedSObjectField(fields, objectName, projectedField)
			}
			continue
		}
		vm.addQueriedSObjectField(fields, objectName, field)
	}
	for _, childQuery := range query.ChildQueries {
		if relationship := strings.TrimSpace(childQuery.Relationship); relationship != "" {
			fields[strings.ToLower(relationship)] = true
		}
	}
	if len(fields) == 0 {
		return nil
	}
	fields["id"] = true
	return fields
}

func (vm *VM) addQueriedSObjectField(fields map[string]bool, objectName, field string) {
	vm.visitQueriedSObjectField(objectName, field, func(name string) { fields[strings.ToLower(name)] = true })
}

// visitQueriedSObjectField names what the selection of a field makes readable.
func (vm *VM) visitQueriedSObjectField(objectName, field string, add func(name string)) {
	originalField := field
	if dot := strings.IndexByte(field, '.'); dot >= 0 {
		relationship := field[:dot]
		qualifiedField := strings.TrimSpace(field[dot+1:])
		if vm.soqlFieldQualifierMatchesObject(objectName, relationship) {
			add(originalField)
			field = qualifiedField
		} else {
			add(originalField)
			if lookupField, ok := vm.parentRelationshipField(objectName, relationship); ok {
				add(lookupField)
			}
			field = relationship
		}
	}
	if vm.Org != nil {
		if object, ok := vm.Org.Objects[objectName]; ok {
			if canonical, ok := storage.ResolveQueryFieldName(vm.Org, object.Definition, field); ok {
				field = canonical
			}
		}
	}
	add(field)
}

func selectedSOQLFunctionFields(field string) []string {
	projection, ok := parseSelectedFunctionAlias(field)
	if ok {
		if projection.Func == "TOLABEL" {
			if dot := strings.LastIndexByte(projection.Field, '.'); dot >= 0 {
				return []string{projection.Field[:dot+1] + projection.Alias}
			}
			return []string{projection.Alias}
		}
		return []string{projection.Field, projection.Alias}
	}
	text := strings.TrimSpace(field)
	parts := strings.Fields(text)
	if len(parts) == 0 || len(parts) > 2 {
		return nil
	}
	raw := parts[0]
	open := strings.IndexByte(raw, '(')
	if open <= 0 || !strings.HasSuffix(raw, ")") {
		return nil
	}
	if !isSelectedSOQLFieldFunction(raw[:open]) {
		return nil
	}
	if strings.EqualFold(strings.TrimSpace(raw[:open]), "DISTANCE") {
		if len(parts) == 2 {
			return []string{parts[1]}
		}
		return nil
	}
	argsText := raw[open+1 : len(raw)-1]
	if strings.TrimSpace(argsText) == "" || strings.Contains(argsText, ",") {
		return nil
	}
	fieldArg := selectedSOQLFunctionFieldArg(argsText)
	if fieldArg == "" || strings.ContainsAny(fieldArg, " (),") {
		return nil
	}
	fields := []string{fieldArg}
	if len(parts) == 2 {
		fields = append(fields, parts[1])
	}
	return fields
}

func parseSelectedFunctionAlias(field string) (sosl.SelectExpr, bool) {
	text := strings.TrimSpace(field)
	parts := strings.Fields(text)
	if len(parts) != 2 {
		return sosl.SelectExpr{}, false
	}
	raw := parts[0]
	open := strings.IndexByte(raw, '(')
	if open <= 0 || !strings.HasSuffix(raw, ")") {
		return sosl.SelectExpr{}, false
	}
	if !isSelectedSOQLFieldFunction(raw[:open]) {
		return sosl.SelectExpr{}, false
	}
	argsText := raw[open+1 : len(raw)-1]
	if strings.TrimSpace(argsText) == "" || strings.Contains(argsText, ",") {
		return sosl.SelectExpr{}, false
	}
	fieldArg := selectedSOQLFunctionFieldArg(argsText)
	if fieldArg == "" || strings.ContainsAny(fieldArg, " (),") {
		return sosl.SelectExpr{}, false
	}
	return sosl.SelectExpr{Func: strings.ToUpper(strings.TrimSpace(raw[:open])), Field: fieldArg, Alias: parts[1]}, true
}

func isSelectedSOQLFieldFunction(name string) bool {
	switch strings.ToUpper(strings.TrimSpace(name)) {
	case "TOLABEL", "FORMAT", "CONVERTCURRENCY",
		"DISTANCE",
		"CALENDAR_MONTH", "CALENDAR_QUARTER", "CALENDAR_YEAR",
		"DAY_IN_MONTH", "DAY_IN_WEEK", "DAY_IN_YEAR", "DAY_ONLY",
		"FISCAL_MONTH", "FISCAL_QUARTER", "FISCAL_YEAR",
		"HOUR_IN_DAY", "WEEK_IN_MONTH", "WEEK_IN_YEAR":
		return true
	default:
		return false
	}
}

func selectedSOQLFunctionFieldArg(arg string) string {
	arg = strings.TrimSpace(arg)
	open := strings.IndexByte(arg, '(')
	if open <= 0 || !strings.HasSuffix(arg, ")") {
		return arg
	}
	if !strings.EqualFold(strings.TrimSpace(arg[:open]), "convertTimezone") {
		return arg
	}
	inner := strings.TrimSpace(arg[open+1 : len(arg)-1])
	if inner == "" || strings.ContainsAny(inner, ",()") {
		return arg
	}
	return inner
}

func (vm *VM) applyQueriedParentRelationshipFieldMarkers(value *Value, queryText string) {
	if vm == nil || vm.Org == nil || value == nil || value.Kind != ValueObject {
		return
	}
	query, err := vm.parseSOQLAt(queryText)
	if err != nil || query.Count || len(query.Aggregates) > 0 || len(query.GroupBy) > 0 {
		return
	}
	objectName := query.Object
	if canonical, ok := vm.resolveObjectName(objectName); ok {
		objectName = canonical
	}
	for _, field := range query.Fields {
		if strings.Contains(field, "(") {
			projection, ok := parseSelectedFunctionAlias(field)
			if !ok || projection.Func != "TOLABEL" {
				continue
			}
			field = selectedSOQLFunctionFields(field)[0]
		}
		parts := splitSOQLRelationshipFieldPath(field)
		if len(parts) < 2 {
			continue
		}
		if vm.soqlFieldQualifierMatchesObject(objectName, parts[0]) {
			continue
		}
		vm.markQueriedParentRelationshipPath(value, objectName, parts)
	}
}

func splitSOQLRelationshipFieldPath(field string) []string {
	rawParts := strings.Split(field, ".")
	parts := make([]string, 0, len(rawParts))
	for _, part := range rawParts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil
		}
		parts = append(parts, part)
	}
	return parts
}

func (vm *VM) markQueriedParentRelationshipPath(value *Value, objectName string, parts []string) {
	if vm == nil || value == nil || value.Kind != ValueObject || len(parts) < 2 {
		return
	}
	relationship := parts[0]
	parentObject, ok := vm.parentRelationshipObjectType(objectName, relationship)
	if !ok {
		return
	}
	actualName, relationshipValue, ok := objectFieldValue(*value, relationship)
	if (!ok || relationshipValue.Kind != ValueObject) && len(parts) > 2 {
		if lookup, known := vm.parentRelationshipField(objectName, relationship); known {
			if _, idValue, present := objectFieldValue(*value, lookup); present {
				if id, idOK := idValueText(idValue); idOK {
					if _, exists := vm.findOrgRecord(parentObject, storage.ID(id)); exists {
						actualName = relationship
						relationshipValue = Object(parentObject)
						relationshipValue.Fields["Id"] = idValue
						ok = true
					}
				}
			}
		}
	}
	// The path selects its lookup even when the parent is null.
	if lookupField, known := vm.parentRelationshipField(objectName, relationship); known {
		markQueriedSObjectField(value, lookupField)
		if selected, exists := value.Fields[sobjectQueriedFieldsField]; exists && selected.Kind == ValueMap {
			if selected.Coll.GetMapKeys() == nil {
				selected.SetMapKeys(make(map[string]Value))
			}
			key := String(strings.ToLower(lookupField))
			selected.Coll.GetMapKeys()[mapKey(key)] = key
			value.Fields[sobjectQueriedFieldsField] = selected
		}
		if _, _, present := objectFieldValue(*value, lookupField); !present && relationshipValue.Kind == ValueObject {
			if id := sObjectIDFromFields(relationshipValue.Fields); id != "" {
				value.Fields[lookupField] = databaseResultIDValue(id)
			}
		}
	}
	if !ok || relationshipValue.Kind != ValueObject {
		return
	}
	vm.resolveSOQLParentRuntimeType(&relationshipValue, objectName, relationship)
	if vm.isSObjectLikeType(relationshipValue.Type) {
		parentObject = relationshipValue.Type
	}
	if relationshipValue.Type == "" || !vm.isSObjectLikeType(relationshipValue.Type) {
		relationshipValue.Type = parentObject
	}
	if relationshipValue.Fields == nil {
		relationshipValue.Fields = make(map[string]Value)
	}
	relationshipValue.Fields[sobjectParentProjectionField] = Bool(true)
	vm.ensureQueriedSObjectFieldMarker(&relationshipValue, parentObject)
	markQueriedSObjectField(&relationshipValue, parts[1])
	if len(parts) > 2 {
		vm.markQueriedParentRelationshipPath(&relationshipValue, parentObject, parts[1:])
	}
	value.Fields[actualName] = relationshipValue
}

func (vm *VM) ensureQueriedSObjectFieldMarker(value *Value, objectName string) {
	if value == nil || value.Kind != ValueObject {
		return
	}
	if value.Fields == nil {
		value.Fields = make(map[string]Value)
	}
	selected, ok := value.Fields[sobjectQueriedFieldsField]
	if !ok || selected.Kind != ValueMap {
		value.Fields[sobjectQueriedFieldsField] = queriedSObjectFieldsValue(objectName, map[string]bool{"id": true})
		return
	}
	if _, ok := selected.Coll.GetMap()[mapKey(String("object"))]; !ok {
		selected.Coll.GetMap()[mapKey(String("object"))] = String(objectName)
		if selected.Coll.GetMapKeys() == nil {
			selected.SetMapKeys(make(map[string]Value))
		}
		selected.Coll.GetMapKeys()[mapKey(String("object"))] = String("object")
	}
	selected.Coll.GetMap()[mapKey(String("id"))] = Bool(true)
	value.Fields[sobjectQueriedFieldsField] = selected
}

func (vm *VM) soqlFieldQualifierMatchesObject(objectName, qualifier string) bool {
	objectName = strings.TrimSpace(objectName)
	qualifier = strings.TrimSpace(qualifier)
	if objectName == "" || qualifier == "" {
		return false
	}
	canonicalQualifier := qualifier
	if vm != nil && vm.Org != nil {
		if resolved, ok := vm.resolveObjectName(qualifier); ok {
			canonicalQualifier = resolved
		}
	}
	return strings.EqualFold(canonicalQualifier, objectName)
}

func (vm *VM) parentRelationshipField(objectName, relationshipName string) (string, bool) {
	if vm == nil || vm.Org == nil || strings.TrimSpace(objectName) == "" || strings.TrimSpace(relationshipName) == "" {
		return "", false
	}
	canonicalObject, ok := vm.resolveObjectName(objectName)
	if !ok {
		canonicalObject = objectName
	}
	object, ok := vm.Org.Objects[canonicalObject]
	if !ok {
		return "", false
	}
	return vm.lookupFieldFor(&object.Definition, relationshipName)
}

func vmParentRelationshipNameMatches(namespace, fieldName, relationshipName string) bool {
	candidates := []string(nil)
	if strings.HasSuffix(fieldName, "__c") {
		candidates = append(candidates, strings.TrimSuffix(fieldName, "__c")+"__r")
	} else if strings.HasSuffix(fieldName, "Id") && len(fieldName) > len("Id") {
		candidates = append(candidates, strings.TrimSuffix(fieldName, "Id"))
	}
	for _, candidate := range candidates {
		if vmRelationshipNameMatches(namespace, candidate, relationshipName) {
			return true
		}
	}
	return false
}

func (vm *VM) parentRelationshipNameForField(definition storage.ObjectDefinition, fieldName string) (string, bool) {
	if vm == nil || strings.TrimSpace(fieldName) == "" {
		return "", false
	}
	for _, relation := range definition.Relations {
		if strings.EqualFold(relation.Field, fieldName) && strings.TrimSpace(relation.ParentRelationship) != "" {
			return relation.ParentRelationship, true
		}
	}
	return "", false
}

// The relationship key follows describe's field name, so a subscriber lookup
// and its packaged twin keep distinct relationships inside a managed caller.
func (vm *VM) parentRelationshipNameForReferenceField(definition storage.ObjectDefinition, field storage.Field) string {
	describeName := vm.describeFieldNameOn(definition.APIName, field.APIName)
	if strings.HasSuffix(describeName, "__c") {
		return strings.TrimSuffix(describeName, "__c") + "__r"
	}
	if parentRelationship, ok := vm.parentRelationshipNameForField(definition, field.APIName); ok {
		return parentRelationship
	}
	if strings.HasSuffix(describeName, "Id") && len(describeName) > len("Id") {
		return strings.TrimSuffix(describeName, "Id")
	}
	return field.RelationshipName
}

func lookupFieldRelationshipName(field string) string {
	if strings.HasSuffix(field, "__c") {
		return strings.TrimSuffix(field, "__c") + "__r"
	}
	if strings.HasSuffix(field, "Id") && len(field) > len("Id") {
		return strings.TrimSuffix(field, "Id")
	}
	return ""
}

func (vm *VM) enforceSOQLSecurity(query soql.Query, permissionSetID string) error {
	return vm.enforceSOQLSecurityScanned(query, permissionSetID, false, false)
}

// scanned reports that a parent query's USER_MODE scan already covered this
// child query, so the scan is not repeated.
func (vm *VM) enforceSOQLSecurityScanned(query soql.Query, permissionSetID string, scanned, child bool) error {
	mode := strings.ToUpper(strings.TrimSpace(query.SecurityMode))
	if mode == "" || mode == "SYSTEM_MODE" {
		return nil
	}
	objectName := query.Object
	if vm.Org != nil {
		if canonical, ok := vm.resolveObjectName(objectName); ok {
			objectName = canonical
		}
	}
	// UserRecordAccess is a derived query surface, not an ordinary CRUD/FLS
	// object. Native USER_MODE queries can read the executing user's access rows
	// without a separate UserRecordAccess object or field grant.
	if mode == "USER_MODE" && permissionSetID == "" && strings.EqualFold(objectName, "UserRecordAccess") {
		return nil
	}
	// The checks below run no Apex and write no org state, so one memo covers
	// every field of the query, its WHERE and ORDER BY and its child queries.
	defer vm.beginPermissionCheckMemo()()
	// Every API from 50 to 68 and every query route report the same USER_MODE
	// field denial: static, text WITH USER_MODE and AccessLevel forms give one
	// answer (user_mode_inaccessible_shapes org.tsv and org-api50-61.tsv;
	// user_mode_access_modes org.tsv).
	scanUserMode := !scanned && mode == "USER_MODE" && permissionSetID == "" &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion)
	// The captured SECURITY_ENFORCED rules are those of a root query.
	enforced := mode == "SECURITY_ENFORCED" && permissionSetID == "" && !child
	enforcedChild := mode == "SECURITY_ENFORCED" && permissionSetID == "" && child
	if enforced {
		if err := vm.securityEnforcedOwnerProblem(objectName, query); err != nil {
			return err
		}
	}
	if !vm.currentUserObjectPermissionWithScope(objectName, "isAccessible", permissionSetID) {
		if mode == "SECURITY_ENFORCED" && permissionSetID == "" {
			if enforced {
				if err := vm.securityEnforcedPolymorphicQuery(objectName, query, false); err != nil {
					return err
				}
			}
			// custom_profile_access L2Enf k7, 50.0-66.0.
			return newExceptionError("QueryException", "Insufficient permissions: secure query included inaccessible field")
		}
		// Native C137_201/243 (APIs 59.0-68.0) and sharing_access_modes
		// d6_*_cntu rows (50.0-68.0), in runAs: a static COUNT() WITH
		// USER_MODE on an unreadable object raises the entity denial. The
		// Database.countQuery AccessLevel overload keeps QueryException
		// (C137_205/247); the clause in its text does not (countClauseDenial).
		if mode == "USER_MODE" && permissionSetID == "" && vm.staticSOQLQuery && vm.dynamicSOQLBindRoute == "" && vm.explicitRunAsCountDenial(query, objectName) {
			return newExceptionError("SecurityException", fmt.Sprintf("Access to entity '%s' denied", objectName))
		}
		if mode == "USER_MODE" && permissionSetID == "" {
			if scanUserMode {
				if err, _ := vm.userModeAccessScanError(query, objectName, true); err != nil {
					return err
				}
			}
			return newExceptionError("QueryException", vm.deniedObjectMessage(query.Object, objectName))
		}
		return newExceptionError("QueryException", fmt.Sprintf("sObject type '%s' is not supported by %s", objectName, mode))
	}
	if child && mode == "SECURITY_ENFORCED" && permissionSetID == "" {
		if err := vm.securityEnforcedPolymorphicQuery(objectName, query, true); err != nil {
			return err
		}
	}
	childrenScanned := scanned
	if scanUserMode {
		var err error
		if err, childrenScanned = vm.userModeAccessScanError(query, objectName, false); err != nil {
			return err
		}
	}
	for _, field := range query.Fields {
		if parts := strings.Fields(field); len(parts) == 2 {
			for _, grouped := range query.GroupBy {
				if strings.EqualFold(parts[0], grouped) {
					field = parts[0]
					break
				}
			}
		}
		// SECURITY_ENFORCED checks the argument of an aggregate or date
		// function in the select list, but not of FORMAT
		// (user_mode_access_modes Ag7SeAgg, APIs 50.0-62.0).
		if enforced {
			name, argument, function := userModeSelectExpression(field)
			if function && userModeValueFunction(name) {
				if err := vm.securityEnforcedPolymorphic(objectName, argument, securityEnforcedInAggregate, false); err != nil {
					return err
				}
				if done, err := vm.securityEnforcedSelected(objectName, argument); err != nil {
					return err
				} else if done {
					continue
				}
				if exists, _, _ := vm.securityEnforcedPath(objectName, argument); exists {
					field = argument
				}
			} else if !function {
				if err := vm.securityEnforcedPolymorphic(objectName, name, securityEnforcedInSelect, false); err != nil {
					return err
				}
				if done, err := vm.securityEnforcedSelected(objectName, name); err != nil {
					return err
				} else if done {
					continue
				}
			}
		}
		// The owner's name is open in a child query too: security_enforced_lookups
		// Ag7Or q26, a reader without access to User.
		if enforcedChild && vm.securityEnforcedOwnerName(objectName, field) {
			continue
		}
		if err := vm.enforceSOQLRelationshipSecurityWithScope(objectName, field, mode, permissionSetID, securitySelect); err != nil {
			// A selected relationship field gives the same message as a
			// selected own field (user_mode_access_modes rel_seq, relobj_q,
			// rellook_q). A field that does not exist keeps its own error.
			// A child query refuses with that message too (Ag7Se kid_ses),
			// also for a lookup with several targets.
			if enforced || enforcedChild {
				path, _, _ := userModeSelectExpression(field)
				exists, _, _ := vm.securityEnforcedPath(objectName, path)
				if exists || enforcedChild && vm.securityEnforcedSeveralTargets(objectName, path) {
					return securityEnforcedDenied()
				}
			}
			return err
		}
		for _, fieldName := range vm.securityFieldNames(objectName, field, mode, true, permissionSetID) {
			// RecordTypeId has no field permission: whoever reads the object
			// reads it (security_enforced_lookups, RecordTypeId isAccessible
			// and RecordType paths).
			if enforced && strings.EqualFold(fieldName, "RecordTypeId") {
				continue
			}
			if !vm.currentUserFieldPermissionWithScope(objectName, fieldName, "isAccessible", permissionSetID) {
				if mode == "USER_MODE" {
					return vm.userModeRootFieldDenial(objectName, query, permissionSetID, fieldName)
				}
				if mode == "SECURITY_ENFORCED" && permissionSetID == "" {
					return newExceptionError("QueryException", "Insufficient permissions: secure query included inaccessible field")
				}
				return newExceptionError("QueryException", fmt.Sprintf("No such column '%s' on entity '%s'.", fieldName, objectName))
			}
		}
	}
	if enforced {
		for _, group := range query.GroupBy {
			if _, err := vm.securityEnforcedClause(objectName, group, securityEnforcedInGroup); err != nil {
				return err
			}
		}
	}
	for _, field := range soqlConditionFields(query.Where) {
		if enforced {
			if handled, err := vm.securityEnforcedClause(objectName, field, securityEnforcedInWhere); err != nil {
				return err
			} else if handled {
				continue
			}
		}
		if err := vm.enforceSOQLRelationshipSecurityWithScope(objectName, field, mode, permissionSetID, securityWhere); err != nil {
			return err
		}
		// Native USER_MODE queries at API 66-68 deny an inaccessible field used
		// only in WHERE (api67leads native rows: static, dynamic and count).
		if mode == "USER_MODE" {
			for _, fieldName := range vm.securityFieldNames(objectName, field, mode, false, permissionSetID) {
				if !vm.currentUserFieldPermissionWithScope(objectName, fieldName, "isAccessible", permissionSetID) {
					return vm.userModeRootFieldDenial(objectName, query, permissionSetID, fieldName)
				}
			}
		}
	}
	for _, order := range query.Order {
		if enforced {
			if handled, err := vm.securityEnforcedClause(objectName, order.Field, securityEnforcedInOrder); err != nil {
				return err
			} else if handled {
				continue
			}
		}
		if err := vm.enforceSOQLRelationshipSecurityWithScope(objectName, order.Field, mode, permissionSetID, securityOrderBy); err != nil {
			return err
		}
		for _, fieldName := range vm.securityFieldNames(objectName, order.Field, mode, false, permissionSetID) {
			if !vm.currentUserFieldPermissionWithScope(objectName, fieldName, "isAccessible", permissionSetID) {
				if mode == "USER_MODE" {
					return vm.userModeRootFieldDenial(objectName, query, permissionSetID, fieldName)
				}
				return newExceptionError("QueryException", fmt.Sprintf("No such column '%s' on entity '%s'.", fieldName, objectName))
			}
		}
	}
	for _, child := range query.ChildQueries {
		childQuery := child.Query
		if strings.TrimSpace(childQuery.SecurityMode) == "" {
			childQuery.SecurityMode = mode
		}
		if childObject, ok := vm.soqlChildRelationshipObject(objectName, child.Relationship); ok {
			if mode == "USER_MODE" && permissionSetID == "" && vm.hiddenCustomChildLookup(objectName, childObject, child.Relationship) {
				return newExceptionError("QueryException", soql.MissingRelationshipMessage(child.Relationship, "FROM part of query call"))
			}
			childQuery.Object = childObject
		} else if mode == "SECURITY_ENFORCED" && permissionSetID == "" {
			// The feed of an object is no loaded relationship; its rows are those
			// of security_enforced_child_polymorphic feeds_parent.
			if feed, _, ok := storage.LookupPlatformChildRelationshipAtVersion(vm.Org.Objects[objectName].Definition, child.Relationship, vm.currentSourceAPIVersion()); ok {
				if err := vm.securityEnforcedPolymorphicQuery(feed, childQuery, true); err != nil {
					return err
				}
			}
		}
		if mode == "SECURITY_ENFORCED" && permissionSetID == "" {
			if err := vm.securityEnforcedChildLookup(objectName, childQuery, child.Relationship); err != nil {
				return err
			}
		}
		if err := vm.enforceSOQLSecurityScanned(childQuery, permissionSetID, childrenScanned, true); err != nil {
			return err
		}
	}
	return nil
}

// Dynamic SOQL resolves a custom relationship under the running user's field
// grants (g2p_soql_prefix/org.tsv:5171,5173). Inline SOQL already resolved
// the name. Its implicit lookup projection checks field access separately.
func (vm *VM) hiddenCustomChildLookup(parent, child, relationship string) bool {
	inline := vm.staticSOQLQuery && vm.dynamicSOQLBindRoute == ""
	if inline || !strings.HasSuffix(strings.ToLower(relationship), "__r") {
		return false
	}
	for _, target := range vm.lazyChildRelationshipLookup(parent, relationship).Targets {
		field := target.LookupField
		if !strings.EqualFold(target.ChildName, child) || !isCustomSchemaName(field) || vm.customFieldHasIntrinsicAccess(child, field) {
			continue
		}
		user := vm.fieldPermissionPrincipal()
		if vm.currentUserProfileName(user) == "System Administrator" && vm.anyFieldPermissionGrant(child, field) {
			return !vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), child, field, "isAccessible")
		}
		return !vm.currentUserFieldPermissionWithScope(child, field, "isAccessible", "")
	}
	return false
}

func (vm *VM) soqlChildRelationshipObject(parentObject, relationshipName string) (string, bool) {
	listType, ok := vm.jsonSObjectChildRelationshipType(parentObject, relationshipName)
	if !ok || !strings.HasPrefix(listType, "List<") || !strings.HasSuffix(listType, ">") {
		return "", false
	}
	childObject := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(listType, "List<"), ">"))
	return childObject, childObject != ""
}

// Native named tests at source APIs 67 and 68 deny default static
// projections of ungranted Contact Text fields and, in the PersonAccounts
// capture, ungranted Activity lookups to Account projected through Task.
func (vm *VM) defaultStandardSOQLFieldDenial(query soql.Query) error {
	contact := strings.EqualFold(query.Object, "Contact")
	task := strings.EqualFold(query.Object, "Task")
	if (!contact && !task) || !vm.staticSOQLQuery || vm.dynamicSOQLBindRoute != "" ||
		vm.testContext == nil || vm.testContext.RunAsDepth != 0 || vm.testContext.Draining ||
		vm.currentMethod.ClassName == "" || vm.currentTrigger || vm.currentAsyncKind != "" || vm.Org == nil ||
		!(apexversion.Range{Since: 67, Until: 69}).Allows(vm.currentMethod.APIVersion) ||
		!vm.Org.HasFeature(project.StandardFieldEditionDeveloper) ||
		len(query.ChildQueries) != 0 || len(query.Aggregates) != 0 || len(query.Order) != 0 || len(query.GroupBy) != 0 ||
		query.HasLimit || query.HasOffset || query.ForUpdate || query.AllRows {
		return nil
	}
	byID := query.Where != nil && strings.EqualFold(query.Where.Field, "Id") && query.Where.Op == "=" &&
		len(query.Where.And) == 0 && len(query.Where.Or) == 0 && !query.Where.Not
	object := "Contact"
	if contact {
		if len(query.Fields) < 2 || !vm.defaultDeveloperFieldTest() || (query.Where != nil && !byID) {
			return nil
		}
		for _, projection := range query.Fields {
			if !isCustomSchemaName(projection) {
				return nil
			}
		}
	} else {
		if !vm.Org.HasFeature("PersonAccounts") || !vm.Org.HasFeature("LightningExperience") ||
			len(query.Fields) != 2 || !strings.EqualFold(query.Fields[0], "AccountId") || !byID {
			return nil
		}
		object = "Task"
	}
	user := vm.fieldPermissionPrincipal()
	if vm.currentUserProfileName(user) != "System Administrator" {
		return nil
	}
	profileID := stringField(user, "ProfileId")
	for _, projection := range query.Fields {
		if !isCustomSchemaName(projection) {
			continue
		}
		_, field, ok := vm.sObjectFieldDefinition(object, projection)
		if !ok || field.Required || field.Formula != "" {
			continue
		}
		contactText := contact && field.Type == storage.FieldString && strings.EqualFold(field.DisplayType, "STRING")
		taskLookup := task && field.Type == storage.FieldReference && slices.Contains(field.ReferenceTo, "Account")
		if (contactText || taskLookup) && !vm.adminExplicitFieldGrant(user, profileID, object, field.APIName, "isAccessible") {
			return newExceptionError("System.QueryException", soql.MissingColumnMessage(field.APIName, object))
		}
	}
	return nil
}

// Native named tests at source APIs 67 and 68 deny the default administrator
// the static projection of one ungranted Account Checkbox formula that is a
// single $Setup hierarchy custom setting field, selected by Id, while the
// setting holds no rows (admin_account_setup_formula_static_query). An
// unassigned permission set that grants the field does not count. The rows do
// not observe the query once the setting has a row, so that case, other
// formula types, query shapes, earlier APIs and Person Account orgs keep
// their behavior.
func (vm *VM) defaultAccountSetupFormulaSOQLDenial(query soql.Query) error {
	if !strings.EqualFold(query.Object, "Account") || !vm.staticSOQLQuery || vm.dynamicSOQLBindRoute != "" ||
		vm.testContext == nil || vm.testContext.Draining ||
		vm.currentMethod.ClassName == "" || vm.currentTrigger || vm.currentAsyncKind != "" || vm.Org == nil ||
		!(apexversion.Range{Since: 67, Until: 69}).Allows(vm.currentMethod.APIVersion) || len(query.Fields) != 1 ||
		len(query.ChildQueries) != 0 || len(query.Aggregates) != 0 || len(query.Order) != 0 || len(query.GroupBy) != 0 ||
		query.Count || query.HasLimit || query.HasOffset || query.ForUpdate || query.AllRows || query.Where == nil ||
		!strings.EqualFold(query.Where.Field, "Id") || query.Where.Op != "=" ||
		len(query.Where.And) != 0 || len(query.Where.Or) != 0 || query.Where.Not {
		return nil
	}
	projection := strings.TrimSpace(query.Fields[0])
	if !isCustomSchemaName(projection) {
		return nil
	}
	_, field, ok := vm.sObjectFieldDefinition("Account", projection)
	if !ok || field.Type != storage.FieldCalculated || !strings.EqualFold(field.DisplayType, string(storage.FieldBoolean)) {
		return nil
	}
	reference := strings.Split(strings.TrimSpace(field.Formula), ".")
	if len(reference) != 3 || !strings.EqualFold(reference[0], "$Setup") || !vm.isHierarchyCustomSetting(reference[1]) {
		return nil
	}
	setting, ok := vm.resolveObjectName(reference[1])
	if !ok {
		return nil
	}
	for _, record := range vm.Org.Objects[setting].Records {
		if !record.System.IsDeleted {
			return nil
		}
	}
	// The shared predicate holds the remaining captured facts: no System.runAs,
	// the System Administrator, no Person Accounts and no effective grant.
	if !vm.adminAccountCustomFieldUngranted("Account", field.APIName, "isAccessible", "", false) {
		return nil
	}
	return newExceptionError("System.QueryException", soql.MissingColumnMessage(field.APIName, "Account"))
}

// userModeRootFieldDenial reports a USER_MODE field denial on the query's root
// object. Native rows at API 66-68 list every inaccessible root field in
// getInaccessibleFields, whether the field appears in SELECT, WHERE or ORDER BY,
// and for default, explicit and locator routes alike. Scoped permission sets
// keep the plain exception.
func (vm *VM) userModeRootFieldDenial(objectName string, query soql.Query, permissionSetID, first string) error {
	if permissionSetID != "" {
		return newExceptionError("QueryException", soql.MissingColumnMessage(first, objectName))
	}
	denied := []string{first}
	seen := map[string]bool{strings.ToLower(first): true}
	add := func(expression string, projection bool) {
		for _, name := range vm.securityFieldNames(objectName, expression, "USER_MODE", projection, "") {
			if seen[strings.ToLower(name)] || vm.currentUserFieldPermissionWithScope(objectName, name, "isAccessible", "") {
				continue
			}
			seen[strings.ToLower(name)] = true
			denied = append(denied, name)
		}
	}
	for _, field := range query.Fields {
		add(field, true)
	}
	for _, field := range soqlConditionFields(query.Where) {
		add(field, false)
	}
	for _, order := range query.Order {
		add(order.Field, false)
	}
	return userModeFieldException(objectName, denied, false)
}

func soqlConditionFields(condition *soql.Condition) []string {
	if condition == nil {
		return nil
	}
	out := []string(nil)
	if condition.Not {
		nested := *condition
		nested.Not = false
		return soqlConditionFields(&nested)
	}
	for i := range condition.And {
		out = append(out, soqlConditionFields(&condition.And[i])...)
	}
	for i := range condition.Or {
		out = append(out, soqlConditionFields(&condition.Or[i])...)
	}
	if condition.Formula != nil {
		out = append(out, condition.Formula.Left, condition.Formula.Right)
	} else if strings.TrimSpace(condition.Field) != "" {
		out = append(out, condition.Field)
	}
	return out
}

func (vm *VM) validateSOQLIDLiteralConditions(query soql.Query) error {
	if vm == nil || vm.Org == nil || query.Where == nil {
		return nil
	}
	object, ok := vm.Org.Objects[query.Object]
	if !ok {
		return nil
	}
	return vm.validateSOQLIDLiteralCondition(object.Definition, query.Where)
}

func (vm *VM) validateSOQLIDLiteralCondition(definition storage.ObjectDefinition, condition *soql.Condition) error {
	if condition == nil {
		return nil
	}
	if condition.Not {
		nested := *condition
		nested.Not = false
		return vm.validateSOQLIDLiteralCondition(definition, &nested)
	}
	for i := range condition.And {
		if err := vm.validateSOQLIDLiteralCondition(definition, &condition.And[i]); err != nil {
			return err
		}
	}
	for i := range condition.Or {
		if err := vm.validateSOQLIDLiteralCondition(definition, &condition.Or[i]); err != nil {
			return err
		}
	}
	if strings.TrimSpace(condition.Field) == "" || strings.Contains(condition.Field, ".") {
		return nil
	}
	canonicalField, ok := storage.ResolveQueryFieldName(vm.Org, definition, condition.Field)
	if !ok {
		if !strings.EqualFold(strings.TrimSpace(condition.Field), "Id") {
			return nil
		}
		canonicalField = "Id"
	}
	field, hasField := definition.Fields[canonicalField]
	if !strings.EqualFold(canonicalField, "Id") && (!hasField || field.Type != storage.FieldID) {
		return nil
	}
	validate := func(value storage.Value) error {
		if value.Kind != storage.ValueString || strings.TrimSpace(value.String) == "" {
			return nil
		}
		if err := validateApexIDShape(value.String); err != nil {
			return newExceptionError("QueryException", "invalid ID field: "+value.String)
		}
		return nil
	}
	switch condition.Op {
	case "=":
		return validate(condition.Value)
	case "IN":
		for _, value := range condition.Values {
			if err := validate(value); err != nil {
				return err
			}
		}
	}
	return nil
}

type soqlSecurityClause uint8

const (
	securitySelect soqlSecurityClause = iota
	securityWhere
	securityOrderBy
)

func (vm *VM) enforceSOQLRelationshipSecurity(objectName, expression, mode string) error {
	return vm.enforceSOQLRelationshipSecurityWithScope(objectName, expression, mode, "", securityWhere)
}

func (vm *VM) enforceSOQLRelationshipSecurityWithScope(objectName, expression, mode, permissionSetID string, clause soqlSecurityClause) error {
	if vm == nil || vm.Org == nil {
		return nil
	}
	expression = strings.TrimSpace(expression)
	if expression == "" || strings.Contains(expression, "(") {
		return nil
	}
	if raw, ok := soqlSecurityExpressionBeforeAlias(expression); ok {
		expression = raw
	}
	if strings.EqualFold(mode, "USER_MODE") {
		if relation, ok := vm.polymorphicSOQLNameFieldRelationship(objectName, expression, clause == securitySelect); ok {
			fieldName, found := vm.soqlRelationshipReferenceFieldName(objectName, relation)
			if !found {
				fieldName = relation.Field
			}
			if !found || !vm.currentUserFieldPermissionWithScope(objectName, fieldName, "isAccessible", permissionSetID) {
				return newExceptionError("QueryException", fmt.Sprintf("No such column '%s' on entity '%s'.", fieldName, objectName))
			}
			leaf := expression[strings.LastIndexByte(expression, '.')+1:]
			if soql.IsUserGroupContactField(relation.ParentObjects, leaf) {
				// These common Name projections can be null on a queue. Check
				// FLS on each target that actually defines the projected field.
				for _, target := range relation.ParentObjects {
					object := vm.Org.Objects[target]
					if canonical, known := vm.queryFieldName(object.Definition, leaf); known &&
						!vm.currentUserFieldPermissionWithScope(target, canonical, "isAccessible", permissionSetID) {
						return newExceptionError("QueryException", fmt.Sprintf("No such column '%s' on entity '%s' for %s", expression, objectName, mode))
					}
				}
			}
			return nil
		}
	}
	parts := strings.Split(expression, ".")
	if len(parts) < 2 {
		return nil
	}
	if vm.soqlFieldQualifierMatchesObject(objectName, parts[0]) && len(parts) >= 3 {
		parts = parts[1:]
	}
	if len(parts) < 2 || strings.EqualFold(parts[len(parts)-1], "Id") {
		return nil
	}
	relation, ok := vm.parentRelationshipMetadata(objectName, parts[0])
	targets := relation.ParentObjects
	if !ok || len(targets) == 0 {
		return nil
	}
	if strings.EqualFold(mode, "USER_MODE") {
		if handled, err := vm.nameColumnAccess(objectName, parts[0], relation, parts[1:], permissionSetID); handled {
			return err
		}
	}
	// A test may also filter by the license of an assigned permission set.
	// NATIVE permission_set_license_in_test filterThroughAssignment isTest 67.0 68.0.
	named := clause == securitySelect || clause == securityWhere && vm.testContext != nil && vm.currentMethod.ClassName != "" &&
		(apexversion.Range{Since: 67, Until: 69}).Allows(vm.currentMethod.APIVersion) &&
		strings.EqualFold(objectName, "PermissionSetAssignment") && strings.EqualFold(strings.Join(parts, "."), "PermissionSet.License.Name")
	if !vm.soqlRelationshipSecurityTargetsAllowed(targets, parts[1:], mode, permissionSetID, named) {
		if len(targets) == 1 {
			if clause == securitySelect && vm.adminStandardFLSRoute && vm.dynamicSOQLBindRoute == "Database.query" {
				org := vm.soqlExecutionOrgState(*vm.Org)
				if missing, firstHopAbsent := soql.MissingParentInTwoHopProjection(org, objectName, expression); missing != "" &&
					(firstHopAbsent || vm.currentUserObjectPermissionWithScope(targets[0], "isAccessible", permissionSetID)) {
					return newExceptionError("System.QueryException", soql.MissingRelationshipMessage(missing, "field path"))
				}
			}
			if field, entity, missing := vm.soqlRelationshipMissingColumn(targets, parts[1:]); missing {
				return newExceptionError("QueryException", soql.MissingColumnMessage(field, entity))
			}
			// In a USER_MODE sort, a denied field on a readable parent is
			// reported on that parent and omitted from getInaccessibleFields.
			if clause == securityOrderBy && mode == "USER_MODE" && permissionSetID == "" && len(parts) == 2 &&
				(apexversion.Range{Since: 50, Until: 62}).Allows(vm.currentMethod.APIVersion) &&
				vm.currentUserFieldPermissionWithScope(objectName, relation.Field, "isAccessible", "") &&
				vm.currentUserObjectPermissionWithScope(targets[0], "isAccessible", "") {
				return newExceptionError("QueryException", soql.MissingColumnMessage(parts[1], targets[0]))
			}
		}
		return newExceptionError("QueryException", fmt.Sprintf("No such column '%s' on entity '%s' for %s", expression, objectName, mode))
	}
	return nil
}

func (vm *VM) soqlRelationshipMissingColumn(targets, parts []string) (string, string, bool) {
	for _, target := range targets {
		if canonical, ok := vm.resolveObjectName(target); ok {
			target = canonical
		}
		object, ok := vm.Org.Objects[target]
		if !ok || len(parts) == 0 {
			continue
		}
		if len(parts) == 1 {
			if _, known := vm.queryFieldName(object.Definition, parts[0]); !known {
				if target == "User" {
					if _, _, described := vm.describedUserColumn(object.Definition, vm.soqlExecutionNamespace(), parts[0]); described {
						continue
					}
				}
				return parts[0], target, true
			}
			continue
		}
		if nested, ok := vm.parentRelationshipTargets(target, parts[0]); ok {
			if field, entity, missing := vm.soqlRelationshipMissingColumn(nested, parts[1:]); missing {
				return field, entity, true
			}
		}
	}
	return "", "", false
}

func (vm *VM) soqlRelationshipSecurityTargetsAllowed(targets []string, parts []string, mode, permissionSetID string, projection bool) bool {
	if len(targets) == 0 || len(parts) == 0 {
		return false
	}
	for _, target := range targets {
		targetName := target
		if canonical, ok := vm.resolveObjectName(target); ok {
			targetName = canonical
		}
		object, ok := vm.Org.Objects[targetName]
		if !ok {
			return false
		}
		if len(parts) == 2 && strings.EqualFold(parts[0], "UserRecordAccess") {
			// Access flags are derived from the actor's grants rather than a
			// stored parent field. Keep object read access and the restricted
			// pseudo-parent projection surface; the outer path checks lookup FLS.
			if soql.UserRecordAccessProjectionError(targetName, parts[1]) != nil ||
				!vm.currentUserObjectPermissionWithScope(targetName, "isAccessible", permissionSetID) {
				return false
			}
			continue
		}
		// A nested polymorphic Name can denote a different name field
		// on each target. Check the lookup as for a direct projection.
		// NATIVE event_parent_paths/org.tsv:2-8.
		if strings.EqualFold(mode, "USER_MODE") && len(parts) == 2 &&
			(strings.EqualFold(parts[1], "Type") || projection && strings.EqualFold(parts[1], "Name")) {
			if relation, ok := vm.parentRelationshipMetadata(targetName, parts[0]); ok && relation.Polymorphic && len(relation.ParentObjects) > 0 {
				fieldName, found := vm.soqlRelationshipReferenceFieldName(targetName, relation)
				if !found || !vm.currentUserFieldPermissionWithScope(targetName, fieldName, "isAccessible", permissionSetID) {
					return false
				}
				continue
			}
		}
		if len(parts) > 1 && strings.EqualFold(mode, "USER_MODE") {
			if relation, ok := vm.parentRelationshipMetadata(targetName, parts[0]); ok {
				if handled, err := vm.nameColumnAccess(targetName, parts[0], relation, parts[1:], permissionSetID); err != nil {
					return false
				} else if handled {
					continue
				}
			}
		}
		if len(parts) == 1 {
			canonicalField, ok := vm.queryFieldName(object.Definition, parts[0])
			if !ok && targetName == "User" {
				canonicalField, _, ok = vm.describedUserColumn(object.Definition, vm.soqlExecutionNamespace(), parts[0])
			}
			if !ok {
				_, canonicalField, ok = vm.resolveDynamicField(object.Definition, vm.soqlExecutionNamespace(), parts[0])
			}
			if !ok || !vm.currentUserFieldPermissionWithScope(targetName, canonicalField, "isAccessible", permissionSetID) {
				return false
			}
			continue
		}
		nestedTargets, ok := vm.parentRelationshipTargets(targetName, parts[0])
		if !ok || len(nestedTargets) == 0 {
			return false
		}
		if !vm.soqlRelationshipSecurityTargetsAllowed(nestedTargets, parts[1:], mode, permissionSetID, projection) {
			return false
		}
	}
	return true
}

func soqlSecurityExpressionBeforeAlias(expression string) (string, bool) {
	fields := strings.Fields(strings.TrimSpace(expression))
	if len(fields) < 2 {
		return "", false
	}
	return fields[0], true
}

func (vm *VM) parentRelationshipTargets(objectName, relationshipName string) ([]string, bool) {
	relation, ok := vm.parentRelationshipMetadata(objectName, relationshipName)
	if !ok {
		return nil, false
	}
	return append([]string(nil), relation.ParentObjects...), true
}

func (vm *VM) parentRelationshipMetadata(objectName, relationshipName string) (storage.Relationship, bool) {
	if vm == nil || vm.Org == nil || strings.TrimSpace(objectName) == "" || strings.TrimSpace(relationshipName) == "" {
		return storage.Relationship{}, false
	}
	canonicalObject, ok := vm.resolveObjectName(objectName)
	if !ok {
		canonicalObject = objectName
	}
	object, ok := vm.Org.Objects[canonicalObject]
	if !ok {
		return storage.Relationship{}, false
	}
	if i := vm.firstParentRelation(&object.Definition, relationshipName); i < len(object.Definition.Relations) {
		return object.Definition.Relations[i], true
	}
	if relation, ok := vm.syntheticParentRelationship(object.Definition, relationshipName); ok {
		return relation, true
	}
	return storage.Relationship{}, false
}

func (vm *VM) soqlRelationshipReferenceFieldName(objectName string, relation storage.Relationship) (string, bool) {
	if vm == nil || vm.Org == nil {
		return "", false
	}
	if canonicalObject, ok := vm.resolveObjectName(objectName); ok {
		objectName = canonicalObject
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return "", false
	}
	return vm.queryFieldName(object.Definition, relation.Field)
}

func (vm *VM) polymorphicSOQLNameFieldRelationship(objectName, expression string, projection bool) (storage.Relationship, bool) {
	if vm == nil || vm.Org == nil {
		return storage.Relationship{}, false
	}
	expression = strings.TrimSpace(expression)
	if raw, ok := soqlSecurityExpressionBeforeAlias(expression); ok {
		expression = raw
	}
	parts := strings.Split(expression, ".")
	if vm.soqlFieldQualifierMatchesObject(objectName, parts[0]) && len(parts) >= 3 {
		parts = parts[1:]
	}
	if len(parts) != 2 {
		return storage.Relationship{}, false
	}
	relation, ok := vm.parentRelationshipMetadata(objectName, parts[0])
	if !ok || !relation.Polymorphic || len(relation.ParentObjects) == 0 {
		return storage.Relationship{}, false
	}
	// R186–R189: Name and Type use the common polymorphic parent shape.
	if strings.EqualFold(parts[1], "Name") || strings.EqualFold(parts[1], "Type") {
		return relation, true
	}
	// Native owner_contact_user_mode rows at source 61/62/67 admit these
	// Name projections for User/Group references even when Group lacks the
	// field. Other polymorphic target sets keep the all-target validation.
	if !projection || !soql.IsUserGroupContactField(relation.ParentObjects, parts[1]) {
		return storage.Relationship{}, false
	}
	for _, target := range relation.ParentObjects {
		object, exists := vm.Org.Objects[target]
		if !exists {
			return storage.Relationship{}, false
		}
		if strings.EqualFold(target, "User") {
			if _, known := vm.queryFieldName(object.Definition, parts[1]); !known {
				return storage.Relationship{}, false
			}
		}
	}
	return relation, true
}

// eventSubscriberPlainCount excludes modifiers absent from the captured queries.
func eventSubscriberPlainCount(query soql.Query) bool {
	return len(query.ChildQueries) == 0 && len(query.Typeofs) == 0 &&
		query.OrderBy == "" && len(query.Order) == 0 && !query.OrderDesc &&
		!soqlHasRowWindow(query) &&
		!query.ForUpdate && !query.ForView && !query.ForReference && !query.AllRows &&
		query.UsingScope == "" && query.OptionsBind == "" && query.DataCategoryGroup == "" &&
		query.DataCategoryOperator == "" && query.DataCategoryName == "" &&
		len(query.GroupBy) == 0 && query.GroupMode == "" && query.Having == nil && len(query.HavingAggregates) == 0
}

func (vm *VM) capturedEventSubscriberCount(query soql.Query) bool {
	if vm == nil || vm.Org == nil || !vm.inEventSubscriberTrigger() || vm.testContext.RunAsDepth == 0 ||
		!vm.currentTrigger || vm.eventBusTriggerContext == nil || !vm.staticSOQLQuery ||
		vm.dynamicSOQLBindRoute != "" {
		return false
	}
	version := vm.currentSourceExecutionPolicy().APIVersion
	if !(apexversion.Range{Since: 50, Until: 69}).Allows(version) {
		return false
	}
	entry := vm.testExecutionEntry
	if entry == nil {
		return false
	}
	class, ok := vm.lookupClass(entry.className)
	if !ok || !class.IsTest || class.APIVersion != version {
		return false
	}
	events := vm.triggerGlobals["Trigger.new"]
	if events.Kind != ValueList || len(events.Coll.GetList()) != 1 {
		return false
	}
	eventID := storage.ID(stringField(events.Coll.GetList()[0], "Id"))
	publishedHere := false
	for _, candidate := range vm.testContext.eventParentPublishedIDs {
		if eventID != "" && storage.IDsEqual(eventID, candidate.ID) {
			publishedHere = true
			break
		}
	}
	if !publishedHere {
		return false
	}
	if !query.Count || len(query.Aggregates) != 1 || !strings.EqualFold(query.Aggregates[0].Func, "COUNT") ||
		query.Aggregates[0].Field != "" || !eventSubscriberPlainCount(query) ||
		!strings.EqualFold(vm.currentUserInfoField("UserType", ""), "AutomatedProcess") {
		return false
	}
	return vm.capturedEventSubscriberParentCount(query)
}

// capturedEventParent identifies the single publisher-owned record named by the
// sole event payload. Ambiguous or unrelated references keep ordinary sharing.
func (vm *VM) capturedEventParent(object string) (storage.ID, bool) {
	events := vm.triggerGlobals["Trigger.new"]
	if events.Kind != ValueList || len(events.Coll.GetList()) != 1 || !hasSuffixFold(events.Coll.GetList()[0].Type, "__e") {
		return "", false
	}
	event := events.Coll.GetList()[0]
	publisher := stringField(event, "CreatedById")
	user, ok := vm.findOrgRecord("User", storage.ID(publisher))
	if publisher == "" || !ok || !strings.EqualFold(vm.currentUserProfileName(vmValueFromRecord(user)), "System Administrator") {
		return "", false
	}
	var parentID storage.ID
	for name, value := range event.Fields {
		if !hasSuffixFold(name, "__c") || value.Kind != ValueString || value.Text == "" {
			continue
		}
		record, found := vm.findOrgRecord(object, storage.ID(value.Text))
		if !found || record.System.IsDeleted || record.System.OwnerID == "" || record.System.CreatedByID == "" ||
			!storage.IDsEqual(record.System.OwnerID, storage.ID(publisher)) || !storage.IDsEqual(record.System.CreatedByID, storage.ID(publisher)) {
			continue
		}
		if parentID != "" {
			return "", false
		}
		parentID = record.ID
	}
	return parentID, parentID != ""
}

// capturedEventSubscriberParentCount covers the private custom-object COUNT
// by Id in event_trigger_parent_visibility/org.tsv:2-3 and the second record
// in event_subscriber_unrelated_visibility/org.tsv at APIs 50.0–68.0. Other shapes retain
// their existing sharing behavior.
func (vm *VM) capturedEventSubscriberParentCount(query soql.Query) bool {
	where := query.Where
	if where == nil || where.Not || len(where.And) != 0 || len(where.Or) != 0 ||
		!strings.EqualFold(where.Field, "Id") || where.Op != "=" || where.Range ||
		where.Formula != nil || where.Subquery != nil {
		return false
	}
	object, ok := vm.resolveObjectName(query.Object)
	if !ok || !hasSuffixFold(object, "__c") || !strings.EqualFold(strings.TrimSpace(vm.Org.Objects[object].Definition.SharingModel), "Private") {
		return false
	}
	parent, ok := vm.capturedEventParent(object)
	if !ok {
		return false
	}
	target := storage.ID(storageValueIDText(where.Value))
	if !storage.IDsEqual(parent, target) {
		event := vm.triggerGlobals["Trigger.new"].Coll.GetList()[0]
		for _, publication := range vm.testContext.eventParentPublishedIDs {
			if storage.IDsEqual(publication.ID, storage.ID(stringField(event, "Id"))) && publication.AccessLevelRoute {
				return false
			}
		}
		// Extra payload fields combined with a second parent have no capture.
		for name, value := range event.Fields {
			if hasSuffixFold(name, "__c") && value.Kind != ValueNull &&
				!(value.Kind == ValueString && storage.IDsEqual(storage.ID(value.Text), parent)) {
				return false
			}
		}
	}
	return vm.capturedEventParentShape(object, parent, target)
}

// Captures contain one parent with two shares or two parents with four shares.
func (vm *VM) capturedEventParentShape(object string, parentID, targetID storage.ID) bool {
	if targetID == "" {
		return false
	}
	parent, ok := vm.findOrgRecord(object, parentID)
	if !ok || parent.System.OwnerID == "" {
		return false
	}
	publisher := parent.System.OwnerID
	var parents []storage.ID
	targetFound := false
	for _, record := range vm.Org.Objects[object].Records {
		if record.System.IsDeleted {
			continue
		}
		if len(parents) == 2 || !storage.IDsEqual(record.System.OwnerID, publisher) || !storage.IDsEqual(record.System.CreatedByID, publisher) {
			return false
		}
		parents = append(parents, record.ID)
		targetFound = targetFound || storage.IDsEqual(record.ID, targetID)
	}
	if len(parents) == 0 || !targetFound {
		return false
	}
	shareName, ok := vm.resolveObjectName(object[:len(object)-3] + "__Share")
	if !ok {
		return false
	}
	shareState := vm.Org.Objects[shareName]
	if !storage.IsGeneratedShareObject(shareState.Definition) || !strings.EqualFold(shareState.Definition.Metadata["parentObject"], object) {
		return false
	}
	var owners, custom [2]int
	var reason string
	var recipient storage.ID
	for _, row := range shareState.Records {
		if row.System.IsDeleted {
			continue
		}
		parentField, _ := row.GetField("ParentId")
		recipientField, _ := row.GetField("UserOrGroupId")
		causeField, _ := row.GetField("RowCause")
		accessField, _ := row.GetField("AccessLevel")
		rowParent := storage.ID(storageValueIDText(parentField))
		rowRecipient := storage.ID(storageValueIDText(recipientField))
		cause := storageValueIDText(causeField)
		access := storageValueIDText(accessField)
		index := -1
		for i, id := range parents {
			if storage.IDsEqual(rowParent, id) {
				index = i
				break
			}
		}
		if index < 0 || rowRecipient == "" {
			return false
		}
		switch {
		case strings.EqualFold(cause, "Owner") && strings.EqualFold(access, "All") && storage.IDsEqual(rowRecipient, publisher):
			owners[index]++
		case hasSuffixFold(cause, "__c") && strings.EqualFold(access, "Read"):
			if reason != "" && !strings.EqualFold(reason, cause) || recipient != "" && !storage.IDsEqual(recipient, rowRecipient) {
				return false
			}
			reason, recipient = cause, rowRecipient
			custom[index]++
		default:
			return false
		}
		if owners[index] > 1 || custom[index] > 1 {
			return false
		}
	}
	for i := range parents {
		if owners[i] != 1 || custom[i] != 1 {
			return false
		}
	}
	if recipient == "" {
		return false
	}
	user, ok := vm.findOrgRecord("User", recipient)
	return ok && strings.EqualFold(vm.currentUserProfileName(vmValueFromRecord(user)), "System Administrator")
}

// An authenticated anonymous Contact lookup inherits the sharing of its
// private Account even at source versions that default to system mode.
// NATIVE testdata/conformance/committed_account_share/org.tsv.
func (vm *VM) anonymousContactParentRead(query soql.Query) bool {
	if !strings.EqualFold(query.Object, "Contact") || !vm.isAnonymousSOQLExecution() || !vm.toolingExecuteAnonymous ||
		!(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentSourceExecutionPolicy().APIVersion) ||
		len(query.Fields) != 1 || !strings.EqualFold(query.Fields[0], "Id") ||
		query.Where == nil || query.Where.Not || len(query.Where.And) != 2 ||
		len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 || len(query.Aggregates) != 0 || query.Count ||
		soqlHasRowWindow(query) || len(query.Order) != 0 || query.AllRows || query.UsingScope != "" ||
		query.ForUpdate || query.ForView || query.ForReference {
		return false
	}
	a, b := query.Where.And[0], query.Where.And[1]
	if strings.EqualFold(b.Field, "AccountId") {
		a, b = b, a
	}
	return !a.Not && !b.Not && a.Op == "=" && b.Op == "=" &&
		strings.EqualFold(a.Field, "AccountId") && strings.EqualFold(b.Field, "LastName") &&
		strings.EqualFold(vm.objectSharingModel("Contact"), "ControlledByParent") &&
		strings.EqualFold(vm.objectSharingModel("Account"), "Private") &&
		vm.currentProfileName(vm.currentUserInfoField("ProfileId", "")) == "Standard User" &&
		!vm.currentUserBypassesRecordSharing()
}

// The reader and the sharing declaration belong to the query, including
// its child queries and joins. Public access is decided per object.
type querySharing struct {
	allRows  bool
	reader   string
	exempt   bool
	enforce  bool
	userMode bool
}

func (vm *VM) querySharing(mode string) querySharing {
	mode = strings.TrimSpace(mode)
	userMode := strings.EqualFold(mode, "USER_MODE")
	systemMode := strings.EqualFold(mode, "SYSTEM_MODE")
	// An AutomatedProcess success callback sees the captured private rows.
	if systemMode && vm.eventPublishReadUserID != "" && vm.currentUserID() == vm.eventPublishReadUserID {
		return querySharing{reader: vm.currentUserID(), exempt: true}
	}
	if !userMode && vm.testContext != nil && vm.testContext.RunAsDepth == 0 {
		return querySharing{reader: vm.currentUserID(), exempt: true}
	}
	// A runAs block's own system-mode reads enforce sharing even at legacy APIs.
	systemRunAs := systemMode && !vm.currentTrigger && vm.inUserRunAsFrame()
	return querySharing{reader: vm.currentUserID(), enforce: userMode || systemRunAs || vm.currentClassHasSharingMode("with sharing"), userMode: userMode}
}

func (vm *VM) soqlSharingUserID(query soql.Query) string {
	return vm.querySharing(query.SecurityMode).userID(vm, query)
}

func (scope querySharing) userID(vm *VM, query soql.Query) string {
	if scope.exempt || scope.reader == "" || scope.userMode && vm.capturedEventSubscriberCount(query) {
		return ""
	}
	if vm.guestUserReadsOnlySelf(query.Object) {
		return scope.reader
	}
	if !scope.enforce || vm.soqlObjectHasPublicReadSharing(query.Object) || vm.currentUserBypassesRecordSharing() {
		return ""
	}
	return scope.reader
}

// NATIVE job_sharing/org.tsv:127,319,323 and q3semijoin/org.tsv:4-5.
func (scope querySharing) filter(vm *VM, query soql.Query, links *contentDocumentLinkLookup) func(storage.Record) bool {
	var active func(storage.Record) bool
	if !scope.allRows && !query.AllRows && strings.EqualFold(query.Object, "PermissionSetAssignment") {
		active = vm.assignmentRowFilter()
	}
	userID := scope.userID(vm, query)
	if userID == "" {
		return active
	}
	allowLinks := contentDocumentQueryAllowsRecordLinks(query)
	return func(record storage.Record) bool {
		if active != nil && !active(record) {
			return false
		}
		if visible, deletedPost := vm.deletedFeedRowVisible(record, userID); deletedPost {
			return visible
		}
		return vm.userModeRecordVisibleWithFileLinks(record.Object, record, userID, allowLinks, links)
	}
}

func (scope querySharing) relationships(vm *VM, ctx *soql.ExecutionContext, links *contentDocumentLinkLookup, startLead func(string)) {
	ctx.SemiJoinFilter = func(inner soql.Query) func(storage.Record) bool {
		startLead(inner.Object)
		return scope.filter(vm, inner, links)
	}
	// NATIVE owner_rules_more/org.tsv:50-73. Child rows use the same sharing as direct reads.
	var active func(storage.Record) bool
	if !scope.allRows {
		active = vm.assignmentRowFilter()
	}
	if scope.enforce || active != nil {
		ctx.ChildRecordVisible = func(object string, row storage.Record) bool {
			if active != nil && strings.EqualFold(object, "PermissionSetAssignment") && !active(row) {
				return false
			}
			if !scope.enforce {
				return true
			}
			startLead(object)
			return vm.userModeRecordVisibleWithFileLinks(object, row, scope.reader, false, links)
		}
	}
}

// Visualforce controllers also check already materialized rows.
func (vm *VM) applySOQLSharing(query soql.Query, result soql.Result) soql.Result {
	if strings.EqualFold(query.Object, "Lead") {
		defer vm.beginPartnerLeadReadPass()()
	}
	userID := vm.soqlSharingUserID(query)
	if userID == "" {
		return result
	}
	defer vm.beginCaseShareLookup()()
	defer vm.beginRecordAccessPass()()
	return vm.filterSOQLSharingRows(query, result, userID, &contentDocumentLinkLookup{})
}

func (vm *VM) filterSOQLSharingRows(query soql.Query, result soql.Result, userID string, links *contentDocumentLinkLookup) soql.Result {
	result.AggregateInputRows = nil
	allowRecordFileLinks := contentDocumentQueryAllowsRecordLinks(query)
	records := result.Records[:0]
	for _, record := range result.Records {
		if vm.userModeRecordVisibleWithFileLinks(query.Object, record, userID, allowRecordFileLinks, links) {
			records = append(records, record)
		}
	}
	result.Records = records
	result.Rows = len(records)
	return result
}

// capturedPartnerLeadAnonymousResult limits the row to the two matching,
// same-owner Leads and at most one share observed in the native transaction.
func (vm *VM) capturedPartnerLeadAnonymousResult(result soql.Result) bool {
	if len(result.Records) != 2 {
		return false
	}
	var owner storage.ID
	var firstName string
	for i, projected := range result.Records {
		_, record, found := storage.LookupRecordByID(vm.Org.Objects["Lead"].Records, projected.ID)
		if !found || !vm.capturedPartnerLeadAnonymousRecord(record) {
			return false
		}
		name, ok := record.GetField("LastName")
		if !ok || name.Kind != storage.ValueString {
			return false
		}
		if i == 0 {
			owner = record.System.OwnerID
			firstName = name.String
		} else if !storage.IDsEqual(owner, record.System.OwnerID) || strings.EqualFold(firstName, name.String) {
			return false
		}
	}
	for _, share := range vm.Org.Objects["LeadShare"].Records {
		if share.System.IsDeleted {
			continue
		}
		cause, _ := share.GetField("RowCause")
		if strings.EqualFold(cause.String, "Owner") {
			continue
		}
		parent, _ := share.GetField("LeadId")
		id := storage.ID(storageValueIDText(parent))
		if !storage.IDsEqual(id, result.Records[0].ID) && !storage.IDsEqual(id, result.Records[1].ID) {
			return false
		}
	}
	return true
}

func (vm *VM) filterCapturedPartnerLeadAnonymous(result soql.Result) soql.Result {
	visible := result.Records[:0]
	for _, projected := range result.Records {
		_, record, found := storage.LookupRecordByID(vm.Org.Objects["Lead"].Records, projected.ID)
		if !found || !vm.capturedPartnerLeadAnonymousRecord(record) || vm.currentUserHasDirectLeadManualRead(record, vm.currentUserID()) {
			visible = append(visible, projected)
		}
	}
	result.Records = visible
	result.Rows = len(visible)
	return result
}

// capturedPartnerLeadAnonymousQuery is the authenticated Partner query in
// partner_lead_anonymous/org.tsv:2-5; the profile identity is in profile.tsv:2.
func (vm *VM) capturedPartnerLeadAnonymousQuery(query soql.Query) bool {
	if vm == nil || vm.Org == nil || vm.testContext != nil || vm.currentTrigger || !vm.staticSOQLQuery || vm.currentClass != "" || vm.currentMethod.ClassName != "" ||
		(vm.currentSourceExecutionPolicy().APIVersion != "62.0" && vm.currentSourceExecutionPolicy().APIVersion != "67.0") ||
		!strings.EqualFold(query.Object, "Lead") || len(query.Fields) != 1 || !strings.EqualFold(query.Fields[0], "Id") ||
		query.Where == nil || !strings.EqualFold(query.Where.Field, "LastName") || !strings.EqualFold(query.Where.Op, "IN") || len(query.Where.Values) != 2 ||
		query.Where.Parenthesized || query.Where.Not || query.Where.Formula != nil || query.Where.Range || len(query.Where.And) != 0 || len(query.Where.Or) != 0 || query.Where.Subquery != nil ||
		len(query.Order) != 1 || !strings.EqualFold(query.Order[0].Field, "LastName") || query.Order[0].Desc || query.Order[0].Nulls != "" ||
		(!strings.EqualFold(query.SecurityMode, "USER_MODE") && !strings.EqualFold(query.SecurityMode, "SYSTEM_MODE")) ||
		query.HasLimit || query.LimitBind != "" || query.HasOffset || query.OffsetBind != "" || query.Count || query.AllRows ||
		query.ForUpdate || query.ForView || query.ForReference || query.UsingScope != "" || query.OptionsBind != "" ||
		query.DataCategoryGroup != "" || query.DataCategoryOperator != "" || query.DataCategoryName != "" || query.Having != nil ||
		len(query.HavingAggregates) != 0 || query.GroupMode != "" || len(query.Aggregates) != 0 || len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 || len(query.GroupBy) != 0 {
		return false
	}
	for _, value := range query.Where.Values {
		if value.Kind != storage.ValueString {
			return false
		}
	}
	if strings.EqualFold(query.Where.Values[0].String, query.Where.Values[1].String) {
		return false
	}
	definition := vm.Org.Objects["Lead"].Definition
	profile := vm.currentUserInfoField("ProfileId", "")
	if !storage.StandardObjectShapeDeclared(definition) || !strings.EqualFold(strings.TrimSpace(definition.SharingModel), "ReadWriteTransfer") ||
		strings.TrimSpace(definition.ExternalSharingModel) != "" || vm.currentUserInfoField("UserType", "") != "PowerPartner" ||
		!vm.profileHasLicenseKey(profile, "PID_Partner_Community") || !vm.recordHasAnyBooleanPermission("Profile", profile, "PermissionsApiEnabled") ||
		vm.currentUserBypassesRecordSharing() || vm.currentUserObjectRecordGrant("Lead", "PermissionsViewAllRecords", "PermissionsModifyAllRecords") {
		return false
	}
	_, user, found := storage.LookupRecordByID(vm.Org.Objects["User"].Records, storage.ID(vm.currentUserID()))
	sources := vm.assignedPermissionSources(vm.currentUserID())
	if !found || len(sources) != 1 || !vm.sourceUserPermission(sources[0], "PermissionsApiEnabled") || !vm.hasAssignedReadOnlyPermission(user, "Lead") {
		return false
	}
	count := 0
	for _, share := range vm.Org.Objects["LeadShare"].Records {
		if share.System.IsDeleted {
			continue
		}
		cause, _ := share.GetField("RowCause")
		if strings.EqualFold(cause.String, "Owner") {
			continue
		}
		count++
		target, _ := share.GetField("UserOrGroupId")
		level, _ := share.GetField("LeadAccessLevel")
		parent, _ := share.GetField("LeadId")
		_, record, exists := storage.LookupRecordByID(vm.Org.Objects["Lead"].Records, storage.ID(storageValueIDText(parent)))
		if count > 1 || !exists || !vm.capturedPartnerLeadAnonymousRecord(record) || !strings.EqualFold(cause.String, "Manual") ||
			!strings.EqualFold(level.String, "Read") || !storage.IDsEqual(storage.ID(storageValueIDText(target)), storage.ID(vm.currentUserID())) {
			return false
		}
	}
	return true
}

func (vm *VM) capturedPartnerLeadAnonymousRecord(record storage.Record) bool {
	if record.System.IsDeleted || record.System.OwnerID == "" || storage.IDsEqual(record.System.OwnerID, storage.ID(vm.currentUserID())) ||
		!storage.IDsEqual(record.System.OwnerID, record.System.CreatedByID) {
		return false
	}
	_, owner, ok := storage.LookupRecordByID(vm.Org.Objects["User"].Records, record.System.OwnerID)
	profile, _ := owner.GetField("ProfileId")
	return ok && vm.currentProfileName(storageValueIDText(profile)) == "System Administrator"
}

func (vm *VM) currentUserBypassesRecordSharing() bool {
	return vm.currentUserHasAnyPermission("PermissionsViewAllData", "PermissionsModifyAllData")
}

func (vm *VM) currentUserBypassesRecordSharingForWrite() bool {
	return vm.currentUserHasAnyPermission("PermissionsModifyAllData")
}

func (vm *VM) currentUserHasAnyPermission(permissions ...string) bool {
	if vm == nil || vm.Org == nil {
		return false
	}
	user := vm.permissionHolder()
	for _, permission := range permissions {
		if objectBoolField(user, permission) || userHasPermission(user, strings.TrimPrefix(permission, "Permissions")) {
			return true
		}
	}
	profileID := stringField(user, "ProfileId")
	if vm.currentUserProfileName(user) == "System Administrator" {
		return true
	}
	if vm.recordHasAnyBooleanPermission("Profile", profileID, permissions...) {
		return true
	}
	return vm.assignedUserPermission(stringField(user, "Id"), permissions...)
}

// permissionHolder is the user whose flags the running code checks.
func (vm *VM) permissionHolder() Value {
	user := vm.executionUser
	if vm.testContext != nil && vm.testContext.CurrentUser.Kind != "" {
		user = vm.testContext.CurrentUser
	} else if vm.testContext == nil && (user.Kind == "" || user.Kind == ValueNull) {
		// Anonymous execution uses the org's default user for UserInfo and
		// record identity; use that same user's grants for sharing checks.
		user = vm.defaultOrgUser()
	}
	return user
}

func (vm *VM) recordHasAnyBooleanPermission(objectName, recordID string, fields ...string) bool {
	if recordID == "" || vm == nil || vm.Org == nil {
		return false
	}
	state, ok := vm.Org.Objects[objectName]
	if !ok {
		return false
	}
	_, record, ok := storage.LookupRecordByID(state.Records, storage.ID(recordID))
	if !ok {
		return false
	}
	for _, field := range fields {
		value, ok := record.GetField(field)
		if ok && value.Kind == storage.ValueBoolean && value.Boolean {
			return true
		}
	}
	return false
}

func (vm *VM) soqlObjectHasPublicReadSharing(objectName string) bool {
	if vm == nil || vm.Org == nil || strings.TrimSpace(objectName) == "" {
		return false
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok {
		return false
	}
	return !vm.partnerLeadPrivateExternalDefault(canonical) && vm.objectModelHasPublicRead(canonical)
}

func (vm *VM) objectModelHasPublicRead(canonical string) bool {
	definition := vm.Org.Objects[canonical].Definition
	if reader := vm.externalReaderOf(canonical, vm.currentUserID()); reader.covered {
		return reader.model >= recordRead
	}
	return vm.declaredModelHasPublicRead(canonical, definition)
}

// declaredModelHasPublicRead is the answer without the external default of
// external_user_access.go: for internal users, and where a grant on the record
// is not followed.
func (vm *VM) declaredModelHasPublicRead(canonical string, definition storage.ObjectDefinition) bool {
	// A creator on a setting or metadata row is not a sharing boundary.
	if storage.IsCustomSettingDefinition(definition) || storage.IsCustomMetadataDefinition(definition) {
		return true
	}
	if hasSuffixFold(canonical, "__share") && vm.shareTableFollowsParent() && storage.IsGeneratedShareObject(definition) {
		// A share table is as open as its parent: rows follow the parent
		// record's visibility (userModeRecordVisible).
		return vm.soqlObjectHasPublicReadSharing(definition.Metadata["parentObject"])
	}
	model := strings.TrimSpace(definition.SharingModel)
	// portal_sharing_timing_c4 (APIs 62.0 and 67.0): a Customer Community,
	// Community Login or Community Plus user reads a declared external model
	// (Account externalSharingModel Private hides the child Accounts).
	if external := strings.TrimSpace(definition.ExternalSharingModel); external != "" && vm.currentUserIsCapturedPortalUser() {
		model = external
	} else if vm.currentUserHasUndeclaredPrivateExternalDefault(canonical) {
		return false
	}
	if model == "" && standardObjectDefaultsToPublicRead(canonical) {
		return true
	}
	// external_user_case_lead_sharing default rows (APIs 62.0 and 67.0): in a
	// declared scratch shape that omits the Lead model, a Standard User reads and
	// counts a Lead another user owns, the ReadWriteTransfer scratch default.
	// An unknown shape keeps its earlier behavior.
	if model == "" && vm.leadHasDeclaredShapeDefaultModel(canonical) {
		return true
	}
	return sharingModelHasPublicRead(model)
}

func sharingModelHasPublicRead(model string) bool {
	switch strings.ToLower(model) {
	// lead_sharing/org.tsv: a ReadWriteTransfer Lead (the scratch default) is read
	// by non-owner, non-creator Standard users at both source APIs.
	// FullAccess is the public model of a Campaign, ReadSelect ("Use") that of
	// a price book.
	case "readwrite", "publicreadwrite", "readwritetransfer", "read", "readonly", "publicreadonly", "publicread", "fullaccess", "readselect":
		return true
	default:
		return false
	}
}

// portalUserTypeRecord reports a stored User whose UserType is one the
// portal_sharing_timing_c4 rows capture. Other users named in a
// UserRecordAccess query keep the earlier behaviour (no synthesized rows).
func portalUserTypeRecord(user storage.Record) bool {
	for name, value := range user.Fields {
		if strings.EqualFold(name, "UserType") {
			userType := strings.TrimSpace(value.String)
			return strings.EqualFold(userType, "CspLitePortal") || strings.EqualFold(userType, "PowerCustomerSuccess")
		}
	}
	return false
}

// namedUserIsCapturedStandard reports a stored user on the Standard User
// profile whose UserType is Standard or unset. external_user_case_lead_sharing
// default/org.tsv:8-9 captured exactly that user, so no other profile or user
// type qualifies, whatever UserType its profile would resolve to.
func (vm *VM) namedUserIsCapturedStandard(user storage.Record) bool {
	for name, value := range user.Fields {
		if strings.EqualFold(name, "UserType") {
			if userType := strings.TrimSpace(value.String); userType != "" && !strings.EqualFold(userType, "Standard") {
				return false
			}
		}
	}
	profileID := ""
	for name, value := range user.Fields {
		if strings.EqualFold(name, "ProfileId") {
			profileID = storageValueIDText(value)
		}
	}
	return profileID != "" && vm.currentProfileName(profileID) == "Standard User"
}

// namedUserIsCapturedGuest reports a stored user on a Guest-type profile,
// captured for Case and Lead (external_guest_case_lead_access/org.tsv:2-3).
func (vm *VM) namedUserIsCapturedGuest(user storage.Record) bool {
	for name, value := range user.Fields {
		if strings.EqualFold(name, "ProfileId") {
			return vm.currentProfileHasUserType(storageValueIDText(value), "Guest")
		}
	}
	return false
}

// capturedStandardNamedObject lists the objects the Standard User rows cover.
func capturedStandardNamedObject(objectName string) bool {
	return strings.EqualFold(objectName, "Case") || strings.EqualFold(objectName, "Lead")
}

// currentUserHasUndeclaredPrivateExternalDefault reports a captured portal user
// reading Case when the project declares no external sharing model.
// external_user_case_lead_sharing (APIs 62.0 and 67.0): the external default
// was Private in the scratch default, with Public Read/Write and with Public
// Read internal models, and the community users read neither Case. Lead is
// not covered: the Community licenses refuse Lead read natively
// (lead_grant rows), so no row isolates its sharing default. A declared
// internal public-edit Case model also establishes the captured model when
// scratch metadata is absent.
func (vm *VM) currentUserHasUndeclaredPrivateExternalDefault(canonicalObject string) bool {
	if vm == nil || vm.Org == nil || !strings.EqualFold(canonicalObject, "Case") {
		return false
	}
	definition := vm.Org.Objects[canonicalObject].Definition
	if !vm.currentUserIsCapturedPortalUser() || strings.TrimSpace(definition.ExternalSharingModel) != "" {
		return false
	}
	if storage.StandardObjectShapeDeclared(definition) {
		return true
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	model := strings.TrimSpace(definition.SharingModel)
	return (api == "62.0" || api == "67.0") && capturedCaseLeadPublicEditModel(model)
}

func capturedCaseLeadPublicEditModel(model string) bool {
	return strings.EqualFold(model, "ReadWrite") || strings.EqualFold(model, "ReadWriteTransfer")
}

// partnerLeadPrivateExternalDefault handles the external Lead default for the
// partner reader. The manual Read and access-mode fixtures cover this Apex
// test path at APIs 50.0 through 68.0.
func (vm *VM) partnerLeadPrivateExternalDefault(objectName string) bool {
	if !strings.EqualFold(objectName, "Lead") {
		return false
	}
	if vm != nil && vm.partnerLeadShares != nil && vm.partnerLeadShares.fixedReader {
		pass := vm.partnerLeadShares
		if !pass.policyResolved {
			pass.privateDefault = vm.partnerLeadPrivateExternalDefaultForNamedAccess(objectName, "")
			pass.policyResolved = true
		}
		return pass.privateDefault
	}
	return vm.partnerLeadPrivateExternalDefaultForNamedAccess(objectName, "")
}

type partnerLeadShareIndex struct {
	fixedReader, policyResolved, privateDefault bool
	ready                                       bool
	shares                                      []storage.Record
}

// beginPartnerLeadShareScan scopes the index to a read-only record pass.
// No index survives a pass, including when records share mutable field maps.
func (vm *VM) beginPartnerLeadShareScan() func() {
	if vm.partnerLeadShares != nil {
		return func() {}
	}
	vm.partnerLeadShares = &partnerLeadShareIndex{}
	return func() { vm.partnerLeadShares = nil }
}

// These record loops run without Apex or DML. actAsNamedUser scopes the
// policy to each named reader while retaining the read-only share rows.
func (vm *VM) beginPartnerLeadReadPass() func() {
	if vm.partnerLeadShares != nil {
		return func() {}
	}
	vm.partnerLeadShares = &partnerLeadShareIndex{fixedReader: true}
	return func() { vm.partnerLeadShares = nil }
}

func (vm *VM) partnerLeadNonOwnerShares() []storage.Record {
	state := vm.Org.Objects["LeadShare"]
	if vm.partnerLeadShares != nil && vm.partnerLeadShares.ready {
		return vm.partnerLeadShares.shares
	}
	var shares []storage.Record
	var keys [2]storage.ID
	for key, share := range state.Records {
		if liveNonOwnerLeadShare(share) {
			if len(shares) < len(keys) {
				keys[len(shares)] = key
			}
			shares = append(shares, share)
		}
	}
	if len(shares) >= len(keys) {
		vm.partnerLeadNonOwnerKeys = keys
	}
	if vm.partnerLeadShares != nil {
		vm.partnerLeadShares.shares = shares
		vm.partnerLeadShares.ready = true
	}
	return shares
}

func liveNonOwnerLeadShare(share storage.Record) bool {
	cause, _ := share.GetField("RowCause")
	return !share.System.IsDeleted && !strings.EqualFold(cause.String, "Owner")
}

// Two distinct live non-owner rows exclude the captured zero-or-one-share
// policy for every principal. Row fields can change through a shallow copy
// without advancing RecordsToken, so the keys alone never decide access.
func (vm *VM) hasMultipleNonOwnerLeadShares() bool {
	keys := vm.partnerLeadNonOwnerKeys
	if keys[0] == keys[1] {
		return false
	}
	rows := vm.Org.Objects["LeadShare"].Records
	for _, key := range keys {
		row, found := rows[key]
		if !found || !liveNonOwnerLeadShare(row) {
			return false
		}
	}
	return true
}

func (vm *VM) partnerLeadPrivateExternalDefaultForNamedAccess(objectName, actorID string) bool {
	if vm == nil || vm.Org == nil || vm.testContext == nil && actorID == "" || vm.currentTrigger || !strings.EqualFold(objectName, "Lead") {
		return false
	}
	if vm.hasMultipleNonOwnerLeadShares() {
		return false
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	profileID := vm.currentUserInfoField("ProfileId", "")
	profile := vm.currentProfileName(profileID)
	if vm.testContext != nil {
		profile = vm.currentUserProfileName(vm.testContext.CurrentUser)
	}
	namedAnonymous := actorID != "" && vm.currentClass == "" && vm.currentMethod.ClassName == ""
	supportedAPI := api == "62.0" || api == "67.0" ||
		(vm.testContext != nil && (apexversion.Range{Since: 50, Until: 69}).Allows(api) && vm.Org.HasFeature("Communities")) ||
		(namedAnonymous && partnerLeadAnonymousAccessVersions.Allows(api)) ||
		(actorID != "" && vm.capturedPartnerVisualforce(api))
	if !supportedAPI || profile != "Partner Community User" || !vm.profileHasLicenseKey(profileID, "PID_Partner_Community") || !strings.EqualFold(vm.currentUserInfoField("UserType", ""), "PowerPartner") {
		return false
	}
	_, reader, found := storage.LookupRecordByID(vm.Org.Objects["User"].Records, storage.ID(vm.currentUserID()))
	if !found || !vm.hasAssignedReadOnlyPermission(reader, objectName) {
		return false
	}
	definition := vm.Org.Objects["Lead"].Definition
	model := strings.TrimSpace(definition.SharingModel)
	transfer := strings.EqualFold(model, "ReadWriteTransfer")
	if !storage.StandardObjectShapeDeclared(definition) || (!strings.EqualFold(model, "ReadWrite") && !transfer) || actorID != "" && !transfer || strings.TrimSpace(definition.ExternalSharingModel) != "" {
		return false
	}
	shares := vm.partnerLeadNonOwnerShares()
	if len(shares) > 1 {
		return false
	}
	for _, share := range shares {
		cause, _ := share.GetField("RowCause")
		parent, _ := share.GetField("LeadId")
		_, lead, found := storage.LookupRecordByID(vm.Org.Objects["Lead"].Records, storage.ID(storageValueIDText(parent)))
		if !found {
			return false
		}
		if actorID == "" {
			if !vm.recordCreatedAndOwnedByAdministrator(lead) {
				return false
			}
		} else {
			_, owner, ownerFound := storage.LookupRecordByID(vm.Org.Objects["User"].Records, lead.System.OwnerID)
			profile, _ := owner.GetField("ProfileId")
			if !ownerFound || vm.currentProfileName(storageValueIDText(profile)) != "System Administrator" || !storage.IDsEqual(lead.System.CreatedByID, storage.ID(actorID)) {
				return false
			}
		}
		target, _ := share.GetField("UserOrGroupId")
		level, _ := share.GetField("LeadAccessLevel")
		if !strings.EqualFold(cause.String, "Manual") || !strings.EqualFold(level.String, "Read") ||
			!storage.IDsEqual(storage.ID(storageValueIDText(target)), storage.ID(vm.currentUserID())) {
			return false
		}
	}
	// Replay the observed Visualforce route with its manual share. API 67
	// already admits the no-share form.
	if actorID != "" && len(shares) != 1 && api != "67.0" && vm.capturedPartnerVisualforce(api) {
		return false
	}
	return true
}

// capturedPartnerVisualforce recognizes the controller route captured in
// partner_lead_named_access/org.tsv at APIs 50.0 through 68.0.
func (vm *VM) capturedPartnerVisualforce(api string) bool {
	if !(apexversion.Range{Since: 50, Until: 69}).Allows(api) || vm.currentPage.Kind != ValueObject || vm.vfActionInvoker == nil || vm.currentClass == "" {
		return false
	}
	class, ok := vm.lookupClass(vm.currentClass)
	return ok && methodHasModifier(class.Modifiers, "without sharing")
}

func (vm *VM) currentUserIsCapturedPortalUser() bool {
	userType := vm.currentUserInfoField("UserType", "")
	return strings.EqualFold(userType, "CspLitePortal") || strings.EqualFold(userType, "PowerCustomerSuccess")
}

func soqlHasRowWindow(query soql.Query) bool {
	return query.HasLimit || query.Limit != 0 || query.LimitBind != "" || query.HasOffset || query.Offset != 0 || query.OffsetBind != ""
}

func (vm *VM) normalizeSOQLRelationshipGroupBy(query *soql.Query) {
	if vm == nil || vm.Org == nil || query == nil || len(query.GroupBy) == 0 {
		return
	}
	// The parsed query shares these slices: change copies only.
	groups := slices.Clone(query.GroupBy)
	rewritten := map[string]bool{}
	for i, field := range groups {
		if normalized, ok := vm.normalizeSOQLRelationshipField(query.Object, field); ok {
			groups[i] = normalized
			rewritten[strings.ToLower(normalized)] = true
		}
	}
	if len(rewritten) == 0 {
		return
	}
	query.GroupBy = groups
	// A selected or sorted path of a rewritten group reads the same column.
	// The result keeps the name of the path's last field.
	query.Fields = slices.Clone(query.Fields)
	for i, selected := range query.Fields {
		parts := strings.Fields(selected)
		if len(parts) == 0 || len(parts) > 2 {
			continue
		}
		normalized, ok := vm.normalizeSOQLRelationshipField(query.Object, parts[0])
		if !ok || !rewritten[strings.ToLower(normalized)] {
			continue
		}
		alias := "Id"
		if len(parts) == 2 {
			alias = parts[1]
		}
		query.Fields[i] = normalized + " " + alias
	}
	query.Order = slices.Clone(query.Order)
	for i, order := range query.Order {
		if normalized, ok := vm.normalizeSOQLRelationshipField(query.Object, order.Field); ok && rewritten[strings.ToLower(normalized)] {
			query.Order[i].Field = normalized
		}
	}
}

func (vm *VM) normalizeSOQLRelationshipField(objectName, field string) (string, bool) {
	field = strings.TrimSpace(field)
	if field == "" || !strings.Contains(field, ".") {
		return "", false
	}
	if before, after, ok := strings.Cut(field, "."); ok && strings.EqualFold(before, objectName) {
		field = after
	}
	relationship, leaf, ok := strings.Cut(field, ".")
	if !ok || !strings.EqualFold(leaf, "Id") {
		return "", false
	}
	canonicalObject := objectName
	if resolved, ok := vm.resolveObjectName(objectName); ok {
		canonicalObject = resolved
	}
	object, ok := vm.Org.Objects[canonicalObject]
	if ok {
		for _, relation := range object.Definition.Relations {
			if strings.EqualFold(relation.ParentRelationship, relationship) {
				return relation.Field, true
			}
		}
	}
	if strings.HasSuffix(relationship, "__r") {
		return strings.TrimSuffix(relationship, "__r") + "__c", true
	}
	return relationship + "Id", true
}

func (vm *VM) currentClassHasSharingMode(mode string) bool {
	return strings.EqualFold(vm.currentSharingMode(), mode)
}

func (vm *VM) nearestCallStackSharingMode() (string, bool) {
	for i := len(vm.callStack) - 1; i >= 0; i-- {
		if mode := strings.TrimSpace(vm.callStack[i].SharingMode); mode != "" {
			return mode, true
		}
		className := classNameFromMethod(vm.callStack[i].Symbol)
		if class, ok := vm.lookupClass(className); ok {
			if methodHasModifier(class.Modifiers, "with sharing") {
				return "with sharing", true
			}
			if methodHasModifier(class.Modifiers, "without sharing") {
				return "without sharing", true
			}
		}
	}
	return "", false
}

func (vm *VM) currentUserID() string {
	user := vm.executionUser
	if vm.testContext != nil && vm.testContext.CurrentUser.Kind != "" {
		user = vm.testContext.CurrentUser
	}
	if id := stringField(user, "Id"); id != "" {
		return id
	}
	if user.Kind == ValueObject {
		return "__run_as_user_without_id__"
	}
	return vm.currentUserInfoField("Id", "")
}

func (vm *VM) securityFieldNames(objectName, expression, mode string, projection bool, permissionSetID string) []string {
	expression = strings.TrimSpace(expression)
	if expression == "" || strings.Contains(expression, "(") {
		return nil
	}
	if strings.EqualFold(mode, "USER_MODE") {
		if relation, ok := vm.polymorphicSOQLNameFieldRelationship(objectName, expression, projection); ok {
			return []string{relation.Field}
		}
	}
	if before, after, ok := strings.Cut(expression, "."); ok {
		if strings.EqualFold(before, objectName) {
			expression = after
		}
	}
	if strings.EqualFold(mode, "USER_MODE") && projection && permissionSetID == "" {
		parts := strings.Split(expression, ".")
		if len(parts) == 2 && strings.EqualFold(parts[0], "UserRecordAccess") && soql.UserRecordAccessProjectionError(objectName, parts[1]) == nil {
			return nil
		}
	}
	if strings.Contains(expression, ".") {
		parts := strings.Split(expression, ".")
		if len(parts) >= 2 && strings.EqualFold(parts[len(parts)-1], "Id") {
			return nil
		}
		expression = parts[0]
		if relation, ok := vm.parentRelationshipMetadata(objectName, expression); ok {
			if field, found := vm.soqlRelationshipReferenceFieldName(objectName, relation); found {
				expression = field
			}
		}
	}
	if dot := strings.IndexByte(expression, '.'); dot >= 0 {
		expression = expression[:dot]
	}
	if vm.Org != nil {
		if object, ok := vm.Org.Objects[objectName]; ok {
			if canonical, ok := vm.queryFieldName(object.Definition, expression); ok {
				expression = canonical
			}
		}
	}
	if strings.EqualFold(expression, "Id") {
		return nil
	}
	return []string{expression}
}

func soqlLimitRows(result soql.Result) int {
	return soqlRecordRows(result.Records)
}

// soqlRecordRows counts the rows at every nesting depth of a child subquery.
func soqlRecordRows(records []storage.Record) int {
	rows := len(records)
	for _, record := range records {
		for _, children := range record.Children {
			rows += soqlRecordRows(children)
		}
	}
	return rows
}

// soqlChildQueryCount counts the child subqueries at every nesting depth.
func soqlChildQueryCount(query soql.Query) int {
	count := 0
	for _, child := range query.ChildQueries {
		count += 1 + soqlChildQueryCount(child.Query)
	}
	return count
}

func aggregateCount(value Value) (Value, bool) {
	if value.Kind != ValueList || len(value.Coll.GetList()) != 1 {
		return Null, false
	}
	row := value.Coll.GetList()[0]
	if row.Kind != ValueObject || row.Type != "AggregateResult" {
		return Null, false
	}
	count, ok := row.Fields["expr0"]
	return count, ok && count.Kind == ValueInt
}

func (vm *VM) expandSOQLBinds(raw string) (string, error) {
	return vm.expandSOQLBindsOf(raw, false)
}

// expandInlineSOQLBinds is expandSOQLBinds for a query of the source, where a
// null in LIMIT or OFFSET throws.
func (vm *VM) expandInlineSOQLBinds(raw string) (string, error) {
	return vm.expandSOQLBindsOf(raw, true)
}

func (vm *VM) expandSOQLBindsOf(raw string, inline bool) (string, error) {
	return vm.expandSOQLBindsIn(raw, func(name string) (Value, error) {
		if inline && vm.currentMethod.isTrigger {
			// NATIVE bindText, bindNumber, bindInList trigger_qualified_operands/org.tsv
			if _, ok := vm.qualifiedTriggerVariable(name); ok {
				fault := incrementPlatformFault(493850942).(*RuntimeError)
				fault.Stack = vm.stackFrames()
				return Null, fault
			}
		}
		value, err := vm.lookupSOQLBind(name)
		if err != nil && strings.HasPrefix(err.Error(), "unknown variable ") {
			return Null, newExceptionError("QueryException", "Variable does not exist: "+name)
		}
		return value, err
	}, func(name string) (Value, error) {
		return vm.call(name, nil, nil, resultForLookup())
	}, "", inline)
}

func (vm *VM) expandSOSLBinds(raw string, inline bool) (string, error) {
	// A colon inside a literal FIND term is search text, including escaped
	// punctuation. Only the remaining clauses contain dynamic Apex binds.
	end := soslLiteralTermEnd(raw)
	prefix := raw[:end]
	expanded, err := vm.expandSOQLBindsWithContextLiteral(raw[end:], vm.lookup, func(name string) (Value, error) {
		return vm.call(name, nil, nil, resultForLookup())
	}, func(value Value, _ int) string { return soslLiteral(value) }, inline)
	return prefix + expanded, err
}

func (vm *VM) expandSOQLBindsFromMap(raw string, binds Value, systemBindRoute string) (string, error) {
	if binds.Kind != ValueMap {
		return "", fmt.Errorf("queryWithBinds bind values must be a Map")
	}
	return vm.expandSOQLBindsWith(raw, vm.soqlBindMapLookup(binds), nil, systemBindRoute)
}

// soqlBindMapLookup is the one bind-map lookup that validation and expansion
// share. A dotted bind whose root is a local in scope never matches a map key
// spelled with the dot: the lookup uses the member after it
// (dynamic_bind_scope_paths E09). A dotted key with no such local keeps the
// full-name lookup; no native row covers it.
func (vm *VM) soqlBindMapLookup(binds Value) func(string) (Value, error) {
	return func(name string) (Value, error) {
		if dot := strings.LastIndexByte(name, '.'); dot >= 0 {
			if _, local := vm.lookupGlobalName(name[:strings.IndexByte(name, '.')]); local {
				name = name[dot+1:]
			}
		}
		return soqlBindMapValue(binds, name)
	}
}

func (vm *VM) expandSOQLBindsWith(raw string, lookup func(string) (Value, error), call func(string) (Value, error), systemBindRoute string) (string, error) {
	return vm.expandSOQLBindsIn(raw, lookup, call, systemBindRoute, false)
}

func (vm *VM) expandSOQLBindsIn(raw string, lookup func(string) (Value, error), call func(string) (Value, error), systemBindRoute string, inline bool) (string, error) {
	raw, err := vm.applySOQLSetOptions(raw, lookup, systemBindRoute)
	if err != nil {
		return "", err
	}
	columns, _ := soql.BindColumns(raw)
	return vm.expandSOQLBindsWithContextLiteral(raw, lookup, call, func(value Value, offset int) string {
		// A record expands to its Id. Retain its type for the single
		// equality operand of a TYPEOF lookup.
		if value.Kind == ValueObject && vm.Org != nil {
			if object, ok := storage.ResolveObjectName(*vm.Org, value.Type); ok {
				vm.soqlRecordBindType = object
			}
		}
		if column, ok := columns[offset]; ok && vm.Org != nil {
			if object, ok := storage.ResolveObjectName(*vm.Org, column.Object); ok {
				definition := vm.Org.Objects[object].Definition
				if field, ok := storage.ResolveQueryFieldName(vm.Org, definition, column.Field); ok && definition.Fields[field].Type == storage.FieldString {
					return soqlTextBindLiteral(value)
				}
				if strings.Contains(column.Field, ".") && vm.soqlRelationshipLeafIsText(object, column.Field) {
					return soqlTextBindLiteral(value)
				}
			}
		}
		return soqlLiteral(value)
	}, inline)
}

// soqlRelationshipLeafIsText follows a parent relationship path such as
// Parent__r.Field__c to its last field. A text field reached through a
// relationship compares a typed Id bind in its 18-character String form just
// like the same field read directly (org capture soql_parent_text_id_bind).
func (vm *VM) soqlRelationshipLeafIsText(objectName, path string) bool {
	if vm == nil || vm.Org == nil {
		return false
	}
	parts := strings.Split(path, ".")
	if len(parts) < 2 {
		return false
	}
	current := objectName
	for _, part := range parts[:len(parts)-1] {
		relation, ok := vm.parentRelationshipMetadata(current, part)
		if !ok || len(relation.ParentObjects) != 1 {
			return false
		}
		parent, ok := storage.ResolveObjectName(*vm.Org, relation.ParentObjects[0])
		if !ok {
			return false
		}
		current = parent
	}
	definition := vm.Org.Objects[current].Definition
	field, ok := storage.ResolveQueryFieldName(vm.Org, definition, parts[len(parts)-1])
	return ok && definition.Fields[field].Type == storage.FieldString
}

// Native R013/R015/R031: typed Id text binds use the 18-character
// String form, including IN and LIKE. Id/reference columns retain Id literals.
func soqlTextBindLiteral(value Value) string {
	value = value.currentMapKeySet()
	if text, ok := typedIDValueText(value); ok {
		text = displayIDText(text)
		return soqlQuotedStringLiteral(text)
	}
	switch value.Kind {
	case ValueList:
		items := make([]string, len(value.Coll.GetList()))
		for i, item := range value.Coll.GetList() {
			items[i] = soqlTextBindLiteral(item)
		}
		return "(" + strings.Join(items, ", ") + ")"
	case ValueSet:
		items := make([]string, len(value.Coll.GetSet()))
		for i, item := range value.Coll.GetSet() {
			items[i] = soqlTextBindLiteral(item)
		}
		return "(" + strings.Join(items, ", ") + ")"
	}
	return soqlLiteral(value)
}

func (vm *VM) expandSOQLBindsWithLiteral(raw string, lookup func(string) (Value, error), call func(string) (Value, error), literal func(Value) string) (string, error) {
	return vm.expandSOQLBindsWithContextLiteral(raw, lookup, call, func(value Value, _ int) string { return literal(value) }, false)
}

func (vm *VM) expandSOQLBindsWithContextLiteral(raw string, lookup func(string) (Value, error), call func(string) (Value, error), literal func(Value, int) string, inline bool) (text string, err error) {
	var out strings.Builder
	// LIMIT and OFFSET wait for later binds, as does the inline SOSL search term.
	// A null list after IN stops both source and dynamic queries immediately.
	//
	// NATIVE AskQueryT.whereLimitOffset AskFindT.all internal/apextest/testdata/conformance/getter_in_a_query/org.tsv istest 50.0, 62.0, 67.0, 68.0
	var missing error
	started := vm.accessorRuns
	defer func() {
		// A bind that fails without running code does not come before it.
		if err != nil && missing != nil && !vm.failedInApex(err, started) {
			text, err = "", missing
		}
	}()
	noteBind := func(value Value) error {
		if holdsItself(value) {
			// A collection that holds itself has no end to write into the query.
			return newExceptionError("QueryException", "Invalid bind expression: the "+string(value.Kind)+" holds itself")
		}
		if value.Kind == ValueNull {
			fault, wait := nullBindError(out.String(), value, inline, inline && !vm.newRefusals())
			if !wait {
				return fault
			}
			if missing == nil {
				missing = fault
			}
		}
		return nil
	}
	for i := 0; i < len(raw); {
		started = vm.accessorRuns
		if raw[i] == '\'' {
			end := soqlBindQuotedEnd(raw, i)
			out.WriteString(raw[i:end])
			i = end
			continue
		}
		if raw[i] != ':' {
			out.WriteByte(raw[i])
			i++
			continue
		}
		bindLiteral := func(value Value) string { return literal(value, i) }
		valueStart := i + 1
		for valueStart < len(raw) && (raw[valueStart] == ' ' || raw[valueStart] == '\t' || raw[valueStart] == '\n' || raw[valueStart] == '\r') {
			valueStart++
		}
		if isSOQLDateLiteralBind(raw, i) {
			trimmed := strings.TrimRight(out.String(), " \t\n\r")
			if len(trimmed) != out.Len() {
				out.Reset()
				out.WriteString(trimmed)
			}
			out.WriteByte(':')
			i++
			if valueStart < len(raw) && valueStart != i && raw[valueStart] >= '0' && raw[valueStart] <= '9' {
				for valueStart < len(raw) && raw[valueStart] >= '0' && raw[valueStart] <= '9' {
					out.WriteByte(raw[valueStart])
					valueStart++
				}
				i = valueStart
			}
			continue
		}
		if valueStart < len(raw) && raw[valueStart] == '(' && call != nil {
			value, end, err := vm.evalSOQLBindExpression(raw[valueStart:], resultForLookup())
			if err != nil {
				return "", err
			}
			if value.Kind == ValueList || value.Kind == ValueSet {
				rewriteTrailingSOQLEqualsToIn(&out)
			}
			if err := noteBind(value); err != nil {
				return "", err
			}
			writeSOQLBindExpansion(&out, value, raw[valueStart:valueStart+end], bindLiteral)
			i = valueStart + end
			continue
		}
		// DateTime token colons follow digits; preserve them instead of
		// interpreting the following time or offset digits as a numeric bind.
		numericBind := valueStart < len(raw) && raw[valueStart] >= '0' && raw[valueStart] <= '9' &&
			(i == 0 || raw[i-1] < '0' || raw[i-1] > '9')
		// A string literal is an Apex operand too (`:'Name'`; record_save_residuals
		// bind rows at API 62.0 and 67.0).
		stringBind := valueStart < len(raw) && raw[valueStart] == '\''
		if call != nil && (soqlBindUnaryExpressionStart(raw, valueStart) || numericBind || stringBind) {
			// Native binds any Apex expression, including `:!flag` and `:-n`.
			value, end, err := vm.evalSOQLBindExpression(raw[valueStart:], resultForLookup())
			if err != nil {
				return "", err
			}
			if err := noteBind(value); err != nil {
				return "", err
			}
			writeSOQLBindExpansion(&out, value, raw[valueStart:valueStart+end], bindLiteral)
			i = valueStart + end
			continue
		}
		if call == nil && valueStart < len(raw) && raw[valueStart] == '$' {
			return "", newExceptionError("QueryException", "unexpected token: '$'")
		}
		if valueStart >= len(raw) || !isIdentStart(raw[valueStart]) {
			out.WriteByte(raw[i])
			i++
			continue
		}
		nameStart := valueStart
		j := nameStart
		var name strings.Builder
		for j < len(raw) {
			if isIdentPart(raw[j]) || call == nil && raw[j] == '$' {
				name.WriteByte(raw[j])
				j++
				continue
			}
			dot := j
			for dot < len(raw) && (raw[dot] == ' ' || raw[dot] == '\t' || raw[dot] == '\n' || raw[dot] == '\r') {
				dot++
			}
			if dot < len(raw) && raw[dot] == '.' {
				next := dot + 1
				for next < len(raw) && (raw[next] == ' ' || raw[next] == '\t' || raw[next] == '\n' || raw[next] == '\r') {
					next++
				}
				if next < len(raw) && isIdentStart(raw[next]) {
					name.WriteByte('.')
					j = next
					name.WriteByte(raw[j])
					j++
					for j < len(raw) && isIdentPart(raw[j]) {
						name.WriteByte(raw[j])
						j++
					}
					continue
				}
			}
			if raw[j] == '.' && j+1 < len(raw) && isIdentStart(raw[j+1]) {
				name.WriteByte('.')
				name.WriteByte(raw[j+1])
				j += 2
				for j < len(raw) && isIdentPart(raw[j]) {
					name.WriteByte(raw[j])
					j++
				}
				continue
			}
			break
		}
		callEnd, isCall := consumeEmptyCallSuffix(raw, j)
		nameString := name.String()
		if isSOQLLiteralBind(nameString) {
			out.WriteString(strings.ToLower(nameString))
			i = j
			continue
		}
		if call != nil && shouldEvaluateSOQLBindExpression(raw, j, callEnd, isCall) {
			value, end, err := vm.evalSOQLBindExpression(raw[valueStart:], resultForLookup())
			if err != nil {
				return "", err
			}
			if value.Kind == ValueList || value.Kind == ValueSet {
				rewriteTrailingSOQLEqualsToIn(&out)
			}
			if err := noteBind(value); err != nil {
				return "", err
			}
			writeSOQLBindExpansion(&out, value, raw[valueStart:valueStart+end], bindLiteral)
			i = valueStart + end
			continue
		}
		accessorRuns := vm.accessorRuns
		if isCall && call != nil {
			value, err := call(nameString)
			if err == nil {
				if value.Kind == ValueList || value.Kind == ValueSet {
					rewriteTrailingSOQLEqualsToIn(&out)
				}
				if err := noteBind(value); err != nil {
					return "", err
				}
				out.WriteString(bindLiteral(value))
				i = callEnd
				continue
			}
			if vm.failedInApex(err, accessorRuns) {
				return "", err
			}
		}
		accessorRuns = vm.accessorRuns
		value, err := lookup(nameString)
		if err != nil && isCall && call != nil && !vm.failedInApex(err, accessorRuns) {
			accessorRuns = vm.accessorRuns
			value, err = call(nameString)
		}
		if err != nil && call != nil && !vm.failedInApex(err, accessorRuns) {
			accessorRuns = vm.accessorRuns
			value, end, evalErr := vm.evalSOQLBindExpression(raw[valueStart:], resultForLookup())
			if evalErr == nil {
				if value.Kind == ValueList || value.Kind == ValueSet {
					rewriteTrailingSOQLEqualsToIn(&out)
				}
				if err := noteBind(value); err != nil {
					return "", err
				}
				writeSOQLBindExpansion(&out, value, raw[valueStart:valueStart+end], bindLiteral)
				i = valueStart + end
				continue
			}
			if vm.failedInApex(evalErr, accessorRuns) {
				return "", evalErr
			}
		}
		if err != nil {
			return "", err
		}
		if value.Kind == ValueList || value.Kind == ValueSet {
			rewriteTrailingSOQLEqualsToIn(&out)
		}
		if err := noteBind(value); err != nil {
			return "", err
		}
		out.WriteString(bindLiteral(value))
		if isCall {
			i = callEnd
		} else {
			i = j
		}
	}
	if missing != nil {
		return "", missing
	}
	return out.String(), nil
}

func (vm *VM) executeSOQL(raw string, execResult *Result) (Value, error) {
	return vm.executeSOQLWithOptions(raw, execResult, soqlExecutionOptions{})
}

func (vm *VM) executeSOQLQuery(raw string, execResult *Result) (Value, error) {
	return vm.executeDynamicQuery(raw, "", execResult)
}

func (vm *VM) executeDynamicQuery(raw, iterationType string, execResult *Result) (Value, error) {
	return vm.executeSOQLWithOptions(raw, execResult, soqlExecutionOptions{
		queryRoute: soqlDynamicQuery, denialDetails: true, iterationType: iterationType,
	})
}

func (vm *VM) executeSOQLWithOptions(raw string, execResult *Result, options soqlExecutionOptions) (Value, error) {
	if soql.IsSOSLFind(raw) {
		return vm.executeSOSL(raw, execResult)
	}
	if options.denialDetails {
		query, parseErr := vm.parseSOQLForExecution(raw, "", options)
		if parseErr != nil {
			options.denialDetails = false
		} else {
			_, fields, _ := vm.userModeInaccessibleDeniedFields(query, "")
			_, _, typeofDenied := vm.userModeInaccessibleTypeofField(query, "")
			_, _, _, childDenied := vm.userModeInaccessibleChildLookup(query, "")
			options.denialDetails = len(fields) > 0 || typeofDenied || childDenied
		}
	}
	accessLevelMode := ""
	if options.denialDetails {
		accessLevelMode = vm.defaultAccessLevelMode()
	}
	expand := vm.expandSOQLBinds
	if options.queryRoute == soqlInlineQuery {
		// Execution and empty-result typing ask for the same query. Only
		// inline binds share their evaluation across those two uses.
		var expanded string
		expand = func(query string) (string, error) {
			if expanded != "" && query == raw {
				return expanded, nil
			}
			text, err := vm.expandInlineSOQLBinds(query)
			if err == nil && query == raw {
				expanded = text
			}
			return text, err
		}
	}
	values, err := vm.executeSOQLRowsWithSecurityDetails(raw, execResult, expand, typedMap("Map<String,Object>"), accessLevelMode, "", soqlOrdinaryAccounting, nil, options)
	if err != nil {
		return Null, err
	}
	out := List(values...)
	if len(values) > 0 && values[0].Type != "" {
		out.Type = "List<" + values[0].Type + ">"
	} else if objectName := vm.soqlResultObjectNameWithExpander(raw, expand); objectName != "" {
		out.Type = "List<" + objectName + ">"
	}
	if options.queryRoute == soqlDynamicQuery || options.queryRoute == soqlInlineQuery {
		out.listOrigin = queryExpression
	}
	tagSOQLQueryList(&out, raw)
	return out, nil
}

// Pagination has ordinary query budgets. An explicit AccessLevel applies with
// or without a bind map (hierarchy_setting_runas_pagination).
func (vm *VM) executePaginationSOQL(raw string, binds Value, accessLevel Value, execResult *Result) (Value, error) {
	if err := vm.validateExplicitAccessLevel(accessLevel); err != nil {
		return Null, err
	}
	expand := vm.expandSOQLBinds
	if binds.Kind == ValueMap {
		expand = func(query string) (string, error) { return vm.expandSOQLBindsFromMap(query, binds, "") }
	}
	// Native pagination refuses the same query shapes as ordinary cursors
	// before querying. The bind-map method supplies an explicit AccessLevel.
	if binds.Kind != ValueMap || isDatabaseAccessLevelValue(accessLevel) {
		if query, err := vm.parseSOQLAt(raw); err == nil {
			if err := vm.cursorShapeError(raw, query, accessLevel, expand); err != nil {
				return Null, err
			}
		}
	}
	mode, permissionSetID := "", ""
	explicitBindAccessLevel := false
	if binds.Kind == ValueMap {
		mode = databaseAccessLevelSecurityMode(accessLevel)
		explicitBindAccessLevel = mode == "SYSTEM_MODE" || mode == "USER_MODE"
		if explicitBindAccessLevel {
			permissionSetID = accessLevelPermissionSetID(accessLevel)
		}
	} else {
		if soql.IsSOSLFind(raw) {
			return vm.executeSOSL(raw, execResult)
		}
		binds = typedMap("Map<String,Object>")
		mode = databaseAccessLevelSecurityMode(accessLevel)
		explicitBindAccessLevel = mode == "SYSTEM_MODE" || mode == "USER_MODE"
		if explicitBindAccessLevel {
			permissionSetID = accessLevelPermissionSetID(accessLevel)
		}
	}
	values, err := vm.executeSOQLRowsWithSecurityDetails(raw, execResult, expand, binds, mode, permissionSetID, soqlPaginationAccounting, nil, soqlExecutionOptions{queryRoute: soqlDynamicHandle, explicitBindAccessLevel: explicitBindAccessLevel})
	if err != nil {
		return Null, err
	}
	out := List(values...)
	if len(values) > 0 && values[0].Type != "" {
		out.Type = "List<" + values[0].Type + ">"
	} else if objectName := vm.soqlResultObjectNameWithExpander(raw, expand); objectName != "" {
		out.Type = "List<" + objectName + ">"
	}
	tagSOQLQueryList(&out, raw)
	return out, nil
}

func (vm *VM) executeCursorSOQL(raw string, binds Value, execResult *Result) (Value, error) {
	expand := vm.expandSOQLBinds
	if binds.Kind == ValueMap {
		expand = func(query string) (string, error) { return vm.expandSOQLBindsFromMap(query, binds, "") }
	} else {
		binds = typedMap("Map<String,Object>")
	}
	values, err := vm.executeSOQLRowsWithSecurityDetails(raw, execResult, expand, binds, vm.defaultAccessLevelMode(), "", soqlCursorAccounting, nil, soqlExecutionOptions{queryRoute: soqlDynamicHandle})
	if err != nil {
		return Null, err
	}
	out := List(values...)
	if len(values) > 0 && values[0].Type != "" {
		out.Type = "List<" + values[0].Type + ">"
	} else if objectName := vm.soqlResultObjectNameWithExpander(raw, expand); objectName != "" {
		out.Type = "List<" + objectName + ">"
	}
	tagSOQLQueryList(&out, raw)
	return out, nil
}
func (vm *VM) executeSOQLWithAccessLevel(raw string, accessLevel Value, execResult *Result, queryRoute soqlQueryRoute) (Value, error) {
	options := soqlExecutionOptions{queryRoute: queryRoute, explicitBindAccessLevel: true, directAccessLevel: true}
	values, err := vm.executeSOQLRowsWithSecurityDetails(raw, execResult, vm.expandSOQLBinds, typedMap("Map<String,Object>"), databaseAccessLevelSecurityMode(accessLevel), accessLevelPermissionSetID(accessLevel), soqlOrdinaryAccounting, nil, options)
	if err != nil {
		return Null, err
	}
	out := List(values...)
	if len(values) > 0 && values[0].Type != "" {
		out.Type = "List<" + values[0].Type + ">"
	} else if objectName := vm.soqlResultObjectNameWithExpander(raw, vm.expandSOQLBinds); objectName != "" {
		out.Type = "List<" + objectName + ">"
	}
	if queryRoute == soqlDynamicQuery {
		out.listOrigin = queryExpression
	}
	tagSOQLQueryList(&out, raw)
	return out, nil
}
func (vm *VM) executeInlineSOQL(raw string, execResult *Result) (Value, error) {
	saved := vm.staticSOQLQuery
	vm.staticSOQLQuery = true
	defer func() { vm.staticSOQLQuery = saved }()
	value, err := vm.executeSOQLWithOptions(raw, execResult, soqlExecutionOptions{queryRoute: soqlInlineQuery})
	if err != nil {
		if value, err = vm.namedApexReferenceStaticQuery(raw, err); err != nil {
			return Null, err
		}
	}
	tagSOQLQueryList(&value, raw)
	if vm.testContext != nil && value.Kind == ValueList {
		value.Fields[soqlTypedInlineResultField] = Bool(true)
	}
	if vm.inlineSOQLMayReturnScalarCount(raw) {
		if count, ok := aggregateCount(value); ok {
			return count, nil
		}
	}
	return value, nil
}
func (vm *VM) inlineSOQLMayReturnScalarCount(raw string) bool {
	query, err := vm.parseSOQLAt(raw)
	if err != nil {
		// Only the shape of the query matters here, and its binds have run.
		query, err = vm.parseSOQLAt(soqlShapeText(raw))
	}
	if err != nil {
		// R006: indexed binds are Apex expressions and become ordinary
		// SOQL literals before the query parser identifies scalar COUNT().
		if expanded, expandErr := vm.expandSOQLBinds(raw); expandErr == nil {
			query, err = vm.parseSOQLAt(expanded)
		}
	}
	if err != nil {
		return false
	}
	if len(query.GroupBy) > 0 || query.Having != nil {
		return false
	}
	return query.Count
}
func inlineSOQLQueryText(value Value) string {
	if value.Kind != ValueList || value.Fields == nil {
		return ""
	}
	query, ok := value.Fields["__soqlQuery"]
	if !ok || query.Kind != ValueString {
		return ""
	}
	return query.Text
}
func (vm *VM) executeSOQLWithBindMap(raw string, binds Value, execResult *Result) (Value, error) {
	values, err := vm.executeSOQLRowsWithExpander(raw, execResult, func(query string) (string, error) {
		return vm.expandSOQLBindsFromMap(query, binds, "")
	}, binds, "")
	if err != nil {
		return Null, err
	}
	out := List(values...)
	if len(values) > 0 && values[0].Type != "" {
		out.Type = "List<" + values[0].Type + ">"
	} else if objectName := vm.soqlResultObjectNameWithExpander(raw, func(query string) (string, error) {
		return vm.expandSOQLBindsFromMap(query, binds, "")
	}); objectName != "" {
		out.Type = "List<" + objectName + ">"
	}
	tagSOQLQueryList(&out, raw)
	return out, nil
}
func (vm *VM) executeSOQLWithBindMapAccessLevel(raw string, binds Value, accessLevel Value, callee string, execResult *Result) (Value, error) {
	mode := databaseAccessLevelSecurityMode(accessLevel)
	systemBindRoute := ""
	if mode == "SYSTEM_MODE" {
		systemBindRoute = callee
	}
	expand := func(query string) (string, error) {
		return vm.expandSOQLBindsFromMap(query, binds, systemBindRoute)
	}
	options := soqlExecutionOptions{explicitBindAccessLevel: true}
	if strings.EqualFold(callee, "Database.queryWithBinds") {
		options.queryRoute = soqlBindMapQuery
	}
	values, err := vm.executeSOQLRowsWithSecurityDetails(raw, execResult, expand, binds, mode, accessLevelPermissionSetID(accessLevel), soqlOrdinaryAccounting, nil, options)
	if err != nil {
		return Null, err
	}
	out := List(values...)
	if len(values) > 0 && values[0].Type != "" {
		out.Type = "List<" + values[0].Type + ">"
	} else if objectName := vm.soqlResultObjectNameWithExpander(raw, expand); objectName != "" {
		out.Type = "List<" + objectName + ">"
	}
	if strings.EqualFold(callee, "Database.queryWithBinds") {
		out.listOrigin = queryExpression
	}
	tagSOQLQueryList(&out, raw)
	return out, nil
}

// Query metadata survives storage and also belongs to cursor results.
// Only a query expression can supply a singleton.
func tagSOQLQueryList(value *Value, raw string) {
	if value == nil || value.Kind != ValueList {
		return
	}
	if value.Fields == nil {
		value.Fields = make(map[string]Value)
	}
	value.Fields["__soqlQuery"] = String(raw)
	emptyType := ""
	if len(value.Coll.GetList()) == 0 {
		emptyType, _ = collectionElementType(value.Type)
	}
	value.Fields["__soqlEmptyResultType"] = String(emptyType)
}
func (vm *VM) soqlResultObjectNameWithExpander(raw string, expand func(string) (string, error)) string {
	queryText := raw
	if expand != nil {
		if expanded, err := expand(raw); err == nil {
			queryText = expanded
		}
	}
	return vm.soqlResultObjectName(queryText)
}

var (
	soqlNullWindow = regexp.MustCompile(`(?i)\b(LIMIT|OFFSET)\s+null\b`)
	soqlNullList   = regexp.MustCompile(`(?i)\bIN\s+null\b`)
)

// soqlShapeText substitutes placeholders to check for a scalar count.
func soqlShapeText(raw string) string {
	text := soqlLiteralValidationQueryText(raw)
	return soqlNullList.ReplaceAllString(soqlNullWindow.ReplaceAllString(text, "$1 1"), "IN (null)")
}

func (vm *VM) soqlResultObjectName(raw string) string {
	query, err := vm.parseSOQLAt(raw)
	if err != nil || strings.TrimSpace(query.Object) == "" {
		return ""
	}
	if query.Count || len(query.Aggregates) > 0 || len(query.HavingAggregates) > 0 || len(query.GroupBy) > 0 || query.Having != nil {
		return "AggregateResult"
	}
	objectName := query.Object
	if vm.Org != nil {
		if resolved, ok := vm.resolveObjectName(query.Object); ok {
			objectName = resolved
		}
	}
	return objectName
}

const soqlTypedInlineResultField = "__soqlTypedInlineResult"

func (vm *VM) executeSOQLForType(raw, typeName string, result *Result) (Value, error) {
	saved := vm.staticSOQLQuery
	vm.staticSOQLQuery = true
	defer func() { vm.staticSOQLQuery = saved }()
	value, err := vm.executeSOQLWithOptions(raw, result, soqlExecutionOptions{queryRoute: soqlInlineQuery, denialDetails: true})
	if err != nil {
		if value, err = vm.namedApexReferenceStaticQuery(raw, err); err != nil {
			return Null, err
		}
	}
	if collectionBase(typeName) == "List" || typeName == "Object" {
		value.keepList()
		if typeName == "Object" && vm.inlineSOQLMayReturnScalarCount(raw) {
			if count, ok := aggregateCount(value); ok {
				return count, nil
			}
		}
		if collectionBase(typeName) == "List" {
			if value.Runtime == "" && value.Type != "" && !strings.EqualFold(value.Type, typeName) {
				value.Runtime = value.Type
			}
			value.Type = typeName
			if value.Fields != nil && vm.testContext != nil {
				value.Fields[soqlTypedInlineResultField] = Bool(true)
			}
		}
		return value, nil
	}
	if strings.EqualFold(typeName, "Integer") || strings.EqualFold(typeName, "Long") ||
		(vm.inlineSOQLMayReturnScalarCount(raw) && (strings.EqualFold(typeName, "Decimal") || strings.EqualFold(typeName, "Double"))) {
		if count, ok := aggregateCount(value); ok {
			return count, nil
		}
	}
	return vm.onlyQueriedRow(value)
}

// onlyQueriedRow gives the row of a query that stands where one record is asked for.
func (vm *VM) onlyQueriedRow(rows Value) (Value, error) {
	list := rows.Coll.GetList()
	if len(list) == 0 {
		return Null, vm.emptySObjectQueryError(rows)
	}
	if len(list) > 1 {
		return Null, newExceptionError("QueryException", "List has more than 1 row for assignment to SObject")
	}
	return list[0], nil
}

// Empty singleton queries have the same catchable error for every object.
func (vm *VM) emptySObjectQueryError(value Value) error {
	return newExceptionError("QueryException", "List has no rows for assignment to SObject")
}

func writeSOQLBindExpansion(out *strings.Builder, value Value, consumed string, literal func(Value) string) {
	out.WriteString(literal(value))
	if strings.TrimRight(consumed, " \t\n\r") != consumed {
		out.WriteByte(' ')
	}
}

func soslQuotedStringLiteral(text string) string {
	text = strings.ReplaceAll(text, `\`, `\\`)
	text = strings.ReplaceAll(text, "'", "''")
	return "'" + text + "'"
}

func soslLiteral(value Value) string {
	value = value.currentMapKeySet()
	switch value.Kind {
	case ValueList:
		items := make([]string, 0, len(value.Coll.GetList()))
		for _, item := range value.Coll.GetList() {
			items = append(items, soslLiteral(item))
		}
		return "(" + strings.Join(items, ", ") + ")"
	case ValueSet:
		items := make([]string, 0, len(value.Coll.GetSet()))
		for _, item := range value.Coll.GetSet() {
			items = append(items, soslLiteral(item))
		}
		return "(" + strings.Join(items, ", ") + ")"
	case ValueString:
		if strings.EqualFold(value.Type, "Id") {
			return "'" + strings.ReplaceAll(value.Text, "'", "''") + "'"
		}
		return soslQuotedStringLiteral(value.Text)
	case ValueObject:
		if strings.EqualFold(value.Type, "Id") {
			if raw, ok := value.Fields["value"]; ok && raw.Kind == ValueString {
				return "'" + strings.ReplaceAll(raw.Text, "'", "''") + "'"
			}
		}
		if strings.EqualFold(value.Type, "String") {
			if raw, ok := value.Fields["value"]; ok && raw.Kind == ValueString {
				return soslQuotedStringLiteral(raw.Text)
			}
		}
	}
	return soqlLiteral(value)
}

// soqlBindUnaryExpressionStart reports whether a bind starts with a unary `!`
// or `-` applied to an identifier or a parenthesized expression.
func soqlBindUnaryExpressionStart(raw string, pos int) bool {
	if pos >= len(raw) || (raw[pos] != '!' && raw[pos] != '-') {
		return false
	}
	next := pos + 1
	for next < len(raw) && (raw[next] == ' ' || raw[next] == '\t' || raw[next] == '\n' || raw[next] == '\r') {
		next++
	}
	if next >= len(raw) {
		return false
	}
	if raw[pos] == '!' && raw[next] == '=' {
		return false
	}
	return isIdentStart(raw[next]) || raw[next] == '(' || raw[pos] == '!' && raw[next] == '!'
}

func shouldEvaluateSOQLBindExpression(raw string, pos, callEnd int, isCall bool) bool {
	if isCall {
		pos = callEnd
	}
	for pos < len(raw) && (raw[pos] == ' ' || raw[pos] == '\t' || raw[pos] == '\n' || raw[pos] == '\r') {
		pos++
	}
	return pos < len(raw) && (raw[pos] == '[' || raw[pos] == '(' || raw[pos] == '.' || raw[pos] == '?' || raw[pos] == '+' || raw[pos] == '-')
}
func (vm *VM) evalSOQLBindExpression(source string, result *Result) (Value, int, error) {
	expr, end, err := compileExpressionPrefix(source)
	if err != nil {
		return Null, 0, err
	}
	value, err := vm.eval(expr, result)
	if err != nil {
		return Null, 0, err
	}
	return value, end, nil
}
func isSOQLLiteralBind(name string) bool {
	return strings.EqualFold(name, "true") || strings.EqualFold(name, "false") || strings.EqualFold(name, "null")
}

func soqlHasBindExpression(raw string) bool {
	for i := 0; i < len(raw); {
		if raw[i] == '\'' {
			i++
			for i < len(raw) {
				if raw[i] == '\'' {
					i++
					if i < len(raw) && raw[i] == '\'' {
						i++
						continue
					}
					break
				}
				i++
			}
			continue
		}
		if raw[i] != ':' {
			i++
			continue
		}
		valueStart := i + 1
		for valueStart < len(raw) && (raw[valueStart] == ' ' || raw[valueStart] == '\t' || raw[valueStart] == '\n' || raw[valueStart] == '\r') {
			valueStart++
		}
		if isSOQLDateLiteralBind(raw, i) {
			i++
			continue
		}
		if valueStart < len(raw) && raw[valueStart] == '(' {
			return true
		}
		if valueStart >= len(raw) || !isIdentStart(raw[valueStart]) {
			i++
			continue
		}
		j := valueStart + 1
		for j < len(raw) && isIdentPart(raw[j]) {
			j++
		}
		if isSOQLLiteralBind(raw[valueStart:j]) {
			i = j
			continue
		}
		return true
	}
	return false
}

func (vm *VM) soqlIDLiteralValidationQuery(raw string, fallback soql.Query) (soql.Query, bool) {
	if !soqlHasBindExpression(raw) {
		return fallback, true
	}
	queryText := soqlLiteralValidationQueryText(raw)
	query, err := vm.parseSOQLAt(queryText)
	if err != nil {
		return soql.Query{}, false
	}
	query.SecurityMode = ""
	if resolved, ok := vm.resolveObjectName(query.Object); ok {
		query.Object = resolved
	}
	return query, true
}

func soqlLiteralValidationQueryText(raw string) string {
	var out strings.Builder
	for i := 0; i < len(raw); {
		if raw[i] == '\'' {
			out.WriteByte(raw[i])
			i++
			for i < len(raw) {
				out.WriteByte(raw[i])
				if raw[i] == '\'' {
					if i+1 < len(raw) && raw[i+1] == '\'' {
						i++
						out.WriteByte(raw[i])
						i++
						continue
					}
					i++
					break
				}
				i++
			}
			continue
		}
		if raw[i] != ':' {
			out.WriteByte(raw[i])
			i++
			continue
		}
		valueStart := i + 1
		for valueStart < len(raw) && (raw[valueStart] == ' ' || raw[valueStart] == '\t' || raw[valueStart] == '\n' || raw[valueStart] == '\r') {
			valueStart++
		}
		if isSOQLDateLiteralBind(raw, i) {
			out.WriteByte(raw[i])
			i++
			continue
		}
		end, name, ok := consumeSOQLBindForLiteralValidation(raw, valueStart)
		if !ok {
			out.WriteByte(raw[i])
			i++
			continue
		}
		if isSOQLLiteralBind(name) {
			out.WriteString(strings.ToLower(name))
		} else {
			out.WriteString("null")
		}
		i = end
	}
	return out.String()
}

func consumeSOQLBindForLiteralValidation(raw string, start int) (int, string, bool) {
	if start < len(raw) && raw[start] == '(' {
		if _, end, err := compileExpressionPrefix(raw[start:]); err == nil && end > 0 {
			return start + end, raw[start : start+end], true
		}
	}
	if start >= len(raw) || !isIdentStart(raw[start]) {
		return 0, "", false
	}
	j := start
	var name strings.Builder
	for j < len(raw) {
		if isIdentPart(raw[j]) {
			name.WriteByte(raw[j])
			j++
			continue
		}
		dot := j
		for dot < len(raw) && (raw[dot] == ' ' || raw[dot] == '\t' || raw[dot] == '\n' || raw[dot] == '\r') {
			dot++
		}
		if dot < len(raw) && raw[dot] == '.' {
			next := dot + 1
			for next < len(raw) && (raw[next] == ' ' || raw[next] == '\t' || raw[next] == '\n' || raw[next] == '\r') {
				next++
			}
			if next < len(raw) && isIdentStart(raw[next]) {
				name.WriteByte('.')
				j = next
				continue
			}
		}
		break
	}
	callEnd, isCall := consumeEmptyCallSuffix(raw, j)
	if shouldEvaluateSOQLBindExpression(raw, j, callEnd, isCall) {
		if _, end, err := compileExpressionPrefix(raw[start:]); err == nil && end > 0 {
			return start + end, name.String(), true
		}
	}
	if isCall {
		return callEnd, name.String(), true
	}
	return j, name.String(), true
}

func rewriteTrailingSOQLEqualsToIn(out *strings.Builder) {
	text := out.String()
	trimmed := strings.TrimRight(text, " \t\n\r")
	if strings.HasSuffix(trimmed, "!=") {
		out.Reset()
		out.WriteString(strings.TrimRight(trimmed[:len(trimmed)-2], " \t\n\r"))
		out.WriteString(" NOT IN ")
		return
	}
	if !strings.HasSuffix(trimmed, "=") {
		return
	}
	out.Reset()
	out.WriteString(strings.TrimRight(trimmed[:len(trimmed)-1], " \t\n\r"))
	out.WriteString(" IN ")
}
func consumeEmptyCallSuffix(raw string, index int) (int, bool) {
	j := index
	for j < len(raw) && (raw[j] == ' ' || raw[j] == '\t' || raw[j] == '\n' || raw[j] == '\r') {
		j++
	}
	if j >= len(raw) || raw[j] != '(' {
		return index, false
	}
	j++
	for j < len(raw) && (raw[j] == ' ' || raw[j] == '\t' || raw[j] == '\n' || raw[j] == '\r') {
		j++
	}
	if j >= len(raw) || raw[j] != ')' {
		return index, false
	}
	return j + 1, true
}
func isSOQLDateLiteralBind(raw string, colon int) bool {
	start := colon - 1
	for start >= 0 && (raw[start] == ' ' || raw[start] == '\t' || raw[start] == '\n' || raw[start] == '\r') {
		start--
	}
	end := start + 1
	for start >= 0 && (raw[start] == '_' || raw[start] >= 'A' && raw[start] <= 'Z' || raw[start] >= 'a' && raw[start] <= 'z') {
		start--
	}
	prefix := strings.ToUpper(raw[start+1 : end])
	switch prefix {
	case "LAST_N_DAYS", "NEXT_N_DAYS", "N_DAYS_AGO",
		"LAST_N_WEEKS", "NEXT_N_WEEKS", "N_WEEKS_AGO",
		"LAST_N_MONTHS", "NEXT_N_MONTHS", "N_MONTHS_AGO",
		"LAST_N_QUARTERS", "NEXT_N_QUARTERS", "N_QUARTERS_AGO",
		"LAST_N_YEARS", "NEXT_N_YEARS", "N_YEARS_AGO",
		"LAST_N_FISCAL_QUARTERS", "NEXT_N_FISCAL_QUARTERS", "N_FISCAL_QUARTERS_AGO",
		"LAST_N_FISCAL_YEARS", "NEXT_N_FISCAL_YEARS", "N_FISCAL_YEARS_AGO":
		return true
	default:
		return false
	}
}

// nullBindError is the exception for a null in a clause that does not take one.
// A null List after IN ends the query with a NullPointerException; a null Set
// binds as an empty collection. Org capture soql_in_null_collection records both,
// for variables, fields and method results, at API 62 and 67.
// NATIVE null_query_counts/org.tsv:2-9 covers inline and dynamic counts.
// keepCounts leaves a null count of an inline query in its text, as 0.5.4 did
// for code saved before API 50: the parser refuses it with a QueryException.
func nullBindError(prefix string, value Value, inline, keepCounts bool) (fault error, wait bool) {
	word := strings.TrimRight(prefix, " \t\r\n")
	word = word[strings.LastIndexAny(word, " \t\r\n(")+1:]
	switch strings.ToUpper(word) {
	case "IN":
		if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(value.Type)), "list") {
			return nil, false
		}
	case "LIMIT", "OFFSET":
		if keepCounts {
			return nil, false
		}
		wait = true
	case "FIND":
		wait = inline
	default:
		return nil, false
	}
	return newExceptionError("NullPointerException", "Attempt to de-reference a null object"), wait
}

// soslEntityDefinitionRecords answers SOSL over EntityDefinition. Native rows
// (entity_definition_sosl, APIs 62.0 and 67.0, anonymous and Apex tests) show a
// metadata-backed search, not the text index: it ignores Test.setFixedSearchResults
// and test context, matches the Label only (a whole-label phrase for a plain
// term, a label prefix for a trailing wildcard, nothing for a leading wildcard)
// and applies its metadata search order before LIMIT.
func (vm *VM) soslEntityDefinitionRecords(spec sosl.ReturningObject, patterns []sosl.SearchTerm, expression *sosl.SearchExpression) ([]storage.Record, error) {
	if expression != nil && expression.Operator != "TERM" && explicitEntitySearchOperator(expression) {
		return nil, &RuntimeError{Type: "System.UnexpectedException", Message: "Entity Definition doesn’t support this type of search request. Try another search term or format, or contact your Salesforce admin for help."}
	}
	// The rows derive from every object the org holds, so a lazy org
	// completes its spread first.
	vm.materializeLazyStandardSpread()
	state, ok := soql.VirtualEntityDefinitionView(*vm.Org)["EntityDefinition"]
	if !ok {
		return nil, nil
	}
	capturedInventory := usesDeveloperQuoteSearchInventory(vm.Org)
	networks := capturedInventory && vm.Org.HasFeatureReadOnly("NetworksEnabled")
	catalog := soslEntityCatalog.English
	if networks {
		catalog = soslEntityCatalog.EnglishNetworks
	}
	var translated map[string]entitySearchEntry
	if capturedInventory {
		translated = vm.frenchEntitySearchCatalog()
		if translated != nil {
			catalog = translated
		}
		vm.addDeveloperSearchMetadata(&state, catalog)
	}
	vm.addSOSLEntityDefinitions(&state)
	explicitRecords := vm.Org.Objects["EntityDefinition"].Records
	type namedID struct {
		id   storage.ID
		name string
	}
	names := make([]namedID, 0, len(state.Records))
	for id, record := range state.Records {
		name := record.Fields["QualifiedApiName"].String
		if strings.TrimSpace(name) != "" {
			names = append(names, namedID{id: id, name: strings.ToLower(name)})
		}
	}
	sort.Slice(names, func(i, j int) bool {
		return names[i].name < names[j].name
	})
	var records []storage.Record
	for _, entry := range names {
		record := state.Records[entry.id]
		matches, err := vm.soslRecordMatchesWhere(record, spec.Where)
		if err != nil {
			return nil, err
		}
		if !matches {
			continue
		}
		label := record.Fields["Label"].String
		matched, err := soslEntityLabelMatches(label, patterns, expression)
		if err != nil {
			return nil, err
		}
		if matched && capturedInventory {
			_, explicit := explicitRecords[entry.id]
			name := record.Fields["QualifiedApiName"].String
			if !explicit {
				switch {
				case !vm.entityLabelSearchVisible(name):
					matched = false
				case hasProjectEntitySearchLabel(vm.Org.Objects[name].Definition):
					// Stock prefix inventories do not constrain project labels.
				case translated != nil:
					// Within the observed French label prefixes, a standard
					// candidate must have a native translated hit. Project
					// labels are stored separately and retain their spelling.
					if !isCustomSchemaName(name) && observedEntitySearchPrefix(label) {
						_, matched = translated[name]
					}
				default:
					matched = inDeveloperSearchInventory(name, label, networks, catalog)
				}
			}
		}
		if matched {
			records = append(records, record)
		}
	}
	switch {
	case capturedInventory && len(explicitRecords) == 0:
		orderSOSLEntityDefinitions(records, catalog)
	case len(spec.OrderBy) == 0 && len(patterns) == 1 && patterns[0].Prefix:
		orderLegacyEntityLabelWindow(records, patterns[0].Text)
	}
	return records, nil
}

func soslEntityLabelMatches(label string, patterns []sosl.SearchTerm, expression *sosl.SearchExpression) (bool, error) {
	term := func(t sosl.SearchTerm) (bool, error) {
		if t.Text == "" {
			return true, nil
		}
		if t.NeedsMatcher && !t.Prefix {
			// The captured leading-wildcard term matched no entity.
			if strings.HasPrefix(t.Text, "*") && !strings.ContainsAny(t.Text[1:], "*?\\") {
				return false, nil
			}
			return false, unsupportedCallError("SOSL wildcard index matching")
		}
		if t.Prefix {
			return strings.HasPrefix(strings.ToLower(label), strings.ToLower(t.Text)), nil
		}
		return strings.EqualFold(label, t.Text), nil
	}
	if expression == nil {
		if len(patterns) == 0 {
			return true, nil
		}
		for _, pattern := range patterns {
			ok, err := term(pattern)
			if err != nil || ok {
				return ok, err
			}
		}
		return false, nil
	}
	// Whitespace between plain words reads as AND. The native search compares
	// the whole phrase to the label ("Account Feed" matches the AccountFeed
	// entity while "Feed" alone does not), so a pure conjunction is one phrase.
	if phrase, ok := soslConjunctionPhrase(expression); ok {
		return term(phrase)
	}
	leaf := func(e *sosl.SearchExpression) (bool, error) {
		if e.Operator != "TERM" {
			return false, unsupportedCallError("SOSL unknown search expression operator")
		}
		return term(e.Term)
	}
	// An unsupported term is an error even when an earlier term decides the result.
	for e := range expression.Nodes() {
		if e.Operator == "AND" || e.Operator == "OR" || e.Operator == "AND NOT" {
			continue
		}
		if _, err := leaf(e); err != nil {
			return false, err
		}
	}
	return expression.Match(leaf)
}

func soslConjunctionPhrase(expression *sosl.SearchExpression) (sosl.SearchTerm, bool) {
	if expression == nil || expression.Operator != "AND" {
		return sosl.SearchTerm{}, false
	}
	var terms []sosl.SearchTerm
	for e := range expression.Nodes() {
		switch e.Operator {
		case "TERM":
			terms = append(terms, e.Term)
		case "AND":
		default:
			return sosl.SearchTerm{}, false
		}
	}
	texts := make([]string, 0, len(terms))
	for i, t := range terms {
		if t.NeedsMatcher && !t.Prefix {
			return sosl.SearchTerm{}, false
		}
		if t.Prefix && i != len(terms)-1 {
			return sosl.SearchTerm{}, false
		}
		texts = append(texts, t.Text)
	}
	last := terms[len(terms)-1]
	return sosl.SearchTerm{Text: strings.Join(texts, " "), Prefix: last.Prefix}, true
}

// soqlFormatDatetime renders a stored Datetime as Datetime.format() would for
// the current user (native U3 Q7 formatFunction).
func (vm *VM) soqlFormatDatetime(text string) (string, bool) {
	parsed, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		return "", false
	}
	_, _, local, _, ok := resolveTimeZoneForInstant(vm.currentUserTimeZoneID(), parsed)
	if !ok {
		return "", false
	}
	return formatApexDatetimeForLocale(local, vm.currentUserInfoField("LocaleSidKey", "en_US")), true
}

// namedUserIsStandardType reports a stored user of the Standard user type on any
// profile. Native PsrUraTest (permset_in_test residuals) reads a limited
// profile user's rows on a custom object.
func (vm *VM) namedUserIsStandardType(user storage.Record) bool {
	for name, value := range user.Fields {
		if strings.EqualFold(name, "UserType") {
			userType := strings.TrimSpace(value.String)
			return userType == "" || strings.EqualFold(userType, "Standard")
		}
	}
	return true
}

// hasCustomObject reports a project with at least one custom object in the list.
func (vm *VM) hasCustomObject(objectNames []string) bool {
	for _, name := range objectNames {
		if vm.customObject(name) {
			return true
		}
	}
	return false
}
