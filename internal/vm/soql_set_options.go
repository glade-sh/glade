package vm

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// soqlSetOptionsClause matches the trailing SET OPTIONS bind that the API 68
// capture runs after LIMIT (api68_native queryoptions QO-NULL-*,
// QO-SETOPTIONS-*). Quoted text cannot end in a bare bind, so a match is
// always the clause itself.
var soqlSetOptionsClause = regexp.MustCompile(`(?is)\s+SET\s+OPTIONS\s*:\s*([A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)*)\s*$`)

const soqlSetOptionsNullMessage = "SET OPTIONS bind value cannot be null"

// soqlExplicitNamespaceVersionMessage is the captured QueryException for any
// non-null explicitNamespace in a class saved before 68.0 (managed_set_options_
// standard native rows: the 67.0 package probe called from every subscriber
// API, and subscriber classes saved 62.0, 66.0 and 67.0).
const soqlExplicitNamespaceVersionMessage = "SET OPTIONS key EXPLICITNAMESPACE requires version [intV=264.0,extV=68.0,Winter '27]"

// applySOQLSetOptions resolves the SET OPTIONS bind and removes the clause.
// A null bind raises the captured QueryException. The captured options
// (a dataspace and honorEmptyStrings on a platform object) leave the platform
// query unchanged; a Boolean explicitNamespace in a managed class follows
// applyManagedExplicitNamespace; other bound values were not captured.
// The route belongs to the current bind expansion, including during callbacks.
func (vm *VM) applySOQLSetOptions(raw string, lookup func(string) (Value, error), systemBindRoute string) (string, error) {
	if !containsFoldASCII(raw, "options") {
		return raw, nil
	}
	match := soqlSetOptionsClause.FindStringSubmatchIndex(raw)
	if match == nil {
		return raw, nil
	}
	value, err := lookup(raw[match[2]:match[3]])
	if err != nil {
		return "", err
	}
	if value.Kind == ValueNull {
		return "", newExceptionError("QueryException", soqlSetOptionsNullMessage)
	}
	if value.Kind != ValueObject || value.Type != queryOptionsType {
		return "", unsupportedCallError("SET OPTIONS bind of " + value.Type)
	}
	queryText := raw[:match[0]]
	if explicit := value.Fields["explicitNamespace"]; explicit.Kind == ValueBool && vm.testContext != nil && systemBindRoute != "" {
		api := vm.currentMethod.APIVersion
		ns := vm.queryExecutingClassNamespace()
		subscriberAccount := ns == "" && vm.Org != nil && vm.Org.Namespace == "" && soqlFromAccount.MatchString(queryText) && explicit.Bool
		packagedQuery := ns != "" && vm.Org != nil && !strings.EqualFold(ns, vm.Org.Namespace) && (soqlSetOptionsFromCustomObject.MatchString(queryText) || soqlFromAccount.MatchString(queryText))
		// The subscriber record-query sweep exercises explicitNamespace
		// alone on a standard Id projection. The selected-test result
		// exposes the qualified exception name before API 68.
		if systemBindRoute == "Database.queryWithBinds" && subscriberAccount &&
			soqlSubscriberSetOptionsQuery.MatchString(queryText) &&
			!queryOptionPresent(value, "dataspace") && !queryOptionPresent(value, "honorEmptyStrings") {
			if (apexversion.Range{Since: 50, Until: 68}).Allows(api) {
				return "", newExceptionError("System.QueryException", soqlExplicitNamespaceVersionMessage)
			}
			if api == "68.0" {
				return queryText, nil
			}
		}
		if systemBindRoute == "Database.countQueryWithBinds" &&
			(subscriberAccount || packagedQuery) && soqlSetOptionsCountQuery.MatchString(queryText) {
			if api == "67.0" || (subscriberAccount && (api == "62.0" || api == "66.0")) {
				return "", newExceptionError("QueryException", soqlExplicitNamespaceVersionMessage)
			}
			if api == "68.0" {
				if err := vm.applyManagedExplicitNamespace(explicit.Bool, value, queryText); err != nil {
					return "", err
				}
				return queryText, nil
			}
		}
	}
	if reason := unsupportedQueryOptions(value, queryText); reason != "" {
		return "", unsupportedCallError("SET OPTIONS " + reason)
	}
	return queryText, nil
}

// capturedDuplicateFieldSetOptionsQuery admits the native API 68 test row:
// queryWithBinds in system mode, from a managed class, with explicitNamespace
// false and two spellings of one packaged field. The duplicate check remains
// in the ordinary SOQL validator. Other routes and shapes keep their fallback.
func (vm *VM) capturedDuplicateFieldSetOptionsQuery(raw string, binds, accessLevel Value) string {
	if vm.Org == nil || vm.testContext == nil || vm.currentMethod.APIVersion != "68.0" || databaseAccessLevelSecurityMode(accessLevel) != "SYSTEM_MODE" {
		return raw
	}
	ns := vm.queryExecutingClassNamespace()
	if ns == "" || strings.EqualFold(ns, vm.Org.Namespace) {
		return raw
	}
	match := soqlSetOptionsClause.FindStringSubmatchIndex(raw)
	if match == nil {
		return raw
	}
	options, err := vm.soqlBindMapLookup(binds)(raw[match[2]:match[3]])
	if err != nil || options.Kind != ValueObject || options.Type != queryOptionsType {
		return raw
	}
	explicit := options.Fields["explicitNamespace"]
	if explicit.Kind != ValueBool || explicit.Bool {
		return raw
	}
	for _, name := range []string{"dataspace", "honorEmptyStrings"} {
		if value := options.Fields[name]; value.Kind != "" && value.Kind != ValueNull {
			return raw
		}
	}
	text := raw[:match[0]]
	query, err := vm.parseSOQLAt(text)
	if err != nil || len(query.Fields) != 2 || len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 || len(query.Aggregates) != 0 || query.Where != nil || query.Having != nil || len(query.GroupBy) != 0 || len(query.Order) != 0 || query.HasLimit || query.HasOffset || query.Count || query.ForUpdate || query.ForView || query.ForReference || query.AllRows || query.UsingScope != "" || query.SecurityMode != "" || query.DataCategoryGroup != "" {
		return raw
	}
	object, ok := vm.resolveObjectNameInNamespace(query.Object, ns)
	if !ok || !strings.HasSuffix(strings.ToLower(object), "__c") {
		return raw
	}
	definition := vm.Org.Objects[object].Definition
	first, second := query.Fields[0], query.Fields[1]
	if strings.ContainsAny(first+second, ".( ") {
		return raw
	}
	qualified := ns + "__" + first
	if !strings.EqualFold(second, qualified) {
		return raw
	}
	canonical, found := storage.ResolveFieldName(definition, ns, first)
	other, otherFound := storage.ResolveFieldName(definition, ns, second)
	if !found || !otherFound || !strings.EqualFold(canonical, other) || !strings.EqualFold(canonical, qualified) {
		return raw
	}
	return text
}

// soqlSetOptionsFromCustomObject bounds the captured explicitNamespace shape
// to queries whose FROM names a custom object (managed_set_options rows:
// FROM Collision__c / Solo__c).
// The captured explicit-namespace probes are count queries.
var soqlSetOptionsCountQuery = regexp.MustCompile(`(?is)^\s*SELECT\s+COUNT\s*\(\s*\)\s+FROM\s+`)

var soqlSubscriberSetOptionsQuery = regexp.MustCompile(`(?is)^\s*SELECT\s+Id\s+FROM\s+Account\s+LIMIT\s+1\s*$`)

var soqlSetOptionsFromCustomObject = regexp.MustCompile(`(?is)\bFROM\s+[A-Za-z0-9_]+__c\b`)

// applyManagedExplicitNamespace handles a bound Database.QueryOptions whose
// explicitNamespace is a Boolean, captured in a managed (namespaced) class's
// count queries on custom objects (managed_set_options native rows, both
// 67.0 and 68.0 callers):
//
//   - false matches the unset default (Apex Developer Guide, "Prevent Field
//     Name Collisions in Managed SOQL Queries"): package namespace
//     precedence, applied by the execution org's resolution namespace;
//   - true resolves each unqualified custom field name against the
//     subscriber-local fields only, with no fallback to the packaged field:
//     a name with no local field raises the captured QueryException
//     "No such column '<field>' on entity '<object>' ..." (the standard
//     missing-column diagnostic).
func (vm *VM) applyManagedExplicitNamespace(explicitTrue bool, options Value, queryText string) error {
	if other := options.Fields["dataspace"]; other.Kind != ValueNull && other.Kind != "" {
		return unsupportedCallError("SET OPTIONS key dataspace with explicitNamespace")
	}
	if other := options.Fields["honorEmptyStrings"]; other.Kind != ValueNull && other.Kind != "" {
		return unsupportedCallError("SET OPTIONS key honorEmptyStrings with explicitNamespace")
	}
	ns := vm.queryExecutingClassNamespace()
	orgNamespace := ""
	if vm.Org != nil {
		orgNamespace = vm.Org.Namespace
	}
	subscriberClass := ns == "" && orgNamespace == ""
	if (ns == "" && !subscriberClass) || (ns != "" && strings.EqualFold(ns, orgNamespace)) {
		// The captured rows execute inside a namespaced (managed) class or a
		// subscriber class of an unnamespaced org; a namespaced org's own
		// class was not captured.
		return unsupportedCallError("SET OPTIONS key explicitNamespace outside a managed class")
	}
	if subscriberClass && !soqlFromAccount.MatchString(queryText) {
		// Subscriber-class rows exist for Account only (the standard-object
		// twin capture).
		return unsupportedCallError("SET OPTIONS key explicitNamespace outside a managed class")
	}
	if !soqlSetOptionsFromCustomObject.MatchString(queryText) && !soqlFromAccount.MatchString(queryText) {
		return unsupportedCallError("SET OPTIONS explicitNamespace on a non-custom object")
	}
	if !explicitTrue {
		return nil
	}
	query, err := vm.parseSOQLAt(queryText)
	if err != nil {
		// The unparsed query keeps the parser's own diagnostics.
		return nil
	}
	objectName, ok := storage.ResolveObjectName(*vm.Org, query.Object)
	if !ok {
		return nil
	}
	definition := vm.Org.Objects[objectName].Definition
	for _, field := range soqlUnqualifiedCustomFields(query) {
		if !storage.HasExactFieldName(definition, field) {
			return newExceptionError("QueryException", soql.MissingColumnMessage(field, definition.APIName))
		}
	}
	vm.soqlExplicitNamespaceLocal = true
	return nil
}

// soqlUnqualifiedCustomFields lists a query's direct unqualified custom field
// references: the selected fields, the aggregate fields and the WHERE
// condition fields (managed_set_options rows: SELECT COUNT() ... WHERE
// Collide__c = :val). Dotted paths, function calls and namespaced names are
// left to the engine's resolution.
func soqlUnqualifiedCustomFields(query soql.Query) []string {
	var fields []string
	add := func(field string) {
		field = strings.TrimSpace(field)
		if len(field) < 3 || !strings.EqualFold(field[len(field)-3:], "__c") {
			return
		}
		if strings.ContainsAny(field, ".( ") || strings.HasPrefix(field, ":") {
			return
		}
		if idx := strings.Index(field, "__"); idx > 0 && idx < strings.LastIndex(field, "__") {
			return // namespaced in the query text
		}
		fields = append(fields, field)
	}
	for _, field := range query.Fields {
		add(field)
	}
	for _, aggregate := range query.Aggregates {
		add(aggregate.Field)
	}
	var walk func(condition *soql.Condition)
	walk = func(condition *soql.Condition) {
		if condition == nil {
			return
		}
		add(condition.Field)
		for i := range condition.And {
			walk(&condition.And[i])
		}
		for i := range condition.Or {
			walk(&condition.Or[i])
		}
	}
	walk(query.Where)
	return fields
}

var soqlFromAccount = regexp.MustCompile(`(?is)\bFROM\s+Account\b`)

func queryOptionPresent(options Value, name string) bool {
	kind := options.Fields[name].Kind
	return kind != "" && kind != ValueNull
}

// unsupportedQueryOptions handles the general Account options and rejects
// explicitNamespace outside the dedicated routes above.
func unsupportedQueryOptions(options Value, query string) string {
	if ns := options.Fields["explicitNamespace"]; ns.Kind != ValueNull && ns.Kind != "" {
		return "key explicitNamespace"
	}
	if ds := options.Fields["dataspace"]; ds.Kind != ValueNull && ds.Kind != "" && (ds.Kind != ValueString || ds.Text != "default") {
		return "key dataspace other than 'default'"
	}
	if h := options.Fields["honorEmptyStrings"]; h.Kind != ValueNull && h.Kind != "" && !(h.Kind == ValueBool && h.Bool) {
		return "key honorEmptyStrings other than true"
	}
	if !soqlFromAccount.MatchString(query) {
		return "on an object other than Account"
	}
	return ""
}

// containsFoldASCII is an allocation-free ASCII case-insensitive Contains for
// the per-query SET OPTIONS precheck. needle must be lower case.
func containsFoldASCII(text, needle string) bool {
	for i := 0; i+len(needle) <= len(text); i++ {
		match := true
		for j := 0; j < len(needle); j++ {
			c := text[i+j]
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			if c != needle[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// Database.QueryOptions and its builder (api68_native queryoptions
// QO-BUILDER-*, QO-SETOPTIONS-*, source APIs 67.0 and 68.0).
const (
	queryOptionsType        = "Database.QueryOptions"
	queryOptionsBuilderType = "Database.QueryOptionsBuilder"
)

var queryOptionsFields = []string{"dataspace", "explicitNamespace", "honorEmptyStrings"}

func newQueryOptionsBuilder() Value {
	builder := Object(queryOptionsBuilderType)
	for _, field := range queryOptionsFields {
		builder.Fields[field] = Null
	}
	return builder
}

// callQueryOptionsMember handles builder setters, which update the builder in
// place and return it, build(), which snapshots the current values, and the
// QueryOptions getters.
func callQueryOptionsMember(receiver Value, method string, args []Value) (Value, bool, bool, error) {
	method = strings.ToLower(method)
	if receiver.Type == queryOptionsType {
		if len(args) != 0 {
			return Null, false, false, nil
		}
		switch method {
		case "getdataspace":
			return receiver.Fields["dataspace"], false, true, nil
		case "getexplicitnamespace":
			return receiver.Fields["explicitNamespace"], false, true, nil
		case "gethonoremptystrings":
			return receiver.Fields["honorEmptyStrings"], false, true, nil
		}
		return Null, false, false, nil
	}
	switch method {
	case "build":
		if len(args) != 0 {
			return Null, false, false, nil
		}
		options := Object(queryOptionsType)
		for _, field := range queryOptionsFields {
			options.Fields[field] = receiver.Fields[field]
		}
		return options, false, true, nil
	case "withdataspace":
		if len(args) != 1 {
			return Null, false, false, nil
		}
		if args[0].Kind == ValueNull || args[0].Kind == ValueString && args[0].Text == "" {
			return Null, false, true, newExceptionError("System.IllegalArgumentException", "dataspace cannot be null or empty")
		}
		receiver.Fields["dataspace"] = args[0]
		return receiver, true, true, nil
	case "withexplicitnamespace":
		if len(args) != 1 {
			return Null, false, false, nil
		}
		if args[0].Kind == ValueNull {
			return Null, false, true, newExceptionError("System.IllegalArgumentException", "explicitNamespace cannot be null")
		}
		receiver.Fields["explicitNamespace"] = args[0]
		return receiver, true, true, nil
	case "withhonoremptystrings":
		if len(args) != 1 {
			return Null, false, false, nil
		}
		if args[0].Kind == ValueNull {
			// A null honorEmptyStrings was not captured.
			return Null, false, true, unsupportedCallError(fmt.Sprintf("%s.withHonorEmptyStrings(null)", queryOptionsBuilderType))
		}
		receiver.Fields["honorEmptyStrings"] = args[0]
		return receiver, true, true, nil
	}
	return Null, false, false, nil
}
