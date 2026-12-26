package vm

import (
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// These reference targets are available inside named Apex source without being
// installed org objects. Keep this lookup outside the object and describe-map
// caches: an anonymous caller regains its own visibility when a helper returns.
func (vm *VM) namedApexReferenceObjectName(name string) (string, bool) {
	canonical, ok := storage.ResolveNamedApexReferenceObjectName(name)
	if !ok || vm == nil || vm.currentClass == "" {
		return "", false
	}
	// A trigger body is named source: native sees the same reference targets
	// there as in a class. The trigger is not a class, so skip the class lookup.
	if vm.currentTrigger {
		return canonical, true
	}
	class, ok := vm.lookupClass(vm.currentClass)
	if !ok || class.PlatformType || methodHasModifier(class.Modifiers, AnonymousClassModifier) {
		return "", false
	}
	return canonical, true
}

// Only an exact source declaration shadows the new reference-object spelling;
// a short alias of an unrelated class must not suppress the Schema record.
func (vm *VM) namedApexReferenceClassShadow(name string) bool {
	class, ok := vm.lookupClass(name)
	return ok && !class.PlatformType && strings.EqualFold(runtimeClassName(class), name)
}

// namedApexReferenceReflectionAvailable reports whether the running code sees
// these objects: Type.forName finds the type, the describe lists its fields and
// a system-mode query runs. Native decides that by sharing alone
// (reference_only_sharing/org.tsv, two orgs): code that runs with sharing does
// not see them, code that runs without sharing does, on every route and at every
// API. The API 66/67 change comes from the default of a class that declares no
// sharing: the caller's mode through API 66, with sharing from API 67.
func (vm *VM) namedApexReferenceReflectionAvailable() bool {
	return vm != nil && vm.runsWithoutDeclaredSharing()
}

// runsWithoutDeclaredSharing resolves the sharing declarations of the running
// class and its callers. It differs from currentSharingMode, whose record
// filter treats every test method as with sharing: here a test method follows
// the declaration of its class, and a class that declares none runs without
// sharing through API 66. A runAs block runs the code it calls with sharing
// unless a class on the way declares its own mode. A trigger runs without
// sharing and so does the undeclared code it calls. The other entry points
// (anonymous Apex, page and component controllers) start with sharing.
//
// An asynchronous job starts without sharing, whoever enqueued it and whichever
// test drains it: the walk ends where the job starts (reference_only_async/org.tsv,
// two orgs, API 58, 62, 66, 67 and 68, for @future, Queueable, Schedulable and
// Batchable execute). A class in the job that declares none therefore sees the
// objects through API 66 and, being with sharing, not from API 67; inherited
// sharing sees them at every API. API 50-57 follow the same rule because the
// synchronous rows are uniform from 50 to 66. Batchable start and finish and the
// Queueable finalizer take the same path without a capture of their own. An
// asynchronous flow path has no capture and keeps starting with sharing.
func (vm *VM) runsWithoutDeclaredSharing() bool {
	if vm.currentTrigger {
		return true
	}
	if without, decided := vm.declaredWithoutSharing(vm.currentClass); decided {
		return without
	}
	async, first := vm.currentAsyncKind != "", 0
	if async {
		first = vm.asyncEntryDepth
	}
	for i := len(vm.callStack) - 1; i >= first; i-- {
		if vm.callStack[i].trigger {
			return true
		}
		className := classNameFromMethod(vm.callStack[i].Symbol)
		if _, found := vm.lookupClass(className); !found {
			return false
		}
		if without, decided := vm.declaredWithoutSharing(className); decided {
			return without
		}
		if slices.Contains(vm.runAsFrameDepths, i+1) {
			return false
		}
		if entry := vm.testExecutionEntry; !async && entry != nil && entry.depth == i+1 && strings.EqualFold(entry.className, className) {
			mode, _ := vm.classSharingMode(className)
			return mode == ""
		}
	}
	return async && vm.currentAsyncKind != "FlowAsyncPath"
}

// declaredWithoutSharing reports the mode that a class sets itself. A class
// with inherited sharing, or without a declaration through API 66, leaves it to
// its caller.
func (vm *VM) declaredWithoutSharing(className string) (without, decided bool) {
	switch mode, _ := vm.classSharingMode(className); mode {
	case "with sharing":
		return false, true
	case "without sharing":
		return true, true
	}
	return false, false
}

// Native static SOQL over these reference objects compiles only in named source.
// Only a failed static query is reinterpreted, so ordinary queries keep their
// existing path and cost.
func (vm *VM) namedApexReferenceStaticQuery(raw string, err error) (Value, error) {
	// For a user without object access the ordinary path denies a user-mode
	// count() before it looks for the object.
	if !isApexException(err, "QueryException") && !isApexException(err, "SecurityException") || vm.failedInApex(err, vm.accessorRuns) {
		return Null, err // The second case is an exception of a bind.
	}
	query, ok := vm.parseNamedApexReferenceQuery(raw)
	if !ok {
		return Null, err
	}
	canonical, ok := storage.ResolveNamedApexReferenceObjectName(query.Object)
	if !ok {
		return Null, err
	}
	if _, defined := vm.resolveObjectName(query.Object); defined {
		return Null, err
	}
	return vm.namedApexReferenceQuery(raw, query, canonical, "", err)
}

func isApexException(err error, name string) bool {
	var thrown *apexThrowError
	return errors.As(err, &thrown) && strings.EqualFold(strings.TrimPrefix(thrown.value.Type, "System."), name)
}

func (vm *VM) parseNamedApexReferenceQuery(raw string) (soql.Query, bool) {
	query, err := vm.parseSOQLAt(raw)
	if err == nil {
		return query, true
	}
	expanded, err := vm.expandSOQLBinds(raw)
	if err != nil {
		return soql.Query{}, false
	}
	query, err = vm.parseSOQLAt(expanded)
	return query, err == nil
}

// namedApexReferenceUserModeError is the denial of a user-mode query over a
// visible reference object: the scalar count() form throws SecurityException,
// every other form the long unsupported-sObject QueryException.
func namedApexReferenceUserModeError(query soql.Query, canonical string) error {
	if namedApexReferenceScalarCount(query) {
		return newExceptionError("SecurityException", "Access to entity '"+canonical+"' denied")
	}
	return newExceptionError("QueryException", soql.MissingObjectMessage(canonical))
}

func namedApexReferenceScalarCount(query soql.Query) bool {
	return query.Count && len(query.GroupBy) == 0 && query.Having == nil
}

// namedApexReferenceQuery answers a query of named source over a reference
// object, which holds no rows. accessMode is the AccessLevel argument, if any.
// err is the unknown-object error of the ordinary query path.
func (vm *VM) namedApexReferenceQuery(raw string, query soql.Query, canonical, accessMode string, err error) (Value, error) {
	if !vm.namedApexReferenceReflectionAvailable() {
		return Null, newExceptionError("QueryException", "sObject type '"+canonical+"' is not supported.")
	}
	if definition, ok := storage.NamedApexReferenceObjectDefinition(canonical); ok && vm.Org != nil {
		if invalid := soql.ValidateReferences(*vm.Org, definition, query); invalid != nil {
			var queryErr *soql.QueryError
			if errors.As(invalid, &queryErr) && queryErr.Message != "" {
				return Null, soqlQueryException(queryErr, raw)
			}
			return Null, err
		}
	}
	mode := strings.TrimSpace(query.SecurityMode)
	if mode == "" {
		mode = accessMode
	}
	if mode == "" {
		mode = vm.defaultAccessLevelMode()
	}
	if !strings.EqualFold(mode, "SYSTEM_MODE") {
		return Null, namedApexReferenceUserModeError(query, canonical)
	}
	if namedApexReferenceScalarCount(query) {
		row := Object("AggregateResult")
		count := Int(0)
		count.Static = "Object"
		row.Fields["expr0"] = count
		out := List(row)
		out.Type = "List<AggregateResult>"
		out.listOrigin = queryExpression
		tagSOQLQueryList(&out, raw)
		return out, nil
	}
	out := List()
	out.Type = "List<" + canonical + ">"
	if len(query.GroupBy) != 0 {
		out.Type = "List<AggregateResult>"
	} else if len(query.Aggregates) != 0 {
		// An ungrouped aggregate returns one row, which has no capture here.
		return Null, err
	}
	out.listOrigin = queryExpression
	tagSOQLQueryList(&out, raw)
	return out, nil
}

// namedApexReferenceFieldDescribe applies the captured answers that differ from
// the general rules for standard fields (reference_only_sharing/fields-org.tsv).
func namedApexReferenceFieldDescribe(desc *Value, fieldName string) {
	desc.Fields["accessible"] = Bool(false)
	switch fieldName {
	case "MasterLabel":
		desc.Fields["nameField"] = Bool(true)
	case "IsDeleted":
		desc.Fields["defaultValue"] = Bool(false)
	}
}

// isNamedApexReferenceDescribe reports a describe of a named-source reference
// object that no org or standard definition replaces.
func (vm *VM) isNamedApexReferenceDescribe(objectName string) bool {
	if _, ok := storage.ResolveNamedApexReferenceObjectName(objectName); !ok {
		return false
	}
	if _, ok := storage.StandardObjectDefinition(objectName); ok {
		return false
	}
	if vm != nil && vm.Org != nil {
		if _, defined := vm.resolveObjectName(objectName); defined {
			return false
		}
	}
	return true
}

// namedGlobalDescribeExtension memoizes the extended global describe map for
// one base map and caller-visible name list. In-place raw writes refresh the
// inherited entries through refreshGlobalDescribeExtensions.
type namedGlobalDescribeExtension struct {
	base     map[string]Value
	baseLen  int
	names    string
	extended map[string]Value
	// shared: extended is the generation's map, read by other VMs too.
	shared bool
}

// withNamedApexReferenceGlobalEntries adds the reference objects to the global
// describe map seen by named source (keySet, values and containsKey agree with
// get). Anonymous code keeps the base map. The extended map is shared across
// calls while the base map is unchanged, so it is marked shared: any write
// detaches before mutating. The caller fills the stored keys through the
// shared projection key cache.
func (vm *VM) withNamedApexReferenceGlobalEntries(base Value) (Value, bool) {
	var names []string
	for _, name := range storage.NamedApexReferenceObjectNames() {
		if canonical, ok := vm.namedApexReferenceObjectName(name); ok {
			if _, present := base.Coll.GetMap()[mapKey(String(strings.ToLower(canonical)))]; !present {
				names = append(names, canonical)
			}
		}
	}
	if len(names) == 0 {
		return base, false
	}
	joined := strings.Join(names, ",")
	extended := base
	extended.mapBackingShared = true
	if cached := vm.namedGlobalDescribe; cached != nil && sameMapBacking(cached.base, base.Coll.GetMap()) &&
		len(base.Coll.GetMap()) == cached.baseLen && cached.names == joined {
		extended.SetMap(cached.extended)
		extended.mapEntriesShared = cached.shared
		return extended, true
	}
	build := func() map[string]Value {
		built := maps.Clone(base.Coll.GetMap())
		for _, name := range names {
			built[mapKey(String(strings.ToLower(name)))] = sObjectTypeToken(name)
		}
		return built
	}
	shared, ok := vm.sharedGlobalDescribeExtension(base.Coll.GetMap(), "named", joined, build)
	if !ok {
		shared = build()
	}
	extended.SetMap(shared)
	extended.mapEntriesShared = ok
	vm.namedGlobalDescribe = &namedGlobalDescribeExtension{base: base.Coll.GetMap(), baseLen: len(base.Coll.GetMap()), names: joined, extended: extended.Coll.GetMap(), shared: ok}
	return extended, true
}

// namedApexReferenceDynamicQueryFault answers a dynamic query over a reference
// object that the ordinary path rejected as unknown. Named source follows
// namedApexReferenceQuery; anonymous code keeps the long message that echoes
// the typed name. accessMode is the AccessLevel argument.
func (vm *VM) namedApexReferenceDynamicQueryFault(raw, accessMode string, value Value, err error) (Value, error) {
	if err == nil || !isApexException(err, "QueryException") {
		return value, err
	}
	var thrown *apexThrowError
	errors.As(err, &thrown)
	const prefix = "sObject type '"
	message := thrown.value.Fields["message"].Text
	if !strings.HasPrefix(message, prefix) {
		return value, err
	}
	end := strings.Index(message[len(prefix):], "'")
	if end < 0 {
		return value, err
	}
	canonical, ok := vm.namedApexReferenceObjectName(message[len(prefix) : len(prefix)+end])
	if !ok {
		return value, err
	}
	query, ok := vm.parseNamedApexReferenceQuery(raw)
	if !ok {
		if vm.namedApexReferenceReflectionAvailable() {
			return value, err
		}
		return Null, newExceptionError("QueryException", prefix+canonical+"' is not supported.")
	}
	if !strings.EqualFold(query.Object, canonical) {
		return value, err
	}
	return vm.namedApexReferenceQuery(raw, query, canonical, accessMode, err)
}
